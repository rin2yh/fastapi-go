//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn727(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, mp, b, eW, eX, bV, mq, mr, aw, ms, mt, c, c8, eY, mu, mv int32
	var eZ, e0, e1, mw, mx, my, mz, mA, mB, mC, mD, mE, c9, e2, mF, mG int32
	var e3, e4, mH, j, da, mI, mJ, mK, e5, e6, e7, e8, mL, bk, db, e9 int32
	var fa, aW, mM, bW, fb, fc, dc, mN, mO, dd, k, X, J, mP, de, ax int32
	var mQ, fd, df, fe, dg, ff, mR, bX, l, n, fg, fh, mS, dh, mT, bl int32
	var fi, fj, mU, mV, mW, di, ay, mX, fk, mY, fl, mZ, m0, u, fm, fn int32
	var aX, m1, m2, bY, bZ, fo, fp, fq, fr, aY, bm, fs, ft, m3, m4, Y int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, m5, fE, fF, m6, dj, m7 int32
	var bn, fG, fH, m8, m9, na, dk, az, nb, fI, nc, fJ, nd, ne, v, dl int32
	var fK, fL, nf, ng, aZ, a0, fM, fN, dm, fO, fP, aA, Z, b0, b1, fQ int32
	var dn, fR, fS, fT, fU, fV, b2, nh, fW, do, dp, aa, ni, fX, b3, b4 int32
	var fY, fZ, f0, f1, f2, f3, w, b5, f4, f5, ab, f6, b6, f7, f8, f9 int32
	var b7, ga, gb, gc, b8, gd, ge, b9, gf, gg, ca, gh, gi, ac, cb, gj int32
	var a1, gk, a2, gl, K, d, gm, nj, dq, nk, bo, gn, gp, nl, nm, nn int32
	var gq, dr, aB, no, gr, np, gs, nq, nr, e, gt, gu, ns, nt, nu, nv int32
	var gv, nw, gw, ds, gx, dt, du, gy, gz, dv, gA, nx, bp, gB, dw, dx int32
	var gC, ny, gD, dy, a3, nz, nA, nB, cc, dz, gE, dA, gF, nC, gG, dB int32
	var gH, nD, gI, bq, dC, nE, cd, gJ, gK, gL, nF, nG, ce, gM, gN, gO int32
	var gP, gQ, gR, br, gS, L, nH, dD, aC, nI, gT, dE, gU, dF, gV, nJ int32
	var cf, o, r, gW, gX, nK, dG, nL, bs, gY, gZ, nM, nN, nO, dH, aD int32
	var nP, g0, nQ, g1, nR, nS, x, g2, g3, nT, nU, cg, ch, g4, g5, g6 int32
	var g7, bt, a4, g8, g9, nV, nW, ad, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, nX, dI, nY, bu, hl, hm, nZ, n0, n1, dJ, aE, n2, hn int32
	var n3, ho, n4, n5, y, dK, hp, hq, n6, n7, a5, a6, hr, hs, dL, ht int32
	var hu, ae, ci, aF, cj, hv, dM, hw, hx, hy, hz, hA, ck, n8, af, n9 int32
	var dN, dO, hB, hC, dP, hD, hE, dQ, hF, hG, hH, cl, hI, hJ, hK, hL int32
	var hM, hN, hO, N, cm, hP, hQ, hR, cn, hS, hT, hU, co, hV, hW, cp int32
	var hX, hY, cq, hZ, h0, ag, dR, h1, a7, h2, a8, h3, f, O, h4, oa int32
	var dS, ob, bv, h5, h6, oc, od, oe, h7, dT, aG, of, h8, og, h9, oh int32
	var oi, g, ia, ib, oj, ok, ol, om, ic, on, id, dU, ie, dV, dW, ig int32
	var ih, dX, ii, oo, bw, ij, dY, dZ, ik, op, il, d0, a9, oq, or, os int32
	var cr, d1, im, d2, in, ot, io, d3, ip, ou, iq, bx, d4, ov, cs, ir int32
	var is, it, ow, ox, ct, iu, iv, iw, ix, iy, iz, by, iA, P, oy, d5 int32
	var aH, oz, iB, d6, iC, d7, iD, oA, cu, z, A, iE, iF, oB, d8, oC int32
	var bz, iG, iH, oD, oE, oF, iI, Q, oG, iJ, oH, iK, oI, oJ, B, cv int32
	var iL, iM, oK, oL, ba, oM, oN, cw, d9, iN, iO, iP, iQ, bb, iR, iS int32
	var iT, oO, oP, aI, iU, oQ, cx, iV, iW, iX, iY, iZ, i0, i1, i2, oR int32
	var i3, oS, ea, oT, bA, i4, i5, oU, oV, oW, i6, R, oX, i7, oY, i8 int32
	var oZ, o0, C, i9, ja, o1, o2, bc, bB, jb, jc, eb, jd, je, ah, cy int32
	var aJ, cz, jf, aK, jg, jh, ji, jj, cA, jk, o3, ec, o4, bC, jl, jm int32
	var o5, o6, o7, jn, S, o8, jo, o9, jp, pa, pb, D, jq, jr, pc, pd int32
	var bd, bD, js, jt, ed, ju, jv, aL, ai, cB, cC, jw, ee, jx, jy, jz int32
	var jA, ef, cD, jB, bE, pe, eg, eh, jC, jD, ei, jE, jF, ej, jG, jH int32
	var ek, jI, jJ, el, jK, jL, em, jM, jN, cE, cF, p, s, q, cG, jO int32
	var jP, jQ, jR, jS, jT, jU, cH, jV, jW, cI, jX, jY, aj, en, jZ, be int32
	var j0, bf, j1, T, h, j2, pf, eo, pg, bF, j3, j4, ph, pi, pj, j5 int32
	var U, pk, j6, pl, j7, pm, pn, i, j8, j9, ka, po, pp, pq, pr, kb int32
	var ps, kc, ep, kd, eq, er, ke, kf, es, kg, pt, bG, kh, et, eu, ki int32
	var pu, kj, ev, bg, pv, pw, px, cJ, ew, kk, ex, kl, py, km, ey, kn int32
	var pz, ko, bH, ez, pA, cK, kp, kq, pB, pC, cL, kr, ks, kt, ku, kv int32
	var kw, aM, cM, pD, eA, pE, bI, kx, ky, pF, pG, pH, kz, V, pI, kA int32
	var pJ, kB, pK, pL, W, cN, kC, kD, kE, pM, pN, bJ, bK, kF, kG, eB int32
	var kH, kI, aN, ak, cO, cP, kJ, eC, kK, kL, kM, kN, eD, kO, cQ, pO int32
	var aO, kP, eE, kQ, kR, eF, kS, kT, eG, kU, kV, eH, kW, kX, eI, kY int32
	var kZ, eJ, k0, k1, eK, k2, k3, eL, k4, k5, eM, k6, k7, k8, cR, k9 int32
	var la, lb, lc, ld, le, lf, al, lg, cS, lh, li, lj, lk, ll, lm, ln int32
	var E, lo, cT, lp, lq, lr, ls, lt, lu, eN, eO, lv, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, lw, cU, lx, ly, lz, lA, lB, lC, eP, eQ, eR int32
	var am, an, ao, ap, aq, lD, cV, lE, lF, lG, lH, lI, lJ, eS, eT, eU int32
	var ar, as, at, au, av, lK, cW, lL, lM, lN, lO, lP, lQ, eV, cX, bU int32
	var F, aP, G, aQ, H, I, aR, cY, lR, lS, cZ, lT, lU, c0, lV, lW int32
	var c1, lX, lY, c2, lZ, l1, c3, l2, l3, c4, l4, l5, c5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, c6, me, mf, mg, mh, mi, bh, bi, bj, aS, aT int32
	var aU, mj, mk, c7, aV, ml, mm int32
	var pP, pQ, mn, mo int64
	var pR float64
	_, _, _ = nG, ox, pC
	t = 0
	mp = m.G0
	b = mp - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	eW = 103
	eX = m.Env.PyObject_Size(m, l0)
	a = m.M
	if eX == -1 {
		goto a4
	}
	bV = m.Env.PyLong_FromSsize_t(m, eX&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	if bV == 0 {
		goto a4
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	mr = m.G27
	if mq == mr {
		c = bV
		goto cn
	}
	aw = 0
	ms = Fn728(m, b+44)
	a = m.M
	if ms < aw {
		F = aw
		aP = eW
		G = aw
		aQ = aw
		H = aw
		I = aw
		aR = aw
		goto c
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = mt
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c8&1 != 0 {
		goto co
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mu = m.G27
	mv = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[0])))
	if eY != mu {
		goto cp
	}
	e0 = c8 & 2
	e1 = int32(uint32(c8) >> 3)
	if e1 == 1 {
		goto cq
	}
	if e1 != 2 {
		goto cr
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	mn = pP<<30 | pQ
	if e0 != 0 {
		goto cs
	}
	mo = 0 - mn
ct:
	mw = m.Env.PyLong_FromLongLong(m, mo+4)
	a = m.M
	j = mw
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	da = 0
	if j == da {
		eV = da
		goto z
	}
	mI = m.G5
	if j != mI {
		goto cu
	}
	bW = 2147483647
A:
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto a5
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a5:
	dc = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	dd = m.Env.PySequence_GetSlice(m, mO, dc, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dd
	if dd == dc {
		eV = dc
		goto z
	}
	k = dd
a6:
	X = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(J)+92))
	de = mP
cv:
	ax = *(*int32)(unsafe.Add(a, uint32(de)))
	if ax == 0 {
		goto cw
	}
	mQ = m.G5
	if ax != mQ {
		goto cx
	}
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if fd != 0 {
		de = fd
		goto cv
	}
	df = 0
	bX = df
	l = df
	n = df
cy:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fg
	fh = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[3])))
	mT = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mS, dh, mT)
	a = m.M
	if bl == fg {
		goto cz
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fi + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bl
	ay = bl
cB:
	mX = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[4])))
	mY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	if fl == 0 {
		goto cC
	}
	mZ = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, ay, fk)
	a = m.M
	u = mZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		goto cE
	}
	w = 107
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == 0 {
		ab = w
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f4 {
		ab = w
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f5
	if f5 != 0 {
		ab = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	ab = w
e:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == f6 {
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < f7 {
		goto B
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = f8
	if f8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b7 == f9 {
		goto C
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ga {
		goto C
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gb
	if gb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gc
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if b8 == gc {
		goto D
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gd {
		goto D
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ge
	if ge != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b9 == 0 {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gf {
		goto E
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gg
	if gg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ca == 0 {
		goto F
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gh {
		goto F
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gi
	if gi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	ac = *(*int32)(unsafe.Add(a, uint32(J)+88))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	if ac != 0 {
		goto cF
	}
	gj = 0
	K = gj
	d = gj
G:
	gm = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[2])))
	dq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[5])))
	nk = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nj, dq, nk)
	a = m.M
	if bo == 0 {
		goto cG
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gn + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	aB = bo
cI:
	no = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[6])))
	np = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if gs == 0 {
		goto cJ
	}
	nq = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, aB, gr)
	a = m.M
	e = nq
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	if e == 0 {
		goto a7
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if d == e {
		cd = 1
		goto H
	}
	ns = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+84))
	if -1 < nt {
		goto I
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if nu&64 == 0 {
		goto I
	}
	nv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nv)+84))
	if -1 < gv {
		goto a9
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if nw&64 == 0 {
		goto a9
	}
	gw = 1
	if d == e {
		bp = gw
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ds == 0 {
		goto cL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if 1 <= gx {
		goto cM
	}
	gB = 0
cN:
	cd = gB
H:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gJ {
		goto ba
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	if ac == gL {
		goto bb
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if nF == K {
		goto bb
	}
	nG = m.Env.PyException_SetTraceback(m, ac, K)
	a = m.M
bb:
	ce = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = ac
	if ce == 0 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gM {
		goto J
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = gN
	if gN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
J:
	if d == 0 {
		goto K
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto K
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto L
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gR
	if gR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if cd == br {
		eS = br
		eT = ab
		goto M
	}
	gS = m.G1
	Fn619(m, gS+79837, ab, gS+2155)
	a = m.M
	Fn723(m, J, b+44, b+32, b+24)
	a = m.M
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	dD = nH
cO:
	aC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if aC == 0 {
		goto cP
	}
	nI = m.G5
	if aC != nI {
		goto cQ
	}
cP:
	gT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if gT != 0 {
		dD = gT
		goto cO
	}
	dE = 0
	cf = dE
	o = dE
	r = dE
cR:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gW
	gX = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[2])))
	dG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[3])))
	nL = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dG, nL)
	a = m.M
	if bs == gW {
		goto cS
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	aD = bs
cU:
	nP = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[4])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if g1 == 0 {
		goto cV
	}
	nR = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, aD, g0)
	a = m.M
	x = nR
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	if x == 0 {
		N = 118
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bc
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	nT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	nU = m.G32
	if nT == nU {
		goto cX
	}
	bt = x
	a4 = 0
	g8 = X
	g9 = -2147483647
cY:
	nV = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	nW = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if ad == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ha {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ha + 1
cZ:
	hb = m.Env.PyObject_Vectorcall(m, bt, g8, g9, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hb
	if a4 == 0 {
		goto N
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto N
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
be:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hi
	if hb == hi {
		goto u
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hj
	hk = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[2])))
	dI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[8])))
	nY = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nX, dI, nY)
	a = m.M
	if bu == hj {
		goto c0
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hl {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = hl + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	aE = bu
c2:
	n2 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[9])))
	n3 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if ho == 0 {
		goto c3
	}
	n4 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aE, hn)
	a = m.M
	y = n4
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	dK = 119
	if y == 0 {
		N = dK
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hp {
		goto bf
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hq
	if hq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n7 = m.G32
	if n6 == n7 {
		goto c5
	}
	ae = 0
	ci = -2147483648
	aF = y
	cj = X
O:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	dM = Fn611(m, aF, cj, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dM
	if ae == hv {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hw {
		goto P
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hx
	if hx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hy {
		goto bg
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hz
	if hz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bg:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hA
	if dM == hA {
		N = dK
		goto b
	}
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ck == 0 {
		N = dK
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(n8))) = dM
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	if af == 0 {
		N = 118
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = ck
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = n9
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hB {
		goto bh
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hC
	if hC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hD {
		goto bi
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = hE
	if hE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bj:
	hH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cf
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hI
	if cl == hI {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto R
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if r == 0 {
		E = af
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hN {
		E = af
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hO
	if hO == 0 {
		ln = af
		goto bk
	}
	E = af
f:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = bX
	if cT == 0 {
		goto S
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lp {
		goto S
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lq
	if lq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
S:
	if l == 0 {
		goto T
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lr {
		goto T
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ls
	if ls != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	if n == 0 {
		bh = E
		bi = c
		bj = k
		goto v
	}
	lt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lt {
		bh = E
		bi = c
		bj = k
		goto v
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lu
	if lu != 0 {
		bh = E
		bi = c
		bj = k
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bh = E
	bi = c
	bj = k
v:
	if bi == 0 {
		c7 = bh
		aV = bj
		goto U
	}
	aS = bh
	aT = bi
	aU = bj
w:
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mj {
		c7 = aS
		aV = aU
		goto U
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mk
	if mk != 0 {
		c7 = aS
		aV = aU
		goto U
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c7 = aS
	aV = aU
U:
	if aV == 0 {
		goto V
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ml {
		goto V
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mm
	if mm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	m.G0 = b + 48
	return c7
c:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cY == 0 {
		goto W
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lR {
		goto W
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lS
	if lS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
W:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cZ == 0 {
		goto X
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lT {
		goto X
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lU
	if lU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c0 == 0 {
		goto Y
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lV {
		goto Y
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lW
	if lW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
Y:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c1 == 0 {
		goto Z
	}
	lX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lX {
		goto Z
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lY
	if lY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c2 == 0 {
		goto aa
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lZ {
		goto aa
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l1
	if l1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c3 == 0 {
		goto ab
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l2 {
		goto ab
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l3
	if l3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ab:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c4 == 0 {
		goto ac
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < l4 {
		goto ac
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = l5
	if l5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c5 == 0 {
		goto ad
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l6 {
		goto ad
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = l7
	if l7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ad:
	if G == 0 {
		goto ae
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l8 {
		goto ae
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = l9
	if l9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	if I == 0 {
		goto af
	}
	ma = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ma {
		goto af
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mb
	if mb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if H == 0 {
		goto ag
	}
	mc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mc {
		goto ag
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = md
	if md != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c6 == 0 {
		goto ah
	}
	me = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < me {
		goto ah
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mf
	if mf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ah:
	if F == 0 {
		goto ai
	}
	mg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mg {
		goto ai
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mh
	if mh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	mi = m.G1
	Fn619(m, mi+79837, aP, mi+2155)
	a = m.M
	bh = 0
	bi = aQ
	bj = aR
	goto v
a4:
	bU = 0
	F = t
	aP = eW
	G = bU
	aQ = bU
	H = bU
	I = bU
	aR = bU
	goto c
z:
	cX = 0
	F = eV
	aP = 104
	G = cX
	aQ = c
	H = cX
	I = cX
	aR = cX
	goto c
cq:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e0 != 0 {
		goto c6
	}
	e4 = 0 - e3
c7:
	mH = m.Env.PyLong_FromLong(m, e4+4)
	a = m.M
	j = mH
	goto t
co:
	mE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[10])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e2 {
		k = c9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e2 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[10])))
	k = mG
	goto a6
cp:
	mB = m.G25
	if eY != mB {
		goto c8
	}
	pR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mC = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(4), pR))
	a = m.M
	j = mC
	goto t
cr:
	mx = m.G27
	my = *(*int32)(unsafe.Add(a, uint32(mx)+48))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+4))
	mA = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, eZ, c)
	a = m.M
	j = mA
	goto t
cs:
	mo = mn
	goto ct
c8:
	mD = m.Env.PyNumber_Subtract(m, eZ, c)
	a = m.M
	j = mD
	goto t
c6:
	e4 = e3
	goto c7
cu:
	mJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+87)))
	if mK&1 == 0 {
		goto c9
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e6 = int32(uint32(e5) >> 3)
	switch e6 {
	case 0:
		bW = e6
		goto A
	case 1:
		goto da
	default:
	}
	mL = m.Env.PyLong_AsSsize_t(m, j)
	a = m.M
	aW = mL
x:
	if aW != -1 {
		bW = aW
		goto A
	}
db:
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM != 0 {
		eV = da
		goto z
	}
	bW = -1
	goto A
c9:
	bk = m.Env.PyNumber_Index(m, j)
	a = m.M
	if bk == 0 {
		goto db
	}
	db = Fn716(m, bk)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e9 {
		aW = db
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fa
	if fa != 0 {
		aW = db
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aW = db
	goto x
da:
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e5&2 != 0 {
		goto dc
	}
	e8 = e7
dd:
	aW = e8
	goto x
dc:
	e8 = 0 - e7
	goto dd
cx:
	fe = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fe {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe + 1
de:
	dg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ff {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = ff + 1
df:
	mR = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	bX = ax
	l = dg
	n = mR
	goto cy
cz:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto bl
	}
	mU = m.G20
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_GivenExceptionMatches(m, fj, mV)
	a = m.M
	if mW != 0 {
		goto dg
	}
	ab = 107
	goto e
bl:
	di = Fn622(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di
	if di != 0 {
		ay = di
		goto cB
	}
	ab = 107
	goto e
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
cC:
	m0 = m.Env.PyObject_GetAttr(m, ay, fk)
	a = m.M
	u = m0
	goto cD
cE:
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fm {
		goto bm
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fn
	if fn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bm:
	aX = m.Env.PyNumber_Add(m, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	if aX == 0 {
		ab = 107
		goto e
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m2 = m.G32
	if m1 == m2 {
		goto dh
	}
	aY = 0
	bm = u
	fs = X
	ft = -2147483647
di:
	m3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Y == 0 {
		goto dj
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fu {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu + 1
dk:
	fv = m.Env.PyObject_Vectorcall(m, bm, fs, ft, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fv
	if aY == 0 {
		goto aj
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto bn
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz
	if fz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fA {
		goto bo
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fB
	if fB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fC {
		goto bp
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fD
	if fD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if fv != 0 {
		goto dl
	}
dj:
	w = 107
	goto d
dh:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fo {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fo + 1
dm:
	fp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fp {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fp + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto bq
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	aY = bY
	bm = bZ
	fs = b
	ft = 2
	goto di
dl:
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if m5&1 != 0 {
		goto do
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fE
	fF = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[2])))
	dj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[8])))
	m7 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, m6, dj, m7)
	a = m.M
	if bn == fE {
		goto dp
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fG + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	az = bn
dr:
	nb = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[11])))
	nc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if fJ == 0 {
		goto ds
	}
	nd = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, az, fI)
	a = m.M
	v = nd
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	dl = 108
	if v == 0 {
		w = dl
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fK {
		goto br
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fL
	if fL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ng = m.G32
	if nf == ng {
		goto du
	}
	aA = v
	Z = 0
	b0 = X
	b1 = -2147483648
ak:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	dn = Fn611(m, aA, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if Z == fQ {
		goto al
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto al
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fT {
		goto bs
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fU
	if fU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	if dn == fV {
		w = dl
		goto d
	}
	b2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	if b2 == 0 {
		w = dl
		goto d
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(nh))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dp = b2
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	if aa != 0 {
		goto dw
	}
	w = 107
	goto d
am:
	w = 108
	goto d
do:
	fW = 0
	do = m.Env.PyList_New(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	if do == fW {
		goto am
	}
	dp = do
	goto dv
dp:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto bt
	}
	m8 = m.G20
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_GivenExceptionMatches(m, fH, m9)
	a = m.M
	if na != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto am
bt:
	dk = Fn622(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	if dk == 0 {
		goto am
	}
	az = dk
	goto dr
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
ds:
	ne = m.Env.PyObject_GetAttr(m, az, fI)
	a = m.M
	v = ne
	goto dt
du:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fM {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fM + 1
dy:
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fN + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	dm = 1
	fO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fO {
		aA = a0
		Z = aZ
		b0 = b
		b1 = dm
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fP
	if fP != 0 {
		aA = a0
		Z = aZ
		b0 = b
		b1 = dm
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aA = a0
	Z = aZ
	b0 = b
	b1 = dm
	goto ak
dw:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dp
	ni = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = ni
	fX = *(*int32)(unsafe.Add(a, uint32(J)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bX
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	if b3 == b4 {
		goto an
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fY {
		goto an
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fZ
	if fZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
an:
	if l == 0 {
		goto ao
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	if n == 0 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f2 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f3
	if f3 != 0 {
		aS = aa
		aT = c
		aU = k
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aa
	aT = c
	aU = k
	goto w
cF:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	gk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gk {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gk + 1
dA:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	if a2 == 0 {
		K = 0
		d = a1
		goto G
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gl {
		K = a2
		d = a1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gl + 1
	K = a2
	d = a1
	goto G
h:
	lK = *(*int32)(unsafe.Add(a, uint32(J)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = bX
	if cW == 0 {
		goto ap
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lL {
		goto ap
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lM
	if lM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ap:
	if l == 0 {
		goto aq
	}
	lN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lN {
		goto aq
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lO
	if lO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	if n == 0 {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lP {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lQ
	if lQ != 0 {
		F = ar
		aP = as
		G = at
		aQ = c
		H = au
		I = av
		aR = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = ar
	aP = as
	G = at
	aQ = c
	H = au
	I = av
	aR = k
	goto c
M:
	eU = 0
	ar = eS
	as = eT
	at = eU
	au = eU
	av = eU
	goto h
a7:
	eS = 0
	eT = 110
	goto M
cG:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto bu
	}
	nl = m.G20
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, gp, nm)
	a = m.M
	if nn != 0 {
		goto dB
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gq
	eS = gq
	eT = 110
	goto M
bu:
	dr = Fn622(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dr
	if dr == 0 {
		goto a7
	}
	aB = dr
	goto cI
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
cJ:
	nr = m.Env.PyObject_GetAttr(m, aB, gr)
	a = m.M
	e = nr
	goto cK
I:
	nE = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	cd = nE
	goto H
a9:
	if gv&67108864 == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= dw {
		goto dC
	}
	dC = 0
bv:
	cd = dC
	goto H
g:
	gB = bp
	goto cN
cL:
	dv = d
dD:
	if dv == 0 {
		goto dE
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gA != e {
		dv = gA
		goto dD
	}
	bp = gw
	goto g
cM:
	dt = ds + 16
	du = gx + -1
dF:
	gy = *(*int32)(unsafe.Add(a, uint32(dt)))
	gz = base.B2i32(gy == e)
	if gy == e {
		bp = gz
		goto g
	}
	if du != 0 {
		dt = dt + 4
		du = du + -1
		goto dF
	}
	bp = gz
	goto g
dE:
	nx = m.G23
	bp = base.B2i32(e == nx)
	goto g
dC:
	dx = e + 16
	gC = dw
dG:
	ny = *(*int32)(unsafe.Add(a, uint32(dx)))
	if d == ny {
		goto dH
	}
	gD = gC + -1
	if gD != 0 {
		dx = dx + 4
		gC = gD
		goto dG
	}
	dy = 0
dI:
	a3 = *(*int32)(unsafe.Add(a, uint32(e+16+dy<<2)))
	nz = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+84))
	if -1 < nA {
		goto i
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if nB&64 == 0 {
		goto i
	}
	cc = 1
	if d == a3 {
		bq = cc
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if dz == 0 {
		goto dJ
	}
	gE = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if gE < 1 {
		goto i
	}
	dA = dz + 16
	gF = gE
dK:
	nC = *(*int32)(unsafe.Add(a, uint32(dA)))
	if nC == a3 {
		bq = cc
		goto j
	}
	gG = gF + -1
	if gG == 0 {
		goto i
	}
	dA = dA + 4
	gF = gG
	goto dK
dH:
	dC = 1
	goto bv
j:
	dC = bq
	goto bv
dL:
	bq = 0
	goto j
i:
	gI = dy + 1
	if gI != dw {
		dy = gI
		goto dI
	}
	goto dL
dJ:
	dB = d
dM:
	if dB == 0 {
		goto dN
	}
	gH = *(*int32)(unsafe.Add(a, uint32(dB)+128))
	if gH != a3 {
		dB = gH
		goto dM
	}
	bq = cc
	goto j
dN:
	nD = m.G23
	if a3 == nD {
		bq = cc
		goto j
	}
	goto i
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gU {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gU + 1
dO:
	dF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gV + 1
dP:
	nJ = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	cf = aC
	o = dF
	r = nJ
	goto cR
k:
	lD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = cf
	if cV == 0 {
		goto ar
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lE {
		goto ar
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lF
	if lF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ar:
	if o == 0 {
		goto as
	}
	lG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lG {
		goto as
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lH
	if lH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	if r == 0 {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	lI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lI {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lJ
	if lJ != 0 {
		ar = am
		as = an
		at = ao
		au = ap
		av = aq
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ar = am
	as = an
	at = ao
	au = ap
	av = aq
	goto h
at:
	eR = 0
	am = eP
	an = eQ
	ao = eR
	ap = eR
	aq = eR
	goto k
bw:
	eP = 0
	eQ = 121
	goto at
bx:
	lw = *(*int32)(unsafe.Add(a, uint32(P)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = cu
	if cU == 0 {
		goto au
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lx {
		goto au
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ly
	if ly != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
au:
	if z == 0 {
		goto av
	}
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lz {
		goto av
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lA
	if lA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if A == 0 {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	lB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lB {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lC
	if lC != 0 {
		am = bP
		an = bQ
		ao = bR
		ap = bS
		aq = bT
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	am = bP
	an = bQ
	ao = bR
	ap = bS
	aq = bT
	goto k
l:
	bP = bL
	bQ = bM
	bR = 0
	bS = bN
	bT = bO
	goto bx
aw:
	lv = 0
	bL = eN
	bM = eO
	bN = lv
	bO = lv
	goto l
by:
	eN = 0
	eO = 130
	goto aw
bz:
	eN = aM
	eO = 136
	goto aw
bk:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	E = ln
	goto f
b:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cm == 0 {
		goto ax
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hP {
		goto ax
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hQ
	if hQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ax:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cn == hR {
		goto ay
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ay:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hU
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if co == hU {
		goto az
	}
	hV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
az:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cp == 0 {
		goto aA
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hX {
		goto aA
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hY
	if hY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aA:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		goto aB
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(L)+88))
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	if ag != 0 {
		goto dQ
	}
	h1 = 0
	f = h1
	O = h1
aC:
	h4 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[2])))
	dS = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[5])))
	ob = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oa, dS, ob)
	a = m.M
	if bv == 0 {
		goto dR
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	aG = bv
dT:
	of = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[6])))
	og = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if h9 == 0 {
		goto dU
	}
	oh = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aG, h8)
	a = m.M
	g = oh
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if g == 0 {
		goto bw
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ia {
		goto bA
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ib
	if ib != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if f == g {
		cs = 1
		goto aD
	}
	oj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if -1 < ok {
		goto aE
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ol&64 == 0 {
		goto aE
	}
	om = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(om)+84))
	if -1 < ic {
		goto bB
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if on&64 == 0 {
		goto bB
	}
	id = 1
	if f == g {
		bw = id
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if dU == 0 {
		goto dW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= ie {
		goto dX
	}
	ij = 0
dY:
	cs = ij
aD:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto bC
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bC:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = it
	if ag == it {
		goto bD
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if ow == O {
		goto bD
	}
	ox = m.Env.PyException_SetTraceback(m, ag, O)
	a = m.M
bD:
	ct = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = ag
	if ct == 0 {
		goto aF
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto aF
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aF:
	if f == 0 {
		goto aG
	}
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		goto aG
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ix
	if ix != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if O == 0 {
		goto aH
	}
	iy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iy {
		goto aH
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iz
	if iz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	if cs == by {
		eP = by
		eQ = N
		goto at
	}
	iA = m.G1
	Fn619(m, iA+79837, N, iA+2155)
	a = m.M
	Fn723(m, L, b+36, b+16, b+20)
	a = m.M
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(P)+92))
	d5 = oy
dZ:
	aH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if aH == 0 {
		goto d0
	}
	oz = m.G5
	if aH != oz {
		goto d1
	}
d0:
	iB = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if iB != 0 {
		d5 = iB
		goto dZ
	}
	d6 = 0
	cu = d6
	z = d6
	A = d6
d2:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	iF = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[2])))
	d8 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[3])))
	oC = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, oB, d8, oC)
	a = m.M
	if bz == iE {
		goto d3
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iG {
		Q = bz
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iG + 1
	Q = bz
bE:
	oG = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[4])))
	oH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if iK == 0 {
		goto d4
	}
	oI = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, Q, iJ)
	a = m.M
	B = oI
d5:
	cv = 126
	if B != 0 {
		goto d6
	}
	p = 0
	s = cv
	q = Q
a:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cG == 0 {
		goto aI
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jO {
		goto aI
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jP
	if jP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jQ
	if q == jQ {
		goto aJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jR {
		goto aJ
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jS
	if jS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	if p == 0 {
		goto aK
	}
	jT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jT {
		goto aK
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jU
	if jU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH == 0 {
		goto aL
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jV {
		goto aL
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jW
	if jW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cI == 0 {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aM:
	aj = *(*int32)(unsafe.Add(a, uint32(P)+88))
	en = 0
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	if aj != 0 {
		goto d7
	}
	jZ = 0
	T = jZ
	h = jZ
aN:
	j2 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[2])))
	eo = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[5])))
	pg = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pf, eo, pg)
	a = m.M
	if bF == 0 {
		goto d8
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j3 {
		U = bF
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j3 + 1
	U = bF
bF:
	pk = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[6])))
	pl = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if j7 == 0 {
		goto d9
	}
	pm = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, U, j6)
	a = m.M
	i = pm
ea:
	if i != 0 {
		goto eb
	}
	j8 = 0
	bL = j8
	bM = 130
	bN = j8
	bO = U
	goto l
u:
	N = 118
	goto b
cS:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bG
	}
	nM = m.G20
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gZ, nN)
	a = m.M
	if nO != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto u
bG:
	dH = Fn622(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	if dH == 0 {
		goto u
	}
	aD = dH
	goto cU
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bG
cV:
	nS = m.Env.PyObject_GetAttr(m, aD, g0)
	a = m.M
	x = nS
	goto cW
cX:
	cg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = g4 + 1
ed:
	g5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = g5 + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ch
	g6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g6 {
		goto bH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g7
	if g7 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bH:
	bt = ch
	a4 = cg
	g8 = b
	g9 = 2
	goto cY
c0:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto bI
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, hm, n0)
	a = m.M
	if n1 != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = 119
	goto b
bI:
	dJ = Fn622(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ
	if dJ != 0 {
		aE = dJ
		goto c2
	}
	N = 119
	goto b
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bI
c3:
	n5 = m.Env.PyObject_GetAttr(m, aE, hn)
	a = m.M
	y = n5
	goto c4
c5:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hr {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hr + 1
eg:
	hs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hs {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hs + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	dL = 1
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ht {
		ae = a5
		ci = dL
		aF = a6
		cj = b
		goto O
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hu
	if hu != 0 {
		ae = a5
		ci = dL
		aF = a6
		cj = b
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ae = a5
	ci = dL
	aF = a6
	cj = b
	goto O
dQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h2 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h2 + 1
ei:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	if a8 == 0 {
		f = a7
		O = 0
		goto aC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h3 {
		f = a7
		O = a8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = h3 + 1
	f = a7
	O = a8
	goto aC
dR:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto bJ
	}
	oc = m.G20
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, h6, od)
	a = m.M
	if oe != 0 {
		goto ej
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h7
	eP = h7
	eQ = 121
	goto at
bJ:
	dT = Fn622(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	if dT == 0 {
		goto bw
	}
	aG = dT
	goto dT
ej:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
dU:
	oi = m.Env.PyObject_GetAttr(m, aG, h8)
	a = m.M
	g = oi
	goto dV
aE:
	ov = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	cs = ov
	goto aD
bB:
	if ic&67108864 == 0 {
		goto aE
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= dY {
		goto ek
	}
	d4 = 0
bK:
	cs = d4
	goto aD
m:
	ij = bw
	goto dY
dW:
	dX = f
el:
	if dX == 0 {
		goto em
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dX)+128))
	if ii != g {
		dX = ii
		goto el
	}
	bw = id
	goto m
dX:
	dV = dU + 16
	dW = ie + -1
en:
	ig = *(*int32)(unsafe.Add(a, uint32(dV)))
	ih = base.B2i32(ig == g)
	if ig == g {
		bw = ih
		goto m
	}
	if dW != 0 {
		dV = dV + 4
		dW = dW + -1
		goto en
	}
	bw = ih
	goto m
em:
	oo = m.G23
	bw = base.B2i32(g == oo)
	goto m
ek:
	dZ = g + 16
	ik = dY
eo:
	op = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if f == op {
		goto ep
	}
	il = ik + -1
	if il != 0 {
		dZ = dZ + 4
		ik = il
		goto eo
	}
	d0 = 0
eq:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+16+d0<<2)))
	oq = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+84))
	if -1 < or {
		goto n
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+87)))
	if os&64 == 0 {
		goto n
	}
	cr = 1
	if f == a9 {
		bx = cr
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d1 == 0 {
		goto er
	}
	im = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if im < 1 {
		goto n
	}
	d2 = d1 + 16
	in = im
es:
	ot = *(*int32)(unsafe.Add(a, uint32(d2)))
	if ot == a9 {
		bx = cr
		goto o
	}
	io = in + -1
	if io == 0 {
		goto n
	}
	d2 = d2 + 4
	in = io
	goto es
ep:
	d4 = 1
	goto bK
o:
	d4 = bx
	goto bK
et:
	bx = 0
	goto o
n:
	iq = d0 + 1
	if iq != dY {
		d0 = iq
		goto eq
	}
	goto et
er:
	d3 = f
eu:
	if d3 == 0 {
		goto ev
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if ip != a9 {
		d3 = ip
		goto eu
	}
	bx = cr
	goto o
ev:
	ou = m.G23
	if a9 == ou {
		bx = cr
		goto o
	}
	goto n
d1:
	iC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = iC + 1
ew:
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iD {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = iD + 1
ex:
	oA = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	cu = aH
	z = d7
	A = oA
	goto d2
p:
	lg = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cS = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = cf
	if cS == 0 {
		goto aO
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lh {
		goto aO
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = li
	if li != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aO:
	if o == 0 {
		goto aP
	}
	lj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lj {
		goto aP
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lk
	if lk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	if r == 0 {
		E = al
		goto f
	}
	ll = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ll {
		E = al
		goto f
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lm
	if lm != 0 {
		E = al
		goto f
	}
	ln = al
	goto bk
y:
	p = cE
	s = cF
	q = 0
	goto a
bL:
	cE = 0
	cF = 126
	goto y
d3:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto ey
	}
	oD = m.G20
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, iH, oE)
	a = m.M
	if oF == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iI = Fn622(m, d8)
	a = m.M
	if iI == 0 {
		goto bL
	}
	Q = iI
	goto bE
d4:
	oJ = m.Env.PyObject_GetAttr(m, Q, iJ)
	a = m.M
	B = oJ
	goto d5
d6:
	iL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iL {
		goto bM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iM
	if iM != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bM:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[12])))
	ba = m.Env.PyNumber_Add(m, l0, oL)
	a = m.M
	if ba == 0 {
		cE = B
		cF = cv
		goto y
	}
	oM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oN = m.G32
	if oM == oN {
		goto ez
	}
	bb = B
	iR = -2147483647
	iS = 0
	iT = X
eA:
	oO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(b))) = iS
	oP = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[7])))
	if aI == 0 {
		p = bb
		s = cv
		q = ba
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iU {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iU + 1
eB:
	oQ = m.Env.PyObject_Vectorcall(m, bb, iT, iR, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oQ
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cx == 0 {
		goto aQ
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iV {
		goto aQ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iW
	if iW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iX {
		goto bN
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iY
	if iY != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bN:
	iZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iZ {
		goto bO
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i0
	if i0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bO:
	i1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i1 {
		goto bP
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = i2
	if i2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bP:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oR == 0 {
		goto bQ
	}
	i3 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[2])))
	ea = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[8])))
	oT = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oS, ea, oT)
	a = m.M
	if bA == 0 {
		goto eC
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < i4 {
		R = bA
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = i4 + 1
	R = bA
bR:
	oX = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[9])))
	oY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(oY)+72))
	if i8 == 0 {
		goto eD
	}
	oZ = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, R, i7)
	a = m.M
	C = oZ
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if C != 0 {
		goto eF
	}
	p = 0
	s = 127
	q = R
	goto a
ez:
	cw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iN {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = iN + 1
eG:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
eH:
	iP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iP {
		goto bS
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iQ
	if iQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bS:
	bb = d9
	iR = 2
	iS = cw
	iT = b
	goto eA
bQ:
	cE = 0
	cF = cv
	goto y
bT:
	cE = 0
	cF = 127
	goto y
eC:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto eI
	}
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, i5, oV)
	a = m.M
	if oW == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	i6 = Fn622(m, ea)
	a = m.M
	if i6 == 0 {
		goto bT
	}
	R = i6
	goto bR
eD:
	o0 = m.Env.PyObject_GetAttr(m, R, i7)
	a = m.M
	C = o0
	goto eE
eF:
	i9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bU:
	o1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o2 = m.G32
	if o1 == o2 {
		goto eJ
	}
	ah = 0
	cy = -2147483648
	aJ = C
	cz = X
aR:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	aK = Fn611(m, aJ, cz, cy)
	a = m.M
	if ah == jf {
		goto aS
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aS:
	ji = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ji {
		goto bV
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jj
	if jj != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bV:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	if aK != 0 {
		goto eK
	}
	p = 0
	s = 127
	q = cA
	goto a
eJ:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jb {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jb + 1
eL:
	jc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jc {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = jc + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	eb = 1
	jd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jd {
		ah = bB
		cy = eb
		aJ = bc
		cz = b
		goto aR
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = je
	if je != 0 {
		ah = bB
		cy = eb
		aJ = bc
		cz = b
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ah = bB
	cy = eb
	aJ = bc
	cz = b
	goto aR
eK:
	jk = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[2])))
	ec = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[8])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, o3, ec, o4)
	a = m.M
	if bC == 0 {
		goto eN
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jl {
		S = bC
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jl + 1
	S = bC
bW:
	o8 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[11])))
	o9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jp == 0 {
		goto eO
	}
	pa = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, S, jo)
	a = m.M
	D = pa
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D != 0 {
		goto eQ
	}
	p = aK
	s = 128
	q = S
	goto a
eN:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto bX
	}
	o5 = m.G20
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, jm, o6)
	a = m.M
	if o7 != 0 {
		goto eR
	}
	p = aK
	s = 128
	q = cA
	goto a
bX:
	jn = Fn622(m, ec)
	a = m.M
	if jn != 0 {
		S = jn
		goto bW
	}
	p = aK
	s = 128
	q = cA
	goto a
eR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
eO:
	pb = m.Env.PyObject_GetAttr(m, S, jo)
	a = m.M
	D = pb
	goto eP
eQ:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto bY
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bY:
	pc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pd = m.G32
	if pc == pd {
		goto eS
	}
	aL = D
	ai = 0
	cB = -2147483648
	cC = X
aT:
	jw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	ee = Fn611(m, aL, cC, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee
	if ai == jw {
		goto aU
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jx {
		goto aU
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jy
	if jy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	jz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jz {
		goto bZ
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jA
	if jA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bZ:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	if ee != 0 {
		goto eT
	}
	p = aK
	s = 128
	q = ef
	goto a
eS:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	js = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < js {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = js + 1
eU:
	jt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jt {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = jt + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	ed = 1
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		aL = bd
		ai = bD
		cB = ed
		cC = b
		goto aT
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		aL = bd
		ai = bD
		cB = ed
		cC = b
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aL = bd
	ai = bD
	cB = ed
	cC = b
	goto aT
eT:
	cD = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	if cD == 0 {
		p = aK
		s = 127
		q = ef
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(jB)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(jB))) = aK
	bE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if bE == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = cD
	pe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = pe
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jC = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jC {
		goto b0
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jD
	if jD != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jE = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jE {
		goto b1
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = jF
	if jF != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jG = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jG {
		goto b2
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = jH
	if jH != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jI {
		goto b3
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jJ
	if jJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jK {
		goto b4
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jL
	if jL != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jM {
		goto b5
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jN
	if jN != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn729(m, P, z, cu, A)
	a = m.M
	al = bE
	goto p
d7:
	be = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	j0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = j0 + 1
eW:
	bf = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	if bf == 0 {
		T = 0
		h = be
		goto aN
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < j1 {
		T = bf
		h = be
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = j1 + 1
	T = bf
	h = be
	goto aN
d8:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		goto eX
	}
	ph = m.G20
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, j4, pi)
	a = m.M
	if pj == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	j5 = Fn622(m, eo)
	a = m.M
	if j5 == 0 {
		goto by
	}
	U = j5
	goto bF
d9:
	pn = m.Env.PyObject_GetAttr(m, U, j6)
	a = m.M
	i = pn
	goto ea
eb:
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto b6
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b6:
	if h == i {
		cK = 1
		goto aV
	}
	po = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+84))
	if -1 < pp {
		goto aW
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if pq&64 == 0 {
		goto aW
	}
	pr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(pr)+84))
	if -1 < kb {
		goto b7
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ps&64 == 0 {
		goto b7
	}
	kc = 1
	if h == i {
		bG = kc
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ep == 0 {
		goto eY
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	if 1 <= kd {
		goto eZ
	}
	kh = 0
e0:
	cK = kh
aV:
	kp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kp {
		goto b8
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kq
	if kq != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b8:
	if aj == 0 {
		goto b9
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if pB == T {
		goto b9
	}
	pC = m.Env.PyException_SetTraceback(m, aj, T)
	a = m.M
b9:
	cL = *(*int32)(unsafe.Add(a, uint32(P)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = aj
	if cL == 0 {
		goto aX
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kr {
		goto aX
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ks
	if ks != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aX:
	if h == 0 {
		goto aY
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kt {
		goto aY
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ku
	if ku != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	if T == 0 {
		goto aZ
	}
	kv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aZ:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if cK == aM {
		eN = aM
		eO = s
		goto aw
	}
	cM = m.G1
	Fn619(m, cM+79837, s, cM+2155)
	a = m.M
	Fn723(m, P, b+28, b+12, b+40)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[8])))
	pE = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pD, eA, pE)
	a = m.M
	if bI == 0 {
		goto e1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kx {
		V = bI
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kx + 1
	V = bI
ca:
	pI = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[13])))
	pJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(pJ)+72))
	if kB == 0 {
		goto e2
	}
	pK = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, V, kA)
	a = m.M
	W = pK
e3:
	cN = 136
	if W != 0 {
		goto e4
	}
	kC = 0
	bP = aM
	bQ = cN
	bR = V
	bS = kC
	bT = kC
	goto bx
aW:
	pA = m.Env.PyErr_GivenExceptionMatches(m, h, i)
	a = m.M
	cK = pA
	goto aV
b7:
	if kb&67108864 == 0 {
		goto aW
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= et {
		goto e5
	}
	ez = 0
cb:
	cK = ez
	goto aV
q:
	kh = bG
	goto e0
eY:
	es = h
e6:
	if es == 0 {
		goto e7
	}
	kg = *(*int32)(unsafe.Add(a, uint32(es)+128))
	if kg != i {
		es = kg
		goto e6
	}
	bG = kc
	goto q
eZ:
	eq = ep + 16
	er = kd + -1
e8:
	ke = *(*int32)(unsafe.Add(a, uint32(eq)))
	kf = base.B2i32(ke == i)
	if ke == i {
		bG = kf
		goto q
	}
	if er != 0 {
		eq = eq + 4
		er = er + -1
		goto e8
	}
	bG = kf
	goto q
e7:
	pt = m.G23
	bG = base.B2i32(i == pt)
	goto q
e5:
	eu = i + 16
	ki = et
e9:
	pu = *(*int32)(unsafe.Add(a, uint32(eu)))
	if h == pu {
		goto fa
	}
	kj = ki + -1
	if kj != 0 {
		eu = eu + 4
		ki = kj
		goto e9
	}
	ev = 0
fb:
	bg = *(*int32)(unsafe.Add(a, uint32(i+16+ev<<2)))
	pv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < pw {
		goto r
	}
	px = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+87)))
	if px&64 == 0 {
		goto r
	}
	cJ = 1
	if h == bg {
		bH = cJ
		goto s
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ew == 0 {
		goto fc
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if kk < 1 {
		goto r
	}
	ex = ew + 16
	kl = kk
fd:
	py = *(*int32)(unsafe.Add(a, uint32(ex)))
	if py == bg {
		bH = cJ
		goto s
	}
	km = kl + -1
	if km == 0 {
		goto r
	}
	ex = ex + 4
	kl = km
	goto fd
fa:
	ez = 1
	goto cb
s:
	ez = bH
	goto cb
fe:
	bH = 0
	goto s
r:
	ko = ev + 1
	if ko != et {
		ev = ko
		goto fb
	}
	goto fe
fc:
	ey = h
ff:
	if ey == 0 {
		goto fg
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ey)+128))
	if kn != bg {
		ey = kn
		goto ff
	}
	bH = cJ
	goto s
fg:
	pz = m.G23
	if bg == pz {
		bH = cJ
		goto s
	}
	goto r
e1:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto fh
	}
	pF = m.G20
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, ky, pG)
	a = m.M
	if pH == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	kz = Fn622(m, eA)
	a = m.M
	if kz == 0 {
		goto bz
	}
	V = kz
	goto ca
e2:
	pL = m.Env.PyObject_GetAttr(m, V, kA)
	a = m.M
	W = pL
	goto e3
e4:
	kD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kD {
		goto cc
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kE
	if kE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cc:
	pM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	pN = m.G32
	if pM == pN {
		goto fi
	}
	aN = W
	ak = 0
	cO = -2147483648
	cP = X
a0:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	eC = Fn611(m, aN, cP, cO)
	a = m.M
	if ak == kJ {
		goto a1
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kK {
		goto a1
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kL
	if kL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	kM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kM {
		goto cd
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kN
	if kN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cd:
	eD = 0
	if eC != 0 {
		goto fj
	}
	kO = 0
	bL = kO
	bM = cN
	bN = kO
	bO = eD
	goto l
fi:
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kF {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = kF + 1
fk:
	kG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kG {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kG + 1
fl:
	eB = 1
	kH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kH {
		aN = bJ
		ak = bK
		cO = eB
		cP = b
		goto a0
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kI
	if kI != 0 {
		aN = bJ
		ak = bK
		cO = eB
		cP = b
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aN = bJ
	ak = bK
	cO = eB
	cP = b
	goto a0
fj:
	cQ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cQ == 0 {
		bL = 0
		bM = cN
		bN = eC
		bO = eD
		goto l
	}
	pO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(pO))) = eC
	aO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aO == 0 {
		bL = cQ
		bM = cN
		bN = 0
		bO = eD
		goto l
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kP {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kP + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = l0
	eE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kQ {
		goto ce
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kR
	if kR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kS = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kU = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kU {
		goto cg
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kV
	if kV != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kW = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kW {
		goto ch
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kX
	if kX != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kY {
		goto ci
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = kZ
	if kZ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < k0 {
		goto cj
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = k1
	if k1 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k2 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < k4 {
		goto cl
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = k5
	if k5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < k6 {
		goto cm
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = k7
	if k7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cm:
	k8 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = cu
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k9
	if cR == k9 {
		goto a2
	}
	la = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < la {
		goto a2
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lb
	if lb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
a2:
	if z == 0 {
		goto a3
	}
	lc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lc {
		goto a3
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ld
	if ld != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	if A == 0 {
		al = aO
		goto p
	}
	le = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < le {
		al = aO
		goto p
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lf
	if lf != 0 {
		al = aO
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	al = aO
	goto p
}
func Fn1315(m *base.Module, l0 int32) int32 {
	a := m.M
	var kw, c, kx, dz, ky, kz, kA, dA, dB, bZ, cU, dC, dD, dE, dF, dG int32
	var dH, cV, kB, kC, kD, kE, cW, dI, cX, dJ, kF, dK, cY, kG, dL, kH int32
	var dM, dN, dO, dP, dQ, dR, dS, cZ, x, a9, dT, dU, c0, kI, kJ, aM int32
	var b0, aj, kK, kL, dV, dW, kM, dX, dY, c1, ba, kN, kO, c2, b1, c3 int32
	var c4, b2, b3, c5, c6, b4, c7, kP, kQ, dZ, d0, b5, kR, b6, d1, d2 int32
	var kS, d3, d4, c8, b7, d5, d6, d7, c9, da, d8, d9, ea, eb, ec, db int32
	var ed, kT, kU, kV, ee, bb, kW, ef, dc, kX, eg, kY, eh, kZ, k0, ei int32
	var bc, ej, ek, el, em, k1, k2, en, k3, k4, dd, k5, eo, k6, k7, k8 int32
	var de, k9, la, lb, lc, df, ld, le, ep, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, eq, aN, er, es, lo, lp, lq, et, eu, b8, lr, ls, aO, ev int32
	var lt, lu, lv, ew, ex, ey, lw, ez, lx, ak, eA, ly, eB, aP, eC, lz int32
	var lA, lB, eD, eE, eF, eG, eH, lC, eI, lD, al, eJ, lE, lF, aQ, eK int32
	var eL, lG, lH, lI, eM, eN, eO, eP, eQ, lJ, C, lK, am, eR, lL, eS int32
	var aR, eT, lM, lN, lO, eU, eV, eW, eX, dg, lP, lQ, lR, aS, eY, eZ int32
	var lS, lT, lU, e0, e1, lV, lW, N, lX, e2, lY, e3, lZ, l1, aT, bd int32
	var e4, e5, e6, l2, l3, aU, e7, e8, e9, fa, l4, l5, l6, fb, fc, be int32
	var l7, l8, l9, ma, an, mb, fd, fe, mc, md, me, ff, fg, dh, b9, mf int32
	var fh, mg, mh, g, fi, bf, mi, mj, mk, ml, O, mm, mn, mo, mp, fj int32
	var mq, mr, fk, fl, fm, fn, fo, bg, ms, mt, mu, mv, P, mw, mx, my int32
	var mz, fp, mA, mB, fq, fr, fs, ft, fu, bh, mC, mD, mE, mF, Q, mG int32
	var mH, mI, mJ, fv, mK, mL, fw, fx, fy, fz, fA, bi, mM, mN, mO, mP int32
	var R, mQ, mR, mS, mT, fB, mU, mV, fC, fD, fE, fF, fG, bj, mW, mX int32
	var mY, mZ, S, m0, m1, m2, m3, fH, m4, m5, fI, fJ, fK, fL, fM, m6 int32
	var m7, fN, ca, m8, ao, m9, fO, fP, na, nb, nc, fQ, fR, fS, fT, bk int32
	var nd, ne, nf, ng, ap, nh, fU, fV, ni, nj, nk, fW, fX, bl, nl, nm int32
	var nn, no, aq, np, cb, fY, nq, nr, ns, fZ, f0, nt, nu, aV, f1, v int32
	var f2, f3, f4, t, f5, f6, u, f7, nv, nw, T, nx, f8, ny, f9, nz int32
	var nA, s, ga, gb, gc, di, gd, nB, nC, b, ge, nD, nE, gf, gg, nF int32
	var nG, nH, gh, nI, nJ, nK, nL, gi, gj, gk, nM, nN, gl, gm, gn, nO int32
	var nP, gp, gq, gr, nQ, nR, gs, gt, gu, nS, nT, gv, gw, gx, nU, nV int32
	var gy, gz, gA, nW, nX, gB, gC, gD, nY, nZ, n0, gE, n1, n2, n3, n4 int32
	var gF, gG, gH, n5, n6, n7, gI, n8, n9, oa, ob, gJ, gK, gL, oc, od int32
	var oe, gM, of, og, oh, oi, gN, dj, gO, gP, bm, oj, ok, ol, om, U int32
	var on, oo, op, oq, gQ, or, os, gR, gS, gT, gU, gV, bn, ot, ou, ov int32
	var ow, V, ox, oy, oz, oA, gW, oB, oC, gX, gY, gZ, g0, g1, bo, oD int32
	var oE, oF, oG, W, oH, oI, oJ, oK, g2, oL, oM, g3, g4, g5, g6, bp int32
	var cc, oN, oO, X, oP, g7, oQ, g8, oR, oS, ar, g9, ha, bq, oT, oU int32
	var oV, oW, aW, oX, hb, as, hc, hd, he, hf, oY, oZ, o0, hg, o1, o2 int32
	var hh, hi, hj, hk, br, cd, o3, o4, Y, o5, hl, o6, hm, o7, o8, at int32
	var hn, ho, bs, o9, pa, pb, pc, aX, pd, hp, au, hq, hr, hs, ht, pe int32
	var pf, pg, hu, ph, pi, hv, hw, hx, hy, bt, ce, pj, pk, Z, pl, hz int32
	var pm, hA, pn, po, av, hB, hC, bu, pp, pq, pr, ps, aY, pt, hD, aw int32
	var hE, hF, hG, hH, pu, pv, pw, hI, px, py, hJ, hK, hL, hM, bv, cf int32
	var pz, pA, aa, pB, hN, pC, hO, pD, pE, ax, hP, hQ, bw, pF, pG, pH int32
	var pI, aZ, pJ, hR, ay, hS, hT, hU, hV, pK, pL, pM, hW, pN, pO, hX int32
	var hY, hZ, h0, bx, cg, pP, pQ, ab, pR, h1, pS, h2, pT, pU, az, h3 int32
	var h4, by, pV, pW, pX, pY, a0, pZ, h5, aA, h6, h7, h8, h9, p0, p1 int32
	var p2, ia, p3, p4, ib, ic, id, ie, p5, p6, aB, ig, p7, ih, ii, p8 int32
	var p9, qa, ij, ik, il, im, in, io, ip, iq, ir, is, qb, qc, a1, w int32
	var it, iu, iv, iw, ch, h, ix, iy, iz, i, iA, dk, iB, qd, qe, d int32
	var dl, iC, qf, qg, iD, iE, iF, qh, qi, qj, iG, qk, ql, qm, qn, iH int32
	var dm, bz, qo, qp, qq, qr, ac, qs, qt, qu, qv, iI, qw, qx, iJ, iK int32
	var iL, iM, iN, bA, qy, qz, qA, qB, ad, qC, qD, qE, qF, iO, qG, qH int32
	var iP, iQ, iR, iS, iT, bB, qI, qJ, qK, qL, ae, qM, qN, qO, qP, iU int32
	var qQ, qR, iV, iW, iX, iY, iZ, bC, qS, qT, qU, qV, af, qW, qX, qY int32
	var qZ, i0, q0, q1, i1, i2, i3, i4, i5, bD, q2, q3, q4, q5, ag, q6 int32
	var q7, q8, q9, i6, ra, rb, i7, i8, i9, ja, jb, bE, rc, rd, re, rf int32
	var ah, rg, rh, ri, rj, jc, rk, rl, jd, je, jf, jg, jh, bF, rm, rn int32
	var ro, rp, ai, rq, rr, rs, rt, ji, ru, rv, jj, jk, jl, jm, jn, dn int32
	var rw, rx, I, ry, jo, rz, rA, bG, jp, jq, jr, js, do, dp, a2, jt int32
	var ju, jv, jw, jx, rB, rC, rD, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, rE, rF, bH, a3, jK, jL, jM, jN, rG, rH, rI, jO, jP int32
	var a4, jQ, jR, rJ, rK, rL, jS, jT, jU, jV, jW, jX, dq, dr, ds, jY int32
	var bI, bJ, bK, J, K, L, aC, dt, a5, a6, jZ, j0, j1, ci, cj, ck int32
	var cl, j2, j3, j4, j5, j6, D, E, F, G, H, du, aD, aE, aF, aG int32
	var cm, a7, a8, j7, cn, co, cp, y, z, A, B, cq, j, k, l, n int32
	var o, p, q, r, cr, cs, bL, ct, cu, cv, cw, cx, cy, j8, j9, cz int32
	var cA, cB, cC, cD, cE, cF, cG, ka, kb, bM, bN, bO, bP, bQ, bR, bS int32
	var cH, cI, cJ, cK, cL, cM, cN, kc, kd, bT, bU, bV, bW, aH, bX, ke int32
	var kf, cO, cP, cQ, cR, cS, kg, kh, aI, aJ, aK, aL, ki, kj, kk, kl int32
	var km, kn, bY, ko, rM, rN, rO, dv, dw, kp, kq, e, f, rP, kr, rQ int32
	var rR, dx, ks, cT, rS, kt, ku, rT, rU, rV, rW, rX, rY, kv, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kF, mb, mm, mw, mG, mQ, m0, m9, nh, np, on, ox, oH, oX, pd, pt
	_, _, _, _, _, _, _, _, _, _, _ = pJ, pZ, p7, qs, qC, qM, qW, q6, rg, rq, ry
	kw = m.G0
	c = kw - 256
	m.G0 = c
	kx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[14])))
	if dz == 0 {
		goto a3
	}
	if dz != l0 {
		goto a4
	}
	dy = 0
x:
	m.G0 = c + 256
	return dy
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
a5:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[14]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[15]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[14])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[15])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn1332(m, dx+65389, f, dx+2799)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[14])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[14]))) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kt {
		goto g
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ku
	if ku != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[14])))
	if rY != 0 {
		goto a9
	}
	kv = -1
ba:
	dy = kv
	goto x
a4:
	ky = m.G1
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.Env.PyErr_SetString(m, kA, ky+104525)
	a = m.M
	dy = -1
	goto x
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC + 1
bb:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[16]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[17]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[14])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[16])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+87812, kC)
	a = m.M
	if !(dH <= kD) {
		e = dH
		f = 1
		goto a
	}
	kE = m.G7
	cW = *(*int32)(unsafe.Add(a, uint32(kE)))
	if cW&-65536 == 51314688 {
		goto bc
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cW)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 65394
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 57452
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+78831, c+dI)
	a = m.M
	dK = 1
	cY = 0
	kG = m.Env.PyErr_WarnEx(m, cY, dJ, dK)
	a = m.M
	if kG < cY {
		e = cY
		f = dK
		goto a
	}
bc:
	dL = 0
	kH = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[18]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+106664, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[19]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+106664, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[20]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cZ = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cZ, int32(6539))
	a = m.M
	if x == cZ {
		e = cZ
		f = 1
		goto a
	}
	a9 = x + 16
	dT = 0
	dU = dT
	c0 = dT
bd:
	kI = m.G1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+173088+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+173088+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a9+aM))) = uint8(kL)
	dV = 1
	b2 = aM + dV
	b3 = aj + dV
bg:
	if 6539 <= uint32(b2) {
		goto bh
	}
	if b0&512 == 0 {
		dU = b2
		c0 = b3
		goto bd
	}
	aM = b2
	b0 = int32(uint32(b0) >> 1)
	aj = b3
	goto be
bh:
	if b3 != 4052 {
		goto bi
	}
	c5 = 0
	c6 = c5
	b4 = c5
	c7 = c5
bj:
	kP = m.G1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+172352+b4))))
	dZ = kQ & 4095
	d0 = 0
	b5 = m.Env.PyUnicode_DecodeUTF8(m, a9+c6, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b5
	if b5 == d0 {
		b6 = b5
		goto y
	}
	if uint32(c7) < 27 {
		b6 = b5
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kR
y:
	if b6 != 0 {
		goto bk
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e = 0
	f = 1
	goto a
bf:
	dW = aj + 2
	kM = m.G1
	dX = kM + 173088 + aj
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	c1 = dY & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bl
	}
	c2 = dW
	b1 = ba
	c3 = c1
A:
	c4 = b1 + 3
	if c4 == 0 {
		goto bm
	}
	base.MemoryCopy(m, a9+aM, a9+(aM-(c3+b1))+-3, c4)
bm:
	b2 = c4 + aM
	b3 = c2
	goto bg
bl:
	if !(base.I32_extend8_s(ba) < 0) {
		c2 = dW
		b1 = ba & 31
		c3 = ba<<2&384 + c1
		goto A
	}
	kN = m.G1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+173088+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+77335)
	a = m.M
	dv = 0
	dw = 1
	kp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kp {
		e = dv
		f = dw
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kq
	if kq != 0 {
		e = dv
		f = dw
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = dv
	f = dw
	goto a
bn:
	c8 = d3
	b7 = -92
bo:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+172992+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+914916+b7+968))) = d7
	if d7 != 0 {
		goto bp
	}
	c9 = 0
	da = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		e = c9
		f = da
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		e = c9
		f = da
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c9
	f = da
	goto a
bk:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS+914916+b4+240))) = b6
	d3 = c6 + dZ
	d4 = c7 + 1
	if d4 != 159 {
		c6 = d3
		b4 = b4 + 4
		c7 = d4
		goto bj
	}
	goto bn
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	db = 240
br:
	ed = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT+914916+db)))
	kV = m.Env.PyObject_Hash(m, kU)
	a = m.M
	if kV == -1 {
		goto bs
	}
	ee = db + 4
	if ee != 968 {
		db = ee
		goto br
	}
	bb = 0
	kW = m.G1
	ef = m.Env.PyLong_FromLong(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[21]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[22]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[23]))) = eh
	if eh == 0 {
		e = bb
		f = dc
		goto a
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto d
	}
	k0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn1316(m, 0, ej+720528, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24]))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		en = ek
		goto bu
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[24])))
	en = k2
bu:
	if en != 0 {
		goto bw
	}
bt:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		bY = ei
		goto l
	}
bw:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto d
	}
	dd = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[24])))
	eo = Fn1316(m, k5, dd+720616, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[25]))) = eo
	if eo != 0 {
		goto bx
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		goto d
	}
bx:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[26])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[14])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[27])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[28])))
	lc = m.Env.PyObject_SetAttr(m, k9, la, lb)
	a = m.M
	if lc < 0 {
		goto d
	}
by:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto d
	}
	ld = m.G1
	le = m.Env.PyDict_GetItemString(m, df, ld+65394)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[14])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+65394, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn1317(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn1318(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn1319(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn1320(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn1321(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[29])))
	eq = 0
	aN = Fn1322(m, ln, eq, eq)
	a = m.M
	if aN != 0 {
		goto bA
	}
	e = 1
	f = 6
	goto a
bp:
	ea = b7 + 4
	if ea != 0 {
		c8 = c8 + d6
		b7 = ea
		goto bo
	}
	goto bq
d:
	ko = 1
	e = ko
	f = ko
	goto a
l:
	e = 1
	f = bY
	goto a
n:
	if aI == 0 {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kk {
		goto t
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl
	if kl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aK == 0 {
		bY = aJ
		goto l
	}
	km = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < km {
		bY = aJ
		goto l
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kn
	if kn != 0 {
		bY = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bY = aJ
	goto l
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	goto n
o:
	if aH == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if bX == 0 {
		aI = bT
		aJ = bU
		aK = bV
		aL = bW
		goto n
	}
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	goto C
D:
	kc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kc {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kd
	if kd != 0 {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	aH = cM
	bX = cN
	goto o
p:
	if bQ == 0 {
		bT = bM
		bU = bN
		bV = bO
		bW = bP
		aH = bR
		bX = bS
		goto o
	}
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
	cN = bS
	goto D
E:
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bM = cz
	bN = cA
	bO = cB
	bP = cD
	bQ = cE
	bR = cF
	bS = cG
	goto p
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j8 {
		goto F
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j9
	if j9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
F:
	if cu == 0 {
		bM = cr
		bN = cs
		bO = ct
		bP = cv
		bQ = cw
		bR = cx
		bS = cy
		goto p
	}
	cz = cr
	cA = cs
	cB = ct
	cC = cu
	cD = cv
	cE = cw
	cF = cx
	cG = cy
	goto E
b:
	cr = j
	cs = k
	bL = l
	ct = 0
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	goto v
c:
	cq = 0
	j = cq
	k = y
	l = z
	n = A
	o = cq
	p = B
	q = cq
	r = cq
	goto b
q:
	y = cn
	z = co
	A = cp
	B = 0
	goto c
j:
	j7 = 0
	y = a7
	z = a8
	A = j7
	B = j7
	goto c
h:
	cm = 0
	j = cm
	k = aD
	l = aE
	n = aF
	o = cm
	p = cm
	q = aG
	r = cm
	goto b
e:
	du = 0
	cz = du
	cA = D
	cB = du
	cC = E
	cD = du
	cE = F
	cF = G
	cG = H
	goto E
G:
	D = j3
	E = j4
	F = j5
	G = j6
	H = 0
	goto e
r:
	j2 = 0
	cr = ci
	cs = 121
	bL = u
	ct = j2
	cu = t
	cv = j2
	cw = cj
	cx = ck
	cy = cl
	goto v
H:
	ci = j0
	cj = b
	ck = j1
	cl = s
	goto r
k:
	jZ = 0
	j = jZ
	k = a5
	l = u
	n = t
	o = jZ
	p = b
	q = a6
	r = s
	goto b
i:
	dt = 0
	j = dt
	k = aC
	l = u
	n = t
	o = dt
	p = b
	q = dt
	r = s
	goto b
f:
	j = J
	k = K
	l = u
	n = t
	o = 0
	p = b
	q = L
	r = s
	goto b
m:
	j = 0
	k = bI
	l = u
	n = t
	o = bJ
	p = b
	q = bK
	r = s
	goto b
w:
	jY = 0
	cr = jY
	cs = dq
	bL = u
	ct = dr
	cu = t
	cv = jY
	cw = b
	cx = ds
	cy = s
	goto v
I:
	jX = 0
	cO = jX
	cP = jU
	cQ = jV
	cR = jX
	cS = jW
	goto C
bs:
	e = 0
	f = ed
	goto a
bA:
	er = 0
	es = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[15])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[29])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aN)
	a = m.M
	if !(er <= lq) {
		y = 6
		z = aN
		A = er
		B = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	b8 = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[30])))
	aO = Fn1322(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[15])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[30])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, aO)
	a = m.M
	if !(0 <= lv) {
		y = 7
		z = aO
		A = b8
		B = 0
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	ey = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[32])))
	ak = Fn1322(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[31])))
	aP = Fn1323(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[15])))
	lB = m.Env.PyDict_SetItem(m, lA, eB, aP)
	a = m.M
	if !(eC <= lB) {
		y = eA
		z = ak
		A = aP
		B = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	eH = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	al = Fn1322(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[33])))
	aQ = Fn1323(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[15])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[34])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, aQ)
	a = m.M
	if lI < eK {
		y = eJ
		z = al
		A = aQ
		B = eK
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eQ = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[36])))
	am = Fn1322(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[35])))
	aR = Fn1323(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[15])))
	lO = m.Env.PyDict_SetItem(m, lN, eS, aR)
	a = m.M
	if lO < eT {
		y = eR
		z = am
		A = aR
		B = eT
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto P
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dg = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn1324(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[15])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[40])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, aS)
	a = m.M
	if !(eY <= lU) {
		y = 12
		z = aS
		A = eY
		B = 0
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[30])))
	N = Fn1325(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[41])))
	lY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if e3 == 0 {
		goto bB
	}
	lZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, N, e2)
	a = m.M
	aT = lZ
bC:
	if aT != 0 {
		goto bD
	}
	bd = 0
	cH = bd
	cI = 19
	cJ = bd
	cK = bd
	cL = N
	cM = bd
	cN = bd
	goto D
bB:
	l1 = m.Env.PyObject_GetAttr(m, N, e2)
	a = m.M
	aT = l1
	goto bC
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn1326(m, aT, c+52, -2147483647, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aU == 0 {
		e = C
		f = 19
		goto a
	}
	e9 = 0
	fa = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[15])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[43])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aU)
	a = m.M
	if !(e9 <= l6) {
		y = 19
		z = aU
		A = e9
		B = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fb {
		goto U
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fc
	if fc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	be = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[44])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	an = Fn1327(m, be+720160, l7, l8, l9, ma)
	a = m.M
	if an == 0 {
		e = C
		f = 21
		goto a
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	fd = 0
	fe = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[15])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[44])))
	me = m.Env.PyDict_SetItem(m, mc, md, an)
	a = m.M
	if !(fd <= me) {
		y = 21
		z = an
		A = fd
		B = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	dh = 0
	b9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[18])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[45])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[48])))
	g = Fn1328(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[45])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[50])))
	O = Fn1327(m, bf+720176, mi, mj, mk, ml)
	a = m.M
	if O == 0 {
		cn = fi
		co = g
		cp = dh
		goto q
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mo = m.G9
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[51])))
	if mn != mo {
		goto bE
	}
	mq = m.Env.PyDict_SetItem(m, g, fj, O)
	a = m.M
	fk = mq
bF:
	fl = 0
	if fk < fl {
		aD = fi
		aE = g
		aF = fl
		aG = O
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	fo = 64
	bg = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[45])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[53])))
	P = Fn1327(m, bg+720192, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G9
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[54])))
	if mx != my {
		goto bG
	}
	mA = m.Env.PyDict_SetItem(m, g, fp, P)
	a = m.M
	fq = mA
bH:
	fr = 0
	if fq < fr {
		aD = fo
		aE = g
		aF = fr
		aG = P
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto X
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	fu = 69
	bh = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	Q = Fn1327(m, bh+720208, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G9
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[57])))
	if mH != mI {
		goto bI
	}
	mK = m.Env.PyDict_SetItem(m, g, fv, Q)
	a = m.M
	fw = mK
bJ:
	fx = 0
	if fw < fx {
		aD = fu
		aE = g
		aF = fx
		aG = Q
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	fA = 87
	bi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[45])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[15])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[59])))
	R = Fn1327(m, bi+720224, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[60])))
	if mR != mS {
		goto bK
	}
	mU = m.Env.PyDict_SetItem(m, g, fB, R)
	a = m.M
	fC = mU
bL:
	fD = 0
	if fC < fD {
		aD = fA
		aE = g
		aF = fD
		aG = R
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	fG = 94
	bj = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[45])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
	S = Fn1327(m, bj+720240, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G9
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[63])))
	if m1 != m2 {
		goto bM
	}
	m4 = m.Env.PyDict_SetItem(m, g, fH, S)
	a = m.M
	fI = m4
bN:
	fJ = 0
	if fI < fJ {
		aD = fG
		aE = g
		aF = fJ
		aG = S
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fM = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[18])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[47])))
	fN = 27
	ca = 0
	m8 = m.G8
	ao = Fn1329(m, m8, m7, m6, g, ca, ca)
	a = m.M
	if ao == ca {
		cn = fN
		co = g
		cp = ca
		goto q
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	fO = 0
	fP = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[15])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[47])))
	nc = m.Env.PyDict_SetItem(m, na, nb, ao)
	a = m.M
	if nc < fO {
		aD = fN
		aE = g
		aF = fO
		aG = ao
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bk = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[45])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[15])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	ap = Fn1327(m, bk+720256, nd, ne, nf, ng)
	a = m.M
	if ap != 0 {
		goto bO
	}
	e = C
	f = 103
	goto a
bE:
	mr = m.Env.PyObject_SetItem(m, g, fj, O)
	a = m.M
	fk = mr
	goto bF
bG:
	mB = m.Env.PyObject_SetItem(m, g, fp, P)
	a = m.M
	fq = mB
	goto bH
bI:
	mL = m.Env.PyObject_SetItem(m, g, fv, Q)
	a = m.M
	fw = mL
	goto bJ
bK:
	mV = m.Env.PyObject_SetItem(m, g, fB, R)
	a = m.M
	fC = mV
	goto bL
bM:
	m5 = m.Env.PyObject_SetItem(m, g, fH, S)
	a = m.M
	fI = m5
	goto bN
bO:
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	fU = 0
	fV = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[15])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[64])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, ap)
	a = m.M
	if !(fU <= nk) {
		y = 103
		z = ap
		A = fU
		B = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[15])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
	aq = Fn1327(m, bl+720272, nl, nm, nn, no)
	a = m.M
	if aq == 0 {
		e = C
		f = 108
		goto a
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cb = 0
	fY = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[15])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[66])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, aq)
	a = m.M
	if !(cb <= ns) {
		y = 108
		z = aq
		A = cb
		B = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[47])))
	aV = Fn1325(m, nu)
	a = m.M
	if aV == 0 {
		e = C
		f = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	f1 = 121
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		cn = f1
		co = aV
		cp = cb
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
bP:
	t = Fn1330(m, v)
	a = m.M
	if t == 0 {
		aD = f1
		aE = v
		aF = cb
		aG = v
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		j3 = 121
		j4 = t
		j5 = 0
		j6 = v
		goto G
	}
	f7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[29])))
	T = Fn1325(m, nw)
	a = m.M
	if T != 0 {
		goto bQ
	}
	ga = 0
bR:
	ci = f7
	cj = ga
	ck = v
	cl = 0
	goto r
bS:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto ah
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	di = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[45])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[68])))
	b = Fn1328(m, s, t, gd, gd, u, nB, nC)
	a = m.M
	if b != 0 {
		goto bT
	}
	ci = f7
	cj = 0
	ck = v
	cl = s
	goto r
bQ:
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[69])))
	ny = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f9 == 0 {
		goto bU
	}
	nz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, T, f8)
	a = m.M
	s = nz
bV:
	if s != 0 {
		goto bS
	}
	ga = T
	goto bR
bU:
	nA = m.Env.PyObject_GetAttr(m, T, f8)
	a = m.M
	s = nA
	goto bV
bT:
	if t == v {
		goto bW
	}
	ge = 0
	nD = m.G1
	nE = m.Env.PyDict_SetItemString(m, b, nD+88144, v)
	a = m.M
	if nE < ge {
		j0 = ge
		j1 = v
		goto H
	}
bW:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[70])))
	if nF != nG {
		goto bX
	}
	nI = m.G14
	nJ = m.Env.PyDict_SetItem(m, b, gh, nI)
	a = m.M
	gi = nJ
bY:
	gj = 0
	if gj <= gi {
		goto bZ
	}
	gk = 0
	j = gk
	k = 178
	l = u
	n = t
	o = gk
	p = b
	q = gj
	r = s
	goto b
bX:
	nK = m.G14
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[71])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[72])))
	if nM != nN {
		goto b0
	}
	nO = m.Env.PyDict_SetItem(m, b, gn, gm)
	a = m.M
	gp = nO
b1:
	gq = 0
	if gq <= gp {
		goto b2
	}
	gr = 0
	j = gr
	k = 179
	l = u
	n = t
	o = gr
	p = b
	q = gq
	r = s
	goto b
b0:
	nP = m.Env.PyObject_SetItem(m, b, gn, gm)
	a = m.M
	gp = nP
	goto b1
b2:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[73])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[74])))
	if nQ != nR {
		goto b3
	}
	nS = m.Env.PyDict_SetItem(m, b, gu, gt)
	a = m.M
	gv = nS
b4:
	gw = 0
	if gw <= gv {
		goto b5
	}
	gx = 0
	j = gx
	k = 180
	l = u
	n = t
	o = gx
	p = b
	q = gw
	r = s
	goto b
b3:
	nT = m.Env.PyObject_SetItem(m, b, gu, gt)
	a = m.M
	gv = nT
	goto b4
b5:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[23])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[75])))
	if nU != nV {
		goto b6
	}
	nW = m.Env.PyDict_SetItem(m, b, gA, gz)
	a = m.M
	gB = nW
b7:
	gC = 0
	if gC <= gB {
		goto b8
	}
	gD = 0
	j = gD
	k = 181
	l = u
	n = t
	o = gD
	p = b
	q = gC
	r = s
	goto b
b6:
	nX = m.Env.PyObject_SetItem(m, b, gA, gz)
	a = m.M
	gB = nX
	goto b7
b8:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[76])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G14
	n2 = m.Env.PyDict_SetItem(m, b, gE, n1)
	a = m.M
	gF = n2
ca:
	gG = 0
	if gG <= gF {
		goto cb
	}
	gH = 0
	j = gH
	k = 182
	l = u
	n = t
	o = gH
	p = b
	q = gG
	r = s
	goto b
b9:
	n3 = m.G14
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[77])))
	if n5 != n6 {
		goto cc
	}
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, b, gI, n8)
	a = m.M
	gJ = n9
cd:
	gK = 0
	if gK <= gJ {
		goto ce
	}
	gL = 0
	j = gL
	k = 183
	l = u
	n = t
	o = gL
	p = b
	q = gK
	r = s
	goto b
cc:
	oa = m.G5
	ob = m.Env.PyObject_SetItem(m, b, gI, oa)
	a = m.M
	gJ = ob
	goto cd
ce:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[78])))
	if oc != od {
		goto cf
	}
	of = m.G26
	og = m.Env.PyDict_SetItem(m, b, gM, of)
	a = m.M
	gN = og
cg:
	dj = 0
	if dj <= gN {
		goto ch
	}
	gO = 0
	j = gO
	k = 184
	l = u
	n = t
	o = gO
	p = b
	q = dj
	r = s
	goto b
cf:
	oh = m.G26
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[45])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[15])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[80])))
	U = Fn1327(m, bm+720288, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G9
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[81])))
	if oo != op {
		goto ci
	}
	or = m.Env.PyDict_SetItem(m, b, gQ, U)
	a = m.M
	gR = or
cj:
	gS = 0
	if gS <= gR {
		goto ck
	}
	j = gS
	k = gP
	l = u
	n = t
	o = 0
	p = b
	q = U
	r = s
	goto b
ci:
	os = m.Env.PyObject_SetItem(m, b, gQ, U)
	a = m.M
	gR = os
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto aj
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gV = 205
	bn = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[82])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[45])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[83])))
	V = Fn1327(m, bn+720304, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[84])))
	if oy != oz {
		goto cl
	}
	oB = m.Env.PyDict_SetItem(m, b, gW, V)
	a = m.M
	gX = oB
cm:
	gY = 0
	if gX < gY {
		J = gY
		K = gV
		L = V
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	g1 = 218
	bo = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[85])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[45])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[15])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[86])))
	W = Fn1327(m, bo+720320, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[87])))
	if oI != oJ {
		goto cn
	}
	oL = m.Env.PyDict_SetItem(m, b, g2, W)
	a = m.M
	g3 = oL
co:
	g4 = 0
	if g3 < g4 {
		J = g4
		K = g1
		L = W
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g5 {
		goto al
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g6
	if g6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bp = 237
	cc = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[29])))
	X = Fn1325(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[88])))
	oQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if g8 == 0 {
		goto cp
	}
	oR = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, X, g7)
	a = m.M
	ar = oR
cq:
	if ar == 0 {
		bI = bp
		bJ = X
		bK = cc
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	bq = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[89])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[15])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[90])))
	aW = Fn1327(m, bq+720336, oT, oU, oV, oW)
	a = m.M
	if aW == 0 {
		dq = bp
		dr = ar
		ds = cc
		goto w
	}
	oX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	as = Fn1326(m, ar, c+52, -2147483647, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < he {
		goto ao
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hf
	if hf != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	if as == 0 {
		aC = bp
		goto i
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oZ = m.G9
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[91])))
	if oY != oZ {
		goto cr
	}
	o1 = m.Env.PyDict_SetItem(m, b, hg, as)
	a = m.M
	hh = o1
cs:
	hi = 0
	if hh < hi {
		J = hi
		K = bp
		L = as
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	br = 247
	cd = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[29])))
	Y = Fn1325(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[88])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if hm == 0 {
		goto ct
	}
	o7 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Y, hl)
	a = m.M
	at = o7
cu:
	if at == 0 {
		bI = br
		bJ = Y
		bK = cd
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto aq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bs = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[15])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[93])))
	aX = Fn1327(m, bs+720352, o9, pa, pb, pc)
	a = m.M
	if aX == 0 {
		J = at
		K = br
		L = cd
		goto f
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hp
	au = Fn1326(m, at, c+52, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto ar
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto as
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	if au == 0 {
		aC = br
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[94])))
	if pe != pf {
		goto cv
	}
	ph = m.Env.PyDict_SetItem(m, b, hu, au)
	a = m.M
	hv = ph
cw:
	hw = 0
	if hv < hw {
		J = hw
		K = br
		L = au
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto at
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	bt = 254
	ce = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[29])))
	Z = Fn1325(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[88])))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if hA == 0 {
		goto cx
	}
	pn = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, Z, hz)
	a = m.M
	av = pn
cy:
	if av == 0 {
		bI = bt
		bJ = Z
		bK = ce
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	bu = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[95])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[15])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[96])))
	aY = Fn1327(m, bu+720368, pp, pq, pr, ps)
	a = m.M
	if aY == 0 {
		dq = bt
		dr = av
		ds = ce
		goto w
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hD
	aw = Fn1326(m, av, c+52, -2147483647, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
av:
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto aw
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	if aw == 0 {
		aC = bt
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = m.G9
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[97])))
	if pu != pv {
		goto cz
	}
	px = m.Env.PyDict_SetItem(m, b, hI, aw)
	a = m.M
	hJ = px
cA:
	hK = 0
	if hJ < hK {
		J = hK
		K = bt
		L = aw
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hL {
		goto ax
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hM
	if hM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	bv = 265
	cf = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[29])))
	aa = Fn1325(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[88])))
	pC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if hO == 0 {
		goto cB
	}
	pD = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, aa, hN)
	a = m.M
	ax = pD
cC:
	if ax == 0 {
		bI = bv
		bJ = aa
		bK = cf
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	bw = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[98])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[99])))
	aZ = Fn1327(m, bw+720384, pF, pG, pH, pI)
	a = m.M
	if aZ == 0 {
		J = ax
		K = bv
		L = cf
		goto f
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hR
	ay = Fn1326(m, ax, c+52, -2147483647, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto aA
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		aC = bv
		goto i
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[100])))
	if pK != pL {
		goto cD
	}
	pN = m.Env.PyDict_SetItem(m, b, hW, ay)
	a = m.M
	hX = pN
cE:
	hY = 0
	if hX < hY {
		J = hY
		K = bv
		L = ay
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	bx = 277
	cg = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[29])))
	ab = Fn1325(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[88])))
	pS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if h2 == 0 {
		goto cF
	}
	pT = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ab, h1)
	a = m.M
	az = pT
cG:
	if az == 0 {
		bI = bx
		bJ = ab
		bK = cg
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	by = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[45])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[15])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[102])))
	a0 = Fn1327(m, by+720400, pV, pW, pX, pY)
	a = m.M
	if a0 == 0 {
		dq = bx
		dr = az
		ds = cg
		goto w
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	aA = Fn1326(m, az, c+52, -2147483647, h5)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h7
	if h7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		goto aE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if aA == 0 {
		aC = bx
		goto i
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[103])))
	if p0 != p1 {
		goto cH
	}
	p3 = m.Env.PyDict_SetItem(m, b, ia, aA)
	a = m.M
	ib = p3
cI:
	ic = 0
	if ib < ic {
		J = ic
		K = bx
		L = aA
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto aF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ie
	if ie != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[37])))
	aB = Fn1329(m, s, p6, t, b, u, 1)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	ig = 0
	ci = ig
	cj = b
	ck = ig
	cl = s
	goto r
cl:
	oC = m.Env.PyObject_SetItem(m, b, gW, V)
	a = m.M
	gX = oC
	goto cm
cn:
	oM = m.Env.PyObject_SetItem(m, b, g2, W)
	a = m.M
	g3 = oM
	goto co
cp:
	oS = m.Env.PyObject_GetAttr(m, X, g7)
	a = m.M
	ar = oS
	goto cq
cr:
	o2 = m.Env.PyObject_SetItem(m, b, hg, as)
	a = m.M
	hh = o2
	goto cs
ct:
	o8 = m.Env.PyObject_GetAttr(m, Y, hl)
	a = m.M
	at = o8
	goto cu
cv:
	pi = m.Env.PyObject_SetItem(m, b, hu, au)
	a = m.M
	hv = pi
	goto cw
cx:
	po = m.Env.PyObject_GetAttr(m, Z, hz)
	a = m.M
	av = po
	goto cy
cz:
	py = m.Env.PyObject_SetItem(m, b, hI, aw)
	a = m.M
	hJ = py
	goto cA
cB:
	pE = m.Env.PyObject_GetAttr(m, aa, hN)
	a = m.M
	ax = pE
	goto cC
cD:
	pO = m.Env.PyObject_SetItem(m, b, hW, ay)
	a = m.M
	hX = pO
	goto cE
cF:
	pU = m.Env.PyObject_GetAttr(m, ab, h1)
	a = m.M
	az = pU
	goto cG
cH:
	p4 = m.Env.PyObject_SetItem(m, b, ia, aA)
	a = m.M
	ib = p4
	goto cI
cJ:
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ih = 0
	ii = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[15])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[37])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, aB)
	a = m.M
	if qa < ih {
		j0 = ih
		j1 = aB
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < il {
		goto aH
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	if im != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto aI
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	ip = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ip {
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iq
	if iq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ir = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[37])))
	a1 = Fn1325(m, qc)
	a = m.M
	if a1 == 0 {
		e = 1
		f = 289
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if w == 0 {
		it = 0
		j3 = 289
		j4 = a1
		j5 = it
		j6 = it
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iw + 1
cK:
	ch = 289
	h = Fn1330(m, w)
	a = m.M
	if h == 0 {
		y = ch
		z = w
		A = w
		B = 0
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	iz = 0
	i = Fn1331(m, iz, h)
	a = m.M
	if i != 0 {
		goto cL
	}
	jp = ch
	jq = w
	jr = 0
	js = iz
cM:
	do = 0
	j = do
	k = jp
	l = jq
	n = jr
	o = do
	p = js
	q = do
	r = h
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	a2 = Fn1326(m, bG, c+52, -2147483647, dp)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if a2 != 0 {
		goto cO
	}
	jv = 0
	j = dp
	k = jo
	l = I
	n = i
	o = jv
	p = d
	q = jv
	r = h
	goto b
cL:
	iA = 0
	dk = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[38])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	d = Fn1328(m, i, h, iB, iB, iA, qd, qe)
	a = m.M
	if d == 0 {
		dl = 0
		j = dl
		k = ch
		l = w
		n = i
		o = dl
		p = dl
		q = iA
		r = h
		goto b
	}
	if h == w {
		goto cP
	}
	iC = 0
	qf = m.G1
	qg = m.Env.PyDict_SetItemString(m, d, qf+88144, w)
	a = m.M
	if !(iC <= qg) {
		iD = 0
		j = iD
		k = ch
		l = w
		n = i
		o = iD
		p = d
		q = iC
		r = h
		goto b
	}
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = m.G9
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[76])))
	if qh != qi {
		goto cQ
	}
	qk = m.G26
	ql = m.Env.PyDict_SetItem(m, d, iG, qk)
	a = m.M
	iH = ql
cR:
	dm = 0
	if dm <= iH {
		goto cS
	}
	D = 296
	E = i
	F = d
	G = dm
	H = h
	goto e
cQ:
	qm = m.G26
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[105])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[15])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[106])))
	ac = Fn1327(m, bz+720416, qo, qp, qq, qr)
	a = m.M
	if ac == 0 {
		D = 298
		E = i
		F = d
		G = dm
		H = h
		goto e
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G9
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[107])))
	if qt != qu {
		goto cT
	}
	qw = m.Env.PyDict_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qw
cU:
	iK = 0
	if iK <= iJ {
		goto cV
	}
	iL = 0
	j = iL
	k = 298
	l = ac
	n = i
	o = iL
	p = d
	q = iK
	r = h
	goto b
cT:
	qx = m.Env.PyObject_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qx
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iM {
		goto aP
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iN
	if iN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	bA = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[109])))
	ad = Fn1327(m, bA+720432, qy, qz, qA, qB)
	a = m.M
	if ad == 0 {
		D = 310
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qE = m.G9
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[91])))
	if qD != qE {
		goto cW
	}
	qG = m.Env.PyDict_SetItem(m, d, iO, ad)
	a = m.M
	iP = qG
cX:
	iQ = 0
	if iQ <= iP {
		goto cY
	}
	iR = 0
	j = iR
	k = 310
	l = ad
	n = i
	o = iR
	p = d
	q = iQ
	r = h
	goto b
cW:
	qH = m.Env.PyObject_SetItem(m, d, iO, ad)
	a = m.M
	iP = qH
	goto cX
cY:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto aQ
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	bB = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[110])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[45])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[15])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[111])))
	ae = Fn1327(m, bB+720448, qI, qJ, qK, qL)
	a = m.M
	if ae == 0 {
		D = 322
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G9
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[94])))
	if qN != qO {
		goto cZ
	}
	qQ = m.Env.PyDict_SetItem(m, d, iU, ae)
	a = m.M
	iV = qQ
c0:
	iW = 0
	if iW <= iV {
		goto c1
	}
	iX = 0
	j = iX
	k = 322
	l = ae
	n = i
	o = iX
	p = d
	q = iW
	r = h
	goto b
cZ:
	qR = m.Env.PyObject_SetItem(m, d, iU, ae)
	a = m.M
	iV = qR
	goto c0
c1:
	iY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	bC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[45])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[15])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[113])))
	af = Fn1327(m, bC+720464, qS, qT, qU, qV)
	a = m.M
	if af == 0 {
		D = 329
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G9
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[97])))
	if qX != qY {
		goto c2
	}
	q0 = m.Env.PyDict_SetItem(m, d, i0, af)
	a = m.M
	i1 = q0
c3:
	i2 = 0
	if i2 <= i1 {
		goto c4
	}
	i3 = 0
	j = i3
	k = 329
	l = af
	n = i
	o = i3
	p = d
	q = i2
	r = h
	goto b
c2:
	q1 = m.Env.PyObject_SetItem(m, d, i0, af)
	a = m.M
	i1 = q1
	goto c3
c4:
	i4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	bD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[45])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[15])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[115])))
	ag = Fn1327(m, bD+720480, q2, q3, q4, q5)
	a = m.M
	if ag == 0 {
		D = 336
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[100])))
	if q7 != q8 {
		goto c5
	}
	ra = m.Env.PyDict_SetItem(m, d, i6, ag)
	a = m.M
	i7 = ra
c6:
	i8 = 0
	if i8 <= i7 {
		goto c7
	}
	i9 = 0
	j = i9
	k = 336
	l = ag
	n = i
	o = i9
	p = d
	q = i8
	r = h
	goto b
c5:
	rb = m.Env.PyObject_SetItem(m, d, i6, ag)
	a = m.M
	i7 = rb
	goto c6
c7:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ja {
		goto aT
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jb
	if jb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bE = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[116])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[45])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[15])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[117])))
	ah = Fn1327(m, bE+720496, rc, rd, re, rf)
	a = m.M
	if ah == 0 {
		D = 346
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[103])))
	if rh != ri {
		goto c8
	}
	rk = m.Env.PyDict_SetItem(m, d, jc, ah)
	a = m.M
	jd = rk
c9:
	je = 0
	if je <= jd {
		goto da
	}
	jf = 0
	j = jf
	k = 346
	l = ah
	n = i
	o = jf
	p = d
	q = je
	r = h
	goto b
c8:
	rl = m.Env.PyObject_SetItem(m, d, jc, ah)
	a = m.M
	jd = rl
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aU
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	bF = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[45])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[15])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
	ai = Fn1327(m, bF+720512, rm, rn, ro, rp)
	a = m.M
	if ai == 0 {
		D = 358
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rs = m.G9
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[120])))
	if rr != rs {
		goto db
	}
	ru = m.Env.PyDict_SetItem(m, d, ji, ai)
	a = m.M
	jj = ru
dc:
	jk = 0
	if jk <= jj {
		goto dd
	}
	jl = 0
	j = jl
	k = 358
	l = ai
	n = i
	o = jl
	p = d
	q = jk
	r = h
	goto b
db:
	rv = m.Env.PyObject_SetItem(m, d, ji, ai)
	a = m.M
	jj = rv
	goto dc
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jm {
		goto aV
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jn
	if jn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	dn = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[38])))
	I = Fn1329(m, i, rx, h, d, dn, dn)
	a = m.M
	if I == 0 {
		D = 289
		E = i
		F = d
		G = dn
		H = h
		goto e
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jo = 288
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[66])))
	bG = Fn1325(m, rA)
	a = m.M
	if bG != 0 {
		goto cN
	}
	jp = jo
	jq = I
	jr = i
	js = d
	goto cM
cO:
	jw = 0
	jx = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[15])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[38])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, a2)
	a = m.M
	if !(jw <= rD) {
		j = jw
		k = 289
		l = I
		n = i
		o = 0
		p = d
		q = a2
		r = h
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto aY
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		goto aZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	jI = 1
	jJ = 392
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[38])))
	bH = Fn1325(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn1326(m, bH, c+52, -2147483648, 0)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto a1
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	if a3 == 0 {
		e = jI
		f = jJ
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[15])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[39])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, a3)
	a = m.M
	if !(jM <= rI) {
		jU = 392
		jV = jM
		jW = a3
		goto I
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jO {
		goto a2
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jP
	if jP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto d
	}
	jQ = 0
	jR = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[15])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[121])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, a4)
	a = m.M
	if !(jQ <= rL) {
		jU = 1
		jV = jQ
		jW = a4
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jS {
		goto g
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jT
	if jT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a7:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT != 0 {
		goto g
	}
	rU = m.G1
	rV = m.G3
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.Env.PyErr_SetString(m, rW, rU+65389)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
}
func Fn4152(m *base.Module, l0 int32) int32 {
	a := m.M
	var gV, b, gW, cc, gX, gY, gZ, cd, ce, a3, bt, cf, cg, ch, ci, cj int32
	var ck, bu, g0, g1, g2, g3, bv, cl, bw, cm, g4, cn, bx, g5, co, g6 int32
	var cp, cq, cr, cs, ct, cu, cv, by, r, aC, cw, cx, bz, g7, g8, af int32
	var a4, L, g9, ha, cy, cz, hb, cA, cB, bA, aD, hc, hd, bB, a5, bC int32
	var bD, a6, a7, bE, a8, bF, bG, he, hf, cC, cD, a9, hg, ba, cE, cF int32
	var hh, cG, cH, hi, aE, cI, hj, cJ, hk, cK, hl, cL, hm, cM, cN, cO int32
	var bH, cP, hn, ho, hp, cQ, cR, hq, cS, hr, cT, aF, cU, cV, cW, cX int32
	var hs, ht, bI, hu, hv, hw, cY, cZ, c0, c1, c2, c3, c4, hx, hy, hz int32
	var bJ, hA, c5, c6, c7, bK, c8, c9, bL, da, db, dc, dd, hB, hC, hD int32
	var bM, hE, hF, hG, hH, bN, hI, hJ, de, hK, hL, E, bO, hM, hN, hO int32
	var hP, hQ, hR, df, hS, dg, hT, N, dh, hU, di, ag, dj, hV, hW, hX int32
	var dk, dl, dm, dn, do, dp, hY, A, dq, dr, bb, ds, ah, dt, hZ, h0 int32
	var h1, du, dv, ai, dw, h2, h3, h4, dx, dy, dz, dA, dB, h5, dC, h6 int32
	var O, dD, h7, dE, aj, dF, h8, h9, ia, dG, dH, dI, dJ, dK, ib, dL int32
	var ic, P, dM, id, dN, ak, dO, ie, ig, ih, dP, dQ, dR, dS, dT, ii int32
	var aG, ij, Q, dU, ik, dV, al, dW, il, im, in, dX, dY, dZ, d0, bc int32
	var io, ip, am, d1, iq, ir, is, d2, d3, bP, it, iu, s, bQ, d4, d5 int32
	var an, d6, ao, d7, iv, iw, ix, d8, d9, ap, ea, iy, iz, iA, eb, ec int32
	var aq, ed, iB, iC, iD, ee, ef, eg, eh, bR, iE, iF, iG, B, ei, ej int32
	var bd, ek, ar, el, iH, iI, iJ, em, en, as, eo, iK, iL, iM, ep, eq int32
	var er, es, et, iN, eu, iO, R, ev, iP, ew, at, ex, iQ, iR, iS, ey int32
	var ez, eA, eB, eC, iT, eD, iU, S, eE, iV, eF, au, eG, iW, iX, iY int32
	var eH, eI, eJ, eK, eL, iZ, j, i0, T, eM, i1, eN, av, eO, i2, i3 int32
	var i4, eP, eQ, eR, eS, eT, i5, i6, aH, i7, i8, aw, eU, eV, bS, eW int32
	var i9, ja, jb, eX, eY, bT, jc, jd, je, U, eZ, e0, jf, jg, V, jh int32
	var e1, e2, ji, jj, jk, e3, e4, e5, e6, e7, e8, jl, jm, aI, jn, jo int32
	var ax, e9, fa, fb, fc, jp, jq, jr, fd, fe, js, jt, F, be, v, ff int32
	var fg, fh, ju, jv, jw, bU, fi, jx, jy, jz, aJ, jA, jB, jC, jD, W int32
	var jE, aK, ay, fj, fk, fl, fm, fn, fo, jF, jG, jH, fp, fq, jI, jJ int32
	var C, t, fr, bf, fs, jK, jL, jM, ft, fu, jN, jO, jP, bV, fv, jQ int32
	var jR, jS, aL, jT, jU, jV, jW, X, jX, aM, az, fw, fx, fy, fz, fA int32
	var fB, jY, jZ, j0, fC, fD, fE, fF, j1, j2, e, K, fG, fH, j3, j4 int32
	var j5, j6, j7, j8, fI, j9, ka, fJ, fK, fL, fM, kb, kc, kd, fN, ke int32
	var kf, kg, kh, fO, bW, bX, G, fP, fQ, ki, kj, kk, fR, fS, kl, km int32
	var kn, bY, aN, ko, kp, kq, kr, H, ks, aO, kt, ku, kv, fT, kw, kx int32
	var fU, fV, fW, fX, bg, I, fY, fZ, ky, kz, kA, bZ, aP, kB, kC, kD int32
	var kE, J, kF, aQ, kG, kH, kI, f0, kJ, kK, f1, f2, f3, f4, f5, kL int32
	var kM, Y, kN, f6, f7, kO, kP, kQ, f8, f9, ga, gb, kR, kS, D, u int32
	var gc, bh, gd, kT, kU, kV, ge, gf, kW, kX, kY, b0, gg, kZ, k0, k1 int32
	var aR, k2, k3, k4, k5, Z, k6, aS, aA, gh, gi, gj, gk, gl, gm, k7 int32
	var k8, k9, gn, gp, aB, gq, gr, la, lb, lc, gs, gt, b1, gu, gv, b2 int32
	var b3, b4, k, l, n, o, gw, p, q, gx, f, g, h, i, gy, bi int32
	var aT, bj, bk, bl, bm, gz, gA, aa, ab, ac, ad, ae, gB, gC, aU, aV int32
	var aW, aX, w, x, y, z, gD, gE, aY, aZ, a0, bn, bo, bp, gF, gG int32
	var a1, a2, bq, br, b5, gH, gI, gJ, b6, b7, gK, gL, ld, le, lf, b8 int32
	var b9, gM, gN, gO, gP, c, d, lg, gQ, lh, li, ca, gR, bs, lj, gS int32
	var gT, lk, ll, lm, ln, lo, lp, gU, cb int32
	var lq, lr int64
	_, _, _, _, _, _, _, _ = g4, jh, jE, jX, ks, kF, kN, k6
	gV = m.G0
	b = gV - 256
	m.G0 = b
	gW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[122])))
	if cc == 0 {
		goto aA
	}
	if cc != l0 {
		goto aB
	}
	cb = 0
v:
	m.G0 = b + 256
	return cb
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aC:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[122]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[123]))) = a3
	bt = 0
	if a3 != 0 {
		goto aD
	}
	c = 1
	d = bt
a:
	lg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[122])))
	if gQ == 0 {
		goto aE
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[123])))
	if d^1|base.B2i32(li == 0) != 0 {
		bs = gQ
		goto aF
	}
	ca = m.G1
	Fn4167(m, ca+4495, c, ca+843)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[122])))
	if gR == 0 {
		goto g
	}
	bs = gR
aF:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[122]))) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
g:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[122])))
	if lp != 0 {
		goto aG
	}
	gU = -1
aH:
	cb = gU
	goto v
aB:
	gX = m.G1
	gY = m.G6
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+99225)
	a = m.M
	cb = -1
	goto v
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf + 1
aI:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[124]))) = ch
	if ch == 0 {
		c = 1
		d = bt
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[125]))) = cj
	if cj == 0 {
		c = 1
		d = bt
		goto a
	}
	ck = 0
	bu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[122])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[124])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bu+87812, g1)
	a = m.M
	if !(ck <= g2) {
		c = 1
		d = ck
		goto a
	}
	g3 = m.G7
	bv = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bv&-65536 == 51314688 {
		goto aJ
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bv) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bv)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw + 4500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw + 57452
	cm = b + 48
	g4 = m.Env.PyOS_snprintf(m, cm, int32(200), bw+78831, b+cl)
	a = m.M
	cn = 1
	bx = 0
	g5 = m.Env.PyErr_WarnEx(m, bx, cm, cn)
	a = m.M
	if g5 < bx {
		c = cn
		d = bx
		goto a
	}
aJ:
	co = 0
	g6 = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[126]))) = cp
	if cp == 0 {
		c = 1
		d = co
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+106664, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127]))) = cs
	if cs == 0 {
		c = 1
		d = cq
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+106664, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[128]))) = cv
	if cv == 0 {
		c = 1
		d = ct
		goto a
	}
	by = 0
	r = m.Env.PyBytes_FromStringAndSize(m, by, int32(1389))
	a = m.M
	if r == by {
		c = 1
		d = by
		goto a
	}
	aC = r + 16
	cw = 0
	cx = cw
	bz = cw
aK:
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+312976+bz))))
	af = cx
	a4 = g8 | 65280
	L = bz + 1
aL:
	if a4&1 == 0 {
		goto aM
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+312976+L))))
	*(*uint8)(unsafe.Add(a, uint32(aC+af))) = uint8(ha)
	cy = 1
	a6 = af + cy
	a7 = L + cy
aN:
	if 1389 <= uint32(a6) {
		goto aO
	}
	if a4&512 == 0 {
		cx = a6
		bz = a7
		goto aK
	}
	af = a6
	a4 = int32(uint32(a4) >> 1)
	L = a7
	goto aL
aO:
	if a7 != 940 {
		goto aP
	}
	bE = 0
	a8 = bE
	bF = bE
	bG = bE
aQ:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+312576+a8))))
	cC = hf & 63
	cD = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aC+bF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cD {
		ba = a9
		goto w
	}
	if uint32(bG) < 11 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = hg
w:
	if ba != 0 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	c = 1
	d = 0
	goto a
aM:
	cz = L + 2
	hb = m.G1
	cA = hb + 312976 + L
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bA = cB & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aS
	}
	bB = cz
	a5 = aD
	bC = bA
y:
	bD = a5 + 3
	if bD == 0 {
		goto aT
	}
	base.MemoryCopy(m, aC+af, aC+(af-(bC+a5))+-3, bD)
aT:
	a6 = bD + af
	a7 = bB
	goto aN
aS:
	if !(base.I32_extend8_s(aD) < 0) {
		bB = cz
		a5 = aD & 31
		bC = aD<<2&384 + bA
		goto y
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+312976+L+2))))
	bB = L + 3
	a5 = hd
	bC = aD<<7&16256 + bA
	goto y
z:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = gO
	d = gP
	goto a
aP:
	ld = m.G1
	le = m.G6
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	m.Env.PyErr_SetString(m, lf, ld+77335)
	a = m.M
	b8 = 1
	b9 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		c = b8
		d = b9
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		c = b8
		d = b9
		goto a
	}
	gO = b8
	gP = b9
	goto z
aU:
	hi = m.G1
	aE = aC + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, aE, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[129]))) = cI
	if cI == 0 {
		goto h
	}
	hj = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, aE+8, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[130]))) = cJ
	if cJ == 0 {
		goto h
	}
	hk = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, aE+18, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[131]))) = cK
	if cK == 0 {
		goto h
	}
	hl = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, aE+28, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[132]))) = cL
	if cL == 0 {
		goto h
	}
	hm = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, aE+117, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[133]))) = cM
	if cM == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = 140
aV:
	cP = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn+938484+bH)))
	hp = m.Env.PyObject_Hash(m, ho)
	a = m.M
	if hp == -1 {
		goto aW
	}
	cQ = bH + 4
	if cQ == 556 {
		goto aX
	}
	bH = cQ
	goto aV
aR:
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(hh+938484+a8+140))) = ba
	cG = bF + cC
	cH = bG + 1
	if cH != 99 {
		a8 = a8 + 4
		bF = cG
		bG = cH
		goto aQ
	}
	goto aU
h:
	b6 = 1
	b7 = 0
	gK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gK {
		c = b6
		d = b7
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gL
	if gL == 0 {
		gO = b6
		gP = b7
		goto z
	}
	c = b6
	d = b7
	goto a
aX:
	cR = 1
	hq = m.G1
	cS = m.Env.PyLong_FromLong(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[134]))) = cS
	if cS == 0 {
		c = cR
		d = cP
		goto a
	}
	hr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	cT = 1
	aF = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cU = m.G1
	cV = Fn4153(m, 0, cU+763968, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[135]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		bI = cV
		goto aZ
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[135])))
	bI = ht
aZ:
	if bI != 0 {
		cY = bI
		goto B
	}
aY:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a1
	}
	c = 1
	d = cT
	goto a
aW:
	c = 1
	d = cP
	goto a
B:
	cZ = m.G1
	c0 = 0
	c1 = Fn4153(m, cY, cZ+764056, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[136]))) = c1
	if c1 == c0 {
		goto a2
	}
	c2 = m.G1
	c3 = 0
	c4 = Fn4153(m, c3, c2+764076, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[137]))) = c4
	if c4 != 0 {
		goto a3
	}
a2:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx != 0 {
		goto c
	}
a3:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	bJ = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[135])))
	c5 = 0
	c6 = Fn4153(m, hA, bJ+764656, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[138]))) = c6
	if c6 == c5 {
		goto m
	}
	c7 = m.G1
	bK = 0
	c8 = Fn4153(m, bK, c7+764676, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[139]))) = c8
	if c8 == bK {
		goto m
	}
	c9 = m.G1
	bL = 0
	da = Fn4153(m, bL, c9+764696, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[140]))) = da
	if da == bL {
		goto m
	}
	db = m.G1
	dc = 0
	dd = Fn4153(m, dc, db+764716, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[141]))) = dd
	if dd != 0 {
		goto a4
	}
m:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto c
	}
a4:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[142])))
	if hD == 0 {
		goto a5
	}
	bM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[122])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[143])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[144])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto c
	}
a5:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto c
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bN, hI+4500)
	a = m.M
	if hJ != 0 {
		goto a6
	}
	de = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[122])))
	hL = m.Env.PyDict_SetItemString(m, bN, de+4500, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
a6:
	E = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148]))) = E + 939008
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149]))) = E + 938940
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150]))) = E + 938908
	hM = Fn4154(m)
	a = m.M
	if hM < 0 {
		goto c
	}
	hN = Fn4155(m)
	a = m.M
	if hN < 0 {
		goto c
	}
	hO = Fn4156(m)
	a = m.M
	if hO < 0 {
		goto c
	}
	hP = Fn4157(m)
	a = m.M
	if hP < 0 {
		goto c
	}
	hQ = Fn4158(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn4159(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	df = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dg = 1
	hT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[152])))
	N = Fn4160(m, hT, b+48, dg)
	a = m.M
	if N != 0 {
		goto a7
	}
	c = 1
	d = dg
	goto a
a1:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[135])))
	cY = hw
	goto B
c:
	gJ = 1
	c = gJ
	d = gJ
	goto a
a7:
	dh = 1
	hU = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[151])))
	ag = Fn4161(m, N, di)
	a = m.M
	if ag == 0 {
		p = dh
		q = N
		goto d
	}
	dj = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[123])))
	hX = m.Env.PyDict_SetItem(m, hW, di, ag)
	a = m.M
	if hX < dj {
		k = dh
		l = N
		n = dj
		o = ag
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	do = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	dp = 2
	hY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[154])))
	A = Fn4160(m, hY, b+48, dp)
	a = m.M
	if A != 0 {
		goto a8
	}
	c = dp
	d = 1
	goto a
E:
	b5 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gH {
		c = bq
		d = b5
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gI
	if gI != 0 {
		c = bq
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c = bq
	d = b5
	goto a
j:
	if a2 != 0 {
		bq = a1
		br = a2
		goto E
	}
	c = a1
	d = 1
	goto a
F:
	gF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gF {
		a1 = bn
		a2 = bo
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gG
	if gG != 0 {
		a1 = bn
		a2 = bo
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	a1 = bn
	a2 = bo
	goto j
k:
	if a0 == 0 {
		a1 = aY
		a2 = aZ
		goto j
	}
	bn = aY
	bo = aZ
	bp = a0
	goto F
f:
	gD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gD {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gE
	if gE != 0 {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aY = w
	aZ = x
	a0 = z
	goto k
l:
	if aW == 0 {
		aY = aU
		aZ = aV
		a0 = aX
		goto k
	}
	w = aU
	x = aV
	y = aW
	z = aX
	goto f
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aU = aa
	aV = ab
	aW = ad
	aX = ae
	goto l
n:
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto G
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	if bk == 0 {
		aU = bi
		aV = bj
		aW = bl
		aX = bm
		goto l
	}
	aa = bi
	ab = bj
	ac = bk
	ad = bl
	ae = bm
	goto i
b:
	gy = 0
	bi = f
	aT = g
	bj = h
	bk = gy
	bl = gy
	bm = i
	goto n
d:
	gx = 0
	f = p
	g = q
	h = gx
	i = gx
	goto b
e:
	gw = 0
	bi = k
	aT = l
	bj = n
	bk = o
	bl = gw
	bm = gw
	goto n
a8:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[155])))
	bb = 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[153])))
	ah = Fn4161(m, A, ds)
	a = m.M
	if ah == 0 {
		p = bb
		q = A
		goto d
	}
	dt = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[123])))
	h1 = m.Env.PyDict_SetItem(m, h0, ds, ah)
	a = m.M
	if h1 < dt {
		k = bb
		l = A
		n = dt
		o = ah
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	ai = Fn4161(m, A, dr)
	a = m.M
	if ai == 0 {
		p = bb
		q = A
		goto d
	}
	dw = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[123])))
	h4 = m.Env.PyDict_SetItem(m, h3, dr, ai)
	a = m.M
	if h4 < dw {
		k = bb
		l = A
		n = dw
		o = ai
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	dB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	dC = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[154])))
	O = Fn4160(m, h6, b+48, dC)
	a = m.M
	if O == 0 {
		c = 3
		d = dC
		goto a
	}
	dD = 3
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[156])))
	aj = Fn4161(m, O, dE)
	a = m.M
	if aj == 0 {
		p = dD
		q = O
		goto d
	}
	dF = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[123])))
	ia = m.Env.PyDict_SetItem(m, h9, dE, aj)
	a = m.M
	if ia < dF {
		k = dD
		l = O
		n = dF
		o = aj
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	dK = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	dL = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[158])))
	P = Fn4160(m, ic, b+48, dL)
	a = m.M
	if P == 0 {
		c = 4
		d = dL
		goto a
	}
	dM = 4
	id = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[157])))
	ak = Fn4161(m, P, dN)
	a = m.M
	if ak == 0 {
		p = dM
		q = P
		goto d
	}
	dO = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[123])))
	ih = m.Env.PyDict_SetItem(m, ig, dN, ak)
	a = m.M
	if ih < dO {
		k = dM
		l = P
		n = dO
		o = ak
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	dT = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	aG = 1
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[160])))
	Q = Fn4160(m, ij, b+48, aG)
	a = m.M
	if Q == 0 {
		c = 5
		d = aG
		goto a
	}
	dU = 5
	ik = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[159])))
	al = Fn4161(m, Q, dV)
	a = m.M
	if al == 0 {
		p = dU
		q = Q
		goto d
	}
	dW = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[123])))
	in = m.Env.PyDict_SetItem(m, im, dV, al)
	a = m.M
	if in < dW {
		k = dU
		l = Q
		n = dW
		o = al
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bc = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[161])))
	am = Fn4160(m, ip, bc, bc)
	a = m.M
	if am == 0 {
		c = 7
		d = aG
		goto a
	}
	d1 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[123])))
	ir = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[162])))
	is = m.Env.PyDict_SetItem(m, iq, ir, am)
	a = m.M
	if !(0 <= is) {
		f = 7
		g = am
		h = bc
		i = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	bP = m.G1
	lr = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lr
	it = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[162])))
	s = Fn4160(m, iu, b+48, 3)
	a = m.M
	if s == 0 {
		c = 8
		d = aG
		goto a
	}
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[164])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[165])))
	an = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[163])))
	ao = Fn4161(m, s, d6)
	a = m.M
	if ao == 0 {
		b2 = an
		b3 = s
		b4 = bc
		goto o
	}
	d7 = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[123])))
	ix = m.Env.PyDict_SetItem(m, iw, d6, ao)
	a = m.M
	if ix < d7 {
		k = an
		l = s
		n = d7
		o = ao
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	ap = Fn4161(m, s, d5)
	a = m.M
	if ap == 0 {
		p = an
		q = s
		goto d
	}
	ea = 0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[123])))
	iA = m.Env.PyDict_SetItem(m, iz, d5, ap)
	a = m.M
	if iA < ea {
		k = an
		l = s
		n = ea
		o = ap
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	aq = Fn4161(m, s, d4)
	a = m.M
	if aq == 0 {
		p = an
		q = s
		goto d
	}
	ed = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[123])))
	iD = m.Env.PyDict_SetItem(m, iC, d4, aq)
	a = m.M
	if iD < ed {
		k = an
		l = s
		n = ed
		o = aq
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bR = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[168])))
	B = Fn4160(m, iG, b+48, 2)
	a = m.M
	if B != 0 {
		goto a9
	}
	c = 9
	d = aG
	goto a
o:
	f = b2
	g = b3
	h = b4
	i = 0
	goto b
a9:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[167])))
	bd = 9
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[166])))
	ar = Fn4161(m, B, ek)
	a = m.M
	if ar == 0 {
		p = bd
		q = B
		goto d
	}
	el = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[123])))
	iJ = m.Env.PyDict_SetItem(m, iI, ek, ar)
	a = m.M
	if iJ < el {
		k = bd
		l = B
		n = el
		o = ar
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto V
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	as = Fn4161(m, B, ej)
	a = m.M
	if as == 0 {
		p = bd
		q = B
		goto d
	}
	eo = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[123])))
	iM = m.Env.PyDict_SetItem(m, iL, ej, as)
	a = m.M
	if iM < eo {
		k = bd
		l = B
		n = eo
		o = as
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	et = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	eu = 1
	iO = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[170])))
	R = Fn4160(m, iO, b+48, eu)
	a = m.M
	if R == 0 {
		c = 10
		d = eu
		goto a
	}
	ev = 10
	iP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[169])))
	at = Fn4161(m, R, ew)
	a = m.M
	if at == 0 {
		p = ev
		q = R
		goto d
	}
	ex = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[123])))
	iS = m.Env.PyDict_SetItem(m, iR, ew, at)
	a = m.M
	if iS < ex {
		k = ev
		l = R
		n = ex
		o = at
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eA {
		goto Z
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eB
	if eB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	eC = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	eD = 1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[170])))
	S = Fn4160(m, iU, b+48, eD)
	a = m.M
	if S == 0 {
		c = 11
		d = eD
		goto a
	}
	eE = 11
	iV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[171])))
	au = Fn4161(m, S, eF)
	a = m.M
	if au == 0 {
		p = eE
		q = S
		goto d
	}
	eG = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[123])))
	iY = m.Env.PyDict_SetItem(m, iX, eF, au)
	a = m.M
	if iY < eG {
		k = eE
		l = S
		n = eG
		o = au
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	eL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	j = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[170])))
	T = Fn4160(m, i0, b+48, j)
	a = m.M
	if T == 0 {
		c = 12
		d = j
		goto a
	}
	eM = 12
	i1 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[172])))
	av = Fn4161(m, T, eN)
	a = m.M
	if av == 0 {
		p = eM
		q = T
		goto d
	}
	eO = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[123])))
	i4 = m.Env.PyDict_SetItem(m, i3, eN, av)
	a = m.M
	if i4 < eO {
		k = eM
		l = T
		n = eO
		o = av
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eP {
		goto ac
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eQ
	if eQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto ad
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	eT = 16
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[157])))
	aH = Fn4162(m, i6)
	a = m.M
	if aH == 0 {
		c = eT
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	aw = Fn4163(m, aH, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aw == 0 {
		c = eT
		d = j
		goto a
	}
	bS = 0
	eW = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[123])))
	ja = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[173])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, aw)
	a = m.M
	if !(bS <= jb) {
		f = 16
		g = aw
		h = bS
		i = 0
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	bT = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[174])))
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[175])))
	je = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[176])))
	U = Fn4164(m, jc, jd, je)
	a = m.M
	if U == 0 {
		c = 22
		d = j
		goto a
	}
	eZ = 22
	e0 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[174])))
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[126])))
	V = Fn4165(m, jf, jg, U)
	a = m.M
	if V == 0 {
		b2 = eZ
		b3 = U
		b4 = bS
		goto o
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e1 = 0
	e2 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[123])))
	jj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[174])))
	jk = m.Env.PyDict_SetItem(m, ji, jj, V)
	a = m.M
	if !(e1 <= jk) {
		e3 = 0
		bi = eZ
		aT = U
		bj = e1
		bk = e3
		bl = V
		bm = e3
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	e8 = 27
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[166])))
	aI = Fn4162(m, jm)
	a = m.M
	if aI == 0 {
		c = e8
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	ax = Fn4163(m, aI, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	if ax == 0 {
		c = e8
		d = j
		goto a
	}
	fb = 0
	fc = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[123])))
	jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[178])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, ax)
	a = m.M
	if !(fb <= jr) {
		f = 27
		g = ax
		h = fb
		i = 0
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[156])))
	F = Fn4162(m, jt)
	a = m.M
	if F == 0 {
		c = 32
		d = j
		goto a
	}
	be = 32
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		ff = 0
		w = be
		x = ff
		y = F
		z = ff
		goto f
	}
	fg = 0
	fh = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[179])))
	jv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[180])))
	jw = m.Env.PyDict_SetItem(m, v, ju, jv)
	a = m.M
	if jw < fg {
		w = be
		x = fg
		y = F
		z = v
		goto f
	}
	bU = 0
	fi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[181])))
	jy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[182])))
	jz = m.Env.PyDict_SetItem(m, v, jx, jy)
	a = m.M
	if jz < bU {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	aJ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[183])))
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[175])))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[184])))
	W = Fn4166(m, aJ+763888, 8, jA, jB, jC, jD)
	a = m.M
	if W == 0 {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ay = Fn4163(m, F, b+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fj {
		goto ak
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fk
	if fk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if ay == 0 {
		c = 32
		d = j
		goto a
	}
	fn = 0
	fo = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[123])))
	jG = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[183])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, ay)
	a = m.M
	if !(fn <= jH) {
		f = 32
		g = ay
		h = fn
		i = 0
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[156])))
	C = Fn4162(m, jJ)
	a = m.M
	if C == 0 {
		c = 64
		d = j
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bq = 64
		br = C
		goto E
	}
	fr = 0
	bf = 64
	fs = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[179])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[185])))
	jM = m.Env.PyDict_SetItem(m, t, jK, jL)
	a = m.M
	if !(fr <= jM) {
		aa = bf
		ab = C
		ac = t
		ad = fr
		ae = 0
		goto i
	}
	ft = 0
	fu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[186])))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[163])))
	jP = m.Env.PyDict_SetItem(m, t, jN, jO)
	a = m.M
	if !(ft <= jP) {
		aa = bf
		ab = C
		ac = t
		ad = ft
		ae = 0
		goto i
	}
	bV = 0
	fv = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[181])))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[182])))
	jS = m.Env.PyDict_SetItem(m, t, jQ, jR)
	a = m.M
	if !(bV <= jS) {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	aL = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[187])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[123])))
	jW = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[188])))
	X = Fn4166(m, aL+763904, 8, jT, jU, jV, jW)
	a = m.M
	if X == 0 {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	if aM == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	az = Fn4163(m, C, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if az == 0 {
		c = 64
		d = j
		goto a
	}
	fA = 0
	fB = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[123])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[187])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, az)
	a = m.M
	if !(fA <= j0) {
		f = 64
		g = az
		h = fA
		i = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	fE = 0
	fF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[189])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[175])))
	e = Fn4164(m, j1, j2, fE)
	a = m.M
	if e == 0 {
		c = 83
		d = j
		goto a
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		gv = fE
		goto aq
	}
	fG = 0
	fH = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[190])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[191])))
	j5 = m.Env.PyDict_SetItem(m, K, j3, j4)
	a = m.M
	if j5 < fG {
		gu = fG
		goto ar
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[192])))
	if j6 != j7 {
		goto ba
	}
	j9 = m.Env.PyDict_SetItem(m, e, fI, K)
	a = m.M
	fJ = j9
bb:
	fK = 0
	if fJ < fK {
		gu = fK
		goto ar
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto as
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kc = m.G9
	kd = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[190])))
	if kb != kc {
		goto bc
	}
	ke = m.G5
	kf = m.Env.PyDict_SetItem(m, e, fN, ke)
	a = m.M
	fO = kf
bd:
	bW = 0
	if bW <= fO {
		goto be
	}
	f = 84
	g = e
	h = bW
	i = 0
	goto b
aq:
	f = 83
	g = e
	h = gv
	i = 0
	goto b
ar:
	f = 83
	g = e
	h = K
	i = gu
	goto b
ba:
	ka = m.Env.PyObject_SetItem(m, e, fI, K)
	a = m.M
	fJ = ka
	goto bb
bc:
	kg = m.G5
	kh = m.Env.PyObject_SetItem(m, e, fN, kg)
	a = m.M
	fO = kh
	goto bd
be:
	bX = 86
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b2 = bX
		b3 = e
		b4 = bW
		goto o
	}
	fP = 0
	fQ = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[193])))
	kj = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[194])))
	kk = m.Env.PyDict_SetItem(m, G, ki, kj)
	a = m.M
	if kk < fP {
		b1 = fP
		goto r
	}
	fR = 0
	fS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[181])))
	km = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[195])))
	kn = m.Env.PyDict_SetItem(m, G, kl, km)
	a = m.M
	if kn < fR {
		b1 = fR
		goto r
	}
	bY = 0
	aN = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[196])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[175])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[197])))
	H = Fn4166(m, aN+763920, bY, ko, kp, kq, kr)
	a = m.M
	if H == bY {
		b1 = bY
		goto r
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = m.G9
	kv = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[198])))
	if kt != ku {
		goto bf
	}
	kw = m.Env.PyDict_SetItem(m, e, fT, H)
	a = m.M
	fU = kw
bg:
	fV = 0
	if fV <= fU {
		goto bh
	}
	f = bX
	g = e
	h = fV
	i = H
	goto b
r:
	f = bX
	g = e
	h = G
	i = b1
	goto b
bf:
	kx = m.Env.PyObject_SetItem(m, e, fT, H)
	a = m.M
	fU = kx
	goto bg
bh:
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	bg = 90
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		p = bg
		q = e
		goto d
	}
	fY = 0
	fZ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[181])))
	kz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[164])))
	kA = m.Env.PyDict_SetItem(m, I, ky, kz)
	a = m.M
	if kA < fY {
		f = bg
		g = e
		h = fY
		i = I
		goto b
	}
	bZ = 0
	aP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[199])))
	kC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[175])))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	kE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[200])))
	J = Fn4166(m, aP+763936, bZ, kB, kC, kD, kE)
	a = m.M
	if J == bZ {
		f = bg
		g = e
		h = bZ
		i = I
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	if aQ == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kH = m.G9
	kI = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[201])))
	if kG != kH {
		goto bi
	}
	kJ = m.Env.PyDict_SetItem(m, e, f0, J)
	a = m.M
	f1 = kJ
bj:
	f2 = 0
	if f2 <= f1 {
		goto bk
	}
	f = bg
	g = e
	h = J
	i = f2
	goto b
bi:
	kK = m.Env.PyObject_SetItem(m, e, f0, J)
	a = m.M
	f1 = kK
	goto bj
bk:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	f5 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[189])))
	kM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[126])))
	Y = Fn4165(m, kL, kM, e)
	a = m.M
	if Y == 0 {
		gv = 0
		goto aq
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f6 = 0
	f7 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[123])))
	kP = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[189])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, Y)
	a = m.M
	if !(f6 <= kQ) {
		f = 83
		g = e
		h = Y
		i = f6
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[156])))
	D = Fn4162(m, kS)
	a = m.M
	if D == 0 {
		c = 102
		d = j
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		bn = 102
		bo = 0
		bp = D
		goto F
	}
	gc = 0
	bh = 102
	gd = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[179])))
	kU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[185])))
	kV = m.Env.PyDict_SetItem(m, u, kT, kU)
	a = m.M
	if kV < gc {
		w = bh
		x = gc
		y = u
		z = D
		goto f
	}
	ge = 0
	gf = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[202])))
	kX = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[189])))
	kY = m.Env.PyDict_SetItem(m, u, kW, kX)
	a = m.M
	if kY < ge {
		w = bh
		x = ge
		y = u
		z = D
		goto f
	}
	b0 = 0
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[181])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[182])))
	k1 = m.Env.PyDict_SetItem(m, u, kZ, k0)
	a = m.M
	if k1 < b0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	aR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[203])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[204])))
	Z = Fn4166(m, aR+763952, 8, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	if aS == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aA = Fn4163(m, D, b+52, -2147483647)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aA == 0 {
		c = 102
		d = j
		goto a
	}
	gl = 0
	gm = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[123])))
	k8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[203])))
	k9 = m.Env.PyDict_SetItem(m, k7, k8, aA)
	a = m.M
	if !(gl <= k9) {
		f = 102
		g = aA
		h = gl
		i = 0
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gq = 0
	gr = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[123])))
	lb = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[205])))
	lc = m.Env.PyDict_SetItem(m, la, lb, aB)
	a = m.M
	if !(gq <= lc) {
		f = 1
		g = aB
		h = gq
		i = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gs {
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gt
	if gt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
aE:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto g
	}
	ll = m.G1
	lm = m.G3
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+4495)
	a = m.M
	goto g
aG:
	gU = 0
	goto aH
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4733(m, l0, l1, 0)
	return a
}
func Fn6776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, mS, c, b, fo, mT, mU, fp, mV, mW, mX, mY, dZ, fq, mZ, m0 int32
	var m1, m2, fr, fs, bt, m3, ft, fu, fv, aT, fw, m4, m5, fx, fy, fz int32
	var bu, d0, fA, fB, d1, m6, aU, d2, m7, cP, d3, fC, fD, fE, fF, cu int32
	var fG, fH, fI, d4, m8, cQ, fJ, fK, fL, fM, cv, fN, fO, fP, fQ, m9 int32
	var cR, fR, fS, d5, fT, fU, fV, d6, d7, cS, fW, ab, na, d8, bv, nb int32
	var fX, d9, fY, ea, fZ, nc, am, an, ao, nd, eb, f0, ne, nf, ng, nh int32
	var f1, f2, bw, ni, f3, f4, f5, aV, nj, nk, f6, f7, f8, bx, f9, ga int32
	var gb, cT, nl, by, gc, nm, cU, ec, gd, ge, gf, gg, cw, bV, gh, gi int32
	var ed, bW, gj, gk, gl, gm, gn, gp, gq, gr, gs, nn, cV, gt, gu, ee int32
	var ef, eg, gv, eh, ei, gw, gx, bX, ej, cW, cX, cY, cZ, c0, gy, c1 int32
	var c2, c3, c4, c5, c6, gz, ek, bz, no, gA, el, gB, em, gC, np, nq int32
	var gD, gE, gF, gG, en, bA, nr, gH, eo, gI, ep, gJ, ns, gK, gL, gM int32
	var gN, gO, gP, ag, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, aW, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ap, ht, hu, hv int32
	var hw, hx, hy, hz, hA, eq, nt, er, nu, es, et, eu, hB, ev, ew, ex int32
	var nv, hC, ey, ez, eA, eB, hD, hE, nw, nx, bB, bC, bD, bE, bF, hF int32
	var hG, ny, nz, hH, nA, eC, nB, eD, eE, nC, hI, hJ, hK, nD, nE, bG int32
	var eF, hL, hM, nF, nG, bY, bZ, b0, A, B, C, D, E, F, G, H int32
	var I, J, K, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, hN, bH int32
	var h, i, j, g, ah, cx, f, aX, aq, hO, hP, hQ, nH, eG, bI, nI int32
	var hR, eH, hS, eI, hT, nJ, N, O, P, hU, hV, nK, eJ, nL, cy, hW int32
	var hX, nM, nN, nO, hY, ay, nP, hZ, nQ, h0, nR, nS, ar, ai, h1, h2 int32
	var h3, nT, eK, nU, cz, h4, h5, nV, nW, nX, h6, cc, nY, nZ, cd, ce int32
	var h7, h8, eL, eM, h9, ia, aY, bJ, c7, c8, ib, az, ic, id, ie, ig int32
	var ih, ii, as, n0, ij, ik, aZ, n1, il, im, eN, aj, n2, in, io, bK int32
	var ip, iq, ir, c9, n3, bL, is, n4, cf, cA, it, iu, eO, eP, iv, iw int32
	var bM, a0, da, db, eQ, cB, ix, iy, iz, iA, iB, iC, iD, iE, iF, n5 int32
	var eR, bN, n6, iG, eS, iH, eT, iI, n7, dc, dd, de, n8, a1, iJ, n9 int32
	var oa, ob, iK, oc, od, oe, cg, iL, iM, of, og, ch, iN, iO, iP, iQ int32
	var iR, iS, oh, df, iT, iU, oi, iV, oj, iW, ok, iX, ol, om, iY, on int32
	var oo, op, iZ, oq, or, os, ot, ac, i0, i1, i2, i3, ou, ov, ow, ox int32
	var oy, eU, i4, i5, oz, oA, oB, oC, eV, i6, dg, i7, i8, i9, ja, cC int32
	var dh, jb, jc, di, jd, je, jf, dj, jg, jh, ji, dk, jj, jk, jl, dl int32
	var jm, jn, jo, jp, jq, jr, js, oD, oE, jt, oF, oG, oH, oI, at, ju int32
	var jv, eW, eX, eY, eZ, jw, jx, e0, au, oJ, a2, jy, oK, oL, oM, oN int32
	var oO, jz, jA, jB, jC, jD, oP, oQ, oR, oS, oT, jE, ci, jF, jG, jH int32
	var e1, jI, jJ, jK, e2, e3, jL, jM, dm, jN, jO, oU, oV, p, q, r int32
	var s, t, u, v, dn, jP, jQ, jR, do, jS, jT, jU, dp, jV, jW, bO int32
	var jX, jY, jZ, oW, bP, a3, oX, j0, oY, oZ, o0, o1, o2, e4, j1, e5 int32
	var j2, o3, j3, e6, j4, o4, o5, e7, j5, o6, a4, j6, o7, o8, o9, j7 int32
	var j8, pa, e8, pb, cD, j9, ka, pc, pd, pe, kb, cj, pf, pg, cE, kc int32
	var kd, ke, kf, e9, fa, kg, kh, ki, fb, kj, kk, ph, pi, pj, fc, pk int32
	var pl, pm, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var kz, a5, S, T, U, aA, V, W, ad, X, Y, aB, aC, a6, a7, a8 int32
	var a9, pn, po, pp, aD, cF, ck, kA, cl, kB, cG, dq, pq, pr, ba, ps int32
	var kC, pt, kD, pu, pv, cm, kE, kF, pw, kG, kH, cH, dr, kI, kJ, kK int32
	var fd, fe, px, py, pz, kL, kM, pA, pB, pC, cI, cJ, kN, kO, kP, kQ int32
	var kR, kS, kT, pD, kU, pE, kV, pF, pG, av, bb, bc, cK, bd, be, cn int32
	var bf, bg, pH, pI, pJ, pK, pL, ff, kW, kX, pM, pN, pO, pP, fg, aE int32
	var aF, co, aG, aH, aI, aJ, kY, ds, kZ, k0, k1, k2, k3, k4, dt, k5 int32
	var k6, k7, du, k8, k9, la, dv, lb, lc, ld, dw, le, lf, lg, lh, li int32
	var lj, lk, aK, aL, aM, aN, ak, pQ, ll, pR, lm, pS, pT, pU, ln, pV int32
	var pW, pX, pY, bQ, lo, lp, lq, lr, ls, lt, pZ, dx, lu, lv, dy, dz int32
	var fh, cL, dA, fi, dB, dC, dD, dE, lw, n, w, e, k, o, x, y int32
	var z, dF, lx, ly, dG, lz, lA, dH, lB, lC, lD, p0, p1, p2, cp, p3 int32
	var lE, p4, p5, p6, lF, p7, p8, p9, qa, bR, lG, lH, lI, lJ, lK, lL int32
	var lM, qb, lN, lO, qc, qd, qe, bh, aO, aw, l, cq, cr, cM, bi, bj int32
	var qf, qg, qh, qi, qj, fj, lP, lQ, qk, ql, qm, qn, fk, aP, ax, aQ int32
	var cs, aR, aS, lR, dI, lS, lT, lU, lV, dJ, lW, lX, dK, lY, lZ, l3 int32
	var dL, l4, l5, l6, dM, l7, l8, l9, dN, ma, mb, mc, md, me, mf, mg int32
	var bk, bl, bm, bn, bo, bp, bq, br, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, Q, bs, R, bS, Z, qo, mt, qp, mu, qq, qr, qs int32
	var mv, qt, qu, qv, qw, bT, mw, mx, my, mz, mA, mB, mC, qx, dO, mD int32
	var mE, dP, fl, dQ, fm, mF, ct, bU, mG, mH, qy, aa, ae, L, af, dR int32
	var mI, mJ, dS, mK, mL, dT, mM, mN, qz, mO, cN, dU, al, qA, mP, mQ int32
	var mR, dV, dW, dX, cO, fn, dY int64
	_, _, _, _, _, _ = m1, ng, ob, oM, oR, o9
	d = 0
	mS = m.G0
	c = mS - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = d
	fo = c + 88
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mT {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 9:
		goto bN
	default:
		mP = c
		mQ = d
	}
bO:
	m.G0 = mP + 112
	return mQ
d:
	qA = *(*int32)(unsafe.Add(a, uint32(al)+108))
	mP = al
	mQ = qA
	goto bO
q:
	*(*int32)(unsafe.Add(a, uint32(cN)+56)) = -1
	Fn6268(m, cN)
	a = m.M
	al = dU
	goto d
c:
	dR = *(*int32)(unsafe.Add(a, uint32(L)+104))
	if dR == 0 {
		goto x
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mI {
		goto x
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mJ
	if mJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
x:
	dS = *(*int32)(unsafe.Add(a, uint32(L)+100))
	if dS == 0 {
		goto y
	}
	mK = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mK {
		goto y
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mL
	if mL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
y:
	dT = *(*int32)(unsafe.Add(a, uint32(L)+96))
	if dT == 0 {
		goto z
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mM {
		goto z
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mN
	if mN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
z:
	qz = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if qz == 0 {
		cN = aa
		dU = L
		goto q
	}
	Fn6696(m, 0)
	a = m.M
	mO = m.G1
	Fn6255(m, mO+40802, af, mO+2714)
	a = m.M
	cN = aa
	dU = L
	goto q
l:
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU)+108)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < mH {
		cN = ct
		dU = bU
		goto q
	}
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(qy))) = mH + 1
	cN = ct
	dU = bU
	goto q
az:
	if 1073741823 < fm {
		ct = dP
		bU = dQ
		goto l
	}
	mF = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mF
	if mF != 0 {
		ct = dP
		bU = dQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	ct = dP
	bU = dQ
	goto l
f:
	if Z == 0 {
		ct = Q
		bU = R
		goto l
	}
	qo = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[206])))
	qp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(qp)+64))
	if mu != 0 {
		goto bP
	}
	qq = m.Env.PyObject_Call(m, Z, mt, int32(0))
	a = m.M
	bT = qq
aA:
	mw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mw {
		goto aB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mx
	if mx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	my = 677
	if bT == 0 {
		aa = Q
		ae = bs
		L = R
		af = my
		goto c
	}
	mz = Fn6701(m, Q, bT, R+108)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < mA {
		goto aC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = mB
	if mB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aC:
	if mz == 1 {
		goto bQ
	}
	if mz != 0 {
		aa = Q
		ae = bs
		L = R
		af = my
		goto c
	}
	mC = *(*int32)(unsafe.Add(a, uint32(R)+108))
	*(*int32)(unsafe.Add(a, uint32(R)+108)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(mC)))
	dP = Q
	fl = mC
	dQ = R
	fm = qx
	goto az
aD:
	m.Env.X_Py_Dealloc(m, ms)
	a = m.M
	Q = mn
	bs = mo
	R = mp
	bS = mq
	Z = mr
	goto f
m:
	if bq == 0 {
		goto A
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mh {
		goto A
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mi
	if mi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
A:
	if bp == 0 {
		goto B
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mj {
		goto B
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mk
	if mk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	if br == 0 {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	ml = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ml {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mm
	if mm != 0 {
		Q = bk
		bs = bl
		R = bm
		bS = bn
		Z = bo
		goto f
	}
	mn = bk
	mo = bl
	mp = bm
	mq = bn
	mr = bo
	ms = br
	goto aD
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if dK == 0 {
		goto C
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < lY {
		goto C
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = lZ
	if lZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
C:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = l3
	dL = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if dL == l3 {
		goto D
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < l4 {
		goto D
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = l5
	if l5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
D:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = l6
	dM = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if dM == l6 {
		goto E
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < l7 {
		goto E
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = l8
	if l8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
E:
	l9 = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = cM
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = ma
	if dN == ma {
		goto F
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mb {
		goto F
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mc
	if mc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
F:
	if bi == 0 {
		goto G
	}
	md = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < md {
		goto G
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = me
	if me != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	if bj == 0 {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mf {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mg
	if mg != 0 {
		Q = bh
		bs = aO
		R = l
		bS = cq
		Z = cr
		goto f
	}
	mn = bh
	mo = aO
	mp = l
	mq = cq
	mr = cr
	ms = bj
	goto aD
h:
	lR = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	dI = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = cs
	if dI == 0 {
		goto H
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lS {
		goto H
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lT
	if lT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
H:
	if aR == 0 {
		goto I
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lU {
		goto I
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lV
	if lV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	dJ = 677
	if aS == 0 {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lW {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lX
	if lX != 0 {
		aa = aP
		ae = ax
		L = aQ
		af = dJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aa = aP
	ae = ax
	L = aQ
	af = dJ
	goto c
J:
	qf = m.G26
	if aw == qf {
		goto aE
	}
	qg = m.G14
	if aw == qg {
		goto aE
	}
	qh = m.G5
	if aw != qh {
		goto bS
	}
aE:
	qi = m.G26
	fj = base.B2i32(aw == qi)
bT:
	lP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lP {
		goto aF
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lQ
	if lQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aF:
	if fj < 0 {
		aP = bh
		ax = aO
		aQ = l
		cs = cM
		aR = bi
		aS = bj
		goto h
	}
	if fj != 0 {
		goto bR
	}
	qk = m.Env.PyThreadState_Get(m)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(l)+104))
	qm = *(*int32)(unsafe.Add(a, uint32(l)+96))
	qn = *(*int32)(unsafe.Add(a, uint32(l)+100))
	Fn6286(m, qk, ql, qm, qn)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = fk
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = fk
	*(*int32)(unsafe.Add(a, uint32(l)+100)) = fk
	aP = bh
	ax = aO
	aQ = l
	cs = cM
	aR = bi
	aS = bj
	goto h
b:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dF == 0 {
		goto K
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lx {
		goto K
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ly
	if ly != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
K:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if dG == 0 {
		goto L
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lz {
		goto L
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = lA
	if lA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
L:
	dH = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if dH == 0 {
		goto M
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < lB {
		goto M
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = lC
	if lC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
M:
	lD = m.G1
	Fn6255(m, lD+40745, 677, lD+2714)
	a = m.M
	Fn6697(m, w, e+104, e+96, e+100)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = p2
	cp = m.Env.PyTuple_FromArray(m, e+84, int32(3))
	a = m.M
	if cp == 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(p3)+64))
	if lE != 0 {
		goto bU
	}
	p4 = m.Env.PyObject_Call(m, o, cp, int32(0))
	a = m.M
	bR = p4
aG:
	lG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lG {
		goto aH
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lH
	if lH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aH:
	lI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lI {
		goto aI
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lJ
	if lJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aI:
	if bR == 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	lK = Fn6701(m, n, bR, e+108)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lL {
		goto aJ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lM
	if lM != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aJ:
	if lK == 1 {
		goto bV
	}
	if lK != 0 {
		aP = n
		ax = w
		aQ = e
		cs = x
		aR = y
		aS = z
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(e)+108))
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = lN
	bh = n
	aO = w
	aw = qb
	l = e
	cq = k
	cr = lN
	cM = x
	bi = y
	bj = z
	goto J
aK:
	*(*int32)(unsafe.Add(a, uint32(cL)+104)) = 0
	if 1073741823 < fi {
		bk = dy
		bl = dz
		bm = cL
		bn = dA
		bo = dB
		bp = dC
		bq = dD
		br = dE
		goto m
	}
	lw = fi + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = lw
	if lw != 0 {
		bk = dy
		bl = dz
		bm = cL
		bn = dA
		bo = dB
		bp = dC
		bq = dD
		br = dE
		goto m
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	bk = dy
	bl = dz
	bm = cL
	bn = dA
	bo = dB
	bp = dC
	bq = dD
	br = dE
	goto m
n:
	if ak == 0 {
		bk = l0
		bl = l1
		bm = c
		bn = b
		bo = aK
		bp = aL
		bq = aM
		br = aN
		goto m
	}
	pQ = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[206])))
	pR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(pR)+64))
	if lm != 0 {
		goto bW
	}
	pS = m.Env.PyObject_Call(m, ak, ll, int32(0))
	a = m.M
	bQ = pS
aL:
	lo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lo {
		goto aM
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lp
	if lp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aM:
	if bQ == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aK
		x = aL
		y = aM
		z = aN
		goto b
	}
	lq = Fn6701(m, l0, bQ, c+108)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lr {
		goto aN
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ls
	if ls != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aN:
	if lq == 1 {
		goto bX
	}
	if lq != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aK
		x = aL
		y = aM
		z = aN
		goto b
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	pZ = *(*int32)(unsafe.Add(a, uint32(lt)))
	dy = l0
	dz = l1
	fh = lt
	cL = c
	dA = b
	fi = pZ
	dB = aK
	dC = aL
	dD = aM
	dE = aN
	goto aK
bY:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dt == 0 {
		goto N
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < k5 {
		goto N
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = k6
	if k6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
N:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k7
	du = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if du == k7 {
		goto O
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < k8 {
		goto O
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = k9
	if k9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
O:
	la = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = la
	dv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dv == la {
		goto P
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lb {
		goto P
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lc
	if lc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
P:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = cK
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = le
	if dw == le {
		goto Q
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lf {
		goto Q
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lg
	if lg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
Q:
	if bf == 0 {
		goto R
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lh {
		goto R
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = li
	if li != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	if bg == 0 {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lj {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lk
	if lk != 0 {
		aK = bb
		aL = bc
		aM = bd
		aN = be
		ak = cn
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aK = bb
	aL = bc
	aM = bd
	aN = be
	ak = cn
	goto n
i:
	kY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ds = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = co
	if ds == 0 {
		goto S
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kZ {
		goto S
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = k0
	if k0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
S:
	if aI == 0 {
		goto T
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k1 {
		goto T
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k2
	if k2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if aJ == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k3 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k4
	if k4 != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = aE
		x = aF
		y = aG
		z = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = aE
	x = aF
	y = aG
	z = aH
	goto b
U:
	pH = m.G26
	if av == pH {
		goto aO
	}
	pI = m.G14
	if av == pI {
		goto aO
	}
	pJ = m.G5
	if av != pJ {
		goto bZ
	}
aO:
	pK = m.G26
	ff = base.B2i32(av == pK)
b0:
	kW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kW {
		goto aP
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kX
	if kX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	if ff < 0 {
		aE = bb
		aF = bc
		co = cK
		aG = bd
		aH = be
		aI = bf
		aJ = bg
		goto i
	}
	if ff != 0 {
		goto bY
	}
	pM = m.Env.PyThreadState_Get(m)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	pO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6286(m, pM, pN, pO, pP)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fg
	aE = bb
	aF = bc
	co = cK
	aG = bd
	aH = be
	aI = bf
	aJ = bg
	goto i
e:
	Fn6707(m, l1, a6, a5, a7)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6160(m, pn)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn6160(m, po)
	a = m.M
	Fn6160(m, a9)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6160(m, pp)
	a = m.M
	aD = 0
	Fn6160(m, aD)
	a = m.M
	Fn6160(m, aD)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cF
	if cF == aD {
		cG = aD
		dq = aD
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ck
	kA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kA + 1
b1:
	cl = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cl
	if cl != 0 {
		goto b2
	}
	cG = ck
	dq = 0
V:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[207])))
	ba = Fn6228(m, pr)
	a = m.M
	if ba != 0 {
		goto b3
	}
	fd = aD
	fe = 686
aQ:
	Fn6707(m, l1, aB, aA, aC)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Fn6160(m, px)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(c)+96))
	Fn6160(m, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6160(m, pz)
	a = m.M
	kL = 0
	Fn6160(m, kL)
	a = m.M
	Fn6160(m, fd)
	a = m.M
	kM = m.G1
	Fn6255(m, kM+40745, fe, kM+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = pC
	cI = m.Env.PyTuple_FromArray(m, c+84, int32(3))
	a = m.M
	if cI == kL {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	cJ = Fn6295(m, ad, cI, 0)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kN {
		goto aR
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kO
	if kO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	kP = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kP {
		goto aS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kQ
	if kQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aS:
	if cJ == 0 {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	kR = Fn6701(m, l0, cJ, c+108)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kS {
		goto aT
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kT
	if kT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aT:
	if kR == 1 {
		goto b4
	}
	if kR != 0 {
		aE = S
		aF = T
		co = U
		aG = V
		aH = W
		aI = X
		aJ = Y
		goto i
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = kU
	av = pD
	bb = S
	bc = T
	cK = U
	bd = V
	be = W
	cn = kU
	bf = X
	bg = Y
	goto U
aU:
	a5 = h
	S = A
	T = B
	U = C
	aA = D
	V = E
	W = F
	ad = G
	X = H
	Y = I
	aB = J
	aC = K
	a6 = i
	a7 = j
	a8 = 685
	a9 = a4
	goto e
aV:
	a5 = kl
	S = km
	T = kn
	U = ko
	aA = kp
	V = kq
	W = kr
	ad = ks
	X = kt
	Y = ku
	aB = kv
	aC = kw
	a6 = kx
	a7 = ky
	a8 = 685
	a9 = kz
	goto e
j:
	hN = bY
	bH = bZ
	h = b0
	i = b1
	j = b2
	g = b3
	ah = b4
	cx = b5
	f = b6
	aX = b7
	aq = b8
	hO = b9
	hP = ca
	hQ = cb
k:
	switch bH {
	case 0:
		goto b5
	case 1:
		goto b6
	case 2:
		goto b7
	case 3:
		goto b8
	case 4:
		goto b9
	default:
	}
	Fn6160(m, hP)
	a = m.M
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fc
	Fn6160(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fc
	Fn6160(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fc
	Fn6707(m, l1, i, h, j)
	a = m.M
ca:
	bH = 0
	goto k
cb:
	bY = l2
	bZ = 5
	b0 = hy
	A = hk
	B = hp
	C = hs
	D = hv
	E = hm
	F = ho
	G = hr
	H = hq
	I = ht
	J = hu
	K = hw
	b1 = hx
	b2 = hz
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = hl
	ca = hn
	cb = hA
	goto j
cc:
	bY = l2
	bZ = 4
	b0 = hi
	A = g7
	B = g8
	C = hb
	D = hf
	E = g6
	F = ha
	G = g9
	H = hc
	I = he
	J = hd
	K = hg
	b1 = hh
	b2 = hj
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = aW
	b8 = 683
	b9 = d
	ca = d
	cb = d
	goto j
cd:
	bY = l2
	bZ = 3
	b0 = hi
	A = g7
	B = g8
	C = hb
	D = hf
	E = g6
	F = ha
	G = g9
	H = hc
	I = he
	J = hd
	K = hg
	b1 = hh
	b2 = hj
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = aW
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
ce:
	bY = l2
	bZ = 1
	b0 = gZ
	A = gO
	B = gP
	C = gS
	D = gW
	E = gN
	F = gR
	G = gQ
	H = gT
	I = gV
	J = gU
	K = gX
	b1 = gY
	b2 = g0
	b3 = g1
	b4 = g2
	b5 = g3
	b6 = g4
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
r:
	aa = l0
	ae = l1
	L = c
	af = 677
	goto c
cf:
	nF = m.G4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	m.Env.PyErr_SetObject(m, nG, fs)
	a = m.M
	goto r
o:
	eF = 677
	hL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hL {
		aa = l0
		ae = l1
		L = c
		af = eF
		goto c
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hM
	if hM != 0 {
		aa = l0
		ae = l1
		L = c
		af = eF
		goto c
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aa = l0
	ae = l1
	L = c
	af = eF
	goto c
cg:
	nD = m.G4
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	m.Env.PyErr_SetObject(m, nE, fz)
	a = m.M
	bG = aT
	goto o
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == 0 {
		goto r
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hJ {
		ct = l0
		bU = c
		goto l
	}
	hK = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hK
	dP = l0
	fl = l2
	dQ = c
	fm = hK
	goto az
bM:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dY
	eC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dY
	eD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dY
	nC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = nB
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nC
	if l2 == 0 {
		aP = l0
		ax = l1
		aQ = c
		cs = eE
		aR = eC
		aS = eD
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hI {
		bh = l0
		aO = l1
		aw = l2
		l = c
		cq = b
		cr = hH
		cM = eE
		bi = eC
		bj = eD
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hI + 1
	bh = l0
	aO = l1
	aw = l2
	l = c
	cq = b
	cr = hH
	cM = eE
	bi = eC
	bj = eD
	goto J
ch:
	ny = m.G4
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	m.Env.PyErr_SetObject(m, nz, f2)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = ab
	x = am
	y = an
	z = ao
	goto b
p:
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		n = l0
		w = l1
		e = c
		k = b
		o = bB
		x = bC
		y = bD
		z = bE
		goto b
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = bB
		x = bC
		y = bD
		z = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = bB
	x = bC
	y = bD
	z = bE
	goto b
ci:
	nw = m.G4
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.Env.PyErr_SetObject(m, nx, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	bB = ab
	bC = am
	bD = an
	bE = ao
	bF = aV
	goto p
bL:
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	eA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	if l2 == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = ez
		x = eB
		y = ey
		z = eA
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hD < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	bk = l0
	bl = l1
	bm = c
	bn = b
	bo = ez
	bp = eB
	bq = ey
	br = eA
	goto m
bK:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cO
	er = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	es = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = nt
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = nu
	ev = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cO
	nv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nv
	if l2 == ew {
		aE = eq
		aF = et
		co = ev
		aG = er
		aH = es
		aI = eu
		aJ = ex
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hC {
		av = l2
		bb = eq
		bc = et
		cK = ev
		bd = er
		be = es
		cn = hB
		bf = eu
		bg = ex
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hC + 1
	av = l2
	bb = eq
	bc = et
	cK = ev
	bd = er
	be = es
	cn = hB
	bf = eu
	bg = ex
	goto U
bJ:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dX
	hm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dX
	ho = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	hq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = hl
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hn
	hs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	hv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	hw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	hx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	hy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	hz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	hA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hA
	if l2 != 0 {
		goto cb
	}
	kl = hy
	km = hk
	kn = hp
	ko = hs
	kp = hv
	kq = hm
	kr = ho
	ks = hr
	kt = hq
	ku = ht
	kv = hu
	kw = hw
	kx = hx
	ky = hz
	kz = ap
	goto aV
bI:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dW
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dW
	hb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dW
	hd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dW
	hf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	hj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	if l2 != 0 {
		goto cd
	}
	goto cc
bH:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	gP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = dV
	gS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dV
	gU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dV
	gW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	if l2 == ag {
		goto ce
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g5 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g5 + 1
ck:
	bY = l2
	bZ = 2
	b0 = gZ
	A = gO
	B = gP
	C = gS
	D = gW
	E = gN
	F = gR
	G = gQ
	H = gT
	I = gV
	J = gU
	K = gX
	b1 = gY
	b2 = g0
	b3 = g1
	b4 = g2
	b5 = g3
	b6 = g4
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ek = gz
cl:
	bz = *(*int32)(unsafe.Add(a, uint32(ek)))
	if bz == 0 {
		goto cm
	}
	no = m.G5
	if bz != no {
		goto cn
	}
cm:
	gA = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if gA != 0 {
		ek = gA
		goto cl
	}
	el = 0
	gD = gz
	gE = el
	gF = el
	gG = el
co:
	en = gD
cp:
	bA = *(*int32)(unsafe.Add(a, uint32(en)))
	if bA == 0 {
		goto cq
	}
	nr = m.G5
	if bA != nr {
		goto cr
	}
cq:
	gH = *(*int32)(unsafe.Add(a, uint32(en)+4))
	if gH != 0 {
		en = gH
		goto cp
	}
	eo = 0
	gK = eo
	gL = eo
	gM = eo
cs:
	bY = c1
	bZ = 0
	b0 = d
	A = c2
	B = c3
	C = gE
	D = gK
	E = c4
	F = c5
	G = c6
	H = gF
	I = gG
	J = gL
	K = gM
	b1 = d
	b2 = d
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	goto j
aW:
	if 1073741823 < ej {
		c1 = bX
		c2 = cW
		c3 = cX
		c4 = cY
		c5 = cZ
		c6 = c0
		goto s
	}
	gy = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gy
	if gy != 0 {
		c1 = bX
		c2 = cW
		c3 = cX
		c4 = cY
		c5 = cZ
		c6 = c0
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	c1 = bX
	c2 = cW
	c3 = cX
	c4 = cY
	c5 = cZ
	c6 = c0
	goto s
bG:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mR
	eg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gv
	eh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = mR
	if l2 == gv {
		bB = ef
		bC = eg
		bD = ee
		bE = ei
		bF = eh
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gw {
		c1 = l2
		c2 = ef
		c3 = eg
		c4 = ee
		c5 = ei
		c6 = eh
		goto s
	}
	gx = gw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gx
	bX = l2
	ej = gx
	cW = ef
	cX = eg
	cY = ee
	cZ = ei
	c0 = eh
	goto aW
t:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	na = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d8 = na
ct:
	bv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if bv == 0 {
		goto cu
	}
	nb = m.G5
	if bv != nb {
		goto cv
	}
cu:
	fX = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if fX != 0 {
		d8 = fX
		goto ct
	}
	d9 = 0
	am = d9
	an = d9
	ao = d9
cw:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(nd)+24))
	if eb != 0 {
		goto cx
	}
	f0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f0 + 51872
	ne = m.G17
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, f0+67147, c+16)
	a = m.M
	n = l0
	w = l1
	e = c
	k = b
	o = ab
	x = am
	y = an
	z = ao
	goto b
aX:
	if 1073741823 < d7 {
		ab = cS
		goto t
	}
	fW = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = fW
	if fW != 0 {
		ab = cS
		goto t
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	ab = cS
	goto t
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT
	if l2 == fT {
		bG = d5
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fU {
		ab = d5
		goto t
	}
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fV
	d6 = l2
	d7 = fV
	cS = d5
	goto aX
bE:
	mU = m.G5
	if l2 == mU {
		goto cy
	}
	fp = 674
	if l2 == 0 {
		aa = l0
		ae = l1
		L = c
		af = fp
		goto c
	}
	mV = m.G1
	mW = m.G16
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	m.Env.PyErr_SetString(m, mX, mV+67737)
	a = m.M
	aa = l0
	ae = l1
	L = c
	af = fp
	goto c
cy:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(mY)+28))
	if dZ == 0 {
		fq = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = fq + 59734
		mZ = m.G17
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
		m1 = m.Env.PyErr_Format(m, m0, fq+67147, c)
		a = m.M
		goto r
	}
	m2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[208])))
	bt = m.Env.X_PyType_Lookup(m, fr, fs)
	a = m.M
	if bt == 0 {
		goto cf
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(m3)+136))
	if ft != 0 {
		goto cz
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fu {
		aT = bt
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fu + 1
	aT = bt
aY:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fw
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(m5)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[209])))
	bu = m.Env.X_PyType_Lookup(m, fy, fz)
	a = m.M
	if bu == fw {
		goto cg
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(d0)+136))
	if fA != 0 {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fB {
		aU = bu
		d2 = d0
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fB + 1
	aU = bu
	d2 = d0
aZ:
	m7 = m.G32
	if d2 == m7 {
		goto cB
	}
	cu = aU
	fG = 0
	fH = c + 88
	fI = -2147483648
cC:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fG
	m8 = Fn6235(m, cu, fH, fI, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = m8
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if cQ == d4 {
		goto W
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fJ {
		goto W
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fK
	if fK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fL {
		goto a0
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fM
	if fM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cv == 0 {
		bG = aT
		goto o
	}
	fN = Fn6701(m, l0, cv, c+108)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fO {
		goto a1
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fP
	if fP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if fN == 1 {
		goto cD
	}
	if fN != 0 {
		bG = aT
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	d6 = fQ
	d7 = m9
	cS = aT
	goto aX
cz:
	fv = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, bt, dZ, fr)
	a = m.M
	if fv == 0 {
		goto r
	}
	aT = fv
	goto aY
cA:
	d1 = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, bu, fx, fy)
	a = m.M
	if d1 == 0 {
		bG = aT
		goto o
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	aU = d1
	d2 = m6
	goto aZ
cB:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cP
	d3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fC {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fC + 1
cE:
	fD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fD {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fD + 1
cF:
	fE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fE {
		goto a2
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fF
	if fF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a2:
	cu = d3
	fG = cP
	fH = c + 84
	fI = 1
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cR == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fR {
		goto X
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS
	if fS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	al = c
	goto d
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fY {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fY + 1
cG:
	ea = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < fZ {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = fZ + 1
cH:
	nc = m.Env.PyException_GetTraceback(m, bv)
	a = m.M
	am = bv
	an = ea
	ao = nc
	goto cw
cx:
	nh = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[208])))
	bw = m.Env.X_PyType_Lookup(m, f1, f2)
	a = m.M
	if bw == 0 {
		goto ch
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(ni)+136))
	if f3 != 0 {
		goto cI
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f4 {
		aV = bw
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4 + 1
	aV = bw
a3:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[209])))
	bx = m.Env.X_PyType_Lookup(m, f7, f8)
	a = m.M
	if bx == 0 {
		goto ci
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+136))
	if ga != 0 {
		goto cJ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gb {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gb + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bx
	by = bx
	gc = f9
cL:
	nm = m.G32
	if gc == nm {
		goto cM
	}
	cw = by
	bV = 0
	gh = c + 88
	gi = -2147483648
cN:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bV
	bW = Fn6235(m, cw, gh, gi, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bW
	if bV == ed {
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gj {
		goto Y
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gk
	if gk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	gl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gl {
		goto a4
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm
	if gm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a4:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gn
	if bW == gn {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	gp = Fn6701(m, l0, bW, c+108)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gq {
		goto a5
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gr
	if gr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if gp == 1 {
		goto cO
	}
	if gp != 0 {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(gs)))
	bX = gs
	ej = nn
	cW = ab
	cX = am
	cY = an
	cZ = ao
	c0 = aV
	goto aW
cI:
	f5 = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, bw, eb, f1)
	a = m.M
	if f5 == 0 {
		n = l0
		w = l1
		e = c
		k = b
		o = ab
		x = am
		y = an
		z = ao
		goto b
	}
	aV = f5
	goto a3
cJ:
	cT = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, bx, f6, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cT
	if cT == 0 {
		bB = ab
		bC = am
		bD = an
		bE = ao
		bF = aV
		goto p
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	by = cT
	gc = nl
	goto cL
cM:
	cU = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(by)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gd + 1
cP:
	ge = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ge {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ge + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cU
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a6:
	cw = cU
	bV = ec
	gh = c + 84
	gi = 1
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cV == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gt {
		goto Z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gu
	if gu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	al = c
	goto d
cn:
	gB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gB {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gB + 1
cR:
	em = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gC + 1
cS:
	np = m.Env.PyException_GetTraceback(m, bz)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gD = nq
	gE = bz
	gF = em
	gG = np
	goto co
cr:
	gI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gI + 1
cT:
	ep = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = gJ + 1
cU:
	ns = m.Env.PyException_GetTraceback(m, bA)
	a = m.M
	gK = bA
	gL = ep
	gM = ns
	goto cs
cj:
	hE = hD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hE
	dy = l0
	dz = l1
	fh = l2
	cL = c
	dA = b
	fi = hE
	dB = ez
	dC = eB
	dD = ey
	dE = eA
	goto aK
cV:
	hN = oh
	bH = 2
	h = N
	i = O
	j = P
	g = aj
	ah = dc
	cx = dd
	f = de
	aX = as
	aq = ai
	goto k
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	pk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	pl = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pm
	al = c
	goto d
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dn == 0 {
		goto aa
	}
	jP = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jP {
		goto aa
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jQ
	if jQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aa:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jR
	do = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if do == jR {
		goto ab
	}
	jS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jS {
		goto ab
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jT
	if jT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ab:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jU
	dp = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dp == jU {
		goto ac
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jV {
		goto ac
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = jW
	if jW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ac:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bO
	if aX == bO {
		goto ad
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jX {
		goto ad
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jY
	if jY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ad:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oW = m.G69
	if jZ == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(oW)))
	if bP == a3 {
		goto ae
	}
	oX = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if j0&67108864 == 0 {
		goto cX
	}
	oY = Fn6732(m, bP, a3)
	a = m.M
	e7 = oY
a7:
	if e7 == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
ae:
	j5 = m.G1
	Fn6255(m, j5+40745, aq, j5+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o6)+28))
	if a4 != 0 {
		goto cY
	}
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j6 + 59734
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, j6+67147, c+32)
	a = m.M
	kl = h
	km = A
	kn = B
	ko = C
	kp = D
	kq = E
	kr = F
	ks = G
	kt = H
	ku = I
	kv = J
	kw = K
	kx = i
	ky = j
	kz = bO
	goto aV
a:
	bH = 4
	h = p
	i = q
	j = r
	g = s
	f = t
	aX = u
	aq = v
	goto k
cZ:
	oU = m.G4
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.Env.PyErr_SetObject(m, oV, ik)
	a = m.M
	p = N
	q = O
	r = P
	s = aZ
	t = f
	u = as
	v = ai
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dm == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jN {
		goto af
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jO
	if jO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	al = c
	goto d
b8:
	Fn6160(m, i)
	a = m.M
	Fn6160(m, h)
	a = m.M
	Fn6160(m, j)
	a = m.M
	goto ca
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = jC
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a2
	jE = 0
	ci = m.Env.PyObject_VectorcallMethod(m, oT, c+84, int32(-2147483646), jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ci
	jF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jF {
		goto a8
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jG
	if jG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a8:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = jH
	e1 = 683
	if ci == jH {
		p = h
		q = i
		r = j
		s = g
		t = au
		u = jE
		v = e1
		goto a
	}
	jI = Fn6701(m, l0, ci, c+108)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jJ {
		goto a9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jK
	if jK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a9:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e2
	if jI == 1 {
		goto c0
	}
	if jI != 0 {
		p = h
		q = i
		r = j
		s = g
		t = au
		u = e2
		v = e1
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jL = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jL {
		goto ba
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = jM
	if jM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	bH = 3
	f = au
	aX = e2
	aq = e1
	goto k
bb:
	p = h
	q = i
	r = j
	s = g
	t = au
	u = 0
	v = 683
	goto a
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a2
	jB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = jB + 1
c3:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jC != 0 {
		goto c1
	}
	jD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jD + 80332
	oP = m.G43
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, jD+10539, c+64)
	a = m.M
	goto bb
ag:
	jz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jz {
		p = N
		q = O
		r = P
		s = aj
		t = f
		u = as
		v = ai
		goto a
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jA
	if jA != 0 {
		p = N
		q = O
		r = P
		s = aj
		t = f
		u = as
		v = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	p = N
	q = O
	r = P
	s = aj
	t = f
	u = as
	v = ai
	goto a
c4:
	oN = m.G4
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	m.Env.PyErr_SetObject(m, oO, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ag
g:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(oJ)+28))
	if a2 != 0 {
		goto c2
	}
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jy + 59734
	oK = m.G17
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, jy+67147, c+48)
	a = m.M
	goto bb
bc:
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	au = e0
	goto g
c5:
	jw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jw {
		au = at
		goto g
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jx
	if jx != 0 {
		au = at
		goto g
	}
	e0 = at
	goto bc
ah:
	p = eW
	q = eX
	r = eY
	s = g
	t = eZ
	u = 0
	v = 681
	goto a
u:
	ju = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ju {
		goto bd
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jv
	if jv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bd:
	if at != 0 {
		goto c5
	}
	eW = h
	eX = i
	eY = j
	eZ = at
	goto ah
c6:
	oD = m.G1
	oE = m.Env.Py_EnterRecursiveCall(m, oD+14034)
	a = m.M
	if oE != 0 {
		at = 0
		goto u
	}
	jt = m.T0[iX].(func(*base.Module, int32, int32, int32) int32)(m, g, iW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jt != 0 {
		at = jt
		goto u
	}
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF != 0 {
		goto c7
	}
	oG = m.G1
	oH = m.G24
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	m.Env.PyErr_SetString(m, oI, oG+52899)
	a = m.M
c7:
	at = 0
	goto u
c8:
	di = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if di == 0 {
		goto ai
	}
	jd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jd {
		goto ai
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = je
	if je != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ai:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jf
	dj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if dj == jf {
		goto aj
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jg {
		goto aj
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jh
	if jh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aj:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ji
	dk = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if dk == ji {
		goto ak
	}
	jj = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jj {
		goto ak
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jk
	if jk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = cx
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = jm
	if dl == jm {
		goto al
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jn {
		goto al
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jo
	if jo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
al:
	if ah == 0 {
		goto am
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		goto am
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jq
	if jq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if f == 0 {
		au = f
		goto g
	}
	jr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jr {
		au = f
		goto g
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = js
	if js == 0 {
		e0 = f
		goto bc
	}
	au = f
	goto g
v:
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = cx
	if dg == 0 {
		goto an
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < i7 {
		goto an
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = i8
	if i8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
an:
	if ah == 0 {
		goto ao
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i9 {
		goto ao
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ja
	if ja != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	cC = 0
	dh = 681
	if f == cC {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jb {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jc
	if jc != 0 {
		p = h
		q = i
		r = j
		s = g
		t = f
		u = cC
		v = dh
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = h
	q = i
	r = j
	s = g
	t = f
	u = cC
	v = dh
	goto a
c9:
	om = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(om)+64))
	if iY != 0 {
		goto da
	}
	on = m.Env.PyObject_Call(m, g, cg, int32(0))
	a = m.M
	ac = on
ap:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto be
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
be:
	i2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i2 {
		goto bf
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i3
	if i3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bf:
	if ac == 0 {
		goto v
	}
	ou = m.G26
	if ac == ou {
		goto bg
	}
	ov = m.G14
	if ac == ov {
		goto bg
	}
	ow = m.G5
	if ac != ow {
		goto db
	}
bg:
	ox = m.G26
	eU = base.B2i32(ac == ox)
dc:
	i4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i4 {
		goto bh
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i5
	if i5 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bh:
	if eU < 0 {
		goto v
	}
	if eU != 0 {
		goto c8
	}
	oz = m.Env.PyThreadState_Get(m)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Fn6286(m, oz, oA, oB, oC)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eV
	goto v
b7:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hN
	Fn6160(m, oi)
	a = m.M
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iV
	Fn6160(m, ah)
	a = m.M
	Fn6160(m, cx)
	a = m.M
	Fn6160(m, f)
	a = m.M
	if g == iV {
		au = f
		goto g
	}
	oj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[206])))
	ok = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(ok)+64))
	if iX != 0 {
		goto c6
	}
	ol = m.Env.PyObject_Call(m, g, iW, int32(0))
	a = m.M
	at = ol
	goto u
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	df = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if df == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iT {
		goto aq
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iU
	if iU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	al = c
	goto d
de:
	oh = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto cV
ar:
	bH = 1
	h = N
	i = O
	j = P
	g = aj
	ah = dc
	cx = dd
	f = de
	aX = as
	aq = ai
	goto k
df:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a1
	iL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iL {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = iL + 1
dg:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iM
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a1
	ch = m.Env.PyObject_VectorcallMethod(m, og, c+84, int32(-2147483647), iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ch
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iN {
		goto bi
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iO
	if iO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bi:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = iP
	if ch == iP {
		goto ar
	}
	iQ = Fn6701(m, l0, ch, c+108)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iR {
		goto bj
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iS
	if iS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bj:
	if iQ == 1 {
		goto dd
	}
	if iQ == 0 {
		goto de
	}
	goto ar
b6:
	iK = m.G1
	Fn6255(m, iK+40745, 682, iK+2714)
	a = m.M
	Fn6697(m, l1, c+104, c+96, c+100)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = oe
	cg = m.Env.PyTuple_FromArray(m, c+84, int32(3))
	a = m.M
	if cg != 0 {
		goto c9
	}
	goto v
b5:
	nH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eG = nH
dh:
	bI = *(*int32)(unsafe.Add(a, uint32(eG)))
	if bI == 0 {
		goto di
	}
	nI = m.G5
	if bI != nI {
		goto dj
	}
di:
	hR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if hR != 0 {
		eG = hR
		goto dh
	}
	eH = 0
	N = eH
	O = eH
	P = eH
dk:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hU
	hV = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[212])))
	eJ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[207])))
	nL = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, nK, eJ, nL)
	a = m.M
	if cy == hU {
		goto dl
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hW {
		ay = cy
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hW + 1
	ay = cy
bk:
	nP = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[213])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if h0 == 0 {
		goto dm
	}
	nR = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, ay, hZ)
	a = m.M
	ar = nR
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ar
	ai = 681
	if ar == 0 {
		p = N
		q = O
		r = P
		s = g
		t = f
		u = ay
		v = ai
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bl:
	h3 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[212])))
	eK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[214])))
	nU = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, nT, eK, nU)
	a = m.M
	if cz == 0 {
		goto do
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h4 {
		cc = cz
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h4 + 1
	cc = cz
bm:
	nY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nZ = m.G32
	if nY == nZ {
		goto dp
	}
	aY = 0
	bJ = ar
	c7 = -2147483647
	c8 = fo
as:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aY
	ib = 0
	az = Fn6235(m, bJ, c8, c7, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = az
	if aY == ib {
		goto at
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ic {
		goto at
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = id
	if id != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ie {
		goto bn
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ig
	if ig != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bn:
	ih = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ih {
		goto bo
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ii
	if ii != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bo:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = as
	if az == as {
		p = N
		q = O
		r = P
		s = g
		t = f
		u = as
		v = ai
		goto a
	}
	n0 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[215])))
	aZ = m.Env.X_PyType_Lookup(m, ij, ik)
	a = m.M
	if aZ == 0 {
		goto cZ
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	il = *(*int32)(unsafe.Add(a, uint32(n1)+136))
	if il != 0 {
		goto dq
	}
	im = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < im {
		aj = aZ
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = im + 1
	aj = aZ
bp:
	n2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(az)+4))
	io = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[216])))
	bK = m.Env.X_PyType_Lookup(m, in, io)
	a = m.M
	if bK == 0 {
		goto c4
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+136))
	if iq != 0 {
		goto dr
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ir {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ir + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bK
	bL = bK
	is = ip
dt:
	n4 = m.G32
	if is == n4 {
		goto du
	}
	bM = bL
	a0 = 0
	da = -2147483648
	db = fo
au:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a0
	cB = Fn6235(m, bM, db, da, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cB
	if a0 == eQ {
		goto av
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ix {
		goto av
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iy
	if iy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
av:
	iz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iz {
		goto bq
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iA
	if iA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bq:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = iB
	if cB == iB {
		goto ag
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iC {
		goto br
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iD
	if iD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iE {
		goto bs
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iF
	if iF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eR = n5
dv:
	bN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if bN == 0 {
		goto dw
	}
	n6 = m.G5
	if bN != n6 {
		goto dx
	}
dw:
	iG = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if iG != 0 {
		eR = iG
		goto dv
	}
	eS = 0
	dc = eS
	dd = eS
	de = eS
dy:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n8)+24))
	if a1 != 0 {
		goto df
	}
	iJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iJ + 51872
	n9 = m.G17
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, iJ+67147, c+80)
	a = m.M
	goto ar
dj:
	hS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hS {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hS + 1
dz:
	eI = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hT {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hT + 1
dA:
	nJ = m.Env.PyException_GetTraceback(m, bI)
	a = m.M
	N = bI
	O = eI
	P = nJ
	goto dk
dl:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto dB
	}
	nM = m.G20
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, hX, nN)
	a = m.M
	if nO == 0 {
		eW = N
		eX = O
		eY = P
		eZ = f
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hY = Fn6258(m, eJ)
	a = m.M
	if hY == 0 {
		eW = N
		eX = O
		eY = P
		eZ = f
		goto ah
	}
	ay = hY
	goto bk
dm:
	nS = m.Env.PyObject_GetAttr(m, ay, hZ)
	a = m.M
	ar = nS
	goto dn
dp:
	cd = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < h7 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = h7 + 1
dC:
	h8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h8 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = h8 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ce
	eL = 2
	eM = c + 84
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		aY = cd
		bJ = ce
		c7 = eL
		c8 = eM
		goto as
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		aY = cd
		bJ = ce
		c7 = eL
		c8 = eM
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aY = cd
	bJ = ce
	c7 = eL
	c8 = eM
	goto as
dE:
	p = N
	q = O
	r = P
	s = g
	t = f
	u = 0
	v = ai
	goto a
do:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bt
	}
	nV = m.G20
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, h5, nW)
	a = m.M
	if nX != 0 {
		goto dF
	}
	p = N
	q = O
	r = P
	s = g
	t = f
	u = 0
	v = ai
	goto a
bt:
	h6 = Fn6258(m, eK)
	a = m.M
	if h6 == 0 {
		goto dE
	}
	cc = h6
	goto bm
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
dq:
	eN = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, aZ, az, ij)
	a = m.M
	if eN == 0 {
		p = N
		q = O
		r = P
		s = eN
		t = f
		u = as
		v = ai
		goto a
	}
	aj = eN
	goto bp
dr:
	c9 = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, bK, az, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c9
	if c9 == 0 {
		goto ag
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	bL = c9
	is = n3
	goto dt
du:
	cf = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	it = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < it {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = it + 1
dG:
	iu = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = iu + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cf
	eO = 1
	eP = c + 84
	iv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iv {
		bM = cf
		a0 = cA
		da = eO
		db = eP
		goto au
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iw
	if iw != 0 {
		bM = cf
		a0 = cA
		da = eO
		db = eP
		goto au
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bM = cf
	a0 = cA
	da = eO
	db = eP
	goto au
dx:
	iH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iH {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = iH + 1
dI:
	eT = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < iI {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = iI + 1
dJ:
	n7 = m.Env.PyException_GetTraceback(m, bN)
	a = m.M
	dc = eT
	dd = bN
	de = n7
	goto dy
da:
	oo = m.G1
	op = m.Env.Py_EnterRecursiveCall(m, oo+14034)
	a = m.M
	if op != 0 {
		ac = 0
		goto ap
	}
	iZ = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, g, cg, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iZ != 0 {
		ac = iZ
		goto ap
	}
	oq = m.Env.PyErr_Occurred(m)
	a = m.M
	if oq != 0 {
		goto dK
	}
	or = m.G1
	os = m.G24
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	m.Env.PyErr_SetString(m, ot, or+52899)
	a = m.M
dK:
	ac = 0
	goto ap
db:
	oy = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	eU = oy
	goto dc
cX:
	oZ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+84))
	if -1 < o0 {
		goto w
	}
	if -1 < j0 {
		goto w
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bP)+84))
	if o1&1073741824 == 0 {
		goto w
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if o2&64 == 0 {
		goto w
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bP)+172))
	if e4 == 0 {
		goto dL
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if j1 < 1 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	e5 = e4 + 16
	j2 = j1
dM:
	o3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if o3 == a3 {
		goto ae
	}
	j3 = j2 + -1
	if j3 == 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = aq
		a9 = bO
		goto e
	}
	e5 = e5 + 4
	j2 = j3
	goto dM
w:
	o5 = m.Env.PyErr_GivenExceptionMatches(m, bP, a3)
	a = m.M
	e7 = o5
	goto a7
dL:
	e6 = bP
dN:
	if e6 == 0 {
		goto dO
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(e6)+128))
	if j4 != a3 {
		e6 = j4
		goto dN
	}
	goto ae
dO:
	o4 = m.G23
	e7 = base.B2i32(a3 == o4)
	goto a7
cY:
	j7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j7 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = j7 + 1
dP:
	j8 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[212])))
	e8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[217])))
	pb = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, pa, e8, pb)
	a = m.M
	if cD == 0 {
		goto dQ
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j9 {
		cj = cD
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = j9 + 1
	cj = cD
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cj
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a4
	cE = m.Env.PyObject_VectorcallMethod(m, pg, c+84, int32(-2147483646), int32(0))
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kc {
		goto bv
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kd
	if kd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bv:
	ke = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ke {
		goto bw
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kf
	if kf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bw:
	e9 = 685
	fa = 0
	if cE == fa {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = e9
		a9 = fa
		goto e
	}
	kg = Fn6701(m, l0, cE, c+108)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kh {
		goto bx
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ki
	if ki != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bx:
	if kg == 1 {
		goto cW
	}
	if kg != 0 {
		a5 = h
		S = A
		T = B
		U = C
		aA = D
		V = E
		W = F
		ad = G
		X = H
		Y = I
		aB = J
		aC = K
		a6 = i
		a7 = j
		a8 = e9
		a9 = fa
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	kj = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kj {
		goto by
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kk
	if kk != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(c)+104))
	pi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bH = 5
	aq = e9
	hO = ph
	hP = pj
	hQ = pi
	goto k
dQ:
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto dR
	}
	pc = m.G20
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_GivenExceptionMatches(m, ka, pd)
	a = m.M
	if pe == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	kb = Fn6258(m, e8)
	a = m.M
	if kb == 0 {
		goto aU
	}
	cj = kb
	goto bu
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kB {
		cG = ck
		dq = cl
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kB + 1
	cG = ck
	dq = cl
	goto V
b3:
	ps = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[218])))
	pt = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if kD == 0 {
		goto dS
	}
	pu = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, ba, kC)
	a = m.M
	cm = pu
dT:
	if cm != 0 {
		goto dU
	}
	fd = ba
	fe = 686
	goto aQ
dS:
	pv = m.Env.PyObject_GetAttr(m, ba, kC)
	a = m.M
	cm = pv
	goto dT
dU:
	kE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kE {
		goto bz
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kF
	if kF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bz:
	pw = Fn6292(m, cG, cm)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kG {
		goto bA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kH
	if kH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bA:
	Fn6286(m, l1, cG, cF, dq)
	a = m.M
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cH
	if pw == cH {
		fd = cH
		fe = a8
		goto aQ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = kI
	if dr == kI {
		goto aw
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kJ {
		goto aw
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kK
	if kK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aw:
	Fn6707(m, l1, aB, aA, aC)
	a = m.M
	Fn6160(m, X)
	a = m.M
	Fn6160(m, U)
	a = m.M
	Fn6160(m, Y)
	a = m.M
	aK = S
	aL = T
	aM = V
	aN = W
	ak = ad
	goto n
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	pE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pE
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	pF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	al = c
	goto d
bZ:
	pL = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	ff = pL
	goto b0
bW:
	pT = m.G1
	pU = m.Env.Py_EnterRecursiveCall(m, pT+14034)
	a = m.M
	if pU != 0 {
		goto bB
	}
	ln = m.T0[lm].(func(*base.Module, int32, int32, int32) int32)(m, ak, ll, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ln != 0 {
		bQ = ln
		goto aL
	}
	pV = m.Env.PyErr_Occurred(m)
	a = m.M
	if pV != 0 {
		goto bB
	}
	pW = m.G1
	pX = m.G24
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	m.Env.PyErr_SetString(m, pY, pW+52899)
	a = m.M
bB:
	bQ = 0
	goto aL
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dx == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lu {
		goto ax
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lv
	if lv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	al = c
	goto d
bU:
	p5 = m.G1
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+14034)
	a = m.M
	if p6 != 0 {
		goto bC
	}
	lF = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, o, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lF != 0 {
		bR = lF
		goto aG
	}
	p7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p7 != 0 {
		goto bC
	}
	p8 = m.G1
	p9 = m.G24
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	m.Env.PyErr_SetString(m, qa, p8+52899)
	a = m.M
bC:
	bR = 0
	goto aG
bV:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = lO
	qc = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = qc
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = lO
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = y
	qd = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(e)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = qe
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 8
	al = e
	goto d
bS:
	qj = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	fj = qj
	goto bT
bP:
	qr = m.G1
	qs = m.Env.Py_EnterRecursiveCall(m, qr+14034)
	a = m.M
	if qs != 0 {
		goto bD
	}
	mv = m.T0[mu].(func(*base.Module, int32, int32, int32) int32)(m, Z, mt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if mv != 0 {
		bT = mv
		goto aA
	}
	qt = m.Env.PyErr_Occurred(m)
	a = m.M
	if qt != 0 {
		goto bD
	}
	qu = m.G1
	qv = m.G24
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	m.Env.PyErr_SetString(m, qw, qu+52899)
	a = m.M
bD:
	bT = 0
	goto aA
bQ:
	*(*int64)(unsafe.Add(a, uint32(bS)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dO == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mD {
		goto ay
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = mE
	if mE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = 9
	al = R
	goto d
}
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, lI, b, df, dg, dh, e9, di, fa, dj, fb, dk, fc, dl, fd, dm int32
	var lJ, lK, fe, lL, ff, lM, fg, bk, fh, lN, fi, lO, fj, bl, lP, dn int32
	var lQ, do, lR, b7, fk, fl, b8, fm, dp, dq, dr, fn, ds, fo, dt, fp int32
	var lS, fq, lT, fr, du, lU, fs, lV, ft, bm, lW, fu, fv, lX, lY, lZ int32
	var P, Q, b9, c, g, aQ, fw, l4, fx, l5, fy, l6, l7, D, dv, fz int32
	var l8, l9, ma, mb, fA, fB, fC, fD, fE, mc, fF, md, fG, me, mf, E int32
	var fH, dw, mg, mh, R, fI, dx, fJ, fK, fL, mi, mj, mk, ml, fM, fN int32
	var fO, fP, fQ, mm, fR, mn, fS, mo, mp, mq, mr, fT, fU, ms, fV, mt int32
	var fW, mu, mv, Y, fX, mw, dy, mx, bn, fY, fZ, my, mz, mA, f0, ay int32
	var f1, f2, dz, f3, f4, f5, f6, f7, mB, dA, mC, bo, f8, f9, mD, mE int32
	var mF, ga, Z, mG, gb, mH, gc, mI, mJ, gd, ge, gf, gg, gh, mK, mL int32
	var gi, ca, gj, gk, mM, mN, T, mO, gl, mP, gm, mQ, mR, az, gn, mS int32
	var mT, dB, dC, gp, gq, gr, gs, gt, dD, gu, bp, bq, gv, gw, gx, gy int32
	var gz, cb, aR, gA, gB, gC, gD, mU, gE, mV, gF, mW, mX, gG, gH, mY int32
	var mZ, m0, m1, gI, gJ, gK, gL, gM, m2, dE, gN, m3, m4, gO, m5, gP int32
	var dF, gQ, d, gR, m6, m7, cc, cd, gS, gT, gU, gV, m8, gW, ce, m9 int32
	var na, nb, gX, o, nc, gY, dG, cf, nd, ne, nf, gZ, F, ng, g0, nh int32
	var g1, ni, nj, aA, cg, dH, nk, ch, nl, nm, nn, g2, aa, g3, g4, no int32
	var g5, g6, g7, np, nq, nr, ci, dI, dJ, dK, g8, f, dL, g9, ha, hb int32
	var hc, hd, he, cj, ns, nt, br, hf, hg, ck, nu, nv, bs, hh, hi, hj int32
	var hk, hl, hm, hn, nw, ho, nx, hp, ny, nz, p, hq, nA, hr, hs, nB int32
	var nC, nD, ht, nE, hu, nF, bt, hv, hw, ab, nG, nH, nI, nJ, hx, hy int32
	var hz, aS, nK, dM, hA, nL, nM, ac, hB, hC, nN, nO, hD, S, hE, hF int32
	var hG, nP, nQ, nR, nS, hH, hI, hJ, hK, hL, hM, aT, nT, nU, ad, nV int32
	var nW, dN, dO, hN, hO, hP, hQ, bu, dP, hR, hS, i, hT, hU, cl, hV int32
	var nX, nY, hW, hX, dQ, hY, nZ, dR, dS, hZ, n0, dT, dU, h0, n1, dV int32
	var dW, h1, n2, h2, dX, h3, h4, bv, n3, n4, n5, n6, dY, h5, h6, n7 int32
	var n8, n9, cm, h7, cn, h8, co, h9, dZ, ia, d0, ib, d1, d2, d3, ic int32
	var id, n, ie, ig, ih, oa, ob, aU, cp, ii, oc, ij, aV, od, bw, oe int32
	var ik, of, il, og, oh, im, in, cq, cr, io, ip, iq, ir, is, d4, it int32
	var iu, oi, iv, iw, j, e, oj, ok, ol, om, ix, iy, iz, bx, iA, on int32
	var d5, iB, oo, op, iC, d6, cs, oq, or, os, ot, d7, ou, ov, ow, ox int32
	var iD, iE, iF, oy, oz, iG, iH, iI, iJ, oA, oB, oC, iK, oD, iL, oE int32
	var oF, oG, oH, oI, ae, iM, d8, oJ, oK, af, oL, oM, d9, ea, iN, iO int32
	var iP, iQ, by, iR, eb, iS, aW, iT, iU, iV, oN, oO, bz, iW, iX, iY int32
	var iZ, ec, i0, ed, i1, i2, aB, oP, i3, oQ, i4, oR, oS, G, i5, aX int32
	var oT, oU, oV, oW, i6, i7, i8, i9, ja, oX, ct, oY, jb, oZ, o0, bA int32
	var o1, jc, o2, jd, o3, o4, cu, o5, je, o6, o7, bB, o8, jf, o9, jg int32
	var pa, pb, cv, h, k, bC, jh, pc, ee, ji, pd, pe, jj, pf, jk, cw int32
	var pg, ph, pi, pj, ef, pk, pl, pm, jl, jm, jn, pn, po, jo, jp, jq int32
	var jr, pp, pq, pr, ps, pt, pu, pv, pw, px, aY, js, py, pz, jt, U int32
	var ju, jv, jw, jx, cx, pA, pB, jy, eg, pC, pD, V, pE, pF, cy, eh int32
	var jz, jA, jB, jC, jD, bD, ei, jE, jF, bE, jG, jH, ej, jI, jJ, l int32
	var pG, jK, pH, jL, pI, pJ, cz, jM, jN, jO, ek, jP, jQ, jR, jS, pK int32
	var pL, jT, bF, jU, jV, jW, jX, jY, el, jZ, j0, pM, pN, j1, W, j2 int32
	var j3, j4, j5, j6, pO, cA, j7, pP, pQ, pR, j8, pS, j9, em, cB, pT int32
	var pU, pV, ka, ag, aZ, pW, pX, kb, pY, pZ, kc, kd, ke, kf, kg, bG int32
	var kh, ki, kj, kk, kl, km, kn, p0, p1, ko, bH, kp, kq, kr, ks, kt int32
	var ku, en, eo, ep, eq, er, es, aC, aD, aE, aF, aG, ah, ai, aj, ak int32
	var al, am, p2, p3, p4, p5, kv, kw, kx, p6, ky, p7, kz, p8, p9, aH int32
	var kA, et, qa, qb, cC, kB, kC, kD, kE, a0, a1, a2, a3, a4, a5, kF int32
	var kG, kH, eu, ev, kI, ew, ex, bI, bJ, bK, bL, kJ, kK, qc, qd, qe int32
	var qf, qg, an, ao, kL, cD, cE, cF, cG, cH, a6, ey, ez, eA, eB, a7 int32
	var kM, kN, bM, a8, a9, ba, q, r, s, t, eC, H, I, J, K, L int32
	var N, O, kO, kP, kQ, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ap, aq int32
	var ar, as, at, au, av, aw, kR, kS, bN, bO, bP, bQ, bR, bS, bT, X int32
	var eM, eN, eO, eP, eQ, eR, bU, eS, eT, eU, eV, kT, kU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, kV, kW, cS, cT, cU, cV, cW, cX, cY, cZ, c0, e6, bb, u, v int32
	var w, x, y, z, A, B, C, bc, bd, be, bf, bg, bh, bV, bi, ax int32
	var bj, c1, kX, kY, c2, kZ, k0, c3, k1, k2, k3, k4, k5, e7, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, k6, k7, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, c4 int32
	var lm, ln, c5, lo, lp, c6, lq, lr, c7, ls, lt, c8, lu, lv, e8, c9 int32
	var qh, qi, qj, da, lw, lx, db, ly, lz, dc, lA, lB, dd, lC, lD, de int32
	var lE, lF, lG, b5 int32
	var lH, qk, ql, qm int64
	var qn float64
	_, _, _, _, _, _ = lW, lZ, n6, n9, qg, qj
	b6 = 0
	lI = m.G0
	b = lI - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	df = m.G1
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == b6 {
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg < 0 {
		goto r
	}
	if dg == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 8072
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 29040
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7696
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G16
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+106044, b)
	a = m.M
j:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db == 0 {
		goto s
	}
	ly = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ly {
		goto s
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lz
	if lz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dc == 0 {
		goto t
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto t
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dd == 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lC {
		goto u
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lD
	if lD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == 0 {
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lE {
		goto v
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lF
	if lF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
v:
	lG = m.G1
	Fn9992(m, lG+8045, 1198, lG+1036)
	a = m.M
	b5 = 0
k:
	m.G0 = b + 224
	return b5
r:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da == 0 {
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lw {
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lx
	if lx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 8072
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 29040
	qh = m.G16
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+106044, b+80)
	a = m.M
	goto r
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aQ
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
bA:
	l4 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[222])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fy == 0 {
		goto bB
	}
	l6 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	D = l6
bC:
	dv = 1210
	fz = 0
	if D == fz {
		e6 = dv
		goto x
	}
	l8 = m.G26
	if D == l8 {
		goto ab
	}
	l9 = m.G14
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G26
	fC = base.B2i32(D == mb)
bE:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto ac
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if fC == 0 {
		goto y
	}
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[222])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fG == 0 {
		goto bF
	}
	me = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	E = me
bG:
	if E == 0 {
		e6 = dv
		goto x
	}
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fH + 1
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	R = m.Env.PyObject_VectorcallMethod(m, mh, b+112, int32(-2147483647), dw)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto z
	}
	dx = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		fK = dx
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto z
	}
	fK = fJ
bI:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if R == 0 {
		a8 = g
		a9 = dw
		ba = dv
		goto f
	}
	mi = m.G26
	if R == mi {
		goto ad
	}
	mj = m.G14
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G26
	fO = base.B2i32(R == ml)
bK:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if fO == 0 {
		goto y
	}
	mm = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[222])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if fS == 0 {
		goto bL
	}
	mo = m.G5
	mp = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, mo)
	a = m.M
	fT = mp
bM:
	fU = 0
	if fU <= fT {
		goto y
	}
	q = g
	r = fU
	s = 0
	t = 1211
a:
	eC = 0
	H = eC
	I = q
	J = eC
	K = r
	L = s
	N = t
	O = eC
c:
	kO = 0
	u = H
	v = I
	w = J
	x = K
	y = kO
	z = L
	A = N
	B = O
	C = kO
b:
	bc = u
	bd = v
	be = w
	bf = x
	bg = y
	bh = z
	bV = A
	bi = B
	ax = 0
	bj = C
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c1 == 0 {
		goto A
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kX {
		goto A
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kY
	if kY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 == 0 {
		goto B
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c3 == 0 {
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k1 {
		goto C
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k2
	if k2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	k5 = m.G1
	Fn9992(m, k5+8045, bV, k5+1036)
	a = m.M
	e7 = 0
	if bf == e7 {
		aI = bc
		aJ = e7
		aK = bd
		aL = be
		aM = bg
		aN = bh
		aO = bi
		aP = bj
		goto E
	}
	bW = bc
	bX = e7
	bY = bd
	bZ = be
	b0 = bf
	b1 = bg
	b2 = bh
	b3 = bi
	b4 = bj
af:
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k6 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k7
	if k7 != 0 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b1
	aN = b2
	aO = b3
	aP = b4
E:
	if aN == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aL == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	le = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aP == 0 {
		goto J
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lg {
		goto J
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lh
	if lh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	li = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < li {
		goto K
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lj
	if lj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aK == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c4 == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c5 == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c7 == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c8 == 0 {
		b5 = aJ
		goto k
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lu {
		b5 = aJ
		goto k
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lv
	if lv != 0 {
		b5 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	b5 = aJ
	goto k
V:
	switch l2 + -3 {
	case 0:
		dp = b6
		dq = 0
		goto ag
	case 1:
		fl = b6
		goto ah
	case 2:
		goto bN
	default:
		goto bv
	}
W:
	dm = 0
	lJ = m.G1
	lK = Fn10093(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+8072, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G14
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G14
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G14
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	bl = fj
bQ:
	if 2 < uint32(l2) {
		P = bl
		Q = bk
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if lP != 0 {
		goto bS
	}
	e8 = l2
	goto w
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fd + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	goto W
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = fc + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	goto X
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fb {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fb + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fa {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fa + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	goto Z
bu:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	goto aa
bS:
	dn = l2 + 1
	if dn == 3 {
		P = bl
		Q = bk
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b+144+dn<<2)))
	if lQ == 0 {
		e8 = dn
		goto w
	}
	do = l2 + 2
	if do == 3 {
		P = bl
		Q = bk
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b+144+do<<2)))
	if lR == 0 {
		e8 = do
		goto w
	}
	P = bl
	Q = bk
	goto e
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fp {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fp + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	if dq != 0 {
		du = dq
		goto b1
	}
	lS = m.G14
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G14
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G14
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G14
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	P = ft
	Q = du
	goto e
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	dp = fl
	dq = b8
	goto ag
bN:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	fl = b7
	goto ah
bw:
	fu = bm + 8377
	goto bx
by:
	fv = 3
	goto bz
bB:
	l7 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	D = l7
	goto bC
x:
	bb = 0
	u = bb
	v = g
	w = bb
	x = bb
	y = fz
	z = bb
	A = e6
	B = bb
	C = bb
	goto b
m:
	bc = cU
	bd = cT
	be = 0
	bf = cV
	bg = c0
	bh = cW
	bV = cY
	bi = cX
	ax = cZ
	bj = cS
	goto l
ai:
	kV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kV {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kW
	if kW != 0 {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cS = cI
	cT = cJ
	cU = cK
	cV = cM
	cW = cN
	cX = cO
	cY = cP
	cZ = cQ
	c0 = cR
	goto m
aj:
	if eZ == 0 {
		cS = eW
		cT = eX
		cU = eY
		cV = e0
		cW = e1
		cX = e2
		cY = e3
		cZ = e4
		c0 = e5
		goto m
	}
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	cM = e0
	cN = e1
	cO = e2
	cP = e3
	cQ = e4
	cR = e5
	goto ai
Q:
	kT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kT {
		goto ak
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kU
	if kU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	eW = eU
	eX = eN
	eY = eM
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eS
	e3 = eR
	e4 = eT
	e5 = eV
	goto aj
n:
	X = 0
	if bS == X {
		eW = X
		eX = bN
		eY = X
		eZ = bO
		e0 = bP
		e1 = bQ
		e2 = X
		e3 = bR
		e4 = bT
		e5 = X
		goto aj
	}
	eM = X
	eN = bN
	eO = bO
	eP = bP
	eQ = bQ
	eR = bR
	bU = bS
	eS = X
	eT = bT
	eU = X
	eV = X
	goto Q
g:
	kR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kR {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kS
	if kS != 0 {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bN = aq
	bO = ar
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	goto n
al:
	eL = 0
	if eE == eL {
		bN = eF
		bO = eG
		bP = eH
		bQ = eI
		bR = eJ
		bS = eK
		bT = eL
		goto n
	}
	ap = eE
	aq = eF
	ar = eG
	as = eH
	at = eI
	au = eJ
	av = eK
	aw = eL
	goto g
am:
	eD = 0
	eE = kP
	eF = g
	eG = eD
	eH = eD
	eI = eD
	eJ = 1210
	eK = kQ
	goto al
bD:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fB < fA {
		kP = D
		kQ = fA
		goto am
	}
	fC = fB
	goto bE
f:
	q = a8
	r = a9
	s = 0
	t = ba
	goto a
y:
	ms = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[223])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fW == 0 {
		goto b6
	}
	mu = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	Y = mu
b7:
	if Y != 0 {
		goto b8
	}
	e6 = 1232
	goto x
bF:
	mf = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	E = mf
	goto bG
bJ:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if fN < fM {
		kP = R
		kQ = fM
		goto am
	}
	fO = fN
	goto bK
bL:
	mq = m.G5
	mr = m.Env.PyObject_SetAttr(m, c, fR, mq)
	a = m.M
	fT = mr
	goto bM
b6:
	mv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	Y = mv
	goto b7
b8:
	fX = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[224])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[225])))
	mx = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dy, mx)
	a = m.M
	if bn == 0 {
		goto b9
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		ay = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fY + 1
	ay = bn
an:
	f1 = 0
	f2 = Fn10106(m, Y, ay)
	a = m.M
	if f1 <= f2 {
		goto ca
	}
	dz = 0
	ap = Y
	aq = g
	ar = ay
	as = f1
	at = dz
	au = 1232
	av = dz
	aw = dz
	goto g
ao:
	bM = 0
	ap = Y
	aq = g
	ar = bM
	as = bM
	at = bM
	au = 1232
	av = bM
	aw = bM
	goto g
b9:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cb
	}
	my = m.G20
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn9995(m, dy)
	a = m.M
	if f0 == 0 {
		goto ao
	}
	ay = f0
	goto an
ca:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto ap
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f4
	if f4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if f2 == 0 {
		goto cc
	}
	f7 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[224])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[227])))
	mC = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dA, mC)
	a = m.M
	if bo == 0 {
		goto cd
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f8 {
		Z = bo
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8 + 1
	Z = bo
ar:
	mG = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[223])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if gc == 0 {
		goto ce
	}
	mI = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, c, gb, Z)
	a = m.M
	gd = mI
cf:
	ge = 0
	if ge <= gd {
		goto cg
	}
	ey = g
	ez = Z
	eA = ge
	eB = 1233
as:
	a7 = 0
	cI = a7
	cJ = ey
	cK = a7
	cL = ez
	cM = eA
	cN = a7
	cO = a7
	cP = eB
	cQ = a7
	cR = a7
	goto ai
at:
	kN = 0
	q = g
	r = kN
	s = kN
	t = kM
	goto a
au:
	kM = 1233
	goto at
o:
	a6 = 0
	eM = a6
	eN = cD
	eO = cE
	eP = a6
	eQ = a6
	eR = cF
	bU = cG
	eS = a6
	eT = cH
	eU = a6
	eV = a6
	goto Q
ch:
	gC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
av:
	mU = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[228])))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mV)+76))
	if gF == 0 {
		goto ci
	}
	mW = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, c, gE, b9)
	a = m.M
	gG = mW
cj:
	gH = 0
	if gH <= gG {
		goto ck
	}
	q = g
	r = gH
	s = 0
	t = 1240
	goto a
cc:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[229])))
	T = Fn9973(m, mN)
	a = m.M
	if T != 0 {
		goto cl
	}
	kM = 1235
	goto at
cd:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cm
	}
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn9995(m, dA)
	a = m.M
	if ga == 0 {
		goto au
	}
	Z = ga
	goto ar
ce:
	mJ = m.Env.PyObject_SetAttr(m, c, gb, Z)
	a = m.M
	gd = mJ
	goto cf
cg:
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gf {
		goto aw
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gg
	if gg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gi = 0
	ca = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ca != 0 {
		goto ch
	}
	q = g
	r = gi
	s = 0
	t = 1237
	goto a
cl:
	mO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[223])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gm == 0 {
		goto co
	}
	mQ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	az = mQ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = az
	if az != 0 {
		goto cq
	}
	gn = 0
	cD = g
	cE = gn
	cF = 1235
	cG = T
	cH = gn
	goto o
co:
	mR = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	az = mR
	goto cp
cq:
	mS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mT = m.G32
	if mS == mT {
		goto cr
	}
	gt = b + 116
	dD = 0
	gu = -2147483647
	bp = T
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	bq = Fn9976(m, bp, gt, gu, 0)
	a = m.M
	Fn9959(m, dD)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto az
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
az:
	cb = 1235
	if bq == 0 {
		a8 = g
		a9 = gx
		ba = cb
		goto f
	}
	aR = 0
	Fn10029(m, bq, aR, aR, aR)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gA {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gB
	if gB != 0 {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	q = g
	r = aR
	s = 0
	t = cb
	goto a
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gp {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gp + 1
ct:
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gq + 1
cu:
	gr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	gt = b + 112
	dD = dC
	gu = 2
	bp = dB
	goto cs
ci:
	mX = m.Env.PyObject_SetAttr(m, c, gE, b9)
	a = m.M
	gG = mX
	goto cj
ck:
	mY = m.G26
	if g == mY {
		goto aB
	}
	mZ = m.G14
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G26
	gK = base.B2i32(g == m1)
cw:
	if gK == 0 {
		goto cx
	}
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		d = g
		goto cy
	}
	gM = gL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	gP = g
	dF = gM
cz:
	if 1073741823 < dF {
		goto aC
	}
	gQ = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	d = gP
cy:
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gR + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cc = 0
	cd = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if cd != 0 {
		goto cB
	}
	q = d
	r = cc
	s = 0
	t = 1243
	goto a
cv:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cw
	}
	q = g
	r = gI
	s = 0
	t = 1242
	goto a
cx:
	m2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[232])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[232])))
	gO = m4
cC:
	m5 = *(*int32)(unsafe.Add(a, uint32(g)))
	gP = gO
	dF = m5
	goto cz
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aE:
	m8 = m.G1
	gW = 1245
	ce = m.Env.PyObject_Str(m, b9)
	a = m.M
	if ce == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[233])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G33
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn10095(m, ce, m9)
	a = m.M
	if gX == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	o = gX
cD:
	nc = m.G1
	gY = 1245
	dG = 0
	cf = m.Env.PyObject_Str(m, d)
	a = m.M
	if cf == dG {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[233])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G33
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn10095(m, cf, nd)
	a = m.M
	if gZ == 0 {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	F = gZ
cE:
	ng = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[234])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if g1 == 0 {
		goto cF
	}
	ni = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	aA = ni
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	cg = 0
	dH = 1245
	if aA == cg {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nk = m.G1
	ch = m.Env.PyObject_Str(m, aA)
	a = m.M
	if ch == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[233])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G33
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn10095(m, ch, nl)
	a = m.M
	if g2 == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	aa = g2
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g3 {
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g4
	if g4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	no = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	np = *(*int32)(unsafe.Add(a, uint32(o)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ci = 2
	dI = 25
	dJ = 31
	dK = 7
	g8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	f = Fn10096(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	if f != 0 {
		goto cI
	}
	dL = 0
	ap = aa
	aq = d
	ar = o
	as = dL
	at = dL
	au = 1245
	av = F
	aw = dL
	goto g
cF:
	nj = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	aA = nj
	goto cG
cI:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	hb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	if cj == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	br = m.Env.PyObject_VectorcallMethod(m, nt, b+188, int32(-2147483646), int32(0))
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto aK
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if br == 0 {
		ck = 0
		ap = c
		aq = d
		ar = ck
		as = f
		at = ck
		au = 1247
		av = ck
		aw = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, nv, b+188, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aL
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aM:
	hl = 0
	if bs == 0 {
		q = d
		r = f
		s = hl
		t = 1247
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aN
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aN:
	nw = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[238])))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if hp == 0 {
		goto cJ
	}
	ny = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	p = ny
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	hq = 1249
	if p == 0 {
		q = d
		r = f
		s = hl
		t = hq
		goto a
	}
	nA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[239])))
	if p != hr {
		goto cL
	}
	bt = 1
p:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	if bt == ab {
		a0 = ab
		a1 = ab
		a2 = ab
		a3 = ab
		a4 = ab
		a5 = ab
		goto q
	}
	nG = m.G26
	if Q == nG {
		goto aP
	}
	nH = m.G14
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G26
	hz = base.B2i32(Q == nJ)
cN:
	aS = 0
	if hz != 0 {
		ah = aS
		ai = aS
		aj = aS
		ak = aS
		al = aS
		am = aS
		goto cO
	}
	nK = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[240])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[240])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	hD = 0
	S = m.Env.PyObject_VectorcallMethod(m, nO, b+188, int32(-2147483646), hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = S
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aQ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	hG = 1268
	if S == 0 {
		an = hD
		ao = hG
		goto d
	}
	nP = m.G26
	if S == nP {
		goto aR
	}
	nQ = m.G14
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G26
	hJ = base.B2i32(S == nS)
cS:
	hK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hK {
		goto aS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hM
	if hJ != 0 {
		goto cT
	}
	j = hM
	e = ac
cU:
	oj = m.G26
	if e == oj {
		goto aT
	}
	ok = m.G14
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G26
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9987(m, bx, b+208, b+204, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		d5 = e
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iA + 1
	on = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d5 = on
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	iB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[244])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn9959(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9959(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9959(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9959(m, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ae = d6
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iM + 1
c1:
	d8 = 1276
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[245])))
	af = Fn9973(m, oK)
	a = m.M
	if af == 0 {
		ew = ae
		ex = d8
		goto R
	}
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oM = m.G32
	if oL == oM {
		goto c2
	}
	by = af
	iR = b + 192
	eb = 0
	iS = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eb
	aW = Fn9976(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn9959(m, eb)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iT {
		goto aU
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iU
	if iU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aU:
	if aW == 0 {
		ew = ae
		ex = d8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aW
	iV = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, oO, b+188, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aW:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if bz == ec {
		H = j
		I = d
		J = ae
		K = f
		L = e
		N = d8
		O = ec
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if i0 <= 1073741823 {
		goto c4
	}
	ed = 0
	aC = ae
	aD = ed
	aE = b + 216
	aF = ed
	aG = ed
h:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	ah = j
	ai = aC
	aj = aD
	ak = e
	al = aF
	am = aG
cO:
	p2 = m.G26
	if P == p2 {
		goto aX
	}
	p3 = m.G14
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G26
	kx = base.B2i32(P == p5)
c6:
	if kx != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	p6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[247])))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if kz == 0 {
		goto c7
	}
	p8 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, c, ky)
	a = m.M
	aH = p8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aH
	kA = 1311
	if aH == 0 {
		u = ah
		v = d
		w = ai
		x = f
		y = aj
		z = ak
		A = kA
		B = al
		C = am
		goto b
	}
	et = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[248])))
	cC = Fn10030(m, aH, qb, et)
	a = m.M
	if cC == et {
		bc = ah
		bd = d
		be = ai
		bf = f
		bg = aj
		bh = ak
		bV = kA
		bi = al
		ax = et
		bj = am
		goto l
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kB {
		goto aY
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kC
	if kC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kD {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kE
	if kE != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
q:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		bW = a0
		bX = kF
		bY = d
		bZ = a1
		b0 = f
		b1 = a2
		b2 = a3
		b3 = a4
		b4 = a5
		goto af
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	bW = a0
	bX = kH
	bY = d
	bZ = a1
	b0 = f
	b1 = a2
	b2 = a3
	b3 = a4
	b4 = a5
	goto af
cJ:
	nz = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	p = nz
	goto cK
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nB = m.G27
	if hs != nB {
		goto c9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nC&-6 != 8 {
		bt = 0
		goto p
	}
	nF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = base.B2i32(nF == 11)
	goto p
c9:
	nD = m.G25
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn10112(m, nE)
	a = m.M
	if hu < ht {
		q = d
		r = f
		s = ht
		t = hq
		goto a
	}
	bt = hu
	goto p
d:
	kL = 0
	H = an
	I = d
	J = kL
	K = f
	L = ac
	N = ao
	O = kL
	goto c
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aZ
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	qc = Fn9996(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+55209, b+64)
	a = m.M
da:
	eE = cp
	eF = d
	eG = bK
	eH = f
	eI = ac
	eJ = 1269
	eK = bL
	goto al
R:
	H = j
	I = d
	J = ew
	K = f
	L = e
	N = ex
	O = 0
	goto c
a0:
	bc = j
	bd = d
	be = 0
	bf = f
	bg = U
	bh = e
	bV = 1294
	bi = h
	ax = kI
	bj = k
	goto l
S:
	u = j
	v = d
	w = eu
	x = f
	y = W
	z = e
	A = ev
	B = h
	C = k
	goto b
a1:
	eu = 0
	ev = 1300
	goto S
cM:
	hx = 0
	hy = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if hx <= hy {
		hz = hy
		goto cN
	}
	q = d
	r = f
	s = hx
	t = 1252
	goto a
cR:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if hI < hH {
		an = hH
		ao = hG
		goto d
	}
	hJ = hI
	goto cS
cT:
	aT = 1269
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[249])))
	ad = Fn9973(m, nU)
	a = m.M
	if ad == 0 {
		an = 0
		ao = aT
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nW = m.G32
	if nV == nW {
		goto db
	}
	bu = ad
	dP = 0
	hR = b + 192
	hS = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	i = Fn9976(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn9959(m, dP)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	cl = 0
	if i == cl {
		an = cl
		ao = aT
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nX = m.G13
	if hV == nX {
		goto dd
	}
	nY = m.G11
	if hV != nY {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hW != 5 {
		bv = hW
		goto a3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hY {
		dR = hX
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = nZ
df:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hZ {
		dT = dR
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hZ + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dT = n0
dg:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < h0 {
		dV = dT
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = h0 + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = n1
dh:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h1 {
		h2 = dV
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h1 + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = n2
di:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h3 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dX
	d1 = dQ
	d2 = dU
	d3 = dS
a4:
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ic {
		goto a5
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = id
	if id != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cq = d1
	cr = d2
	io = d3
dk:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto a6
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	ir = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ir {
		goto a7
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = is
	if is != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	it = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < it {
		goto a8
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iu
	if iu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = oi
	e = io
	goto cU
db:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
dl:
	hO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hO {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hO + 1
dm:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	bu = dN
	dP = dO
	hR = b + 188
	hS = 2
	goto dc
de:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		an = cl
		ao = aT
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ie {
		goto bb
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ig
	if ig != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bb:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ih
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	cp = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cp != 0 {
		goto dn
	}
	ii = 0
	bI = ii
	bJ = oa + 29040
	bK = ii
	bL = ih
	goto i
do:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
dp:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
dq:
	co = *(*int32)(unsafe.Add(a, uint32(i)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h9 + 1
dr:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dZ
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ia {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ia + 1
ds:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	ib = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ib {
		d1 = cm
		d2 = co
		d3 = cn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ib + 1
	d1 = cm
	d2 = co
	d3 = cn
	goto a4
a3:
	if bv < 6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	n3 = m.G1
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+106128, b+32)
	a = m.M
	an = cl
	ao = aT
	goto d
dd:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h4 == 5 {
		goto do
	}
	bv = h4
	goto a3
dt:
	dY = 0
	if bv < dY {
		an = dY
		ao = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	h5 = m.G1
	if bv == 1 {
		goto du
	}
	h6 = 29040
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+55209, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 106664
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 106664
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 29040
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 29040
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ik
	of = m.G1
	il = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if il == 0 {
		bI = 4
		bJ = of + 29040
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn10091(m, og, 5)
	a = m.M
	if !(0 <= oh) {
		ap = cp
		aq = d
		ar = bw
		as = f
		at = ac
		au = 1269
		av = aV
		aw = n
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	cq = cp
	cr = bw
	io = aV
	goto dk
cV:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		iz = iy
		goto cW
	}
	H = j
	I = d
	J = ix
	K = f
	L = e
	N = 1271
	O = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	aC = en
	aD = eo
	aE = ep
	aF = eq
	aG = es
	goto h
cX:
	oP = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[250])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if i4 == 0 {
		goto dw
	}
	oR = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, c, i3)
	a = m.M
	G = oR
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = G
	i5 = 1278
	aX = 0
	if G == aX {
		ew = aX
		ex = i5
		goto R
	}
	oT = m.G26
	if G == oT {
		goto bd
	}
	oU = m.G14
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G26
	i8 = base.B2i32(G == oW)
dz:
	i9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if i8 == 0 {
		goto dA
	}
	oY = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[250])))
	if ct == 0 {
		goto dB
	}
	oZ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	bA = oZ
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	if bA != 0 {
		goto dD
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1279
	O = 0
	goto c
cZ:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9959(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9959(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G51
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn9990(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9991(m, bx, oA, oB, oC)
	a = m.M
	iK = 0
	H = j
	I = d
	J = iK
	K = f
	L = e
	N = iJ
	O = iK
	goto c
dG:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9959(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9959(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9959(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9991(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn9992(m, iD+8045, 1273, iD+1036)
	a = m.M
	Fn10094(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	iG = m.Env.PyObject_VectorcallMethod(m, oz, b+188, int32(-2147483646), int32(0))
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iH {
		goto bf
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iI
	if iI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	if iG != 0 {
		goto dG
	}
	iJ = 1275
	goto dF
c2:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iN {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iN + 1
dI:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
dJ:
	iP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	by = d9
	iR = b + 188
	eb = ea
	iS = 2
	goto c3
c4:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i1
	i2 = b + 216
	aB = 0
	if i1 == aB {
		en = ae
		eo = aB
		ep = i2
		eq = aB
		er = bz
		es = aB
		goto T
	}
	aC = ae
	aD = aB
	aE = i2
	aF = aB
	aG = aB
	goto h
dw:
	oS = m.Env.PyObject_GetAttr(m, c, i3)
	a = m.M
	G = oS
	goto dx
dy:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dz
	}
	H = j
	I = d
	J = 0
	K = f
	L = e
	N = i5
	O = i6
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9987(m, bC, b+200, b+204, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	jh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jh {
		ee = h
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jh + 1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ee = pc
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ji = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[244])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn9959(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9959(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9959(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9959(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cw
	aY = jk
dM:
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aY
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jt = 0
	U = m.Env.PyObject_VectorcallMethod(m, pz, b+188, int32(-2147483646), jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bi
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if U != 0 {
		goto dO
	}
	u = j
	v = d
	w = jt
	x = f
	y = aY
	z = e
	A = 1292
	B = h
	C = k
	goto b
dA:
	o5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[253])))
	if ct == 0 {
		goto dP
	}
	o6 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, je)
	a = m.M
	bB = o6
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	if bB != 0 {
		goto dR
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1282
	O = 0
	goto c
dB:
	o0 = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	bA = o0
	goto dC
dD:
	o1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[254])))
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if jd == 0 {
		goto dS
	}
	o3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	cu = o3
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cu
	if cu != 0 {
		h = bA
		k = cu
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1280
	O = bA
	goto c
dS:
	o4 = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	cu = o4
	goto dT
dP:
	o7 = m.Env.PyObject_GetAttr(m, c, je)
	a = m.M
	bB = o7
	goto dQ
dR:
	o8 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[255])))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jg == 0 {
		goto dU
	}
	pa = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, c, jf)
	a = m.M
	cv = pa
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	if cv != 0 {
		h = bB
		k = cv
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1283
	O = bB
	goto c
dU:
	pb = m.Env.PyObject_GetAttr(m, c, jf)
	a = m.M
	cv = pb
	goto dV
dL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9959(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G51
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn9990(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9991(m, bC, pp, pq, pr)
	a = m.M
	u = j
	v = d
	w = ef
	x = f
	y = 0
	z = e
	A = jr
	B = h
	C = k
	goto b
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9959(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9959(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9959(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9991(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn9992(m, jl+8045, 1286, jl+1036)
	a = m.M
	Fn10094(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	jo = m.Env.PyObject_VectorcallMethod(m, po, b+188, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	if jo != 0 {
		goto dY
	}
	jr = 1288
	goto dX
dO:
	jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jw {
		goto bk
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jx
	if jx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bk:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[256])))
	jy = m.Env.PySequence_Contains(m, h, pB)
	a = m.M
	if !(cx <= jy) {
		u = j
		v = d
		w = cx
		x = f
		y = U
		z = e
		A = 1293
		B = h
		C = k
		goto b
	}
	if jy == 1 {
		goto d0
	}
	l = U
U:
	pG = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[257])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if jL == 0 {
		goto d1
	}
	pI = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, c, jK)
	a = m.M
	cz = pI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	jM = 1296
	if cz == 0 {
		u = j
		v = d
		w = cx
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	jN = 0
	jO = Fn10106(m, k, cz)
	a = m.M
	if jO < jN {
		u = j
		v = d
		w = jN
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto bl
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jQ
	if jQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bl:
	if jO == 0 {
		goto d3
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	jS = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jT = 0
	bF = m.Env.PyObject_VectorcallMethod(m, pL, b+188, int32(-2147483645), jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto bm
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if bF != 0 {
		goto d5
	}
	u = j
	v = d
	w = jT
	x = f
	y = l
	z = e
	A = 1297
	B = h
	C = k
	goto b
d0:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eg
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[245])))
	V = Fn9973(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V == eg {
		kI = eg
		goto a0
	}
	pE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pF = m.G32
	if pE == pF {
		goto d6
	}
	jD = b + 192
	bD = V
	ei = 0
	jE = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	jF = 0
	bE = Fn9976(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn9959(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bn:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ej
	if bE == ej {
		kI = ej
		goto a0
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		l = bE
		goto U
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		l = bE
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = bE
	goto U
d6:
	cy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jz + 1
d8:
	jA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jA {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jA + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	jB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bo:
	jD = b + 188
	bD = cy
	ei = eh
	jE = 2
	goto d7
d1:
	pJ = m.Env.PyObject_GetAttr(m, c, jK)
	a = m.M
	cz = pJ
	goto d2
d3:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jZ + 1
ea:
	j0 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	j1 = 0
	W = m.Env.PyObject_VectorcallMethod(m, pN, b+188, int32(-2147483646), j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	j2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if W != 0 {
		goto eb
	}
	u = j
	v = d
	w = j1
	x = f
	y = l
	z = e
	A = 1299
	B = h
	C = k
	goto b
d5:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if !(jW <= 1073741823) {
		aC = 0
		aD = l
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	jY = b + 212
	el = 0
	if jX == el {
		en = el
		eo = l
		ep = jY
		eq = h
		er = bF
		es = k
		goto T
	}
	aC = el
	aD = l
	aE = jY
	aF = h
	aG = k
	goto h
eb:
	j4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j4 {
		goto bq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j5
	if j5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
ec:
	pO = m.G1
	cA = m.Env.PyObject_Str(m, W)
	a = m.M
	if cA == 0 {
		j7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = j7
		u = j
		v = d
		w = j7
		x = f
		y = W
		z = e
		A = 1300
		B = h
		C = k
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[233])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G33
	if pQ != pR {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
ee:
	pS = m.G1
	j9 = 1300
	em = 0
	cB = m.Env.PyObject_Str(m, k)
	a = m.M
	if cB == em {
		eu = em
		ev = j9
		goto S
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[233])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G33
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn10095(m, cB, pT)
	a = m.M
	if ka == 0 {
		eu = em
		ev = j9
		goto S
	}
	ag = ka
ef:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pX
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	pY = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	kd = 25
	ke = 31
	kf = 2
	kg = 7
	bG = Fn10096(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
	a = m.M
	if bG != 0 {
		goto eg
	}
	kh = 0
	eM = j
	eN = d
	eO = kh
	eP = f
	eQ = e
	eR = 1300
	bU = ag
	eS = h
	eT = kh
	eU = k
	eV = W
	goto Q
ed:
	j8 = Fn10095(m, cA, pP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j8
	if j8 == 0 {
		goto a1
	}
	goto ee
eg:
	ki = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kk {
		goto bs
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kl
	if kl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bs:
	km = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = km
	kn = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn9959(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kp {
		goto bt
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kq
	if kq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bt:
	if bH == 0 {
		goto a1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(kr <= 1073741823) {
		aC = 0
		aD = W
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ks
	kt = b + 212
	ku = 0
	if ks != 0 {
		aC = ku
		aD = W
		aE = kt
		aF = h
		aG = k
		goto h
	}
	en = ku
	eo = W
	ep = kt
	eq = h
	er = bH
	es = k
	goto T
c5:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c6
	}
	bc = ah
	bd = d
	be = ai
	bf = f
	bg = aj
	bh = ak
	bV = 1310
	bi = al
	ax = kv
	bj = am
	goto l
c7:
	p9 = m.Env.PyObject_GetAttr(m, c, ky)
	a = m.M
	aH = p9
	goto c8
}
