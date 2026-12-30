//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p36"
	"unsafe"
)

func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt + 9822
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt + 18628
	jw = m.G13
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_Format(m, jx, bt+88888, b+16)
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
	Fn3477(m, jm+9815, 409, jm+1979)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4 + 9822
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4 + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4 + 18628
	mX = m.G13
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, b4+88888, b+48)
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
	aW = *(*int32)(unsafe.Add(a, uint32(di+784916+dj<<2)+3036))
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
	jM = m.G28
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
	jP = Fn3502(m, aY, dD, dE, dF)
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
	ck = Fn3489(m, aZ+648216, jY, cj, jZ, j0, j1)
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
	j2 = m.G11
	if n == j2 {
		goto ae
	}
	j3 = m.G12
	if n == j3 {
		goto ae
	}
	j4 = m.G5
	if n != j4 {
		goto bw
	}
ae:
	j5 = m.G11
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
	kz = m.G11
	if d == kz {
		goto ag
	}
	kA = m.G12
	if d == kA {
		goto ag
	}
	kB = m.G5
	if d != kB {
		goto bz
	}
ag:
	kC = m.G11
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
	eF = Fn3489(m, eE+648232, eD, c, eC, eB, kD)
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
	Fn3477(m, iW+9815, K, iW+1979)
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
	ju = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < de {
		goto bF
	}
	jv = m.G11
	*(*int32)(unsafe.Add(a, uint32(jv))) = de + 1
bF:
	df = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	n = df
	goto j
X:
	jo = m.G1
	c8 = 0
	jp = Fn3620(m, l3, l1+l2<<2, b+96, b+80, l2, b8, jo+9822, c8)
	a = m.M
	if jp < c8 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c9 != 0 {
		bs = c9
		goto bG
	}
	jq = m.G11
	da = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < da {
		goto bH
	}
	jr = m.G11
	*(*int32)(unsafe.Add(a, uint32(jr))) = da + 1
bH:
	db = m.G11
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
	jE = m.G15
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
	cf = Fn3501(m, ce)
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
	kc = m.G28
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
	t = Fn3502(m, a2, d0, d1, d2)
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
	kd = m.G11
	if t == kd {
		goto ao
	}
	ke = m.G12
	if t == ke {
		goto ao
	}
	kf = m.G5
	if t != kf {
		goto bS
	}
ao:
	kg = m.G11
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
	kh = m.G11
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
	j8 = m.G15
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
	cm = Fn3501(m, cl)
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
	kk = m.G15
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
	eg = Fn3501(m, cp)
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
	kt = m.G11
	if u == kt {
		goto av
	}
	ku = m.G12
	if u == ku {
		goto av
	}
	kv = m.G5
	if u != kv {
		goto b5
	}
av:
	kw = m.G11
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
	kx = m.G11
	ky = m.G12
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
	eH = Fn3489(m, eG+648248, eD, c, eC, eB, kE)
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
	kH = m.G15
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, eK, kI)
	a = m.M
	if kJ == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eL = Fn3501(m, ct)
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
	lh = m.G28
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
	H = Fn3502(m, a7, fE, fF, fG)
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
	ll = m.Env.Py_EnterRecursiveCall(m, lk+9520)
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
	kU = m.Env.Py_EnterRecursiveCall(m, kT+9520)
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
	k0 = m.G28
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
	kX = m.G16
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+36487)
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
	k5 = m.G15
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
	cA = Fn3501(m, cz)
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
	lo = m.G16
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	m.Env.PyErr_SetString(m, lp, ln+36487)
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
	lz = m.G28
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
	lH = m.G28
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
	lD = m.G15
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_GivenExceptionMatches(m, gh, lE)
	a = m.M
	if lF == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gi = Fn3501(m, cL)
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
	lP = m.Env.Py_EnterRecursiveCall(m, lO+9520)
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
	Fn3459(m, be)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3459(m, lX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	lY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, lY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	Fn3459(m, bf)
	a = m.M
	lZ = m.G59
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = Fn3476(m, aK, l4)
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
	Fn3479(m, aK, ah, ag, ai)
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
	mf = m.Env.Py_EnterRecursiveCall(m, me+9520)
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
	Fn3459(m, mr)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bN
	Fn3459(m, bL)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3459(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	mt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3459(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bN
	Fn3459(m, bM)
	a = m.M
	mu = m.G54
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = Fn3476(m, bi, mv)
	a = m.M
	if mw != 0 {
		goto dk
	}
	iq = 0
	ir = 467
dl:
	Fn3479(m, bi, am, al, an)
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
	Fn3459(m, aw)
	a = m.M
	Fn3459(m, av)
	a = m.M
	Fn3459(m, as)
	a = m.M
	Fn3459(m, au)
	a = m.M
	Fn3626(m, bO, b+132, b+128, b+124)
	a = m.M
	Fn3478(m, bO, b+144, b+140, b+136)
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
	Fn3479(m, bO, mR, mS, mT)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3522(m, bO, mU, mV, mW)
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
	Fn3479(m, aK, ah, ag, ai)
	a = m.M
	aS = bg
	aT = 452
	goto e
a3:
	lU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lV = m.G28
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
	lS = m.G16
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetString(m, lT, lR+36487)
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
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	m.Env.PyErr_SetString(m, mj, mh+36487)
	a = m.M
	goto N
dg:
	mn = m.Env.PyObject_GetAttr(m, f, hj)
	a = m.M
	ao = mn
	goto dh
di:
	mo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mp = m.G28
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
	Fn3477(m, hL+9815, 467, hL+1979)
	a = m.M
	Fn3478(m, bi, b+156, b+152, b+148)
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
	my = m.G10
	if hS == my {
		goto bd
	}
	mz = m.G5
	if l == mz {
		goto bd
	}
	hT = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mA
	mB = m.G13
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, hT+18399, b)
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
	Fn3459(m, mP)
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
	Fn3459(m, mQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ii
	Fn3479(m, bi, am, al, an)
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
	Fn3522(m, mM, mN, j, mO)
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
	Fn3459(m, cZ)
	a = m.M
	bm = 0
	bn = 470
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[35])))
	aM = Fn3481(m, mF)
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
	aN = Fn3481(m, mL)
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
	aO = Fn3668(m, aN, l)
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
	h3 = Fn3621(m, J, aO)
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
func Fn4284(m *base.Module, l0 int32) int32 {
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
	cz = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[36]))) = l0
	bx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[37]))) = bx
	bN = 0
	if bx != 0 {
		goto aJ
	}
	d = bN
	e = 1
a:
	pk = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[36])))
	if ix == 0 {
		goto aK
	}
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[37])))
	if d^1|base.B2i32(pm == 0) != 0 {
		bM = ix
		goto aL
	}
	cx = m.G1
	Fn4298(m, cx+13332, e, cx+1355)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[36])))
	if iy == 0 {
		goto j
	}
	bM = iy
aL:
	pn = m.G1
	*(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[36]))) = 0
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
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[36])))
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
	m.Env.PyErr_SetString(m, iG, iE+85410)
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
	cE = m.Env.PyImport_AddModuleRef(m, cD+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[38]))) = cE
	if cE == 0 {
		d = bN
		e = 1
		goto a
	}
	cF = m.G1
	cG = m.Env.PyImport_AddModuleRef(m, cF+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39]))) = cG
	if cG == 0 {
		d = bN
		e = 1
		goto a
	}
	cH = 0
	bO = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[36])))
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[38])))
	iJ = m.Env.PyObject_SetAttrString(m, iH, bO+71284, iI)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ + 13337
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ + 38923
	cJ = c + 48
	iL = m.Env.PyOS_snprintf(m, cJ, int32(200), bQ+58098, c+cI)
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
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[40]))) = cM
	if cM == 0 {
		d = cL
		e = 1
		goto a
	}
	cN = 0
	cO = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, cO+89434, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[41]))) = cP
	if cP == 0 {
		d = cN
		e = 1
		goto a
	}
	cQ = 0
	cR = m.G1
	cS = m.Env.PyUnicode_FromStringAndSize(m, cR+89434, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[42]))) = cS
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
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+359328+bT))))
	aB = cU
	by = iP | 65280
	an = bT + 1
aR:
	if by&1 == 0 {
		goto aS
	}
	iQ = m.G1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+359328+an))))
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
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+358752+bC))))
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
	cX = iS + 359328 + an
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
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+359328+an+2))))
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
	m.Env.PyErr_SetString(m, pj, ph+57320)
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
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[43]))) = c5
	if c5 == 0 {
		goto i
	}
	i0 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, S+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[44]))) = c6
	if c6 == 0 {
		goto i
	}
	i1 = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, S+142, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[45]))) = c7
	if c7 == 0 {
		goto i
	}
	i2 = m.G1
	c8 = m.Env.PyBytes_FromStringAndSize(m, S+195, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[46]))) = c8
	if c8 == 0 {
		goto i
	}
	i3 = m.G1
	c9 = m.Env.PyBytes_FromStringAndSize(m, S+219, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[47]))) = c9
	if c9 == 0 {
		goto i
	}
	i4 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, S+252, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[48]))) = da
	if da == 0 {
		goto i
	}
	i5 = m.G1
	db = m.Env.PyBytes_FromStringAndSize(m, S+285, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[49]))) = db
	if db == 0 {
		goto i
	}
	i6 = m.G1
	dc = m.Env.PyBytes_FromStringAndSize(m, S+308, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[50]))) = dc
	if dc == 0 {
		goto i
	}
	i7 = m.G1
	dd = m.Env.PyBytes_FromStringAndSize(m, S+497, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[51]))) = dd
	if dd == 0 {
		goto i
	}
	i8 = m.G1
	de = m.Env.PyBytes_FromStringAndSize(m, S+550, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[52]))) = de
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9+792868+b1)))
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
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[53]))) = di
	if di == bF {
		d = bF
		e = b2
		goto a
	}
	jd = m.G1
	dj = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[54]))) = dj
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
	dm = Fn4285(m, 0, dl+656864, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[55]))) = dm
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
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(iY+792868+bC+172))) = bE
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
	ds = Fn4285(m, dp, dq+656952, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[56]))) = ds
	if ds == dr {
		goto a7
	}
	dt = m.G1
	du = 0
	dv = Fn4285(m, du, dt+656972, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[57]))) = dv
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[58])))
	if jp == 0 {
		goto a9
	}
	b4 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[36])))
	jr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[59])))
	js = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[60])))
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
	jv = m.Env.PyDict_GetItemString(m, b5, ju+13337)
	a = m.M
	if jv != 0 {
		goto ba
	}
	dw = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[36])))
	jx = m.Env.PyDict_SetItemString(m, b5, dw+13337, jw)
	a = m.M
	if jx < 0 {
		goto e
	}
ba:
	jy = Fn4286(m)
	a = m.M
	if jy < 0 {
		goto e
	}
	jz = Fn4287(m)
	a = m.M
	if jz < 0 {
		goto e
	}
	jA = Fn4288(m)
	a = m.M
	if jA < 0 {
		goto e
	}
	jB = Fn4289(m)
	a = m.M
	if jB < 0 {
		goto e
	}
	jC = Fn4290(m)
	a = m.M
	if jC < 0 {
		goto e
	}
	ba = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jG
	ah = 1
	jH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	s = Fn4291(m, jH, c+48, 4)
	a = m.M
	if s != 0 {
		goto bb
	}
	d = ah
	e = 3
	goto a
a6:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[55])))
	dp = jk
	goto D
bb:
	bG = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[64])))
	dy = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[63])))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[62])))
	ai = 3
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[61])))
	aC = Fn4292(m, s, dA)
	a = m.M
	if aC == 0 {
		f = ai
		g = s
		goto b
	}
	dB = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[37])))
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
	aD = Fn4292(m, s, dz)
	a = m.M
	if aD == 0 {
		f = ai
		g = s
		goto b
	}
	dE = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[37])))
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
	aE = Fn4292(m, s, dy)
	a = m.M
	if aE == 0 {
		f = ai
		g = s
		goto b
	}
	dH = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[37])))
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
	aF = Fn4292(m, s, dx)
	a = m.M
	if aF == 0 {
		f = ai
		g = s
		goto b
	}
	dK = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[37])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[69])))
	E = Fn4291(m, jX, c+48, 3)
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
	dP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[68])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[67])))
	aG = 4
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[66])))
	aH = Fn4292(m, E, dR)
	a = m.M
	if aH == 0 {
		f = aG
		g = E
		goto b
	}
	dS = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[37])))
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
	aI = Fn4292(m, E, dQ)
	a = m.M
	if aI == 0 {
		f = aG
		g = E
		goto b
	}
	dV = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[37])))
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
	aJ = Fn4292(m, E, dP)
	a = m.M
	if aJ == 0 {
		f = aG
		g = E
		goto b
	}
	dY = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[37])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[72])))
	T = Fn4291(m, j9, c+48, 2)
	a = m.M
	if T == 0 {
		d = ah
		e = 6
		goto a
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[71])))
	bI = 6
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[70])))
	aK = Fn4292(m, T, d5)
	a = m.M
	if aK == 0 {
		f = bI
		g = T
		goto b
	}
	d6 = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[37])))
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
	aL = Fn4292(m, T, d4)
	a = m.M
	if aL == 0 {
		f = bI
		g = T
		goto b
	}
	d9 = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[37])))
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
	kg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[75])))
	U = Fn4291(m, ki, c+48, 2)
	a = m.M
	if U == 0 {
		d = ah
		e = 7
		goto a
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[74])))
	bJ = 7
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[73])))
	aM = Fn4292(m, U, eg)
	a = m.M
	if aM == 0 {
		f = bJ
		g = U
		goto b
	}
	eh = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[37])))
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
	aN = Fn4292(m, U, ef)
	a = m.M
	if aN == 0 {
		f = bJ
		g = U
		goto b
	}
	ek = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[37])))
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
	kp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[77])))
	ao = Fn4291(m, kq, c+48, 1)
	a = m.M
	if ao == 0 {
		d = 1
		e = 8
		goto a
	}
	eq = 8
	kr = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[76])))
	aO = Fn4292(m, ao, er)
	a = m.M
	if aO == 0 {
		f = eq
		g = ao
		goto b
	}
	es = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[37])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[79])))
	ap = Fn4291(m, kw, c+48, 1)
	a = m.M
	if ap == 0 {
		d = 1
		e = 9
		goto a
	}
	ey = 9
	kx = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[78])))
	aP = Fn4292(m, ap, ez)
	a = m.M
	if aP == 0 {
		f = ey
		g = ap
		goto b
	}
	eA = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[37])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[81])))
	aq = Fn4291(m, kC, c+48, 1)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	eG = 10
	kD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[80])))
	aQ = Fn4292(m, aq, eH)
	a = m.M
	if aQ == 0 {
		f = eG
		g = aq
		goto b
	}
	eI = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[37])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[83])))
	ar = Fn4291(m, kI, c+48, 1)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	eO = 11
	kJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[82])))
	aR = Fn4292(m, ar, eP)
	a = m.M
	if aR == 0 {
		f = eO
		g = ar
		goto b
	}
	eQ = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[37])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[85])))
	as = Fn4291(m, kO, c+48, 1)
	a = m.M
	if as == 0 {
		d = 1
		e = 12
		goto a
	}
	eW = 12
	kP = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[84])))
	aS = Fn4292(m, as, eX)
	a = m.M
	if aS == 0 {
		f = eW
		g = as
		goto b
	}
	eY = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[37])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[88])))
	V = Fn4291(m, kV, c+48, 2)
	a = m.M
	if V == 0 {
		d = 1
		e = 13
		goto a
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[87])))
	bK = 13
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[86])))
	aT = Fn4292(m, V, e5)
	a = m.M
	if aT == 0 {
		f = bK
		g = V
		goto b
	}
	e6 = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[37])))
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
	aU = Fn4292(m, V, e4)
	a = m.M
	if aU == 0 {
		f = bK
		g = V
		goto b
	}
	e9 = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[37])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k5
	pu = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pu
	k6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[94])))
	aW = Fn4291(m, k6, c+48, 6)
	a = m.M
	if aW == 0 {
		d = 1
		e = 14
		goto a
	}
	bb = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = la
	pv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pv
	ca = 0
bd:
	fe = *(*int32)(unsafe.Add(a, uint32(c+48+ca)))
	aX = Fn4292(m, aW, fe)
	a = m.M
	if aX == 0 {
		goto ai
	}
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[37])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[68])))
	aY = Fn4293(m, lf)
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
	lg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lh
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97])))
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
	li = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[37])))
	lj = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[95])))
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[67])))
	bc = Fn4293(m, lm)
	a = m.M
	if bc == 0 {
		d = 1
		e = fu
		goto a
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fv
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lo
	a0 = Fn4294(m, bc, c+52, -2147483647, fv)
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
	lp = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[37])))
	lq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[98])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[96])))
	lt = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[99])))
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[100])))
	b = Fn4295(m, ls, lt, lu)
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
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[101])))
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
	lz = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[102])))
	lA = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[95])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[103])))
	lD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[104])))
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
	lF = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[105])))
	lG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[106])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[107])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[108])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[109])))
	lM = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[110])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[111])))
	lP = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[112])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[101])))
	lS = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[113])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[114])))
	lV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[115])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[116])))
	lY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[99])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[37])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[117])))
	I = Fn4296(m, bd+656704, fR, lX, lY, lZ, l1)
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
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[118])))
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
	l5 = m.G9
	l6 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[119])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[114])))
	ma = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[89])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	md = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[37])))
	mf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	aa = Fn4296(m, be+656720, ch, mc, md, me, mf)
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
	mi = m.G9
	mj = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[122])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[114])))
	mn = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[123])))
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
	mp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	mq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	mr = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	ms = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
	au = Fn4296(m, bh+656736, ci, mp, mq, mr, ms)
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = Fn4294(m, mv, c+52, -2147483647, cj)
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
	mx = m.G9
	my = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[105])))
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
	mB = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[127])))
	mC = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[128])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[129])))
	mF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[66])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[114])))
	mI = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[71])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[130])))
	mL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[99])))
	mM = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
	mN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[131])))
	ac = Fn4296(m, bj+656752, ck, mK, mL, mM, mN)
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
	mQ = m.G9
	mR = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[132])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[133])))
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
	o4 = m.G9
	o5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[134])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[135])))
	mV = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[93])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[136])))
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[92])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[137])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[138])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[114])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[115])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[139])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[99])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[37])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[140])))
	ad = Fn4296(m, bl+656768, 8, m6, m7, m8, m9)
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
	nc = m.G9
	nd = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[141])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[142])))
	nh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[128])))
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
	nj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[143])))
	nk = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[89])))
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
	nm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[127])))
	nn = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[144])))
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
	np = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[114])))
	nq = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[115])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[145])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	nu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	nv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[146])))
	W = Fn4296(m, bn+656784, cm, ns, nt, nu, nv)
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
	cn = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[147])))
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
	nz = m.G9
	nA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[148])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[149])))
	nE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[128])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[143])))
	nH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[89])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[127])))
	nK = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[144])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[114])))
	nN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[115])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[150])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[99])))
	nR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	nS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[151])))
	X = Fn4296(m, bp+656800, co, nP, nQ, nR, nS)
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
	cp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[147])))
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
	nW = m.G9
	nX = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[149])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[152])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[153])))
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
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[154])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[155])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[156])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[157])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[114])))
	oa = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[115])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[158])))
	od = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[99])))
	oe = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[37])))
	of = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[159])))
	ae = Fn4296(m, br+656816, cq, oc, od, oe, of)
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
	oi = m.G9
	oj = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[160])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[161])))
	on = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[162])))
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
	op = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[163])))
	oq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[90])))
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
	os = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[114])))
	ot = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[115])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[164])))
	ow = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[99])))
	ox = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[37])))
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[165])))
	af = Fn4296(m, bt+656832, cr, ov, ow, ox, oy)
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
	oB = m.G9
	oC = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[166])))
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
	oF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[142])))
	oG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[128])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[167])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[168])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[169])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[170])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[127])))
	oP = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[144])))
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
	oR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[171])))
	oS = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[104])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[114])))
	oV = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[115])))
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
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[172])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[99])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[37])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[173])))
	Y = Fn4296(m, bv+656848, hK, oX, oY, oZ, o0)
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
	o8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[96])))
	o9 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[40])))
	aA = Fn4297(m, o8, o9, b)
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
	pb = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[37])))
	pc = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[96])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[37])))
	pf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[174])))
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
	m.Env.PyErr_SetString(m, pr, pp+13332)
	a = m.M
	goto j
aM:
	iB = 0
	goto aN
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, bY, b, e, bZ, b0, Z, K, b1, b2, b3, aa, b4, ab, A, b5 int32
	var b6, ac, b7, b8, ad, b9, ae, L, ca, af, cb, cc, s, ag, ah, cd int32
	var ce, ai, N, cf, aj, cg, ch, c, ak, ci, d, cj, al, ck, am, an int32
	var cl, cm, cn, co, ao, ap, cp, cq, aq, cr, ar, cs, as, ct, cu, cv int32
	var cw, at, cx, au, av, aw, cy, ax, ay, cz, cA, az, cB, aA, aB, cC int32
	var cD, aC, aD, cE, aE, cF, aF, cG, aG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, o, cR, B, C, O, aH, f, aI, cS, aJ, P, cT, aK int32
	var cU, cV, aL, aM, aN, aO, r, aP, cW, cX, cY, i, aQ, aR, cZ, c0 int32
	var c1, c2, aS, aT, aU, aV, aW, aX, aY, c3, Q, c4, x, aZ, a0, c5 int32
	var c6, c7, a1, g, c8, a2, R, c9, a3, da, db, p, D, a4, dc, a5 int32
	var dd, a6, de, df, t, a7, a8, dg, dh, E, S, a9, ba, bb, bc, bd int32
	var be, y, bf, di, bg, z, F, bh, bi, bj, bk, bl, bm, T, bn, bo int32
	var bp, bq, U, br, bs, G, bt, bu, dj, bv, V, dk, bw, dl, dm, h int32
	var bx, by, dn, do, dp, bz, H, bA, W, bB, bC, bD, X, bE, bF, bG int32
	var bH, bI, dq, bJ, bK, bL, bM, u, v, w, j, k, l, n, I, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, q, dr, bV, ds, bW int32
	var bX, Y, dt float64
	_ = cP
	J = 0
	bY = m.G0
	b = bY - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bZ {
	case 0:
		goto M
	case 1:
		goto N
	default:
		bW = J
	}
O:
	m.G0 = b + 32
	return bW
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = ds
	goto O
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4662(m, l0)
	a = m.M
	goto v
a:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dr == 0 {
		goto g
	}
	bV = m.G1
	Fn4831(m)
	a = m.M
	Fn4649(m, bV+43508, q, bV+1526)
	a = m.M
	goto g
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bN {
		goto l
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bO
	if bO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if k == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto m
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto n
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if j == 0 {
		q = l
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		q = l
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		q = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	goto a
d:
	j = u
	k = 0
	l = v
	n = w
	goto c
w:
	u = 0
	v = bL
	w = bM
	goto d
x:
	bK = 0
	u = bK
	v = bJ
	w = bK
	goto d
o:
	bJ = 481
	goto x
e:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
		goto g
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = bI + 1
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP + 1
P:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cW
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+12, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto Q
	}
	q = 480
	goto a
f:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	cS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[175])))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if aK == aI {
		goto R
	}
	cU = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, P, aJ, f)
	a = m.M
	aL = cU
S:
	aM = 0
	if aM <= aL {
		goto T
	}
	j = 0
	k = f
	l = 478
	n = aM
	goto c
z:
	if 1073741823 < O {
		f = C
		goto f
	}
	aH = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = C
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c
	O = B
	goto z
i:
	u = 0
	v = 478
	w = aa
	goto d
N:
	if l2 == 0 {
		goto o
	}
	goto e
M:
	b0 = m.G5
	if l2 == b0 {
		goto U
	}
	Z = 475
	K = 0
	if l2 == K {
		bL = Z
		bM = K
		goto w
	}
	b1 = m.G1
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.Env.PyErr_SetString(m, b3, b1+48817)
	a = m.M
	u = 0
	v = Z
	w = K
	goto d
U:
	aa = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = m.Env.PyObject_Size(m, b4)
	a = m.M
	if ab == -1 {
		u = 0
		v = 476
		w = aa
		goto d
	}
	A = m.Env.PyLong_FromSsize_t(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if A == 0 {
		q = 476
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b6 = m.G26
	if b5 == b6 {
		ad = A
		goto A
	}
	ac = 0
	b7 = Fn4879(m, b+24)
	a = m.M
	if ac <= b7 {
		goto V
	}
	u = ac
	v = 476
	w = 0
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	b9 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[175])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(L)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if af == 0 {
		goto W
	}
	cb = m.T0[af].(func(*base.Module, int32, int32) int32)(m, L, ae)
	a = m.M
	s = cb
X:
	if s != 0 {
		goto Y
	}
	q = 477
	goto a
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ad = b8
	goto A
W:
	cc = m.Env.PyObject_GetAttr(m, L, ae)
	a = m.M
	s = cc
	goto X
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto B
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cd = m.G5
	if s == cd {
		goto h
	}
	ce = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aj == 0 {
		goto Z
	}
	cg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, N, ai)
	a = m.M
	c = cg
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c != 0 {
		goto ab
	}
	q = 478
	goto a
Z:
	ch = m.Env.PyObject_GetAttr(m, N, ai)
	a = m.M
	c = ch
	goto aa
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G27
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != ci {
		goto ac
	}
	cj = m.G5
	if d == cj {
		goto ad
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(al) {
		goto ae
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = ck * (1 - al&3)
	if am != 0 {
		goto af
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ag
	}
	f = c
	goto f
b:
	if o == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	C = o
	O = cR
	goto z
ac:
	cv = m.G26
	if ak != cv {
		goto ah
	}
	cw = m.G5
	if d == cw {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(at) {
		goto ai
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cx * (1 - at&3)
	if au != 0 {
		goto aj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av <= 1073741823 {
		goto ak
	}
	o = d
	goto b
ad:
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(co)+48))
	if ao == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 0 {
		goto j
	}
	cp = m.G43
	cq = m.G5
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	if cp != aq {
		o = aq
		goto b
	}
	cr = m.G43
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ar {
		goto j
	}
	cs = m.G43
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = as
	if as != 0 {
		goto j
	}
	ct = m.G43
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
j:
	cu = m.G5
	Fn4835(m, c, cu, 1)
	a = m.M
	goto i
r:
	dt = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cm = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, dt))
	a = m.M
	o = cm
	goto b
af:
	Y = base.F64_convert_i32_s(am)
	goto r
ae:
	bX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(bX, float64(-1)) != 0 {
		Y = bX
		goto r
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		Y = float64(-1)
		goto r
	}
	goto i
ag:
	B = an + 1
	goto p
ah:
	cQ = m.Env.PyNumber_InPlaceAdd(m, c, d)
	a = m.M
	o = cQ
	goto b
q:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if aC == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto k
	}
	cE = m.G43
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cE != aE {
		o = aE
		goto b
	}
	cF = m.G43
	aF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aF {
		goto k
	}
	cG = m.G43
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = aG
	if aG != 0 {
		goto k
	}
	cH = m.G43
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15659
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, cM+89279, b)
	a = m.M
	goto i
C:
	cB = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if aA == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto q
	}
	cC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	o = cC
	goto b
ai:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cA&1 == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az <= 1073741823 {
		goto al
	}
	f = c
	goto f
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aw) {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = cy * (1 - aw&3)
	if ax != 0 {
		goto am
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay <= 1073741823 {
		goto an
	}
	f = c
	goto f
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	o = d
	goto b
am:
	cz = m.Env.PyLong_FromSsize_t(m, ax+au)
	a = m.M
	o = cz
	goto b
an:
	B = ay + 1
	goto p
al:
	B = az + 1
	goto p
R:
	cV = m.Env.PyObject_SetAttr(m, P, aJ, f)
	a = m.M
	aL = cV
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
Q:
	cZ = m.G11
	if i == cZ {
		goto D
	}
	c0 = m.G12
	if i == c0 {
		goto D
	}
	c1 = m.G5
	if i != c1 {
		goto ao
	}
D:
	c2 = m.G11
	aU = base.B2i32(i == c2)
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if aU == 0 {
		goto aq
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[179])))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[180])))
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c3, Q, c4)
	a = m.M
	if x == aX {
		goto ar
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		g = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
	g = x
F:
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[177])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto as
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, R, a2)
	a = m.M
	p = da
at:
	D = 481
	a4 = 0
	if p != 0 {
		goto au
	}
	j = 0
	k = a4
	l = D
	n = g
	goto c
ao:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ap
	}
	j = 0
	k = i
	l = 480
	n = aS
	goto c
G:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto e
aq:
	dj = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[177])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bw == 0 {
		goto av
	}
	dl = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, V, bv)
	a = m.M
	h = dl
aw:
	bx = 483
	if h == 0 {
		bJ = bx
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	bz = 0
	H = m.Env.PyObject_VectorcallMethod(m, dp, b+12, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto s
	}
	W = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		bC = W
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB
ay:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	X = 0
	if H == X {
		j = X
		k = X
		l = bx
		n = bz
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto e
	}
	bG = H
	goto G
ar:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto az
	}
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a0, c6)
	a = m.M
	if c7 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a1 = Fn4652(m, Q)
	a = m.M
	if a1 == 0 {
		goto o
	}
	g = a1
	goto F
as:
	db = m.Env.PyObject_GetAttr(m, R, a2)
	a = m.M
	p = db
	goto at
au:
	dc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[178])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if a6 == 0 {
		goto aA
	}
	de = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, p, a5)
	a = m.M
	t = de
aB:
	if t == 0 {
		j = p
		k = a4
		l = D
		n = g
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dh = m.G28
	if dg == dh {
		goto aC
	}
	bd = b + 16
	be = 0
	y = g
	bf = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	di = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	bg = 0
	z = Fn4644(m, y, bd, bf, bg)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == bg {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	T = 0
	if z == T {
		bL = D
		bM = T
		goto w
	}
	bn = Fn4880(m, l0, z, b+28)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	if bn == 1 {
		goto aE
	}
	bq = 0
	if bn != 0 {
		j = bq
		k = bq
		l = D
		n = T
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bs
	if bs == 0 {
		bG = U
		goto G
	}
	goto e
aA:
	df = m.Env.PyObject_GetAttr(m, p, a5)
	a = m.M
	t = df
	goto aB
aC:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	bd = b + 12
	be = E
	y = S
	bf = 3
	goto aD
aE:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
av:
	dm = m.Env.PyObject_GetAttr(m, V, bv)
	a = m.M
	h = dm
	goto aw
}
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	oe = *(*int64)(unsafe.Add(a, uint32(j3)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 57580
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 89434
	kb = m.G13
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, bt+88888, b+48)
	a = m.M
e:
	dg = m.G1
	Fn5010(m, dg+57475, 205, dg+1176)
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
	Fn5010(m, jN+57475, V, jN+1176)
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
	dh = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[182])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[183])))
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
	ke = m.G15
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
	j9 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[184])))
	b4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[185])))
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
	j5 = Fn5114(m, l3, l1+l2<<2, b+112, b+108, l2, b1, j4+57580)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 57580
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 89434
	j6 = m.G13
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, br+88888, b+80)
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
	b5 = Fn5021(m, b4)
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
	kq = m.G28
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
	g = Fn5017(m, aW, dr, ds)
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
	kr = m.G21
	if dz == kr {
		goto bA
	}
	ks = m.G20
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
	kL = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[184])))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[186])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[187])))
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
	kW = m.G28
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
	H = Fn5017(m, a6, el, em)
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
	eu = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[182])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[188])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[189])))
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
	kC = Fn5151(m)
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
	dT = 18628
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS + dT
	kD = m.G38
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, dS+37992, b+32)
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
	kv = m.G38
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+88972, b)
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
	dH = 18628
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	ky = m.G38
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, dG+37992, b+16)
	a = m.M
	C = b9
	D = x
	goto b
b5:
	dH = 89434
	goto b6
bZ:
	dU = 0
	kG = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kH = Fn5152(m, kG)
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
	dT = 89434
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
	ob = m.G28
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
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = od
	bn = Fn5017(m, bm, iR, iQ)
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
	Fn5051(m, bn, c5, c5, c5)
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
	e4 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[191])))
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
	lq = m.G26
	lr = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[192])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[191])))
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
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[191])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[193])))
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
	fo = Fn5125(m, ad, ae)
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
	k7 = m.G46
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
	k9 = Fn5022(m, ab, R)
	a = m.M
	co = k9
at:
	if co == 0 {
		n = bB
		goto c
	}
N:
	bC = m.G1
	Fn5010(m, bC+57475, 208, bC+1176)
	a = m.M
	Fn5011(m, bw, b+148, b+156, b+152)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[184])))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[194])))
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
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eb, kO)
	a = m.M
	if kP != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto f
au:
	ec = Fn5021(m, ci)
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
		kT = Fn5153(m, f, cj)
		a = m.M
		Q = kT
		goto ah
	}
ct:
	kU = Fn5154(m, f, cj)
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
	lj = m.G15
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, e2, lk)
	a = m.M
	if ll != 0 {
		goto cA
	}
	n = 210
	goto c
aw:
	e3 = Fn5021(m, cp)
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
	hd = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[195])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[196])))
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
	mC = m.G26
	mD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[192])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[196])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[196])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[197])))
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
	gD = Fn5125(m, ah, ai)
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[194])))
	J = Fn5006(m, m0)
	a = m.M
	if J == bN {
		d = bN
		e = aG
		goto a
	}
	m1 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[197])))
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
	m5 = m.G10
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
	ni = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	nk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	aH = Fn5127(m, b+112, nk+46, gO<<25>>31+int32(uint32(gO)>>2)&7)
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
	nm = m.G28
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
	bh = Fn5017(m, bg, gW, gV)
	a = m.M
	Fn4996(m, cK)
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
	Fn5051(m, bh, aI, aI, aI)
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
	lx = m.G27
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
	lt = m.G26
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[194])))
	fu = Fn5006(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fu
	aC = 214
	if fu == aB {
		d = aB
		e = aC
		goto a
	}
	lP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[193])))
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
	lT = m.G10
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
	ma = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	mc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a9 = Fn5127(m, b+112, mc+44, fB<<25>>31+int32(uint32(fB)>>2)&7)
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
	me = m.G28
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
	aD = Fn5017(m, ba, fJ, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn4996(m, cv)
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
	Fn5051(m, aD, bJ, bJ, bJ)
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
	mg = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[184])))
	cx = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[186])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[189])))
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
	lU = m.G26
	if ct != lU {
		goto de
	}
	lV = m.G26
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
	lY = m.G27
	if ct == lY {
		lZ = m.G27
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+44))
		l5 = m.T0[l4].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bF = l5
		goto aW
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[201])))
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
	mi = m.G15
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, fT, mj)
	a = m.M
	if mk == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	fU = Fn5021(m, cx)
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
		mo = Fn5153(m, f, cy)
		a = m.M
		bc = mo
		goto aU
	}
di:
	mp = Fn5154(m, f, cy)
	a = m.M
	bc = mp
	goto aU
dd:
	mq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mr = m.G28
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
	mt = Fn5017(m, bd, f6, f5)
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
	mu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[184])))
	cB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[202])))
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
	mw = m.G15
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
	cC = Fn5021(m, cB)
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
	mJ = m.G27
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
	mF = m.G26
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
	g3 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[182])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[203])))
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
	m6 = m.G26
	if cG != m6 {
		goto dC
	}
	m7 = m.G26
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
	na = m.G27
	if cG == na {
		nb = m.G27
		nc = *(*int32)(unsafe.Add(a, uint32(nb)+44))
		nd = m.T0[nc].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bf = nd
		goto a2
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[201])))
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
	nD = m.G28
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
	am = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[204])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[205])))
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
	nJ = Fn5135(m, an, A)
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
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[206])))
	q = Fn5006(m, nL)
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
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[207])))
	B = Fn5006(m, nN)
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
	hD = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[182])))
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
	n0 = m.G28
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
	n1 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n1
	aq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[209])))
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
	Fn4996(m, cY)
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
	hF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[210])))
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
	nX = m.G28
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
	ap = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[211])))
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
	Fn4996(m, bS)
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
	ib = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[182])))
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
	id = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[203])))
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
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j8 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j8
	oh = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 82482
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 18628
	kj = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto bs
	}
	el = bi + 4318
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = el
	if l2 < 0 {
		goto bu
	}
	em = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	kk = m.G13
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bi+88888, b)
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
	Fn8860(m, er+82477, 726, er+2241)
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
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[214])))
	cX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[215])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[214])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[215])))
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
	nc = m.G28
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
	i = Fn8850(m, bB, hn, ho)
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
	ne = m.G21
	if hv == ne {
		goto bF
	}
	nf = m.G20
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
	nF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[214])))
	dI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[216])))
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
	nL = m.G28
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
	aX = Fn8850(m, bI, h5, h6)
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
	n5 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[214])))
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[217])))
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
	od = m.G28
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
	aA = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[218])))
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
	Fn8860(m, ju+82477, a7, ju+2241)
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
	ka = Fn8960(m, l3, l1+l2<<2, b+88, b+80, l2, cS, j9+82482)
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
	el = bi + 5029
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
	kp = m.G15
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
	bV = Fn8866(m, cX)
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
	kD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[214])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[219])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[220])))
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
	kN = m.G28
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
	e = Fn8850(m, bm, eU, eV)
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
	kP = m.G26
	kQ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[221])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[222])))
	F = Fn9080(m, bn, kZ)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[214])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[223])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[214])))
	lv = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[223])))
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
	ky = m.G15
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
	c0 = Fn8866(m, cZ)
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
	kF = m.G15
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, eJ, kG)
	a = m.M
	if kH == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eK = Fn8866(m, c1)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[214])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[223])))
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
	fl = Fn8975(m, F, br)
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
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ff, k4)
	a = m.M
	if k5 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	bZ = Fn8866(m, c5)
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
	kS = m.G26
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
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fj, lc)
	a = m.M
	if ld == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	c8 = Fn8866(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	if c8 == 0 {
		goto aL
	}
	br = c8
	goto cA
cB:
	fo = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[214])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[223])))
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
	lj = m.G26
	lk = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[224])))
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
	lg = m.G15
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
	da = Fn8866(m, c9)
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
	lq = m.G27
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
	lm = m.G26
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[225])))
	lA = m.G5
	dd = 0
	H = Fn8846(m, lz, dd, dd)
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
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[226])))
	g = Fn9046(m, c, lI, 0)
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
	lB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[228])))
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
	lK = m.G26
	lL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[229])))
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
	l6 = m.G26
	l7 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[230])))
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
	mo = m.G26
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[231])))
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
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[214])))
	dn = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[232])))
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
	mX = m.G28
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
	dp = Fn8850(m, bw, gB, gC)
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[233])))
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
	lU = m.G26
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
	lO = m.G26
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[234])))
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
	mg = m.G26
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
	ma = m.G26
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[235])))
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
	mH = m.G26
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
	mB = m.G26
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[236])))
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
	mw = m.G26
	mx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[231])))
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
	m2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[214])))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[217])))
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
	mR = m.G15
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
	do = Fn8866(m, dn)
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
	m4 = m.G15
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
	gQ = Fn8866(m, dq)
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
	m8 = m.G28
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
	na = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = na
	ar = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[237])))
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
	nu = Fn8969(m)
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
	hP = 18628
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hO + hP
	nv = m.G38
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, hO+37992, b+64)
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
	ni = m.G38
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+88972, b+32)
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
	hD = 18628
en:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC + hD
	nn = m.G38
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_Format(m, no, hC+37992, b+48)
	a = m.M
	nq = m.G5
	X = dA
	Y = nq
	Z = ag
	goto b
em:
	hD = 89434
	goto en
eg:
	hQ = 0
	nz = m.T0[dE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	nA = Fn8968(m, nz, 2)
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
	hP = 89434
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
	Fn8862(m, bG, L, ax, T)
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
	nM = m.G38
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
	nO = Fn8871(m, az, ai)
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
	Fn8860(m, cv+82477, 737, cv+2241)
	a = m.M
	Fn8861(m, bG, b+108, b+100, b+104)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[214])))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[216])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[238])))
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
	nH = m.G15
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_GivenExceptionMatches(m, h0, nI)
	a = m.M
	if nJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	dJ = Fn8866(m, dI)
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
	nY = m.G15
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, iu, nZ)
	a = m.M
	if n0 == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	iv = Fn8866(m, dP)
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
	n7 = m.G15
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
	dR = Fn8866(m, dQ)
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
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ir, b, ca, bp, bq, cb, br, cc, bs, cd, is, it, ce, iu, aO int32
	var cf, aP, iv, bt, iw, aQ, cg, bu, bv, ch, bw, ci, ix, aR, cj, aA int32
	var iy, ck, cl, iz, iA, iB, y, h, d, bx, cm, iC, by, iD, aB, cn int32
	var co, iE, iF, iG, bz, bA, cp, aC, cq, cr, cs, ct, aS, bB, iH, iI int32
	var D, cu, cv, cw, cx, iJ, iK, iL, iM, cy, cz, cA, cB, cC, cD, bC int32
	var iN, iO, iP, iQ, ah, aT, cE, cF, iR, iS, aU, cG, iT, iU, E, cH int32
	var cI, cJ, iV, iW, iX, iY, cK, cL, cM, cN, bD, iZ, i0, bE, cO, cP int32
	var q, cQ, cR, i1, bF, i2, aD, cS, cT, i3, i4, i5, cU, bG, bH, i6 int32
	var i7, i8, i9, ai, aV, cV, cW, cX, J, ja, jb, aW, aX, cY, cZ, c0 int32
	var c1, c2, aj, aE, c3, i, c4, c5, c6, c7, c8, c9, da, db, dc, jc int32
	var dd, jd, je, de, df, dg, dh, jf, di, jg, jh, dj, ji, jj, jk, ak int32
	var bI, dk, dl, dm, jl, jm, jn, jo, jp, jq, dn, do, jr, al, u, js int32
	var jt, dp, dq, dr, ds, ju, jv, jw, jx, aY, dt, du, dv, jy, jz, T int32
	var bJ, dw, dx, dy, jA, dz, jB, dA, jC, jD, dB, dC, dD, dE, dF, dG int32
	var dH, jE, dI, jF, jG, dJ, jH, dK, jI, dL, jJ, jK, s, jL, jM, jN int32
	var am, bK, dM, dN, dO, jO, jP, jQ, jR, jS, jT, dP, dQ, jU, an, ao int32
	var dR, dS, dT, jV, dU, jW, dV, jX, jY, dW, dX, dY, c, j, jZ, dZ int32
	var j0, d0, j1, j2, z, d1, j3, j4, j5, j6, d2, d3, d4, d5, d6, j7 int32
	var j8, j9, ka, ap, bL, d7, d8, kb, d9, kc, ea, kd, ke, A, eb, kf int32
	var kg, kh, ki, ec, ed, ee, ef, eg, kj, kk, kl, km, aq, bM, eh, ei int32
	var kn, ej, ko, ek, kp, kq, U, B, kr, el, em, V, ks, en, eo, ep int32
	var o, eq, kt, er, es, W, bN, et, eu, bO, ku, K, bP, kv, aZ, bQ int32
	var ev, ew, ex, ey, aF, ez, eA, eB, eC, kw, a0, eD, eE, eF, eG, a1 int32
	var eH, eI, bR, eJ, eK, a2, kx, bS, X, ky, eL, bT, eM, bU, eN, kz int32
	var a3, F, G, kA, eO, kB, eP, kC, kD, v, eQ, kE, kF, kG, kH, eR int32
	var eS, eT, eU, eV, eW, kI, eX, kJ, eY, kK, kL, p, bV, eZ, e0, kM int32
	var e1, kN, e2, kO, kP, Y, kQ, kR, aG, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, kS, fd, kT, fe, kU, kV, w, ff, aH, fg, fh, bW, kW int32
	var kX, L, fi, bX, fj, fk, fl, fm, kY, fn, kZ, fo, k0, k1, fp, fq int32
	var fr, fs, k2, ft, k3, fu, k4, k5, H, fv, fw, k6, bY, k7, aI, fx int32
	var fy, k8, k9, la, bZ, fz, b0, fA, lb, lc, fB, fC, ld, le, fD, fE int32
	var aJ, fF, fG, fH, fI, fJ, fK, fL, lf, fM, lg, fN, lh, li, Z, fO int32
	var fP, lj, b1, lk, aK, fQ, fR, ll, lm, ln, b2, b3, ar, fS, aa, fT int32
	var fU, fV, fW, fX, lo, fY, lp, fZ, lq, lr, f0, f1, f2, f3, f4, ls int32
	var lt, f5, a4, f6, f7, f8, f9, lu, ga, lv, gb, lw, lx, ly, lz, gc int32
	var aL, lA, gd, lB, ge, lC, lD, r, b4, lE, lF, gf, a5, gg, lG, lH int32
	var lI, lJ, a6, gh, gi, gj, gk, lK, gl, lL, gm, lM, lN, N, b5, lO int32
	var gn, lP, gp, lQ, lR, O, lS, gq, gr, gs, gt, gu, lT, gv, lU, gw int32
	var lV, lW, t, gx, gy, gz, lX, lY, lZ, gA, as, gB, gC, l4, l5, aM int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, l6, gN, l7, gO, l8, l9 int32
	var x, b6, gP, gQ, ma, mb, P, gR, b7, gS, gT, gU, gV, mc, gW, md int32
	var gX, me, mf, gY, gZ, g0, g1, g2, mg, g3, mh, g4, mi, mj, mk, g5 int32
	var ml, mm, mn, mo, ab, g6, g7, g8, g9, a7, ha, k, l, n, hb, a8 int32
	var hc, hd, ac, I, ad, he, hf, hg, hh, a9, ba, hi, hj, bb, hk, at int32
	var au, av, aw, mp, hl, mq, mr, ms, hm, mt, mu, mv, mw, C, hn, ho int32
	var hp, hq, mx, my, mz, mA, mB, b8, hr, hs, mC, b9, ht, bc, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, bd, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, e, f, g, be, hU, hV, ae int32
	var af, ag, Q, R, S, bf, hW, hX, hY, hZ, h0, bg, h1, h2, h3, ax int32
	var ay, az, h4, h5, h6, h7, bh, h8, h9, bi, ia, ib, bj, ic, id, ie int32
	var bk, mD, mE, mF, bl, ig, ih, bm, ii, ij, bn, ik, il, im, aN int32
	var mG, mH, mI, mJ, in, io, mK, mL, ip, iq int64
	_, _, _ = iy, iB, mF
	bo = 0
	ir = m.G0
	b = ir - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = m.G1
	mG = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mH
	if l3 == bo {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto o
	}
	if bp == 0 {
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
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 26162
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 18628
	iy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bk
	}
	ck = aA + 4318
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	if l2 < 2 {
		goto bm
	}
	cl = 3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	iz = m.G13
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, aA+88888, b)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bm == 0 {
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ii {
		goto p
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ij
	if ij != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bn == 0 {
		goto q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ik {
		goto q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = il
	if il != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	im = m.G1
	Fn9467(m, im+26146, 2066, im+2593)
	a = m.M
	aN = 0
i:
	m.G0 = b + 112
	return aN
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 26162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 18628
	mD = m.G13
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, bk+88888, b+32)
	a = m.M
	goto o
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	cm = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[241])))
	by = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[242])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aB == bx {
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cn + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = aB
bq:
	cq = m.Env.PyObject_IsInstance(m, h, aC)
	a = m.M
	if cq != -1 {
		goto br
	}
	cr = 0
	e = cr
	f = cr
	g = 2068
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hU {
		ae = e
		af = f
		ag = g
		goto d
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hV
	if hV != 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = e
	af = f
	ag = g
d:
	Q = ae
	R = af
	S = ag
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	hY = Q
	hZ = R
	h0 = S
bs:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h1 {
		goto s
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h2
	if h2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	h3 = m.G1
	Fn9467(m, h3+26146, h0, h3+2593)
	a = m.M
	ax = 0
	ay = hY
	az = hZ
T:
	if ay == 0 {
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h4 {
		goto t
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h5
	if h5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h6 {
		goto u
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h7
	if h7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh == 0 {
		goto v
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h8 {
		goto v
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h9
	if h9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bi == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ia {
		goto w
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ib
	if ib != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj == 0 {
		aN = ax
		goto i
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ic {
		aN = ax
		goto i
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = id
	if id != 0 {
		aN = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = ax
	goto i
O:
	switch l2 + -2 {
	case 0:
		bu = bo
		goto U
	case 1:
		goto bt
	default:
		goto bj
	}
P:
	is = m.G1
	it = Fn9620(m, l3, l1+l2<<2, b+64, b+88, l2, bp, is+26162)
	a = m.M
	if it < 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ce != 0 {
		aP = ce
		goto bu
	}
	iu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[243])))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = aO
bu:
	if 1 < uint32(l2) {
		y = aP
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if iv == 0 {
		ie = l2
		goto S
	}
	bt = l2 + 1
	if bt == 2 {
		y = aP
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+88+bt<<2)))
	if iw == 0 {
		ie = bt
		goto S
	}
	y = aP
	goto f
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	goto P
R:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	goto Q
bi:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cb + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto R
U:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ch {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ch + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ci {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ci + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bu != 0 {
		y = bu
		goto f
	}
	ix = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[243])))
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	y = aR
	goto f
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	bu = aQ
	goto U
bk:
	ck = aA + 5029
	goto bl
bm:
	cl = 2
	goto bn
bo:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto V
	}
	iE = m.G15
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, co, iF)
	a = m.M
	if iG != 0 {
		goto bD
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	Q = bz
	R = bz
	S = 2068
	goto c
V:
	bA = Fn9486(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		aC = bA
		goto bq
	}
	cp = 0
	Q = cp
	R = cp
	S = 2068
	goto c
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
br:
	cs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	if cq == 0 {
		goto bE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
X:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	D = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = 2070
	if D == cw {
		e = h
		f = bB
		g = cx
		goto a
	}
	iJ = m.G11
	if D == iJ {
		goto Z
	}
	iK = m.G12
	if D == iK {
		goto Z
	}
	iL = m.G5
	if D != iL {
		goto bG
	}
Z:
	iM = m.G11
	cA = base.B2i32(D == iM)
bH:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	if cA != 0 {
		c = h
		j = cD
		goto ab
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iO
	iP = m.G38
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ah = Fn9476(m, iQ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if ah != 0 {
		goto bI
	}
	hY = h
	hZ = bC
	h0 = 2071
	goto bs
ac:
	e = 0
	f = h
	g = 2074
	goto a
ad:
	e = i
	f = q
	g = 2079
	goto a
ae:
	e = i
	f = q
	g = 2081
	goto a
ab:
	jZ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[246])))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if d0 == 0 {
		goto bJ
	}
	j1 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	z = j1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	d1 = 2085
	if z == 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	j3 = m.G11
	if z == j3 {
		goto af
	}
	j4 = m.G12
	if z == j4 {
		goto af
	}
	j5 = m.G5
	if z != j5 {
		goto bL
	}
af:
	j6 = m.G11
	d3 = base.B2i32(z == j6)
bM:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	if d3 != 0 {
		goto bN
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j8
	j9 = m.G38
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ap = Fn9476(m, ka, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap != 0 {
		goto bO
	}
	ae = c
	af = j
	ag = 2086
	goto d
bE:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+87)))
	if iS&16 == 0 {
		goto bP
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU < 1073741824 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
ah:
	cG = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, iU, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if E == cJ {
		goto ac
	}
	iV = m.G11
	if E == iV {
		goto aj
	}
	iW = m.G12
	if E == iW {
		goto aj
	}
	iX = m.G5
	if E != iX {
		goto bR
	}
aj:
	iY = m.G11
	cL = base.B2i32(E == iY)
bS:
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto ak
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if cL == bD {
		goto bT
	}
	q = h
bU:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[241])))
	bF = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[242])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, bF, i2)
	a = m.M
	if aD == cQ {
		goto bV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cS + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	J = aD
bX:
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G28
	if ja == jb {
		goto bY
	}
	c2 = b + 68
	aj = 0
	aE = J
	c3 = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	i = Fn9476(m, aE, c2, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if aj == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if i != 0 {
		goto b0
	}
	e = c6
	f = q
	g = 2076
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aS == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 2
	goto X
bG:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if cz < cy {
		e = h
		f = cy
		g = cx
		goto a
	}
	cA = cz
	goto bH
bI:
	aT = 0
	Fn9517(m, ah, aT, aT, aT)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = h
	af = aT
	ag = 2071
	goto d
bP:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7
	i8 = m.G13
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ai = Fn9476(m, i9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai != 0 {
		goto b1
	}
	Q = bH
	R = 0
	S = 2083
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aU == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 2
	goto ah
bR:
	cK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if cK < 0 {
		goto ac
	}
	cL = cK
	goto bS
bT:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[248])))
	bE = m.Env.PyNumber_InPlaceAdd(m, h, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	if bE == 0 {
		Q = bD
		R = h
		S = 2075
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto an
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	q = bE
	goto bU
bV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ao
	}
	i3 = m.G15
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, cT, i4)
	a = m.M
	if i5 != 0 {
		goto b2
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	e = cU
	f = q
	g = 2076
	goto a
ao:
	bG = Fn9486(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if bG != 0 {
		J = bG
		goto bX
	}
	e = 0
	f = q
	g = 2076
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
b1:
	aV = 0
	Fn9517(m, ai, aV, aV, aV)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ap:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX
	e = cX
	f = aV
	g = 2083
	goto a
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cY + 1
b3:
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cZ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	c2 = b + 64
	aj = aW
	aE = aX
	c3 = 2
	goto bZ
b0:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[251])))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[252])))
	jc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if dd == c9 {
		goto b5
	}
	jd = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, i, dc, db)
	a = m.M
	de = jd
b6:
	if 0 <= de {
		goto b7
	}
	e = i
	f = q
	g = 2077
	goto a
b5:
	je = m.Env.PyObject_SetAttr(m, i, dc, db)
	a = m.M
	de = je
	goto b6
b7:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[251])))
	dh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[253])))
	jf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(jf)+76))
	if di == 0 {
		goto b8
	}
	jg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, dg)
	a = m.M
	dj = jg
b9:
	if 0 <= dj {
		goto ca
	}
	e = i
	f = q
	g = 2078
	goto a
b8:
	jh = m.Env.PyObject_SetAttr(m, i, dh, dg)
	a = m.M
	dj = jh
	goto b9
ca:
	ji = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jj = m.G26
	jk = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[254])))
	if ji != jj {
		goto cb
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bI&1 == 0 {
		goto cc
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	u = ak
ce:
	js = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jt = m.G26
	if js != jt {
		goto cf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dp&1 == 0 {
		goto cg
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	dt = u
ci:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[255])))
	T = Fn9708(m, dt, jz, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto cj
	}
	Q = i
	R = q
	S = 2079
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if al != 0 {
		u = al
		goto ce
	}
	Q = i
	R = q
	S = 2079
	goto c
ck:
	dn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dl != 0 {
		goto cl
	}
	do = dn
cm:
	jr = m.Env.PyLong_FromLong(m, do|16384)
	a = m.M
	al = jr
	goto j
cb:
	jq = m.Env.PyNumber_Or(m, ak, y)
	a = m.M
	al = jq
	goto j
cc:
	dl = bI & 2
	dm = int32(uint32(bI) >> 3)
	if dm == 1 {
		goto ck
	}
	if dm != 2 {
		goto cn
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	in = mI<<30 | mJ
	if dl != 0 {
		goto co
	}
	io = in
cp:
	jl = m.Env.PyLong_FromLongLong(m, io|16384)
	a = m.M
	al = jl
	goto j
cn:
	jm = m.G26
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+60))
	jp = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, ak, y)
	a = m.M
	al = jp
	goto j
co:
	io = 0 - in
	goto cp
cl:
	do = 0 - dn
	goto cm
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if aY == 0 {
		goto ad
	}
	dt = aY
	goto ci
cf:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[256])))
	jx = m.Env.PyNumber_And(m, u, jw)
	a = m.M
	aY = jx
	goto as
cg:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dp&2 == 0 {
		ds = dr
		goto cq
	}
	ds = 1073741824 - dr
cq:
	ju = m.Env.PyLong_FromLong(m, ds&65535)
	a = m.M
	aY = ju
	goto as
cj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	jA = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[257])))
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(jB)+76))
	if dA == dy {
		goto cr
	}
	jC = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, i, dz, T)
	a = m.M
	dB = jC
cs:
	if dB < 0 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[251])))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[258])))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jE)+76))
	if dI == dE {
		goto ct
	}
	jF = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, i, dH, dG)
	a = m.M
	dJ = jF
cu:
	if 0 <= dJ {
		goto cv
	}
	e = i
	f = q
	g = 2080
	goto a
cr:
	jD = m.Env.PyObject_SetAttr(m, i, dz, T)
	a = m.M
	dB = jD
	goto cs
ct:
	jG = m.Env.PyObject_SetAttr(m, i, dH, dG)
	a = m.M
	dJ = jG
	goto cu
cv:
	jH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[257])))
	jI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if dL == 0 {
		goto cw
	}
	jJ = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, i, dK)
	a = m.M
	s = jJ
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto cy
	}
	Q = i
	R = q
	S = 2081
	goto c
cw:
	jK = m.Env.PyObject_GetAttr(m, i, dK)
	a = m.M
	s = jK
	goto cx
cy:
	jL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jM = m.G26
	jN = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[255])))
	if jL != jM {
		goto cz
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bK&1 == 0 {
		goto cA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dM + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	ao = am
cC:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	jV = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[257])))
	jW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if dV == dT {
		goto cD
	}
	jX = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, i, dU, ao)
	a = m.M
	dW = jX
cE:
	if dW < 0 {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	c = i
	j = q
	goto ab
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	if an == 0 {
		goto ae
	}
	ao = an
	goto cC
cF:
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dN != 0 {
		goto cG
	}
	dQ = dP
cH:
	jU = m.Env.PyLong_FromLong(m, dQ|16)
	a = m.M
	an = jU
	goto k
cz:
	jT = m.Env.PyNumber_InPlaceOr(m, s, am)
	a = m.M
	an = jT
	goto k
cA:
	dN = bK & 2
	dO = int32(uint32(bK) >> 3)
	if dO == 1 {
		goto cF
	}
	if dO != 2 {
		goto cI
	}
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	ip = mK<<30 | mL
	if dN != 0 {
		goto cJ
	}
	iq = ip
cK:
	jO = m.Env.PyLong_FromLongLong(m, iq|16)
	a = m.M
	an = jO
	goto k
cI:
	jP = m.G26
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+60))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, s, am)
	a = m.M
	an = jS
	goto k
cJ:
	iq = 0 - ip
	goto cK
cG:
	dQ = 0 - dP
	goto cH
cD:
	jY = m.Env.PyObject_SetAttr(m, i, dU, ao)
	a = m.M
	dW = jY
	goto cE
bJ:
	j2 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	z = j2
	goto bK
bL:
	d2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d2 < 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	d3 = d2
	goto bM
bN:
	kb = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[259])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if ea == 0 {
		goto cL
	}
	kd = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	A = kd
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	eb = 2089
	if A == 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	kf = m.G11
	if A == kf {
		goto ax
	}
	kg = m.G12
	if A == kg {
		goto ax
	}
	kh = m.G5
	if A != kh {
		goto cN
	}
ax:
	ki = m.G11
	ed = base.B2i32(A == ki)
cO:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	if ed == 0 {
		goto cP
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kk
	kl = m.G38
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	aq = Fn9476(m, km, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		goto cQ
	}
	ae = c
	af = j
	ag = 2090
	goto d
bO:
	bL = 0
	Fn9517(m, ap, bL, bL, bL)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2086
	goto a
cL:
	ke = m.Env.PyObject_GetAttr(m, d, d9)
	a = m.M
	A = ke
	goto cM
cN:
	ec = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ec < 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	ed = ec
	goto cO
cP:
	kn = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[261])))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ek == 0 {
		goto cR
	}
	kp = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, d, ej)
	a = m.M
	U = kp
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	B = 2094
	if U == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	kr = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(U)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[262])))
	V = m.Env.X_PyType_Lookup(m, el, em)
	a = m.M
	if V == 0 {
		goto cT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(V)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ks)+136))
	if en != 0 {
		goto cU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		o = V
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eo + 1
	o = V
aA:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	kt = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[263])))
	W = m.Env.X_PyType_Lookup(m, er, es)
	a = m.M
	if W == eq {
		goto cV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if et != 0 {
		goto cW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		K = W
		bP = bN
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eu + 1
	K = W
	bP = bN
aB:
	kv = m.G28
	if bP == kv {
		goto cX
	}
	aF = K
	ez = 0
	eA = b + 68
	eB = -2147483648
cY:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	kw = Fn9476(m, aF, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kw
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == eC {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aE:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bS = kx
cZ:
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	if X == 0 {
		goto c0
	}
	ky = m.G5
	if X != ky {
		goto c1
	}
c0:
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eL != 0 {
		bS = eL
		goto cZ
	}
	bT = 0
	a3 = bT
	F = bT
	G = bT
c2:
	kA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[264])))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eP == 0 {
		goto c3
	}
	kC = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	v = kC
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	eQ = 2095
	if v == 0 {
		a7 = eQ
		goto l
	}
	kE = m.G11
	if v == kE {
		goto aF
	}
	kF = m.G12
	if v == kF {
		goto aF
	}
	kG = m.G5
	if v != kG {
		goto c5
	}
aF:
	kH = m.G11
	eT = base.B2i32(v == kH)
c6:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eW
	if eT == eW {
		goto aH
	}
	kI = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[246])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eY == 0 {
		goto c7
	}
	kK = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	p = kK
c8:
	bV = 2096
	eZ = 0
	if p != 0 {
		goto c9
	}
	k = eZ
	l = 0
	n = bV
b:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hb
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == hb {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	ac = l
	I = k
	ad = n
g:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = he
	if I == he {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	if ac == hh {
		bb = ad
		goto C
	}
	a9 = ac
	ba = ad
da:
	hi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hi {
		bb = ba
		goto C
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hj
	if hj != 0 {
		bb = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bb = ba
C:
	hk = m.G1
	Fn9467(m, hk+26146, bb, hk+2593)
	a = m.M
	Fn9468(m, a2, b+100, b+108, b+104)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aw == 0 {
		goto D
	}
	mp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mp)+64))
	if hl != 0 {
		goto db
	}
	mq = m.Env.PyObject_Call(m, o, aw, int32(0))
	a = m.M
	C = mq
aI:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	hp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	if C == 0 {
		goto D
	}
	mx = m.G11
	if C == mx {
		goto aL
	}
	my = m.G12
	if C == my {
		goto aL
	}
	mz = m.G5
	if C != mz {
		goto dc
	}
aL:
	mA = m.G11
	b8 = base.B2i32(C == mA)
dd:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto aM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	if b8 < 0 {
		goto D
	}
	if b8 != 0 {
		goto de
	}
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, mC, at, au, av)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
D:
	ht = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = a3
	if bc == 0 {
		goto E
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hu {
		goto E
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hv
	if hv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto F
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if F == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hy {
		e = c
		f = j
		g = B
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hz
	if hz != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cQ:
	bM = 0
	Fn9517(m, aq, bM, bM, bM)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		goto aN
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2090
	goto a
cR:
	kq = m.Env.PyObject_GetAttr(m, d, ej)
	a = m.M
	U = kq
	goto cS
e:
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		ax = hR
		ay = c
		az = j
		goto T
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = hS + 1
	ax = hT
	ay = c
	az = j
	goto T
aO:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto e
l:
	ha = 0
	k = ha
	l = ha
	n = a7
	goto b
aP:
	fF = 0
	fG = Fn9641(m, H, aJ)
	a = m.M
	if fF <= fG {
		goto df
	}
	k = H
	l = fF
	n = fv
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ac = aH
	I = fD
	ad = fE
	goto g
aR:
	fD = H
	fE = 2098
	goto aQ
cT:
	ld = m.G4
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	m.Env.PyErr_SetObject(m, le, em)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cU:
	ep = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, V, U, el)
	a = m.M
	if ep == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	o = ep
	goto aA
z:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		e = c
		f = j
		g = B
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, es)
	a = m.M
	goto z
cW:
	bO = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, W, U, er)
	a = m.M
	if bO == 0 {
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	K = bO
	bP = ku
	goto aB
cX:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
dg:
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ew {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ew + 1
dh:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	aF = bQ
	ez = aZ
	eA = b + 64
	eB = 1
	goto cY
c1:
	eM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eM + 1
di:
	bU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
dj:
	kz = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	a3 = X
	F = kz
	G = bU
	goto c2
c3:
	kD = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	v = kD
	goto c4
c5:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eS < eR {
		k = v
		l = eR
		n = eQ
		goto b
	}
	eT = eS
	goto c6
dk:
	fz = *(*int32)(unsafe.Add(a, uint32(p)))
	if fz < 1073741824 {
		goto dl
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	a9 = p
	ba = 2096
	goto da
aH:
	kS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[246])))
	kT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fe == 0 {
		goto dm
	}
	kU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	w = kU
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ff = 2097
	aH = 0
	if w != 0 {
		goto do
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fg
	ac = aH
	I = fg
	ad = ff
	goto g
c7:
	kL = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	p = kL
	goto c8
c9:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e0 + 1
dp:
	kM = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[265])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if e2 == 0 {
		goto dq
	}
	kO = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	Y = kO
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, kR, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto aU
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto aV
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	fa = 0
	if aG == fa {
		k = e7
		l = fa
		n = bV
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		goto aW
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto aH
dq:
	kP = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	Y = kP
	goto dr
dm:
	kV = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	w = kV
	goto dn
do:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
ds:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	L = m.Env.PyObject_VectorcallMethod(m, kX, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fi {
		goto G
	}
	bX = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		fk = bX
		goto dt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto G
	}
	fk = fj
dt:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	if L == fm {
		fD = bW
		fE = ff
		goto aQ
	}
	kY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[268])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kZ)+76))
	if fo == 0 {
		goto du
	}
	k0 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, L)
	a = m.M
	fp = k0
dv:
	fq = 0
	if fq <= fp {
		goto dw
	}
	k = L
	l = fq
	n = 2097
	goto b
du:
	k1 = m.Env.PyObject_SetAttr(m, c, fn, L)
	a = m.M
	fp = k1
	goto dv
dw:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aX
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	k2 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[269])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fu == 0 {
		goto dx
	}
	k4 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c, ft)
	a = m.M
	H = k4
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	fv = 2098
	if H == 0 {
		a7 = fv
		goto l
	}
	fw = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[241])))
	bY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[270])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, k6, bY, k7)
	a = m.M
	if aI == 0 {
		goto dz
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fx {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
	goto aP
dx:
	k5 = m.Env.PyObject_GetAttr(m, c, ft)
	a = m.M
	H = k5
	goto dy
dz:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aY
	}
	k8 = m.G15
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fy, k9)
	a = m.M
	if la != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aR
aY:
	bZ = Fn9486(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bZ != 0 {
		aJ = bZ
		goto aP
	}
	goto aR
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dl:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fA
	if fA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
dC:
	k = eZ
	l = p
	n = bV
	goto b
df:
	fH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fL
	if fG == fL {
		goto m
	}
	lf = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[271])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if fN == 0 {
		goto dD
	}
	lh = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	Z = lh
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z != 0 {
		goto dF
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	ac = aH
	I = fO
	ad = 2100
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f4 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f5 = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, lt, b+64, int32(-2147483646), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if a4 != 0 {
		goto dH
	}
	k = f5
	l = 0
	n = 2102
	goto b
dD:
	li = m.Env.PyObject_GetAttr(m, c, fM)
	a = m.M
	Z = li
	goto dE
dF:
	fP = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[241])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[273])))
	lk = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, lj, b1, lk)
	a = m.M
	if aK == 0 {
		goto dI
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	ar = aK
dK:
	fS = 2100
	aa = Fn9709(m, Z, ar, 1)
	a = m.M
	if aa != 0 {
		goto dL
	}
	k = ar
	l = 0
	n = fS
	goto b
dI:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a2
	}
	ll = m.G15
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fR, lm)
	a = m.M
	if ln != 0 {
		goto dM
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	k = b2
	l = b2
	n = 2100
	goto b
a2:
	b3 = Fn9486(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	if b3 != 0 {
		ar = b3
		goto dK
	}
	a7 = 2100
	goto l
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
dL:
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fV {
		goto a4
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fW
	if fW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a4:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	lo = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[271])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lp)+76))
	if fZ == fX {
		goto dN
	}
	lq = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aa)
	a = m.M
	f0 = lq
dO:
	f1 = 0
	if f0 < f1 {
		k = f1
		l = aa
		n = fS
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto m
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto m
dN:
	lr = m.Env.PyObject_SetAttr(m, c, fY, aa)
	a = m.M
	f0 = lr
	goto dO
dH:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a5
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a5:
	lu = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[274])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lv)+76))
	if gb == 0 {
		goto dP
	}
	lw = m.G11
	lx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, d, ga, lw)
	a = m.M
	gc = lx
dQ:
	aL = 0
	if aL <= gc {
		goto dR
	}
	k = aL
	l = 0
	n = 2103
	goto b
dP:
	ly = m.G11
	lz = m.Env.PyObject_SetAttr(m, d, ga, ly)
	a = m.M
	gc = lz
	goto dQ
dR:
	lA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[275])))
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if ge == 0 {
		goto dS
	}
	lC = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, d, gd)
	a = m.M
	r = lC
dT:
	b4 = 2105
	if r != 0 {
		goto dU
	}
	k = aL
	l = 0
	n = b4
	goto b
dS:
	lD = m.Env.PyObject_GetAttr(m, d, gd)
	a = m.M
	r = lD
	goto dT
dU:
	lE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lF = m.G20
	if lE != lF {
		goto dV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gf <= a5 {
		goto a6
	}
	if a5 <= gf>>1 {
		goto a6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a5 + 1
	lG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(lG+a5<<2))) = c
n:
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gj {
		goto a7
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gk
	if gk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a7:
	lK = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[276])))
	lL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gm == 0 {
		goto dX
	}
	lM = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, d, gl)
	a = m.M
	N = lM
dY:
	b5 = 2106
	if N != 0 {
		goto dZ
	}
	k = aL
	l = 0
	n = b5
	goto b
dV:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	a6 = m.Env.PyObject_VectorcallMethod(m, lJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if a6 != 0 {
		goto d0
	}
	k = 0
	l = r
	n = b4
	goto b
a6:
	lH = m.Env.PyList_Append(m, r, c)
	a = m.M
	if 0 <= lH {
		goto n
	}
	k = 0
	l = r
	n = b4
	goto b
d0:
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto n
dX:
	lN = m.Env.PyObject_GetAttr(m, d, gl)
	a = m.M
	N = lN
	goto dY
dZ:
	lO = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[278])))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gp == 0 {
		goto d1
	}
	lQ = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	O = lQ
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		k = aL
		l = N
		n = b5
		goto b
	}
	lS = m.Env.PyObject_SetItem(m, N, O, c)
	a = m.M
	if 0 <= lS {
		goto d3
	}
	k = O
	l = N
	n = b5
	goto b
d1:
	lR = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	O = lR
	goto d2
d3:
	gq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gq {
		goto a8
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gr
	if gr != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	gs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gs {
		goto a9
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gt
	if gt != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gu
	lT = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[246])))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gw == gu {
		goto d4
	}
	lV = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, d, gv)
	a = m.M
	t = lV
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto d6
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gx
	ac = aH
	I = gx
	ad = 2107
	goto g
d4:
	lW = m.Env.PyObject_GetAttr(m, d, gv)
	a = m.M
	t = lW
	goto d5
d6:
	gy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gy {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gy + 1
d7:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gz + 1
d8:
	lX = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lX
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gA = 0
	as = m.Env.PyObject_VectorcallMethod(m, lZ, b+64, int32(-2147483646), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto ba
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if as == 0 {
		k = gA
		l = t
		n = 2107
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aM = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto bb
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	gF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gF {
		goto bc
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gG
	if gG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aM == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		ac = aH
		I = gH
		ad = 2107
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gK {
		goto be
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gL
	if gL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gM
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[246])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == gM {
		goto d9
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, d, gN)
	a = m.M
	x = l8
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	b6 = 2108
	if x == 0 {
		a7 = b6
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
eb:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	P = m.Env.PyObject_VectorcallMethod(m, mb, b+64, int32(-2147483647), gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if gR < 1073741824 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gV
	if P != 0 {
		goto ed
	}
	k = 0
	l = gV
	n = b6
	goto b
d9:
	l9 = m.Env.PyObject_GetAttr(m, d, gN)
	a = m.M
	x = l9
	goto ea
ec:
	b7 = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 == 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gT = b7
ef:
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto H
ee:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gS {
		goto H
	}
	gT = gS
	goto ef
ed:
	mc = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[265])))
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if gX == 0 {
		goto eg
	}
	me = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, d, gW, P)
	a = m.M
	gY = me
eh:
	gZ = 0
	if gY < gZ {
		k = P
		l = gZ
		n = b6
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto bf
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g1
	if g1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g2
	Fn9445(m, G)
	a = m.M
	Fn9445(m, a3)
	a = m.M
	Fn9445(m, F)
	a = m.M
	mg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[281])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if g4 != 0 {
		goto ei
	}
	mi = m.Env.PyObject_Call(m, o, g3, int32(0))
	a = m.M
	ab = mi
I:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g6 {
		goto bg
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g7
	if g7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bg:
	if ab == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g8 {
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9
	if g9 != 0 {
		goto e
	}
	hQ = ab
	goto aO
eg:
	mf = m.Env.PyObject_SetAttr(m, d, gW, P)
	a = m.M
	gY = mf
	goto eh
ei:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+9520)
	a = m.M
	if mk != 0 {
		ab = g2
		goto I
	}
	g5 = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, o, g3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g5 != 0 {
		ab = g5
		goto I
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto ej
	}
	mm = m.G1
	mn = m.G16
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+36487)
	a = m.M
ej:
	ab = 0
	goto I
de:
	if at == 0 {
		goto J
	}
	hA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hA {
		goto J
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hB
	if hB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hC
	if au == hC {
		goto K
	}
	hD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hD {
		goto K
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hE
	if hE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	if av == hF {
		goto L
	}
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto L
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	hI = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = a3
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	if bd == hJ {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto M
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hO {
		goto e
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hP
	if hP != 0 {
		goto e
	}
	hQ = F
	goto aO
db:
	mr = m.G1
	ms = m.Env.Py_EnterRecursiveCall(m, mr+9520)
	a = m.M
	if ms != 0 {
		goto bh
	}
	hm = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, o, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hm != 0 {
		C = hm
		goto aI
	}
	mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if mt != 0 {
		goto bh
	}
	mu = m.G1
	mv = m.G16
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	m.Env.PyErr_SetString(m, mw, mu+36487)
	a = m.M
bh:
	C = 0
	goto aI
dc:
	mB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b8 = mB
	goto dd
}
