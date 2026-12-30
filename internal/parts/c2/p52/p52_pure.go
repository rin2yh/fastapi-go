//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p51"
	"unsafe"
)

func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eK, kF, kG, kH, kI, eL, eM, kJ, kK, eN, eO, kL, kM, eP, eQ int64
	var kN, b, dt, kO, du, dv, eR, dw, eS, dx, eT, dy, eU, kP, kQ, eV int32
	var kR, eW, kS, eX, cb, eY, kT, eZ, kU, e0, cc, kV, dz, kW, dA, cd int32
	var e1, e2, ce, e3, dB, dC, dD, e4, dE, e5, kX, e6, kY, e7, dF, kZ int32
	var e8, k0, e9, bc, k1, fa, fb, k2, k3, k4, T, U, f, fc, fd, fe int32
	var k5, dG, k6, bd, ff, k7, fg, fh, k8, k9, la, dH, lb, dI, be, fi int32
	var lc, ld, dJ, le, lf, s, fj, fk, lg, lh, fl, ap, fm, fn, fo, fp int32
	var li, lj, lk, fq, fr, g, fs, ll, dK, lm, bf, ft, fu, ln, lo, lp int32
	var fv, I, lq, fw, lr, fx, ls, lt, J, fy, fz, fA, lu, lv, dL, dM int32
	var fB, fC, fD, fE, fF, bg, aq, fG, t, fH, fI, fJ, fK, dN, lw, lx int32
	var ly, fL, fM, fN, lz, dO, cf, fO, c, fP, lA, dP, lB, bh, fQ, fR int32
	var lC, lD, lE, fS, K, lF, fT, lG, fU, lH, lI, L, N, fV, fW, lJ int32
	var lK, dQ, dR, fX, fY, fZ, f0, ar, bi, f1, f2, lL, lM, i, f3, f4 int32
	var f5, f6, dS, f7, lN, dT, lO, bj, f8, f9, lP, lQ, lR, ga, O, lS int32
	var gb, lT, gc, lU, lV, X, as, gd, ge, gf, gg, gh, gi, gj, cg, gk int32
	var gl, gm, l, dU, gn, gp, gq, lW, dV, bk, gr, dW, lX, j, gs, gt int32
	var gu, gv, gw, lY, lZ, at, gx, gy, gz, bl, o, gA, gB, gC, l4, gD int32
	var l5, l6, l7, l8, bm, dX, gE, gF, l9, gG, ma, mb, mc, md, me, gH int32
	var mf, gI, mg, bn, gJ, mh, gK, ch, gL, gM, gN, ci, mi, cj, gO, mj int32
	var mk, gP, ml, dY, mm, bo, gQ, gR, mn, mo, mp, gS, v, gT, gU, mq int32
	var mr, bp, gV, gW, bq, ms, mt, dZ, d0, gX, gY, gZ, g0, g1, br, g2 int32
	var au, P, g3, g4, g5, g6, g7, g8, g9, ck, ha, mu, mv, hb, hc, hd int32
	var mw, mx, d1, cl, he, bs, my, mz, d2, hf, hg, hh, k, hi, h, mA int32
	var d3, hj, mB, mC, d4, d5, hk, hl, mD, hm, cm, bt, w, d6, d, hn int32
	var mE, e, ho, hp, hq, hr, hs, mF, mG, av, ht, hu, p, hv, hw, hx int32
	var mH, hy, mI, mJ, mK, mL, bu, d7, hz, hA, mM, hB, mN, mO, mP, mQ int32
	var mR, hC, mS, hD, mT, bv, hE, mU, hF, hG, cn, hH, hI, hJ, co, mV int32
	var cp, hK, mW, mX, hL, hM, mY, mZ, x, hN, hO, hP, cq, hQ, hR, m0 int32
	var m1, n, hS, d8, hT, hU, hV, hW, hX, hY, m2, d9, m3, bw, hZ, h0 int32
	var m4, m5, m6, h1, r, h2, h3, m7, m8, cr, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, m9, na, nb, nc, bx, q, ic, id, ie, ig, nd, ne, aw, ea int32
	var ih, ii, ij, nf, ng, nh, ni, nj, nk, nl, nm, ik, il, nn, ax, Q int32
	var im, no, np, ay, eb, in, io, ip, nq, nr, ns, nt, nu, nv, nw, nx int32
	var iq, ir, ny, az, is, Y, it, aA, iu, iv, iw, ec, nz, nA, by, nB int32
	var u, ix, iy, iz, iA, iB, iC, nC, nD, iD, iE, iF, nE, ed, cs, iG int32
	var V, ee, W, iH, iI, iJ, iK, iL, iM, nF, iN, ef, nG, nH, iO, nI int32
	var nJ, nK, nL, eg, iP, R, iQ, iR, iS, iT, iU, ct, iV, nM, nN, nO int32
	var nP, nQ, nR, nS, iW, iX, iY, nT, nU, aB, eh, iZ, i0, i1, nV, nW int32
	var nX, nY, nZ, n0, n1, n2, i2, i3, n3, aC, Z, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, cu, cv, je, n4, n5, ei, cw, cx, cy, jf, jg int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, aD, aa, ab, aE, aF, cz, jq int32
	var jr, js, ej, aG, aH, aI, aJ, cA, cB, cC, cD, jt, ju, jv, jw, jx int32
	var jy, jz, jA, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, jB, cO, cP int32
	var cQ, ek, el, cR, jC, jD, jE, jF, cS, em, en, eo, ep, eq, er, es int32
	var et, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, eu, ac, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, jS, jT, bM, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, jU, jV, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, jW, jX, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, jY, jZ, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, j0 int32
	var j1, j2, j3, eH, eI, eJ, b0, j4, j5, bb, y, z, A, B, C, D int32
	var E, F, G, H, j6, b1, b2, S, b3, b4, dj, b5, b6, b7, b8, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dk int32
	var kn, ko, dl, kp, kq, dm, kr, ks, dn, kt, ku, kv, do, n6, n7, n8 int32
	var dp, kw, kx, dq, ky, kz, dr, kA, kB, ds, kC, kD, kE, b9, ca int32
	var n9, oa, ob float64
	_, _, _, _ = k1, k4, nS, n8
	eK = 0
	kN = m.G0
	b = kN - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	dt = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kO
	kF = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == 0 {
		goto ac
	}
	du = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if du < 0 {
		goto t
	}
	if du == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 55080
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc + 27635
	k1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bA
	}
	fa = bc + 6745
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	if l2 < 2 {
		goto bC
	}
	fb = 4
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	k2 = m.G15
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, bc+124861, b)
	a = m.M
j:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dq == 0 {
		goto u
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ky {
		goto u
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kz
	if kz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
u:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dr == 0 {
		goto v
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kA {
		goto v
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kB
	if kB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
v:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ds == 0 {
		goto w
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kC {
		goto w
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kD
	if kD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	kE = m.G1
	Fn249(m, kE+55073, 211, kE+3523)
	a = m.M
	b9 = 0
	ca = b
k:
	m.G0 = ca + 128
	return b9
t:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dp == 0 {
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < kw {
		goto j
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kx
	if kx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 55080
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do + 27635
	n6 = m.G15
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, do+124861, b+48)
	a = m.M
	goto t
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fc + 1
bE:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fe = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	dG = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[4])))
	k6 = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, k5, dG, k6)
	a = m.M
	if bd == 0 {
		goto bF
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ff < 1073741824 {
		goto bG
	}
	k7 = m.G5
	if bd == k7 {
		goto x
	}
	g = 0
d:
	fs = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	dK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[4])))
	lm = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ll, dK, lm)
	a = m.M
	if bf == 0 {
		goto bH
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ft {
		I = bf
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ft + 1
	I = bf
ai:
	lq = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[5])))
	lr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if fx == 0 {
		goto bI
	}
	ls = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, I, fw)
	a = m.M
	J = ls
bJ:
	if J != 0 {
		goto bK
	}
	fy = 0
	gg = I
	gh = fy
	gi = 225
	gj = fy
bL:
	cg = 0
	jt = gg
	ju = cg
	jv = cg
	jw = gh
	jx = cg
	jy = gi
	jz = gj
	jA = cg
bM:
	cE = jt
	cF = ju
	cG = 0
	cH = jv
	cI = jw
	cJ = f
	cK = jx
	cL = jy
	cM = jz
	cN = jA
y:
	jB = 0
	cT = cE
	cU = cF
	cV = cG
	cW = cH
	cX = cI
	cY = cJ
	cZ = g
	c0 = cK
	c1 = cL
	c2 = cM
	c3 = jB
	c4 = jB
	c5 = cN
bN:
	jW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jW {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jX
	if jX != 0 {
		bN = cU
		bO = cV
		bP = b
		bQ = cW
		bR = cX
		bS = cY
		bT = cZ
		bU = c0
		bV = c1
		bW = c2
		bX = c3
		bY = c4
		bZ = c5
		goto z
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bN = cU
	bO = cV
	bP = b
	bQ = cW
	bR = cX
	bS = cY
	bT = cZ
	bU = c0
	bV = c1
	bW = c2
	bX = c3
	bY = c4
	bZ = c5
z:
	if bO == 0 {
		ad = bN
		ae = bP
		af = bQ
		ag = bR
		ah = bS
		ai = bT
		aj = bU
		ak = bV
		al = bW
		am = bX
		an = bY
		ao = bZ
		goto A
	}
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
	df = bW
	dg = bX
	dh = bY
	di = bZ
bO:
	jY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jY {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jZ
	if jZ != 0 {
		ad = c6
		ae = c8
		af = c9
		ag = da
		ah = db
		ai = dc
		aj = dd
		ak = de
		al = df
		am = dg
		an = dh
		ao = di
		goto A
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	ad = c6
	ae = c8
	af = c9
	ag = da
	ah = db
	ai = dc
	aj = dd
	ak = de
	al = df
	am = dg
	an = dh
	ao = di
A:
	if an == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if am == 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < j2 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j3
	if j3 != 0 {
		y = ad
		z = ae
		A = af
		B = ag
		C = ah
		D = ai
		E = aj
		F = ak
		G = al
		H = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
	E = aj
	F = ak
	G = al
	H = ao
a:
	j6 = m.G1
	Fn249(m, j6+55073, F, j6+3523)
	a = m.M
	b1 = 0
	b2 = y
	S = z
	b3 = A
	b4 = B
	dj = C
	b5 = D
	b6 = E
	b7 = G
	b8 = H
bP:
	if b5 == 0 {
		goto C
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < j7 {
		goto C
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = j8
	if j8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
C:
	if b4 == 0 {
		goto D
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j9 {
		goto D
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ka
	if ka != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
D:
	if b7 == 0 {
		goto E
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		goto E
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kc
	if kc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
E:
	if b3 == 0 {
		goto F
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kd {
		goto F
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ke
	if ke != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
F:
	if b2 == 0 {
		goto G
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kf {
		goto G
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kg
	if kg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
G:
	if b8 == 0 {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kh {
		goto H
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ki
	if ki != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	if b6 == 0 {
		goto I
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kj {
		goto I
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kk
	if kk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	kl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kl {
		goto aj
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = km
	if km != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if dk == 0 {
		goto J
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kn {
		goto J
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ko
	if ko != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if dl == 0 {
		goto K
	}
	kp = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kp {
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kq
	if kq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dm == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
L:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if dn == 0 {
		b9 = b1
		ca = S
		goto k
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kt {
		b9 = b1
		ca = S
		goto k
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ku
	if ku != 0 {
		b9 = b1
		ca = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	b9 = b1
	ca = S
	goto k
ac:
	dA = 0
	switch l2 + -2 {
	case 0:
		dB = dA
		dC = dA
		goto ak
	case 1:
		e2 = dA
		goto al
	case 2:
		goto bQ
	default:
		goto bz
	}
ad:
	kP = m.G1
	kQ = Fn346(m, l3, l1+l2<<2, b+96, b+80, l2, du, kP+55080)
	a = m.M
	if kQ < 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eV != 0 {
		cb = eV
		goto bR
	}
	kR = m.G17
	eW = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < eW {
		goto bS
	}
	kS = m.G17
	*(*int32)(unsafe.Add(a, uint32(kS))) = eW + 1
bS:
	eX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	cb = eX
bR:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eY != 0 {
		cc = eY
		goto bT
	}
	kT = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < eZ {
		goto bU
	}
	kU = m.G17
	*(*int32)(unsafe.Add(a, uint32(kU))) = eZ + 1
bU:
	e0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e0
	cc = e0
bT:
	if 1 < uint32(l2) {
		T = cb
		U = cc
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if kV == 0 {
		kv = l2
		goto ah
	}
	dz = l2 + 1
	if dz == 2 {
		T = cb
		U = cc
		goto c
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b+80+dz<<2)))
	if kW == 0 {
		kv = dz
		goto ah
	}
	T = cb
	U = cc
	goto c
ae:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dy
	goto ad
af:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < eT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = eT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	goto af
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dv
	goto ag
ak:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e4 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e5 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = e5 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	if dB != 0 {
		dF = dB
		goto b1
	}
	kX = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < e6 {
		goto b2
	}
	kY = m.G17
	*(*int32)(unsafe.Add(a, uint32(kY))) = e6 + 1
b2:
	e7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	dF = e7
b1:
	if dC != 0 {
		T = dF
		U = dC
		goto c
	}
	kZ = m.G17
	e8 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < e8 {
		goto b3
	}
	k0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(k0))) = e8 + 1
b3:
	e9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	T = dF
	U = e9
	goto c
al:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = e3 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	dB = ce
	dC = e2
	goto ak
bQ:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e1 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e1 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	e2 = cd
	goto al
bA:
	fa = bc + 7219
	goto bB
bC:
	fb = 2
	goto bD
am:
	bb = 0
	y = bb
	z = b
	A = bb
	B = bb
	C = f
	D = bb
	E = j4
	F = j5
	G = bb
	H = bb
	goto a
an:
	j4 = 0
	j5 = 219
	goto am
M:
	b0 = 0
	y = b0
	z = b
	A = b0
	B = b0
	C = f
	D = eH
	E = eI
	F = eJ
	G = b0
	H = b0
	goto a
e:
	if aY == 0 {
		bN = aZ
		bO = a0
		bP = b
		bQ = a1
		bR = a2
		bS = a3
		bT = a4
		bU = a5
		bV = a6
		bW = a7
		bX = a8
		bY = a9
		bZ = ba
		goto z
	}
	cT = aY
	cU = aZ
	cV = a0
	cW = a1
	cX = a2
	cY = a3
	cZ = a4
	c0 = a5
	c1 = a6
	c2 = a7
	c3 = a8
	c4 = a9
	c5 = ba
	goto bN
l:
	jU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jU {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jV
	if jV != 0 {
		aY = aK
		aZ = aL
		a0 = aM
		a1 = aO
		a2 = aP
		a3 = aQ
		a4 = aR
		a5 = aS
		a6 = aT
		a7 = aU
		a8 = aV
		a9 = aW
		ba = aX
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aY = aK
	aZ = aL
	a0 = aM
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	goto e
ao:
	if ex == 0 {
		aY = bM
		aZ = ev
		a0 = ew
		a1 = ey
		a2 = bM
		a3 = ez
		a4 = eA
		a5 = eB
		a6 = eC
		a7 = eD
		a8 = eE
		a9 = eF
		ba = eG
		goto e
	}
	aK = bM
	aL = ev
	aM = ew
	aN = ex
	aO = ey
	aP = bM
	aQ = ez
	aR = eA
	aS = eB
	aT = eC
	aU = eD
	aV = eE
	aW = eF
	aX = eG
	goto l
f:
	jS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jS {
		goto ap
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jT
	if jT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	bM = bD
	ev = bz
	ew = bA
	ex = bB
	ey = bC
	ez = bE
	eA = bF
	eB = bK
	eC = bG
	eD = bH
	eE = bI
	eF = bJ
	eG = bL
	goto ao
aq:
	eu = 0
	ac = jH
	bz = jI
	bA = eu
	bB = jJ
	bC = jK
	bD = jL
	bE = jM
	bF = jN
	bG = jO
	bH = jP
	bI = eu
	bJ = eu
	bK = jQ
	bL = jR
	goto f
N:
	jG = 0
	jH = em
	jI = en
	jJ = jG
	jK = eo
	jL = ep
	jM = f
	jN = eq
	jO = er
	jP = es
	jQ = jG
	jR = et
	goto aq
ar:
	cS = 0
	em = jC
	en = cS
	eo = cS
	ep = jD
	eq = jE
	er = jF
	es = cS
	et = cS
	goto N
x:
	dJ = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[6])))
	s = Fn242(m, lf, dJ, dJ)
	a = m.M
	if s != 0 {
		goto b6
	}
	j4 = dJ
	j5 = 220
	goto am
as:
	if 1073741823 < dI {
		goto at
	}
	fi = dI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fi
	if fi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	lc = m.G5
	if be == lc {
		goto x
	}
	g = 0
	goto d
bF:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto b7
	}
	k8 = m.G22
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fh, k9)
	a = m.M
	if la == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dH = Fn269(m, dG)
	a = m.M
	if dH == 0 {
		goto an
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = lb
	be = dH
	goto as
bG:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg
	dI = fg
	be = bd
	goto as
at:
	ld = m.G5
	if be == ld {
		goto x
	}
	g = 0
	goto d
b6:
	fj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fj {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fj + 1
b8:
	fk = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	fl = 0
	ap = m.Env.PyObject_VectorcallMethod(m, lh, b+96, int32(-2147483646), fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fm {
		goto au
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fn
	if fn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if ap == 0 {
		eH = s
		eI = fl
		eJ = 222
		goto M
	}
	fo = 0
	fp = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[3])))
	lj = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[4])))
	lk = m.Env.PyDict_SetItem(m, li, lj, ap)
	a = m.M
	if !(fo <= lk) {
		jC = ap
		jD = fo
		jE = s
		jF = 222
		goto ar
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		g = s
		goto d
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		g = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = s
	goto d
av:
	eH = g
	eI = 0
	eJ = 225
	goto M
bH:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto b9
	}
	ln = m.G22
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, fu, lo)
	a = m.M
	if lp == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fv = Fn269(m, dK)
	a = m.M
	if fv == 0 {
		goto av
	}
	I = fv
	goto ai
bI:
	lt = m.Env.PyObject_GetAttr(m, I, fw)
	a = m.M
	J = lt
	goto bJ
O:
	cR = 0
	y = cR
	z = b
	A = cR
	B = c
	C = f
	D = g
	E = el
	F = 226
	G = cR
	H = cR
	goto a
m:
	ek = 0
	y = ek
	z = b
	A = ek
	B = c
	C = cO
	D = g
	E = cP
	F = cQ
	G = i
	H = ek
	goto a
aw:
	cO = f
	cP = dS
	cQ = 228
	goto m
ca:
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gk {
		goto ax
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gl
	if gl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	if gf == 0 {
		goto cb
	}
	gm = 0
	l = m.Env.PyList_New(m, gm)
	a = m.M
	if l != 0 {
		goto cc
	}
	cO = f
	cP = gm
	cQ = 229
	goto m
bK:
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	lu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lv = m.G12
	if lu == lv {
		goto cd
	}
	fF = b + 100
	bg = J
	aq = 0
	fG = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	t = Fn253(m, bg, fF, fG)
	a = m.M
	if aq == 0 {
		goto P
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fH {
		goto P
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fI
	if fI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	fJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
az:
	dN = 0
	if t != 0 {
		goto cf
	}
	eH = g
	eI = dN
	eJ = 225
	goto M
cd:
	dL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fB {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = fB + 1
cg:
	fC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fC + 1
ch:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	fF = b + 96
	bg = dL
	aq = dM
	fG = 2
	goto ce
cf:
	lw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lx = m.G14
	if lw != lx {
		goto aB
	}
	ly = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, t)
	a = m.M
	if ly == 0 {
		goto aB
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if fL <= 1073741823 {
		goto ci
	}
	c = t
Q:
	fP = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[4])))
	lB = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lA, dP, lB)
	a = m.M
	if bh == 0 {
		goto cj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		K = bh
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fQ + 1
	K = bh
aC:
	lF = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[9])))
	lG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fU == 0 {
		goto ck
	}
	lH = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, K, fT)
	a = m.M
	L = lH
cl:
	if L != 0 {
		goto cm
	}
	N = 0
	aK = N
	aL = N
	aM = N
	aN = K
	aO = N
	aP = c
	aQ = f
	aR = g
	aS = N
	aT = 226
	aU = N
	aV = N
	aW = N
	aX = N
	goto l
aD:
	if 1073741823 < dO {
		c = cf
		goto Q
	}
	fO = dO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fO
	if fO != 0 {
		c = cf
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = cf
	goto Q
aB:
	fN = m.Env.PySequence_List(m, t)
	a = m.M
	if fN != 0 {
		goto cn
	}
	jC = t
	jD = 0
	jE = g
	jF = 225
	goto ar
ci:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	dO = fM
	cf = t
	goto aD
cn:
	lz = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = lz
	cf = fN
	goto aD
cj:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	lC = m.G22
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, fR, lD)
	a = m.M
	if lE == 0 {
		el = dN
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fS = Fn269(m, dP)
	a = m.M
	if fS == 0 {
		el = dN
		goto O
	}
	K = fS
	goto aC
ck:
	lI = m.Env.PyObject_GetAttr(m, K, fT)
	a = m.M
	L = lI
	goto cl
cm:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	lJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lK = m.G12
	if lJ == lK {
		goto cp
	}
	ar = 0
	bi = L
	f1 = b + 100
	f2 = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fd
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lM
	i = Fn253(m, bi, f1, f2)
	a = m.M
	if ar == 0 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f5 {
		goto aF
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f6
	if f6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	dS = 0
	if i == dS {
		el = dS
		goto O
	}
	f7 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[11])))
	lO = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lN, dT, lO)
	a = m.M
	if bj == 0 {
		goto cr
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f8 {
		O = bj
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = f8 + 1
	O = bj
aG:
	lS = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[12])))
	lT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if gc == 0 {
		goto cs
	}
	lU = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, O, gb)
	a = m.M
	X = lU
ct:
	if X != 0 {
		goto cu
	}
	as = 0
	c6 = as
	c7 = O
	c8 = b
	c9 = as
	da = c
	db = f
	dc = g
	dd = as
	de = 228
	df = i
	dg = as
	dh = as
	di = as
	goto bO
cp:
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fX + 1
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fY + 1
cw:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	ar = dR
	bi = dQ
	f1 = b + 96
	f2 = 3
	goto cq
cr:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cx
	}
	lP = m.G22
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, f9, lQ)
	a = m.M
	if lR == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	ga = Fn269(m, dT)
	a = m.M
	if ga == 0 {
		goto aw
	}
	O = ga
	goto aG
cs:
	lV = m.Env.PyObject_GetAttr(m, O, gb)
	a = m.M
	X = lV
	goto ct
cu:
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	gf = m.Env.PyObject_IsInstance(m, f, X)
	a = m.M
	if gf != -1 {
		goto ca
	}
	gg = X
	gh = c
	gi = 228
	gj = i
	goto bL
n:
	jt = c
	ju = j
	jv = l
	jw = c
	jx = 0
	jy = cC
	jz = i
	jA = cD
	goto bM
o:
	cE = c
	cF = e
	cG = cA
	cH = h
	cI = c
	cJ = k
	cK = w
	cL = cB
	cM = i
	cN = d
	goto y
aJ:
	cE = c
	cF = e
	cG = cq
	cH = h
	cI = c
	cJ = k
	cK = n
	cL = 245
	cM = i
	cN = d
	goto y
b:
	aK = c
	aL = e
	aM = aG
	aN = r
	aO = h
	aP = c
	aQ = k
	aR = g
	aS = n
	aT = aH
	aU = i
	aV = aI
	aW = aJ
	aX = d
	goto l
S:
	aG = 0
	aH = ee
	aI = ej
	aJ = W
	goto b
p:
	cz = m.Env.PyList_AsTuple(m, aa)
	a = m.M
	if cz != 0 {
		goto cy
	}
	y = aD
	z = b
	A = aa
	B = c
	C = ab
	D = g
	E = aE
	F = 251
	G = i
	H = aF
	goto a
aK:
	aD = jl
	aa = jm
	ab = jn
	aE = jo
	aF = jp
	goto p
aL:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	jl = jg
	jm = jh
	jn = ji
	jo = jj
	jp = jk
	goto aK
cb:
	my = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+87)))
	if mz&4 != 0 {
		k = f
		goto aM
	}
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d2 != 0 {
		goto cz
	}
	cO = f
	cP = 0
	cQ = 237
	goto m
cc:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		gp = dU
		goto cA
	}
	gn = dU + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	gp = gn
cA:
	gq = 0
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW < 1 {
		d1 = gp
		cl = gq
		goto aN
	}
	dV = 0
	bk = dV
	gr = dV
	dW = dV
cB:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(lX+dW)))
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gs + 1
cC:
	if bk == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	gv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gv + 1
cD:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gw
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	at = m.Env.PyObject_VectorcallMethod(m, lZ, b+96, int32(-2147483647), gw)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		goto aO
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gy
	if gy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	gz = 231
	bl = 0
	if at == bl {
		cC = gz
		cD = bl
		goto n
	}
	o = Fn378(m, at, -1, 1)
	a = m.M
	if o != 0 {
		goto cE
	}
	cE = c
	cF = j
	cG = at
	cH = l
	cI = c
	cJ = f
	cK = 0
	cL = gz
	cM = i
	cN = bl
	goto y
aN:
	if d1 <= 1073741823 {
		goto cF
	}
	aD = cl
	aa = l
	ab = f
	aE = gq
	aF = 0
	goto p
cG:
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = mx
	cl = j
	goto aN
cE:
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	gC = 1
	l4 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[14])))
	if o == gD {
		ch = gC
		goto U
	}
	l5 = m.G5
	if o == l5 {
		goto aQ
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l7 = m.G27
	if l6 != l7 {
		goto cH
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if l8 != 1 {
		goto aQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dX = bm & 32
	gE = int32(uint32(bm)>>2) & 7
	if gE == 1 {
		goto cI
	}
	if gE != 2 {
		goto cJ
	}
	if dX == 0 {
		goto cK
	}
	if bm&64 != 0 {
		goto cL
	}
	gF = 28
cM:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+gF))))
	bn = l9
q:
	if bn == 37 {
		ch = gC
		goto U
	}
aQ:
	ch = 0
U:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	if ch == 0 {
		goto cN
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	mi = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[14])))
	if gN <= ci {
		goto aS
	}
	if ci <= gN>>1 {
		goto aS
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gO + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	mj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mj+ci<<2))) = cj
r:
	hd = gr + 1
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hd < mw {
		bk = j
		gr = hd
		dW = dW + 4
		goto cB
	}
	goto cG
cH:
	gJ = 0
	mh = m.Env.PyObject_RichCompare(m, o, gD, int32(2))
	a = m.M
	gK = Fn363(m, mh)
	a = m.M
	if gJ <= gK {
		ch = gK
		goto U
	}
	em = o
	en = j
	eo = l
	ep = c
	eq = g
	er = 231
	es = i
	et = gJ
	goto N
cJ:
	if dX == 0 {
		goto cP
	}
	if bm&64 != 0 {
		goto cQ
	}
	gH = 28
cR:
	gI = o + gH
cS:
	mg = *(*int32)(unsafe.Add(a, uint32(gI)))
	bn = mg
	goto q
cK:
	md = *(*int32)(unsafe.Add(a, uint32(o)+28))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(md))))
	bn = me
	goto q
cI:
	if dX == 0 {
		goto cT
	}
	if bm&64 != 0 {
		goto cU
	}
	gG = 28
cV:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(o+gG))))
	bn = ma
	goto q
cL:
	gF = 20
	goto cM
cT:
	mb = *(*int32)(unsafe.Add(a, uint32(o)+28))
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(mb))))
	bn = mc
	goto q
cU:
	gG = 20
	goto cV
cP:
	mf = *(*int32)(unsafe.Add(a, uint32(o)+28))
	gI = mf
	goto cS
cQ:
	gH = 20
	goto cR
cN:
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[3])))
	dY = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[15])))
	mm = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dY, mm)
	a = m.M
	if bo == 0 {
		goto cW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gQ {
		v = bo
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gQ + 1
	v = bo
aT:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gT + 1
cX:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gU
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bp = m.Env.PyObject_VectorcallMethod(m, mr, b+96, int32(-2147483647), gU)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gV {
		goto aU
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gW
	if gW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aU:
	if bp != 0 {
		goto cY
	}
	bq = 0
	aK = c
	aL = j
	aM = bq
	aN = v
	aO = l
	aP = c
	aQ = f
	aR = g
	aS = bq
	aT = 234
	aU = i
	aV = bq
	aW = bq
	aX = bq
	goto l
aS:
	mk = m.Env.PyList_Append(m, l, cj)
	a = m.M
	if mk != -1 {
		goto r
	}
	cC = 232
	cD = bl
	goto n
aV:
	cC = 234
	cD = bl
	goto n
cW:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto cZ
	}
	mn = m.G22
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, gR, mo)
	a = m.M
	if mp == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gS = Fn269(m, dY)
	a = m.M
	if gS == 0 {
		goto aV
	}
	v = gS
	goto aT
cY:
	ms = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mt = m.G12
	if ms == mt {
		goto c0
	}
	g1 = -2147483644
	br = v
	g2 = b + 96 | 4
	au = 0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	P = Fn253(m, br, g2, g1)
	a = m.M
	if au == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g3 {
		goto V
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g4
	if g4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto aW
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g6
	if g6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aW:
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto aX
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aX:
	if P != 0 {
		goto c2
	}
	cC = 234
	cD = 0
	goto n
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gX + 1
c3:
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gY + 1
c4:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	g1 = 5
	br = dZ
	g2 = b + 96
	au = d0
	goto c1
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if g9 <= ck {
		goto aZ
	}
	if ck <= g9>>1 {
		goto aZ
	}
	ha = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ha {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ha + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ck + 1
	mu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mu+ck<<2))) = P
c6:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto r
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
aZ:
	mv = m.Env.PyList_Append(m, l, P)
	a = m.M
	if mv != -1 {
		goto c6
	}
	em = P
	en = j
	eo = l
	ep = c
	eq = g
	er = 234
	es = i
	et = 0
	goto N
cF:
	he = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	bs = 0
	if he == bs {
		jg = cl
		jh = l
		ji = f
		jj = bs
		jk = bs
		goto aL
	}
	aD = cl
	aa = l
	ab = f
	aE = bs
	aF = bs
	goto p
aM:
	hi = 0
	h = m.Env.PyList_New(m, hi)
	a = m.M
	if h != 0 {
		goto c7
	}
	cO = k
	cP = hi
	cQ = 238
	goto m
cz:
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d2)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hg {
		goto a0
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hh
	if hh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a0:
	k = d2
	goto aM
c7:
	mA = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[16])))
	hj = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < hj {
		d4 = d3
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = hj + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[16])))
	d4 = mC
c9:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		hl = d5
		goto da
	}
	hk = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hk
	hl = hk
da:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= mD {
		goto db
	}
	hm = 0
	ei = hl
	cw = hm
	cx = hm
	cy = d4
dc:
	if 1073741823 < ei {
		jl = cw
		jm = h
		jn = k
		jo = cx
		jp = cy
		goto aK
	}
	jf = ei + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jf
	if jf != 0 {
		aD = cw
		aa = h
		ab = k
		aE = cx
		aF = cy
		goto p
	}
	jg = cw
	jh = h
	ji = k
	jj = cx
	jk = cy
	goto aL
db:
	cm = 0
	bt = cm
	w = cm
	d6 = cm
	d = d4
	hn = cm
dd:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(mE+d6)))
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
de:
	if bt == 0 {
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hp {
		goto W
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hq
	if hq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
W:
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hr + 1
df:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hs
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	av = m.Env.PyObject_VectorcallMethod(m, mG, b+96, int32(-2147483647), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ht {
		goto a1
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hu
	if hu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	if av != 0 {
		goto dg
	}
	cA = 0
	cB = 241
	goto o
dh:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ei = n5
	cw = e
	cx = cu
	cy = cv
	goto dc
dg:
	p = Fn378(m, av, -1, 1)
	a = m.M
	if p == 0 {
		jH = av
		jI = e
		jJ = 0
		jK = h
		jL = c
		jM = k
		jN = g
		jO = 241
		jP = i
		jQ = w
		jR = d
		goto aq
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto a2
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a2:
	hx = 1
	mH = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[14])))
	if p == hy {
		cn = hx
		goto X
	}
	mI = m.G5
	if p == mI {
		goto a3
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mK = m.G27
	if mJ != mK {
		goto di
	}
	mL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mL != 1 {
		goto a3
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d7 = bu & 32
	hz = int32(uint32(bu)>>2) & 7
	if hz == 1 {
		goto dj
	}
	if hz != 2 {
		goto dk
	}
	if d7 == 0 {
		goto dl
	}
	if bu&64 != 0 {
		goto dm
	}
	hA = 28
dn:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(p+hA))))
	bv = mM
s:
	if bv == 37 {
		cn = hx
		goto X
	}
a3:
	cn = 0
X:
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		goto a4
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	if cn == 0 {
		goto do
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+8))
	mV = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[14])))
	if hJ <= co {
		goto a5
	}
	if co <= hJ>>1 {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hK + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = co + 1
	mW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+co<<2))) = cp
	cu = w
	cv = d
a6:
	je = hn + 1
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if je < n4 {
		bt = e
		w = cu
		d6 = d6 + 4
		d = cv
		hn = je
		goto dd
	}
	goto dh
di:
	hE = 0
	mU = m.Env.PyObject_RichCompare(m, p, hy, int32(2))
	a = m.M
	hF = Fn363(m, mU)
	a = m.M
	if hE <= hF {
		cn = hF
		goto X
	}
	hG = 0
	bM = c
	ev = e
	ew = hE
	ex = p
	ey = h
	ez = k
	eA = g
	eB = w
	eC = 241
	eD = i
	eE = hG
	eF = hG
	eG = d
	goto ao
dk:
	if d7 == 0 {
		goto dq
	}
	if bu&64 != 0 {
		goto dr
	}
	hC = 28
ds:
	hD = p + hC
dt:
	mT = *(*int32)(unsafe.Add(a, uint32(hD)))
	bv = mT
	goto s
dl:
	mQ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	bv = mR
	goto s
dj:
	if d7 == 0 {
		goto du
	}
	if bu&64 != 0 {
		goto dv
	}
	hB = 28
dw:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(p+hB))))
	bv = mN
	goto s
dm:
	hA = 20
	goto dn
du:
	mO = *(*int32)(unsafe.Add(a, uint32(p)+28))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	bv = mP
	goto s
dv:
	hB = 20
	goto dw
dq:
	mS = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hD = mS
	goto dt
dr:
	hC = 20
	goto ds
do:
	hL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hL {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hL + 1
dx:
	hM = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	x = m.Env.PyObject_VectorcallMethod(m, mZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto a7
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hP = 244
	cq = 0
	if x == cq {
		cA = cq
		cB = hP
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hQ + 1
dy:
	hR = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	n = m.Env.PyObject_VectorcallMethod(m, m1, b+96, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hS {
		goto Y
	}
	d8 = hS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d8
	if d8 != 0 {
		hU = d8
		goto dz
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hT {
		goto Y
	}
	hU = hT
dz:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hV
	if hV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	if n == 0 {
		cA = cq
		cB = hP
		goto o
	}
	if w == 0 {
		goto Z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto Z
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[3])))
	d9 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[15])))
	m3 = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, m2, d9, m3)
	a = m.M
	if bw == 0 {
		goto dA
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hZ {
		r = bw
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hZ + 1
	r = bw
a8:
	h2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h2 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h2 + 1
dB:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h3
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	cr = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483647), h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto a9
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a9:
	h6 = 0
	if cr != 0 {
		goto dC
	}
	h7 = 0
	aG = h7
	aH = 245
	aI = h6
	aJ = h7
	goto b
a5:
	mX = m.Env.PyList_Append(m, h, cp)
	a = m.M
	if mX != -1 {
		cu = w
		cv = d
		goto a6
	}
	cA = 0
	cB = 242
	goto o
dA:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto dD
	}
	m4 = m.G22
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, h0, m5)
	a = m.M
	if m6 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	h1 = Fn269(m, d9)
	a = m.M
	if h1 == 0 {
		goto aJ
	}
	r = h1
	goto a8
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(h8)+56))
	if ia == 0 {
		goto ba
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	if ib == 0 {
		goto ba
	}
	m9 = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	bx = m9
bb:
	if bx != 0 {
		goto dE
	}
	aG = 0
	aH = 246
	aI = h6
	aJ = cr
	goto b
ba:
	if h9 == 0 {
		goto dF
	}
	na = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if na != 0 {
		nb = Fn376(m, k, d)
		a = m.M
		bx = nb
		goto bb
	}
dF:
	nc = Fn377(m, k, d)
	a = m.M
	bx = nc
	goto bb
dE:
	q = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if q == 0 {
		ic = 0
		ac = bx
		bz = e
		bA = ic
		bB = r
		bC = h
		bD = c
		bE = k
		bF = g
		bG = 245
		bH = i
		bI = ic
		bJ = cr
		bK = n
		bL = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cr
	id = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < id {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = id + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = T
	ie = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ie {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ie + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = U
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nd = m.G26
	ne = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[20])))
	if ig != nd {
		goto dI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ea&1 == 0 {
		goto dJ
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ih {
		Q = aw
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ih + 1
	Q = aw
bc:
	im = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G26
	np = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[20])))
	if im != no {
		goto dK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eb&1 == 0 {
		goto dL
	}
	in = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < in {
		Y = ay
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = in + 1
	Y = ay
bd:
	it = 249
	aA = Fn379(m, Y, n, 0)
	a = m.M
	if aA != 0 {
		goto dM
	}
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = 0
	bJ = Y
	bK = n
	bL = d
	goto f
dN:
	ja = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ja {
		goto be
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jb
	if jb != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	jc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jc {
		goto bf
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jd
	if jd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	cu = n
	cv = i4
	goto a6
bg:
	aY = c
	aZ = e
	a0 = 0
	a1 = h
	a2 = c
	a3 = k
	a4 = g
	a5 = n
	a6 = i7
	a7 = i
	a8 = i8
	a9 = i9
	ba = d
	goto e
bh:
	iW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iW {
		goto bi
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iX
	if iX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	iY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nT = m.G26
	nU = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[20])))
	if iY != nT {
		goto dO
	}
	eh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eh&1 == 0 {
		goto dP
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iZ {
		Z = aB
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iZ + 1
	Z = aB
bj:
	i4 = Fn379(m, d, Z, 1)
	a = m.M
	if i4 != 0 {
		goto dN
	}
	i5 = 250
	i6 = Z
dQ:
	i7 = i5
	i8 = i6
	i9 = 0
	goto bg
aa:
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = it
	bH = i
	bI = aA
	bJ = 0
	bK = n
	bL = d
	goto f
bk:
	nO = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nO
	nP = m.G1
	nQ = m.G15
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+65850, b+32)
	a = m.M
	goto aa
dR:
	iJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iJ {
		goto bl
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iK
	if iK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bl:
	iL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iL {
		goto bm
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iM
	if iM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	nF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	if iN == 0 {
		goto dS
	}
	ef = 0
	nG = m.G1
	nH = m.Env.Py_EnterRecursiveCall(m, nG+12782)
	a = m.M
	if nH != 0 {
		ej = ef
		goto S
	}
	iO = m.T0[iN].(func(*base.Module, int32, int32, int32) int32)(m, r, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iO != 0 {
		R = iO
		goto bn
	}
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		ej = ef
		goto S
	}
	nJ = m.G1
	nK = m.G20
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+51519)
	a = m.M
	aG = 0
	aH = ee
	aI = ef
	aJ = W
	goto b
bo:
	aG = q
	aH = iH
	aI = iI
	aJ = 0
	goto b
g:
	if ax != 0 {
		Q = ax
		goto bc
	}
	iH = 249
	iI = 0
	goto bo
dT:
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ii != 0 {
		goto dU
	}
	il = ik
dV:
	nn = m.Env.PyLong_FromLong(m, il+1)
	a = m.M
	ax = nn
	goto g
dI:
	nk = m.G10
	if ig != nk {
		goto dW
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nl = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(1)))
	a = m.M
	ax = nl
	goto g
dJ:
	ii = ea & 2
	ij = int32(uint32(ea) >> 3)
	if ij == 1 {
		goto dT
	}
	if ij != 2 {
		goto dX
	}
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eL = kH<<30 | kI
	if ii != 0 {
		goto dY
	}
	eM = eL
dZ:
	nf = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ax = nf
	goto g
dX:
	ng = m.G26
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	ax = nj
	goto g
dY:
	eM = 0 - eL
	goto dZ
dW:
	nm = m.Env.PyNumber_Add(m, d, aw)
	a = m.M
	ax = nm
	goto g
dU:
	il = 0 - ik
	goto dV
h:
	if az != 0 {
		Y = az
		goto bd
	}
	is = 0
	ac = Q
	bz = e
	bA = q
	bB = r
	bC = h
	bD = c
	bE = k
	bF = g
	bG = 249
	bH = i
	bI = is
	bJ = is
	bK = n
	bL = d
	goto f
d0:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if io != 0 {
		goto d1
	}
	ir = iq
d2:
	ny = m.Env.PyLong_FromLong(m, ir+1)
	a = m.M
	az = ny
	goto h
dK:
	nv = m.G10
	if im != nv {
		goto d3
	}
	oa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	nw = m.Env.PyFloat_FromDouble(m, base.F64_add(oa, float64(1)))
	a = m.M
	az = nw
	goto h
dL:
	io = eb & 2
	ip = int32(uint32(eb) >> 3)
	if ip == 1 {
		goto d0
	}
	if ip != 2 {
		goto d4
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eN = kJ<<30 | kK
	if io != 0 {
		goto d5
	}
	eO = eN
d6:
	nq = m.Env.PyLong_FromLongLong(m, eO+1)
	a = m.M
	az = nq
	goto h
d4:
	nr = m.G26
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+48))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	az = nu
	goto h
d5:
	eO = 0 - eN
	goto d6
d3:
	nx = m.Env.PyNumber_Add(m, d, ay)
	a = m.M
	az = nx
	goto h
d1:
	ir = 0 - iq
	goto d2
dM:
	iu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iu {
		goto bp
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv
	if iv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	iw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iw)+56))
	if ec == 0 {
		goto bk
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if nz == 0 {
		goto bk
	}
	nA = m.G5
	by = m.Env.PySlice_New(m, Q, aA, nA)
	a = m.M
	if by == 0 {
		goto aa
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	u = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, k, by)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ix {
		goto bq
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iy
	if iy != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bq:
	if u == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iz {
		goto br
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iA
	if iA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	iB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iB {
		goto bs
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iC
	if iC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	nC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nD = m.G13
	if nC != nD {
		goto d7
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if iD <= 1073741823 {
		goto d8
	}
	V = u
ab:
	ee = 245
	W = m.Env.PyNumber_Add(m, q, V)
	a = m.M
	if W != 0 {
		goto dR
	}
	iH = ee
	iI = V
	goto bo
bt:
	if 1073741823 < ed {
		V = cs
		goto ab
	}
	iG = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		V = cs
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	V = cs
	goto ab
d7:
	iF = m.Env.PySequence_Tuple(m, u)
	a = m.M
	if iF != 0 {
		goto d9
	}
	aG = q
	aH = 245
	aI = 0
	aJ = u
	goto b
d8:
	iE = iD + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	ed = iE
	cs = u
	goto bt
d9:
	nE = *(*int32)(unsafe.Add(a, uint32(u)))
	ed = nE
	cs = iF
	goto bt
bn:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto bu
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bu:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto bv
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bv:
	iU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iU <= ct {
		goto bw
	}
	if ct <= iU>>1 {
		goto bw
	}
	iV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iV {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iV + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ct + 1
	nM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(nM+ct<<2))) = R
	goto bh
dS:
	eg = 0
	iP = m.Env.PyObject_Call(m, r, W, eg)
	a = m.M
	if iP == eg {
		ej = eg
		goto S
	}
	R = iP
	goto bn
bw:
	nN = m.Env.PyList_Append(m, h, R)
	a = m.M
	if nN != -1 {
		goto bh
	}
	i7 = 245
	i8 = R
	i9 = 0
	goto bg
i:
	if aC != 0 {
		Z = aC
		goto bj
	}
	i5 = 250
	i6 = 0
	goto dQ
eb:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if i0 != 0 {
		goto ec
	}
	i3 = i2
ed:
	n3 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aC = n3
	goto i
dO:
	n0 = m.G10
	if iY != n0 {
		goto ee
	}
	ob = *(*float64)(unsafe.Add(a, uint32(n)+8))
	n1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(1)))
	a = m.M
	aC = n1
	goto i
dP:
	i0 = eh & 2
	i1 = int32(uint32(eh) >> 3)
	if i1 == 1 {
		goto eb
	}
	if i1 != 2 {
		goto ef
	}
	kL = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	eP = kL<<30 | kM
	if i0 != 0 {
		goto eg
	}
	eQ = eP
eh:
	nV = m.Env.PyLong_FromLongLong(m, eQ+1)
	a = m.M
	aC = nV
	goto i
ef:
	nW = m.G26
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+48))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, aB, n)
	a = m.M
	aC = nZ
	goto i
eg:
	eQ = 0 - eP
	goto eh
ee:
	n2 = m.Env.PyNumber_Add(m, aB, n)
	a = m.M
	aC = n2
	goto i
ec:
	i3 = 0 - i2
	goto ed
cy:
	jq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jq {
		goto bx
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jr
	if jr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bx:
	js = m.Env.PyNumber_Remainder(m, i, cz)
	a = m.M
	if js != 0 {
		b1 = js
		b2 = aD
		S = b
		b3 = aa
		b4 = c
		dj = cz
		b5 = g
		b6 = aE
		b7 = i
		b8 = aF
		goto bP
	}
	y = aD
	z = b
	A = aa
	B = c
	C = cz
	D = g
	E = aE
	F = 253
	G = i
	H = aF
	goto a
}
func Fn1597(m *base.Module) int32 {
	a := m.M
	var K, b, i, L, j, e, N, O, k, l, P, n, f, Q, R, o int32
	var g, S, T, p, c, U, V, W, q, d, X, Y, Z, r, h, aa int32
	var ab, s, t, ac, u, ad, ae, v, w, x, y, af, z, A, B, C int32
	var ag, D, E, F, ah, G, H, I, J int32
	var ai int64
	K = m.G0
	b = K - 16
	m.G0 = b
	i = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = p
	if p == 0 {
		goto a
	}
	c = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37]))) = u
	if u == 0 {
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = m.G1
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44]))) = C
	if C == 0 {
		goto a
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45]))) = F
	if F == 0 {
		goto a
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46]))) = I
	if I != 0 {
		J = 0
		goto b
	}
a:
	J = -1
b:
	m.G0 = b + 16
	return J
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var df, iL, b, dg, bn, dh, cd, di, ce, dj, cf, dk, iM, iN, cg, dl int32
	var ch, dm, ci, dn, bo, iO, iP, iQ, iR, iS, do, dp, cj, ck, iT, cl int32
	var cm, aJ, aK, iU, iV, iW, iX, dq, g, c, d, bp, dr, ds, iY, dt int32
	var iZ, du, i0, i1, ag, bq, i2, i3, dv, dw, dx, dy, dz, cn, dA, i4 int32
	var dB, i5, dC, i6, i7, u, i8, i9, ja, jb, dD, dE, aX, dF, dG, dH int32
	var dI, dJ, jc, co, jd, aY, dK, dL, je, jf, jg, dM, E, jh, dN, ji int32
	var dO, jj, jk, e, dP, dQ, dR, jl, cp, jm, aZ, dS, dT, jn, jo, jp int32
	var cq, cr, ah, jq, dU, jr, dV, js, jt, f, dW, dX, dY, R, dZ, d0 int32
	var d1, d2, d3, d4, z, d5, d6, d7, d8, d9, ea, ju, jv, jw, jx, h int32
	var eb, ec, ed, jy, jz, ee, ef, cs, eg, jA, eh, br, ei, ej, a0, jB int32
	var jC, jD, jE, ct, ek, el, em, jF, jG, jH, bs, en, a1, eo, a2, a3 int32
	var ep, q, eq, er, cu, jI, cv, ai, a4, es, et, eu, cw, jJ, ev, jK int32
	var jL, ew, ex, ey, ez, eA, jM, jN, jO, eB, eC, eD, eE, eF, eG, aj int32
	var ak, a5, eH, eI, eJ, eK, cx, eL, eM, eN, eO, eP, jP, jQ, jR, jS int32
	var a6, eQ, eR, al, am, an, ao, eS, cy, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, jT, i, j, k, r, s, e1, bt, jU, cz, ap, jV, e2, cA, e3 int32
	var cB, e4, jW, aL, F, G, e5, e6, jX, cC, jY, a7, e7, e8, jZ, j0 int32
	var j1, e9, H, fa, j2, j3, j4, cD, j5, j6, fb, j7, fc, j8, j9, ka int32
	var kb, aq, S, fd, fe, ff, fg, kc, kd, aM, bu, fh, fi, ke, kf, a8 int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bv, kg int32
	var cE, ar, kh, fx, cF, fy, fz, fA, fB, fC, bw, fD, fE, fF, bx, fG int32
	var fH, a9, by, fI, fJ, fK, fL, ki, as, T, kj, fM, kk, kl, km, kn int32
	var ko, cG, fN, cH, fO, kp, fP, cI, fQ, kq, kr, cJ, bz, ks, cK, kt int32
	var ba, fR, fS, ku, kv, kw, fT, l, kx, cL, bA, ky, kz, kA, fU, A int32
	var kB, fV, kC, fW, kD, kE, n, cM, kF, fX, fY, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, bB, kR, bC, cN, fZ, B, f0, kS, kT, f1 int32
	var kU, kV, f2, f3, f4, f5, f6, bb, f7, f8, f9, ga, kW, kX, cO, cP int32
	var gb, gc, gd, ge, aN, gf, bc, gg, kY, gh, gi, gj, gk, gl, gm, gn int32
	var bd, cQ, gp, gq, cR, gr, cS, gs, kZ, aO, I, J, gt, gu, k0, k1 int32
	var k2, cT, k3, k4, gv, k5, gw, k6, k7, k8, k9, K, la, lb, be, gx int32
	var gy, gz, lc, ld, bD, gA, gB, gC, gD, cU, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, aP, gV, le, bE, at int32
	var U, lf, gW, lg, lh, li, lj, lk, cV, gX, cW, gY, ll, gZ, cX, g0 int32
	var lm, ln, cY, bF, lo, cZ, lp, bf, g1, g2, lq, lr, ls, g3, p, lt int32
	var g4, bG, lu, lv, lw, g5, C, lx, g6, ly, g7, lz, lA, o, c0, lB int32
	var g8, g9, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, bH, lN, bI int32
	var c1, ha, D, hb, lO, lP, hc, lQ, lR, hd, he, hf, hg, hh, bg, hi int32
	var hj, hk, hl, lS, lT, c2, c3, hm, hn, ho, hp, aQ, hq, bh, hr, lU int32
	var hs, ht, hu, hv, hw, hx, hy, bi, c4, hz, hA, hB, bj, hC, c5, c6 int32
	var c7, c8, au, av, aw, ax, ay, hD, bJ, hE, hF, hG, hH, hI, hJ, bK int32
	var bL, hK, V, W, X, Y, Z, hL, bM, hM, hN, hO, hP, hQ, hR, c9 int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, hS, hT, hU, da, bN, bO int32
	var bP, bQ, bR, db, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, hV, hW int32
	var dc, dd, L, N, O, P, de, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var t, v, aa, ab, ac, ad, w, ae, af, x, y, b2, h6, h7, b3, h8 int32
	var h9, b4, ia, ib, b5, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var aR, Q, aS, aT, aU, aV, aW, io, ip, iq, ir, is, it, iu, iv, iw int32
	var ix, b6, iy, iz, b7, iA, iB, b8, iC, iD, bk, b9, lV, lW, lX, ca int32
	var iE, iF, cb, iG, iH, cc, iI, iJ, iK, bl, bm int32
	var lY, lZ int64
	_, _, _, _, _ = iQ, jE, jH, jO, lX
	df = 0
	iL = m.G0
	b = iL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dg = m.G1
	lY = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lZ
	if l3 == df {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto i
	}
	if bn == 0 {
		goto ah
	}
	dh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo + 63926
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo + 27635
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, bo+124861, b+48)
	a = m.M
j:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb == 0 {
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iG {
		goto s
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iH
	if iH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc == 0 {
		goto t
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iI {
		goto t
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iJ
	if iJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
t:
	iK = m.G1
	Fn4121(m, iK+63910, 1229, iK+3506)
	a = m.M
	bl = 0
	bm = b
k:
	m.G0 = bm + 160
	return bl
i:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto j
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iE {
		goto j
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iF
	if iF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 63926
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 27635
	lV = m.G15
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, b9+124861, b+80)
	a = m.M
	goto i
br:
	bk = aK + 2
	goto d
bs:
	bk = aK + 3
	goto d
bt:
	bk = l2 + ck
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dr + 1
bu:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ds + 1
bv:
	iY = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[49])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if du == 0 {
		goto bw
	}
	i0 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	ag = i0
bx:
	if ag != 0 {
		goto by
	}
	dc = 1230
ak:
	dd = 0
	L = dd
	N = dc
	O = dd
	P = dd
a:
	de = 0
	hX = de
	hY = d
	hZ = g
	h0 = L
	h1 = N
	h2 = O
	h3 = P
	h4 = de
	h5 = de
bz:
	t = b
	v = hX
	aa = hY
	ab = hZ
	ac = h0
	ad = h1
	w = 0
	ae = h2
	af = h3
	x = h4
	y = h5
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if b2 == 0 {
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h6 {
		goto u
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h7
	if h7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if b3 == 0 {
		goto v
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < h8 {
		goto v
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h9
	if h9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+148))
	if b4 == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ia {
		goto w
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ib
	if ib != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+144))
	if b5 == 0 {
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ic {
		goto x
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = id
	if id != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		goto y
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if v == 0 {
		goto z
	}
	ih = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ih {
		goto z
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ii
	if ii != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	ij = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ij {
		goto A
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ik
	if ik != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if y == 0 {
		goto B
	}
	il = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < il {
		goto B
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = im
	if im != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	in = m.G1
	Fn4121(m, in+63910, ad, in+3506)
	a = m.M
	aR = 0
	Q = t
	aS = aa
	aT = ab
	aU = ac
	aV = ae
	aW = af
al:
	if aU == 0 {
		goto C
	}
	io = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < io {
		goto C
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ip
	if ip != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iq {
		goto D
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ir
	if ir != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	is = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < is {
		goto E
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = it
	if it != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aS == 0 {
		goto F
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iu {
		goto F
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iv
	if iv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if aT == 0 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	if b6 == 0 {
		goto H
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iy {
		goto H
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iz
	if iz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if b7 == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	if b8 == 0 {
		bl = aR
		bm = Q
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iC {
		bl = aR
		bm = Q
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iD
	if iD != 0 {
		bl = aR
		bm = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bl = aR
	bm = Q
	goto k
am:
	do = 3
	dp = l2 & do
	if dp == do {
		cm = l2
		goto bA
	}
	cj = b + 104 + l2<<2
	ck = 0
bB:
	iT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if iT == 0 {
		goto bt
	}
	cl = ck + 1
	if dp^cl != 3 {
		cj = cj + 4
		ck = cl
		goto bB
	}
	cm = l2 + cl
bA:
	if uint32(l2) < 3 {
		goto l
	}
	aJ = b + 104 + cm<<2
	aK = cm
bC:
	iU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if iU == 0 {
		bk = aK
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if iV != 0 {
		goto bD
	}
	bk = aK + 1
	goto d
bo:
	iR = m.G1
	iS = Fn4214(m, l3, dh, b+128, b+104, l2, bn, iR+63926)
	a = m.M
	if iS < 0 {
		goto i
	}
	goto am
ah:
	if l2 != 3 {
		goto bq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dm + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dn + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	goto l
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dk {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dk + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	iM = m.G1
	iN = Fn4214(m, l3, dh, b+128, b+104, l2, bn, iM+63926)
	a = m.M
	if iN < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto am
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dj + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	goto ai
bp:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = di + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	goto aj
bD:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if iW == 0 {
		goto br
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if iX == 0 {
		goto bs
	}
	dq = aK + 4
	if dq != 3 {
		aJ = aJ + 16
		aK = dq
		goto bC
	}
	goto l
bw:
	i1 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	ag = i1
	goto bx
by:
	bq = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[50])))
	dv = Fn4293(m, ag, i3)
	a = m.M
	if bq <= dv {
		goto bK
	}
	hT = ag
	hU = 1230
bL:
	da = 0
	bN = hT
	bO = da
	bP = hU
	bQ = da
	bR = da
J:
	db = 0
	bS = bN
	bT = db
	bU = d
	bV = g
	bW = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = db
	b1 = db
bM:
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		t = b
		v = bT
		aa = bU
		ab = bV
		ac = bW
		ad = bX
		w = bq
		ae = bY
		af = bZ
		x = b0
		y = b1
		goto c
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		t = b
		v = bT
		aa = bU
		ab = bV
		ac = bW
		ad = bX
		w = bq
		ae = bY
		af = bZ
		x = b0
		y = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	t = b
	v = bT
	aa = bU
	ab = bV
	ac = bW
	ad = bX
	w = bq
	ae = bY
	af = bZ
	x = b0
	y = b1
	goto c
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dw {
		goto an
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dx
	if dx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if dv == 0 {
		goto bN
	}
	dy = 0
	dz = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[51])))
	dA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dA < 1073741824 {
		goto bO
	}
	i = d
	j = g
	k = cn
	r = dy
	s = 0
ao:
	e1 = b + 124
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cz = jU
bP:
	ap = *(*int32)(unsafe.Add(a, uint32(cz)))
	if ap == 0 {
		goto bQ
	}
	jV = m.G5
	if ap != jV {
		goto bR
	}
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e2 != 0 {
		cz = e2
		goto bP
	}
	cA = 0
	aL = cA
	F = cA
	G = cA
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e5 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e5 + 1
bT:
	e6 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[52])))
	cC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[53])))
	jY = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cC, jY)
	a = m.M
	if a7 == 0 {
		goto bU
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		H = a7
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7 + 1
	H = a7
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fa = b + 132
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[54])))
	j4 = m.G31
	cD = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if j3 != cD {
		goto bV
	}
	fb = 24
bW:
	j7 = m.G31
	fc = *(*int32)(unsafe.Add(a, uint32(j7+fb)))
	if fc == 0 {
		goto aq
	}
	j8 = m.G31
	j9 = m.T0[fc].(func(*base.Module, int32, int32, int32, int32) int32)(m, j8, fa, -2147483646, 0)
	a = m.M
	aq = j9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	if aq == 0 {
		goto ar
	}
	S = m.Env.PyNumber_Add(m, H, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		goto ar
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto as
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ff {
		goto at
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fg
	if fg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[55])))
	aM = m.Env.PyNumber_Add(m, S, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if aM == 0 {
		goto bY
	}
	if 1073741823 < bu {
		goto au
	}
	fh = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	a8 = m.Env.PyObject_VectorcallMethod(m, kf, b+128, int32(-2147483646), fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto av
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	if fk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aw:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fn
	if a8 == fn {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fo {
		goto ax
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fp
	if fp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fq
	if F == fq {
		goto K
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if aL == 0 {
		goto L
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto L
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if G == 0 {
		goto M
	}
	fv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fv {
		goto M
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fw
	if fw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cE = kg
bZ:
	ar = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ar == 0 {
		goto b0
	}
	kh = m.G5
	if ar != kh {
		goto b1
	}
b0:
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if fx != 0 {
		cE = fx
		goto bZ
	}
	cF = 0
	aO = cF
	I = cF
	J = cF
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gu = b + 132
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[54])))
	k2 = m.G31
	cT = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	if k1 != cT {
		goto b4
	}
	gv = 24
b5:
	k5 = m.G31
	gw = *(*int32)(unsafe.Add(a, uint32(k5+gv)))
	if gw == 0 {
		goto ay
	}
	k6 = m.G31
	k7 = m.T0[gw].(func(*base.Module, int32, int32, int32, int32) int32)(m, k6, gu, -2147483646, 0)
	a = m.M
	K = k7
b6:
	if K == 0 {
		goto b7
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[55])))
	be = m.Env.PyNumber_Add(m, K, lb)
	a = m.M
	if be == 0 {
		goto b8
	}
	gx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gx {
		goto az
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gy
	if gy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bD = m.Env.PyObject_VectorcallMethod(m, ld, b+128, int32(-2147483646), gz)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		goto aA
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if bD != 0 {
		goto b9
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
N:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	le = m.G59
	bE = 1249
	if gV == aP {
		bj = bE
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	U = *(*int32)(unsafe.Add(a, uint32(le)))
	if at == U {
		goto O
	}
	lf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if gW&67108864 == 0 {
		goto ca
	}
	lg = Fn4135(m, at, U)
	a = m.M
	cY = lg
aC:
	if cY == 0 {
		bj = bE
		goto e
	}
O:
	bF = m.G1
	Fn4121(m, bF+63910, 1249, bF+3506)
	a = m.M
	Fn4122(m, bv, b+152, b+144, b+148)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[52])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[57])))
	lp = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cZ, lp)
	a = m.M
	if bf == 0 {
		goto cb
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g1 {
		p = bf
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = g1 + 1
	p = bf
aD:
	lt = m.G1
	g4 = 1252
	bG = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bG == 0 {
		goto aE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[58])))
	lv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lw = m.G27
	if lv == lw {
		C = bG
		goto cc
	}
	g5 = Fn4257(m, bG, lu)
	a = m.M
	if g5 == 0 {
		goto aE
	}
	C = g5
cc:
	lx = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[49])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if g7 == 0 {
		goto cd
	}
	lz = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, c, g6)
	a = m.M
	o = lz
ce:
	if o != 0 {
		goto cf
	}
	au = C
	av = 0
	aw = 1253
	ax = p
	ay = aP
P:
	hD = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = aO
	if bJ == 0 {
		goto Q
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hE {
		goto Q
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hF
	if hF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto R
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hH
	if hH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if J == 0 {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hI {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hJ
	if hJ != 0 {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	az = au
	aA = av
	aB = i
	aC = j
	aD = k
	aE = aw
	aF = r
	aG = s
	aH = ax
	aI = ay
f:
	if az != 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		bW = aD
		bX = aE
		bY = aF
		bZ = aG
		b0 = aH
		b1 = aI
		goto bM
	}
	hX = aA
	hY = aB
	hZ = aC
	h0 = aD
	h1 = aE
	h2 = aF
	h3 = aG
	h4 = aH
	h5 = aI
	goto bz
aF:
	dc = 1235
	goto ak
aG:
	hS = 0
	L = hS
	N = 1236
	O = hS
	P = e
	goto a
S:
	L = 0
	N = 1238
	O = f
	P = e
	goto a
aH:
	c9 = 0
	az = ai
	aA = cw
	aB = d
	aC = g
	aD = c9
	aE = 1238
	aF = f
	aG = e
	aH = c9
	aI = c9
	goto f
aI:
	*(*int32)(unsafe.Add(a, uint32(eY))) = eU + 1
	jT = *(*int32)(unsafe.Add(a, uint32(eV)))
	i = eW
	j = eX
	k = jT
	r = eZ
	s = e0
	goto ao
bN:
	i4 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[59])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if dC == 0 {
		goto cg
	}
	i6 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	u = i6
ch:
	if u != 0 {
		goto ci
	}
	dc = 1234
	goto ak
bO:
	eU = dA
	eV = dz + 984932
	eW = d
	eX = g
	eY = cn
	eZ = dy
	e0 = 0
	goto aI
cg:
	i7 = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	u = i7
	goto ch
ci:
	i8 = m.G18
	if u == i8 {
		goto aJ
	}
	i9 = m.G17
	if u == i9 {
		goto aJ
	}
	ja = m.G5
	if u != ja {
		goto cj
	}
aJ:
	jb = m.G18
	dF = base.B2i32(u == jb)
ck:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto aK
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aK:
	if dF != 0 {
		goto cl
	}
	dI = 0
	al = d
	am = g
	an = dI
	ao = dI
g:
	eS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[60])))
	eT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if eT <= 1073741823 {
		goto cm
	}
	i = al
	j = am
	k = cy
	r = an
	s = ao
	goto ao
cj:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if dD <= dE {
		dF = dE
		goto ck
	}
	aX = 0
	az = u
	aA = dD
	aB = d
	aC = g
	aD = aX
	aE = 1234
	aF = aX
	aG = aX
	aH = aX
	aI = aX
	goto f
cl:
	dJ = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[61])))
	jd = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jc, co, jd)
	a = m.M
	if aY == 0 {
		goto cn
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		E = aY
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dK + 1
	E = aY
aL:
	jh = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[62])))
	ji = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if dO == 0 {
		goto co
	}
	jj = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, E, dN)
	a = m.M
	e = jj
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto cq
	}
	hT = E
	hU = 1235
	goto bL
cn:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cr
	}
	je = m.G22
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dL, jf)
	a = m.M
	if jg == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	dM = Fn4134(m, co)
	a = m.M
	if dM == 0 {
		goto aF
	}
	E = dM
	goto aL
co:
	jk = m.Env.PyObject_GetAttr(m, E, dN)
	a = m.M
	e = jk
	goto cp
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto aM
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	dR = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[52])))
	cp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[61])))
	jm = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cp, jm)
	a = m.M
	if aZ == 0 {
		goto cs
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dS {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dS + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	ah = aZ
cu:
	jq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[63])))
	jr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if dV == 0 {
		goto cv
	}
	js = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ah, dU)
	a = m.M
	f = js
cw:
	if f == 0 {
		goto aG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto aN
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto cx
	}
	L = dY
	N = 1237
	O = f
	P = e
	goto a
cs:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aO
	}
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dT, jo)
	a = m.M
	if jp != 0 {
		goto cy
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	L = cq
	N = 1236
	O = cq
	P = e
	goto a
aO:
	cr = Fn4134(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cr
	if cr == 0 {
		goto aG
	}
	ah = cr
	goto cu
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cv:
	jt = m.Env.PyObject_GetAttr(m, ah, dU)
	a = m.M
	f = jt
	goto cw
cx:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d0 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = g
	d1 = 0
	d2 = m.Env.PySequence_Contains(m, e, R)
	a = m.M
	if !(d1 <= d2) {
		bN = R
		bO = d1
		bP = 1237
		bQ = f
		bR = e
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d3 {
		goto aP
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	if d4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	if d2 != 1 {
		goto cB
	}
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		goto S
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d5 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = g
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+56))
	if d9 == 0 {
		goto aQ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea == 0 {
		goto aQ
	}
	ju = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	h = ju
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	if h != 0 {
		goto cE
	}
	bN = z
	bO = 0
	bP = 1238
	bQ = f
	bR = e
	goto J
cB:
	cx = 0
	eL = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if cx <= eL {
		goto cF
	}
	L = cx
	N = 1239
	O = f
	P = e
	goto a
aQ:
	if d8 == 0 {
		goto cG
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if jv != 0 {
		jw = Fn4259(m, e, z)
		a = m.M
		h = jw
		goto aR
	}
cG:
	jx = Fn4260(m, e, z)
	a = m.M
	h = jx
	goto aR
cE:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto aS
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aS:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = m.G13
	if ed == jy {
		goto cH
	}
	jz = m.G14
	if ed != jz {
		goto cI
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ee != 2 {
		a0 = ee
		goto aT
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eg {
		eh = ef
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eg + 1
	jA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eh = jA
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ei {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ei + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	a2 = cs
	a3 = br
aU:
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if ep <= 1073741823 {
		goto cL
	}
	aj = a2
	ak = a3
	a5 = b + 156
m:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aV
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eJ <= 1073741823 {
		goto cM
	}
	al = aj
	am = ak
	an = f
	ao = e
	goto g
aW:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	aj = eD
	ak = eF
	a5 = eG
	goto m
cL:
	eB = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eB
	eC = b + 156
	if eB != 0 {
		aj = a2
		ak = a3
		a5 = eC
		goto m
	}
	eD = a2
	eE = h
	eF = a3
	eG = eC
	goto aW
cI:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	if q == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		goto aX
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	jI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(jI)+112))
	ai = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ai == cu {
		es = cu
		goto cN
	}
	a4 = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	if a4 != 0 {
		goto cO
	}
	es = 1
cN:
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < et {
		goto aY
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if eu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	jJ = Fn4263(m)
	a = m.M
	if jJ == cw {
		goto cP
	}
	goto aH
cQ:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < en {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = en + 1
cR:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	eo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eo {
		a2 = bs
		a3 = a1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eo + 1
	a2 = bs
	a3 = a1
	goto aU
aT:
	if a0 < 3 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jB = m.G1
	jC = m.G9
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, jB+124945, b)
	a = m.M
	goto S
cH:
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ej == 2 {
		goto cQ
	}
	a0 = ej
	goto aT
cS:
	ct = 0
	ek = 1238
	if a0 < ct {
		L = ct
		N = ek
		O = f
		P = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	el = m.G1
	if a0 == 1 {
		goto cT
	}
	em = 27635
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = el + em
	jF = m.G9
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, el+53039, b+16)
	a = m.M
	L = ct
	N = ek
	O = f
	P = e
	goto a
cT:
	em = 125320
	goto cU
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	ez = m.G1
	if ai != 0 {
		goto cV
	}
	eA = 27635
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	jM = m.G9
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, ez+53039, b+32)
	a = m.M
	goto aH
cO:
	ev = 0
	jK = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jL = Fn4268(m, jK, 2)
	a = m.M
	if !(ev <= jL) {
		bN = ai
		bO = ev
		bP = 1238
		bQ = f
		bR = e
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ew <= 1073741823) {
		aj = ai
		ak = a4
		a5 = b + 148
		goto m
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ex
	ey = b + 148
	if ex == 0 {
		eD = ai
		eE = q
		eF = a4
		eG = ey
		goto aW
	}
	aj = ai
	ak = a4
	a5 = ey
	goto m
cV:
	eA = 125320
	goto cW
cM:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		al = aj
		am = ak
		an = f
		ao = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = aj
	am = ak
	an = f
	ao = e
	goto g
cF:
	if eL != 1 {
		al = d
		am = g
		an = f
		ao = e
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+52))
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+56))
	if eO == 0 {
		goto aZ
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 0 {
		goto aZ
	}
	jP = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	a6 = jP
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	if a6 != 0 {
		goto cX
	}
	L = cx
	N = 1240
	O = f
	P = e
	goto a
aZ:
	if eN == 0 {
		goto cY
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if jQ != 0 {
		jR = Fn4259(m, f, d)
		a = m.M
		a6 = jR
		goto a0
	}
cY:
	jS = Fn4260(m, f, d)
	a = m.M
	a6 = jS
	goto a0
cX:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto a1
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	al = a6
	am = g
	an = f
	ao = e
	goto g
cm:
	eU = eT
	eV = eS + 986072
	eW = al
	eX = am
	eY = cy
	eZ = an
	e0 = ao
	goto aI
bR:
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3 + 1
cZ:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e4 + 1
c0:
	jW = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aL = ap
	F = cB
	G = jW
	goto bS
h:
	hL = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = aL
	if bM == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
T:
	if F == 0 {
		goto U
	}
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hO {
		goto U
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hP
	if hP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if G == 0 {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hQ {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hR
	if hR != 0 {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = b
	v = V
	aa = i
	ab = j
	ac = k
	ad = W
	w = X
	ae = r
	af = s
	x = Y
	y = Z
	goto c
n:
	hK = 0
	V = hK
	W = bK
	X = bL
	Y = hK
	Z = a9
	goto h
o:
	bK = 1243
	bL = 0
	goto n
a2:
	bK = 1245
	bL = 0
	goto n
b1:
	gr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gr {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr + 1
c1:
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gs {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gs + 1
c2:
	kZ = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	aO = ar
	I = cS
	J = kZ
	goto b2
b:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fC
	bw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bw == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fF
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
W:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	by = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if by == a9 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
X:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	ki = m.G59
	if fL == fK {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ki)))
	if as == T {
		goto Y
	}
	kj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kj)+84))
	if fM&67108864 == 0 {
		goto c3
	}
	kk = Fn4135(m, as, T)
	a = m.M
	cJ = kk
a3:
	if cJ == 0 {
		goto o
	}
Y:
	bz = m.G1
	Fn4121(m, bz+63910, 1243, bz+3506)
	a = m.M
	Fn4122(m, bt, b+156, b+148, b+152)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
	cK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[57])))
	kt = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ks, cK, kt)
	a = m.M
	if ba == 0 {
		goto c4
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fR {
		l = ba
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fR + 1
	l = ba
a4:
	kx = m.G1
	cL = 1246
	bA = m.Env.PyObject_Repr(m, i)
	a = m.M
	if bA == 0 {
		bK = cL
		bL = l
		goto n
	}
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[58])))
	kz = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kA = m.G27
	if kz == kA {
		A = bA
		goto c5
	}
	fU = Fn4257(m, bA, ky)
	a = m.M
	if fU == 0 {
		bK = cL
		bL = l
		goto n
	}
	A = fU
c5:
	kB = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[49])))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fW == 0 {
		goto c6
	}
	kD = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	n = kD
c7:
	if n != 0 {
		goto c8
	}
	V = A
	W = 1247
	X = l
	Y = 0
	Z = a9
	goto h
bU:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto c9
	}
	jZ = m.G22
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, e8, j0)
	a = m.M
	if j1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	e9 = Fn4134(m, cC)
	a = m.M
	if e9 == 0 {
		goto b
	}
	H = e9
	goto ap
aq:
	ka = m.G31
	kb = m.Env.PyObject_VectorcallDict(m, ka, fa, int32(-2147483646), int32(0))
	a = m.M
	aq = kb
	goto bX
bV:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+85)))
	if j5&8 == 0 {
		goto aq
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	fb = j6
	goto bW
a5:
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	goto b
bY:
	if 1073741823 < bu {
		goto b
	}
	fA = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fA
	if fA != 0 {
		goto b
	}
	fB = S
	goto a5
ar:
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto b
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fz
	if fz == 0 {
		fB = H
		goto a5
	}
	goto b
c3:
	kl = *(*int32)(unsafe.Add(a, uint32(as)+4))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+84))
	if -1 < km {
		goto p
	}
	if -1 < fM {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if kn&1073741824 == 0 {
		goto p
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if ko&64 == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if cG == 0 {
		goto da
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if fN < 1 {
		goto o
	}
	cH = cG + 16
	fO = fN
db:
	kp = *(*int32)(unsafe.Add(a, uint32(cH)))
	if kp == T {
		goto Y
	}
	fP = fO + -1
	if fP == 0 {
		goto o
	}
	cH = cH + 4
	fO = fP
	goto db
p:
	kr = m.Env.PyErr_GivenExceptionMatches(m, as, T)
	a = m.M
	cJ = kr
	goto a3
da:
	cI = as
dc:
	if cI == 0 {
		goto dd
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if fQ != T {
		cI = fQ
		goto dc
	}
	goto Y
dd:
	kq = m.G24
	cJ = base.B2i32(T == kq)
	goto a3
c4:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto de
	}
	ku = m.G22
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, fS, kv)
	a = m.M
	if kw == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fT = Fn4134(m, cK)
	a = m.M
	if fT == 0 {
		goto a2
	}
	l = fT
	goto a4
c6:
	kE = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	n = kE
	goto c7
c8:
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kF = m.G27
	if cM != kF {
		goto df
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if fX <= 1073741823 {
		goto dg
	}
	B = n
Z:
	f0 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	kU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f3 = 25
	f4 = 31
	f5 = 2
	f6 = 7
	bb = Fn4261(m, b+128, 4, kU+kV+54, f2<<(uint(f3)%32)>>(uint(f4)%32)+int32(uint32(f2)>>(uint(f5)%32))&f6|(f1<<(uint(f3)%32)>>(uint(f4)%32)+int32(uint32(f1)>>(uint(f5)%32))&f6))
	a = m.M
	if bb != 0 {
		goto dh
	}
	V = A
	W = cL
	X = l
	Y = 0
	Z = B
	goto h
a6:
	if 1073741823 < cN {
		B = bC
		goto Z
	}
	fZ = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fZ
	if fZ != 0 {
		B = bC
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	B = bC
	goto Z
df:
	kG = m.G26
	if cM != kG {
		goto di
	}
	kH = m.G26
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+44))
	kJ = m.T0[kI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bB = kJ
a7:
	if bB != 0 {
		goto dj
	}
	V = A
	W = 1247
	X = l
	Y = n
	Z = a9
	goto h
dg:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	bC = n
	cN = fY
	goto a6
di:
	kK = m.G10
	if cM == kK {
		kL = m.G10
		kM = *(*int32)(unsafe.Add(a, uint32(kL)+44))
		kN = m.T0[kM].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bB = kN
		goto a7
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[58])))
	kQ = m.Env.PyObject_Format(m, n, kP)
	a = m.M
	bB = kQ
	goto a7
dj:
	kR = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = bB
	cN = kR
	goto a6
dh:
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto a8
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	if f8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	f9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f9 {
		goto a9
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ga
	if ga != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a9:
	kW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kX = m.G12
	if kW == kX {
		goto dk
	}
	aN = 0
	gf = -2147483647
	bc = l
	gg = e1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	kY = Fn4130(m, bc, gg, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kY
	if aN == 0 {
		goto aa
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gh {
		goto aa
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gi
	if gi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gj {
		goto ba
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gk
	if gk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto bb
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gm
	if gm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	gn = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bd == gn {
		goto dm
	}
	cQ = 0
	Fn4169(m, bd, cQ, cQ, cQ)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gp {
		goto bc
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gq
	if gq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
dm:
	cR = 0
	V = cR
	W = 1245
	X = gn
	Y = cR
	Z = cR
	goto h
dk:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gb {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gb + 1
dn:
	gc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gc {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gc + 1
do:
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto bd
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ge
	if ge != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	aN = cP
	gf = 2
	bc = cO
	gg = b + 120
	goto dl
ay:
	k8 = m.G31
	k9 = m.Env.PyObject_VectorcallDict(m, k8, gu, int32(-2147483646), int32(0))
	a = m.M
	K = k9
	goto b6
b4:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+85)))
	if k3&8 == 0 {
		goto ay
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	gv = k4
	goto b5
q:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto N
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto N
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto q
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gR
	if gR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto q
b9:
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		goto be
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
be:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	if I == gG {
		goto ab
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gH {
		goto ab
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gI
	if gI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	if aO == 0 {
		goto ac
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gJ {
		goto ac
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gK
	if gK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ac:
	if J == 0 {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	gN = m.G5
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < gO {
		aR = gN
		Q = b
		aS = i
		aT = j
		aU = k
		aV = r
		aW = s
		goto al
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = gO + 1
	aR = gP
	Q = b
	aS = i
	aT = j
	aU = k
	aV = r
	aW = s
	goto al
ae:
	au = 0
	av = c5
	aw = c6
	ax = c7
	ay = c8
	goto P
e:
	hC = 0
	c5 = hC
	c6 = bj
	c7 = hC
	c8 = aP
	goto ae
ca:
	lh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if -1 < li {
		goto r
	}
	if -1 < gW {
		goto r
	}
	lj = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if lj&1073741824 == 0 {
		goto r
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if lk&64 == 0 {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if cV == 0 {
		goto dp
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if gX < 1 {
		bj = bE
		goto e
	}
	cW = cV + 16
	gY = gX
dq:
	ll = *(*int32)(unsafe.Add(a, uint32(cW)))
	if ll == U {
		goto O
	}
	gZ = gY + -1
	if gZ == 0 {
		bj = bE
		goto e
	}
	cW = cW + 4
	gY = gZ
	goto dq
r:
	ln = m.Env.PyErr_GivenExceptionMatches(m, at, U)
	a = m.M
	cY = ln
	goto aC
dp:
	cX = at
dr:
	if cX == 0 {
		goto ds
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if g0 != U {
		cX = g0
		goto dr
	}
	goto O
ds:
	lm = m.G24
	cY = base.B2i32(U == lm)
	goto aC
bf:
	bj = 1251
	goto e
cb:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto dt
	}
	lq = m.G22
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, g2, lr)
	a = m.M
	if ls == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	g3 = Fn4134(m, cZ)
	a = m.M
	if g3 == 0 {
		goto bf
	}
	p = g3
	goto aD
aE:
	c5 = 0
	c6 = g4
	c7 = p
	c8 = aP
	goto ae
cd:
	lA = m.Env.PyObject_GetAttr(m, c, g6)
	a = m.M
	o = lA
	goto ce
cf:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G27
	if c0 != lB {
		goto du
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dv
	}
	D = o
af:
	hb = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	hc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	lQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	he = 25
	hf = 31
	hg = 2
	hh = 7
	bg = Fn4261(m, b+128, 4, lQ+lR+54, hd<<(uint(he)%32)>>(uint(hf)%32)+int32(uint32(hd)>>(uint(hg)%32))&hh|(hc<<(uint(he)%32)>>(uint(hf)%32)+int32(uint32(hc)>>(uint(hg)%32))&hh))
	a = m.M
	if bg == 0 {
		au = C
		av = D
		aw = g4
		ax = p
		ay = aP
		goto P
	}
	hi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hi {
		goto bg
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hj
	if hj != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bg:
	hk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hk {
		goto bh
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hl
	if hl != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bh:
	lS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lT = m.G12
	if lS == lT {
		goto dw
	}
	aQ = 0
	hq = -2147483647
	bh = p
	hr = e1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	lU = Fn4130(m, bh, hr, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lU
	if aQ == 0 {
		goto ag
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hs {
		goto ag
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ht
	if ht != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	hu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hu {
		goto bi
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hv
	if hv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto bj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hx
	if hx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	hy = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == hy {
		goto dy
	}
	c4 = 0
	Fn4169(m, bi, c4, c4, c4)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		goto bk
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
dy:
	hB = 0
	c5 = hy
	c6 = 1251
	c7 = hB
	c8 = hB
	goto ae
bl:
	if 1073741823 < c1 {
		D = bI
		goto af
	}
	ha = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		D = bI
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	D = bI
	goto af
du:
	lC = m.G26
	if c0 != lC {
		goto dz
	}
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bH = lF
bm:
	if bH != 0 {
		goto dA
	}
	au = C
	av = 0
	aw = 1253
	ax = p
	ay = o
	goto P
dv:
	g9 = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	bI = o
	c1 = g9
	goto bl
dz:
	lG = m.G10
	if c0 == lG {
		lH = m.G10
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bH = lJ
		goto bm
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[58])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	bH = lM
	goto bm
dA:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = bH
	c1 = lN
	goto bl
dw:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hm {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hm + 1
dB:
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hn + 1
dC:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto bn
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	aQ = c3
	hq = 2
	bh = c2
	hr = b + 120
	goto dx
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iV, b, b9, iW, bl, df, ca, dg, cb, dh, cc, di, cd, dj, iX, iY int32
	var ce, dk, cf, dl, cg, dm, ch, dn, bm, iZ, i0, i1, i2, i3, do, dp int32
	var ci, dq, cj, i4, dr, ds, ck, aG, aH, i5, i6, i7, i8, dt, du, dv int32
	var i9, aI, o, H, ja, cl, jb, aZ, dw, dx, jc, jd, je, dy, af, jf int32
	var jg, cm, cn, dz, dA, dB, dC, a0, dD, dE, aJ, dF, aK, dG, dH, dI int32
	var dJ, co, dK, jh, ji, dL, dM, dN, bn, a1, jj, dO, W, cp, d, bo int32
	var aL, Q, X, R, e, i, h, D, jk, jl, dP, jm, cq, dQ, cr, dR int32
	var cs, dS, ct, dT, dU, jn, jo, jp, bp, dV, dW, dX, dY, dZ, a2, c int32
	var d0, d1, jq, d2, jr, d3, d4, d5, js, cu, jt, a3, d6, d7, ju, jv int32
	var jw, jx, jy, d8, aB, d9, Y, jz, ea, eb, ec, ed, jA, jB, a4, ee int32
	var ef, jC, bq, eg, eh, jD, jE, jF, aM, ei, jG, ej, jH, ek, jI, jJ int32
	var jK, el, em, jL, jM, br, en, eo, jN, bs, jO, ep, jP, eq, er, jQ int32
	var E, es, cv, jR, jS, et, eu, cw, g, a5, ev, jT, jU, ew, ex, ey int32
	var ez, eA, bt, cx, jV, eB, k, bu, cy, B, au, jW, jX, eC, jY, cz int32
	var eD, cA, eE, eF, cB, cC, eG, eH, jZ, j0, j1, eI, eJ, eK, ag, j int32
	var eL, eM, eN, j2, j3, eO, eP, eQ, eR, bv, j4, eS, C, cD, bw, l int32
	var G, j5, j6, eT, j7, cE, eU, cF, eV, cG, eW, cH, eX, eY, j8, j9 int32
	var ka, eZ, e0, cI, kb, kc, ah, a6, kd, e1, cJ, e2, e3, cK, e4, e5 int32
	var e6, e7, ke, aC, kf, kg, kh, Z, e8, e9, fa, ki, kj, fb, kk, kl int32
	var fc, fd, fe, ff, fg, S, fh, fi, fj, fk, fl, fm, fn, km, cL, kn int32
	var a7, fo, fp, ko, kp, kq, fq, ai, kr, fr, ks, fs, kt, ku, aa, ft int32
	var fu, fv, kv, bx, kw, kx, ky, fw, ab, kz, by, kA, kB, kC, fx, aj int32
	var kD, bz, kE, kF, kG, fy, av, a8, kH, kI, kJ, kK, kL, fz, fA, fB int32
	var kM, kN, kO, kP, bA, bB, bC, bD, fC, aN, fD, fE, fF, fG, fH, fI int32
	var kQ, kR, cM, cN, fJ, fK, fL, fM, fN, aD, fO, aO, kS, kT, fP, kU int32
	var aE, fQ, bE, fR, fS, fT, fU, fV, fW, fX, fY, cO, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, f, aw, gd, ge, gf, kV int32
	var cP, kW, a9, gg, gh, kX, kY, kZ, gi, aF, gj, gk, gl, gm, k0, k1 int32
	var ac, gn, gp, gq, k2, k3, k4, k5, gr, gs, gt, k6, k7, ad, gu, gv int32
	var gw, k8, k9, la, lb, gx, gy, gz, gA, gB, cQ, lc, gC, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, bF, ak, lo, gD, gE, lp, gF, gG int32
	var al, gH, gI, gJ, bG, gK, lq, lr, bH, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, ls, gT, lt, gU, lu, lv, ax, ba, lw, bI, lx, ly, lz, gV, ay int32
	var gW, gX, gY, lA, lB, lC, gZ, am, bJ, g0, g1, g2, bK, g3, lD, lE int32
	var g4, g5, g6, bL, bM, bb, g7, g8, g9, cR, cS, cT, cU, ha, hb, cV int32
	var cW, cX, cY, hc, hd, he, hf, hg, hh, hi, n, cZ, hj, hk, bc, lF int32
	var bN, bd, lG, az, lH, lI, lJ, hl, hm, aP, hn, ho, hp, hq, hr, hs int32
	var lK, be, bO, lL, lM, lN, ht, T, lO, lP, lQ, hu, lR, lS, F, c0 int32
	var lT, hv, hw, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, bP, l9 int32
	var c1, bQ, hx, U, ma, bR, mb, mc, md, hy, aA, bS, me, mf, mg, mh int32
	var hz, bT, mi, mj, mk, hA, c2, c3, c4, hB, bf, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, ml, mm, bg, hK, hL, bU, bh, hM, hN, hO, c5, c6, hP int32
	var bV, bW, bX, bY, hQ, hR, bZ, p, q, r, s, t, u, v, w, x int32
	var y, z, A, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, an, I, ao, V, J, K, ap, aq, ar, as, at, L, N, O, P int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int32
	var in, aQ, c7, c8, c9, da, db, dc, dd, de, io, aR, aS, ae, aT, aU int32
	var aV, aW, aX, aY, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, b0, iD, iE, b1, iF, iG, b2, iH, iI, b3, iJ, iK, bi, b4 int32
	var mn, mo, mp, b5, iL, iM, b6, iN, iO, b7, iP, iQ, b8, iR, iS, iT int32
	var bj, bk int32
	var iU, mq, mr int64
	_, _ = i1, mp
	iV = m.G0
	b = iV - 176
	m.G0 = b
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iU
	b9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iW
	mq = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mr
	if l3 == 0 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto h
	}
	if bl == 0 {
		goto W
	}
	df = l1 + l2<<2
	switch l2 {
	case 0:
		goto bs
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 25887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 27635
	iZ = m.G15
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bm+124861, b)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b6 == 0 {
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iN {
		goto q
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO
	if iO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b7 == 0 {
		goto r
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iP {
		goto r
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iQ
	if iQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b8 == 0 {
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iR {
		goto s
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iS
	if iS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
s:
	iT = m.G1
	Fn5410(m, iT+25860, 109, iT+2478)
	a = m.M
	bj = b
	bk = 0
j:
	m.G0 = bj + 176
	return bk
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b5 == 0 {
		goto i
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iL {
		goto i
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iM
	if iM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 25887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 27635
	mn = m.G15
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, b4+124861, b+32)
	a = m.M
	goto h
bv:
	bi = aH + 2
	goto d
bw:
	bi = aH + 3
	goto d
k:
	dv = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ja = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[71])))
	jb = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cl, jb)
	a = m.M
	if aZ == 0 {
		goto bx
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dw {
		af = aZ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dw + 1
	af = aZ
aa:
	jf = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jg = m.G12
	if jf == jg {
		goto by
	}
	a0 = af
	dD = -2147483648
	dE = b + 100
	aJ = 0
bz:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = Fn5407(m, a0, dE, dD)
	a = m.M
	if aJ == dF {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	dI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dI {
		goto ab
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dJ
	if dJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	co = 0
	if aK == co {
		in = co
		goto ac
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jh = m.G14
	if dK == jh {
		goto bA
	}
	ji = m.G13
	if dK != ji {
		goto bB
	}
bA:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		cp = dL
		d = H
		bo = dL
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dM + 1
	dN = 0
	cp = dN
	d = H
	bo = dN
ad:
	aL = 0
	Q = aL
	X = cp
	R = aL
	e = aL
	i = aL
	h = aL
	D = aL
l:
	if bo != 0 {
		goto bC
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jl = m.G14
	dP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jk != jl {
		goto bD
	}
	if dP <= X {
		goto m
	}
	jm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jm+X<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if dQ < 1073741824 {
		cs = cq
		dS = dQ
		goto ae
	}
	ct = cq
af:
	a2 = X + 1
	c = ct
bE:
	if R == 0 {
		goto u
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	jq = m.G17
	d2 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < d2 {
		goto bF
	}
	jr = m.G17
	*(*int32)(unsafe.Add(a, uint32(jr))) = d2 + 1
bF:
	if Q == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	d5 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[70])))
	cu = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[72])))
	jt = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, js, cu, jt)
	a = m.M
	if a3 == 0 {
		goto bG
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		aB = a3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d6 + 1
	aB = a3
ag:
	d9 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	Y = 0
	jz = m.G17
	if d9 != -1 {
		goto bH
	}
	ea = 0
	p = jz
	q = aB
	r = c
	s = d
	t = Y
	u = e
	v = 119
	w = i
	x = h
	y = D
	z = ea
	A = ea
a:
	hS = p
	hT = q
	hU = r
	hV = s
	hW = 0
	hX = t
	hY = u
	hZ = v
	h0 = w
	h1 = x
	h2 = y
	h3 = z
	h4 = A
bI:
	h5 = 0
	an = hS
	I = hT
	ao = hU
	V = hV
	J = hW
	K = hX
	ap = hY
	aq = hZ
	ar = h0
	as = h1
	at = h2
	L = h3
	N = h4
	O = h5
	P = h5
b:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h6 {
		goto ah
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h7
	if h7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	if L == 0 {
		goto w
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h8 {
		goto w
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h9
	if h9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	ia = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ia {
		goto x
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ib
	if ib != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if K == 0 {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ic {
		goto y
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = id
	if id != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if J == 0 {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ij {
		goto B
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ik
	if ik != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto C
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	c7 = an
	c8 = ao
	c9 = aK
	da = ap
	db = aq
	dc = ar
	dd = as
	de = at
ai:
	io = m.G1
	Fn5410(m, io+25860, db, io+2478)
	a = m.M
	aR = c7
	aS = c8
	ae = b
	aT = 0
	aU = c9
	aV = da
	aW = dc
	aX = dd
	aY = de
aj:
	if aU == 0 {
		goto D
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ip {
		goto D
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iq
	if iq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	if aS == 0 {
		goto E
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto E
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	if aR == 0 {
		goto F
	}
	it = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < it {
		goto F
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iu
	if iu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iv {
		goto G
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iw
	if iw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if aX == 0 {
		goto H
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ix {
		goto H
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iy
	if iy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	if aW == 0 {
		goto I
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iz {
		goto I
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iA
	if iA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	if aV == 0 {
		goto J
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iB {
		goto J
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iC
	if iC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	if b0 == 0 {
		goto K
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iD {
		goto K
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iE
	if iE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)+68))
	if b1 == 0 {
		goto L
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iF {
		goto L
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iG
	if iG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if b2 == 0 {
		goto M
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iH {
		goto M
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iI
	if iI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+76))
	if b3 == 0 {
		bj = ae
		bk = aT
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iJ {
		bj = ae
		bk = aT
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iK
	if iK != 0 {
		bj = ae
		bk = aT
		goto j
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	bj = ae
	bk = aT
	goto j
ak:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		ck = l2
		goto bJ
	}
	ci = b + 64 + l2<<2
	dq = dp
	cj = l2
bK:
	i4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if i4 == 0 {
		bi = cj
		goto d
	}
	dr = cj + 1
	ds = dq + -1
	if ds != 0 {
		ci = ci + 4
		dq = ds
		cj = dr
		goto bK
	}
	ck = dr
bJ:
	if uint32(l2+-1) < 3 {
		goto k
	}
	aG = b + 64 + ck<<2
	aH = ck
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if i5 == 0 {
		bi = aH
		goto d
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if i6 != 0 {
		goto bM
	}
	bi = aH + 1
	goto d
bs:
	i2 = m.G1
	i3 = Fn5520(m, l3, df, b+96, b+64, l2, bl, i2+25887)
	a = m.M
	if i3 < 0 {
		goto h
	}
	goto ak
W:
	if l2 != 4 {
		goto bu
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dk {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dk + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dm {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dm + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dn {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dn + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	goto k
X:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dj + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	iX = m.G1
	iY = Fn5520(m, l3, df, b+96, b+64, l2, bl, iX+25887)
	a = m.M
	if iY < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto ak
Y:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = di + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	goto X
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	goto Y
bt:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dg {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dg + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto Z
bM:
	i7 = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if i7 == 0 {
		goto bv
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	if i8 == 0 {
		goto bw
	}
	dt = 4
	du = aH + dt
	if du != dt {
		aG = aG + 16
		aH = du
		goto bL
	}
	goto k
ac:
	aQ = 0
	c7 = aQ
	c8 = aQ
	c9 = aQ
	da = in
	db = 115
	dc = aQ
	dd = aQ
	de = aQ
	goto ai
al:
	in = 0
	goto ac
bx:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bV
	}
	jc = m.G22
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dx, jd)
	a = m.M
	if je == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	dy = Fn5413(m, cl)
	a = m.M
	if dy == 0 {
		goto al
	}
	af = dy
	goto aa
by:
	cm = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dz + 1
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dA + 1
bX:
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	a0 = cm
	dD = 1
	dE = b + 96
	aJ = cn
	goto bz
bB:
	bn = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if bn == 0 {
		a1 = 0
		c7 = a1
		c8 = a1
		c9 = aK
		da = co
		db = 117
		dc = a1
		dd = a1
		de = a1
		goto ai
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if dO != 0 {
		cp = -1
		d = bn
		bo = dO
		goto ad
	}
	W = 0
	p = W
	q = W
	r = W
	s = bn
	t = W
	u = W
	v = 117
	w = W
	x = W
	y = W
	z = W
	A = W
	goto a
an:
	bZ = 0
	p = hR
	q = bZ
	r = c
	s = d
	t = bZ
	u = e
	v = 119
	w = i
	x = h
	y = D
	z = bZ
	A = bZ
	goto a
n:
	hQ = 0
	p = g
	q = bV
	r = c
	s = d
	t = hQ
	u = e
	v = bW
	w = i
	x = h
	y = bX
	z = bY
	A = hQ
	goto a
N:
	hP = 0
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = c6
	w = i
	x = h
	y = n
	z = hP
	A = hP
	goto a
bY:
	lK = m.G1
	be = 129
	bO = m.Env.PyObject_Repr(m, o)
	a = m.M
	if bO == 0 {
		c6 = be
		goto N
	}
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[73])))
	lM = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	lN = m.G27
	if lM == lN {
		T = bO
		goto bZ
	}
	ht = Fn5527(m, bO, lL)
	a = m.M
	if ht == 0 {
		c6 = be
		goto N
	}
	T = ht
bZ:
	lO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+87)))
	if lP&16 == 0 {
		goto ao
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if hu == 0 {
		goto ao
	}
	lR = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	F = lR
b0:
	if F != 0 {
		goto b1
	}
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = be
	w = i
	x = h
	y = n
	z = 0
	A = T
	goto a
m:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		aR = Q
		aS = R
		ae = b
		aT = dX
		aU = aK
		aV = e
		aW = i
		aX = h
		aY = D
		goto aj
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 1
	aR = Q
	aS = R
	ae = b
	aT = dZ
	aU = aK
	aV = e
	aW = i
	aX = h
	aY = D
	goto aj
bC:
	dT = m.T0[bo].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dT != 0 {
		a2 = X
		c = dT
		goto bE
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto m
	}
	jn = m.G25
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn5432(m, dU, jo)
	a = m.M
	if jp != 0 {
		goto b2
	}
	bp = 0
	p = Q
	q = bp
	r = R
	s = d
	t = bp
	u = e
	v = 117
	w = i
	x = h
	y = D
	z = bp
	A = bp
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(cs))) = dS + 1
	ct = cs
	goto af
bD:
	if dP <= X {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d+16+X<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dR {
		ct = cr
		goto af
	}
	cs = cr
	dS = dR
	goto ae
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bG:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b3
	}
	ju = m.G22
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.G17
	jx = m.Env.PyErr_GivenExceptionMatches(m, d7, jv)
	a = m.M
	if jx == 0 {
		hR = jw
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	jy = m.G17
	d8 = Fn5413(m, cu)
	a = m.M
	if d8 == 0 {
		hR = jy
		goto an
	}
	aB = d8
	goto ag
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eb {
		goto aq
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ec
	if ec != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	if d9 == 0 {
		goto b4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, jB, b+144, int32(-2147483646), int32(0))
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	jC = m.G17
	if a4 != 0 {
		goto b6
	}
	bq = 0
	p = jC
	q = bq
	r = c
	s = d
	t = bq
	u = e
	v = 120
	w = i
	x = h
	y = D
	z = bq
	A = bq
	goto a
e:
	if a5 == 0 {
		Q = g
		X = a2
		R = c
		goto l
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jT = m.G14
	if ev == jT {
		goto b7
	}
	jU = m.G13
	if ev != jU {
		goto b8
	}
b7:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		k = aI
		bu = ew
		cy = ew
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ex + 1
	ey = 0
	k = aI
	bu = ey
	cy = ey
as:
	B = D
	au = cy
at:
	if bu != 0 {
		goto b9
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G14
	eC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jW != jX {
		goto ca
	}
	if eC <= au {
		goto o
	}
	jY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(jY+au<<2)))
	eD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if eD < 1073741824 {
		eF = eD
		cB = cz
		goto au
	}
	cC = cz
av:
	n = cC
	cZ = au + 1
cb:
	if B == 0 {
		goto O
	}
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto O
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	bc = 0
	lF = m.Env.PyObject_HasAttrWithError(m, n, o)
	a = m.M
	switch lF + 1 {
	case 0:
		an = g
		I = k
		ao = c
		V = d
		J = bc
		K = Y
		ap = e
		aq = 126
		ar = i
		as = h
		at = n
		L = bc
		N = bc
		O = bc
		P = bc
		goto b
	case 1:
		B = n
		au = cZ
		goto at
	default:
	}
	bN = 127
	bd = 0
	lG = m.Env.PyObject_IsSubclass(m, n, aK)
	a = m.M
	switch lG + 1 {
	case 0:
		an = g
		I = k
		ao = c
		V = d
		J = bd
		K = Y
		ap = e
		aq = bN
		ar = i
		as = h
		at = n
		L = bd
		N = bd
		O = bd
		P = bd
		goto b
	case 1:
		goto aw
	default:
	}
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		c6 = bN
		goto N
	}
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[75])))
	lJ = m.Env.PyObject_GetOptionalAttr(m, n, lI, b+144)
	a = m.M
	if lJ != 0 {
		goto cc
	}
	hl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hl {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = hl + 1
cd:
	aP = az
ce:
	hn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hn {
		goto ax
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ho
	if ho != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	hp = 0
	hq = m.Env.PySequence_Contains(m, aP, o)
	a = m.M
	if hp <= hq {
		goto cf
	}
	p = g
	q = k
	r = c
	s = d
	t = aP
	u = e
	v = bN
	w = i
	x = h
	y = n
	z = hp
	A = 0
	goto a
f:
	es = m.G18
	cv = base.B2i32(E == es)
	if E == es {
		g = E
		a5 = cv
		goto e
	}
	jR = m.G17
	if E == jR {
		g = E
		a5 = cv
		goto e
	}
	jS = m.G5
	if E == jS {
		g = E
		a5 = cv
		goto e
	}
	et = 0
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if et <= eu {
		g = E
		a5 = eu
		goto e
	}
	cw = 0
	p = E
	q = cw
	r = c
	s = d
	t = cw
	u = e
	v = 124
	w = i
	x = h
	y = D
	z = et
	A = cw
	goto a
ay:
	jQ = m.G17
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
	E = er
	goto f
b4:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+87)))
	jK = m.G17
	el = 0
	if jJ&16 == el {
		g = jK
		a5 = el
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = em + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	br = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto az
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eo
	if eo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	jN = m.G17
	if br != 0 {
		goto ch
	}
	bs = 0
	p = jN
	q = bs
	r = c
	s = d
	t = bs
	u = e
	v = 122
	w = i
	x = h
	y = D
	z = bs
	A = bs
	goto a
b6:
	eg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	jD = m.G5
	jE = m.G18
	jF = m.G17
	if a4 == jD {
		goto ci
	}
	aM = jE
cj:
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ei {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ei + 1
ck:
	jG = m.G17
	ej = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ej {
		E = aM
		goto f
	}
	jH = m.G17
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = ek
	if ek == 0 {
		er = aM
		goto ay
	}
	E = aM
	goto f
ci:
	aM = jF
	goto cj
ch:
	jO = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ep {
		E = br
		goto f
	}
	jP = m.G17
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = eq
	if eq != 0 {
		E = br
		goto f
	}
	er = br
	goto ay
b8:
	ez = 125
	eA = 0
	bt = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if bt == 0 {
		cx = 0
		p = g
		q = cx
		r = c
		s = d
		t = cx
		u = e
		v = ez
		w = i
		x = h
		y = D
		z = eA
		A = cx
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	if eB == 0 {
		bV = bt
		bW = ez
		bX = D
		bY = eA
		goto n
	}
	k = bt
	bu = eB
	cy = -1
	goto as
o:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	ag = 0
	j = m.Env.PyList_New(m, ag)
	a = m.M
	if j != 0 {
		goto cl
	}
	cV = e
	cW = 133
	cX = i
	cY = h
aC:
	hc = 0
	hd = hc
	he = cV
	hf = cW
	hg = cX
	hh = cY
	hi = hc
cm:
	p = g
	q = hd
	r = c
	s = d
	t = 0
	u = he
	v = hf
	w = hg
	x = hh
	y = B
	z = hi
	A = ag
	goto a
b9:
	eG = m.T0[bu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eG != 0 {
		n = eG
		cZ = au
		goto cb
	}
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto o
	}
	jZ = m.G25
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = Fn5432(m, eH, j0)
	a = m.M
	if j1 != 0 {
		goto cn
	}
	eI = 0
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = 125
	w = i
	x = h
	y = B
	z = eI
	A = eI
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(cB))) = eF + 1
	cC = cB
	goto av
ca:
	if eC <= au {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k+16+au<<2)))
	eE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eE {
		cC = cA
		goto av
	}
	eF = eE
	cB = cA
	goto au
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cl:
	if h == 0 {
		goto P
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		goto P
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eM
	if eM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j2 = m.G14
	if eN == j2 {
		goto co
	}
	j3 = m.G13
	if eN != j3 {
		goto cp
	}
co:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eP {
		C = H
		cD = eO
		bw = eO
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eP + 1
	eQ = 0
	C = H
	cD = eQ
	bw = eQ
aD:
	l = i
	G = cD
c:
	if bw != 0 {
		goto cq
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j6 = m.G14
	eT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if j5 != j6 {
		goto cr
	}
	if eT <= G {
		goto p
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(j7+G<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eU < 1073741824 {
		cG = cE
		eW = eU
		goto aE
	}
	cH = cE
aF:
	f = cH
	aw = G + 1
cs:
	if l == 0 {
		goto Q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto Q
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ge
	if ge != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gf = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[70])))
	cP = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[72])))
	kW = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cP, kW)
	a = m.M
	if a9 == 0 {
		goto ct
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		aF = a9
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
	aF = a9
aG:
	gj = m.Env.PyObject_IsInstance(m, f, aF)
	a = m.M
	if gj != -1 {
		goto cu
	}
	bL = aF
	bM = 135
R:
	p = g
	q = C
	r = c
	s = d
	t = bL
	u = e
	v = bM
	w = f
	x = j
	y = B
	z = 0
	A = ag
	goto a
aH:
	cV = e
	cW = ha
	cX = hb
	cY = j
	goto aC
S:
	hd = cR
	he = cS
	hf = cT
	hg = cU
	hh = j
	hi = 0
	goto cm
aI:
	cR = g7
	cS = e
	cT = g8
	cU = g9
	goto S
cp:
	eR = 134
	bv = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if bv == 0 {
		ha = eR
		hb = i
		goto aH
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(j4)+112))
	if eS == 0 {
		g7 = bv
		g8 = eR
		g9 = i
		goto aI
	}
	C = bv
	cD = -1
	bw = eS
	goto aD
g:
	cR = C
	cS = e
	cT = bb
	cU = f
	goto S
aJ:
	bb = 135
	goto g
p:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	cI = 142
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[77])))
	ah = m.Env.PyUnicode_Join(m, kc, j)
	a = m.M
	if ah == 0 {
		ha = cI
		hb = l
		goto aH
	}
	a6 = 0
	kd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	switch kd + 1 {
	case 0:
		an = g
		I = ah
		ao = c
		V = d
		J = a6
		K = a6
		ap = e
		aq = cI
		ar = l
		as = j
		at = B
		L = a6
		N = ag
		O = a6
		P = a6
		goto b
	default:
	case 2:
		goto cv
	}
	e3 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[78])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < e4 {
		aC = cK
		goto aL
	}
	e5 = cK
	e6 = e4
	e7 = e3 + 997892
cw:
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6 + 1
	ke = *(*int32)(unsafe.Add(a, uint32(e7)))
	aC = ke
aL:
	kf = m.G5
	if aC != kf {
		Z = aC
		goto cx
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[79])))
	Z = kh
cx:
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e8 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8 + 1
cy:
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e9 {
		goto aM
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fa
	if fa != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	kk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	fd = 25
	fe = 31
	ff = 2
	fg = 7
	S = Fn5526(m, b+132, 3, kk+kl+1, fc<<(uint(fd)%32)>>(uint(fe)%32)+int32(uint32(fc)>>(uint(ff)%32))&fg|(fb<<(uint(fd)%32)>>(uint(fe)%32)+int32(uint32(fb)>>(uint(ff)%32))&fg))
	a = m.M
	if S != 0 {
		goto cz
	}
	p = g
	q = ah
	r = c
	s = d
	t = Z
	u = e
	v = cI
	w = l
	x = j
	y = B
	z = 0
	A = ag
	goto a
cq:
	eX = m.T0[bw].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if eX != 0 {
		f = eX
		aw = G
		goto cs
	}
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto p
	}
	j8 = m.G25
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = Fn5432(m, eY, j9)
	a = m.M
	if ka != 0 {
		goto cA
	}
	g7 = C
	g8 = 134
	g9 = l
	goto aI
aE:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eW + 1
	cH = cG
	goto aF
cr:
	if eT <= G {
		goto p
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C+16+G<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eV {
		cH = cF
		goto aF
	}
	cG = cF
	eW = eV
	goto aE
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cv:
	e1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[81])))
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741824 <= e2 {
		aC = cJ
		goto aL
	}
	e5 = cJ
	e6 = e2
	e7 = e1 + 997900
	goto cw
cz:
	fh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fh {
		goto aN
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fi
	if fi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto aO
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk
	if fk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if e == 0 {
		goto T
	}
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fl {
		goto T
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fm
	if fm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	fn = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[70])))
	cL = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[82])))
	kn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, km, cL, kn)
	a = m.M
	if a7 == 0 {
		goto cB
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fo {
		ai = a7
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fo + 1
	ai = a7
aP:
	kr = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[83])))
	ks = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fs == 0 {
		goto cC
	}
	kt = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, ai, fr)
	a = m.M
	aa = kt
cD:
	ft = 144
	if aa != 0 {
		goto cE
	}
	cR = ai
	cS = S
	cT = ft
	cU = l
	goto S
aQ:
	cV = S
	cW = 144
	cX = l
	cY = j
	goto aC
cB:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cF
	}
	ko = m.G22
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, fp, kp)
	a = m.M
	if kq == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fq = Fn5413(m, cL)
	a = m.M
	if fq == 0 {
		goto aQ
	}
	ai = fq
	goto aP
cC:
	ku = m.Env.PyObject_GetAttr(m, ai, fr)
	a = m.M
	aa = ku
	goto cD
cE:
	fu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	kv = m.G1
	bx = m.Env.PyObject_Repr(m, o)
	a = m.M
	if bx == 0 {
		goto aS
	}
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[73])))
	kx = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ky = m.G27
	if kx == ky {
		ab = bx
		goto cG
	}
	fw = Fn5527(m, bx, kw)
	a = m.M
	if fw == 0 {
		goto aS
	}
	ab = fw
cG:
	kz = m.G1
	by = m.Env.PyObject_Repr(m, i9)
	a = m.M
	if by == 0 {
		goto aT
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[73])))
	kB = *(*int32)(unsafe.Add(a, uint32(by)+4))
	kC = m.G27
	if kB == kC {
		aj = by
		goto cH
	}
	fx = Fn5527(m, by, kA)
	a = m.M
	if fx == 0 {
		goto aT
	}
	aj = fx
cH:
	kD = m.G1
	bz = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bz == 0 {
		goto aU
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[73])))
	kF = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kG = m.G27
	if kF == kG {
		av = bz
		goto cI
	}
	fy = Fn5527(m, bz, kE)
	a = m.M
	if fy == 0 {
		goto aU
	}
	av = fy
cI:
	a8 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	fA = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fB = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	kM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bA = 25
	bB = 31
	bC = 2
	bD = 7
	fC = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aN = Fn5526(m, b+96, 9, kM+kN+kO+kP+135, fA<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fA)>>(uint(bC)%32))&bD|(fz<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fz)>>(uint(bC)%32))&bD)|(fB<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fB)>>(uint(bC)%32))&bD)|(fC<<(uint(bA)%32)>>(uint(bB)%32)+int32(uint32(fC)>>(uint(bC)%32))&bD))
	a = m.M
	if aN != 0 {
		goto cJ
	}
	f9 = ab
	ga = aj
	gb = 0
	gc = av
cK:
	an = g
	I = f9
	ao = c
	V = d
	J = ga
	K = gb
	ap = S
	aq = 145
	ar = l
	as = j
	at = B
	L = aa
	N = ag
	O = gc
	P = 0
	goto b
aV:
	f9 = f6
	ga = f7
	gb = f8
	gc = 0
	goto cK
aW:
	f5 = 0
	f6 = f4
	f7 = f5
	f8 = f5
	goto aV
aS:
	f4 = 0
	goto aW
aT:
	f4 = ab
	goto aW
aU:
	f6 = ab
	f7 = aj
	f8 = 0
	goto aV
cJ:
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	fF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	kQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kR = m.G12
	if kQ == kR {
		goto cL
	}
	fN = -2147483646
	aD = 0
	fO = b + 144 | 4
	aO = aa
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	kS = m.G61
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kT
	fP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kU
	aE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[90])))
	if aE != 0 {
		goto cN
	}
	fZ = aD
	f0 = aO
	f1 = aN
cO:
	p = g
	q = 0
	r = c
	s = d
	t = fZ
	u = S
	v = ft
	w = l
	x = j
	y = B
	z = f0
	A = f1
	goto a
cL:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fJ + 1
cP:
	fK = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fK + 1
cQ:
	fL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fL {
		goto a0
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fM
	if fM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	fN = 3
	aD = cN
	fO = b + 144
	aO = cM
	goto cM
cR:
	f2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f2 {
		Q = g
		X = a2
		R = c
		e = S
		i = l
		h = j
		D = B
		goto l
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f3
	if f3 != 0 {
		Q = g
		X = a2
		R = c
		e = S
		i = l
		h = j
		D = B
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	Q = g
	X = a2
	R = c
	e = S
	i = l
	h = j
	D = B
	goto l
cN:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ + 1
cS:
	bE = m.Env.PyObject_Vectorcall(m, aO, fO, fN, aE)
	a = m.M
	if aD == 0 {
		goto U
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto U
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fS
	if fS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
U:
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fT {
		goto a1
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU
	if fU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	fV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fV {
		goto a2
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fW
	if fW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto a3
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	if bE != 0 {
		goto cR
	}
	cO = 0
	fZ = cO
	f0 = cO
	f1 = cO
	goto cO
ct:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cT
	}
	kX = m.G22
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, gh, kY)
	a = m.M
	if kZ == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gi = Fn5413(m, cP)
	a = m.M
	if gi == 0 {
		goto aJ
	}
	aF = gi
	goto aG
cu:
	gk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gk {
		goto a4
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gl
	if gl != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a4:
	if gj == 0 {
		goto cU
	}
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gm + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	ac = m.Env.PyObject_VectorcallMethod(m, k1, b+144, int32(-2147483646), int32(0))
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gn {
		goto a5
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gp
	if gp != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a5:
	gq = 136
	if ac == 0 {
		bb = gq
		goto g
	}
	k2 = m.G18
	if ac == k2 {
		goto a6
	}
	k3 = m.G17
	if ac == k3 {
		goto a6
	}
	k4 = m.G5
	if ac != k4 {
		goto cW
	}
a6:
	k5 = m.G18
	gQ = base.B2i32(ac == k5)
cX:
	gR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gR {
		goto a7
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gS
	if gS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a7:
	if gQ != 0 {
		l = f
		G = aw
		goto c
	}
	ls = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[91])))
	lt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if gU == 0 {
		goto cY
	}
	lu = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, f, gT)
	a = m.M
	ax = lu
cZ:
	ba = 137
	if ax == 0 {
		bb = ba
		goto g
	}
	lw = m.G1
	bI = m.Env.PyObject_Repr(m, ax)
	a = m.M
	if bI == 0 {
		bL = ax
		bM = ba
		goto R
	}
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[73])))
	ly = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	lz = m.G27
	if ly == lz {
		ay = bI
		goto c0
	}
	gV = Fn5527(m, bI, lx)
	a = m.M
	if gV == 0 {
		bL = ax
		bM = ba
		goto R
	}
	ay = gV
c0:
	gW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a8:
	gY = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	lC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	am = Fn5526(m, b+132, 3, lC+12, gZ<<25>>31+int32(uint32(gZ)>>2)&7)
	a = m.M
	if am != 0 {
		goto c1
	}
	bJ = 0
	an = g
	I = C
	ao = c
	V = d
	J = bJ
	K = bJ
	ap = e
	aq = ba
	ar = f
	as = j
	at = B
	L = bJ
	N = ag
	O = bJ
	P = ay
	goto b
a9:
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	l = f
	G = aw
	goto c
ba:
	p = g
	q = C
	r = c
	s = d
	t = gN
	u = e
	v = gO
	w = f
	x = j
	y = B
	z = gP
	A = 0
	goto a
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gt + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	ad = m.Env.PyObject_VectorcallMethod(m, k7, b+144, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gu {
		goto bb
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gv
	if gv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	gw = 139
	if ad == 0 {
		bb = gw
		goto g
	}
	k8 = m.G18
	if ad == k8 {
		goto bc
	}
	k9 = m.G17
	if ad == k9 {
		goto bc
	}
	la = m.G5
	if ad != la {
		goto c3
	}
bc:
	lb = m.G18
	gz = base.B2i32(ad == lb)
c4:
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto bd
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	if gz != 0 {
		l = f
		G = aw
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lc = m.G27
	if cQ != lc {
		goto c5
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gC {
		ak = f
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gC + 1
	ak = f
be:
	lo = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	gE = 140
	lp = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gF = 2
	gG = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	al = Fn5526(m, b+132, 3, lp+gF, gG<<25>>31+int32(uint32(gG)>>(uint(gF)%32))&7)
	a = m.M
	if al == 0 {
		bL = ak
		bM = gE
		goto R
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gH {
		goto bf
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gI
	if gI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gJ <= bG {
		goto bg
	}
	if bG <= gJ>>1 {
		goto bg
	}
	gK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gK + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG + 1
	lq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(lq+bG<<2))) = al
c7:
	gL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gL {
		l = f
		G = aw
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gM
	if gM != 0 {
		l = f
		G = aw
		goto c
	}
	g6 = al
	goto a9
cW:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if gr <= gs {
		gQ = gs
		goto cX
	}
	gN = ac
	gO = gq
	gP = gr
	goto ba
c3:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if gy < gx {
		gN = ad
		gO = gw
		gP = gx
		goto ba
	}
	gz = gy
	goto c4
c5:
	ld = m.G26
	if cQ != ld {
		goto c8
	}
	le = m.G26
	lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
	lg = m.T0[lf].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bF = lg
bh:
	if bF != 0 {
		ak = bF
		goto be
	}
	bb = 140
	goto g
c8:
	lh = m.G10
	if cQ == lh {
		li = m.G10
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bF = lk
		goto bh
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[73])))
	ln = m.Env.PyObject_Format(m, f, lm)
	a = m.M
	bF = ln
	goto bh
bg:
	lr = m.Env.PyList_Append(m, j, al)
	a = m.M
	if lr != -1 {
		goto c7
	}
	bH = 0
	an = g
	I = C
	ao = c
	V = d
	J = bH
	K = bH
	ap = e
	aq = gE
	ar = f
	as = j
	at = B
	L = bH
	N = ag
	O = bH
	P = al
	goto b
cY:
	lv = m.Env.PyObject_GetAttr(m, f, gT)
	a = m.M
	ax = lv
	goto cZ
c1:
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g2 <= bK {
		goto bj
	}
	if bK <= g2>>1 {
		goto bj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = g3 + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bK + 1
	lD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(lD+bK<<2))) = am
da:
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		l = f
		G = aw
		goto c
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		l = f
		G = aw
		goto c
	}
	g6 = am
	goto a9
bj:
	lE = m.Env.PyList_Append(m, j, am)
	a = m.M
	if lE != -1 {
		goto da
	}
	p = g
	q = C
	r = c
	s = d
	t = am
	u = e
	v = ba
	w = f
	x = j
	y = B
	z = 0
	A = ag
	goto a
aw:
	goto bY
cc:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hm != 0 {
		aP = hm
		goto ce
	}
	p = g
	q = k
	r = c
	s = d
	t = Y
	u = e
	v = bN
	w = i
	x = h
	y = n
	z = az
	A = 0
	goto a
cf:
	hr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hr {
		goto bk
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hs
	if hs != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	if hq == 1 {
		B = n
		au = cZ
		goto at
	}
	goto aw
ao:
	lS = m.Env.PyObject_GetAttr(m, n, o)
	a = m.M
	F = lS
	goto b0
b1:
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lT = m.G27
	if c0 != lT {
		goto db
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if hv <= 1073741823 {
		goto dc
	}
	U = F
V:
	ma = m.G1
	bR = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bR == 0 {
		goto bl
	}
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[73])))
	mc = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	md = m.G27
	if mc == md {
		aA = bR
		goto dd
	}
	hy = Fn5527(m, bR, mb)
	a = m.M
	if hy == 0 {
		goto bl
	}
	aA = hy
dd:
	bS = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	hz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bT = 7
	mi = *(*int32)(unsafe.Add(a, uint32(T)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	c2 = 25
	c3 = 31
	c4 = 2
	hB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	bf = Fn5526(m, b+144, bT, mi+mj+mk+54, hA<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hA)>>(uint(c4)%32))&bT|(hz<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hz)>>(uint(c4)%32))&bT)|(hB<<(uint(c2)%32)>>(uint(c3)%32)+int32(uint32(hB)>>(uint(c4)%32))&bT))
	a = m.M
	if bf != 0 {
		goto de
	}
	hC = 0
	an = g
	I = k
	ao = c
	V = d
	J = aA
	K = Y
	ap = e
	aq = be
	ar = i
	as = h
	at = n
	L = hC
	N = T
	O = U
	P = hC
	goto b
bm:
	if 1073741823 < c1 {
		U = bQ
		goto V
	}
	hx = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	if hx != 0 {
		U = bQ
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	U = bQ
	goto V
db:
	lU = m.G26
	if c0 != lU {
		goto df
	}
	lV = m.G26
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+44))
	lX = m.T0[lW].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bP = lX
bn:
	if bP != 0 {
		goto dg
	}
	hS = g
	hT = k
	hU = c
	hV = d
	hW = F
	hX = Y
	hY = e
	hZ = be
	h0 = i
	h1 = h
	h2 = n
	h3 = 0
	h4 = T
	goto bI
dc:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	c1 = hw
	bQ = F
	goto bm
df:
	lY = m.G10
	if c0 == lY {
		lZ = m.G10
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+44))
		l5 = m.T0[l4].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		bP = l5
		goto bn
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[73])))
	l8 = m.Env.PyObject_Format(m, F, l7)
	a = m.M
	bP = l8
	goto bn
dg:
	l9 = *(*int32)(unsafe.Add(a, uint32(F)))
	c1 = l9
	bQ = bP
	goto bm
bl:
	c5 = 0
	an = g
	I = k
	ao = c
	V = d
	J = c5
	K = Y
	ap = e
	aq = 130
	ar = i
	as = h
	at = n
	L = c5
	N = T
	O = U
	P = c5
	goto b
de:
	hD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hD {
		goto bo
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hE
	if hE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bo:
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hF {
		goto bp
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hG
	if hG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto bq
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bq:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	ml = m.G9
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	bg = Fn5407(m, mm, b+92, -2147483647)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hK {
		goto br
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hL
	if hL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
br:
	bU = 128
	if bg == 0 {
		bV = k
		bW = bU
		bX = n
		bY = hJ
		goto n
	}
	bh = 0
	Fn5443(m, bg, bh, bh)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hM {
		bV = k
		bW = bU
		bX = n
		bY = bh
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hN
	if hN != 0 {
		bV = k
		bW = bU
		bX = n
		bY = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	hO = 0
	p = g
	q = k
	r = c
	s = d
	t = hO
	u = e
	v = bU
	w = i
	x = h
	y = n
	z = bh
	A = hO
	goto a
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, jp, b, ci, cj, jq, ck, dp, cl, dq, cm, dr, jr, js, ds, bR int32
	var dt, q, jt, cn, ju, co, jv, cp, jw, jx, jy, jz, bS, jA, jB, jC int32
	var cq, bT, jD, jE, jF, aQ, du, jG, jH, jI, jJ, jK, bU, dv, dw, bV int32
	var dx, dy, bW, dz, dA, bX, dB, dC, bY, dD, dE, dF, dG, dH, H, r int32
	var dI, jL, cr, jM, a6, dJ, dK, jN, jO, jP, dL, I, jQ, jR, cs, ct int32
	var dM, dN, dO, dP, dQ, a7, aR, dR, dS, i, dT, dU, dV, dW, dX, jS int32
	var cu, jT, a8, dY, dZ, d0, jU, jV, jW, cv, jX, a9, cw, d1, jY, d2 int32
	var jZ, d3, j0, j1, cx, d4, d5, g, j2, d6, j3, d7, j4, j5, e, d8 int32
	var j6, j7, j8, j9, d9, ea, eb, ec, ka, ed, kb, cy, kc, ba, ee, ef int32
	var kd, ke, kf, eg, J, kg, eh, kh, ei, ki, kj, w, ej, ek, el, kk int32
	var em, kl, en, km, kn, aS, ko, kp, cz, cA, eo, ep, eq, er, es, bb int32
	var aT, et, j, eu, ev, ew, ex, ey, ez, eA, eB, eC, kq, cB, kr, bc int32
	var eD, eE, ks, kt, ku, eF, K, kv, eG, kw, eH, kx, ky, l, eI, eJ int32
	var L, cC, eK, kz, eL, kA, eM, kB, kC, s, cD, cE, kD, kE, eN, eO int32
	var eP, kF, bZ, cF, eQ, am, x, eR, eS, eT, eU, kG, eV, kH, kI, cG int32
	var eW, eX, cH, kJ, eY, eZ, n, e0, e1, e2, e3, e4, kK, kL, e5, e6 int32
	var b0, e7, kM, e8, cI, e9, fa, bd, kN, kO, kP, kQ, cJ, fb, fc, fd int32
	var kR, kS, kT, b1, fe, cK, ff, fg, cL, fh, be, bf, fi, fj, t, fk int32
	var fl, kU, cM, aD, bg, fm, kV, kW, fn, fo, fp, fq, fr, bh, bi, fs int32
	var ft, kX, cN, kY, bj, fu, fv, kZ, k0, k1, fw, N, k2, fx, k3, fy int32
	var k4, k5, p, fz, fA, O, fB, k6, fC, k7, fD, k8, k9, u, b2, la int32
	var lb, fE, fF, fG, lc, b3, cO, fH, an, P, fI, fJ, fK, fL, fM, ld int32
	var fN, le, lf, cP, fO, fP, aU, lg, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, cQ, aE, f2, f3, f4, f5, f6, lh, cR, li, bk, f7 int32
	var f8, lj, lk, ll, f9, Q, lm, ga, ln, gb, lo, lp, R, cS, gc, gd int32
	var lq, lr, cT, cU, ge, gf, gg, gh, gi, bl, aV, gj, k, gk, gl, gm int32
	var gn, gp, gq, gr, gs, ls, cV, lt, bm, gt, gu, lu, lv, lw, gv, S int32
	var lx, gw, ly, gx, lz, lA, o, gy, gz, T, gA, gB, gC, b4, gD, lB int32
	var gE, lC, gF, lD, lE, v, cW, cX, lF, lG, gG, gH, gI, gJ, lH, b5 int32
	var cY, gK, ao, y, gL, gM, gN, gO, lI, gP, lJ, lK, cZ, gQ, gR, b6 int32
	var lL, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var h, f, lM, g7, lN, g8, lO, lP, c, g9, ha, lQ, c0, lR, bn, hb int32
	var hc, lS, lT, lU, hd, aW, he, hf, hg, hh, b7, hi, lV, c1, lW, bo int32
	var hj, hk, lX, lY, lZ, hl, U, l4, hm, l5, hn, l6, l7, aF, ho, hp int32
	var l8, aG, hq, l9, ma, hr, hs, ht, hu, hv, hw, hx, hy, mb, c2, mc int32
	var bp, hz, hA, md, me, mf, hB, V, mg, hC, mh, hD, mi, mj, aH, hE int32
	var hF, hG, mk, aI, hH, ml, mm, aX, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, mn, hR, mo, hS, mp, mq, hT, d, mr, hU, ms, hV, mt, mu, hW int32
	var mv, hX, mw, hY, mx, my, aY, c3, hZ, h0, mz, mA, h1, mB, h2, h3 int32
	var h4, h5, W, mC, h6, mD, h7, mE, mF, h8, h9, ia, ib, mG, mH, mI int32
	var mJ, ic, id, ie, mK, ig, mL, ih, mM, mN, mO, mP, ii, ij, ik, il int32
	var im, in, mQ, io, ip, mR, mS, mT, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, mU, mV, mW, bq, br, bs, bt, bu, dd, de, df, dg, dh, di, dj int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, bv, z, A, B, C, D, E int32
	var F, G, iz, iA, bw, bx, by, bz, bA, bB, bC, dk, X, Y, Z, aa int32
	var ab, ac, ad, ae, iB, iC, aZ, a0, a1, a2, a3, a4, a5, ap, aq, ar int32
	var as, at, au, av, iD, iE, bD, bE, bF, bG, bH, bI, iF, iG, iH, dl int32
	var aw, ax, ay, az, aA, aB, iI, iJ, b8, b9, ca, cb, cc, iK, dm, dn int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, aJ, aK, aL, aM, aN, aO, af, ag int32
	var ah, ai, aj, ak, al, iT, iU, iV, iW, iX, iY, iZ, bJ, bK, bL, bM int32
	var bN, bO, bP, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, aP int32
	var aC, jc, jd, cd, je, jf, ce, jg, jh, cf, ji, jj, cg, jk, jl, ch int32
	var jm, jn, bQ int32
	var jo, mX, mY, mZ int64
	_, _, _, _, _, _, _ = jz, jC, jF, jK, kQ, kT, mT
	do = 0
	jp = m.G0
	b = jp - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jo
	ci = m.G1
	mX = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mZ
	if l3 == do {
		goto S
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj < 0 {
		goto e
	}
	if cj == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS + 46796
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS + 27635
	jA = m.G15
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, bS+124861, b+16)
	a = m.M
i:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
p:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bW == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bX == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bY == 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
s:
	dF = m.G1
	Fn5410(m, dF+46769, 661, dF+2478)
	a = m.M
	bQ = 0
j:
	m.G0 = b + 208
	return bQ
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dG + 1
bB:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = *(*int32)(unsafe.Add(a, uint32(b)+180))
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dI = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[70])))
	cr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[100])))
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jL, cr, jM)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		I = a6
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dJ + 1
	I = a6
W:
	jQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jR = m.G12
	if jQ == jR {
		goto bD
	}
	dQ = b + 148
	a7 = I
	aR = 0
	dR = -2147483648
bE:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	i = Fn5407(m, a7, dQ, dR)
	a = m.M
	if aR == dS {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	dV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dV {
		goto X
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dW
	if dW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if i == 0 {
		goto u
	}
	dX = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[70])))
	cu = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[101])))
	jT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cu, jT)
	a = m.M
	if a8 == 0 {
		goto bF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dY < 1073741824 {
		goto bG
	}
	if q == a8 {
		goto v
	}
	g = q
w:
	j2 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[102])))
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if d7 == 0 {
		goto bH
	}
	j4 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, r, d6)
	a = m.M
	e = j4
bI:
	d8 = 0
	if e != 0 {
		goto bJ
	}
	dm = 674
	dn = 0
Y:
	iL = 0
	aJ = g
	aK = dm
	aL = iL
	aM = d8
	aN = iL
	aO = dn
c:
	af = aJ
	ag = aK
	ah = aL
	ai = aM
	aj = aN
	ak = 0
	al = aO
a:
	iT = m.G1
	Fn5410(m, iT+46769, ag, iT+2478)
	a = m.M
	iU = af
	iV = ah
	iW = ai
	iX = aj
	iY = ak
	iZ = al
bK:
	bJ = iU
	bK = 0
	bL = iV
	bM = iW
	bN = iX
	bO = iY
	bP = iZ
bL:
	i0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i0 {
		goto Z
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i1
	if i1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if bP == 0 {
		goto x
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i2 {
		goto x
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i3
	if i3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	if bL == 0 {
		goto y
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i4 {
		goto y
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i5
	if i5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i6 {
		goto z
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i7
	if i7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < i8 {
		goto A
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = i9
	if i9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bO == 0 {
		aP = bJ
		aC = bK
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ja {
		aP = bJ
		aC = bK
		goto k
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jb
	if jb != 0 {
		aP = bJ
		aC = bK
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aP = bJ
	aC = bK
k:
	jc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jc {
		goto aa
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jd
	if jd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == 0 {
		goto B
	}
	je = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < je {
		goto B
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jf
	if jf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
B:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ce == 0 {
		goto C
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jg {
		goto C
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jh
	if jh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
C:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == 0 {
		goto D
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ji {
		goto D
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jj
	if jj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
D:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cg == 0 {
		goto E
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jk {
		goto E
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jl
	if jl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
E:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == 0 {
		bQ = aC
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jm {
		bQ = aC
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jn
	if jn != 0 {
		bQ = aC
		goto j
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bQ = aC
	goto j
e:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dw
	if dw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto i
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aQ != 0 {
		goto bA
	}
	du = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du + 46796
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jH
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, du+109862, b+48)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT + 46796
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT + 27635
	jD = m.G15
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_Format(m, jE, bT+124861, b+112)
	a = m.M
	goto e
S:
	if l2 != 3 {
		goto bz
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp + 46796
	jw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	jx = m.G15
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cp+109862, b)
	a = m.M
	goto e
T:
	jr = m.G1
	js = Fn5520(m, l3, l1+l2<<2, b+144, b+176, l2, cj, jr+46796)
	a = m.M
	if js < 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ds != 0 {
		q = ds
		goto bM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dt {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dt + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	q = bR
bM:
	if 3 <= uint32(l2) {
		goto l
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if jt != 0 {
		goto bO
	}
	cq = l2
	goto F
U:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dr {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dr + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	goto T
V:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dq + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	goto U
by:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dp {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dp + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ck
	goto V
bO:
	cn = l2 + 1
	if cn == 3 {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b+176+cn<<2)))
	if ju == 0 {
		cq = cn
		goto F
	}
	co = l2 + 2
	if co == 3 {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+176+co<<2)))
	if jv != 0 {
		goto l
	}
	cq = co
	goto F
ab:
	iS = 0
	aJ = iO
	aK = iP
	aL = iQ
	aM = iS
	aN = iS
	aO = iR
	goto c
ac:
	iN = 0
	iO = q
	iP = iM
	iQ = iN
	iR = iN
	goto ab
ad:
	iM = 671
	goto ac
ae:
	ka = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[70])))
	if ec == 0 {
		goto bS
	}
	kb = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[103])))
	kc = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ed, cy, kc)
	a = m.M
	if ba == 0 {
		goto bT
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ee {
		J = ba
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee + 1
	J = ba
af:
	kg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[104])))
	kh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if ei == 0 {
		goto bU
	}
	ki = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, J, eh)
	a = m.M
	w = ki
bV:
	if w != 0 {
		goto bW
	}
	ej = 0
	fT = ej
	fU = J
	fV = ej
	fW = 676
bX:
	fX = fT
	fY = fU
	fZ = fV
	f0 = 0
	f1 = fW
bY:
	cQ = 0
	X = fX
	Y = fY
	Z = fZ
	aa = cQ
	ab = cQ
	ac = cQ
	ad = f0
	ae = f1
d:
	iB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iB {
		aZ = X
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto m
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iC
	if iC != 0 {
		aZ = X
		a0 = Z
		a1 = aa
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = ae
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aZ = X
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
m:
	if aZ == 0 {
		bD = a0
		bE = a1
		bF = a2
		bG = a3
		bH = a4
		bI = a5
		goto G
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
	at = a3
	au = a4
	av = a5
f:
	iD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iD {
		bD = aq
		bE = ar
		bF = as
		bG = at
		bH = au
		bI = av
		goto G
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iE
	if iE != 0 {
		bD = aq
		bE = ar
		bF = as
		bG = at
		bH = au
		bI = av
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bD = aq
	bE = ar
	bF = as
	bG = at
	bH = au
	bI = av
G:
	if bD == 0 {
		b8 = bE
		b9 = bF
		ca = bG
		cb = bH
		cc = bI
		goto H
	}
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
g:
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		b8 = ax
		b9 = ay
		ca = az
		cb = aA
		cc = aB
		goto H
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		b8 = ax
		b9 = ay
		ca = az
		cb = aA
		cc = aB
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	b8 = ax
	b9 = ay
	ca = az
	cb = aA
	cc = aB
H:
	iK = m.G1
	Fn5410(m, iK+46769, cc, iK+2478)
	a = m.M
	iU = g
	iV = b8
	iW = b9
	iX = ca
	iY = cb
	iZ = e
	goto bK
u:
	eb = m.G1
	Fn5410(m, eb+46769, 669, eb+2478)
	a = m.M
	aP = q
	aC = 0
	goto k
bC:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bZ
	}
	jN = m.G22
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, dK, jO)
	a = m.M
	if jP == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dL = Fn5413(m, cr)
	a = m.M
	if dL == 0 {
		goto u
	}
	I = dL
	goto W
bD:
	cs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dM {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dM + 1
b0:
	dN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dN + 1
b1:
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto ag
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	dQ = b + 144
	a7 = cs
	aR = ct
	dR = 1
	goto bE
v:
	jY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[105])))
	jZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if d3 == 0 {
		goto b2
	}
	j0 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, r, d2)
	a = m.M
	cx = j0
b3:
	if cx != 0 {
		goto b4
	}
	iM = 672
	goto ac
ah:
	if 1073741823 < cw {
		goto ai
	}
	d1 = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	if q == a9 {
		goto v
	}
	g = q
	goto w
bF:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto b5
	}
	jU = m.G22
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, d0, jV)
	a = m.M
	if jW == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	cv = Fn5413(m, cu)
	a = m.M
	if cv == 0 {
		goto ad
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cv)))
	a9 = cv
	cw = jX
	goto ah
bG:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dZ
	a9 = a8
	cw = dZ
	goto ah
ai:
	if q != a9 {
		g = q
		goto w
	}
	goto v
b2:
	j1 = m.Env.PyObject_GetAttr(m, r, d2)
	a = m.M
	cx = j1
	goto b3
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	g = cx
	goto w
bH:
	j5 = m.Env.PyObject_GetAttr(m, r, d6)
	a = m.M
	e = j5
	goto bI
bJ:
	j6 = m.G18
	if aQ == j6 {
		goto ak
	}
	j7 = m.G17
	if aQ == j7 {
		goto ak
	}
	j8 = m.G5
	if aQ != j8 {
		goto b6
	}
ak:
	j9 = m.G18
	ec = base.B2i32(aQ == j9)
	goto ae
b6:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if d9 <= ea {
		ec = ea
		goto ae
	}
	iO = g
	iP = 675
	iQ = d9
	iR = e
	goto ab
al:
	dm = 676
	dn = e
	goto Y
am:
	dl = 0
	aw = iF
	ax = dl
	ay = dl
	az = dl
	aA = iG
	aB = iH
	goto g
an:
	aJ = g
	aK = 677
	aL = j
	aM = 0
	aN = eA
	aO = e
	goto c
n:
	dk = 0
	if bx == dk {
		aZ = bw
		a0 = by
		a1 = bz
		a2 = dk
		a3 = bA
		a4 = bB
		a5 = bC
		goto m
	}
	X = bw
	Y = bx
	Z = by
	aa = bz
	ab = dk
	ac = bA
	ad = bB
	ae = bC
	goto d
b:
	iz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iz {
		bw = z
		bx = A
		by = B
		bz = D
		bA = E
		bB = F
		bC = G
		goto n
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iA
	if iA != 0 {
		bw = z
		bx = A
		by = B
		bz = D
		bA = E
		bB = F
		bC = G
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bw = z
	bx = A
	by = B
	bz = D
	bA = E
	bB = F
	bC = G
	goto n
ao:
	bv = 0
	z = bv
	A = bv
	B = bv
	C = iw
	D = ix
	E = bv
	F = bv
	G = iy
	goto b
ap:
	iv = 0
	z = iv
	A = ir
	B = is
	C = it
	D = j
	E = iu
	F = iv
	G = 677
	goto b
I:
	iq = 0
	z = de
	A = iq
	B = df
	C = dg
	D = dh
	E = di
	F = iq
	G = dj
	goto b
h:
	dd = 0
	X = bq
	Y = br
	Z = bs
	aa = bt
	ab = dd
	ac = dd
	ad = dd
	ae = bu
	goto d
J:
	mU = m.G1
	mV = m.G20
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	m.Env.PyErr_SetString(m, mW, mU+51519)
	a = m.M
	bq = c8
	br = c9
	bs = da
	bt = db
	bu = dc
	goto h
K:
	c7 = 0
	ap = n
	aq = c7
	ar = j
	as = c7
	at = c5
	au = c7
	av = c6
	goto f
aq:
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	mQ = Fn5534(m)
	a = m.M
	if mQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = il
	io = m.G1
	if aD != 0 {
		goto b8
	}
	ip = 27635
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = io + ip
	mR = m.G9
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_Format(m, mS, io+53039, b+96)
	a = m.M
b7:
	c4 = 0
	bw = c4
	bx = aD
	by = c4
	bz = j
	bA = 0
	bB = c4
	bC = 677
	goto n
as:
	lM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[106])))
	lN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if g8 == 0 {
		goto ca
	}
	lO = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, r, g7)
	a = m.M
	c = lO
cb:
	if c != 0 {
		goto cc
	}
	aJ = g
	aK = 695
	aL = h
	aM = d8
	aN = f
	aO = e
	goto c
L:
	h = bh
	f = bi
	goto as
at:
	dm = 684
	dn = e
	goto Y
au:
	aJ = g
	aK = g5
	aL = aE
	aM = 0
	aN = g6
	aO = e
	goto c
av:
	g5 = 688
	g6 = 0
	goto au
aw:
	aJ = g
	aK = 689
	aL = k
	aM = 0
	aN = gp
	aO = e
	goto c
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gD + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = k
	lB = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[107])))
	lC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gF == 0 {
		goto cf
	}
	lD = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, H, gE)
	a = m.M
	v = lD
cg:
	cW = 0
	if v != 0 {
		goto ch
	}
	cX = 0
	z = o
	A = cX
	B = cX
	C = T
	D = k
	E = cW
	F = cX
	G = 691
	goto b
ax:
	b4 = 0
	ap = gA
	aq = b4
	ar = gB
	as = b4
	at = b4
	au = b4
	av = gC
	goto f
ay:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f2 {
		goto az
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f3
	if f3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto aA
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	f6 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[70])))
	cR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[103])))
	li = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cR, li)
	a = m.M
	if bk == 0 {
		goto ci
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f7 {
		Q = bk
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = f7 + 1
	Q = bk
aB:
	lm = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[104])))
	ln = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gb == 0 {
		goto cj
	}
	lo = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, Q, ga)
	a = m.M
	R = lo
ck:
	if R != 0 {
		goto cl
	}
	cS = 0
	aw = Q
	ax = aE
	ay = cS
	az = cS
	aA = cS
	aB = 688
	goto g
bS:
	kX = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[108])))
	kY = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, ed, cN, kY)
	a = m.M
	if bj == 0 {
		goto cm
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		N = bj
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fu + 1
	N = bj
aC:
	k2 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[109])))
	k3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fy == 0 {
		goto cn
	}
	k4 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, N, fx)
	a = m.M
	p = k4
co:
	if p != 0 {
		goto cp
	}
	gA = N
	gB = 0
	gC = 684
	goto ax
bT:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cq
	}
	kd = m.G22
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, ef, ke)
	a = m.M
	if kf == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	eg = Fn5413(m, cy)
	a = m.M
	if eg == 0 {
		goto al
	}
	J = eg
	goto af
bU:
	kj = m.Env.PyObject_GetAttr(m, J, eh)
	a = m.M
	w = kj
	goto bV
bW:
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aD
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aD:
	kk = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[105])))
	kl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	en = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if en == 0 {
		goto cr
	}
	km = m.T0[en].(func(*base.Module, int32, int32) int32)(m, r, em)
	a = m.M
	aS = km
cs:
	if aS != 0 {
		goto ct
	}
	iF = w
	iG = 0
	iH = 676
	goto am
cr:
	kn = m.Env.PyObject_GetAttr(m, r, em)
	a = m.M
	aS = kn
	goto cs
ct:
	ko = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kp = m.G12
	if ko == kp {
		goto cu
	}
	es = b + 148
	bb = w
	aT = 0
	et = -2147483646
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	j = Fn5407(m, bb, es, et)
	a = m.M
	if aT == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		goto aE
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex
	if ex != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aE:
	ey = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aF:
	eA = 0
	if j != 0 {
		goto cw
	}
	eB = 0
	aJ = g
	aK = 676
	aL = eB
	aM = eB
	aN = eA
	aO = e
	goto c
cu:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eo + 1
cx:
	ep = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ep {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ep + 1
cy:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto aG
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	es = b + 144
	bb = cz
	aT = cA
	et = 3
	goto cv
cw:
	eC = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[70])))
	cB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[108])))
	kr = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, kq, cB, kr)
	a = m.M
	if bc == 0 {
		goto cz
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		K = bc
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eD + 1
	K = bc
aH:
	kv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[110])))
	kw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eH == 0 {
		goto cA
	}
	kx = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, K, eG)
	a = m.M
	l = kx
cB:
	if l != 0 {
		goto cC
	}
	iw = K
	ix = j
	iy = 677
	goto ao
cz:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cD
	}
	ks = m.G22
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eE, kt)
	a = m.M
	if ku == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eF = Fn5413(m, cB)
	a = m.M
	if eF == 0 {
		goto an
	}
	K = eF
	goto aH
cA:
	ky = m.Env.PyObject_GetAttr(m, K, eG)
	a = m.M
	l = ky
	goto cB
cC:
	eI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	L = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if L == 0 {
		cC = 0
		aw = l
		ax = j
		ay = cC
		az = cC
		aA = cC
		aB = 677
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eK + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	kz = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[107])))
	kA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if eM == 0 {
		goto cF
	}
	kB = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, H, eL)
	a = m.M
	s = kB
cG:
	cD = 0
	if s != 0 {
		goto cH
	}
	cE = 0
	z = cE
	A = cE
	B = l
	C = L
	D = j
	E = cD
	F = cE
	G = 679
	goto b
cF:
	kC = m.Env.PyObject_GetAttr(m, H, eL)
	a = m.M
	s = kC
	goto cG
cH:
	kD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kE = m.G13
	if kD != kE {
		goto cI
	}
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	if eN <= 1073741823 {
		goto cJ
	}
	am = s
N:
	x = m.Env.PyNumber_Add(m, L, am)
	a = m.M
	if x != 0 {
		goto cK
	}
	de = am
	df = l
	dg = L
	dh = j
	di = cD
	dj = 677
	goto I
aJ:
	if 1073741823 < cF {
		am = bZ
		goto N
	}
	eQ = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eQ
	if eQ != 0 {
		am = bZ
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	am = bZ
	goto N
cI:
	eP = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if eP == 0 {
		ir = s
		is = l
		it = L
		iu = cD
		goto ap
	}
	kF = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = eP
	cF = kF
	goto aJ
cJ:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	bZ = s
	cF = eO
	goto aJ
cK:
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto aK
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eT {
		goto aL
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eU
	if eU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	kG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(kG)+64))
	if eV == 0 {
		goto cL
	}
	kH = m.G1
	kI = m.Env.Py_EnterRecursiveCall(m, kH+12782)
	a = m.M
	if kI == 0 {
		goto cM
	}
	bq = 0
	br = x
	bs = l
	bt = j
	bu = 677
	goto h
aM:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto aN
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		goto aO
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kK = m.G13
	if e4 == kK {
		goto cN
	}
	kL = m.G14
	if e4 != kL {
		goto cO
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e5 != 2 {
		bd = e5
		goto aP
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e7 {
		e8 = e6
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = e7 + 1
	kM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e8 = kM
cP:
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e9 <= 1073741823 {
		fg = b0
		cL = cI
		fh = e9
		goto aQ
	}
	be = b0
	bf = cI
aR:
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		bh = be
		bi = bf
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fj
	if fj == 0 {
		fp = be
		fq = bf
		fr = n
		goto aS
	}
	bh = be
	bi = bf
o:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		goto L
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	if ft != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto L
cL:
	eY = 0
	eZ = m.Env.PyObject_Call(m, l, x, eY)
	a = m.M
	if eZ != 0 {
		n = eZ
		goto aM
	}
	bq = eY
	br = x
	bs = l
	bt = j
	bu = 677
	goto h
cM:
	cG = 0
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, l, x, cG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eW != 0 {
		n = eW
		goto aM
	}
	eX = 677
	cH = 0
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ != 0 {
		X = cG
		Y = x
		Z = l
		aa = j
		ab = cH
		ac = cH
		ad = cH
		ae = eX
		goto d
	}
	c8 = cG
	c9 = x
	da = l
	db = j
	dc = eX
	goto J
aS:
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	bh = fp
	bi = fq
	goto o
cQ:
	fk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fk {
		goto aT
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fl
	if fl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	kU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(kU)+112))
	aD = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aD != 0 {
		goto cR
	}
	il = 0
	goto aq
aU:
	c5 = 0
	c6 = 677
	goto K
cO:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cQ
	}
	goto aU
aQ:
	*(*int32)(unsafe.Add(a, uint32(cL))) = fh + 1
	be = fg
	bf = cL
	goto aR
cS:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fe {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fe + 1
cT:
	cK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741824 <= ff {
		be = b1
		bf = cK
		goto aR
	}
	fg = b1
	cL = cK
	fh = ff
	goto aQ
aP:
	if bd < 3 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kN = m.G1
	kO = m.G9
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, kN+124945, b+64)
	a = m.M
	goto aU
cN:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fa == 2 {
		goto cS
	}
	bd = fa
	goto aP
cU:
	cJ = 0
	fb = 677
	if bd < cJ {
		c5 = cJ
		c6 = fb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	fc = m.G1
	if bd == 1 {
		goto cV
	}
	fd = 27635
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc + fd
	kR = m.G9
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, fc+53039, b+80)
	a = m.M
	c5 = cJ
	c6 = fb
	goto K
cV:
	fd = 125320
	goto cW
cR:
	bg = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bg == 0 {
		il = 1
		goto aq
	}
	fm = 0
	kV = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kW = Fn5538(m, kV, 2)
	a = m.M
	if kW < fm {
		ir = aD
		is = bg
		it = t
		iu = fm
		goto ap
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fn {
		bh = aD
		bi = bg
		goto o
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fo
	if fo != 0 {
		bh = aD
		bi = bg
		goto o
	}
	fp = aD
	fq = bg
	fr = t
	goto aS
cm:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cX
	}
	kZ = m.G22
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, fv, k0)
	a = m.M
	if k1 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fw = Fn5413(m, cN)
	a = m.M
	if fw == 0 {
		goto at
	}
	N = fw
	goto aC
cn:
	k5 = m.Env.PyObject_GetAttr(m, N, fx)
	a = m.M
	p = k5
	goto co
cp:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto aV
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fA
	if fA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	O = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if O == 0 {
		iF = p
		iG = 0
		iH = 684
		goto am
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fB + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g
	k6 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[107])))
	k7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fD == 0 {
		goto cZ
	}
	k8 = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, H, fC)
	a = m.M
	u = k8
c0:
	if u != 0 {
		goto c1
	}
	b2 = 0
	ap = O
	aq = p
	ar = b2
	as = b2
	at = b2
	au = b2
	av = 686
	goto f
cZ:
	k9 = m.Env.PyObject_GetAttr(m, H, fC)
	a = m.M
	u = k9
	goto c0
c1:
	la = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lb = m.G13
	if la != lb {
		goto c2
	}
	fE = *(*int32)(unsafe.Add(a, uint32(u)))
	if fE <= 1073741823 {
		goto c3
	}
	an = u
O:
	P = m.Env.PyNumber_Add(m, O, an)
	a = m.M
	if P != 0 {
		goto c4
	}
	fI = 0
	de = O
	df = p
	dg = an
	dh = fI
	di = fI
	dj = 684
	goto I
aW:
	if 1073741823 < cO {
		an = b3
		goto O
	}
	fH = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		an = b3
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	an = b3
	goto O
c2:
	fG = m.Env.PySequence_Tuple(m, u)
	a = m.M
	if fG != 0 {
		goto c5
	}
	fX = O
	fY = u
	fZ = p
	f0 = 0
	f1 = 684
	goto bY
c3:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fF
	b3 = u
	cO = fF
	goto aW
c5:
	lc = *(*int32)(unsafe.Add(a, uint32(u)))
	b3 = fG
	cO = lc
	goto aW
c4:
	fJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fJ {
		goto aX
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fK
	if fK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	ld = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ld)+64))
	if fN == 0 {
		goto c6
	}
	le = m.G1
	lf = m.Env.Py_EnterRecursiveCall(m, le+12782)
	a = m.M
	if lf == 0 {
		goto c7
	}
	fS = 0
c8:
	fT = fS
	fU = P
	fV = p
	fW = 684
	goto bX
c6:
	fQ = 0
	fR = m.Env.PyObject_Call(m, p, P, fQ)
	a = m.M
	if fR != 0 {
		aE = fR
		goto ay
	}
	fS = fQ
	goto c8
c7:
	cP = 0
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, p, P, cP)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fO != 0 {
		aE = fO
		goto ay
	}
	fP = 684
	aU = 0
	lg = m.Env.PyErr_Occurred(m)
	a = m.M
	if lg == aU {
		c8 = cP
		c9 = P
		da = p
		db = aU
		dc = fP
		goto J
	}
	X = cP
	Y = P
	Z = p
	aa = aU
	ab = aU
	ac = aU
	ad = aU
	ae = fP
	goto d
ci:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto c9
	}
	lj = m.G22
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, f8, lk)
	a = m.M
	if ll == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	f9 = Fn5413(m, cR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	Q = f9
	goto aB
cj:
	lp = m.Env.PyObject_GetAttr(m, Q, ga)
	a = m.M
	R = lp
	goto ck
cl:
	gc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gc {
		goto aZ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gd
	if gd != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aZ:
	lq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lr = m.G12
	if lq == lr {
		goto da
	}
	gi = b + 148
	bl = R
	aV = 0
	gj = -2147483646
db:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	k = Fn5407(m, bl, gi, gj)
	a = m.M
	if aV == 0 {
		goto P
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gk {
		goto P
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gl
	if gl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	gm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gm {
		goto a0
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gn
	if gn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a0:
	gp = 0
	if k != 0 {
		goto dc
	}
	g5 = 688
	g6 = gp
	goto au
da:
	cT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ge {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ge + 1
dd:
	gf = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a1:
	gi = b + 144
	bl = cT
	aV = cU
	gj = 3
	goto db
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	gs = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[70])))
	cV = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[108])))
	lt = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ls, cV, lt)
	a = m.M
	if bm == 0 {
		goto df
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gt {
		S = bm
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gt + 1
	S = bm
a3:
	lx = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[109])))
	ly = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gx == 0 {
		goto dg
	}
	lz = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, S, gw)
	a = m.M
	o = lz
dh:
	if o != 0 {
		goto di
	}
	iw = S
	ix = k
	iy = 689
	goto ao
df:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dj
	}
	lu = m.G22
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_GivenExceptionMatches(m, gu, lv)
	a = m.M
	if lw == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gv = Fn5413(m, cV)
	a = m.M
	if gv == 0 {
		goto aw
	}
	S = gv
	goto a3
dg:
	lA = m.Env.PyObject_GetAttr(m, S, gw)
	a = m.M
	o = lA
	goto dh
di:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto a4
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	T = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto cd
	}
	gA = o
	gB = k
	gC = 689
	goto ax
cf:
	lE = m.Env.PyObject_GetAttr(m, H, gE)
	a = m.M
	v = lE
	goto cg
ch:
	lF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lG = m.G13
	if lF != lG {
		goto dk
	}
	gG = *(*int32)(unsafe.Add(a, uint32(v)))
	if gG <= 1073741823 {
		goto dl
	}
	ao = v
Q:
	y = m.Env.PyNumber_Add(m, T, ao)
	a = m.M
	if y != 0 {
		goto dm
	}
	de = o
	df = ao
	dg = T
	dh = k
	di = cW
	dj = 689
	goto I
a5:
	if 1073741823 < cY {
		ao = b5
		goto Q
	}
	gK = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		ao = b5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ao = b5
	goto Q
dk:
	gI = m.Env.PySequence_Tuple(m, v)
	a = m.M
	if gI != 0 {
		goto dn
	}
	gJ = 0
	z = o
	A = v
	B = gJ
	C = T
	D = k
	E = cW
	F = gJ
	G = 689
	goto b
dl:
	gH = gG + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = gH
	b5 = v
	cY = gH
	goto a5
dn:
	lH = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = gI
	cY = lH
	goto a5
dm:
	gL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gL {
		goto a6
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gM
	if gM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gN {
		goto a7
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gO
	if gO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	lI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(lI)+64))
	if gP == 0 {
		goto do
	}
	lJ = m.G1
	lK = m.Env.Py_EnterRecursiveCall(m, lJ+12782)
	a = m.M
	if lK == 0 {
		goto dp
	}
	bq = o
	br = y
	bs = 0
	bt = k
	bu = 689
	goto h
a8:
	gV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gV {
		goto a9
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gW
	if gW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		goto ba
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	gZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gZ {
		goto bb
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g0
	if g0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	g1 = m.G18
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < g2 {
		g4 = g1
		goto dq
	}
	g3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(g3))) = g2 + 1
	g4 = g3
dq:
	h = gU
	f = g4
	goto as
do:
	gS = 0
	gT = m.Env.PyObject_Call(m, o, y, gS)
	a = m.M
	if gT != 0 {
		gU = gT
		goto a8
	}
	bq = o
	br = y
	bs = gS
	bt = k
	bu = 689
	goto h
dp:
	cZ = 0
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, o, y, cZ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gQ != 0 {
		gU = gQ
		goto a8
	}
	gR = 689
	b6 = 0
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL == b6 {
		c8 = o
		c9 = y
		da = cZ
		db = k
		dc = gR
		goto J
	}
	X = o
	Y = y
	Z = cZ
	aa = k
	ab = b6
	ac = b6
	ad = b6
	ae = gR
	goto d
ca:
	lP = m.Env.PyObject_GetAttr(m, r, g7)
	a = m.M
	c = lP
	goto cb
cc:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
dr:
	ha = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[70])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[101])))
	lR = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c0, lR)
	a = m.M
	if bn == 0 {
		goto ds
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hb {
		aW = bn
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hb + 1
	aW = bn
bc:
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bd:
	hg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != aW {
		goto dt
	}
	if 1073741823 < b7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
du:
	hi = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[70])))
	c1 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	lW = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lV, c1, lW)
	a = m.M
	if bo == 0 {
		goto dv
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hj {
		U = bo
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hj + 1
	U = bo
bf:
	l4 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[112])))
	l5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if hn == 0 {
		goto dw
	}
	l6 = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, U, hm)
	a = m.M
	aF = l6
dx:
	if aF != 0 {
		goto dy
	}
	ap = U
	aq = i
	ar = h
	as = 0
	at = f
	au = c
	av = 696
	goto f
bg:
	aw = c
	ax = h
	ay = 0
	az = f
	aA = c
	aB = 695
	goto g
ds:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto dz
	}
	lS = m.G22
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hc, lT)
	a = m.M
	if lU == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	hd = Fn5413(m, c0)
	a = m.M
	if hd == 0 {
		goto bg
	}
	aW = hd
	goto bc
bh:
	aw = i
	ax = h
	ay = 0
	az = f
	aA = c
	aB = 696
	goto g
bi:
	ik = 0
	ap = i
	aq = ik
	ar = h
	as = ik
	at = f
	au = c
	av = 698
	goto f
bj:
	if ie != 0 {
		goto bk
	}
	mK = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[113])))
	mL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(mL)+76))
	if ih == 0 {
		goto dA
	}
	mM = m.G17
	mN = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, d, ig, mM)
	a = m.M
	ii = mN
dB:
	if 0 <= ii {
		goto bk
	}
	af = g
	ag = 704
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
dC:
	id = 0
	z = id
	A = id
	B = i
	C = aF
	D = h
	E = f
	F = c
	G = 696
	goto b
bl:
	mr = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[105])))
	ms = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(ms)+76))
	if hV == 0 {
		goto dD
	}
	mt = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, d, hU, h)
	a = m.M
	hW = mt
dE:
	if 0 <= hW {
		goto dF
	}
	af = g
	ag = 700
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
dt:
	if 1073741823 < b7 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
dG:
	hy = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[70])))
	c2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[111])))
	mc = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mb, c2, mc)
	a = m.M
	if bp == 0 {
		goto dH
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hz {
		V = bp
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hz + 1
	V = bp
bm:
	mg = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[112])))
	mh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if hD == 0 {
		goto dI
	}
	mi = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, V, hC)
	a = m.M
	aH = mi
dJ:
	if aH != 0 {
		goto dK
	}
	hE = 0
	z = i
	A = hE
	B = hE
	C = V
	D = h
	E = f
	F = c
	G = 698
	goto b
dv:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dL
	}
	lX = m.G22
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, hk, lY)
	a = m.M
	if lZ == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hl = Fn5413(m, c1)
	a = m.M
	if hl == 0 {
		goto bh
	}
	U = hl
	goto bf
dw:
	l7 = m.Env.PyObject_GetAttr(m, U, hm)
	a = m.M
	aF = l7
	goto dx
dy:
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto bn
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hp
	if hp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	l8 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[114])))
	if aG == 0 {
		goto dC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = hq + 1
dM:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[115])))
	hr = m.Env.PyObject_VectorcallMethod(m, ma, b+144, int32(-2147483646), aG)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hs {
		goto bo
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ht
	if ht != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bo:
	hu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hu {
		goto bp
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hv
	if hv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bp:
	hw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hw {
		goto bq
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hx
	if hx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bq:
	if hr != 0 {
		d = hr
		goto bl
	}
	af = g
	ag = 696
	ah = h
	ai = 0
	aj = f
	ak = c
	al = e
	goto a
dH:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto dN
	}
	md = m.G22
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, hA, me)
	a = m.M
	if mf == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hB = Fn5413(m, c2)
	a = m.M
	if hB == 0 {
		goto bi
	}
	V = hB
	goto bm
dI:
	mj = m.Env.PyObject_GetAttr(m, V, hC)
	a = m.M
	aH = mj
	goto dJ
dK:
	hF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hF {
		goto br
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hG
	if hG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	mk = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[114])))
	if aI != 0 {
		goto dO
	}
	hP = i
	hQ = aH
dP:
	aZ = hP
	a0 = hQ
	a1 = h
	a2 = 0
	a3 = f
	a4 = c
	a5 = 698
	goto m
dQ:
	mn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[106])))
	mo = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(mo)+76))
	if hS == 0 {
		goto dR
	}
	mp = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, aX, hR, c)
	a = m.M
	hT = mp
dS:
	if 0 <= hT {
		d = aX
		goto bl
	}
	af = g
	ag = 699
	ah = h
	ai = aX
	aj = f
	ak = c
	al = e
	goto a
dO:
	hH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hH + 1
dT:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[116])))
	aX = m.Env.PyObject_VectorcallMethod(m, mm, b+144, int32(-2147483645), aI)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hI {
		goto bs
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hJ
	if hJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bs:
	hK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hK {
		goto bt
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hL
	if hL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bt:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto bu
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bu:
	if aX != 0 {
		goto dQ
	}
	hO = 0
	hP = hO
	hQ = hO
	goto dP
dR:
	mq = m.Env.PyObject_SetAttr(m, aX, hR, c)
	a = m.M
	hT = mq
	goto dS
dD:
	mu = m.Env.PyObject_SetAttr(m, d, hU, h)
	a = m.M
	hW = mu
	goto dE
dF:
	mv = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[102])))
	mw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if hY == 0 {
		goto dU
	}
	mx = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, d, hX)
	a = m.M
	aY = mx
dV:
	c3 = 702
	if aY == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hZ {
		goto bv
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h0
	if h0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bv:
	mz = m.G5
	if aY == mz {
		goto dW
	}
	mA = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[102])))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if h2 == 0 {
		goto dX
	}
	h3 = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, d, h1)
	a = m.M
	if h3 == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	W = h3
R:
	mC = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[102])))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(mD)+76))
	if h7 == 0 {
		goto dY
	}
	mE = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, d, h6, W)
	a = m.M
	h8 = mE
dZ:
	h9 = 0
	if h9 <= h8 {
		goto d0
	}
	X = 0
	Y = W
	Z = h9
	aa = h
	ab = d
	ac = f
	ad = c
	ae = 702
	goto d
dU:
	my = m.Env.PyObject_GetAttr(m, d, hX)
	a = m.M
	aY = my
	goto dV
dW:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		W = e
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h5 + 1
	W = e
	goto R
dX:
	h4 = m.Env.PyObject_GetAttr(m, d, h1)
	a = m.M
	if h4 == 0 {
		af = g
		ag = c3
		ah = h
		ai = d
		aj = f
		ak = c
		al = e
		goto a
	}
	W = h4
	goto R
dY:
	mF = m.Env.PyObject_SetAttr(m, d, h6, W)
	a = m.M
	h8 = mF
	goto dZ
d0:
	ia = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ia {
		goto bw
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ib
	if ib != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bw:
	mG = m.G18
	if f == mG {
		goto bx
	}
	mH = m.G17
	if f == mH {
		goto bx
	}
	mI = m.G5
	if f != mI {
		goto d1
	}
bx:
	mJ = m.G18
	ie = base.B2i32(f == mJ)
	goto bj
d1:
	ic = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ic {
		ie = ic
		goto bj
	}
	af = g
	ag = 703
	ah = h
	ai = d
	aj = f
	ak = c
	al = e
	goto a
bk:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ij + 1
d2:
	bJ = g
	bK = d
	bL = h
	bM = d
	bN = f
	bO = c
	bP = e
	goto bL
dA:
	mO = m.G17
	mP = m.Env.PyObject_SetAttr(m, d, ig, mO)
	a = m.M
	ii = mP
	goto dB
b8:
	ip = 125320
	goto b9
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, i4, b, i5, cO, cP, dP, i6, i7, ao, b1, i8, i9, ja, b2, dQ int32
	var f, jb, bn, jc, A, dR, b3, jd, je, jf, dS, dT, cQ, jg, jh, ji int32
	var jj, dU, B, jk, jl, jm, jn, jo, cR, dV, dW, dX, dY, dZ, d0, jp int32
	var jq, jr, js, d1, b4, jt, ju, jv, d2, C, jw, d3, cS, b5, jx, jy int32
	var jz, d4, L, d5, jA, jB, d6, jC, jD, cT, d7, d8, d9, ea, bo, eb int32
	var ec, ed, ee, ef, jE, jF, bp, eg, eh, b6, ei, ej, bq, jG, jH, e int32
	var cU, jI, jJ, ek, jK, a3, el, jL, jM, c, br, em, en, N, eo, jN int32
	var jO, jP, cV, jQ, ep, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, bs, D, cW, j3, eq, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, b7, E, kf, kg, er, kh, ki, es, et, eu, ev, ew, d, b8, ex int32
	var ey, ez, eA, eB, kj, cX, kk, bt, eC, eD, kl, km, kn, eE, ap, cY int32
	var eF, eG, eH, ko, eI, kp, cZ, kq, bu, eJ, eK, kr, ks, kt, eL, F int32
	var eM, ku, kv, kw, kx, l, eN, eO, eP, c0, ky, eQ, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, b9, kK, c1, kL, bv, eR, eS, kM, kN int32
	var kO, eT, aq, eU, eV, eW, eX, eY, eZ, kP, c2, kQ, bw, e0, e1, kR int32
	var kS, kT, e2, G, e3, kU, kV, kW, kX, a4, e4, e5, kY, kZ, bx, by int32
	var e6, e7, c3, c4, e8, e9, ar, O, ca, cb, fa, fb, fc, fd, fe, ff int32
	var fg, c5, fh, k0, c6, k1, bz, fi, fj, k2, k3, k4, fk, as, cc, fl int32
	var fm, fn, fo, k5, c7, k6, bA, fp, fq, k7, k8, k9, fr, H, fs, la int32
	var lb, lc, ld, g, ft, fu, fv, c8, le, fw, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, cd, lq, lr, ce, ls, lt, lu, cf, fx, lv, lw int32
	var lx, fy, ly, v, c9, da, lz, lA, a5, db, o, fz, fA, dc, lB, fB int32
	var fC, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, cg, fD, lN, dd int32
	var ch, fE, x, fF, lO, lP, lQ, fG, bB, fH, fI, lR, lS, de, df, fJ int32
	var fK, fL, fM, dg, fN, bC, fO, bD, fP, fQ, fR, fS, ci, bE, fT, fU int32
	var fV, fW, fX, lT, lU, a6, fY, fZ, f0, f1, cj, f2, lV, lW, lX, f3 int32
	var lY, I, f4, lZ, l4, l5, f5, bF, f6, l6, l7, dh, di, f7, f8, f9 int32
	var ga, bG, gb, dj, gc, bH, gd, ge, gf, gg, ck, bI, gh, gi, l8, l9 int32
	var P, ma, gj, mb, gk, mc, md, at, gl, gm, gn, gp, me, mf, mg, Q int32
	var gq, gr, gs, mh, gt, mi, gu, mj, mk, n, gv, gw, bJ, gx, gy, gz int32
	var gA, gB, ml, mm, mn, mo, gC, cl, mp, mq, mr, gD, J, ms, gE, dk int32
	var cm, mt, mu, mv, gF, R, gG, mw, mx, gH, my, mz, dl, gI, gJ, gK int32
	var gL, bK, gM, gN, gO, gP, bL, mA, mB, bM, gQ, gR, cn, gS, gT, gU int32
	var w, gV, mC, dm, mD, bN, gW, gX, mE, mF, mG, gY, au, p, gZ, g0 int32
	var dn, mH, g1, g2, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, co int32
	var mT, do, cp, g3, y, cq, mU, mV, mW, mX, g4, cr, mY, mZ, m0, g5 int32
	var dp, dq, dr, g6, av, g7, g8, g9, ha, hb, m1, ds, m2, bO, hc, hd int32
	var m3, m4, m5, he, aw, hf, m6, ax, hg, m7, m8, cs, hh, hi, hj, hk int32
	var hl, hm, hn, ho, dt, hp, hq, hr, hs, ht, hu, m9, na, bP, bQ, hv int32
	var hw, du, dv, hx, hy, ct, ay, bR, cu, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, K, dw, nb, nc, nd, hI, ne, nf, hJ, hK, hL, hM, hN, az int32
	var hO, hP, hQ, ng, dx, nh, bS, hR, hS, ni, nj, nk, hT, aA, hU, nl int32
	var aB, hV, nm, nn, cv, hW, hX, hY, hZ, h0, h1, h2, h3, dy, h4, h5 int32
	var h6, h7, h8, h9, no, np, bT, bU, ia, ib, dz, dA, ic, id, cw, S int32
	var aC, cx, ie, ig, ih, ii, ij, ik, dB, dC, dD, dE, dF, dG, dH, il int32
	var im, in, io, ip, dI, iq, ir, dJ, cy, cz, cA, cB, cC, cD, is, a7 int32
	var a8, a9, ba, bb, bc, bd, be, it, iu, T, U, V, W, X, Y, Z int32
	var aD, aE, aF, aG, aH, aI, aJ, iv, iw, dK, dL, ix, h, i, j, k int32
	var q, r, s, t, u, iy, z, iz, dM, aK, aL, aM, aN, aO, aP, iA int32
	var iB, iC, bf, iD, iE, iF, iG, iH, iI, iJ, iK, iL, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, cE, cF, cG, cH, cI, cJ, cK, cL, iM, iN, bg, bh int32
	var bi, bj, bk, bl, bm, aa, ab, ac, ad, ae, af, ag, iO, iP, bV, bW int32
	var bX, cM, bY, bZ, iQ, dN, ah, ai, aj, ak, al, am, iR, iS, aY, aZ int32
	var a0, a1, a2, iT, iU, iV, iW, iX, iY, iZ, i0, an, cN, i1, i2, i3 int32
	var b0 int32
	var nq int64
	_, _, _, _, _, _, _, _ = ja, jf, jr, jP, lx, lX, mg, mn
	dO = 0
	i4 = m.G0
	b = i4 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dO
	i5 = m.G1
	nq = *(*int64)(unsafe.Add(a, uint32(i5)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nq
	if l3 == dO {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO < 0 {
		goto d
	}
	if cO == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto bj
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3 + 41807
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3 + 125320
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, b3+124861, b+96)
	a = m.M
d:
	i3 = m.G1
	Fn7671(m, i3+41769, 265, i3+3134)
	a = m.M
	b0 = 0
l:
	m.G0 = b + 224
	return b0
i:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cN == 0 {
		b0 = an
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i1 {
		b0 = an
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i2
	if i2 != 0 {
		b0 = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	b0 = an
	goto l
m:
	if aZ == 0 {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iT {
		goto q
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iU
	if iU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
q:
	if a1 == 0 {
		goto r
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iV {
		goto r
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iW
	if iW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	if a0 == 0 {
		goto s
	}
	iX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iX {
		goto s
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iY
	if iY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
s:
	if a2 == 0 {
		an = aY
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iZ {
		an = aY
		goto i
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i0
	if i0 != 0 {
		an = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	an = aY
	goto i
e:
	iR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iR {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iS
	if iS != 0 {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = am
	goto m
n:
	iQ = m.G1
	Fn7671(m, iQ+41769, cM, iQ+3134)
	a = m.M
	dN = 0
	if bY == dN {
		aY = dN
		aZ = bV
		a0 = bW
		a1 = bX
		a2 = bZ
		goto m
	}
	ah = dN
	ai = bV
	aj = bW
	ak = bX
	al = bY
	am = bZ
	goto e
f:
	iO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iO {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iP
	if iP != 0 {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bV = ab
	bW = ac
	bX = ad
	cM = ae
	bY = af
	bZ = ag
	goto n
j:
	if bg == 0 {
		bV = bh
		bW = bi
		bX = bj
		cM = bk
		bY = bl
		bZ = bm
		goto n
	}
	aa = bg
	ab = bh
	ac = bi
	ad = bj
	ae = bk
	af = bl
	ag = bm
	goto f
M:
	iM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iM {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iN
	if iN != 0 {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bg = cE
	bh = cF
	bi = cG
	bj = cH
	bk = cI
	bl = cJ
	bm = cL
	goto j
g:
	if aW == 0 {
		bg = aQ
		bh = aR
		bi = aS
		bj = aT
		bk = aU
		bl = aV
		bm = aX
		goto j
	}
	cE = aQ
	cF = aR
	cG = aS
	cH = aT
	cI = aU
	cJ = aV
	cK = aW
	cL = aX
	goto M
N:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	aQ = iD
	aR = iF
	aS = iG
	aT = iH
	aU = iI
	aV = iJ
	aW = iK
	aX = iL
	goto g
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if iA <= 1073741823 {
		goto bl
	}
	iB = 0
	aQ = iB
	aR = aL
	aS = 0
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = iB
	goto g
O:
	dM = 0
	aK = C
	aL = dM
	aM = dM
	aN = d3
	aO = cS
	aP = dM
	goto k
c:
	iz = m.G1
	Fn7671(m, iz+41769, z, iz+3134)
	a = m.M
	an = 0
	goto i
bm:
	bq = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[119])))
	e = Fn7668(m, jH, bq, bq, bq, bq)
	a = m.M
	if e != 0 {
		goto bn
	}
	z = 279
	goto c
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dZ != 0 {
		goto bo
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d0 + 64836
	jp = m.G11
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, d0+62705, b)
	a = m.M
	z = 277
	goto c
t:
	dY = f
	goto P
Q:
	if dX == 0 {
		goto bm
	}
	goto t
o:
	dU = 276
	B = m.Env.PyObject_RichCompare(m, f, bn, int32(2))
	a = m.M
	if B == 0 {
		z = dU
		goto c
	}
	jk = m.G18
	if B == jk {
		goto R
	}
	jl = m.G17
	if B == jl {
		goto R
	}
	jm = m.G5
	if B != jm {
		goto bp
	}
R:
	jn = m.G18
	cR = base.B2i32(B == jn)
bq:
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	if cR < 0 {
		z = dU
		goto c
	}
	dX = cR
	goto Q
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jg = m.G10
	if cQ == jg {
		goto o
	}
	jh = m.G26
	if cQ != jh {
		goto bs
	}
	if f == bn {
		goto t
	}
	goto o
bt:
	if ao == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
u:
	jb = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[118])))
	jc = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bn != jc {
		goto br
	}
	dR = m.G5
	if f != dR {
		goto o
	}
	dY = dR
	goto P
K:
	if l2 != 1 {
		goto bk
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dQ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	f = b2
	goto u
L:
	i6 = m.G1
	i7 = Fn7717(m, l3, l1+l2<<2, b+176, b+156, l2, cO, i6+41807)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i7 < 0 {
		goto bt
	}
	if l2 != 0 {
		f = ao
		goto u
	}
	if ao != 0 {
		f = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1 + 41807
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1 + 125320
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, b1+124861, b+128)
	a = m.M
	goto d
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	goto L
bs:
	ji = m.G27
	if cQ != ji {
		goto o
	}
	if f == bn {
		goto t
	}
	jj = m.Env.PyUnicode_Equal(m, f, bn)
	a = m.M
	dX = base.B2i32(jj != 0)
	goto Q
bp:
	jo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cR = jo
	goto bq
bo:
	js = m.G1
	d1 = 277
	b4 = m.Env.PyObject_Repr(m, dZ)
	a = m.M
	if b4 == 0 {
		z = d1
		goto c
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[120])))
	ju = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jv = m.G27
	if ju == jv {
		C = b4
		goto bw
	}
	d2 = Fn7723(m, b4, jt)
	a = m.M
	if d2 == 0 {
		z = d1
		goto c
	}
	C = d2
bw:
	jw = m.G1
	d3 = 277
	cS = 0
	b5 = m.Env.PyObject_Repr(m, dY)
	a = m.M
	if b5 == cS {
		goto O
	}
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[120])))
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jz = m.G27
	if jy == jz {
		L = b5
		goto bx
	}
	d4 = Fn7723(m, b5, jx)
	a = m.M
	if d4 == 0 {
		goto O
	}
	L = d4
bx:
	d5 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	jC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cT = 25
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d8 = 31
	d9 = 2
	ea = 7
	bo = Fn7724(m, b+176, 4, jC+jD+cT, d7<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d7)>>(uint(d9)%32))&ea|(d6<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d6)>>(uint(d9)%32))&ea))
	a = m.M
	if bo == 0 {
		eb = 0
		aK = C
		aL = eb
		aM = eb
		aN = d3
		aO = cS
		aP = L
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bp = Fn7697(m, jF, b+164, -2147483647)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
V:
	b6 = 277
	if bp == 0 {
		z = b6
		goto c
	}
	Fn7725(m, bp)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ei {
		z = b6
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej
	if ej != 0 {
		z = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	z = b6
	goto c
bn:
	cU = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[124])))
	ek = 1
	jK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[125])))
	a3 = Fn7668(m, jJ, b+176, ek, jK, ek)
	a = m.M
	if a3 != 0 {
		goto by
	}
	dK = 281
	dL = bq
W:
	ix = 0
	h = dK
	i = dL
	j = ix
	k = ix
a:
	q = h
	r = i
	s = j
	t = k
	u = 0
b:
	iy = m.G1
	Fn7671(m, iy+41769, q, iy+3134)
	a = m.M
	ah = 0
	ai = r
	aj = s
	ak = t
	al = e
	am = u
	goto e
by:
	el = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[123])))
	c = Fn7669(m, a3, jM)
	a = m.M
	if c != 0 {
		goto bz
	}
	iq = a3
	ir = 281
bA:
	dJ = 0
	cy = dJ
	cz = iq
	cA = el
	cB = dJ
	cC = ir
	cD = dJ
v:
	is = 0
	a7 = is
	a8 = cy
	a9 = cz
	ba = cA
	bb = cB
	bc = cC
	bd = is
	be = cD
w:
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	T = a7
	U = a8
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
h:
	if U == 0 {
		aQ = T
		aR = c
		aS = V
		aT = W
		aU = X
		aV = e
		aW = Y
		aX = Z
		goto g
	}
	aD = T
	aE = U
	aF = V
	aG = W
	aH = X
	aI = Y
	aJ = Z
p:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		aQ = aD
		aR = c
		aS = aF
		aT = aG
		aU = aH
		aV = e
		aW = aI
		aX = aJ
		goto g
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iw
	if iw == 0 {
		iD = aD
		iE = aE
		iF = c
		iG = aF
		iH = aG
		iI = aH
		iJ = e
		iK = aI
		iL = aJ
		goto N
	}
	aQ = aD
	aR = c
	aS = aF
	aT = aG
	aU = aH
	aV = e
	aW = aI
	aX = aJ
	goto g
bz:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	if br == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	em = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
X:
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N == 0 {
		eo = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eo + 64836
		jN = m.G11
		jO = *(*int32)(unsafe.Add(a, uint32(jN)))
		jP = m.Env.PyErr_Format(m, jO, eo+62705, b+16)
		a = m.M
		dK = 283
		dL = c
		goto W
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jQ = m.G27
	if cV != jQ {
		goto bB
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		D = N
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ep + 1
	jR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bs = jR
y:
	if bs != 0 {
		D = bs
		goto Y
	}
	dK = 283
	dL = c
	goto W
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j3 = m.G27
	if cW != j3 {
		goto bC
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		E = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
	E = f
Z:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	er = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	kh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(E)+8))
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	d = Fn7724(m, b+212, 3, kh+ki+1, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if d != 0 {
		goto bD
	}
	b8 = 0
	a7 = E
	a8 = b8
	a9 = D
	ba = el
	bb = b8
	bc = 283
	bd = b8
	be = b8
	goto w
bB:
	jS = m.G26
	if cV == jS {
		jT = m.G26
		jU = *(*int32)(unsafe.Add(a, uint32(jT)+44))
		jV = m.T0[jU].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jV
		goto y
	}
	jW = m.G10
	if cV == jW {
		jX = m.G10
		jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
		jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jZ
		goto y
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[120])))
	j2 = m.Env.PyObject_Format(m, N, j1)
	a = m.M
	bs = j2
	goto y
bC:
	j4 = m.G26
	if cW != j4 {
		goto bE
	}
	j5 = m.G26
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+44))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b7 = j7
aa:
	if b7 != 0 {
		E = b7
		goto Z
	}
	iq = D
	ir = 283
	goto bA
bE:
	j8 = m.G10
	if cW == j8 {
		j9 = m.G10
		ka = *(*int32)(unsafe.Add(a, uint32(j9)+44))
		kb = m.T0[ka].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		b7 = kb
		goto aa
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[120])))
	ke = m.Env.PyObject_Format(m, f, kd)
	a = m.M
	b7 = ke
	goto aa
bD:
	ex = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto ac
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	eB = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[127])))
	cX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[128])))
	kk = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cX, kk)
	a = m.M
	if bt == 0 {
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eC {
		ap = bt
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eC + 1
	ap = bt
ad:
	cY = 0
	eF = m.Env.PySequence_Contains(m, ap, d)
	a = m.M
	if cY <= eF {
		goto bG
	}
	io = ap
	ip = 284
bH:
	dI = 0
	aD = cY
	aE = io
	aF = dI
	aG = d
	aH = ip
	aI = dI
	aJ = dI
	goto p
ae:
	h = 284
	i = c
	j = 0
	k = d
	goto a
bF:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bI
	}
	kl = m.G22
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, eD, km)
	a = m.M
	if kn == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	eE = Fn7726(m, cX)
	a = m.M
	if eE == 0 {
		goto ae
	}
	ap = eE
	goto ad
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	ko = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[127])))
	if eF != 1 {
		goto bJ
	}
	kp = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[128])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, eI, cZ, kq)
	a = m.M
	if bu == 0 {
		goto bK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		F = bu
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
	F = bu
ag:
	eM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ku = m.G16
	if eM == ku {
		goto bL
	}
	kv = m.G35
	if eM != kv {
		goto bM
	}
bL:
	kw = Fn7727(m, F, d)
	a = m.M
	l = kw
bN:
	if l != 0 {
		goto bO
	}
	io = F
	ip = 285
	goto bH
ah:
	h = 285
	i = c
	j = 0
	k = d
	goto a
ai:
	aD = il
	aE = e
	aF = l
	aG = d
	aH = im
	aI = in
	aJ = 0
	goto p
aj:
	il = 0
	im = 288
	in = az
	goto ai
ak:
	dH = 0
	if dD == dH {
		T = dB
		U = dC
		V = dE
		W = d
		X = dF
		Y = dG
		Z = dH
		goto h
	}
	a7 = dB
	a8 = dC
	a9 = dD
	ba = dE
	bb = d
	bc = dF
	bd = dG
	be = dH
	goto w
z:
	dw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	hI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	ne = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hK = 25
	hL = 31
	hM = 2
	hN = 7
	az = Fn7724(m, b+176, 5, ne+nf+24, hJ<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hJ)>>(uint(hM)%32))&hN|(hI<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hI)>>(uint(hM)%32))&hN))
	a = m.M
	if az != 0 {
		goto bP
	}
	cy = e
	cz = K
	cA = l
	cB = d
	cC = 287
	cD = 0
	goto v
bJ:
	kK = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[132])))
	kL = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, eI, c1, kL)
	a = m.M
	if bv == 0 {
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eR {
		aq = bv
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eR + 1
	aq = bv
al:
	eU = 0
	eV = m.Env.PySequence_Contains(m, aq, d)
	a = m.M
	if eU <= eV {
		goto bR
	}
	aa = aq
	ab = c
	ac = eU
	ad = d
	ae = 292
	af = e
	ag = 0
	goto f
bK:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto bS
	}
	kr = m.G22
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, eK, ks)
	a = m.M
	if kt == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eL = Fn7726(m, cZ)
	a = m.M
	if eL == 0 {
		goto ah
	}
	F = eL
	goto ag
bM:
	kx = m.Env.PyObject_GetItem(m, F, d)
	a = m.M
	l = kx
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto am
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
bT:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G27
	if c0 != ky {
		goto bU
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		K = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ + 1
	K = l
	goto z
bU:
	kz = m.G26
	if c0 != kz {
		goto bV
	}
	kA = m.G26
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b9 = kC
an:
	if b9 != 0 {
		K = b9
		goto z
	}
	il = cY
	im = 287
	in = 0
	goto ai
bV:
	kD = m.G10
	if c0 == kD {
		kE = m.G10
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b9 = kG
		goto an
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[120])))
	kJ = m.Env.PyObject_Format(m, l, kI)
	a = m.M
	b9 = kJ
	goto an
ao:
	h = 292
	i = c
	j = 0
	k = d
	goto a
bQ:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto bW
	}
	kM = m.G22
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, eS, kN)
	a = m.M
	if kO == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eT = Fn7726(m, c1)
	a = m.M
	if eT == 0 {
		goto ao
	}
	aq = eT
	goto al
bR:
	eW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ap:
	if eV != 1 {
		goto bX
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eY + 1
bY:
	eZ = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[127])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[132])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, kP, c2, kQ)
	a = m.M
	if bw == 0 {
		goto bZ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e0 {
		G = bw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e0 + 1
	G = bw
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kU = m.G16
	if e3 == kU {
		goto b0
	}
	kV = m.G35
	if e3 != kV {
		goto b1
	}
b0:
	kW = Fn7727(m, G, d)
	a = m.M
	a4 = kW
b2:
	if a4 != 0 {
		goto b3
	}
	hG = 294
	hH = G
b4:
	aK = c
	aL = c
	aM = d
	aN = hG
	aO = e
	aP = hH
	goto k
ar:
	hG = 294
	hH = 0
	goto b4
as:
	h = 295
	i = c
	j = 0
	k = d
	goto a
at:
	h = 296
	i = c
	j = 0
	k = d
	goto a
A:
	gV = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[127])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[133])))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dm, mD)
	a = m.M
	if bN == 0 {
		goto b5
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gW {
		au = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gW + 1
	au = bN
au:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	p = Fn7697(m, au, b+176|4, -2147483648)
	a = m.M
	if p != 0 {
		goto b6
	}
	hD = au
	hE = 299
b7:
	a7 = e
	a8 = w
	a9 = hD
	ba = g
	bb = d
	bc = hE
	bd = 0
	be = 0
	goto w
B:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[134])))
	a6 = Fn7728(m, lU)
	a = m.M
	if a6 != 0 {
		goto b8
	}
	h = 310
	i = c
	j = 0
	k = d
	goto a
av:
	fX = 0
	T = fX
	U = v
	V = da
	W = d
	X = fV
	Y = fW
	Z = fX
	goto h
b9:
	h = 294
	i = c
	j = c5
	k = d
	goto a
bX:
	fh = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[127])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[135])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, k0, c6, k1)
	a = m.M
	if bz == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fi {
		as = bz
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fi + 1
	as = bz
aw:
	cc = 0
	fl = m.Env.PySequence_Contains(m, as, d)
	a = m.M
	if cc <= fl {
		goto cb
	}
	aa = as
	ab = c
	ac = 0
	ad = d
	ae = 295
	af = e
	ag = cc
	goto f
bZ:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto cc
	}
	kR = m.G22
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, e1, kS)
	a = m.M
	if kT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e2 = Fn7726(m, c2)
	a = m.M
	if e2 == 0 {
		goto ar
	}
	G = e2
	goto aq
b1:
	kX = m.Env.PyObject_GetItem(m, G, d)
	a = m.M
	a4 = kX
	goto b2
b3:
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto ax
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G12
	if kY == kZ {
		goto cd
	}
	ar = c
	O = 0
	ca = b + 180
	cb = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	fa = Fn7697(m, ar, ca, cb)
	a = m.M
	if O == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		goto az
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	c5 = 0
	if fa == c5 {
		goto b9
	}
	ah = fa
	ai = c
	aj = c5
	ak = d
	al = e
	am = 0
	goto e
cd:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e6 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e6 + 1
ce:
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e7 + 1
cf:
	c3 = 2
	c4 = b + 176
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bx
	O = by
	ca = c4
	cb = c3
	goto C
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	k2 = m.G22
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_GivenExceptionMatches(m, fj, k3)
	a = m.M
	if k4 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn7726(m, c6)
	a = m.M
	if fk == 0 {
		goto as
	}
	as = fk
	goto aw
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto aA
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	if fl != 1 {
		goto ch
	}
	fo = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[127])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[135])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, k5, c7, k6)
	a = m.M
	if bA == 0 {
		goto ci
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fp {
		H = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fp + 1
	H = bA
aB:
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G16
	if fs == la {
		goto cj
	}
	lb = m.G35
	if fs != lb {
		goto ck
	}
cj:
	lc = Fn7727(m, H, d)
	a = m.M
	g = lc
cl:
	if g != 0 {
		goto cm
	}
	aa = H
	ab = c
	ac = 0
	ad = d
	ae = 296
	af = e
	ag = cc
	goto f
ch:
	lq = m.G5
	lr = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[136])))
	if d != lq {
		goto cn
	}
	ls = m.G5
	if ce == ls {
		goto E
	}
	goto B
ci:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto co
	}
	k7 = m.G22
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, fq, k8)
	a = m.M
	if k9 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fr = Fn7726(m, c7)
	a = m.M
	if fr == 0 {
		goto at
	}
	H = fr
	goto aB
ck:
	ld = m.Env.PyObject_GetItem(m, H, d)
	a = m.M
	g = ld
	goto cl
cm:
	ft = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fv + 1
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	le = m.G27
	if c8 != le {
		goto cq
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		w = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
	w = g
	goto A
cq:
	lf = m.G26
	if c8 != lf {
		goto cr
	}
	lg = m.G26
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+44))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cd = li
aD:
	if cd != 0 {
		w = cd
		goto A
	}
	aa = e
	ab = c
	ac = g
	ad = d
	ae = 298
	af = e
	ag = cc
	goto f
cr:
	lj = m.G10
	if c8 == lj {
		lk = m.G10
		ll = *(*int32)(unsafe.Add(a, uint32(lk)+44))
		lm = m.T0[ll].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cd = lm
		goto aD
	}
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[120])))
	lp = m.Env.PyObject_Format(m, g, lo)
	a = m.M
	cd = lp
	goto aD
E:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cf != 0 {
		goto cs
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 39158
	lv = m.G11
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fx+62705, b+32)
	a = m.M
	h = 305
	i = c
	j = 0
	k = d
	goto a
cn:
	lt = m.G5
	if ce == lt {
		goto B
	}
	if d == ce {
		goto E
	}
	lu = m.Env.PyUnicode_Equal(m, d, ce)
	a = m.M
	if lu == 0 {
		goto B
	}
	goto E
cs:
	fy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fy {
		v = cf
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fy + 1
	ly = *(*int32)(unsafe.Add(a, uint32(A)+8))
	v = ly
ct:
	c9 = 307
	da = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[133])))
	a5 = Fn7728(m, lA)
	a = m.M
	if a5 == 0 {
		db = 0
		T = db
		U = v
		V = da
		W = d
		X = c9
		Y = db
		Z = db
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	o = Fn7697(m, a5, b+176|4, -2147483648)
	a = m.M
	if o == 0 {
		fV = c9
		fW = a5
		goto av
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G27
	if dc != lB {
		goto cu
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if fB <= 1073741823 {
		goto cv
	}
	x = o
F:
	fF = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	lQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bB = Fn7724(m, b+212, 3, lQ+180, fG<<25>>31+int32(uint32(fG)>>2)&7)
	a = m.M
	if bB != 0 {
		goto cw
	}
	fV = 306
	fW = x
	goto av
aF:
	if 1073741823 < dd {
		x = ch
		goto F
	}
	fE = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		x = ch
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = ch
	goto F
cu:
	lC = m.G26
	if dc != lC {
		goto cx
	}
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cg = lF
aG:
	if cg != 0 {
		goto cy
	}
	fD = 0
	T = o
	U = v
	V = da
	W = d
	X = c9
	Y = fD
	Z = fD
	goto h
cv:
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	dd = fC
	ch = o
	goto aF
cx:
	lG = m.G10
	if dc == lG {
		lH = m.G10
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cg = lJ
		goto aG
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[120])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	cg = lM
	goto aG
cy:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = lN
	ch = cg
	goto aF
cw:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	lR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lS = m.G12
	if lR == lS {
		goto cz
	}
	dg = 0
	fN = b + 180
	bC = v
	fO = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	bD = Fn7697(m, bC, fN, fO)
	a = m.M
	Fn7661(m, dg)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fP {
		goto aI
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ
	if fQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aJ:
	ci = 305
	bE = 0
	if bD == bE {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	Fn7725(m, bD)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fT {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fU
	if fU != 0 {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = ci
	i = c
	j = bE
	k = d
	goto a
cz:
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	df = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fJ + 1
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fK + 1
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	dg = df
	fN = b + 176
	bC = de
	fO = 2
	goto cA
b8:
	fY = 0
	fZ = m.Env.PySequence_Contains(m, a6, d)
	a = m.M
	if !(fY <= fZ) {
		aK = a6
		aL = c
		aM = d
		aN = 310
		aO = e
		aP = fY
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	if fZ != 1 {
		goto cD
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cj != 0 {
		goto cE
	}
	f2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2 + 39158
	lV = m.G11
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, f2+62705, b+48)
	a = m.M
	h = 311
	i = c
	j = 0
	k = d
	goto a
cD:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[139])))
	P = Fn7728(m, l9)
	a = m.M
	if P != 0 {
		goto cF
	}
	h = 312
	i = c
	j = 0
	k = d
	goto a
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		I = cj
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f3 + 1
	lY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	I = lY
cG:
	f4 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = Fn7724(m, b+212, 3, l5+26, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if bF == 0 {
		f6 = 0
		bg = I
		bh = c
		bi = f6
		bj = d
		bk = 311
		bl = e
		bm = f6
		goto j
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l7 = m.G12
	if l6 == l7 {
		goto cH
	}
	bG = I
	gb = b + 180
	dj = 0
	gc = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bH = Fn7697(m, bG, gb, gc)
	a = m.M
	Fn7661(m, dj)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aM
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aM:
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto aN
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	ck = 311
	bI = 0
	if bH == bI {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	Fn7725(m, bH)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	h = ck
	i = c
	j = bI
	k = d
	goto a
cH:
	dh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	di = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < f8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = f8 + 1
cK:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f9 {
		goto aO
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ga
	if ga != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	bG = dh
	gb = b + 176
	dj = di
	gc = 2
	goto cI
cF:
	ma = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[141])))
	mb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gk == 0 {
		goto cL
	}
	mc = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, P, gj)
	a = m.M
	at = mc
cM:
	if at == 0 {
		gU = P
		goto aP
	}
	gl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gn != 0 {
		goto cN
	}
	gp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp + 64836
	me = m.G11
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_Format(m, mf, gp+62705, b+64)
	a = m.M
cO:
	gq = 0
	aa = at
	ab = c
	ac = gq
	ad = d
	ae = 312
	af = e
	ag = gq
	goto f
cL:
	md = m.Env.PyObject_GetAttr(m, P, gj)
	a = m.M
	at = md
	goto cM
aP:
	aK = gU
	aL = c
	aM = d
	aN = 312
	aO = e
	aP = 0
	goto k
cP:
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mh = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[142])))
	mi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gu == 0 {
		goto cQ
	}
	mj = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, Q, gt)
	a = m.M
	n = mj
cR:
	if n == 0 {
		gU = Q
		goto aP
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	bJ = 0
	gx = m.Env.PySequence_Contains(m, n, f)
	a = m.M
	if bJ <= gx {
		goto cS
	}
	q = 313
	r = c
	s = bJ
	t = d
	u = n
	goto b
cN:
	Q = Fn7729(m, at, gn)
	a = m.M
	if Q != 0 {
		goto cP
	}
	goto cO
cQ:
	mk = m.Env.PyObject_GetAttr(m, Q, gt)
	a = m.M
	n = mk
	goto cR
cS:
	if gx != 1 {
		goto cT
	}
	gy = 0
	gz = Fn7729(m, n, f)
	a = m.M
	if gz != 0 {
		ah = gz
		ai = c
		aj = gy
		ak = d
		al = e
		am = n
		goto e
	}
	q = 314
	r = c
	s = gy
	t = d
	u = n
	goto b
cT:
	gA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gA == 0 {
		gB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = gB + 64836
		ml = m.G11
		mm = *(*int32)(unsafe.Add(a, uint32(ml)))
		mn = m.Env.PyErr_Format(m, mm, gB+62705, b+80)
		a = m.M
		q = 315
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mo = m.G1
	gC = 315
	cl = m.Env.PyObject_Repr(m, gA)
	a = m.M
	if cl == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[120])))
	mq = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	mr = m.G27
	if mq == mr {
		J = cl
		goto cU
	}
	gD = Fn7723(m, cl, mp)
	a = m.M
	if gD == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	J = gD
cU:
	ms = m.G1
	gE = 315
	dk = 0
	cm = m.Env.PyObject_Repr(m, f)
	a = m.M
	if cm == dk {
		goto aT
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[120])))
	mu = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mv = m.G27
	if mu == mv {
		R = cm
		goto cV
	}
	gF = Fn7723(m, cm, mt)
	a = m.M
	if gF == 0 {
		goto aT
	}
	R = gF
cV:
	gG = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	gH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	my = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dl = 25
	gI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gJ = 31
	gK = 2
	gL = 7
	bK = Fn7724(m, b+176, 4, my+mz+dl, gI<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gI)>>(uint(gK)%32))&gL|(gH<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gH)>>(uint(gK)%32))&gL))
	a = m.M
	if bK == 0 {
		cy = R
		cz = J
		cA = dk
		cB = d
		cC = gE
		cD = n
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	mA = m.G4
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	bM = Fn7697(m, mB, b+164, -2147483647)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	cn = 315
	if bM == 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	Fn7725(m, bM)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gS {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gT
	if gT != 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = cn
	r = c
	s = bL
	t = d
	u = n
	goto b
aT:
	cy = 0
	cz = J
	cA = dk
	cB = d
	cC = gE
	cD = n
	goto v
aX:
	hF = 0
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = hF
	aJ = hF
	goto p
b5:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto cW
	}
	mE = m.G22
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gX, mF)
	a = m.M
	if mG == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gY = Fn7726(m, dm)
	a = m.M
	if gY == 0 {
		goto aX
	}
	au = gY
	goto au
b6:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mH = m.G27
	if dn != mH {
		goto cX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g1 <= 1073741823 {
		goto cY
	}
	y = p
G:
	cq = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	cr = 7
	mY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dp = 25
	dq = 31
	dr = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	av = Fn7724(m, b+176, cr, mY+mZ+m0+145, g5<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g5)>>(uint(dr)%32))&cr|(g4<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g4)>>(uint(dr)%32))&cr)|(g6<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g6)>>(uint(dr)%32))&cr))
	a = m.M
	if av != 0 {
		goto cZ
	}
	hD = y
	hE = 298
	goto b7
aZ:
	if 1073741823 < do {
		y = cp
		goto G
	}
	g3 = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		y = cp
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = cp
	goto G
cX:
	mI = m.G26
	if dn != mI {
		goto c0
	}
	mJ = m.G26
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+44))
	mL = m.T0[mK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	co = mL
a0:
	if co != 0 {
		goto c1
	}
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = p
	aJ = 0
	goto p
cY:
	g2 = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	do = g2
	cp = p
	goto aZ
c0:
	mM = m.G10
	if dn == mM {
		mN = m.G10
		mO = *(*int32)(unsafe.Add(a, uint32(mN)+44))
		mP = m.T0[mO].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		co = mP
		goto a0
	}
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[120])))
	mS = m.Env.PyObject_Format(m, p, mR)
	a = m.M
	co = mS
	goto a0
c1:
	mT = *(*int32)(unsafe.Add(a, uint32(p)))
	do = mT
	cp = co
	goto aZ
cZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	hb = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[127])))
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[146])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, m1, ds, m2)
	a = m.M
	if bO == 0 {
		goto c2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		aw = bO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
	aw = bO
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hf = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m6
	ax = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[148])))
	if ax != 0 {
		goto c3
	}
	hp = e
	hq = aw
	hr = av
c4:
	dB = hp
	dC = 0
	dD = hq
	dE = g
	dF = 297
	dG = hr
	goto ak
a4:
	cE = e
	cF = c
	cG = g
	cH = d
	cI = 300
	cJ = e
	cK = av
	cL = 0
	goto M
c2:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto c5
	}
	m3 = m.G22
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_GivenExceptionMatches(m, hd, m4)
	a = m.M
	if m5 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	he = Fn7726(m, ds)
	a = m.M
	if he == 0 {
		goto a4
	}
	aw = he
	goto a3
c6:
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hu {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hu + 1
c7:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G12
	if m9 == na {
		goto c8
	}
	ct = -2147483647
	ay = c
	bR = 0
	cu = b + 164
H:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	hz = Fn7697(m, ay, cu, ct)
	a = m.M
	Fn7661(m, bR)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	hC = 0
	if hz != 0 {
		ah = hz
		ai = c
		aj = g
		ak = d
		al = e
		am = hC
		goto e
	}
	q = 303
	r = c
	s = g
	t = d
	u = hC
	goto b
c3:
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hg + 1
c9:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[149])))
	cs = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), ax)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hl {
		goto a9
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hm
	if hm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto ba
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if cs != 0 {
		goto c6
	}
	dt = 0
	hp = dt
	hq = dt
	hr = dt
	goto c4
c8:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hv {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hv + 1
da:
	hw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hw {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hw + 1
db:
	du = 2
	dv = b + 160
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hx {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hy
	if hy != 0 {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ct = du
	ay = bP
	bR = bQ
	cu = dv
	goto H
bP:
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hO {
		goto bb
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hP
	if hP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	hQ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[127])))
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[146])))
	nh = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dx, nh)
	a = m.M
	if bS == 0 {
		goto dc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hR {
		aA = bS
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hR + 1
	aA = bS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nl
	aB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[148])))
	if aB != 0 {
		goto dd
	}
	h4 = e
	h5 = aA
	h6 = az
de:
	dB = 0
	dC = h4
	dD = h5
	dE = l
	dF = 286
	dG = h6
	goto ak
dc:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto df
	}
	ni = m.G22
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, hS, nj)
	a = m.M
	if nk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hT = Fn7726(m, dx)
	a = m.M
	if hT == 0 {
		goto aj
	}
	aA = hT
	goto bc
dg:
	h7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h7 {
		goto bd
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h8
	if h8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bd:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dh:
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	np = m.G12
	if no == np {
		goto di
	}
	cw = -2147483647
	S = 0
	aC = c
	cx = b + 164
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	ie = Fn7697(m, aC, cx, cw)
	a = m.M
	if S == 0 {
		goto J
	}
	ig = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ig {
		goto J
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ih
	if ih != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	ii = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ii {
		goto be
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ij
	if ij != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
be:
	ik = 0
	if ie != 0 {
		ah = ie
		ai = c
		aj = l
		ak = d
		al = e
		am = ik
		goto e
	}
	q = 291
	r = c
	s = l
	t = d
	u = ik
	goto b
dd:
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV + 1
dj:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[149])))
	cv = m.Env.PyObject_VectorcallMethod(m, nn, b+160, int32(-2147483646), aB)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto bf
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hX
	if hX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto bg
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bg:
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h0 {
		goto bh
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1
	if h1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h2 {
		goto bi
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h3
	if h3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	if cv != 0 {
		goto dg
	}
	dy = 0
	h4 = dy
	h5 = dy
	h6 = dy
	goto de
di:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ia {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia + 1
dk:
	ib = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ib {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib + 1
dl:
	dz = 2
	dA = b + 160
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ic {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = id
	if id != 0 {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cw = dz
	S = bU
	aC = bT
	cx = dA
	goto I
bl:
	iC = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iC
	bf = 0
	if iC != 0 {
		aQ = bf
		aR = aL
		aS = bf
		aT = aM
		aU = aN
		aV = aO
		aW = aP
		aX = bf
		goto g
	}
	iD = bf
	iE = aK
	iF = aL
	iG = bf
	iH = aM
	iI = aN
	iJ = aO
	iK = aP
	iL = bf
	goto N
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fA, lM, b, fB, co, fC, d9, fD, ea, fE, eb, fF, lN, lO, ec, fG int32
	var ed, fH, ee, fI, cp, lP, lQ, lR, lS, lT, fJ, fK, ef, eg, lU, eh int32
	var ei, a9, ba, lV, lW, lX, lY, fL, fM, cq, aK, aD, aE, fN, lZ, fO int32
	var fP, bu, l4, l5, fQ, fR, fS, fT, fU, c, fV, l6, ej, l7, bv, fW int32
	var fX, l8, l9, ma, fY, aa, mb, mc, ek, el, fZ, f0, f1, f2, bw, f3 int32
	var bb, f4, d, f5, f6, f7, f8, cr, K, f9, md, me, mf, E, cs, L int32
	var t, aL, aM, h, aN, u, v, w, k, x, y, p, ga, gb, mg, em int32
	var mh, bx, gc, gd, mi, mj, mk, ge, ab, ml, mm, en, eo, gf, gg, gh int32
	var gi, by, bc, gj, gk, mn, gl, gm, gn, gp, gq, ct, gr, gs, gt, mo int32
	var mp, gu, gv, gw, cu, mq, gx, F, ep, cv, q, f, Q, ac, mr, ms int32
	var gy, mt, eq, gz, er, gA, gB, es, et, gC, gD, mu, mv, mw, gE, gF int32
	var bz, gG, mx, my, gH, gI, cw, mz, gJ, N, eu, gK, g, ad, mA, mB int32
	var gL, mC, ev, gM, ew, gN, gO, ex, ey, gP, gQ, mD, mE, mF, gR, gS int32
	var i, gT, gU, l, gV, gW, gX, mG, mH, gY, gZ, g0, cx, mI, g1, n int32
	var ez, cy, z, ae, B, r, j, o, mJ, mK, g2, mL, eA, g3, eB, g4 int32
	var g5, eC, eD, g6, g7, mM, mN, mO, g8, g9, ha, mP, mQ, aF, mR, mS int32
	var eE, eF, hb, hc, hd, he, hf, bA, eG, hg, s, hh, hi, hj, aO, hk int32
	var hl, mT, mU, mV, mW, mX, U, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, mY, mZ, aG, m0, m1, eH, eI, hx, hy, hz, hA, bB, hB, eJ int32
	var hC, m2, m3, bC, hD, hE, eK, hF, hG, eL, eM, cz, A, hH, hI, hJ int32
	var hK, hL, hM, m4, m5, m6, m7, e, hN, hO, hP, hQ, cA, hR, m8, hS int32
	var hT, aP, m9, na, hU, hV, hW, hX, aH, hY, hZ, nb, bD, nc, nd, ne int32
	var nf, ng, aQ, h0, h1, h2, h3, C, bE, cB, h4, h5, h6, h7, h8, h9 int32
	var ia, aR, nh, ib, ni, nj, V, ic, id, ie, ig, ih, eN, nk, cC, ii int32
	var bF, nl, O, ij, ik, il, nm, nn, im, in, io, cD, ip, no, iq, np int32
	var cE, eO, cF, cG, ir, cH, H, bG, af, R, nq, nr, is, ns, eP, it int32
	var eQ, iu, iv, eR, eS, iw, ix, nt, nu, nv, iy, iz, cI, ag, iA, iB int32
	var iC, iD, iE, iF, nw, nx, ny, nz, ah, iG, iH, iI, iJ, nA, nB, nC int32
	var nD, aI, iK, nE, iL, iM, iN, iO, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, eT, eU, eV, iP, cJ, cK, eW, eX, eY, eZ, e0, e1, iQ, iR int32
	var iS, iT, iU, iV, W, cL, iW, iX, iY, nP, e2, nQ, bH, iZ, i0, nR int32
	var nS, nT, i1, X, cM, i2, i3, i4, i5, nU, nV, nW, nX, aS, i6, nY int32
	var nZ, e3, e4, i7, i8, i9, ja, bI, jb, jc, bd, be, jd, je, jf, jg int32
	var jh, ji, jj, n0, n1, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, cN, I, jD, jE, jF, jG, jH, jI int32
	var n2, n3, n4, n5, D, e5, jJ, jK, jL, n6, n7, jM, jN, jO, jP, cO int32
	var jQ, jR, n8, jS, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, jT int32
	var fh, J, cP, ai, S, n9, oa, jU, ob, fi, jV, fj, jW, jX, fk, fl int32
	var jY, jZ, oc, od, oe, j0, j1, Y, cQ, j2, j3, cR, j4, j5, j6, j7 int32
	var of, og, oh, oi, G, fm, j8, j9, ka, kb, oj, ok, ol, om, P, on int32
	var oo, kc, cS, kd, op, ke, oq, or, os, kf, cT, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aj, ak int32
	var al, am, an, ao, Z, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, kU, kV, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, kW, kX, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, kY, kZ, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, aT, aU, d0, k0, k1, k2, k3, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, k4, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, k5, bf, bg, bh, ci, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, cj, ck, lw, T, a8, aJ, lx, ly, d1, lz, lA, d2, lB, lC int32
	var d3, lD, lE, cl, d4, ot, ou, ov, d5, lF, lG, d6, lH, lI, d7, lJ int32
	var lK, lL, cm, cn int32
	var ow, ox, d8 int64
	_, _, _, _, _, _ = lR, l4, m9, nJ, nO, ov
	fA = 0
	lM = m.G0
	b = lM - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	fB = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(fB)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ox
	if l3 == fA {
		goto am
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto e
	}
	if co == 0 {
		goto am
	}
	fC = l1 + l2<<2
	switch l2 {
	case 0:
		goto bG
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto bH
	default:
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 25835
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp + 27635
	lP = m.G15
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_Format(m, lQ, cp+124861, b+32)
	a = m.M
f:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d6 == 0 {
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lH {
		goto r
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = lI
	if lI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d7 == 0 {
		goto s
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < lJ {
		goto s
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = lK
	if lK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
s:
	lL = m.G1
	Fn8765(m, lL+25792, 142, lL+3787)
	a = m.M
	cm = b
	cn = 0
g:
	m.G0 = cm + 128
	return cn
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d5 == 0 {
		goto f
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lF {
		goto f
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lG
	if lG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4 + 25835
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d4 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4 + 27635
	ot = m.G15
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_Format(m, ou, d4+124861, b+64)
	a = m.M
	goto e
bJ:
	cl = ba + 2
	goto c
bK:
	cl = ba + 3
	goto c
bL:
	cl = l2 + eg
	goto c
h:
	fM = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[152])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[153])))
	if fN < 1 {
		goto ap
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if lZ != 12 {
		goto ap
	}
	fO = m.G1
	fP = fN + -1
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[153]))) = fP
	bu = *(*int32)(unsafe.Add(a, uint32(fO+1033124+fP<<2)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	l4 = m.Env.PyObject_Init(m, bu, cq)
	a = m.M
	m.Env.PyObject_GC_Track(m, bu)
	a = m.M
	c = bu
bM:
	fV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[155])))
	ej = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[156])))
	l7 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, l6, ej, l7)
	a = m.M
	if bv == 0 {
		goto bN
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		aa = bv
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fW + 1
	aa = bv
aq:
	mb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mc = m.G12
	if mb == mc {
		goto bO
	}
	bw = aa
	f3 = b + 100
	bb = 0
	f4 = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	d = Fn8758(m, bw, f3, f4)
	a = m.M
	if bb == 0 {
		goto t
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f5 {
		goto t
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f6
	if f6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ar:
	if d != 0 {
		goto bQ
	}
	cj = 156
	ck = c
i:
	lw = m.G1
	Fn8765(m, lw+25792, cj, lw+3787)
	a = m.M
	T = b
	a8 = ck
	aJ = 0
j:
	lx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lx {
		goto as
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ly
	if ly != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+112))
	if d1 == 0 {
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < lz {
		goto u
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = lA
	if lA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
u:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+116))
	if d2 == 0 {
		goto v
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < lB {
		goto v
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = lC
	if lC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
v:
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+120))
	if d3 == 0 {
		cm = T
		cn = aJ
		goto g
	}
	lD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < lD {
		cm = T
		cn = aJ
		goto g
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = lE
	if lE != 0 {
		cm = T
		cn = aJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	cm = T
	cn = aJ
	goto g
at:
	fJ = 3
	fK = l2 & fJ
	if fK == fJ {
		ei = l2
		goto bR
	}
	ef = b + 112 + l2<<2
	eg = 0
bS:
	lU = *(*int32)(unsafe.Add(a, uint32(ef)))
	if lU == 0 {
		goto bL
	}
	eh = eg + 1
	if fK^eh != 3 {
		ef = ef + 4
		eg = eh
		goto bS
	}
	ei = l2 + eh
bR:
	if uint32(l2) < 3 {
		goto h
	}
	a9 = b + 112 + ei<<2
	ba = ei
bT:
	lV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if lV == 0 {
		cl = ba
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if lW != 0 {
		goto bU
	}
	cl = ba + 1
	goto c
bG:
	lS = m.G1
	lT = Fn8903(m, l3, fC, b+96, b+112, l2, co, lS+25835)
	a = m.M
	if lT < 0 {
		goto e
	}
	goto at
am:
	if l2 != 3 {
		goto bI
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < fH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = fH + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < fI {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = fI + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	goto h
an:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < fF {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = fF + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eb
	lN = m.G1
	lO = Fn8903(m, l3, fC, b+96, b+112, l2, co, lN+25835)
	a = m.M
	if lO < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto at
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < fE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = fE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea
	goto an
bH:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fD + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	goto ao
bU:
	lX = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if lX == 0 {
		goto bJ
	}
	lY = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if lY == 0 {
		goto bK
	}
	fL = ba + 4
	if fL != 3 {
		a9 = a9 + 16
		ba = fL
		goto bT
	}
	goto h
ap:
	l5 = *(*int32)(unsafe.Add(a, uint32(cq)+152))
	fQ = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, cq, 0)
	a = m.M
	if fQ != 0 {
		c = fQ
		goto bM
	}
	fR = 142
	fS = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < fT {
		cj = fR
		ck = fS
		goto i
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = fT + 1
	cj = fR
	ck = fU
	goto i
bN:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto au
	}
	l8 = m.G22
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, fX, l9)
	a = m.M
	if ma != 0 {
		goto b1
	}
	cj = 156
	ck = c
	goto i
au:
	fY = Fn8768(m, ej)
	a = m.M
	if fY != 0 {
		aa = fY
		goto aq
	}
	cj = 156
	ck = c
	goto i
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bO:
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	el = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < fZ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = fZ + 1
b2:
	f0 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < f0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = f0 + 1
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto av
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f2
	if f2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	bw = ek
	f3 = b + 96
	bb = el
	f4 = 2
	goto bP
bQ:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr != 0 {
		goto b4
	}
	K = 0
	aV = 157
	aW = K
	aX = K
	aY = K
	aZ = K
	a0 = K
	a1 = K
	a2 = K
	a3 = K
	a4 = K
	a5 = K
	a6 = K
	a7 = K
b:
	k5 = m.G1
	Fn8765(m, k5+25792, aV, k5+3787)
	a = m.M
	bf = aW
	bg = b
	bh = aX
	ci = d
	bi = c
	bj = 0
	bk = aY
	bl = aZ
	bm = a0
	bn = a1
	bo = a2
	bp = a3
	bq = a4
	br = a5
	bs = a6
	bt = a7
aw:
	k6 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < k6 {
		goto ax
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = k7
	if k7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ax:
	if bk == 0 {
		goto w
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k8 {
		goto w
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k9
	if k9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	if bl == 0 {
		goto x
	}
	la = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < la {
		goto x
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lb
	if lb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lc {
		goto y
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ld
	if ld != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	le = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < le {
		goto z
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lf
	if lf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if bm == 0 {
		goto A
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lg {
		goto A
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lh
	if lh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	if bn == 0 {
		goto B
	}
	li = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < li {
		goto B
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lj
	if lj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	if bo == 0 {
		goto C
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lk {
		goto C
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ll
	if ll != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	if bp == 0 {
		goto D
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lm {
		goto D
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ln
	if ln != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	if bt == 0 {
		goto E
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lo {
		goto E
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lp
	if lp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
E:
	if bq == 0 {
		goto F
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lq {
		goto F
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lr
	if lr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
F:
	if br == 0 {
		goto G
	}
	ls = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ls {
		goto G
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lt
	if lt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if bs == 0 {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lu {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lv
	if lv != 0 {
		T = bg
		a8 = bi
		aJ = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	T = bg
	a8 = bi
	aJ = bj
	goto j
b4:
	f9 = 0
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[157])))
	mf = m.Env.PyDict_SetItem(m, cr, me, d)
	a = m.M
	if f9 <= mf {
		goto b5
	}
	E = 0
	aj = E
	ak = b
	al = E
	am = E
	an = d
	ao = c
	Z = cr
	ap = f9
	aq = E
	ar = E
	as = E
	at = E
	au = 157
	av = E
	aw = E
	ax = E
	ay = E
	az = E
	aA = E
	aB = E
	aC = E
a:
	kU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kU {
		goto ay
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kV
	if kV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	if am == 0 {
		bJ = aj
		bK = ak
		bL = al
		bM = an
		bN = ao
		bO = ap
		bP = aq
		bQ = ar
		bR = as
		bS = at
		bT = au
		bU = av
		bV = aw
		bW = ax
		bX = ay
		bY = az
		bZ = aA
		b0 = aB
		b1 = aC
		goto H
	}
	c8 = aj
	c9 = ak
	da = al
	db = am
	dc = an
	dd = ao
	de = ap
	df = aq
	dg = ar
	dh = as
	di = at
	dj = au
	dk = av
	dl = aw
	dm = ax
	dn = ay
	do = az
	dp = aA
	dq = aB
	dr = aC
b6:
	kW = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kW {
		bJ = c8
		bK = c9
		bL = da
		bM = dc
		bN = dd
		bO = de
		bP = df
		bQ = dg
		bR = dh
		bS = di
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		bY = do
		bZ = dp
		b0 = dq
		b1 = dr
		goto H
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kX
	if kX != 0 {
		bJ = c8
		bK = c9
		bL = da
		bM = dc
		bN = dd
		bO = de
		bP = df
		bQ = dg
		bR = dh
		bS = di
		bT = dj
		bU = dk
		bV = dl
		bW = dm
		bX = dn
		bY = do
		bZ = dp
		b0 = dq
		b1 = dr
		goto H
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	bJ = c8
	bK = c9
	bL = da
	bM = dc
	bN = dd
	bO = de
	bP = df
	bQ = dg
	bR = dh
	bS = di
	bT = dj
	bU = dk
	bV = dl
	bW = dm
	bX = dn
	bY = do
	bZ = dp
	b0 = dq
	b1 = dr
H:
	if bJ == 0 {
		dL = bK
		dM = bL
		dN = bM
		dO = bN
		dP = bO
		dQ = bP
		dR = bQ
		dS = bR
		dT = bS
		dU = bT
		dV = bU
		dW = bV
		dX = bW
		dY = bX
		dZ = bY
		aT = bZ
		aU = b0
		d0 = b1
		goto I
	}
	ds = bJ
	dt = bK
	du = bL
	dv = bM
	dw = bN
	dx = bO
	dy = bP
	dz = bQ
	dA = bR
	dB = bS
	dC = bT
	dD = bU
	dE = bV
	dF = bW
	dG = bX
	dH = bY
	dI = bZ
	dJ = b0
	dK = b1
b7:
	kY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kY {
		dL = dt
		dM = du
		dN = dv
		dO = dw
		dP = dx
		dQ = dy
		dR = dz
		dS = dA
		dT = dB
		dU = dC
		dV = dD
		dW = dE
		dX = dF
		dY = dG
		dZ = dH
		aT = dI
		aU = dJ
		d0 = dK
		goto I
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kZ
	if kZ != 0 {
		dL = dt
		dM = du
		dN = dv
		dO = dw
		dP = dx
		dQ = dy
		dR = dz
		dS = dA
		dT = dB
		dU = dC
		dV = dD
		dW = dE
		dX = dF
		dY = dG
		dZ = dH
		aT = dI
		aU = dJ
		d0 = dK
		goto I
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	dL = dt
	dM = du
	dN = dv
	dO = dw
	dP = dx
	dQ = dy
	dR = dz
	dS = dA
	dT = dB
	dU = dC
	dV = dD
	dW = dE
	dX = dF
	dY = dG
	dZ = dH
	aT = dI
	aU = dJ
	d0 = dK
I:
	if aT == 0 {
		goto J
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k0 {
		goto J
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k1
	if k1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aU == 0 {
		goto K
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k2 {
		goto K
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = k3
	if k3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	b2 = dV
	b3 = dL
	b4 = dM
	b5 = dN
	b6 = dO
	b7 = dP
	b8 = dQ
	b9 = dW
	ca = dX
	cb = dY
	cc = dZ
	cd = dR
	ce = dS
	cf = dT
	cg = d0
	ch = dU
k:
	k4 = m.G1
	Fn8765(m, k4+25792, ch, k4+3787)
	a = m.M
	bf = b2
	bg = b3
	bh = b4
	ci = b5
	bi = b6
	bj = 0
	bk = b7
	bl = b8
	bm = b9
	bn = ca
	bo = cb
	bp = cc
	bq = cd
	br = ce
	bs = cf
	bt = cg
	goto aw
b5:
	cs = b + 100
	L = 0
	t = L
	aL = L
	aM = L
	h = cr
	aN = L
	u = L
	v = L
	w = L
	k = L
	x = L
	y = L
	p = L
	ga = L
b8:
	gb = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[155])))
	em = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[158])))
	mh = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mg, em, mh)
	a = m.M
	if bx == 0 {
		goto b9
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gc {
		ab = bx
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc + 1
	ab = bx
az:
	ml = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mm = m.G12
	if ml == mm {
		goto ca
	}
	by = ab
	bc = 0
	gj = -2147483647
	gk = cs
cb:
	mn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	gl = Fn8758(m, by, gk, gj)
	a = m.M
	if bc == 0 {
		goto L
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gm {
		goto L
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gn
	if gn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
L:
	gp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gp {
		goto aA
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gq
	if gq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aA:
	if gl != 0 {
		goto cc
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
l:
	aj = cU
	ak = b
	al = cV
	am = cW
	an = d
	ao = c
	Z = cX
	ap = h
	aq = cY
	ar = cZ
	as = t
	at = k
	au = c1
	av = c2
	aw = c3
	ax = c4
	ay = c5
	az = c6
	aA = c7
	aB = 0
	aC = c0
	goto a
M:
	cU = fn
	cV = fo
	cW = fp
	cX = fq
	cY = fr
	cZ = fs
	c0 = ft
	c1 = fu
	c2 = fv
	c3 = fw
	c4 = fx
	c5 = fy
	c6 = fz
	c7 = 0
	goto l
aB:
	fn = 0
	fo = kI
	fp = kJ
	fq = kK
	fr = kL
	fs = kO
	ft = kP
	fu = kQ
	fv = kR
	fw = kS
	fx = kT
	fy = kM
	fz = kN
	goto M
aC:
	kI = kD
	kJ = kE
	kK = kF
	kL = kG
	kM = u
	kN = v
	kO = w
	kP = x
	kQ = kH
	kR = kC
	kS = y
	kT = p
	goto aB
aD:
	kC = kx
	kD = ky
	kE = 0
	kF = kz
	kG = kA
	kH = kB
	goto aC
aE:
	kx = kt
	ky = ku
	kz = kv
	kA = kw
	kB = 161
	goto aD
aF:
	cU = 0
	cV = kq
	cW = kr
	cX = F
	cY = I
	cZ = w
	c0 = x
	c1 = ks
	c2 = D
	c3 = y
	c4 = p
	c5 = u
	c6 = v
	c7 = e5
	goto l
cd:
	kq = kn
	kr = ko
	ks = kp
	goto aF
b9:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto aG
	}
	mi = m.G22
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gd, mj)
	a = m.M
	if mk != 0 {
		goto ce
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
aG:
	ge = Fn8768(m, em)
	a = m.M
	if ge != 0 {
		ab = ge
		goto az
	}
	aV = 160
	aW = aL
	aX = aM
	aY = h
	aZ = aN
	a0 = y
	a1 = p
	a2 = u
	a3 = v
	a4 = w
	a5 = t
	a6 = k
	a7 = x
	goto b
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
ca:
	en = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gf {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gf + 1
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gg + 1
cg:
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto aH
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gi
	if gi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	by = en
	bc = eo
	gj = 2
	gk = b + 96
	goto cb
cc:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gl
	if ct == 0 {
		goto N
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gr {
		goto N
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gs
	if gs != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	gt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mo = m.G14
	if gt == mo {
		goto ch
	}
	mp = m.G13
	if gt != mp {
		goto ci
	}
ch:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		F = d
		ep = gu
		cv = gu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gv + 1
	gw = 0
	F = d
	ep = gw
	cv = gw
aI:
	q = aL
	f = aM
	Q = aN
	ac = ep
O:
	if cv != 0 {
		goto cj
	}
	mr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ms = m.G14
	gy = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if mr != ms {
		goto ck
	}
	if gy <= ac {
		goto m
	}
	mt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(mt+ac<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(eq)))
	if gz < 1073741824 {
		gB = gz
		es = eq
		goto aJ
	}
	et = eq
aK:
	cN = ac + 1
	I = et
cl:
	if Q == 0 {
		goto P
	}
	jD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jD {
		goto P
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jE
	if jE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+52))
	jH = *(*int32)(unsafe.Add(a, uint32(jF)+56))
	if jH == 0 {
		goto aL
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	if jI == 0 {
		goto aL
	}
	n2 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, aE, I)
	a = m.M
	D = n2
aM:
	e5 = 0
	if D != 0 {
		goto cm
	}
	jQ = 162
	jR = q
cn:
	e6 = F
	e7 = I
	e8 = w
	e9 = x
	fa = jQ
	fb = jR
	fc = y
	fd = p
	fe = u
	ff = v
	fg = e5
aN:
	jT = 0
	cU = jT
	cV = f
	cW = jT
	cX = e6
	cY = e7
	cZ = e8
	c0 = e9
	c1 = fa
	c2 = fb
	c3 = fc
	c4 = fd
	c5 = fe
	c6 = ff
	c7 = fg
	goto l
ci:
	cu = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if cu == 0 {
		aV = 161
		aW = aL
		aX = aM
		aY = h
		aZ = aN
		a0 = y
		a1 = p
		a2 = u
		a3 = v
		a4 = w
		a5 = t
		a6 = k
		a7 = x
		goto b
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	if gx == 0 {
		kt = aL
		ku = aM
		kv = cu
		kw = aN
		goto aE
	}
	F = cu
	ep = -1
	cv = gx
	goto aI
aO:
	goto cd
Q:
	ai = fh
	S = f
R:
	if cP != 0 {
		goto co
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oa = m.G14
	jU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if n9 != oa {
		goto cp
	}
	if jU <= ai {
		goto n
	}
	ob = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ob+ai<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(fi)))
	if jV < 1073741824 {
		jX = jV
		fk = fi
		goto aP
	}
	fl = fi
aQ:
	Y = fl
	cQ = ai + 1
cq:
	if S == 0 {
		goto S
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j2 {
		goto S
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j3
	if j3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+52))
	j6 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j6 == 0 {
		goto aR
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	if j7 == 0 {
		goto aR
	}
	of = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, cR, Y)
	a = m.M
	G = of
aS:
	fm = 164
	if G != 0 {
		goto cr
	}
	kq = Y
	kr = J
	ks = fm
	goto aF
m:
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto aT
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	mx = m.G14
	if gG == mx {
		goto cs
	}
	my = m.G13
	if gG != my {
		goto ct
	}
cs:
	gH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gH {
		gI = 0
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gH + 1
	gI = 0
cu:
	N = bz
	eu = gI
	gK = 0
cv:
	g = Q
	ad = gK
T:
	if eu != 0 {
		goto cw
	}
	mA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mB = m.G14
	gL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mA != mB {
		goto cx
	}
	if gL <= ad {
		goto o
	}
	mC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(mC+ad<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ev)))
	if gM < 1073741824 {
		gO = gM
		ex = ev
		goto aU
	}
	ey = ev
aV:
	W = ey
	cL = ad + 1
cy:
	if g == 0 {
		goto U
	}
	iW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iW {
		goto U
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iX
	if iX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	iY = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[155])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[159])))
	nQ = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nP, e2, nQ)
	a = m.M
	if bH == 0 {
		goto cz
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iZ {
		X = bH
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iZ + 1
	X = bH
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+52))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+56))
	if i4 == 0 {
		goto aX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if i5 == 0 {
		goto aX
	}
	nU = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, cM, W)
	a = m.M
	aS = nU
aY:
	i6 = 169
	if aS != 0 {
		goto cA
	}
	jk = X
	jl = 0
cB:
	jo = jk
	jp = jl
	jq = N
	jr = W
	js = v
	jt = w
	ju = x
	jv = i6
	jw = q
	jx = y
	jy = p
	jz = u
cC:
	fn = jo
	fo = f
	fp = jp
	fq = jq
	fr = jr
	fs = jt
	ft = ju
	fu = jv
	fv = jw
	fw = jx
	fx = jy
	fy = jz
	fz = js
	goto M
cj:
	gC = m.T0[cv].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if gC != 0 {
		cN = ac
		I = gC
		goto cl
	}
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto m
	}
	mu = m.G25
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = Fn8789(m, gD, mv)
	a = m.M
	if mw == 0 {
		kt = q
		ku = f
		kv = F
		kw = Q
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(es))) = gB + 1
	et = es
	goto aK
ck:
	if gy <= ac {
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(F+16+ac<<2)))
	gA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gA {
		et = er
		goto aK
	}
	gB = gA
	es = er
	goto aJ
aZ:
	kx = q
	ky = f
	kz = jB
	kA = jC
	kB = 168
	goto aD
ct:
	cw = m.Env.PyObject_GetIter(m, bz)
	a = m.M
	if cw == 0 {
		b2 = q
		b3 = b
		b4 = f
		b5 = d
		b6 = c
		b7 = h
		b8 = Q
		b9 = y
		ca = p
		cb = u
		cc = v
		cd = w
		ce = t
		cf = k
		cg = x
		ch = 168
		goto k
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mz)+112))
	if gJ == 0 {
		jB = cw
		jC = Q
		goto aZ
	}
	N = cw
	eu = gJ
	gK = -1
	goto cv
a0:
	kC = q
	kD = f
	kE = 0
	kF = N
	kG = W
	kH = jA
	goto aC
a1:
	jA = 169
	goto a0
o:
	gR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gR {
		goto a2
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gS
	if gS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto cD
	}
	b2 = q
	b3 = b
	b4 = f
	b5 = d
	b6 = c
	b7 = h
	b8 = g
	b9 = y
	ca = p
	cb = u
	cc = v
	cd = w
	ce = t
	cf = k
	cg = x
	ch = 172
	goto k
cw:
	gP = m.T0[eu].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if gP != 0 {
		W = gP
		cL = ad
		goto cy
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto o
	}
	mD = m.G25
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn8789(m, gQ, mE)
	a = m.M
	if mF == 0 {
		jB = N
		jC = g
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aU:
	*(*int32)(unsafe.Add(a, uint32(ex))) = gO + 1
	ey = ex
	goto aV
cx:
	if gL <= ad {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N+16+ad<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < gN {
		ey = ew
		goto aV
	}
	gO = gN
	ex = ew
	goto aU
cD:
	if y == 0 {
		goto V
	}
	gT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gT {
		goto V
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gU
	if gU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b2 = q
		b3 = b
		b4 = f
		b5 = d
		b6 = c
		b7 = h
		b8 = g
		b9 = i
		ca = p
		cb = u
		cc = v
		cd = w
		ce = t
		cf = k
		cg = x
		ch = 173
		goto k
	}
	if p == 0 {
		goto W
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto W
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	gX = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	mG = m.G14
	if gX == mG {
		goto cE
	}
	mH = m.G13
	if gX != mH {
		goto cF
	}
cE:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gZ {
		n = aK
		ez = gY
		cy = gY
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gZ + 1
	g0 = 0
	n = aK
	ez = g0
	cy = g0
a3:
	z = q
	ae = ez
	B = u
	r = v
	j = w
	o = x
X:
	if cy != 0 {
		goto cG
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mK = m.G14
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != mK {
		goto cH
	}
	if g2 <= ae {
		goto p
	}
	mL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(mL+ae<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if g3 < 1073741824 {
		g5 = g3
		eC = eA
		goto a4
	}
	eD = eA
a5:
	cz = ae + 1
	A = eD
cI:
	if B == 0 {
		goto Y
	}
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hH {
		goto Y
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	if hI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	hJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+52))
	hL = *(*int32)(unsafe.Add(a, uint32(hJ)+56))
	if hL == 0 {
		goto a6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if hM == 0 {
		goto a6
	}
	m4 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aE, A)
	a = m.M
	e = m4
a7:
	hN = 0
	if e != 0 {
		goto cJ
	}
	cJ = 175
	cK = z
Z:
	fn = hN
	fo = f
	fp = 0
	fq = n
	fr = g
	fs = j
	ft = o
	fu = cJ
	fv = cK
	fw = i
	fx = l
	fy = A
	fz = r
	goto M
a8:
	kI = f
	kJ = 0
	kK = iR
	kL = g
	kM = iS
	kN = iT
	kO = iU
	kP = iV
	kQ = 174
	kR = iQ
	kS = i
	kT = l
	goto aB
aa:
	b2 = eW
	b3 = b
	b4 = f
	b5 = d
	b6 = c
	b7 = h
	b8 = g
	b9 = i
	ca = l
	cb = eX
	cc = eY
	cd = eZ
	ce = t
	cf = k
	cg = e0
	ch = e1
	goto k
cF:
	cx = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if cx == 0 {
		eW = q
		eX = u
		eY = v
		eZ = w
		e0 = x
		e1 = 174
		goto aa
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if g1 == 0 {
		iQ = q
		iR = cx
		iS = u
		iT = v
		iU = w
		iV = x
		goto a8
	}
	n = cx
	ez = -1
	cy = g1
	goto a3
a9:
	jo = hN
	jp = aQ
	jq = n
	jr = g
	js = r
	jt = j
	ju = o
	jv = 177
	jw = e
	jx = i
	jy = l
	jz = A
	goto cC
ab:
	iP = 0
	aj = iP
	ak = b
	al = f
	am = eT
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = eU
	as = t
	at = k
	au = eV
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = iP
	aC = V
	goto a
ba:
	eT = 0
	eU = j
	eV = cC
	goto ab
cK:
	nK = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nK
	nL = m.G1
	nM = m.G15
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_Format(m, nN, nL+36386, b)
	a = m.M
	goto a9
cL:
	nF = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nF
	nG = m.G1
	nH = m.G15
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_Format(m, nI, nG+65850, b+16)
	a = m.M
	eT = 0
	eU = j
	eV = 183
	goto ab
p:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g8 {
		goto bb
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g9
	if g9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	ha = 185
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[160])))
	aF = Fn8752(m, mQ)
	a = m.M
	if aF == 0 {
		eW = z
		eX = B
		eY = r
		eZ = j
		e0 = o
		e1 = ha
		goto aa
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mS = m.G12
	if mR == mS {
		goto cM
	}
	hf = -2147483646
	bA = aF
	eG = 0
	hg = cs
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eG
	s = Fn8758(m, bA, hg, hf)
	a = m.M
	Fn8733(m, eG)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hh {
		goto bc
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hi
	if hi != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bc:
	if s == 0 {
		eW = z
		eX = B
		eY = r
		eZ = j
		e0 = o
		e1 = ha
		goto aa
	}
	Fn8733(m, t)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hj + 1
cO:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cP
	}
	hk = 0
	ds = s
	dt = b
	du = f
	dv = d
	dw = c
	dx = h
	dy = g
	dz = j
	dA = s
	dB = k
	dC = 186
	dD = z
	dE = i
	dF = l
	dG = B
	dH = r
	dI = hk
	dJ = hk
	dK = o
	goto b7
cG:
	g6 = m.T0[cy].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if g6 != 0 {
		cz = ae
		A = g6
		goto cI
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto p
	}
	mM = m.G25
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = Fn8789(m, g7, mN)
	a = m.M
	if mO == 0 {
		iQ = z
		iR = n
		iS = B
		iT = r
		iU = j
		iV = o
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a4:
	*(*int32)(unsafe.Add(a, uint32(eC))) = g5 + 1
	eD = eC
	goto a5
cH:
	if g2 <= ae {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(n+16+ae<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < g4 {
		eD = eB
		goto a5
	}
	g5 = g4
	eC = eB
	goto a4
cM:
	eE = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hb {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hb + 1
cQ:
	hc = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hc {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hc + 1
cR:
	hd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hd {
		goto bd
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = he
	if he != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bd:
	hf = 3
	bA = eE
	eG = eF
	hg = b + 96
	goto cN
cP:
	hl = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[157])))
	mV = m.Env.PyDict_SetItem(m, aO, mU, d)
	a = m.M
	if !(hl <= mV) {
		c8 = s
		c9 = b
		da = f
		db = aO
		dc = d
		dd = c
		de = h
		df = g
		dg = j
		dh = s
		di = k
		dj = 186
		dk = z
		dl = i
		dm = l
		dn = B
		do = r
		dp = 0
		dq = hl
		dr = o
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	U = m.Env.PyObject_VectorcallMethod(m, mX, b+96, int32(-2147483646), int32(0))
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto be
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hn
	if hn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	ho = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ho {
		goto bf
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hp
	if hp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bf:
	if U == 0 {
		aV = 186
		aW = z
		aX = f
		aY = h
		aZ = g
		a0 = i
		a1 = l
		a2 = B
		a3 = r
		a4 = j
		a5 = s
		a6 = k
		a7 = o
		goto b
	}
	Fn8733(m, k)
	a = m.M
	hq = Fn8904(m, h, U)
	a = m.M
	if 0 <= hq {
		goto cS
	}
	eL = 187
	eM = h
bg:
	aV = eL
	aW = z
	aX = f
	aY = eM
	aZ = g
	a0 = i
	a1 = l
	a2 = B
	a3 = r
	a4 = j
	a5 = s
	a6 = U
	a7 = o
	goto b
cS:
	if hq == 0 {
		goto cT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hr + 1
cU:
	bf = z
	bg = b
	bh = f
	ci = d
	bi = c
	bj = s
	bk = h
	bl = g
	bm = i
	bn = l
	bo = B
	bp = r
	bq = j
	br = s
	bs = U
	bt = o
	goto aw
cT:
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
cV:
	ht = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ht {
		goto bh
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hu
	if hu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	hv = ga + 1
	if hv != 100 {
		t = s
		aL = z
		aM = f
		h = U
		aN = g
		u = B
		v = r
		w = j
		k = U
		x = o
		y = i
		p = l
		ga = hv
		goto b8
	}
	hw = 192
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[162])))
	aG = Fn8752(m, mZ)
	a = m.M
	if aG == 0 {
		goto ac
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m1 = m.G12
	if m0 == m1 {
		goto cW
	}
	bB = aG
	hB = -2147483647
	eJ = 0
	hC = cs
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eJ
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m3
	bC = Fn8758(m, bB, hC, hB)
	a = m.M
	Fn8733(m, eJ)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bi:
	if bC == 0 {
		goto ac
	}
	eK = 0
	Fn8800(m, bC, eK, eK, eK)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hF {
		goto ac
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hG
	if hG == 0 {
		m.Env.X_Py_Dealloc(m, bC)
		a = m.M
		eL = hw
		eM = U
		goto bg
	}
ac:
	eL = hw
	eM = U
	goto bg
cW:
	eH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hx {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hx + 1
cY:
	hy = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hy {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hy + 1
cZ:
	hz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hz {
		goto bj
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hA
	if hA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	bB = eH
	hB = 2
	eJ = eI
	hC = b + 96
	goto cX
a6:
	if hK == 0 {
		goto c0
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	if m5 != 0 {
		m6 = Fn8769(m, aE, A)
		a = m.M
		e = m6
		goto a7
	}
c0:
	m7 = Fn8770(m, aE, A)
	a = m.M
	e = m7
	goto a7
cJ:
	if z == 0 {
		goto ad
	}
	hO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hO {
		goto ad
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hP
	if hP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	hQ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[164])))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[165])))
	if hR < 1 {
		goto bk
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if m8 != 32 {
		goto bk
	}
	hS = m.G1
	hT = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[165]))) = hT
	aP = *(*int32)(unsafe.Add(a, uint32(hS+1033124+hT<<2)+uint32(_consts[166])))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(aP))) = d8
	m9 = m.Env.PyObject_Init(m, aP, cA)
	a = m.M
	m.Env.PyObject_GC_Track(m, aP)
	a = m.M
	aH = aP
c1:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = c
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hY + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = e
	hZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hZ + 1
c3:
	nb = m.G2
	bD = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[167])))
	nd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[168])))
	ne = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[169])))
	nf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[170])))
	ng = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
	aQ = Fn8906(m, nc, nb+4784, nd, aH, ne, nf, ng)
	a = m.M
	if aQ == 0 {
		bE = aH
		goto ae
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h0 {
		goto bl
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h1
	if h1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	if h3 == 0 {
		goto cK
	}
	C = m.T0[h3].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	if C == 0 {
		Fn8907(m)
		a = m.M
		goto a9
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		goto bm
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bm:
	if r == 0 {
		goto af
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h9 {
		goto af
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ia
	if ia != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	aR = 0
	nh = m.Env.PyDict_SetItem(m, i, A, C)
	a = m.M
	if aR <= nh {
		goto c4
	}
	e6 = n
	e7 = g
	e8 = j
	e9 = o
	fa = 178
	fb = e
	fc = i
	fd = l
	fe = A
	ff = C
	fg = aR
	goto aN
ae:
	cB = 177
	h4 = m.G1
	Fn8765(m, h4+33377, cB, h4+3787)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h5 {
		cJ = cB
		cK = e
		goto Z
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h6
	if h6 != 0 {
		cJ = cB
		cK = e
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	cJ = cB
	cK = e
	goto Z
bk:
	na = *(*int32)(unsafe.Add(a, uint32(cA)+152))
	hU = m.T0[na].(func(*base.Module, int32, int32) int32)(m, cA, 0)
	a = m.M
	if hU != 0 {
		aH = hU
		goto c1
	}
	hV = m.G5
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < hW {
		bE = hV
		goto ae
	}
	hX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hX))) = hW + 1
	bE = hX
	goto ae
c4:
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ib {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ib + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	V = m.Env.PyObject_VectorcallMethod(m, nj, b+96, int32(-2147483646), int32(0))
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ic {
		goto bn
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = id
	if id != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bn:
	if V == 0 {
		e6 = n
		e7 = g
		e8 = j
		e9 = o
		fa = 182
		fb = e
		fc = i
		fd = l
		fe = A
		ff = C
		fg = aR
		goto aN
	}
	if o == 0 {
		goto ag
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ie {
		goto ag
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ig
	if ig != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ih)+56))
	if eN == 0 {
		goto bo
	}
	nk = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if nk == 0 {
		goto bo
	}
	cC = 183
	ii = m.G5
	bF = m.Env.PySlice_New(m, V, ii, ii)
	a = m.M
	if bF == 0 {
		goto ba
	}
	nl = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	O = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ij {
		goto bp
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ik
	if ik != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bp:
	if O == 0 {
		goto ba
	}
	il = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nm = m.G14
	if il == nm {
		goto c6
	}
	nn = m.G13
	if il != nn {
		goto c7
	}
c6:
	im = *(*int32)(unsafe.Add(a, uint32(O)))
	if im <= 1073741823 {
		goto c8
	}
	cH = 0
	H = O
	bG = 0
ah:
	af = cH
	R = j
ai:
	if bG != 0 {
		goto c9
	}
	nq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nr = m.G14
	is = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if nq != nr {
		goto da
	}
	if is <= af {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ns+af<<2)))
	it = *(*int32)(unsafe.Add(a, uint32(eP)))
	if it < 1073741824 {
		iv = it
		eR = eP
		goto bq
	}
	eS = eP
br:
	cI = af + 1
	ag = eS
db:
	if R == 0 {
		goto aj
	}
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		goto aj
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	iC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+52))
	iE = *(*int32)(unsafe.Add(a, uint32(iC)+56))
	if iE == 0 {
		goto bs
	}
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	if iF == 0 {
		goto bs
	}
	nw = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, aD, C)
	a = m.M
	ah = nw
bt:
	if ah != 0 {
		goto dc
	}
	iK = 0
dd:
	aj = iK
	ak = b
	al = f
	am = H
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = ag
	as = t
	at = k
	au = 184
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = 0
	aC = V
	goto a
bo:
	goto cL
bu:
	if 1073741823 < eO {
		cH = cE
		H = cF
		bG = cG
		goto ah
	}
	ir = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ir
	if ir != 0 {
		cH = cE
		H = cF
		bG = cG
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cH = cE
	H = cF
	bG = cG
	goto ah
c7:
	cD = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if cD != 0 {
		goto de
	}
	ip = 0
	aj = O
	ak = b
	al = f
	am = ip
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = j
	as = t
	at = k
	au = cC
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = aR
	aB = ip
	aC = V
	goto a
c8:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = in
	io = 0
	cE = io
	eO = in
	cF = O
	cG = io
	goto bu
de:
	no = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(no)+112))
	if iq == 0 {
		aj = O
		ak = b
		al = f
		am = cD
		an = d
		ao = c
		Z = n
		ap = h
		aq = g
		ar = j
		as = t
		at = k
		au = cC
		av = e
		aw = i
		ax = l
		ay = A
		az = C
		aA = aR
		aB = 0
		aC = V
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(O)))
	cE = -1
	eO = np
	cF = cD
	cG = iq
	goto bu
q:
	iy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iy {
		z = e
		ae = cz
		B = A
		r = C
		j = R
		o = V
		goto X
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iz
	if iz != 0 {
		z = e
		ae = cz
		B = A
		r = C
		j = R
		o = V
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = e
	ae = cz
	B = A
	r = C
	j = R
	o = V
	goto X
c9:
	iw = m.T0[bG].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if iw != 0 {
		cI = af
		ag = iw
		goto db
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto q
	}
	nt = m.G25
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = Fn8789(m, ix, nu)
	a = m.M
	if nv == 0 {
		eT = H
		eU = R
		eV = cC
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bq:
	*(*int32)(unsafe.Add(a, uint32(eR))) = iv + 1
	eS = eR
	goto br
da:
	if is <= af {
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(H+16+af<<2)))
	iu = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < iu {
		eS = eQ
		goto br
	}
	iv = iu
	eR = eQ
	goto bq
bs:
	if iD == 0 {
		goto df
	}
	nx = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	if nx != 0 {
		ny = Fn8769(m, aD, C)
		a = m.M
		ah = ny
		goto bt
	}
df:
	nz = Fn8770(m, aD, C)
	a = m.M
	ah = nz
	goto bt
dg:
	nE = m.Env.PyDict_SetItem(m, l, aI, ah)
	a = m.M
	if 0 <= nE {
		goto dh
	}
	aj = ah
	ak = b
	al = f
	am = H
	an = d
	ao = c
	Z = n
	ap = h
	aq = g
	ar = ag
	as = t
	at = k
	au = 184
	av = e
	aw = i
	ax = l
	ay = A
	az = C
	aA = 0
	aB = aI
	aC = V
	goto a
dc:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(iG)+56))
	if iI == 0 {
		goto bv
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	if iJ == 0 {
		goto bv
	}
	nA = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, aD, ag)
	a = m.M
	aI = nA
bw:
	if aI != 0 {
		goto dg
	}
	iK = ah
	goto dd
bv:
	if iH == 0 {
		goto di
	}
	nB = *(*int32)(unsafe.Add(a, uint32(iH)+12))
	if nB != 0 {
		nC = Fn8769(m, aD, ag)
		a = m.M
		aI = nC
		goto bw
	}
di:
	nD = Fn8770(m, aD, ag)
	a = m.M
	aI = nD
	goto bw
dh:
	iL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iL {
		goto bx
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iM
	if iM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bx:
	iN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iN {
		af = cI
		R = ag
		goto ai
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iO
	if iO != 0 {
		af = cI
		R = ag
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	af = cI
	R = ag
	goto ai
cz:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto dj
	}
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, i0, nS)
	a = m.M
	if nT == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	i1 = Fn8768(m, e2)
	a = m.M
	if i1 == 0 {
		goto a1
	}
	X = i1
	goto aW
aX:
	if i3 == 0 {
		goto dk
	}
	nV = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	if nV != 0 {
		nW = Fn8769(m, cM, W)
		a = m.M
		aS = nW
		goto aY
	}
dk:
	nX = Fn8770(m, cM, W)
	a = m.M
	aS = nX
	goto aY
dl:
	jm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jm {
		g = W
		ad = cL
		goto T
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jn
	if jn != 0 {
		g = W
		ad = cL
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	g = W
	ad = cL
	goto T
cA:
	nY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nZ = m.G12
	if nY == nZ {
		goto dm
	}
	bI = X
	jb = -2147483647
	jc = cs
	bd = 0
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = Fn8758(m, bI, jc, jb)
	a = m.M
	if bd == 0 {
		goto ak
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jd {
		goto ak
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = je
	if je != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	jf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jf {
		goto by
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jg
	if jg != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
by:
	jh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jh {
		goto bz
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ji
	if ji != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bz:
	if be == 0 {
		jA = i6
		goto a0
	}
	jj = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n1 = m.Env.PyObject_SetItem(m, n0, W, be)
	a = m.M
	if jj <= n1 {
		goto dl
	}
	jk = jj
	jl = be
	goto cB
dm:
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < i7 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = i7 + 1
do:
	i8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < i8 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = i8 + 1
dp:
	i9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i9 {
		goto bA
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ja
	if ja != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bA:
	bI = e3
	jb = 2
	jc = b + 96
	bd = e4
	goto dn
aL:
	if jG == 0 {
		goto dq
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	if n3 != 0 {
		n4 = Fn8769(m, aE, I)
		a = m.M
		D = n4
		goto aM
	}
dq:
	n5 = Fn8770(m, aE, I)
	a = m.M
	D = n5
	goto aM
dr:
	n8 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	if jS != 0 {
		fh = -1
		J = cO
		cP = jS
		goto Q
	}
	kn = f
	ko = cO
	kp = jP
	goto aO
cm:
	if q == 0 {
		goto al
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jJ {
		goto al
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jK
	if jK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	jL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n6 = m.G14
	if jL == n6 {
		goto ds
	}
	n7 = m.G13
	if jL != n7 {
		goto dt
	}
ds:
	jM = 0
	jN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jN {
		fh = jM
		J = D
		cP = jM
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jN + 1
	jO = 0
	fh = jO
	J = D
	cP = jO
	goto Q
dt:
	jP = 163
	cO = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cO != 0 {
		goto dr
	}
	jQ = jP
	jR = D
	goto cn
n:
	j0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j0 {
		q = D
		f = S
		Q = I
		ac = cN
		goto O
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j1
	if j1 != 0 {
		q = D
		f = S
		Q = I
		ac = cN
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = D
	f = S
	Q = I
	ac = cN
	goto O
co:
	jY = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if jY != 0 {
		Y = jY
		cQ = ai
		goto cq
	}
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto n
	}
	oc = m.G25
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = Fn8789(m, jZ, od)
	a = m.M
	if oe != 0 {
		goto du
	}
	kn = S
	ko = J
	kp = 163
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(fk))) = jX + 1
	fl = fk
	goto aQ
cp:
	if jU <= ai {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(J+16+ai<<2)))
	jW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < jW {
		fl = fj
		goto aQ
	}
	jX = jW
	fk = fj
	goto aP
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aR:
	if j5 == 0 {
		goto dv
	}
	og = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	if og != 0 {
		oh = Fn8769(m, cR, Y)
		a = m.M
		G = oh
		goto aS
	}
dv:
	oi = Fn8770(m, cR, Y)
	a = m.M
	G = oi
	goto aS
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+52))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+56))
	if ka == 0 {
		goto bB
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if kb == 0 {
		goto bB
	}
	oj = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	P = oj
bC:
	if P != 0 {
		goto dw
	}
	cU = G
	cV = Y
	cW = J
	cX = F
	cY = I
	cZ = w
	c0 = x
	c1 = fm
	c2 = D
	c3 = y
	c4 = p
	c5 = u
	c6 = v
	c7 = e5
	goto l
bB:
	if j9 == 0 {
		goto dx
	}
	ok = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	if ok != 0 {
		ol = Fn8769(m, d, I)
		a = m.M
		P = ol
		goto bC
	}
dx:
	om = Fn8770(m, d, I)
	a = m.M
	P = om
	goto bC
dw:
	on = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oo = m.G14
	if on != oo {
		goto dy
	}
	kc = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if kc <= cS {
		goto bD
	}
	if cS <= kc>>1 {
		goto bD
	}
	kd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kd {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kd + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cS + 1
	op = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(op+cS<<2))) = P
d:
	kj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kj {
		goto bE
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kk
	if kk != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bE:
	kl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kl {
		ai = cQ
		S = Y
		goto R
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = km
	if km != 0 {
		ai = cQ
		S = Y
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ai = cQ
	S = Y
	goto R
dA:
	kh = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kh {
		goto d
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ki
	if ki != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto d
bF:
	aj = G
	ak = b
	al = Y
	am = J
	an = d
	ao = c
	Z = F
	ap = h
	aq = I
	ar = w
	as = t
	at = k
	au = fm
	av = D
	aw = y
	ax = p
	ay = u
	az = v
	aA = P
	aB = kg
	aC = x
	goto a
dy:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	kf = 0
	cT = m.Env.PyObject_VectorcallMethod(m, os, b+96, int32(-2147483646), kf)
	a = m.M
	if cT != 0 {
		goto dA
	}
	kg = kf
	goto bF
bD:
	ke = 0
	oq = m.Env.PyList_Append(m, G, P)
	a = m.M
	if oq < ke {
		kg = ke
		goto bF
	}
	goto d
	goto d
}
