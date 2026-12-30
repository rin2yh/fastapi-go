//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p36"
	"unsafe"
)

func Fn956(m *base.Module, l0 int32) int32 {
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
	mr = m.G11
	if mq == mr {
		c = bV
		goto cn
	}
	aw = 0
	ms = Fn957(m, b+44)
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
	mu = m.G11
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
	Fn849(m, gS+71427, ab, gS+2265)
	a = m.M
	Fn952(m, J, b+44, b+32, b+24)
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
	nV = m.G34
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
	dM = Fn841(m, aF, cj, ci)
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
	Fn849(m, mi+71427, aP, mi+2265)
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
	mB = m.G12
	if eY != mB {
		goto c8
	}
	pR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mC = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(4), pR))
	a = m.M
	j = mC
	goto t
cr:
	mx = m.G11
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
	db = Fn945(m, bk)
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
	mU = m.G8
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_GivenExceptionMatches(m, fj, mV)
	a = m.M
	if mW != 0 {
		goto dg
	}
	ab = 107
	goto e
bl:
	di = Fn852(m, dh)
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
	m3 = m.G33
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
	dn = Fn841(m, aA, b0, b1)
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
	m8 = m.G8
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_GivenExceptionMatches(m, fH, m9)
	a = m.M
	if na != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto am
bt:
	dk = Fn852(m, dj)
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
	nl = m.G8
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
	dr = Fn852(m, dq)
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
	nx = m.G30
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
	nD = m.G30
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
	Fn849(m, iA+71427, N, iA+2265)
	a = m.M
	Fn952(m, L, b+36, b+16, b+20)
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
	nM = m.G8
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gZ, nN)
	a = m.M
	if nO != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto u
bG:
	dH = Fn852(m, dG)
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
	nZ = m.G8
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
	dJ = Fn852(m, dI)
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
	oc = m.G8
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
	dT = Fn852(m, dS)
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
	oo = m.G30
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
	ou = m.G30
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
	oD = m.G8
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, iH, oE)
	a = m.M
	if oF == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iI = Fn852(m, d8)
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
	oO = m.G34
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
	oU = m.G8
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, i5, oV)
	a = m.M
	if oW == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	i6 = Fn852(m, ea)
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
	aK = Fn841(m, aJ, cz, cy)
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
	o5 = m.G8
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
	jn = Fn852(m, ec)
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
	ee = Fn841(m, aL, cC, cB)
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
	Fn958(m, P, z, cu, A)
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
	ph = m.G8
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, j4, pi)
	a = m.M
	if pj == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	j5 = Fn852(m, eo)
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
	Fn849(m, cM+71427, s, cM+2265)
	a = m.M
	Fn952(m, P, b+28, b+12, b+40)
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
	pt = m.G30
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
	pz = m.G30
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
	pF = m.G8
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, ky, pG)
	a = m.M
	if pH == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	kz = Fn852(m, eA)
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
	eC = Fn841(m, aN, cP, cO)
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
func Fn1332(m *base.Module, l0 int32) int32 {
	a := m.M
	var lF, b, d5, d6, lG, cR, lH, bl, d7, d8, lI, lJ, lK, d9, af, lL int32
	var lM, cS, cT, ea, eb, ec, ed, bm, ee, ef, a4, eg, d, eh, ei, ej int32
	var ek, cU, aH, el, lN, cV, lO, bn, em, en, lP, lQ, lR, eo, aI, ep int32
	var eq, er, es, et, eu, ev, ew, lS, cW, lT, bo, ex, ey, lU, lV, lW int32
	var ez, ag, lX, lY, cX, cY, eA, eB, eC, eD, eE, a5, bp, eF, q, eG int32
	var eH, eI, eJ, eK, lZ, l1, eL, eM, ck, eN, l2, eO, cZ, eP, eQ, bq int32
	var l3, l4, l5, l6, c0, eR, eS, eT, l7, l8, l9, cl, eU, c1, eV, c2 int32
	var eW, eX, br, bs, eY, eZ, F, e0, e1, ma, c3, aJ, bt, e2, mb, mc int32
	var e3, e4, e5, e6, e7, O, w, e8, e9, md, me, fa, cm, fb, mf, mg int32
	var mh, mi, fc, cn, fd, fe, f, c, mj, mk, ml, mm, ff, fg, fh, mn int32
	var mo, an, mp, fi, mq, fj, mr, ms, ah, fk, fl, mt, mu, c4, c5, fm int32
	var fn, fo, fp, fq, bu, c6, fr, mv, mw, bv, fs, ft, co, fu, fv, fw int32
	var cp, t, mx, fx, my, mz, mA, mB, bw, c7, fy, fz, mC, fA, mD, mE int32
	var mF, mG, mH, fB, mI, fC, mJ, bx, fD, mK, fE, cq, fF, fG, mL, mM int32
	var ao, mN, fH, mO, fI, mP, mQ, L, fJ, fK, mR, cr, fL, fM, mS, mT int32
	var ap, fN, fO, fP, fQ, mU, mV, fR, mW, mX, mY, mZ, m0, m1, c8, c9 int32
	var fS, fT, fU, fV, da, fW, by, fX, bz, fY, fZ, f0, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, m2, m3, m4, m5, m6, m7, m8, l, f8, f9, ga, m9 int32
	var db, na, bA, gb, gc, nb, nc, nd, gd, G, ne, ge, nf, gf, dc, ng int32
	var nh, dd, gg, ni, nj, nk, nl, gh, gi, P, gj, gk, nm, nn, gl, ct int32
	var gm, no, gn, np, nq, nr, de, cu, gp, gq, gr, gs, gt, ns, df, nt int32
	var bB, gu, gv, nu, nv, nw, gw, ai, nx, ny, dg, dh, gx, gy, gz, gA int32
	var bC, a6, gB, gC, Q, gD, gE, gF, gG, nz, nA, nB, nC, gH, gI, gJ int32
	var gK, gL, cv, gM, gN, gO, aK, gP, nD, di, nE, bD, gQ, gR, nF, nG int32
	var nH, gS, aL, gT, gU, gV, gW, gX, gY, gZ, nI, dj, nJ, bE, g0, g1 int32
	var nK, nL, nM, g2, aj, nN, nO, dk, dl, g3, g4, g5, g6, bF, g7, a7 int32
	var g8, r, g9, ha, hb, hc, hd, nP, nQ, he, hf, cw, hg, nR, hh, dm int32
	var hi, hj, bG, nS, nT, nU, nV, dn, hk, hl, hm, nW, nX, nY, cx, hn int32
	var do, ho, hp, hq, dp, bH, bI, hr, hs, H, ht, hu, nZ, dq, aM, bJ int32
	var n0, n1, hv, hw, hx, hy, hz, aN, a8, hA, hB, n2, ak, a9, hC, n3 int32
	var dr, n4, bK, hD, hE, n5, n6, n7, hF, al, n8, n9, ds, dt, hG, hH int32
	var hI, hJ, ba, bL, hK, hL, v, hM, hN, hO, hP, hQ, oa, ob, hR, hS int32
	var cy, hT, oc, hU, du, hV, hW, bM, od, oe, of, og, dv, hX, hY, hZ int32
	var oh, oi, oj, cz, h0, dw, h1, dx, h2, h3, bN, bO, h4, h5, I, h6 int32
	var h7, ok, dy, aO, bP, ol, om, h8, h9, ia, ib, ic, k, n, id, ie int32
	var on, ig, oo, op, aq, oq, or, dz, dA, ih, ii, ij, ik, bQ, il, dB int32
	var im, R, in, io, os, ot, ou, ov, ip, iq, ir, is, it, cA, iu, iv int32
	var dC, aP, iw, ow, ox, bb, ix, iy, iz, iA, iB, iC, iD, oy, oz, ar int32
	var oA, oB, dD, dE, iE, iF, iG, iH, iI, dF, bR, iJ, p, iK, iL, iM int32
	var oC, oD, iN, iO, cB, iP, oE, iQ, dG, iR, iS, bS, oF, oG, oH, oI int32
	var dH, iT, iU, iV, oJ, oK, oL, cC, iW, dI, iX, iY, iZ, dJ, bT, bU int32
	var i0, i1, J, i2, i3, oM, dK, aQ, bV, i4, oN, oO, i5, i6, i7, i8 int32
	var i9, aR, bc, ja, jb, jc, jd, oP, j, e, je, oQ, oR, as, oS, oT int32
	var dL, dM, jf, jg, jh, ji, jj, dN, bW, jk, S, jl, jm, oU, oV, oW int32
	var oX, jn, jo, jp, jq, jr, cD, js, jt, dO, u, oY, ju, oZ, o0, o1 int32
	var o2, bX, dP, jv, jw, o3, jx, o4, o5, o6, o7, o8, jy, o9, jz, pa int32
	var bY, jA, jB, pb, jC, cE, jD, jE, pc, pd, at, pe, jF, pf, jG, pg int32
	var ph, N, jH, jI, pi, cF, jJ, pj, pk, au, jK, pl, pm, jL, pn, po int32
	var pp, pq, pr, ps, dQ, dR, jM, jN, jO, jP, jQ, jR, dS, bZ, b0, jS int32
	var jT, jU, jV, cG, jW, jX, jY, pt, pu, bd, jZ, pv, pw, be, j0, j1 int32
	var px, j2, j3, j4, j5, j6, py, pz, pA, pB, pC, pD, pE, o, j7, j8 int32
	var pF, pG, pH, pI, j9, ka, dT, aS, pJ, pK, bf, kb, kc, kd, ke, kf int32
	var kg, pL, pM, av, pN, pO, dU, dV, kh, ki, kj, kk, b1, kl, dW, km int32
	var s, kn, ko, kp, pP, pQ, kq, kr, cH, ks, pR, kt, dX, ku, kv, b2 int32
	var pS, pT, pU, pV, dY, kw, kx, ky, pW, pX, pY, cI, kz, dZ, kA, kB int32
	var kC, d0, b3, b4, kD, kE, K, kF, kG, pZ, d1, aT, b5, kH, p0, p1 int32
	var kI, kJ, kK, kL, kM, aU, bg, kN, kO, kP, kQ, p2, aV, cJ, cK, kR int32
	var kS, kT, kU, kV, p3, kW, kX, p4, p5, p6, kY, kZ, k0, p7, k1, k2 int32
	var p8, p9, qa, k3, k4, k5, qb, k6, k7, qc, qd, qe, d2, d3, k8, k9 int32
	var la, qf, lb, lc, qg, qh, qi, ld, le, lf, lg, b6, b7, b8, b9, ca int32
	var cb, d4, x, y, z, lh, li, lj, qj, lk, ll, qk, ql, qm, lm, cc int32
	var cd, ce, cf, g, h, i, ln, lo, aw, ax, ay, az, aA, lp, T, U int32
	var V, W, X, Y, Z, lq, lr, aB, aC, aD, aE, aF, aG, aW, aX, aY int32
	var aZ, a0, a1, ls, lt, aa, ab, ac, ad, ae, A, B, C, D, E, lu int32
	var lv, cg, ch, ci, cj, bh, bi, bj, bk, lw, lx, cL, cM, cN, ly, a2 int32
	var am, a3, lz, lA, lB, lC, cO, cP, lD, lE, cQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l6, l9, mZ, m6, nV, nY, og, oj, oI, oL, pq, pC, pV, pY, p6, qa
	_, _, _ = qe, qi, qm
	lF = m.G0
	b = lF - 320
	m.G0 = b
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5 + 1
bW:
	d6 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[14])))
	cR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[15])))
	lH = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cR, lH)
	a = m.M
	if bl == 0 {
		goto bX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		af = bl
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d7 + 1
	af = bl
M:
	lL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lM = m.G32
	if lL == lM {
		goto bY
	}
	bm = af
	ee = b + 312
	ef = -2147483648
	a4 = 0
bZ:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	d = Fn1001(m, bm, ee, ef)
	a = m.M
	if a4 == eg {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto x
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ej {
		goto N
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	if ek != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if d == 0 {
		goto y
	}
	cU = 0
	aH = Fn1176(m, l0, cU, cU)
	a = m.M
	if aH != 0 {
		goto b0
	}
	g = l0
	h = 0
	i = 1614
a:
	ln = m.G1
	Fn1009(m, ln+47776, i, ln+2354)
	a = m.M
	a2 = g
	am = h
	a3 = cU
h:
	lz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lz {
		goto O
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lA
	if lA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if am == 0 {
		goto z
	}
	lB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lB {
		goto z
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lC
	if lC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if a2 == 0 {
		cQ = a3
		goto A
	}
	cO = a2
	cP = a3
b1:
	lD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lD {
		cQ = cP
		goto A
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lE
	if lE != 0 {
		cQ = cP
		goto A
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	cQ = cP
A:
	m.G0 = b + 320
	return cQ
l:
	ly = m.G1
	Fn1009(m, ly+47776, cN, ly+2354)
	a = m.M
	a2 = cL
	am = cM
	a3 = 0
	goto h
m:
	lw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lw {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lx
	if lx != 0 {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	cL = bh
	cM = bi
	cN = bj
	goto l
n:
	if cj == 0 {
		cL = cg
		cM = ch
		cN = ci
		goto l
	}
	bh = cg
	bi = ch
	bj = ci
	bk = cj
	goto m
c:
	lu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lu {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lv
	if lv != 0 {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cg = A
	ch = C
	ci = D
	cj = E
	goto n
d:
	if ab == 0 {
		cg = aa
		ch = ac
		ci = ad
		cj = ae
		goto n
	}
	A = aa
	B = ab
	C = ac
	D = ad
	E = ae
	goto c
i:
	ls = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ls {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lt
	if lt != 0 {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	ab = aX
	ac = aZ
	ad = a0
	ae = a1
	goto d
g:
	if aD == 0 {
		aa = aB
		ab = aC
		ac = aE
		ad = aF
		ae = aG
		goto d
	}
	aW = aB
	aX = aC
	aY = aD
	aZ = aE
	a0 = aF
	a1 = aG
	goto i
e:
	lq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lq {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lr
	if lr != 0 {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = T
	aC = U
	aD = V
	aE = X
	aF = Y
	aG = Z
	goto g
f:
	lp = 0
	T = aw
	U = lp
	V = ax
	W = ay
	X = az
	Y = aA
	Z = lp
	goto e
P:
	lo = 0
	aw = l0
	ax = lo
	ay = aH
	az = lo
	aA = 1614
	goto f
B:
	g = l0
	h = 0
	i = 1615
	goto a
j:
	A = cc
	B = cd
	C = ce
	D = cf
	E = 0
	goto c
Q:
	li = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < li {
		goto R
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lj
	if lj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	qj = Fn1263(m)
	a = m.M
	if qj != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lh
	lk = m.G1
	if aJ != 0 {
		goto b3
	}
	ll = 26280
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lk + ll
	qk = m.G39
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_Format(m, ql, lk+49410, b+288)
	a = m.M
b2:
	lm = 0
	aB = l0
	aC = lm
	aD = aJ
	aE = 0
	aF = 1615
	aG = lm
	goto g
b:
	g = x
	h = z
	i = y
	goto a
S:
	x = O
	y = 1616
	z = w
	goto b
T:
	if fh != 0 {
		goto b5
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[16])))
	an = Fn998(m, mo)
	a = m.M
	if an != 0 {
		goto b6
	}
	x = f
	y = 1618
	z = c
	goto b
y:
	fg = m.G1
	Fn1009(m, fg+47776, 1613, fg+2354)
	a = m.M
	cO = l0
	cP = 0
	goto b1
bX:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto b7
	}
	lI = m.G8
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, d8, lJ)
	a = m.M
	if lK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d9 = Fn1012(m, cR)
	a = m.M
	if d9 == 0 {
		goto y
	}
	af = d9
	goto M
bY:
	cS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ea {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ea + 1
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	bm = cS
	ee = b + 308
	ef = 1
	a4 = cT
	goto bZ
b0:
	el = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[14])))
	cV = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[17])))
	lO = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lN, cV, lO)
	a = m.M
	if bn == 0 {
		goto ca
	}
	em = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < em {
		aI = bn
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = em + 1
	aI = bn
V:
	ep = 0
	eq = m.Env.PySequence_Contains(m, aI, aH)
	a = m.M
	if ep <= eq {
		goto cb
	}
	er = 0
	T = l0
	U = aI
	V = er
	W = aH
	X = ep
	Y = 1614
	Z = er
	goto e
ca:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cc
	}
	lP = m.G8
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, en, lQ)
	a = m.M
	if lR == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eo = Fn1012(m, cV)
	a = m.M
	if eo == 0 {
		goto P
	}
	aI = eo
	goto V
cb:
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if eq == 1 {
		goto cd
	}
	f = l0
	c = 0
k:
	mj = m.G33
	if f == mj {
		goto Y
	}
	mk = m.G34
	if f == mk {
		goto Y
	}
	ml = m.G5
	if f != ml {
		goto ce
	}
Y:
	mm = m.G33
	fh = base.B2i32(f == mm)
	goto T
cd:
	ew = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[14])))
	cW = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[18])))
	lT = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cW, lT)
	a = m.M
	if bo == 0 {
		goto cf
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ex {
		ag = bo
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex + 1
	ag = bo
Z:
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lY = m.G32
	if lX == lY {
		goto cg
	}
	eE = b + 312
	a5 = 0
	bp = ag
	eF = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	q = Fn1001(m, bp, eE, eF)
	a = m.M
	if a5 == 0 {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eG {
		goto C
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eH
	if eH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		goto aa
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	if q == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G16
	if eK == lZ {
		goto ci
	}
	l1 = m.G22
	if eK != l1 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eL != 2 {
		bq = eL
		goto ab
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eN {
		eO = eM
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eN + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eO = l2
ck:
	cZ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if eP <= 1073741823 {
		c2 = cZ
		eW = eP
		eX = ck
		goto ac
	}
	br = cZ
	bs = ck
ad:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		O = br
		w = bs
		goto o
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ == 0 {
		e5 = q
		e6 = br
		e7 = bs
		goto ae
	}
	O = br
	w = bs
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
af:
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	me = m.G22
	if md != me {
		goto cl
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fa <= cm {
		goto ag
	}
	if cm <= fa>>1 {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fb + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm + 1
	mf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mf+cm<<2))) = w
	f = O
	c = w
	goto k
cf:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cn
	}
	lU = m.G8
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, ey, lV)
	a = m.M
	if lW == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	ez = Fn1012(m, cW)
	a = m.M
	if ez == 0 {
		goto B
	}
	ag = ez
	goto Z
cg:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eA {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA + 1
co:
	eB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eB {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eB + 1
cp:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	eE = b + 308
	a5 = cY
	bp = cX
	eF = 2
	goto ch
ae:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	O = e6
	w = e7
	goto o
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto ai
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	ma = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ma)+112))
	aJ = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aJ != 0 {
		goto cr
	}
	lh = 0
	goto Q
aj:
	cc = l0
	cd = q
	ce = 0
	cf = 1615
	goto j
cj:
	F = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if F != 0 {
		goto cq
	}
	goto aj
ac:
	*(*int32)(unsafe.Add(a, uint32(c2))) = eW + 1
	br = c2
	bs = eX
	goto ad
cs:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eU + 1
ct:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= eV {
		br = c1
		bs = cl
		goto ad
	}
	c2 = c1
	eW = eV
	eX = cl
	goto ac
ab:
	if bq < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	l3 = m.G1
	l4 = m.G39
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+98481, b+256)
	a = m.M
	goto aj
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eQ == 2 {
		goto cs
	}
	bq = eQ
	goto ab
cu:
	c0 = 0
	eR = 1615
	if bq < c0 {
		cc = l0
		cd = q
		ce = c0
		cf = eR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	eS = m.G1
	if bq == 1 {
		goto cv
	}
	eT = 26280
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eS + eT
	l7 = m.G39
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, eS+49410, b+272)
	a = m.M
	cc = l0
	cd = q
	ce = c0
	cf = eR
	goto j
cv:
	eT = 99017
	goto cw
cr:
	bt = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bt == 0 {
		lh = 1
		goto Q
	}
	e2 = 0
	mb = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	mc = Fn1266(m, mb, 2)
	a = m.M
	if !(e2 <= mc) {
		T = l0
		U = 0
		V = aJ
		W = bt
		X = e2
		Y = 1615
		Z = F
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e3 {
		O = bt
		w = aJ
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e4
	if e4 != 0 {
		O = bt
		w = aJ
		goto o
	}
	e5 = F
	e6 = bt
	e7 = aJ
	goto ae
cl:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	fc = 0
	cn = m.Env.PyObject_VectorcallMethod(m, mi, b+308, int32(-2147483646), fc)
	a = m.M
	if cn == fc {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fd {
		f = O
		c = w
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fe
	if fe != 0 {
		f = O
		c = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	f = O
	c = w
	goto k
ag:
	mg = m.Env.PyList_Append(m, d, w)
	a = m.M
	if 0 <= mg {
		f = O
		c = w
		goto k
	}
	goto S
ce:
	ff = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ff {
		fh = ff
		goto T
	}
	x = f
	y = 1617
	z = c
	goto b
p:
	d4 = 0
	if b8 == d4 {
		aB = b6
		aC = d4
		aD = b7
		aE = b9
		aF = ca
		aG = cb
		goto g
	}
	T = b6
	U = d4
	V = b7
	W = b8
	X = b9
	Y = ca
	Z = cb
	goto e
cx:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	if f6 == 0 {
		goto cy
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		goto cz
	}
cy:
	m2 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = m2
	m3 = m.G1
	m4 = m.G26
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_Format(m, m5, m3+62991, b)
	a = m.M
	x = f
	y = 1622
	z = c
	goto b
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mU = m.G15
	if fQ == mU {
		goto ak
	}
	mV = m.G5
	if ap == mV {
		goto ak
	}
	fR = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	mX = m.G26
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, fR+26051, b+240)
	a = m.M
	b6 = f
	b7 = L
	b8 = ap
	b9 = c
	ca = 1621
	cb = 0
	goto p
al:
	aW = f
	aX = 0
	aY = fN
	aZ = c
	a0 = fO
	a1 = fP
	goto i
b5:
	cp = 0
	t = Fn1176(m, f, cp, cp)
	a = m.M
	if t != 0 {
		goto cB
	}
	x = f
	y = 1619
	z = c
	goto b
b6:
	mp = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[20])))
	mq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fj == 0 {
		goto cC
	}
	mr = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, an, fi)
	a = m.M
	ah = mr
cD:
	if ah != 0 {
		goto cE
	}
	fN = an
	fO = 1618
	fP = 0
	goto al
cC:
	ms = m.Env.PyObject_GetAttr(m, an, fi)
	a = m.M
	ah = ms
	goto cD
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	mt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mu = m.G32
	if mt == mu {
		goto cF
	}
	fq = b + 312
	bu = ah
	c6 = 0
	fr = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c6
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	bv = Fn1001(m, bu, fq, fr)
	a = m.M
	Fn975(m, c6)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	co = 1618
	if bv == 0 {
		x = f
		y = co
		z = c
		goto b
	}
	fu = 0
	Fn1044(m, bv, fu, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fv {
		x = f
		y = co
		z = c
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fw
	if fw != 0 {
		x = f
		y = co
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	x = f
	y = co
	z = c
	goto b
cF:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fm {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fm + 1
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fn {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fn + 1
cI:
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	fq = b + 308
	bu = c4
	c6 = c5
	fr = 2
	goto cG
cB:
	mx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[22])))
	if t == fx {
		cq = cp
		goto D
	}
	my = m.G5
	if t == my {
		goto ap
	}
	mz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mA = m.G15
	if mz != mA {
		goto cJ
	}
	mB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if mB != 1 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = bw & 32
	fy = int32(uint32(bw)>>2) & 7
	if fy == 1 {
		goto cK
	}
	if fy != 2 {
		goto cL
	}
	if c7 == 0 {
		goto cM
	}
	if bw&64 != 0 {
		goto cN
	}
	fz = 28
cO:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(t+fz))))
	bx = mC
q:
	if bx == 91 {
		cq = cp
		goto D
	}
ap:
	cq = 1
D:
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	if cq == 0 {
		goto cx
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[16])))
	ao = Fn998(m, mM)
	a = m.M
	if ao != 0 {
		goto cP
	}
	x = f
	y = 1620
	z = c
	goto b
cJ:
	fD = 0
	mK = m.Env.PyObject_RichCompare(m, t, fx, int32(3))
	a = m.M
	fE = Fn1191(m, mK)
	a = m.M
	if fD <= fE {
		cq = fE
		goto D
	}
	aa = f
	ab = t
	ac = c
	ad = 1619
	ae = fD
	goto d
cL:
	if c7 == 0 {
		goto cQ
	}
	if bw&64 != 0 {
		goto cR
	}
	fB = 28
cS:
	fC = t + fB
cT:
	mJ = *(*int32)(unsafe.Add(a, uint32(fC)))
	bx = mJ
	goto q
cM:
	mG = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(mG))))
	bx = mH
	goto q
cK:
	if c7 == 0 {
		goto cU
	}
	if bw&64 != 0 {
		goto cV
	}
	fA = 28
cW:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(t+fA))))
	bx = mD
	goto q
cN:
	fz = 20
	goto cO
cU:
	mE = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	bx = mF
	goto q
cV:
	fA = 20
	goto cW
cQ:
	mI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fC = mI
	goto cT
cR:
	fB = 20
	goto cS
cP:
	mN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[20])))
	mO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if fI == 0 {
		goto cX
	}
	mP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, ao, fH)
	a = m.M
	L = mP
cY:
	if L != 0 {
		goto cZ
	}
	aw = f
	ax = 0
	ay = ao
	az = c
	aA = 1620
	goto f
cX:
	mQ = m.Env.PyObject_GetAttr(m, ao, fH)
	a = m.M
	L = mQ
	goto cY
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	mR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[23])))
	fL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fL {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fL + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cr
	fM = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[24])))
	ap = m.Env.PyObject_VectorcallMethod(m, mT, b+308, int32(-2147483646), fM)
	a = m.M
	Fn975(m, cr)
	a = m.M
	if ap != 0 {
		goto cA
	}
	fN = L
	fO = 1621
	fP = fM
	goto al
ak:
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m1 = m.G32
	if m0 == m1 {
		goto c1
	}
	da = 0
	fW = b + 312
	by = L
	fX = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ap
	bz = Fn1001(m, by, fW, fX)
	a = m.M
	Fn975(m, da)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fY {
		goto as
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fZ
	if fZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	f0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	cs = 1620
	if bz == 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	f2 = 0
	Fn1044(m, bz, f2, f2)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		x = f
		y = cs
		z = c
		goto b
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	x = f
	y = cs
	z = c
	goto b
c1:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fS + 1
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fT + 1
c4:
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	da = c9
	fW = b + 308
	by = c8
	fX = 2
	goto c2
cz:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[25])))
	l = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, f, m8)
	a = m.M
	if l == 0 {
		x = f
		y = 1622
		z = c
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	ga = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[14])))
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[26])))
	na = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m9, db, na)
	a = m.M
	if bA == 0 {
		goto c5
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gb {
		G = bA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb + 1
	G = bA
aw:
	ne = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[27])))
	nf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nf)+64))
	if gf == 0 {
		goto c6
	}
	dc = 1623
	ng = m.G1
	nh = m.Env.Py_EnterRecursiveCall(m, ng+12836)
	a = m.M
	if nh == 0 {
		goto c7
	}
	A = l
	B = G
	C = c
	D = dc
	E = 0
	goto c
ax:
	g = l
	h = c
	i = 1623
	goto a
c5:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto c8
	}
	nb = m.G8
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gc, nc)
	a = m.M
	if nd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gd = Fn1012(m, db)
	a = m.M
	if gd == 0 {
		goto ax
	}
	G = gd
	goto aw
ay:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto az
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = m.G22
	if nm != nn {
		goto c9
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gl <= ct {
		goto aA
	}
	if ct <= gl>>1 {
		goto aA
	}
	gm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gm + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct + 1
	no = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(no+ct<<2))) = P
r:
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aB
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	gt = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[14])))
	df = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[28])))
	nt = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ns, df, nt)
	a = m.M
	if bB == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gu {
		ai = bB
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gu + 1
	ai = bB
aC:
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G32
	if nx == ny {
		goto dc
	}
	bC = ai
	a6 = 0
	gB = b + 312
	gC = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a6
	Q = Fn1001(m, bC, gB, gC)
	a = m.M
	if a6 == 0 {
		goto E
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gD {
		goto E
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gE
	if gE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto aD
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aD:
	if Q == 0 {
		goto F
	}
	nz = m.G33
	if Q == nz {
		goto aE
	}
	nA = m.G34
	if Q == nA {
		goto aE
	}
	nB = m.G5
	if Q != nB {
		goto de
	}
aE:
	nC = m.G33
	gJ = base.B2i32(Q == nC)
df:
	gK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gK {
		goto aF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gL
	if gL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	if gJ == 0 {
		goto dg
	}
	cv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dh
	}
	g = l
	h = c
	i = 1625
	goto a
c6:
	gh = 0
	gi = m.Env.PyObject_Call(m, G, ge, gh)
	a = m.M
	if gi != 0 {
		P = gi
		goto ay
	}
	A = l
	B = G
	C = c
	D = 1623
	E = gh
	goto c
c7:
	dd = 0
	gg = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, G, ge, dd)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gg != 0 {
		P = gg
		goto ay
	}
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni != 0 {
		A = l
		B = G
		C = c
		D = dc
		E = dd
		goto c
	}
	nj = m.G1
	nk = m.G28
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	m.Env.PyErr_SetString(m, nl, nj+47128)
	a = m.M
	A = l
	B = G
	C = c
	D = dc
	E = dd
	goto c
aG:
	aW = l
	aX = 0
	aY = le
	aZ = c
	a0 = lf
	a1 = lg
	goto i
aH:
	le = P
	lf = 1623
	lg = ld
	goto aG
c9:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	de = 0
	cu = m.Env.PyObject_VectorcallMethod(m, nr, b+308, int32(-2147483646), de)
	a = m.M
	if cu == de {
		ld = de
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto r
aA:
	gn = 0
	np = m.Env.PyList_Append(m, d, P)
	a = m.M
	if gn <= np {
		goto r
	}
	ld = gn
	goto aH
F:
	g = l
	h = c
	i = 1624
	goto a
db:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto di
	}
	nu = m.G8
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, gv, nv)
	a = m.M
	if nw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gw = Fn1012(m, df)
	a = m.M
	if gw == 0 {
		goto F
	}
	ai = gw
	goto aC
dc:
	dg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gx + 1
dj:
	gy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gy + 1
dk:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	bC = dg
	a6 = dh
	gB = b + 308
	gC = 3
	goto dd
de:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gH <= gI {
		gJ = gI
		goto df
	}
	aB = l
	aC = gH
	aD = Q
	aE = c
	aF = 1624
	aG = 0
	goto g
dg:
	gO = 0
	aK = Fn1176(m, l, gO, gO)
	a = m.M
	if aK != 0 {
		goto dl
	}
	g = l
	h = c
	i = 1626
	goto a
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gM + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = d
	gN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gN + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = l
	a2 = l
	am = c
	a3 = cv
	goto h
dl:
	gP = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[14])))
	di = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[29])))
	nE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nD, di, nE)
	a = m.M
	if bD == 0 {
		goto do
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gQ {
		aL = bD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ + 1
	aL = bD
aJ:
	gT = 0
	gU = m.Env.PySequence_Contains(m, aL, aK)
	a = m.M
	if gT <= gU {
		goto dp
	}
	T = l
	U = gT
	V = aK
	W = aL
	X = c
	Y = 1626
	Z = 0
	goto e
aK:
	le = aK
	lf = 1626
	lg = 0
	goto aG
do:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dq
	}
	nF = m.G8
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, gR, nG)
	a = m.M
	if nH == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	gS = Fn1012(m, di)
	a = m.M
	if gS == 0 {
		goto aK
	}
	aL = gS
	goto aJ
dp:
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gV {
		goto aL
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gW
	if gW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto aM
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aM:
	if gU == 1 {
		goto dr
	}
	ak = l
	a9 = c
ds:
	hC = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[14])))
	dr = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[30])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dr, n4)
	a = m.M
	if bK == 0 {
		goto dt
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hD {
		al = bK
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hD + 1
	al = bK
aN:
	n8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	n9 = m.G32
	if n8 == n9 {
		goto du
	}
	ba = 0
	bL = al
	hK = b + 312
	hL = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ba
	v = Fn1001(m, bL, hK, hL)
	a = m.M
	if ba == 0 {
		goto G
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hM {
		goto G
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hN
	if hN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
G:
	hO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if v == 0 {
		goto H
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oa = m.G16
	if hQ == oa {
		goto dw
	}
	ob = m.G22
	if hQ != ob {
		goto dx
	}
	hR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hR != 2 {
		bM = hR
		goto aP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hT {
		hU = hS
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hT + 1
	oc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hU = oc
dy:
	du = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(du)))
	if hV <= 1073741823 {
		dx = du
		h2 = hV
		h3 = cy
		goto aQ
	}
	bN = du
	bO = cy
aR:
	h4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h4 {
		k = bN
		n = bO
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h5
	if h5 == 0 {
		ia = bN
		ib = v
		ic = bO
		goto aS
	}
	k = bN
	n = bO
s:
	Fn975(m, a9)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto aT
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ie
	if ie != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	on = Fn1254(m, d, n)
	a = m.M
	if on != -1 {
		goto dz
	}
	g = k
	h = n
	i = 1630
	goto a
I:
	g = l
	h = c
	i = 1627
	goto a
aU:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k9 {
		goto aV
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = la
	if la != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	qf = Fn1263(m)
	a = m.M
	if qf != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k8
	lb = m.G1
	if aM != 0 {
		goto dB
	}
	lc = 26280
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lb + lc
	qg = m.G39
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, lb+49410, b+224)
	a = m.M
dA:
	aa = l
	ab = aM
	ac = c
	ad = 1627
	ae = 0
	goto d
H:
	g = ak
	h = a9
	i = 1629
	goto a
J:
	aw = ak
	ax = d2
	ay = v
	az = a9
	aA = d3
	goto f
aW:
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k4 {
		goto aX
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k5
	if k5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	qb = Fn1263(m)
	a = m.M
	if qb != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k3
	k6 = m.G1
	if aO != 0 {
		goto dE
	}
	k7 = 26280
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6 + k7
	qc = m.G39
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, k6+49410, b+176)
	a = m.M
dD:
	aa = ak
	ab = aO
	ac = a9
	ad = 1629
	ae = 0
	goto d
aY:
	is = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < is {
		goto aZ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = it
	if it != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if ir == 0 {
		goto dG
	}
	cA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cA != 0 {
		goto dH
	}
	g = k
	h = n
	i = 1632
	goto a
dI:
	g = a8
	h = aN
	i = 1628
	goto a
dr:
	gZ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14])))
	dj = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[31])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dj, nJ)
	a = m.M
	if bE == 0 {
		goto dJ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		aj = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = g0 + 1
	aj = bE
a0:
	nN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nO = m.G32
	if nN == nO {
		goto dK
	}
	bF = aj
	g7 = b + 312
	a7 = 0
	g8 = -2147483647
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a7
	r = Fn1001(m, bF, g7, g8)
	a = m.M
	if a7 == 0 {
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto K
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	hb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hb {
		goto a1
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hc
	if hc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a1:
	if r == 0 {
		goto I
	}
	hd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nP = m.G16
	if hd == nP {
		goto dM
	}
	nQ = m.G22
	if hd != nQ {
		goto dN
	}
	he = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if he != 2 {
		bG = he
		goto a2
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hg {
		hh = hf
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hg + 1
	nR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hh = nR
dO:
	dm = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hi <= 1073741823 {
		hp = cw
		hq = hi
		dp = dm
		goto a3
	}
	bH = cw
	bI = dm
a4:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hr {
		aN = bH
		a8 = bI
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hs
	if hs == 0 {
		hx = bH
		hy = bI
		hz = r
		goto a5
	}
	aN = bH
	a8 = bI
t:
	Fn975(m, c)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	n2 = Fn1254(m, d, aN)
	a = m.M
	if n2 == -1 {
		goto dI
	}
	ak = a8
	a9 = aN
	goto ds
dJ:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dP
	}
	nK = m.G8
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, g1, nL)
	a = m.M
	if nM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	g2 = Fn1012(m, dj)
	a = m.M
	if g2 == 0 {
		goto I
	}
	aj = g2
	goto a0
dK:
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g3 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g3 + 1
dQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < g4 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = g4 + 1
dR:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	bF = dk
	g7 = b + 308
	a7 = dl
	g8 = 2
	goto dL
a5:
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
	aN = hx
	a8 = hy
	goto t
dS:
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ht {
		goto a8
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hu
	if hu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	nZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	aM = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aM != 0 {
		goto dT
	}
	k8 = 0
	goto aU
a9:
	aw = l
	ax = 0
	ay = r
	az = c
	aA = 1627
	goto f
dN:
	H = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if H != 0 {
		goto dS
	}
	goto a9
a3:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hq + 1
	bH = hp
	bI = dp
	goto a4
dU:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hn {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hn + 1
dV:
	do = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= ho {
		bH = cx
		bI = do
		goto a4
	}
	hp = cx
	hq = ho
	dp = do
	goto a3
a2:
	if bG < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	nS = m.G1
	nT = m.G39
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+98481, b+192)
	a = m.M
	goto a9
dM:
	hj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hj == 2 {
		goto dU
	}
	bG = hj
	goto a2
dW:
	dn = 0
	hk = 1627
	if !(dn <= bG) {
		aw = l
		ax = dn
		ay = r
		az = c
		aA = hk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bG
	hl = m.G1
	if bG == 1 {
		goto dX
	}
	hm = 26280
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hl + hm
	nW = m.G39
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hl+49410, b+208)
	a = m.M
	aw = l
	ax = dn
	ay = r
	az = c
	aA = hk
	goto f
dX:
	hm = 99017
	goto dY
dT:
	bJ = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bJ == 0 {
		k8 = 1
		goto aU
	}
	n0 = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n1 = Fn1266(m, n0, 2)
	a = m.M
	if !(0 <= n1) {
		aW = l
		aX = aM
		aY = bJ
		aZ = c
		a0 = 1627
		a1 = H
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		aN = aM
		a8 = bJ
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		aN = aM
		a8 = bJ
		goto t
	}
	hx = aM
	hy = bJ
	hz = H
	goto a5
dt:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dZ
	}
	n5 = m.G8
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, hE, n6)
	a = m.M
	if n7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hF = Fn1012(m, dr)
	a = m.M
	if hF == 0 {
		goto H
	}
	al = hF
	goto aN
du:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hG {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hG + 1
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hH {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hH + 1
d1:
	hI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	ba = dt
	bL = ds
	hK = b + 308
	hL = 2
	goto dv
aS:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	k = ia
	n = ic
	goto s
d2:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ok)+112))
	aO = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aO != 0 {
		goto d3
	}
	k3 = 0
	goto aW
bc:
	d2 = 0
	d3 = 1629
	goto J
dx:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I != 0 {
		goto d2
	}
	goto bc
aQ:
	*(*int32)(unsafe.Add(a, uint32(dx))) = h2 + 1
	bN = dx
	bO = h3
	goto aR
d4:
	cz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h0 + 1
d5:
	dw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= h1 {
		bN = dw
		bO = cz
		goto aR
	}
	dx = dw
	h2 = h1
	h3 = cz
	goto aQ
aP:
	if bM < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	od = m.G1
	oe = m.G39
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, od+98481, b+144)
	a = m.M
	goto bc
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hW == 2 {
		goto d4
	}
	bM = hW
	goto aP
d6:
	dv = 0
	hX = 1629
	if bM < dv {
		d2 = dv
		d3 = hX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	hY = m.G1
	if bM == 1 {
		goto d7
	}
	hZ = 26280
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY + hZ
	oh = m.G39
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, hY+49410, b+160)
	a = m.M
	d2 = dv
	d3 = hX
	goto J
d7:
	hZ = 99017
	goto d8
d3:
	bP = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bP == 0 {
		k3 = 1
		goto aW
	}
	ol = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	om = Fn1266(m, ol, 2)
	a = m.M
	if !(0 <= om) {
		aW = ak
		aX = aO
		aY = bP
		aZ = a9
		a0 = 1629
		a1 = I
		goto i
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		k = bP
		n = aO
		goto s
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		k = bP
		n = aO
		goto s
	}
	ia = bP
	ib = I
	ic = aO
	goto aS
dz:
	ig = 1631
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[28])))
	aq = Fn998(m, op)
	a = m.M
	if aq == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	or = m.G32
	if oq == or {
		goto d9
	}
	bQ = aq
	il = b + 312
	dB = 0
	im = -2147483646
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dB
	R = Fn1001(m, bQ, il, im)
	a = m.M
	Fn975(m, dB)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < in {
		goto bd
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = io
	if io != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bd:
	if R == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	os = m.G33
	if R == os {
		goto be
	}
	ot = m.G34
	if R == ot {
		goto be
	}
	ou = m.G5
	if R != ou {
		goto eb
	}
be:
	ov = m.G33
	ir = base.B2i32(R == ov)
	goto aY
d9:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ih {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = ih + 1
ec:
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
ed:
	ij = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ij {
		goto bf
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ik
	if ik != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	bQ = dz
	il = b + 308
	dB = dA
	im = 3
	goto ea
eb:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if ip <= iq {
		ir = iq
		goto aY
	}
	b6 = k
	b7 = 0
	b8 = R
	b9 = n
	ca = 1631
	cb = ip
	goto p
dG:
	dC = 0
	aP = Fn1176(m, k, dC, dC)
	a = m.M
	if aP != 0 {
		goto ee
	}
	g = k
	h = n
	i = 1633
	goto a
dH:
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iu + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = d
	iv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iv + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = k
	a2 = k
	am = n
	a3 = cA
	goto h
ee:
	iw = 1633
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[29])))
	bb = Fn998(m, ox)
	a = m.M
	if bb == 0 {
		aw = k
		ax = dC
		ay = aP
		az = n
		aA = iw
		goto f
	}
	ix = 0
	iy = m.Env.PySequence_Contains(m, bb, aP)
	a = m.M
	if !(ix <= iy) {
		T = k
		U = bb
		V = ix
		W = aP
		X = n
		Y = iw
		Z = 0
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iz {
		goto bg
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iA
	if iA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bg:
	iB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iB {
		goto bh
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iC
	if iC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bh:
	if iy != 1 {
		j = k
		e = n
		goto eh
	}
	iD = 1634
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[31])))
	ar = Fn998(m, oz)
	a = m.M
	if ar == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oB = m.G32
	if oA == oB {
		goto ei
	}
	iI = b + 312
	dF = 0
	bR = ar
	iJ = -2147483647
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dF
	p = Fn1001(m, bR, iI, iJ)
	a = m.M
	Fn975(m, dF)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bi:
	if p == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oC = m.G16
	if iM == oC {
		goto ek
	}
	oD = m.G22
	if iM != oD {
		goto el
	}
	iN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iN != 2 {
		bS = iN
		goto bj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iP {
		iQ = iO
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iP + 1
	oE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iQ = oE
em:
	dG = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(dG)))
	if iR <= 1073741823 {
		iY = iR
		iZ = cB
		dJ = dG
		goto bk
	}
	bT = cB
	bU = dG
bl:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i0 {
		aR = bT
		bc = bU
		goto u
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i1
	if i1 == 0 {
		i7 = p
		i8 = bT
		i9 = bU
		goto bm
	}
	aR = bT
	bc = bU
u:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bn:
	jc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jc {
		goto bo
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jd
	if jd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	oP = Fn1254(m, d, aR)
	a = m.M
	if oP == -1 {
		goto en
	}
	j = bc
	e = aR
eh:
	je = 1636
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[28])))
	as = Fn998(m, oR)
	a = m.M
	if as == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oT = m.G32
	if oS == oT {
		goto eo
	}
	jj = b + 312
	dN = 0
	bW = as
	jk = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dN
	S = Fn1001(m, bW, jj, jk)
	a = m.M
	Fn975(m, dN)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jl {
		goto bp
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jm
	if jm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bp:
	if S == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oU = m.G33
	if S == oU {
		goto bq
	}
	oV = m.G34
	if S == oV {
		goto bq
	}
	oW = m.G5
	if S != oW {
		goto eq
	}
bq:
	oX = m.G33
	jp = base.B2i32(S == oX)
er:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto br
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
br:
	if jp == 0 {
		goto es
	}
	cD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cD != 0 {
		goto et
	}
	g = j
	h = e
	i = 1637
	goto a
bs:
	kZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bt:
	p7 = Fn1263(m)
	a = m.M
	if p7 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kY
	k1 = m.G1
	if aQ != 0 {
		goto ev
	}
	k2 = 26280
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1 + k2
	p8 = m.G39
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, k1+49410, b+128)
	a = m.M
eu:
	aB = k
	aC = 0
	aD = aQ
	aE = n
	aF = 1634
	aG = 0
	goto g
en:
	g = bc
	h = aR
	i = 1635
	goto a
ei:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iE {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iE + 1
ex:
	iF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < iF {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = iF + 1
ey:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bu
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bu:
	iI = b + 308
	dF = dE
	bR = dD
	iJ = 2
	goto ej
bm:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	aR = i8
	bc = i9
	goto u
el:
	J = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if J != 0 {
		goto ez
	}
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
bk:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
	bT = iZ
	bU = dJ
	goto bl
eA:
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iW {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = iW + 1
eB:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741824 <= iX {
		bT = cC
		bU = dI
		goto bl
	}
	iY = iX
	iZ = cC
	dJ = dI
	goto bk
bj:
	if bS < 3 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	oF = m.G1
	oG = m.G39
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, oF+98481, b+96)
	a = m.M
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
ek:
	iS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iS == 2 {
		goto eA
	}
	bS = iS
	goto bj
eC:
	dH = 0
	iT = 1634
	if bS < dH {
		A = k
		B = p
		C = n
		D = iT
		E = dH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	iU = m.G1
	if bS == 1 {
		goto eD
	}
	iV = 26280
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU + iV
	oJ = m.G39
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, iU+49410, b+112)
	a = m.M
	A = k
	B = p
	C = n
	D = iT
	E = dH
	goto c
eD:
	iV = 99017
	goto eE
ez:
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i2 {
		goto bv
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i3
	if i3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bv:
	oM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	aQ = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aQ == 0 {
		kY = 0
		goto bs
	}
	bV = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bV == 0 {
		kY = 1
		goto bs
	}
	i4 = 0
	oN = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	oO = Fn1266(m, oN, 2)
	a = m.M
	if !(i4 <= oO) {
		T = k
		U = i4
		V = aQ
		W = bV
		X = n
		Y = 1634
		Z = J
		goto e
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i5 {
		aR = aQ
		bc = bV
		goto u
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i6
	if i6 != 0 {
		aR = aQ
		bc = bV
		goto u
	}
	i7 = J
	i8 = aQ
	i9 = bV
	goto bm
eo:
	dL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jf {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jf + 1
eF:
	jg = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jg {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jg + 1
eG:
	jh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jh {
		goto bw
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ji
	if ji != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bw:
	jj = b + 308
	dN = dM
	bW = dL
	jk = 3
	goto ep
eq:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jn <= jo {
		jp = jo
		goto er
	}
	aa = j
	ab = S
	ac = e
	ad = 1636
	ae = jn
	goto d
es:
	dO = 0
	u = Fn1176(m, j, dO, dO)
	a = m.M
	if u != 0 {
		goto eH
	}
	g = j
	h = e
	i = 1638
	goto a
et:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	jt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jt {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jt + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = j
	a2 = j
	am = e
	a3 = cD
	goto h
eH:
	oY = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[32])))
	if u == ju {
		cE = dO
		goto L
	}
	oZ = m.G5
	if u != oZ {
		goto eK
	}
	cE = 1
L:
	jD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bx:
	if cE == 0 {
		goto eL
	}
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[16])))
	at = Fn998(m, pd)
	a = m.M
	if at != 0 {
		goto eM
	}
	g = j
	h = e
	i = 1639
	goto a
eK:
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o1 = m.G15
	if o0 != o1 {
		goto eN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if o2 != 1 {
		goto eO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dP = bX & 32
	jv = int32(uint32(bX)>>2) & 7
	if jv == 1 {
		goto eP
	}
	if jv != 2 {
		goto eQ
	}
	if dP == 0 {
		goto eR
	}
	if bX&64 != 0 {
		goto eS
	}
	jw = 28
eT:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(u+jw))))
	bY = o3
v:
	if bY == 93 {
		jA = 2
		goto eU
	}
eO:
	jA = 3
eU:
	cE = base.B2i32(3 == jA)
	goto L
eN:
	jB = 0
	pb = m.Env.PyObject_RichCompare(m, u, ju, int32(3))
	a = m.M
	jC = Fn1191(m, pb)
	a = m.M
	if jB <= jC {
		cE = jC
		goto L
	}
	aa = j
	ab = u
	ac = e
	ad = 1638
	ae = jB
	goto d
eQ:
	if dP == 0 {
		goto eV
	}
	if bX&64 != 0 {
		goto eW
	}
	jy = 28
eX:
	jz = u + jy
eY:
	pa = *(*int32)(unsafe.Add(a, uint32(jz)))
	bY = pa
	goto v
eR:
	o7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	bY = o8
	goto v
eP:
	if dP == 0 {
		goto eZ
	}
	if bX&64 != 0 {
		goto e0
	}
	jx = 28
e1:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+jx))))
	bY = o4
	goto v
eS:
	jw = 20
	goto eT
eZ:
	o5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5))))
	bY = o6
	goto v
e0:
	jx = 20
	goto e1
eV:
	o9 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jz = o9
	goto eY
eW:
	jy = 20
	goto eX
eL:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[26])))
	bd = Fn998(m, pu)
	a = m.M
	if bd != 0 {
		goto e2
	}
	g = j
	h = e
	i = 1641
	goto a
eM:
	pe = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[20])))
	pf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if jG == 0 {
		goto e3
	}
	pg = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, at, jF)
	a = m.M
	N = pg
e4:
	if N != 0 {
		goto e5
	}
	aw = j
	ax = 0
	ay = at
	az = e
	aA = 1639
	goto f
e3:
	ph = m.Env.PyObject_GetAttr(m, at, jF)
	a = m.M
	N = ph
	goto e4
e5:
	jH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	pi = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[33])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jJ {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = jJ + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cF
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[24])))
	au = m.Env.PyObject_VectorcallMethod(m, pk, b+308, int32(-2147483646), int32(0))
	a = m.M
	Fn975(m, cF)
	a = m.M
	if au == 0 {
		bh = j
		bi = e
		bj = 1640
		bk = N
		goto m
	}
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pl = m.G15
	if jK == pl {
		goto e7
	}
	pm = m.G5
	if au != pm {
		jL = m.G1
		pn = *(*int32)(unsafe.Add(a, uint32(jK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = pn
		po = m.G26
		pp = *(*int32)(unsafe.Add(a, uint32(po)))
		pq = m.Env.PyErr_Format(m, pp, jL+26051, b+80)
		a = m.M
		b6 = j
		b7 = 0
		b8 = au
		b9 = e
		ca = 1640
		cb = N
		goto p
	}
e7:
	pr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ps = m.G32
	if pr == ps {
		goto e8
	}
	jQ = b + 312
	jR = -2147483647
	dS = 0
	bZ = N
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	b0 = Fn1001(m, bZ, jQ, jR)
	a = m.M
	Fn975(m, dS)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jS {
		goto bz
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jT
	if jT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bz:
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jU {
		goto bA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jV
	if jV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bA:
	cG = 1639
	if b0 == 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	jW = 0
	Fn1044(m, b0, jW, jW)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jX {
		g = j
		h = e
		i = cG
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY
	if jY != 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = j
	h = e
	i = cG
	goto a
e8:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jM {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jM + 1
fa:
	jN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jN {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jN + 1
fb:
	jO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jO {
		goto bB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jP
	if jP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bB:
	jQ = b + 308
	jR = 2
	dS = dR
	bZ = dQ
	goto e9
e2:
	jZ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[34])))
	be = Fn1008(m, bd, pw, jZ)
	a = m.M
	if be == 0 {
		A = j
		B = bd
		C = e
		D = 1641
		E = jZ
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j0 {
		goto bC
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j1
	if j1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bC:
	px = Fn1254(m, d, be)
	a = m.M
	if px == -1 {
		bh = j
		bi = e
		bj = 1641
		bk = be
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j2 {
		goto bD
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j3
	if j3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bD:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j5 == 0 {
		goto fc
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	if j6 != 0 {
		goto fd
	}
fc:
	py = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = py
	pz = m.G1
	pA = m.G26
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+62991, b+16)
	a = m.M
	g = j
	h = e
	i = 1642
	goto a
fd:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[25])))
	o = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, j, pE)
	a = m.M
	if o == 0 {
		g = j
		h = e
		i = 1642
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	pF = m.G33
	if o == pF {
		goto bF
	}
	pG = m.G34
	if o == pG {
		goto bF
	}
	pH = m.G5
	if o != pH {
		goto fe
	}
bF:
	pI = m.G33
	ka = base.B2i32(o == pI)
ff:
	if ka != 0 {
		goto fg
	}
	aV = o
	cJ = e
bG:
	cK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cK != 0 {
		goto fh
	}
	g = aV
	h = cJ
	i = 1646
	goto a
bH:
	g = o
	h = e
	i = 1643
	goto a
fe:
	j9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if j9 < 0 {
		goto bH
	}
	ka = j9
	goto ff
bI:
	kU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kU {
		goto bJ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kV
	if kV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	p3 = Fn1263(m)
	a = m.M
	if p3 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kT
	kW = m.G1
	if aT != 0 {
		goto fj
	}
	kX = 26280
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW + kX
	p4 = m.G39
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, kW+49410, b+64)
	a = m.M
fi:
	b6 = o
	b7 = 0
	b8 = aT
	b9 = e
	ca = 1644
	cb = 0
	goto p
fl:
	g = bg
	h = aU
	i = 1645
	goto a
fg:
	dT = 0
	aS = Fn1176(m, o, dT, dT)
	a = m.M
	if aS == dT {
		goto bH
	}
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[17])))
	bf = Fn998(m, pK)
	a = m.M
	if bf == 0 {
		bh = o
		bi = e
		bj = 1643
		bk = aS
		goto m
	}
	kb = m.Env.PySequence_Contains(m, bf, aS)
	a = m.M
	if !(0 <= kb) {
		A = o
		B = bf
		C = e
		D = 1643
		E = aS
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kc {
		goto bK
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kd
	if kd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bK:
	ke = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ke {
		goto bL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kf
	if kf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	if kb != 1 {
		aV = o
		cJ = e
		goto bG
	}
	kg = 1644
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[18])))
	av = Fn998(m, pM)
	a = m.M
	if av == 0 {
		g = o
		h = e
		i = kg
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pO = m.G32
	if pN == pO {
		goto fm
	}
	b1 = av
	kl = b + 312
	dW = 0
	km = -2147483647
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dW
	s = Fn1001(m, b1, kl, km)
	a = m.M
	Fn975(m, dW)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kn {
		goto bM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ko
	if ko != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bM:
	if s != 0 {
		goto fo
	}
	g = o
	h = e
	i = kg
	goto a
fm:
	dU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kh {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kh + 1
fp:
	ki = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ki {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = ki + 1
fq:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kj {
		goto bN
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kk
	if kk != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bN:
	b1 = dU
	kl = b + 308
	dW = dV
	km = 2
	goto fn
fo:
	kp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pP = m.G16
	if kp == pP {
		goto fr
	}
	pQ = m.G22
	if kp != pQ {
		goto fs
	}
	kq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kq != 2 {
		b2 = kq
		goto bO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ks {
		kt = kr
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ks + 1
	pR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kt = pR
ft:
	dX = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ku <= 1073741823 {
		kB = ku
		kC = cH
		d0 = dX
		goto bP
	}
	b3 = cH
	b4 = dX
bQ:
	kD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kD {
		aU = b3
		bg = b4
		goto w
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kE
	if kE == 0 {
		kK = s
		kL = b3
		kM = b4
		goto bR
	}
	aU = b3
	bg = b4
w:
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kN {
		goto bS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kO
	if kO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bS:
	kP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kP {
		goto bT
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kQ
	if kQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bT:
	p2 = Fn1254(m, d, aU)
	a = m.M
	if p2 == -1 {
		goto fl
	}
	aV = bg
	cJ = aU
	goto bG
bR:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	aU = kL
	bg = kM
	goto w
fu:
	kF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kF {
		goto bU
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kG
	if kG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	pZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	aT = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if aT != 0 {
		goto fv
	}
	kT = 0
	goto bI
bV:
	A = o
	B = s
	C = e
	D = 1644
	E = 0
	goto c
fs:
	K = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if K != 0 {
		goto fu
	}
	goto bV
bP:
	*(*int32)(unsafe.Add(a, uint32(d0))) = kB + 1
	b3 = kC
	b4 = d0
	goto bQ
fw:
	cI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kz {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = kz + 1
fx:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741824 <= kA {
		b3 = cI
		b4 = dZ
		goto bQ
	}
	kB = kA
	kC = cI
	d0 = dZ
	goto bP
bO:
	if b2 < 3 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pS = m.G1
	pT = m.G39
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, pS+98481, b+32)
	a = m.M
	goto bV
fr:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kv == 2 {
		goto fw
	}
	b2 = kv
	goto bO
fy:
	dY = 0
	kw = 1644
	if !(dY <= b2) {
		A = o
		B = s
		C = e
		D = kw
		E = dY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	kx = m.G1
	if b2 == 1 {
		goto fz
	}
	ky = 26280
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx + ky
	pW = m.G39
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kx+49410, b+48)
	a = m.M
	A = o
	B = s
	C = e
	D = kw
	E = dY
	goto c
fz:
	ky = 99017
	goto fA
fv:
	b5 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b5 == 0 {
		kT = 1
		goto bI
	}
	kH = 0
	p0 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	p1 = Fn1266(m, p0, 2)
	a = m.M
	if !(kH <= p1) {
		T = o
		U = kH
		V = K
		W = aT
		X = e
		Y = 1644
		Z = b5
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		aU = aT
		bg = b5
		goto w
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		aU = aT
		bg = b5
		goto w
	}
	kK = K
	kL = aT
	kM = b5
	goto bR
fh:
	kR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kR {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kR + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = d
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = kS + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = aV
	a2 = aV
	am = cJ
	a3 = cK
	goto h
fj:
	kX = 99017
	goto fk
ev:
	k2 = 99017
	goto ew
dE:
	k7 = 99017
	goto dF
dB:
	lc = 99017
	goto dC
b3:
	ll = 99017
	goto b4
}
func Fn1543(m *base.Module, l0 int32) int32 {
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
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[35]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[36]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[35])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[36])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn1560(m, dx+57817, f, dx+2901)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[35])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[35]))) = 0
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
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[35])))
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
	m.Env.PyErr_SetString(m, kA, ky+96559)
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
	dE = m.Env.PyImport_AddModuleRef(m, dD+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[37]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[38]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[35])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[37])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+79331, kC)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 57822
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 50919
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+70480, c+dI)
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
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[39]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+99017, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[40]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+99017, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[41]))) = dS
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
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+173808+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+173808+aj))))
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
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+173072+b4))))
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
	dX = kM + 173808 + aj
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
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+173808+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+69012)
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
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+173712+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+890308+b7+968))) = d7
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
	*(*int32)(unsafe.Add(a, uint32(kS+890308+b4+240))) = b6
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT+890308+db)))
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
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[42]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[43]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[44]))) = eh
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
	k0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn1544(m, 0, ej+710528, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[45]))) = ek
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[45])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[45])))
	eo = Fn1544(m, k5, dd+710616, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[46]))) = eo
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
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[35])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[49])))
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
	le = m.Env.PyDict_GetItemString(m, df, ld+57822)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[35])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+57822, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn1545(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn1546(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn1547(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn1548(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn1549(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[50])))
	eq = 0
	aN = Fn1550(m, ln, eq, eq)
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
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[36])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[50])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[51])))
	aO = Fn1550(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[36])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[51])))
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
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[53])))
	ak = Fn1550(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[52])))
	aP = Fn1551(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[36])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[53])))
	al = Fn1550(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[54])))
	aQ = Fn1551(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[36])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[55])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[57])))
	am = Fn1550(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[56])))
	aR = Fn1551(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[36])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn1552(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[36])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[61])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[51])))
	N = Fn1553(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[62])))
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
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn1554(m, aT, c+52, -2147483647, e6)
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
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[36])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[64])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[65])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[66])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[36])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[67])))
	an = Fn1555(m, be+710160, l7, l8, l9, ma)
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
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[36])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[65])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[39])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[66])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[69])))
	g = Fn1556(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[70])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[71])))
	O = Fn1555(m, bf+710176, mi, mj, mk, ml)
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
	mo = m.G23
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[72])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[73])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[36])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[74])))
	P = Fn1555(m, bg+710192, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G23
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[75])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[76])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[77])))
	Q = Fn1555(m, bh+710208, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G23
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[78])))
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
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[79])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
	R = Fn1555(m, bi+710224, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G23
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[81])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[82])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	S = Fn1555(m, bj+710240, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G23
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[84])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[39])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[68])))
	fN = 27
	ca = 0
	m8 = m.G10
	ao = Fn1557(m, m8, m7, m6, g, ca, ca)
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
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[36])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[68])))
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
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[85])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[66])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[36])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[86])))
	ap = Fn1555(m, bk+710256, nd, ne, nf, ng)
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
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[36])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[85])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[87])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[36])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[88])))
	aq = Fn1555(m, bl+710272, nl, nm, nn, no)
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
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[36])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[87])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[68])))
	aV = Fn1553(m, nu)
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
	t = Fn1558(m, v)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[50])))
	T = Fn1553(m, nw)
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
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[66])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[89])))
	b = Fn1556(m, s, t, gd, gd, u, nB, nC)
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
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[90])))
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
	nE = m.Env.PyDict_SetItemString(m, b, nD+79663, v)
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
	nG = m.G23
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[91])))
	if nF != nG {
		goto bX
	}
	nI = m.G34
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
	nK = m.G34
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G23
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[92])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[93])))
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
	nR = m.G23
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[94])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[95])))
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
	nV = m.G23
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[44])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[96])))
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
	nZ = m.G23
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[97])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G34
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
	n3 = m.G34
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G23
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[98])))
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
	od = m.G23
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[99])))
	if oc != od {
		goto cf
	}
	of = m.G33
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
	oh = m.G33
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[100])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
	U = Fn1555(m, bm+710288, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G23
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[102])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[66])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[104])))
	V = Fn1555(m, bn+710304, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G23
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[105])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[106])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[66])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[36])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[107])))
	W = Fn1555(m, bo+710320, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G23
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[108])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[50])))
	X = Fn1553(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[109])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[110])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[66])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[36])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	aW = Fn1555(m, bq+710336, oT, oU, oV, oW)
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
	as = Fn1554(m, ar, c+52, -2147483647, hb)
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
	oZ = m.G23
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[112])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[50])))
	Y = Fn1553(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[109])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	aX = Fn1555(m, bs+710352, o9, pa, pb, pc)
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
	au = Fn1554(m, at, c+52, -2147483647, hp)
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
	pf = m.G23
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[115])))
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
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[50])))
	Z = Fn1553(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[109])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[116])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[36])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	aY = Fn1555(m, bu+710368, pp, pq, pr, ps)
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
	aw = Fn1554(m, av, c+52, -2147483647, hD)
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
	pv = m.G23
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[118])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[50])))
	aa = Fn1553(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[109])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[119])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[66])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[36])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[120])))
	aZ = Fn1555(m, bw+710384, pF, pG, pH, pI)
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
	ay = Fn1554(m, ax, c+52, -2147483647, hR)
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
	pL = m.G23
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[121])))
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
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[50])))
	ab = Fn1553(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[109])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[122])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[66])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[36])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123])))
	a0 = Fn1555(m, by+710400, pV, pW, pX, pY)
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
	aA = Fn1554(m, az, c+52, -2147483647, h5)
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
	p1 = m.G23
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[124])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[58])))
	aB = Fn1557(m, s, p6, t, b, u, 1)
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
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[36])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[58])))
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
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[58])))
	a1 = Fn1553(m, qc)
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
	h = Fn1558(m, w)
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
	i = Fn1559(m, iz, h)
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
	a2 = Fn1554(m, bG, c+52, -2147483647, dp)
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
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[59])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[66])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[125])))
	d = Fn1556(m, i, h, iB, iB, iA, qd, qe)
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
	qg = m.Env.PyDict_SetItemString(m, d, qf+79663, w)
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
	qi = m.G23
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[97])))
	if qh != qi {
		goto cQ
	}
	qk = m.G33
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
	qm = m.G33
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[66])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[36])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[127])))
	ac = Fn1555(m, bz+710416, qo, qp, qq, qr)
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
	qu = m.G23
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[128])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[129])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[130])))
	ad = Fn1555(m, bA+710432, qy, qz, qA, qB)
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
	qE = m.G23
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[112])))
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
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[36])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[132])))
	ae = Fn1555(m, bB+710448, qI, qJ, qK, qL)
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
	qO = m.G23
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[115])))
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
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[133])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[66])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[134])))
	af = Fn1555(m, bC+710464, qS, qT, qU, qV)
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
	qY = m.G23
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[118])))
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
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[135])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[36])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[136])))
	ag = Fn1555(m, bD+710480, q2, q3, q4, q5)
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
	q8 = m.G23
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[121])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[137])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[36])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[138])))
	ah = Fn1555(m, bE+710496, rc, rd, re, rf)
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
	ri = m.G23
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[124])))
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
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[139])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[36])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[140])))
	ai = Fn1555(m, bF+710512, rm, rn, ro, rp)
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
	rs = m.G23
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[141])))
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
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[59])))
	I = Fn1557(m, i, rx, h, d, dn, dn)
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
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[87])))
	bG = Fn1553(m, rA)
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
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[36])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[59])))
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
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[59])))
	bH = Fn1553(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn1554(m, bH, c+52, -2147483648, 0)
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
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[36])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[60])))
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
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[36])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[142])))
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
	m.Env.PyErr_SetString(m, rW, rU+57817)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bT, gK, b, d, gL, gM, bU, gN, gO, gP, gQ, gR, gS, bV, a3, gT int32
	var bW, gU, gV, k, bX, gW, gX, gY, gZ, bY, bZ, b0, b1, b2, b3, g0 int32
	var g1, a4, g2, b4, a5, g3, b5, g4, g5, f, aJ, g6, g7, g8, g9, ha int32
	var hb, b6, a6, hc, b7, q, hd, b8, he, b9, ca, cb, hf, hg, cc, hh int32
	var hi, hj, hk, cd, e, ce, cf, cg, ch, ci, cj, hl, a7, hm, aa, ck int32
	var cl, hn, ho, hp, cm, l, cn, hq, a8, hr, ab, co, cp, hs, ht, hu int32
	var cq, r, hv, hw, cr, cs, ct, cu, cv, cw, cx, hx, a9, hy, ac, cy int32
	var cz, cA, cB, cC, cD, cE, ba, cF, hz, cG, hA, hB, hC, cH, n, hD int32
	var cI, bb, hE, cJ, hF, hG, J, hH, hI, bc, bd, cK, cL, cM, cN, ad int32
	var cO, cP, K, cQ, o, cR, cS, cT, cU, cV, cW, hJ, hK, hL, hM, cX int32
	var cY, cZ, c0, c1, hN, hO, s, c2, ae, hP, hQ, hR, hS, af, hT, hU int32
	var be, bf, c3, c4, c5, c6, c7, ag, c8, bg, z, c9, da, db, dc, dd int32
	var hV, hW, bh, bi, de, df, dg, dh, ah, di, bj, dj, dk, dl, dm, dn int32
	var hX, hY, t, do, ai, hZ, h0, h1, h2, aj, h3, h4, bk, bl, dp, dq int32
	var dr, ds, dt, du, bm, ak, A, dv, dw, dx, dy, dz, h5, h6, bn, bo int32
	var dA, dB, dC, dD, al, dE, bp, dF, dG, dH, dI, dJ, aK, dK, h7, bq int32
	var h8, am, dL, dM, h9, ia, ib, dN, E, ic, dO, dP, dQ, aL, id, ie int32
	var dR, ig, dS, ih, ii, g, dT, an, dU, ij, ik, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, il, br, im, ao, d3, d4, in, io, ip, d5, u, d6, d7 int32
	var iq, bs, ir, ap, d8, d9, is, it, iu, ea, eb, iv, bt, iw, aq, ec int32
	var ed, ix, iy, iz, ee, v, iA, iB, bu, bv, ef, eg, eh, ei, L, ar int32
	var ej, ek, iC, el, em, en, eo, ep, eq, w, iD, iE, bw, bx, er, es int32
	var et, eu, N, as, ev, ew, by, at, ex, ey, ez, eA, iF, iG, eB, eC int32
	var eD, eE, eF, h, eG, iH, bz, iI, au, eH, eI, iJ, iK, iL, eJ, B int32
	var iM, eK, bA, iN, eL, iO, iP, x, eM, eN, eO, iQ, iR, eP, iS, iT int32
	var iU, O, eQ, eR, iV, iW, bB, bC, eS, eT, eU, eV, eW, P, eX, av int32
	var eY, bD, eZ, e0, e1, e2, e3, e4, e5, e6, Q, e7, iX, e8, iY, iZ int32
	var bE, e9, fa, i0, R, fb, fc, i1, i2, C, i3, i4, bF, bG, fd, fe int32
	var ff, fg, fh, aw, bH, fi, fj, ax, fk, fl, i5, i6, fm, fn, fo, bI int32
	var fp, fq, i7, i8, i9, ja, ay, fr, jb, fs, bJ, jc, ft, jd, je, S int32
	var jf, jg, jh, aM, fu, fv, fw, fx, fy, ji, bK, jj, az, fz, fA, jk int32
	var jl, jm, fB, y, jn, jo, bL, bM, fC, fD, fE, fF, T, aA, fG, fH int32
	var jp, jq, fI, fJ, fK, fL, fM, fN, fO, jr, fP, bN, js, fQ, jt, ju int32
	var U, fR, fS, jv, fT, jw, bO, jx, aB, fU, fV, jy, jz, jA, fW, p int32
	var jB, fX, bP, jC, fY, jD, jE, V, jF, jG, bQ, bR, fZ, f0, f1, f2 int32
	var W, f3, f4, aC, jH, f5, f6, f7, f8, f9, ga, gb, gc, bS, gd, ge int32
	var X, gf, jI, jJ, jK, aD, gg, gh, gi, gj, gk, gl, aN, gm, gn, aO int32
	var aP, gp, gq, gr, gs, gt, gu, gv, gw, gx, F, G, H, I, aE, aQ int32
	var aR, aS, aT, gy, gz, aU, aV, aW, aX, aY, gA, gB, aF, aG, aH, aI int32
	var aZ, a0, a1, a2, gC, gD, Y, D, Z, gE, gF, i, j, gG, gH, c int32
	var jL, gI, jM, gJ int32
	bT = 0
	gK = m.G0
	b = gK - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gL {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		gJ = bT
	}
a2:
	m.G0 = b + 16
	return gJ
v:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gJ = jM
	goto a2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	goto v
a:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jL == 0 {
		goto f
	}
	Fn4896(m, 0)
	a = m.M
	gI = m.G1
	Fn4607(m, gI+35585, c, gI+1913)
	a = m.M
	goto f
b:
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		c = i
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if D == 0 {
		goto k
	}
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gE {
		goto k
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gF
	if gF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if Z == 0 {
		c = Y
		goto a
	}
	i = Y
	j = Z
	goto b
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gC {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Y = a0
	D = a1
	Z = a2
	goto d
g:
	if aF == 0 {
		Y = aG
		D = aH
		Z = aI
		goto d
	}
	aZ = aF
	a0 = aG
	a1 = aH
	a2 = aI
	goto w
x:
	gA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gA {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gB
	if gB != 0 {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aF = aU
	aG = aV
	aH = aX
	aI = aY
	goto g
l:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aR == 0 {
		Y = aQ
		D = aS
		Z = aT
		goto d
	}
	aU = 0
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	goto x
c:
	aE = F
	aQ = G
	aR = H
	aS = I
	aT = 0
	goto l
z:
	g2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[144])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if b5 == 0 {
		goto a3
	}
	g4 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, a5, b4)
	a = m.M
	f = g4
a4:
	if f != 0 {
		goto a5
	}
	c = 701
	goto a
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if b1 != 0 {
		goto z
	}
	g0 = m.G42
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	a4 = 0
	Fn4641(m, g1, a4, a4, a4)
	a = m.M
	c = bX
	goto a
a1:
	if l2 != 0 {
		goto a6
	}
	c = 730
	goto a
a0:
	gM = m.G5
	if l2 == gM {
		goto a7
	}
	bU = 693
	if l2 == 0 {
		c = bU
		goto a
	}
	gN = m.G1
	gO = m.G26
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+60006)
	a = m.M
	c = bU
	goto a
a7:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[143])))
	if gR == 0 {
		goto z
	}
	gS = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[144])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if bW == 0 {
		goto a8
	}
	gU = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, a3, bV)
	a = m.M
	k = gU
a9:
	bX = 700
	if k == 0 {
		c = bX
		goto a
	}
	gW = m.G33
	if k == gW {
		goto C
	}
	gX = m.G34
	if k == gX {
		goto C
	}
	gY = m.G5
	if k != gY {
		goto ba
	}
C:
	gZ = m.G33
	b1 = base.B2i32(k == gZ)
	goto A
a8:
	gV = m.Env.PyObject_GetAttr(m, a3, bV)
	a = m.M
	k = gV
	goto a9
ba:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bY <= bZ {
		b1 = bZ
		goto A
	}
	F = k
	G = 700
	H = bY
	I = 0
	goto c
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto f
a3:
	g5 = m.Env.PyObject_GetAttr(m, a5, b4)
	a = m.M
	f = g5
	goto a4
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g6 = m.G5
	if aJ != g6 {
		goto bc
	}
	g7 = m.G1
	g8 = m.G26
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+59359)
	a = m.M
bd:
	gv = f
	gw = 701
be:
	gx = 0
	F = gv
	G = gw
	H = gx
	I = gx
	goto c
D:
	hd = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[145])))
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if b9 == 0 {
		goto bf
	}
	ca = 701
	cb = 0
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+12836)
	a = m.M
	if hg != 0 {
		goto E
	}
	cc = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, b8, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cc != 0 {
		e = cc
		goto F
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto E
	}
	hi = m.G1
	hj = m.G28
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+47128)
	a = m.M
	F = f
	G = ca
	H = q
	I = cb
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	hc = m.G23
	b7 = Fn4603(m, hc, b+4, -2147483647, a6)
	a = m.M
	if b7 != 0 {
		q = b7
		goto D
	}
	F = f
	G = 701
	H = a6
	I = 0
	goto c
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hb = m.G23
	if ha != hb {
		goto bg
	}
	b6 = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	if b6 != 0 {
		q = b6
		goto D
	}
	goto bd
E:
	F = f
	G = ca
	H = q
	I = cb
	goto c
F:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
bh:
	cj = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[146])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[147])))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hl, a7, hm)
	a = m.M
	if aa == 0 {
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		l = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	l = aa
I:
	cn = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[146])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[148])))
	hr = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hq, a8, hr)
	a = m.M
	if ab == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		r = ab
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = co + 1
	r = ab
J:
	hv = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if hv != 0 {
		goto bk
	}
	hw = m.Env.PyObject_IsInstance(m, e, r)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if hw != 0 {
		goto h
	}
	cx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[146])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[149])))
	hy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hx, a9, hy)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		n = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	n = ac
N:
	hD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[144])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cJ == 0 {
		goto bm
	}
	hF = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	J = hF
bn:
	if J != 0 {
		goto bo
	}
	gv = n
	gw = 705
	goto be
bf:
	cd = m.Env.PyObject_Call(m, f, b8, q)
	a = m.M
	if cd != 0 {
		e = cd
		goto F
	}
	F = f
	G = 701
	H = q
	I = 0
	goto c
O:
	gu = 0
	aZ = gs
	a0 = gt
	a1 = gu
	a2 = gu
	goto w
P:
	gs = e
	gt = 703
	goto O
bi:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bp
	}
	hn = m.G8
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, cl, ho)
	a = m.M
	if hp == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cm = Fn4614(m, a7)
	a = m.M
	if cm == 0 {
		goto P
	}
	l = cm
	goto I
Q:
	gr = 0
	aU = e
	aV = 703
	aW = l
	aX = gr
	aY = gr
	goto x
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	hs = m.G8
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cp, ht)
	a = m.M
	if hu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn4614(m, a8)
	a = m.M
	if cq == 0 {
		goto Q
	}
	r = cq
	goto J
R:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		c = aP
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gq
	if gq != 0 {
		c = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aP
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	dK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[146])))
	bq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[147])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bq, h8)
	a = m.M
	if am == 0 {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		E = am
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
	E = am
S:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = m.Env.PyObject_IsInstance(m, ic, E)
	a = m.M
	if dO != -1 {
		goto bs
	}
	gs = E
	gt = 710
	goto O
bl:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto T
	}
	hA = m.G8
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, cG, hB)
	a = m.M
	if hC != 0 {
		goto bt
	}
	c = 705
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		aK = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	hz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aK = hz
	goto i
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
T:
	cH = Fn4614(m, a9)
	a = m.M
	if cH != 0 {
		n = cH
		goto N
	}
	c = 705
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bm:
	hG = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	J = hG
	goto bn
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G32
	if hH == hI {
		goto bu
	}
	ad = n
	cO = b + 4
	cP = -2147483647
	K = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	cQ = 0
	o = Fn4603(m, ad, cO, cP, cQ)
	a = m.M
	if K == cQ {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if o != 0 {
		goto bw
	}
	c = 705
	goto a
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ad = bc
	cO = b
	cP = 2
	K = bd
	goto bv
bw:
	hJ = m.G33
	if o == hJ {
		goto Z
	}
	hK = m.G34
	if o == hK {
		goto Z
	}
	hL = m.G5
	if o != hL {
		goto bz
	}
Z:
	hM = m.G33
	cZ = base.B2i32(o == hM)
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cZ == 0 {
		goto bB
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[150])))
	s = Fn4602(m, hO)
	a = m.M
	if s != 0 {
		goto bC
	}
	c = 706
	goto a
bz:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bA
	}
	aF = o
	aG = 705
	aH = 0
	aI = cX
	goto g
bB:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[151])))
	t = Fn4602(m, hY)
	a = m.M
	if t != 0 {
		goto bD
	}
	c = 708
	goto a
bC:
	c2 = 0
	ae = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[153])))
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[154])))
	af = Fn4601(m, ae+764948, c2, hP, d, hQ, hR, hS)
	a = m.M
	if af == 0 {
		aO = s
		aP = 706
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G32
	if hT == hU {
		goto bE
	}
	c7 = b + 4
	ag = s
	c8 = -2147483647
	bg = c2
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = Fn4603(m, ag, c7, c8, 0)
	a = m.M
	Fn4564(m, bg)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	dd = 706
	if z == 0 {
		c = dd
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G32
	if hV == hW {
		goto bG
	}
	ah = z
	di = b + 4
	bj = 0
	dj = -2147483648
bH:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	dl = Fn4603(m, ah, di, dj, dk)
	a = m.M
	Fn4564(m, bj)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if dl == 0 {
		c = dd
		goto a
	}
	aK = dl
	goto i
bE:
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
bI:
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	c7 = b
	ag = be
	c8 = 2
	bg = bf
	goto bF
bG:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = de + 1
bK:
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	ah = bh
	di = b
	bj = bi
	dj = 1
	goto bH
bD:
	do = 0
	ai = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[152])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[153])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[155])))
	aj = Fn4601(m, ai+764964, do, hZ, d, h0, h1, h2)
	a = m.M
	if aj == 0 {
		i = 708
		j = t
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bM
	}
	dt = b + 4
	du = -2147483647
	bm = do
	ak = t
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	A = Fn4603(m, ak, dt, du, 0)
	a = m.M
	Fn4564(m, bm)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	dz = 708
	if A == 0 {
		c = dz
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bO
	}
	al = A
	dE = b + 4
	bp = 0
	dF = -2147483648
bP:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	dH = Fn4603(m, al, dE, dF, dG)
	a = m.M
	Fn4564(m, bp)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	if dH == 0 {
		c = dz
		goto a
	}
	aK = dH
	goto i
bM:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dt = b
	du = 2
	bm = bl
	ak = bk
	goto bN
bO:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA + 1
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB + 1
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	al = bn
	dE = b
	bp = bo
	dF = 1
	goto bP
br:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	h9 = m.G8
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dM, ia)
	a = m.M
	if ib != 0 {
		goto bU
	}
	c = 710
	goto a
al:
	dN = Fn4614(m, bq)
	a = m.M
	if dN != 0 {
		E = dN
		goto S
	}
	c = 710
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if dO == 0 {
		goto bV
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	id = m.G5
	if aL == id {
		goto bW
	}
	ie = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[156])))
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dS == 0 {
		goto bX
	}
	ih = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aL, dR)
	a = m.M
	g = ih
bY:
	if g != 0 {
		goto bZ
	}
	c = 713
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fO
	jr = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[157])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fQ == 0 {
		goto b0
	}
	jt = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, bN, fP)
	a = m.M
	U = jt
b1:
	if U != 0 {
		goto b2
	}
	c = 728
	goto a
e:
	fy = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[146])))
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[158])))
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ji, bK, jj)
	a = m.M
	if az == 0 {
		goto b3
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		y = az
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
	y = az
ao:
	jn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jo = m.G32
	if jn == jo {
		goto b4
	}
	T = 0
	aA = y
	fG = b + 4
	fH = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	fI = 0
	fJ = Fn4603(m, aA, fG, fH, fI)
	a = m.M
	if T == fI {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto ap
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	if fJ != 0 {
		fO = fJ
		goto an
	}
	c = 725
	goto a
o:
	eG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[146])))
	bz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[159])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if au == 0 {
		goto b6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		B = au
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eH + 1
	B = au
aq:
	iM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[156])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eL == 0 {
		goto b7
	}
	iO = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bA, eK)
	a = m.M
	x = iO
b8:
	eM = 715
	eN = 0
	if x != 0 {
		goto b9
	}
	aE = B
	aQ = eM
	aR = 0
	aS = eN
	aT = h
	goto l
p:
	iD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iE = m.G32
	if iD == iE {
		goto ca
	}
	N = 0
	as = w
	ev = -2147483648
	ew = b + 4
cb:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	at = Fn4603(m, as, ew, ev, by)
	a = m.M
	if N == by {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	if at != 0 {
		goto cc
	}
	i = 724
	j = u
	goto b
bV:
	eb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[146])))
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[160])))
	iw = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bt, iw)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		v = aq
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ec + 1
	v = aq
as:
	iA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iB = m.G32
	if iA == iB {
		goto ce
	}
	L = 0
	ar = v
	ej = b + 4
	ek = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	iC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	el = 0
	em = Fn4603(m, ar, ej, ek, el)
	a = m.M
	if L == el {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if em != 0 {
		fO = em
		goto an
	}
	c = 727
	goto a
bW:
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
cg:
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[146])))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[161])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if ap == 0 {
		goto ch
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		w = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8 + 1
	w = ap
	goto p
bX:
	ii = m.Env.PyObject_GetAttr(m, aL, dR)
	a = m.M
	g = ii
	goto bY
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT + 1
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		F = g
		G = 713
		H = 0
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	dU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dV = m.Env.PyObject_VectorcallMethod(m, ik, b, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if dV == 0 {
		c = 713
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dV
	d2 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[146])))
	br = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[164])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ao == 0 {
		goto cj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		h = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	h = ao
	goto o
cj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ax
	}
	in = m.G8
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, d4, io)
	a = m.M
	if ip != 0 {
		goto ck
	}
	c = 715
	goto a
ax:
	d5 = Fn4614(m, br)
	a = m.M
	if d5 != 0 {
		h = d5
		goto o
	}
	c = 715
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
ch:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	is = m.G8
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d9, it)
	a = m.M
	if iu != 0 {
		goto cl
	}
	i = 724
	j = u
	goto b
ay:
	ea = Fn4614(m, bs)
	a = m.M
	if ea != 0 {
		w = ea
		goto p
	}
	i = 724
	j = u
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto az
	}
	ix = m.G8
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, ed, iy)
	a = m.M
	if iz != 0 {
		goto cm
	}
	c = 727
	goto a
az:
	ee = Fn4614(m, bt)
	a = m.M
	if ee != 0 {
		v = ee
		goto as
	}
	c = 727
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
ce:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ef {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ef + 1
cn:
	eg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eg + 1
co:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	L = bv
	ar = bu
	ej = b
	ek = 2
	goto cf
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cp:
	es = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < es {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = es + 1
cq:
	et = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	N = bx
	as = bw
	ev = 1
	ew = b
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	eB = m.Env.PyObject_VectorcallMethod(m, iG, b, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	if eB == 0 {
		c = 724
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eB
	goto e
b6:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aE
	}
	iJ = m.G8
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eI, iK)
	a = m.M
	if iL != 0 {
		goto cr
	}
	i = 715
	j = h
	goto b
aE:
	eJ = Fn4614(m, bz)
	a = m.M
	if eJ != 0 {
		B = eJ
		goto aq
	}
	i = 715
	j = h
	goto b
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b7:
	iP = m.Env.PyObject_GetAttr(m, bA, eK)
	a = m.M
	x = iP
	goto b8
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G23
	iR = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[166])))
	if eO == iQ {
		goto cs
	}
	iS = m.G18
	if eO != iS {
		goto ct
	}
cs:
	iT = Fn4940(m, x, eP)
	a = m.M
	O = iT
cu:
	if O == 0 {
		aE = B
		aQ = eM
		aR = x
		aS = eN
		aT = h
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	iV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G32
	if iV == iW {
		goto cv
	}
	eW = b + 4
	P = 0
	eX = -2147483646
	av = h
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eY = 0
	bD = Fn4603(m, av, eW, eX, eY)
	a = m.M
	if P == eY {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	if bD != 0 {
		goto cx
	}
	c = 715
	goto a
ct:
	iU = m.Env.PyObject_GetItem(m, x, eP)
	a = m.M
	O = iU
	goto cu
cv:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eT + 1
cz:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	eW = b
	P = bC
	eX = 3
	av = bB
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		e8 = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7 + 1
	iX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e8 = iX
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e8
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	bE = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483646), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	if bE == 0 {
		c = 716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	i0 = m.G5
	if bE != i0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fb + 1
cB:
	fc = 720
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[161])))
	C = Fn4602(m, i2)
	a = m.M
	if C == 0 {
		i = fc
		j = R
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i4 = m.G32
	if i3 == i4 {
		goto cC
	}
	fh = b + 4
	aw = C
	bH = 0
	fi = -2147483648
cD:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	ax = Fn4603(m, aw, fh, fi, fj)
	a = m.M
	Fn4564(m, bH)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if ax == 0 {
		i = fc
		j = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	fm = m.Env.PyObject_VectorcallMethod(m, i6, b, int32(-2147483646), int32(0))
	a = m.M
	Fn4564(m, R)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if fm != 0 {
		goto cE
	}
	c = 720
	goto a
cC:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fd + 1
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fe {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fe + 1
cG:
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fh = b
	aw = bF
	bH = bG
	fi = 1
	goto cD
cE:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fm
	fp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fp {
		goto aO
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	if fq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ja = m.Env.PyObject_SetItem(m, i7, i8, i9)
	a = m.M
	if !(0 <= ja) {
		c = 721
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr + 1
cH:
	jb = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[168])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if ft == 0 {
		goto cI
	}
	jd = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, bJ, fs)
	a = m.M
	S = jd
cJ:
	if S != 0 {
		goto cK
	}
	aO = ay
	aP = 722
	goto R
cI:
	je = m.Env.PyObject_GetAttr(m, bJ, fs)
	a = m.M
	S = je
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	jf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jh, b, int32(-2147483645), int32(0))
	a = m.M
	Fn4564(m, ay)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto aP
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	if aM == 0 {
		c = 722
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx
	if fx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b3:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto aQ
	}
	jk = m.G8
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fA, jl)
	a = m.M
	if jm != 0 {
		goto cL
	}
	c = 725
	goto a
aQ:
	fB = Fn4614(m, bK)
	a = m.M
	if fB != 0 {
		y = fB
		goto ao
	}
	c = 725
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fC + 1
cM:
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD + 1
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	T = bM
	aA = bL
	fG = b
	fH = 3
	goto b5
b0:
	ju = m.Env.PyObject_GetAttr(m, bN, fP)
	a = m.M
	U = ju
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	jv = m.G5
	if U == jv {
		goto j
	}
	fT = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[146])))
	bO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[170])))
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jw, bO, jx)
	a = m.M
	if aB == 0 {
		goto cO
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		p = aB
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU + 1
	p = aB
aT:
	jB = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[157])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fY == 0 {
		goto cP
	}
	jD = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, bP, fX)
	a = m.M
	V = jD
cQ:
	if V != 0 {
		goto cR
	}
	i = 729
	j = p
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gf + 1
cS:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aD = m.Env.PyObject_VectorcallMethod(m, jK, b, int32(-2147483646), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gi = 730
	if aD == 0 {
		c = gi
		goto a
	}
	gj = Fn4941(m, l0, aD, b+12)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	if gj == 1 {
		goto cT
	}
	if gj != 0 {
		c = gi
		goto a
	}
	goto f
cO:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aW
	}
	jy = m.G8
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fV, jz)
	a = m.M
	if jA != 0 {
		goto cU
	}
	c = 729
	goto a
aW:
	fW = Fn4614(m, bO)
	a = m.M
	if fW != 0 {
		p = fW
		goto aT
	}
	c = 729
	goto a
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cP:
	jE = m.Env.PyObject_GetAttr(m, bP, fX)
	a = m.M
	V = jE
	goto cQ
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jG = m.G32
	if jF == jG {
		goto cV
	}
	W = 0
	f3 = -2147483646
	f4 = b + 4
	aC = p
cW:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	f5 = 0
	f6 = Fn4603(m, aC, f4, f3, f5)
	a = m.M
	if W == f5 {
		goto t
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto t
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f8
	if f8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	if f6 != 0 {
		goto cX
	}
	c = 729
	goto a
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ + 1
cY:
	f0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f0 + 1
cZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	W = bR
	f3 = 3
	f4 = b
	aC = bQ
	goto cW
cX:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f6
	gd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gd {
		goto j
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ge
	if ge != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto j
cT:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gm {
		goto u
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gn
	if gn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn11399(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[172])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+95123)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[172]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[173]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[174]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[175]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[172])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[174])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+79331, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 39623
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 50919
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+70480, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[172])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[173])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn11411(m, cM+39618, bi, cM+2493)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[172])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[172]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[172])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[176]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+99017, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[177]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+99017, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[178]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+631632+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+631632+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+630944+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 631632 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+631632+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+69012)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[179]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[180]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[181]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[182]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[183]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[184]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[185]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[186]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[187]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+991108+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[188]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[189]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[190]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[191]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[192]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[193]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[194]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[195]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[196]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[197]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[198]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[199]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn11400(m, 0, dI+864800, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[200]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[200])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[201])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[172])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[202])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[203])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+991108+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+39623)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[172])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+39623, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn11401(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn11402(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn11403(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn11404(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn11405(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn11406(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[204])))
	W = Fn11407(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[173])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[204])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[206])))
	X = Fn11407(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[205])))
	aB = Fn11408(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[173])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11409(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[208])))
	aC = Fn11407(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[207])))
	aD = Fn11408(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[173])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[209])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn11398(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn11398(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn11410(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11413(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn11414(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[173])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[212])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[204])))
	Y = Fn11415(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[213])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[204])))
	Z = Fn11415(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[214])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn11416(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[204])))
	aa = Fn11415(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[215])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn11416(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[173])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[216])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11398(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn11398(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11398(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11413(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn11411(m, bu+39623, 7, bu+2493)
	a = m.M
	Fn11412(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[173])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[209])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11398(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11398(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11398(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[217])))
	iU = Fn11417(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[173])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[218])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[219])))
	iV = Fn11417(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[173])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[220])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[221])))
	iW = Fn11417(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[173])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[222])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G39
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn11418(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn11419(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[211])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[223])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[224])))
	n = Fn11420(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+79663, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[225])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[223])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[173])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[226])))
	ab = Fn11421(m, a2+864656, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G23
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[227])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[228])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[223])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[173])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[229])))
	ac = Fn11421(m, a3+864672, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G23
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[230])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[211])))
	at = Fn11422(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[173])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[211])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[222])))
	aK = Fn11415(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[231])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[220])))
	aL = Fn11415(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[232])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[218])))
	aM = Fn11415(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[218])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G18
	aN = Fn11423(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn11398(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[173])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[233])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[204])))
	ad = Fn11415(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[234])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[216])))
	aO = Fn11415(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn11423(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[173])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[236])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[204])))
	ae = Fn11415(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[234])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[216])))
	aQ = Fn11415(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn11423(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn11398(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[173])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[238])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[239])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[240])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[241])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[242])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[243])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[244])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[245])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[246])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[247])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[248])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[249])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[250])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[251])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[173])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[252])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[253])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[223])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[173])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[254])))
	G = Fn11421(m, a5+864688, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[255])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[236])))
	af = Fn11415(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[256])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 6285
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[173])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[253])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[257])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[223])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[173])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[258])))
	B = Fn11421(m, a7+864704, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[259])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[252])))
	ct = Fn11415(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[238])))
	ag = Fn11415(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[256])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 6286
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[173])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[257])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[209])))
	o = Fn11415(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G33
	if o == nG {
		goto az
	}
	nH = m.G34
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G33
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[257])))
	H = Fn11415(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[173])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[207])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[204])))
	ah = Fn11415(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[234])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[216])))
	aS = Fn11415(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn11423(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[173])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[261])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[173])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[262])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[263])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[264])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[223])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[265])))
	C = Fn11421(m, a9+864720, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[259])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[261])))
	ai = Fn11415(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[256])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[262])))
	cz = Fn11415(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 6287
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[173])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[264])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[266])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[223])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[173])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[267])))
	D = Fn11421(m, ba+864736, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[259])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[261])))
	aj = Fn11415(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[256])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[262])))
	cB = Fn11415(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 6288
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[173])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[266])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[268])))
	R = Fn11418(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn11419(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[210])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[223])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[269])))
	p = Fn11420(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[268])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+79663, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[270])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[271])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[272])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[273])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[274])))
	pb = m.G33
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[275])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[276])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[277])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[223])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[173])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[278])))
	S = Fn11421(m, bb+864752, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G23
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[227])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[279])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[223])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[173])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[280])))
	x = Fn11421(m, be+864768, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[255])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[261])))
	ak = Fn11415(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[256])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 6289
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G23
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[281])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[282])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[223])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[173])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[283])))
	T = Fn11421(m, bf+864784, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G23
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[285])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[210])))
	az = Fn11422(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[173])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[210])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[173])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[286])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+39618)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
