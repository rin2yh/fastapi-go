//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn1151(m *base.Module, l0 int32) int32 {
	a := m.M
	var dh, j8, b, di, dj, j9, b5, ka, aN, dk, dl, kb, kc, kd, dm, b6 int32
	var ab, ke, kf, br, b7, dn, do, dp, dq, aO, at, dr, ds, dt, c, du int32
	var dv, dw, dx, dy, b8, aP, kg, kh, ki, kj, dz, dA, dB, kk, dC, kl int32
	var dD, km, kn, q, aQ, am, dE, ko, b9, kp, aR, dF, dG, kq, kr, ks int32
	var dH, O, kt, dI, ku, dJ, kv, kw, F, dK, dL, kx, ky, bs, ca, dM int32
	var dN, dO, dP, dQ, au, aS, dR, kz, kA, G, dS, dT, dU, dV, cb, kB int32
	var kC, dW, bt, dX, kD, dY, kE, kF, kG, cc, bu, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aT, ac, kH, cd, an, kI, d7, ce, d8, cf, d9, kJ, ao int32
	var r, s, ea, eb, kK, cg, kL, aU, ec, ed, kM, kN, kO, ch, ci, cj int32
	var ad, kP, kQ, bv, bw, ee, ef, eg, eh, aV, ei, av, ej, j, ek, el int32
	var bx, em, en, eo, kR, kS, ep, eq, by, er, kT, es, bz, et, eu, aW int32
	var kU, kV, kW, kX, ck, ev, ew, kY, kZ, k0, cl, aX, ex, aY, ey, cm int32
	var cn, ez, eA, eB, t, eC, eD, co, k1, cp, ae, aZ, eE, eF, eG, eH int32
	var k2, eI, eJ, k3, k4, k5, k6, k7, eK, eL, k, af, eM, eN, k8, k9 int32
	var eO, bA, eP, la, eQ, lb, lc, ld, cq, bB, eR, eS, le, eT, lf, eU int32
	var lg, lh, z, bC, eV, cr, li, lj, A, eW, cs, eX, eY, eZ, e0, e1 int32
	var lk, ll, ap, e2, ct, e3, e4, e5, cu, lm, e6, ln, e7, lo, lp, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, a0, a1, cv, B, C int32
	var bD, fk, fl, fm, fn, bE, fo, fp, fq, fr, ag, cw, fs, aw, ft, ax int32
	var fu, P, g, fv, lq, cx, lr, a2, fw, fx, ls, lt, lu, fy, Q, lv int32
	var fz, lw, fA, lx, ly, h, fB, fC, fD, lz, lA, lB, lC, fE, lD, fF int32
	var cy, fG, cz, cA, fH, fI, cB, fJ, lE, a3, fK, cC, cD, fL, lF, fM int32
	var cE, ay, lG, lH, lI, bF, cF, fN, cG, fO, lJ, fP, cH, fQ, lK, fR int32
	var a4, cI, lL, bG, fS, fT, lM, lN, bH, fU, fV, fW, fX, fY, fZ, ah int32
	var cJ, f0, lO, f1, lP, lQ, i, f2, lR, cK, lS, a5, f3, f4, lT, lU int32
	var lV, f5, R, lW, f6, lX, f7, lY, lZ, D, f8, f9, l1, az, ga, l2 int32
	var l3, cL, ai, gb, gc, gd, ge, l4, l5, gf, l6, l7, l8, l9, ma, mb int32
	var cM, cN, gg, gh, gi, gj, gk, aA, a6, gl, H, gm, gn, gp, gq, gr int32
	var gs, mc, md, gt, bI, gu, me, gv, mf, mg, mh, gw, bJ, gx, gy, gz int32
	var gA, gB, gC, gD, bK, gE, gF, gG, bL, gH, gI, gJ, bM, gK, gL, gM int32
	var bN, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, I, n, mi, mj int32
	var mk, ml, gY, gZ, cO, g0, d, o, mm, mn, mo, mp, g1, g2, g3, mq int32
	var g4, mr, g5, ms, mt, cP, a7, aq, g6, g7, mu, cQ, mv, a8, g8, g9 int32
	var mw, mx, my, ha, S, mz, hb, mA, hc, mB, mC, T, hd, he, hf, mD int32
	var mE, bO, cR, hg, hh, hi, hj, hk, a9, hl, hm, mF, mG, mH, bP, hn int32
	var ho, hp, hq, U, J, mI, mJ, hr, bQ, hs, mK, ht, mL, mM, mN, cS int32
	var bR, hu, hv, hw, hx, hy, hz, aB, aC, bS, hA, mO, cT, mP, ba, hB int32
	var hC, mQ, mR, mS, hD, cU, bb, bT, hE, hF, hG, hH, hI, hJ, hK, mT int32
	var cV, mU, bc, hL, hM, mV, mW, mX, hN, K, cW, cX, cY, hO, mY, mZ int32
	var m0, bU, cZ, hP, hQ, hR, hS, hT, hU, bd, hV, m1, m2, m3, bV, hW int32
	var hX, c0, hY, hZ, h0, h1, c1, V, m4, m5, h2, bW, h3, m6, h4, m7 int32
	var m8, m9, h5, bX, h6, h7, h8, h9, ia, ib, ic, id, ie, na, nb, nc int32
	var nd, ne, ig, nf, ng, c2, ih, ii, ij, nh, c3, ni, be, ik, il, nj int32
	var nk, nl, im, c4, in, io, aj, nm, nn, bY, c5, ip, iq, ir, is, it int32
	var bf, aD, iu, l, iv, iw, ix, iy, bg, ak, iz, no, np, iA, iB, bh int32
	var iC, nq, iD, c6, iE, iF, bi, nr, ns, nt, nu, c7, iG, iH, nv, nw int32
	var nx, bj, iI, c8, iJ, iK, iL, c9, bk, bl, iM, u, iN, iO, da, ny int32
	var db, aE, bm, iP, iQ, iR, dc, nz, iS, iT, nA, nB, nC, iU, nD, nE int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, p, bn, W, i5, i6, i7 int32
	var i8, i9, nF, nG, ja, bZ, jb, nH, jc, nI, nJ, nK, jd, b0, je, jf int32
	var jg, jh, dd, e, f, ji, jj, jk, jl, jm, jn, de, jo, df, dg, jp int32
	var jq, jr, js, jt, aF, aG, aH, aI, aJ, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b1, jC, jD, jE, jF, jG, jH, ar, as, jI, jJ, jK, jL, jM, jN int32
	var L, v, w, E, x, N, X, y, b2, jO, jP, jQ, jR, b3, jS, jT int32
	var jU, jV, b4, jW, jX, jY, jZ, j0, j1, j2, nL, aK, aL, bo, bp, aM int32
	var j3, Y, Z, aa, j4, j5, al, bq, j6, j7 int32
	_, _, _, _, _, _, _, _, _ = kX, k0, k5, lN, l9, ne, nu, nx, nC
	dh = 0
	j8 = m.G0
	b = j8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bA:
	dj = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[0])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	ka = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b5, ka)
	a = m.M
	if aN == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = aN
bD:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kf = m.G32
	if ke == kf {
		goto bE
	}
	aO = ab
	at = 0
	dr = -2147483648
	ds = b + 124
bF:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	c = Fn772(m, aO, ds, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if at == dt {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	if c != 0 {
		goto bG
	}
	b8 = dy
al:
	aP = 0
	L = l0
	v = aP
	w = b8
	E = aP
	x = aP
	N = aP
	X = 2794
	y = aP
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == 0 {
		goto v
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jO {
		goto v
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jP
	if jP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 == 0 {
		goto z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jW {
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jX
	if jX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jY {
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	if jZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	j2 = m.G1
	Fn780(m, j2+44007, X, j2+2244)
	a = m.M
	if E != 0 {
		goto bH
	}
	Y = L
	Z = 0
	aa = N
g:
	if aa == 0 {
		al = Y
		bq = Z
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		al = Y
		bq = Z
		goto l
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		al = Y
		bq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	al = Y
	bq = Z
l:
	if al == 0 {
		goto C
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto C
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	m.G0 = b + 144
	return bq
m:
	if 1073741823 < bo {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	j3 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3
	if j3 != 0 {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kg = m.G26
	if l0 == kg {
		goto am
	}
	kh = m.G14
	if l0 == kh {
		goto am
	}
	ki = m.G5
	if l0 != ki {
		goto bI
	}
am:
	kj = m.G26
	dB = base.B2i32(l0 == kj)
bJ:
	if dB != 0 {
		goto bK
	}
	kk = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[2])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dD == 0 {
		goto bL
	}
	km = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	q = km
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	aQ = 0
	am = 2796
	if q == aQ {
		ar = aQ
		as = am
		goto d
	}
	dE = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[0])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[3])))
	kp = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ko, b9, kp)
	a = m.M
	if aR == 0 {
		goto bN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		O = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF + 1
	O = aR
an:
	kt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[4])))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if dJ == 0 {
		goto bO
	}
	kv = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	F = kv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	if F != 0 {
		goto bQ
	}
	jJ = O
	jK = aQ
	jL = am
	jM = 0
bR:
	jN = 0
	L = l0
	v = jJ
	w = jK
	E = c
	x = jN
	N = jN
	X = jL
	y = jM
	goto b
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ao
	}
	kb = m.G20
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dl, kc)
	a = m.M
	if kd != 0 {
		goto bS
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	b8 = dm
	goto al
ao:
	b6 = Fn783(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if b6 != 0 {
		ab = b6
		goto bD
	}
	b8 = 0
	goto al
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bE:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dn + 1
bT:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	aO = br
	at = b7
	dr = 1
	ds = b + 120
	goto bF
d:
	jI = 0
	jJ = jI
	jK = ar
	jL = as
	jM = jI
	goto bR
bI:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bJ
	}
	ar = dz
	as = 2795
	goto d
bK:
	aT = b + 124
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cd = kH
bV:
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto bW
	}
	kI = m.G5
	if an != kI {
		goto bX
	}
bW:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d7 != 0 {
		cd = d7
		goto bV
	}
	ce = 0
	ao = ce
	r = ce
	s = ce
bY:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[0])))
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[5])))
	kL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cg, kL)
	a = m.M
	if aU == ea {
		goto bZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ad = aU
b1:
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kQ = m.G32
	if kP == kQ {
		goto b2
	}
	aV = ad
	ei = -2147483647
	av = 0
	ej = aT
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	j = Fn772(m, aV, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if av == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	if j == 0 {
		cl = bx
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G13
	if eo == kR {
		goto b4
	}
	kS = m.G11
	if eo != kS {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != 2 {
		aW = ep
		goto ar
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		es = eq
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = kT
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = et + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	cm = by
	cn = bz
as:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = cm
	af = cn
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eM {
		goto au
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	if eN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = m.G11
	if k8 != k9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eO <= bA {
		goto av
	}
	if bA <= eO>>1 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bA<<2))) = k
n:
	le = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[6])))
	lf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eU == 0 {
		goto ca
	}
	lg = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, k, eT)
	a = m.M
	z = lg
cb:
	bC = 2806
	if z != 0 {
		goto cc
	}
	a0 = 0
	a1 = bC
o:
	cv = 0
	ju = cv
	jv = a0
	jw = cv
	jx = k
	jy = a1
	jz = cv
	jA = af
cd:
	jB = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ao
	if b1 == 0 {
		goto G
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jC {
		goto G
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jD
	if jD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jE {
		goto H
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jF
	if jF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto I
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	L = jA
	v = ju
	w = jv
	E = c
	x = jw
	N = jx
	X = jy
	y = jz
	goto b
bL:
	kn = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	q = kn
	goto bM
bN:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ce
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, dG, kr)
	a = m.M
	if ks == 0 {
		ar = aQ
		as = am
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dH = Fn783(m, b9)
	a = m.M
	if dH == 0 {
		ar = aQ
		as = am
		goto d
	}
	O = dH
	goto an
bO:
	kw = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	F = kw
	goto bP
bQ:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ky = m.G32
	if kx == ky {
		goto cf
	}
	dQ = b + 124
	au = 0
	aS = F
	dR = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kA
	G = Fn772(m, aS, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if au == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	if G == cb {
		ar = cb
		as = am
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G11
	if kB != kC {
		goto ch
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dW <= bt {
		goto ay
	}
	if bt <= dW>>1 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + 1
	kD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(kD+bt<<2))) = G
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= 1073741823 {
		goto cj
	}
	al = l0
	bq = c
	goto l
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
ck:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dN + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	dQ = b + 120
	au = ca
	aS = bs
	dR = 2
	goto cg
ch:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, kG, b+120, int32(-2147483646), cc)
	a = m.M
	if bu == cc {
		ar = cc
		as = am
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto p
ay:
	dY = 0
	kE = m.Env.PyList_Append(m, q, G)
	a = m.M
	if kE < dY {
		ar = dY
		as = am
		goto d
	}
	goto p
cj:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aK = l0
	aL = c
	bo = d6
	bp = c
	aM = 0
	goto m
bX:
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d8 + 1
cm:
	cf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cn:
	kJ = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	r = cf
	s = kJ
	goto bY
f:
	ju = aF
	jv = aG
	jw = aH
	jx = 0
	jy = aI
	jz = aJ
	jA = l0
	goto cd
aC:
	aF = jq
	aG = jr
	aH = 0
	aI = js
	aJ = jt
	goto f
K:
	jp = 0
	jq = jp
	jr = df
	js = dg
	jt = jp
	goto aC
aD:
	df = 0
	dg = 2801
	goto K
L:
	jo = 0
	aF = jo
	aG = de
	aH = i
	aI = 2802
	aJ = jo
	goto f
e:
	mi = m.G26
	if n == mi {
		goto aE
	}
	mj = m.G14
	if n == mj {
		goto aE
	}
	mk = m.G5
	if n != mk {
		goto co
	}
aE:
	ml = m.G26
	g0 = base.B2i32(n == ml)
cp:
	if g0 == 0 {
		goto cq
	}
	d = n
	o = I
h:
	mm = m.G26
	if d == mm {
		goto aF
	}
	mn = m.G14
	if d == mn {
		goto aF
	}
	mo = m.G5
	if d != mo {
		goto cr
	}
aF:
	mp = m.G26
	g3 = base.B2i32(d == mp)
cs:
	if g3 == 0 {
		goto ct
	}
	mq = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[2])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if g5 == 0 {
		goto cu
	}
	ms = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	cP = ms
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	a7 = 0
	aq = 2810
	if cP == a7 {
		e = a7
		f = aq
		goto a
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g6
	g7 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[0])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[3])))
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cQ, mv)
	a = m.M
	if a8 == g6 {
		goto cw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g8 {
		S = a8
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g8 + 1
	S = a8
aG:
	mz = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[9])))
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if hc == 0 {
		goto cx
	}
	mB = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	T = mB
cy:
	if T != 0 {
		goto cz
	}
	hd = 0
	L = d
	v = S
	w = a7
	E = c
	x = hd
	N = o
	X = aq
	y = hd
	goto b
aH:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = gW
	n = gX
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD == 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fk {
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fl
	if fl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if C == 0 {
		goto P
	}
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		goto P
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ag != 0 {
		goto cA
	}
	fs = 0
	P = fs
	g = fs
Q:
	fv = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[0])))
	cx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[3])))
	lr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cx, lr)
	a = m.M
	if a2 == 0 {
		goto cB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		Q = a2
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw + 1
	Q = a2
aI:
	lv = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[10])))
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fA == 0 {
		goto cC
	}
	lx = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, Q, fz)
	a = m.M
	h = lx
cD:
	if h != 0 {
		goto cE
	}
	fB = 0
	jq = Q
	jr = fB
	js = 2801
	jt = fB
	goto aC
bZ:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aJ
	}
	kM = m.G20
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, ed, kN)
	a = m.M
	if kO != 0 {
		goto cF
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
	goto c
aJ:
	ci = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = 0
	if ci == cj {
		B = cj
		C = cj
		goto c
	}
	ad = ci
	goto b1
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ee {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee + 1
cG:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	aV = bw
	ei = 2
	av = bv
	ej = b + 120
	goto b3
b5:
	eB = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == eB {
		B = eB
		C = bx
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	k1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	ae = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ae == co {
		eE = co
		goto cI
	}
	aZ = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		goto cJ
	}
	eE = 1
cI:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	eH = 0
	k2 = Fn1035(m)
	a = m.M
	if k2 != 0 {
		B = eH
		C = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eI = m.G1
	if ae != 0 {
		goto cK
	}
	eJ = 29060
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI + eJ
	k3 = m.G34
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, eI+55889, b+112)
	a = m.M
	B = eH
	C = ae
	goto c
cM:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
cN:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		cm = aX
		cn = aY
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey + 1
	cm = aX
	cn = aY
	goto as
E:
	B = 0
	C = cl
	goto c
ar:
	if aW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	kU = m.G1
	kV = m.G34
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+106887, b+80)
	a = m.M
	B = 0
	C = bx
	goto c
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eu == 2 {
		goto cM
	}
	aW = eu
	goto ar
cO:
	ck = 0
	if aW < ck {
		cl = ck
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	ev = m.G1
	if aW == 1 {
		goto cP
	}
	ew = 29060
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev + ew
	kY = m.G34
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, ev+55889, b+96)
	a = m.M
	cl = ck
	goto E
cP:
	ew = 107423
	goto cQ
cJ:
	k6 = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k7 = Fn1038(m, k6, 2)
	a = m.M
	if 0 <= k7 {
		goto cR
	}
	B = t
	C = ae
	goto c
cK:
	eJ = 107423
	goto cL
cR:
	eK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eK {
		k = ae
		af = aZ
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eL
	if eL != 0 {
		k = ae
		af = aZ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = ae
	af = aZ
	goto F
aN:
	a0 = fj
	a1 = 2805
	goto o
b8:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cq = 0
	bB = m.Env.PyObject_VectorcallMethod(m, ld, b+120, int32(-2147483646), cq)
	a = m.M
	if bB == cq {
		fj = cq
		goto aN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto n
av:
	eQ = 0
	lb = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eQ <= lb {
		goto n
	}
	fj = eQ
	goto aN
ca:
	lh = m.Env.PyObject_GetAttr(m, k, eT)
	a = m.M
	z = lh
	goto cb
cc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eV + 1
cS:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	A = m.Env.PyObject_VectorcallMethod(m, lj, b+120, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto R
	}
	cs = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		eY = cs
		goto cT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
cT:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if A == 0 {
		a0 = cr
		a1 = bC
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e0 + 1
cU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ap = m.Env.PyObject_VectorcallMethod(m, ll, b+120, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e2 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
S:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if ap == cu {
		a0 = cu
		a1 = bC
		goto o
	}
	lm = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[13])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if e7 == 0 {
		goto cW
	}
	lo = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, c, e6, ap)
	a = m.M
	e8 = lo
cX:
	e9 = 0
	if e8 < e9 {
		a0 = e9
		a1 = bC
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if r == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	if s == 0 {
		I = k
		n = af
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		I = k
		n = af
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi == 0 {
		gW = k
		gX = af
		goto aH
	}
	I = k
	n = af
	goto e
cV:
	ct = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e4 = ct
cZ:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto S
cY:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3
	goto cZ
cW:
	lp = m.Env.PyObject_SetAttr(m, c, e6, ap)
	a = m.M
	e8 = lp
	goto cX
cA:
	aw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax == 0 {
		P = 0
		g = aw
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fu {
		P = ax
		g = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu + 1
	P = ax
	g = aw
	goto Q
cB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c1
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fx, lt)
	a = m.M
	if lu == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fy = Fn783(m, cx)
	a = m.M
	if fy == 0 {
		goto aD
	}
	Q = fy
	goto aI
cC:
	ly = m.Env.PyObject_GetAttr(m, Q, fz)
	a = m.M
	h = ly
	goto cD
cE:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	if g == h {
		bG = 1
		goto V
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto W
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lB&64 == 0 {
		goto W
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lC)+84))
	if -1 < fE {
		goto aQ
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lD&64 == 0 {
		goto aQ
	}
	fF = 1
	if g == h {
		a3 = fF
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto c2
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fG {
		goto c3
	}
	fK = 0
c4:
	bG = fK
V:
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if ag == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if lM == P {
		goto aS
	}
	lN = m.Env.PyException_SetTraceback(m, ag, P)
	a = m.M
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ag
	if bH == 0 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if P == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	if bG != 0 {
		goto c5
	}
	df = ah
	dg = 2800
	goto K
W:
	lL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bG = lL
	goto V
aQ:
	if fE&67108864 == 0 {
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
aT:
	bG = cI
	goto V
i:
	fK = a3
	goto c4
c2:
	cB = g
c7:
	if cB == 0 {
		goto c8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fJ != h {
		cB = fJ
		goto c7
	}
	a3 = fF
	goto i
c3:
	cz = cy + 16
	cA = fG + -1
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	fI = base.B2i32(fH == h)
	if fH == h {
		a3 = fI
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	a3 = fI
	goto i
c8:
	lE = m.G23
	a3 = base.B2i32(h == lE)
	goto i
c6:
	cD = h + 16
	fL = cC
da:
	lF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g == lF {
		goto db
	}
	fM = fL + -1
	if fM != 0 {
		cD = cD + 4
		fL = fM
		goto da
	}
	cE = 0
dc:
	ay = *(*int32)(unsafe.Add(a, uint32(h+16+cE<<2)))
	lG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if -1 < lH {
		goto j
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lI&64 == 0 {
		goto j
	}
	bF = 1
	if g == ay {
		a4 = bF
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cF == 0 {
		goto dd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fN < 1 {
		goto j
	}
	cG = cF + 16
	fO = fN
de:
	lJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lJ == ay {
		a4 = bF
		goto k
	}
	fP = fO + -1
	if fP == 0 {
		goto j
	}
	cG = cG + 4
	fO = fP
	goto de
db:
	cI = 1
	goto aT
k:
	cI = a4
	goto aT
df:
	a4 = 0
	goto k
j:
	fR = cE + 1
	if fR != cC {
		cE = fR
		goto dc
	}
	goto df
dd:
	cH = g
dg:
	if cH == 0 {
		goto dh
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if fQ != ay {
		cH = fQ
		goto dg
	}
	a4 = bF
	goto k
dh:
	lK = m.G23
	if ay == lK {
		a4 = bF
		goto k
	}
	goto j
c5:
	cJ = m.G1
	Fn780(m, cJ+44007, 2800, cJ+2244)
	a = m.M
	Fn941(m, ac, b+140, b+132, b+136)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[2])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if f1 == 0 {
		goto di
	}
	lP = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	i = lP
dj:
	if i != 0 {
		goto dk
	}
	df = ah
	dg = 2802
	goto K
di:
	lQ = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	i = lQ
	goto dj
dk:
	f2 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[0])))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[3])))
	lS = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cK, lS)
	a = m.M
	if a5 == 0 {
		goto dl
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		R = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f3 + 1
	R = a5
aU:
	lW = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[9])))
	lX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if f7 == 0 {
		goto dm
	}
	lY = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, R, f6)
	a = m.M
	D = lY
dn:
	if D != 0 {
		goto do
	}
	aF = 0
	aG = ah
	aH = i
	aI = 2802
	aJ = R
	goto f
dl:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dp
	}
	lT = m.G20
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, f4, lU)
	a = m.M
	if lV == 0 {
		de = ah
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	f5 = Fn783(m, cK)
	a = m.M
	if f5 == 0 {
		de = ah
		goto L
	}
	R = f5
	goto aU
dm:
	lZ = m.Env.PyObject_GetAttr(m, R, f6)
	a = m.M
	D = lZ
	goto dn
do:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	l1 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[14])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ga {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ga + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cL = 0
	ai = m.Env.PyObject_VectorcallMethod(m, l3, b+120, int32(-2147483646), cL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	gd = 2803
	if ai == 0 {
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = 0
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l4 = m.G33
	if ge == l4 {
		goto dr
	}
	l5 = m.G5
	if ai != l5 {
		gf = m.G1
		l6 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
		l7 = m.G16
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
		l9 = m.Env.PyErr_Format(m, l8, gf+28825, b+64)
		a = m.M
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = ai
		goto f
	}
dr:
	ma = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mb = m.G32
	if ma == mb {
		goto ds
	}
	gk = -2147483647
	aA = 0
	a6 = D
	gl = aT
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	H = Fn772(m, a6, gl, gk)
	a = m.M
	if aA == 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto aY
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	if H != 0 {
		goto du
	}
	de = 0
	goto L
ds:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gg {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg + 1
dv:
	gh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gh + 1
dw:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gk = 2
	aA = cN
	a6 = cM
	gl = b + 120
	goto dt
du:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G11
	if mc != md {
		goto dx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gt <= bI {
		goto a0
	}
	if bI <= gt>>1 {
		goto a0
	}
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gu + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(me+bI<<2))) = H
q:
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a2
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto ab
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gG {
		goto ac
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == gJ {
		goto ad
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		goto ad
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = ao
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gN
	if bN == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ae:
	if r == 0 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gS = 0
	if s != 0 {
		goto dz
	}
	I = gS
	n = l0
	goto e
dA:
	gy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto q
a3:
	aF = H
	aG = gx
	aH = i
	aI = 2802
	aJ = 0
	goto f
dx:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	gw = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, mh, b+120, int32(-2147483646), gw)
	a = m.M
	if bJ != 0 {
		goto dA
	}
	gx = gw
	goto a3
a0:
	gv = 0
	mf = m.Env.PyList_Append(m, i, H)
	a = m.M
	if mf < gv {
		gx = gv
		goto a3
	}
	goto q
dz:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(gT <= 1073741823) {
		I = gS
		n = l0
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	gV = 0
	if gU != 0 {
		I = gV
		n = l0
		goto e
	}
	gW = gV
	gX = l0
	goto aH
co:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto cp
	}
	cO = 0
	L = n
	v = cO
	w = gY
	E = c
	x = cO
	N = I
	X = 2807
	y = cO
	goto b
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm <= 1073741823 {
		goto dB
	}
	Y = n
	Z = c
	aa = I
	goto g
a4:
	jl = 0
	L = d
	v = jl
	w = ji
	E = c
	x = jl
	N = o
	X = jj
	y = jk
	goto b
a:
	ji = e
	jj = f
	jk = 0
	goto a4
dC:
	e = bT
	f = 2813
	goto a
cr:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto cs
	}
	e = g1
	f = 2809
	goto a
a5:
	goto dC
a6:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nn = m.G32
	if nm == nn {
		goto dD
	}
	it = -2147483647
	bf = aj
	aD = 0
	iu = aT
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn772(m, bf, iu, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	if aD == 0 {
		goto ag
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iv {
		goto ag
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iw
	if iw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto a7
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	ak = 2816
	if l == bg {
		e = bg
		f = ak
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G13
	if iz == no {
		goto dF
	}
	np = m.G11
	if iz != np {
		goto dG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iA != 2 {
		bi = iA
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		iD = iB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iD = nq
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if iE <= 1073741823 {
		iK = bh
		iL = iE
		c9 = c6
		goto a9
	}
	bk = bh
	bl = c6
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if iM <= 1073741823 {
		goto dI
	}
	p = bk
	bn = b + 136
	W = bl
r:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = i5
	if o == i5 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto ah
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G11
	if nF != nG {
		goto dJ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ja <= bZ {
		goto bc
	}
	if bZ <= ja>>1 {
		goto bc
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bZ + 1
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nH+bZ<<2))) = p
dL:
	d = W
	o = p
	goto h
ct:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in <= 1073741823 {
		goto dM
	}
	Y = d
	Z = c
	aa = o
	goto g
cu:
	mt = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	cP = mt
	goto cv
cw:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dN
	}
	mw = m.G20
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, g9, mx)
	a = m.M
	if my == 0 {
		e = a7
		f = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	ha = Fn783(m, cQ)
	a = m.M
	if ha == 0 {
		e = a7
		f = aq
		goto a
	}
	S = ha
	goto aG
cx:
	mC = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	T = mC
	goto cy
cz:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mE = m.G32
	if mD == mE {
		goto dO
	}
	hk = 0
	a9 = T
	hl = -2147483647
	hm = aT
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mG
	mH = Fn772(m, a9, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hp {
		goto be
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hq
	if hq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
be:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		goto dQ
	}
	e = 0
	f = aq
	goto a
dO:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hg {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg + 1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
dS:
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	hk = bO
	a9 = cR
	hl = 2
	hm = b + 120
	goto dP
dQ:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mJ = m.G11
	if mI != mJ {
		goto dT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr <= bQ {
		goto bg
	}
	if bQ <= hr>>1 {
		goto bg
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(mK+bQ<<2))) = U
s:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto bh
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto bi
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bi:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = Fn948(m, d, aB, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bS = 2812
	if aC == aB {
		e = aB
		f = bS
		goto a
	}
	hA = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[0])))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[17])))
	mP = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mO, cT, mP)
	a = m.M
	if ba == 0 {
		goto dV
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hB {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hB + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = ba
dX:
	bT = 0
	hE = m.Env.PySequence_Contains(m, bb, aC)
	a = m.M
	if hE < bT {
		e = bT
		f = bS
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if hE != 1 {
		goto dY
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hJ
	hK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[0])))
	cV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[18])))
	mU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mT, cV, mU)
	a = m.M
	if bc == hJ {
		goto dZ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		K = bc
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hL + 1
	K = bc
bl:
	cW = 0
	cX = Fn948(m, d, cW, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = 2813
	if cX != 0 {
		goto d0
	}
	hO = 0
	L = d
	v = hO
	w = cW
	E = c
	x = K
	N = o
	X = cY
	y = hO
	goto b
dT:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cS = 0
	bR = m.Env.PyObject_VectorcallMethod(m, mN, b+120, int32(-2147483646), cS)
	a = m.M
	if bR == cS {
		e = cS
		f = aq
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hv
	if hv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto s
bg:
	ht = 0
	mL = m.Env.PyList_Append(m, J, U)
	a = m.M
	if mL < ht {
		e = ht
		f = aq
		goto a
	}
	goto s
dV:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto bm
	}
	mQ = m.G20
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_GivenExceptionMatches(m, hC, mR)
	a = m.M
	if mS != 0 {
		goto d1
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hD
	e = hD
	f = bS
	goto a
bm:
	cU = Fn783(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if cU == 0 {
		e = aB
		f = bS
		goto a
	}
	bb = cU
	goto dX
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dY:
	ij = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[0])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[19])))
	ni = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, c3, ni)
	a = m.M
	if be == 0 {
		goto d2
	}
	ik = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ik {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ik + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	aj = be
	goto a6
dZ:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto d4
	}
	mV = m.G20
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, hM, mW)
	a = m.M
	if mX == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	hN = Fn783(m, cV)
	a = m.M
	if hN == 0 {
		goto a5
	}
	K = hN
	goto bl
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mZ = m.G32
	if mY == mZ {
		goto d5
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = m0
	hU = -2147483646
	bd = K
	hV = aT
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = Fn772(m, bd, hV, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = m3
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bV == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hW {
		goto aj
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hX
	if hX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hY {
		goto bn
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hZ
	if hZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		goto bo
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = h1
	if h1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	c1 = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == c1 {
		e = c1
		f = cY
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m5 = m.G11
	if m4 != m5 {
		goto d7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 <= bW {
		goto bp
	}
	if bW <= h2>>1 {
		goto bp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h3 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m6+bW<<2))) = V
t:
	h9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h9 {
		goto bq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ia
	if ia != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+56))
	if id == ib {
		goto d9
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if ie != 0 {
		goto ea
	}
d9:
	na = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = na
	nb = m.G1
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, nb+71830, b)
	a = m.M
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	e = ig
	f = 2814
	goto a
d5:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP + 1
eb:
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hQ + 1
ec:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto br
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
br:
	hT = bU
	hU = 3
	bd = cZ
	hV = b + 120
	goto d6
ed:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto t
bs:
	ji = 0
	jj = cY
	jk = h6
	goto a4
d7:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h5 = 0
	bX = m.Env.PyObject_VectorcallMethod(m, m9, b+120, int32(-2147483646), h5)
	a = m.M
	if bX != 0 {
		goto ed
	}
	h6 = h5
	goto bs
bp:
	h4 = 0
	m7 = m.Env.PyList_Append(m, c, V)
	a = m.M
	if m7 < h4 {
		h6 = h4
		goto bs
	}
	goto t
ea:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[21])))
	c2 = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	if c2 == 0 {
		e = c1
		f = 2814
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bt
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = c2
	goto h
d2:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bu
	}
	nj = m.G20
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, il, nk)
	a = m.M
	if nl != 0 {
		goto ee
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = im
	e = im
	f = 2816
	goto a
bu:
	c4 = Fn783(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 != 0 {
		aj = c4
		goto a6
	}
	e = bT
	f = 2816
	goto a
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dM:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	aK = d
	aL = c
	bo = io
	bp = c
	aM = o
	goto m
dD:
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ip {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ip + 1
ef:
	iq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ir = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ir {
		goto bv
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = is
	if is != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	it = 2
	bf = bY
	aD = c5
	iu = b + 120
	goto dE
bw:
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	p = i2
	bn = i3
	W = i4
	goto r
dI:
	iZ = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iZ
	i0 = b + 136
	if iZ != 0 {
		p = bk
		bn = i0
		W = bl
		goto r
	}
	i1 = l
	i2 = bk
	i3 = i0
	i4 = bl
	goto bw
dG:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		e = bg
		f = ak
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iN {
		goto bx
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iO
	if iO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bx:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	ny = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	aE = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == da {
		iP = da
		goto eh
	}
	bm = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bm != 0 {
		goto ei
	}
	iP = 1
eh:
	iQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iQ {
		goto by
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	if iR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	nz = Fn1035(m)
	a = m.M
	if nz != 0 {
		e = dc
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	iS = m.G1
	if aE != 0 {
		goto ej
	}
	iT = 29060
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS + iT
	nA = m.G34
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, iS+55889, b+48)
	a = m.M
	e = dc
	f = ak
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
	bk = iK
	bl = c9
	goto ba
el:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	iI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iI + 1
em:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= iJ {
		bk = bj
		bl = c8
		goto ba
	}
	iK = bj
	iL = iJ
	c9 = c8
	goto a9
a8:
	if bi < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	nr = m.G1
	ns = m.G34
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+106887, b+16)
	a = m.M
	e = bg
	f = ak
	goto a
dF:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iF == 2 {
		goto el
	}
	bi = iF
	goto a8
en:
	c7 = 0
	if bi < c7 {
		e = c7
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	iG = m.G1
	if bi == 1 {
		goto eo
	}
	iH = 29060
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG + iH
	nv = m.G34
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, iG+55889, b+32)
	a = m.M
	e = c7
	f = ak
	goto a
eo:
	iH = 107423
	goto ep
ei:
	iU = 0
	nD = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nE = Fn1038(m, nD, 2)
	a = m.M
	if iU <= nE {
		goto eq
	}
	iV = 0
	L = d
	v = iV
	w = iU
	E = c
	x = bm
	N = o
	X = ak
	y = iV
	goto b
ej:
	iT = 107423
	goto ek
eq:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(iW <= 1073741823) {
		p = aE
		bn = b + 132
		W = bm
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	iY = b + 132
	if iX == 0 {
		i1 = u
		i2 = aE
		i3 = iY
		i4 = bm
		goto bw
	}
	p = aE
	bn = iY
	W = bm
	goto r
bz:
	dd = 0
	L = W
	v = dd
	w = jg
	E = c
	x = dd
	N = p
	X = jh
	y = dd
	goto b
dJ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	jd = 0
	b0 = m.Env.PyObject_VectorcallMethod(m, nK, b+120, int32(-2147483646), jd)
	a = m.M
	if b0 != 0 {
		goto er
	}
	jg = jd
	jh = 2817
	goto bz
bc:
	jc = 0
	nI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if jc <= nI {
		d = W
		o = p
		goto h
	}
	jg = jc
	jh = 2817
	goto bz
er:
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		d = W
		o = p
		goto h
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		d = W
		o = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto dL
dB:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	aK = n
	aL = c
	bo = jn
	bp = c
	aM = I
	goto m
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = L
	aL = 0
	bo = nL
	bp = E
	aM = N
	goto m
}
func Fn1645(m *base.Module, l0 int32) int32 {
	a := m.M
	var jb, b, jc, c7, jd, je, jf, c8, c9, bE, b7, da, db, dc, dd, de int32
	var df, b8, jg, jh, ji, jj, b9, ca, dg, jk, dh, cb, jl, di, jm, dj int32
	var dk, dl, dm, dn, do, dp, cc, p, cd, aQ, dq, dr, ce, jn, jo, aC int32
	var bF, ah, jp, jq, ds, dt, jr, du, dv, cf, aR, js, jt, cg, bG, ch int32
	var ci, bH, bI, cj, ck, bJ, cl, ju, jv, dw, dx, bK, jw, bL, dy, dz int32
	var jx, dA, dB, cm, bM, dC, jy, dD, dE, cn, co, dF, dG, dH, dI, dJ int32
	var cp, cq, jz, jA, jB, dK, bN, jC, dL, jD, dM, jE, jF, dN, aS, dO int32
	var dP, dQ, dR, jG, jH, dS, jI, jJ, jK, jL, cr, jM, jN, jO, jP, cs int32
	var jQ, jR, dT, jS, jT, jU, jV, jW, jX, jY, jZ, j0, ct, aD, dU, dV int32
	var j1, j2, j3, dW, dX, bO, cu, j4, j5, aE, dY, j6, j7, j8, dZ, d0 int32
	var cv, j9, ka, aF, d1, kb, kc, kd, d2, d3, cw, ke, kf, aG, d4, kg int32
	var kh, ki, d5, d6, bP, kj, kk, aH, d7, kl, km, kn, d8, d9, ea, ko int32
	var u, kp, ai, eb, kq, ec, aI, ed, kr, ks, kt, ee, ef, eg, eh, ei int32
	var ku, kv, f, ej, cx, aT, kw, kx, ky, kz, L, kA, kB, kC, kD, ek int32
	var kE, kF, el, em, en, eo, ep, cy, aU, kG, kH, kI, kJ, N, kK, kL int32
	var kM, kN, eq, kO, kP, er, es, et, eu, ev, cz, aV, kQ, kR, kS, kT int32
	var O, kU, kV, kW, kX, ew, kY, kZ, ex, ey, ez, eA, eB, cA, aW, k0 int32
	var k1, k2, k3, P, k4, k5, k6, k7, eC, k8, k9, eD, eE, eF, eG, eH int32
	var cB, aX, la, lb, lc, ld, Q, le, lf, lg, lh, eI, li, lj, eJ, eK int32
	var eL, eM, eN, cC, aY, lk, ll, lm, ln, R, lo, lp, lq, lr, eO, ls int32
	var lt, eP, eQ, eR, eS, eT, eU, lu, lv, aj, eV, lw, eW, eX, lx, ly int32
	var lz, eY, eZ, e0, e1, e2, lA, lB, aZ, aJ, e3, e4, e5, e6, lC, lD int32
	var lE, e7, e8, a0, lF, lG, lH, lI, S, lJ, lK, cD, e9, fa, fb, lL int32
	var lM, lN, fc, fd, lO, lP, T, lQ, fe, lR, ff, lS, lT, ak, cE, fg int32
	var fh, lU, lV, a1, lW, lX, bQ, fi, fj, fk, fl, fm, fn, fo, a2, lY int32
	var lZ, l1, l2, al, l3, fp, l4, l5, l6, fq, fr, fs, l7, l8, l, l9 int32
	var ft, fu, ma, a3, mb, fv, fw, cF, mc, v, fx, fy, md, me, mf, fz int32
	var fA, mg, mh, mi, fB, fC, fD, mj, mk, U, ml, fE, mm, fF, mn, mo int32
	var r, fG, fH, fI, mp, mq, aK, mr, ms, a4, mt, mu, cG, cH, fJ, fK int32
	var fL, fM, a5, fN, cI, fO, bR, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var mv, fY, fZ, f0, f1, cJ, mw, f2, mx, my, f3, cK, a6, mz, mA, mB int32
	var mC, am, mD, f4, f5, mE, mF, mG, f6, f7, mH, mI, k, f8, mJ, f9 int32
	var mK, mL, mM, mN, a7, mO, ga, cL, gb, mP, w, gc, gd, mQ, mR, mS int32
	var ge, gf, mT, mU, mV, gg, gh, gi, aL, cM, mW, mX, V, mY, gj, mZ int32
	var gk, m0, m1, q, cN, gl, gm, m2, m3, aM, gn, m4, m5, aN, gp, gq int32
	var gr, m6, m7, a8, m8, m9, cO, cP, gs, gt, gu, gv, gw, gx, a9, cQ int32
	var bS, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, na, gI, gJ, gK, gL int32
	var cR, nb, gM, nc, nd, gN, o, ba, ne, nf, ng, nh, an, ni, gO, gP int32
	var nj, nk, nl, gQ, gR, nm, nn, W, no, gS, np, gT, nq, nr, ao, gU int32
	var gV, ns, nt, bb, nu, nv, bT, gW, gX, gY, gZ, g0, g1, g2, bc, nw int32
	var nx, ny, nz, ap, nA, g3, nB, nC, nD, g4, g5, g6, bd, nE, nF, nG int32
	var nH, aq, nI, g7, nJ, nK, nL, g8, g9, ha, be, nM, nN, nO, nP, ar int32
	var nQ, hb, nR, nS, nT, hc, hd, bf, nU, nV, nW, nX, X, nY, nZ, cS int32
	var he, hf, hg, n0, n1, n2, hh, hi, n3, n4, Y, n5, hj, n6, hk, n7 int32
	var n8, as, hl, hm, n9, oa, bg, ob, bU, hn, ho, hp, hq, hr, hs, bh int32
	var oc, od, oe, of, Z, og, oh, cT, ht, hu, hv, oi, oj, ok, hw, hx int32
	var ol, om, aa, on, hy, oo, hz, op, oq, x, hA, hB, hC, or, os, ab int32
	var ot, hD, ou, hE, ov, ow, E, hF, hG, ox, hH, oy, hI, oz, oA, at int32
	var hJ, hK, hL, oB, oC, bi, bV, hM, hN, hO, hP, hQ, hR, hS, hT, bj int32
	var oD, oE, oF, oG, ac, oH, oI, cU, hU, hV, hW, oJ, oK, oL, hX, hY int32
	var hZ, oM, n, bk, cV, y, h0, h1, oN, oO, oP, h2, h3, oQ, oR, oS int32
	var h4, h5, oT, oU, ad, oV, h6, oW, h7, oX, oY, s, h8, h9, oZ, o0 int32
	var aO, o1, o2, bl, o3, o4, cW, cX, ia, ib, ic, id, ie, cY, ig, bm int32
	var bW, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cZ, o5 int32
	var iu, o6, o7, iv, aP, iw, o8, o9, pa, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bX, bY, bZ, iO, b0, b1 int32
	var b2, b3, b4, b5, pb, pc, pd, pe, pf, iP, au, av, aw, g, h, i int32
	var j, iQ, z, t, A, B, C, D, iR, iS, bn, bo, bp, bq, br, iT int32
	var iU, bs, bt, bu, bv, c0, F, G, H, I, J, iV, iW, ax, ay, az int32
	var aA, bw, bx, by, bz, bA, iX, iY, aB, bB, bC, bD, iZ, i0, ae, af int32
	var ag, c1, i1, i2, i3, pg, ph, pi, c2, c3, i4, i5, d, c, e, pj int32
	var i6, pk, pl, c4, i7, b6, pm, i8, i9, pn, po, pp, pq, K, pr, ps int32
	var ja, c5, c6 int32
	var pt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jk, kA, kK, kU, k4, le, lo, lw, lJ, l3, mD, mN, ni, nA, nI, nQ
	_, _, _, _ = nY, og, oH, pf
	jb = m.G0
	b = jb - 288
	m.G0 = b
	jc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[22])))
	if c7 == 0 {
		goto a3
	}
	if c7 != l0 {
		goto a4
	}
	c5 = 0
	c6 = b
t:
	m.G0 = c6 + 288
	return c5
a3:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8 + 1
a5:
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[22]))) = l0
	bE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[23]))) = bE
	b7 = 0
	if bE != 0 {
		goto a6
	}
	d = b7
	c = b
	e = 1
a:
	pj = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[22])))
	if i6 == 0 {
		goto a7
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[23])))
	if d^1|base.B2i32(pl == 0) != 0 {
		b6 = i6
		goto a8
	}
	c4 = m.G1
	Fn1659(m, c4+43572, e, c4+2352)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[22])))
	if i7 == 0 {
		K = c
		goto e
	}
	b6 = i7
a8:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[22]))) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i8 {
		K = c
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i9
	if i9 != 0 {
		K = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = c
e:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[22])))
	if ps != 0 {
		goto a9
	}
	ja = -1
ba:
	c5 = ja
	c6 = K
	goto t
a4:
	jd = m.G1
	je = m.G6
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	m.Env.PyErr_SetString(m, jf, jd+103761)
	a = m.M
	c5 = -1
	c6 = b
	goto t
a6:
	da = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = da + 1
bb:
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[24]))) = dc
	if dc == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	dd = m.G1
	de = m.Env.PyImport_AddModuleRef(m, dd+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[25]))) = de
	if de == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	df = 0
	b8 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[22])))
	jh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	ji = m.Env.PyObject_SetAttrString(m, jg, b8+88571, jh)
	a = m.M
	if !(df <= ji) {
		d = df
		c = b
		e = 1
		goto a
	}
	jj = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if b9&-65536 == 51314688 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+68))) = int32(uint32(b9)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 43577
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 58132
	dg = b + 80
	jk = m.Env.PyOS_snprintf(m, dg, int32(200), ca+79590, b+48)
	a = m.M
	dh = 1
	cb = 0
	jl = m.Env.PyErr_WarnEx(m, cb, dg, dh)
	a = m.M
	if jl < cb {
		d = cb
		c = b
		e = dh
		goto a
	}
bc:
	di = 0
	jm = m.G1
	dj = m.Env.PyTuple_New(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[26]))) = dj
	if dj == 0 {
		d = di
		c = b
		e = 1
		goto a
	}
	dk = 0
	dl = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, dl+107423, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[27]))) = dm
	if dm == 0 {
		d = dk
		c = b
		e = 1
		goto a
	}
	dn = 0
	do = m.G1
	dp = m.Env.PyUnicode_FromStringAndSize(m, do+107423, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[28]))) = dp
	if dp == 0 {
		d = dn
		c = b
		e = 1
		goto a
	}
	cc = 0
	p = m.Env.PyBytes_FromStringAndSize(m, cc, int32(3672))
	a = m.M
	if p == cc {
		d = cc
		c = b
		e = 1
		goto a
	}
	cd = b + 84
	aQ = p + 16
	dq = 0
	dr = dq
	ce = dq
bd:
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+195424+ce))))
	aC = dr
	bF = jo | 65280
	ah = ce + 1
be:
	if bF&1 == 0 {
		goto bf
	}
	jp = m.G1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+195424+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+aC))) = uint8(jq)
	ds = 1
	bH = aC + ds
	bI = ah + ds
bg:
	if 3672 <= uint32(bH) {
		goto bh
	}
	if bF&512 == 0 {
		dr = bH
		ce = bI
		goto bd
	}
	aC = bH
	bF = int32(uint32(bF) >> 1)
	ah = bI
	goto be
bh:
	if bI != 2632 {
		goto bi
	}
	cj = 0
	ck = cj
	bJ = cj
	cl = cj
bj:
	ju = m.G1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+194640+bJ))))
	dw = jv & 63
	dx = 0
	bK = m.Env.PyUnicode_DecodeUTF8(m, aQ+ck, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	if bK == dx {
		bL = bK
		goto u
	}
	if uint32(cl) < 28 {
		bL = bK
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = jw
u:
	if bL != 0 {
		goto bk
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	d = 0
	c = b
	e = 1
	goto a
bf:
	dt = ah + 2
	jr = m.G1
	du = jr + 195424 + ah
	dv = int32(*(*int8)(unsafe.Add(a, uint32(du))))
	cf = dv & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(du+1))))
	if dv <= -1 {
		goto bl
	}
	cg = dt
	bG = aR
	ch = cf
w:
	ci = bG + 3
	if ci == 0 {
		goto bm
	}
	base.MemoryCopy(m, aQ+aC, aQ+(aC-(ch+bG))+-3, ci)
bm:
	bH = ci + aC
	bI = cg
	goto bg
bl:
	if !(base.I32_extend8_s(aR) < 0) {
		cg = dt
		bG = aR & 31
		ch = aR<<2&384 + cf
		goto w
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+195424+ah+2))))
	cg = ah + 3
	bG = jt
	ch = aR<<7&16256 + cf
	goto w
bi:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+78094)
	a = m.M
	c2 = 0
	c3 = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		d = c2
		c = b
		e = c3
		goto a
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		d = c2
		c = b
		e = c3
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = c2
	c = b
	e = c3
	goto a
bn:
	cm = dA
	bM = -76
bo:
	dC = m.G1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dC+195344+bM+76))))
	dD = jy & 511
	dE = m.Env.PyBytes_FromStringAndSize(m, aQ+cm, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC+922036+bM+988))) = dE
	if dE != 0 {
		goto bp
	}
	cn = 0
	co = 1
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		d = cn
		c = b
		e = co
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		d = cn
		c = b
		e = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = cn
	c = b
	e = co
	goto a
bk:
	jx = m.G1
	*(*int32)(unsafe.Add(a, uint32(jx+922036+bJ+220))) = bL
	dA = ck + dw
	dB = cl + 1
	if dB != 173 {
		ck = dA
		bJ = bJ + 4
		cl = dB
		goto bj
	}
	goto bn
bq:
	dI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	cp = 220
br:
	cq = 1
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz+922036+cp)))
	jB = m.Env.PyObject_Hash(m, jA)
	a = m.M
	if jB == -1 {
		goto bs
	}
	dK = cp + 4
	if dK != 988 {
		cp = dK
		goto br
	}
	bN = 0
	jC = m.G1
	dL = m.Env.PyLong_FromLong(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[29]))) = dL
	if dL == bN {
		d = bN
		c = b
		e = cq
		goto a
	}
	jD = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[30]))) = dM
	if dM == 0 {
		d = bN
		c = b
		e = cq
		goto a
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		goto c
	}
	jF = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	dN = 1
	aS = m.Env.PyTuple_Pack(m, dN, b+32)
	a = m.M
	if aS == 0 {
		goto bt
	}
	dO = m.G1
	dP = Fn1646(m, 0, dO+727612, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[31]))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		dS = dP
		goto bu
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[31])))
	dS = jH
bu:
	if dS != 0 {
		goto y
	}
bt:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto y
	}
	d = 1
	c = b
	e = dN
	goto a
bp:
	dH = bM + 4
	if dH != 0 {
		cm = cm + dD
		bM = dH
		goto bo
	}
	goto bq
c:
	i3 = 1
	d = i3
	c = b
	e = i3
	goto a
h:
	c1 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i1 {
		d = c1
		c = ae
		e = af
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i2
	if i2 != 0 {
		d = c1
		c = ae
		e = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	d = c1
	c = ae
	e = af
	goto a
j:
	if aB == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	if bD != 0 {
		ae = bB
		af = bC
		ag = bD
		goto h
	}
	d = 1
	c = bB
	e = bC
	goto a
o:
	iX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iX {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iY
	if iY != 0 {
		aB = bw
		bB = bx
		bC = by
		bD = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aB = bw
	bB = bx
	bC = by
	bD = bA
	goto j
i:
	if az == 0 {
		aB = ax
		bB = b
		bC = ay
		bD = aA
		goto j
	}
	bw = ax
	bx = b
	by = ay
	bz = az
	bA = aA
	goto o
f:
	iV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iV {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iW
	if iW != 0 {
		ax = F
		ay = G
		az = I
		aA = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ax = F
	ay = G
	az = I
	aA = J
	goto i
k:
	c0 = 0
	if bt == c0 {
		ax = c0
		ay = bs
		az = bu
		aA = bv
		goto i
	}
	F = c0
	G = bs
	H = bt
	I = bu
	J = bv
	goto f
p:
	iT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iT {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iU
	if iU != 0 {
		bs = bn
		bt = bp
		bu = bq
		bv = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bs = bn
	bt = bp
	bu = bq
	bv = br
	goto k
d:
	iR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iR {
		goto z
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iS
	if iS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if A == 0 {
		bs = z
		bt = B
		bu = C
		bv = D
		goto k
	}
	bn = z
	bo = A
	bp = B
	bq = C
	br = D
	goto p
b:
	iQ = 0
	z = g
	t = h
	A = i
	B = j
	C = iQ
	D = iQ
	goto d
g:
	g = au
	h = av
	i = aw
	j = 0
	goto b
l:
	pb = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pb
	pc = m.G1
	pd = m.G16
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+28825, b)
	a = m.M
	iP = 0
	z = b1
	t = b2
	A = iP
	B = iP
	C = b4
	D = b5
	goto d
A:
	iO = 0
	ax = iO
	ay = 75
	az = l
	aA = iO
	goto i
m:
	bw = 0
	bx = b
	by = bX
	bz = bY
	bA = bZ
	goto o
B:
	iN = 0
	F = iN
	G = iK
	H = iL
	I = iM
	J = iN
	goto f
C:
	iK = iI
	iL = iJ
	iM = 0
	goto B
D:
	iH = 0
	F = iH
	G = iE
	H = iF
	I = iH
	J = iG
	goto f
E:
	iD = 0
	z = iz
	t = iA
	A = iB
	B = iD
	C = iD
	D = iC
	goto d
bs:
	d = 0
	c = b
	e = cq
	goto a
y:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto c
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[32])))
	if jL == 0 {
		goto bw
	}
	cr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[22])))
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[33])))
	jO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[34])))
	jP = m.Env.PyObject_SetAttr(m, jM, jN, jO)
	a = m.M
	if jP < 0 {
		goto c
	}
bw:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto c
	}
	jQ = m.G1
	jR = m.Env.PyDict_GetItemString(m, cs, jQ+43577)
	a = m.M
	if jR != 0 {
		goto bx
	}
	dT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[22])))
	jT = m.Env.PyDict_SetItemString(m, cs, dT+43577, jS)
	a = m.M
	if jT < 0 {
		goto c
	}
bx:
	jU = Fn1647(m)
	a = m.M
	if jU < 0 {
		goto c
	}
	jV = Fn1648(m)
	a = m.M
	if jV < 0 {
		goto c
	}
	jW = Fn1649(m)
	a = m.M
	if jW < 0 {
		goto c
	}
	jX = Fn1650(m)
	a = m.M
	if jX < 0 {
		goto c
	}
	jY = Fn1651(m)
	a = m.M
	if jY < 0 {
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[35])))
	ct = 0
	aD = Fn1652(m, j0, ct, ct)
	a = m.M
	if aD == ct {
		goto c
	}
	dU = 0
	dV = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[23])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[35])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aD)
	a = m.M
	if !(dU <= j3) {
		g = 1
		h = aD
		i = dU
		j = 0
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	bO = 1
	cu = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[36])))
	aE = Fn1652(m, j5, cu, cu)
	a = m.M
	if aE == 0 {
		d = bO
		c = b
		e = 2
		goto a
	}
	dY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[23])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[37])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, aE)
	a = m.M
	if !(0 <= j8) {
		g = 2
		h = aE
		i = cu
		j = 0
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	cv = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[38])))
	aF = Fn1652(m, ka, cv, cv)
	a = m.M
	if aF == 0 {
		d = bO
		c = b
		e = 3
		goto a
	}
	d1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	kc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[37])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, aF)
	a = m.M
	if !(0 <= kd) {
		g = 3
		h = aF
		i = cv
		j = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	cw = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[39])))
	aG = Fn1652(m, kf, cw, cw)
	a = m.M
	if aG == 0 {
		d = bO
		c = b
		e = 4
		goto a
	}
	d4 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[23])))
	kh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[37])))
	ki = m.Env.PyDict_SetItem(m, kg, kh, aG)
	a = m.M
	if !(0 <= ki) {
		g = 4
		h = aG
		i = cw
		j = 0
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	bP = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[40])))
	aH = Fn1652(m, kk, bP, bP)
	a = m.M
	if aH == 0 {
		d = bO
		c = b
		e = 5
		goto a
	}
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[23])))
	km = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[40])))
	kn = m.Env.PyDict_SetItem(m, kl, km, aH)
	a = m.M
	if !(0 <= kn) {
		g = 5
		h = aH
		i = bP
		j = 0
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	ea = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	u = 1
	kp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[37])))
	ai = Fn1652(m, kp, b+80, u)
	a = m.M
	if ai == 0 {
		d = u
		c = b
		e = 6
		goto a
	}
	eb = 6
	kq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[41])))
	aI = Fn1653(m, ai, ec)
	a = m.M
	if aI == 0 {
		au = eb
		av = ai
		aw = bP
		goto g
	}
	ed = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[23])))
	kt = m.Env.PyDict_SetItem(m, ks, ec, aI)
	a = m.M
	if !(ed <= kt) {
		g = eb
		h = ai
		i = aI
		j = ed
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	eg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	ei = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[42])))
	kv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[43])))
	f = Fn1654(m, ku, kv)
	a = m.M
	if f == 0 {
		d = u
		c = b
		e = 8
		goto a
	}
	ej = 10
	cx = 0
	aT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[43])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[45])))
	L = Fn1655(m, aT+727344, kw, cx, kx, ky, kz)
	a = m.M
	if L == cx {
		au = ej
		av = f
		aw = cx
		goto g
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kC = m.G9
	kD = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[46])))
	if kB != kC {
		goto by
	}
	kE = m.Env.PyDict_SetItem(m, f, ek, L)
	a = m.M
	el = kE
bz:
	em = 0
	if em <= el {
		goto bA
	}
	g = ej
	h = f
	i = L
	j = em
	goto b
by:
	kF = m.Env.PyObject_SetItem(m, f, ek, L)
	a = m.M
	el = kF
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	ep = 14
	cy = 0
	aU = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[47])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[43])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[23])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	N = Fn1655(m, aU+727360, kG, cy, kH, kI, kJ)
	a = m.M
	if N == cy {
		au = ep
		av = f
		aw = cy
		goto g
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kM = m.G9
	kN = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[49])))
	if kL != kM {
		goto bB
	}
	kO = m.Env.PyDict_SetItem(m, f, eq, N)
	a = m.M
	er = kO
bC:
	es = 0
	if es <= er {
		goto bD
	}
	g = ep
	h = f
	i = N
	j = es
	goto b
bB:
	kP = m.Env.PyObject_SetItem(m, f, eq, N)
	a = m.M
	er = kP
	goto bC
bD:
	et = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < et {
		goto N
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eu
	if eu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = 17
	cz = 0
	aV = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[50])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[43])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	O = Fn1655(m, aV+727376, kQ, cz, kR, kS, kT)
	a = m.M
	if O == cz {
		au = ev
		av = f
		aw = cz
		goto g
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G9
	kX = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[52])))
	if kV != kW {
		goto bE
	}
	kY = m.Env.PyDict_SetItem(m, f, ew, O)
	a = m.M
	ex = kY
bF:
	ey = 0
	if ey <= ex {
		goto bG
	}
	g = ev
	h = f
	i = O
	j = ey
	goto b
bE:
	kZ = m.Env.PyObject_SetItem(m, f, ew, O)
	a = m.M
	ex = kZ
	goto bF
bG:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	eB = 28
	cA = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	P = Fn1655(m, aW+727392, k0, cA, k1, k2, k3)
	a = m.M
	if P == cA {
		au = eB
		av = f
		aw = cA
		goto g
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k6 = m.G9
	k7 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[55])))
	if k5 != k6 {
		goto bH
	}
	k8 = m.Env.PyDict_SetItem(m, f, eC, P)
	a = m.M
	eD = k8
bI:
	eE = 0
	if eE <= eD {
		goto bJ
	}
	g = eB
	h = f
	i = P
	j = eE
	goto b
bH:
	k9 = m.Env.PyObject_SetItem(m, f, eC, P)
	a = m.M
	eD = k9
	goto bI
bJ:
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	eH = 31
	cB = 0
	aX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[43])))
	lc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	ld = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[57])))
	Q = Fn1655(m, aX+727408, la, cB, lb, lc, ld)
	a = m.M
	if Q == cB {
		au = eH
		av = f
		aw = cB
		goto g
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lg = m.G9
	lh = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[58])))
	if lf != lg {
		goto bK
	}
	li = m.Env.PyDict_SetItem(m, f, eI, Q)
	a = m.M
	eJ = li
bL:
	eK = 0
	if eK <= eJ {
		goto bM
	}
	g = eH
	h = f
	i = Q
	j = eK
	goto b
bK:
	lj = m.Env.PyObject_SetItem(m, f, eI, Q)
	a = m.M
	eJ = lj
	goto bL
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eL {
		goto Q
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eM
	if eM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	eN = 40
	cC = 0
	aY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
	ll = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[43])))
	lm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	ln = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[60])))
	R = Fn1655(m, aY+727424, lk, cC, ll, lm, ln)
	a = m.M
	if R == cC {
		au = eN
		av = f
		aw = cC
		goto g
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lq = m.G9
	lr = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[61])))
	if lp != lq {
		goto bN
	}
	ls = m.Env.PyDict_SetItem(m, f, eO, R)
	a = m.M
	eP = ls
bO:
	eQ = 0
	if eQ <= eP {
		goto bP
	}
	g = eN
	h = f
	i = R
	j = eQ
	goto b
bN:
	lt = m.Env.PyObject_SetItem(m, f, eO, R)
	a = m.M
	eP = lt
	goto bO
bP:
	eR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eR {
		goto R
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eS
	if eS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	eT = 8
	eU = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[42])))
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[26])))
	aj = Fn1656(m, lu, lv, f)
	a = m.M
	if aj == 0 {
		eV = 0
		g = eT
		h = f
		i = eV
		j = eV
		goto b
	}
	lw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	eW = 0
	eX = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[23])))
	ly = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[42])))
	lz = m.Env.PyDict_SetItem(m, lx, ly, aj)
	a = m.M
	if lz < eW {
		g = eT
		h = f
		i = aj
		j = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eY {
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ
	if eZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	e2 = 62
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[42])))
	aZ = Fn1657(m, lB)
	a = m.M
	if aZ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aJ = Fn1658(m, aZ, b+84, -2147483648)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto U
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	if aJ == 0 {
		d = u
		c = b
		e = e2
		goto a
	}
	e5 = 0
	e6 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[23])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[62])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aJ)
	a = m.M
	if !(e5 <= lE) {
		g = 62
		h = aJ
		i = e5
		j = 0
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	a0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[63])))
	lG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	lH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	lI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[64])))
	S = Fn1655(m, a0+727440, lF, 0, lG, lH, lI)
	a = m.M
	if S == 0 {
		d = u
		c = b
		e = 65
		goto a
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lK = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cD
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e9 + 1
bQ:
	fa = 0
	fb = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[23])))
	lM = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[63])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, S)
	a = m.M
	if !(fa <= lN) {
		g = 65
		h = S
		i = fa
		j = 0
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[62])))
	T = Fn1657(m, lP)
	a = m.M
	if T == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	lQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[49])))
	lR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if ff == 0 {
		goto bR
	}
	lS = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, T, fe)
	a = m.M
	ak = lS
bS:
	if ak != 0 {
		goto bT
	}
	cE = 0
	bn = 69
	bo = T
	bp = cE
	bq = cE
	br = cE
	goto p
bR:
	lT = m.Env.PyObject_GetAttr(m, T, fe)
	a = m.M
	ak = lT
	goto bS
bT:
	fg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fg {
		goto X
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fh
	if fh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[63])))
	a1 = Fn1657(m, lV)
	a = m.M
	if a1 == 0 {
		bX = 69
		bY = ak
		bZ = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	bQ = Fn1658(m, ak, b+84, -2147483646)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	fk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fk {
		goto Z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl
	if fl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	if bQ == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fm {
		goto aa
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fn
	if fn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aa:
	fo = 0
	a2 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[23])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
	al = Fn1655(m, a2+727456, lY, fo, lZ, l1, l2)
	a = m.M
	if al == 0 {
		d = u
		c = b
		e = 72
		goto a
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	fp = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[67])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, al)
	a = m.M
	if !(0 <= l6) {
		g = 72
		h = al
		i = fo
		j = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fq {
		goto ab
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fr
	if fr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	fs = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[69])))
	l = m.Env.PyUnicode_Split(m, l8, fs, int32(-1))
	a = m.M
	if l == 0 {
		d = u
		c = b
		e = 74
		goto a
	}
	l9 = m.G1
	ft = 74
	fu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ma = m.G11
	if fu != ma {
		b0 = fu
		b1 = ft
		b2 = l
		b3 = l9 + 7995
		b4 = fs
		b5 = 0
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
	if a3 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	mb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mb < 1 {
		goto ac
	}
	fv = 0
	fw = fv
	cF = fv
bU:
	mc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(mc+cF)))
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fx + 1
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	md = m.G33
	if fy == md {
		goto ad
	}
	me = m.G1
	mf = m.G5
	if v == mf {
		goto ad
	}
	b0 = fy
	b1 = ft
	b2 = v
	b3 = me + 29334
	b4 = l
	b5 = 0
	goto l
ac:
	fY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fY {
		goto ae
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fZ
	if fZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[70])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[22])))
	mw = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if f2 == 0 {
		goto bW
	}
	mx = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, cJ, f1, 0)
	a = m.M
	f3 = mx
bX:
	cK = 1
	if 0 <= f3 {
		goto bY
	}
	d = cK
	c = b
	e = 76
	goto a
ad:
	fz = 0
	fA = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[23])))
	mh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[70])))
	mi = m.Env.PyDict_SetItem(m, mg, mh, v)
	a = m.M
	if !(fz <= mi) {
		fB = 0
		z = 74
		t = v
		A = fz
		B = fB
		C = l
		D = fB
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[62])))
	U = Fn1657(m, mk)
	a = m.M
	if U == 0 {
		goto A
	}
	ml = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[49])))
	mm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if fF == 0 {
		goto bZ
	}
	mn = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, U, fE)
	a = m.M
	r = mn
b0:
	if r != 0 {
		goto b1
	}
	fG = 0
	F = fG
	G = 75
	H = U
	I = l
	J = fG
	goto f
bZ:
	mo = m.Env.PyObject_GetAttr(m, U, fE)
	a = m.M
	r = mo
	goto b0
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fH {
		goto ag
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[70])))
	aK = Fn1657(m, mq)
	a = m.M
	if aK == 0 {
		ax = r
		ay = 75
		az = l
		aA = 0
		goto i
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[67])))
	a4 = Fn1657(m, ms)
	a = m.M
	if a4 == 0 {
		F = r
		G = 75
		H = aK
		I = l
		J = 0
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mu = m.G32
	if mt == mu {
		goto b2
	}
	a5 = r
	fN = -2147483646
	cI = 0
	fO = cd
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	bR = Fn1658(m, a5, fO, fN)
	a = m.M
	Fn1644(m, cI)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto ah
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	fT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fT {
		goto aj
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU
	if fU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aj:
	if bR == 0 {
		goto A
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	fX = fw + 1
	mv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fX < mv {
		fw = fX
		cF = cF + 4
		goto bU
	}
	goto ac
b2:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fJ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fJ + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fK {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fK + 1
b5:
	fL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	a5 = cG
	fN = 3
	cI = cH
	fO = b + 80
	goto b3
bW:
	my = m.Env.PyObject_SetAttr(m, cJ, f1, int32(0))
	a = m.M
	f3 = my
	goto bX
bY:
	a6 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	mA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[43])))
	mB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[23])))
	mC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	am = Fn1655(m, a6+727472, mz, 0, mA, mB, mC)
	a = m.M
	if am == 0 {
		d = cK
		c = b
		e = 79
		goto a
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	f4 = 0
	f5 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[23])))
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[71])))
	mG = m.Env.PyDict_SetItem(m, mE, mF, am)
	a = m.M
	if !(f4 <= mG) {
		bX = 79
		bY = am
		bZ = f4
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f6 {
		goto am
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f7
	if f7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[73])))
	k = m.Env.PyUnicode_Split(m, mI, int32(0), int32(-1))
	a = m.M
	if k == 0 {
		d = cK
		c = b
		e = 81
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mJ = m.G11
	if f8 != mJ {
		f9 = m.G1
		mK = *(*int32)(unsafe.Add(a, uint32(f8)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f9 + 7995
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK
		mL = m.G16
		mM = *(*int32)(unsafe.Add(a, uint32(mL)))
		mN = m.Env.PyErr_Format(m, mM, f9+28825, b+16)
		a = m.M
		bX = 81
		bY = k
		bZ = 0
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7 + 1
	if a7 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	mO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if mO < 1 {
		goto an
	}
	ga = 0
	cL = ga
	gb = ga
b6:
	mP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = *(*int32)(unsafe.Add(a, uint32(mP+cL)))
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gc + 1
b7:
	gd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mQ = m.G33
	if gd == mQ {
		goto ao
	}
	mR = m.G1
	mS = m.G5
	if w == mS {
		goto ao
	}
	b0 = gd
	b1 = 81
	b2 = k
	b3 = mR + 29334
	b4 = w
	b5 = 0
	goto l
an:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto ap
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[74])))
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[22])))
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gM == 0 {
		goto b8
	}
	nc = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, cR, gL, 0)
	a = m.M
	gN = nc
b9:
	o = 1
	if 0 <= gN {
		goto ca
	}
	d = o
	c = b
	e = 83
	goto a
ao:
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[23])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[74])))
	mV = m.Env.PyDict_SetItem(m, mT, mU, w)
	a = m.M
	if !(ge <= mV) {
		gg = 0
		z = 81
		t = k
		A = ge
		B = gg
		C = w
		D = gg
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto aq
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	aL = 82
	cM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[62])))
	V = Fn1657(m, mX)
	a = m.M
	if V == 0 {
		iz = aL
		iA = k
		iB = 0
		iC = cM
		goto E
	}
	mY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[49])))
	mZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gk == 0 {
		goto cb
	}
	m0 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, V, gj)
	a = m.M
	q = m0
cc:
	if q != 0 {
		goto cd
	}
	cN = 0
	z = aL
	t = k
	A = cN
	B = cN
	C = cN
	D = V
	goto d
cb:
	m1 = m.Env.PyObject_GetAttr(m, V, gj)
	a = m.M
	q = m1
	goto cc
cd:
	gl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gl {
		goto ar
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gm
	if gm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[74])))
	aM = Fn1657(m, m3)
	a = m.M
	if aM == 0 {
		gn = 0
		z = aL
		t = k
		A = gn
		B = q
		C = gn
		D = cM
		goto d
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[75])))
	aN = m.Env.PyNumber_Add(m, m5, aM)
	a = m.M
	if aN == 0 {
		gp = 0
		z = aL
		t = k
		A = gp
		B = q
		C = gp
		D = aM
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto as
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gr
	if gr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[71])))
	a8 = Fn1657(m, m7)
	a = m.M
	if a8 == 0 {
		z = aL
		t = k
		A = aN
		B = q
		C = 0
		D = cM
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m9 = m.G32
	if m8 == m9 {
		goto ce
	}
	gw = -2147483646
	gx = cd
	a9 = q
	cQ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bS = Fn1658(m, a9, gx, gw)
	a = m.M
	Fn1644(m, cQ)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gy {
		goto at
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gz
	if gz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
at:
	gA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	gC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	if bS != 0 {
		goto cg
	}
	gE = 0
	g = aL
	h = k
	i = gE
	j = gE
	goto b
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gs {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gs + 1
ch:
	gt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gt {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gt + 1
ci:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	gw = 3
	gx = b + 80
	a9 = cO
	cQ = cP
	goto cf
cg:
	gF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	gH = gb + 1
	na = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gH < na {
		cL = cL + 4
		gb = gH
		goto b6
	}
	goto an
b8:
	nd = m.Env.PyObject_SetAttr(m, cR, gL, int32(0))
	a = m.M
	gN = nd
	goto b9
ca:
	ba = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[43])))
	ng = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[23])))
	nh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	an = Fn1655(m, ba+727488, ne, 0, nf, ng, nh)
	a = m.M
	if an == 0 {
		d = o
		c = b
		e = 86
		goto a
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	gO = 0
	gP = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[23])))
	nk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[76])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, an)
	a = m.M
	if !(gO <= nl) {
		g = 86
		h = an
		i = gO
		j = 0
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[62])))
	W = Fn1657(m, nn)
	a = m.M
	if W == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	no = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[49])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gT == 0 {
		goto cj
	}
	nq = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, W, gS)
	a = m.M
	ao = nq
ck:
	if ao != 0 {
		goto cl
	}
	iI = 94
	iJ = W
	goto C
cj:
	nr = m.Env.PyObject_GetAttr(m, W, gS)
	a = m.M
	ao = nr
	goto ck
cl:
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
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[76])))
	bb = Fn1657(m, nt)
	a = m.M
	if bb == 0 {
		ae = b
		af = 95
		ag = ao
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bT = Fn1658(m, ao, b+84, -2147483646)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aA
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto aB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	if bT == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g0 {
		goto aC
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1
	if g1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	g2 = 0
	bc = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[23])))
	nz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	ap = Fn1655(m, bc+727504, nw, g2, nx, ny, nz)
	a = m.M
	if ap == 0 {
		d = o
		c = b
		e = 98
		goto a
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	g3 = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[23])))
	nC = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[79])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, ap)
	a = m.M
	if !(0 <= nD) {
		g = 98
		h = ap
		i = g2
		j = 0
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g4 {
		goto aD
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g5
	if g5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	g6 = 0
	bd = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[81])))
	nF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	nG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	nH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[82])))
	aq = Fn1655(m, bd+727520, nE, g6, nF, nG, nH)
	a = m.M
	if aq == 0 {
		d = o
		c = b
		e = 115
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	g7 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[23])))
	nK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[81])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, aq)
	a = m.M
	if !(0 <= nL) {
		g = 115
		h = aq
		i = g6
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g8 {
		goto aE
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g9
	if g9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aE:
	ha = 0
	be = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[83])))
	nN = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	nO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[23])))
	nP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84])))
	ar = Fn1655(m, be+727536, nM, ha, nN, nO, nP)
	a = m.M
	if ar == 0 {
		d = o
		c = b
		e = 132
		goto a
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hb = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[23])))
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[83])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, ar)
	a = m.M
	if !(0 <= nT) {
		g = 132
		h = ar
		i = ha
		j = 0
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[85])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[43])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	nX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	X = Fn1655(m, bf+727552, nU, 0, nV, nW, nX)
	a = m.M
	if X == 0 {
		d = o
		c = b
		e = 172
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cS
	he = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < he {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = he + 1
cm:
	hf = 0
	hg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[23])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[85])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, X)
	a = m.M
	if !(hf <= n2) {
		g = 172
		h = X
		i = hf
		j = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hh {
		goto aG
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hi
	if hi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[62])))
	Y = Fn1657(m, n4)
	a = m.M
	if Y == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	n5 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[55])))
	n6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hk == 0 {
		goto cn
	}
	n7 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, Y, hj)
	a = m.M
	as = n7
co:
	if as != 0 {
		goto cp
	}
	iI = 184
	iJ = Y
	goto C
cn:
	n8 = m.Env.PyObject_GetAttr(m, Y, hj)
	a = m.M
	as = n8
	goto co
cp:
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto aH
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hm
	if hm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[85])))
	bg = Fn1657(m, oa)
	a = m.M
	if bg == 0 {
		bX = 184
		bY = as
		bZ = 0
		goto m
	}
	ob = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bU = Fn1658(m, as, b+84, -2147483646)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		goto aI
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ho
	if ho != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aI:
	hp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hp {
		goto aJ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hq
	if hq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	if bU == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto aK
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aK:
	bh = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	od = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[43])))
	oe = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[23])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	Z = Fn1655(m, bh+727568, oc, 0, od, oe, of)
	a = m.M
	if Z == 0 {
		d = o
		c = b
		e = 187
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oh = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cT
	ht = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ht {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ht + 1
cq:
	hu = 0
	hv = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[23])))
	oj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[88])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, Z)
	a = m.M
	if !(hu <= ok) {
		g = 187
		h = Z
		i = hu
		j = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hw {
		goto aL
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hx
	if hx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[62])))
	aa = Fn1657(m, om)
	a = m.M
	if aa == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	on = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[55])))
	oo = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hz == 0 {
		goto cr
	}
	op = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	x = op
cs:
	hA = 0
	if x != 0 {
		goto ct
	}
	iK = 217
	iL = aa
	iM = hA
	goto B
cr:
	oq = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	x = oq
	goto cs
ct:
	hB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hB {
		goto aM
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hC
	if hC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[37])))
	ab = Fn1657(m, os)
	a = m.M
	if ab == 0 {
		ae = b
		af = 217
		ag = x
		goto h
	}
	ot = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[78])))
	ou = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hE == 0 {
		goto cu
	}
	ov = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, ab, hD)
	a = m.M
	E = ov
cv:
	if E != 0 {
		goto cw
	}
	F = 0
	G = 217
	H = ab
	I = hA
	J = x
	goto f
cu:
	ow = m.Env.PyObject_GetAttr(m, ab, hD)
	a = m.M
	E = ow
	goto cv
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hF {
		goto aN
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hG
	if hG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	ox = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[91])))
	oy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hI == 0 {
		goto cx
	}
	oz = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, E, hH)
	a = m.M
	at = oz
cy:
	if at != 0 {
		goto cz
	}
	hJ = 0
	bn = 217
	bo = E
	bp = hJ
	bq = hJ
	br = x
	goto p
cx:
	oA = m.Env.PyObject_GetAttr(m, E, hH)
	a = m.M
	at = oA
	goto cy
cz:
	hK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aO:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[88])))
	bi = Fn1657(m, oC)
	a = m.M
	if bi == 0 {
		iE = 217
		iF = at
		iG = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	bV = Fn1658(m, x, b+84, -2147483646)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hM {
		goto aP
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hN
	if hN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto aQ
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto aR
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hR
	if hR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	if bV == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hS {
		goto aS
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hT
	if hT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aS:
	bj = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[92])))
	oE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[23])))
	oG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[93])))
	ac = Fn1655(m, bj+727584, oD, 0, oE, oF, oG)
	a = m.M
	if ac == 0 {
		d = o
		c = b
		e = 220
		goto a
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oI = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	hU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU + 1
cA:
	hV = 0
	hW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[23])))
	oK = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[92])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, ac)
	a = m.M
	if !(hV <= oL) {
		g = 220
		h = ac
		i = hV
		j = 0
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hX {
		goto aT
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hY
	if hY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	hZ = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oM
	pt = *(*int64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pt
	n = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if n == 0 {
		d = o
		c = b
		e = 240
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk + 1
	if bk == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	cV = 16
cB:
	y = *(*int32)(unsafe.Add(a, uint32(n+cV)))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
cC:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	oN = m.G8
	if h1 == oN {
		goto aU
	}
	oO = m.G1
	oP = m.G5
	if y == oP {
		goto aU
	}
	b0 = h1
	b1 = 240
	b2 = y
	b3 = oO + 67581
	b4 = 0
	b5 = n
	goto l
cD:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aV
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[97])))
	cZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[22])))
	o5 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+76))
	if iu == 0 {
		goto cE
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, cZ, it, 0)
	a = m.M
	iv = o6
cF:
	if 0 <= iv {
		goto cG
	}
	d = 1
	c = b
	e = 242
	goto a
aU:
	h2 = 0
	h3 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[23])))
	oR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[97])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, y)
	a = m.M
	if !(h2 <= oS) {
		iz = 240
		iA = y
		iB = h2
		iC = n
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h4 {
		goto aW
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h5
	if h5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[62])))
	ad = Fn1657(m, oU)
	a = m.M
	if ad == 0 {
		ae = b
		af = 241
		ag = n
		goto h
	}
	oV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[55])))
	oW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h7 == 0 {
		goto cH
	}
	oX = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, h6)
	a = m.M
	s = oX
cI:
	if s != 0 {
		goto cJ
	}
	iE = 241
	iF = ad
	iG = n
	goto D
cH:
	oY = m.Env.PyObject_GetAttr(m, ad, h6)
	a = m.M
	s = oY
	goto cI
cJ:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aX
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[97])))
	aO = Fn1657(m, o0)
	a = m.M
	if aO == 0 {
		bw = 0
		bx = b
		by = 241
		bz = s
		bA = n
		goto o
	}
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[92])))
	bl = Fn1657(m, o2)
	a = m.M
	if bl == 0 {
		F = 0
		G = 241
		H = aO
		I = s
		J = n
		goto f
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o4 = m.G32
	if o3 == o4 {
		goto cK
	}
	ie = -2147483646
	cY = 0
	ig = cd
	bm = s
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	bW = Fn1658(m, bm, ig, ie)
	a = m.M
	Fn1644(m, cY)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	ij = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ij {
		goto aZ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ik
	if ik != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		goto a0
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = im
	if im != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if bW != 0 {
		goto cM
	}
	ae = b
	af = 241
	ag = n
	goto h
cK:
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ia {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ia + 1
cN:
	ib = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ib {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ib + 1
cO:
	ic = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a1:
	ie = 3
	cY = cX
	ig = b + 80
	bm = cW
	goto cL
cM:
	in = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < in {
		goto a2
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = io
	if io != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a2:
	ip = cV + 4
	if ip != 28 {
		cV = ip
		goto cB
	}
	goto cD
cE:
	o7 = m.Env.PyObject_SetAttr(m, cZ, it, int32(0))
	a = m.M
	iv = o7
	goto cF
cG:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto c
	}
	iw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[23])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[98])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, aP)
	a = m.M
	if !(0 <= pa) {
		ae = b
		af = 1
		ag = aP
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ix {
		K = b
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iy
	if iy != 0 {
		K = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	K = b
	goto e
a7:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn != 0 {
		K = c
		goto e
	}
	po = m.G1
	pp = m.G3
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	m.Env.PyErr_SetString(m, pq, po+43572)
	a = m.M
	K = c
	goto e
a9:
	ja = 0
	goto ba
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, lt, b, ez, c7, c8, eA, c9, eB, da, eC, lu, lv, eD, lw, bQ int32
	var eE, db, eF, lx, eG, ly, eH, dc, lz, bR, lA, lB, lC, bS, eI, eJ int32
	var bT, eK, eL, bU, eM, dd, de, df, eN, lD, bV, eO, dg, lE, eP, lF int32
	var eQ, d, g, eR, eS, eT, eU, lG, dh, lH, bv, eV, aQ, lI, eW, eX int32
	var eY, lJ, lK, lL, bW, eZ, e0, bX, e1, e2, e3, e4, lM, lN, lO, e5 int32
	var aR, e6, e7, bY, di, lP, lQ, lR, e8, e9, lS, lT, T, fa, fb, fc int32
	var lU, lV, e, fd, dj, fe, ff, fg, lW, bZ, lX, lY, fh, lZ, fi, l4 int32
	var l5, fj, fk, l6, fl, fm, fn, l7, fo, l8, l9, fp, fq, ma, fr, fs int32
	var mb, mc, md, me, mf, ft, mg, fu, mh, mi, mj, mk, b0, fv, dk, ml int32
	var mm, s, fw, fx, mn, fy, mo, mp, fz, fA, b1, fB, mq, fC, dl, fD int32
	var fE, bw, mr, ms, mt, mu, mv, dm, fF, mw, fG, fH, mx, my, mz, mA int32
	var b2, fI, dn, fJ, fK, do, fL, bx, by, fM, fN, mB, S, fO, fP, mC int32
	var dp, au, bz, fQ, mD, mE, mF, fR, fS, fT, fU, fV, U, V, mG, fW int32
	var mH, fX, mI, mJ, fY, fZ, mK, f0, f1, f2, mL, f3, mM, f4, mN, mO int32
	var f5, f6, mP, f7, f8, f9, ga, gb, mQ, mR, mS, mT, gc, gd, mU, dq int32
	var mV, bA, ge, gf, mW, mX, mY, mZ, m0, gg, X, m1, gh, m2, gi, m3 int32
	var m4, Y, m5, bB, gj, gk, m6, m7, dr, ds, gl, gm, gn, gp, gq, bC int32
	var aS, gr, c, gs, gt, gu, gv, gw, m8, m9, na, dt, nb, gx, nc, nd int32
	var ne, nf, aT, ng, gy, nh, ni, bD, gz, gA, nj, du, gB, nk, gC, gD int32
	var aj, b3, gE, gF, nl, nm, gG, x, gH, gI, nn, no, np, nq, nr, gJ int32
	var gK, ns, dv, nt, nu, nv, ak, gL, nw, gM, nx, gN, ny, nz, av, nA int32
	var gO, gP, gQ, nB, gR, gS, nC, gT, nD, gU, nE, nF, al, nG, gV, nH int32
	var gW, nI, gX, nJ, nK, gY, gZ, nL, g0, g1, nM, g2, nN, g3, nO, nP int32
	var am, nQ, g4, nR, g5, nS, g6, nT, nU, g7, g8, nV, g9, ha, hb, hc int32
	var nW, nX, dw, nY, nZ, n0, n1, bE, hd, n2, dx, he, n3, hf, hg, W int32
	var hh, n4, n5, n6, b4, hi, n7, dy, n8, bF, hj, hk, n9, oa, ob, hl int32
	var Z, oc, hm, od, hn, oe, of, aw, ho, hp, hq, hr, hs, ht, hu, og int32
	var dz, oh, bG, hv, hw, oi, oj, ok, hx, aa, ol, hy, om, hz, on, oo int32
	var ax, hA, hB, hC, hD, hE, op, hF, oq, hG, or, os, an, hH, ot, hI int32
	var ou, hJ, ov, ow, ay, hK, dA, dB, hL, aU, b5, hM, hN, hO, hP, ox int32
	var hQ, oy, hR, oz, oA, ao, oB, hS, oC, hT, oD, oE, az, hU, b6, hV int32
	var b7, dC, hW, hX, hY, hZ, h0, h1, h2, b8, dD, oF, oG, h3, oH, oI int32
	var bH, dE, h4, h5, h6, ab, h7, ap, h8, b9, ca, cb, h9, dF, dG, dH int32
	var dI, dJ, ia, aV, aW, cc, ib, aA, ic, oJ, dK, id, oK, oL, C, oM int32
	var oN, ie, ig, oO, ih, oP, dL, cd, ii, q, ij, ik, il, im, oQ, oR int32
	var dM, f, in, io, oS, dN, oT, oU, oV, oW, ip, iq, oX, ir, is, oY int32
	var oZ, it, o0, iu, iv, o1, dO, iw, o2, o3, D, o4, ix, o5, iy, o6 int32
	var iz, iA, o7, o8, dP, A, iB, iC, iD, o9, pa, pb, pc, iE, iF, iG int32
	var pd, iH, pe, iI, pf, pg, aB, ph, pi, E, dQ, iJ, iK, iL, iM, iN int32
	var aX, iO, dR, aC, iP, iQ, pj, pk, iR, iS, dS, aD, ce, iT, iU, iV int32
	var iW, iX, iY, aY, iZ, i0, i1, i2, i3, u, y, v, i4, i5, pl, pm int32
	var dT, w, i6, i7, pn, po, pp, pq, i8, i9, pr, ps, ja, jb, jc, pt int32
	var jd, dU, je, B, cf, pu, pv, jf, pw, px, py, aZ, cg, jg, jh, ji int32
	var jj, a0, pz, pA, pB, a1, jk, jl, ch, jm, jn, jo, jp, jq, jr, js int32
	var jt, bI, pC, ju, jv, jw, ci, dV, dW, dX, dY, dZ, F, P, Q, R int32
	var jx, jy, pD, pE, jz, z, jA, jB, pF, jC, pG, pH, pI, pJ, bJ, d0 int32
	var jD, jE, pK, jF, pL, pM, pN, pO, pP, jG, pQ, jH, pR, bK, jI, pS int32
	var jJ, cj, jK, jL, ck, jM, jN, jO, jP, jQ, jR, jS, jT, jU, G, H int32
	var I, J, r, t, pT, jV, jW, pU, pV, pW, jX, pX, jY, d1, pY, d2 int32
	var pZ, jZ, p0, p1, p2, p3, a2, d3, j0, p4, p5, bL, j1, j2, cl, j3 int32
	var j4, j5, j6, p6, d4, p7, bM, j7, j8, p8, p9, qa, j9, ac, qb, ka int32
	var qc, kb, qd, qe, ad, kc, kd, ke, qf, qg, d5, d6, kf, kg, kh, ki int32
	var kj, kk, bN, a3, aq, kl, km, kn, ko, qh, qi, kp, cm, kq, kr, ae int32
	var aE, ks, kt, a4, ku, kv, kw, kx, qj, ky, qk, kz, ql, qm, kA, qn int32
	var kB, qo, kC, qp, qq, kD, kE, aF, aG, cn, co, cp, cq, cr, cs, ct int32
	var cu, kF, cv, d7, kG, kH, K, L, N, O, d8, h, i, j, k, l int32
	var n, o, p, kI, d9, ea, eb, ec, ed, ee, ef, kJ, kK, kL, qr, qs int32
	var kM, kN, qt, qu, qv, qw, kO, cw, af, ag, ah, ai, eg, cx, cy, cz int32
	var cA, cB, cC, cD, cE, kP, cF, a5, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var kQ, kR, eh, ei, ej, ek, el, em, en, eo, ep, a6, a7, a8, ar, a9 int32
	var ba, bb, bc, bd, be, kS, kT, eq, er, es, et, eu, ev, ew, ex, ey int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, kU, kV, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, bf, bg, bh, bi, bj, bk, bl, bm, kW, kX, cX, cY, cZ int32
	var c0, c1, c2, c3, kY, kZ, k0, k1, k2, k3, k4, k5, bn, bo, bp, bq int32
	var br, bs, bt, bu, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var as, aP, at, li, lj, lk, ll, c4, lm, ln, c5, lo, lp, c6, lq, lr int32
	var bO int32
	var qx, qy int64
	var ls, qz float64
	_, _, _, _, _, _ = lC, lI, lL, mu, mz, qv
	bP = 0
	lt = m.G0
	b = lt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ez = m.G1
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qy
	if l3 == bP {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto x
	}
	if c7 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 81984
	lI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bF
	}
	eW = aQ + 7696
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	if l2 < 1 {
		goto bH
	}
	eX = 3
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eX
	if l2 < 1 {
		goto bJ
	}
	eY = aQ + 29060
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	lJ = m.G16
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, aQ+106803, b)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eZ {
		goto y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = e0
	if e0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	e3 = m.G1
	Fn8606(m, e3+81781, 206, e3+1614)
	a = m.M
	bO = 0
m:
	m.G0 = b + 144
	return bO
j:
	li = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < li {
		goto Y
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lj
	if lj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	if at == 0 {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lk {
		goto A
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ll
	if ll != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c4 == 0 {
		goto B
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto B
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c5 == 0 {
		goto C
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto C
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c6 == 0 {
		bO = as
		goto m
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		bO = as
		goto m
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		bO = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bO = as
	goto m
D:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto Z
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k7
	if k7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if bq == 0 {
		goto E
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k8 {
		goto E
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k9
	if k9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < la {
		goto F
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lb
	if lb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bu == 0 {
		goto G
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lc {
		goto G
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ld
	if ld != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	le = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < le {
		goto H
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lf
	if lf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if br == 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lg {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lh
	if lh != 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	as = bn
	aP = bo
	at = bp
	goto j
aa:
	bn = 0
	bo = kZ
	bp = k0
	bq = k1
	br = k2
	bs = k3
	bt = k4
	bu = k5
	goto D
n:
	kY = m.G1
	Fn8606(m, kY+81781, c3, kY+1614)
	a = m.M
	kZ = cX
	k0 = cY
	k1 = cZ
	k2 = 0
	k3 = c0
	k4 = c1
	k5 = c2
	goto aa
o:
	kW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kW {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kX
	if kX != 0 {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	cX = bg
	cY = bh
	cZ = bi
	c0 = bj
	c1 = bk
	c2 = bl
	c3 = bm
	goto n
f:
	if aH == 0 {
		cX = aI
		cY = aJ
		cZ = aK
		c0 = aL
		c1 = aM
		c2 = aN
		c3 = aO
		goto n
	}
	bf = aH
	bg = aI
	bh = aJ
	bi = aK
	bj = aL
	bk = aM
	bl = aN
	bm = aO
	goto o
ab:
	kU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kU {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kV
	if kV != 0 {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cO
	aI = cP
	aJ = cQ
	aK = cR
	aL = cS
	aM = cT
	aN = cU
	aO = cW
	goto f
ac:
	if ex == 0 {
		aH = eq
		aI = er
		aJ = es
		aK = et
		aL = eu
		aM = ev
		aN = ew
		aO = ey
		goto f
	}
	cO = eq
	cP = er
	cQ = es
	cR = et
	cS = eu
	cT = ev
	cU = ew
	cV = ex
	cW = ey
	goto ab
g:
	kS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kS {
		goto ad
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kT
	if kT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	eq = a6
	er = a7
	es = be
	et = a8
	eu = a9
	ev = ba
	ew = bb
	ex = bc
	ey = bd
	goto ac
ae:
	if ei != 0 {
		goto bL
	}
	aH = eh
	aI = ej
	aJ = ep
	aK = ek
	aL = el
	aM = em
	aN = en
	aO = eo
	goto f
p:
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kQ {
		goto af
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kR
	if kR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	eh = cF
	ei = cN
	ej = cG
	ek = cH
	el = cI
	em = cJ
	en = cK
	eo = cL
	ep = cM
	goto ae
q:
	kP = 0
	cF = kP
	a5 = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
	cM = cE
	cN = kP
	goto p
c:
	eg = 0
	cx = af
	cy = d
	cz = ag
	cA = eg
	cB = eg
	cC = eg
	cD = ah
	cE = ai
	goto q
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kK {
		goto ah
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kL
	if kL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	qr = m.G5
	qs = Fn8605(m)
	a = m.M
	if qs != 0 {
		kO = qr
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	kM = m.G1
	if au != 0 {
		goto bN
	}
	kN = 29060
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kM + kN
	qt = m.G34
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, kM+55889, b+64)
	a = m.M
	qw = m.G5
	kO = qw
bM:
	cw = 0
	eq = 0
	er = d
	es = kO
	et = cw
	eu = cw
	ev = cw
	ew = cw
	ex = au
	ey = 249
	goto ac
I:
	ef = 0
	a6 = d9
	a7 = d
	a8 = ef
	ar = ea
	a9 = eb
	ba = ef
	bb = ef
	bc = ec
	bd = ed
	be = ee
	goto g
a:
	kI = m.G1
	Fn8606(m, kI+81781, h, kI+1614)
	a = m.M
	kZ = i
	k0 = j
	k1 = k
	k2 = l
	k3 = n
	k4 = o
	k5 = p
	goto aa
b:
	d8 = 0
	h = K
	i = d
	j = L
	k = N
	l = d8
	n = d8
	o = O
	p = d8
	goto a
ai:
	kH = 0
	K = 254
	L = kG
	N = kH
	O = kH
	goto b
J:
	K = 256
	L = cv
	N = cv
	O = d7
	goto b
aj:
	h = kF
	i = F
	j = R
	k = c
	l = jz
	n = P
	o = f
	p = Q
	goto a
r:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	h = co
	i = cp
	j = cq
	k = cr
	l = 0
	n = cs
	o = ct
	p = cu
	goto a
d:
	pT = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[101])))
	if r == jV {
		goto bP
	}
	jW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pU = m.G27
	if jW != pU {
		goto bQ
	}
	pV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = pV & 1
ak:
	if d1 == 0 {
		goto bR
	}
bP:
	pY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[106])))
	pZ = m.G5
	if d2 == pZ {
		goto bS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(jZ)+84))
	p1 = m.G33
	if jZ == p1 {
		goto al
	}
	if p0&268435456 == 0 {
		goto al
	}
bS:
	p2 = m.Env.PyNumber_Remainder(m, d2, t)
	a = m.M
	a2 = p2
bT:
	d3 = 303
	if a2 != 0 {
		goto bU
	}
	aF = d3
	aG = 0
h:
	h = aF
	i = t
	j = r
	k = G
	l = aG
	n = H
	o = I
	p = J
	goto a
am:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	G = jP
	H = jQ
	I = jR
	J = jS
	r = jT
	t = jU
	goto d
an:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if ib != 0 {
		goto bV
	}
	if 1073741823 < aA {
		goto ao
	}
	ic = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	oJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[107])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[107])))
	C = oL
k:
	oM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oN = m.G27
	if oM != oN {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	if ie <= 1073741823 {
		goto bX
	}
	q = C
K:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto ap
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
bY:
	im = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dM = 0
	f = m.Env.PyObject_VectorcallMethod(m, oR, b+112, int32(-2147483646), dM)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		goto aq
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	if io != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	oS = m.G5
	if f != 0 {
		goto bZ
	}
	dN = 0
	h = 259
	i = q
	j = oS
	k = c
	l = dN
	n = dN
	o = dN
	p = dM
	goto a
i:
	cc = 0
	bn = e
	bo = d
	bp = aV
	bq = aW
	br = cc
	bs = cc
	bt = cc
	bu = cc
	goto D
ar:
	ia = 0
	K = 292
	L = g
	N = ia
	O = ia
	goto b
L:
	dJ = 0
	bf = dF
	bg = d
	bh = dG
	bi = dJ
	bj = dH
	bk = dJ
	bl = dJ
	bm = dI
	goto o
as:
	h9 = 0
	K = 293
	L = g
	N = h9
	O = h9
	goto b
s:
	K = b9
	L = ca
	N = cb
	O = 0
	goto b
t:
	h8 = m.G1
	Fn8606(m, h8+81781, 237, h8+1614)
	a = m.M
	as = 0
	aP = d
	at = g
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e6 = b + 116
	e7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[104])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[105])))
	if di != lP {
		goto b0
	}
	e8 = 24
b1:
	e9 = *(*int32)(unsafe.Add(a, uint32(bY+e8)))
	if e9 == 0 {
		goto at
	}
	lS = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bY, e6, -2147483646, 0)
	a = m.M
	T = lS
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto au
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	if T == 0 {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eR
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.Env.PyObject_VectorcallMethod(m, lV, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto N
	}
	dj = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		ff = dj
		goto b4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe
b4:
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	if e == 0 {
		goto t
	}
	lW = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != lW {
		goto b5
	}
	lX = m.G27
	if bZ != lX {
		goto b6
	}
	lY = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[111])))
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lZ)+76))
	if fi == 0 {
		goto b7
	}
	l4 = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, d)
	a = m.M
	fj = l4
b8:
	fk = 0
	l6 = m.G5
	if fk <= fj {
		goto b9
	}
	K = 241
	L = l6
	N = fk
	O = 0
	goto b
ca:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto cb
	}
	lM = m.G20
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, e4, lN)
	a = m.M
	if lO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e5 = Fn8602(m, dh)
	a = m.M
	if e5 == 0 {
		goto t
	}
	aR = e5
	goto M
u:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
cd:
	eU = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[102])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[103])))
	lH = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lG, dh, lH)
	a = m.M
	if bv == 0 {
		goto ca
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eV {
		aR = bv
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eV + 1
	aR = bv
	goto M
U:
	switch l2 + -1 {
	case 0:
		dd = 0
		de = bP
		goto av
	case 1:
		eL = bP
		goto aw
	case 2:
		goto ce
	default:
		goto bE
	}
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto l
V:
	lu = m.G1
	lv = Fn8707(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+81984)
	a = m.M
	if lv < 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eD != 0 {
		db = eD
		goto cf
	}
	lw = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[101])))
	eE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eE {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eE + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	db = bQ
cf:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eF != 0 {
		dc = eF
		goto ch
	}
	lx = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < eG {
		goto ci
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = eG + 1
ci:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	dc = eH
ch:
	if l2 != 0 {
		d = db
		g = dc
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lz != 0 {
		d = db
		g = dc
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 81984
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 107423
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+106803, b+80)
	a = m.M
	goto x
W:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	goto V
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eB + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	goto W
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eA + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	goto X
av:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eN {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eN + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	if dd != 0 {
		dg = dd
		goto cn
	}
	lD = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[101])))
	eO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	dg = bV
cn:
	if de != 0 {
		d = dg
		g = de
		goto u
	}
	lE = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < eP {
		goto cp
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = eP + 1
cp:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	d = dg
	g = eQ
	goto u
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	dd = bU
	de = eL
	goto av
ce:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eK + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	eL = bT
	goto aw
bF:
	eW = aQ + 8377
	goto bG
bH:
	eX = 1
	goto bI
bJ:
	eY = aQ + 107423
	goto bK
at:
	lT = m.Env.PyObject_VectorcallDict(m, bY, e6, int32(-2147483646), int32(0))
	a = m.M
	T = lT
	goto b2
b0:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(di)+85)))
	if lQ&8 == 0 {
		goto at
	}
	lR = *(*int32)(unsafe.Add(a, uint32(di)+28))
	e8 = lR
	goto b1
b5:
	n4 = m.G27
	if bZ != n4 {
		goto ax
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n6 = m.G27
	if n5 != n6 {
		goto ax
	}
	b4 = 0
	G = b4
	H = b4
	I = b4
	J = b4
	r = g
	t = d
	goto d
b6:
	md = m.G25
	if bZ == md {
		goto ay
	}
	me = m.G25
	mf = m.Env.PyType_IsSubtype(m, bZ, me)
	a = m.M
	if mf != 0 {
		goto ay
	}
	ft = 0
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mg)+84))
	if fu < ft {
		gc = fu
		goto az
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[112])))
	mj = m.Env.PyObject_HasAttrWithError(m, d, mi)
	a = m.M
	mk = m.G5
	b0 = 0
	switch mj + 1 {
	case 0:
		h = 247
		i = d
		j = mk
		k = ft
		l = b0
		n = b0
		o = b0
		p = b0
		goto a
	case 1:
		goto cs
	default:
	}
ay:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fv + 1
ct:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	s = m.Env.PyObject_VectorcallMethod(m, mm, b+112, int32(-2147483647), dk)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	mn = m.G5
	if s != 0 {
		goto cu
	}
	K = 249
	L = mn
	N = dk
	O = 0
	goto b
b7:
	l5 = m.Env.PyObject_SetAttr(m, e, fh, d)
	a = m.M
	fj = l5
	goto b8
b9:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[113])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[114])))
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l7)+76))
	if fo == 0 {
		goto cv
	}
	l8 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, e, fn, fm)
	a = m.M
	fp = l8
cw:
	fq = 0
	ma = m.G5
	if fq <= fp {
		goto cx
	}
	K = 242
	L = ma
	N = fq
	O = 0
	goto b
cv:
	l9 = m.Env.PyObject_SetAttr(m, e, fn, fm)
	a = m.M
	fp = l9
	goto cw
cx:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	fs = 0
	mb = m.G5
	if 1073741823 < fr {
		aV = mb
		aW = fs
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
	mc = m.G5
	aV = mc
	aW = fs
	goto i
az:
	if gc&268435456 == 0 {
		goto cy
	}
	gd = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[102])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[115])))
	mV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, mU, dq, mV)
	a = m.M
	if bA == 0 {
		goto cz
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		X = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge + 1
	X = bA
aB:
	m1 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[116])))
	m2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gi == 0 {
		goto cA
	}
	m3 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, X, gh)
	a = m.M
	Y = m3
cB:
	m5 = m.G5
	if Y != 0 {
		goto cC
	}
	bB = 0
	cO = bB
	cP = d
	cQ = m5
	cR = bB
	cS = bB
	cT = bB
	cU = bB
	cV = X
	cW = 254
	goto ab
cs:
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	gc = mT
	goto az
cu:
	fy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mo = m.G13
	if fy == mo {
		goto cD
	}
	mp = m.G11
	if fy != mp {
		goto cE
	}
	fz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fz != 2 {
		bw = fz
		goto aC
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fB {
		fC = fA
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fB + 1
	mq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fC = mq
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if fD <= 1073741823 {
		fK = fD
		do = dl
		fL = b1
		goto aD
	}
	bx = dl
	by = b1
aE:
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		U = bx
		V = by
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN == 0 {
		fT = s
		fU = bx
		fV = by
		goto aF
	}
	U = bx
	V = by
v:
	mG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[111])))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if fX == 0 {
		goto cG
	}
	mI = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, e, fW, V)
	a = m.M
	fY = mI
cH:
	fZ = 0
	mK = m.G5
	f0 = 249
	if fZ <= fY {
		goto cI
	}
	d9 = fZ
	ea = U
	eb = 0
	ec = V
	ed = f0
	ee = mK
	goto I
aF:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	U = fU
	V = fV
	goto v
cE:
	mB = m.G5
	S = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if S != 0 {
		goto cJ
	}
	af = s
	ag = 0
	ah = 249
	ai = mB
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(do))) = fK + 1
	bx = do
	by = fL
	goto aE
cK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fI + 1
cL:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741824 <= fJ {
		bx = dn
		by = b2
		goto aE
	}
	fK = fJ
	do = dn
	fL = b2
	goto aD
aC:
	if bw < 3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mr = m.G1
	ms = m.G34
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, mr+106887, b+32)
	a = m.M
	mv = m.G5
	af = s
	ag = 0
	ah = 249
	ai = mv
	goto c
cD:
	fE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fE == 2 {
		goto cK
	}
	bw = fE
	goto aC
cM:
	dm = 0
	fF = 249
	mw = m.G5
	if bw < dm {
		af = s
		ag = dm
		ah = fF
		ai = mw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	fG = m.G1
	if bw == 1 {
		goto cN
	}
	fH = 29060
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	mx = m.G34
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, fG+55889, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 107423
	goto cO
cJ:
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fO {
		goto aG
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fP
	if fP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	mC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	au = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if au == 0 {
		kJ = 0
		goto ag
	}
	bz = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bz == 0 {
		kJ = 1
		goto ag
	}
	fQ = 0
	mD = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	mE = Fn8600(m, mD, 2)
	a = m.M
	mF = m.G5
	if !(fQ <= mE) {
		d9 = S
		ea = bz
		eb = fQ
		ec = au
		ed = 249
		ee = mF
		goto I
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		U = bz
		V = au
		goto v
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		U = bz
		V = au
		goto v
	}
	fT = S
	fU = bz
	fV = au
	goto aF
cG:
	mJ = m.Env.PyObject_SetAttr(m, e, fW, V)
	a = m.M
	fY = mJ
	goto cH
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	mL = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[114])))
	mM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(mM)+76))
	if f4 == 0 {
		goto cP
	}
	mN = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, e, f3, U)
	a = m.M
	f5 = mN
cQ:
	f6 = 0
	mP = m.G5
	if f6 <= f5 {
		goto cR
	}
	f7 = 0
	d9 = f6
	ea = U
	eb = f7
	ec = f7
	ed = f0
	ee = mP
	goto I
cP:
	mO = m.Env.PyObject_SetAttr(m, e, f3, U)
	a = m.M
	f5 = mO
	goto cQ
cR:
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	gb = 0
	mQ = m.G5
	if 1073741823 < ga {
		aV = mQ
		aW = gb
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ga + 1
	mR = m.G5
	aV = mR
	aW = gb
	goto i
cy:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[117])))
	nv = m.G5
	ak = Fn8590(m, nu)
	a = m.M
	if ak != 0 {
		goto cS
	}
	gL = 0
	K = 280
	L = nv
	N = gL
	O = gL
	goto b
cz:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cT
	}
	mW = m.G20
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.G5
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gf, mX)
	a = m.M
	if mZ == 0 {
		kG = mY
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	m0 = m.G5
	gg = Fn8602(m, dq)
	a = m.M
	if gg == 0 {
		kG = m0
		goto ai
	}
	X = gg
	goto aB
cA:
	m4 = m.Env.PyObject_GetAttr(m, X, gh)
	a = m.M
	Y = m4
	goto cB
cC:
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	m6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m7 = m.G32
	if m6 == m7 {
		goto cU
	}
	gq = b + 116
	bC = Y
	aS = 0
	gr = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	c = Fn8592(m, bC, gq, gr)
	a = m.M
	if aS == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gs {
		goto O
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gt
	if gt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	gu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gu {
		goto aK
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gv
	if gv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	gw = 0
	m8 = m.G5
	if c != 0 {
		goto cW
	}
	K = 254
	L = m8
	N = 0
	O = gw
	goto b
cU:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gl {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gl + 1
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gm {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gm + 1
cY:
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto aL
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	gq = b + 112
	bC = dr
	aS = ds
	gr = 2
	goto cV
cW:
	m9 = m.G5
	if c != m9 {
		goto cZ
	}
	na = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[118])))
	nb = m.G5
	if dt == nb {
		goto c0
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(gx)+84))
	nd = m.G33
	if gx == nd {
		goto aM
	}
	if nc&268435456 == 0 {
		goto aM
	}
c0:
	ne = m.Env.PyNumber_Remainder(m, dt, d)
	a = m.M
	aT = ne
c1:
	ng = m.G5
	if aT == 0 {
		cv = ng
		d7 = gw
		goto J
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	nh = m.G34
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	bD = Fn8592(m, ni, b+116, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aN:
	nj = m.G5
	if bD == 0 {
		cv = nj
		d7 = gy
		goto J
	}
	du = 0
	Fn8638(m, bD, du, du)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(bD)))
	nk = m.G5
	if 1073741823 < gB {
		cv = nk
		d7 = du
		goto J
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gC
	gD = 256
	aj = 0
	b3 = m.G5
	if gC == aj {
		cn = bD
		co = gD
		cp = d
		cq = b3
		cr = b3
		cs = aj
		ct = aj
		cu = aj
		goto r
	}
	h = gD
	i = d
	j = b3
	k = b3
	l = aj
	n = aj
	o = aj
	p = aj
	goto a
cZ:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gE + 1
c2:
	gF = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gG = 0
	x = m.Env.PyObject_VectorcallMethod(m, nm, b+112, int32(-2147483646), gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gH {
		goto aO
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gI
	if gI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	nn = m.G5
	if x != 0 {
		goto c3
	}
	K = 258
	L = nn
	N = c
	O = gG
	goto b
aM:
	nf = m.Env.PyUnicode_Format(m, dt, d)
	a = m.M
	aT = nf
	goto c1
c3:
	no = m.G26
	if x == no {
		goto aP
	}
	np = m.G14
	if x == np {
		goto aP
	}
	nq = m.G5
	if x != nq {
		goto c4
	}
aP:
	nr = m.G26
	ib = base.B2i32(x == nr)
	goto an
c4:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ns = m.G5
	if gJ <= gK {
		ib = gK
		goto an
	}
	dv = 0
	eh = dv
	ei = x
	ej = d
	ek = c
	el = dv
	em = gJ
	en = dv
	eo = 258
	ep = ns
	goto ae
cS:
	nw = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[120])))
	nx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gN == 0 {
		goto c5
	}
	ny = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ak, gM)
	a = m.M
	av = ny
c6:
	nA = m.G5
	if av != 0 {
		goto c7
	}
	dF = ak
	dG = nA
	dH = 0
	dI = 280
	goto L
c5:
	nz = m.Env.PyObject_GetAttr(m, ak, gM)
	a = m.M
	av = nz
	goto c6
c7:
	gO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	gQ = m.Env.PyObject_IsInstance(m, d, av)
	a = m.M
	nB = m.G5
	if gQ == -1 {
		af = av
		ag = 0
		ah = 280
		ai = nB
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gR {
		goto aR
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gS
	if gS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	if gQ == 0 {
		goto c8
	}
	nC = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[121])))
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if gU == 0 {
		goto c9
	}
	nE = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	al = nE
da:
	nG = m.G5
	if al != 0 {
		goto db
	}
	gV = 0
	K = 281
	L = nG
	N = gV
	O = gV
	goto b
c8:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn8592(m, n1, b+116, -2147483647)
	a = m.M
	hd = 286
	n2 = m.G5
	if bE == dw {
		b9 = hd
		ca = n2
		cb = dw
		goto s
	}
	dx = 0
	Fn8638(m, bE, dx, dx)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bE)))
	n3 = m.G5
	if 1073741823 < he {
		b9 = hd
		ca = n3
		cb = dx
		goto s
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hf
	hg = 286
	W = 0
	hh = m.G5
	if hf == W {
		cn = bE
		co = hg
		cp = d
		cq = hh
		cr = W
		cs = W
		ct = W
		cu = W
		goto r
	}
	h = hg
	i = d
	j = hh
	k = W
	l = W
	n = W
	o = W
	p = W
	goto a
c9:
	nF = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	al = nF
	goto da
db:
	nH = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[111])))
	nI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gX == 0 {
		goto dc
	}
	nJ = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, e, gW, al)
	a = m.M
	gY = nJ
dd:
	gZ = 0
	nL = m.G5
	if gZ <= gY {
		goto de
	}
	af = al
	ag = gZ
	ah = 281
	ai = nL
	goto c
dc:
	nK = m.Env.PyObject_SetAttr(m, e, gW, al)
	a = m.M
	gY = nK
	goto dd
de:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		goto aS
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	nM = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[123])))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if g3 == 0 {
		goto df
	}
	nO = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, d, g2)
	a = m.M
	am = nO
dg:
	nQ = m.G5
	if am != 0 {
		goto dh
	}
	g4 = 0
	K = 282
	L = nQ
	N = g4
	O = g4
	goto b
df:
	nP = m.Env.PyObject_GetAttr(m, d, g2)
	a = m.M
	am = nP
	goto dg
dh:
	nR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[114])))
	nS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+76))
	if g6 == 0 {
		goto di
	}
	nT = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, e, g5, am)
	a = m.M
	g7 = nT
dj:
	g8 = 0
	nV = m.G5
	if g8 <= g7 {
		goto dk
	}
	af = am
	ag = g8
	ah = 282
	ai = nV
	goto c
di:
	nU = m.Env.PyObject_SetAttr(m, e, g5, am)
	a = m.M
	g7 = nU
	goto dj
dk:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aT
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	hc = 0
	nW = m.G5
	if 1073741823 < hb {
		aV = nW
		aW = hc
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hb + 1
	nX = m.G5
	aV = nX
	aW = hc
	goto i
ax:
	hi = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[102])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[117])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, n7, dy, n8)
	a = m.M
	if bF == 0 {
		goto dl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hj {
		Z = bF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hj + 1
	Z = bF
aU:
	oc = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[120])))
	od = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if hn == 0 {
		goto dm
	}
	oe = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, Z, hm)
	a = m.M
	aw = oe
dn:
	if aw != 0 {
		goto do
	}
	dA = Z
	dB = 292
aV:
	af = dA
	ag = 0
	ah = dB
	ai = g
	goto c
dl:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dp
	}
	n9 = m.G20
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, hk, oa)
	a = m.M
	if ob == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hl = Fn8602(m, dy)
	a = m.M
	if hl == 0 {
		goto ar
	}
	Z = hl
	goto aU
dm:
	of = m.Env.PyObject_GetAttr(m, Z, hm)
	a = m.M
	aw = of
	goto dn
dq:
	h7 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h7
	ap = 0
	if h7 != 0 {
		G = ap
		H = ap
		I = ap
		J = ap
		r = b7
		t = aU
		goto d
	}
	jO = g
	jP = ap
	jQ = ap
	jR = ap
	jS = ap
	jT = b7
	jU = aU
	goto am
aW:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn8592(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn8638(m, bH, dE, dE)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h4 {
		b9 = h3
		ca = g
		cb = dE
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h5
	h6 = 299
	ab = 0
	if h5 != 0 {
		h = h6
		i = d
		j = g
		k = ab
		l = ab
		n = ab
		o = ab
		p = ab
		goto a
	}
	cn = bH
	co = h6
	cp = d
	cq = g
	cr = ab
	cs = ab
	ct = ab
	cu = ab
	goto r
dr:
	hL = 0
	aU = Fn8723(m, an, ay, hL)
	a = m.M
	if aU != 0 {
		goto ds
	}
	b5 = 0
	cF = ay
	a5 = an
	cG = d
	cH = hL
	cI = b5
	cJ = b5
	cK = b5
	cL = hK
	cM = g
	cN = b5
	goto p
do:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ho {
		goto aX
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hp
	if hp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	hq = 0
	hr = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if hr == -1 {
		dF = aw
		dG = g
		dH = hq
		dI = 292
		goto L
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hs {
		goto aY
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ht
	if ht != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	if hr == 0 {
		goto aW
	}
	hu = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[102])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[117])))
	oh = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, og, dz, oh)
	a = m.M
	if bG == 0 {
		goto dt
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hv {
		aa = bG
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hv + 1
	aa = bG
aZ:
	ol = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[120])))
	om = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hz == 0 {
		goto du
	}
	on = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	ax = on
dv:
	if ax != 0 {
		goto dw
	}
	dF = aa
	dG = g
	dH = hq
	dI = 293
	goto L
dt:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	oi = m.G20
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hw, oj)
	a = m.M
	if ok == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn8602(m, dz)
	a = m.M
	if hx == 0 {
		goto as
	}
	aa = hx
	goto aZ
du:
	oo = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	ax = oo
	goto dv
dw:
	hA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	hC = m.Env.PyObject_IsInstance(m, g, ax)
	a = m.M
	if hC == -1 {
		dA = ax
		dB = 293
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto a1
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if hC == 0 {
		goto aW
	}
	op = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[121])))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if hG == 0 {
		goto dy
	}
	or = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, d, hF)
	a = m.M
	an = or
dz:
	if an != 0 {
		goto dA
	}
	hH = 0
	K = 295
	L = g
	N = hH
	O = hH
	goto b
dy:
	os = m.Env.PyObject_GetAttr(m, d, hF)
	a = m.M
	an = os
	goto dz
dA:
	ot = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[123])))
	ou = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hJ == 0 {
		goto dB
	}
	ov = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, g, hI)
	a = m.M
	ay = ov
dC:
	hK = 295
	if ay != 0 {
		goto dr
	}
	dA = an
	dB = hK
	goto aV
dB:
	ow = m.Env.PyObject_GetAttr(m, g, hI)
	a = m.M
	ay = ow
	goto dC
ds:
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	hO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	ox = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[121])))
	oy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hR == 0 {
		goto dD
	}
	oz = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, g, hQ)
	a = m.M
	ao = oz
dE:
	if ao != 0 {
		goto dF
	}
	hU = 0
dG:
	b6 = 0
	a6 = hU
	a7 = d
	a8 = b6
	ar = aU
	a9 = b6
	ba = b6
	bb = b6
	bc = 0
	bd = 296
	be = g
	goto g
dD:
	oA = m.Env.PyObject_GetAttr(m, g, hQ)
	a = m.M
	ao = oA
	goto dE
dH:
	hV = 0
	b7 = Fn8723(m, ao, az, hV)
	a = m.M
	if b7 != 0 {
		goto dI
	}
	dC = 0
	cF = ao
	a5 = az
	cG = d
	cH = hV
	cI = dC
	cJ = dC
	cK = dC
	cL = 296
	cM = g
	cN = aU
	goto p
dF:
	oB = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[123])))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hT == 0 {
		goto dJ
	}
	oD = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, d, hS)
	a = m.M
	az = oD
dK:
	if az != 0 {
		goto dH
	}
	hU = ao
	goto dG
dJ:
	oE = m.Env.PyObject_GetAttr(m, d, hS)
	a = m.M
	az = oE
	goto dK
dI:
	hW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hW {
		goto a4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto a5
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if h2 <= 1073741823 {
		goto dq
	}
	b8 = 0
	G = b8
	H = b8
	I = b8
	J = b8
	r = b7
	t = aU
	goto d
bV:
	if 1073741823 < aA {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	if aA == 1073741823 {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		C = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = x
	goto k
a7:
	if 1073741823 < dL {
		q = cd
		goto K
	}
	ii = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ii
	if ii != 0 {
		q = cd
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = cd
	goto K
bW:
	oO = m.G5
	ih = m.Env.PyNumber_Long(m, C)
	a = m.M
	if ih != 0 {
		goto dL
	}
	af = C
	ag = c
	ah = 258
	ai = oO
	goto c
bX:
	ig = ie + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ig
	dL = ig
	cd = C
	goto a7
dL:
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	dL = oP
	cd = ih
	goto a7
bZ:
	oT = m.G26
	if f == oT {
		goto a8
	}
	oU = m.G14
	if f == oU {
		goto a8
	}
	oV = m.G5
	if f != oV {
		goto dM
	}
a8:
	oW = m.G26
	is = base.B2i32(f == oW)
dN:
	if is == 0 {
		goto dO
	}
	oY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oZ = m.G27
	if oY != oZ {
		goto dP
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		bI = f
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = it + 1
	bI = f
a9:
	pC = m.G5
	ju = *(*int32)(unsafe.Add(a, uint32(pC)))
	if ju <= 1073741823 {
		goto dQ
	}
	F = q
	P = 0
	Q = 0
	R = bI
e:
	jx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jx {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jx + 1
dR:
	jy = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	jz = 0
	z = m.Env.PyObject_VectorcallMethod(m, pE, b+112, int32(-2147483646), jz)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jA {
		goto ba
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jB
	if jB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if z != 0 {
		goto dS
	}
	kF = 277
	goto aj
dM:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	oX = m.G5
	if ip <= iq {
		is = iq
		goto dN
	}
	ir = 0
	h = 260
	i = q
	j = oX
	k = c
	l = ir
	n = ip
	o = f
	p = ir
	goto a
P:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	F = dW
	P = dX
	Q = dY
	R = dZ
	goto e
dO:
	o1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[113])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[113])))
	D = o3
dT:
	o4 = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < ix {
		goto bb
	}
	o5 = m.G5
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = iy
	if iy != 0 {
		goto bb
	}
	o6 = m.G5
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
bb:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iz {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iz + 1
dU:
	iA = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dP = 0
	A = m.Env.PyObject_VectorcallMethod(m, o8, b+112, int32(-2147483646), dP)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bc
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	if A != 0 {
		goto dV
	}
	iD = 0
	h = 264
	i = q
	j = D
	k = c
	l = iD
	n = dP
	o = f
	p = iD
	goto a
dP:
	o0 = m.G5
	iu = m.Env.PyNumber_Long(m, f)
	a = m.M
	if iu != 0 {
		bI = iu
		goto a9
	}
	iv = 0
	h = 261
	i = q
	j = o0
	k = c
	l = iv
	n = iv
	o = f
	p = dM
	goto a
dV:
	o9 = m.G26
	if A == o9 {
		goto bd
	}
	pa = m.G14
	if A == pa {
		goto bd
	}
	pb = m.G5
	if A != pb {
		goto dW
	}
bd:
	pc = m.G26
	iG = base.B2i32(A == pc)
dX:
	if iG != 0 {
		goto dY
	}
	u = q
	y = A
	v = D
dZ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i4 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
d0:
	i5 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dT = 0
	w = m.Env.PyObject_VectorcallMethod(m, pm, b+112, int32(-2147483646), dT)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto be
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i7
	if i7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
be:
	if w != 0 {
		goto d1
	}
	h = 270
	i = u
	j = v
	k = c
	l = dT
	n = 0
	o = f
	p = y
	goto a
dW:
	iE = 0
	iF = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if iE <= iF {
		iG = iF
		goto dX
	}
	h = 265
	i = q
	j = D
	k = c
	l = iE
	n = 0
	o = f
	p = A
	goto a
bf:
	h = jr
	i = js
	j = D
	k = c
	l = 0
	n = jt
	o = f
	p = E
	goto a
bg:
	jr = jq
	js = q
	jt = 0
	goto bf
dY:
	pd = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[128])))
	pe = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if iI == 0 {
		goto d2
	}
	pf = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, A, iH)
	a = m.M
	aB = pf
d3:
	if aB != 0 {
		goto d4
	}
	h = 266
	i = q
	j = D
	k = c
	l = 0
	n = dP
	o = f
	p = A
	goto a
d2:
	pg = m.Env.PyObject_GetAttr(m, A, iH)
	a = m.M
	aB = pg
	goto d3
d4:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[129])))
	E = Fn8599(m, aB, pi)
	a = m.M
	if E == 0 {
		dQ = 0
		a6 = dQ
		a7 = q
		a8 = c
		ar = aB
		a9 = dQ
		ba = f
		bb = A
		bc = dQ
		bd = 266
		be = D
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iJ {
		goto bh
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iK
	if iK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bh:
	iL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iL {
		goto bi
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iM
	if iM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bi:
	iN = m.Env.PyObject_Size(m, E)
	a = m.M
	if iN == -1 {
		jq = 267
		goto bg
	}
	ls = m.Env.Pow(m, float64(10), base.F64_convert_i32_s(iN))
	a = m.M
	aX = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aX == 0 {
		jq = 268
		goto bg
	}
	iO = 268
	dR = 0
	aC = Fn8734(m, q, aX, dR)
	a = m.M
	if aC == 0 {
		cx = aX
		cy = q
		cz = c
		cA = dR
		cB = f
		cC = E
		cD = iO
		cE = D
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bj:
	pj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pk = m.G27
	if pj != pk {
		goto d5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iR {
		aD = E
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iR + 1
	aD = E
bk:
	ce = Fn8735(m, aC, aD)
	a = m.M
	if ce != 0 {
		goto d6
	}
	cF = 0
	a5 = aD
	cG = q
	cH = c
	cI = dR
	cJ = f
	cK = E
	cL = iO
	cM = D
	cN = aC
	goto p
d5:
	iS = m.Env.PyNumber_Long(m, E)
	a = m.M
	if iS != 0 {
		aD = iS
		goto bk
	}
	dS = 0
	a6 = dS
	a7 = q
	a8 = c
	ar = aC
	a9 = dS
	ba = f
	bb = E
	bc = dS
	bd = 268
	be = D
	goto g
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iT {
		goto bl
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iU
	if iU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bl:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bm
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bm:
	iX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iX {
		goto bn
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iY
	if iY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	aY = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aY == 0 {
		jr = 269
		js = ce
		jt = 0
		goto bf
	}
	iZ = Fn8734(m, D, aY, 1)
	a = m.M
	if iZ == 0 {
		bf = aY
		bg = ce
		bh = D
		bi = c
		bj = 0
		bk = f
		bl = E
		bm = 269
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i0 {
		goto bo
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i1
	if i1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bo:
	i2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i2 {
		goto bp
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i3
	if i3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	u = ce
	y = E
	v = iZ
	goto dZ
d1:
	pn = m.G26
	if w == pn {
		goto bq
	}
	po = m.G14
	if w == po {
		goto bq
	}
	pp = m.G5
	if w != pp {
		goto d7
	}
bq:
	pq = m.G26
	i9 = base.B2i32(w == pq)
d8:
	if i9 != 0 {
		goto d9
	}
	F = u
	P = w
	Q = y
	R = v
	goto e
d7:
	i8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= i8 {
		i9 = i8
		goto d8
	}
	h = 271
	i = u
	j = v
	k = c
	l = 0
	n = w
	o = f
	p = y
	goto a
d9:
	pr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ps = m.G27
	if pr != ps {
		goto ea
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		B = w
		goto eb
	}
	jb = ja + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	jd = w
	dU = jb
ec:
	if 1073741823 < dU {
		goto br
	}
	je = dU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = je
	if je != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	B = jd
eb:
	cf = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[101])))
	jf = Fn8713(m, B, pv)
	a = m.M
	if cf <= jf {
		goto ed
	}
	h = 273
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ea:
	jc = m.Env.PyNumber_Long(m, w)
	a = m.M
	if jc == 0 {
		h = 272
		i = u
		j = v
		k = c
		l = dT
		n = w
		o = f
		p = y
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(w)))
	jd = jc
	dU = pt
	goto ec
ed:
	if jf == 0 {
		goto ee
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[130])))
	py = m.G5
	aZ = m.Env.PyNumber_Power(m, px, B, py)
	a = m.M
	if aZ != 0 {
		goto ef
	}
	h = 274
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ee:
	a0 = m.Env.PyNumber_Negative(m, B)
	a = m.M
	if a0 != 0 {
		goto eg
	}
	h = 276
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ef:
	cg = Fn8723(m, u, aZ, 1)
	a = m.M
	if cg == 0 {
		cx = aZ
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 274
		cE = v
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jg {
		goto bs
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jh
	if jh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		F = cg
		P = B
		Q = y
		R = v
		goto e
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj == 0 {
		dV = u
		dW = cg
		dX = B
		dY = y
		dZ = v
		goto P
	}
	F = cg
	P = B
	Q = y
	R = v
	goto e
eg:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[130])))
	pB = m.G5
	a1 = m.Env.PyNumber_Power(m, pA, a0, pB)
	a = m.M
	if a1 == 0 {
		bf = a0
		bg = u
		bh = v
		bi = c
		bj = B
		bk = f
		bl = y
		bm = 276
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bt:
	ch = Fn8723(m, v, a1, 1)
	a = m.M
	if ch == 0 {
		cx = a1
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 276
		cE = v
		goto q
	}
	jm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	jo = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(jo <= 1073741823) {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jp
	if jp != 0 {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	dV = v
	dW = u
	dX = B
	dY = y
	dZ = ch
	goto P
dQ:
	jv = m.G5
	jw = ju + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	ci = 0
	if jw != 0 {
		F = q
		P = ci
		Q = ci
		R = bI
		goto e
	}
	dV = jv
	dW = q
	dX = ci
	dY = ci
	dZ = bI
	goto P
dS:
	pF = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[131])))
	if z != jC {
		goto eh
	}
	cj = 1
Q:
	jK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jK {
		goto bv
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jL
	if jL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bv:
	if cj != 0 {
		goto ei
	}
	G = c
	H = P
	I = f
	J = Q
	r = R
	t = F
	goto d
eh:
	pG = m.G5
	if z == pG {
		cj = 0
		goto Q
	}
	pH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pI = m.G33
	if pH != pI {
		goto ej
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if pJ != 1 {
		goto ek
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d0 = bJ & 32
	jD = int32(uint32(bJ)>>2) & 7
	if jD == 1 {
		goto el
	}
	if jD != 2 {
		goto em
	}
	if d0 == 0 {
		goto en
	}
	if bJ&64 != 0 {
		goto eo
	}
	jE = 28
ep:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(z+jE))))
	bK = pK
w:
	if bK == 45 {
		jI = 1
		goto eq
	}
ek:
	jI = 0
eq:
	cj = jI
	goto Q
ej:
	pS = m.Env.PyObject_RichCompare(m, z, jC, int32(2))
	a = m.M
	jJ = Fn8714(m, pS)
	a = m.M
	if 0 <= jJ {
		cj = jJ
		goto Q
	}
	aH = z
	aI = F
	aJ = R
	aK = c
	aL = P
	aM = f
	aN = Q
	aO = 277
	goto f
em:
	if d0 == 0 {
		goto er
	}
	if bJ&64 != 0 {
		goto es
	}
	jG = 28
et:
	jH = z + jG
eu:
	pR = *(*int32)(unsafe.Add(a, uint32(jH)))
	bK = pR
	goto w
en:
	pO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO))))
	bK = pP
	goto w
el:
	if d0 == 0 {
		goto ev
	}
	if bJ&64 != 0 {
		goto ew
	}
	jF = 28
ex:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(z+jF))))
	bK = pL
	goto w
eo:
	jE = 20
	goto ep
ev:
	pM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	bK = pN
	goto w
ew:
	jF = 20
	goto ex
er:
	pQ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	jH = pQ
	goto eu
es:
	jG = 20
	goto et
ei:
	ck = m.Env.PyNumber_Negative(m, F)
	a = m.M
	if ck == 0 {
		kF = 278
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jM {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	if jN != 0 {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jO = F
	jP = c
	jQ = P
	jR = f
	jS = Q
	jT = R
	jU = ck
	goto am
bR:
	j6 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[102])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[132])))
	p7 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, p6, d4, p7)
	a = m.M
	if bM == 0 {
		goto ey
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j7 {
		ac = bM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = j7 + 1
	ac = bM
bw:
	qb = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[133])))
	qc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if kb == 0 {
		goto ez
	}
	qd = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, ac, ka)
	a = m.M
	ad = qd
eA:
	if ad != 0 {
		goto eB
	}
	kc = 0
	a6 = kc
	a7 = t
	a8 = G
	ar = ac
	a9 = H
	ba = I
	bb = J
	bc = kc
	bd = 304
	be = r
	goto g
bQ:
	pW = m.G25
	if jW == pW {
		qz = *(*float64)(unsafe.Add(a, uint32(r)+8))
		d1 = base.F64_eq(qz, float64(0))
		goto ak
	}
	jX = 0
	pX = m.Env.PyObject_RichCompare(m, r, jV, int32(2))
	a = m.M
	jY = Fn8714(m, pX)
	a = m.M
	if jX <= jY {
		d1 = jY
		goto ak
	}
	aF = 302
	aG = jX
	goto h
al:
	p3 = m.Env.PyUnicode_Format(m, d2, t)
	a = m.M
	a2 = p3
	goto bT
bU:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	p4 = m.G74
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	bL = Fn8592(m, p5, b+116, -2147483647)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j1 {
		goto bx
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j2
	if j2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	if bL == 0 {
		aF = d3
		aG = j0
		goto h
	}
	cl = 0
	Fn8638(m, bL, cl, cl)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j3 {
		aF = d3
		aG = cl
		goto h
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j4
	j5 = 303
	if j4 == 0 {
		cn = bL
		co = j5
		cp = t
		cq = r
		cr = G
		cs = H
		ct = I
		cu = J
		goto r
	}
	h = j5
	i = t
	j = r
	k = G
	l = cl
	n = H
	o = I
	p = J
	goto a
R:
	aF = 304
	aG = 0
	goto h
ey:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto eC
	}
	p8 = m.G20
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, j8, p9)
	a = m.M
	if qa == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	j9 = Fn8602(m, d4)
	a = m.M
	if j9 == 0 {
		goto R
	}
	ac = j9
	goto bw
ez:
	qe = m.Env.PyObject_GetAttr(m, ac, ka)
	a = m.M
	ad = qe
	goto eA
eB:
	kd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kd {
		goto by
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ke
	if ke != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
by:
	qf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qg = m.G32
	if qf == qg {
		goto eD
	}
	kj = -2147483646
	kk = b + 116
	bN = ad
	a3 = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	aq = Fn8592(m, bN, kk, kj)
	a = m.M
	if a3 == 0 {
		goto S
	}
	kl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kl {
		goto S
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = km
	if km != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	kn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bz:
	if aq == 0 {
		goto R
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[101])))
	kp = Fn8737(m, r, qi)
	a = m.M
	if 0 <= kp {
		goto eF
	}
	aF = 305
	aG = aq
	goto h
eD:
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kf {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kf + 1
eG:
	kg = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = kg + 1
eH:
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kh {
		goto bA
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ki
	if ki != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	kj = 3
	kk = b + 112
	bN = d5
	a3 = d6
	goto eE
eF:
	if kp != 0 {
		goto eI
	}
	ae = aq
T:
	aE = m.Env.PyNumber_InPlaceFloorDivide(m, t, ae)
	a = m.M
	if aE != 0 {
		goto eJ
	}
	ku = 307
	kv = t
eK:
	h = ku
	i = kv
	j = r
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eI:
	cm = m.Env.PyNumber_Negative(m, aq)
	a = m.M
	if cm == 0 {
		aF = 306
		aG = aq
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		ae = cm
		goto T
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		ae = cm
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ae = cm
	goto T
eL:
	kw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kw {
		goto bB
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kx
	if kx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	qj = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[111])))
	qk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qk)+76))
	if kz == 0 {
		goto eM
	}
	ql = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, e, ky, aE)
	a = m.M
	kA = ql
eN:
	if 0 <= kA {
		goto eO
	}
	h = 309
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eJ:
	ks = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ks {
		goto bC
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kt
	if kt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	a4 = m.Env.PyNumber_InPlaceFloorDivide(m, r, ae)
	a = m.M
	if a4 != 0 {
		goto eL
	}
	ku = 308
	kv = aE
	goto eK
eM:
	qm = m.Env.PyObject_SetAttr(m, e, ky, aE)
	a = m.M
	kA = qm
	goto eN
eO:
	qn = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[114])))
	qo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(qo)+76))
	if kC == 0 {
		goto eP
	}
	qp = m.T0[kC].(func(*base.Module, int32, int32, int32) int32)(m, e, kB, a4)
	a = m.M
	kD = qp
eQ:
	if 0 <= kD {
		goto eR
	}
	h = 310
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eP:
	qq = m.Env.PyObject_SetAttr(m, e, kB, a4)
	a = m.M
	kD = qq
	goto eQ
eR:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
eS:
	bn = e
	bo = aE
	bp = a4
	bq = G
	br = ae
	bs = H
	bt = I
	bu = J
	goto D
bN:
	kN = 107423
	goto bO
bL:
	a6 = eh
	a7 = ej
	a8 = ek
	ar = ei
	a9 = el
	ba = em
	bb = en
	bc = 0
	bd = eo
	be = ep
	goto g
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, ln, b, c, lo, lp, d6, lq, lr, ls, d7, d8, lt, cQ, aG, lu int32
	var d9, cR, ea, cS, eb, lv, f, g, h, lw, bK, lx, ec, ed, ly, bL int32
	var cT, aH, lz, lA, ee, lB, lC, ef, eg, lD, eh, ei, ej, ek, el, lE int32
	var em, lF, lG, lH, en, eo, ep, cU, eq, er, es, et, eu, ev, lI, ew int32
	var lJ, lK, lL, ex, ey, ez, bM, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, bN int32
	var eY, lM, eZ, lN, lO, e0, e1, lP, cV, lQ, bl, e2, e3, lR, lS, lT int32
	var e4, T, lU, e5, lV, e6, lW, lX, aI, bO, e7, e8, lY, e9, lZ, l3 int32
	var cW, l4, l5, fa, l6, fb, l7, l8, l9, ma, bP, fc, fd, fe, mb, mc int32
	var at, ff, cX, md, fg, me, fh, mf, mg, bQ, fi, fj, cY, cZ, fk, fl int32
	var fm, mh, c0, mi, bm, fn, fo, mj, mk, ml, fp, c1, c2, fq, mm, fr int32
	var aJ, mn, fs, mo, ft, mp, mq, U, bn, c3, fu, fv, fw, mr, c4, ms int32
	var bo, fx, fy, mt, mu, mv, fz, c5, bp, mw, mx, bR, c6, fA, fB, fC int32
	var fD, aK, fE, bq, fF, my, mz, mA, aL, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, c7, ad, fQ, c8, fR, fS, fT, fU, fV, mB, mC, mD, fW int32
	var mE, c9, mF, br, fX, fY, mG, mH, mI, da, aM, mJ, fZ, mK, f0, mL int32
	var mM, bS, f1, f2, db, f3, f4, f5, f6, mN, dc, mO, bs, f7, f8, mP int32
	var mQ, mR, dd, aN, mS, f9, mT, ga, mU, mV, ae, gb, gc, gd, mW, mX int32
	var a3, bt, ge, gf, de, gg, gh, aO, bT, bU, bV, mY, mZ, bW, gi, gj int32
	var gk, gl, au, m0, gm, gn, aP, m1, gp, gq, df, bX, gr, m2, gs, gt int32
	var aQ, gu, gv, gw, bY, m3, aR, gx, m4, bZ, b0, gy, gz, gA, gB, bu int32
	var a4, gC, gD, gE, aS, gF, gG, gH, gI, gJ, gK, gL, m5, dg, aT, m6 int32
	var gM, dh, gN, di, gO, m7, gP, b1, gQ, m8, m9, gR, gS, dj, na, gT int32
	var nb, nc, gU, gV, nd, ne, gW, gX, dk, A, V, W, X, dl, dm, a5 int32
	var dn, do, dp, b2, av, y, aw, B, a6, Y, nf, ng, gY, nh, dq, gZ int32
	var dr, g0, g1, ds, dt, du, g2, bv, b3, g3, g4, ni, dv, aU, nj, g5 int32
	var dw, g6, nk, nl, nm, g7, dx, g8, nn, bw, bx, by, bz, no, np, nq int32
	var nr, g9, ha, a7, hb, hc, ns, nt, Z, hd, he, hf, nu, nv, nw, nx int32
	var hg, hh, hi, hj, hk, hl, hm, b4, ny, hn, nz, af, nA, ho, dy, nB int32
	var hp, nC, nD, a8, nE, nF, a9, bA, hq, hr, dz, hs, ht, b5, aV, b6 int32
	var ax, dA, hu, hv, hw, hx, hy, hz, nG, bB, bC, hA, hB, nH, nI, nJ int32
	var hC, b7, hD, hE, dB, nK, nL, hF, dC, nM, hG, nN, nO, dD, nP, nQ int32
	var nR, b8, hH, hI, hJ, hK, hL, hM, hN, hO, aW, ay, nS, hP, nT, nU int32
	var nV, nW, nX, dE, hQ, hR, dF, nY, hS, dG, hT, nZ, n0, dH, hU, hV int32
	var b9, hW, hX, hY, ca, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var cb, ia, ib, ic, cc, id, ie, az, ig, cd, ih, ii, ij, ik, il, im int32
	var ag, ah, aa, ai, aj, ak, al, am, an, ce, in, io, F, Q, e, G int32
	var H, I, J, K, bD, cf, ip, iq, cg, ir, is, it, ba, bb, bc, bd int32
	var be, n1, iu, n2, n3, n4, iv, n5, n6, n7, n8, R, iw, ix, iy, iz int32
	var n9, oa, ob, oc, od, dI, iA, iB, oe, dJ, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, ch, of, iL, ci, iM, iN, iO, iP, iQ, iR, S, aA, i int32
	var aX, C, D, E, aY, og, iS, oh, iT, oi, oj, ok, iU, ol, om, on int32
	var oo, bf, iV, iW, iX, iY, iZ, op, oq, i0, i1, or, dK, os, bE, i2 int32
	var i3, ot, ou, ov, dL, aZ, ow, i4, ox, i5, oy, oz, ao, i6, i7, i8 int32
	var i9, oA, oB, cj, dM, ja, jb, jc, jd, je, jf, bF, jg, oC, oD, ck int32
	var jh, ji, jj, jk, jl, cl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, cm, oE, cn, jy, jz, jA, jB, jC, jD, t, d, u, v, w int32
	var x, aB, co, cp, jE, jF, jG, cq, jH, jI, jJ, cr, jK, jL, jM, ap int32
	var dN, oF, jN, jO, jP, dO, jQ, bG, jR, dP, jS, aq, ar, dQ, oG, oH int32
	var jT, oI, dR, oJ, bH, jU, jV, oK, oL, oM, dS, a0, oN, jW, oO, jX int32
	var oP, oQ, ab, jY, jZ, j0, oR, oS, cs, dT, j1, j2, j3, j4, bg, bI int32
	var j5, j6, oT, bJ, j7, j8, j9, ka, kb, kc, kd, ke, ct, kf, kg, kh int32
	var ki, kj, kk, bh, cu, cv, oU, oV, cw, kl, km, kn, ko, kp, kq, cx int32
	var kr, cy, ks, kt, ku, kv, kw, kx, cz, ky, kz, kA, cA, kB, kC, kD int32
	var cB, kE, kF, kG, k, l, j, n, o, p, q, r, cC, kH, kI, kJ int32
	var kK, kL, dU, dV, cD, dW, dX, dY, dZ, L, z, s, aC, bi, N, O int32
	var cE, kM, kN, kO, cF, kP, kQ, kR, d0, oW, a1, aD, oX, kS, oY, oZ int32
	var o0, o1, o2, d1, kT, d2, kU, o3, kV, d3, kW, o4, o5, d4, kX, kY int32
	var cG, kZ, k0, o6, k1, o7, k2, cH, k3, k4, k5, k6, o8, k7, o9, k8 int32
	var pa, pb, k9, cI, la, lb, lc, ld, le, lf, a2, bj, ac, bk, cJ, lg int32
	var lh, cK, li, lj, cL, lk, ll, d5, pc, lm, as, aE, aF, cM, cN int32
	var cO, cP int64
	_ = oV
	P = 0
	ln = m.G0
	b = ln - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lo {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	default:
		cM = b
		cN = P
	}
s:
	m.G0 = cM + 48
	return cN
c:
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = -1
	Fn9237(m, as)
	a = m.M
	cM = aE
	cN = aF
	goto s
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if cJ == 0 {
		goto t
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lg {
		goto t
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lh
	if lh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
t:
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if cK == 0 {
		goto u
	}
	li = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < li {
		goto u
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lj
	if lj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cL == 0 {
		goto v
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lk {
		goto v
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ll
	if ll != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
v:
	d5 = 0
	pc = *(*int32)(unsafe.Add(a, uint32(bj)+88))
	if pc == d5 {
		as = a2
		aE = ac
		aF = d5
		goto c
	}
	lm = m.G1
	Fn9394(m)
	a = m.M
	Fn9226(m, lm+40108, bk, lm+3054)
	a = m.M
	as = a2
	aE = ac
	aF = d5
	goto c
i:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if cE == 0 {
		goto w
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kM {
		goto w
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kN
	if kN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = kO
	cF = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if cF == kO {
		goto x
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kP {
		goto x
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kQ
	if kQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = kR
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+88))
	oW = m.G71
	if d0 == kR {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(oW)))
	if a1 != aD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	cG = d0
bL:
	kZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kZ {
		goto y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k0
	if k0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	o6 = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < k1 {
		goto bM
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = k1 + 1
bM:
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = bi
	if cH == 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k3 {
		goto z
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k4
	if k4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k5 {
		goto A
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k6
	if k6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	o8 = m.G5
	if O == 0 {
		as = L
		aE = s
		aF = o8
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(O)))
	o9 = m.G5
	if 1073741823 < k7 {
		as = L
		aE = s
		aF = o9
		goto c
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k8
	pa = m.G5
	if k8 != 0 {
		as = L
		aE = s
		aF = pa
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	pb = m.G5
	as = L
	aE = s
	aF = pb
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(cD)+44)) = 0
	L = dU
	z = dV
	s = cD
	aC = dW
	bi = dX
	N = dY
	O = dZ
	goto i
aG:
	dU = l0
	dV = l1
	cD = b
	dW = 174
	dX = f
	dY = g
	dZ = h
	goto B
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if cC == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = kJ
	if n == kJ {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kK {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kL
	if kL != 0 {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = k
	z = l
	s = j
	aC = o
	bi = p
	N = q
	O = r
	goto i
b:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cp == co {
		goto D
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		goto D
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jF
	if jF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
D:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jG
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cq == jG {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jJ
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cr == jJ {
		goto F
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jK {
		goto F
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jL
	if jL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	jM = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(jM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(jM))) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dN
	if ap == dN {
		goto bN
	}
	oF = m.G5
	if ap != oF {
		goto bO
	}
bN:
	jN = 0
	if ap == jN {
		goto G
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto G
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	jS = 0
	aq = jS
	ar = jS
	dQ = jN
bP:
	Fn9400(m, aB, d+32, d+24, d+28)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	oH = m.G5
	if oG == oH {
		goto bQ
	}
	jT = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[134])))
	dR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[135])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dR, oJ)
	a = m.M
	if bH == 0 {
		goto bR
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jU + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	a0 = bH
bT:
	oN = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[136])))
	oO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if jX == 0 {
		goto bU
	}
	oP = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, a0, jW)
	a = m.M
	ab = oP
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	if ab == 0 {
		goto m
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jY {
		goto aH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jZ
	if jZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j0
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oS = m.G32
	if oR == oS {
		goto bW
	}
	bg = j0
	bI = ab
	j5 = -2147483647
	j6 = d + 4
bX:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	oT = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oT
	bJ = Fn9219(m, bI, j6, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bJ
	if bg == 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j7 {
		goto H
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j8
	if j8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	j9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j9 {
		goto aI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ka
	if ka != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = kb
	if bJ == kb {
		goto m
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kc {
		goto aJ
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kd
	if kd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
bQ:
	ke = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = dQ
	if ct == 0 {
		goto I
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kf {
		goto I
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kg
	if kg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	if ar == 0 {
		goto J
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kh {
		goto J
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki
	if ki != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kj {
		goto K
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk
	if kk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cv == 0 {
		goto aK
	}
	oU = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if oU == bh {
		goto aK
	}
	oV = m.Env.PyException_SetTraceback(m, cv, bh)
	a = m.M
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = cv
	if cw == 0 {
		goto L
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kl {
		goto L
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = km
	if km != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kn {
		goto M
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ko
	if ko != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kp {
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kq
	if kq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cx
	k = t
	l = aB
	j = d
	n = cx
	o = 182
	p = v
	q = w
	r = x
	goto a
n:
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(jx)))
	oE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jx))) = oE
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cm == 0 {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
O:
	if H == 0 {
		goto P
	}
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jA {
		goto P
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	if jB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if cn == 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jC {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jD
	if jD != 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	t = F
	d = e
	u = G
	v = I
	w = J
	x = K
	goto b
j:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aY == 0 {
		goto bY
	}
	og = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[137])))
	oh = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(oh)+64))
	if iT != 0 {
		goto bZ
	}
	oi = m.Env.PyObject_Call(m, aY, iS, int32(0))
	a = m.M
	bf = oi
aL:
	iV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iV {
		goto aM
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iW
	if iW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = iX
	if bf == iX {
		t = S
		d = i
		u = aX
		v = C
		w = D
		x = E
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iY {
		goto aN
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iZ
	if iZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
bY:
	op = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	oq = m.G5
	if op == oq {
		goto aO
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i0
	i1 = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[134])))
	dK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[135])))
	os = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, or, dK, os)
	a = m.M
	if bE == i0 {
		goto b0
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bE
	aZ = bE
b2:
	ow = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[136])))
	ox = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if i5 == 0 {
		goto b3
	}
	oy = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, aZ, i4)
	a = m.M
	ao = oy
b4:
	i6 = 194
	if ao != 0 {
		goto b5
	}
	k = S
	l = aA
	j = i
	n = 0
	o = i6
	p = C
	q = D
	r = E
	goto a
k:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cf == 0 {
		goto Q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ip {
		goto Q
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iq
	if iq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cg == 0 {
		goto R
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ir {
		goto R
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = is
	if is != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
R:
	it = m.G1
	Fn9226(m, it+40103, bD, it+3054)
	a = m.M
	Fn9400(m, Q, e+44, e+40, e+36)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	bd = m.Env.PyTuple_FromArray(m, e, int32(3))
	a = m.M
	if bd == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(n1)+64))
	if iu != 0 {
		goto b6
	}
	n2 = m.Env.PyObject_Call(m, be, bd, int32(0))
	a = m.M
	R = n2
aP:
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aR:
	if R == 0 {
		goto n
	}
	n9 = m.G26
	if R == n9 {
		goto aS
	}
	oa = m.G14
	if R == oa {
		goto aS
	}
	ob = m.G5
	if R != ob {
		goto b7
	}
aS:
	oc = m.G26
	dI = base.B2i32(R == oc)
b8:
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		goto aT
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if dI < 0 {
		goto n
	}
	if dI != 0 {
		goto b9
	}
	oe = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9251(m, oe, ba, bb, bc)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dJ
	goto n
g:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if ce == 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	in = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < in {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = io
	if io != 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	F = ag
	Q = ah
	e = aa
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	bD = an
	goto k
S:
	b2 = dk
	av = dl
	y = dm
	aw = dn
	B = do
	a6 = dp
T:
	switch b2 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	}
	if y == 0 {
		goto U
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto U
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if av == 0 {
		goto V
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hL {
		goto V
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hM
	if hM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	if B == 0 {
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hN {
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hO
	if hO != 0 {
		goto h
	}
cc:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	b2 = 0
	goto T
e:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5
	f6 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[134])))
	dc = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[135])))
	mO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mN, dc, mO)
	a = m.M
	if bs == f5 {
		goto cd
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = f7 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	aN = bs
cf:
	mS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[138])))
	mT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ga == 0 {
		goto cg
	}
	mU = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aN, f9)
	a = m.M
	ae = mU
ch:
	if ae == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gb {
		goto aU
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gc
	if gc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aU:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gd
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G32
	if mW == mX {
		goto ci
	}
	aO = ae
	bT = gd
	bU = d8
	bV = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	mY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mY
	mZ = Fn9219(m, aO, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bW == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gi {
		goto X
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gj
	if gj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[139])))
	aP = m.Env.X_PyType_Lookup(m, gm, gn)
	a = m.M
	if aP == 0 {
		goto cj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(m1)+136))
	if gp != 0 {
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	bX = aP
cm:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
	m2 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[140])))
	aQ = m.Env.X_PyType_Lookup(m, gs, gt)
	a = m.M
	if aQ == gr {
		goto cn
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+136))
	if gv != 0 {
		goto co
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	aR = aQ
	gx = gu
cq:
	m4 = m.G32
	if gx == m4 {
		goto cr
	}
	bu = aR
	a4 = 0
	gC = -2147483648
	gD = d8
cs:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	aS = Fn9219(m, bu, gD, gC)
	a = m.M
	if a4 == gE {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto aW
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	if aS == gJ {
		goto Z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gK {
		goto aX
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gL
	if gL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = m5
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if aT == 0 {
		goto cu
	}
	m6 = m.G5
	if aT != m6 {
		goto cv
	}
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gM != 0 {
		dg = gM
		goto ct
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dh
	gP = dh
	b1 = dh
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m8 = m.G11
	if gQ == m8 {
		goto cx
	}
	m9 = m.G13
	if gQ != m9 {
		goto cy
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	gR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gR {
		gS = 0
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gR + 1
	gS = 0
cz:
	gW = gS
	gX = 0
cA:
	dk = 0
	A = b1
	V = f
	W = g
	X = h
	dl = P
	dm = P
	a5 = gW
	dn = gX
	do = P
	dp = P
	goto S
aY:
	if fl == 0 {
		goto cB
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[134])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[135])))
	mi = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mh, c0, mi)
	a = m.M
	if bm == 0 {
		goto cC
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	aJ = bm
cE:
	mn = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[141])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if ft == 0 {
		goto cF
	}
	mp = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aJ, fs)
	a = m.M
	U = mp
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	bn = 170
	c3 = 0
	if U == c3 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto aZ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	fw = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[134])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[142])))
	ms = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mr, c4, ms)
	a = m.M
	if bo == 0 {
		goto cH
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = bo
cJ:
	mw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mx = m.G32
	if mw == mx {
		goto cK
	}
	aK = 0
	fE = b | d7
	bq = U
	fF = -2147483646
cL:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mz
	mA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[143])))
	if aL == 0 {
		k = l0
		l = l1
		j = b
		n = aK
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fG + 1
cM:
	fH = m.Env.PyObject_Vectorcall(m, bq, fE, fF, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fH
	if aK == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aa:
	fK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	fO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fO {
		goto a2
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fP
	if fP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	if fH == c7 {
		k = l0
		l = l1
		j = b
		n = c7
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fQ + 1
cN:
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	fR = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fR {
		goto a3
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = fS
	if fS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fT {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fT + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	fU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+87)))
	if mD&8 == 0 {
		goto e
	}
	fW = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[134])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[135])))
	mF = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mE, c9, mF)
	a = m.M
	if br == 0 {
		goto cP
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fX + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	aM = br
cR:
	mJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[144])))
	mK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if f0 == 0 {
		goto cS
	}
	mL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aM, fZ)
	a = m.M
	bS = mL
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	if bS != 0 {
		goto cU
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 174
	p = f
	q = g
	r = h
	goto a
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eX == 0 {
		goto cV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		eZ = bN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
	lM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = lM
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eZ
	goto e
a5:
	dk = 1
	A = eN
	V = eO
	W = eP
	X = eQ
	dl = eR
	dm = eS
	a5 = eT
	dn = eU
	do = eV
	dp = eW
	goto S
a6:
	dk = 2
	A = eD
	V = eE
	W = eF
	X = eG
	dl = eH
	dm = eI
	a5 = eJ
	dn = eK
	do = eL
	dp = eM
	goto S
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cP
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cP
	ew = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cP
	lK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lK
	ex = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bM
	eA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bM
	eB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bM
	eC = 189
	if l2 == bM {
		eN = ew
		eO = et
		eP = eu
		eQ = ev
		eR = eA
		eS = ex
		eT = ey
		eU = ez
		eV = eB
		eW = eC
		goto a5
	}
	eD = ew
	eE = et
	eF = eu
	eG = ev
	eH = eA
	eI = ex
	eJ = ey
	eK = ez
	eL = eB
	eM = eC
	goto a6
bI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cO
	el = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cO
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cO
	lG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lG
	en = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cU
	eq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cU
	er = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cU
	es = 187
	if l2 != 0 {
		eD = em
		eE = ej
		eF = ek
		eG = el
		eH = eq
		eI = en
		eJ = eo
		eK = ep
		eL = er
		eM = es
		goto a6
	}
	eN = em
	eO = ej
	eP = ek
	eQ = el
	eR = eq
	eS = en
	eT = eo
	eU = ep
	eV = er
	eW = es
	goto a5
bH:
	lp = m.G5
	if l2 == lp {
		goto cX
	}
	d6 = 164
	if l2 == 0 {
		a2 = l0
		bj = l1
		ac = b
		bk = d6
		goto f
	}
	lq = m.G1
	lr = m.G16
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	m.Env.PyErr_SetString(m, ls, lq+38801)
	a = m.M
	a2 = l0
	bj = l1
	ac = b
	bk = d6
	goto f
cX:
	d7 = 4
	d8 = b + d7
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cQ = lt
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aG == 0 {
		goto cZ
	}
	lu = m.G5
	if aG != lu {
		goto c0
	}
cZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if d9 != 0 {
		cQ = d9
		goto cY
	}
	cR = 0
	f = cR
	g = cR
	h = cR
c1:
	lw = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(lw)))
	if bK < 1073741824 {
		goto c2
	}
	lx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lx
	bL = c + 28
a7:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cT
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lz = m.G14
	lA = m.G26
	ee = base.B2i32(aH == lA) | (base.B2i32(aH == lz) | base.B2i32(aH == cT))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cT == lB {
		goto c3
	}
	if ee == 0 {
		goto c4
	}
	lC = m.G26
	fl = base.B2i32(aH == lC)
	goto aY
c0:
	ea = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ea {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea + 1
c5:
	cS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
c6:
	lv = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	f = aG
	g = cS
	h = lv
	goto c1
c2:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = bK + 1
	ed = c + 28
	if bK == 1073741823 {
		bL = ed
		goto a7
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = bK + 2
	bL = ed
	goto a7
c3:
	if ee == 0 {
		goto c7
	}
	lD = m.G26
	eX = base.B2i32(aH == lD)
	goto a4
c4:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if ef <= eg {
		fl = eg
		goto aY
	}
	k = l0
	l = l1
	j = b
	n = ef
	o = 169
	p = f
	q = g
	r = h
	goto a
c7:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if eh <= ei {
		eX = ei
		goto a4
	}
	k = l0
	l = l1
	j = b
	n = eh
	o = 175
	p = f
	q = g
	r = h
	goto a
cV:
	lN = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+87)))
	if lO&8 == 0 {
		goto c8
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[134])))
	cV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[135])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cV, lQ)
	a = m.M
	if bl == e0 {
		goto c9
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e2 {
		T = bl
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2 + 1
	T = bl
a8:
	lU = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[145])))
	lV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if e6 == 0 {
		goto da
	}
	lW = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, T, e5)
	a = m.M
	aI = lW
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI == 0 {
		goto dc
	}
	if 1073741823 < bO {
		goto a9
	}
	e7 = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e8 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lY
	e9 = b + 4
	lZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[147])))
	l3 = m.G42
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lZ != cW {
		goto dd
	}
	fa = 24
de:
	l6 = m.G42
	fb = *(*int32)(unsafe.Add(a, uint32(l6+fa)))
	if fb == 0 {
		goto ba
	}
	l7 = m.G42
	l8 = m.T0[fb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l7, e9, -2147483646, 0)
	a = m.M
	bP = l8
df:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fd {
		goto bb
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	if fe != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bP != 0 {
		goto dg
	}
	k = l0
	l = l1
	j = b
	n = fc
	o = 178
	p = f
	q = g
	r = h
	goto a
bc:
	k = l0
	l = l1
	j = b
	n = 0
	o = 178
	p = f
	q = g
	r = h
	goto a
dc:
	cY = 178
	cZ = 0
	if 1073741823 < bO {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	fk = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fk
	if fk != 0 {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = l0
	l = l1
	j = b
	n = cZ
	o = cY
	p = f
	q = g
	r = h
	goto a
c8:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[135])))
	at = Fn9218(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	ff = 180
	cX = 0
	if at == cX {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	md = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[145])))
	me = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fh == 0 {
		goto dh
	}
	mf = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, at, fg)
	a = m.M
	bQ = mf
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	if bQ == 0 {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fi {
		goto bd
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fj
	if fj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto e
c9:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto dj
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, e3, lS)
	a = m.M
	if lT == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	e4 = Fn9233(m, cV)
	a = m.M
	if e4 == 0 {
		goto bc
	}
	T = e4
	goto a8
da:
	lX = m.Env.PyObject_GetAttr(m, T, e5)
	a = m.M
	aI = lX
	goto db
ba:
	l9 = m.G42
	ma = m.Env.PyObject_VectorcallDict(m, l9, e9, int32(-2147483646), int32(0))
	a = m.M
	bP = ma
	goto df
dd:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+85)))
	if l4&8 == 0 {
		goto ba
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cW)+28))
	fa = l5
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	goto e
dh:
	mg = m.Env.PyObject_GetAttr(m, at, fg)
	a = m.M
	bQ = mg
	goto di
cB:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fq {
		fr = c2
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fq + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = mm
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fr
	goto ab
cC:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto be
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml != 0 {
		goto dl
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	k = l0
	l = l1
	j = b
	n = fp
	o = 170
	p = f
	q = g
	r = h
	goto a
be:
	c1 = Fn9233(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	if c1 != 0 {
		aJ = c1
		goto cE
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 170
	p = f
	q = g
	r = h
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
cF:
	mq = m.Env.PyObject_GetAttr(m, aJ, fs)
	a = m.M
	U = mq
	goto cG
cH:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bf
	}
	mt = m.G20
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, fy, mu)
	a = m.M
	if mv != 0 {
		goto dm
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	k = l0
	l = l1
	j = b
	n = fz
	o = bn
	p = f
	q = g
	r = h
	goto a
bf:
	c5 = Fn9233(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	if c5 == 0 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	bp = c5
	goto cJ
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
cK:
	bR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fA + 1
dn:
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto bg
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bg:
	aK = c6
	fE = b
	bq = bR
	fF = 3
	goto cL
cP:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto dp
	}
	mG = m.G20
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, fY, mH)
	a = m.M
	if mI == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	da = Fn9233(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	if da == 0 {
		goto aG
	}
	aM = da
	goto cR
cS:
	mM = m.Env.PyObject_GetAttr(m, aM, fZ)
	a = m.M
	bS = mM
	goto cT
cU:
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto bh
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto e
cd:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto bi
	}
	mP = m.G20
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, f8, mQ)
	a = m.M
	if mR != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
bi:
	dd = Fn9233(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	if dd == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	aN = dd
	goto cf
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
cg:
	mV = m.Env.PyObject_GetAttr(m, aN, f9)
	a = m.M
	ae = mV
	goto ch
ci:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ge + 1
dr:
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gf {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gf + 1
ds:
	de = 2
	gg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gg {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gh
	if gh != 0 {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = bt
	bT = a3
	bU = b
	bV = de
	goto W
cj:
	nd = m.G4
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetObject(m, ne, gn)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
ck:
	df = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, aP, au, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	if df == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	bX = df
	goto cm
Z:
	gU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gU {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gV
	if gV != 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
cn:
	nb = m.G4
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetObject(m, nc, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto Z
co:
	bY = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, aQ, au, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		goto Z
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aR = bY
	gx = m3
	goto cq
cr:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gy {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gy + 1
dt:
	gz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gz {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gz + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto bj
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	bu = b0
	a4 = bZ
	gC = 1
	gD = b
	goto cs
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gN + 1
dv:
	di = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gO {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gO + 1
dw:
	m7 = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	gP = m7
	b1 = di
	goto cw
cy:
	dj = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	if dj == 0 {
		F = l0
		Q = l1
		e = b
		G = c
		H = b1
		I = f
		J = g
		K = h
		bD = 183
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if gT != 0 {
		gW = gT
		gX = -1
		goto cA
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = b1
	ak = f
	al = g
	am = h
	an = 183
	goto g
o:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = av
	if cd == 0 {
		goto ac
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ih {
		goto ac
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ii
	if ii != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ac:
	if y == 0 {
		goto ad
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ad
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	if B == 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = a6
	goto g
dx:
	b2 = 2
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = hj
	goto T
d:
	b2 = 1
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = az
	goto T
p:
	h5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h5 {
		goto bk
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h6
	if h6 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bk:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h7
	if A == h7 {
		goto ae
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h8 {
		goto ae
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h9
	if h9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb == 0 {
		goto af
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ia {
		goto af
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ib
	if ib != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
af:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc == ic {
		goto ag
	}
	id = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < id {
		goto ag
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ie
	if ie != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = l0
	aA = l1
	i = b
	aX = c
	C = V
	D = W
	E = X
	goto j
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dz:
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(nK)))
	if aW != ay {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	b9 = dB
dB:
	hW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hW {
		goto ah
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hX
	if hX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ah:
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = av
	if ca == 0 {
		goto ai
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hZ {
		goto ai
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h0
	if h0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ai:
	if y == 0 {
		goto aj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h1 {
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h2
	if h2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	if B == 0 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h3 {
		goto h
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h4
	if h4 != 0 {
		goto h
	}
	goto cc
dC:
	nL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[148])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nM = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hG == 0 {
		goto dD
	}
	nN = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, dC, hF)
	a = m.M
	dD = nN
dE:
	if dD == 0 {
		az = 189
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	nP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hH {
		goto ak
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hI
	if hI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cM = b
	cN = dD
	goto s
cb:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hC
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b7 == hC {
		goto al
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hD {
		goto al
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hE
	if hE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nK = m.G71
	if dB != 0 {
		goto dz
	}
	goto o
ca:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 != 0 {
		goto dF
	}
	nf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ng = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if nf != ng {
		goto dG
	}
	if gY <= aw {
		goto p
	}
	nh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(nh+aw<<2)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if gZ < 1073741824 {
		g1 = gZ
		ds = dq
		goto bl
	}
	dt = dq
bm:
	g2 = dt
	bv = aw + 1
dH:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2
	if b3 == 0 {
		goto am
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g3 {
		goto am
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = g4
	if g4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = ni
dI:
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if aU == 0 {
		goto dJ
	}
	nj = m.G5
	if aU != nj {
		goto dK
	}
dJ:
	g5 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if g5 != 0 {
		dv = g5
		goto dI
	}
	dw = 0
	bw = dw
	bx = dw
	by = dw
dL:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	no = m.G26
	if bz == no {
		goto bn
	}
	np = m.G14
	if bz == np {
		goto bn
	}
	nq = m.G5
	if bz != nq {
		goto dM
	}
bn:
	nr = m.G26
	ha = base.B2i32(bz == nr)
dN:
	if ha == 0 {
		goto dO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hb + 1
dP:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hc
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Z = m.Env.PyObject_VectorcallMethod(m, nt, b, int32(-2147483647), hc)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto bo
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	hf = 185
	if Z == 0 {
		az = hf
		goto d
	}
	nu = m.G26
	if Z == nu {
		goto bp
	}
	nv = m.G14
	if Z == nv {
		goto bp
	}
	nw = m.G5
	if Z != nw {
		goto dQ
	}
bp:
	nx = m.G26
	hi = base.B2i32(Z == nx)
	hj = hf
dR:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto bq
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	if hi == hm {
		goto dx
	}
dO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ny = m.G5
	if b4 == ny {
		goto dC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hn {
		af = b4
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hn + 1
	nz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = nz
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	nA = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[148])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nB = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hp == 0 {
		goto dT
	}
	nC = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, dy, ho)
	a = m.M
	a8 = nC
dU:
	if a8 == 0 {
		az = 187
		goto d
	}
	nE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nF = m.G32
	if nE == nF {
		goto dV
	}
	b5 = b + 4
	aV = af
	b6 = -2147483647
	ax = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	dA = Fn9219(m, aV, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	if ax == 0 {
		goto ao
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hu {
		goto ao
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hv
	if hv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto br
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	hy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hy {
		goto bs
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hz
	if hz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if dA != 0 {
		goto dW
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = nG
	bC = 187
dX:
	if bB == 0 {
		az = bC
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		az = bC
		goto d
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hB
	if hB != 0 {
		az = bC
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	az = bC
	goto d
dK:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = g7 + 1
dY:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = g8 + 1
dZ:
	nn = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	bw = aU
	bx = dx
	by = nn
	goto dL
d0:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto p
	}
	nk = m.G15
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn9250(m, g6, nl)
	a = m.M
	if nm != 0 {
		goto dy
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = 183
	goto g
dF:
	du = m.T0[a5].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du == 0 {
		goto d0
	}
	g2 = du
	bv = aw
	goto dH
bl:
	*(*int32)(unsafe.Add(a, uint32(ds))) = g1 + 1
	dt = ds
	goto bm
dG:
	if gY <= aw {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y+aw<<2+16)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < g0 {
		dt = dr
		goto bm
	}
	g1 = g0
	ds = dr
	goto bl
dM:
	g9 = m.Env.PyObject_IsTrue(m, bz)
	a = m.M
	if g9 < 0 {
		az = 185
		goto d
	}
	ha = g9
	goto dN
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nI
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nJ
	Fn9248(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cM = b
	cN = dA
	goto s
dQ:
	hg = 185
	hh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hh < 0 {
		bB = Z
		bC = hg
		goto dX
	}
	hi = hh
	hj = hg
	goto dR
dT:
	nD = m.Env.PyObject_GetAttr(m, dy, ho)
	a = m.M
	a8 = nD
	goto dU
dV:
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
d1:
	hr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hr {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hr + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	dz = 2
	hs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hs {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ht
	if ht != 0 {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	b5 = b
	aV = a9
	b6 = dz
	ax = bA
	goto an
dD:
	nO = m.Env.PyObject_GetAttr(m, dC, hF)
	a = m.M
	dD = nO
	goto dE
dA:
	nS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nS)+84))
	if hP&67108864 == 0 {
		goto d3
	}
	nT = Fn9386(m, aW, ay)
	a = m.M
	dH = nT
bt:
	if dH == 0 {
		goto o
	}
bu:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hV
	if hU == hV {
		goto ah
	}
	b9 = hU
	goto dB
d3:
	nU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+84))
	if -1 < nV {
		goto q
	}
	if -1 < hP {
		goto q
	}
	nW = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if nW&1073741824 == 0 {
		goto q
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if nX&64 == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if dE == 0 {
		goto d4
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if hQ < 1 {
		goto o
	}
	hR = hQ
	dF = dE + 16
d5:
	nY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if nY == ay {
		goto bu
	}
	hS = hR + -1
	if hS == 0 {
		goto o
	}
	hR = hS
	dF = dF + 4
	goto d5
q:
	n0 = m.Env.PyErr_GivenExceptionMatches(m, aW, ay)
	a = m.M
	dH = n0
	goto bt
d4:
	dG = aW
d6:
	if dG == 0 {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dG)+128))
	if hT != ay {
		dG = hT
		goto d6
	}
	goto bu
d7:
	nZ = m.G23
	dH = base.B2i32(ay == nZ)
	goto bt
b6:
	n3 = m.G1
	n4 = m.Env.Py_EnterRecursiveCall(m, n3+14034)
	a = m.M
	if n4 != 0 {
		goto bv
	}
	iv = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, be, bd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iv != 0 {
		R = iv
		goto aP
	}
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 != 0 {
		goto bv
	}
	n6 = m.G1
	n7 = m.G24
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	m.Env.PyErr_SetString(m, n8, n6+53319)
	a = m.M
bv:
	R = 0
	goto aP
b7:
	od = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dI = od
	goto b8
b9:
	if ba == 0 {
		goto ap
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iE
	if bb == iE {
		goto aq
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iF {
		goto aq
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iG
	if iG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aq:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = iH
	if bc == iH {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ar:
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(iK)))
	of = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(iK))) = of
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ch == iL {
		goto as
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iM {
		goto as
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iN
	if iN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
as:
	if H == 0 {
		goto at
	}
	iO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iO {
		goto at
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iP
	if iP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if ci == 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	S = F
	aA = Q
	i = e
	aX = G
	C = I
	D = J
	E = K
	goto j
bZ:
	oj = m.G1
	ok = m.Env.Py_EnterRecursiveCall(m, oj+14034)
	a = m.M
	if ok != 0 {
		goto bw
	}
	iU = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, aY, iS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iU != 0 {
		bf = iU
		goto aL
	}
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol != 0 {
		goto bw
	}
	om = m.G1
	on = m.G24
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+53319)
	a = m.M
bw:
	bf = 0
	goto aL
aO:
	if D == 0 {
		goto au
	}
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jo {
		goto au
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jp
	if jp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	if C == 0 {
		goto av
	}
	jq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jq {
		goto av
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jr
	if jr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if E == 0 {
		goto aw
	}
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < js {
		goto aw
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jt
	if jt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	ju = m.G5
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < jv {
		as = S
		aE = i
		aF = ju
		goto c
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = jv + 1
	as = S
	aE = i
	aF = jw
	goto c
b0:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto bx
	}
	ot = m.G20
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, i3, ou)
	a = m.M
	if ov != 0 {
		goto d8
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
bx:
	dL = Fn9233(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = dL
	if dL != 0 {
		aZ = dL
		goto b2
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
b3:
	oz = m.Env.PyObject_GetAttr(m, aZ, i4)
	a = m.M
	ao = oz
	goto b4
b5:
	i7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i7 {
		goto by
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i8
	if i8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
by:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = i9
	oA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oB = m.G32
	if oA == oB {
		goto d9
	}
	je = i + 4
	jf = i9
	bF = ao
	jg = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	oC = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = oC
	oD = Fn9219(m, bF, je, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = oD
	ck = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ck == 0 {
		goto ax
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ax:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jk {
		goto bz
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jl
	if jl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cl == 0 {
		k = S
		l = aA
		j = i
		n = jj
		o = i6
		p = C
		q = D
		r = E
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jm {
		goto bA
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jn
	if jn != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	goto aO
d9:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cj
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ja {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja + 1
eb:
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jb + 1
ec:
	jc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jc {
		goto bB
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jd
	if jd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bB:
	je = i
	jf = cj
	bF = dM
	jg = 2
	goto ea
bO:
	dO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jQ {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jQ + 1
ed:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bG != 0 {
		goto ee
	}
	dP = 0
bC:
	aq = dP
	ar = dO
	dQ = ap
	goto bP
ee:
	jR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jR {
		dP = bG
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = jR + 1
	dP = bG
	goto bC
m:
	kr = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = dQ
	if cy == 0 {
		goto ay
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ks {
		goto ay
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kt
	if kt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ay:
	if ar == 0 {
		goto az
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ku {
		goto az
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kv
	if kv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	if aq == 0 {
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kw {
		goto aA
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kx
	if kx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cz == 0 {
		goto aB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ky {
		goto aB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kz
	if kz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aB:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kA
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cA == kA {
		goto aC
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kB {
		goto aC
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kC
	if kC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aC:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kD
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cB == kD {
		goto aD
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kE {
		goto aD
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kF
	if kF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aD:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = kG
	k = t
	l = aB
	j = d
	n = kG
	o = 194
	p = v
	q = w
	r = x
	goto a
bR:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto bD
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, jV, oL)
	a = m.M
	if oM != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto m
bD:
	dS = Fn9233(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dS
	if dS == 0 {
		goto m
	}
	a0 = dS
	goto bT
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
bU:
	oQ = m.Env.PyObject_GetAttr(m, a0, jW)
	a = m.M
	ab = oQ
	goto bV
bW:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j1 + 1
eg:
	j2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2 + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cs
	j3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j3 {
		goto bE
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = j4
	if j4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bE:
	bg = dT
	bI = cs
	j5 = 2
	j6 = d
	goto bX
l:
	k9 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = bi
	if cI == 0 {
		goto aE
	}
	la = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < la {
		goto aE
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb
	if lb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aE:
	if N == 0 {
		goto aF
	}
	lc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lc {
		goto aF
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ld
	if ld != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	if O == 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < le {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lf
	if lf != 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a2 = L
	bj = z
	ac = s
	bk = aC
	goto f
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if kS&67108864 == 0 {
		goto ei
	}
	oY = Fn9386(m, a1, aD)
	a = m.M
	d4 = oY
bF:
	if d4 == 0 {
		goto l
	}
bG:
	kX = *(*int32)(unsafe.Add(a, uint32(z)+88))
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = kY
	if kX == kY {
		goto y
	}
	cG = kX
	goto bL
ei:
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+84))
	if -1 < o0 {
		goto r
	}
	if -1 < kS {
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if o1&1073741824 == 0 {
		goto r
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if o2&64 == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if d1 == 0 {
		goto ej
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if kT < 1 {
		goto l
	}
	d2 = d1 + 16
	kU = kT
ek:
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if o3 == aD {
		goto bG
	}
	kV = kU + -1
	if kV == 0 {
		goto l
	}
	d2 = d2 + 4
	kU = kV
	goto ek
r:
	o5 = m.Env.PyErr_GivenExceptionMatches(m, a1, aD)
	a = m.M
	d4 = o5
	goto bF
ej:
	d3 = a1
el:
	if d3 == 0 {
		goto em
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if kW != aD {
		d3 = kW
		goto el
	}
	goto bG
em:
	o4 = m.G23
	d4 = base.B2i32(aD == o4)
	goto bF
}
func Fn10272(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, k8, b, eB, k9, da, la, bl, eC, eD, lb, lc, ld, eE, ae, le int32
	var eF, lf, eG, lg, lh, P, eH, eI, eJ, li, eK, lj, eL, lk, ll, aS int32
	var lm, ln, cb, cc, eM, eN, eO, eP, bm, eQ, eR, aT, eS, Q, eT, eU int32
	var eV, eW, eX, eY, eZ, lo, lp, lq, lr, e0, e1, cd, e2, e3, e4, e5 int32
	var ls, e6, lt, e7, lu, lv, ap, db, ce, lw, bn, e8, lx, ly, lz, dc int32
	var dd, de, df, bo, e9, lA, fa, lB, fb, lC, lD, N, fc, fd, fe, lE int32
	var lF, aU, ff, dg, fg, fh, fi, O, lG, lH, cf, fj, fk, fl, fm, B int32
	var lI, fn, lJ, fo, lK, lL, cg, fp, lM, fq, lN, fr, lO, lP, K, fs int32
	var ft, fu, lQ, lR, dh, di, fv, dj, fw, fx, fy, dk, dl, bp, af, ch int32
	var fz, lS, lT, e, fA, fB, fC, fD, d, fE, lU, fF, lV, fG, lW, fH int32
	var lX, lY, w, bq, ci, lZ, fI, l1, l2, l3, fJ, l4, l5, fK, l6, fL int32
	var fM, fN, fO, aC, fP, fQ, l7, l8, dm, dn, fR, fS, l9, cj, ck, br int32
	var do, dp, C, fT, fU, fV, fW, dq, aD, f, l, r, x, cl, ma, y int32
	var fX, fY, z, fZ, f0, f1, f2, mb, mc, A, f3, f4, cm, f5, f6, md int32
	var me, f7, dr, f8, f9, ga, mf, mg, mh, gb, mi, mj, aV, gc, mk, ml int32
	var ds, cn, gd, ge, gf, gg, gh, gi, gj, gk, mm, gl, mn, gm, mo, mp int32
	var aE, gn, mq, gp, mr, gq, ms, mt, aF, mu, aG, gr, mv, mw, j, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, mx, my, h, gB, gC, mz, mA, gD int32
	var gE, co, gF, mB, dt, cp, gG, mC, gH, du, gI, gJ, bs, mD, mE, mF int32
	var mG, dv, gK, gL, mH, mI, mJ, cq, gM, cr, gN, dw, gO, gP, gQ, gR int32
	var dx, bt, bu, bv, gS, gT, E, gU, gV, mK, mL, cs, dy, gW, mM, ct int32
	var dz, mN, gX, mO, mP, gY, gZ, i, c, g, bw, bx, mQ, mR, R, mS int32
	var g0, mT, g1, mU, mV, aH, mW, g2, mX, g3, mY, mZ, aI, m0, m1, aW int32
	var by, g4, g5, dA, dB, g6, g7, cu, cv, aJ, bz, g8, aK, g9, ha, hb int32
	var hc, hd, he, hf, m2, hg, m3, hh, m4, m5, hi, hj, hk, hl, m6, hm int32
	var m7, hn, m8, m9, aL, ho, hp, na, nb, hq, hr, hs, nc, ht, nd, hu int32
	var ne, nf, F, cw, cx, hv, ng, nh, hw, hx, hy, cy, ni, hz, nj, dC int32
	var cz, cA, cB, hA, G, bA, cC, aq, ag, nk, nl, hB, nm, dD, hC, dE int32
	var hD, hE, dF, dG, hF, hG, nn, no, np, hH, hI, ah, cD, hJ, nq, dH int32
	var bB, nr, ns, bC, hK, hL, nt, nu, hM, cE, hN, hO, hP, hQ, k, cF int32
	var cG, nv, nw, ar, nx, hR, ny, hS, nz, nA, ai, hT, hU, nB, hV, nC int32
	var hW, nD, nE, aM, hX, hY, hZ, h0, h1, h2, h3, bD, nF, nG, cH, h4 int32
	var h5, dI, nH, h6, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cI int32
	var h7, bE, nT, nU, cJ, h8, h9, ia, ib, ic, id, L, nV, ie, nW, ig int32
	var nX, nY, aN, as, cK, H, ih, ii, dJ, nZ, dK, ij, ik, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, bF, ob, cL, dL, il, im, oc, od int32
	var in, oe, of, io, ip, iq, ir, is, it, iu, iv, dM, iw, ix, cM, cN int32
	var og, oh, bG, iy, iz, iA, aX, iB, iC, dN, dO, dP, dQ, at, au, av int32
	var iD, dR, dS, dT, iE, dU, dV, cO, iF, iG, dW, oi, oj, ok, ol, om int32
	var dX, dY, bH, bI, iH, iI, iJ, dZ, s, t, u, n, o, p, q, v int32
	var bJ, aw, on, oo, iK, bK, op, oq, cP, iL, iM, or, os, ot, ou, ov int32
	var ow, aO, ox, oy, oz, oA, aY, oB, oC, iN, iO, iP, iQ, iR, bL, D int32
	var iS, iT, iU, iV, d0, iW, oD, d1, oE, bM, iX, iY, oF, oG, oH, iZ int32
	var aj, oI, oJ, cQ, d2, i0, i1, i2, i3, bN, i4, i5, i6, i7, oK, cR int32
	var i8, i9, ja, jb, cS, ak, jc, oL, oM, oN, oO, jd, je, jf, jg, jh int32
	var ji, oP, bO, jj, oQ, oR, oS, d3, jk, oT, d4, oU, bP, jl, jm, oV int32
	var oW, oX, jn, al, oY, oZ, d5, d6, jo, jp, jq, jr, bQ, aZ, js, jt int32
	var ju, o0, jv, jw, jx, jy, bR, am, jz, o1, o2, o3, o4, jA, jB, jC int32
	var jD, jE, jF, jG, o5, aP, cT, o6, o7, o8, jH, a0, o9, pa, a1, d7 int32
	var jI, jJ, d8, pb, pc, a2, jK, jL, jM, a3, jN, jO, ax, jP, jQ, pd int32
	var pe, an, jR, jS, jT, cU, jU, pf, pg, jV, jW, d9, ea, eb, ec, ed int32
	var ee, ef, ao, eg, bS, eh, ei, ej, ek, el, em, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, cV, j7, j8, j9, ka, bT, bU, ph, pi, bV, kb int32
	var kc, cW, pj, pk, a4, kd, ke, a5, kf, kg, bW, a6, bX, bY, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, a7, a8, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, en, bZ, ku, kv, b0, pl, pm, b1, kw int32
	var kx, a9, pn, po, b2, ky, kz, kA, ba, kB, kC, aQ, aR, kD, ay, az int32
	var aA, aB, c7, b3, b4, b5, b6, b7, b8, b9, ca, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, kE, I, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, J, c8, kF, kG, kH, kI, c9, kJ, kK, kL, kM, kN int32
	var eA, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	_, _, _, _ = l3, mG, mJ, om
	ad = 0
	k8 = m.G0
	b = k8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	eB = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[150])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[151])))
	la = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, k9, da, la)
	a = m.M
	if bl == ad {
		goto bx
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eC {
		ae = bl
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eC + 1
	ae = bl
Y:
	le = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[152])))
	lf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eG == 0 {
		goto by
	}
	lg = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ae, eF)
	a = m.M
	P = lg
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	eH = 1006
	if P != 0 {
		goto bA
	}
	dd = ae
	de = eH
	df = 0
Z:
	bo = 0
	jZ = dd
	j0 = bo
	j1 = de
	j2 = df
	j3 = bo
	j4 = bo
	j5 = bo
	j6 = bo
bB:
	kh = jZ
	ki = j0
	kj = j1
	kk = j2
	kl = j3
	km = j4
	kn = j5
	ko = j6
	kp = 0
bC:
	cX = kh
	cY = ki
	cZ = kj
	c0 = kk
	c1 = kl
	c2 = km
	c3 = 0
	c4 = kn
	c5 = ko
	c6 = kp
n:
	en = 0
	I = cX
	S = cY
	T = cZ
	U = c0
	V = c1
	W = c2
	X = c3
	Y = c4
	Z = c5
	aa = c6
	ab = en
	ac = en
	J = en
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c8 == 0 {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kF {
		goto o
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kG
	if kG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	kH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kH {
		goto p
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kI
	if kI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c9 == 0 {
		goto q
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kJ {
		goto q
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kK
	if kK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
q:
	if J == 0 {
		goto r
	}
	kL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kL {
		goto r
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kM
	if kM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	kN = m.G1
	Fn10050(m, kN+53490, T, kN+1036)
	a = m.M
	eA = 0
	bb = S
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
aa:
	if bc == 0 {
		goto s
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kO {
		goto s
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kP
	if kP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if bb == 0 {
		goto t
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto t
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	if bd == 0 {
		goto u
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kS {
		goto u
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kT
	if kT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto v
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	if bg == 0 {
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kW {
		goto w
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kX
	if kX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kY {
		goto x
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kZ
	if kZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bi == 0 {
		goto y
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k0 {
		goto y
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k1
	if k1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
y:
	if bf == 0 {
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < k2 {
		goto z
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k3
	if k3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	if bj == 0 {
		goto A
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k4 {
		goto A
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k5
	if k5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto B
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	m.G0 = b + 128
	return eA
C:
	kE = 0
	I = kE
	S = ep
	T = eq
	U = er
	V = es
	W = et
	X = eu
	Y = ev
	Z = ew
	aa = ex
	ab = ey
	ac = ez
	J = kE
	goto b
g:
	eo = 0
	ep = b3
	eq = b4
	er = b5
	es = b6
	et = b7
	eu = eo
	ev = b8
	ew = b9
	ex = ca
	ey = eo
	ez = eo
	goto C
c:
	c7 = 0
	b3 = ay
	b4 = az
	b5 = aA
	b6 = aB
	b7 = c7
	b8 = c7
	b9 = c7
	ca = c7
	goto g
e:
	kD = 0
	ay = kD
	az = aQ
	aA = aR
	aB = kD
	goto c
ab:
	aQ = 1006
	aR = 0
	goto e
bx:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bD
	}
	lb = m.G20
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, eD, lc)
	a = m.M
	if ld == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eE = Fn10053(m, da)
	a = m.M
	if eE == 0 {
		goto ab
	}
	ae = eE
	goto Y
by:
	lh = m.Env.PyObject_GetAttr(m, ae, eF)
	a = m.M
	P = lh
	goto bz
ac:
	aQ = eH
	aR = 0
	goto e
ad:
	ku = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ku {
		goto ae
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kv
	if kv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	b0 = 1007
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[153])))
	b1 = m.Env.PyUnicode_Concat(m, pm, bZ)
	a = m.M
	if b1 == 0 {
		aQ = b0
		aR = ce
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
af:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	pn = m.G34
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	b2 = Fn10034(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn10017(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ky = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ky {
		goto ag
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kz
	if kz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	if b2 != 0 {
		goto bE
	}
	kA = 0
	ay = kA
	az = b0
	aA = kA
	aB = a9
	goto c
f:
	cX = C
	cY = d
	cZ = a7
	c0 = e
	c1 = y
	c2 = D
	c3 = a8
	c4 = A
	c5 = z
	c6 = 0
	goto n
ah:
	a7 = 1017
	a8 = cm
	goto f
ai:
	kt = 0
	I = C
	S = d
	T = 1017
	U = e
	V = y
	W = D
	X = kq
	Y = A
	Z = z
	aa = kr
	ab = ks
	ac = kt
	J = kt
	goto b
h:
	kh = C
	ki = d
	kj = bX
	kk = e
	kl = y
	km = D
	kn = A
	ko = z
	kp = bY
	goto bC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	bX = bW
	bY = a6
	goto h
aj:
	bU = 1018
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[154])))
	bV = m.Env.PyUnicode_Concat(m, pi, bT)
	a = m.M
	if bV == 0 {
		a7 = bU
		a8 = cS
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kb {
		goto ak
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kc
	if kc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ak:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	a4 = Fn10034(m, pk, b+100, -2147483647, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	kd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kd {
		goto al
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ke
	if ke != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
al:
	if a4 == 0 {
		bX = bU
		bY = cW
		goto h
	}
	a5 = 0
	Fn10087(m, a4, a5, a5, a5)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kf {
		bW = bU
		a6 = a5
		goto i
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kg
	if kg != 0 {
		bW = bU
		a6 = a5
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bW = bU
	a6 = a5
	goto i
am:
	a7 = 1019
	a8 = cS
	goto f
an:
	ka = 0
	I = C
	S = d
	T = 1019
	U = e
	V = y
	W = D
	X = j7
	Y = A
	Z = z
	aa = j8
	ab = j9
	ac = ka
	J = ka
	goto b
D:
	cV = 0
	I = C
	S = d
	T = 1021
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = cV
	ab = cV
	ac = cV
	J = cV
	goto b
E:
	jX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jX {
		goto ao
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jY
	if jY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	jZ = eg
	j0 = 0
	j1 = eh
	j2 = ei
	j3 = ej
	j4 = ek
	j5 = el
	j6 = em
	goto bB
ap:
	ao = 0
	if d9 == ao {
		I = ao
		S = ao
		T = ea
		U = eb
		V = ec
		W = ed
		X = ao
		Y = ee
		Z = ef
		aa = ao
		ab = ao
		ac = ao
		J = ao
		goto b
	}
	eg = ao
	bS = d9
	eh = ea
	ei = eb
	ej = ec
	ek = ed
	el = ee
	em = ef
	goto E
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9 + 1
bG:
	lA = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[155])))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fb == 0 {
		goto bH
	}
	lC = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l0, fa)
	a = m.M
	N = lC
bI:
	fc = 1010
	if N == 0 {
		goto bJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fd + 1
bK:
	fe = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	aU = m.Env.PyObject_VectorcallMethod(m, lF, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if ff < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
F:
	if aU != 0 {
		goto bM
	}
bJ:
	O = 0
	I = l0
	S = O
	T = fc
	U = O
	V = O
	W = O
	X = O
	Y = O
	Z = O
	aa = O
	ab = O
	ac = O
	J = O
	goto b
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto aq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eJ
	if eJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	li = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[155])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eL == 0 {
		goto bN
	}
	lk = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	aS = lk
bO:
	if aS == 0 {
		goto ac
	}
	lm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ln = m.G32
	if lm == ln {
		goto bP
	}
	bm = P
	eQ = b + 100
	eR = -2147483647
	aT = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	eS = 0
	Q = Fn10034(m, bm, eQ, eR, eS)
	a = m.M
	if aT == eS {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		goto ar
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eW
	if eW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ar:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eX {
		goto as
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY
	if eY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	if Q == eZ {
		goto ac
	}
	lo = m.G26
	if Q == lo {
		goto at
	}
	lp = m.G14
	if Q == lp {
		goto at
	}
	lq = m.G5
	if Q != lq {
		goto bR
	}
at:
	lr = m.G26
	e2 = base.B2i32(Q == lr)
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto au
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	if e2 == 0 {
		goto bF
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e5
	ls = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[155])))
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if e7 == e5 {
		goto bT
	}
	lu = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, l0, e6)
	a = m.M
	ap = lu
bU:
	db = 1008
	ce = 0
	if ap == ce {
		aQ = db
		aR = ce
		goto e
	}
	lw = m.G1
	bn = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if bn != 0 {
		goto bV
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	dd = ap
	de = db
	df = e8
	goto Z
bN:
	ll = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	aS = ll
	goto bO
bP:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eN + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto av
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	bm = cc
	eQ = b + 96
	eR = 2
	aT = cb
	goto bQ
bR:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto bS
	}
	cd = 0
	d9 = Q
	ea = 1006
	eb = cd
	ec = cd
	ed = e0
	ee = cd
	ef = cd
	goto ap
bT:
	lv = m.Env.PyObject_GetAttr(m, l0, e6)
	a = m.M
	ap = lv
	goto bU
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[158])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G33
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn10153(m, bn, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dc
	if dc != 0 {
		bZ = dc
		goto ad
	}
	dd = ap
	de = db
	df = ce
	goto Z
bH:
	lD = m.Env.PyObject_GetAttr(m, l0, fa)
	a = m.M
	N = lD
	goto bI
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cf = m.Env.PyObject_VectorcallMethod(m, lH, b+96, int32(-2147483646), int32(0))
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto ax
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ax:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	if cf == B {
		I = B
		S = B
		T = fc
		U = B
		V = B
		W = B
		X = B
		Y = B
		Z = B
		aa = B
		ab = B
		ac = B
		J = B
		goto b
	}
	lI = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[160])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if fo == 0 {
		goto bY
	}
	lK = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	cg = lK
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	fp = 0
	if cg != 0 {
		goto b0
	}
	dk = 1011
	dl = fp
ay:
	bp = 0
	eg = bp
	bS = cf
	eh = dk
	ei = dl
	ej = bp
	ek = bp
	el = bp
	em = bp
	goto E
bL:
	dg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fh = dg
b2:
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fi
	if fi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto F
b1:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto F
	}
	fh = fg
	goto b2
bY:
	lL = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	cg = lL
	goto bZ
b3:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af != 0 {
		goto b4
	}
	ch = 0
	eg = di
	bS = cf
	eh = 1010
	ei = dh
	ej = ch
	ek = ch
	el = ch
	em = ch
	goto E
b0:
	lM = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[161])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fr == 0 {
		goto b5
	}
	lO = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, l0, fq)
	a = m.M
	K = lO
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	fs = 1012
	if K == 0 {
		dk = fs
		dl = fp
		goto ay
	}
	ft = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ft {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ft + 1
b7:
	fu = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	dh = 0
	di = m.Env.PyObject_VectorcallMethod(m, lR, b+96, int32(-2147483646), dh)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fv {
		goto H
	}
	dj = fv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		fx = dj
		goto b8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto H
	}
	fx = fw
b8:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if di != 0 {
		goto b3
	}
	dk = fs
	dl = dh
	goto ay
b5:
	lP = m.Env.PyObject_GetAttr(m, l0, fq)
	a = m.M
	K = lP
	goto b6
b4:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cf
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fz
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[163])))
	e = m.Env.PyNumber_Remainder(m, lT, af)
	a = m.M
	if e == 0 {
		fA = 0
		ay = fz
		az = 1009
		aA = fA
		aB = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto az
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		ay = 0
		az = 1013
		aA = e
		aB = fD
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
b9:
	lU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lU))) = e
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fF
	lV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[164])))
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fH == fF {
		goto ca
	}
	lX = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	w = lX
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	bq = 1014
	ci = 0
	if w == ci {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	lZ = m.G5
	if w != lZ {
		goto cc
	}
	fI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 21168
	l1 = m.G4
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = m.Env.PyErr_Format(m, l2, fI+107063, b)
	a = m.M
	ay = d
	az = bq
	aA = e
	aB = ci
	goto c
ca:
	lY = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	w = lY
	goto cb
cc:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l4 = m.G9
	l5 = m.G1
	if fJ == l4 {
		goto cd
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[165])))
	l6 = m.G10
	if fJ != l6 {
		goto ce
	}
cd:
	fL = m.Env.PyDict_Size(m, w)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(w)))
	if fM <= 1073741823 {
		goto cf
	}
	br = w
	do = fL
	dp = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	C = br
	fT = do
	fU = dp
cg:
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fV {
		goto aB
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fW
	if fW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	dq = b + 100
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	f = aD
	l = aD
	r = aD
	x = aD
ch:
	cl = 0
	ma = Fn10033(m, C, fT, b+116, b+120, b+124, fU)
	a = m.M
	switch ma + 1 {
	case 0:
		I = C
		S = d
		T = bq
		U = e
		V = f
		W = l
		X = cl
		Y = r
		Z = x
		aa = aD
		ab = cl
		ac = cl
		J = cl
		goto b
	case 1:
		goto ci
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto I
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto I
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fZ {
		goto J
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f0
	if f0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	f1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f1 + 1
cj:
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	A = m.Env.PyObject_VectorcallMethod(m, mc, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	f3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f3 {
		goto aC
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f4
	if f4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if A != 0 {
		goto ck
	}
	cX = C
	cY = d
	cZ = 1015
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = r
	c5 = z
	c6 = 0
	goto n
aD:
	C = aC
	fT = 0
	fU = fO
	goto cg
ce:
	if fK == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fO = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fK, b+96, int32(-2147483647), fO)
	a = m.M
	if aC != 0 {
		goto cm
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	ay = d
	az = bq
	aA = e
	aB = fP
	goto c
cf:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM + fN
	br = w
	do = fL
	dp = fN
	goto aA
j:
	br = cj
	do = ck
	dp = 0
	goto aA
cl:
	l9 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	cj = l9
	ck = 0
	goto j
cm:
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	l7 = m.G13
	if fQ == l7 {
		goto aD
	}
	l8 = m.G11
	if fQ == l8 {
		goto aD
	}
	dm = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	dn = 0
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		cj = dm
		ck = dn
		goto j
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		cj = dm
		ck = dn
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cj = dm
	ck = dn
	goto j
K:
	oI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oJ = m.G32
	if oI == oJ {
		goto cn
	}
	bN = aj
	i4 = 0
	i5 = -2147483647
	i6 = dq
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i4
	i7 = 0
	oK = Fn10034(m, bN, i6, i5, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oK
	cR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cR == i7 {
		goto L
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < i8 {
		goto L
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = i9
	if i9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ja {
		goto aE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jb
	if jb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aE:
	cS = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		goto cp
	}
	jc = 0
	kq = cS
	kr = jc
	ks = jc
	goto ai
cq:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto cr
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iY, oG)
	a = m.M
	if oH == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	iZ = Fn10053(m, d1)
	a = m.M
	if iZ == 0 {
		goto ah
	}
	aj = iZ
	goto K
aF:
	cX = C
	cY = d
	cZ = 1016
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = A
	c5 = z
	c6 = 0
	goto n
aG:
	D = m.Env.PyUnicode_AsLatin1String(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto aF
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	if l == 0 {
		goto M
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iU {
		goto M
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iV
	if iV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	iW = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[150])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[167])))
	oE = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, oD, d1, oE)
	a = m.M
	if bM == d0 {
		goto cq
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iX {
		aj = bM
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = iX + 1
	aj = bM
	goto K
ci:
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ga = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[168])))
	mh = Fn10169(m, d, mg)
	a = m.M
	if mh != -1 {
		goto cs
	}
	b3 = d
	b4 = 1022
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = ga
	goto g
ck:
	if r == 0 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	md = *(*int32)(unsafe.Add(a, uint32(z)+4))
	me = m.G33
	if md != me {
		goto ct
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	bL = z
	goto aG
ct:
	dr = m.Env.PyObject_Str(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dr
	if dr != 0 {
		bL = dr
		goto aG
	}
	goto aF
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gb {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb + 1
cv:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[169])))
	aV = m.Env.PyBytes_Join(m, mj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	gc = 1026
	if aV == 0 {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ga
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn10017(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	gd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	if cn == gf {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ds
		goto g
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aK:
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gk + 1
cw:
	mm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[171])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gm == 0 {
		goto cx
	}
	mo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l0, gl)
	a = m.M
	aE = mo
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	gn = 0
	if aE == gn {
		goto aM
	}
	mq = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[172])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gq == 0 {
		goto cz
	}
	ms = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l0, gp)
	a = m.M
	aF = ms
cA:
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mu = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[173])))
	if aG == 0 {
		gy = aF
		goto cB
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gr + 1
cC:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[174])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn10017(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aP:
	if j != 0 {
		goto cD
	}
	gy = 0
cB:
	d9 = gy
	ea = 1029
	eb = e
	ec = f
	ed = l
	ee = r
	ef = x
	goto ap
cx:
	mp = m.Env.PyObject_GetAttr(m, l0, gl)
	a = m.M
	aE = mp
	goto cy
aM:
	b3 = gn
	b4 = 1029
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = 0
	goto g
cz:
	mt = m.Env.PyObject_GetAttr(m, l0, gp)
	a = m.M
	aF = mt
	goto cA
cD:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gz {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gz + 1
cE:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[175])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn10017(m, j)
	a = m.M
	if h != 0 {
		goto cF
	}
	gB = 0
	bH = gB
	bI = gB
k:
	iH = bH
	iI = 0
	iJ = bI
cG:
	dZ = 0
	s = iH
	t = iI
	u = 1031
	n = f
	o = dZ
	p = dZ
	q = dZ
	v = iJ
a:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn10017(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10017(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn10017(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10017(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10017(m, v)
	a = m.M
	Fn10161(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn10152(m, bJ, b+92, b+88, b+84)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iK {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iK + 1
cH:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[176])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn10017(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if cP == bK {
		goto cI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iL {
		goto aQ
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iM
	if iM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aQ:
	or = *(*int32)(unsafe.Add(a, uint32(b)+80))
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10049(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10063(m, bJ, ou, ov, ow)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ep = aO
	eq = u
	er = e
	es = n
	et = l
	eu = o
	ev = r
	ew = x
	ex = j
	ey = p
	ez = q
	goto C
aR:
	ep = iN
	eq = 1044
	er = e
	es = iO
	et = l
	eu = iP
	ev = r
	ew = x
	ex = j
	ey = iQ
	ez = iR
	goto C
cF:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mz = m.G13
	if gC == mz {
		goto cJ
	}
	mA = m.G11
	if gC != mA {
		goto cK
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gD != 3 {
		bs = gD
		goto aS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gF {
		dt = gE
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gF + 1
	mB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = mB
cL:
	cp = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		gH = dt
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gG + 1
	mC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gH = mC
cM:
	du = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(du)))
	if gI <= 1073741823 {
		gP = gI
		gQ = co
		gR = cp
		dx = du
		goto aT
	}
	bt = co
	bu = cp
	bv = du
aU:
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		i = bt
		c = bu
		g = bv
		goto O
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		i = bt
		c = bu
		g = bv
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = bt
	c = bu
	g = bv
O:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	bx = 1033
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[177])))
	R = Fn10031(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[178])))
	mT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g1 == 0 {
		goto cN
	}
	mU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, j, g0)
	a = m.M
	aH = mU
cO:
	if aH != 0 {
		goto cP
	}
	s = bw
	t = R
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = 0
	goto a
Q:
	iH = dX
	iI = dY
	iJ = dy
	goto cG
R:
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		goto aV
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	oi = Fn10054(m)
	a = m.M
	if oi != 0 {
		dX = dW
		dY = cO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	oj = m.G1
	ok = m.G34
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+55889, b+48)
	a = m.M
	dX = dW
	dY = cO
	goto Q
cK:
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E != 0 {
		goto cQ
	}
	bH = h
	bI = 0
	goto k
aT:
	*(*int32)(unsafe.Add(a, uint32(dx))) = gP + 1
	bt = gQ
	bu = gR
	bv = dx
	goto aU
cR:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gM {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM + 1
cS:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gN + 1
cT:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= gO {
		bt = cq
		bu = cr
		bv = dw
		goto aU
	}
	gP = gO
	gQ = cq
	gR = cr
	dx = dw
	goto aT
aS:
	if bs < 4 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	mD = m.G1
	mE = m.G34
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+106887, b+16)
	a = m.M
	bH = h
	bI = 0
	goto k
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gJ == 3 {
		goto cR
	}
	bs = gJ
	goto aS
cU:
	dv = 0
	if bs < dv {
		bH = h
		bI = dv
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	gK = m.G1
	if bs == 1 {
		goto cV
	}
	gL = 29060
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK + gL
	mH = m.G34
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gK+55889, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 107423
	goto cW
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gU {
		goto aW
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gV
	if gV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	dy = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if dy == 0 {
		gW = 0
		dU = mK + 29060
		dV = gW
		cO = gW
		goto R
	}
	mM = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ct == 0 {
		dU = mM + 107423
		dV = 1
		cO = 0
		goto R
	}
	dz = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	mN = m.G1
	if dz == 0 {
		dU = mN + 29060
		dV = 2
		cO = ct
		goto R
	}
	gX = 0
	mO = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mP = Fn10149(m, mO, 3)
	a = m.M
	if mP < gX {
		dX = gX
		dY = ct
		goto Q
	}
	gY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i = dy
	c = ct
	g = dz
	goto O
P:
	iE = 0
	s = dR
	t = iE
	u = dS
	n = dT
	o = i
	p = c
	q = g
	v = iE
	goto a
cN:
	mV = m.Env.PyObject_GetAttr(m, j, g0)
	a = m.M
	aH = mV
	goto cO
cP:
	mW = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[179])))
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if g3 == 0 {
		goto cX
	}
	mY = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, l0, g2)
	a = m.M
	aI = mY
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	if aI == 0 {
		s = bw
		t = R
		u = bx
		n = f
		o = i
		p = c
		q = g
		v = aH
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cZ
	}
	cu = -2147483646
	cv = dq
	aJ = R
	bz = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	g8 = 0
	aK = Fn10034(m, aJ, cv, cu, g8)
	a = m.M
	Fn10017(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto aY
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hb {
		goto aZ
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hc
	if hc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aZ:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		goto a0
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hf
	if hf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	if aK == 0 {
		at = bx
		au = f
		av = hd
		goto d
	}
	m2 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[180])))
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(m3)+76))
	if hh == 0 {
		goto c0
	}
	m4 = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l0, hg, aK)
	a = m.M
	hi = m4
c1:
	hj = 0
	if hj <= hi {
		goto c2
	}
	s = aK
	t = 0
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = hj
	goto a
cX:
	mZ = m.Env.PyObject_GetAttr(m, l0, g2)
	a = m.M
	aI = mZ
	goto cY
cZ:
	aW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	by = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < g4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = g4 + 1
c3:
	g5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g5 + 1
c4:
	dA = 3
	dB = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	cu = dA
	cv = dB
	aJ = by
	bz = aW
	goto S
d:
	iD = 0
	s = iD
	t = iD
	u = at
	n = au
	o = i
	p = c
	q = g
	v = av
	goto a
c0:
	m5 = m.Env.PyObject_SetAttr(m, l0, hg, aK)
	a = m.M
	hi = m5
	goto c1
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hk {
		goto a1
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hl
	if hl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	m6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[181])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hn == 0 {
		goto c5
	}
	m8 = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l0, hm)
	a = m.M
	aL = m8
c6:
	ho = 1035
	if aL != 0 {
		goto c7
	}
	at = ho
	au = f
	av = 0
	goto d
c5:
	m9 = m.Env.PyObject_GetAttr(m, l0, hm)
	a = m.M
	aL = m9
	goto c6
c7:
	hp = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[182])))
	hq = Fn10180(m, aL, nb)
	a = m.M
	if !(hp <= hq) {
		s = aL
		t = 0
		u = ho
		n = f
		o = i
		p = c
		q = g
		v = hp
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto a2
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	if hq == 0 {
		k = f
		goto l
	}
	nc = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[180])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if hu == 0 {
		goto c8
	}
	ne = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, l0, ht)
	a = m.M
	F = ne
c9:
	cw = 0
	cx = 1036
	if F == cw {
		at = cx
		au = f
		av = cw
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ng = m.G11
	if hv == ng {
		goto da
	}
	nh = m.G13
	if hv != nh {
		goto db
	}
da:
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if hw <= 1073741823 {
		goto dc
	}
	G = F
	bA = 0
	cC = 0
T:
	aq = f
	ag = cC
U:
	if bA != 0 {
		goto dd
	}
	nk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nl = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if nk != nl {
		goto de
	}
	if hB <= ag {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(nm+ag<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hC < 1073741824 {
		hE = hC
		dF = dD
		goto a3
	}
	dG = dD
a4:
	ah = dG
	cD = ag + 1
df:
	Fn10017(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hJ {
		dH = ah
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ + 1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = nq
dg:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[183])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn10017(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn10034(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn10017(m, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto a6
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a6:
	if cE == 0 {
		goto a5
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hP {
		aq = ah
		ag = cD
		goto U
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hQ
	if hQ != 0 {
		aq = ah
		ag = cD
		goto U
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	aq = ah
	ag = cD
	goto U
a5:
	s = 0
	t = G
	u = 1037
	n = ah
	o = i
	p = c
	q = g
	v = bB
	goto a
V:
	s = 0
	t = dN
	u = dO
	n = dP
	o = i
	p = c
	q = g
	v = dQ
	goto a
l:
	cF = 0
	cG = 1039
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[186])))
	ar = Fn10031(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[187])))
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hS == 0 {
		goto dh
	}
	nz = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ar, hR)
	a = m.M
	ai = nz
di:
	if ai == 0 {
		dN = ar
		dO = cG
		dP = k
		dQ = cF
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	nB = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[188])))
	nC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hW == 0 {
		goto dj
	}
	nD = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ai, hV)
	a = m.M
	aM = nD
dk:
	if aM != 0 {
		goto dl
	}
	s = ai
	t = 0
	u = cG
	n = k
	o = i
	p = c
	q = g
	v = cF
	goto a
c8:
	nf = m.Env.PyObject_GetAttr(m, l0, ht)
	a = m.M
	F = nf
	goto c9
a8:
	if 1073741823 < dC {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	hA = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hA
	if hA != 0 {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = cz
	bA = cA
	cC = cB
	goto T
db:
	cy = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if cy != 0 {
		goto dm
	}
	s = F
	t = 0
	u = cx
	n = f
	o = i
	p = c
	q = g
	v = cw
	goto a
dc:
	hx = hw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	hy = 0
	dC = hx
	cz = F
	cA = hy
	cB = hy
	goto a8
dm:
	ni = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ni)+112))
	if hz == 0 {
		s = F
		t = cy
		u = cx
		n = f
		o = i
		p = c
		q = g
		v = cw
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(F)))
	dC = nj
	cz = cy
	cA = hz
	cB = -1
	goto a8
m:
	hH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hH {
		k = aq
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hI
	if hI != 0 {
		k = aq
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = aq
	goto l
dd:
	hF = m.T0[bA].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if hF != 0 {
		ah = hF
		cD = ag
		goto df
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto m
	}
	nn = m.G15
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn10078(m, hG, no)
	a = m.M
	if np != 0 {
		goto dn
	}
	dN = G
	dO = cx
	dP = aq
	dQ = 0
	goto V
a3:
	*(*int32)(unsafe.Add(a, uint32(dF))) = hE + 1
	dG = dF
	goto a4
de:
	if hB <= ag {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(G+16+ag<<2)))
	hD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hD {
		dG = dE
		goto a4
	}
	hE = hD
	dF = dE
	goto a3
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
dh:
	nA = m.Env.PyObject_GetAttr(m, ar, hR)
	a = m.M
	ai = nA
	goto di
dj:
	nE = m.Env.PyObject_GetAttr(m, ai, hV)
	a = m.M
	aM = nE
	goto dk
dl:
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a9:
	hZ = 0
	h0 = Fn10187(m, c, aM)
	a = m.M
	if h0 < hZ {
		dN = aM
		dO = cG
		dP = k
		dQ = hZ
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ba:
	if h0 == 0 {
		goto do
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
dp:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[176])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn10017(m, l0)
	a = m.M
	if cH != 0 {
		goto dq
	}
	dR = bD
	dS = 1040
	dT = k
	goto P
W:
	nV = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[189])))
	nW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if ig == 0 {
		goto dr
	}
	nX = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, g, ie)
	a = m.M
	aN = nX
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	as = 1041
	if aN != 0 {
		goto dt
	}
	s = bD
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
do:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h7 + 1
du:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[176])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn10017(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	if cJ == bE {
		iN = bE
		iO = k
		iP = i
		iQ = c
		iR = g
		goto aR
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < h8 {
		goto bb
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = h9
	if h9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	ia = 0
	ib = m.G5
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < ic {
		eA = ib
		bb = ia
		bc = e
		bd = k
		be = l
		bf = i
		bg = r
		bh = x
		bi = j
		bj = c
		bk = g
		goto aa
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = ic + 1
	eA = id
	bb = ia
	bc = e
	bd = k
	be = l
	bf = i
	bg = r
	bh = x
	bi = j
	bj = c
	bk = g
	goto aa
dq:
	h4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < h4 {
		goto bc
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = h5
	if h5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bc:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nH = m.G33
	if dI != nH {
		goto dv
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		L = c
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
	L = c
	goto W
dv:
	nI = m.G27
	if dI != nI {
		goto dw
	}
	nJ = m.G27
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+44))
	nL = m.T0[nK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cI = nL
bd:
	if cI != 0 {
		L = cI
		goto W
	}
	dR = bD
	dS = 1041
	dT = k
	goto P
dw:
	nM = m.G25
	if dI == nM {
		nN = m.G25
		nO = *(*int32)(unsafe.Add(a, uint32(nN)+44))
		nP = m.T0[nO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		cI = nP
		goto bd
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[158])))
	nS = m.Env.PyObject_Format(m, c, nR)
	a = m.M
	cI = nS
	goto bd
dr:
	nY = m.Env.PyObject_GetAttr(m, g, ie)
	a = m.M
	aN = nY
	goto ds
dt:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	cK = 0
	H = Fn10034(m, aN, b+96|4, -2147483648, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	if H == 0 {
		s = cK
		t = 0
		u = as
		n = k
		o = i
		p = c
		q = g
		v = L
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
be:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nZ = m.G33
	if dJ != nZ {
		goto dx
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		ik = dK
		goto dy
	}
	ij = dK + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ij
	ik = ij
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	cL = H
	dL = ik
dz:
	if 1073741823 < dL {
		goto bf
	}
	il = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = il
	if il != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	im = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	in = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	oe = *(*int32)(unsafe.Add(a, uint32(L)+8))
	of = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	io = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	ip = 25
	iq = 31
	ir = 2
	is = 7
	it = Fn10154(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = it
	if it != 0 {
		goto dA
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dx:
	n0 = m.G27
	if dJ != n0 {
		goto dB
	}
	n1 = m.G27
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+44))
	n3 = m.T0[n2].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bF = n3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	if bF != 0 {
		goto dC
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dB:
	n4 = m.G25
	if dJ == n4 {
		n5 = m.G25
		n6 = *(*int32)(unsafe.Add(a, uint32(n5)+44))
		n7 = m.T0[n6].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		bF = n7
		goto bg
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[158])))
	oa = m.Env.PyObject_Format(m, H, n9)
	a = m.M
	bF = oa
	goto bg
dC:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	cL = bF
	dL = ob
	goto dz
dA:
	iu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iu {
		goto bh
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iv
	if iv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iw = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iw {
		goto bi
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ix
	if ix != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	og = m.G71
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	bG = Fn10034(m, oh, b+68, -2147483647, cM)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iy {
		goto bj
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iz
	if iz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bj:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iA
	if bG == iA {
		at = as
		au = k
		av = cM
		goto d
	}
	aX = 0
	Fn10087(m, bG, aX, aX, aX)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iB {
		at = as
		au = k
		av = aX
		goto d
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iC
	if iC != 0 {
		at = as
		au = k
		av = aX
		goto d
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	at = as
	au = k
	av = aX
	goto d
cI:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10049(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10017(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10017(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10017(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	iN = bK
	iO = n
	iP = o
	iQ = p
	iR = q
	goto aR
cn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i0 + 1
dD:
	i1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < i1 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = i1 + 1
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bk
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	bN = d2
	i4 = cQ
	i5 = 2
	i6 = b + 96
	goto co
cp:
	oL = m.G26
	if ak == oL {
		goto bl
	}
	oM = m.G14
	if ak == oM {
		goto bl
	}
	oN = m.G5
	if ak != oN {
		goto dF
	}
bl:
	oO = m.G26
	jg = base.B2i32(ak == oO)
dG:
	jh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jh {
		goto bm
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ji
	if ji != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if jg != 0 {
		goto dH
	}
	oP = m.G1
	bO = m.Env.PyObject_Repr(m, A)
	a = m.M
	if bO != 0 {
		goto dI
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jj
	bX = 1018
	bY = jj
	goto h
dF:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if jd <= je {
		jg = je
		goto dG
	}
	jf = 0
	kq = jf
	kr = jf
	ks = jd
	goto ai
dH:
	jk = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[150])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[192])))
	oU = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oT, d4, oU)
	a = m.M
	if bP == 0 {
		goto dJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jl {
		al = bP
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jl + 1
	al = bP
bn:
	oY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oZ = m.G32
	if oY == oZ {
		goto dK
	}
	bQ = al
	aZ = 0
	js = -2147483647
	jt = dq
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ju = 0
	o0 = Fn10034(m, bQ, jt, js, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o0
	if aZ == ju {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jv {
		goto X
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jw
	if jw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	jx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jx {
		goto bo
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jy
	if jy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bo:
	bR = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		goto dM
	}
	jz = 0
	j7 = bR
	j8 = jz
	j9 = jz
	goto an
dI:
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[158])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G33
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn10153(m, bO, oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if d3 != 0 {
		bT = d3
		goto aj
	}
	a7 = 1018
	a8 = cS
	goto f
dJ:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto dN
	}
	oV = m.G20
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, jm, oW)
	a = m.M
	if oX == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	jn = Fn10053(m, d4)
	a = m.M
	if jn == 0 {
		goto am
	}
	al = jn
	goto bn
dK:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jo {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jo + 1
dO:
	jp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = jp + 1
dP:
	jq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jq {
		goto bp
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jr
	if jr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	bQ = d5
	aZ = d6
	js = 2
	jt = b + 96
	goto dL
dM:
	o1 = m.G26
	if am == o1 {
		goto bq
	}
	o2 = m.G14
	if am == o2 {
		goto bq
	}
	o3 = m.G5
	if am != o3 {
		goto dQ
	}
bq:
	o4 = m.G26
	jD = base.B2i32(am == o4)
dR:
	jE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jE {
		goto br
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jF
	if jF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
br:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jG
	if jD == jG {
		goto dS
	}
	o5 = m.G1
	aP = 1020
	cT = m.Env.PyObject_Repr(m, D)
	a = m.M
	if cT == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[158])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G33
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn10153(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[193])))
	a1 = m.Env.PyUnicode_Concat(m, pa, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto dU
	}
	d7 = 0
	I = C
	S = d
	T = aP
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = d7
	ab = d7
	ac = d7
	J = a0
	goto b
dQ:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if jA <= jB {
		jD = jB
		goto dR
	}
	jC = 0
	j7 = jC
	j8 = jC
	j9 = jA
	goto an
dS:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jP {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jP + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = A
	jQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jQ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jQ + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = D
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[194])))
	an = m.Env.PyNumber_Remainder(m, pe, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an == 0 {
		goto D
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jR {
		goto bs
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jS
	if jS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT <= cU {
		goto bt
	}
	if cU <= jT>>1 {
		goto bt
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = jU + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cU + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cU<<2))) = an
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bu
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = y
	l = D
	r = A
	x = z
	goto ch
dU:
	jI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jI {
		goto bv
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jJ
	if jJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	pb = m.G34
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	a2 = Fn10034(m, pc, b+100, -2147483647, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	jK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jK {
		goto bw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jL
	if jL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jM
	if a2 == jM {
		bX = aP
		bY = d8
		goto h
	}
	a3 = 0
	Fn10087(m, a2, a3, a3, a3)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jN {
		bW = aP
		a6 = a3
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jO
	if jO != 0 {
		bW = aP
		a6 = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bX = aP
	bY = a3
	goto h
bt:
	pg = m.Env.PyList_Append(m, d, an)
	a = m.M
	if pg == -1 {
		goto D
	}
	goto dY
bE:
	ba = 0
	Fn10087(m, b2, ba, ba, ba)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kB {
		aQ = b0
		aR = ba
		goto e
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kC
	if kC != 0 {
		aQ = b0
		aR = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aQ = b0
	aR = ba
	goto e
}
