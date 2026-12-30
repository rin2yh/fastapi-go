//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p45"
	"unsafe"
)

func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, jn, b, c5, b8, b9, c6, ca, c7, jo, c8, jp, c9, jq, da, jr int32
	var db, bs, js, cb, jt, cc, dc, cd, dd, ju, de, jv, df, bt, jw, jx int32
	var jy, n, aC, o, C, dg, bu, dh, jz, di, dj, aW, jA, jB, dk, dl int32
	var dm, dn, do, dp, c, dq, jC, ce, jD, aX, dr, ds, jE, jF, jG, dt int32
	var cf, Y, jH, du, jI, dv, jJ, jK, D, dw, dx, dy, jL, jM, cg, ch int32
	var dz, dA, dB, dC, aD, aY, dD, dE, jN, jO, dF, jP, dG, dH, dI, dJ int32
	var ci, bv, dK, dL, E, bw, dM, jQ, jR, jS, jT, dN, jU, jV, jW, jX int32
	var cj, aZ, jY, jZ, j0, j1, ck, a0, j2, j3, j4, j5, dO, dP, dQ, dR int32
	var dS, j6, cl, j7, a1, dT, dU, j8, j9, ka, dV, cm, L, kb, kc, bx int32
	var cn, dW, dX, dY, dZ, a2, d0, aE, d1, d2, t, d3, d4, d5, d6, co int32
	var Z, kd, ke, kf, kg, d7, d8, d9, ea, eb, ec, kh, ed, ki, cp, kj int32
	var a3, ee, ef, kk, kl, km, eg, F, kn, eh, ko, ei, kp, kq, p, ej int32
	var ek, el, em, kr, ks, u, en, cq, eo, ep, eq, cr, kt, ku, kv, kw int32
	var er, es, et, eu, ev, kx, ky, ew, by, ex, d, kz, kA, kB, kC, ey int32
	var ez, eA, cs, eB, eC, eD, eE, kD, eF, eG, kE, eH, e, eI, kF, ct int32
	var kG, a4, eJ, eK, kH, kI, kJ, eL, G, kK, eM, kL, eN, kM, kN, aa int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, kO, N, eW, kP, kQ, cu, eX, eY int32
	var eZ, e0, e1, e2, e3, kR, e4, kS, e5, cv, kT, kU, cw, e6, kV, kW int32
	var kX, kY, e7, e8, O, kZ, k0, bz, cx, e9, fa, fb, fc, fd, aF, fe int32
	var ff, k1, a5, fg, k2, bA, fh, fi, cy, fj, fk, fl, fm, fn, fo, f int32
	var fp, fq, k3, cz, k4, a6, fr, fs, k5, k6, k7, ft, cA, ab, k8, fu int32
	var k9, fv, la, lb, v, cB, cC, fw, fx, lc, fy, ld, fz, le, lf, ac int32
	var lg, lh, bB, cD, fA, fB, fC, fD, aG, a7, fE, fF, fG, H, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, bC, li, fP, lj, fQ, lk, ll, fR, cE, lm int32
	var ln, lo, lp, fS, cF, P, lq, fT, lr, fU, ls, lt, a8, cG, a9, cH int32
	var lu, fV, lv, fW, lw, lx, bD, Q, ly, lz, bE, bF, fX, fY, fZ, f0 int32
	var aH, f1, ba, f2, lA, ad, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var cI, cJ, gd, ge, cK, gf, lB, cL, lC, bb, gg, gh, lD, lE, lF, gi int32
	var I, lG, lH, bG, cM, gj, gk, gl, gm, aI, aJ, gn, gp, lI, ae, gq int32
	var bc, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, aK, lJ, cN, af int32
	var lK, gC, cO, gD, cP, gE, lL, ag, ah, ai, lM, gF, lN, gG, lO, lP int32
	var gH, gI, gJ, lQ, lR, lS, lT, bH, gK, R, lU, lV, cQ, cR, gL, gM int32
	var gN, gO, aL, aj, gP, gQ, lW, S, gR, bd, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, be, bf, bg, lX, lY int32
	var lZ, l4, l5, bI, g9, ha, hb, bh, l6, l7, l8, bi, l9, cS, ak, ma int32
	var hc, cT, hd, cU, he, mb, al, am, an, mc, hf, md, hg, me, mf, hh int32
	var cV, mg, mh, mi, mj, hi, bJ, cW, T, mk, hj, ml, hk, mm, mn, ao int32
	var mo, mp, bK, cX, hl, hm, hn, ho, bj, hp, ap, hq, mq, U, hr, bk int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, cY, hB, hC, hD, hE, hF, hG int32
	var hH, bl, hI, hJ, hK, bL, bM, mr, bN, ms, mt, mu, mv, mw, hL, j int32
	var hM, mx, k, hN, hO, cZ, hP, hQ, l, hR, hS, my, mz, hT, mA, mB int32
	var mC, mD, hU, bm, bn, mE, mF, aM, hV, hW, hX, mG, hY, mH, hZ, mI int32
	var mJ, J, mK, mL, aN, aO, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, mM, mN, mO, aq, ib, ic, id, ie, mP, ig, ih, ii, mQ, aP, ij int32
	var ik, il, im, in, ar, as, at, au, av, aw, bO, aQ, io, ip, mR, mS int32
	var mT, mU, mV, mW, aR, iq, ir, aS, aT, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, bo, bp, bP, iB, iC, iD, V, W, X, bQ, c0, c1, aU, c2 int32
	var g, h, i, iE, iF, iG, iH, iI, iJ, bq, w, q, x, r, y, s int32
	var K, z, A, B, bR, iK, iL, iM, iN, bS, iO, iP, iQ, iR, bT, iS int32
	var iT, iU, iV, iW, c3, bU, bV, bW, bX, bY, bZ, b0, iX, iY, aV, ax int32
	var ay, az, aA, aB, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, b1, i9 int32
	var ja, b2, jb, jc, b3, jd, je, jf, b4, mX, mY, mZ, b5, jg, jh, b6 int32
	var ji, jj, b7, jk, jl, jm, br int32
	var m0, m1 int64
	_, _, _, _ = jy, jA, mD, mZ
	c4 = 0
	jn = m.G0
	b = jn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c5 = m.G1
	m0 = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m1
	if l3 == c4 {
		goto W
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto m
	}
	if b8 == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt + 11367
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt + 21920
	jw = m.G12
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, bt+104287, b+16)
	a = m.M
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b6 == 0 {
		goto n
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ji {
		goto n
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jj
	if jj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 == 0 {
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jk {
		goto o
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jl
	if jl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
o:
	jm = m.G1
	Fn4346(m, jm+11360, 409, jm+2225)
	a = m.M
	br = 0
i:
	m.G0 = b + 160
	return br
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b5 == 0 {
		goto h
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jg {
		goto h
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jh
	if jh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + 11367
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4 + 21920
	mX = m.G12
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, b4+104287, b+48)
	a = m.M
	goto m
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	dg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[3])))
	if dh < 1 {
		goto aa
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if jz != 12 {
		goto aa
	}
	di = m.G1
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[3]))) = dj
	aW = *(*int32)(unsafe.Add(a, uint32(di+912836+dj<<2)+3036))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = 0
	jA = m.Env.PyObject_Init(m, aW, bu)
	a = m.M
	m.Env.PyObject_GC_Track(m, aW)
	a = m.M
	c = aW
bo:
	dq = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	ce = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[5])))
	jD = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jC, ce, jD)
	a = m.M
	if aX == 0 {
		goto bp
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dr + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	Y = aX
br:
	jH = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[6])))
	jI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if dv == 0 {
		goto bs
	}
	jJ = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, Y, du)
	a = m.M
	D = jJ
bt:
	dw = 421
	if D == 0 {
		c2 = dw
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		goto ab
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	if dy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jM = m.G21
	if jL == jM {
		goto bu
	}
	aD = 0
	aY = D
	dD = b + 96 | 4
	dE = -2147483645
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jO
	dF = 0
	jP = Fn4371(m, aY, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jP
	if aD == dF {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dI {
		goto ac
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dJ
	if dJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ac:
	ci = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bv == ci {
		g = c
		h = ci
		i = dw
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dK {
		goto ad
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dL
	if dL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ad:
	E = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	bw = 423
	if E == 0 {
		g = c
		h = ci
		i = bw
		goto a
	}
	dM = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[8])))
	jS = m.G5
	jT = m.Env.PyDict_SetItem(m, E, jR, jS)
	a = m.M
	if jT < dM {
		g = c
		h = dM
		i = bw
		goto a
	}
	dN = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[9])))
	jW = m.G5
	jX = m.Env.PyDict_SetItem(m, E, jV, jW)
	a = m.M
	if jX < dN {
		g = c
		h = dN
		i = bw
		goto a
	}
	cj = 0
	aZ = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	ck = Fn4358(m, aZ+743208, jY, cj, jZ, j0, j1)
	a = m.M
	if ck == cj {
		g = c
		h = cj
		i = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+68)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
	if a0 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	j2 = m.G9
	if n == j2 {
		goto ae
	}
	j3 = m.G10
	if n == j3 {
		goto ae
	}
	j4 = m.G5
	if n != j4 {
		goto bw
	}
ae:
	j5 = m.G9
	dQ = base.B2i32(n == j5)
bx:
	if dQ == 0 {
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		d = n
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
	d = n
af:
	kz = m.G9
	if d == kz {
		goto ag
	}
	kA = m.G10
	if d == kA {
		goto ag
	}
	kB = m.G5
	if d != kB {
		goto bz
	}
ag:
	kC = m.G9
	eA = base.B2i32(d == kC)
bA:
	cs = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[4])))
	eC = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[11])))
	eD = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[13])))
	if eA == 0 {
		goto bB
	}
	eE = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[14])))
	eF = Fn4358(m, eE+743224, eD, c, eC, eB, kD)
	a = m.M
	if eF != 0 {
		e = eF
		goto ah
	}
	c0 = 0
	c1 = 430
ai:
	aU = 0
	w = c
	q = c0
	x = d
	r = aU
	y = aU
	s = aU
	K = c1
	z = aU
	A = aU
	B = aU
b:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto s
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iM {
		goto t
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iN
	if iN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bS == 0 {
		goto u
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iO {
		goto u
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iP
	if iP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto v
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bT == 0 {
		goto w
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iS {
		goto w
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iT
	if iT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	iU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iU {
		goto x
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iV
	if iV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	iW = m.G1
	Fn4346(m, iW+11360, K, iW+2225)
	a = m.M
	c3 = 0
	if x == c3 {
		aV = w
		ax = c3
		ay = y
		az = z
		aA = A
		aB = B
		goto y
	}
	bU = w
	bV = x
	bW = c3
	bX = y
	bY = z
	bZ = A
	b0 = B
bC:
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iX {
		aV = bU
		ax = bW
		ay = bX
		az = bY
		aA = bZ
		aB = b0
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iY
	if iY != 0 {
		aV = bU
		ax = bW
		ay = bX
		az = bY
		aA = bZ
		aB = b0
		goto y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	aV = bU
	ax = bW
	ay = bX
	az = bY
	aA = bZ
	aB = b0
y:
	if az == 0 {
		goto z
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iZ {
		goto z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i0
	if i0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto B
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if aB == 0 {
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i5 {
		goto C
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i6
	if i6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	i7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i7 {
		goto aj
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i8
	if i8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b1 == 0 {
		goto D
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i9 {
		goto D
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ja
	if ja != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b2 == 0 {
		goto E
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jb {
		goto E
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jc
	if jc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b3 == 0 {
		br = ax
		goto i
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jd {
		br = ax
		goto i
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = je
	if je != 0 {
		br = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = ax
	goto i
W:
	if l2 != 2 {
		goto bn
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dc + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ju = m.G9
	de = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < de {
		goto bF
	}
	jv = m.G9
	*(*int32)(unsafe.Add(a, uint32(jv))) = de + 1
bF:
	df = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	n = df
	goto j
X:
	jo = m.G1
	c8 = 0
	jp = Fn4490(m, l3, l1+l2<<2, b+96, b+80, l2, b8, jo+11367, c8)
	a = m.M
	if jp < c8 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c9 != 0 {
		bs = c9
		goto bG
	}
	jq = m.G9
	da = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < da {
		goto bH
	}
	jr = m.G9
	*(*int32)(unsafe.Add(a, uint32(jr))) = da + 1
bH:
	db = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = db
	bs = db
bG:
	if 1 < uint32(l2) {
		n = bs
		goto j
	}
	js = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if js == 0 {
		jf = l2
		goto Z
	}
	cb = l2 + 1
	if cb == 2 {
		n = bs
		goto j
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+80+cb<<2)))
	if jt == 0 {
		jf = cb
		goto Z
	}
	n = bs
	goto j
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c7 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = c7 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	goto X
bm:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	goto Y
ak:
	bq = 0
	w = iF
	q = iG
	x = bq
	r = iH
	y = bq
	s = iI
	K = iJ
	z = bq
	A = bq
	B = bq
	goto b
a:
	iE = 0
	iF = g
	iG = h
	iH = iE
	iI = iE
	iJ = i
	goto ak
aa:
	jB = *(*int32)(unsafe.Add(a, uint32(bu)+152))
	dk = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, bu, 0)
	a = m.M
	if dk != 0 {
		c = dk
		goto bo
	}
	dl = 0
	dm = 409
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		g = dn
		h = dl
		i = dm
		goto a
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	g = dp
	h = dl
	i = dm
	goto a
bp:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto al
	}
	jE = m.G16
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, ds, jF)
	a = m.M
	if jG != 0 {
		goto bK
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	g = c
	h = dt
	i = 421
	goto a
al:
	cf = Fn4370(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	if cf != 0 {
		Y = cf
		goto br
	}
	g = c
	h = 0
	i = 421
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	jK = m.Env.PyObject_GetAttr(m, Y, du)
	a = m.M
	D = jK
	goto bt
p:
	g = c
	h = 0
	i = c2
	goto a
bu:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dz + 1
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dA + 1
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	aD = ch
	aY = cg
	dD = b + 96
	dE = 4
	goto bv
bw:
	dO = 0
	dP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dO <= dP {
		dQ = dP
		goto bx
	}
	g = c
	h = dO
	i = 427
	goto a
by:
	dS = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[4])))
	cl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[15])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cl, j7)
	a = m.M
	if a1 == 0 {
		goto bN
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dT {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	L = a1
bP:
	kb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kc = m.G21
	if kb == kc {
		goto bQ
	}
	a2 = L
	d0 = b + 100
	aE = 0
	d1 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	d2 = 0
	t = Fn4371(m, a2, d0, d1, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	if aE == d2 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	Z = 427
	if t == co {
		g = c
		h = co
		i = Z
		goto a
	}
	kd = m.G9
	if t == kd {
		goto ao
	}
	ke = m.G10
	if t == ke {
		goto ao
	}
	kf = m.G5
	if t != kf {
		goto bS
	}
ao:
	kg = m.G9
	d9 = base.B2i32(t == kg)
bT:
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	kh = m.G9
	if d9 == ec {
		by = kh
		goto aq
	}
	ed = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[16])))
	kj = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cp, kj)
	a = m.M
	if a3 == 0 {
		goto bU
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ee {
		F = a3
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ee + 1
	F = a3
ar:
	kn = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[17])))
	ko = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ei == 0 {
		goto bV
	}
	kp = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, F, eh)
	a = m.M
	p = kp
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if p != 0 {
		goto bX
	}
	ej = 0
	iF = c
	iG = ej
	iH = ej
	iI = F
	iJ = Z
	goto ak
bN:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto as
	}
	j8 = m.G16
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dU, j9)
	a = m.M
	if ka != 0 {
		goto bY
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dV
	g = c
	h = dV
	i = 427
	goto a
as:
	cm = Fn4370(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
	if cm != 0 {
		L = cm
		goto bP
	}
	g = c
	h = 0
	i = 427
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bQ:
	bx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dW + 1
bZ:
	dX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dX {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dX + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		goto at
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	a2 = bx
	d0 = b + 96
	aE = cn
	d1 = 2
	goto bR
bS:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d8 < d7 {
		g = c
		h = d7
		i = Z
		goto a
	}
	d9 = d8
	goto bT
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ex + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = by
	goto af
bU:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto b2
	}
	kk = m.G16
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, ef, kl)
	a = m.M
	if km == 0 {
		c2 = Z
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eg = Fn4370(m, cp)
	a = m.M
	if eg == 0 {
		c2 = Z
		goto p
	}
	F = eg
	goto ar
bV:
	kq = m.Env.PyObject_GetAttr(m, F, eh)
	a = m.M
	p = kq
	goto bW
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	em = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = em + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	u = m.Env.PyObject_VectorcallMethod(m, ks, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en < 1073741824 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
G:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	if u == cr {
		g = c
		h = cr
		i = Z
		goto a
	}
	kt = m.G9
	if u == kt {
		goto av
	}
	ku = m.G10
	if u == ku {
		goto av
	}
	kv = m.G5
	if u != kv {
		goto b5
	}
av:
	kw = m.G9
	et = base.B2i32(u == kw)
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		goto aw
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ev
	if ev != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kx = m.G9
	ky = m.G10
	if et != 0 {
		goto b7
	}
	ew = kx
b8:
	by = ew
	goto aq
b4:
	cq = en + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ep = cq
ca:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto G
b9:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto G
	}
	ep = eo
	goto ca
b5:
	er = 0
	es = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if es < er {
		g = c
		h = er
		i = Z
		goto a
	}
	et = es
	goto b6
b7:
	ew = ky
	goto b8
bz:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ey <= ez {
		eA = ez
		goto bA
	}
	c0 = ey
	c1 = 428
	goto ai
ah:
	eI = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[4])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[16])))
	kG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kF, ct, kG)
	a = m.M
	if a4 == 0 {
		goto cb
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eJ {
		G = a4
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eJ + 1
	G = a4
ax:
	kK = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[19])))
	kL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if eN == 0 {
		goto cc
	}
	kM = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, G, eM)
	a = m.M
	aa = kM
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	eO = 441
	if aa != 0 {
		goto ce
	}
	V = 0
	W = G
	X = eO
c:
	bQ = 0
	w = c
	q = V
	x = d
	r = W
	y = bQ
	s = bQ
	K = X
	z = e
	A = bQ
	B = bQ
	goto b
bB:
	eG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[20])))
	eH = Fn4358(m, eG+743240, eD, c, eC, eB, kE)
	a = m.M
	if eH != 0 {
		e = eH
		goto ah
	}
	c0 = 0
	c1 = 435
	goto ai
ay:
	iD = 0
	V = iD
	W = iD
	X = 441
	goto c
cb:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto cf
	}
	kH = m.G16
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, eK, kI)
	a = m.M
	if kJ == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eL = Fn4370(m, ct)
	a = m.M
	if eL == 0 {
		goto ay
	}
	G = eL
	goto ax
cc:
	kN = m.Env.PyObject_GetAttr(m, G, eM)
	a = m.M
	aa = kN
	goto cd
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eP {
		goto az
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eQ
	if eQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	eR = m.Env.PyObject_IsInstance(m, o, aa)
	a = m.M
	if eR == -1 {
		iB = eO
		goto aA
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eU
	if eR == eU {
		goto cg
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	kO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	if N != 0 {
		goto ci
	}
	e2 = o
cj:
	V = 0
	W = e2
	X = 442
	goto c
aA:
	iC = 0
	V = iC
	W = iC
	X = iB
	goto c
aC:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[22])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, k3, cz, k4)
	a = m.M
	if a6 == fp {
		goto ck
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	ab = a6
cm:
	k8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[23])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fv == 0 {
		goto cn
	}
	la = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, ab, fu)
	a = m.M
	v = la
co:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	cB = 0
	cC = 445
	if v == cB {
		bo = cB
		bp = cC
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	lc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[24])))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if fz == 0 {
		goto cp
	}
	le = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, f, fy)
	a = m.M
	ac = le
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	if ac == 0 {
		bo = cB
		bp = cC
		goto g
	}
	lg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lh = m.G21
	if lg == lh {
		goto cr
	}
	aG = 0
	a7 = v
	fE = b + 100
	fF = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	fG = 0
	H = Fn4371(m, a7, fE, fF, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if aG == fG {
		goto H
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aE
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fO
	if H == fO {
		bo = fL
		bp = cC
		goto g
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	li = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[25])))
	lj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lj)+64))
	if fQ == bC {
		goto ct
	}
	lk = m.G1
	ll = m.Env.Py_EnterRecursiveCall(m, lk+11065)
	a = m.M
	if ll != 0 {
		goto I
	}
	fR = 0
	cE = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, e, fP, fR)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE == fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	P = cE
cv:
	lq = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[26])))
	lr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fU == 0 {
		goto cw
	}
	ls = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, f, fT)
	a = m.M
	a8 = ls
cx:
	cG = 0
	a9 = 446
	if a8 != 0 {
		goto cy
	}
	cH = 0
	w = c
	q = cH
	x = d
	r = cH
	y = f
	s = cH
	K = a9
	z = e
	A = H
	B = cG
	goto b
cg:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e3
	kR = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[27])))
	kS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kS)+64))
	if e5 == e3 {
		goto cz
	}
	cv = 444
	kT = m.G1
	kU = m.Env.Py_EnterRecursiveCall(m, kT+11065)
	a = m.M
	if kU != 0 {
		iB = cv
		goto aA
	}
	cw = 0
	e6 = m.T0[e5].(func(*base.Module, int32, int32, int32) int32)(m, e, e4, cw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e6 != 0 {
		O = e6
		goto aG
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto cA
	}
	V = cw
	W = 0
	X = cv
	goto c
ci:
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eW + 1
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[22])))
	cu = m.Env.PyObject_VectorcallMethod(m, kQ, b+96, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eZ {
		goto aI
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e0
	if e0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e1
	if cu != 0 {
		f = cu
		goto aC
	}
	e2 = e1
	goto cj
aG:
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k0 = m.G21
	if kZ == k0 {
		goto cC
	}
	fd = 0
	aF = O
	fe = b + 100
	ff = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fd
	k1 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	if a5 == 0 {
		fo = aF
		goto cE
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
cF:
	k2 = m.Env.PyObject_Vectorcall(m, aF, fe, ff, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k2
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == 0 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fh {
		goto J
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fi
	if fi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fj {
		goto aJ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fk
	if fk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fl {
		goto aK
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	if fm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fn != 0 {
		f = fn
		goto aC
	}
	fo = 0
cE:
	V = 0
	W = fo
	X = 444
	goto c
cz:
	e7 = 0
	e8 = m.Env.PyObject_Call(m, e, e4, e7)
	a = m.M
	if e8 != 0 {
		O = e8
		goto aG
	}
	V = e7
	W = 0
	X = 444
	goto c
cA:
	kW = m.G1
	kX = m.G19
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+43629)
	a = m.M
	V = cw
	W = 0
	X = cv
	goto c
cC:
	bz = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bz
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e9 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = e9 + 1
cG:
	fa = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fa + 1
cH:
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	fd = bz
	aF = cx
	fe = b + 96
	ff = 2
	goto cD
g:
	bP = 0
	w = c
	q = bo
	x = d
	r = bP
	y = f
	s = bP
	K = bp
	z = e
	A = bP
	B = bP
	goto b
ck:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aM
	}
	k5 = m.G16
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, fs, k6)
	a = m.M
	if k7 != 0 {
		goto cI
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ft
	bo = ft
	bp = 445
	goto g
aM:
	cA = Fn4370(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	if cA != 0 {
		ab = cA
		goto cm
	}
	bo = 0
	bp = 445
	goto g
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cn:
	lb = m.Env.PyObject_GetAttr(m, ab, fu)
	a = m.M
	v = lb
	goto co
cp:
	lf = m.Env.PyObject_GetAttr(m, f, fy)
	a = m.M
	ac = lf
	goto cq
cr:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fA {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fA + 1
cJ:
	fB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fB {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fB + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto aN
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	aG = cD
	a7 = bB
	fE = b + 96
	fF = 2
	goto cs
aO:
	iA = 0
	w = c
	q = iA
	x = d
	r = ix
	y = f
	s = iA
	K = iy
	z = e
	A = H
	B = iz
	goto b
aP:
	w = c
	q = it
	x = d
	r = iu
	y = f
	s = iv
	K = iw
	z = e
	A = H
	B = 0
	goto b
e:
	is = 0
	it = aS
	iu = is
	iv = is
	iw = aT
	goto aP
ct:
	cF = m.Env.PyObject_Call(m, e, fP, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	if cF != 0 {
		P = cF
		goto cv
	}
	aS = bC
	aT = 446
	goto e
I:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fS
	aS = fS
	aT = 446
	goto e
cu:
	lm = m.Env.PyErr_Occurred(m)
	a = m.M
	if lm != 0 {
		goto I
	}
	ln = m.G1
	lo = m.G19
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	m.Env.PyErr_SetString(m, lp, ln+43629)
	a = m.M
	goto I
cw:
	lt = m.Env.PyObject_GetAttr(m, f, fT)
	a = m.M
	a8 = lt
	goto cx
cy:
	lu = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[28])))
	lv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fW == 0 {
		goto cL
	}
	lw = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, f, fV)
	a = m.M
	bD = lw
cM:
	if bD == 0 {
		ix = a8
		iy = a9
		iz = cG
		goto aO
	}
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto cN
	}
	w = c
	q = 0
	x = d
	r = a8
	y = f
	s = bD
	K = a9
	z = e
	A = H
	B = cG
	goto b
cL:
	lx = m.Env.PyObject_GetAttr(m, f, fV)
	a = m.M
	bD = lx
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a8
	ly = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lz = m.G21
	if ly == lz {
		goto cO
	}
	aH = 0
	f1 = b + 96 | 4
	ba = P
	f2 = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	lA = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[29])))
	if ad == 0 {
		aS = Q
		aT = a9
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = f3 + 1
cQ:
	f4 = m.Env.PyObject_Vectorcall(m, ba, f1, f2, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f4
	if aH == 0 {
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f5 {
		goto K
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f6
	if f6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aQ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto aS
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aS:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI
	if f4 == cI {
		aS = cI
		aT = a9
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gd = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aT:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	gf = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[4])))
	cL = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[30])))
	lC = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lB, cL, lC)
	a = m.M
	if bb == cK {
		goto cR
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gg {
		I = bb
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg + 1
	I = bb
aU:
	lG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lH = m.G21
	if lG == lH {
		goto cS
	}
	aI = 0
	aJ = I
	gn = b + 96 | 4
	gp = -2147483646
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	lI = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[21])))
	if ae == 0 {
		gx = aJ
		goto cU
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gq + 1
cV:
	bc = m.Env.PyObject_Vectorcall(m, aJ, gn, gp, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	if aI == 0 {
		goto L
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gr {
		goto L
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gs
	if gs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aW:
	if bc != 0 {
		goto cW
	}
	gx = 0
cU:
	gy = 0
	it = gy
	iu = gy
	iv = gx
	iw = 450
	goto aP
cO:
	bE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fX {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX + 1
cX:
	fY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fY {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fY + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	fZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	aH = bE
	f1 = b + 96
	ba = bF
	f2 = 2
	goto cP
aY:
	aS = 0
	aT = 450
	goto e
cR:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cZ
	}
	lD = m.G16
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_GivenExceptionMatches(m, gh, lE)
	a = m.M
	if lF == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gi = Fn4370(m, cL)
	a = m.M
	if gi == 0 {
		goto aY
	}
	I = gi
	goto aU
cS:
	bG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gj {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj + 1
c0:
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gk {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gk + 1
c1:
	gl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gl {
		goto aZ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gm
	if gm != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	aI = bG
	aJ = cM
	gn = b + 96
	gp = 3
	goto cT
cW:
	gz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a0:
	gB = b + 96 | 4
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	cN = lJ
c2:
	af = *(*int32)(unsafe.Add(a, uint32(cN)))
	if af == 0 {
		goto c3
	}
	lK = m.G5
	if af != lK {
		goto c4
	}
c3:
	gC = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if gC != 0 {
		cN = gC
		goto c2
	}
	cO = 0
	ag = cO
	ah = cO
	ai = cO
c5:
	lM = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[31])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lN)+64))
	if gG == 0 {
		goto c6
	}
	lO = m.G1
	lP = m.Env.Py_EnterRecursiveCall(m, lO+11065)
	a = m.M
	if lP == 0 {
		goto c7
	}
	gH = 0
	be = gH
	bf = gH
k:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	Fn4328(m, be)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4328(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	lY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4328(m, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	Fn4328(m, bf)
	a = m.M
	lZ = m.G60
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = Fn4345(m, aK, l4)
	a = m.M
	if l5 == bg {
		goto c8
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = g9
	if bI == g9 {
		goto M
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ha {
		goto M
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hb
	if hb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	Fn4348(m, aK, ah, ag, ai)
	a = m.M
l:
	bh = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[32])))
	l8 = m.Env.PyObject_HasAttrWithError(m, f, l7)
	a = m.M
	switch l8 + 1 {
	case 0:
		w = c
		q = bh
		x = d
		r = bh
		y = f
		s = bh
		K = 465
		z = e
		A = H
		B = bh
		goto b
	case 1:
		aP = bh
		goto f
	default:
	}
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cS = l9
c9:
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak == 0 {
		goto da
	}
	ma = m.G5
	if ak != ma {
		goto db
	}
da:
	hc = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if hc != 0 {
		cS = hc
		goto c9
	}
	cT = 0
	al = cT
	am = cT
	an = cT
dc:
	mc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[33])))
	md = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(md)+64))
	if hg == 0 {
		goto dd
	}
	me = m.G1
	mf = m.Env.Py_EnterRecursiveCall(m, me+11065)
	a = m.M
	if mf != 0 {
		goto N
	}
	hh = 0
	cV = m.T0[hg].(func(*base.Module, int32, int32, int32) int32)(m, e, hf, hh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV == hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	T = cV
df:
	mk = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[32])))
	ml = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hk == 0 {
		goto dg
	}
	mm = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, f, hj)
	a = m.M
	ao = mm
dh:
	if ao != 0 {
		goto di
	}
	hK = 0
dj:
	bL = 0
	bM = hK
O:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4328(m, mr)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bN
	Fn4328(m, bL)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4328(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	mt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4328(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bN
	Fn4328(m, bM)
	a = m.M
	mu = m.G55
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = Fn4345(m, bi, mv)
	a = m.M
	if mw != 0 {
		goto dk
	}
	iq = 0
	ir = 467
dl:
	Fn4348(m, bi, am, al, an)
	a = m.M
	ix = bN
	iy = ir
	iz = iq
	goto aO
c4:
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gD + 1
dm:
	cP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gE {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gE + 1
dn:
	lL = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = af
	ah = cP
	ai = lL
	goto c5
d:
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	Fn4328(m, aw)
	a = m.M
	Fn4328(m, av)
	a = m.M
	Fn4328(m, as)
	a = m.M
	Fn4328(m, au)
	a = m.M
	Fn4496(m, bO, b+132, b+128, b+124)
	a = m.M
	Fn4347(m, bO, b+144, b+140, b+136)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < io {
		goto a1
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	if ip != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4348(m, bO, mR, mS, mT)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4391(m, bO, mU, mV, mW)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	iq = ar
	ir = at
	goto dl
a2:
	in = 0
	ar = l
	as = in
	at = bn
	au = in
	av = k
	aw = bm
	goto d
f:
	ij = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		im = ij
		goto do
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	im = il
do:
	bU = c
	bV = d
	bW = im
	bX = f
	bY = e
	bZ = H
	b0 = aP
	goto bC
c8:
	Fn4348(m, aK, ah, ag, ai)
	a = m.M
	aS = bg
	aT = 452
	goto e
a3:
	lU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lV = m.G21
	if lU == lV {
		goto dp
	}
	aL = R
	aj = 0
	gP = gB
	gQ = -2147483646
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	lW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S != 0 {
		goto dr
	}
	be = aj
	bf = aL
	goto k
c6:
	bH = 0
	gK = m.Env.PyObject_Call(m, e, gF, bH)
	a = m.M
	if gK == bH {
		be = bH
		bf = bH
		goto k
	}
	R = gK
	goto a3
c7:
	gI = 0
	gJ = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, e, gF, gI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gJ != 0 {
		R = gJ
		goto a3
	}
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ != 0 {
		goto ds
	}
	lR = m.G1
	lS = m.G19
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetString(m, lT, lR+43629)
	a = m.M
ds:
	be = 0
	bf = gI
	goto k
dp:
	cQ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gL {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gL + 1
dt:
	gM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gM {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gM + 1
du:
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gN {
		goto a4
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gO
	if gO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	aL = cQ
	aj = cR
	gP = b + 96
	gQ = 3
	goto dq
dr:
	gR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gR {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gR + 1
dv:
	bd = m.Env.PyObject_Vectorcall(m, aL, gP, gQ, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	if aj == 0 {
		goto P
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gS {
		goto P
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gT
	if gT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	gU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gU {
		goto a5
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gV
	if gV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	gZ = 0
	if bd == gZ {
		be = gZ
		bf = gW
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g0 {
		goto a7
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g1
	if g1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a7:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g2
	if ah == g2 {
		goto Q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g3 {
		goto Q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g4
	if g4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	if ag == 0 {
		goto R
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g5 {
		goto R
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g6
	if g6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if ai == 0 {
		goto l
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g7 {
		goto l
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g8
	if g8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto l
db:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hd + 1
dw:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < he {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = he + 1
dx:
	mb = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	al = ak
	am = cU
	an = mb
	goto dc
dd:
	bJ = 0
	cW = m.Env.PyObject_Call(m, e, hf, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cW
	if cW == bJ {
		bL = bJ
		bM = bJ
		goto O
	}
	T = cW
	goto df
N:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hi
	hK = hi
	goto dj
de:
	mg = m.Env.PyErr_Occurred(m)
	a = m.M
	if mg != 0 {
		goto N
	}
	mh = m.G1
	mi = m.G19
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	m.Env.PyErr_SetString(m, mj, mh+43629)
	a = m.M
	goto N
dg:
	mn = m.Env.PyObject_GetAttr(m, f, hj)
	a = m.M
	ao = mn
	goto dh
di:
	mo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mp = m.G21
	if mo == mp {
		goto dy
	}
	bj = T
	hp = -2147483646
	ap = 0
	hq = gB
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	mq = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U == 0 {
		bL = ao
		bM = ap
		goto O
	}
	hr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hr {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hr + 1
dA:
	bk = m.Env.PyObject_Vectorcall(m, bj, hq, hp, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	if ap == 0 {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hs {
		goto S
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ht
	if ht != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	hu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hu {
		goto a8
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hv
	if hv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a8:
	hw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hw {
		goto a9
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hx
	if hx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hz {
		goto ba
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hA
	if hA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ba:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	if bk == cY {
		bL = cY
		bM = hy
		goto O
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hB {
		goto bb
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hC
	if hC != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bb:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	if am == hD {
		goto T
	}
	hE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hE {
		goto T
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hF
	if hF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	if al == 0 {
		goto U
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto U
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	bl = 0
	if an == bl {
		aP = bl
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hI {
		aP = bl
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hJ
	if hJ != 0 {
		aP = bl
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aP = bl
	goto f
dy:
	bK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hl {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hl + 1
dB:
	hm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hm {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hm + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		goto bc
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ho
	if ho != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	bj = bK
	hp = 3
	ap = cX
	hq = b + 96
	goto dz
dk:
	hL = m.G1
	Fn4346(m, hL+11360, 467, hL+2225)
	a = m.M
	Fn4347(m, bi, b+156, b+152, b+148)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	hM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hM {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hM + 1
dD:
	mx = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[34])))
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hN + 1
dE:
	hO = 0
	cZ = hO
	hP = hO
	hQ = 1
dF:
	l = *(*int32)(unsafe.Add(a, uint32(k+16+hP<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hR {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hR + 1
dG:
	hS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	my = m.G27
	if hS == my {
		goto bd
	}
	mz = m.G5
	if l == mz {
		goto bd
	}
	hT = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mA
	mB = m.G12
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, hT+21685, b)
	a = m.M
	hU = 0
	ar = cZ
	as = hU
	at = 469
	au = l
	av = k
	aw = hU
	goto d
dH:
	ib = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ib {
		goto be
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ic
	if ic != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	id = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < id {
		goto bf
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ie
	if ie != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bf:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4328(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ii
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4328(m, mQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ii
	Fn4348(m, bi, am, al, an)
	a = m.M
	aP = l
	goto f
dI:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bh:
	mM = m.Env.PyThreadState_Get(m)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4391(m, mM, mN, j, mO)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	ar = l
	as = aq
	at = 473
	au = aq
	av = aq
	aw = aq
	goto d
bd:
	Fn4328(m, cZ)
	a = m.M
	bm = 0
	bn = 470
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[35])))
	aM = Fn4350(m, mF)
	a = m.M
	if aM == bm {
		goto a2
	}
	hV = m.Env.PyObject_HasAttrWithError(m, aM, l)
	a = m.M
	if hV == -1 {
		ar = l
		as = 0
		at = bn
		au = aM
		av = k
		aw = bm
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hW {
		goto bi
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hX
	if hX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	if hV == 0 {
		goto V
	}
	mG = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[35])))
	mH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hZ == 0 {
		goto dJ
	}
	mI = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, j, hY)
	a = m.M
	J = mI
dK:
	if J == 0 {
		goto a2
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[35])))
	aN = Fn4350(m, mL)
	a = m.M
	if aN != 0 {
		goto dL
	}
	ar = l
	as = 0
	at = bn
	au = J
	av = k
	aw = bm
	goto d
V:
	h8 = 1
	if hQ&h8 != 0 {
		cZ = l
		hP = h8
		hQ = 0
		goto dF
	}
	goto dI
dJ:
	mJ = m.Env.PyObject_GetAttr(m, j, hY)
	a = m.M
	J = mJ
	goto dK
dL:
	aO = Fn4538(m, aN, l)
	a = m.M
	if aO == 0 {
		ar = l
		as = aN
		at = bn
		au = J
		av = k
		aw = bm
		goto d
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h0 {
		goto bj
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h1
	if h1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	h2 = 0
	h3 = Fn4491(m, J, aO)
	a = m.M
	if !(h2 <= h3) {
		ar = l
		as = h2
		at = bn
		au = J
		av = k
		aw = aO
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h4 {
		goto bk
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h5
	if h5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < h6 {
		goto bl
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = h7
	if h7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bl:
	if h3 != 0 {
		goto dH
	}
	goto V
	goto V
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cs, b, ct, am, an, aL, cu, aM, cv, o, Q, cw, cx, cy, R int32
	var aN, S, cz, aO, aP, aQ, T, cA, cB, cC, aR, aS, p, cD, ao, q int32
	var cE, aT, ap, aU, aq, aV, cF, r, e, f, aW, cG, cH, j, cI, cJ int32
	var c, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, s, cK, ar, t, cL int32
	var a6, as, a7, a8, H, cM, u, k, cN, a9, cO, cP, cQ, cR, cS, at int32
	var ba, bb, au, cT, bc, av, bd, cU, cV, aw, cW, U, be, V, bf, bg int32
	var cX, bh, cY, bi, W, bj, bk, bl, bm, cZ, bn, c0, bo, c1, c2, bp int32
	var X, bq, br, bs, bt, c3, bu, bv, c4, bw, bx, ax, by, c5, v, g int32
	var h, bz, c6, c7, I, J, bA, bB, ay, az, bC, bD, l, w, Y, Z int32
	var bE, x, bF, bG, bH, bI, c8, bJ, bK, bL, bM, bN, bO, c9, da, bP int32
	var K, db, y, n, dc, bQ, dd, de, df, dg, dh, aA, bR, aB, bS, di int32
	var bT, aC, bU, dj, dk, aD, dl, aa, bV, ab, bW, bX, dm, bY, dn, bZ int32
	var ac, b0, b1, b2, b3, b4, b5, aE, b6, b7, ad, b8, b9, ca, cb, L int32
	var N, ae, cc, cd, aF, ce, do, cf, cg, aG, ch, ci, cj, ck, aH, aI int32
	var aJ, C, D, E, F, dp, af, ag, ah, ai, aj, ak, cl, cm, z, A int32
	var B, cn, co, i, d, al, cp, cq, cr, O, P int32
	var dq int64
	_, _ = cy, cC
	aK = 0
	cs = m.G0
	b = cs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	ct = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 66634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 104833
	cA = m.G12
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+104287, b)
	a = m.M
b:
	cr = m.G1
	Fn4346(m, cr+66627, 967, cr+2225)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 64
	return O
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if al == 0 {
		O = i
		P = d
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		O = i
		P = d
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		O = i
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = i
	P = d
	goto e
S:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ao = cD
T:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if q == 0 {
		goto U
	}
	cE = m.G5
	if q != cE {
		goto V
	}
U:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aT != 0 {
		ao = aT
		goto T
	}
	ap = 0
	r = ap
	e = ap
	f = ap
W:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	j = Fn4343(m, cH, b+56, 1)
	a = m.M
	if j == 0 {
		goto f
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	c = Fn4349(m, j, cJ)
	a = m.M
	if c == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if f == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j != 0 {
		goto Y
	}
	a5 = 973
Z:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ar = cK
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto ab
	}
	cL = m.G5
	if t != cL {
		goto ac
	}
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto aa
	}
	as = 0
	v = as
	g = as
	h = as
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G21
	if c6 != c7 {
		l = 0
		w = c
		Y = b + 60
		Z = -2147483647
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bA + 1
af:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
ag:
	ay = 2
	az = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	w = I
	Y = az
	Z = ay
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bE = 0
	x = Fn4371(m, w, Y, Z, bE)
	a = m.M
	if l == bE {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	c8 = m.G1
	if x == 0 {
		goto ah
	}
	if h == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	c9 = m.G5
	if x == c9 {
		goto c
	}
	da = m.G1
	bP = Fn4550(m, x, 2, 0)
	a = m.M
	if bP != 0 {
		ai = x
		aj = bP
		ak = c
		goto ai
	}
	C = x
	D = da + 2225
	E = 982
	F = c
d:
	dp = m.G1
	Fn4346(m, dp+66627, E, D)
	a = m.M
	af = C
	ag = 0
	ah = F
K:
	if ah == 0 {
		z = af
		A = ag
		B = b
		goto t
	}
	ai = af
	aj = ag
	ak = ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		z = ai
		A = aj
		B = b
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		z = ai
		A = aj
		B = b
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ai
	A = aj
	B = b
t:
	if z == 0 {
		i = A
		d = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		i = A
		d = B
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		i = A
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	d = B
	goto a
aj:
	if o == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	cz = m.G5
	if S != cz {
		goto S
	}
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		i = aO
		d = b
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	i = aQ
	d = b
	goto a
G:
	if l2 != 1 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = R
	goto u
H:
	cu = m.G1
	aM = 0
	cv = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, am, cu+66634, aM)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < aM {
		goto aj
	}
	if l2 != 0 {
		S = o
		goto u
	}
	if o != 0 {
		S = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 66634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 104833
	cw = m.G12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, Q+104287, b+32)
	a = m.M
	goto b
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto H
V:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
an:
	cF = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cF
	f = aq
	goto W
v:
	C = 0
	D = aH
	E = aI
	F = aJ
	goto d
L:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	aH = ch
	aI = ci
	aJ = cj
	goto v
ao:
	ce = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	do = m.G1
	cf = do + 2225
	cg = 973
	aG = 0
	if ce != 0 {
		C = aG
		D = cf
		E = cg
		F = aG
		goto d
	}
	ch = cf
	ci = cg
	cj = aG
	ck = e
	goto L
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = by + 1
aq:
	c5 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	v = t
	g = c5
	h = ax
	goto ad
f:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cM = m.G3
	if H == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if u != k {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	V = H
as:
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	cX = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bh {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bh + 1
at:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	if W == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cZ = m.G5
	if e == 0 {
		i = cZ
		d = b
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = m.G5
	if 1073741823 < bn {
		i = c0
		d = b
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	c1 = m.G5
	if bo != 0 {
		i = c1
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c2 = m.G5
	i = c2
	d = b
	goto a
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
Y:
	a5 = 0
	goto Z
g:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	if X == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	c3 = m.G1
	bu = 973
	bv = 0
	if e != 0 {
		goto au
	}
	aH = c3 + 2225
	aI = bu
	aJ = bv
	goto v
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if a9&67108864 == 0 {
		goto av
	}
	cO = Fn4368(m, u, k)
	a = m.M
	aw = cO
M:
	if aw == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	U = cW
N:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = be
	if U == be {
		goto w
	}
	V = U
	goto as
av:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < a9 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ba < 1 {
		goto g
	}
	bb = ba
	au = at + 16
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == k {
		U = H
		goto N
	}
	bc = bb + -1
	if bc == 0 {
		goto g
	}
	bb = bc
	au = au + 4
	goto ax
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	aw = cV
	goto M
aw:
	av = u
ay:
	if av == 0 {
		goto az
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bd != k {
		av = bd
		goto ay
	}
	U = H
	goto N
az:
	cU = m.G18
	aw = base.B2i32(k == cU)
	goto M
au:
	c4 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto ao
	}
	aH = c4 + 2225
	aI = bu
	aJ = bv
	goto v
aA:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	af = aF
	ag = aF
	ah = c
	goto K
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	if ad == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if x != 0 {
		goto aB
	}
	L = 978
aC:
	if x != 0 {
		goto aD
	}
	N = c8 + 2225
aE:
	ae = 0
	if g == ae {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == 0 {
		ch = N
		ci = L
		cj = c
		ck = g
		goto L
	}
	C = ae
	D = N
	E = L
	F = c
	goto d
c:
	aE = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b6 <= 1073741823 {
		goto aA
	}
	af = aE
	ag = aE
	ah = c
	goto K
ah:
	K = *(*int32)(unsafe.Add(a, uint32(s)+88))
	db = m.G34
	if K == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if y != n {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	ab = K
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	dm = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bY {
		goto aH
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bY + 1
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ac == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dc)+84))
	if bQ&67108864 == 0 {
		goto aI
	}
	dd = Fn4368(m, y, n)
	a = m.M
	aD = dd
O:
	if aD == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+88))
	aa = dl
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bV
	if aa == bV {
		goto D
	}
	ab = aa
	goto aG
aI:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	if -1 < bQ {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dg&1073741824 == 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dh&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aA == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bR < 1 {
		goto i
	}
	aB = aA + 16
	bS = bR
aK:
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if di == n {
		aa = K
		goto P
	}
	bT = bS + -1
	if bT == 0 {
		goto i
	}
	aB = aB + 4
	bS = bT
	goto aK
j:
	dk = m.Env.PyErr_GivenExceptionMatches(m, y, n)
	a = m.M
	aD = dk
	goto O
aJ:
	aC = y
aL:
	if aC == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bU != n {
		aC = bU
		goto aL
	}
	aa = K
	goto P
aM:
	dj = m.G18
	aD = base.B2i32(n == dj)
	goto O
aB:
	L = a5
	goto aC
aD:
	N = 0
	goto aE
}
func Fn5352(m *base.Module, l0 int32) int32 {
	a := m.M
	var iC, c, iD, cz, iE, iF, iG, cA, cB, bx, bN, cC, cD, cE, cF, cG int32
	var cH, bO, iH, iI, iJ, iK, bP, cI, bQ, cJ, iL, cK, bR, iM, cL, iN int32
	var cM, cN, cO, cP, cQ, cR, cS, bS, D, a7, cT, cU, bT, iO, iP, aB int32
	var by, an, iQ, iR, cV, cW, iS, cX, cY, bU, a8, iT, iU, bV, bz, bW int32
	var bX, bA, bB, bY, bC, bZ, b0, iV, iW, cZ, c0, bD, iX, bE, c1, c2 int32
	var iY, c3, c4, iZ, S, c5, i0, c6, i1, c7, i2, c8, i3, c9, i4, da int32
	var i5, db, i6, dc, i7, dd, i8, de, df, dg, b1, b2, i9, ja, jb, dh int32
	var bF, jc, di, jd, dj, je, jf, dk, a9, dl, dm, dn, do, jg, jh, b3 int32
	var ji, jj, jk, dp, dq, dr, ds, dt, du, dv, jl, jm, jn, jo, jp, b4 int32
	var jq, jr, js, jt, b5, ju, jv, dw, jw, jx, jy, jz, jA, jB, jC, ba int32
	var jD, jE, jF, jG, ah, jH, s, bG, dx, dy, dz, ai, dA, aC, dB, jI int32
	var jJ, jK, dC, dD, aD, dE, jL, jM, jN, dF, dG, aE, dH, jO, jP, jQ int32
	var dI, dJ, aF, dK, jR, jS, jT, dL, dM, dN, dO, bH, jU, jV, jW, jX int32
	var E, b6, dP, dQ, aG, dR, aH, dS, jY, jZ, j0, dT, dU, aI, dV, j1 int32
	var j2, j3, dW, dX, aJ, dY, j4, j5, j6, dZ, d0, d1, d2, b7, j7, j8 int32
	var j9, T, d3, d4, bI, d5, aK, d6, ka, kb, kc, d7, d8, aL, d9, kd int32
	var ke, kf, ea, eb, ec, ed, b8, kg, kh, ki, U, ee, ef, bJ, eg, aM int32
	var eh, kj, kk, kl, ei, ej, aN, ek, km, kn, ko, el, em, en, eo, ep int32
	var kp, kq, ao, eq, kr, er, aO, es, ks, kt, ku, et, eu, ev, ew, ex int32
	var kv, kw, ap, ey, kx, ez, aP, eA, ky, kz, kA, eB, eC, eD, eE, eF int32
	var kB, kC, aq, eG, kD, eH, aQ, eI, kE, kF, kG, eJ, eK, eL, eM, eN int32
	var kH, kI, ar, eO, kJ, eP, aR, eQ, kK, kL, kM, eR, eS, eT, eU, eV int32
	var kN, kO, as, eW, kP, eX, aS, eY, kQ, kR, kS, eZ, e0, e1, e2, b9 int32
	var kT, kU, kV, V, e3, e4, bK, e5, aT, e6, kW, kX, kY, e7, e8, aU int32
	var e9, kZ, k0, k1, fa, fb, fc, fd, aV, k2, k3, k4, k5, k6, aW, bb int32
	var k7, k8, k9, la, ca, fe, aX, lb, lc, ld, ff, fg, fh, fi, fj, le int32
	var lf, aY, cb, cc, lg, lh, at, fk, aZ, fl, fm, fn, fo, fp, fq, fr int32
	var li, lj, lk, fs, ft, fu, ll, lm, bc, fv, ln, lo, a0, fw, fx, cd int32
	var fy, lp, lq, lr, fz, fA, ce, ls, lt, lu, b, F, q, cf, lv, lw int32
	var lx, ly, l, fB, fC, lz, lA, lB, fD, fE, lC, lD, lE, fF, fG, lF int32
	var lG, lH, fH, fI, lI, lJ, lK, fJ, fK, lL, lM, lN, fL, fM, lO, lP int32
	var lQ, fN, fO, lR, lS, lT, fP, fQ, lU, lV, lW, fR, bd, lX, lY, lZ int32
	var l1, I, l2, l3, cg, fS, fT, fU, fV, fW, fX, fY, l4, l5, l6, fZ int32
	var l7, l8, f0, f1, f2, f3, bL, Z, f4, f5, l9, ma, mb, ch, be, mc int32
	var md, me, mf, aa, mg, bf, mh, mi, mj, f6, mk, ml, f7, f8, f9, ga int32
	var bg, ab, gb, gc, mm, mn, mo, ci, bh, mp, mq, mr, ms, au, mt, bi int32
	var cj, mu, mv, av, gd, ge, mw, mx, my, gf, mz, mA, gg, gh, gi, gj int32
	var a1, G, gk, gl, mB, mC, mD, gm, gn, mE, mF, mG, gp, gq, mH, mI int32
	var mJ, ck, bj, mK, mL, mM, mN, ac, mO, bk, mP, mQ, mR, gr, mS, mT int32
	var gs, gt, gu, gv, aw, y, gw, gx, mU, mV, mW, gy, gz, mX, mY, mZ int32
	var gA, gB, m0, m1, m2, cl, gC, m3, m4, m5, bl, m6, m7, m8, m9, ad int32
	var na, bm, nb, nc, nd, gD, ne, nf, gE, gF, gG, gH, ax, z, gI, gJ int32
	var ng, nh, ni, gK, gL, nj, nk, nl, gM, gN, nm, nn, no, gO, gP, np int32
	var nq, nr, cm, bn, ns, nt, nu, nv, W, nw, nx, cn, gQ, bo, ny, nz int32
	var nA, gR, nB, nC, gS, gT, gU, gV, ay, A, gW, gX, nD, nE, nF, gY int32
	var gZ, nG, nH, nI, g0, g1, nJ, nK, nL, g2, g3, nM, nN, nO, co, bp int32
	var nP, nQ, nR, nS, X, nT, nU, cp, g4, bq, nV, nW, nX, g5, nY, nZ int32
	var g6, g7, g8, g9, az, B, ha, hb, n0, n1, n2, hc, hd, n3, n4, n5 int32
	var he, hf, n6, n7, n8, hg, hh, n9, oa, ob, cq, br, oc, od, oe, of int32
	var ae, og, bs, oh, oi, oj, hi, ok, ol, hj, hk, hl, hm, a2, H, hn int32
	var ho, om, on, oo, hp, hq, op, oq, or, hr, hs, os, ot, ou, cr, bt int32
	var ov, ow, ox, oy, af, oz, bu, oA, oB, oC, ht, oD, oE, hu, hv, hw int32
	var hx, ag, r, hy, hz, oF, oG, oH, hA, hB, oI, oJ, oK, hC, hD, oL int32
	var oM, oN, hE, hF, oO, oP, oQ, hG, hH, oR, oS, oT, hI, hJ, oU, oV int32
	var oW, hK, bv, oX, oY, oZ, o0, Y, a3, a4, a5, hL, o1, o2, cs, hM int32
	var bw, o3, o4, o5, hN, o6, o7, hO, hP, hQ, hR, hS, hT, o8, o9, aA int32
	var pa, hU, hV, pb, pc, pd, hW, hX, hY, hZ, a6, h0, h1, pe, pf, pg int32
	var h2, h3, n, o, p, h4, h5, h6, J, K, L, N, O, P, Q, R int32
	var h7, h8, h9, ia, ib, f, g, ic, h, i, j, k, id, t, u, v int32
	var C, w, x, ie, ig, ih, ii, aj, ak, al, am, ij, ik, il, im, in int32
	var io, ip, ct, cu, iq, ir, ph, pi, pj, cv, cw, is, it, iu, iv, iw int32
	var d, e, pk, ix, pl, pm, cx, iy, bM, pn, iz, iA, po, pp, pq, pr int32
	var ps, pt, iB, cy int32
	var pu, pv int64
	_, _, _, _, _, _, _, _, _, _, _, _ = iL, l2, mg, mt, mO, na, nw, nT, og, oz, o1, pa
	iC = m.G0
	c = iC - 256
	m.G0 = c
	iD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[39])))
	if cz == 0 {
		goto aG
	}
	if cz != l0 {
		goto aH
	}
	cy = 0
x:
	m.G0 = c + 256
	return cy
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
aI:
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[39]))) = l0
	bx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[40]))) = bx
	bN = 0
	if bx != 0 {
		goto aJ
	}
	d = bN
	e = 1
a:
	pk = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[39])))
	if ix == 0 {
		goto aK
	}
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[40])))
	if d^1|base.B2i32(pm == 0) != 0 {
		bM = ix
		goto aL
	}
	cx = m.G1
	Fn5366(m, cx+15950, e, cx+1486)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[39])))
	if iy == 0 {
		goto j
	}
	bM = iy
aL:
	pn = m.G1
	*(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[39]))) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iz {
		goto j
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iA
	if iA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
j:
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[39])))
	if pt != 0 {
		goto aM
	}
	iB = -1
aN:
	cy = iB
	goto x
aH:
	iE = m.G1
	iF = m.G6
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.Env.PyErr_SetString(m, iG, iE+100334)
	a = m.M
	cy = -1
	goto x
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cC + 1
aO:
	cD = m.G1
	cE = m.Env.PyImport_AddModuleRef(m, cD+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[41]))) = cE
	if cE == 0 {
		d = bN
		e = 1
		goto a
	}
	cF = m.G1
	cG = m.Env.PyImport_AddModuleRef(m, cF+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[42]))) = cG
	if cG == 0 {
		d = bN
		e = 1
		goto a
	}
	cH = 0
	bO = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[41])))
	iJ = m.Env.PyObject_SetAttrString(m, iH, bO+84169, iI)
	a = m.M
	if !(cH <= iJ) {
		d = cH
		e = 1
		goto a
	}
	iK = m.G7
	bP = *(*int32)(unsafe.Add(a, uint32(iK)))
	if bP&-65536 == 51314688 {
		goto aP
	}
	cI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bP)>>(uint(cI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ + 15955
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ + 46433
	cJ = c + 48
	iL = m.Env.PyOS_snprintf(m, cJ, int32(200), bQ+68343, c+cI)
	a = m.M
	cK = 1
	bR = 0
	iM = m.Env.PyErr_WarnEx(m, bR, cJ, cK)
	a = m.M
	if iM < bR {
		d = bR
		e = cK
		goto a
	}
aP:
	cL = 0
	iN = m.G1
	cM = m.Env.PyTuple_New(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[43]))) = cM
	if cM == 0 {
		d = cL
		e = 1
		goto a
	}
	cN = 0
	cO = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, cO+104833, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44]))) = cP
	if cP == 0 {
		d = cN
		e = 1
		goto a
	}
	cQ = 0
	cR = m.G1
	cS = m.Env.PyUnicode_FromStringAndSize(m, cR+104833, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[45]))) = cS
	if cS == 0 {
		d = cQ
		e = 1
		goto a
	}
	bS = 0
	D = m.Env.PyBytes_FromStringAndSize(m, bS, int32(2311))
	a = m.M
	if D == bS {
		d = bS
		e = 1
		goto a
	}
	a7 = D + 16
	cT = 0
	cU = cT
	bT = cT
aQ:
	iO = m.G1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+421200+bT))))
	aB = cU
	by = iP | 65280
	an = bT + 1
aR:
	if by&1 == 0 {
		goto aS
	}
	iQ = m.G1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+421200+an))))
	*(*uint8)(unsafe.Add(a, uint32(a7+aB))) = uint8(iR)
	cV = 1
	bA = aB + cV
	bB = an + cV
aT:
	if 2311 <= uint32(bA) {
		goto aU
	}
	if by&512 == 0 {
		cU = bA
		bT = bB
		goto aQ
	}
	aB = bA
	by = int32(uint32(by) >> 1)
	an = bB
	goto aR
aU:
	if bB != 1594 {
		goto aV
	}
	bY = 0
	bC = bY
	bZ = bY
	b0 = bY
aW:
	iV = m.G1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+420624+bC))))
	cZ = iW & 63
	c0 = 0
	bD = m.Env.PyUnicode_DecodeUTF8(m, a7+bZ, cZ, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bD
	if bD == c0 {
		bE = bD
		goto y
	}
	if uint32(b0) < 22 {
		bE = bD
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = iX
y:
	if bE != 0 {
		goto aX
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	iw = 1
aY:
	d = 0
	e = iw
	goto a
aS:
	cW = an + 2
	iS = m.G1
	cX = iS + 421200 + an
	cY = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	bU = cY & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+1))))
	if cY <= -1 {
		goto aZ
	}
	bV = cW
	bz = a8
	bW = bU
A:
	bX = bz + 3
	if bX == 0 {
		goto a0
	}
	base.MemoryCopy(m, a7+aB, a7+(aB-(bW+bz))+-3, bX)
a0:
	bA = bX + aB
	bB = bV
	goto aT
aZ:
	if !(base.I32_extend8_s(a8) < 0) {
		bV = cW
		bz = a8 & 31
		bW = a8<<2&384 + bU
		goto A
	}
	iT = m.G1
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+421200+an+2))))
	bV = an + 3
	bz = iU
	bW = a8<<7&16256 + bU
	goto A
B:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = iu
	e = iv
	goto a
aV:
	ph = m.G1
	pi = m.G6
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	m.Env.PyErr_SetString(m, pj, ph+67512)
	a = m.M
	cv = 1
	cw = 0
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < is {
		d = cw
		e = cv
		goto a
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = it
	if it != 0 {
		d = cw
		e = cv
		goto a
	}
	iu = cw
	iv = cv
	goto B
a1:
	iZ = m.G1
	S = a7 + c3
	c5 = m.Env.PyBytes_FromStringAndSize(m, S, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[46]))) = c5
	if c5 == 0 {
		goto i
	}
	i0 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, S+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47]))) = c6
	if c6 == 0 {
		goto i
	}
	i1 = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, S+142, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[48]))) = c7
	if c7 == 0 {
		goto i
	}
	i2 = m.G1
	c8 = m.Env.PyBytes_FromStringAndSize(m, S+195, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[49]))) = c8
	if c8 == 0 {
		goto i
	}
	i3 = m.G1
	c9 = m.Env.PyBytes_FromStringAndSize(m, S+219, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[50]))) = c9
	if c9 == 0 {
		goto i
	}
	i4 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, S+252, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[51]))) = da
	if da == 0 {
		goto i
	}
	i5 = m.G1
	db = m.Env.PyBytes_FromStringAndSize(m, S+285, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52]))) = db
	if db == 0 {
		goto i
	}
	i6 = m.G1
	dc = m.Env.PyBytes_FromStringAndSize(m, S+308, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[53]))) = dc
	if dc == 0 {
		goto i
	}
	i7 = m.G1
	dd = m.Env.PyBytes_FromStringAndSize(m, S+497, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[54]))) = dd
	if dd == 0 {
		goto i
	}
	i8 = m.G1
	de = m.Env.PyBytes_FromStringAndSize(m, S+550, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[55]))) = de
	if de == 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	b1 = 172
a2:
	b2 = 1
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9+922516+b1)))
	jb = m.Env.PyObject_Hash(m, ja)
	a = m.M
	if jb == -1 {
		iw = b2
		goto aY
	}
	dh = b1 + 4
	if dh != 780 {
		b1 = dh
		goto a2
	}
	bF = 0
	jc = m.G1
	di = m.Env.PyLong_FromLong(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[56]))) = di
	if di == bF {
		d = bF
		e = b2
		goto a
	}
	jd = m.G1
	dj = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[57]))) = dj
	if dj == 0 {
		d = bF
		e = b2
		goto a
	}
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je != 0 {
		goto e
	}
	jf = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = jf
	dk = 1
	a9 = m.Env.PyTuple_Pack(m, dk, c)
	a = m.M
	if a9 == 0 {
		goto a3
	}
	dl = m.G1
	dm = Fn5353(m, 0, dl+755184, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[58]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dn {
		b3 = dm
		goto a4
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = do
	if do != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a5:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[58])))
	b3 = jh
a4:
	if b3 != 0 {
		dp = b3
		goto D
	}
a3:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto a6
	}
	d = dk
	e = 1
	goto a
aX:
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(iY+922516+bC+172))) = bE
	c3 = bZ + cZ
	c4 = b0 + 1
	if c4 != 142 {
		bC = bC + 4
		bZ = c3
		b0 = c4
		goto aW
	}
	goto a1
i:
	ct = 1
	cu = 0
	iq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iq {
		d = cu
		e = ct
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ir
	if ir == 0 {
		iu = cu
		iv = ct
		goto B
	}
	d = cu
	e = ct
	goto a
e:
	ip = 1
	d = ip
	e = ip
	goto a
D:
	dq = m.G1
	dr = 0
	ds = Fn5353(m, dp, dq+755272, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[59]))) = ds
	if ds == dr {
		goto a7
	}
	dt = m.G1
	du = 0
	dv = Fn5353(m, du, dt+755292, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[60]))) = dv
	if dv != 0 {
		goto a8
	}
a7:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		goto e
	}
a8:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm != 0 {
		goto e
	}
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn != 0 {
		goto e
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[61])))
	if jp == 0 {
		goto a9
	}
	b4 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[39])))
	jr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	js = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[63])))
	jt = m.Env.PyObject_SetAttr(m, jq, jr, js)
	a = m.M
	if jt < 0 {
		goto e
	}
a9:
	b5 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b5 == 0 {
		goto e
	}
	ju = m.G1
	jv = m.Env.PyDict_GetItemString(m, b5, ju+15955)
	a = m.M
	if jv != 0 {
		goto ba
	}
	dw = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	jx = m.Env.PyDict_SetItemString(m, b5, dw+15955, jw)
	a = m.M
	if jx < 0 {
		goto e
	}
ba:
	jy = Fn5354(m)
	a = m.M
	if jy < 0 {
		goto e
	}
	jz = Fn5355(m)
	a = m.M
	if jz < 0 {
		goto e
	}
	jA = Fn5356(m)
	a = m.M
	if jA < 0 {
		goto e
	}
	jB = Fn5357(m)
	a = m.M
	if jB < 0 {
		goto e
	}
	jC = Fn5358(m)
	a = m.M
	if jC < 0 {
		goto e
	}
	ba = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jG
	ah = 1
	jH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	s = Fn5359(m, jH, c+48, 4)
	a = m.M
	if s != 0 {
		goto bb
	}
	d = ah
	e = 3
	goto a
a6:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[58])))
	dp = jk
	goto D
bb:
	bG = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[67])))
	dy = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[65])))
	ai = 3
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[64])))
	aC = Fn5360(m, s, dA)
	a = m.M
	if aC == 0 {
		f = ai
		g = s
		goto b
	}
	dB = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[40])))
	jK = m.Env.PyDict_SetItem(m, jJ, dA, aC)
	a = m.M
	if jK < dB {
		O = ai
		P = aC
		Q = dB
		R = s
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	aD = Fn5360(m, s, dz)
	a = m.M
	if aD == 0 {
		f = ai
		g = s
		goto b
	}
	dE = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[40])))
	jN = m.Env.PyDict_SetItem(m, jM, dz, aD)
	a = m.M
	if jN < dE {
		O = ai
		P = aD
		Q = dE
		R = s
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	aE = Fn5360(m, s, dy)
	a = m.M
	if aE == 0 {
		f = ai
		g = s
		goto b
	}
	dH = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[40])))
	jQ = m.Env.PyDict_SetItem(m, jP, dy, aE)
	a = m.M
	if jQ < dH {
		O = ai
		P = aE
		Q = dH
		R = s
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	aF = Fn5360(m, s, dx)
	a = m.M
	if aF == 0 {
		f = ai
		g = s
		goto b
	}
	dK = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[40])))
	jT = m.Env.PyDict_SetItem(m, jS, dx, aF)
	a = m.M
	if jT < dK {
		J = ai
		K = aF
		L = s
		N = dK
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[72])))
	E = Fn5359(m, jX, c+48, 3)
	a = m.M
	if E != 0 {
		goto bc
	}
	d = ah
	e = 4
	goto a
l:
	if am == 0 {
		goto m
	}
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ij {
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ik
	if ik != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	il = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < il {
		goto n
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = im
	if im != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if ak == 0 {
		d = ah
		e = aj
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < in {
		d = ah
		e = aj
		goto a
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = io
	if io != 0 {
		d = ah
		e = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = ah
	e = aj
	goto a
f:
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ie {
		goto J
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ig
	if ig != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if u == 0 {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aj = t
	ak = v
	al = w
	am = x
	goto l
c:
	id = 0
	t = h
	u = id
	v = i
	C = j
	w = k
	x = id
	goto f
b:
	ic = 0
	h = f
	i = ic
	j = g
	k = ic
	goto c
K:
	t = h7
	u = h8
	v = h9
	C = ia
	w = ib
	x = 0
	goto f
g:
	h7 = O
	h8 = P
	h9 = Q
	ia = R
	ib = 0
	goto K
h:
	h7 = J
	h8 = K
	h9 = 0
	ia = L
	ib = N
	goto K
bc:
	b6 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[71])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[70])))
	aG = 4
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[69])))
	aH = Fn5360(m, E, dR)
	a = m.M
	if aH == 0 {
		f = aG
		g = E
		goto b
	}
	dS = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[40])))
	j0 = m.Env.PyDict_SetItem(m, jZ, dR, aH)
	a = m.M
	if j0 < dS {
		O = aG
		P = aH
		Q = dS
		R = E
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = Fn5360(m, E, dQ)
	a = m.M
	if aI == 0 {
		f = aG
		g = E
		goto b
	}
	dV = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[40])))
	j3 = m.Env.PyDict_SetItem(m, j2, dQ, aI)
	a = m.M
	if j3 < dV {
		O = aG
		P = aI
		Q = dV
		R = E
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = Fn5360(m, E, dP)
	a = m.M
	if aJ == 0 {
		f = aG
		g = E
		goto b
	}
	dY = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[40])))
	j6 = m.Env.PyDict_SetItem(m, j5, dP, aJ)
	a = m.M
	if j6 < dY {
		J = aG
		K = aJ
		L = E
		N = dY
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	b7 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	T = Fn5359(m, j9, c+48, 2)
	a = m.M
	if T == 0 {
		d = ah
		e = 6
		goto a
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	bI = 6
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[73])))
	aK = Fn5360(m, T, d5)
	a = m.M
	if aK == 0 {
		f = bI
		g = T
		goto b
	}
	d6 = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[40])))
	kc = m.Env.PyDict_SetItem(m, kb, d5, aK)
	a = m.M
	if kc < d6 {
		O = bI
		P = aK
		Q = d6
		R = T
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		goto P
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	aL = Fn5360(m, T, d4)
	a = m.M
	if aL == 0 {
		f = bI
		g = T
		goto b
	}
	d9 = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[40])))
	kf = m.Env.PyDict_SetItem(m, ke, d4, aL)
	a = m.M
	if kf < d9 {
		J = bI
		K = aL
		L = T
		N = d9
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ea {
		goto Q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eb
	if eb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ec {
		goto R
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ed
	if ed != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	b8 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[78])))
	U = Fn5359(m, ki, c+48, 2)
	a = m.M
	if U == 0 {
		d = ah
		e = 7
		goto a
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[77])))
	bJ = 7
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[76])))
	aM = Fn5360(m, U, eg)
	a = m.M
	if aM == 0 {
		f = bJ
		g = U
		goto b
	}
	eh = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[40])))
	kl = m.Env.PyDict_SetItem(m, kk, eg, aM)
	a = m.M
	if kl < eh {
		O = bJ
		P = aM
		Q = eh
		R = U
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	aN = Fn5360(m, U, ef)
	a = m.M
	if aN == 0 {
		f = bJ
		g = U
		goto b
	}
	ek = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[40])))
	ko = m.Env.PyDict_SetItem(m, kn, ef, aN)
	a = m.M
	if ko < ek {
		J = bJ
		K = aN
		L = U
		N = ek
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	ep = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[80])))
	ao = Fn5359(m, kq, c+48, 1)
	a = m.M
	if ao == 0 {
		d = 1
		e = 8
		goto a
	}
	eq = 8
	kr = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[79])))
	aO = Fn5360(m, ao, er)
	a = m.M
	if aO == 0 {
		f = eq
		g = ao
		goto b
	}
	es = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[40])))
	ku = m.Env.PyDict_SetItem(m, kt, er, aO)
	a = m.M
	if ku < es {
		J = eq
		K = aO
		L = ao
		N = es
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	ev = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	ex = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[82])))
	ap = Fn5359(m, kw, c+48, 1)
	a = m.M
	if ap == 0 {
		d = 1
		e = 9
		goto a
	}
	ey = 9
	kx = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[81])))
	aP = Fn5360(m, ap, ez)
	a = m.M
	if aP == 0 {
		f = ey
		g = ap
		goto b
	}
	eA = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[40])))
	kA = m.Env.PyDict_SetItem(m, kz, ez, aP)
	a = m.M
	if kA < eA {
		J = ey
		K = aP
		L = ap
		N = eA
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto X
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
X:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto Y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eE
	if eE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	eF = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[84])))
	aq = Fn5359(m, kC, c+48, 1)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	eG = 10
	kD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[83])))
	aQ = Fn5360(m, aq, eH)
	a = m.M
	if aQ == 0 {
		f = eG
		g = aq
		goto b
	}
	eI = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[40])))
	kG = m.Env.PyDict_SetItem(m, kF, eH, aQ)
	a = m.M
	if kG < eI {
		J = eG
		K = aQ
		L = aq
		N = eI
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	eL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	eN = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[86])))
	ar = Fn5359(m, kI, c+48, 1)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	eO = 11
	kJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[85])))
	aR = Fn5360(m, ar, eP)
	a = m.M
	if aR == 0 {
		f = eO
		g = ar
		goto b
	}
	eQ = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[40])))
	kM = m.Env.PyDict_SetItem(m, kL, eP, aR)
	a = m.M
	if kM < eQ {
		J = eO
		K = aR
		L = ar
		N = eQ
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eR {
		goto ab
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eS
	if eS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	eT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eT {
		goto ac
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eU
	if eU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	eV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[88])))
	as = Fn5359(m, kO, c+48, 1)
	a = m.M
	if as == 0 {
		d = 1
		e = 12
		goto a
	}
	eW = 12
	kP = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[87])))
	aS = Fn5360(m, as, eX)
	a = m.M
	if aS == 0 {
		f = eW
		g = as
		goto b
	}
	eY = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[40])))
	kS = m.Env.PyDict_SetItem(m, kR, eX, aS)
	a = m.M
	if kS < eY {
		J = eW
		K = aS
		L = as
		N = eY
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ad:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto ae
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	b9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[91])))
	V = Fn5359(m, kV, c+48, 2)
	a = m.M
	if V == 0 {
		d = 1
		e = 13
		goto a
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[90])))
	bK = 13
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[89])))
	aT = Fn5360(m, V, e5)
	a = m.M
	if aT == 0 {
		f = bK
		g = V
		goto b
	}
	e6 = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[40])))
	kY = m.Env.PyDict_SetItem(m, kX, e5, aT)
	a = m.M
	if kY < e6 {
		O = bK
		P = aT
		Q = e6
		R = V
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
af:
	aU = Fn5360(m, V, e4)
	a = m.M
	if aU == 0 {
		f = bK
		g = V
		goto b
	}
	e9 = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[40])))
	k1 = m.Env.PyDict_SetItem(m, k0, e4, aU)
	a = m.M
	if k1 < e9 {
		J = bK
		K = aU
		L = V
		N = e9
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto ag
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fb
	if fb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ag:
	fc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aV = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k5
	pu = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pu
	k6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[97])))
	aW = Fn5359(m, k6, c+48, 6)
	a = m.M
	if aW == 0 {
		d = 1
		e = 14
		goto a
	}
	bb = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = la
	pv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pv
	ca = 0
bd:
	fe = *(*int32)(unsafe.Add(a, uint32(c+48+ca)))
	aX = Fn5360(m, aW, fe)
	a = m.M
	if aX == 0 {
		goto ai
	}
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[40])))
	ld = m.Env.PyDict_SetItem(m, lc, fe, aX)
	a = m.M
	if ld < 0 {
		goto ai
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	fh = ca + 4
	if fh != 24 {
		ca = fh
		goto bd
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[71])))
	aY = Fn5361(m, lf)
	a = m.M
	if aY != 0 {
		goto be
	}
	d = 1
	e = 16
	goto a
al:
	h = h5
	i = h6
	j = b
	k = 0
	goto c
d:
	h4 = 0
	t = n
	u = h4
	v = o
	C = b
	w = h4
	x = p
	goto f
ai:
	O = 14
	P = aX
	Q = 0
	R = aW
	goto g
be:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cb
	cc = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lh
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[100])))
	if at == cb {
		fp = aY
		goto bf
	}
	fk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fk {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fk + 1
bg:
	aZ = m.Env.PyObject_Vectorcall(m, aY, c+52, int32(-2147483647), at)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fl {
		goto am
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fm
	if fm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	fn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fn {
		goto an
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fo
	if fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	if aZ != 0 {
		goto bh
	}
	fp = 0
bf:
	aj = 16
	ak = 0
	al = cb
	am = fp
	goto l
bh:
	fq = 0
	fr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	lj = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[98])))
	lk = m.Env.PyDict_SetItem(m, li, lj, aZ)
	a = m.M
	if !(fq <= lk) {
		h = 16
		i = fq
		j = aZ
		k = 0
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fs {
		goto ao
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ft
	if ft != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	fu = 17
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[70])))
	bc = Fn5361(m, lm)
	a = m.M
	if bc == 0 {
		d = 1
		e = fu
		goto a
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fv
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lo
	a0 = Fn5362(m, bc, c+52, -2147483647, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ap:
	if a0 == 0 {
		d = 1
		e = fu
		goto a
	}
	cd = 0
	fy = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[40])))
	lq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[101])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, a0)
	a = m.M
	if !(cd <= lr) {
		h = 17
		i = cd
		j = a0
		k = 0
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aq:
	ce = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[99])))
	lt = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[102])))
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[103])))
	b = Fn5363(m, ls, lt, lu)
	a = m.M
	if b == 0 {
		d = 1
		e = 20
		goto a
	}
	F = 23
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		h5 = F
		h6 = cd
		goto al
	}
	cf = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[104])))
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, q, lw, lx)
	a = m.M
	if ly < cf {
		h = F
		i = cf
		j = b
		k = q
		goto c
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		h = F
		i = cf
		j = b
		k = q
		goto c
	}
	fB = 0
	fC = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[105])))
	lA = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[98])))
	lB = m.Env.PyDict_SetItem(m, l, lz, lA)
	a = m.M
	if !(fB <= lB) {
		t = F
		u = 0
		v = fB
		C = b
		w = q
		x = l
		goto f
	}
	fD = 0
	fE = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[106])))
	lD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[107])))
	lE = m.Env.PyDict_SetItem(m, l, lC, lD)
	a = m.M
	if !(fD <= lE) {
		t = F
		u = 0
		v = fD
		C = b
		w = q
		x = l
		goto f
	}
	fF = 0
	fG = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[108])))
	lG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[109])))
	lH = m.Env.PyDict_SetItem(m, l, lF, lG)
	a = m.M
	if !(fF <= lH) {
		t = F
		u = 0
		v = fF
		C = b
		w = q
		x = l
		goto f
	}
	fH = 0
	fI = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[110])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[111])))
	lK = m.Env.PyDict_SetItem(m, l, lI, lJ)
	a = m.M
	if !(fH <= lK) {
		t = F
		u = 0
		v = fH
		C = b
		w = q
		x = l
		goto f
	}
	fJ = 0
	fK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[112])))
	lM = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[113])))
	lN = m.Env.PyDict_SetItem(m, l, lL, lM)
	a = m.M
	if !(fJ <= lN) {
		t = F
		u = 0
		v = fJ
		C = b
		w = q
		x = l
		goto f
	}
	fL = 0
	fM = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[114])))
	lP = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[115])))
	lQ = m.Env.PyDict_SetItem(m, l, lO, lP)
	a = m.M
	if !(fL <= lQ) {
		t = F
		u = 0
		v = fL
		C = b
		w = q
		x = l
		goto f
	}
	fN = 0
	fO = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[104])))
	lS = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[116])))
	lT = m.Env.PyDict_SetItem(m, l, lR, lS)
	a = m.M
	if !(fN <= lT) {
		t = F
		u = 0
		v = fN
		C = b
		w = q
		x = l
		goto f
	}
	fP = 0
	fQ = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[117])))
	lV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[118])))
	lW = m.Env.PyDict_SetItem(m, l, lU, lV)
	a = m.M
	if !(fP <= lW) {
		t = F
		u = 0
		v = fP
		C = b
		w = q
		x = l
		goto f
	}
	fR = 0
	bd = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[119])))
	lY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[102])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120])))
	I = Fn5364(m, bd+755024, fR, lX, lY, lZ, l1)
	a = m.M
	if I == 0 {
		t = F
		u = 0
		v = fR
		C = b
		w = q
		x = l
		goto f
	}
	l2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l3 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cg
	fS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = q
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = l
	fU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fU + 1
bk:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto ar
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G11
	l6 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[122])))
	if l4 != l5 {
		goto bl
	}
	l7 = m.Env.PyDict_SetItem(m, b, fZ, I)
	a = m.M
	f0 = l7
bm:
	f1 = 0
	if f0 < f1 {
		J = F
		K = I
		L = b
		N = f1
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f2 {
		goto at
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f3
	if f3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	bL = 63
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		f = bL
		g = b
		goto b
	}
	f4 = 0
	f5 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[117])))
	ma = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[92])))
	mb = m.Env.PyDict_SetItem(m, Z, l9, ma)
	a = m.M
	if mb < f4 {
		O = bL
		P = Z
		Q = f4
		R = b
		goto g
	}
	ch = 0
	be = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[123])))
	md = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[40])))
	mf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	aa = Fn5364(m, be+755040, ch, mc, md, me, mf)
	a = m.M
	if aa == ch {
		O = bL
		P = Z
		Q = ch
		R = b
		goto g
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
	if bf == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mi = m.G11
	mj = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[125])))
	if mh != mi {
		goto bn
	}
	mk = m.Env.PyDict_SetItem(m, b, f6, aa)
	a = m.M
	f7 = mk
bo:
	f8 = 0
	if f7 < f8 {
		a3 = bL
		a4 = f8
		a5 = aa
		goto k
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f9 {
		goto au
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ga
	if ga != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	bg = 85
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		f = bg
		g = b
		goto b
	}
	gb = 0
	gc = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[117])))
	mn = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[126])))
	mo = m.Env.PyDict_SetItem(m, ab, mm, mn)
	a = m.M
	if mo < gb {
		h = bg
		i = gb
		j = b
		k = ab
		goto c
	}
	ci = 0
	bh = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[127])))
	mq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[102])))
	mr = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[40])))
	ms = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[128])))
	au = Fn5364(m, bh+755056, ci, mp, mq, mr, ms)
	a = m.M
	if au == ci {
		h = bg
		i = ci
		j = b
		k = ab
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ab
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
	if bi == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cj
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = Fn5362(m, mv, c+52, -2147483647, cj)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	if av == 0 {
		h5 = bg
		h6 = cj
		goto al
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mx = m.G11
	my = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[108])))
	if mw != mx {
		goto bp
	}
	mz = m.Env.PyDict_SetItem(m, b, gf, av)
	a = m.M
	gg = mz
bq:
	gh = 0
	if gg < gh {
		a3 = bg
		a4 = gh
		a5 = av
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	a1 = 89
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = a1
		g = b
		goto b
	}
	gk = 0
	gl = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[130])))
	mC = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[131])))
	mD = m.Env.PyDict_SetItem(m, G, mB, mC)
	a = m.M
	if mD < gk {
		n = a1
		o = gk
		p = G
		goto d
	}
	gm = 0
	gn = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[132])))
	mF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[69])))
	mG = m.Env.PyDict_SetItem(m, G, mE, mF)
	a = m.M
	if mG < gm {
		n = a1
		o = gm
		p = G
		goto d
	}
	gp = 0
	gq = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[117])))
	mI = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[74])))
	mJ = m.Env.PyDict_SetItem(m, G, mH, mI)
	a = m.M
	if mJ < gp {
		n = a1
		o = gp
		p = G
		goto d
	}
	ck = 0
	bj = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[133])))
	mL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	mM = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
	mN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	ac = Fn5364(m, bj+755072, ck, mK, mL, mM, mN)
	a = m.M
	if ac == ck {
		n = a1
		o = ck
		p = G
		goto d
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = G
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	if bk == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mQ = m.G11
	mR = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[135])))
	if mP != mQ {
		goto br
	}
	mS = m.Env.PyDict_SetItem(m, b, gr, ac)
	a = m.M
	gs = mS
bs:
	gt = 0
	if gt <= gs {
		goto bt
	}
	h = a1
	i = ac
	j = b
	k = gt
	goto c
bl:
	l8 = m.Env.PyObject_SetItem(m, b, fZ, I)
	a = m.M
	f0 = l8
	goto bm
bn:
	ml = m.Env.PyObject_SetItem(m, b, f6, aa)
	a = m.M
	f7 = ml
	goto bo
bu:
	o1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	o2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cs
	hM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hM {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hM + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = r
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
	if bw == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o4 = m.G11
	o5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[137])))
	if o3 != o4 {
		goto bw
	}
	o6 = m.Env.PyDict_SetItem(m, b, hN, Y)
	a = m.M
	hO = o6
bx:
	hP = 0
	if hP <= hO {
		goto by
	}
	h = ag
	i = Y
	j = b
	k = hP
	goto c
k:
	hL = 0
	t = a3
	u = hL
	v = hL
	C = b
	w = a4
	x = a5
	goto f
bp:
	mA = m.Env.PyObject_SetItem(m, b, gf, av)
	a = m.M
	gg = mA
	goto bq
br:
	mT = m.Env.PyObject_SetItem(m, b, gr, ac)
	a = m.M
	gs = mT
	goto bs
bt:
	gu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gu {
		goto ax
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gv
	if gv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	aw = 92
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		f = aw
		g = b
		goto b
	}
	gw = 0
	gx = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[138])))
	mV = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[96])))
	mW = m.Env.PyDict_SetItem(m, y, mU, mV)
	a = m.M
	if mW < gw {
		h = aw
		i = y
		j = b
		k = gw
		goto c
	}
	gy = 0
	gz = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[139])))
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[95])))
	mZ = m.Env.PyDict_SetItem(m, y, mX, mY)
	a = m.M
	if mZ < gy {
		h = aw
		i = y
		j = b
		k = gy
		goto c
	}
	gA = 0
	gB = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[140])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[141])))
	m2 = m.Env.PyDict_SetItem(m, y, m0, m1)
	a = m.M
	if m2 < gA {
		h = aw
		i = y
		j = b
		k = gA
		goto c
	}
	cl = 0
	gC = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[117])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[118])))
	m5 = m.Env.PyDict_SetItem(m, y, m3, m4)
	a = m.M
	if m5 < cl {
		h = aw
		i = y
		j = b
		k = cl
		goto c
	}
	bl = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[142])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[102])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[40])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[143])))
	ad = Fn5364(m, bl+755088, 8, m6, m7, m8, m9)
	a = m.M
	if ad == 0 {
		h = aw
		i = y
		j = b
		k = cl
		goto c
	}
	na = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = y
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
	if bm == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nc = m.G11
	nd = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[144])))
	if nb != nc {
		goto bz
	}
	ne = m.Env.PyDict_SetItem(m, b, gD, ad)
	a = m.M
	gE = ne
bA:
	gF = 0
	if gE < gF {
		a3 = aw
		a4 = gF
		a5 = ad
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	ax = 98
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		f = ax
		g = b
		goto b
	}
	gI = 0
	gJ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[145])))
	nh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[131])))
	ni = m.Env.PyDict_SetItem(m, z, ng, nh)
	a = m.M
	if ni < gI {
		n = ax
		o = gI
		p = z
		goto d
	}
	gK = 0
	gL = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[146])))
	nk = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[92])))
	nl = m.Env.PyDict_SetItem(m, z, nj, nk)
	a = m.M
	if nl < gK {
		n = ax
		o = gK
		p = z
		goto d
	}
	gM = 0
	gN = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[130])))
	nn = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[147])))
	no = m.Env.PyDict_SetItem(m, z, nm, nn)
	a = m.M
	if no < gM {
		n = ax
		o = gM
		p = z
		goto d
	}
	gO = 0
	gP = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[117])))
	nq = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[118])))
	nr = m.Env.PyDict_SetItem(m, z, np, nq)
	a = m.M
	if nr < gO {
		n = ax
		o = gO
		p = z
		goto d
	}
	cm = 0
	bn = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[102])))
	nu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[40])))
	nv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[149])))
	W = Fn5364(m, bn+755104, cm, ns, nt, nu, nv)
	a = m.M
	if W == cm {
		n = ax
		o = cm
		p = z
		goto d
	}
	nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = cn
	gQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gQ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gQ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = z
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
	if bo == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nz = m.G11
	nA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[151])))
	if ny != nz {
		goto bC
	}
	nB = m.Env.PyDict_SetItem(m, b, gR, W)
	a = m.M
	gS = nB
bD:
	gT = 0
	if gT <= gS {
		goto bE
	}
	h = ax
	i = W
	j = b
	k = gT
	goto c
bz:
	nf = m.Env.PyObject_SetItem(m, b, gD, ad)
	a = m.M
	gE = nf
	goto bA
bC:
	nC = m.Env.PyObject_SetItem(m, b, gR, W)
	a = m.M
	gS = nC
	goto bD
bE:
	gU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gU {
		goto az
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gV
	if gV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ay = 101
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		f = ay
		g = b
		goto b
	}
	gW = 0
	gX = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[152])))
	nE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[131])))
	nF = m.Env.PyDict_SetItem(m, A, nD, nE)
	a = m.M
	if nF < gW {
		h = ay
		i = A
		j = b
		k = gW
		goto c
	}
	gY = 0
	gZ = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[146])))
	nH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[92])))
	nI = m.Env.PyDict_SetItem(m, A, nG, nH)
	a = m.M
	if nI < gY {
		h = ay
		i = A
		j = b
		k = gY
		goto c
	}
	g0 = 0
	g1 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[130])))
	nK = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[147])))
	nL = m.Env.PyDict_SetItem(m, A, nJ, nK)
	a = m.M
	if nL < g0 {
		h = ay
		i = A
		j = b
		k = g0
		goto c
	}
	g2 = 0
	g3 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[117])))
	nN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[118])))
	nO = m.Env.PyDict_SetItem(m, A, nM, nN)
	a = m.M
	if nO < g2 {
		h = ay
		i = A
		j = b
		k = g2
		goto c
	}
	co = 0
	bp = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[102])))
	nR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[40])))
	nS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[154])))
	X = Fn5364(m, bp+755120, co, nP, nQ, nR, nS)
	a = m.M
	if X == co {
		h = ay
		i = A
		j = b
		k = co
		goto c
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nU = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cp
	g4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g4 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
	if bq == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G11
	nX = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[152])))
	if nV != nW {
		goto bG
	}
	nY = m.Env.PyDict_SetItem(m, b, g5, X)
	a = m.M
	g6 = nY
bH:
	g7 = 0
	if g6 < g7 {
		a3 = ay
		a4 = g7
		a5 = X
		goto k
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto aA
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g9
	if g9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	az = 104
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		f = az
		g = b
		goto b
	}
	ha = 0
	hb = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[155])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[156])))
	n2 = m.Env.PyDict_SetItem(m, B, n0, n1)
	a = m.M
	if n2 < ha {
		n = az
		o = ha
		p = B
		goto d
	}
	hc = 0
	hd = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[157])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[158])))
	n5 = m.Env.PyDict_SetItem(m, B, n3, n4)
	a = m.M
	if n5 < hc {
		n = az
		o = hc
		p = B
		goto d
	}
	he = 0
	hf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[159])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[160])))
	n8 = m.Env.PyDict_SetItem(m, B, n6, n7)
	a = m.M
	if n8 < he {
		n = az
		o = he
		p = B
		goto d
	}
	hg = 0
	hh = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[117])))
	oa = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[118])))
	ob = m.Env.PyDict_SetItem(m, B, n9, oa)
	a = m.M
	if ob < hg {
		n = az
		o = hg
		p = B
		goto d
	}
	cq = 0
	br = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[161])))
	od = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	oe = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[40])))
	of = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[162])))
	ae = Fn5364(m, br+755136, cq, oc, od, oe, of)
	a = m.M
	if ae == cq {
		n = az
		o = cq
		p = B
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = B
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
	if bs == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oi = m.G11
	oj = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[163])))
	if oh != oi {
		goto bI
	}
	ok = m.Env.PyDict_SetItem(m, b, hi, ae)
	a = m.M
	hj = ok
bJ:
	hk = 0
	if hk <= hj {
		goto bK
	}
	h = az
	i = ae
	j = b
	k = hk
	goto c
bG:
	nZ = m.Env.PyObject_SetItem(m, b, g5, X)
	a = m.M
	g6 = nZ
	goto bH
bI:
	ol = m.Env.PyObject_SetItem(m, b, hi, ae)
	a = m.M
	hj = ol
	goto bJ
bK:
	hl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hl {
		goto aB
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hm
	if hm != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	a2 = 109
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		f = a2
		g = b
		goto b
	}
	hn = 0
	ho = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[164])))
	on = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[165])))
	oo = m.Env.PyDict_SetItem(m, H, om, on)
	a = m.M
	if oo < hn {
		h = a2
		i = H
		j = b
		k = hn
		goto c
	}
	hp = 0
	hq = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[166])))
	oq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[93])))
	or = m.Env.PyDict_SetItem(m, H, op, oq)
	a = m.M
	if or < hp {
		h = a2
		i = H
		j = b
		k = hp
		goto c
	}
	hr = 0
	hs = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[117])))
	ot = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[118])))
	ou = m.Env.PyDict_SetItem(m, H, os, ot)
	a = m.M
	if ou < hr {
		h = a2
		i = H
		j = b
		k = hr
		goto c
	}
	cr = 0
	bt = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[167])))
	ow = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[102])))
	ox = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[168])))
	af = Fn5364(m, bt+755152, cr, ov, ow, ox, oy)
	a = m.M
	if af == cr {
		h = a2
		i = H
		j = b
		k = cr
		goto c
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = H
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	if bu == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G11
	oC = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[169])))
	if oA != oB {
		goto bL
	}
	oD = m.Env.PyDict_SetItem(m, b, ht, af)
	a = m.M
	hu = oD
bM:
	hv = 0
	if hu < hv {
		a3 = a2
		a4 = hv
		a5 = af
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hw {
		goto aC
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hx
	if hx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	ag = 116
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		f = ag
		g = b
		goto b
	}
	hy = 0
	hz = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[145])))
	oG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[131])))
	oH = m.Env.PyDict_SetItem(m, r, oF, oG)
	a = m.M
	if oH < hy {
		n = ag
		o = hy
		p = r
		goto d
	}
	hA = 0
	hB = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[170])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[171])))
	oK = m.Env.PyDict_SetItem(m, r, oI, oJ)
	a = m.M
	if oK < hA {
		n = ag
		o = hA
		p = r
		goto d
	}
	hC = 0
	hD = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[172])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[173])))
	oN = m.Env.PyDict_SetItem(m, r, oL, oM)
	a = m.M
	if oN < hC {
		n = ag
		o = hC
		p = r
		goto d
	}
	hE = 0
	hF = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[130])))
	oP = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[147])))
	oQ = m.Env.PyDict_SetItem(m, r, oO, oP)
	a = m.M
	if oQ < hE {
		n = ag
		o = hE
		p = r
		goto d
	}
	hG = 0
	hH = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[174])))
	oS = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[107])))
	oT = m.Env.PyDict_SetItem(m, r, oR, oS)
	a = m.M
	if oT < hG {
		n = ag
		o = hG
		p = r
		goto d
	}
	hI = 0
	hJ = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[117])))
	oV = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[118])))
	oW = m.Env.PyDict_SetItem(m, r, oU, oV)
	a = m.M
	if oW < hI {
		n = ag
		o = hI
		p = r
		goto d
	}
	hK = 0
	bv = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[175])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[102])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[40])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[176])))
	Y = Fn5364(m, bv+755168, hK, oX, oY, oZ, o0)
	a = m.M
	if Y != 0 {
		goto bu
	}
	a3 = ag
	a4 = hK
	a5 = r
	goto k
bL:
	oE = m.Env.PyObject_SetItem(m, b, ht, af)
	a = m.M
	hu = oE
	goto bM
bw:
	o7 = m.Env.PyObject_SetItem(m, b, hN, Y)
	a = m.M
	hO = o7
	goto bx
by:
	hQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hQ {
		goto aD
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hR
	if hR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	hS = 20
	hT = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[99])))
	o9 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[43])))
	aA = Fn5365(m, o8, o9, b)
	a = m.M
	if aA == 0 {
		f = hS
		g = b
		goto b
	}
	pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hU = 0
	hV = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[40])))
	pc = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[99])))
	pd = m.Env.PyDict_SetItem(m, pb, pc, aA)
	a = m.M
	if !(hU <= pd) {
		h = hS
		i = aA
		j = b
		k = hU
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hW {
		goto aE
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hX
	if hX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hY {
		goto aF
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	if hZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aF:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		goto e
	}
	h0 = 0
	h1 = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[40])))
	pf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[177])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, a6)
	a = m.M
	if !(h0 <= pg) {
		h = 1
		i = h0
		j = a6
		k = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto j
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto j
aK:
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po != 0 {
		goto j
	}
	pp = m.G1
	pq = m.G3
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+15950)
	a = m.M
	goto j
aM:
	iB = 0
	goto aN
}
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c7, j2, b, j3, b1, b2, c8, j4, j5, Y, br, j6, j7, j8, bs, c9 int32
	var c, b3, da, j9, b4, ka, aV, db, bt, kb, kc, kd, dc, dd, de, ke int32
	var kf, kg, df, b5, dg, P, kh, dh, ki, di, kj, kk, E, b6, x, kl int32
	var dj, km, dk, kn, ko, at, b7, dl, dm, kp, kq, bu, bv, dn, do, dp int32
	var dq, aW, dr, au, ds, g, dt, du, dv, dw, dx, dy, aX, dz, kr, ks int32
	var dA, dB, aY, dC, kt, dD, b8, dE, dF, aZ, ku, kv, kw, kx, b9, dG int32
	var dH, ky, kz, kA, a0, dI, ca, dJ, dK, cb, dL, a1, a2, dM, o, dN int32
	var dO, cc, kB, cd, av, a3, dP, dQ, dR, ce, kC, dS, dT, kD, kE, kF int32
	var dU, kG, kH, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a4, f, l int32
	var a5, d5, bw, kI, cf, Z, kJ, d6, cg, d7, ch, d8, kK, aw, F, G int32
	var d9, kL, ci, kM, bx, ea, eb, kN, kO, kP, ec, kQ, cj, ed, ee, ef int32
	var eg, kR, kS, kT, kU, Q, aa, kV, kW, by, ck, eh, ei, ej, ek, ax int32
	var el, a6, em, H, en, eo, ep, eq, er, es, et, kX, eu, kY, ev, kZ int32
	var k0, I, k1, ew, k2, ex, k3, k4, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, ay, k5, k6, eK, eL, a7, eM, eN, eO, bz, eP, eQ int32
	var eR, bA, eS, eT, eU, eV, k7, bB, ab, R, k8, eW, k9, la, lb, lc int32
	var ld, cl, eX, eY, cm, le, eZ, cn, e0, lf, lg, co, bC, lh, cp, li int32
	var a8, e1, e2, lj, lk, ll, e3, lm, bD, ln, e4, lo, lp, h, cq, e5 int32
	var lq, lr, az, cr, e6, e7, e8, ls, lt, lu, lv, lw, lx, ly, lz, e9 int32
	var fa, lA, ac, aA, fb, fc, fd, lB, fe, lC, ff, lD, lE, fg, bE, fh int32
	var fi, lF, fj, lG, fk, lH, lI, ad, cs, lJ, fl, lK, fm, lL, lM, ae int32
	var fn, fo, fp, fq, fr, fs, ft, aB, lN, lO, fu, aC, lP, fv, lQ, fw int32
	var lR, lS, i, ct, lT, fx, fy, lU, lV, lW, lX, lY, lZ, l4, l5, l6 int32
	var l7, l8, bF, l9, bG, cu, fz, y, fA, ma, mb, mc, fB, a9, fC, fD int32
	var af, md, me, mf, bH, bI, fE, fF, fG, fH, fI, ba, cv, fJ, aD, fK int32
	var fL, fM, fN, cw, bJ, fO, fP, fQ, fR, mg, cx, mh, bb, fS, fT, mi int32
	var mj, mk, fU, z, ml, cy, fV, fW, fX, fY, mm, mn, mo, mp, bc, fZ int32
	var mq, mr, ms, bK, cz, f0, f1, f2, f3, f4, f5, bd, f6, mt, bL, f7 int32
	var f8, cA, f9, ga, gb, gc, p, gd, ge, mu, cB, mv, be, gf, gg, mw int32
	var mx, my, gh, cC, gi, mz, gj, mA, mB, j, cD, gk, mC, mD, aE, cE int32
	var gl, gm, gn, mE, mF, mG, mH, mI, mJ, mK, mL, gp, gq, mM, ag, aF int32
	var gr, gs, mN, gt, mO, gu, mP, mQ, gv, bM, gw, gx, mR, gy, mS, gz int32
	var mT, mU, ah, cF, mV, gA, mW, gB, mX, mY, ai, gC, gD, gE, gF, gG int32
	var gH, bN, aG, mZ, m0, J, m1, gI, m2, gJ, m3, m4, k, cG, m5, cH int32
	var gK, gL, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, bf, nh, aj int32
	var cI, gM, gN, ni, nj, nk, gO, aH, gP, gQ, nl, nm, nn, bO, cJ, gR int32
	var gS, gT, gU, gV, bg, cK, gW, bh, gX, gY, gZ, g0, aI, g1, g2, no int32
	var g3, np, g4, nq, nr, K, g5, ns, g6, nt, g7, nu, nv, nw, nx, g8 int32
	var g9, ha, hb, hc, bP, cL, bi, bj, bk, S, ny, hd, nz, he, nA, nB int32
	var ak, hf, nC, nD, bQ, cM, hg, hh, hi, hj, bl, al, hk, hl, nE, am int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, cN, nF, hy, A int32
	var nG, hz, nH, nI, an, cO, hA, nJ, hB, hC, aJ, nK, nL, q, bR, cP int32
	var nM, nN, B, cQ, nO, hD, nP, hE, nQ, nR, L, nS, hF, nT, hG, nU int32
	var nV, ao, hH, hI, nW, nX, cR, cS, hJ, hK, hL, hM, aK, bS, hN, hO int32
	var nY, ap, hP, aL, hQ, hR, hS, hT, hU, hV, cT, cU, cV, cW, nZ, n0 int32
	var bT, cX, hW, hX, hY, hZ, aM, cY, h0, h1, h2, n1, aq, h3, ar, h4 int32
	var h5, h6, h7, h8, h9, ia, n2, ib, n3, ic, n4, n5, N, n6, id, n7 int32
	var ie, n8, n9, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, aN, aO int32
	var ir, is, it, cZ, c0, iu, iv, iw, ix, iy, iz, iA, iB, c1, iC, iD int32
	var iE, iF, iG, iH, c2, iI, iJ, iK, iL, O, oa, ob, c3, c4, iM, iN int32
	var iO, iP, aP, bm, iQ, iR, oc, od, bn, iS, iT, iU, iV, bU, c5, iW int32
	var iX, n, iY, bV, iZ, i0, i1, i2, bo, i3, i4, d, e, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, C, D int32
	var c6, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, bW, r, s, t int32
	var u, T, U, V, v, w, W, X, bX, jx, jy, bY, jz, jA, bZ, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aQ, as, aR, aS int32
	var aT, aU, jO, jP, jQ, jR, jS, jT, jU, jV, b0, jW, jX, bp, bq int32
	var oe, of, og, jY, jZ, oh, oi, j0, j1 int64
	var oj, ok float64
	_, _, _, _, _ = j8, kd, kx, kA, kF
	c7 = 0
	j2 = m.G0
	b = j2 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c7
	j3 = m.G1
	oe = *(*int64)(unsafe.Add(a, uint32(j3)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oe
	if l3 == c7 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto e
	}
	if b1 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 67772
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 104833
	kb = m.G12
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, bt+104287, b+48)
	a = m.M
e:
	dg = m.G1
	Fn6260(m, dg+67667, 205, dg+1307)
	a = m.M
	bp = 0
	bq = b
k:
	m.G0 = bq + 160
	return bp
o:
	if aS == 0 {
		goto p
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jO {
		goto p
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jP
	if jP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	if aR == 0 {
		goto q
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jQ {
		goto q
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jR
	if jR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if aU == 0 {
		goto r
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jS {
		goto r
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jT
	if jT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if aT == 0 {
		goto s
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jU {
		goto s
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jV
	if jV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+108))
	if b0 == 0 {
		bp = aQ
		bq = as
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jW {
		bp = aQ
		bq = as
		goto k
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jX
	if jX != 0 {
		bp = aQ
		bq = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bp = aQ
	bq = as
	goto k
d:
	bX = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if bX == 0 {
		goto t
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jx {
		goto t
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jy
	if jy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if bY == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jz {
		goto u
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jA
	if jA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+148))
	if bZ == 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jB {
		goto v
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jC
	if jC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	jD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jD {
		goto w
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jE
	if jE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	jF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jF {
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jG
	if jG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jH {
		goto y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jI
	if jI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if v == 0 {
		goto z
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jJ {
		goto z
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jK
	if jK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	jL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jL {
		goto A
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jM
	if jM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	jN = m.G1
	Fn6260(m, jN+67667, V, jN+1307)
	a = m.M
	aQ = 0
	as = t
	aR = T
	aS = U
	aT = W
	aU = X
	goto o
W:
	bW = 0
	r = jr
	s = js
	t = b
	u = jt
	T = bW
	U = bW
	V = ju
	v = jv
	w = jw
	W = bW
	X = bW
	goto d
X:
	jr = jm
	js = 0
	jt = jn
	ju = jo
	jv = jp
	jw = jq
	goto W
b:
	c6 = 0
	jm = c6
	jn = C
	jo = D
	jp = c6
	jq = c6
	goto X
Y:
	kh = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[179])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if di == 0 {
		goto bn
	}
	kj = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	E = kj
bo:
	b6 = 0
	x = 206
	if E == b6 {
		C = b6
		D = x
		goto b
	}
	kl = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[180])))
	km = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if dk == 0 {
		goto bp
	}
	kn = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, E, dj)
	a = m.M
	at = kn
bq:
	if at != 0 {
		goto br
	}
	b7 = 0
	jr = b7
	js = E
	jt = b6
	ju = x
	jv = b7
	jw = b7
	goto W
bs:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto Z
	}
	ke = m.G16
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, de, kf)
	a = m.M
	if kg != 0 {
		goto bt
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	C = df
	D = 206
	goto b
bu:
	if Y == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
B:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	da = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[181])))
	b4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[182])))
	ka = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b4, ka)
	a = m.M
	if aV == b3 {
		goto bs
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	P = aV
	goto Y
U:
	if l2 != 1 {
		goto bm
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c9 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	c = bs
	goto B
V:
	j4 = m.G1
	j5 = Fn6365(m, l3, l1+l2<<2, b+112, b+108, l2, b1, j4+67772)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j5 < 0 {
		goto bu
	}
	if l2 != 0 {
		c = Y
		goto B
	}
	if Y != 0 {
		c = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 67772
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 104833
	j6 = m.G12
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, br+104287, b+80)
	a = m.M
	goto e
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c8 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto V
Z:
	b5 = Fn6271(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	if b5 != 0 {
		P = b5
		goto Y
	}
	C = 0
	D = 206
	goto b
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	kk = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	E = kk
	goto bo
bp:
	ko = m.Env.PyObject_GetAttr(m, E, dj)
	a = m.M
	at = ko
	goto bq
br:
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	kp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kq = m.G21
	if kp == kq {
		goto by
	}
	aW = P
	dr = b + 116
	au = 0
	ds = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	g = Fn6267(m, aW, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if au == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = du
	if du != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto ab
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	dx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dx {
		goto ac
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dy
	if dy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if g == aX {
		C = aX
		D = x
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kr = m.G31
	if dz == kr {
		goto bA
	}
	ks = m.G32
	if dz != ks {
		goto bB
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dA != 2 {
		aZ = dA
		goto ad
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dC {
		dD = dB
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dC + 1
	kt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = kt
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	b8 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dE <= 1073741823 {
		dK = dE
		cb = b8
		dL = aY
		goto ae
	}
	a1 = b8
	a2 = aY
af:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if dM <= 1073741823 {
		goto bD
	}
	a4 = b + 156
	f = a1
	l = a2
l:
	a5 = b + 116
	d5 = b + 144
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	bw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	cf = kI
bE:
	Z = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Z == 0 {
		goto bF
	}
	kJ = m.G5
	if Z != kJ {
		goto bG
	}
bF:
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if d6 != 0 {
		cf = d6
		goto bE
	}
	cg = 0
	aw = cg
	F = cg
	G = cg
bH:
	d9 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[181])))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[183])))
	kM = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, kL, ci, kM)
	a = m.M
	if bx == 0 {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
bK:
	kQ = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[184])))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	if ef == 0 {
		goto ag
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto ag
	}
	kR = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, f, cj)
	a = m.M
	Q = kR
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	if Q == 0 {
		goto bL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kW = m.G21
	if kV == kW {
		goto bM
	}
	ax = 0
	el = a5
	a6 = aa
	em = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	H = Fn6267(m, a6, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if ax == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto ai
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < er {
		goto aj
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = es
	if es != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aj:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	if H == et {
		goto f
	}
	kX = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[179])))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ev == 0 {
		goto bO
	}
	kZ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, c, eu)
	a = m.M
	I = kZ
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	if I == 0 {
		a7 = H
		goto E
	}
	k1 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[185])))
	k2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(k2)+76))
	if ex == 0 {
		goto bQ
	}
	k3 = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, I, ew, H)
	a = m.M
	ey = k3
bR:
	if ey < 0 {
		a7 = H
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ez {
		goto ak
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	if eA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto al
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eC
	if eC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	if F == eD {
		goto F
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if aw == 0 {
		goto G
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto G
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	ay = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[186])))
	eK = m.Env.PySequence_Contains(m, f, k6)
	a = m.M
	if ay <= eK {
		goto bS
	}
	d = ay
	e = 211
a:
	i5 = 0
	i6 = i5
	i7 = d
	i8 = e
	i9 = i5
bT:
	ja = i6
	jb = i7
	jc = i8
	jd = i9
	je = 0
bU:
	jf = ja
	jg = 0
	jh = jb
	ji = jc
	jj = jd
	jk = je
bV:
	jl = 0
	r = jf
	s = jg
	t = b
	u = jh
	T = f
	U = l
	V = ji
	v = jj
	w = jk
	W = jl
	X = jl
	goto d
by:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dn {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dn + 1
bW:
	do = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < do {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = do + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	aW = bv
	dr = b + 112
	au = bu
	ds = 2
	goto bz
an:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	a4 = d1
	f = d3
	l = d4
	goto l
bD:
	dZ = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	d0 = b + 156
	if dZ != 0 {
		a4 = d0
		f = a1
		l = a2
		goto l
	}
	d1 = d0
	d2 = g
	d3 = a1
	d4 = a2
	goto an
bB:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		C = aX
		D = x
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	kB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	av = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	if av == cc {
		dP = cc
		goto bY
	}
	a3 = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a3 != 0 {
		goto bZ
	}
	dP = 1
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	kC = Fn6402(m)
	a = m.M
	if kC != 0 {
		C = ce
		D = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dP
	dS = m.G1
	if av != 0 {
		goto b0
	}
	dT = 21920
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS + dT
	kD = m.G22
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, dS+45284, b+32)
	a = m.M
	C = ce
	D = x
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK + 1
	a1 = cb
	a2 = dL
	goto af
b2:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	dI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dI + 1
b3:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= dJ {
		a1 = ca
		a2 = a0
		goto af
	}
	dK = dJ
	cb = ca
	dL = a0
	goto ae
ad:
	if aZ < 3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ku = m.G1
	kv = m.G22
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+104371, b)
	a = m.M
	C = aX
	D = x
	goto b
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF == 2 {
		goto b2
	}
	aZ = dF
	goto ad
b4:
	b9 = 0
	if aZ < b9 {
		C = b9
		D = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	dG = m.G1
	if aZ != 0 {
		goto b5
	}
	dH = 21920
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	ky = m.G22
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, dG+45284, b+16)
	a = m.M
	C = b9
	D = x
	goto b
b5:
	dH = 104833
	goto b6
bZ:
	dU = 0
	kG = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kH = Fn6403(m, kG)
	a = m.M
	if dU <= kH {
		goto b7
	}
	dV = 0
	jm = dV
	jn = dU
	jo = x
	jp = dV
	jq = a3
	goto X
b0:
	dT = 104833
	goto b1
b7:
	dW = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(dW <= 1073741823) {
		a4 = b + 152
		f = a3
		l = av
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dX
	dY = b + 152
	if dX == 0 {
		d1 = dY
		d2 = o
		d3 = a3
		d4 = av
		goto an
	}
	a4 = dY
	f = a3
	l = av
	goto l
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7 + 1
b8:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
b9:
	kK = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aw = Z
	F = ch
	G = kK
	goto bH
c:
	iY = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = aw
	if bV == 0 {
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iZ {
		goto I
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i0
	if i0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
I:
	if F == 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bo = 0
	if G == bo {
		d = bo
		e = n
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i3 {
		d = bo
		e = n
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i4
	if i4 != 0 {
		d = bo
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = bo
	e = n
	goto a
K:
	oa = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ob = m.G21
	if oa == ob {
		goto ca
	}
	aP = 0
	bm = O
	iQ = -2147483647
	iR = a5
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = od
	bn = Fn6267(m, bm, iR, iQ)
	a = m.M
	if aP == 0 {
		goto L
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iS {
		goto L
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iT
	if iT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	iU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iU {
		goto aq
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iV
	if iV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	bU = 210
	if bn == 0 {
		n = bU
		goto c
	}
	c5 = 0
	Fn6301(m, bn, c5, c5, c5)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		n = bU
		goto c
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		n = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	n = bU
	goto c
bS:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if eK != 1 {
		goto cc
	}
	ln = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[188])))
	if bD == 0 {
		goto cd
	}
	lo = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	h = lo
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	cq = 212
	if h == 0 {
		d = ay
		e = cq
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lq = m.G28
	lr = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[189])))
	if e5 != lq {
		goto cf
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cr&1 == 0 {
		goto cg
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e6 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	aA = az
ci:
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ar
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	lB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[188])))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lC)+76))
	if ff == fd {
		goto cj
	}
	lD = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, aA)
	a = m.M
	fg = lD
ck:
	bE = 0
	if fg < bE {
		d = bE
		e = cq
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	lF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[188])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fk == 0 {
		goto cl
	}
	lH = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, c, fj)
	a = m.M
	ad = lH
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	cs = 213
	if ad == 0 {
		d = bE
		e = cs
		goto a
	}
	lJ = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[190])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fm == 0 {
		goto cn
	}
	lL = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	ae = lL
co:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	if ae == 0 {
		d = bE
		e = cs
		goto a
	}
	fn = 0
	fo = Fn6376(m, ad, ae)
	a = m.M
	if fn <= fo {
		goto cp
	}
	bi = fn
	bj = 0
	bk = cs
m:
	i6 = bi
	i7 = bj
	i8 = bk
	i9 = 0
	goto bT
g:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == eR {
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eS {
		goto M
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eT
	if eT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
M:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	k7 = m.G34
	bB = 208
	if eV == eU {
		n = bB
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k7)))
	if ab == R {
		goto N
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(k8)+84))
	if eW&67108864 == 0 {
		goto cq
	}
	k9 = Fn6272(m, ab, R)
	a = m.M
	co = k9
at:
	if co == 0 {
		n = bB
		goto c
	}
N:
	bC = m.G1
	Fn6260(m, bC+67667, 208, bC+1307)
	a = m.M
	Fn6261(m, bw, b+148, b+156, b+152)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[181])))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[191])))
	li = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cp, li)
	a = m.M
	if a8 == 0 {
		goto cr
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		O = a8
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1 + 1
	O = a8
	goto K
f:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eO
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz == eO {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto g
bI:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto au
	}
	kN = m.G16
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eb, kO)
	a = m.M
	if kP != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto f
au:
	ec = Fn6271(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ec
	if ec == 0 {
		goto f
	}
	goto bK
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ag:
	if ee == 0 {
		goto ct
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	if kS != 0 {
		kT = Fn6404(m, f, cj)
		a = m.M
		Q = kT
		goto ah
	}
ct:
	kU = Fn6405(m, f, cj)
	a = m.M
	Q = kU
	goto ah
E:
	eM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto f
bL:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eL == 0 {
		goto g
	}
	a7 = eL
	goto E
bM:
	by = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eh {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eh + 1
cu:
	ei = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ei {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ei + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	ax = ck
	el = b + 112
	a6 = by
	em = 2
	goto bN
bO:
	k0 = m.Env.PyObject_GetAttr(m, c, eu)
	a = m.M
	I = k0
	goto bP
bQ:
	k4 = m.Env.PyObject_SetAttr(m, I, ew, H)
	a = m.M
	ey = k4
	goto bR
cq:
	la = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+84))
	if -1 < lb {
		goto n
	}
	if -1 < eW {
		goto n
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if lc&1073741824 == 0 {
		goto n
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if ld&64 == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cl == 0 {
		goto cw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if eX < 1 {
		n = bB
		goto c
	}
	eY = eX
	cm = cl + 16
cx:
	le = *(*int32)(unsafe.Add(a, uint32(cm)))
	if le == R {
		goto N
	}
	eZ = eY + -1
	if eZ == 0 {
		n = bB
		goto c
	}
	eY = eZ
	cm = cm + 4
	goto cx
n:
	lg = m.Env.PyErr_GivenExceptionMatches(m, ab, R)
	a = m.M
	co = lg
	goto at
cw:
	cn = ab
cy:
	if cn == 0 {
		goto cz
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if e0 != R {
		cn = e0
		goto cy
	}
	goto N
cz:
	lf = m.G18
	co = base.B2i32(R == lf)
	goto at
cr:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto aw
	}
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, e2, lk)
	a = m.M
	if ll != 0 {
		goto cA
	}
	n = 210
	goto c
aw:
	e3 = Fn6271(m, cp)
	a = m.M
	if e3 != 0 {
		O = e3
		goto K
	}
	n = 210
	goto c
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	iL = 0
	ja = iL
	jb = iI
	jc = iJ
	jd = iL
	je = iK
	goto bU
ay:
	d = 0
	e = 215
	goto a
O:
	d = 0
	e = c2
	goto a
az:
	iH = 0
	r = iC
	s = iH
	t = b
	u = iD
	T = f
	U = l
	V = iE
	v = iF
	w = iG
	W = iH
	X = p
	goto d
aA:
	c1 = 0
	iC = c1
	iD = iA
	iE = iB
	iF = c1
	iG = c1
	goto az
aB:
	iz = 0
	r = iv
	s = iz
	t = b
	u = iw
	T = f
	U = l
	V = ix
	v = iy
	w = iz
	W = A
	X = p
	goto d
P:
	iu = 0
	iv = iu
	iw = cZ
	ix = c0
	iy = iu
	goto aB
h:
	ir = m.G5
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < is {
		aQ = ir
		as = b
		aR = f
		aS = l
		aT = aN
		aU = aO
		goto o
	}
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(it))) = is + 1
	aQ = it
	as = b
	aR = f
	aS = l
	aT = aN
	aU = aO
	goto o
aC:
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	aN = ip
	aO = iq
	goto h
aD:
	ny = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[192])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	he = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if he == 0 {
		goto cB
	}
	nA = m.T0[he].(func(*base.Module, int32, int32) int32)(m, c, hd)
	a = m.M
	ak = nA
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	hf = 216
	if ak != 0 {
		goto cD
	}
	iA = 0
	iB = hf
	goto aA
cc:
	mz = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[193])))
	if bD == 0 {
		goto cE
	}
	mA = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	j = mA
cF:
	cD = 225
	if j == 0 {
		d = ay
		e = cD
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mC = m.G28
	mD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[189])))
	if gk != mC {
		goto cG
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cE&1 == 0 {
		goto cH
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gl {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gl + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = aE
cJ:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto aE
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gs
	if gs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	mN = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[193])))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mO)+76))
	if gu == 0 {
		goto cK
	}
	mP = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, c, gt, aF)
	a = m.M
	gv = mP
cL:
	bM = 0
	if gv < bM {
		d = bM
		e = cD
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gw {
		goto aF
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gx
	if gx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	mR = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[193])))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gz == 0 {
		goto cM
	}
	mT = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	ah = mT
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	cF = 226
	if ah == 0 {
		d = bM
		e = cF
		goto a
	}
	mV = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[194])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if gB == 0 {
		goto cO
	}
	mX = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, c, gA)
	a = m.M
	ai = mX
cP:
	if ai == 0 {
		d = bM
		e = cF
		goto a
	}
	gC = 0
	gD = Fn6376(m, ah, ai)
	a = m.M
	if gD < gC {
		bi = ai
		bj = gC
		bk = cF
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto aG
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gF
	if gF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto aH
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	if gD == 0 {
		goto cQ
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	aG = 227
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[191])))
	J = Fn6256(m, m0)
	a = m.M
	if J == bN {
		d = bN
		e = aG
		goto a
	}
	m1 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[194])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gJ == 0 {
		goto cR
	}
	m3 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c, gI)
	a = m.M
	k = m3
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	if k == 0 {
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m5 = m.G27
	if cG != m5 {
		goto cT
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		gL = cH
		goto cU
	}
	gK = cH + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	gL = gK
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aj = k
	cI = gL
cV:
	if 1073741823 < cI {
		goto aI
	}
	gM = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	gN = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	nk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	aH = Fn6378(m, b+112, nk+46, gO<<25>>31+int32(uint32(gO)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	if aH == 0 {
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto aJ
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nm = m.G21
	if nl == nm {
		goto cW
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gV = -2147483647
	bg = J
	cK = nn
	gW = d5
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	bh = Fn6267(m, bg, gW, gV)
	a = m.M
	Fn6246(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gX {
		goto aK
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gY
	if gY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gZ {
		goto aL
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g0
	if g0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aL:
	if bh == 0 {
		c2 = aG
		goto O
	}
	aI = 0
	Fn6301(m, bh, aI, aI, aI)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g1 {
		d = aI
		e = aG
		goto a
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = g2
	if g2 != 0 {
		d = aI
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = aI
	e = aG
	goto a
cd:
	lp = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	h = lp
	goto ce
i:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if ac == 0 {
		d = ay
		e = cq
		goto a
	}
	aA = ac
	goto ci
cY:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e7 != 0 {
		goto cZ
	}
	fa = e9
c0:
	lA = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	ac = lA
	goto i
cf:
	lx = m.G29
	if e5 != lx {
		goto c1
	}
	oj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ly = m.Env.PyFloat_FromDouble(m, base.F64_add(oj, float64(1)))
	a = m.M
	ac = ly
	goto i
cg:
	e7 = cr & 2
	e8 = int32(uint32(cr) >> 3)
	if e8 == 1 {
		goto cY
	}
	if e8 != 2 {
		goto c2
	}
	of = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	og = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	jY = of<<30 | og
	if e7 != 0 {
		goto c3
	}
	jZ = jY
c4:
	ls = m.Env.PyLong_FromLongLong(m, jZ+1)
	a = m.M
	ac = ls
	goto i
c2:
	lt = m.G28
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+48))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	ac = lw
	goto i
c3:
	jZ = 0 - jY
	goto c4
c1:
	lz = m.Env.PyNumber_InPlaceAdd(m, h, az)
	a = m.M
	ac = lz
	goto i
cZ:
	fa = 0 - e9
	goto c0
cj:
	lE = m.Env.PyObject_SetAttr(m, c, fe, aA)
	a = m.M
	fg = lE
	goto ck
cl:
	lI = m.Env.PyObject_GetAttr(m, c, fj)
	a = m.M
	ad = lI
	goto cm
cn:
	lM = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	ae = lM
	goto co
cp:
	fp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ft
	if fo == ft {
		goto c5
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[191])))
	fu = Fn6256(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fu
	aC = 214
	if fu == aB {
		d = aB
		e = aC
		goto a
	}
	lP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[190])))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if fw == 0 {
		goto c6
	}
	lR = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	i = lR
c7:
	if i == 0 {
		d = aB
		e = aC
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = m.G27
	if ct != lT {
		goto c8
	}
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if fx <= 1073741823 {
		goto c9
	}
	y = i
R:
	fA = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	mc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a9 = Fn6378(m, b+112, mc+44, fB<<25>>31+int32(uint32(fB)>>2)&7)
	a = m.M
	if a9 == 0 {
		bi = y
		bj = aB
		bk = aC
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto aO
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	md = *(*int32)(unsafe.Add(a, uint32(af)+4))
	me = m.G21
	if md == me {
		goto da
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fI = -2147483647
	ba = af
	cv = mf
	fJ = d5
db:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	aD = Fn6267(m, ba, fJ, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn6246(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aP:
	fM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fM {
		goto aQ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fN
	if fN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aQ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	if aD == cw {
		d = cw
		e = aC
		goto a
	}
	bJ = 0
	Fn6301(m, aD, bJ, bJ, bJ)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto aR
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d = bJ
	e = aC
	goto a
c5:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fQ
	fR = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[181])))
	cx = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[183])))
	mh = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mg, cx, mh)
	a = m.M
	if bb == fQ {
		goto dc
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fS {
		z = bb
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fS + 1
	z = bb
aS:
	ml = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[186])))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if fX == 0 {
		goto aT
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if fY == 0 {
		goto aT
	}
	mm = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, f, cy)
	a = m.M
	bc = mm
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	fZ = 215
	if bc != 0 {
		goto dd
	}
	iI = 0
	iJ = fZ
	iK = z
	goto ax
c6:
	lS = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	i = lS
	goto c7
aV:
	if 1073741823 < cu {
		y = bG
		goto R
	}
	fz = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		y = bG
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = bG
	goto R
c8:
	lU = m.G28
	if ct != lU {
		goto de
	}
	lV = m.G28
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+44))
	lX = m.T0[lW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bF = lX
aW:
	if bF == 0 {
		iI = aB
		iJ = aC
		iK = i
		goto ax
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = bF
	cu = l9
	goto aV
c9:
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	bG = i
	cu = fy
	goto aV
de:
	lY = m.G29
	if ct == lY {
		lZ = m.G29
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+44))
		l5 = m.T0[l4].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bF = l5
		goto aW
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[198])))
	l8 = m.Env.PyObject_Format(m, i, l7)
	a = m.M
	bF = l8
	goto aW
da:
	bH = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fE {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fE + 1
df:
	fF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fF {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fF + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fG {
		goto aX
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fH
	if fH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	fI = 2
	ba = bI
	cv = bH
	fJ = b + 140
	goto db
dc:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto dh
	}
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, fT, mj)
	a = m.M
	if mk == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	fU = Fn6271(m, cx)
	a = m.M
	if fU == 0 {
		goto ay
	}
	z = fU
	goto aS
aT:
	if fW == 0 {
		goto di
	}
	mn = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	if mn != 0 {
		mo = Fn6404(m, f, cy)
		a = m.M
		bc = mo
		goto aU
	}
di:
	mp = Fn6405(m, f, cy)
	a = m.M
	bc = mp
	goto aU
dd:
	mq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mr = m.G21
	if mq == mr {
		goto dj
	}
	ms = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f4 = ms
	f5 = -2147483647
	bd = z
	f6 = a5
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f4
	mt = Fn6267(m, bd, f6, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	bL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bL == 0 {
		goto S
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f7 {
		goto S
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f8
	if f8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f9 {
		goto aY
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga
	if ga != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aZ:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == 0 {
		c2 = fZ
		goto O
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gd
	ge = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[181])))
	cB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[199])))
	mv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cB, mv)
	a = m.M
	if be == gd {
		goto dl
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gf {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gf + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	S = be
	goto aD
dj:
	bK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f0 + 1
dn:
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f1 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f1 + 1
do:
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f2 {
		goto a0
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	f4 = bK
	f5 = 2
	bd = cz
	f6 = b + 112
	goto dk
dl:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto a1
	}
	mw = m.G16
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gg, mx)
	a = m.M
	if my != 0 {
		goto dp
	}
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gh
	gi = gh
dq:
	iA = gi
	iB = 216
	goto aA
a1:
	cC = Fn6271(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	if cC != 0 {
		S = cC
		goto aD
	}
	gi = 0
	goto dq
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cE:
	mB = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	j = mB
	goto cF
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	if ag == 0 {
		bi = j
		bj = ay
		bk = cD
		goto m
	}
	aF = ag
	goto cJ
dr:
	gp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gm != 0 {
		goto ds
	}
	gq = gp
dt:
	mM = m.Env.PyLong_FromLong(m, gq+1)
	a = m.M
	ag = mM
	goto j
cG:
	mJ = m.G29
	if gk != mJ {
		goto du
	}
	ok = *(*float64)(unsafe.Add(a, uint32(j)+8))
	mK = m.Env.PyFloat_FromDouble(m, base.F64_add(ok, float64(1)))
	a = m.M
	ag = mK
	goto j
cH:
	gm = cE & 2
	gn = int32(uint32(cE) >> 3)
	if gn == 1 {
		goto dr
	}
	if gn != 2 {
		goto dv
	}
	oh = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	j0 = oh<<30 | oi
	if gm != 0 {
		goto dw
	}
	j1 = j0
dx:
	mE = m.Env.PyLong_FromLongLong(m, j1+1)
	a = m.M
	ag = mE
	goto j
dv:
	mF = m.G28
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+48))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, j, aE)
	a = m.M
	ag = mI
	goto j
dw:
	j1 = 0 - j0
	goto dx
du:
	mL = m.Env.PyNumber_InPlaceAdd(m, j, aE)
	a = m.M
	ag = mL
	goto j
ds:
	gq = 0 - gp
	goto dt
cK:
	mQ = m.Env.PyObject_SetAttr(m, c, gt, aF)
	a = m.M
	gv = mQ
	goto cL
cM:
	mU = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	ah = mU
	goto cN
cO:
	mY = m.Env.PyObject_GetAttr(m, c, gA)
	a = m.M
	ai = mY
	goto cP
Q:
	cL = 0
	jf = cL
	jg = J
	jh = bN
	ji = aG
	jj = cL
	jk = cL
	goto bV
cQ:
	no = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[179])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if g4 == 0 {
		goto dy
	}
	nq = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, c, g3)
	a = m.M
	K = nq
dz:
	g5 = 228
	if K == 0 {
		c2 = g5
		goto O
	}
	ns = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[200])))
	nt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if g7 == 0 {
		goto dA
	}
	nu = m.G5
	nv = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, K, g6, nu)
	a = m.M
	g8 = nv
dB:
	g9 = 0
	if g8 < g9 {
		bi = K
		bj = g9
		bk = g5
		goto m
	}
	ha = 0
	hb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hb {
		aN = ha
		aO = ha
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	bP = 0
	if hc != 0 {
		aN = bP
		aO = bP
		goto h
	}
	io = K
	ip = bP
	iq = bP
	goto aC
cR:
	m4 = m.Env.PyObject_GetAttr(m, c, gI)
	a = m.M
	k = m4
	goto cS
cT:
	m6 = m.G28
	if cG != m6 {
		goto dC
	}
	m7 = m.G28
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+44))
	m9 = m.T0[m8].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bf = m9
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	if bf == 0 {
		goto Q
	}
	nh = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bf
	cI = nh
	goto cV
dC:
	na = m.G29
	if cG == na {
		nb = m.G29
		nc = *(*int32)(unsafe.Add(a, uint32(nb)+44))
		nd = m.T0[nc].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bf = nd
		goto a2
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[198])))
	ng = m.Env.PyObject_Format(m, k, nf)
	a = m.M
	bf = ng
	goto a2
cW:
	bO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gR + 1
dD:
	gS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gS {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gS + 1
dE:
	gT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	gV = 2
	bg = cJ
	cK = bO
	gW = b + 140
	goto cX
dy:
	nr = m.Env.PyObject_GetAttr(m, c, g3)
	a = m.M
	K = nr
	goto dz
dA:
	nw = m.G5
	nx = m.Env.PyObject_SetAttr(m, K, g6, nw)
	a = m.M
	g8 = nx
	goto dB
cB:
	nB = m.Env.PyObject_GetAttr(m, c, hd)
	a = m.M
	ak = nB
	goto cC
cD:
	nC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nD = m.G21
	if nC == nD {
		goto dF
	}
	bl = S
	al = 0
	hk = -2147483648
	hl = a5
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	nE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[201])))
	if am == 0 {
		hx = al
		goto dH
	}
	hm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hm {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = hm + 1
dI:
	hn = m.Env.PyObject_Vectorcall(m, bl, hl, hk, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hn
	if al == 0 {
		goto T
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		goto T
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		goto a4
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hu {
		goto a6
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hv
	if hv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a6:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if hn != 0 {
		goto dJ
	}
	hx = hw
dH:
	cN = 0
	iC = cN
	iD = cN
	iE = hf
	iF = cN
	iG = hx
	goto az
dF:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hg {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hg + 1
dK:
	hh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hh {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto a7
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hj
	if hj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	bl = bQ
	al = cM
	hk = 1
	hl = b + 112
	goto dG
dJ:
	nF = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[202])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hz == 0 {
		goto dM
	}
	nH = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, c, hy)
	a = m.M
	an = nH
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	cO = 0
	hA = 217
	if an == cO {
		cZ = cO
		c0 = hA
		goto P
	}
	nJ = Fn6386(m, an, A)
	a = m.M
	if nJ == -1 {
		cZ = cO
		c0 = hA
		goto P
	}
	hB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hB {
		goto a8
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hC
	if hC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a8:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[203])))
	q = Fn6256(m, nL)
	a = m.M
	if q != 0 {
		goto dO
	}
	bR = 0
	r = bR
	s = bR
	t = b
	u = bR
	T = f
	U = l
	V = 218
	v = bR
	w = aJ
	W = A
	X = p
	goto d
dM:
	nI = m.Env.PyObject_GetAttr(m, c, hy)
	a = m.M
	an = nI
	goto dN
dO:
	cP = 222
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[204])))
	B = Fn6256(m, nN)
	a = m.M
	if B == 0 {
		cQ = 0
		r = q
		s = cQ
		t = b
		u = cQ
		T = f
		U = l
		V = cP
		v = cQ
		w = aJ
		W = A
		X = p
		goto d
	}
	nO = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[179])))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(nP)+72))
	if hE == 0 {
		goto dP
	}
	nQ = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, c, hD)
	a = m.M
	L = nQ
dQ:
	if L != 0 {
		goto dR
	}
	cU = B
	cV = 0
	cW = aJ
a9:
	r = q
	s = cU
	t = b
	u = cV
	T = f
	U = l
	V = cP
	v = 0
	w = cW
	W = A
	X = p
	goto d
dP:
	nR = m.Env.PyObject_GetAttr(m, c, hD)
	a = m.M
	L = nR
	goto dQ
dS:
	nZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n0 = m.G21
	if nZ == n0 {
		goto dT
	}
	aM = q
	cY = 0
	h0 = -2147483648
	h1 = b + 112 | 4
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	h2 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n1
	aq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[206])))
	if aq == 0 {
		ia = aM
		goto dV
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = h3 + 1
dW:
	ar = m.Env.PyObject_Vectorcall(m, aM, h1, h0, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn6246(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h4 {
		goto ba
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h5
	if h5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bb:
	h8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h8 {
		goto bc
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h9
	if h9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bc:
	if ar != 0 {
		goto dX
	}
	ia = 0
dV:
	ii = ia
	ij = 0
dY:
	iv = ii
	iw = ij
	ix = 218
	iy = 0
	goto aB
dR:
	nS = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[207])))
	nT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hG == 0 {
		goto dZ
	}
	nU = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, L, hF)
	a = m.M
	ao = nU
d0:
	if ao != 0 {
		goto d1
	}
	r = q
	s = B
	t = b
	u = 0
	T = f
	U = l
	V = cP
	v = L
	w = aJ
	W = A
	X = p
	goto d
dZ:
	nV = m.Env.PyObject_GetAttr(m, L, hF)
	a = m.M
	ao = nV
	goto d0
d1:
	hH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hH {
		goto bd
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hI
	if hI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	nW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nX = m.G21
	if nW == nX {
		goto d2
	}
	aK = B
	bS = 0
	hN = a5
	hO = -2147483648
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	nY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[208])))
	if ap == 0 {
		cU = aK
		cV = ao
		cW = bS
		goto a9
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hP {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hP + 1
d4:
	aL = m.Env.PyObject_Vectorcall(m, aK, hN, hO, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	Fn6246(m, bS)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hQ {
		goto be
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hR
	if hR != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hS {
		goto bf
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	hU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hU {
		goto bg
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hV
	if hV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	if aL != 0 {
		goto dS
	}
	cT = 0
	cU = cT
	cV = cT
	cW = cT
	goto a9
d2:
	cR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hJ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hJ + 1
d5:
	hK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hK {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hK + 1
d6:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto bh
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bh:
	aK = cR
	bS = cS
	hN = b + 112
	hO = 1
	goto d3
dT:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	cX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hW + 1
d7:
	hX = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hX {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hX + 1
d8:
	hY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hY {
		goto bi
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hZ
	if hZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	aM = cX
	cY = bT
	h0 = 1
	h1 = b + 112
	goto dU
d9:
	ik = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < im {
		aN = A
		aO = p
		goto h
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = in
	if in != 0 {
		aN = A
		aO = p
		goto h
	}
	io = N
	ip = A
	iq = p
	goto aC
dX:
	n2 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[179])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if ic == 0 {
		goto ea
	}
	n4 = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	N = n4
eb:
	if N != 0 {
		goto ec
	}
	cZ = 0
	c0 = 218
	goto P
ea:
	n5 = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	N = n5
	goto eb
ec:
	n6 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[200])))
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if ie == 0 {
		goto ed
	}
	n8 = m.T0[ie].(func(*base.Module, int32, int32, int32) int32)(m, N, id, ar)
	a = m.M
	ig = n8
ee:
	ih = 0
	if ih <= ig {
		goto d9
	}
	ii = N
	ij = ih
	goto dY
ed:
	n9 = m.Env.PyObject_SetAttr(m, N, id, ar)
	a = m.M
	ig = n9
	goto ee
ca:
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iM {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = iM + 1
ef:
	iN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iN {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = iN + 1
eg:
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	aP = c4
	bm = c3
	iQ = 2
	iR = b + 112
	goto cb
}
func Fn8756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mP, b, d, e7, d1, d2, e8, d3, e9, fa, mQ, mR, bS, mS, cP, fb int32
	var cQ, fc, c, n, mT, fd, mU, fe, mV, cR, mW, mX, mY, ff, fg, cS int32
	var fh, fi, fj, mZ, aX, fk, fl, fm, m0, m1, fn, m2, fo, m3, m4, av int32
	var bT, fp, fq, fr, fs, d4, m5, m6, ft, fu, m7, m8, D, fv, fw, m9 int32
	var na, fx, aY, fy, d5, fz, fA, fB, cT, fC, nb, nc, nd, fD, fE, fF int32
	var ne, d6, nf, bU, fG, fH, ng, nh, ni, fI, A, nj, fJ, nk, fK, nl int32
	var nm, aw, fL, fM, nn, fN, no, fO, np, nq, aZ, nr, ns, d7, d8, fP int32
	var fQ, fR, fS, a0, fT, bV, fU, fV, k, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, nt, nu, f5, f6, cU, f7, nv, f8, d9, f9, ga, bW, nw, nx int32
	var ny, nz, ea, gb, gc, gd, nA, nB, nC, cV, ge, eb, gf, ec, gg, gh int32
	var bX, bY, gi, gj, y, gk, gl, nD, ed, ax, bZ, gm, nE, nF, gn, gp int32
	var gq, gr, gs, t, V, nG, nH, nI, nJ, gt, nK, gu, nL, gv, nM, nN int32
	var a1, gw, gx, nO, gy, nP, gz, nQ, gA, nR, nS, ay, gB, gC, nT, nU int32
	var b0, gD, gE, nV, nW, E, gF, gG, gH, gI, nX, nY, nZ, n0, gJ, gK int32
	var ah, gL, gM, gN, az, n1, gO, n2, gP, n3, n4, a2, gQ, gR, n5, gS int32
	var n6, gT, n7, gU, n8, n9, aA, gV, gW, gX, gY, ee, oa, ef, cW, b1 int32
	var gZ, b2, g0, g1, ob, g2, g3, g4, cX, f, oc, od, g5, oe, of, e int32
	var g6, eg, g7, og, oh, oi, g8, oj, eh, ok, b3, g9, ha, ol, om, on int32
	var hb, F, oo, hc, op, hd, oq, or, aB, os, he, ot, hf, ou, ov, a3 int32
	var hg, ow, ox, ei, ej, hh, hi, hj, hk, hl, b4, hm, a4, hn, l, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, oy, oz, hx, hy, cY, hz, oA, hA int32
	var ek, hB, hC, b5, oB, oC, oD, oE, el, hD, hE, hF, oF, oG, oH, cZ int32
	var hG, em, hH, en, hI, hJ, b6, b7, hK, hL, z, hM, hN, oI, eo, aC int32
	var b8, hO, oJ, oK, hP, hQ, hR, hS, hT, h, g, oL, oM, oN, oO, oP int32
	var hU, oQ, hV, oR, oS, o, hW, oT, oU, oV, oW, hX, hY, c0, oX, oY int32
	var oZ, o0, o1, hZ, aD, h0, h1, ai, b9, ep, p, h2, o2, o3, h3, h4 int32
	var h5, h6, h7, c1, o4, h8, o5, eq, c2, c3, c4, h9, c5, i, ca, er int32
	var ia, G, H, s, o6, o7, ib, o8, es, ic, et, id, ie, eu, ev, ig int32
	var ih, o9, pa, pb, ew, ii, ij, cb, u, ik, il, I, pc, ex, aE, pd int32
	var im, ey, in, ez, io, pe, c6, v, w, pf, ip, pg, iq, ph, pi, B int32
	var ir, pj, pk, pl, pm, pn, po, is, eA, pp, it, cc, pq, pr, eB, eC int32
	var iu, iv, iw, ix, cd, a5, iy, iz, r, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, ps, eD, pt, ce, iJ, iK, pu, pv, pw, iL, x, iM, iN, px int32
	var py, aF, iO, iP, pz, pA, iQ, iR, iS, aG, W, iT, iU, iV, iW, pB int32
	var iX, pC, iY, pD, pE, aH, iZ, pF, pG, eE, eF, i0, i1, i2, i3, aI int32
	var i4, a6, i5, pH, aJ, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, c7, jl, jm, jn, jo, jp, jq, eG, eH, c8, eI, jr int32
	var js, c9, da, db, jt, ju, cf, cg, ch, dc, dd, de, jv, jw, ci, cj int32
	var jx, ck, df, dg, dh, jy, jz, cl, cm, cn, jA, jB, di, dj, dk, C int32
	var aj, jC, co, jD, cp, jE, j, J, jF, pI, eJ, pJ, cq, jG, jH, pK int32
	var pL, pM, jI, q, pN, pO, pP, pQ, jJ, pR, jK, eK, jL, eL, eM, jM int32
	var jN, eN, jO, pS, cr, jP, eO, eP, jQ, pT, jR, eQ, a7, pU, pV, pW int32
	var dl, eR, jS, eS, jT, pX, jU, eT, jV, pY, jW, cs, eU, pZ, dm, jX int32
	var jY, p0, p1, dn, jZ, j0, j1, j2, j3, j4, eV, do, j5, j6, j7, j8 int32
	var dp, j9, ka, kb, kc, kd, ke, ct, cu, cv, cw, kf, dq, kg, kh, ki int32
	var kj, kk, kl, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, eW, km int32
	var kn, ko, p2, kp, kq, p3, p4, p5, bj, kr, ks, kt, ku, kv, eX, eY int32
	var eZ, kw, cx, p6, p7, ak, p8, p9, e0, e1, kx, ky, kz, kA, kB, kC int32
	var bk, dr, qa, aK, kD, kE, kF, kG, kH, kI, kJ, kK, kL, bl, cy, al int32
	var am, an, ao, ap, aq, ar, kM, qb, e2, qc, cz, kN, kO, qd, qe, qf int32
	var kP, X, qg, qh, e3, e4, kQ, kR, kS, kT, bm, cA, kU, kV, kW, cB int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bn, k8, k9, la, qi int32
	var lb, lc, qj, qk, ql, as, bo, bp, bq, ld, ds, dt, du, dv, dw, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, dx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e5, dy, dz, dA, dB, lJ int32
	var lK, lL, lM, lN, cC, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, lZ, l4, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, l5, l6, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, K, L, N, O, P, Q, R, Y, S, T, mm, e6, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, mn, mo, Z, aa, mp, mq, mr, ms, bN int32
	var bO, bP, bQ, bR, mt, mu, ab, U, at, au, ac, ad, ae, af, ag, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, dZ, mH, mI, d0, mJ int32
	var mK, mL, mM, mN, mO, cN, cO int32
	_, _, _, _, _, _, _, _, _ = mY, nz, nC, oE, oH, o1, p1, p5, ql
	mP = m.G0
	b = mP - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bV
	}
	cN = b
	cO = 0
l:
	m.G0 = cN + 160
	return cO
bV:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e7
	if l3 == e7 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d1 <= -1 {
		goto c
	}
	if d1 == 0 {
		goto an
	}
	if l2 != 2 {
		goto ao
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < e8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = e8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	fa = 0
	mQ = m.G1
	mR = Fn8676(m, l3, l1+l2<<2, b+144, d, b+136, fa, d1, mQ+30743, 1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mR < fa {
		goto bY
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c = bS
	n = mS
bZ:
	mT = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[209])))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fe == 0 {
		goto b0
	}
	mV = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, c, fd)
	a = m.M
	aX = mV
b1:
	fk = 451
	if aX != 0 {
		goto b2
	}
	Z = 0
	aa = fk
a:
	mp = Z
	mq = aa
	mr = 0
b3:
	ms = 0
	bN = mp
	bO = mq
	bP = mr
	bQ = ms
	bR = ms
e:
	mt = m.G1
	Fn8478(m, mt+30511, bO, mt+2303)
	a = m.M
	mu = 0
	ab = bN
	U = b
	at = d
	au = mu
	ac = 0
	ad = bP
	ae = bQ
	af = bR
	ag = mu
f:
	if ab == 0 {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mv {
		goto u
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mw
	if mw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ad == 0 {
		goto v
	}
	mx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mx {
		goto v
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = my
	if my != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mz {
		goto w
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mA
	if mA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	mB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mB {
		goto x
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mC
	if mC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	mD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mD {
		goto y
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mE
	if mE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	mF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mF {
		goto z
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mG
	if mG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if dZ == 0 {
		goto A
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mH {
		goto A
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mI
	if mI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+140))
	if d0 == 0 {
		goto B
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mJ {
		goto B
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mK
	if mK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
B:
	mL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= mL {
		cN = U
		cO = au
		goto l
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mM
	if mM != 0 {
		cN = U
		cO = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cN = U
	cO = au
	goto l
C:
	mO = m.G1
	Fn8478(m, mO+30511, 450, mO+2303)
	a = m.M
	cN = b
	cO = 0
	goto l
b4:
	mN = fj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mN
	if mN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto C
b0:
	mZ = m.Env.PyObject_GetAttr(m, c, fd)
	a = m.M
	aX = mZ
	goto b1
c:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cS == 0 {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fh {
		goto D
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = fi
	if fi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
D:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if fj < 1073741824 {
		goto b4
	}
	goto C
bY:
	if bS == 0 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ff {
		goto c
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fg
	if fg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR + 30743
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR + 21920
	mW = m.G12
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, cR+104287, b+112)
	a = m.M
	goto c
an:
	if l2 != 2 {
		goto ao
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fc {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fc + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	c = cP
	n = cQ
	goto bZ
b2:
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fl {
		goto ap
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fm
	if fm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ap:
	m0 = m.G5
	if aX == m0 {
		goto E
	}
	m1 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[209])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fo == 0 {
		goto b7
	}
	m3 = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	av = m3
b8:
	bT = 0
	if av == bT {
		bN = bT
		bO = fk
		bP = bT
		bQ = bT
		bR = bT
		goto e
	}
	fp = 0
	fq = Fn8757(m, n, av)
	a = m.M
	if fp <= fq {
		goto b9
	}
	bo = fp
	bp = av
	bq = 451
g:
	ld = 0
	ds = bo
	dt = bp
	du = ld
	dv = bq
	dw = ld
F:
	le = 0
	lf = ds
	lg = dt
	lh = le
	li = du
	lj = le
	lk = dv
	ll = dw
ca:
	lm = 0
	ln = lf
	lo = lg
	lp = lh
	lq = li
	lr = lj
	ls = lk
	lt = lm
	lu = lm
	lv = ll
cb:
	lw = 0
	lx = ln
	dx = lo
	ly = lp
	lz = lw
	lA = lq
	lB = lr
	lC = ls
	lD = lw
	lE = lt
	lF = lu
	lG = lv
cc:
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto aq
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lI
	if lI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aq:
	br = lx
	bs = lF
	bt = ly
	bu = lz
	bv = lG
	bw = lA
	bx = lB
	by = lC
	bz = lD
	bA = lE
	bB = 0
m:
	e5 = 0
	if bu == e5 {
		bC = br
		bD = bs
		bE = e5
		bF = bt
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		bM = bB
		goto n
	}
	dC = br
	dD = bs
	dE = e5
	dF = bt
	dG = bu
	dH = bv
	dI = bw
	dJ = bx
	dK = by
	dL = bz
	dM = bA
	dN = bB
cd:
	lZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lZ {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = l4
	if l4 != 0 {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	bC = dC
	bD = dD
	bE = dE
	bF = dF
	bG = dH
	bH = dI
	bI = dJ
	bJ = dK
	bK = dL
	bL = dM
	bM = dN
n:
	if bD == 0 {
		aL = bC
		aM = b
		aN = d
		aO = bE
		aP = bF
		aQ = bG
		aR = bH
		aS = bI
		aT = bJ
		aU = bK
		aV = bL
		aW = bM
		goto G
	}
	dO = bC
	dP = bD
	dQ = bE
	dR = bF
	dS = bG
	dT = bH
	dU = bI
	dV = bJ
	dW = bK
	dX = bL
	dY = bM
ce:
	l5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < l5 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = l6
	if l6 != 0 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	aL = dO
	aM = b
	aN = d
	aO = dQ
	aP = dR
	aQ = dS
	aR = dT
	aS = dU
	aT = dV
	aU = dW
	aV = dX
	aW = dY
G:
	if aO == 0 {
		goto H
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l7 {
		goto H
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l8
	if l8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aU == 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l9 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ma
	if ma != 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	mb = aL
	mc = aM
	md = aN
	me = aP
	mf = aQ
	mg = aR
	mh = aS
	mi = aT
	mj = aU
	mk = aV
	ml = aW
cf:
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
	K = mb
	L = mc
	N = md
	O = me
	P = mf
	Q = mg
	R = mh
	Y = mi
	S = mk
	T = ml
b:
	mm = m.G1
	Fn8478(m, mm+30511, Y, mm+2303)
	a = m.M
	e6 = 0
	if T == e6 {
		ab = K
		U = L
		at = N
		au = e6
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto f
	}
	cD = K
	cE = L
	cF = N
	cG = e6
	cH = O
	cI = P
	cJ = Q
	cK = R
	cL = S
	cM = T
ar:
	mn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mn {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mo
	if mo != 0 {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	ab = cD
	U = cE
	at = cF
	au = cG
	ac = cH
	ad = cI
	ae = cJ
	af = cK
	ag = cL
	goto f
I:
	Z = 0
	aa = 454
	goto a
as:
	lY = 0
	dC = lY
	dD = lO
	dE = lP
	dF = lQ
	dG = lR
	dH = lS
	dI = lT
	dJ = lU
	dK = lV
	dL = lW
	dM = lX
	dN = lY
	goto cd
at:
	cC = 0
	lO = lJ
	lP = lK
	lQ = cC
	lR = lL
	lS = cC
	lT = cC
	lU = cC
	lV = lM
	lW = lN
	lX = cC
	goto as
o:
	lJ = 0
	lK = dy
	lL = dz
	lM = dA
	lN = dB
	goto at
au:
	k9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k9 {
		goto av
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = la
	if la != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	qi = Fn8710(m)
	a = m.M
	if qi != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k8
	lb = m.G1
	if ax != 0 {
		goto ch
	}
	lc = 21920
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb + lc
	qj = m.G22
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, lb+45284, b+96)
	a = m.M
cg:
	as = 0
	br = as
	bs = as
	bt = as
	bu = ax
	bv = as
	bw = as
	bx = as
	by = 454
	bz = as
	bA = as
	bB = 0
	goto m
aw:
	k7 = m.G1
	Fn8478(m, k7+30511, k6, k7+2303)
	a = m.M
	bn = 0
	cD = t
	cE = b
	cF = d
	cG = bn
	cH = bn
	cI = bn
	cJ = bn
	cK = bn
	cL = bn
	cM = V
	goto ar
J:
	kM = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[210])))
	e2 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[211])))
	qc = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, qb, e2, qc)
	a = m.M
	if cz == 0 {
		goto cj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kN {
		X = cz
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = kN + 1
	X = cz
ax:
	qg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qh = m.G21
	if qg == qh {
		goto ck
	}
	bm = 0
	cA = X
	kU = -2147483646
	kV = b + 148
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	kW = 0
	cB = Fn8476(m, cA, kV, kU, kW)
	a = m.M
	if bm == kW {
		goto K
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kX {
		goto K
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kY
	if kY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	kZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kZ {
		goto ay
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = k0
	if k0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ay:
	k1 = 475
	if cB == 0 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k2 = 0
	Fn8513(m, cB, k2, k2)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	k5 = 475
	if k4 == 0 {
		mb = al
		mc = b
		md = d
		me = am
		mf = an
		mg = ao
		mh = ap
		mi = k5
		mj = cB
		mk = aq
		ml = ar
		goto cf
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = k5
	S = aq
	T = ar
	goto b
az:
	if kw == 0 {
		goto cm
	}
	cx = 0
	al = t
	am = cx
	an = cx
	ao = cx
	ap = cx
	aq = cx
	ar = V
	goto J
E:
	nK = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[209])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gv == 0 {
		goto cn
	}
	nM = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, gu)
	a = m.M
	a1 = nM
co:
	if a1 == 0 {
		goto aA
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aB:
	nO = m.G5
	if a1 == nO {
		goto aC
	}
	gy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gy {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gy + 1
cp:
	nP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[209])))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if gA == 0 {
		goto cq
	}
	nR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	ay = nR
cr:
	gB = 457
	gC = 0
	if ay != 0 {
		goto cs
	}
	dy = 0
	dz = n
	dA = gB
	dB = gC
	goto o
b7:
	m4 = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	av = m4
	goto b8
b9:
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aD
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	if fq == 0 {
		goto E
	}
	d4 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[212])))
	ft = m.Env.PyDict_Contains(m, d, m6)
	a = m.M
	if !(d4 <= ft) {
		Z = d4
		aa = 451
		goto a
	}
	if ft != 1 {
		goto E
	}
	fu = 453
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[212])))
	D = Fn8720(m, d, m8)
	a = m.M
	if D == 0 {
		Z = d4
		aa = fu
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fv + 1
ct:
	fw = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	fx = 0
	aY = m.Env.PyObject_VectorcallMethod(m, na, b+144, int32(-2147483646), fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto L
	}
	d5 = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		fA = d5
		goto cu
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto L
	}
	fA = fz
cu:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	cT = 0
	if aY == cT {
		bN = fx
		bO = fu
		bP = cT
		bQ = cT
		bR = cT
		goto e
	}
	fC = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[212])))
	nd = m.Env.PyDict_SetItem(m, d, nc, aY)
	a = m.M
	if !(fC <= nd) {
		bo = fC
		bp = aY
		bq = 453
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fD {
		goto aE
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	if fE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	fF = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[210])))
	d6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[215])))
	nf = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ne, d6, nf)
	a = m.M
	if bU == 0 {
		goto cv
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fG {
		A = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fG + 1
	A = bU
aF:
	nj = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[216])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if fK == 0 {
		goto cw
	}
	nl = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	aw = nl
cx:
	fL = 454
	fM = 0
	if aw != 0 {
		goto cy
	}
	dy = 0
	dz = A
	dA = fL
	dB = fM
	goto o
cv:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cz
	}
	ng = m.G16
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, fH, nh)
	a = m.M
	if ni == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	fI = Fn8485(m, d6)
	a = m.M
	if fI == 0 {
		goto I
	}
	A = fI
	goto aF
cw:
	nm = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	aw = nm
	goto cx
cy:
	nn = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[217])))
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if fO == 0 {
		goto cA
	}
	np = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	aZ = np
cB:
	if aZ == 0 {
		dy = aw
		dz = A
		dA = fL
		dB = fM
		goto o
	}
	nr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ns = m.G21
	if nr == ns {
		goto cC
	}
	a0 = 0
	fT = b + 144 | 4
	bV = A
	fU = -2147483645
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	fV = 0
	k = Fn8476(m, bV, fT, fU, fV)
	a = m.M
	if a0 == fV {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fY {
		goto aG
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	f2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f2 {
		goto aI
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3
	if f3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if k == 0 {
		goto I
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nt = m.G31
	if f4 == nt {
		goto cE
	}
	nu = m.G32
	if f4 != nu {
		goto cF
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != 2 {
		bW = f5
		goto aJ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f7 {
		f8 = f6
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f7 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = nv
cG:
	d9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if f9 <= 1073741823 {
		ec = d9
		gg = cU
		gh = f9
		goto aK
	}
	bX = d9
	bY = cU
aL:
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gi {
		t = bX
		V = bY
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gj
	if gj == 0 {
		gq = bX
		gr = bY
		gs = k
		goto aM
	}
	t = bX
	V = bY
p:
	nG = m.G9
	if t == nG {
		goto aN
	}
	nH = m.G10
	if t == nH {
		goto aN
	}
	nI = m.G5
	if t != nI {
		goto cH
	}
aN:
	nJ = m.G9
	kw = base.B2i32(t == nJ)
	goto az
cA:
	nq = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	aZ = nq
	goto cB
cC:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < fP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = fP + 1
cI:
	fQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fQ + 1
cJ:
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	a0 = d8
	fT = b + 144
	bV = d7
	fU = 4
	goto cD
aM:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	t = gq
	V = gr
	goto p
cK:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto aP
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	nD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	ax = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ax != 0 {
		goto cL
	}
	k8 = 0
	goto au
aQ:
	bo = 0
	bp = k
	bq = 454
	goto g
cF:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto cK
	}
	goto aQ
aK:
	*(*int32)(unsafe.Add(a, uint32(ec))) = gh + 1
	bX = ec
	bY = gg
	goto aL
cM:
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cN:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= gf {
		bX = eb
		bY = cV
		goto aL
	}
	ec = eb
	gg = cV
	gh = gf
	goto aK
aJ:
	if bW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	nw = m.G1
	nx = m.G22
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+104371, b+64)
	a = m.M
	goto aQ
cE:
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ga == 2 {
		goto cM
	}
	bW = ga
	goto aJ
cO:
	ea = 0
	gb = 454
	if bW < ea {
		bo = ea
		bp = k
		bq = gb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	gc = m.G1
	if bW == 1 {
		goto cP
	}
	gd = 21920
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gc + gd
	nA = m.G22
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, gc+45284, b+80)
	a = m.M
	bo = ea
	bp = k
	bq = gb
	goto g
cP:
	gd = 104833
	goto cQ
cL:
	bZ = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bZ == 0 {
		k8 = 1
		goto au
	}
	gm = 0
	nE = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nF = Fn8709(m, nE, 2)
	a = m.M
	if !(gm <= nF) {
		lJ = gm
		lK = y
		lL = ax
		lM = 454
		lN = bZ
		goto at
	}
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		t = bZ
		V = ax
		goto p
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		t = bZ
		V = ax
		goto p
	}
	gq = bZ
	gr = ax
	gs = y
	goto aM
cH:
	gt = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= gt {
		kw = gt
		goto az
	}
	k6 = 455
	goto aw
cn:
	nN = m.Env.PyObject_GetAttr(m, c, gu)
	a = m.M
	a1 = nN
	goto co
aA:
	Z = 0
	aa = 457
	goto a
aR:
	Z = 0
	aa = 463
	goto a
N:
	bN = eY
	bO = eZ
	bP = f
	bQ = e
	bR = 0
	goto e
aS:
	eY = eg
	eZ = 466
	goto N
aT:
	eX = 0
	lO = kr
	lP = ks
	lQ = eX
	lR = kt
	lS = f
	lT = e
	lU = eX
	lV = ku
	lW = kv
	lX = eX
	goto as
aU:
	kn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	p2 = Fn8710(m)
	a = m.M
	if p2 != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km
	kp = m.G1
	if aC != 0 {
		goto cS
	}
	kq = 21920
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kp + kq
	p3 = m.G22
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, kp+45284, b+32)
	a = m.M
cR:
	bj = 0
	br = bj
	bs = bj
	bt = bj
	bu = aC
	bv = f
	bw = e
	bx = bj
	by = 466
	bz = bj
	bA = bj
	bB = 0
	goto m
O:
	bN = h
	bO = eW
	bP = f
	bQ = e
	bR = g
	goto e
h:
	if a9 == 0 {
		goto cU
	}
	lx = a8
	dx = a9
	ly = bh
	lz = bf
	lA = bb
	lB = ba
	lC = bc
	lD = bd
	lE = be
	lF = bg
	lG = bi
	goto cc
aC:
	n1 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[209])))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if gP == 0 {
		goto cV
	}
	n3 = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	a2 = n3
cW:
	if a2 != 0 {
		goto cX
	}
	Z = 0
	aa = 458
	goto a
cq:
	nS = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	ay = nS
	goto cr
cs:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[218])))
	b0 = m.Env.PyNumber_Add(m, ay, nU)
	a = m.M
	if b0 == 0 {
		dy = ay
		dz = n
		dA = gB
		dB = gC
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	E = m.Env.PyObject_VectorcallMethod(m, nW, b+144, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		goto aX
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto aY
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gI
	if gI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aY:
	if E == 0 {
		goto aA
	}
	nX = m.G9
	if E == nX {
		goto aZ
	}
	nY = m.G10
	if E == nY {
		goto aZ
	}
	nZ = m.G5
	if E != nZ {
		goto cY
	}
aZ:
	n0 = m.G9
	gL = base.B2i32(E == n0)
cZ:
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto a0
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	if gL != 0 {
		goto aC
	}
	az = 0
	al = az
	am = az
	an = az
	ao = az
	ap = az
	aq = az
	ar = az
	goto J
cY:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gJ <= gK {
		gL = gK
		goto cZ
	}
	ah = 0
	a8 = ah
	a9 = E
	ba = ah
	bb = ah
	bc = 457
	bd = ah
	be = ah
	bf = gJ
	bg = ah
	bh = ah
	bi = ah
	goto h
cV:
	n4 = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	a2 = n4
	goto cW
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	n5 = m.G5
	if a2 != n5 {
		goto c0
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gS {
		f = n
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gS + 1
	f = n
a2:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[212])))
	g5 = m.Env.PyDict_GetItemWithError(m, d, od)
	a = m.M
	if g5 != 0 {
		e = g5
		goto a3
	}
	oe = m.G5
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		e = oe
		goto a3
	}
	mp = 0
	mq = 464
	mr = f
	goto b3
a4:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if hZ != 0 {
		goto c1
	}
	if 1073741823 < aD {
		goto a5
	}
	h0 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a5:
	h1 = 0
	ai = m.Env.PyList_New(m, h1)
	a = m.M
	if ai == h1 {
		eW = hW
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	if b9 == 1073741823 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b9 == 0 {
		ep = ai
		goto a6
	}
	p = ai
d:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	o2 = m.G32
	if h2 == o2 {
		goto c2
	}
	o3 = m.G31
	if h2 != o3 {
		goto c3
	}
c2:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h3 <= 1073741823 {
		goto c4
	}
	c5 = 0
	i = p
	ca = 0
P:
	er = b + 148
	ia = 0
	G = ia
	H = c5
	s = ia
q:
	if ca != 0 {
		goto c5
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o7 = m.G32
	ib = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o6 != o7 {
		goto c6
	}
	if ib <= H {
		goto r
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(o8+H<<2)))
	ic = *(*int32)(unsafe.Add(a, uint32(es)))
	if ic < 1073741824 {
		ie = ic
		eu = es
		goto a7
	}
	ev = es
a8:
	cb = H + 1
	u = ev
c7:
	if G == 0 {
		goto Q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ik {
		goto Q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = il
	if il != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ex = pc
c8:
	aE = *(*int32)(unsafe.Add(a, uint32(ex)))
	if aE == 0 {
		goto c9
	}
	pd = m.G5
	if aE != pd {
		goto da
	}
c9:
	im = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if im != 0 {
		ex = im
		goto c8
	}
	ey = 0
	c6 = ey
	v = ey
	w = ey
db:
	pf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[220])))
	pg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if iq == 0 {
		goto dc
	}
	ph = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, u, ip)
	a = m.M
	B = ph
dd:
	ir = 471
	if B == 0 {
		dk = ir
		C = s
		goto R
	}
	pj = m.G5
	if h != pj {
		goto de
	}
	pk = m.G1
	pl = m.G12
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+56954)
	a = m.M
df:
	ck = B
	df = 471
	dg = s
	dh = 0
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jy {
		goto ba
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jz
	if jz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ba:
	if dh == 0 {
		dk = df
		C = dg
		goto R
	}
	cl = df
	cm = dg
	cn = dh
bb:
	jA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jA {
		di = cl
		dj = cm
		goto S
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jB
	if jB != 0 {
		di = cl
		dj = cm
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	di = cl
	dj = cm
S:
	dk = di
	C = dj
R:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	if aj != 0 {
		goto dg
	}
	jC = 0
	j = jC
	J = jC
T:
	jF = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[210])))
	eJ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[211])))
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, pI, eJ, pJ)
	a = m.M
	if cq == 0 {
		goto dh
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		q = cq
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jG + 1
	q = cq
bc:
	if j == q {
		dm = 1
		goto U
	}
	pN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+84))
	if -1 < pO {
		goto V
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pP&64 == 0 {
		goto V
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < jJ {
		goto bd
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if pR&64 == 0 {
		goto bd
	}
	jK = 1
	if j == q {
		cr = jK
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eK == 0 {
		goto di
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if 1 <= jL {
		goto dj
	}
	jP = 0
dk:
	dm = jP
U:
	jX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jX {
		goto be
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jY
	if jY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
be:
	if aj == 0 {
		goto bf
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if p0 == J {
		goto bf
	}
	p1 = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
bf:
	dn = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aj
	if dn == 0 {
		goto W
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jZ {
		goto W
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j0
	if j0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j1 {
		goto X
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j2
	if j2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if J == 0 {
		goto Y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j3 {
		goto Y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j4
	if j4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if dm != 0 {
		goto dl
	}
	eV = 0
	ct = eV
	cu = dk
	cv = eV
	cw = eV
dm:
	kf = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = c6
	if dq == 0 {
		goto Z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kg {
		goto Z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kh
	if kh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Z:
	if v == 0 {
		goto aa
	}
	ki = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if w == 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kk {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kl
	if kl != 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a8 = h
	a9 = ct
	ba = g
	bb = e
	bc = cu
	bd = cv
	be = C
	bf = cw
	bg = i
	bh = u
	bi = f
	goto h
bg:
	oX = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oX
	oY = m.G1
	oZ = m.G12
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, oY+61493, b+48)
	a = m.M
	goto aR
c0:
	n6 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[209])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gU == 0 {
		goto dn
	}
	n8 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	aA = n8
do:
	if aA == 0 {
		goto aR
	}
	gV = m.Env.PyObject_Size(m, aA)
	a = m.M
	if gV != -1 {
		goto dp
	}
	bo = 0
	bp = aA
	bq = 463
	goto g
dn:
	n9 = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	aA = n9
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	gY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gY)+56))
	if ee == 0 {
		goto bg
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if oa == 0 {
		goto bg
	}
	ef = 463
	cW = 0
	b1 = m.Env.PyLong_FromSsize_t(m, gV+1)
	a = m.M
	if b1 == cW {
		Z = cW
		aa = ef
		goto a
	}
	gZ = m.G5
	b2 = m.Env.PySlice_New(m, b1, gZ, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bi:
	if b2 == 0 {
		Z = cW
		aa = ef
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	g2 = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bj:
	cX = 0
	if g2 == cX {
		bN = cW
		bO = ef
		bP = cX
		bQ = cX
		bR = cX
		goto e
	}
	f = g2
	goto a2
a3:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
dq:
	eg = 0
	g7 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[212])))
	oh = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[221])))
	oi = m.Env.PyDict_SetItem(m, d, og, oh)
	a = m.M
	if !(eg <= oi) {
		eY = eg
		eZ = 465
		goto N
	}
	g8 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[210])))
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[215])))
	ok = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eh, ok)
	a = m.M
	if b3 == 0 {
		goto dr
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g9 {
		F = b3
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = g9 + 1
	F = b3
bk:
	oo = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[216])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hd == 0 {
		goto ds
	}
	oq = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, hc)
	a = m.M
	aB = oq
dt:
	if aB != 0 {
		goto du
	}
	hg = 0
dv:
	kr = 0
	ks = hg
	kt = F
	ku = 466
	kv = 0
	goto aT
dr:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto dw
	}
	ol = m.G16
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, ha, om)
	a = m.M
	if on == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hb = Fn8485(m, eh)
	a = m.M
	if hb == 0 {
		goto aS
	}
	F = hb
	goto bk
ds:
	or = m.Env.PyObject_GetAttr(m, c, hc)
	a = m.M
	aB = or
	goto dt
dx:
	ow = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ox = m.G21
	if ow == ox {
		goto dy
	}
	hl = b + 144 | 4
	b4 = F
	hm = -2147483645
	a4 = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	hn = 0
	l = Fn8476(m, b4, hl, hm, hn)
	a = m.M
	if a4 == hn {
		goto ab
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ab
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ab:
	hq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hq {
		goto bl
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hr
	if hr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	hs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hs {
		goto bm
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ht
	if ht != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if l != 0 {
		goto dA
	}
	eY = 0
	eZ = 466
	goto N
du:
	os = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[217])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if hf == 0 {
		goto dB
	}
	ou = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	a3 = ou
dC:
	if a3 != 0 {
		goto dx
	}
	hg = aB
	goto dv
dB:
	ov = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	a3 = ov
	goto dC
dy:
	ei = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hh {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hh + 1
dD:
	hi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hi + 1
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto bo
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bo:
	hl = b + 144
	b4 = ei
	hm = 4
	a4 = ej
	goto dz
dA:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oy = m.G31
	if hw == oy {
		goto dF
	}
	oz = m.G32
	if hw != oz {
		goto dG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hx != 2 {
		b5 = hx
		goto bp
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hz {
		hA = hy
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hz + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hA = oA
dH:
	ek = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hB <= 1073741823 {
		en = ek
		hI = hB
		hJ = cY
		goto bq
	}
	b6 = ek
	b7 = cY
br:
	hK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hK {
		h = b6
		g = b7
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hL
	if hL == 0 {
		hR = b6
		hS = l
		hT = b7
		goto bs
	}
	h = b6
	g = b7
s:
	oL = m.G5
	if e == oL {
		goto bt
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[212])))
	oO = m.Env.PyObject_SetItem(m, h, oN, e)
	a = m.M
	if 0 <= oO {
		goto bt
	}
	eW = 468
	goto O
bs:
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
	h = hR
	g = hT
	goto s
dI:
	hM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hM {
		goto bu
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hN
	if hN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bu:
	oI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	aC = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aC != 0 {
		goto dJ
	}
	km = 0
	goto aU
bv:
	ds = 0
	dt = l
	du = e
	dv = 466
	dw = f
	goto F
dG:
	z = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if z != 0 {
		goto dI
	}
	goto bv
bq:
	*(*int32)(unsafe.Add(a, uint32(en))) = hI + 1
	b6 = en
	b7 = hJ
	goto br
dK:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hG + 1
dL:
	em = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= hH {
		b6 = em
		b7 = cZ
		goto br
	}
	en = em
	hI = hH
	hJ = cZ
	goto bq
bp:
	if b5 < 3 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oB = m.G1
	oC = m.G22
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+104371, b)
	a = m.M
	goto bv
dF:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hC == 2 {
		goto dK
	}
	b5 = hC
	goto bp
dM:
	el = 0
	hD = 466
	if b5 < el {
		ds = el
		dt = l
		du = e
		dv = hD
		dw = f
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	hE = m.G1
	if b5 == 1 {
		goto dN
	}
	hF = 21920
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hE + hF
	oF = m.G22
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hE+45284, b+16)
	a = m.M
	ds = el
	dt = l
	du = e
	dv = hD
	dw = f
	goto F
dN:
	hF = 104833
	goto dO
dJ:
	b8 = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b8 == 0 {
		km = 1
		goto aU
	}
	hO = 0
	oJ = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	oK = Fn8709(m, oJ, 2)
	a = m.M
	if !(hO <= oK) {
		kr = b8
		ks = z
		kt = aC
		ku = 466
		kv = hO
		goto aT
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		h = b8
		g = aC
		goto s
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hQ
	if hQ != 0 {
		h = b8
		g = aC
		goto s
	}
	hR = b8
	hS = z
	hT = aC
	goto bs
bt:
	oP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[222])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if hV == 0 {
		goto dP
	}
	oR = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	o = oR
dQ:
	hW = 469
	if o == 0 {
		eW = hW
		goto O
	}
	oT = m.G9
	if o == oT {
		goto bw
	}
	oU = m.G10
	if o == oU {
		goto bw
	}
	oV = m.G5
	if o != oV {
		goto dR
	}
bw:
	oW = m.G9
	hZ = base.B2i32(o == oW)
	goto a4
dP:
	oS = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	o = oS
	goto dQ
dR:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto a4
	}
	c0 = 0
	bC = h
	bD = o
	bE = c0
	bF = c0
	bG = f
	bH = e
	bI = g
	bJ = 469
	bK = hX
	bL = c0
	bM = c0
	goto n
a6:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	p = ep
	goto d
c1:
	if 1073741823 < aD {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	if aD == 1073741823 {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		p = o
		goto d
	}
	ep = o
	goto a6
bx:
	if 1073741823 < eq {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	h9 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h9
	if h9 != 0 {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = c2
	i = c3
	ca = c4
	goto P
c3:
	h6 = 469
	h7 = 0
	c1 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if c1 != 0 {
		goto dS
	}
	lf = h
	lg = p
	lh = h7
	li = e
	lj = g
	lk = h6
	ll = f
	goto ca
c4:
	h4 = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = h4
	h5 = 0
	eq = h4
	c2 = h5
	c3 = p
	c4 = h5
	goto bx
dS:
	o4 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(o4)+112))
	if h8 == 0 {
		ln = h
		lo = p
		lp = h7
		lq = e
		lr = g
		ls = h6
		lt = 0
		lu = c1
		lv = f
		goto cb
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(p)))
	eq = o5
	c2 = -1
	c3 = c1
	c4 = h8
	goto bx
r:
	ii = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ij
	if ij != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
by:
	al = h
	am = G
	an = f
	ao = e
	ap = g
	aq = s
	ar = 0
	goto J
c5:
	ig = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ig != 0 {
		cb = H
		u = ig
		goto c7
	}
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto r
	}
	o9 = m.G23
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = Fn8514(m, ih, pa)
	a = m.M
	if pb != 0 {
		goto dT
	}
	ew = 0
	dO = h
	dP = i
	dQ = ew
	dR = G
	dS = f
	dT = e
	dU = g
	dV = 469
	dW = ew
	dX = s
	dY = ew
	goto ce
a7:
	*(*int32)(unsafe.Add(a, uint32(eu))) = ie + 1
	ev = eu
	goto a8
c6:
	if ib <= H {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(i+16+H<<2)))
	id = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < id {
		ev = et
		goto a8
	}
	ie = id
	eu = et
	goto a7
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
da:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = in + 1
dU:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < io {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = io + 1
dV:
	pe = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	c6 = aE
	v = ez
	w = pe
	goto db
dc:
	pi = m.Env.PyObject_GetAttr(m, u, ip)
	a = m.M
	B = pi
	goto dd
ac:
	di = 472
	dj = r
	goto S
t:
	ab = h
	U = b
	at = d
	au = i7
	ac = u
	ad = f
	ae = e
	af = g
	ag = r
	goto f
bz:
	pq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pr = m.G21
	if pq == pr {
		goto dW
	}
	cd = B
	a5 = 0
	iy = -2147483647
	iz = er
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	r = m.Env.PyObject_VectorcallDict(m, cd, iz, iy, cc)
	a = m.M
	if a5 == 0 {
		goto ad
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto ad
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ad:
	iC = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iC {
		goto bA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iD
	if iD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bA:
	iE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iE {
		goto bB
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iF
	if iF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bB:
	if r == 0 {
		dk = ir
		C = s
		goto R
	}
	if s == 0 {
		goto ae
	}
	iG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iG {
		goto ae
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iH
	if iH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	iI = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[210])))
	eD = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[223])))
	pt = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, ps, eD, pt)
	a = m.M
	if ce == 0 {
		goto dY
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iJ {
		x = ce
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = iJ + 1
	x = ce
bC:
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iM + 1
dZ:
	iN = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = px
	py = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	aF = m.Env.PyObject_VectorcallMethod(m, py, b+144, int32(-2147483646), int32(0))
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iO {
		goto bD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iP
	if iP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	if aF != 0 {
		goto d0
	}
	cl = 472
	cm = r
	cn = x
	goto bb
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	pp = m.G11
	it = Fn8476(m, pp, er, -2147483647, eA)
	a = m.M
	if it != 0 {
		cc = it
		goto bz
	}
	ck = B
	df = 471
	dg = s
	dh = eA
	goto a9
de:
	pn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	po = m.G11
	if pn != po {
		goto d1
	}
	is = m.Env.PyDict_Copy(m, h)
	a = m.M
	if is != 0 {
		cc = is
		goto bz
	}
	goto df
dW:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iu {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iu + 1
d2:
	iv = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iv {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iv + 1
d3:
	iw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iw {
		goto bE
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ix
	if ix != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bE:
	cd = eB
	a5 = eC
	iy = 2
	iz = b + 144
	goto dX
dY:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto d4
	}
	pu = m.G16
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iK, pv)
	a = m.M
	if pw == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iL = Fn8485(m, eD)
	a = m.M
	if iL == 0 {
		goto ac
	}
	x = iL
	goto bC
d0:
	pz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pA = m.G27
	if pz != pA {
		goto d5
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		aG = r
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iQ + 1
	aG = r
bF:
	W = m.Env.PyNumber_Add(m, aF, aG)
	a = m.M
	if W != 0 {
		goto d6
	}
	eG = 0
	eH = aF
	c8 = aG
	eI = x
d7:
	jr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jr {
		goto bG
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = js
	if js != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bG:
	if W == 0 {
		cf = eG
		cg = eH
		ch = eI
		goto af
	}
	c9 = eG
	da = eH
	db = eI
d8:
	jt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jt {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ju
	if ju != 0 {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cf = c9
	cg = da
	ch = db
af:
	if cg == 0 {
		ci = cf
		cj = ch
		goto ag
	}
	dc = cf
	dd = cg
	de = ch
d9:
	jv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jv {
		ci = dc
		cj = de
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jw
	if jw != 0 {
		ci = dc
		cj = de
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ci = dc
	cj = de
ag:
	jx = 472
	if ci == 0 {
		cl = jx
		cm = r
		cn = cj
		goto bb
	}
	ck = ci
	df = jx
	dg = r
	dh = cj
	goto a9
d5:
	iR = 0
	iS = m.Env.PyObject_Str(m, r)
	a = m.M
	if iS == iR {
		dc = iR
		dd = aF
		de = x
		goto d9
	}
	aG = iS
	goto bF
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iT {
		goto bH
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iU
	if iU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bH:
	iV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iV {
		goto bI
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iW
	if iW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bI:
	pB = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[225])))
	pC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if iY == 0 {
		goto ea
	}
	pD = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, r, iX)
	a = m.M
	aH = pD
eb:
	if aH != 0 {
		goto ec
	}
	iZ = 0
	c9 = iZ
	da = iZ
	db = x
	goto d8
ea:
	pE = m.Env.PyObject_GetAttr(m, r, iX)
	a = m.M
	aH = pE
	goto eb
ec:
	pF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pG = m.G21
	if pF == pG {
		goto ed
	}
	aI = 0
	i4 = -2147483648
	a6 = x
	i5 = er
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	pH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[226])))
	if aJ == 0 {
		goto ef
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i6 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i6 + 1
eg:
	i7 = m.Env.PyObject_Vectorcall(m, a6, i5, i4, aJ)
	a = m.M
	if aI == 0 {
		goto ah
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i8 {
		goto ah
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i9
	if i9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	ja = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ja {
		goto bJ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jb
	if jb != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jc {
		goto bK
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jd
	if jd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bK:
	je = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < je {
		goto bL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jf
	if jf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bL:
	jg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	if i7 == 0 {
		goto ac
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ji {
		goto bN
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jj
	if jj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bN:
	jk = *(*int32)(unsafe.Add(a, uint32(I)+92))
	c7 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = c6
	if c7 == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ai:
	if v == 0 {
		goto aj
	}
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto aj
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if w == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jp {
		goto t
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jq
	if jq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto t
ed:
	eE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < i0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = i0 + 1
eh:
	i1 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < i1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = i1 + 1
ei:
	i2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i2 {
		goto bO
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i3
	if i3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	aI = eF
	i4 = 1
	a6 = eE
	i5 = b + 144
	goto ee
ef:
	eG = aI
	eH = 0
	c8 = aH
	eI = a6
	goto d7
dg:
	co = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jD {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jD + 1
ej:
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if cp == 0 {
		j = co
		J = 0
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		j = co
		J = cp
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jE + 1
	j = co
	J = cp
	goto T
dh:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto ek
	}
	pK = m.G16
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_GivenExceptionMatches(m, jH, pL)
	a = m.M
	if pM == 0 {
		goto el
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	jI = Fn8485(m, eJ)
	a = m.M
	if jI != 0 {
		q = jI
		goto bc
	}
el:
	ct = j
	cu = 473
	cv = aj
	cw = J
	goto dm
V:
	pZ = m.Env.PyErr_GivenExceptionMatches(m, j, q)
	a = m.M
	dm = pZ
	goto U
bd:
	if jJ&67108864 == 0 {
		goto V
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= eO {
		goto em
	}
	eU = 0
bP:
	dm = eU
	goto U
i:
	jP = cr
	goto dk
di:
	eN = j
en:
	if eN == 0 {
		goto eo
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if jO != q {
		eN = jO
		goto en
	}
	cr = jK
	goto i
dj:
	eL = eK + 16
	eM = jL + -1
ep:
	jM = *(*int32)(unsafe.Add(a, uint32(eL)))
	jN = base.B2i32(jM == q)
	if jM == q {
		cr = jN
		goto i
	}
	if eM != 0 {
		eL = eL + 4
		eM = eM + -1
		goto ep
	}
	cr = jN
	goto i
eo:
	pS = m.G18
	cr = base.B2i32(q == pS)
	goto i
em:
	eP = q + 16
	jQ = eO
eq:
	pT = *(*int32)(unsafe.Add(a, uint32(eP)))
	if j == pT {
		goto er
	}
	jR = jQ + -1
	if jR != 0 {
		eP = eP + 4
		jQ = jR
		goto eq
	}
	eQ = 0
es:
	a7 = *(*int32)(unsafe.Add(a, uint32(q+16+eQ<<2)))
	pU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+84))
	if -1 < pV {
		goto j
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if pW&64 == 0 {
		goto j
	}
	dl = 1
	if j == a7 {
		cs = dl
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eR == 0 {
		goto et
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if jS < 1 {
		goto j
	}
	eS = eR + 16
	jT = jS
eu:
	pX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if pX == a7 {
		cs = dl
		goto k
	}
	jU = jT + -1
	if jU == 0 {
		goto j
	}
	eS = eS + 4
	jT = jU
	goto eu
er:
	eU = 1
	goto bP
k:
	eU = cs
	goto bP
ev:
	cs = 0
	goto k
j:
	jW = eQ + 1
	if jW != eO {
		eQ = jW
		goto es
	}
	goto ev
et:
	eT = j
ew:
	if eT == 0 {
		goto ex
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+128))
	if jV != a7 {
		eT = jV
		goto ew
	}
	cs = dl
	goto k
ex:
	pY = m.G18
	if a7 == pY {
		cs = dl
		goto k
	}
	goto j
dl:
	do = *(*int32)(unsafe.Add(a, uint32(I)+88))
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = j5
	if do == j5 {
		goto ak
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j6 {
		goto ak
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = j7
	if j7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ak:
	j8 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dp = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = c6
	if dp == 0 {
		goto al
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j9 {
		goto al
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ka
	if ka != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
al:
	if v == 0 {
		goto am
	}
	kb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kb {
		goto am
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kc
	if kc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if w == 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kd {
		G = u
		H = cb
		s = C
		goto q
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ke
	if ke != 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = u
	H = cb
	s = C
	goto q
cU:
	br = a8
	bs = bg
	bt = bh
	bu = bf
	bv = bi
	bw = bb
	bx = ba
	by = bc
	bz = bd
	bA = be
	bB = 0
	goto m
cS:
	kq = 104833
	goto cT
cm:
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[223])))
	ak = Fn8475(m, p7)
	a = m.M
	if ak == 0 {
		k6 = 456
		goto aw
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G21
	if p8 == p9 {
		goto ey
	}
	kB = b + 148
	kC = -2147483648
	bk = ak
	dr = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	qa = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[227])))
	if aK == 0 {
		kK = bk
		kL = dr
		goto eA
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kD {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kD + 1
eB:
	kE = m.Env.PyObject_Vectorcall(m, bk, kB, kC, aK)
	a = m.M
	Fn8439(m, dr)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kF {
		goto bQ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kG
	if kG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kH {
		goto bR
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kI
	if kI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if kE != 0 {
		goto eC
	}
	kJ = 0
	kK = kJ
	kL = kJ
eA:
	bl = 0
	br = t
	bs = bl
	bt = bl
	bu = kK
	bv = bl
	bw = bl
	bx = bl
	by = 456
	bz = kL
	bA = bl
	bB = V
	goto m
ey:
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kx {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kx + 1
eD:
	ky = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ky {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ky + 1
eE:
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kz {
		goto bS
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kA
	if kA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bS:
	kB = b + 144
	kC = 1
	bk = e0
	dr = e1
	goto ez
eC:
	cy = 0
	cD = t
	cE = b
	cF = d
	cG = kE
	cH = cy
	cI = cy
	cJ = cy
	cK = cy
	cL = cy
	cM = V
	goto ar
cj:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto bT
	}
	qd = m.G16
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, kO, qe)
	a = m.M
	if qf != 0 {
		goto eF
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
bT:
	kP = Fn8485(m, e2)
	a = m.M
	if kP != 0 {
		X = kP
		goto ax
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
ck:
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kQ {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kQ + 1
eG:
	kR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kR {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kR + 1
eH:
	kS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bU:
	bm = e4
	cA = e3
	kU = 3
	kV = b + 144
	goto cl
ch:
	lc = 104833
	goto ci
}
func Fn11237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j7, b, d9, j8, cS, cT, ea, cU, eb, j9, ka, aK, kb, ec, kc, ed int32
	var bR, ee, kd, ef, ke, bS, eg, cV, bh, eh, kf, ei, kg, ej, cW, kh int32
	var ek, ki, bi, kj, el, em, kk, kl, km, en, eo, bT, ep, eq, er, bU int32
	var es, f, E, et, eu, ev, ew, kn, cX, ko, bj, ex, ey, ez, kp, kq int32
	var kr, eA, bV, ks, aL, cY, eB, bW, kt, ku, kv, eC, eD, kw, cZ, kx int32
	var bk, eE, eF, ky, kz, kA, eG, kB, c0, kC, eH, kD, c1, kE, bl, eI int32
	var eJ, kF, kG, kH, eK, P, kI, eL, kJ, eM, kK, kL, G, eN, eO, eP int32
	var kM, kN, bX, bY, eQ, eR, eS, eT, aM, bm, eU, eV, eW, e, eX, eY int32
	var c2, eZ, e0, e1, kO, kP, kQ, e2, c3, e3, e4, e5, kR, kS, kT, kU int32
	var kV, kW, e6, c4, e7, e8, kX, aN, bn, kY, kZ, F, e9, fa, fb, fc int32
	var k0, c5, k1, bo, fd, k2, ad, fe, ff, k3, k4, k5, bZ, k6, bp, c6 int32
	var fg, k7, k8, fh, k9, c7, la, bq, fi, fj, lb, lc, ld, c8, br, fk int32
	var fl, fm, fn, fo, le, c9, lf, bs, fp, fq, lg, lh, li, fr, da, B int32
	var fs, lj, lk, aO, db, ft, fu, fv, ll, lm, ln, lo, lp, lq, lr, ls int32
	var fw, fx, lt, al, dc, fy, fz, fA, fB, c, fC, fD, lu, lv, lw, fE int32
	var lx, ly, lz, lA, dd, H, fF, fG, lB, lC, fH, de, fI, fJ, lD, Q int32
	var lE, fK, lF, fL, lG, d, y, lH, lI, g, aP, lJ, lK, lL, fM, b0 int32
	var fN, fO, fP, lM, fQ, fR, lN, lO, lP, lQ, lR, lS, I, lT, lU, lV int32
	var am, df, fS, fT, fU, lW, lX, lY, lZ, fV, b1, l4, b2, b3, fW, fX int32
	var h, fY, l5, l6, l7, fZ, b4, f0, f1, f2, l8, f3, f4, l9, ma, mb int32
	var mc, md, me, J, mf, mg, mh, an, dg, f5, f6, f7, mi, mj, mk, ml int32
	var f8, b5, mm, b6, b7, f9, ga, j, mn, mo, dh, gb, mp, mq, gc, gd int32
	var mr, ms, mt, mu, bt, b8, mv, mw, mx, ge, my, bu, b9, ao, gf, gg int32
	var gh, mz, gi, di, dj, dk, mA, mB, mC, mD, mE, mF, K, aQ, mG, mH int32
	var mI, dl, ap, ca, gj, mJ, gk, gl, mK, mL, mM, mN, cb, gm, dm, cc int32
	var cd, ce, gn, gp, z, A, mO, gq, gr, mP, dn, mQ, bv, gs, gt, mR int32
	var mS, mT, gu, mU, do, mV, gv, gw, ae, mW, mX, cf, cg, gx, gy, gz int32
	var gA, aR, gB, bw, gC, gD, dp, gE, gF, gG, gH, gI, mY, ch, mZ, gJ int32
	var m0, gK, m1, R, gL, gM, m2, dq, m3, ci, gN, gO, m4, m5, m6, gP int32
	var gQ, gR, dr, ds, C, gS, gT, gU, gV, gW, gX, aq, m7, m8, m9, cj int32
	var ck, gY, gZ, g0, g1, g2, aS, bx, g3, g4, na, ar, g5, dt, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, du, he, dv, by, aT, hf, hg, hh, as, hi int32
	var dw, dx, dy, at, bz, bA, S, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, dz, af, nb, nc, cl, cm, hj, hk, hl, hm, hn, bB int32
	var aU, ho, hp, i, hq, hr, cn, hs, ht, hu, nd, ag, hv, ne, nf, hw int32
	var hx, co, hy, ng, hz, cp, hA, hB, bC, nh, ni, nj, nk, nl, dA, nm int32
	var hC, hD, nn, no, np, nq, bD, hE, bE, hF, dB, dC, hG, hH, nr, D int32
	var hI, hJ, dD, ns, dE, aV, bF, hK, hL, hM, nt, hN, nu, hO, hP, nv int32
	var nw, nx, ny, hQ, nz, nA, nB, hR, hS, au, av, hT, bG, nC, dF, aw int32
	var nD, hU, dG, hV, dH, hW, nE, ax, L, T, hX, hY, nF, dI, nG, bH int32
	var hZ, h0, nH, nI, nJ, dJ, ah, nK, nL, cq, cr, h1, h2, h3, h4, aW int32
	var bI, h5, h6, aX, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, cs int32
	var ij, ik, ay, ct, il, im, dK, in, nM, cu, az, ai, nN, io, nO, nP int32
	var nQ, nR, nS, dL, ip, iq, dM, nT, ir, dN, is, nU, nV, dO, cv, nW int32
	var dP, nX, bJ, it, iu, nY, nZ, n0, iv, U, n1, iw, n2, ix, n3, n4 int32
	var aY, iy, iz, cw, iA, iB, iC, cx, iD, iE, iF, cy, iG, iH, iI, cz int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, V, iR, iS, n5, dQ, n6, bK, iT int32
	var iU, n7, n8, n9, iV, oa, dR, ob, aj, oc, od, cA, cB, iW, iX, iY int32
	var iZ, aZ, bL, i0, i1, oe, aA, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var of, og, ak, jb, jc, jd, dS, W, a0, a1, N, je, X, Y, Z, jf int32
	var jg, dT, jh, ji, jj, O, aa, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var ab, bb, bc, bd, be, bf, cC, jk, jl, cD, jm, jn, cE, jo, jp, jq int32
	var jr, js, jt, ju, dU, dV, dW, dX, dY, dZ, d0, d1, bM, d2, d3, d4 int32
	var bN, bO, jv, jw, jx, jy, jz, jA, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, jB, jC, aB, bg, ac, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, cQ, jV, jW, cR, jX, jY, bP, bQ int32
	var oh, oi, oj, jZ, d5, j0, j1, ok, ol, j2, j3, om, on, j4, d6, oo int64
	var op, j5, d7, oq, or, j6, d8 int64
	var os float64
	_, _, _, _, _ = kj, km, nk, np, nx
	j7 = m.G0
	b = j7 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d9 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j8
	oh = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oh
	if l3 == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS <= -1 {
		goto f
	}
	if cS == 0 {
		goto am
	}
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 97193
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 21920
	kj = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bs
	}
	el = bi + 5130
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	if l2 < 0 {
		goto bu
	}
	em = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	kk = m.G12
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bi+104287, b)
	a = m.M
f:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bT == 0 {
		goto r
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ep {
		goto r
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eq
	if eq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
r:
	er = m.G1
	Fn11017(m, er+97188, 726, er+2551)
	a = m.M
	bP = b
	bQ = 0
j:
	m.G0 = bP + 112
	return bQ
s:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eu + 1
bw:
	ev = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ev {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ev + 1
bx:
	ew = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[230])))
	cX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[231])))
	ko = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cX, ko)
	a = m.M
	if bj == 0 {
		goto by
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ex {
		bW = bj
		goto t
	}
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ey
	aL = bj
	cY = ey
bz:
	if 1073741823 < cY {
		bW = aL
		goto t
	}
	eB = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eB
	if eB != 0 {
		bW = aL
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bW = aL
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kt = m.G5
	if E != kt {
		goto u
	}
	ku = m.G5
	if f != ku {
		goto u
	}
	kv = m.G5
	if bW == kv {
		goto u
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	eD = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[230])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[231])))
	kx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cZ, kx)
	a = m.M
	if bk == eC {
		goto bA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eE + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	af = bk
bC:
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nc = m.G21
	if nb == nc {
		goto bD
	}
	hn = b + 92
	bB = af
	aU = 0
	ho = -2147483648
bE:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	i = Fn11007(m, bB, hn, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if aU == hp {
		goto v
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hq {
		goto v
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hr
	if hr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto ap
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht
	if ht != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ap:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hu
	nd = m.G5
	ag = 735
	if i == hu {
		X = cn
		Y = nd
		Z = ag
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ne = m.G31
	if hv == ne {
		goto bF
	}
	nf = m.G32
	if hv != nf {
		goto bG
	}
	hw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hw != 2 {
		bC = hw
		goto aq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hy {
		hz = hx
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hy + 1
	ng = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hz = ng
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hA {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hA + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	dB = cp
	dC = co
ar:
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hG {
		goto as
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hH
	if hH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	au = dB
	av = dC
w:
	hT = b + 92
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	dF = nC
bJ:
	aw = *(*int32)(unsafe.Add(a, uint32(dF)))
	if aw == 0 {
		goto bK
	}
	nD = m.G5
	if aw != nD {
		goto bL
	}
bK:
	hU = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if hU != 0 {
		dF = hU
		goto bJ
	}
	dG = 0
	ax = dG
	L = dG
	T = dG
bM:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hX
	hY = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[230])))
	dI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[232])))
	nG = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nF, dI, nG)
	a = m.M
	if bH == hX {
		goto bN
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hZ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hZ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ah = bH
bP:
	nK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nL = m.G21
	if nK == nL {
		goto bQ
	}
	aW = 0
	bI = ah
	h5 = hT
	h6 = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = Fn11007(m, bI, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	if aW == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h9 {
		goto at
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ia
	if ia != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	if aX == 0 {
		goto bS
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ib
	if L == ib {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if ax == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if T == 0 {
		V = aX
		goto c
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ih {
		V = aX
		goto c
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ii
	if ii == 0 {
		iQ = aX
		goto au
	}
	V = aX
c:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iR
	iS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[230])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[233])))
	n6 = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, n5, dQ, n6)
	a = m.M
	if bK == iR {
		goto bT
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iT + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	aj = bK
bV:
	oc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	od = m.G21
	if oc == od {
		goto bW
	}
	aZ = 0
	bL = aj
	i0 = -2147483648
	i1 = hT
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	oe = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[234])))
	if aA == 0 {
		goto bY
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i2 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = i2 + 1
bZ:
	i3 = m.Env.PyObject_Vectorcall(m, bL, i1, i0, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i3
	if aZ == 0 {
		goto A
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i4 {
		goto A
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i5
	if i5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i6 {
		goto av
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	i8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i8 {
		goto aw
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i9
	if i9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aw:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ja
	if i3 != 0 {
		goto b0
	}
bY:
	of = m.G5
	jc = of
b1:
	jd = 0
	dS = jc
b2:
	W = 0
	aa = jd
	a2 = dS
	a3 = dS
	a4 = W
	a5 = W
	a6 = W
	a7 = 741
	a8 = W
	a9 = W
	ba = au
	ab = W
	bb = W
	bc = W
	bd = W
	be = V
	bf = av
g:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cC == 0 {
		goto B
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jk {
		goto B
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jl
	if jl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
B:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cD == 0 {
		goto C
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jm {
		goto C
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jn
	if jn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
C:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cE == 0 {
		goto D
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jo {
		goto D
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jp
	if jp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
D:
	if ab == 0 {
		goto E
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jq {
		goto E
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jr
	if jr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	js = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < js {
		goto F
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jt
	if jt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	ju = m.G1
	Fn11017(m, ju+97188, a7, ju+2551)
	a = m.M
	dU = a2
	dV = a3
	dW = a4
	dX = a5
	dY = a6
	dZ = 0
	d0 = a8
	d1 = a9
	bM = ba
	d2 = bb
	d3 = bc
	d4 = bd
	bN = be
	bO = bf
b3:
	if bO == 0 {
		goto G
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jv {
		goto G
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jw
	if jw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
G:
	if bM == 0 {
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	if bN == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	if dX == 0 {
		aB = dU
		bg = dV
		ac = b
		aC = dW
		aD = dY
		aE = dZ
		aF = d0
		aG = d1
		aH = d2
		aI = d3
		aJ = d4
		goto J
	}
	cF = dU
	cG = dV
	cH = dW
	cI = dX
	cJ = dY
	cK = dZ
	cL = d0
	cM = d1
	cN = d2
	cO = d3
	cP = d4
b4:
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		aB = cF
		bg = cG
		ac = b
		aC = cH
		aD = cJ
		aE = cK
		aF = cL
		aG = cM
		aH = cN
		aI = cO
		aJ = cP
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		aB = cF
		bg = cG
		ac = b
		aC = cH
		aD = cJ
		aE = cK
		aF = cL
		aG = cM
		aH = cN
		aI = cO
		aJ = cP
		goto J
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	aB = cF
	bg = cG
	ac = b
	aC = cH
	aD = cJ
	aE = cK
	aF = cL
	aG = cM
	aH = cN
	aI = cO
	aJ = cP
J:
	if aC == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jF {
		goto L
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jG
	if jG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aI == 0 {
		goto M
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto M
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	if aF == 0 {
		goto N
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jJ {
		goto N
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jK
	if jK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	if aG == 0 {
		goto O
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jL {
		goto O
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jM
	if jM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
O:
	if aH == 0 {
		goto P
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jN {
		goto P
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jO
	if jO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if aD == 0 {
		goto Q
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jP {
		goto Q
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jQ
	if jQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	if aB == 0 {
		goto R
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jR {
		goto R
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jS
	if jS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	jT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jT {
		goto ax
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jU
	if jU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ax:
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+80))
	if cQ == 0 {
		goto S
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jV {
		goto S
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jW
	if jW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if cR == 0 {
		bP = ac
		bQ = aE
		goto j
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jX {
		bP = ac
		bQ = aE
		goto j
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jY
	if jY != 0 {
		bP = ac
		bQ = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bP = ac
	bQ = aE
	goto j
k:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	f = bU
	E = es
	goto s
b5:
	if aK == 0 {
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < en {
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eo
	if eo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto f
am:
	switch l2 {
	case 0:
		goto b6
	case 1:
		cV = 0
		goto ay
	case 2:
		goto b7
	default:
		goto br
	}
an:
	j9 = m.G1
	ka = Fn11118(m, l3, l1+l2<<2, b+88, b+80, l2, cS, j9+97193)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ka < 0 {
		goto b5
	}
	if aK != 0 {
		bR = aK
		goto b8
	}
	kb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < ec {
		goto b9
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = ec + 1
b9:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ed
	bR = ed
b8:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ee != 0 {
		f = bR
		E = ee
		goto s
	}
	kd = m.G5
	ef = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < ef {
		bU = bR
		goto k
	}
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(ke))) = ef + 1
	bU = bR
	goto k
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	goto an
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ea {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ea + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	goto ao
az:
	kh = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ek {
		bU = cW
		goto k
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = ek + 1
	bU = cW
	goto k
b6:
	kf = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ei {
		goto cc
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = ei + 1
cc:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ej
	cW = ej
	goto az
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eh + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	if cV != 0 {
		f = bh
		E = cV
		goto s
	}
	cW = bh
	goto az
b7:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eg + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	cV = bS
	goto ay
bs:
	el = bi + 5883
	goto bt
bu:
	em = 0
	goto bv
aA:
	O = 0
	aa = jg
	a2 = dT
	a3 = dT
	a4 = O
	a5 = O
	a6 = jh
	a7 = ji
	a8 = O
	a9 = O
	ba = O
	ab = jj
	bb = O
	bc = O
	bd = O
	be = O
	bf = O
	goto g
b:
	jf = 0
	jg = X
	dT = Y
	jh = jf
	ji = Z
	jj = jf
	goto aA
a:
	dz = 0
	aa = k
	a2 = l
	a3 = n
	a4 = o
	a5 = p
	a6 = q
	a7 = r
	a8 = s
	a9 = t
	ba = dz
	ab = u
	bb = v
	bc = w
	bd = x
	be = dz
	bf = dz
	goto g
h:
	S = 0
	k = bz
	l = f
	n = E
	o = S
	p = S
	q = S
	r = bA
	s = S
	t = S
	u = S
	v = S
	w = S
	x = S
	goto a
by:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto aB
	}
	kp = m.G16
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, ez, kq)
	a = m.M
	if kr != 0 {
		goto cf
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eA
	bz = eA
	bA = 734
	goto h
aB:
	bV = Fn11023(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	if bV != 0 {
		goto cg
	}
	bz = 0
	bA = 734
	goto h
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cg:
	ks = *(*int32)(unsafe.Add(a, uint32(bV)))
	aL = bV
	cY = ks
	goto bz
u:
	eH = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[230])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[235])))
	kE = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kD, c1, kE)
	a = m.M
	if bl == 0 {
		goto ch
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eI {
		P = bl
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eI + 1
	P = bl
aC:
	kI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[236])))
	kJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eM == 0 {
		goto ci
	}
	kK = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, P, eL)
	a = m.M
	G = kK
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	eN = 744
	if G == 0 {
		bz = P
		bA = eN
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	kM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kN = m.G21
	if kM == kN {
		goto ck
	}
	aM = 0
	bm = G
	eU = b + 92
	eV = -2147483648
cl:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	e = Fn11007(m, bm, eU, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if aM == eW {
		goto T
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eZ {
		goto aE
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e0
	if e0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aE:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e == e1 {
		bz = c2
		bA = eN
		goto h
	}
	kO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kP = m.G28
	kQ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[237])))
	if kO != kP {
		goto cm
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c3&1 == 0 {
		goto cn
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bn = e
cp:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[238])))
	F = Fn11238(m, bn, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if F == 0 {
		goto aF
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aG:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	fc = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[230])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[239])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, k0, c5, k1)
	a = m.M
	if bo == fb {
		goto cq
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if fd < 1073741824 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k2 = m.G5
	if bo != k2 {
		goto U
	}
	c = F
l:
	fC = 0
	fD = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[230])))
	lv = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[239])))
	lw = m.Env.PyDict_SetItem(m, lu, lv, c)
	a = m.M
	if fC <= lw {
		goto cs
	}
	hf = fC
	hg = E
	hh = 750
ct:
	as = 0
	k = hf
	l = f
	n = hg
	o = c
	p = e
	q = as
	r = hh
	s = as
	t = as
	u = as
	v = as
	w = as
	x = as
	goto a
bA:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aH
	}
	ky = m.G16
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, eF, kz)
	a = m.M
	if kA != 0 {
		goto cu
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	kB = m.G5
	X = eG
	Y = kB
	Z = 735
	goto b
aH:
	c0 = Fn11023(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	kC = m.G5
	if c0 != 0 {
		af = c0
		goto bC
	}
	X = 0
	Y = kC
	Z = 735
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
aI:
	bz = 0
	bA = 744
	goto h
ch:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cv
	}
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eJ, kG)
	a = m.M
	if kH == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eK = Fn11023(m, c1)
	a = m.M
	if eK == 0 {
		goto aI
	}
	P = eK
	goto aC
ci:
	kL = m.Env.PyObject_GetAttr(m, P, eL)
	a = m.M
	G = kL
	goto cj
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eQ + 1
cw:
	eR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eR {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eR + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	aM = bX
	bm = bY
	eU = b + 88
	eV = 1
	goto cl
V:
	at = 0
	k = dx
	l = f
	n = E
	o = F
	p = e
	q = at
	r = dy
	s = at
	t = at
	u = at
	v = at
	w = at
	x = at
	goto a
W:
	dx = dw
	dy = 748
	goto V
aK:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hi
	dw = hi
	goto W
aL:
	dw = 0
	goto W
aM:
	dx = 0
	dy = 749
	goto V
U:
	fh = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[230])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[239])))
	la = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, k9, c7, la)
	a = m.M
	if bq == 0 {
		goto cy
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fi {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = bq
cA:
	fk = 0
	fl = Fn11133(m, F, br)
	a = m.M
	if fl < fk {
		dw = fk
		goto W
	}
	fm = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fm {
		goto aN
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fn
	if fn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if fl != 0 {
		goto cB
	}
	c = F
	goto l
aO:
	if 1073741823 < c6 {
		goto aP
	}
	fg = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fg
	if fg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k7 = m.G5
	if bp != k7 {
		goto U
	}
	c = F
	goto l
cq:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto cC
	}
	k3 = m.G16
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ff, k4)
	a = m.M
	if k5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	bZ = Fn11023(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	if bZ == 0 {
		goto aL
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	bp = bZ
	c6 = k6
	goto aO
cr:
	fe = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fe
	bp = bo
	c6 = fe
	goto aO
aF:
	ad = 0
	k = c2
	l = f
	n = E
	o = ad
	p = e
	q = ad
	r = 747
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if aN == 0 {
		goto aF
	}
	bn = aN
	goto cp
cD:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if e4 != 0 {
		goto cE
	}
	c4 = e6
cF:
	e7 = 100
	e8 = base.I32_div_s(c4, e7)
	kX = m.Env.PyLong_FromLong(m, e8-base.B2i32(c4 < e8*e7))
	a = m.M
	aN = kX
	goto m
cm:
	kW = m.Env.PyNumber_FloorDivide(m, e, e2)
	a = m.M
	aN = kW
	goto m
cn:
	e4 = c3 & 2
	e5 = int32(uint32(c3) >> 3)
	if e5 == 1 {
		goto cD
	}
	if e5 != 2 {
		goto cG
	}
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	oj = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	jZ = oi<<30 | oj
	if e4 != 0 {
		goto cH
	}
	d5 = jZ
cI:
	j0 = 100
	j1 = base.I64_div_s(d5, j0)
	kR = m.Env.PyLong_FromLongLong(m, j1-base.I64_extend_i32_u(base.B2i32(d5 < j1*j0)))
	a = m.M
	aN = kR
	goto m
cG:
	kS = m.G28
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+48))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+116))
	kV = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, e, e2)
	a = m.M
	aN = kV
	goto m
cH:
	d5 = 0 - jZ
	goto cI
cE:
	c4 = 0 - e6
	goto cF
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k8 = m.G5
	if bp != k8 {
		goto U
	}
	c = F
	goto l
cy:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cJ
	}
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fj, lc)
	a = m.M
	if ld == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	c8 = Fn11023(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	if c8 == 0 {
		goto aL
	}
	br = c8
	goto cA
cB:
	fo = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[230])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[239])))
	lf = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, le, c9, lf)
	a = m.M
	if bs == 0 {
		goto cK
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fp {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fp + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	B = bs
cM:
	fs = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lj = m.G28
	lk = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[240])))
	if fs != lj {
		goto cN
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if db&1 == 0 {
		goto cO
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ft {
		dc = aO
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft + 1
	dc = aO
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c = dc
	goto l
cK:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aT
	}
	lg = m.G16
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fq, lh)
	a = m.M
	if li != 0 {
		goto cP
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fr
	dx = fr
	dy = 749
	goto V
aT:
	da = Fn11023(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	if da == 0 {
		goto aM
	}
	B = da
	goto cM
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
i:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al == 0 {
		goto aM
	}
	dc = al
	goto aQ
cQ:
	fw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if fu != 0 {
		goto cR
	}
	fx = fw
cS:
	lt = m.Env.PyLong_FromLong(m, fx+1)
	a = m.M
	al = lt
	goto i
cN:
	lq = m.G29
	if fs != lq {
		goto cT
	}
	os = *(*float64)(unsafe.Add(a, uint32(B)+8))
	lr = m.Env.PyFloat_FromDouble(m, base.F64_add(os, float64(1)))
	a = m.M
	al = lr
	goto i
cO:
	fu = db & 2
	fv = int32(uint32(db) >> 3)
	if fv == 1 {
		goto cQ
	}
	if fv != 2 {
		goto cU
	}
	ok = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	ol = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	j2 = ok<<30 | ol
	if fu != 0 {
		goto cV
	}
	j3 = j2
cW:
	ll = m.Env.PyLong_FromLongLong(m, j3+1)
	a = m.M
	al = ll
	goto i
cU:
	lm = m.G28
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+48))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, B, aO)
	a = m.M
	al = lp
	goto i
cV:
	j3 = 0 - j2
	goto cW
cT:
	ls = m.Env.PyNumber_Add(m, B, aO)
	a = m.M
	al = ls
	goto i
cR:
	fx = 0 - fw
	goto cS
cs:
	fE = 0
	lx = m.G5
	if E != lx {
		d = E
		y = fE
		goto aU
	}
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[241])))
	lA = m.G5
	dd = 0
	H = Fn11003(m, lz, dd, dd)
	a = m.M
	if H != 0 {
		goto cX
	}
	hf = dd
	hg = lA
	hh = 752
	goto ct
aU:
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[242])))
	g = Fn11204(m, c, lI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		goto cY
	}
	aP = 0
	k = aP
	l = f
	n = d
	o = c
	p = e
	q = aP
	r = 754
	s = aP
	t = aP
	u = fE
	v = aP
	w = aP
	x = y
	goto a
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	fF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fF + 1
cZ:
	fG = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	fH = 0
	de = m.Env.PyObject_VectorcallMethod(m, lC, b+88, int32(-2147483646), fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	fI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fI {
		goto aV
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fJ
	if fJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	lD = m.G5
	if de == 0 {
		Q = 0
		aa = fH
		a2 = f
		a3 = lD
		a4 = c
		a5 = e
		a6 = Q
		a7 = 753
		a8 = Q
		a9 = Q
		ba = Q
		ab = Q
		bb = Q
		bc = Q
		bd = H
		be = Q
		bf = Q
		goto g
	}
	lE = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fK {
		goto aW
	}
	lF = m.G5
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = fL
	if fL != 0 {
		goto aW
	}
	lG = m.G5
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = de
	y = H
	goto aU
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = m.G28
	lL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[245])))
	if lJ != lK {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b0&1 == 0 {
		goto c0
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	am = c
	df = b0
c2:
	if df&1 == 0 {
		goto c3
	}
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if fS <= 1073741823 {
		goto c4
	}
	h = am
Y:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l6 = m.G28
	l7 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[246])))
	if l5 != l6 {
		goto Z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4&1 == 0 {
		goto c5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f0 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	an = c
	dg = b4
c7:
	if dg&1 == 0 {
		goto c8
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if f5 <= 1073741823 {
		goto c9
	}
	j = an
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	mn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mo = m.G28
	if mn != mo {
		goto da
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dh&1 == 0 {
		goto db
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
dc:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[247])))
	bu = dh
	b9 = mq
	ao = d
dd:
	if bu&1 == 0 {
		goto de
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	dl = bu
	ap = d
	ca = ao
dg:
	if dl&1 == 0 {
		goto dh
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		z = ap
		A = ca
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = ap
	cd = mJ
	ce = ca
di:
	gn = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gn {
		z = cc
		A = ce
		goto ab
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gp
	if gp != 0 {
		z = cc
		A = ce
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	z = cc
	A = ce
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	mO = m.G5
	if f != mO {
		R = f
		goto aX
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[230])))
	dn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[248])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mP, dn, mQ)
	a = m.M
	if bv == gq {
		goto dj
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gs {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gs + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	ae = bv
dl:
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G21
	if mW == mX {
		goto dm
	}
	aR = 0
	gB = b + 92
	bw = ae
	gC = -2147483648
dn:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	dp = Fn11007(m, bw, gB, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	if aR == gD {
		goto ac
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gE {
		goto ac
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gF
	if gF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		goto aY
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mY = m.G5
	if dp != 0 {
		goto do
	}
	ch = 0
	aa = gG
	a2 = mY
	a3 = d
	a4 = c
	a5 = e
	a6 = z
	a7 = 760
	a8 = h
	a9 = j
	ba = ch
	ab = ch
	bb = A
	bc = g
	bd = y
	be = ch
	bf = ch
	goto g
aZ:
	aT = 0
	k = aT
	l = f
	n = d
	o = c
	p = e
	q = aT
	r = 755
	s = aT
	t = aT
	u = aT
	v = aT
	w = g
	x = y
	goto a
a0:
	fW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fW {
		h = b3
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fX
	if fX != 0 {
		h = b3
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	h = b3
	goto Y
c4:
	*(*int32)(unsafe.Add(a, uint32(am))) = fS + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = l4
	b3 = am
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	if b1 == 0 {
		goto aZ
	}
	b2 = fV
	b3 = b1
	goto a0
dp:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[249])))
	lZ = m.Env.PyNumber_And(m, I, lY)
	a = m.M
	fV = I
	b1 = lZ
	goto a1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	if I == 0 {
		goto aZ
	}
	lT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lU = m.G28
	if lT != lU {
		goto dp
	}
	lV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	am = I
	df = lV
	goto c2
dq:
	lS = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	I = lS
	goto n
dr:
	lO = m.G28
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+48))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+48))
	lR = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	I = lR
	goto n
X:
	lN = m.Env.PyNumber_Rshift(m, c, fM)
	a = m.M
	I = lN
	goto n
c0:
	fO = b0 & 2
	fP = int32(uint32(b0) >> 3)
	if fP == 1 {
		goto ds
	}
	if fP != 2 {
		goto dr
	}
	om = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	on = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	j4 = om<<30 | on
	if fO != 0 {
		goto dt
	}
	d6 = j4
du:
	if d6 < 0 {
		goto X
	}
	lM = m.Env.PyLong_FromLongLong(m, int64(uint64(d6)>>32))
	a = m.M
	I = lM
	goto n
ds:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fO != 0 {
		goto dv
	}
	fR = fQ
dw:
	if 0 <= fR {
		goto dq
	}
	goto X
dt:
	d6 = 0 - j4
	goto du
dv:
	fR = 0 - fQ
	goto dw
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if df&2 == 0 {
		fU = fT
		goto dx
	}
	fU = 1073741824 - fT
dx:
	lW = m.Env.PyLong_FromLong(m, fU&65535)
	a = m.M
	fV = am
	b1 = lW
	goto a1
a2:
	by = 0
	k = by
	l = f
	n = d
	o = c
	p = e
	q = by
	r = 756
	s = h
	t = by
	u = by
	v = by
	w = g
	x = y
	goto a
a3:
	f9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < f9 {
		j = b7
		goto aa
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ga
	if ga != 0 {
		j = b7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	j = b7
	goto aa
c9:
	*(*int32)(unsafe.Add(a, uint32(an))) = f5 + 1
	mm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = mm
	b7 = an
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	if b5 == 0 {
		goto a2
	}
	b6 = f8
	b7 = b5
	goto a3
dy:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[250])))
	ml = m.Env.PyNumber_And(m, J, mk)
	a = m.M
	f8 = J
	b5 = ml
	goto a4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if J == 0 {
		goto a2
	}
	mf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mg = m.G28
	if mf != mg {
		goto dy
	}
	mh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = J
	dg = mh
	goto c7
dz:
	me = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	J = me
	goto o
dA:
	ma = m.G28
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+48))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+48))
	md = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, c, fZ)
	a = m.M
	J = md
	goto o
Z:
	l9 = m.Env.PyNumber_Rshift(m, c, fZ)
	a = m.M
	J = l9
	goto o
c5:
	f1 = b4 & 2
	f2 = int32(uint32(b4) >> 3)
	if f2 == 1 {
		goto dB
	}
	if f2 != 2 {
		goto dA
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	j5 = oo<<30 | op
	if f1 != 0 {
		goto dC
	}
	d7 = j5
dD:
	if d7 < 0 {
		goto Z
	}
	l8 = m.Env.PyLong_FromLongLong(m, int64(uint64(d7)>>48))
	a = m.M
	J = l8
	goto o
dB:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f1 != 0 {
		goto dE
	}
	f4 = f3
dF:
	if 0 <= f4 {
		goto dz
	}
	goto Z
dC:
	d7 = 0 - j5
	goto dD
dE:
	f4 = 0 - f3
	goto dF
c8:
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if dg&2 == 0 {
		f7 = f6
		goto dG
	}
	f7 = 1073741824 - f6
dG:
	mi = m.Env.PyLong_FromLong(m, f7&4095)
	a = m.M
	f8 = an
	b5 = mi
	goto a4
a5:
	dv = 0
	k = dv
	l = f
	n = d
	o = c
	p = e
	q = dv
	r = 758
	s = h
	t = j
	u = dv
	v = he
	w = g
	x = y
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	if cb == 0 {
		he = dm
		goto a5
	}
	cc = cb
	cd = gm
	ce = dm
	goto di
dH:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[251])))
	mN = m.Env.PyNumber_And(m, K, mM)
	a = m.M
	cb = mN
	gm = K
	dm = aQ
	goto a6
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		he = aQ
		goto a5
	}
	mG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mH = m.G28
	if mG != mH {
		goto dH
	}
	mI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dl = mI
	ap = K
	ca = aQ
	goto dg
dI:
	mF = m.Env.PyLong_FromLong(m, int32(uint32(di)>>8))
	a = m.M
	K = mF
	aQ = ao
	goto p
dJ:
	mB = m.G28
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+48))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+48))
	mE = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	K = mE
	aQ = ao
	goto p
ad:
	mA = m.Env.PyNumber_Rshift(m, d, dj)
	a = m.M
	K = mA
	aQ = dk
	goto p
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt != 0 {
		goto dK
	}
	b8 = 0
	k = b8
	l = f
	n = d
	o = c
	p = e
	q = b8
	r = 757
	s = h
	t = j
	u = b8
	v = b8
	w = g
	x = y
	goto a
da:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[252])))
	mu = m.Env.PyNumber_And(m, d, mt)
	a = m.M
	bt = mu
	goto a7
db:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh&2 == 0 {
		gd = gc
		goto dL
	}
	gd = 1073741824 - gc
dL:
	mr = m.Env.PyLong_FromLong(m, gd&255)
	a = m.M
	bt = mr
	goto a7
dK:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G28
	mx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[247])))
	if mv != mw {
		dj = ge
		dk = bt
		goto ad
	}
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = my
	b9 = ge
	ao = bt
	goto dd
de:
	gg = bu & 2
	gh = int32(uint32(bu) >> 3)
	if gh == 1 {
		goto dM
	}
	if gh != 2 {
		goto dJ
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	j6 = oq<<30 | or
	if gg != 0 {
		goto dN
	}
	d8 = j6
dO:
	if d8 < 0 {
		dj = b9
		dk = ao
		goto ad
	}
	mz = m.Env.PyLong_FromLongLong(m, int64(uint64(d8)>>8))
	a = m.M
	K = mz
	aQ = ao
	goto p
dM:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gg != 0 {
		goto dP
	}
	di = gi
dQ:
	if 0 <= di {
		goto dI
	}
	dj = b9
	dk = ao
	goto ad
dN:
	d8 = 0 - j6
	goto dO
dP:
	di = 0 - gi
	goto dQ
dh:
	gk = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if dl&2 == 0 {
		gl = gk
		goto dR
	}
	gl = 1073741824 - gk
dR:
	mK = m.Env.PyLong_FromLong(m, gl&63)
	a = m.M
	cb = mK
	gm = ap
	dm = ca
	goto a6
aX:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gL
	gM = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[230])))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[233])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dq, m3)
	a = m.M
	if ci == gL {
		goto dS
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gN {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gN + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
dU:
	dr = 0
	ds = 761
	C = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if C != 0 {
		goto dV
	}
	k = 0
	l = R
	n = d
	o = c
	p = e
	q = z
	r = ds
	s = h
	t = j
	u = dr
	v = A
	w = g
	x = y
	goto a
dj:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto a8
	}
	mR = m.G16
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, gt, mS)
	a = m.M
	if mT != 0 {
		goto dW
	}
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu
	mU = m.G5
	gv = gu
	gw = mU
dX:
	k = gv
	l = gw
	n = d
	o = c
	p = e
	q = z
	r = 760
	s = h
	t = j
	u = 0
	v = A
	w = g
	x = y
	goto a
a8:
	do = Fn11023(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = do
	mV = m.G5
	if do != 0 {
		ae = do
		goto dl
	}
	gv = 0
	gw = mV
	goto dX
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dm:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gx {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gx + 1
dY:
	gy = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gy {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gy + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto a9
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	aR = cf
	gB = b + 88
	bw = cg
	gC = 1
	goto dn
do:
	mZ = m.G5
	gJ = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < gJ {
		goto ba
	}
	m0 = m.G5
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = gK
	if gK != 0 {
		goto ba
	}
	m1 = m.G5
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	R = dp
	goto aX
dS:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto bb
	}
	m4 = m.G16
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, gO, m5)
	a = m.M
	if m6 != 0 {
		goto d0
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gP
	gR = gP
d1:
	k = gR
	l = R
	n = d
	o = c
	p = e
	q = z
	r = 761
	s = h
	t = j
	u = 0
	v = A
	w = g
	x = y
	goto a
bb:
	gQ = Fn11023(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gQ
	if gQ != 0 {
		goto dU
	}
	gR = 0
	goto d1
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dV:
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gS + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	gT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gT {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gT + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = h
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = j
	gV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gV {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gV + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = z
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gW + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = A
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gX + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = R
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m8 = m.G21
	if m7 == m8 {
		goto d8
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g2 = b + 92
	aS = m9
	bx = aq
	g3 = -2147483648
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	g4 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = na
	ar = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[253])))
	if ar == 0 {
		k = C
		l = R
		n = d
		o = c
		p = e
		q = z
		r = ds
		s = h
		t = j
		u = dr
		v = A
		w = g
		x = y
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5 + 1
ea:
	dt = m.Env.PyObject_Vectorcall(m, bx, g2, g3, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	if aS == 0 {
		goto ae
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto ae
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g8 {
		goto bc
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g9
	if g9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ha {
		goto bd
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hb
	if hb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	hc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hc {
		goto be
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd
	if hd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = du
	if dt == du {
		k = du
		l = R
		n = d
		o = c
		p = e
		q = z
		r = ds
		s = h
		t = j
		u = dr
		v = A
		w = g
		x = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cF = R
	cG = d
	cH = c
	cI = e
	cJ = z
	cK = dt
	cL = h
	cM = j
	cN = A
	cO = g
	cP = y
	goto b4
d8:
	cj = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gY + 1
eb:
	gZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gZ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gZ + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g0 {
		goto bf
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g1
	if g1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	g2 = b + 88
	aS = cj
	bx = ck
	g3 = 1
	goto d9
bD:
	cl = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
ed:
	hk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hk {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hk + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	hl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hl {
		goto bg
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hm
	if hm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	hn = b + 88
	bB = cm
	aU = cl
	ho = 1
	goto bE
bG:
	nr = m.G5
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D == 0 {
		X = cn
		Y = nr
		Z = ag
		goto b
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hI {
		goto bh
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hJ
	if hJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bh:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	ns = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ns)+112))
	aV = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if aV == dD {
		hK = dD
		goto ef
	}
	bF = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bF != 0 {
		goto eg
	}
	hK = 1
ef:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hL {
		goto bi
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hM
	if hM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	nt = m.G5
	hN = 0
	nu = Fn11127(m)
	a = m.M
	if nu != 0 {
		X = hN
		Y = nt
		Z = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	hO = m.G1
	if aV != 0 {
		goto eh
	}
	hP = 21920
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO + hP
	nv = m.G22
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, hO+45284, b+64)
	a = m.M
	ny = m.G5
	X = hN
	Y = ny
	Z = ag
	goto b
ej:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	hE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hE {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hE + 1
ek:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	hF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hF {
		dB = bE
		dC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF + 1
	dB = bE
	dC = bD
	goto ar
aq:
	if bC < 3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	nh = m.G1
	ni = m.G22
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+104371, b+32)
	a = m.M
	nl = m.G5
	X = cn
	Y = nl
	Z = ag
	goto b
bF:
	hB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hB == 2 {
		goto ej
	}
	bC = hB
	goto aq
el:
	dA = 0
	nm = m.G5
	if bC < dA {
		X = dA
		Y = nm
		Z = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hC = m.G1
	if bC == 1 {
		goto em
	}
	hD = 21920
en:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC + hD
	nn = m.G22
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, hC+45284, b+48)
	a = m.M
	nq = m.G5
	X = dA
	Y = nq
	Z = ag
	goto b
em:
	hD = 104833
	goto en
eg:
	hQ = 0
	nz = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	nA = Fn11126(m, nz, 2)
	a = m.M
	nB = m.G5
	if hQ <= nA {
		goto eo
	}
	jg = 0
	dT = nB
	jh = hQ
	ji = ag
	jj = D
	goto aA
eh:
	hP = 104833
	goto ei
eo:
	hR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hR {
		au = bF
		av = aV
		goto w
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hS
	if hS != 0 {
		au = bF
		av = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	au = bF
	av = aV
	goto w
bL:
	hV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hV {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hV + 1
ep:
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hW {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hW + 1
eq:
	nE = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = aw
	L = dH
	T = nE
	goto bM
d:
	Fn11019(m, bG, L, ax, T)
	a = m.M
	N = 0
	je = m.G5
	aa = N
	a2 = je
	a3 = je
	a4 = N
	a5 = N
	a6 = N
	a7 = a0
	a8 = N
	a9 = N
	ba = au
	ab = a1
	bb = N
	bc = N
	bd = N
	be = N
	bf = av
	goto g
bj:
	a0 = 739
	a1 = ay
	goto d
au:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	V = iQ
	goto c
e:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	ct = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ct == ay {
		goto af
	}
	il = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < il {
		goto af
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = im
	if im != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
af:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	in = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	nM = m.G22
	cu = 737
	if in == dK {
		a0 = cu
		a1 = ay
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(in)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nM)))
	if az == ai {
		goto ag
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nN)+84))
	if io&67108864 == 0 {
		goto er
	}
	nO = Fn11028(m, az, ai)
	a = m.M
	dO = nO
bk:
	if dO == 0 {
		a0 = cu
		a1 = ay
		goto d
	}
ag:
	cv = m.G1
	Fn11017(m, cv+97188, 737, cv+2551)
	a = m.M
	Fn11018(m, bG, b+108, b+100, b+104)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[230])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[232])))
	nX = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dP, nX)
	a = m.M
	if bJ == 0 {
		goto es
	}
	it = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < it {
		U = bJ
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = it + 1
	U = bJ
bl:
	n1 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[254])))
	n2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if ix == 0 {
		goto et
	}
	n3 = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, U, iw)
	a = m.M
	aY = n3
eu:
	if aY != 0 {
		goto ev
	}
	a0 = 739
	a1 = U
	goto d
bN:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto ew
	}
	nH = m.G16
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_GivenExceptionMatches(m, h0, nI)
	a = m.M
	if nJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	dJ = Fn11023(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	if dJ == 0 {
		goto e
	}
	ah = dJ
	goto bP
bQ:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < h1 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = h1 + 1
ex:
	h2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < h2 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = h2 + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cr
	h3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h3 {
		goto bm
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h4
	if h4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	aW = cq
	bI = cr
	h5 = b + 88
	h6 = 2
	goto bR
bS:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ij {
		goto e
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ik
	if ik != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto e
er:
	nP = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+84))
	if -1 < nQ {
		goto q
	}
	if -1 < io {
		goto q
	}
	nR = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if nR&1073741824 == 0 {
		goto q
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if nS&64 == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if dL == 0 {
		goto ez
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if ip < 1 {
		a0 = cu
		a1 = ay
		goto d
	}
	iq = ip
	dM = dL + 16
eA:
	nT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if nT == ai {
		goto ag
	}
	ir = iq + -1
	if ir == 0 {
		a0 = cu
		a1 = ay
		goto d
	}
	iq = ir
	dM = dM + 4
	goto eA
q:
	nV = m.Env.PyErr_GivenExceptionMatches(m, az, ai)
	a = m.M
	dO = nV
	goto bk
ez:
	dN = az
eB:
	if dN == 0 {
		goto eC
	}
	is = *(*int32)(unsafe.Add(a, uint32(dN)+128))
	if is != ai {
		dN = is
		goto eB
	}
	goto ag
eC:
	nU = m.G18
	dO = base.B2i32(ai == nU)
	goto bk
es:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto eD
	}
	nY = m.G16
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, iu, nZ)
	a = m.M
	if n0 == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	iv = Fn11023(m, dP)
	a = m.M
	if iv == 0 {
		goto bj
	}
	U = iv
	goto bl
et:
	n4 = m.Env.PyObject_GetAttr(m, U, iw)
	a = m.M
	aY = n4
	goto eu
ev:
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iy {
		goto bn
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iz
	if iz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cw == 0 {
		goto ah
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iA {
		goto ah
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iB
	if iB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ah:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iC
	cx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cx == iC {
		goto ai
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iD {
		goto ai
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iE
	if iE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iF
	cy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cy == iF {
		goto aj
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iG {
		goto aj
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iH
	if iH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aj:
	iI = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = ax
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iJ
	if cz == iJ {
		goto ak
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iK {
		goto ak
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iL
	if iL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iM {
		goto al
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iN
	if iN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if T == 0 {
		V = aY
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iO {
		V = aY
		goto c
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iP
	if iP != 0 {
		V = aY
		goto c
	}
	iQ = aY
	goto au
bT:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto bo
	}
	n7 = m.G16
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, iU, n8)
	a = m.M
	if n9 != 0 {
		goto eE
	}
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	oa = m.G5
	jd = iV
	dS = oa
	goto b2
bo:
	dR = Fn11023(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	ob = m.G5
	if dR == 0 {
		jc = ob
		goto b1
	}
	aj = dR
	goto bV
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
bW:
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iW {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = iW + 1
eF:
	iX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iX {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iX + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	iY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iY {
		goto bp
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iZ
	if iZ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	aZ = cA
	bL = cB
	i0 = 1
	i1 = b + 88
	goto bX
b0:
	og = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	jb = m.G5
	dU = jb
	dV = jb
	dW = ak
	dX = ak
	dY = ja
	dZ = og
	d0 = ak
	d1 = ak
	bM = au
	d2 = ak
	d3 = ak
	d4 = ak
	bN = V
	bO = av
	goto b3
}
