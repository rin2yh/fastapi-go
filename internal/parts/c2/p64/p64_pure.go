//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p63"
	"unsafe"
)

func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eP, b, bA, eQ, as, bB, a1, bC, a2, bD, a3, eR, eS, a4, bE, a5 int32
	var bF, at, eT, eU, eV, a6, eW, eX, bG, a7, a8, bH, eY, bI, bJ, a9 int32
	var R, S, eZ, e0, e1, e2, bK, d, h, s, bL, bM, u, e3, ba, J int32
	var e4, bN, bb, bO, bc, bP, e5, v, e, f, bQ, e6, e7, c, bR, bS int32
	var e8, bT, bU, bV, bW, e9, bd, fa, ac, bX, bY, fb, fc, fd, fe, be int32
	var ff, bZ, fg, ad, fh, K, w, b0, b1, fi, b2, fj, fk, fl, fm, fn int32
	var bf, fo, b3, bg, b4, fp, b5, bh, b6, fq, fr, bi, fs, au, b7, av int32
	var b8, b9, ca, aw, cb, cc, cd, ce, cf, cg, x, ft, fu, T, ae, ch int32
	var ci, bj, bk, cj, ck, y, L, ax, ay, cl, af, cm, cn, co, cp, fv int32
	var cq, cr, U, fw, bl, N, fx, cs, bm, ct, bn, cu, fy, az, i, j int32
	var cv, cw, fz, bo, fA, ag, cx, cy, fB, fC, fD, cz, o, fE, cA, fF int32
	var cB, fG, fH, q, cC, cD, fI, fJ, V, W, cE, cF, bp, bq, cG, cH int32
	var z, O, aA, aB, cI, ah, cJ, cK, cL, cM, cN, cO, cP, cQ, fK, fL int32
	var X, cR, cS, cT, aC, cU, cV, cW, cX, cY, cZ, c0, c1, aD, c2, c3 int32
	var c4, c5, c6, c7, aE, c8, c9, da, db, aF, dc, dd, de, aG, df, dg int32
	var dh, di, dj, dk, dl, fM, aH, P, A, fN, dm, fO, fP, fQ, fR, fS int32
	var br, dn, bs, do, fT, dp, bt, dq, fU, fV, bu, dr, g, ds, fW, dt int32
	var fX, du, fY, fZ, B, bv, dv, dw, f0, bw, f1, ai, dx, dy, f2, f3 int32
	var f4, dz, Q, dA, dB, dC, dD, dE, f5, f6, f7, aj, aI, aJ, aK, aL int32
	var Y, dF, dG, f8, f9, ga, gb, gc, gd, Z, t, dH, aM, dI, dJ, dK int32
	var dL, ge, dM, dN, aN, dO, dP, dQ, dR, dS, aO, dT, dU, dV, aP, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, gf, d9, ea, gg int32
	var gh, k, l, n, eb, aQ, ec, ed, ee, ef, eg, eh, ei, p, ej, gi int32
	var gj, gk, C, ek, gl, gm, D, el, em, en, eo, gn, E, F, G, aR int32
	var ep, eq, er, es, et, eu, gp, gq, ak, ev, ew, gr, ex, ey, ez, eA int32
	var H, aa, al, am, aS, eB, eC, aT, eD, eE, gs, bx, an, ao, ab, gt int32
	var by, aU, aV, bz, eF, I, r, aW, eG, eH, aX, eI, eJ, ap, aY, gu int32
	var gv, gw, aZ, eK, eL, a0, eM, eN, eO, aq, ar int32
	var gx int64
	_, _ = eV, gw
	eP = m.G0
	b = eP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	gx = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gx
	if l3 == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto U
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto V
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 46219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 21106
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, at+104387, b)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	eO = m.G1
	Fn225(m, eO+46206, 1372, eO+2828)
	a = m.M
	aq = 0
	ar = b
h:
	m.G0 = ar + 128
	return aq
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eK {
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 46219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 21106
	gu = m.G13
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, aY+104387, b+32)
	a = m.M
	goto f
aB:
	ap = R + 2
	goto d
aC:
	ap = R + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
aD:
	bM = b + 68
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ba = e3
aE:
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	if J == 0 {
		goto aF
	}
	e4 = m.G5
	if J != e4 {
		goto aG
	}
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bN != 0 {
		ba = bN
		goto aE
	}
	bb = 0
	v = bb
	e = bb
	f = bb
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	e8 = m.G1
	if c == 0 {
		goto aJ
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[3])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4])))
	fa = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bd, fa)
	a = m.M
	if ac == bV {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	x = ac
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fu = m.G22
	if ft == fu {
		goto aN
	}
	y = 0
	L = x
	ax = bM
	ay = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cl = 0
	af = Fn236(m, L, ax, ay, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if y == cl {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fv = m.G1
	if af != 0 {
		goto aO
	}
	k = c
	l = 1382
	n = fv + 2828
a:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = v
	if aQ == 0 {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ef
	if ef != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		E = k
		F = l
		G = n
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		E = k
		F = l
		G = n
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		E = k
		F = l
		G = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = k
	F = l
	G = n
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR == 0 {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ep {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq
	if eq != 0 {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	H = b
	aa = E
	al = F
	am = G
k:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+120))
	if aS == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto u
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eC
	if eC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if aT == 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
v:
	gs = m.G1
	Fn225(m, gs+46206, al, am)
	a = m.M
	bx = 0
	if aa == bx {
		I = bx
		r = H
		goto l
	}
	an = bx
	ao = H
	ab = aa
m:
	gt = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = gt
	aU = an
	aV = ao
	bz = ab
aP:
	if 1073741823 < by {
		I = aU
		r = aV
		goto l
	}
	eF = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eF
	if eF != 0 {
		I = aU
		r = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	I = aU
	r = aV
l:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if aW == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aX == 0 {
		aq = I
		ar = r
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		aq = I
		ar = r
		goto h
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		aq = I
		ar = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = I
	ar = r
	goto h
Z:
	bG = (2 - l2) & 3
	if bG == 0 {
		a9 = l2
		goto aQ
	}
	a7 = l2
	a8 = b + 56 + l2<<2
	bH = bG
aR:
	eY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eY == 0 {
		ap = a7
		goto d
	}
	bI = a7 + 1
	bJ = bH + -1
	if bJ != 0 {
		a7 = bI
		a8 = a8 + 4
		bH = bJ
		goto aR
	}
	a9 = bI
aQ:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = a9
	S = b + 56 + a9<<2
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eZ == 0 {
		ap = R
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if e0 != 0 {
		goto aT
	}
	ap = R + 1
	goto d
ay:
	a6 = 0
	eW = m.G1
	eX = Fn351(m, l3, bB, b+64, a6, b+56, l2, as, eW+46219, a6)
	a = m.M
	if eX < a6 {
		goto f
	}
	goto Z
U:
	if l2 != 2 {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	goto i
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = 0
	eR = m.G1
	eS = Fn351(m, l3, bB, b+64, a3, b+56, l2, as, eR+46219, a3)
	a = m.M
	if eS < a3 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Z
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bC + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	goto V
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if e1 == 0 {
		goto aB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if e2 == 0 {
		goto aC
	}
	bK = R + 4
	if bK != 2 {
		R = bK
		S = S + 16
		goto aS
	}
	goto i
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
aY:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
aZ:
	e5 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	v = J
	e = bc
	f = e5
	goto aH
a0:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = et + 1
a1:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483647), eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gr = m.G1
	if ak != 0 {
		goto a2
	}
	H = b
	aa = D
	al = 1392
	am = gr + 2828
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ej + 1
a3:
	gi = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	gj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gk = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	if C == 0 {
		goto a4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ek + 1
a5:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[7])))
	D = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483646), C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ac
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		goto ad
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if D != 0 {
		goto a0
	}
a4:
	gn = m.G1
	E = p
	F = 1391
	G = gn + 2828
	goto j
ae:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = ei
	goto c
aJ:
	bZ = 1378
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+88))
	fh = m.G13
	if ad != 0 {
		goto a6
	}
	k = h
	l = bZ
	n = fg + 2828
	goto a
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto af
	}
	fb = m.G17
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bY, fc)
	a = m.M
	if fd != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fe = m.G1
	k = c
	l = 1382
	n = fe + 2828
	goto a
af:
	be = Fn244(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	ff = m.G1
	if be != 0 {
		x = be
		goto aM
	}
	k = c
	l = 1382
	n = ff + 2828
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a6:
	K = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	w = *(*int32)(unsafe.Add(a, uint32(fh)))
	if K != w {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	av = ad
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = v
	if aw == 0 {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f != 0 {
		goto ba
	}
	p = h
	goto c
ag:
	k = h
	l = b0
	n = b1
	goto a
a8:
	if c != 0 {
		goto bb
	}
	b0 = 1378
bc:
	if c != 0 {
		goto bd
	}
	b1 = e8 + 2828
be:
	fi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if b2&67108864 == 0 {
		goto bf
	}
	fj = Fn242(m, K, w)
	a = m.M
	bi = fj
ah:
	if bi == 0 {
		goto ag
	}
	fs = *(*int32)(unsafe.Add(a, uint32(u)+88))
	au = fs
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b7
	if au == b7 {
		goto x
	}
	av = au
	goto a9
bb:
	b0 = 0
	goto bc
bd:
	b1 = 0
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if -1 < fl {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if fm&1073741824 == 0 {
		goto n
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fn&64 == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if bf == 0 {
		goto bg
	}
	fo = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= b3 {
		goto bh
	}
	k = h
	l = bZ
	n = fo + 2828
	goto a
n:
	fr = m.Env.PyErr_GivenExceptionMatches(m, K, w)
	a = m.M
	bi = fr
	goto ah
bg:
	bh = K
bi:
	if bh == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if b6 != w {
		bh = b6
		goto bi
	}
	au = ad
	goto ai
bh:
	bg = bf + 16
	b4 = b3
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fp == w {
		au = ad
		goto ai
	}
	b5 = b4 + -1
	if b5 != 0 {
		bg = bg + 4
		b4 = b5
		goto bk
	}
	goto ag
bj:
	fq = m.G19
	bi = base.B2i32(w == fq)
	goto ah
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cf <= 1073741823) {
		p = h
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		p = h
		goto c
	}
	ei = h
	goto ae
aN:
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ci + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	bj = 3
	bk = b + 64
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		y = ae
		L = T
		ax = bk
		ay = bj
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		y = ae
		L = T
		ax = bk
		ay = bj
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = ae
	L = T
	ax = bk
	ay = bj
	goto q
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bl = fw
bn:
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	if N == 0 {
		goto bo
	}
	fx = m.G5
	if N != fx {
		goto bp
	}
bo:
	cs = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cs != 0 {
		bl = cs
		goto bn
	}
	bm = 0
	az = bm
	i = bm
	j = bm
bq:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	fA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bo, fA)
	a = m.M
	if ag == cv {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		o = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx + 1
	o = ag
ak:
	fE = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[9])))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cB == 0 {
		goto bs
	}
	fG = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, o, cA)
	a = m.M
	q = fG
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G22
	if fI == fJ {
		goto bv
	}
	z = 0
	O = q
	aA = bM
	aB = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	cI = 0
	ah = Fn236(m, O, aA, aB, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	if z == cI {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if ah == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto an
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bx:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483647), cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if X != 0 {
		goto by
	}
	t = 1389
e:
	dH = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = az
	if aM == 0 {
		goto C
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	ge = m.G1
	if j != 0 {
		goto bz
	}
	k = c
	l = t
	n = ge + 2828
	goto a
bp:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ct + 1
bA:
	bn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cu + 1
bB:
	fy = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	az = N
	i = bn
	j = fy
	goto bq
bz:
	gf = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d9 <= 1073741823 {
		goto bC
	}
	k = c
	l = t
	n = gf + 2828
	goto a
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto E
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dP
	if dP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto aq
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == dS {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	dV = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = az
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	if aP == dW {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d4
	if d4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if v == 0 {
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d5 {
		goto K
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	if d6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if f == 0 {
		p = c
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		p = c
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 == 0 {
		ei = c
		goto ae
	}
	p = c
	goto c
b:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(U)+88))
	fM = m.G41
	aH = 1384
	if dl == dk {
		t = aH
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	A = *(*int32)(unsafe.Add(a, uint32(fM)))
	if P == A {
		goto L
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fN)+84))
	if dm&67108864 == 0 {
		goto bE
	}
	fO = Fn242(m, P, A)
	a = m.M
	bu = fO
ar:
	if bu == 0 {
		t = aH
		goto e
	}
L:
	dr = m.G1
	Fn225(m, dr+46206, 1384, dr+2828)
	a = m.M
	Fn226(m, U, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ds + 1
bF:
	fW = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[11])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if du == 0 {
		goto bG
	}
	fY = m.T0[du].(func(*base.Module, int32, int32) int32)(m, g, dt)
	a = m.M
	B = fY
bH:
	bv = 1386
	if B != 0 {
		goto bI
	}
	dv = 0
	aI = dv
	aJ = bv
	aK = dv
M:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Fn206(m, aI)
	a = m.M
	Fn206(m, aK)
	a = m.M
	Fn467(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn226(m, aL, b+112, b+108, b+104)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn227(m, aL, f8, f9, ga)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn264(m, aL, gb, gc, gd)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	t = aJ
	goto e
bu:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
bw:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF == db {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == de {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto b
at:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto O
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	goto b
br:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bJ
	}
	fB = m.G17
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cy, fC)
	a = m.M
	if fD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cz = Fn244(m, bo)
	a = m.M
	if cz == 0 {
		goto at
	}
	o = cz
	goto ak
bs:
	fH = m.Env.PyObject_GetAttr(m, o, cA)
	a = m.M
	q = fH
	goto bt
bv:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cE + 1
bK:
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	bp = 3
	bq = b + 64
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		z = V
		O = W
		aA = bq
		aB = bp
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		z = V
		O = W
		aA = bq
		aB = bp
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = V
	O = W
	aA = bq
	aB = bp
	goto A
by:
	cT = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = az
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	if aC == cU {
		goto P
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	if i == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if j == 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto R
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = v
	if aD == 0 {
		goto S
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
S:
	if e == 0 {
		goto T
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if f == 0 {
		an = X
		ao = b
		ab = c
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		an = X
		ao = b
		ab = c
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		an = X
		ao = b
		ab = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = X
	ao = b
	ab = c
	goto m
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto o
	}
	if -1 < dm {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fR&1073741824 == 0 {
		goto o
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if fS&64 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if br == 0 {
		goto bM
	}
	dn = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dn < 1 {
		t = aH
		goto e
	}
	bs = br + 16
	do = dn
bN:
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fT == A {
		goto L
	}
	dp = do + -1
	if dp == 0 {
		t = aH
		goto e
	}
	bs = bs + 4
	do = dp
	goto bN
o:
	fV = m.Env.PyErr_GivenExceptionMatches(m, P, A)
	a = m.M
	bu = fV
	goto ar
bM:
	bt = P
bO:
	if bt == 0 {
		goto bP
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dq != A {
		bt = dq
		goto bO
	}
	goto L
bP:
	fU = m.G19
	bu = base.B2i32(A == fU)
	goto ar
bG:
	fZ = m.Env.PyObject_GetAttr(m, g, dt)
	a = m.M
	B = fZ
	goto bH
bI:
	dw = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[3])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[12])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bw, f1)
	a = m.M
	if ai == 0 {
		goto bQ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		Q = ai
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx + 1
	Q = ai
au:
	dA = Fn466(m, B, Q)
	a = m.M
	if dA < 0 {
		aI = Q
		aJ = bv
		aK = B
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	if dA == 0 {
		goto bD
	}
	f5 = m.Env.PyThreadState_Get(m)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn264(m, f5, f6, g, f7)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	aI = aj
	aJ = 1387
	aK = aj
	goto M
bQ:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bR
	}
	f2 = m.G17
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dy, f3)
	a = m.M
	if f4 == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dz = Fn244(m, bw)
	a = m.M
	if dz != 0 {
		Q = dz
		goto au
	}
bS:
	aI = 0
	aJ = bv
	aK = B
	goto M
bC:
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	gg = m.G1
	if ea != 0 {
		k = c
		l = t
		n = gg + 2828
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	gh = m.G1
	k = c
	l = t
	n = gh + 2828
	goto a
a2:
	ex = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ez {
		I = D
		r = b
		goto l
	}
	eA = ez + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eA
	by = eA
	aU = D
	aV = b
	bz = D
	goto aP
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, fj, b, c, fk, fl, bL, fm, fn, fo, W, a4, bM, fp, bN, fq int32
	var bO, n, bP, y, a5, bQ, bR, a6, ap, a7, fr, fs, a8, bS, aq, bT int32
	var bU, O, bV, ft, fu, fv, F, bW, bX, fw, a9, fx, fy, bY, bZ, fz int32
	var ba, b0, fA, b1, b2, b3, bb, b4, b5, b6, b7, bc, P, bd, fB, b8 int32
	var fC, fD, fE, be, ar, b9, ca, cb, as, fF, fG, cc, fH, cd, at, ce int32
	var cf, cg, au, ch, ci, cj, av, ck, cl, X, fI, fJ, fK, fL, cm, cn int32
	var k, bf, co, fM, cp, bg, cq, fN, cr, bh, cs, fO, ct, Y, cu, aw int32
	var cv, fP, fQ, cw, cx, fR, bi, G, fS, cy, bj, cz, bk, cA, fT, H int32
	var h, i, I, cB, cC, fU, fV, g, cD, cE, cF, cG, fW, fX, cH, cI int32
	var cJ, ax, cK, fY, cL, fZ, bl, ay, az, aA, cM, aB, o, Z, p, f0 int32
	var f1, cN, f2, bm, cO, bn, cP, bo, cQ, bp, cR, bq, cS, f3, f4, f5 int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aa, f6, f7, f8, f9, c3 int32
	var c4, Q, br, c5, ga, c6, bs, c7, gb, c8, bt, c9, gc, da, aC, db int32
	var dc, dd, R, aD, de, df, gd, dg, bu, ge, dh, gf, gg, f, di, gh int32
	var gi, J, dj, gj, gk, t, dk, dl, dm, dn, do, dp, gl, gm, gn, gp int32
	var dq, dr, ds, dt, du, dv, dw, ab, gq, gr, gs, gt, dx, gu, dy, bv int32
	var gv, dz, gw, gx, u, ac, dA, aE, dB, gy, gz, dC, dD, dE, aF, ad int32
	var dF, aG, dG, gA, gB, bw, gC, dH, bx, gD, dI, gE, gF, v, dJ, ae int32
	var dK, aH, dL, gG, gH, aI, by, dM, dN, dO, dP, dQ, dR, gI, af, ag int32
	var dS, dT, aJ, K, aK, dU, dV, q, dW, aL, dX, dY, dZ, d0, gJ, L int32
	var C, gK, d1, gL, gM, gN, gO, gP, bz, d2, d3, bA, gQ, d4, bB, d5 int32
	var gR, gS, bC, d6, S, d7, aM, gT, d8, gU, D, gV, gW, ah, ai, d9 int32
	var ea, bD, eb, ec, E, aN, N, aO, gX, ed, aP, ee, ef, eg, eh, ei int32
	var ej, aj, gY, gZ, g0, g1, ek, el, ak, em, g2, en, g3, g4, g5, T int32
	var g6, g7, eo, ep, bE, eq, er, bF, es, et, eu, ev, ew, aQ, ex, ey int32
	var ez, aR, eA, eB, eC, eD, eE, eF, eG, g8, eH, U, z, eI, A, bG int32
	var g9, eJ, eK, bH, eL, al, eM, bI, eN, am, an, eO, bJ, eP, eQ, eR int32
	var eS, aS, eT, eU, eV, eW, eX, eY, V, aT, aU, ha, hb, aV, eZ, e0 int32
	var e1, e2, e3, e4, l, r, e5, aW, e6, e7, e8, e9, fa, fb, d, e int32
	var aX, fc, fd, s, w, j, x, aY, fe, ff, aZ, fg, fh, bK, hc, fi int32
	var ao, a0, a1, a2, a3 int32
	_ = hb
	B = 0
	fj = m.G0
	b = fj - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fk {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		a2 = b
		a3 = B
	}
m:
	m.G0 = a2 + 32
	return a3
f:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = -1
	Fn713(m, ao)
	a = m.M
	a2 = a0
	a3 = a1
	goto m
b:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aY == 0 {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fe {
		goto n
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ff
	if ff != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aZ == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	bK = 0
	hc = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if hc == bK {
		ao = s
		a0 = j
		a1 = bK
		goto f
	}
	fi = m.G1
	Fn809(m)
	a = m.M
	Fn702(m, fi+41617, x, fi+1578)
	a = m.M
	ao = s
	a0 = j
	a1 = bK
	goto f
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX == 0 {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fc {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fd
	if fd != 0 {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = l0
	w = d
	j = b
	x = e
	goto b
U:
	bc = b6
	P = b7
V:
	switch bc {
	case 0:
		goto aQ
	default:
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eH = gI
aR:
	bc = 0
	P = eH
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	d = l1
	e = bP
	goto a
X:
	b6 = 1
	b7 = B
	goto U
aP:
	if l2 != 0 {
		goto aS
	}
	d = l1
	e = 371
	goto a
aO:
	if l2 != 0 {
		goto X
	}
	d = l1
	e = 349
	goto a
aN:
	fl = m.G5
	if l2 == fl {
		goto aT
	}
	bL = 343
	if l2 == 0 {
		d = l1
		e = bL
		goto a
	}
	fm = m.G1
	fn = m.G13
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetString(m, fo, fm+29677)
	a = m.M
	d = l1
	e = bL
	goto a
aT:
	W = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if W == 0 {
		s = l0
		w = l1
		j = b
		x = 345
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bM {
		bN = a4
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bM + 1
	fp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bN = fp
aU:
	fq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(fq))) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	b6 = 0
	b7 = W
	goto U
aS:
	bO = 0
	n = m.Env.PyList_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bP = 372
	if n == bO {
		d = l1
		e = bP
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		bR = a5
		goto aV
	}
	bQ = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	bR = bQ
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if a6 < 1 {
		ba = bR
		goto aW
	}
	ap = a6
	a7 = a6<<2 + -4
aX:
	fr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fr < ap {
		goto aY
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fs+a7)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bS {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bS + 1
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	if aq == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bV + 1
a0:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	F = m.Env.PyObject_VectorcallMethod(m, fv, b, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if F == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fw <= a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9 + 1
	fx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(fx+a9<<2))) = F
a2:
	if 1 < uint32(ap) {
		ap = ap + -1
		a7 = a7 + -4
		goto aX
	}
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = fz
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 1073741823 < ba {
		goto Z
	}
	b0 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b1 = m.Env.PyNumber_InPlaceAdd(m, fA, n)
	a = m.M
	if b1 != 0 {
		goto a3
	}
	s = l0
	w = l1
	j = b
	x = 372
	goto b
a1:
	fy = m.Env.PyList_Append(m, n, F)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if fy != 0 {
		goto W
	}
	goto a2
a3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto ab
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		goto ac
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5
	if b5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto X
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = H
	if aW == 0 {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e7
	if e7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e8 {
		goto r
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e9
	if e9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if i == 0 {
		d = l
		e = r
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		d = l
		e = r
		goto a
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		d = l
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = l
	e = r
	goto a
s:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(z)+92))
	A = *(*int32)(unsafe.Add(a, uint32(eI)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(eI))) = bG
	if A == bG {
		goto a4
	}
	g9 = m.G5
	if A != g9 {
		goto a5
	}
a4:
	if A == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	eN = 0
	am = eN
	an = eN
	eO = bG
a6:
	Fn810(m, z, b+16, b+12, b+8)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eO
	if aS == eR {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eT {
		goto u
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eU
	if eU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if an == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eX {
		goto w
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eY
	if eY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU == 0 {
		goto ae
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if ha == V {
		goto ae
	}
	hb = m.Env.PyException_SetTraceback(m, aU, V)
	a = m.M
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = aU
	if aV == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eZ {
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e0
	if e0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aT == 0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	if V == 0 {
		l = z
		r = U
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e3 {
		l = z
		r = U
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e4
	if e4 != 0 {
		l = z
		r = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = z
	r = U
	goto c
a7:
	U = 366
	goto s
g:
	bc = 1
	goto V
d:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aL == dW {
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dX {
		goto z
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dY
	if dY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gJ = m.G41
	if d0 == dZ {
		l = l1
		r = q
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if L == C {
		goto A
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if d1&67108864 == 0 {
		goto a8
	}
	gL = Fn836(m, L, C)
	a = m.M
	bC = gL
af:
	if bC == 0 {
		l = l1
		r = q
		goto c
	}
A:
	d6 = m.G1
	Fn702(m, d6+41571, q, d6+1578)
	a = m.M
	Fn810(m, l1, b+24, b+28, b+20)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = d7 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gT = m.G5
	if aM == gT {
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		D = aM
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = gU
ba:
	gV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gW = m.G22
	if gV == gW {
		goto bb
	}
	E = 0
	aN = b + 4
	N = D
	aO = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	gX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	ed = 0
	aP = Fn701(m, N, aN, aO, ed)
	a = m.M
	if E == ed {
		goto C
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ee {
		goto C
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ef
	if ef != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if aP != 0 {
		goto bc
	}
	U = 365
	goto s
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == 0 {
		q = K
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		q = K
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dV
	if dV != 0 {
		q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	q = K
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = aJ
	goto i
D:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		aJ = ag
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		aJ = ag
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aJ = ag
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = 356
	goto i
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bd == 0 {
		goto bd
	}
	fB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bd <= fB>>1 {
		goto be
	}
	b8 = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b8
	fC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+b8<<2)))
	be = fD
bf:
	if be != 0 {
		goto bg
	}
	s = l0
	w = l1
	j = b
	x = 347
	goto b
bd:
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		ao = l0
		a0 = b
		a1 = dP
		goto f
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	ao = l0
	a0 = b
	a1 = dR
	goto f
be:
	fE = Fn855(m, P)
	a = m.M
	be = fE
	goto bf
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	if ar == 0 {
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+87)))
	if fG&4 == cb {
		goto bh
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		cd = as
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cc + 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = fH
bi:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a2 = b
	a3 = cd
	goto m
bh:
	cg = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cg == 0 {
		s = l0
		w = l1
		j = b
		x = 351
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	if au == 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj == 0 {
		s = l0
		w = l1
		j = b
		x = 352
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cj
	if av == 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cl
	if cl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fI = m.G12
	if X == fI {
		goto ai
	}
	fJ = m.G11
	if X == fJ {
		goto ai
	}
	fK = m.G5
	if X != fK {
		goto bj
	}
ai:
	fL = m.G12
	cn = base.B2i32(X == fL)
bk:
	if cn != 0 {
		goto k
	}
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto bl
	}
	s = l0
	w = l1
	j = b
	x = 354
	goto b
aj:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cB + 1
bm:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	g = m.Env.PyObject_VectorcallMethod(m, fV, b, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cF
	if g == cF {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G37
	if cG == fW {
		goto bn
	}
	fX = m.G32
	if cG != fX {
		goto bo
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bp
	}
	aB = 0
	o = g
	Z = 0
I:
	p = aB
e:
	if Z != 0 {
		goto bq
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f1 = m.G37
	cN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f0 != f1 {
		goto br
	}
	if cN <= p {
		goto al
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f2+p<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cO < 1073741824 {
		bo = bm
		cQ = cO
		goto am
	}
	bp = bm
an:
	dd = bp
	R = p + 1
bs:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	if aD == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	gd = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dh == 0 {
		goto bt
	}
	gf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bu, dg)
	a = m.M
	f = gf
bu:
	if f != 0 {
		goto bv
	}
	bw = 357
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aJ = bw
	goto j
bw:
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cz + 1
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cA {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cA + 1
by:
	fT = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	h = bk
	i = fT
	goto aj
bz:
	d = l1
	e = 354
	goto a
k:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bi = fR
bA:
	G = *(*int32)(unsafe.Add(a, uint32(bi)))
	if G == 0 {
		goto bB
	}
	fS = m.G5
	if G != fS {
		goto bw
	}
bB:
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cy != 0 {
		bi = cy
		goto bA
	}
	bj = 0
	H = bj
	h = bj
	i = bj
	goto aj
bl:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < co {
		cp = bf
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = co + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cp = fM
bC:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cp
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		cr = bg
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = fN
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cr
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		ct = bh
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
	fO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ct = fO
bE:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ct
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if cu <= aw {
		goto ap
	}
	if aw <= cu>>1 {
		goto ap
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aw + 1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(fP+aw<<2))) = k
bG:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto k
bH:
	d = l1
	e = 353
	goto a
bj:
	cm = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if cm < 0 {
		goto bH
	}
	cn = cm
	goto bk
ap:
	fQ = m.Env.PyList_Append(m, Y, k)
	a = m.M
	if fQ == -1 {
		goto bz
	}
	goto bG
aq:
	if 1073741823 < bl {
		aB = ay
		o = az
		Z = aA
		goto I
	}
	cM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		aB = ay
		o = az
		Z = aA
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = ay
	o = az
	Z = aA
	goto I
bo:
	ax = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	cK = 356
	if ax == 0 {
		af = g
		ag = cK
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fY)+112))
	if cL == 0 {
		af = g
		ag = cK
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = fZ
	ay = -1
	az = ax
	aA = cL
	goto aq
bp:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	bl = cI
	ay = cJ
	az = g
	aA = cJ
	goto aq
K:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ar
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	if h == cW {
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto L
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto M
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if i == 0 {
		goto N
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f6 = m.G12
	if aa == f6 {
		goto as
	}
	f7 = m.G11
	if aa == f7 {
		goto as
	}
	f8 = m.G5
	if aa != f8 {
		goto bI
	}
as:
	f9 = m.G12
	c4 = base.B2i32(aa == f9)
bJ:
	if c4 == 0 {
		goto g
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	if Q != 0 {
		goto bK
	}
	d = l1
	e = 371
	goto a
al:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cT
	goto K
bq:
	cR = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cR != 0 {
		dd = cR
		R = p
		goto bs
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == bq {
		goto K
	}
	f3 = m.G27
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = Fn724(m, cS, f4)
	a = m.M
	if f5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
am:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
	bp = bo
	goto an
br:
	if cN <= p {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o+16+p<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cP {
		bp = bn
		goto an
	}
	bo = bn
	cQ = cP
	goto am
bK:
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c5 {
		c6 = br
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c5 + 1
	ga = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c6 = ga
bL:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c6
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c7 {
		c8 = bs
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c7 + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = gb
bM:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = c8
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c9 {
		da = bt
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c9 + 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	da = gc
bN:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = da
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a2 = b
	a3 = Q
	goto m
bO:
	d = l1
	e = 370
	goto a
bI:
	c3 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if c3 < 0 {
		goto bO
	}
	c4 = c3
	goto bJ
bt:
	gg = m.Env.PyObject_GetAttr(m, bu, dg)
	a = m.M
	f = gg
	goto bu
at:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	p = R
	goto e
au:
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		p = R
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		p = R
		goto e
	}
	dO = v
	goto at
P:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	af = aI
	ag = by
	goto D
bP:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dK <= aH {
		goto av
	}
	if aH <= dK>>1 {
		goto av
	}
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aH + 1
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(gG+aH<<2))) = v
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = dJ
	goto d
Q:
	gC = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[16])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dI == 0 {
		goto bR
	}
	gE = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bx, dH)
	a = m.M
	v = gE
bS:
	if v != 0 {
		goto bP
	}
	dJ = 360
	goto aw
bv:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = di + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	gh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	gi = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[17])))
	if J == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dj + 1
bV:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[18])))
	t = m.Env.PyObject_VectorcallMethod(m, gk, b, int32(-2147483647), J)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto ax
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto ay
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto az
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if t != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = 357
	goto d
aA:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto aB
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	if du == 0 {
		goto bX
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gq = m.G12
	if ab == gq {
		goto aC
	}
	gr = m.G11
	if ab == gr {
		goto aC
	}
	gs = m.G5
	if ab != gs {
		goto bY
	}
aC:
	gt = m.G12
	dE = base.B2i32(ab == gt)
bZ:
	if dE != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dF <= aG {
		goto aD
	}
	if aG <= dF>>1 {
		goto aD
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aG + 1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(gA+aG<<2))) = aF
	goto Q
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		q = 357
		goto d
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	dt = 357
	if ds != 0 {
		K = dt
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = dt
	goto i
bW:
	gl = m.G12
	if t == gl {
		goto aE
	}
	gm = m.G11
	if t == gm {
		goto aE
	}
	gn = m.G5
	if t != gn {
		goto b1
	}
aE:
	gp = m.G12
	du = base.B2i32(t == gp)
	goto aA
b1:
	dq = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dq {
		du = dq
		goto aA
	}
	aI = t
	by = 357
	goto P
bX:
	gu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[16])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dz == 0 {
		goto b2
	}
	gw = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, bv, dy)
	a = m.M
	u = gw
b3:
	if u != 0 {
		goto b4
	}
	dJ = 362
	goto aw
bY:
	dx = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= dx {
		dE = dx
		goto bZ
	}
	bw = 358
	goto ao
b2:
	gx = m.Env.PyObject_GetAttr(m, bv, dy)
	a = m.M
	u = gx
	goto b3
b4:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dA <= aE {
		goto aF
	}
	if aE <= dA>>1 {
		goto aF
	}
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dB {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dB + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aE + 1
	gy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(gy+aE<<2))) = u
b6:
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		p = R
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		p = R
		goto e
	}
	dO = u
	goto at
aF:
	gz = m.Env.PyList_Append(m, ac, u)
	a = m.M
	if gz != -1 {
		goto b6
	}
	aI = u
	by = 362
	goto P
aD:
	gB = m.Env.PyList_Append(m, ad, aF)
	a = m.M
	if gB != -1 {
		goto Q
	}
	bw = 359
	goto ao
bR:
	gF = m.Env.PyObject_GetAttr(m, bx, dH)
	a = m.M
	v = gF
	goto bS
av:
	gH = m.Env.PyList_Append(m, ae, v)
	a = m.M
	if gH != -1 {
		goto au
	}
	aI = v
	by = 360
	goto P
a8:
	gM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto l
	}
	if -1 < d1 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gO&1073741824 == 0 {
		goto l
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gP&64 == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bz == 0 {
		goto b7
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if d2 < 1 {
		l = l1
		r = q
		goto c
	}
	d3 = d2
	bA = bz + 16
b8:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gQ == C {
		goto A
	}
	d4 = d3 + -1
	if d4 == 0 {
		l = l1
		r = q
		goto c
	}
	d3 = d4
	bA = bA + 4
	goto b8
l:
	gS = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bC = gS
	goto af
b7:
	bB = L
b9:
	if bB == 0 {
		goto ca
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if d5 != C {
		bB = d5
		goto b9
	}
	goto A
ca:
	gR = m.G19
	bC = base.B2i32(C == gR)
	goto af
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gY = m.G12
	if aj == gY {
		goto aG
	}
	gZ = m.G11
	if aj == gZ {
		goto aG
	}
	g0 = m.G5
	if aj != g0 {
		goto cb
	}
aG:
	g1 = m.G12
	el = base.B2i32(aj == g1)
cc:
	if el != 0 {
		goto aH
	}
cd:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	em = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if em <= g2>>1 {
		goto ce
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = en
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+en<<2)))
	T = g4
cf:
	if T != 0 {
		goto cg
	}
	U = 367
	goto s
bb:
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d9 + 1
ch:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea + 1
ci:
	bD = 2
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		E = ai
		aN = b
		N = ah
		aO = bD
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		E = ai
		aN = b
		N = ah
		aO = bD
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = ai
	aN = b
	N = ah
	aO = bD
	goto B
bc:
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ei {
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ej
	if ej != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
cb:
	ek = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if ek < 0 {
		goto a7
	}
	el = ek
	goto cc
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eq {
		goto aI
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = er
	if er != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ew
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == ew {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = H
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eA
	if aR == eA {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
S:
	if h == 0 {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if i == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eH = g8
	goto aR
ce:
	g5 = Fn855(m, ak)
	a = m.M
	T = g5
	goto cf
cg:
	g6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+84))
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	if g7&67108864 == 0 {
		goto cd
	}
	goto aH
a5:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eL {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eL + 1
cj:
	al = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if al != 0 {
		goto ck
	}
	bI = 0
aM:
	am = bI
	an = bH
	eO = A
	goto a6
ck:
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		bI = al
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eM + 1
	bI = al
	goto aM
}
func Fn1414(m *base.Module, l0 int32) int32 {
	a := m.M
	var eT, c, eU, bC, eV, eW, eX, bD, bE, aN, a4, bF, bG, bH, bI, bJ int32
	var bK, a5, eY, eZ, e0, e1, a6, bL, a7, bM, e2, bN, a8, e3, bO, e4 int32
	var bP, bQ, bR, bS, bT, bU, bV, a9, q, ao, bW, bX, ba, e5, e6, U int32
	var aO, H, e7, e8, bY, bZ, e9, b0, b1, bb, ap, fa, fb, bc, aP, bd int32
	var be, aQ, aR, bf, aS, bg, bh, fc, b2, b3, aT, fd, aU, b4, b5, fe int32
	var b6, b7, ff, aq, b8, fg, b9, fh, ca, fi, cb, fj, cc, cd, ce, bi int32
	var fk, fl, fm, cf, fn, cg, ar, ch, ci, cj, ck, fo, fp, cl, fq, fr int32
	var fs, ft, fu, bj, fv, fw, fx, fy, bk, fz, fA, cm, fB, fC, t, bl int32
	var fD, cn, co, fE, fF, fG, bm, fH, as, fI, r, bn, cp, cq, V, cr int32
	var W, cs, fJ, fK, fL, ct, cu, X, cv, fM, fN, fO, cw, cx, Y, cy int32
	var fP, fQ, fR, cz, cA, cB, cC, cD, fS, fT, I, cE, fU, cF, Z, cG int32
	var fV, fW, fX, cH, cI, cJ, cK, cL, fY, fZ, J, cM, f0, cN, aa, cO int32
	var f1, f2, f3, cP, cQ, cR, cS, aV, f4, f5, f6, f7, s, bo, cT, cU int32
	var ab, cV, ac, cW, f8, f9, ga, cX, cY, ad, cZ, gb, gc, gd, c0, c1 int32
	var ae, c2, ge, gf, gg, c3, c4, c5, c6, c7, gh, gi, at, gj, gk, af int32
	var c8, c9, da, db, gl, gm, gn, dc, dd, de, gp, gq, au, gr, gs, ag int32
	var df, dg, aW, dh, gt, gu, gv, di, dj, gw, gx, K, dk, gy, gz, ah int32
	var ai, dl, dm, dn, do, o, dp, dq, dr, ds, f, dt, du, dv, dw, g int32
	var bp, dx, gA, gB, b, dy, gC, gD, dz, dA, gE, gF, dB, dC, dD, gG int32
	var gH, dE, bq, av, u, dF, dG, gI, gJ, gK, dH, dI, gL, gM, gN, br int32
	var aw, gO, gP, gQ, gR, A, gS, ax, gT, gU, gV, dJ, gW, gX, dK, dL int32
	var dM, dN, aX, B, dO, dP, gY, gZ, g0, bs, ay, g1, g2, g3, g4, C int32
	var g5, az, g6, g7, g8, dQ, g9, ha, dR, dS, dT, dU, L, p, dV, dW int32
	var hb, hc, hd, dX, dY, he, hf, hg, dZ, d0, hh, hi, hj, d1, d2, hk int32
	var hl, hm, bt, aA, hn, ho, hp, hq, D, hr, aB, hs, ht, hu, d3, hv int32
	var hw, d4, d5, d6, d7, hx, hy, N, hz, d8, d9, hA, hB, hC, ea, eb int32
	var ec, ed, ee, ef, eg, eh, v, ei, bu, ej, hD, hE, hF, ek, el, hG int32
	var hH, hI, bv, aC, hJ, hK, hL, hM, E, hN, aD, em, en, hO, hP, hQ int32
	var eo, ep, aj, eq, er, hR, hS, hT, es, et, eu, w, x, y, z, ev int32
	var F, G, O, P, Q, ew, aE, aF, aG, aH, aI, i, j, k, h, l int32
	var n, ex, ey, aY, aZ, a0, a1, a2, ez, eA, aJ, aK, aL, aM, ak, al int32
	var am, an, eB, eC, R, S, T, eD, eE, eF, eG, eH, bw, bx, eI, eJ int32
	var hU, hV, hW, by, bz, eK, eL, eM, eN, d, e, hX, eO, hY, hZ, bA int32
	var eP, a3, h0, eQ, eR, h1, h2, h3, h4, h5, h6, eS, bB int32
	var h7 int64
	_, _, _, _, _, _ = e2, gS, g5, hr, hz, hN
	eT = m.G0
	c = eT - 256
	m.G0 = c
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[19])))
	if bC == 0 {
		goto ae
	}
	if bC != l0 {
		goto af
	}
	bB = 0
s:
	m.G0 = c + 256
	return bB
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD + 1
ag:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[19]))) = l0
	aN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20]))) = aN
	a4 = 0
	if aN != 0 {
		goto ah
	}
	d = a4
	e = 1
a:
	hX = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[19])))
	if eO == 0 {
		goto ai
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[20])))
	if d^1|base.B2i32(hZ == 0) != 0 {
		a3 = eO
		goto aj
	}
	bA = m.G1
	Fn1429(m, bA+58713, e, bA+2519)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	if eP == 0 {
		goto e
	}
	a3 = eP
aj:
	h0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[19]))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eR
	if eR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
e:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[19])))
	if h6 != 0 {
		goto ak
	}
	eS = -1
al:
	bB = eS
	goto s
af:
	eV = m.G1
	eW = m.G6
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+103662)
	a = m.M
	bB = -1
	goto s
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bF + 1
am:
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[21]))) = bH
	if bH == 0 {
		d = a4
		e = 1
		goto a
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22]))) = bJ
	if bJ == 0 {
		d = a4
		e = 1
		goto a
	}
	bK = 0
	a5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[21])))
	e0 = m.Env.PyObject_SetAttrString(m, eY, a5+79008, eZ)
	a = m.M
	if !(bK <= e0) {
		d = bK
		e = 1
		goto a
	}
	e1 = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if a6&-65536 == 51314688 {
		goto an
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(a6)>>(uint(bL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7 + 58718
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + 43003
	bM = c + 48
	e2 = m.Env.PyOS_snprintf(m, bM, int32(200), a7+57353, c+bL)
	a = m.M
	bN = 1
	a8 = 0
	e3 = m.Env.PyErr_WarnEx(m, a8, bM, bN)
	a = m.M
	if e3 < a8 {
		d = a8
		e = bN
		goto a
	}
an:
	bO = 0
	e4 = m.G1
	bP = m.Env.PyTuple_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[23]))) = bP
	if bP == 0 {
		d = bO
		e = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+104795, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[24]))) = bS
	if bS == 0 {
		d = bQ
		e = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+104795, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[25]))) = bV
	if bV == 0 {
		d = bT
		e = 1
		goto a
	}
	a9 = 0
	q = m.Env.PyBytes_FromStringAndSize(m, a9, int32(1569))
	a = m.M
	if q == a9 {
		d = a9
		e = 1
		goto a
	}
	ao = q + 16
	bW = 0
	bX = bW
	ba = bW
ao:
	e5 = m.G1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5+171920+ba))))
	U = bX
	aO = e6 | 65280
	H = ba + 1
ap:
	if aO&1 == 0 {
		goto aq
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+171920+H))))
	*(*uint8)(unsafe.Add(a, uint32(ao+U))) = uint8(e8)
	bY = 1
	aQ = U + bY
	aR = H + bY
ar:
	if 1569 <= uint32(aQ) {
		goto as
	}
	if aO&512 == 0 {
		bX = aQ
		ba = aR
		goto ao
	}
	U = aQ
	aO = int32(uint32(aO) >> 1)
	H = aR
	goto ap
as:
	if aR != 1133 {
		goto at
	}
	bf = 0
	aS = bf
	bg = bf
	bh = bf
au:
	fc = m.G1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(fc+171584+aS))))
	b3 = 0
	aT = m.Env.PyUnicode_DecodeUTF8(m, ao+bg, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	if aT == b3 {
		aU = aT
		goto t
	}
	if uint32(bh) < 21 {
		aU = aT
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aU = fd
t:
	if aU != 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	d = 0
	e = 1
	goto a
aq:
	bZ = H + 2
	e9 = m.G1
	b0 = e9 + 171920 + H
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	bb = b1 & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if b1 <= -1 {
		goto aw
	}
	bc = bZ
	aP = ap
	bd = bb
u:
	be = aP + 3
	if be == 0 {
		goto ax
	}
	base.MemoryCopy(m, ao+U, ao+(U-(bd+aP))+-3, be)
ax:
	aQ = be + U
	aR = bc
	goto ar
aw:
	if !(base.I32_extend8_s(ap) < 0) {
		bc = bZ
		aP = ap & 31
		bd = ap<<2&384 + bb
		goto u
	}
	fa = m.G1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+171920+H+2))))
	bc = H + 3
	aP = fb
	bd = ap<<7&16256 + bb
	goto u
v:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = eM
	e = eN
	goto a
at:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+56996)
	a = m.M
	by = 1
	bz = 0
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		d = bz
		e = by
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		d = bz
		e = by
		goto a
	}
	eM = bz
	eN = by
	goto v
ay:
	ff = m.G1
	aq = ao + b6
	b8 = m.Env.PyBytes_FromStringAndSize(m, aq, int32(232))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[26]))) = b8
	if b8 == 0 {
		goto h
	}
	fg = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, aq+232, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[27]))) = b9
	if b9 == 0 {
		goto h
	}
	fh = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, aq+253, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[28]))) = ca
	if ca == 0 {
		goto h
	}
	fi = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, aq+290, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[29]))) = cb
	if cb == 0 {
		goto h
	}
	fj = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, aq+318, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[30]))) = cc
	if cc == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bi = 116
az:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+796724+bi)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		goto m
	}
	cf = bi + 4
	if cf != 468 {
		bi = cf
		goto az
	}
	fn = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	cg = 1
	ar = m.Env.PyTuple_Pack(m, cg, c)
	a = m.M
	if ar == 0 {
		goto aA
	}
	ch = m.G1
	ci = Fn1415(m, 0, ch+660000, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cj {
		cl = ci
		goto aB
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ck
	if ck != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[31])))
	cl = fp
aB:
	if cl != 0 {
		goto x
	}
aA:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto x
	}
	d = cg
	e = 1
	goto a
av:
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(fe+796724+aS+116))) = aU
	b6 = bg + b2
	b7 = bh + 1
	if b7 != 83 {
		aS = aS + 4
		bg = b6
		bh = b7
		goto au
	}
	goto ay
h:
	bw = 1
	bx = 0
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		d = bx
		e = bw
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ == 0 {
		eM = bx
		eN = bw
		goto v
	}
	d = bx
	e = bw
	goto a
x:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto d
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto d
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[32])))
	if fu == 0 {
		goto aD
	}
	bj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[19])))
	fw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	fy = m.Env.PyObject_SetAttr(m, fv, fw, fx)
	a = m.M
	if fy < 0 {
		goto d
	}
aD:
	bk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bk == 0 {
		goto d
	}
	fz = m.G1
	fA = m.Env.PyDict_GetItemString(m, bk, fz+58718)
	a = m.M
	if fA != 0 {
		goto aE
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[19])))
	fC = m.Env.PyDict_SetItemString(m, bk, cm+58718, fB)
	a = m.M
	if fC < 0 {
		goto d
	}
aE:
	t = m.G1
	bl = m.G10
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38]))) = t + 797164
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = t + 797120
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40]))) = t + 797112
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fD
	cn = 1
	co = m.Env.PyTuple_FromArray(m, c+48, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))) = co
	if co != 0 {
		goto aF
	}
	d = cn
	e = 1
	goto a
d:
	eH = 1
	d = eH
	e = eH
	goto a
aF:
	fE = Fn1416(m)
	a = m.M
	if fE < 0 {
		goto d
	}
	fF = Fn1417(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn1418(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	bm = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h7
	fH = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fH
	as = 1
	fI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	r = Fn1419(m, fI, c+48, 3)
	a = m.M
	if r == 0 {
		d = as
		e = 5
		goto a
	}
	bn = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44])))
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	V = 5
	cr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	W = Fn1420(m, r, cr)
	a = m.M
	if W == 0 {
		F = V
		G = r
		goto f
	}
	cs = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[20])))
	fL = m.Env.PyDict_SetItem(m, fK, cr, W)
	a = m.M
	if fL < cs {
		w = W
		x = V
		y = cs
		z = r
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	X = Fn1420(m, r, cq)
	a = m.M
	if X == 0 {
		F = V
		G = r
		goto f
	}
	cv = 0
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[20])))
	fO = m.Env.PyDict_SetItem(m, fN, cq, X)
	a = m.M
	if fO < cv {
		w = X
		x = V
		y = cv
		z = r
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	Y = Fn1420(m, r, cp)
	a = m.M
	if Y == 0 {
		F = V
		G = r
		goto f
	}
	cy = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[20])))
	fR = m.Env.PyDict_SetItem(m, fQ, cp, Y)
	a = m.M
	if fR < cy {
		w = Y
		x = V
		y = cy
		z = r
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cD = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[48])))
	I = Fn1419(m, fT, c+48, 1)
	a = m.M
	if I != 0 {
		goto aG
	}
	d = 1
	e = 6
	goto a
j:
	if T == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if S == 0 {
		d = as
		e = R
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		d = as
		e = R
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		d = as
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = as
	e = R
	goto a
k:
	eB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eB {
		R = ak
		S = al
		T = an
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eC
	if eC != 0 {
		R = ak
		S = al
		T = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	R = ak
	S = al
	T = an
	goto j
l:
	if aL == 0 {
		R = aJ
		S = aK
		T = aM
		goto j
	}
	ak = aJ
	al = aK
	am = aL
	an = aM
	goto k
C:
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		aJ = aZ
		aK = a0
		aL = a1
		aM = a2
		goto l
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	if eA != 0 {
		aJ = aZ
		aK = a0
		aL = a1
		aM = a2
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aJ = aZ
	aK = a0
	aL = a1
	aM = a2
	goto l
b:
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if i == 0 {
		aJ = j
		aK = k
		aL = l
		aM = n
		goto l
	}
	aY = i
	aZ = j
	a0 = k
	a1 = l
	a2 = n
	goto C
i:
	i = 0
	j = aE
	k = aF
	h = aG
	l = aH
	n = aI
	goto b
g:
	ew = 0
	aE = O
	aF = P
	aG = Q
	aH = ew
	aI = ew
	goto i
f:
	O = F
	P = 0
	Q = G
	goto g
c:
	ev = 0
	i = w
	j = x
	k = y
	h = z
	l = ev
	n = ev
	goto b
aG:
	cE = 6
	fU = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[47])))
	Z = Fn1420(m, I, cF)
	a = m.M
	if Z == 0 {
		F = cE
		G = I
		goto f
	}
	cG = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[20])))
	fX = m.Env.PyDict_SetItem(m, fW, cF, Z)
	a = m.M
	if fX < cG {
		w = Z
		x = cE
		y = cG
		z = I
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto E
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[50])))
	J = Fn1419(m, fZ, c+48, 1)
	a = m.M
	if J == 0 {
		d = 1
		e = 7
		goto a
	}
	cM = 7
	f0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[49])))
	aa = Fn1420(m, J, cN)
	a = m.M
	if aa == 0 {
		F = cM
		G = J
		goto f
	}
	cO = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[20])))
	f3 = m.Env.PyDict_SetItem(m, f2, cN, aa)
	a = m.M
	if f3 < cO {
		w = aa
		x = cM
		y = cO
		z = J
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	aV = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[54])))
	s = Fn1419(m, f7, c+48, 3)
	a = m.M
	if s == 0 {
		d = 1
		e = 8
		goto a
	}
	bo = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[53])))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[52])))
	ab = 8
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[51])))
	ac = Fn1420(m, s, cV)
	a = m.M
	if ac == 0 {
		F = ab
		G = s
		goto f
	}
	cW = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[20])))
	ga = m.Env.PyDict_SetItem(m, f9, cV, ac)
	a = m.M
	if ga < cW {
		w = ac
		x = ab
		y = cW
		z = s
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	ad = Fn1420(m, s, cU)
	a = m.M
	if ad == 0 {
		F = ab
		G = s
		goto f
	}
	cZ = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[20])))
	gd = m.Env.PyDict_SetItem(m, gc, cU, ad)
	a = m.M
	if gd < cZ {
		w = ad
		x = ab
		y = cZ
		z = s
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ae = Fn1420(m, s, cT)
	a = m.M
	if ae == 0 {
		F = ab
		G = s
		goto f
	}
	c2 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[20])))
	gg = m.Env.PyDict_SetItem(m, gf, cT, ae)
	a = m.M
	if gg < c2 {
		w = ae
		x = ab
		y = c2
		z = s
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto K
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	c7 = 10
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[53])))
	at = Fn1421(m, gi)
	a = m.M
	if at == 0 {
		d = 1
		e = c7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gk
	af = Fn1422(m, at, c+52, -2147483647)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if af == 0 {
		d = 1
		e = c7
		goto a
	}
	da = 0
	db = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[20])))
	gm = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[55])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, af)
	a = m.M
	if !(da <= gn) {
		O = 10
		P = da
		Q = af
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	de = 11
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[52])))
	au = Fn1421(m, gq)
	a = m.M
	if au == 0 {
		d = 1
		e = de
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gs
	ag = Fn1422(m, au, c+52, -2147483647)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if ag == 0 {
		d = 1
		e = de
		goto a
	}
	aW = 0
	dh = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[20])))
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[56])))
	gv = m.Env.PyDict_SetItem(m, gt, gu, ag)
	a = m.M
	if !(aW <= gv) {
		O = 11
		P = aW
		Q = ag
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[51])))
	K = Fn1421(m, gx)
	a = m.M
	if K == 0 {
		d = 1
		e = 14
		goto a
	}
	dk = 14
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[55])))
	ah = Fn1421(m, gz)
	a = m.M
	if ah == 0 {
		O = dk
		P = aW
		Q = K
		goto g
	}
	ai = Fn1423(m, K, ah)
	a = m.M
	if ai == 0 {
		w = ah
		x = dk
		y = aW
		z = K
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == 0 {
		dp = 0
		ak = 14
		al = dp
		am = ai
		an = dp
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ds + 1
aH:
	f = Fn1424(m, o)
	a = m.M
	if f == 0 {
		dt = 0
		aY = o
		aZ = 14
		a0 = dt
		a1 = o
		a2 = dt
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dw = 0
	g = Fn1425(m, f)
	a = m.M
	if g == 0 {
		w = o
		x = 14
		y = dw
		z = f
		goto c
	}
	bp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	gA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[58])))
	gB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	b = Fn1426(m, g, f, dx, dx, gA, gB)
	a = m.M
	if b == 0 {
		i = o
		j = 14
		k = dw
		h = f
		l = g
		n = 0
		goto b
	}
	if f == o {
		goto aI
	}
	dy = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, b, gC+79956, o)
	a = m.M
	if !(dy <= gD) {
		i = o
		j = 14
		k = dy
		h = f
		l = g
		n = b
		goto b
	}
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = m.G10
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[42])))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[60])))
	if gE != gF {
		goto aJ
	}
	gG = m.Env.PyDict_SetItem(m, b, dD, dC)
	a = m.M
	dE = gG
aK:
	bq = 0
	if bq <= dE {
		goto aL
	}
	aE = 21
	aF = bq
	aG = f
	aH = g
	aI = b
	goto i
aJ:
	gH = m.Env.PyObject_SetItem(m, b, dD, dC)
	a = m.M
	dE = gH
	goto aK
aL:
	av = 23
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		aE = av
		aF = bq
		aG = f
		aH = g
		aI = b
		goto i
	}
	dF = 0
	dG = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[41])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[61])))
	gK = m.Env.PyDict_SetItem(m, u, gI, gJ)
	a = m.M
	if gK < dF {
		i = u
		j = av
		k = dF
		h = f
		l = g
		n = b
		goto b
	}
	dH = 0
	dI = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[62])))
	gM = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[63])))
	gN = m.Env.PyDict_SetItem(m, u, gL, gM)
	a = m.M
	if gN < dH {
		i = u
		j = av
		k = dH
		h = f
		l = g
		n = b
		goto b
	}
	br = 0
	aw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[64])))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[65])))
	A = Fn1427(m, aw+659936, gO, br, gP, gQ, gR)
	a = m.M
	if A == br {
		i = u
		j = av
		k = br
		h = f
		l = g
		n = b
		goto b
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = m.G10
	gV = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[66])))
	if gT != gU {
		goto aM
	}
	gW = m.Env.PyDict_SetItem(m, b, dJ, A)
	a = m.M
	dK = gW
aN:
	dL = 0
	if dL <= dK {
		goto aO
	}
	i = dL
	j = av
	k = A
	h = f
	l = g
	n = b
	goto b
aM:
	gX = m.Env.PyObject_SetItem(m, b, dJ, A)
	a = m.M
	dK = gX
	goto aN
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto V
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	aX = 26
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		eu = aX
		goto W
	}
	dO = 0
	dP = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[62])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[55])))
	g0 = m.Env.PyDict_SetItem(m, B, gY, gZ)
	a = m.M
	if g0 < dO {
		i = dO
		j = aX
		k = B
		h = f
		l = g
		n = b
		goto b
	}
	bs = 0
	ay = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[58])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[68])))
	C = Fn1427(m, ay+659952, g1, bs, g2, g3, g4)
	a = m.M
	if C == bs {
		i = bs
		j = aX
		k = B
		h = f
		l = g
		n = b
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = B
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
	if az == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = m.G10
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[69])))
	if g6 != g7 {
		goto aP
	}
	g9 = m.Env.PyDict_SetItem(m, b, dQ, C)
	a = m.M
	dR = g9
aQ:
	dS = 0
	if dS <= dR {
		goto aR
	}
	i = C
	j = aX
	k = dS
	h = f
	l = g
	n = b
	goto b
W:
	aE = eu
	aF = 0
	aG = f
	aH = g
	aI = b
	goto i
aP:
	ha = m.Env.PyObject_SetItem(m, b, dQ, C)
	a = m.M
	dR = ha
	goto aQ
aR:
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dT {
		goto X
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	if dU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	L = 32
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		eu = L
		goto W
	}
	dV = 0
	dW = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[70])))
	hc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[71])))
	hd = m.Env.PyDict_SetItem(m, p, hb, hc)
	a = m.M
	if hd < dV {
		i = p
		j = L
		k = dV
		h = f
		l = g
		n = b
		goto b
	}
	dX = 0
	dY = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[72])))
	hf = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[73])))
	hg = m.Env.PyDict_SetItem(m, p, he, hf)
	a = m.M
	if hg < dX {
		i = p
		j = L
		k = dX
		h = f
		l = g
		n = b
		goto b
	}
	dZ = 0
	d0 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[74])))
	hi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[75])))
	hj = m.Env.PyDict_SetItem(m, p, hh, hi)
	a = m.M
	if hj < dZ {
		i = p
		j = L
		k = dZ
		h = f
		l = g
		n = b
		goto b
	}
	d1 = 0
	d2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[62])))
	hl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[76])))
	hm = m.Env.PyDict_SetItem(m, p, hk, hl)
	a = m.M
	if hm < d1 {
		i = p
		j = L
		k = d1
		h = f
		l = g
		n = b
		goto b
	}
	bt = 0
	aA = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[77])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[78])))
	D = Fn1427(m, aA+659968, hn, bt, ho, hp, hq)
	a = m.M
	if D == bt {
		i = p
		j = L
		k = bt
		h = f
		l = g
		n = b
		goto b
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = p
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	if aB == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ht = m.G10
	hu = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[79])))
	if hs != ht {
		goto aS
	}
	hv = m.Env.PyDict_SetItem(m, b, d3, D)
	a = m.M
	d4 = hv
aT:
	d5 = 0
	if d5 <= d4 {
		goto aU
	}
	i = d5
	j = L
	k = D
	h = f
	l = g
	n = b
	goto b
aS:
	hw = m.Env.PyObject_SetItem(m, b, d3, D)
	a = m.M
	d4 = hw
	goto aT
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[57])))
	N = Fn1428(m, g, hy, f, b)
	a = m.M
	if N == 0 {
		aE = 14
		aF = 0
		aG = f
		aH = g
		aI = b
		goto i
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	d8 = 0
	d9 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[20])))
	hB = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[57])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, N)
	a = m.M
	if !(d8 <= hC) {
		i = d8
		j = 14
		k = N
		h = f
		l = g
		n = b
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ec {
		goto aa
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	if ed != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ef
	if ef != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 1
		e = 77
		goto a
	}
	ei = 0
	bu = 77
	ej = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[80])))
	hE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[81])))
	hF = m.Env.PyDict_SetItem(m, v, hD, hE)
	a = m.M
	if hF < ei {
		O = bu
		P = ei
		Q = v
		goto g
	}
	ek = 0
	el = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[62])))
	hH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[82])))
	hI = m.Env.PyDict_SetItem(m, v, hG, hH)
	a = m.M
	if hI < ek {
		O = bu
		P = ek
		Q = v
		goto g
	}
	bv = 0
	aC = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[83])))
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	hL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	hM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[84])))
	E = Fn1427(m, aC+659984, hJ, bv, hK, hL, hM)
	a = m.M
	if E == bv {
		O = bu
		P = bv
		Q = v
		goto g
	}
	hN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = v
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	if aD == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	em = 0
	en = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[20])))
	hP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[83])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, E)
	a = m.M
	if !(em <= hQ) {
		ak = 77
		al = em
		am = E
		an = 0
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto ad
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eq = 0
	er = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[20])))
	hS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[85])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, aj)
	a = m.M
	if !(eq <= hT) {
		ak = 1
		al = eq
		am = aj
		an = 0
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < es {
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = et
	if et != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto e
ai:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 != 0 {
		goto e
	}
	h2 = m.G1
	h3 = m.G3
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+58713)
	a = m.M
	goto e
ak:
	eS = 0
	goto al
}
func Fn5831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, fR, b, k, aB, cf, fS, fT, cg, bi, ch, fU, bj, fV, al, ci int32
	var cj, fW, fX, fY, bk, bl, ck, ae, fZ, f0, cl, cm, cn, f1, co, cp int32
	var q, cq, cr, af, f2, bm, bn, cs, bo, ct, cu, f3, bp, cv, bq, cw int32
	var cx, br, bs, z, cy, cz, cA, cB, cC, cD, cE, cF, cG, aC, cH, cI int32
	var bt, bu, cJ, bv, cK, bw, cL, bx, aD, A, by, am, t, u, f4, f5 int32
	var cM, f6, bz, cN, bA, cO, bB, cP, bC, cQ, v, aE, cR, cS, cT, aF int32
	var cU, cV, aG, bD, cW, f7, f8, f9, cX, cY, cZ, ga, gb, gc, c0, c1 int32
	var c2, c3, bE, bF, bG, c4, c5, bH, w, c6, gd, ge, c7, gf, gg, gh int32
	var B, c8, c9, gi, gj, aH, bI, da, db, dc, dd, an, de, df, ag, d int32
	var dg, dh, di, dj, dk, dl, dm, C, bJ, gk, gl, dn, do, dp, dq, gm int32
	var gn, gp, ao, bK, dr, aI, gq, gr, ah, ds, dt, ap, du, gs, gt, gu int32
	var dv, dw, dx, dy, gv, gw, gx, gy, e, aJ, dz, gz, gA, ai, bL, dA int32
	var dB, dC, gB, gC, gD, gE, gF, gG, gH, gI, dD, dE, gJ, D, aq, dF int32
	var dG, bM, dH, dI, gK, gL, gM, gN, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, ar, gO, bN, E, gP, d0, bO int32
	var d1, bP, d2, gQ, F, G, H, aK, d3, gR, gS, gT, gU, d4, gV, d5 int32
	var gW, gX, i, d6, d7, d8, d9, ea, eb, ec, gY, gZ, g0, g1, c, ed int32
	var ee, bQ, aL, ef, g2, g3, g4, g5, eg, g6, eh, g7, g8, I, ei, bR int32
	var ej, ek, el, x, em, g9, ha, hb, hc, en, hd, eo, he, hf, J, bS int32
	var bT, aj, ep, eq, as, er, es, et, hg, hh, hi, hj, eu, hk, ev, hl int32
	var hm, j, aM, ew, ex, ey, ez, hn, ho, hp, hq, y, eA, eB, bU, eC int32
	var eD, hr, hs, ht, at, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var K, L, N, aN, h, f, g, aO, hu, hv, hw, hx, hy, eP, eQ, eR int32
	var hz, bV, hA, l, eS, hB, hC, hD, hE, eT, eU, eV, eW, hF, hG, hH int32
	var hI, aP, aQ, aR, hJ, bW, hK, hL, au, O, P, Q, hM, eX, hN, hO int32
	var hP, eY, hQ, hR, eZ, hS, e0, e1, e2, e3, R, e4, e5, hT, hU, bX int32
	var bY, e6, e7, hV, aS, aT, av, bZ, b0, e8, e9, ak, fa, fb, aU, fc int32
	var fd, S, n, o, hW, r, fe, ff, fg, aw, fh, fi, hX, ax, hY, hZ int32
	var b1, h0, h1, h2, h3, fj, fk, fl, s, h4, h5, h6, h7, h8, b2, fm int32
	var fn, fo, h9, ia, fp, fq, ib, ic, id, ay, fr, fs, aV, aW, aX, aY int32
	var aZ, b3, b4, b5, b6, b7, ft, fu, fv, a0, a1, az, aA, b8, b9, ca int32
	var cb, cc, cd, ce, T, p, U, V, W, X, Y, a2, fw, fx, fy, fz int32
	var a3, fA, fB, a4, fC, fD, fE, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, fF, fG, Z, aa, ab, ac, bh, fH, fI, fJ, fK, fL, fM int32
	var fN, fO int32
	var ie, ig, fP, fQ int64
	var ih float64
	_, _, _, _, _, _, _, _, _, _, _ = gc, gp, gu, gM, gT, g4, hb, hi, ht, hP, id
	ad = 0
	fR = m.G0
	b = fR - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if cf&536870912 == ad {
		goto aD
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[86])))
	cg = m.Env.PySequence_Contains(m, l1, fT)
	a = m.M
	if 0 <= cg {
		goto aE
	}
	K = ad
	L = 2635
	N = 0
b:
	aN = 0
	T = aN
	p = K
	U = L
	V = N
	W = aN
	X = aN
	Y = aN
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a2 == 0 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		goto k
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fy {
		goto l
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fz
	if fz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a3 == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto m
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fB
	if fB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a4 == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	fE = m.G1
	Fn5516(m, fE+16878, U, fE+2659)
	a = m.M
	a5 = T
	a6 = V
	a7 = W
	a8 = X
	a9 = Y
	ba = 0
F:
	if a9 == 0 {
		Z = a5
		aa = a6
		ab = a7
		ac = a8
		bh = ba
		goto o
	}
	bb = a5
	bc = a6
	bd = a7
	be = a8
	bf = a9
	bg = ba
aF:
	fF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fF {
		Z = bb
		aa = bc
		ab = bd
		ac = be
		bh = bg
		goto o
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fG
	if fG != 0 {
		Z = bb
		aa = bc
		ab = bd
		ac = be
		bh = bg
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	Z = bb
	aa = bc
	ab = bd
	ac = be
	bh = bg
o:
	if ac == 0 {
		goto p
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fH {
		goto p
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fI
	if fI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if ab == 0 {
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fJ {
		goto q
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fK
	if fK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if Z == 0 {
		goto r
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fL {
		goto r
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fM
	if fM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if aa == 0 {
		goto s
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fN {
		goto s
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fO
	if fO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	m.G0 = b + 192
	return bh
t:
	T = b9
	p = ca
	U = cb
	V = cc
	W = cd
	X = ce
	Y = d
	goto c
d:
	b8 = 0
	b9 = b8
	ca = az
	cb = aA
	cc = b8
	cd = b8
	ce = ah
	goto t
g:
	T = r
	p = a0
	U = a1
	V = aw
	W = O
	X = P
	Y = Q
	goto c
G:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		a5 = b3
		a6 = b4
		a7 = b5
		a8 = b6
		a9 = b7
		ba = ft
		goto F
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	a5 = b3
	a6 = b4
	a7 = b5
	a8 = b6
	a9 = b7
	ba = fv
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	b3 = aV
	b4 = aW
	b5 = aX
	b6 = aY
	b7 = aZ
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hM = m.G5
	if l1 != hM {
		goto aG
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX + 14935
	hN = m.G4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, eX+104551, b+64)
	a = m.M
aH:
	e8 = 0
aI:
	e9 = 0
	T = e9
	p = e8
	U = 2652
	V = e9
	W = O
	X = P
	Y = Q
	goto c
e:
	O = au
	P = ah
	Q = d
	goto H
a:
	Fn5484(m, h)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	hu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5484(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	hv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5484(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	hw = m.G51
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = Fn5686(m, ar, hx)
	a = m.M
	if hy != 0 {
		goto aJ
	}
	aQ = 0
	aR = f
u:
	Fn5689(m, ar, F, H, G)
	a = m.M
	b9 = 0
	ca = aQ
	cb = aR
	cc = aO
	cd = g
	ce = ah
	goto t
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = m.G10
	ge = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[86])))
	if c6 == gd {
		goto aK
	}
	gf = m.G38
	if c6 != gf {
		goto aL
	}
aK:
	gg = Fn5674(m, l1, c7)
	a = m.M
	B = gg
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	c8 = 2636
	if B != 0 {
		goto aN
	}
	c9 = 0
	K = c9
	L = c8
	N = c9
	goto b
aD:
	ae = 0
	if cf&33554432 == ae {
		b3 = ae
		b4 = ae
		b5 = ae
		b6 = ae
		b7 = ae
		goto G
	}
	fZ = m.G37
	if aB == fZ {
		goto aO
	}
	f0 = m.G32
	if aB != f0 {
		goto aP
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cl + 1
aQ:
	cm = l1 + 12
	cn = l1 + 16
	f1 = m.G37
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == f1 {
		goto aR
	}
	cp = 1
	if cp <= co {
		goto aS
	}
aT:
	bE = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bF = bE
K:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
L:
	bH = 0
	aV = 0
	aW = bF
	aX = bH
	aY = bH
	aZ = bH
	goto h
aE:
	bi = 0
	if cg != 1 {
		O = bi
		P = bi
		Q = bi
		goto H
	}
	ch = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	bj = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[88])))
	fV = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bj, fV)
	a = m.M
	if al == 0 {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = al
	w = al
	goto I
aU:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto M
	}
	fW = m.G17
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cj, fX)
	a = m.M
	if fY != 0 {
		goto aW
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	K = bk
	L = 2636
	N = bk
	goto b
M:
	bl = Fn5519(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	if bl != 0 {
		w = bl
		goto I
	}
	ck = 0
	K = ck
	L = 2636
	N = ck
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	K = c2
	L = 2660
	N = c3
	goto b
O:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c1
	c2 = c1
	c3 = c0
	goto N
P:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cY
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 16938
	ga = m.G14
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, cZ+50000, b)
	a = m.M
	c2 = cY
	c3 = cX
	goto N
Q:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == bD {
		bF = aG
		goto K
	}
	f7 = m.G27
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = Fn5540(m, cW, f8)
	a = m.M
	if f9 != 0 {
		goto aX
	}
	K = bD
	L = 2659
	N = aG
	goto b
R:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cG == 0 {
		cX = z
		goto P
	}
	aC = Fn5831(m, cG, z)
	a = m.M
	if aC == 0 {
		c0 = z
		goto O
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto aY
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto aZ
	}
	bt = 0
	bu = z
S:
	bv = z
	bw = cE
	bx = aC
	A = bt
	am = bu
	cJ = bv
	cK = bw
	cL = bx
	aD = A
	by = am
v:
	switch aD {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	t = cK
	u = by
T:
	if cD == 0 {
		goto a2
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	f5 = m.G37
	cM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if f4 != f5 {
		goto a3
	}
	if t < cM {
		goto a4
	}
	bE = u
	goto J
w:
	z = br
	cy = l1
	cz = cm
	cA = 0
	cB = l1 + 8
	cC = l1 + 4
	cD = bs
	cE = 1
	cF = cn
	goto R
U:
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cw + cx
	br = bq
	bs = cx
	goto w
aR:
	cu = 1
	if co < cu {
		goto aT
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	bp = *(*int32)(unsafe.Add(a, uint32(f3)))
	cv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cv {
		br = bp
		bs = cu
		goto w
	}
	bq = bp
	cw = cv
	goto U
aS:
	bo = *(*int32)(unsafe.Add(a, uint32(cn)))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ct < 1073741824 {
		bq = bo
		cw = ct
		goto U
	}
	br = bo
	bs = cp
	goto w
aP:
	q = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	cq = 0
	cr = 2659
	if q == 0 {
		K = cq
		L = cr
		N = 0
		goto b
	}
	af = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(f2)+112))
	if bm == af {
		T = af
		p = cq
		U = cr
		V = af
		W = af
		X = af
		Y = af
		goto c
	}
	bn = 0
	cs = m.T0[bm].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if cs == bn {
		aG = bn
		goto Q
	}
	z = cs
	cy = q
	cz = q + 12
	cA = bm
	cB = q + 8
	cC = q + 4
	cD = bn
	cE = -1
	cF = q + 16
	goto R
aY:
	bt = 1
	bu = ad
	goto S
aZ:
	bt = 2
	bu = z
	goto S
a1:
	A = 2
	am = cJ
	aD = A
	by = am
	goto v
a0:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	A = 1
	aD = A
	goto v
a5:
	bv = v
	bw = aE
	bx = aF
	A = 0
	am = v
	cJ = bv
	cK = bw
	cL = bx
	aD = A
	by = am
	goto v
V:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cT == 0 {
		cX = v
		goto P
	}
	aF = Fn5831(m, cT, v)
	a = m.M
	if aF == 0 {
		c0 = v
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cU {
		t = aE
		u = v
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	if cV != 0 {
		t = aE
		u = v
		goto T
	}
	goto a5
a2:
	cQ = m.T0[cA].(func(*base.Module, int32) int32)(m, cy)
	a = m.M
	if cQ != 0 {
		v = cQ
		aE = t
		goto V
	}
	aG = u
	goto Q
x:
	v = bC
	aE = t + 1
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cP + 1
	bC = bB
	goto x
a3:
	if t < cM {
		goto a6
	}
	bE = u
	goto J
a4:
	f6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bz = *(*int32)(unsafe.Add(a, uint32(f6+t<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cN < 1073741824 {
		bB = bz
		cP = cN
		goto X
	}
	bC = bz
	goto x
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(cF+t<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cO {
		bC = bA
		goto x
	}
	bB = bA
	cP = cO
	goto X
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	bF = aG
	goto K
aL:
	gh = m.Env.PyObject_GetItem(m, l1, c7)
	a = m.M
	B = gh
	goto aM
aN:
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gj = m.G22
	if gi == gj {
		goto a7
	}
	an = w
	de = b + 172
	df = -2147483647
	ag = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	d = Fn5509(m, an, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if ag == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto Z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	if d == C {
		T = C
		p = dk
		U = c8
		V = C
		W = C
		X = C
		Y = C
		goto c
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+87)))
	if gl&16 != 0 {
		goto a9
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do < 1073741824 {
		dQ = do
		dR = bJ
		goto aa
	}
	dW = 0
	dX = bJ
	dY = dn
ba:
	dZ = 0
	bb = dZ
	bc = dZ
	bd = dW
	be = dX
	bf = d
	bg = dY
	goto aF
a7:
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = da + 1
bb:
	db = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < db {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = db + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	an = aH
	de = b + 168
	df = 2
	ag = bI
	goto a8
bd:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bN = gO
be:
	E = *(*int32)(unsafe.Add(a, uint32(bN)))
	if E == 0 {
		goto bf
	}
	gP = m.G5
	if E != gP {
		goto bg
	}
bf:
	d0 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if d0 != 0 {
		bN = d0
		goto be
	}
	bO = 0
	F = bO
	G = bO
	H = bO
bh:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aK != 0 {
		goto bi
	}
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 44986
	gR = m.G14
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, d3+50000, b+96)
	a = m.M
	d7 = 2644
bj:
	d8 = 0
	h = d8
	f = d7
	g = d8
	goto a
ac:
	dW = dT
	dX = dU
	dY = dV
	goto ba
aa:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = dQ + 1
	dT = 0
	dU = dR
	dV = dS
	goto ac
a9:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dp != 0 {
		goto bk
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq + 16943
	gm = m.G14
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dq+50000, b+16)
	a = m.M
	dr = 0
bl:
	aI = 0
	b9 = aI
	ca = dr
	cb = 2639
	cc = aI
	cd = aI
	ce = aI
	goto t
bm:
	gq = m.G11
	gr = m.G12
	if bK == 1 {
		goto bn
	}
	ah = gq
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds + 1
bp:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap != 0 {
		goto br
	}
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du + 16943
	gs = m.G14
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, du+50000, b+32)
	a = m.M
	az = ao
	aA = 2640
	goto d
bk:
	ao = 0
	bK = m.Env.PySequence_Contains(m, dp, d)
	a = m.M
	if ao <= bK {
		goto bm
	}
	dr = ao
	goto bl
bn:
	ah = gr
	goto bo
br:
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto ad
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto ad
	}
	gv = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, ap, d)
	a = m.M
	e = gv
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	aJ = 2640
	if e == 0 {
		az = ao
		aA = aJ
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G24
	gA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[89])))
	if dz != gz {
		goto bs
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL&1 == 0 {
		goto bt
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	aq = ai
bv:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bM
	dH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dH != 0 {
		goto bw
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI + 16943
	gK = m.G14
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, dI+50000, b+48)
	a = m.M
	az = bM
	aA = aJ
	goto d
ad:
	if dw == 0 {
		goto bx
	}
	gw = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if gw != 0 {
		gx = Fn5520(m, ap, d)
		a = m.M
		e = gx
		goto ae
	}
bx:
	gy = Fn5521(m, ap, d)
	a = m.M
	e = gy
	goto ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D == 0 {
		az = ao
		aA = aJ
		goto d
	}
	aq = D
	goto bv
by:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bz
	}
	dE = dD
bA:
	gJ = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	D = gJ
	goto f
bs:
	gG = m.G23
	if dz != gG {
		goto bB
	}
	ih = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gH = m.Env.PyFloat_FromDouble(m, base.F64_add(ih, float64(1)))
	a = m.M
	D = gH
	goto f
bt:
	dB = bL & 2
	dC = int32(uint32(bL) >> 3)
	if dC == 1 {
		goto by
	}
	if dC != 2 {
		goto bC
	}
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fP = ie<<30 | ig
	if dB != 0 {
		goto bD
	}
	fQ = fP
bE:
	gB = m.Env.PyLong_FromLongLong(m, fQ+1)
	a = m.M
	D = gB
	goto f
bC:
	gC = m.G24
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	D = gF
	goto f
bD:
	fQ = 0 - fP
	goto bE
bB:
	gI = m.Env.PyNumber_InPlaceAdd(m, e, ai)
	a = m.M
	D = gI
	goto f
bz:
	dE = 0 - dD
	goto bA
bw:
	gN = m.Env.PyObject_SetItem(m, dH, d, aq)
	a = m.M
	if gN < 0 {
		az = bM
		aA = aJ
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto ag
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dK
	if dK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if bK != 1 {
		goto bd
	}
	dN = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.G12
	if 1073741824 <= dO {
		dT = 0
		dU = dP
		dV = dN
		goto ac
	}
	dQ = dO
	dR = dP
	goto aa
bg:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
bF:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d2 + 1
bG:
	gQ = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = bP
	G = gQ
	H = E
	goto bh
bH:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+52))
	eb = *(*int32)(unsafe.Add(a, uint32(d9)+56))
	if eb == 0 {
		goto ai
	}
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ec == 0 {
		goto ai
	}
	gY = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	c = gY
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	if c != 0 {
		goto bI
	}
	h = i
	f = d6
	g = 0
	goto a
bi:
	gU = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[90])))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if d5 == 0 {
		goto bJ
	}
	gW = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, aK, d4)
	a = m.M
	i = gW
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	d6 = 2644
	if i != 0 {
		goto bH
	}
	d7 = d6
	goto bj
bJ:
	gX = m.Env.PyObject_GetAttr(m, aK, d4)
	a = m.M
	i = gX
	goto bK
ai:
	if ea == 0 {
		goto bL
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	if gZ != 0 {
		g0 = Fn5520(m, i, d)
		a = m.M
		c = g0
		goto aj
	}
bL:
	g1 = Fn5521(m, i, d)
	a = m.M
	c = g1
	goto aj
bI:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto ak
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aL == 0 {
		ef = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = ef + 44986
		g2 = m.G14
		g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
		g4 = m.Env.PyErr_Format(m, g3, ef+50000, b+112)
		a = m.M
		h = bQ
		f = 2645
		g = c
		goto a
	}
	g5 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[91])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if eh == 0 {
		goto bM
	}
	g7 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, aL, eg)
	a = m.M
	I = g7
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	ei = 2645
	bR = 0
	if I == bR {
		h = bR
		f = ei
		g = c
		goto a
	}
	ej = m.Env.PySequence_Contains(m, I, c)
	a = m.M
	if ej < 0 {
		h = bR
		f = ei
		g = c
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto al
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ej != 1 {
		goto bO
	}
	if x != 0 {
		goto bP
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = em + 44986
	g9 = m.G14
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, em+50000, b+128)
	a = m.M
	h = 0
	f = 2646
	g = c
	goto a
bM:
	g8 = m.Env.PyObject_GetAttr(m, aL, eg)
	a = m.M
	I = g8
	goto bN
bO:
	if x != 0 {
		goto bQ
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = et + 44986
	hg = m.G14
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, et+50000, b+144)
	a = m.M
	h = 0
	f = 2647
	g = c
	goto a
bP:
	hc = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[91])))
	hd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if eo == 0 {
		goto bR
	}
	he = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, x, en)
	a = m.M
	J = he
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	bS = 2646
	bT = 0
	if J == bT {
		h = bT
		f = bS
		g = c
		goto a
	}
	aj = Fn5504(m, J, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	if aj == 0 {
		h = bT
		f = bS
		g = c
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	Fn5551(m, aj, as, as, as)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto an
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	h = as
	f = bS
	g = c
	goto a
bR:
	hf = m.Env.PyObject_GetAttr(m, x, en)
	a = m.M
	J = hf
	goto bS
bQ:
	hj = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[92])))
	hk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if ev == 0 {
		goto bT
	}
	hl = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, x, eu)
	a = m.M
	j = hl
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	aM = 2647
	if j != 0 {
		goto bV
	}
	h = 0
	f = aM
	g = c
	goto a
bT:
	hm = m.Env.PyObject_GetAttr(m, x, eu)
	a = m.M
	j = hm
	goto bU
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+52))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+56))
	if ey == 0 {
		goto ao
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ez == 0 {
		goto ao
	}
	hn = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, j, c)
	a = m.M
	y = hn
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	if y == 0 {
		h = j
		f = aM
		g = c
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	eC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eC != 0 {
		goto bW
	}
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eD + 16938
	hr = m.G14
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, eD+50000, b+160)
	a = m.M
	h = bU
	f = aM
	g = c
	goto a
ao:
	if ex == 0 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if ho != 0 {
		hp = Fn5520(m, j, c)
		a = m.M
		y = hp
		goto ap
	}
bX:
	hq = Fn5521(m, j, c)
	a = m.M
	y = hq
	goto ap
bW:
	at = Fn5831(m, eC, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	if at == 0 {
		h = bU
		f = aM
		g = c
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto ar
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto as
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eI
	if F == eI {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	eL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eL {
		goto A
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eM
	if eM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	if G == 0 {
		au = c
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		au = c
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		au = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	au = c
	goto e
bY:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn5484(m, hJ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bW
	hK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5484(m, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW
	hL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5484(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bW
	Fn5689(m, ar, F, H, G)
	a = m.M
	au = g
	goto e
aJ:
	eP = m.G1
	Fn5516(m, eP+16878, f, eP+2659)
	a = m.M
	Fn5668(m, ar, b+188, b+180, b+184)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	eR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hz
	bV = 0
	hA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[94])))
	l = m.Env.PyObject_VectorcallMethod(m, hA, b+168, int32(-2147483646), bV)
	a = m.M
	Fn5484(m, d)
	a = m.M
	eS = 2649
	if l == bV {
		aQ = bV
		aR = eS
		goto u
	}
	hB = m.G12
	if l == hB {
		goto at
	}
	hC = m.G11
	if l == hC {
		goto at
	}
	hD = m.G5
	if l != hD {
		goto b0
	}
at:
	hE = m.G12
	eU = base.B2i32(l == hE)
b1:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	if eU != 0 {
		goto bY
	}
	hF = m.Env.PyThreadState_Get(m)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5541(m, hF, hG, hH, hI)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = aP
	aR = 2650
	goto u
b0:
	eT = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto b1
	}
	aQ = l
	aR = eS
	goto u
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aU == 0 {
		goto B
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	n = S
	o = S
aw:
	hW = Fn5673(m, ak, fb, b+176, b+180, b+188, fa)
	a = m.M
	switch hW + 1 {
	case 0:
		T = n
		p = S
		U = 2652
		V = o
		W = O
		X = P
		Y = Q
		goto c
	case 1:
		goto b2
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == 0 {
		goto C
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		goto C
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fg
	aw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o == fg {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		goto D
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hX = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[95])))
	hY = m.G5
	if ax != hY {
		goto b3
	}
	hZ = m.G5
	if r != hZ {
		goto i
	}
E:
	h9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+87)))
	if ia&2 != 0 {
		n = r
		o = aw
		goto aw
	}
b4:
	fp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fp != 0 {
		goto b5
	}
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fq + 16938
	ib = m.G14
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fq+50000, b+80)
	a = m.M
	a0 = S
	a1 = 2657
	goto g
ax:
	ak = R
	fa = 0
	fb = e3
	goto av
aG:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hQ = m.G10
	hR = m.G1
	if eY == hQ {
		goto b6
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[96])))
	hS = m.G38
	if eY != hS {
		goto b7
	}
b6:
	e0 = m.Env.PyDict_Size(m, l1)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e1 {
		av = l1
		bZ = 1
		b0 = e0
		goto ay
	}
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e1 + e2
	av = l1
	bZ = e2
	b0 = e0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = av
	if av != 0 {
		ak = av
		fa = bZ
		fb = b0
		goto av
	}
	goto aH
b7:
	if eZ == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	e3 = 0
	R = m.Env.PyObject_VectorcallMethod(m, eZ, b+168, int32(-2147483647), e3)
	a = m.M
	if R != 0 {
		goto b9
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	e8 = e4
	goto aI
j:
	av = aS
	bZ = aT
	b0 = 0
	goto ay
b8:
	hV = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	aS = hV
	aT = 0
	goto j
b9:
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hT = m.G32
	if e5 == hT {
		goto ax
	}
	hU = m.G37
	if e5 == hU {
		goto ax
	}
	bX = m.Env.PyObject_GetIter(m, R)
	a = m.M
	bY = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		aS = bX
		aT = bY
		goto j
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		aS = bX
		aT = bY
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aS = bX
	aT = bY
	goto j
az:
	if fo == 0 {
		goto b4
	}
	goto E
i:
	fl = 2653
	s = m.Env.PyObject_RichCompare(m, r, ax, int32(2))
	a = m.M
	if s == 0 {
		a0 = S
		a1 = fl
		goto g
	}
	h4 = m.G12
	if s == h4 {
		goto aA
	}
	h5 = m.G11
	if s == h5 {
		goto aA
	}
	h6 = m.G5
	if s != h6 {
		goto ca
	}
aA:
	h7 = m.G12
	b2 = base.B2i32(s == h7)
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if 0 <= b2 {
		fo = b2
		goto az
	}
	a0 = 0
	a1 = fl
	goto g
b2:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fj {
		aV = n
		aW = o
		aX = O
		aY = P
		aZ = Q
		goto h
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fk
	if fk != 0 {
		aV = n
		aW = o
		aX = O
		aY = P
		aZ = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aV = n
	aW = o
	aX = O
	aY = P
	aZ = Q
	goto h
b3:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G23
	if b1 == h0 {
		goto i
	}
	h1 = m.G24
	if b1 != h1 {
		goto cc
	}
	if r == ax {
		goto E
	}
	goto i
cc:
	h2 = m.G25
	if b1 != h2 {
		goto i
	}
	if r == ax {
		goto E
	}
	h3 = m.Env.PyUnicode_Equal(m, r, ax)
	a = m.M
	fo = base.B2i32(h3 != 0)
	goto az
ca:
	h8 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b2 = h8
	goto cb
b5:
	ay = Fn5831(m, fp, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	if ay == 0 {
		a0 = S
		a1 = 2657
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	n = r
	o = aw
	goto aw
}
func Fn5837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e2, b, bn, e3, ap, bo, aS, bp, aT, bq, e4, e5, aU, br, aV, bs int32
	var aq, e6, e7, e8, e9, fa, bt, aW, aX, bu, fb, bv, bw, aY, S, T int32
	var fc, fd, fe, ff, bx, fg, p, ae, q, by, aZ, bz, fh, a0, fi, af int32
	var bA, bB, fj, fk, fl, bC, a1, C, fm, fn, ar, as, bD, bE, bF, bG int32
	var U, ag, bH, bI, c, bJ, bK, bL, bM, bN, a2, bO, a3, fo, fp, fq int32
	var bP, e, d, bQ, bR, fr, fs, bS, ft, bT, fu, fv, fw, fx, fy, g int32
	var bU, bV, V, fz, a4, H, fA, bW, a5, bX, a6, bY, fB, D, h, i int32
	var fC, bZ, fD, b0, fE, fF, w, b1, b2, b3, b4, fG, fH, fI, fJ, f int32
	var at, b5, b6, b7, b8, b9, ca, cb, cc, fK, cd, ce, fL, a7, fM, ah int32
	var cf, cg, fN, fO, fP, ch, a8, ci, cj, au, ck, cl, cm, cn, co, cp int32
	var cq, cr, fQ, cs, fR, ct, fS, fT, j, z, fU, cu, fV, fW, fX, cv int32
	var fY, fZ, cw, f0, cx, cy, cz, cA, I, cB, f1, f2, a9, ba, cC, cD int32
	var f3, av, aw, ai, bb, bc, bd, cE, cF, cG, cH, cI, ax, cJ, cK, be int32
	var r, s, f4, J, cL, cM, cN, aj, cO, cP, cQ, cR, cS, f5, f6, W int32
	var X, cT, cU, cV, cW, bf, cX, cY, cZ, c0, c1, c2, c3, f7, c4, ak int32
	var f8, c5, f9, ga, c6, c7, c8, c9, da, db, E, gb, dc, gc, dd, gd int32
	var ge, x, ay, de, df, dg, dh, gf, gg, gh, gi, K, di, dj, gj, gk int32
	var az, bg, dk, dl, dm, dn, al, Y, do, dp, Z, dq, dr, ds, dt, du int32
	var dv, dw, gl, gm, am, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, t, u, v, aA, dL, dM, A, F, B, dN, aB, dO, dP int32
	var dQ, dR, dS, aC, dT, dU, dV, aD, dW, dX, dY, dZ, gn, L, G, gp int32
	var d0, gq, gr, gs, gt, gu, bh, d1, bi, d2, gv, d3, bj, d4, gw, gx int32
	var bk, d5, d6, d7, gy, gz, y, d8, d9, ea, gA, gB, gC, gD, eb, ec int32
	var ed, ee, gE, gF, gG, gH, bl, N, ef, aE, eg, eh, ei, ej, ek, el int32
	var aF, em, en, eo, aG, ep, eq, er, aH, es, et, eu, aI, ev, ew, ex int32
	var ey, ez, eA, eB, bm, k, l, n, o, aJ, eC, eD, O, P, Q, R int32
	var aK, eE, eF, aL, eG, eH, aM, eI, eJ, eK, aa, ab, ac, ad, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, aN, eT, eU, aO, eV, eW, an, aP, gI, gJ int32
	var gK, aQ, eX, eY, aR, eZ, e0, e1, ao int32
	var gL int64
	_, _, _ = e8, fX, gK
	e2 = m.G0
	b = e2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bn = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	gL = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gL
	if l3 == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto h
	}
	if ap == 0 {
		goto Y
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto Z
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 14037
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 21106
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aq+104387, b+16)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eZ {
		goto n
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e0
	if e0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	e1 = m.G1
	Fn5516(m, e1+13997, 2706, e1+2659)
	a = m.M
	ao = 0
j:
	m.G0 = b + 128
	return ao
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eX {
		goto i
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eY
	if eY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 14037
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 21106
	gI = m.G13
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, aP+104387, b+48)
	a = m.M
	goto h
aM:
	an = S + 2
	goto f
aN:
	an = S + 3
	goto f
k:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	q = m.Env.PySet_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto aO
	}
	by = 0
	O = by
	P = ae
	Q = by
	R = 2707
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto o
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	eK = m.G1
	Fn5516(m, eK+13997, R, eK+2659)
	a = m.M
	aa = 0
	ab = O
	ac = P
	ad = Q
aa:
	if q == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto r
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if ac == 0 {
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eN {
		goto s
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eO
	if eO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if ab == 0 {
		goto t
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto t
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aN == 0 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto v
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		ao = aa
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		ao = aa
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		ao = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ao = aa
	goto j
ab:
	bt = (2 - l2) & 3
	if bt == 0 {
		aY = l2
		goto aP
	}
	aW = l2
	aX = b + 96 + l2<<2
	bu = bt
aQ:
	fb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fb == 0 {
		an = aW
		goto f
	}
	bv = aW + 1
	bw = bu + -1
	if bw != 0 {
		aW = bv
		aX = aX + 4
		bu = bw
		goto aQ
	}
	aY = bv
aP:
	if uint32(l2+1) < 3 {
		goto k
	}
	S = aY
	T = b + 96 + aY<<2
aR:
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if fc == 0 {
		an = S
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fd != 0 {
		goto aS
	}
	an = S + 1
	goto f
aJ:
	e9 = m.G1
	fa = Fn5653(m, l3, bo, b+80, b+96, l2, ap, e9+14037)
	a = m.M
	if fa < 0 {
		goto h
	}
	goto ab
Y:
	if l2 != 2 {
		goto aL
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bs {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bs + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	goto k
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	e4 = m.G1
	e5 = Fn5653(m, l3, bo, b+80, b+96, l2, ap, e4+14037)
	a = m.M
	if e5 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ab
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	goto Z
aS:
	fe = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fe == 0 {
		goto aM
	}
	ff = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if ff == 0 {
		goto aN
	}
	bx = S + 4
	if bx != 2 {
		S = bx
		T = T + 16
		goto aR
	}
	goto k
aO:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	bz = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[87])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[99])))
	fi = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a0, fi)
	a = m.M
	if af == aZ {
		goto aX
	}
	bA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	C = af
aZ:
	fm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fn = m.G22
	if fm == fn {
		goto a0
	}
	U = 0
	ag = C
	bH = b + 84
	bI = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	c = Fn5509(m, ag, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if U == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bM {
		goto ac
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN
	if bN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c != 0 {
		goto a2
	}
	a2 = bL
ad:
	bO = 0
	k = bO
	l = bO
	n = a2
	o = 2708
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	O = k
	P = l
	Q = n
	R = o
	goto d
a2:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	fo = m.G5
	fp = m.G11
	fq = m.G12
	bP = base.B2i32(c == fq)
	e = a3
	d = a3
b:
	if bP|(base.B2i32(c == fp)|base.B2i32(c == fo)) != 0 {
		bR = bP
		goto ae
	}
	bQ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bQ {
		bR = bQ
		goto ae
	}
	k = e
	l = c
	n = d
	o = 2709
	goto a
aX:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto af
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, bB, fk)
	a = m.M
	if fl != 0 {
		goto a3
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	a2 = bC
	goto ad
af:
	a1 = Fn5519(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	if a1 != 0 {
		C = a1
		goto aZ
	}
	a2 = 0
	goto ad
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a0:
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD + 1
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto ag
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	U = ar
	ag = as
	bH = b + 80
	bI = 2
	goto a1
ae:
	if bR == 0 {
		goto a6
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G37
	if fr != fs {
		goto a7
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bS <= ft>>1 {
		goto a8
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	fu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+bT<<2)))
	g = fv
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto a9
	}
	O = e
	P = c
	Q = d
	R = 2710
	goto d
x:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = g
	d = bm
	goto b
g:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == dN {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	if F == dQ {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == 0 {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD == dV {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(V)+88))
	gn = m.G51
	if dZ == dY {
		N = B
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gn)))
	if L == G {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if d0&67108864 == 0 {
		goto ba
	}
	gq = Fn5692(m, L, G)
	a = m.M
	bk = gq
ai:
	if bk == 0 {
		N = B
		goto e
	}
C:
	d5 = m.G1
	Fn5516(m, d5+13997, B, d5+2659)
	a = m.M
	Fn5668(m, V, b+116, b+120, b+124)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + 1
bb:
	d7 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	y = m.Env.PyObject_VectorcallMethod(m, gz, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto aj
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	ea = 2718
	if y == 0 {
		N = ea
		goto e
	}
	gA = m.G12
	if y == gA {
		goto ak
	}
	gB = m.G11
	if y == gB {
		goto ak
	}
	gC = m.G5
	if y != gC {
		goto bc
	}
ak:
	gD = m.G12
	ec = base.B2i32(y == gD)
bd:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto al
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if ec != 0 {
		goto be
	}
	gE = m.Env.PyThreadState_Get(m)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5541(m, gE, gF, gG, gH)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	N = 2719
e:
	ef = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = D
	if aE == 0 {
		goto D
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	k = g
	l = c
	n = A
	o = N
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		A = t
		F = u
		B = v
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		A = t
		F = u
		B = v
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		A = t
		F = u
		B = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	A = t
	F = u
	B = v
	goto g
am:
	gb = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[92])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dd == 0 {
		goto bf
	}
	gd = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, p, dc)
	a = m.M
	x = gd
bg:
	ay = 2716
	if x != 0 {
		goto bh
	}
	t = f
	u = at
	v = ay
	goto c
a6:
	cq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cq
	if cq != 0 {
		goto bi
	}
	O = e
	P = c
	Q = d
	R = 2721
	goto d
a7:
	fy = Fn5838(m, c)
	a = m.M
	g = fy
	goto ah
a8:
	fw = m.G1
	fx = Fn5776(m, fw+839180, c)
	a = m.M
	g = fx
	goto ah
a9:
	if e == 0 {
		goto G
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(V)+92))
	a4 = fz
bj:
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	if H == 0 {
		goto bk
	}
	fA = m.G5
	if H != fA {
		goto bl
	}
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bW != 0 {
		a4 = bW
		goto bj
	}
	a5 = 0
	D = a5
	h = a5
	i = a5
bm:
	fC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[90])))
	fD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if b0 == 0 {
		goto bn
	}
	fE = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	w = fE
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	if w != 0 {
		goto bp
	}
	A = d
	F = 0
	B = 2712
	goto g
bl:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
bq:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
br:
	fB = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	D = H
	h = a6
	i = fB
	goto bm
bn:
	fF = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	w = fF
	goto bo
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto an
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto an
	}
	fG = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, w, g)
	a = m.M
	f = fG
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	at = 0
	if f != 0 {
		goto bs
	}
	t = d
	u = at
	v = 2712
	goto c
an:
	if b2 == 0 {
		goto bt
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if fH != 0 {
		fI = Fn5520(m, w, g)
		a = m.M
		f = fI
		goto ao
	}
bt:
	fJ = Fn5521(m, w, g)
	a = m.M
	f = fJ
	goto ao
bs:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto ap
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if d == b7 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ca = m.Env.PySet_Contains(m, q, f)
	a = m.M
	if -1 < ca {
		cc = ca
		goto aq
	}
	cb = Fn5839(m, q, f)
	a = m.M
	if 0 <= cb {
		cc = cb
		goto aq
	}
	t = f
	u = 0
	v = 2713
	goto c
aq:
	if cc == 1 {
		goto bu
	}
	fK = m.Env.PySet_Add(m, q, f)
	a = m.M
	if fK != -1 {
		goto bv
	}
	t = f
	u = at
	v = 2715
	goto c
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(V)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = D
	if au == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		e = g
		d = f
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		e = g
		d = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		e = g
		d = f
		goto b
	}
	bm = f
	goto x
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
bw:
	ce = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[99])))
	fM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a7, fM)
	a = m.M
	if ah == 0 {
		goto bx
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	E = ah
	goto am
bx:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto ar
	}
	fN = m.G17
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cg, fO)
	a = m.M
	if fP != 0 {
		goto bz
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = ch
bA:
	t = f
	u = ci
	v = 2716
	goto c
ar:
	a8 = Fn5519(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	if a8 != 0 {
		E = a8
		goto am
	}
	ci = at
	goto bA
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bi:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	fQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[92])))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if ct == cr {
		goto bB
	}
	fS = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, p, cs)
	a = m.M
	j = fS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	z = 2721
	if j == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	fU = m.G5
	if j != fU {
		goto bD
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu + 14935
	fV = m.G4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, cu+104551, b)
	a = m.M
	k = e
	l = c
	n = d
	o = z
	goto a
bB:
	fT = m.Env.PyObject_GetAttr(m, p, cs)
	a = m.M
	j = fT
	goto bC
bD:
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fY = m.G10
	fZ = m.G1
	if cv == fY {
		goto bE
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[96])))
	f0 = m.G38
	if cv != f0 {
		goto bF
	}
bE:
	cx = m.Env.PyDict_Size(m, j)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy <= 1073741823 {
		goto bG
	}
	ai = j
	bb = 1
	bc = cx
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	if ai == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	bd = ai
	cE = bb
	cF = bc
bH:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto at
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == cI {
		goto K
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	r = be
	s = be
au:
	f4 = Fn5673(m, bd, cF, b+108, b+112, b+116, cE)
	a = m.M
	switch f4 + 1 {
	case 0:
		W = r
		X = s
		goto av
	case 1:
		goto bI
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == cN {
		goto M
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cQ = m.Env.PySet_Contains(m, q, J)
	a = m.M
	if -1 < cQ {
		cS = cQ
		goto aw
	}
	cR = Fn5839(m, q, J)
	a = m.M
	if 0 <= cR {
		cS = cR
		goto aw
	}
	W = aj
	X = J
av:
	if X == 0 {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if W == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	k = e
	l = c
	n = d
	o = z
	goto a
ax:
	bd = I
	cE = 0
	cF = cA
	goto bH
bF:
	if cw == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	cA = 0
	I = m.Env.PyObject_VectorcallMethod(m, cw, b+80, int32(-2147483647), cA)
	a = m.M
	if I != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	k = e
	l = c
	n = d
	o = z
	goto a
bG:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy + cz
	ai = j
	bb = cz
	bc = cx
	goto as
l:
	ai = av
	bb = aw
	bc = 0
	goto as
bJ:
	f3 = m.Env.PyObject_GetIter(m, j)
	a = m.M
	av = f3
	aw = 0
	goto l
bK:
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f1 = m.G32
	if cB == f1 {
		goto ax
	}
	f2 = m.G37
	if cB == f2 {
		goto ax
	}
	a9 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	ba = 0
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		av = a9
		aw = ba
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		av = a9
		aw = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	av = a9
	aw = ba
	goto l
bI:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cX {
		goto ay
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY
	if cY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ay:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cZ
	if s == cZ {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[92])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+76))
	if c5 == 0 {
		goto bL
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, p, c4, ak)
	a = m.M
	c6 = f9
bM:
	if c6 < 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		aa = c9
		ab = e
		ac = c
		ad = d
		goto aa
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	aa = db
	ab = e
	ac = c
	ad = d
	goto aa
bN:
	W = aj
	X = J
	goto av
aw:
	if cS != 1 {
		r = aj
		s = J
		goto au
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f6 = m.Env.PyDict_SetItem(m, f5, J, aj)
	a = m.M
	if f6 == 0 {
		r = aj
		s = J
		goto au
	}
	goto bN
bL:
	ga = m.Env.PyObject_SetAttr(m, p, c4, ak)
	a = m.M
	c6 = ga
	goto bM
bf:
	ge = m.Env.PyObject_GetAttr(m, p, dc)
	a = m.M
	x = ge
	goto bg
bh:
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if dg == 0 {
		goto aA
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dh == 0 {
		goto aA
	}
	gf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, x, f)
	a = m.M
	K = gf
aB:
	if K != 0 {
		goto bO
	}
	t = f
	u = x
	v = ay
	goto c
aA:
	if df == 0 {
		goto bP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if gg != 0 {
		gh = Fn5520(m, x, f)
		a = m.M
		K = gh
		goto aB
	}
bP:
	gi = Fn5521(m, x, f)
	a = m.M
	K = gi
	goto aB
bO:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto aC
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	gj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gk = m.G22
	if gj == gk {
		goto bQ
	}
	al = E
	Y = 0
	do = -2147483647
	dp = b + 84
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = Fn5509(m, al, dp, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	if Y == 0 {
		goto Q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		goto Q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto aD
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto aE
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	if Z != 0 {
		goto bS
	}
	t = f
	u = dw
	v = ay
	goto c
bQ:
	az = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dk + 1
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dl + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto aF
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	al = az
	Y = bg
	do = 2
	dp = b + 80
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	am = m.Env.PyObject_VectorcallMethod(m, gm, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto aG
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto aH
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA
	if dA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	if am == 0 {
		t = f
		u = dB
		v = ay
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto aI
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aI:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if h == dE {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if D == 0 {
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if i == 0 {
		e = g
		d = f
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		e = g
		d = f
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		e = g
		d = f
		goto b
	}
	bm = f
	goto x
be:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto T
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
T:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == eo {
		goto U
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ep {
		goto U
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eq
	if eq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = er
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == er {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = D
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	if aI == ev {
		goto W
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	if h == 0 {
		goto X
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if i == 0 {
		e = g
		d = A
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		e = g
		d = A
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		e = g
		d = A
		goto b
	}
	bm = A
	goto x
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if -1 < gs {
		goto m
	}
	if -1 < d0 {
		goto m
	}
	gt = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gt&1073741824 == 0 {
		goto m
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gu&64 == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bh == 0 {
		goto bV
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if d1 < 1 {
		N = B
		goto e
	}
	bi = bh + 16
	d2 = d1
bW:
	gv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gv == G {
		goto C
	}
	d3 = d2 + -1
	if d3 == 0 {
		N = B
		goto e
	}
	bi = bi + 4
	d2 = d3
	goto bW
m:
	gx = m.Env.PyErr_GivenExceptionMatches(m, L, G)
	a = m.M
	bk = gx
	goto ai
bV:
	bj = L
bX:
	if bj == 0 {
		goto bY
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if d4 != G {
		bj = d4
		goto bX
	}
	goto C
bY:
	gw = m.G19
	bk = base.B2i32(G == gw)
	goto ai
bc:
	eb = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eb < 0 {
		N = ea
		goto e
	}
	ec = eb
	goto bd
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, fN, b, p, bH, bI, q, bJ, bK, fO, ba, bb, bL, bM, bN, fP int32
	var fQ, E, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aN, bY, aO, fR int32
	var fS, fT, e, az, bZ, fU, b0, fV, fW, fX, X, b1, Y, b2, b3, v int32
	var bc, fY, b4, bd, be, fZ, f0, b5, f1, f2, f3, f4, b6, aP, b7, b8 int32
	var b9, ca, cb, cc, f5, cd, f6, ce, f7, f8, F, cf, bf, f9, cg, ga int32
	var ch, gb, gc, t, aA, ci, cj, gd, ge, gf, gg, ck, cl, an, cm, cn int32
	var co, cp, bg, gh, gi, aQ, cq, cr, cs, ct, u, gj, gk, gl, k, gm int32
	var bh, cu, gn, gp, bi, cv, gq, cw, gr, cx, gs, gt, G, cy, bj, gu int32
	var cz, gv, cA, gw, gx, l, cB, cC, cD, gy, cE, gz, gA, gB, cF, gC int32
	var gD, cG, gE, cH, cI, cJ, cK, Z, cL, cM, gF, gG, bk, bl, cN, cO int32
	var gH, aR, aS, aB, bm, bn, r, cP, cQ, cR, cS, aT, c, f, g, h int32
	var i, j, gI, d, cT, cU, cV, cW, cX, cY, gJ, gK, ao, bo, cZ, c0 int32
	var c1, gL, gM, gN, gO, gP, gQ, gR, gS, c2, c3, gT, aa, bp, c4, c5 int32
	var c6, c7, gU, c8, gV, c9, gW, gX, H, bq, br, ap, gY, gZ, aC, da int32
	var db, dc, dd, de, df, bs, n, dg, dh, g0, di, g1, dj, g2, g3, ab int32
	var aU, dk, g4, bt, g5, aD, dl, dm, g6, g7, g8, dn, bu, ac, g9, do int32
	var ha, dp, hb, hc, ad, dq, dr, ds, dt, du, dv, I, hd, bv, ae, he int32
	var dw, bw, dx, bx, dy, hf, w, o, s, dz, dA, dB, dC, hg, hh, hi int32
	var hj, x, hk, dD, hl, dE, hm, hn, y, ho, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, hp, dQ, dR, af, dS, dT, dU, dV, aV, dW, dX int32
	var aE, dY, hq, J, z, hr, dZ, hs, ht, hu, hv, hw, d0, by, d1, bz int32
	var bA, d2, d3, bB, d4, hx, aF, d5, hy, bC, bD, d6, hz, d7, hA, hB int32
	var K, hC, d8, hD, d9, hE, hF, ag, ea, eb, hG, L, ec, ed, ee, ef int32
	var eg, hH, eh, hI, ei, hJ, hK, ah, ej, ek, hL, el, em, en, eo, ep int32
	var eq, aW, er, es, et, aX, eu, ev, ew, aY, ex, ey, ez, aZ, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, a0, eP, eQ int32
	var eR, eS, eT, eU, eV, aG, aH, N, O, P, Q, R, S, T, U, V int32
	var aI, aJ, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bE, e5, a1, a2, a3 int32
	var bF, e6, e7, e8, e9, fa, fb, bG, aq, ar, as, at, au, av, aw, ax int32
	var ay, fc, fd, ai, A, B, aj, ak, al, C, D, a4, fe, ff, fg, fh int32
	var a5, fi, fj, a6, fk, fl, fm, fn, fo, fp, fq, fr, fs, aK, a7, aL int32
	var aM, ft, fu, fv, fw, fx, fy, a8, fz, fA, fB, fC, fD, fE, fF, a9 int32
	var hM, hN, hO, fG, fH, fI, fJ, fK, am int32
	var hP, hQ, hR, fL, fM int64
	var hS float64
	_, _, _, _ = fT, fX, gB, hO
	W = 0
	fN = m.G0
	b = fN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == W {
		am = W
		goto d
	}
	bH = 1
	if bH < l2 {
		goto aH
	}
	bI = bH
aI:
	q = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if q != 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		am = W
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK == 0 {
		fF = W
		goto N
	}
	am = W
d:
	m.G0 = b + 112
	return am
b:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fG {
		goto O
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fH
	if fH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	fI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fI {
		goto P
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fJ
	if fJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fK = m.G1
	Fn7346(m, fK+6765, 330, fK+1454)
	a = m.M
	am = W
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 6825
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9 + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9 + 104795
	hM = m.G13
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a9+104387, b+64)
	a = m.M
	goto b
N:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	am = fF
	goto d
aJ:
	fO = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hP
	if l3 == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto b
	}
	if ba == 0 {
		goto R
	}
	if l2 == 0 {
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bL + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
aK:
	bM = 1
	if l2 < bM {
		goto aM
	}
	bN = bM
aN:
	fP = m.G1
	fQ = Fn7464(m, l3, l1+l2<<2, b+88, p, b+84, bN, ba, fP+6825, 1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fQ < 0 {
		goto aO
	}
	if 0 < l2 {
		e = E
		goto q
	}
	bO = (1 - l2) & 7
	if bO == 0 {
		bT = l2
		goto aP
	}
	bP = l2
	bQ = bO
aQ:
	if E == 0 {
		goto Q
	}
	bR = bP + 1
	bS = bQ + -1
	if bS != 0 {
		bP = bR
		bQ = bS
		goto aQ
	}
	bT = bR
aP:
	if uint32(l2+6) < 7 {
		e = E
		goto q
	}
	bU = bT + -1
aR:
	if E == 0 {
		goto Q
	}
	bV = bU + 8
	if bV != 0 {
		bU = bV
		goto aR
	}
	e = E
q:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if fU != 0 {
		goto aS
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0 + 7155
	fV = m.G14
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, b0+50000, b+32)
	a = m.M
	aI = az
	aJ = 332
i:
	eW = 0
	eX = aI
	eY = aJ
aT:
	eZ = 0
	e0 = eW
	e1 = eZ
	e2 = eX
	e3 = eZ
	e4 = eY
aU:
	bE = 0
	ai = e0
	A = bE
	B = e1
	aj = e2
	ak = e3
	al = e4
	C = bE
	D = bE
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a6 == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	if D == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	fs = m.G1
	Fn7346(m, fs+6765, al, fs+1454)
	a = m.M
	aK = ai
	a7 = 0
	aL = aj
	aM = ak
aV:
	if aL == 0 {
		goto y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto A
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto B
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fz {
		goto B
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fA
	if fA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto S
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	fD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fD {
		am = a7
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fE
	if fE != 0 {
		am = a7
		goto d
	}
	fF = a7
	goto N
aH:
	bI = l2
	goto aI
R:
	if l2 < 1 {
		goto aW
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	e = aN
	goto q
aM:
	bN = l2
	goto aN
aO:
	if E == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 6825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 104795
	fR = m.G13
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aO+104387, b)
	a = m.M
	goto b
j:
	fc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fc {
		ai = aq
		A = as
		B = at
		aj = au
		ak = av
		al = aw
		C = ax
		D = ay
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd
	if fd != 0 {
		ai = aq
		A = as
		B = at
		aj = au
		ak = av
		al = aw
		C = ax
		D = ay
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ai = aq
	A = as
	B = at
	aj = au
	ak = av
	al = aw
	C = ax
	D = ay
	goto e
T:
	bG = 0
	aq = e6
	ar = e7
	as = bG
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = bG
	ay = bG
	goto j
k:
	bF = 0
	e6 = bF
	e7 = a1
	e8 = bF
	e9 = a2
	fa = bF
	fb = a3
	goto T
U:
	a1 = e5
	a2 = 0
	a3 = 332
	goto k
aS:
	X = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if X == 0 {
		aI = az
		aJ = 332
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e
	Y = m.Env.PyNumber_Add(m, X, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y == 0 {
		e5 = X
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	v = m.Env.PyDict_Copy(m, p)
	a = m.M
	if v == 0 {
		aI = 0
		aJ = 332
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fY)+64))
	if b4 == 0 {
		goto aZ
	}
	bd = 332
	be = 0
	fZ = m.G1
	f0 = m.Env.Py_EnterRecursiveCall(m, fZ+8445)
	a = m.M
	if f0 != 0 {
		a1 = v
		a2 = be
		a3 = bd
		goto k
	}
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, bc, Y, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b5 != 0 {
		aP = b5
		goto W
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		a1 = v
		a2 = be
		a3 = bd
		goto k
	}
	f2 = m.G1
	f3 = m.G18
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+40250)
	a = m.M
	a1 = v
	a2 = be
	a3 = bd
	goto k
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	f5 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[102])))
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if ce == 0 {
		goto a0
	}
	f7 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, e, cd)
	a = m.M
	F = f7
a1:
	cf = 334
	bf = 0
	if F == bf {
		aI = bf
		aJ = cf
		goto i
	}
	f9 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[103])))
	ga = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if ch == 0 {
		goto a2
	}
	gb = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, F, cg)
	a = m.M
	t = gb
a3:
	if t != 0 {
		goto a4
	}
	aA = 0
	ai = aA
	A = F
	B = aA
	aj = bf
	ak = aA
	al = cf
	C = aA
	D = aA
	goto e
aZ:
	b6 = m.Env.PyObject_Call(m, bc, Y, v)
	a = m.M
	if b6 == 0 {
		e5 = v
		goto U
	}
	aP = b6
	goto W
a0:
	f8 = m.Env.PyObject_GetAttr(m, e, cd)
	a = m.M
	F = f8
	goto a1
a2:
	gc = m.Env.PyObject_GetAttr(m, F, cg)
	a = m.M
	t = gc
	goto a3
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	gd = m.G12
	if t == gd {
		goto ab
	}
	ge = m.G11
	if t == ge {
		goto ab
	}
	gf = m.G5
	if t != gf {
		goto a5
	}
ab:
	gg = m.G12
	cm = base.B2i32(t == gg)
a6:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	if cm == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, gi, b+88, int32(-2147483647), bg)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if aQ != 0 {
		goto a8
	}
	aI = bg
	aJ = 335
	goto i
c:
	if O == 0 {
		ai = N
		A = P
		B = Q
		aj = R
		ak = S
		al = T
		C = U
		D = V
		goto e
	}
	aq = N
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = T
	ax = U
	ay = V
	goto j
a5:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ck <= cl {
		cm = cl
		goto a6
	}
	an = 0
	N = an
	O = t
	P = ck
	Q = an
	R = an
	S = an
	T = 334
	U = an
	V = an
	goto c
l:
	u = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[105])))
	gl = m.Env.PyObject_HasAttrWithError(m, e, gk)
	a = m.M
	switch gl + 1 {
	case 0:
		ai = u
		A = u
		B = u
		aj = u
		ak = u
		al = 337
		C = u
		D = u
		goto e
	case 1:
		eH = u
		eI = u
		eJ = u
		goto ae
	default:
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto a9
	}
	eW = u
	eX = 0
	eY = 342
	goto aT
a8:
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
f:
	aH = 0
	N = aH
	O = bi
	P = aG
	Q = aH
	R = k
	S = aH
	T = cy
	U = aH
	V = aH
	goto c
af:
	eV = 0
	aq = eP
	ar = eQ
	as = eR
	at = eS
	au = k
	av = eT
	aw = eU
	ax = eV
	ay = eV
	goto j
m:
	eP = c
	eQ = n
	eR = r
	eS = a0
	eT = d
	eU = 344
	goto af
ag:
	eO = 0
	Fn7334(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 347
	U = eO
	V = eO
	goto c
ae:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		eN = eK
		goto ba
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	eN = eM
ba:
	aK = eJ
	a7 = eN
	aL = eI
	aM = eH
	goto aV
a9:
	gm = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[106])))
	cu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cu {
		bi = bh
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cu + 1
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[106])))
	bi = gp
bb:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	gq = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[102])))
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cx == cv {
		goto bc
	}
	gs = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, e, cw)
	a = m.M
	G = gs
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	cy = 343
	bj = 0
	if G == bj {
		aG = bj
		goto f
	}
	gu = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[107])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cA == 0 {
		goto be
	}
	gw = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, G, cz)
	a = m.M
	l = gw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	if l == 0 {
		aG = bj
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	gy = m.G5
	if l != gy {
		goto bg
	}
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE + 17717
	gz = m.G4
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, cE+104551, b+48)
	a = m.M
	aG = cD
	goto f
bc:
	gt = m.Env.PyObject_GetAttr(m, e, cw)
	a = m.M
	G = gt
	goto bd
be:
	gx = m.Env.PyObject_GetAttr(m, G, cz)
	a = m.M
	l = gx
	goto bf
bg:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gC = m.G10
	gD = m.G1
	if cF == gC {
		goto bh
	}
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[108])))
	gE = m.G38
	if cF != gE {
		goto bi
	}
bh:
	cH = m.Env.PyDict_Size(m, l)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if cI <= 1073741823 {
		goto bj
	}
	aB = l
	bm = cH
	bn = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB != 0 {
		r = aB
		cP = bm
		cQ = bn
		goto aj
	}
	aG = 0
	goto f
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	f = bi
	h = aT
	j = aT
	c = f
	g = h
	i = j
a:
	gI = Fn7496(m, r, cP, b+104, 0, b+108, cQ)
	a = m.M
	switch gI + 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	if g == 0 {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = m.G24
	gK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[109])))
	if cY != gJ {
		goto bn
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo&1 == 0 {
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	n = ao
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	g0 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[110])))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dj == 0 {
		goto br
	}
	g2 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	ab = g2
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	aU = 0
	if ab == aU {
		a0 = aU
		goto m
	}
	dk = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111])))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[112])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bt, g5)
	a = m.M
	if aD == 0 {
		goto bt
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	ac = aD
bv:
	g9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[113])))
	ha = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dp == 0 {
		goto bw
	}
	hb = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, ac, do)
	a = m.M
	ad = hb
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if ad == 0 {
		a0 = aU
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if ab != ad {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bv = hd
by:
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ae == 0 {
		goto bz
	}
	he = m.G5
	if ae != he {
		goto bA
	}
bz:
	dw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if dw != 0 {
		bv = dw
		goto by
	}
	bw = 0
	w = bw
	o = bw
	s = bw
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dB == 0 {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto ap
	}
	hg = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	x = hg
aq:
	if x == 0 {
		goto bC
	}
	hk = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[114])))
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dE == 0 {
		goto bD
	}
	hm = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, d, dD)
	a = m.M
	y = hm
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y == 0 {
		goto ar
	}
	ho = m.Env.PyDict_SetItem(m, k, y, x)
	a = m.M
	if ho < 0 {
		goto ar
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	if o == dJ {
		goto E
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if w == 0 {
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if s == 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
bF:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = n
	h = c
	j = d
	c = f
	g = h
	i = j
	goto a
au:
	r = Z
	cP = 0
	cQ = cK
	goto aj
bi:
	if cG == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	cK = 0
	Z = m.Env.PyObject_VectorcallMethod(m, cG, b+88, int32(-2147483647), cK)
	a = m.M
	if Z != 0 {
		goto bH
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	aG = cL
	goto f
bj:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI + cJ
	aB = l
	bm = cH
	bn = cJ
	goto ai
n:
	aB = aR
	bm = aS
	bn = 0
	goto ai
bG:
	gH = m.Env.PyObject_GetIter(m, l)
	a = m.M
	aR = gH
	aS = 0
	goto n
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gF = m.G32
	if cM == gF {
		goto au
	}
	gG = m.G37
	if cM == gG {
		goto au
	}
	bk = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	bl = 0
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cN {
		aR = bk
		aS = bl
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cO
	if cO != 0 {
		aR = bk
		aS = bl
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aR = bk
	aS = bl
	goto n
bk:
	bs = 0
	N = g
	O = c
	P = r
	Q = bs
	R = k
	S = i
	T = cy
	U = bs
	V = bs
	goto c
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	gU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[105])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if c9 == 0 {
		goto bI
	}
	gW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, e, c8)
	a = m.M
	H = gW
bJ:
	bq = 0
	br = 351
	if H != 0 {
		goto bK
	}
	e0 = g
	e1 = bq
	e2 = k
	e3 = i
	e4 = br
	goto aU
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	if aa != 0 {
		n = aa
		goto bq
	}
	bp = 0
	aq = c
	ar = c
	as = r
	at = bp
	au = k
	av = d
	aw = 343
	ax = bp
	ay = bp
	goto j
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c0 != 0 {
		goto bM
	}
	c3 = c2
bN:
	gT = m.Env.PyLong_FromLong(m, c3+1)
	a = m.M
	aa = gT
	goto g
bn:
	gQ = m.G23
	if cY != gQ {
		goto bO
	}
	hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(hS, float64(1)))
	a = m.M
	aa = gR
	goto g
bo:
	c0 = bo & 2
	c1 = int32(uint32(bo) >> 3)
	if c1 == 1 {
		goto bL
	}
	if c1 != 2 {
		goto bP
	}
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fL = hQ<<30 | hR
	if c0 != 0 {
		goto bQ
	}
	fM = fL
bR:
	gL = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	aa = gL
	goto g
bP:
	gM = m.G24
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	aa = gP
	goto g
bQ:
	fM = 0 - fL
	goto bR
bO:
	gS = m.Env.PyNumber_Add(m, c, ao)
	a = m.M
	aa = gS
	goto g
bM:
	c3 = 0 - c2
	goto bN
bI:
	gX = m.Env.PyObject_GetAttr(m, e, c8)
	a = m.M
	H = gX
	goto bJ
bK:
	ap = m.Env.PyDict_Copy(m, k)
	a = m.M
	if ap == 0 {
		e6 = g
		e7 = H
		e8 = bq
		e9 = k
		fa = i
		fb = br
		goto T
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[115])))
	aC = Fn7384(m, H, gZ, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if aC == 0 {
		eP = g
		eQ = H
		eR = ap
		eS = bq
		eT = i
		eU = br
		goto af
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto ax
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ay:
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < de {
		goto az
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = df
	if df != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eH = i
	eI = k
	eJ = g
	goto ae
br:
	g3 = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	ab = g3
	goto bs
bt:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto aA
	}
	g6 = m.G17
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dm, g7)
	a = m.M
	if g8 != 0 {
		goto bS
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	a0 = dn
	goto m
aA:
	bu = Fn7352(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == 0 {
		a0 = aU
		goto m
	}
	ac = bu
	goto bv
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bw:
	hc = m.Env.PyObject_GetAttr(m, ac, do)
	a = m.M
	ad = hc
	goto bx
bA:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx + 1
bT:
	bx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dy {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dy + 1
bU:
	hf = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	w = ae
	o = bx
	s = hf
	goto bB
ap:
	if dA == 0 {
		goto bV
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if hh != 0 {
		hi = Fn7353(m, q, c)
		a = m.M
		x = hi
		goto aq
	}
bV:
	hj = Fn7354(m, q, c)
	a = m.M
	x = hj
	goto aq
o:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dS
	if af == dS {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == dV {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dX
	if dX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	dY = *(*int32)(unsafe.Add(a, uint32(I)+88))
	hq = m.G16
	if dY == aE {
		goto ag
	}
	J = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	z = *(*int32)(unsafe.Add(a, uint32(hq)))
	if J == z {
		goto bW
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hr)+84))
	if dZ&67108864 == 0 {
		goto bX
	}
	hs = Fn7349(m, J, z)
	a = m.M
	bC = hs
aB:
	if bC == 0 {
		goto ag
	}
bW:
	bD = m.G1
	Fn7346(m, bD+6765, 347, bD+1454)
	a = m.M
	Fn7480(m, I, b+96, b+108, b+100)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if d7 == 0 {
		goto bY
	}
	hA = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, d, d6)
	a = m.M
	K = hA
bZ:
	if K != 0 {
		goto b0
	}
	ea = 0
b1:
	Fn7334(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 349
	U = 0
	V = ea
	goto c
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		af = y
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		af = y
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	af = y
	goto o
bC:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = hp
	goto o
bD:
	hn = m.Env.PyObject_GetAttr(m, d, dD)
	a = m.M
	y = hn
	goto bE
bX:
	ht = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+84))
	if -1 < hu {
		goto p
	}
	if -1 < dZ {
		goto p
	}
	hv = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if hv&1073741824 == 0 {
		goto p
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if hw&64 == 0 {
		goto p
	}
	d0 = 1
	if J == z {
		aF = d0
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto b2
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 1 <= d1 {
		goto b3
	}
	d5 = 0
b4:
	bC = d5
	goto aB
p:
	hy = m.Env.PyErr_GivenExceptionMatches(m, J, z)
	a = m.M
	bC = hy
	goto aB
h:
	d5 = aF
	goto b4
b2:
	bB = J
b5:
	if bB == 0 {
		goto b6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if d4 != z {
		bB = d4
		goto b5
	}
	aF = d0
	goto h
b3:
	bz = by + 16
	bA = d1 + -1
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	d3 = base.B2i32(d2 == z)
	if d2 == z {
		aF = d3
		goto h
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto b7
	}
	aF = d3
	goto h
b6:
	hx = m.G19
	aF = base.B2i32(z == hx)
	goto h
bY:
	hB = m.Env.PyObject_GetAttr(m, d, d6)
	a = m.M
	K = hB
	goto bZ
b8:
	eb = m.Env.PyDict_GetItemWithError(m, p, K)
	a = m.M
	if eb != 0 {
		L = eb
		goto aC
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		L = ag
		goto aC
	}
	Fn7334(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 349
	U = ag
	V = K
	goto c
b0:
	hC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[116])))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if d9 == 0 {
		goto b9
	}
	hE = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, d, d8)
	a = m.M
	ag = hE
ca:
	if ag != 0 {
		goto b8
	}
	ea = K
	goto b1
b9:
	hF = m.Env.PyObject_GetAttr(m, d, d8)
	a = m.M
	ag = hF
	goto ca
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ec + 1
cb:
	ed = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	hH = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[114])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if ei == 0 {
		goto cc
	}
	hJ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	ah = hJ
cd:
	if ah != 0 {
		goto ce
	}
	ej = 0
	el = ej
	em = ej
cf:
	Fn7334(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = L
	R = k
	S = d
	T = 349
	U = el
	V = em
	goto c
cc:
	hK = m.Env.PyObject_GetAttr(m, d, eh)
	a = m.M
	ah = hK
	goto cd
cg:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ep {
		goto aG
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eq
	if eq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == et {
		goto J
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
J:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ew
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == ew {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ex {
		goto K
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey
	if ey != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
K:
	ez = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = w
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	if aZ == eA {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	eD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if s == 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eF {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	goto bF
ce:
	ek = 0
	hL = m.Env.PyDict_SetItem(m, k, ah, L)
	a = m.M
	if ek <= hL {
		goto cg
	}
	el = ah
	em = ek
	goto cf
}
func Fn8120(m *base.Module) int32 {
	a := m.M
	var G, b, f, H, g, h, I, i, d, J, K, j, k, L, l, n int32
	var N, o, p, O, q, r, P, s, t, Q, u, v, R, w, x, S int32
	var y, z, T, A, B, U, C, e, V, D, c, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var E, F int32
	var bt, bu, bv, bw, bx int64
	G = m.G0
	b = G - 384
	m.G0 = b
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[141]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(bx, int64(32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	E = m.Env.PyTuple_FromArray(m, b, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 384
	return F
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fb, b, an, fc, a4, a5, bN, a6, bO, a7, fd, fe, bP, ff, bQ, fg int32
	var bR, ao, bS, fh, ap, bT, aq, bU, fi, bV, fj, bW, ar, bX, fk, bY int32
	var fl, bZ, as, fm, a8, fn, a9, b0, ba, b1, fo, b2, fp, fq, fr, at int32
	var b3, fs, b4, ft, fu, fv, b5, fw, b6, b7, au, fx, fy, fz, av, aw int32
	var ax, ay, fA, d, V, b8, O, fB, bb, v, fC, b9, bc, ca, bd, cb int32
	var fD, P, j, k, cc, fE, be, fF, W, cd, ce, fG, fH, fI, bf, l int32
	var fJ, cf, fK, cg, fL, fM, n, fN, ch, fO, ci, fP, fQ, f, cj, ck int32
	var fR, fS, az, bg, cl, cm, cn, co, o, g, cp, cq, fT, q, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, w, cB, cC, cD, cE, cF, cG, cH int32
	var cI, fU, fV, bh, cJ, cK, cL, cM, cN, cO, aA, cP, cQ, cR, x, y int32
	var z, cS, cT, h, A, cU, aB, cV, cW, cX, cY, cZ, aC, fW, B, r int32
	var fX, c0, fY, fZ, f0, f1, f2, bi, c1, bj, c2, f3, c3, bk, c4, f4 int32
	var f5, bl, f6, bm, aD, f7, C, s, f8, c5, f9, ga, gb, gc, gd, bn int32
	var c6, bo, c7, ge, c8, bp, c9, gf, gg, bq, gh, br, da, gi, D, t int32
	var gj, db, gk, gl, gm, gn, gp, bs, dc, bt, dd, gq, de, bu, df, gr int32
	var gs, bv, dg, Q, dh, di, gt, bw, gu, X, dj, dk, gv, gw, gx, dl int32
	var c, dm, gy, bx, gz, Y, dn, do, gA, gB, gC, dp, e, dq, gD, by int32
	var gE, Z, dr, ds, gF, gG, gH, dt, E, gI, gJ, bz, bA, du, dv, dw int32
	var dx, R, F, dy, dz, gK, G, dA, bB, dB, dC, dD, dE, dF, dG, dH int32
	var dI, bC, dJ, dK, dL, S, bD, gL, gM, gN, aa, ab, dM, dN, bE, bF int32
	var dO, dP, u, H, aE, aF, dQ, ac, dR, dS, dT, dU, dV, dW, T, dX int32
	var dY, bG, bH, aG, aH, I, J, K, L, N, ad, aI, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, p, bI, gO, ea, eb, bJ, ec, ae, ed int32
	var bK, ee, af, ag, ef, eg, eh, ei, aJ, ej, ek, el, em, en, eo, U int32
	var aK, aL, gP, gQ, aM, ep, eq, er, es, et, eu, bL, i, ev, aN, ew int32
	var ex, ey, ez, ah, eA, eB, ai, aj, aO, eC, eD, aP, eE, eF, aQ, eG int32
	var eH, eI, ak, al, eJ, eK, aR, eL, eM, aS, eN, eO, aT, eP, eQ, aU int32
	var eR, eS, aV, eT, eU, aW, eV, eW, eX, aX, gR, gS, gT, aY, eY, eZ int32
	var aZ, e0, e1, a0, e2, e3, a1, e4, e5, a2, e6, e7, a3, e8, e9, fa int32
	var am int32
	var bM, gU, gV, gW int64
	_, _, _ = fz, gQ, gT
	fb = m.G0
	b = fb - 160
	m.G0 = b
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	an = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fc
	gU = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gW
	if l3 == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto o
	}
	if a4 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 4250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21106
	fx = m.G13
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+104387, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == 0 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto p
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e2 {
		goto q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e3
	if e3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a3 == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	fa = m.G1
	Fn8637(m, fa+4223, 551, fa+2181)
	a = m.M
	am = 0
f:
	m.G0 = b + 160
	return am
o:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY == 0 {
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eY {
		goto e
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eZ
	if eZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 4250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21106
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, aX+104387, b+32)
	a = m.M
	goto o
g:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	b8 = b + 100
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bb = fB
aF:
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	if v == 0 {
		goto aG
	}
	fC = m.G5
	if v != fC {
		goto aH
	}
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if b9 != 0 {
		bb = b9
		goto aF
	}
	bc = 0
	P = bc
	j = bc
	k = bc
aI:
	cc = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[239])))
	be = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[240])))
	fF = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fE, be, fF)
	a = m.M
	if W == 0 {
		goto aJ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	l = W
aL:
	fJ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[241])))
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cg == 0 {
		goto aM
	}
	fL = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, d, cf)
	a = m.M
	n = fL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if n == 0 {
		goto ag
	}
	fN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[242])))
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ci == 0 {
		goto aO
	}
	fP = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, n, ch)
	a = m.M
	f = fP
aP:
	if f == 0 {
		goto ag
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fS = m.G22
	if fR == fS {
		goto aQ
	}
	o = l
	g = 0
	cp = b + 96 | 4
	cq = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	fT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	if q == 0 {
		goto aS
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cr + 1
aT:
	cs = m.Env.PyObject_Vectorcall(m, o, cp, cq, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	if g == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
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
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto ak
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		goto aU
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	if j == cB {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto v
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto w
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bh != 0 {
		goto aW
	}
	ai = 572
	aj = w
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aQ == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	eI = m.G1
	Fn8637(m, eI+4223, ai, eI+2181)
	a = m.M
	ak = 0
	al = aj
aX:
	if al == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		am = ak
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		am = ak
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		am = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	am = ak
	goto f
ac:
	if l2 != 2 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	fo = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < b2 {
		goto a0
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = b2 + 1
a0:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[245])))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b3 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	fs = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < b4 {
		goto a2
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = b4 + 1
a2:
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fu
	fv = m.G11
	b5 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b5 {
		goto a3
	}
	fw = m.G11
	*(*int32)(unsafe.Add(a, uint32(fw))) = b5 + 1
a3:
	b6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = m.G5
	av = b7
	aw = at
	ax = b7
	ay = b6
	goto g
ad:
	a7 = 0
	fd = m.G1
	fe = Fn8768(m, l3, l1+l2<<2, b+96, a7, b+64, l2, a4, fd+4250, a7)
	a = m.M
	if fe < a7 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bP != 0 {
		ao = bP
		goto a4
	}
	ff = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bQ {
		goto a5
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = bQ + 1
a5:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	ao = bR
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS != 0 {
		aq = bS
		goto a6
	}
	fh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[245])))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	aq = ap
a6:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU != 0 {
		ar = bU
		goto a8
	}
	fi = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bV {
		goto a9
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bV + 1
a9:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	ar = bW
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bX != 0 {
		as = bX
		goto ba
	}
	fk = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bY {
		goto bb
	}
	fl = m.G11
	*(*int32)(unsafe.Add(a, uint32(fl))) = bY + 1
bb:
	bZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	as = bZ
ba:
	if 1 < uint32(l2) {
		av = ao
		aw = aq
		ax = ar
		ay = as
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fm == 0 {
		eX = l2
		goto af
	}
	a8 = l2 + 1
	if a8 == 2 {
		av = ao
		aw = aq
		ax = ar
		ay = as
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+64+a8<<2)))
	if fn == 0 {
		eX = a8
		goto af
	}
	av = ao
	aw = aq
	ax = ar
	ay = as
	goto g
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bO {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	goto ad
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	goto ae
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
bf:
	fD = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	P = v
	j = bd
	k = fD
	goto aI
b:
	ev = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = P
	if aN == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ah = 0
	if k == ah {
		ai = i
		aj = ah
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		ai = i
		aj = ah
		goto h
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		ai = i
		aj = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ai = i
	aj = ah
	goto h
i:
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if K == aI {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d3 {
		goto L
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d4
	if d4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if J == 0 {
		goto M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d5 {
		goto M
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d6
	if d6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d9)))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d9))) = bI
	if p == bI {
		goto bg
	}
	gO = m.G5
	if p != gO {
		goto bh
	}
bg:
	if p == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	ee = 0
	af = ee
	ag = ee
	ef = bI
bi:
	Fn8809(m, ad, b+144, b+140, b+136)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ef
	if aJ == 0 {
		goto P
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	if ag == 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	if af == 0 {
		goto R
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL == 0 {
		goto an
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if gP == U {
		goto an
	}
	gQ = m.Env.PyException_SetTraceback(m, aL, U)
	a = m.M
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = aL
	if aM == 0 {
		goto S
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	if aK == 0 {
		goto T
	}
	er = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < er {
		goto T
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = es
	if es != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if U == 0 {
		goto U
	}
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto U
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	i = 571
	goto b
j:
	aH = 0
	I = aH
	J = aG
	K = aH
	L = aH
	N = aH
	goto i
V:
	aG = 0
	goto j
W:
	bH = 0
	I = bH
	J = bG
	K = c
	L = bH
	N = bH
	goto i
ao:
	bG = 0
	goto W
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ak = bh
	al = w
	goto aX
k:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == cU {
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX
	if A == cX {
		goto Y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	fW = m.G26
	if aC == 0 {
		i = h
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	r = *(*int32)(unsafe.Add(a, uint32(fW)))
	if B == r {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if c0&67108864 == 0 {
		goto bj
	}
	fY = Fn8819(m, B, r)
	a = m.M
	bl = fY
ap:
	if bl != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+88))
	bm = f6
bk:
	if bm == 0 {
		i = h
		goto b
	}
	aD = bm
bl:
	f7 = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f7)))
	if C == s {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if c5&67108864 == 0 {
		goto bm
	}
	f9 = Fn8819(m, C, s)
	a = m.M
	bq = f9
aq:
	if bq != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(O)+88))
	br = gh
bn:
	if br == 0 {
		i = h
		goto b
	}
	da = br
bo:
	gi = m.G55
	D = *(*int32)(unsafe.Add(a, uint32(da)+4))
	t = *(*int32)(unsafe.Add(a, uint32(gi)))
	if D == t {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if db&67108864 == 0 {
		goto bp
	}
	gk = Fn8819(m, D, t)
	a = m.M
	bv = gk
ar:
	if bv == 0 {
		i = h
		goto b
	}
a:
	dg = m.G1
	Fn8637(m, dg+4223, h, dg+2181)
	a = m.M
	Fn8809(m, O, b+156, b+152, b+148)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
bq:
	di = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[239])))
	bw = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[246])))
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bw, gu)
	a = m.M
	if X == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		c = X
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dj + 1
	c = X
as:
	dm = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[239])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[247])))
	gz = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bx, gz)
	a = m.M
	if Y == 0 {
		goto bs
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		e = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn + 1
	e = Y
at:
	dq = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[239])))
	by = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[248])))
	gE = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gD, by, gE)
	a = m.M
	if Z == 0 {
		goto bt
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		E = Z
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr + 1
	E = Z
au:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = m.G22
	if gI == gJ {
		goto bu
	}
	R = e
	F = 0
	dy = -2147483647
	dz = b8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	gK = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[249])))
	if G == 0 {
		dJ = E
		dK = R
		dL = F
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dA + 1
bx:
	bB = m.Env.PyObject_Vectorcall(m, R, dz, dy, G)
	a = m.M
	if F == 0 {
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	if bB != 0 {
		goto by
	}
	bC = 0
	dJ = bC
	dK = bC
	dL = bC
bw:
	I = dJ
	J = dK
	K = c
	L = dL
	N = 0
	goto i
d:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		h = x
		A = z
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		h = x
		A = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = x
	A = z
	goto k
ag:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cR
	x = 568
	y = l
	z = cR
	goto d
aS:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	aA = 562
	if g == cO {
		x = aA
		y = o
		z = f
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		x = aA
		y = o
		z = f
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		x = aA
		y = o
		z = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = aA
	y = o
	z = f
	goto d
c:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	h = 562
	A = cN
	goto k
aJ:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bz
	}
	fG = m.G17
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, ce, fH)
	a = m.M
	if fI == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	bf = Fn8640(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	if bf == 0 {
		goto c
	}
	l = bf
	goto aL
aM:
	fM = m.Env.PyObject_GetAttr(m, d, cf)
	a = m.M
	n = fM
	goto aN
aO:
	fQ = m.Env.PyObject_GetAttr(m, n, ch)
	a = m.M
	f = fQ
	goto aP
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto ay
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	o = az
	g = bg
	cp = b + 96
	cq = 2
	goto aR
aU:
	if w == 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
bj:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto l
	}
	if -1 < c0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if f1&1073741824 == 0 {
		goto l
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if f2&64 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bi == 0 {
		goto bC
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if c1 < 1 {
		aD = aC
		goto bl
	}
	bj = bi + 16
	c2 = c1
bD:
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f3 == r {
		goto a
	}
	c3 = c2 + -1
	if c3 == 0 {
		bm = aC
		goto bk
	}
	bj = bj + 4
	c2 = c3
	goto bD
l:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	bl = f5
	goto ap
bC:
	bk = B
bE:
	if bk == 0 {
		goto bF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if c4 != r {
		bk = c4
		goto bE
	}
	goto a
bF:
	f4 = m.G19
	bl = base.B2i32(r == f4)
	goto ap
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < gb {
		goto m
	}
	if -1 < c5 {
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if gc&1073741824 == 0 {
		goto m
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if gd&64 == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bn == 0 {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if c6 < 1 {
		da = aD
		goto bo
	}
	bo = bn + 16
	c7 = c6
bH:
	ge = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ge == s {
		goto a
	}
	c8 = c7 + -1
	if c8 == 0 {
		br = aD
		goto bn
	}
	bo = bo + 4
	c7 = c8
	goto bH
m:
	gg = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	bq = gg
	goto aq
bG:
	bp = C
bI:
	if bp == 0 {
		goto bJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if c9 != s {
		bp = c9
		goto bI
	}
	goto a
bJ:
	gf = m.G19
	bq = base.B2i32(s == gf)
	goto aq
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if -1 < gm {
		goto n
	}
	if -1 < db {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if gn&1073741824 == 0 {
		goto n
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if gp&64 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bs == 0 {
		goto bK
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if dc < 1 {
		i = h
		goto b
	}
	bt = bs + 16
	dd = dc
bL:
	gq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if gq == t {
		goto a
	}
	de = dd + -1
	if de == 0 {
		i = h
		goto b
	}
	bt = bt + 4
	dd = de
	goto bL
n:
	gs = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	bv = gs
	goto ar
bK:
	bu = D
bM:
	if bu == 0 {
		goto bN
	}
	df = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if df != t {
		bu = df
		goto bM
	}
	goto a
bN:
	gr = m.G19
	bv = base.B2i32(t == gr)
	goto ar
br:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bO
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, dk, gw)
	a = m.M
	if gx == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dl = Fn8640(m, bw)
	a = m.M
	if dl == 0 {
		goto V
	}
	c = dl
	goto as
bs:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bP
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, do, gB)
	a = m.M
	if gC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dp = Fn8640(m, bx)
	a = m.M
	if dp == 0 {
		goto ao
	}
	e = dp
	goto at
bt:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bQ
	}
	gF = m.G17
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, ds, gG)
	a = m.M
	if gH == 0 {
		bG = e
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dt = Fn8640(m, by)
	a = m.M
	if dt == 0 {
		bG = e
		goto W
	}
	E = dt
	goto au
bu:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	R = bz
	F = bA
	dy = 2
	dz = b + 96
	goto bv
by:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		bD = 0
		I = bD
		J = bD
		K = c
		L = bD
		N = bB
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bB
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G22
	if gM == gN {
		goto bT
	}
	u = 0
	H = c
	aE = -2147483646
	aF = b8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	dQ = 0
	ac = Fn8623(m, H, aF, aE, dQ)
	a = m.M
	if u == dQ {
		goto ab
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto aA
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	if ac == 0 {
		goto V
	}
	T = 0
	Fn8672(m, ac, T, T, T)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		aG = T
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		aG = T
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aG = T
	goto j
bT:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dM + 1
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dN + 1
bV:
	bE = 3
	bF = b + 96
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		u = ab
		H = aa
		aE = bE
		aF = bF
		goto aa
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		u = ab
		H = aa
		aE = bE
		aF = bF
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = ab
	H = aa
	aE = bE
	aF = bF
	goto aa
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
bW:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ae != 0 {
		goto bX
	}
	bK = 0
aC:
	af = bK
	ag = bJ
	ef = p
	goto bi
bX:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		bK = ae
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ed + 1
	bK = ae
	goto aC
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gd, b, by, ge, aX, cL, bz, cM, bA, cN, bB, cO, bC, cP, bD, gf int32
	var gg, bE, cQ, bF, cR, bG, cS, bH, cT, aY, gh, gi, gj, bI, gk, gl int32
	var cU, cV, bJ, cW, bK, gm, cX, cY, bL, I, J, gn, gp, gq, gr, cZ int32
	var c0, gs, gt, d, f, c1, gu, c2, gv, c3, gw, gx, x, c4, c5, aZ int32
	var c6, c7, c8, c9, da, gy, bM, gz, ae, db, dc, gA, gB, gC, bN, r int32
	var gD, gE, a0, bO, dd, de, df, dg, dh, af, K, di, dj, h, dk, dl int32
	var dm, dn, do, dp, dq, gF, dr, gG, ds, gH, gI, k, gJ, gK, gL, gM int32
	var dt, du, ag, dv, dw, dx, dy, dz, gN, gO, a1, dA, dB, dC, dD, e int32
	var dE, dF, gP, bP, gQ, ah, dG, dH, gR, gS, gT, dI, n, dJ, gU, bQ int32
	var gV, ai, dK, dL, gW, gX, gY, dM, p, gZ, g0, bR, bS, dN, dO, dP int32
	var dQ, L, aj, dR, dS, dT, ak, dU, dV, dW, dX, g1, g2, a2, bT, dY int32
	var dZ, d0, d1, d2, N, d3, al, g3, d4, i, d5, d6, d7, d8, d9, ea int32
	var eb, g4, g5, a3, c, ec, ed, g6, g7, g8, g9, ha, hb, ee, ef, eg int32
	var hc, hd, bU, he, hf, eh, hg, bV, hh, am, ei, ej, hi, hj, hk, ek int32
	var o, el, bW, hl, hm, O, em, en, eo, hn, ho, bX, bY, ep, eq, er int32
	var es, P, an, et, eu, hp, hq, ev, g, ew, ex, ey, ez, eA, eB, eC int32
	var eD, hr, hs, eE, Q, eF, eG, eH, ht, hu, j, eI, eJ, eK, eL, eM int32
	var eN, hv, hw, s, eO, eP, bZ, eQ, eR, R, eS, eT, eU, eV, eW, eX int32
	var hx, hy, q, hz, eY, hA, eZ, hB, hC, l, e0, e1, e2, e3, b0, hD int32
	var hE, S, e4, e5, e6, e7, ao, T, e8, e9, hF, hG, b1, b2, fa, fb int32
	var fc, fd, fe, a4, ff, U, hH, t, fg, ap, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var fs, ft, fu, hI, hJ, fv, fw, fx, ce, cf, cg, ch, ci, cj, ck, cl int32
	var fy, aq, ar, as, at, au, av, aw, ax, ay, az, fz, fA, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, u, v, w, fB, y, cz, cA, cB, cC, cD, cE, cF, cG int32
	var a5, cH, fC, fD, a6, a7, a8, a9, ba, bb, bc, bd, be, fE, fF, V int32
	var W, X, Y, Z, aa, ab, ac, bf, bg, bh, bi, bj, bk, bl, bm, fG int32
	var fH, aJ, aK, aL, aM, bn, aN, z, fI, fJ, fK, cI, aO, aP, aQ, aR int32
	var aS, aT, fL, fM, A, B, C, D, E, fN, fO, fP, fQ, fR, fS, F int32
	var G, fT, ad, aU, hK, cJ, cK, bo, fU, H, bp, fV, fW, bq, fX, fY int32
	var br, fZ, f0, bs, f1, f2, aV, bt, hL, hM, hN, bu, f3, f4, bv, f5 int32
	var f6, bw, f7, f8, bx, f9, ga, gb, aW int32
	var gc, hO, hP int64
	_, _ = gj, hN
	gd = m.G0
	b = gd - 128
	m.G0 = b
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	by = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	hO = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hP
	if l3 == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto G
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 21106
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aY+104387, b)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f9 {
		goto l
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ga
	if ga != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	gb = m.G1
	Fn8910(m, gb+48174, 266, gb+1306)
	a = m.M
	aW = 0
f:
	m.G0 = b + 128
	return aW
d:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 21106
	hL = m.G13
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bt+104387, b+32)
	a = m.M
	goto d
aH:
	aV = J + 2
	goto c
aI:
	aV = J + 3
	goto c
g:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 + 1
aJ:
	gu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[253])))
	gv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c3 == 0 {
		goto aK
	}
	gw = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, f, c2)
	a = m.M
	x = gw
aL:
	if x != 0 {
		goto aM
	}
	F = f
	G = 268
b:
	fT = m.G1
	Fn8910(m, fT+48174, G, fT+1306)
	a = m.M
	ad = F
	aU = 0
h:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = ad
	cK = hK
	bo = aU
aN:
	if 1073741823 < cK {
		H = bo
		goto m
	}
	fU = cK + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fU
	if fU != 0 {
		H = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	H = bo
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fV {
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fW
	if fW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bq == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fY
	if fY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br == 0 {
		goto p
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fZ {
		goto p
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f0
	if f0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs == 0 {
		aW = H
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f1 {
		aW = H
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f2
	if f2 != 0 {
		aW = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = H
	goto f
K:
	cU = 0
	cV = (cU - l2) & 3
	if cV == cU {
		bL = l2
		goto aO
	}
	bJ = b + 96 + l2<<2
	cW = cV
	bK = l2
aP:
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gm == 0 {
		aV = bK
		goto c
	}
	cX = bK + 1
	cY = cW + -1
	if cY != 0 {
		bJ = bJ + 4
		cW = cY
		bK = cX
		goto aP
	}
	bL = cX
aO:
	if uint32(l2+-1) < 3 {
		goto g
	}
	I = b + 96 + bL<<2
	J = bL
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(I)))
	if gn == 0 {
		aV = J
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gp != 0 {
		goto aR
	}
	aV = J + 1
	goto c
aE:
	bI = 0
	gk = m.G1
	gl = Fn9038(m, l3, cL, b+64, bI, b+96, l2, aX, gk+48407, bI)
	a = m.M
	if gl < bI {
		goto d
	}
	goto K
G:
	if l2 != 4 {
		goto aG
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cT + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto g
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = 0
	gf = m.G1
	gg = Fn9038(m, l3, cL, b+64, bD, b+96, l2, aX, gf+48407, bD)
	a = m.M
	if gg < bD {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto K
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	goto H
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cN + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	goto I
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	goto J
aR:
	gq = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gq == 0 {
		goto aH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gr == 0 {
		goto aI
	}
	cZ = 4
	c0 = J + cZ
	if c0 != cZ {
		I = I + 16
		J = c0
		goto aQ
	}
	goto g
aK:
	gx = m.Env.PyObject_GetAttr(m, f, c2)
	a = m.M
	x = gx
	goto aL
aM:
	c4 = 0
	c5 = Fn9068(m, x, d)
	a = m.M
	if c4 <= c5 {
		goto a0
	}
	aZ = 0
	ce = f
	cf = x
	cg = c4
	ch = aZ
	ci = 268
	cj = aZ
	ck = aZ
	cl = aZ
L:
	fy = 0
	aq = ce
	ar = cf
	as = cg
	at = ch
	au = fy
	av = ci
	aw = cj
	ax = ck
	ay = cl
	az = fy
M:
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fz {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fA
	if fA != 0 {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aA = aq
	aB = as
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
q:
	if aH != 0 {
		goto a1
	}
	V = aA
	W = aF
	X = aB
	Y = aC
	Z = aD
	aa = aE
	ab = aG
	ac = aI
i:
	if Z == 0 {
		aJ = V
		aK = W
		aL = X
		aM = Y
		bn = aa
		aN = ab
		z = ac
		goto r
	}
	bf = V
	bg = W
	bh = X
	bi = Y
	bj = Z
	bk = aa
	bl = ab
	bm = ac
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fH
	if fH != 0 {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	bn = bk
	aN = bl
	z = bm
r:
	if z == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	fK = m.G1
	Fn8910(m, fK+48174, bn, fK+1306)
	a = m.M
	cI = 0
	if aL == cI {
		A = aJ
		B = aK
		C = cI
		D = aM
		E = aN
		goto t
	}
	aO = aJ
	aP = aK
	aQ = cI
	aR = aL
	aS = aM
	aT = aN
N:
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	A = aO
	B = aP
	C = aQ
	D = aS
	E = aT
t:
	if D == 0 {
		goto u
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto u
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto v
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if E == 0 {
		ad = A
		aU = C
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fR {
		ad = A
		aU = C
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fS
	if fS != 0 {
		ad = A
		aU = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ad = A
	aU = C
	goto h
w:
	F = f
	G = 270
	goto b
O:
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	V = a6
	W = a7
	X = a9
	Y = ba
	Z = bb
	aa = bc
	ab = bd
	ac = be
	goto i
P:
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	if cB == 0 {
		V = cz
		W = cA
		X = cC
		Y = cD
		Z = cE
		aa = cF
		ab = cG
		ac = cH
		goto i
	}
	a6 = cz
	a7 = cA
	a8 = cB
	a9 = cC
	ba = cD
	bb = cE
	bc = cF
	bd = cG
	be = cH
	goto O
x:
	y = 0
	cz = e
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = 273
	cG = y
	a5 = n
	cH = y
	goto P
a:
	fB = m.G1
	Fn8910(m, fB+48174, v, fB+1306)
	a = m.M
	aO = e
	aP = u
	aQ = 0
	aR = i
	aS = c
	aT = w
	goto N
y:
	u = cx
	v = cy
	w = 0
	goto a
z:
	cx = cw
	cy = 279
	goto y
A:
	cz = cm
	cA = cs
	cB = cn
	cC = co
	cD = cp
	cE = cq
	cF = cr
	cG = ct
	a5 = cu
	cH = cv
	goto P
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if c5 == 0 {
		goto a3
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= 1073741823 {
		goto a4
	}
	H = f
	goto m
a3:
	da = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[254])))
	bM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[255])))
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bM, gz)
	a = m.M
	if ae == 0 {
		goto a5
	}
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = db + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	r = ae
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gE = m.G22
	if gD == gE {
		goto a8
	}
	dh = b + 68
	af = r
	K = 0
	di = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dj = 0
	h = Fn8906(m, af, dh, di, dj)
	a = m.M
	if K == dj {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
	if h == do {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[256])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if ds == 0 {
		goto ba
	}
	gH = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	k = gH
bb:
	if k != 0 {
		goto bc
	}
	F = h
	G = 271
	goto b
a4:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	cJ = f
	cK = c9
	bo = f
	goto aN
a5:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto U
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto w
U:
	bN = Fn8913(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	if bN == 0 {
		goto w
	}
	r = bN
	goto a7
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
be:
	de = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	dh = b + 64
	af = a0
	K = bO
	di = 2
	goto a9
ba:
	gI = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	k = gI
	goto bb
bc:
	gJ = m.G12
	if k == gJ {
		goto W
	}
	gK = m.G11
	if k == gK {
		goto W
	}
	gL = m.G5
	if k != gL {
		goto bg
	}
W:
	gM = m.G12
	dv = base.B2i32(k == gM)
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if dv != 0 {
		goto bi
	}
	e = h
C:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	dF = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[254])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[257])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bP, gQ)
	a = m.M
	if ah == dE {
		goto bj
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		n = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
	n = ah
Y:
	dJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[254])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[258])))
	gV = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bQ, gV)
	a = m.M
	if ai == 0 {
		goto bk
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		p = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dK + 1
	p = ai
Z:
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g0 = m.G22
	if gZ == g0 {
		goto bl
	}
	L = 0
	aj = p
	dR = b + 64 | 4
	dS = -2147483645
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	dT = 0
	ak = Fn8906(m, aj, dR, dS, dT)
	a = m.M
	if L == dT {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if ak == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g2 = m.G22
	if g1 == g2 {
		goto bn
	}
	d2 = b + 68
	N = 0
	d3 = -2147483646
	al = n
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	g3 = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	d4 = 0
	i = Fn8906(m, al, d2, d3, d4)
	a = m.M
	if N == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto ac
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	if i != 0 {
		goto bp
	}
	F = e
	G = 273
	goto b
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483644), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if fv == 0 {
		goto bs
	}
	aO = e
	aP = g
	aQ = fv
	aR = i
	aS = c
	aT = j
	goto N
bt:
	cd = 0
	Fn8945(m, ap, cd, cd, cd)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto ae
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	u = g
	v = 284
	w = j
	goto a
af:
	cc = 0
	if b4 == cc {
		aA = b3
		aB = b5
		aC = b6
		aD = cc
		aE = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		goto q
	}
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = cc
	av = b7
	aw = b8
	ax = b9
	ay = ca
	az = cb
	goto M
bg:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dt <= du {
		dv = du
		goto bh
	}
	ag = 0
	b3 = h
	b4 = k
	b5 = ag
	b6 = ag
	b7 = 271
	b8 = ag
	b9 = ag
	ca = ag
	cb = dt
	goto af
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dy + 1
bu:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a1 = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ag
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if a1 == 0 {
		F = h
		G = 272
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dC {
		e = a1
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dD
	if dD != 0 {
		e = a1
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a1
	goto C
bj:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ah
	}
	gR = m.G17
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dH, gS)
	a = m.M
	if gT != 0 {
		goto bv
	}
	F = e
	G = 273
	goto b
ah:
	dI = Fn8913(m, bP)
	a = m.M
	if dI != 0 {
		n = dI
		goto Y
	}
	F = e
	G = 273
	goto b
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bk:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bw
	}
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dL, gX)
	a = m.M
	if gY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dM = Fn8913(m, bQ)
	a = m.M
	if dM == 0 {
		goto x
	}
	p = dM
	goto Z
bl:
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dN + 1
bx:
	dO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dO {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dO + 1
by:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	L = bS
	aj = bR
	dR = b + 64
	dS = 4
	goto bm
bn:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dY + 1
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dZ + 1
bA:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	d2 = b + 64
	N = a2
	d3 = 3
	al = bT
	goto bo
bp:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a3 = 0
	c = m.Env.PyObject_VectorcallMethod(m, g5, b+64, int32(-2147483646), a3)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto ak
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if c == 0 {
		cx = a3
		cy = 275
		goto y
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[262])))
	if g7 == 0 {
		goto bC
	}
	g8 = m.G12
	if c == g8 {
		goto al
	}
	g9 = m.G11
	if c == g9 {
		goto al
	}
	ha = m.G5
	if c != ha {
		goto bD
	}
al:
	hb = m.G12
	eg = base.B2i32(c == hb)
bE:
	if eg == 0 {
		hc = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[263])))
		bU = 0
		he = m.G52
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		Fn8945(m, hf, hd, bU, bU)
		a = m.M
		cx = bU
		cy = 277
		goto y
	}
bC:
	eh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[254])))
	bV = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[257])))
	hh = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bV, hh)
	a = m.M
	if am == 0 {
		goto bF
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		o = am
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ei + 1
	o = am
am:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bG:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if O != 0 {
		goto bH
	}
	eo = 0
	bf = e
	bg = eo
	bh = i
	bi = c
	bj = o
	bk = 279
	bl = eo
	bm = bW
	goto a2
bD:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ee <= ef {
		eg = ef
		goto bE
	}
	u = 0
	v = 277
	w = ee
	goto a
bF:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bI
	}
	hi = m.G17
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, ej, hj)
	a = m.M
	if hk == 0 {
		cw = a3
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ek = Fn8913(m, bV)
	a = m.M
	if ek == 0 {
		cw = a3
		goto z
	}
	o = ek
	goto am
bH:
	hn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ho = m.G22
	if hn == ho {
		goto bJ
	}
	P = 0
	an = o
	et = -2147483646
	eu = b + 68
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	ev = 0
	g = Fn8906(m, an, eu, et, ev)
	a = m.M
	if P == ev {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	if g == 0 {
		cw = eA
		goto z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eD + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto aq
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	if Q != 0 {
		goto bM
	}
	u = g
	v = 280
	w = eE
	goto a
bJ:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ep {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ep + 1
bN:
	eq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eq + 1
bO:
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	P = bY
	an = bX
	et = 3
	eu = b + 64
	goto bK
bM:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eH + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if j == 0 {
		u = g
		v = 281
		w = Q
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eK {
		goto at
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	if eL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
bQ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, hw, b+64, int32(-2147483647), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto au
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if s == 0 {
		u = g
		v = 283
		w = j
		goto a
	}
	bZ = 283
	eQ = 0
	eR = m.Env.PyObject_Size(m, i)
	a = m.M
	if eR == -1 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	R = m.Env.PyLong_FromSsize_t(m, eR)
	a = m.M
	if R == 0 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	eS = 0
	eT = Fn9069(m, s, R)
	a = m.M
	if !(eS <= eT) {
		aq = e
		ar = s
		as = i
		at = c
		au = R
		av = bZ
		aw = g
		ax = j
		ay = eS
		az = 0
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if eT == 0 {
		goto bq
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[269])))
	q = Fn8897(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q == 0 {
		u = g
		v = 284
		w = j
		goto a
	}
	hz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[270])))
	hA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eZ == 0 {
		goto bR
	}
	hB = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, q, eY)
	a = m.M
	l = hB
bS:
	if l != 0 {
		goto bT
	}
	e0 = 0
	a6 = e
	a7 = g
	a8 = q
	a9 = i
	ba = c
	bb = e0
	bc = 284
	bd = j
	be = e0
	goto O
bR:
	hC = m.Env.PyObject_GetAttr(m, q, eY)
	a = m.M
	l = hC
	goto bS
bT:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto ax
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ax:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
bU:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, hE, b+64, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto ay
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	e6 = 284
	if S == 0 {
		e7 = 0
		cm = e
		cn = e7
		co = i
		cp = c
		cq = b0
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = e7
		goto A
	}
	ao = 0
	T = Fn9070(m, i, ao, b+124, ao, ao, ao)
	a = m.M
	if T == 0 {
		cm = e
		cn = S
		co = i
		cp = c
		cq = ao
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = 0
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto az
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hG = m.G22
	if hF == hG {
		goto bV
	}
	fe = b + 68
	a4 = 0
	ff = -2147483648
	U = l
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	hH = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		fp = a4
		fq = U
		fr = T
		goto bX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fg + 1
bY:
	ap = m.Env.PyObject_Vectorcall(m, U, fe, ff, t)
	a = m.M
	Fn8880(m, a4)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fj {
		goto aB
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fk
	if fk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto aC
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	fo = 0
	if ap != 0 {
		goto bt
	}
	fp = fo
	fq = fo
	fr = fl
bX:
	b3 = e
	b4 = fp
	b5 = i
	b6 = c
	b7 = 284
	b8 = g
	b9 = j
	ca = fq
	cb = fr
	goto af
bV:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fa {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fa + 1
bZ:
	fb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fb {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fb + 1
b0:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	fe = b + 64
	a4 = b2
	ff = 1
	U = b1
	goto bW
bs:
	u = g
	v = 286
	w = j
	goto a
a1:
	cm = aA
	cn = 0
	co = aB
	cp = aC
	cq = aD
	cr = aE
	cs = aF
	ct = aG
	cu = aH
	cv = aI
	goto A
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var en, b, a3, eo, aF, aG, a4, aH, a5, ep, eq, a6, er, a7, es, a8 int32
	var aI, et, at, eu, ev, ew, au, a9, ba, av, bb, aJ, aK, bc, ex, bd int32
	var ey, be, d, c, bf, r, ez, bg, eA, bh, eB, R, eC, bi, bj, bk int32
	var eD, eE, eF, aw, bl, bm, bn, eG, s, aL, eH, bo, eI, bp, eJ, eK int32
	var k, ax, bq, eL, eM, eN, eO, br, bs, bt, bu, bv, bw, bx, by, eP int32
	var aM, eQ, af, bz, bA, eR, eS, eT, bB, j, eU, bC, eV, bD, eW, eX int32
	var G, aN, bE, eY, aO, eZ, ag, bF, bG, e0, e1, e2, bH, S, e3, e4 int32
	var aP, aQ, bI, bJ, bK, bL, ah, bM, bN, T, t, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, e5, e6, e7, e8, bW, bX, bY, bZ, e9, b0, fa, b1, fb int32
	var fc, y, fd, b2, fe, b3, ff, fg, f, b4, b5, fh, fi, fj, fk, b6 int32
	var b7, N, b8, fl, b9, fm, ca, fn, fo, l, cb, cc, cd, fp, fq, H int32
	var ce, aR, cf, cg, ch, fr, ci, fs, cj, ft, fu, z, ck, cl, fv, cm int32
	var fw, cn, aS, fx, fy, co, fz, fA, fB, fC, cp, I, cq, cr, ai, aT int32
	var n, fD, fE, fF, cs, ct, fG, cu, fH, cv, fI, fJ, A, fK, cw, fL int32
	var cx, fM, fN, o, cy, cz, fO, fP, fQ, fR, cA, cB, cC, cD, fS, cE int32
	var fT, cF, fU, cG, fV, fW, i, fX, cH, fY, cI, fZ, f0, B, f1, cJ int32
	var f2, cK, f3, f4, p, cL, cM, f5, f6, f7, f8, cN, cO, cP, cQ, f9 int32
	var cR, ga, cS, gb, gc, C, gd, cT, ge, cU, gf, gg, O, cV, cW, gh int32
	var gi, gj, cX, cY, gk, cZ, gl, c0, gm, c1, gn, gp, e, gq, c2, gr int32
	var c3, gs, gt, q, ay, gu, gv, gw, gx, c4, c5, c6, c7, gy, c8, gz int32
	var c9, gA, gB, U, da, db, gC, dc, gD, aU, gE, aj, dd, de, gF, gG int32
	var gH, df, u, gI, dg, gJ, dh, gK, gL, V, gM, gN, aV, aW, di, dj int32
	var dk, dl, ak, dm, W, dn, v, do, dp, dq, dr, ds, dt, gO, gP, gQ int32
	var gR, du, dv, dw, dx, dy, gS, aX, gT, al, dz, dA, gU, gV, gW, dB int32
	var w, gX, dC, gY, dD, gZ, g0, X, g1, g2, aY, aZ, dE, dF, dG, dH int32
	var am, dI, Y, dJ, Z, dK, dL, dM, dN, dO, dP, g3, g4, g5, dQ, dR int32
	var g6, dS, g7, dT, g8, dU, g9, ha, x, az, dV, dW, aA, dX, D, E int32
	var F, dY, dZ, g, h, d0, P, aa, ab, ac, d1, d2, an, ao, ap, d3 int32
	var d4, d5, d6, d7, ad, ae, d8, J, K, L, d9, ea, eb, ec, ed, aq int32
	var ar, ee, a0, a1, a2, ef, eg, aB, aC, eh, ei, Q, aD, ej, ek, aE int32
	var el, em, as int32
	var hb int64
	_, _, _ = ew, eC, eF
	en = m.G0
	b = en - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a3 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	hb = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	if l3 == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto o
	}
	if aF == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 64116
	eC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bi = R + 4536
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 1 {
		goto aI
	}
	bj = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	if l2 < 1 {
		goto aK
	}
	bk = R + 21106
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	eD = m.G13
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, R+104387, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	bn = m.G1
	Fn9234(m, bn+64097, 200, bn+2736)
	a = m.M
	as = 0
j:
	m.G0 = b + 80
	return as
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		as = Q
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		as = Q
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		as = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	as = Q
	goto j
D:
	eh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eh {
		Q = aB
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei
	if ei != 0 {
		Q = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Q = aB
	goto k
E:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if a2 == 0 {
		Q = a1
		goto k
	}
	aB = a1
	aC = a2
	goto D
r:
	a1 = 0
	a2 = a0
	goto E
f:
	ee = m.G1
	Fn9234(m, ee+64097, aq, ee+2736)
	a = m.M
	a0 = ar
	goto r
G:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aq = ec
	ar = ed
	goto f
d:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		aq = K
		ar = L
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		aq = K
		ar = L
		goto f
	}
	eb = J
	ec = K
	ed = L
	goto G
e:
	d8 = m.G1
	Fn9234(m, d8+64097, ae, d8+2736)
	a = m.M
	a0 = ad
	goto r
H:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	ad = d6
	ae = d7
	goto e
s:
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d3 {
		ad = ao
		ae = ap
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d4
	if d4 != 0 {
		ad = ao
		ae = ap
		goto e
	}
	d5 = an
	d6 = ao
	d7 = ap
	goto H
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if aa == 0 {
		ad = ab
		ae = ac
		goto e
	}
	an = aa
	ao = ab
	ap = ac
	goto s
a:
	d0 = m.G1
	Fn9234(m, d0+64097, h, d0+2736)
	a = m.M
	a0 = g
	goto r
J:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if bv != 0 {
		goto L
	}
	by = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[276])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[277])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aM, eQ)
	a = m.M
	if af == 0 {
		goto aM
	}
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		j = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
	j = af
M:
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[278])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bD == 0 {
		goto aN
	}
	eW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	G = eW
aO:
	aN = 205
	if G != 0 {
		goto aP
	}
	P = j
	aa = 0
	ab = d
	ac = aN
	goto g
aQ:
	bu = m.G1
	Fn9234(m, bu+64097, 204, bu+2736)
	a = m.M
	aB = 0
	aC = d
	goto D
N:
	aL = 205
	if s == 0 {
		g = d
		h = aL
		goto a
	}
	eH = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[275])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bp == 0 {
		goto aR
	}
	eJ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, s, bo)
	a = m.M
	k = eJ
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if k == 0 {
		goto aT
	}
	if 1073741823 < ax {
		goto O
	}
	bq = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	eL = m.G12
	if k == eL {
		goto P
	}
	eM = m.G11
	if k == eM {
		goto P
	}
	eN = m.G5
	if k != eN {
		goto aU
	}
P:
	eO = m.G12
	bv = base.B2i32(k == eO)
	goto J
aV:
	eG = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	s = eG
	goto N
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aW:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		goto aQ
	}
	ez = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[274])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bh == 0 {
		goto aV
	}
	eB = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	s = eB
	goto N
A:
	switch l2 + -1 {
	case 0:
		aJ = 0
		goto Q
	case 1:
		goto aX
	default:
		goto aF
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto i
B:
	ep = m.G1
	eq = Fn9374(m, l3, l1+l2<<2, b+64, b+56, l2, aF, ep+64116)
	a = m.M
	if eq < 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != 0 {
		aI = a6
		goto aY
	}
	er = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < a7 {
		goto aZ
	}
	es = m.G11
	*(*int32)(unsafe.Add(a, uint32(es))) = a7 + 1
aZ:
	a8 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	aI = a8
aY:
	if l2 != 0 {
		d = aI
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if et != 0 {
		d = aI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 64116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 104795
	eu = m.G13
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, at+104387, b+32)
	a = m.M
	goto o
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a5 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	goto B
aE:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto C
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aJ != 0 {
		d = aJ
		goto l
	}
	ex = m.G11
	bd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bd {
		goto a3
	}
	ey = m.G11
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd + 1
a3:
	be = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	d = be
	goto l
aX:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aJ = av
	goto Q
aG:
	bi = R + 5039
	goto aH
aI:
	bj = 1
	goto aJ
aK:
	bk = R + 104795
	goto aL
aR:
	eK = m.Env.PyObject_GetAttr(m, s, bo)
	a = m.M
	k = eK
	goto aS
aT:
	if 1073741823 < ax {
		aq = 205
		ar = d
		goto f
	}
	bs = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	bt = 205
	if bs != 0 {
		aq = bt
		ar = d
		goto f
	}
	eb = s
	ec = bt
	ed = d
	goto G
aU:
	br = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= br {
		bv = br
		goto J
	}
	J = k
	K = 205
	L = d
	goto d
b:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		ad = E
		ae = F
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		ad = E
		ae = F
		goto e
	}
	d5 = D
	d6 = E
	d7 = F
	goto H
R:
	D = dX
	E = d
	F = 206
	goto b
m:
	an = z
	ao = d
	ap = aA
	goto s
n:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[274])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cv == 0 {
		goto a5
	}
	fI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	A = fI
a6:
	if A != 0 {
		goto a7
	}
	g = d
	h = 208
	goto a
L:
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[274])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b1 == 0 {
		goto a8
	}
	fb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	y = fb
a9:
	if y != 0 {
		goto ba
	}
	g = d
	h = 206
	goto a
aM:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto bb
	}
	eR = m.G17
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bA, eS)
	a = m.M
	if eT == 0 {
		g = d
		h = aL
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	bB = Fn9237(m, aM)
	a = m.M
	if bB == 0 {
		g = d
		h = aL
		goto a
	}
	j = bB
	goto M
aN:
	eX = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	G = eX
	goto aO
aP:
	bE = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[276])))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[279])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aO, eZ)
	a = m.M
	if ag == 0 {
		goto bc
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		S = ag
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF + 1
	S = ag
S:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = m.G22
	if e3 == e4 {
		goto bd
	}
	ah = j
	bM = b + 68
	bN = -2147483646
	T = 0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	t = Fn9244(m, ah, bM, bN)
	a = m.M
	if T == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if t != 0 {
		goto bf
	}
	g = d
	h = 205
	goto a
bc:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	e0 = m.G17
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bG, e1)
	a = m.M
	if e2 != 0 {
		goto bg
	}
	P = j
	aa = G
	ab = d
	ac = aN
	goto g
W:
	bH = Fn9237(m, aO)
	a = m.M
	if bH != 0 {
		S = bH
		goto S
	}
	P = j
	aa = G
	ab = d
	ac = aN
	goto g
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bI + 1
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ + 1
bi:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	ah = aP
	bM = b + 64
	bN = 3
	T = aQ
	goto be
bf:
	e5 = m.G12
	if t == e5 {
		goto Y
	}
	e6 = m.G11
	if t == e6 {
		goto Y
	}
	e7 = m.G5
	if t != e7 {
		goto bj
	}
Y:
	e8 = m.G12
	bX = base.B2i32(t == e8)
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if bX != 0 {
		goto n
	}
	goto L
bj:
	bW = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto bk
	}
	J = t
	K = 205
	L = d
	goto d
a8:
	fc = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	y = fc
	goto a9
ba:
	fd = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[275])))
	fe = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b3 == 0 {
		goto bl
	}
	ff = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, y, b2)
	a = m.M
	f = ff
bm:
	if f != 0 {
		goto bn
	}
	P = y
	aa = 0
	ab = d
	ac = 206
	goto g
bl:
	fg = m.Env.PyObject_GetAttr(m, y, b2)
	a = m.M
	f = fg
	goto bm
bn:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	fh = m.G12
	if f == fh {
		goto ab
	}
	fi = m.G11
	if f == fi {
		goto ab
	}
	fj = m.G5
	if f != fj {
		goto bo
	}
ab:
	fk = m.G12
	b7 = base.B2i32(f == fk)
bp:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7 != 0 {
		goto bq
	}
	if 1073741823 < N {
		goto ac
	}
	b8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	fl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[280])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if ca == 0 {
		goto br
	}
	fn = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	l = fn
bs:
	cb = 206
	if l == 0 {
		g = d
		h = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
bt:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	H = m.Env.PyObject_VectorcallMethod(m, fq, b+64, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto u
	}
	aR = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		cg = aR
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf
bu:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if H == 0 {
		g = d
		h = cb
		goto a
	}
	fr = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[281])))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cj == 0 {
		goto bv
	}
	ft = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, H, ci)
	a = m.M
	z = ft
bw:
	if z == 0 {
		dX = H
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	fv = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[282])))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	if cn == 0 {
		goto bx
	}
	aS = 206
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+8445)
	a = m.M
	if fy != 0 {
		aA = aS
		goto m
	}
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, z, cm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		I = co
		goto ae
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		aA = aS
		goto m
	}
	fA = m.G1
	fB = m.G18
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+40250)
	a = m.M
	aA = aS
	goto m
bo:
	b6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b6 < 0 {
		dX = f
		goto R
	}
	b7 = b6
	goto bp
c:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[275])))
	fF = m.Env.PyDict_SetItem(m, r, fE, n)
	a = m.M
	if 0 <= fF {
		goto by
	}
	J = n
	K = 206
	L = d
	goto d
af:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	n = aT
	goto c
bv:
	fu = m.Env.PyObject_GetAttr(m, H, ci)
	a = m.M
	z = fu
	goto bw
bq:
	if 1073741823 < N {
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	if N == 1073741823 {
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		aT = f
		goto af
	}
	n = f
	goto c
br:
	fo = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	l = fo
	goto bs
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		n = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
	if ai == 1073741823 {
		n = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	if ai != 0 {
		n = I
		goto c
	}
	aT = I
	goto af
bx:
	cp = m.Env.PyObject_Call(m, z, cm, int32(0))
	a = m.M
	if cp != 0 {
		I = cp
		goto ae
	}
	aA = 206
	goto m
by:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto n
a5:
	fJ = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	A = fJ
	goto a6
a7:
	fK = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[275])))
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cx == 0 {
		goto bz
	}
	fM = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, A, cw)
	a = m.M
	o = fM
bA:
	if o != 0 {
		goto bB
	}
	J = A
	K = 208
	L = d
	goto d
bz:
	fN = m.Env.PyObject_GetAttr(m, A, cw)
	a = m.M
	o = fN
	goto bA
bB:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	fO = m.G12
	if o == fO {
		goto ai
	}
	fP = m.G11
	if o == fP {
		goto ai
	}
	fQ = m.G5
	if o != fQ {
		goto bC
	}
ai:
	fR = m.G12
	cB = base.B2i32(o == fR)
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	if cB != 0 {
		goto bE
	}
	i = d
v:
	fX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[274])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cI == 0 {
		goto bF
	}
	fZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	B = fZ
bG:
	if B != 0 {
		goto bH
	}
	g = i
	h = 211
	goto a
bC:
	cA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto bD
	}
	D = o
	E = d
	F = 208
	goto b
bE:
	fS = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cE {
		goto bI
	}
	fT = m.G12
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = m.G12
	if 1073741823 < cF {
		i = fU
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	fV = m.G12
	if cG != 0 {
		i = fV
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fW = m.G12
	i = fW
	goto v
bF:
	f0 = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	B = f0
	goto bG
bH:
	f1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[283])))
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cK == 0 {
		goto bJ
	}
	f3 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, B, cJ)
	a = m.M
	p = f3
bK:
	if p != 0 {
		goto bL
	}
	D = B
	E = i
	F = 211
	goto b
bJ:
	f4 = m.Env.PyObject_GetAttr(m, B, cJ)
	a = m.M
	p = f4
	goto bK
bL:
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	f5 = m.G12
	if p == f5 {
		goto al
	}
	f6 = m.G11
	if p == f6 {
		goto al
	}
	f7 = m.G5
	if p != f7 {
		goto bM
	}
al:
	f8 = m.G12
	cO = base.B2i32(p == f8)
bN:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto am
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if cO != 0 {
		goto bO
	}
	e = i
w:
	gq = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[284])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if c3 == 0 {
		goto bP
	}
	gs = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	q = gs
bQ:
	ay = 215
	if q != 0 {
		goto bR
	}
	g = e
	h = ay
	goto a
bM:
	cN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto bN
	}
	J = p
	K = 211
	L = i
	goto d
bO:
	f9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[274])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cS == 0 {
		goto bS
	}
	gb = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	C = gb
bT:
	if C != 0 {
		goto bU
	}
	g = i
	h = 212
	goto a
bS:
	gc = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	C = gc
	goto bT
bU:
	gd = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[283])))
	ge = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cU == 0 {
		goto bV
	}
	gf = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, C, cT)
	a = m.M
	O = gf
bW:
	if O != 0 {
		goto bX
	}
	J = C
	K = 212
	L = i
	goto d
bV:
	gg = m.Env.PyObject_GetAttr(m, C, cT)
	a = m.M
	O = gg
	goto bW
bX:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[283])))
	gj = m.Env.PyDict_SetItem(m, r, gi, O)
	a = m.M
	if !(0 <= gj) {
		D = O
		E = i
		F = 212
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	gk = m.G12
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cZ {
		goto bY
	}
	gl = m.G12
	*(*int32)(unsafe.Add(a, uint32(gl))) = cZ + 1
bY:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	gm = m.G12
	if 1073741823 < c0 {
		e = gm
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	gn = m.G12
	if c1 != 0 {
		e = gn
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gp = m.G12
	e = gp
	goto w
bP:
	gt = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	q = gt
	goto bQ
bR:
	gu = m.G12
	if q == gu {
		goto ap
	}
	gv = m.G11
	if q == gv {
		goto ap
	}
	gw = m.G5
	if q != gw {
		goto bZ
	}
ap:
	gx = m.G12
	c5 = base.B2i32(q == gx)
b0:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if c5 == 0 {
		goto b1
	}
	x = e
h:
	az = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if az != 0 {
		goto b2
	}
	g = x
	h = 219
	goto a
bZ:
	c4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto b0
	}
	D = q
	E = e
	F = 215
	goto b
x:
	g = e
	h = 216
	goto a
b1:
	gy = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[285])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c9 == 0 {
		goto b3
	}
	gA = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	U = gA
b4:
	if U != 0 {
		goto b5
	}
	g = e
	h = ay
	goto a
b3:
	gB = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	U = gB
	goto b4
b5:
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	gC = m.G5
	if U == gC {
		x = e
		goto h
	}
	dc = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[276])))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[286])))
	gE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gD, aU, gE)
	a = m.M
	if aj == 0 {
		goto b6
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		u = aj
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
	u = aj
as:
	gI = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[287])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dh == 0 {
		goto b7
	}
	gK = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	V = gK
b8:
	if V != 0 {
		goto b9
	}
	an = u
	ao = e
	ap = 215
	goto s
b6:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto at
	}
	gF = m.G17
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, de, gG)
	a = m.M
	if gH != 0 {
		goto ca
	}
	g = e
	h = ay
	goto a
at:
	df = Fn9237(m, aU)
	a = m.M
	if df != 0 {
		u = df
		goto as
	}
	g = e
	h = ay
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	gL = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	V = gL
	goto b8
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gN = m.G22
	if gM == gN {
		goto cb
	}
	ak = u
	dm = b + 68
	W = 0
	dn = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	v = Fn9244(m, ak, dm, dn)
	a = m.M
	if W == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	if v != 0 {
		goto cd
	}
	g = e
	h = 215
	goto a
cb:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	di = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < di {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = di + 1
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dj + 1
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto aw
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	ak = aV
	dm = b + 64
	W = aW
	dn = 2
	goto cc
cd:
	gO = m.G12
	if v == gO {
		goto ax
	}
	gP = m.G11
	if v == gP {
		goto ax
	}
	gQ = m.G5
	if v != gQ {
		goto cg
	}
ax:
	gR = m.G12
	dv = base.B2i32(v == gR)
ch:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ay
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	if dv == 0 {
		goto ci
	}
	x = e
	goto h
cg:
	du = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= du {
		dv = du
		goto ch
	}
	D = v
	E = e
	F = 215
	goto b
ci:
	dy = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[276])))
	aX = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[288])))
	gT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gS, aX, gT)
	a = m.M
	if al == 0 {
		goto cj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		w = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dz + 1
	w = al
az:
	gX = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[285])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dD == 0 {
		goto ck
	}
	gZ = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	X = gZ
cl:
	if X != 0 {
		goto cm
	}
	P = w
	aa = 0
	ab = e
	ac = 216
	goto g
cj:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto cn
	}
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dA, gV)
	a = m.M
	if gW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dB = Fn9237(m, aX)
	a = m.M
	if dB == 0 {
		goto x
	}
	w = dB
	goto az
ck:
	g0 = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	X = g0
	goto cl
cm:
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g2 = m.G22
	if g1 == g2 {
		goto co
	}
	am = w
	dI = b + 68
	Y = 0
	dJ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = Fn9244(m, am, dI, dJ)
	a = m.M
	if Y == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aB:
	if Z == 0 {
		goto x
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[285])))
	g5 = m.Env.PyDict_SetItem(m, r, g4, Z)
	a = m.M
	if 0 <= g5 {
		goto cq
	}
	D = Z
	E = e
	F = 216
	goto b
co:
	aY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dE + 1
cr:
	dF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dF {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dF + 1
cs:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	am = aY
	dI = b + 64
	Y = aZ
	dJ = 2
	goto cp
cq:
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto aD
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR
	if dR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aD:
	g6 = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dS {
		goto ct
	}
	g7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g7))) = dS + 1
ct:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = m.G12
	if 1073741823 < dT {
		x = g8
		goto h
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	g9 = m.G12
	if dU != 0 {
		x = g9
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ha = m.G12
	x = ha
	goto h
b2:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dV + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dW + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = x
	a1 = az
	a2 = x
	goto E
}
