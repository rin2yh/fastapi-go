//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p41"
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
	Fn619(m, gS+80210, ab, gS+2155)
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
	Fn619(m, mi+80210, aP, mi+2155)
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
	Fn619(m, iA+80210, N, iA+2155)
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
	Fn619(m, cM+80210, s, cM+2155)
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
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 107070
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+106450, b+112)
	a = m.M
d:
	dg = m.G1
	Fn780(m, dg+4673, 1842, dg+2244)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn780(m, iH+4673, c3, iH+2244)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[15])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[16])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G32
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn772(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G13
	if dM == ji {
		goto bE
	}
	jj = m.G11
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[17])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn772(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[15])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[18])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn927(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+4700, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 107070
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+106450, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn783(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[15])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[19])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[20])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn783(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn1035(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 29262
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+55352, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+106534, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 29262
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+55352, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 107070
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn1038(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 107070
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G20
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G23
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G23
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn780(m, e4+4673, 1850, e4+2244)
	a = m.M
	Fn941(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[15])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[21])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn772(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G13
	if fm == j7 {
		goto cL
	}
	j8 = m.G11
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[15])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[19])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[20])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn783(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn1035(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 29262
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G34
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+55352, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+106534, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 29262
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G34
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+55352, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 107070
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn1038(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 107070
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn783(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G23
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G23
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn780(m, bF+4673, 1853, bF+2244)
	a = m.M
	Fn941(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[15])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[19])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[20])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn783(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[22])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G33
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G16
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+29027, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G32
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn772(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn815(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[24])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[25])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[25]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+909828+hL<<2)+uint32(_consts[26])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[27])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[28])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[29])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	D = Fn939(m, le, ld+321, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G34
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+57949)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn796(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G26
	if v == lq {
		goto bm
	}
	lr = m.G14
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G26
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[32])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[33])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn780(m, hW+33705, hV, hW+2244)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G11
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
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
	Fn6255(m, mO+40945, af, mO+2714)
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
	mt = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[35])))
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
	Fn6255(m, lD+40888, 677, lD+2714)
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
	ll = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[35])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[36])))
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
	Fn6255(m, kM+40888, fe, kM+2714)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f0 + 52015
	ne = m.G17
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, f0+67446, c+16)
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
	m.Env.PyErr_SetString(m, mX, mV+68036)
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
		*(*int32)(unsafe.Add(a, uint32(c))) = fq + 60033
		mZ = m.G17
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
		m1 = m.Env.PyErr_Format(m, m0, fq+67446, c)
		a = m.M
		goto r
	}
	m2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[37])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[38])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[37])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[38])))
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
	Fn6255(m, j5+40888, aq, j5+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o6)+28))
	if a4 != 0 {
		goto cY
	}
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j6 + 60033
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, j6+67446, c+32)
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jD + 80705
	oP = m.G43
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, jD+10711, c+64)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jy + 60033
	oK = m.G17
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, jy+67446, c+48)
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
	oE = m.Env.Py_EnterRecursiveCall(m, oD+14230)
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
	m.Env.PyErr_SetString(m, oI, oG+53042)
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
	iW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[35])))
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
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[40])))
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
	Fn6255(m, iK+40888, 682, iK+2714)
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
	nK = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[41])))
	eJ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[36])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[42])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[41])))
	eK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[43])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[44])))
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
	io = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iJ + 52015
	n9 = m.G17
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, iJ+67446, c+80)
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
	op = m.Env.Py_EnterRecursiveCall(m, oo+14230)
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
	m.Env.PyErr_SetString(m, ot, or+53042)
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
	pa = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[41])))
	e8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[46])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[39])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[47])))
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
	pU = m.Env.Py_EnterRecursiveCall(m, pT+14230)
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
	m.Env.PyErr_SetString(m, pY, pW+53042)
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
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+14230)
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
	m.Env.PyErr_SetString(m, qa, p8+53042)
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
	qs = m.Env.Py_EnterRecursiveCall(m, qr+14230)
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
	m.Env.PyErr_SetString(m, qw, qu+53042)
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
func Fn12429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, kt, b, dZ, n, ku, d0, kv, d1, kw, kx, o, d2, ky, kz, d3 int32
	var cD, kA, d4, d5, kB, kC, kD, kE, kF, kG, kH, kI, d6, d7, kJ, l int32
	var ab, cE, bW, kK, kL, kM, d8, aw, i, j, f, S, q, ac, ad, am int32
	var d9, kN, kO, aU, bn, ea, eb, cF, cG, ec, ed, bX, bY, an, ax, e int32
	var ee, ef, eg, eh, ei, ej, ek, kP, kQ, kR, ae, kS, el, kT, kU, bZ int32
	var cH, em, en, eo, ep, cI, bo, eq, er, kV, kW, aV, es, et, cJ, kX int32
	var eu, ev, ew, kY, ex, ey, kZ, k0, c, ez, eA, eB, eC, eD, eE, eF int32
	var k1, k2, F, eG, eH, I, ao, eI, k3, k4, eJ, eK, bp, eL, k5, eM int32
	var cK, eN, eO, bq, k6, k7, k8, k9, cL, eP, eQ, la, lb, lc, br, eR int32
	var cM, eS, cN, eT, eU, bs, bt, eV, J, eW, eX, cO, ld, cP, aW, bu int32
	var eY, eZ, e0, cQ, le, e1, e2, lf, lg, lh, e3, li, lj, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, d, k, bv, fd, fe, ff, fg, fh, fi, lk int32
	var ll, lm, ln, fj, fk, fl, fm, b0, fn, lo, lp, lq, fo, lr, ls, lt int32
	var lu, bw, cR, fp, fq, lv, fr, lw, lx, ly, lz, lA, fs, lB, ft, lC int32
	var bx, fu, lD, fv, lE, fw, lF, lG, lH, by, cS, fx, fy, lI, fz, lJ int32
	var lK, lL, lM, lN, fA, lO, fB, lP, bz, fC, lQ, fD, lR, lS, lT, b1 int32
	var lU, cT, ay, lV, fE, cU, fF, cV, fG, lW, aX, aY, aZ, fH, fI, fJ int32
	var fK, lX, lY, lZ, l5, g, bA, l6, l7, l8, l9, ma, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, mb, fU, mc, md, me, mf, bB, cW, fV, fW, mg int32
	var cX, bC, mh, ap, mi, mj, cY, cZ, fX, fY, fZ, f0, bD, c0, f1, f2 int32
	var mk, ml, bE, f3, f4, mm, f5, f6, a0, f7, mn, mo, mp, mq, mr, f8 int32
	var ms, f9, mt, bF, ga, mu, gb, az, mv, c1, aA, mw, gc, c2, gd, c3 int32
	var ge, mx, af, ag, ah, gf, gg, gh, gi, my, mz, mA, mB, aq, ai, mC int32
	var mD, mE, mF, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, mG, mH, a1 int32
	var c4, gu, c5, b2, gv, c6, mI, mJ, a2, gw, gx, mK, mL, gy, mM, mN int32
	var mO, mP, mQ, mR, ar, mS, mT, c7, c8, gz, gA, gB, gC, bG, c9, gD int32
	var gE, bH, gF, gG, b3, gH, gI, b4, gJ, gK, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, gL, gM, m2, aB, bI, gN, gO, gP, gQ, gR, m3, da, m4, bJ int32
	var gS, gT, m5, m6, m7, gU, db, as, m8, m9, b5, b6, gV, gW, gX, gY int32
	var bK, gZ, g0, a3, r, g1, g2, g3, g4, dc, g5, g6, g7, na, nb, a4 int32
	var dd, g8, g9, ha, nc, nd, ne, nf, ng, nh, ni, nj, hb, hc, nk, aC int32
	var h, hd, he, de, df, nl, nm, hf, aD, nn, no, hg, hh, np, nq, a5 int32
	var dg, hi, hj, hk, nr, ns, nt, nu, nv, nw, nx, ny, hl, hm, nz, aE int32
	var bL, hn, dh, nA, nB, bM, nC, T, ho, hp, hq, hr, nD, bN, nE, nF int32
	var nG, nH, nI, nJ, nK, hs, di, nL, nM, nN, aj, nO, nP, nQ, nR, nS int32
	var dj, ht, hu, nT, bO, hv, hw, hx, hy, hz, nU, dk, nV, bP, hA, hB int32
	var nW, nX, nY, hC, dl, aF, hD, nZ, n0, a6, dm, hE, hF, hG, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hH, hI, n9, a7, a8, oa, ob, oc, od, a9 int32
	var ba, hJ, hK, dn, do, hL, hM, aG, b7, at, b8, G, hN, hO, hP, hQ int32
	var hR, hS, dp, hT, hU, dq, hV, oe, of, hW, au, og, oh, hX, hY, oi int32
	var oj, hZ, dr, ok, h0, h1, ol, om, on, oo, op, oq, or, os, h2, h3 int32
	var ot, s, bQ, ou, ov, ow, h4, ds, dt, h5, h6, h7, h8, h9, bR, ox int32
	var oy, oz, oA, oB, oC, oD, bb, oE, ia, du, ib, ic, oF, oG, id, dv int32
	var oH, ie, ig, oI, oJ, oK, oL, oM, oN, oO, oP, ih, ii, oQ, av, H int32
	var dw, ij, ik, dx, il, im, in, oR, oS, bc, dy, io, ip, iq, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, ir, is, o1, aH, b9, it, iu, iv, iw, ix int32
	var o2, o3, bd, dz, iy, iz, iA, o4, o5, o6, o7, o8, o9, pa, pb, iB int32
	var iC, pc, aI, iD, iE, iF, be, bf, iG, iH, iI, dA, iJ, iK, U, bg int32
	var bh, pd, pe, iL, pf, pg, ph, ca, pi, bS, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, dB, dC, dD, dE, dF, bi, bj, V, bk, dG, iV, cb, iW int32
	var pj, bT, dH, dI, dJ, iX, iY, iZ, pk, cc, i0, cd, pl, pm, ak, i1 int32
	var i2, pn, po, i3, pp, pq, pr, ps, dK, pt, pu, al, ce, pv, pw, bl int32
	var px, py, cf, dL, i4, i5, i6, i7, dM, i8, bU, i9, bm, ja, jb, jc int32
	var jd, je, jf, jg, jh, ji, cg, jj, jk, dN, jl, jm, jn, jo, jp, jq int32
	var pz, dO, dP, dQ, dR, dS, dT, ch, pA, ci, cj, pB, pC, dU, jr, ck int32
	var js, jt, dV, dW, K, L, N, O, P, Q, R, ju, jv, W, X, Y int32
	var Z, jw, jx, jy, jz, jA, jB, aa, t, p, u, E, v, w, x, y int32
	var z, A, B, C, D, cl, jC, jD, cm, jE, jF, jG, jH, cn, jI, jJ int32
	var jK, dX, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, jL int32
	var jM, aJ, cB, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, cC, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, j8 int32
	var pD, pE, j9, ka, pF, pG, kb, kc, pH, pI, kd, ke, pJ, pK, kf, kg int64
	var pL, pM, kh, ki, pN, pO, kj, kk, pP, pQ, kl, km, dY, pR, pS, kn int64
	var ko, pT, pU, kp, kq, pV, pW, kr, ks int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5 float64
	_, _, _, _, _, _ = k9, lc, lh, mP, nK, ps
	bV = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bV
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + 1
bA:
	n = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto bB
	}
	jB = 80
bC:
	aa = 0
	t = l1
	p = bV
	u = aa
	E = jB
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = aa
	B = aa
	C = aa
	D = aa
a:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cl == 0 {
		goto z
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto z
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jD
	if jD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jE {
		goto A
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jF
	if jF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	jG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jG {
		goto B
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jH
	if jH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == 0 {
		goto C
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jI {
		goto C
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jJ
	if jJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	jK = m.G1
	Fn12340(m, jK+58005, E, jK+2383)
	a = m.M
	dX = 0
	if n == dX {
		aJ = t
		cB = b
		aK = u
		aL = v
		aM = w
		aN = x
		aO = y
		aP = z
		aQ = A
		aR = B
		aS = C
		aT = D
		cC = dX
		goto D
	}
	co = t
	cp = b
	cq = u
	cr = v
	cs = w
	ct = x
	cu = y
	cv = z
	cw = A
	cx = B
	cy = C
	cz = D
	cA = dX
bD:
	jL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jL {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jM
	if jM != 0 {
		aJ = co
		cB = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		aR = cx
		aS = cy
		aT = cz
		cC = cA
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aJ = co
	cB = cp
	aK = cq
	aL = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	aR = cx
	aS = cy
	aT = cz
	cC = cA
D:
	if aM == 0 {
		goto E
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jN {
		goto E
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jO
	if jO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jP {
		goto F
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jQ
	if jQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	if aK == 0 {
		goto G
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto G
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if aN == 0 {
		goto H
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jT {
		goto H
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jU
	if jU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if aL == 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jV {
		goto I
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jW
	if jW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	if aT == 0 {
		goto J
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto J
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
J:
	if aS == 0 {
		goto K
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto K
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aR == 0 {
		goto L
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j1 {
		goto L
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j2
	if j2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if aQ == 0 {
		goto M
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto M
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
M:
	if aP == 0 {
		goto N
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j5 {
		goto N
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j6
	if j6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
N:
	if aJ == 0 {
		goto O
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j7 {
		goto O
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j8
	if j8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	m.G0 = cB + 128
	return cC
bB:
	ku = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[48])))
	kv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d1 == 0 {
		goto bE
	}
	kw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, n, d0)
	a = m.M
	o = kw
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	if o != 0 {
		goto bG
	}
	jB = 81
	goto bC
bE:
	kx = m.Env.PyObject_GetAttr(m, n, d0)
	a = m.M
	o = kx
	goto bF
bG:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ky = m.G27
	kz = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[49])))
	if d2 != ky {
		goto bH
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD&1 == 0 {
		goto bI
	}
	kA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = kA
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bJ
	}
	ab = 0
	t = l1
	p = bV
	u = ab
	E = 82
	v = ab
	w = o
	x = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	goto a
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 != 0 {
		goto bL
	}
	d7 = d6
bM:
	kJ = m.Env.PyLong_FromLong(m, d7+-1)
	a = m.M
	l = kJ
	goto e
bH:
	kG = m.G25
	if d2 != kG {
		goto bN
	}
	pX = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	kH = m.Env.PyFloat_FromDouble(m, base.F64_add(pX, float64(-1)))
	a = m.M
	l = kH
	goto e
bI:
	d4 = cD & 2
	d5 = int32(uint32(cD) >> 3)
	if d5 == 1 {
		goto bK
	}
	if d5 != 2 {
		goto bO
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	j9 = pD<<30 | pE
	if d4 != 0 {
		goto bP
	}
	ka = j9
bQ:
	kB = m.Env.PyLong_FromLongLong(m, ka+-1)
	a = m.M
	l = kB
	goto e
bO:
	kC = m.G27
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	kF = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, l1, d3)
	a = m.M
	l = kF
	goto e
bP:
	ka = 0 - j9
	goto bQ
bN:
	kI = m.Env.PyNumber_Subtract(m, l1, d3)
	a = m.M
	l = kI
	goto e
bL:
	d7 = 0 - d6
	goto bM
bJ:
	cE = b + 100
	bW = b + 96 | 4
	kK = m.G5
	kL = m.G14
	kM = m.G26
	d8 = base.B2i32(l2 == kM)
	aw = 0
	i = aw
	j = aw
	f = aw
	S = l1
	q = aw
	ac = aw
	ad = aw
	am = aw
P:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d9 + 1
bR:
	kN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	kO = m.G32
	if kN == kO {
		goto bS
	}
	bX = cE
	bY = -2147483646
	an = 0
	ax = l4
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	e = Fn12352(m, ax, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if an == 0 {
		goto R
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ei = 0
	if e != 0 {
		goto bT
	}
	t = S
	p = ei
	u = am
	E = 84
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = 0
	goto a
aw:
	t = jw
	p = jx
	u = jy
	E = jz
	v = ac
	w = o
	x = ad
	y = l
	z = i
	A = j
	B = f
	C = q
	D = jA
	goto a
c:
	jw = W
	jx = X
	jy = Y
	jz = Z
	jA = 0
	goto aw
ax:
	W = S
	X = ju
	Y = jv
	Z = el
	goto c
b:
	t = K
	p = L
	u = e
	E = N
	v = d
	w = o
	x = k
	y = l
	z = O
	A = P
	B = Q
	C = R
	D = 0
	goto a
S:
	K = c
	L = dV
	N = dW
	O = i
	P = j
	Q = f
	R = q
	goto b
T:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[50])))
	dU = m.Env.PyUnicode_Join(m, pC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	jr = 127
	if dU == 0 {
		dV = I
		dW = jr
		goto S
	}
	ck = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ck == 0 {
		dV = I
		dW = jr
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+16)) = dU
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ck)+20)) = c
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jt
	co = c
	cp = b
	cq = e
	cr = d
	cs = o
	ct = k
	cu = l
	cv = i
	cw = j
	cx = f
	cy = q
	cz = jt
	cA = ck
	goto bD
bV:
	t = c
	p = 0
	u = e
	E = ci
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = cj
	goto a
bS:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ea {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ea + 1
bW:
	eb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eb {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eb + 1
bX:
	cF = 3
	cG = b + 96
	ec = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < ec {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ed
	if ed != 0 {
		bX = cG
		bY = cF
		an = aU
		ax = bn
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	bX = cG
	bY = cF
	an = aU
	ax = bn
	goto Q
bT:
	if am == 0 {
		goto U
	}
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto U
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kP = m.G5
	if e != kP {
		goto bY
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[51])))
	ae = Fn12344(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	kS = m.G5
	el = 86
	if ae == 0 {
		ju = ei
		jv = kS
		goto ax
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kU = m.G32
	if kT == kU {
		goto bZ
	}
	cI = 0
	bo = ae
	eq = -2147483645
	er = bW
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn12352(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn12327(m, cI)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	kX = m.G5
	if aV == cJ {
		ju = cJ
		jv = kX
		goto ax
	}
	eu = 0
	Fn12427(m, aV, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto az
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kY = m.G5
	W = S
	X = eu
	Y = kY
	Z = el
	goto c
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ex + 1
b1:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	c = m.Env.PyObject_VectorcallMethod(m, k0, b+96, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto aA
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eA
	if eA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	if c != 0 {
		goto b2
	}
	W = S
	X = eB
	Y = e
	Z = 87
	goto c
bZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < en {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = en + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto aB
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	cI = cH
	bo = bZ
	eq = 4
	er = b + 96
	goto b0
b2:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eE + 1
b5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eF
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, k2, b+96, int32(-2147483647), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	ao = 88
	if F == I {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k3 = m.G13
	if eI == k3 {
		goto b6
	}
	k4 = m.G11
	if eI != k4 {
		goto b7
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eJ != 2 {
		bq = eJ
		goto aE
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eL {
		eM = eK
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = eL + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eM = k5
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	cK = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eN <= 1073741823 {
		cN = cK
		eT = bp
		eU = eN
		goto aF
	}
	bs = cK
	bt = bp
aG:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV <= 1073741823 {
		goto b9
	}
	d = bs
	k = bt
	bv = b + 124
q:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = fd
	if ad == fd {
		goto V
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fe {
		goto V
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff
	if ff != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	if ac == fg {
		goto W
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	lk = m.G26
	if k == lk {
		goto aH
	}
	ll = m.G14
	if k == ll {
		goto aH
	}
	lm = m.G5
	if k != lm {
		goto ca
	}
aH:
	ln = m.G26
	fl = base.B2i32(k == ln)
cb:
	if fl == 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fm <= b0 {
		goto aJ
	}
	if b0 <= fm>>1 {
		goto aJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b0 + 1
	lo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(lo+b0<<2))) = k
aI:
	lq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[55])))
	if d == fo {
		goto T
	}
	lr = m.G5
	if d == lr {
		goto cd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = m.G33
	if ls != lt {
		goto ce
	}
	lu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lu != 1 {
		goto aK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = bw & 32
	fp = int32(uint32(bw)>>2) & 7
	if fp == 1 {
		goto cf
	}
	if fp != 2 {
		goto cg
	}
	if cR == 0 {
		goto ch
	}
	if bw&64 != 0 {
		goto ci
	}
	fq = 28
cj:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(d+fq))))
	bx = lv
r:
	if bx == 34 {
		goto T
	}
aK:
	lE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[56])))
	if d == fw {
		goto X
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G33
	if lF != lG {
		goto ck
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lH != 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cS = by & 32
	fx = int32(uint32(by)>>2) & 7
	if fx == 1 {
		goto cl
	}
	if fx != 2 {
		goto cm
	}
	if cS == 0 {
		goto cn
	}
	if by&64 != 0 {
		goto co
	}
	fy = 28
cp:
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(d+fy))))
	bz = lI
t:
	if bz != 92 {
		goto s
	}
X:
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cT = lU
cq:
	ay = *(*int32)(unsafe.Add(a, uint32(cT)))
	if ay == 0 {
		goto cr
	}
	lV = m.G5
	if ay != lV {
		goto cs
	}
cr:
	fE = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if fE != 0 {
		cT = fE
		goto cq
	}
	cU = 0
	aX = cU
	aY = cU
	aZ = cU
ct:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+52))
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+56))
	if fJ == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if fK == 0 {
		goto aL
	}
	lX = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	g = lX
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto cu
	}
	bA = 0
	Fn12327(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12327(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12327(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G19
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn12339(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn12342(m, b1, aX, aZ, aY)
	a = m.M
	K = c
	L = bA
	N = a0
	O = i
	P = j
	Q = f
	R = q
	goto b
aN:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	d = e9
	k = fa
	bv = fc
	goto q
b9:
	e7 = eV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	e8 = b + 124
	if e7 != 0 {
		d = bs
		k = bt
		bv = e8
		goto q
	}
	e9 = bs
	fa = bt
	fb = F
	fc = e8
	goto aN
b7:
	J = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	if J == 0 {
		W = c
		X = I
		Y = e
		Z = ao
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto aO
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	ld = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	aW = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	if aW == cO {
		eY = cO
		goto cw
	}
	bu = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bu != 0 {
		goto cx
	}
	eY = 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	le = Fn12430(m)
	a = m.M
	if le != 0 {
		W = c
		X = cQ
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY
	e1 = m.G1
	if aW != 0 {
		goto cy
	}
	e2 = 29262
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+55352, b+80)
	a = m.M
	W = c
	X = cQ
	Y = e
	Z = ao
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	bs = cN
	bt = eT
	goto aG
cA:
	br = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	eR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eR + 1
cB:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741824 <= eS {
		bs = cM
		bt = br
		goto aG
	}
	cN = cM
	eT = br
	eU = eS
	goto aF
aE:
	if bq < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k6 = m.G1
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+106534, b+48)
	a = m.M
	W = c
	X = I
	Y = e
	Z = ao
	goto c
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eO == 2 {
		goto cA
	}
	bq = eO
	goto aE
cC:
	cL = 0
	if bq < cL {
		W = c
		X = cL
		Y = e
		Z = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	eP = m.G1
	if bq != 0 {
		goto cD
	}
	eQ = 29262
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+55352, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 107070
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn12431(m, li)
	a = m.M
	if e3 <= lj {
		goto cF
	}
	jw = c
	jx = bu
	jy = e
	jz = ao
	jA = e3
	goto aw
cy:
	e2 = 107070
	goto cz
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(e4 <= 1073741823) {
		d = bu
		k = aW
		bv = b + 116
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	e6 = b + 116
	if e5 == 0 {
		e9 = bu
		fa = aW
		fb = J
		fc = e6
		goto aN
	}
	d = bu
	k = aW
	bv = e6
	goto q
u:
	goto bV
ca:
	fj = 0
	fk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if fj <= fk {
		fl = fk
		goto cb
	}
	ci = 90
	cj = fj
	goto u
aJ:
	lp = m.Env.PyList_Append(m, n, k)
	a = m.M
	if lp != -1 {
		goto aI
	}
	K = c
	L = I
	N = 91
	O = i
	P = j
	Q = f
	R = q
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ch + 1
	pA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(pA+ch<<2))) = dO
	i = dP
	j = dQ
	f = dR
	S = dS
	q = dT
	ac = d
	ad = k
	am = e
	goto P
aQ:
	pz = m.Env.PyList_Append(m, n, d)
	a = m.M
	if pz != -1 {
		S = c
		ac = d
		ad = k
		am = e
		goto P
	}
	K = c
	L = I
	N = 102
	O = i
	P = j
	Q = f
	R = q
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jp + 1
	dO = dN
	dP = jl
	dQ = jm
	dR = jn
	dS = jk
	dT = jo
	ch = jq
	goto Y
s:
	if d8|(base.B2i32(l2 == kL)|base.B2i32(l2 == kK)) != 0 {
		iZ = d8
		goto aS
	}
	iX = 0
	iY = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if iX <= iY {
		iZ = iY
		goto aS
	}
	ci = 97
	cj = iX
	goto u
cd:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[56])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn12432(m, lD)
	a = m.M
	if fu <= fv {
		goto cG
	}
	ci = 94
	cj = fu
	goto u
cg:
	if cR == 0 {
		goto cH
	}
	if bw&64 != 0 {
		goto cI
	}
	fs = 28
cJ:
	ft = d + fs
cK:
	lC = *(*int32)(unsafe.Add(a, uint32(ft)))
	bx = lC
	goto r
ch:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(lz))))
	bx = lA
	goto r
cf:
	if cR == 0 {
		goto cL
	}
	if bw&64 != 0 {
		goto cM
	}
	fr = 28
cN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(d+fr))))
	bx = lw
	goto r
ci:
	fq = 20
	goto cj
cL:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx))))
	bx = ly
	goto r
cM:
	fr = 20
	goto cN
cH:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ft = lB
	goto cK
cI:
	fs = 20
	goto cJ
cG:
	if fv != 0 {
		goto T
	}
	goto aK
ck:
	fC = 0
	lQ = m.Env.PyObject_RichCompare(m, d, fw, int32(3))
	a = m.M
	fD = Fn12432(m, lQ)
	a = m.M
	if fC <= fD {
		goto cO
	}
	ci = 96
	cj = fC
	goto u
cm:
	if cS == 0 {
		goto cP
	}
	if by&64 != 0 {
		goto cQ
	}
	fA = 28
cR:
	fB = d + fA
cS:
	lP = *(*int32)(unsafe.Add(a, uint32(fB)))
	bz = lP
	goto t
cn:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	bz = lN
	goto t
cl:
	if cS == 0 {
		goto cT
	}
	if by&64 != 0 {
		goto cU
	}
	fz = 28
cV:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+fz))))
	bz = lJ
	goto t
co:
	fy = 20
	goto cp
cT:
	lK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	bz = lL
	goto t
cU:
	fz = 20
	goto cV
cP:
	lO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fB = lO
	goto cS
cQ:
	fA = 20
	goto cR
cO:
	if fD == 0 {
		goto X
	}
	goto s
cs:
	fF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF + 1
cW:
	cV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fG + 1
cX:
	lW = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	aX = cV
	aY = lW
	aZ = ay
	goto ct
aL:
	if fI == 0 {
		goto cY
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	if lY != 0 {
		lZ = Fn12433(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn12434(m, l0, c)
	a = m.M
	g = l5
	goto aM
Z:
	t = dH
	p = 0
	u = e
	E = dI
	v = d
	w = o
	x = k
	y = l
	z = i
	A = r
	B = f
	C = g
	D = dJ
	goto a
g:
	dH = h
	dI = df
	dJ = bT
	goto Z
aT:
	K = bg
	L = 0
	N = 125
	O = bh
	P = U
	Q = f
	R = g
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iV <= cb {
		goto aU
	}
	if cb <= iV>>1 {
		goto aU
	}
	iW = *(*int32)(unsafe.Add(a, uint32(V)))
	if iW < 1073741824 {
		jk = bk
		dN = V
		jl = bi
		jm = bj
		jn = V
		jo = g
		jp = iW
		jq = cb
		goto aR
	}
	dO = V
	dP = bi
	dQ = bj
	dR = V
	dS = bk
	dT = g
	ch = cb
	goto Y
ab:
	bi = dB
	bj = dC
	V = dE
	bk = dD
	dG = dF
	goto aa
aV:
	dB = bh
	dC = U
	dD = bg
	dE = bS
	dF = b + 116
	goto ab
aW:
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	dB = iQ
	dC = iR
	dD = iS
	dE = iT
	dF = iU
	goto ab
ac:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[57])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[58])))
	m4 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, m3, da, m4)
	a = m.M
	if bJ == gQ {
		goto cZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gS + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	as = bJ
c1:
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m9 = m.G32
	if m8 == m9 {
		goto c2
	}
	bK = as
	gZ = -2147483646
	g0 = cE
	a3 = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	r = Fn12352(m, bK, g0, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if a3 == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto aX
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dc
	if r != 0 {
		goto c4
	}
	t = c
	p = 0
	u = e
	E = 118
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = dc
	goto a
v:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(az)+92))
	c1 = mv
c5:
	aA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aA == 0 {
		goto c6
	}
	mw = m.G5
	if aA != mw {
		goto c7
	}
c6:
	gc = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if gc != 0 {
		c1 = gc
		goto c5
	}
	c2 = 0
	af = c2
	ag = c2
	ah = c2
c8:
	gf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if gh == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi == 0 {
		goto aY
	}
	my = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, l3, g)
	a = m.M
	aq = my
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq != 0 {
		goto c9
	}
	ai = 0
	Fn12327(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn12327(m, ai)
	a = m.M
	Fn12327(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12327(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn12327(m, ai)
	a = m.M
	Fn12327(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G21
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn12339(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn12342(m, az, af, ah, ag)
	a = m.M
	t = c
	p = ai
	u = e
	E = 112
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = 0
	goto a
db:
	ga = 0
	mu = m.Env.PyObject_RichCompare(m, g, fU, int32(3))
	a = m.M
	gb = Fn12432(m, mu)
	a = m.M
	if ga <= gb {
		goto dc
	}
	t = c
	p = 0
	u = e
	E = 110
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = ga
	goto a
h:
	if bF != 117 {
		goto v
	}
	goto ac
dd:
	if cW == 0 {
		goto de
	}
	if bB&64 != 0 {
		goto df
	}
	f8 = 28
dg:
	f9 = g + f8
dh:
	mt = *(*int32)(unsafe.Add(a, uint32(f9)))
	bF = mt
	goto h
di:
	mq = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(mq))))
	bF = mr
	goto h
dj:
	if cW == 0 {
		goto dk
	}
	if bB&64 != 0 {
		goto dl
	}
	f7 = 28
dm:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(g+f7))))
	bF = mn
	goto h
cv:
	cX = m.G1
	Fn12340(m, cX+58005, 105, cX+2383)
	a = m.M
	Fn12341(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[51])))
	ap = Fn12344(m, mh)
	a = m.M
	if ap == 0 {
		a0 = bC
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mj = m.G32
	if mi == mj {
		goto dn
	}
	bD = ap
	c0 = 0
	f1 = bW
	f2 = -2147483645
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn12352(m, bD, f1, f2)
	a = m.M
	Fn12327(m, c0)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a0:
	if bE == 0 {
		a0 = bC
		goto f
	}
	mm = m.G5
	Fn12427(m, bE, mm)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f5 {
		a0 = bC
		goto f
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f6
	if f6 != 0 {
		a0 = bC
		goto f
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a0 = bC
	goto f
cu:
	if q == 0 {
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fL {
		goto ae
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fM
	if fM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fN
	if aX == fN {
		goto af
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fO {
		goto af
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fP
	if fP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aZ == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ag
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	if aY == 0 {
		goto ah
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fS {
		goto ah
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fT
	if fT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ah:
	mb = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[59])))
	if g == fU {
		goto ac
	}
	mc = m.G5
	if g == mc {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(g)+4))
	me = m.G33
	if md != me {
		goto db
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mf != 1 {
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cW = bB & 32
	fV = int32(uint32(bB)>>2) & 7
	if fV == 1 {
		goto dj
	}
	if fV != 2 {
		goto dd
	}
	if cW == 0 {
		goto di
	}
	if bB&64 != 0 {
		goto dp
	}
	fW = 28
dq:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(g+fW))))
	bF = mg
	goto h
dp:
	fW = 20
	goto dq
dn:
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fX {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fX + 1
dr:
	fY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fY + 1
ds:
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	bD = cY
	c0 = cZ
	f1 = b + 96
	f2 = 4
	goto do
dk:
	mo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(mo))))
	bF = mp
	goto h
dl:
	f7 = 20
	goto dm
de:
	ms = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f9 = ms
	goto dh
df:
	f8 = 20
	goto dg
dc:
	if gb == 0 {
		goto ac
	}
	goto v
c7:
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd + 1
dt:
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ge + 1
du:
	mx = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	af = c3
	ag = mx
	ah = aA
	goto c8
aY:
	if gg == 0 {
		goto dv
	}
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if mz != 0 {
		mA = Fn12433(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn12434(m, l3, g)
	a = m.M
	aq = mB
	goto aZ
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		dB = i
		dC = j
		dD = bI
		dE = aq
		dF = b + 124
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gO
	gP = b + 124
	if gO == 0 {
		iP = c
		iQ = i
		iR = j
		iS = bI
		iT = aq
		iU = gP
		goto aW
	}
	bi = i
	bj = j
	V = aq
	bk = bI
	dG = gP
	goto aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		bI = aB
		goto ai
	}
	K = c
	L = I
	N = 116
	O = i
	P = j
	Q = aq
	R = g
	goto b
dw:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gJ != 0 {
		goto dx
	}
	gM = gL
dy:
	m2 = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	aB = m2
	goto i
dz:
	mZ = m.G25
	if gt != mZ {
		goto dA
	}
	pY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m0 = m.Env.PyFloat_FromDouble(m, base.F64_add(pY, float64(1)))
	a = m.M
	aB = m0
	goto i
dB:
	gJ = c4 & 2
	gK = int32(uint32(c4) >> 3)
	if gK == 1 {
		goto dw
	}
	if gK != 2 {
		goto dC
	}
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kb = pF<<30 | pG
	if gJ != 0 {
		goto dD
	}
	kc = kb
dE:
	mU = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aB = mU
	goto i
da:
	c5 = m.G1
	Fn12340(m, c5+58005, 112, c5+2383)
	a = m.M
	Fn12341(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[60])))
	gv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gv {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gv + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	c6 = 0
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[61])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn12327(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn12342(m, az, af, ah, ag)
	a = m.M
	t = c
	p = 0
	u = e
	E = gw
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = c6
	goto a
c9:
	if f == 0 {
		goto aj
	}
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl
	if af == gl {
		goto ak
	}
	gm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	if ah == 0 {
		goto al
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if ag == 0 {
		goto am
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gr {
		goto am
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gs
	if gs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mG = m.G27
	mH = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[49])))
	if gt != mG {
		goto dz
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if c4&1 == 0 {
		goto dB
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gu {
		bI = a1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu + 1
	bI = a1
	goto ai
dG:
	gx = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mK = m.G33
	if gx == mK {
		goto dH
	}
	mL = m.G5
	if a2 != mL {
		gy = m.G1
		mM = *(*int32)(unsafe.Add(a, uint32(gx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G16
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+29027, b+16)
		a = m.M
		Fn12342(m, az, af, ah, ag)
		a = m.M
		t = c
		p = a2
		u = e
		E = gw
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = g
		D = c6
		goto a
	}
dH:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[51])))
	ar = Fn12344(m, mR)
	a = m.M
	if ar == 0 {
		goto dI
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mT = m.G32
	if mS == mT {
		goto dJ
	}
	bG = ar
	c9 = 0
	gD = bW
	gE = -2147483645
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	bH = Fn12352(m, bG, gD, gE)
	a = m.M
	Fn12327(m, c9)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a2:
	if bH != 0 {
		goto dL
	}
dI:
	b4 = 0
an:
	Fn12342(m, az, af, ah, ag)
	a = m.M
	t = c
	p = b4
	u = e
	E = 115
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = g
	D = a2
	goto a
dL:
	b3 = 0
	Fn12427(m, bH, b3)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		b4 = b3
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		b4 = b3
		goto an
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	b4 = b3
	goto an
dJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gz + 1
dM:
	gA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gA + 1
dN:
	gB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gB {
		goto a3
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC
	if gC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	bG = c7
	c9 = c8
	gD = b + 96
	gE = 4
	goto dK
dC:
	mV = m.G27
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+48))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	aB = mY
	goto i
dD:
	kc = 0 - kb
	goto dE
dA:
	m1 = m.Env.PyNumber_InPlaceAdd(m, c, a1)
	a = m.M
	aB = m1
	goto i
dx:
	gM = 0 - gL
	goto dy
cZ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a4
	}
	m5 = m.G20
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, gT, m6)
	a = m.M
	if m7 != 0 {
		goto dO
	}
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	K = c
	L = gU
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
a4:
	db = Fn12362(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	if db != 0 {
		as = db
		goto c1
	}
	K = c
	L = I
	N = 118
	O = i
	P = j
	Q = f
	R = g
	goto b
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
c2:
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gV + 1
dP:
	gW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gW {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gW + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto a5
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	bK = b6
	gZ = 3
	g0 = b + 96
	a3 = b5
	goto c3
c4:
	if j == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G27
	nb = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[62])))
	if g7 != na {
		goto dR
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dd&1 == 0 {
		goto dS
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g8 {
		h = a4
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g8 + 1
	h = a4
a6:
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto a7
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	if he != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	df = 120
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[63])))
	hf = Fn12435(m, nm, r)
	a = m.M
	if hf < de {
		bT = de
		goto g
	}
	if hf == 0 {
		goto ap
	}
	aD = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[64])))
	hg = Fn12436(m, r, no)
	a = m.M
	if hg < aD {
		bT = aD
		goto g
	}
	if hg == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	np = m.G27
	nq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[65])))
	if hh != np {
		goto dT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg&1 == 0 {
		goto dU
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hi {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	bL = a5
dW:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hn)+56))
	if dh == 0 {
		goto a8
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if nA == 0 {
		goto a8
	}
	nB = m.G5
	bM = m.Env.PySlice_New(m, h, bL, nB)
	a = m.M
	if bM == 0 {
		goto a9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	T = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, bM)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if T == 0 {
		bT = aD
		goto g
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[66])))
	nE = m.G5
	if bN != nE {
		goto dX
	}
	nF = m.G5
	if T != nF {
		goto w
	}
	bO = 1
x:
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hx
	if bO == hx {
		goto ap
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hy
	hz = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[57])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[58])))
	nV = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dk, nV)
	a = m.M
	if bP == hy {
		goto dY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hA {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	aF = bP
d0:
	hD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = m.G27
	n0 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[49])))
	if hD != nZ {
		goto d1
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm&1 == 0 {
		goto d2
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hE {
		a8 = a6
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE + 1
	a8 = a6
bd:
	oa = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ob = m.G32
	if oa == ob {
		goto d3
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	od = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aG = oc
	b7 = cE
	at = od
	b8 = -2147483646
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	G = Fn12352(m, aG, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if at == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
be:
	hR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	if G == dp {
		dA = dp
		goto as
	}
	if i == 0 {
		goto at
	}
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq
	hV = 122
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[67])))
	hW = Fn12435(m, of, G)
	a = m.M
	if hW < dq {
		be = hV
		bf = dq
		goto d
	}
	if hW == 0 {
		goto bg
	}
	au = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[68])))
	hX = Fn12436(m, G, oh)
	a = m.M
	if hX < au {
		be = hV
		bf = au
		goto d
	}
	if hX == 0 {
		goto bg
	}
	hY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oi = m.G27
	oj = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[63])))
	if hY != oi {
		goto d4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dr&1 == 0 {
		goto d5
	}
	ok = m.Env.PyLong_FromLong(m, int32(-55296))
	a = m.M
	s = ok
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	bQ = 123
	if s == 0 {
		be = bQ
		bf = au
		goto d
	}
	ou = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G27
	ow = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[69])))
	if ou != ov {
		goto au
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ds&1 == 0 {
		goto d6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		h6 = dt
		goto d7
	}
	h5 = dt + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	h6 = h5
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	ia = s
	du = h6
d8:
	if 1073741823 < du {
		goto bh
	}
	ib = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bh:
	ic = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oF = m.G27
	oG = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[67])))
	if ic != oF {
		goto d9
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if dv&1 == 0 {
		goto ea
	}
	oH = m.Env.PyLong_FromLong(m, int32(-56320))
	a = m.M
	av = oH
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	if av == 0 {
		be = bQ
		bf = au
		goto d
	}
	H = Fn12345(m, ia, av)
	a = m.M
	if H == 0 {
		be = bQ
		bf = au
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ij = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ij {
		goto bi
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ik
	if ik != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	il = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bj:
	in = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oR = m.G27
	oS = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[70])))
	if in != oR {
		goto eb
	}
	dy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dy&1 == 0 {
		goto ec
	}
	io = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < io {
		b9 = bc
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = io + 1
	b9 = bc
bk:
	it = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bl:
	iv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iv {
		goto bm
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iw
	if iw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o2 = m.G27
	o3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[71])))
	if ix != o2 {
		goto ed
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dz&1 == 0 {
		goto ee
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = iy + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	iD = bd
eg:
	iE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iE {
		goto bn
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iF
	if iF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	U = b9
	bg = iD
	bh = G
bo:
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+87)))
	if pe&1 == 0 {
		goto eh
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 15 < uint32(iL) {
		goto ei
	}
	pf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ca = pf * (1 - iL&3)
bp:
	if ca != -1 {
		goto ej
	}
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi != 0 {
		goto aT
	}
ej:
	bS = m.Env.PyUnicode_FromOrdinal(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	if bS == 0 {
		goto aT
	}
	if f == 0 {
		goto aV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iM {
		goto aV
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iN
	iO = b + 116
	if iN != 0 {
		bi = bh
		bj = U
		V = bS
		bk = bg
		dG = iO
		goto aa
	}
	iP = f
	iQ = bh
	iR = U
	iS = bg
	iT = bS
	iU = iO
	goto aW
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		h = aC
		goto a6
	}
	dH = c
	dI = 119
	dJ = dc
	goto Z
ek:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g9 != 0 {
		goto el
	}
	hc = hb
em:
	nk = m.Env.PyLong_FromLong(m, hc+5)
	a = m.M
	aC = nk
	goto l
dR:
	nh = m.G25
	if g7 != nh {
		goto en
	}
	pZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ni = m.Env.PyFloat_FromDouble(m, base.F64_add(pZ, float64(5)))
	a = m.M
	aC = ni
	goto l
dS:
	g9 = dd & 2
	ha = int32(uint32(dd) >> 3)
	if ha == 1 {
		goto ek
	}
	if ha != 2 {
		goto eo
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kd = pH<<30 | pI
	if g9 != 0 {
		goto ep
	}
	ke = kd
eq:
	nc = m.Env.PyLong_FromLongLong(m, ke+5)
	a = m.M
	aC = nc
	goto l
eo:
	nd = m.G27
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+48))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.T0[nf].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	aC = ng
	goto l
ep:
	ke = 0 - kd
	goto eq
en:
	nj = m.Env.PyNumber_InPlaceAdd(m, c, a4)
	a = m.M
	aC = nj
	goto l
el:
	hc = 0 - hb
	goto em
ap:
	U = r
	bg = h
	bh = i
	goto bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		bT = aD
		goto g
	}
	bL = aE
	goto dW
er:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hj != 0 {
		goto es
	}
	hm = hl
et:
	nz = m.Env.PyLong_FromLong(m, hm+2)
	a = m.M
	aE = nz
	goto m
dT:
	nw = m.G25
	if hh != nw {
		goto eu
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	nx = m.Env.PyFloat_FromDouble(m, base.F64_add(p0, float64(2)))
	a = m.M
	aE = nx
	goto m
dU:
	hj = dg & 2
	hk = int32(uint32(dg) >> 3)
	if hk == 1 {
		goto er
	}
	if hk != 2 {
		goto ev
	}
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kf = pJ<<30 | pK
	if hj != 0 {
		goto ew
	}
	kg = kf
ex:
	nr = m.Env.PyLong_FromLongLong(m, kg+2)
	a = m.M
	aE = nr
	goto m
ev:
	ns = m.G27
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+48))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, h, a5)
	a = m.M
	aE = nv
	goto m
ew:
	kg = 0 - kf
	goto ex
eu:
	ny = m.Env.PyNumber_Add(m, h, a5)
	a = m.M
	aE = ny
	goto m
es:
	hm = 0 - hl
	goto et
bq:
	K = h
	L = iJ
	N = iK
	O = i
	P = r
	Q = f
	R = g
	goto b
ey:
	nT = m.Env.PyUnicode_Equal(m, T, bN)
	a = m.M
	bO = base.B2i32(nT != 0)
	goto x
w:
	aj = m.Env.PyObject_RichCompare(m, T, bN, int32(2))
	a = m.M
	if aj == 0 {
		bT = aD
		goto g
	}
	nO = m.G26
	if aj == nO {
		goto br
	}
	nP = m.G14
	if aj == nP {
		goto br
	}
	nQ = m.G5
	if aj != nQ {
		goto ez
	}
br:
	nR = m.G26
	dj = base.B2i32(aj == nR)
eA:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bs
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	if 0 <= dj {
		bO = dj
		goto x
	}
	K = h
	L = 0
	N = df
	O = i
	P = r
	Q = f
	R = g
	goto b
dX:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nL = m.G25
	if di == nL {
		goto w
	}
	nM = m.G27
	if di != nM {
		goto eB
	}
	if T != bN {
		goto w
	}
	bO = 1
	goto x
a9:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	iJ = hs
	iK = df
	goto bq
a8:
	nG = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nG
	nH = m.G1
	nI = m.G16
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, nH+71406, b)
	a = m.M
	goto a9
eB:
	nN = m.G33
	if di != nN {
		goto w
	}
	if T != bN {
		goto ey
	}
	bO = 1
	goto x
ez:
	nS = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	dj = nS
	goto eA
as:
	dH = h
	dI = 121
	dJ = dA
	goto Z
dY:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto bt
	}
	nW = m.G20
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hB, nX)
	a = m.M
	if nY != 0 {
		goto eC
	}
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hC
	iJ = hC
	iK = 121
	goto bq
bt:
	dl = Fn12362(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if dl == 0 {
		dA = aD
		goto as
	}
	aF = dl
	goto d0
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
n:
	if a7 == 0 {
		dA = aD
		goto as
	}
	a8 = a7
	goto bd
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hF != 0 {
		goto eE
	}
	hI = hH
eF:
	n9 = m.Env.PyLong_FromLong(m, hI+1)
	a = m.M
	a7 = n9
	goto n
d1:
	n6 = m.G25
	if hD != n6 {
		goto eG
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(p1, float64(1)))
	a = m.M
	a7 = n7
	goto n
d2:
	hF = dm & 2
	hG = int32(uint32(dm) >> 3)
	if hG == 1 {
		goto eD
	}
	if hG != 2 {
		goto eH
	}
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kh = pL<<30 | pM
	if hF != 0 {
		goto eI
	}
	ki = kh
eJ:
	n1 = m.Env.PyLong_FromLongLong(m, ki+1)
	a = m.M
	a7 = n1
	goto n
eH:
	n2 = m.G27
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, h, a6)
	a = m.M
	a7 = n5
	goto n
eI:
	ki = 0 - kh
	goto eJ
eG:
	n8 = m.Env.PyNumber_Add(m, h, a6)
	a = m.M
	a7 = n8
	goto n
eE:
	hI = 0 - hH
	goto eF
d3:
	a9 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ + 1
eK:
	hK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hK {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hK + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	dn = 3
	do = b + 96
	hL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hL {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hM
	if hM != 0 {
		aG = ba
		b7 = do
		at = a9
		b8 = dn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aG = ba
	b7 = do
	at = a9
	b8 = dn
	goto aq
bu:
	t = h
	p = iG
	u = e
	E = iH
	v = d
	w = o
	x = k
	y = l
	z = G
	A = r
	B = f
	C = g
	D = iI
	goto a
d:
	iG = 0
	iH = be
	iI = bf
	goto bu
bg:
	U = r
	bg = h
	bh = G
	goto bo
eM:
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h0 != 0 {
		goto eN
	}
	h3 = h2
eO:
	ot = m.Env.PyLong_FromLong(m, h3+-55296)
	a = m.M
	s = ot
	goto j
d4:
	oq = m.G25
	if hY != oq {
		goto eP
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	or = m.Env.PyFloat_FromDouble(m, base.F64_add(p2, float64(-55296)))
	a = m.M
	s = or
	goto j
d5:
	h0 = dr & 2
	h1 = int32(uint32(dr) >> 3)
	if h1 == 1 {
		goto eM
	}
	if h1 != 2 {
		goto eQ
	}
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	kj = pN<<30 | pO
	if h0 != 0 {
		goto eR
	}
	kk = kj
eS:
	ol = m.Env.PyLong_FromLongLong(m, kk+-55296)
	a = m.M
	s = ol
	goto j
eQ:
	om = m.G27
	on = *(*int32)(unsafe.Add(a, uint32(om)+48))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+4))
	op = m.T0[oo].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	s = op
	goto j
eR:
	kk = 0 - kj
	goto eS
eP:
	os = m.Env.PyNumber_Subtract(m, r, hZ)
	a = m.M
	s = os
	goto j
eN:
	h3 = 0 - h2
	goto eO
y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	if bb == 0 {
		be = bQ
		bf = au
		goto d
	}
	oE = *(*int32)(unsafe.Add(a, uint32(s)))
	ia = bb
	du = oE
	goto d8
eT:
	oD = m.Env.PyLong_FromLong(m, bR<<10)
	a = m.M
	bb = oD
	goto y
au:
	oC = m.Env.PyNumber_Lshift(m, s, h4)
	a = m.M
	bb = oC
	goto y
d6:
	h7 = ds & 2
	h8 = int32(uint32(ds) >> 3)
	if h8 == 1 {
		goto eU
	}
	if h8 != 2 {
		goto eV
	}
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	kl = pP<<30 | pQ
	if h7 != 0 {
		goto eW
	}
	km = kl
eX:
	dY = km
eY:
	if uint64(dY+-9007199254740992) < 18428729675200069632 {
		goto au
	}
	oB = m.Env.PyLong_FromLongLong(m, dY<<10)
	a = m.M
	bb = oB
	goto y
eZ:
	if uint32(bR) < 2097152 {
		goto eT
	}
	dY = base.I64_extend_i32_u(bR)
	goto eY
eV:
	ox = m.G27
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+44))
	oA = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, s, h4)
	a = m.M
	bb = oA
	goto y
eU:
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h7 != 0 {
		goto e0
	}
	bR = h9
e1:
	if 0 <= bR {
		goto eZ
	}
	goto au
eW:
	km = 0 - kl
	goto eX
e0:
	bR = 0 - h9
	goto e1
e2:
	ih = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ie != 0 {
		goto e3
	}
	ii = ih
e4:
	oQ = m.Env.PyLong_FromLong(m, ii+-56320)
	a = m.M
	av = oQ
	goto k
d9:
	oN = m.G25
	if ic != oN {
		goto e5
	}
	p3 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(p3, float64(-56320)))
	a = m.M
	av = oO
	goto k
ea:
	ie = dv & 2
	ig = int32(uint32(dv) >> 3)
	if ig == 1 {
		goto e2
	}
	if ig != 2 {
		goto e6
	}
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	kn = pR<<30 | pS
	if ie != 0 {
		goto e7
	}
	ko = kn
e8:
	oI = m.Env.PyLong_FromLongLong(m, ko+-56320)
	a = m.M
	av = oI
	goto k
e6:
	oJ = m.G27
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, G, id)
	a = m.M
	av = oM
	goto k
e7:
	ko = 0 - kn
	goto e8
e5:
	oP = m.Env.PyNumber_Subtract(m, G, id)
	a = m.M
	av = oP
	goto k
e3:
	ii = 0 - ih
	goto e4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	if aH != 0 {
		b9 = aH
		goto bk
	}
	iG = H
	iH = bQ
	iI = au
	goto bu
e9:
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ip != 0 {
		goto fa
	}
	is = ir
fb:
	o1 = m.Env.PyLong_FromLong(m, is+65536)
	a = m.M
	aH = o1
	goto o
eb:
	oY = m.G25
	if in != oY {
		goto fc
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(H)+8))
	oZ = m.Env.PyFloat_FromDouble(m, base.F64_add(p4, float64(65536)))
	a = m.M
	aH = oZ
	goto o
ec:
	ip = dy & 2
	iq = int32(uint32(dy) >> 3)
	if iq == 1 {
		goto e9
	}
	if iq != 2 {
		goto fd
	}
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pU = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kp = pT<<30 | pU
	if ip != 0 {
		goto fe
	}
	kq = kp
ff:
	oT = m.Env.PyLong_FromLongLong(m, kq+65536)
	a = m.M
	aH = oT
	goto o
fd:
	oU = m.G27
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+48))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, bc, H)
	a = m.M
	aH = oX
	goto o
fe:
	kq = 0 - kp
	goto ff
fc:
	o0 = m.Env.PyNumber_Add(m, bc, H)
	a = m.M
	aH = o0
	goto o
fa:
	is = 0 - ir
	goto fb
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	if aI != 0 {
		iD = aI
		goto eg
	}
	t = h
	p = 0
	u = e
	E = 124
	v = d
	w = o
	x = k
	y = l
	z = G
	A = b9
	B = f
	C = g
	D = au
	goto a
fg:
	iB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if iz != 0 {
		goto fh
	}
	iC = iB
fi:
	pc = m.Env.PyLong_FromLong(m, iC+6)
	a = m.M
	aI = pc
	goto p
ed:
	o9 = m.G25
	if ix != o9 {
		goto fj
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	pa = m.Env.PyFloat_FromDouble(m, base.F64_add(p5, float64(6)))
	a = m.M
	aI = pa
	goto p
ee:
	iz = dz & 2
	iA = int32(uint32(dz) >> 3)
	if iA == 1 {
		goto fg
	}
	if iA != 2 {
		goto fk
	}
	pV = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	pW = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	kr = pV<<30 | pW
	if iz != 0 {
		goto fl
	}
	ks = kr
fm:
	o4 = m.Env.PyLong_FromLongLong(m, ks+6)
	a = m.M
	aI = o4
	goto p
fk:
	o5 = m.G27
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+48))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	aI = o8
	goto p
fl:
	ks = 0 - kr
	goto fm
fj:
	pb = m.Env.PyNumber_InPlaceAdd(m, h, bd)
	a = m.M
	aI = pb
	goto p
fh:
	iC = 0 - iB
	goto fi
eh:
	ph = Fn12437(m, U)
	a = m.M
	ca = ph
	goto bp
ei:
	pg = m.Env.PyLong_AsLong(m, U)
	a = m.M
	ca = pg
	goto bp
aU:
	pj = m.Env.PyList_Append(m, n, V)
	a = m.M
	if pj != -1 {
		i = bi
		j = bj
		f = V
		S = bk
		q = g
		ac = d
		ad = k
		am = e
		goto P
	}
	K = bk
	L = I
	N = 126
	O = bi
	P = bj
	Q = V
	R = g
	goto b
aS:
	if iZ == 0 {
		goto fn
	}
	pk = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[72])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < i0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = i0 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[61])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn12327(m, cc)
	a = m.M
	i1 = 99
	if ak == cd {
		dV = cd
		dW = i1
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	pn = m.G33
	if i2 == pn {
		goto bv
	}
	po = m.G5
	if ak == po {
		goto bv
	}
	i3 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G16
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+29027, b+32)
	a = m.M
	K = c
	L = cd
	N = i1
	O = i
	P = j
	Q = f
	R = q
	goto b
fn:
	ji = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ji <= cg {
		goto aQ
	}
	if cg <= ji>>1 {
		goto aQ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= jj {
		dO = d
		dP = i
		dQ = j
		dR = f
		dS = c
		dT = q
		ch = cg
		goto Y
	}
	jk = c
	dN = d
	jl = i
	jm = j
	jn = f
	jo = q
	jp = jj
	jq = cg
	goto aR
bv:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[51])))
	al = Fn12344(m, pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	ce = 100
	if al == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[49])))
	bl = Fn12438(m, c, pw, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	if bl == 0 {
		t = c
		p = dK
		u = e
		E = ce
		v = d
		w = o
		x = k
		y = l
		z = i
		A = j
		B = f
		C = q
		D = ak
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(al)+4))
	py = m.G32
	if px == py {
		goto fp
	}
	dM = 0
	i8 = bW
	bU = al
	i9 = -2147483645
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	bm = Fn12352(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn12327(m, dM)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ja {
		goto bw
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jb
	if jb != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jd {
		goto bx
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = je
	if je != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bm != 0 {
		goto fr
	}
	t = c
	p = jc
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
fp:
	cf = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < i4 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = i4 + 1
fs:
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < i5 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = i5 + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	i6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i6 {
		goto by
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i7
	if i7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
by:
	dM = dL
	i8 = b + 96
	bU = cf
	i9 = 4
	goto fq
fr:
	jf = 0
	Fn12427(m, bm, jf)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = c
	p = jf
	u = e
	E = ce
	v = d
	w = o
	x = k
	y = l
	z = i
	A = j
	B = f
	C = q
	D = ak
	goto a
}
func Fn12526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cD, kH, b, d, cE, al, aS, kI, cF, P, kJ, d8, cG, d9, cH, ea int32
	var kK, Q, R, S, eb, ec, ed, ee, kL, kM, kN, kO, c, bO, kP, kQ int32
	var kR, ef, eg, eh, ei, ej, ek, el, kS, em, kT, kU, kV, kW, aT, cI int32
	var en, eo, kX, ep, eq, kY, kZ, aU, k0, er, es, et, k1, k2, k3, k4 int32
	var k5, eu, k6, ev, k7, aV, ew, k8, ex, ey, bP, ez, k9, la, lb, eA int32
	var lc, z, eB, ld, le, am, cJ, eC, eD, eE, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, eF, eG, ly int32
	var an, T, lz, eH, lA, lB, lC, lD, lE, bQ, bR, eI, eJ, eK, eL, ao int32
	var eM, aW, eN, lF, cK, eO, eP, eQ, eR, eS, eT, bS, lG, eU, lH, lI int32
	var lJ, aX, cL, eV, eW, lK, eX, lL, lM, lN, lO, lP, eY, lQ, eZ, lR int32
	var aY, e0, lS, e1, e2, bT, e3, lT, lU, lV, e4, lW, p, e5, lX, lY int32
	var ap, cM, e6, e7, e8, lZ, l3, l4, l5, l6, l7, l8, l9, e9, fa, ma int32
	var U, fb, cN, A, fc, fd, mb, fe, mc, md, me, cO, cP, ff, mf, fg int32
	var mg, mh, mi, mj, fh, mk, ml, mm, mn, fi, mo, mp, mq, mr, fj, ms int32
	var mt, mu, mv, mw, bU, cQ, fk, fl, fm, fn, fo, aq, fp, aZ, mx, my int32
	var mz, cR, fq, fr, fs, ft, fu, fv, cS, mA, fw, mB, mC, mD, a0, cT int32
	var fx, fy, mE, fz, mF, mG, mH, mI, mJ, fA, mK, fB, mL, a1, fC, mM int32
	var fD, bV, fE, mN, mO, mP, fF, mQ, u, fG, mR, mS, ar, cU, fH, fI int32
	var fJ, mT, mU, mV, mW, mX, mY, mZ, m0, fK, fL, m1, V, fM, K, bW int32
	var fN, fO, m2, fP, m3, m4, m5, fQ, m6, fR, m7, m8, m9, na, nb, cV int32
	var cW, fS, fT, fU, fV, fW, as, fX, a2, nc, nd, cX, fY, fZ, f0, f1 int32
	var cY, f2, f3, f4, f5, ne, f6, nf, ng, nh, a3, cZ, f7, f8, ni, f9 int32
	var nj, nk, nl, nm, nn, ga, no, gb, np, a4, gc, gd, nq, ge, gf, nr int32
	var gg, ns, nt, a5, c0, c1, at, gh, gi, c2, nu, nv, gj, gk, gl, gm int32
	var c3, nw, nx, c4, a6, ny, gn, nz, nA, nB, gp, nC, gq, nD, nE, nF int32
	var a7, c5, gr, gs, nG, gt, nH, nI, nJ, nK, nL, gu, nM, gv, nN, a8 int32
	var gw, gx, nO, gy, gz, nP, gA, nQ, nR, a9, c6, c7, au, gB, gC, c8 int32
	var nS, nT, gD, gE, gF, gG, c9, nU, nV, da, ba, nW, gH, nX, nY, nZ int32
	var gI, n0, gJ, n1, n2, n3, bb, db, gK, gL, n4, gM, n5, n6, n7, n8 int32
	var n9, gN, oa, gO, ob, bc, gP, gQ, oc, gR, gS, od, oe, of, og, bd int32
	var dc, dd, av, gT, gU, de, oh, oi, gV, gW, gX, gY, df, oj, ok, dg int32
	var be, ol, gZ, om, on, bX, g0, oo, op, oq, g1, or, B, os, ot, bY int32
	var dh, g2, g3, g4, g5, g6, bf, di, g7, g, g8, g9, ha, ou, hb, W int32
	var ov, ow, l, L, hc, ox, oy, hd, he, bg, hf, oz, dj, bZ, hg, oA int32
	var hh, dk, hi, hj, bh, oB, oC, oD, oE, dl, hk, hl, oF, oG, oH, bi int32
	var hm, b0, hn, dm, ho, hp, hq, dn, hr, bj, bk, bl, hs, o, ht, hu int32
	var do, oI, b1, bm, oJ, oK, aw, oL, bn, hv, oM, oN, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, bo, n, h, C, ax, oO, oP, oQ, hG, oR int32
	var hH, hI, oS, hJ, oT, oU, oV, oW, bp, dp, hK, hL, oX, hM, oY, oZ int32
	var o0, o1, o2, hN, o3, hO, o4, bq, hP, hQ, o5, hR, o6, o7, o8, o9 int32
	var hS, pa, pb, ay, pc, dq, dr, az, pd, hT, hU, D, pe, pf, hV, pg int32
	var hW, hX, hY, b2, hZ, ph, pi, pj, pk, h0, pl, N, pm, pn, aA, br int32
	var h1, h2, ds, dt, h3, h4, bs, X, b3, b4, po, pp, du, h5, h6, pq int32
	var dv, b5, pr, ps, pt, dw, bt, pu, h7, pv, pw, h8, px, h9, py, ia int32
	var pz, pA, pB, bu, dx, ib, ic, pC, id, pD, pE, pF, pG, pH, ie, pI int32
	var ig, pJ, bv, ih, ii, pK, ij, pL, pM, pN, ik, pO, il, pP, pQ, aB int32
	var pR, dy, dz, pS, aC, im, in, dA, pT, pU, io, pV, ip, iq, ir, b6 int32
	var is, pW, pX, pY, pZ, it, p0, E, p1, p2, aD, aE, iu, iv, dB, dC int32
	var iw, ix, bw, Y, b7, b8, p3, p4, b9, iy, iz, bx, p5, dD, p6, p7 int32
	var dE, p8, by, p9, iA, qa, qb, iB, qc, iC, qd, qe, qf, bz, dF, iD int32
	var iE, qg, iF, qh, qi, qj, qk, ql, iG, qm, iH, qn, bA, iI, iJ, qo int32
	var iK, qp, iL, qq, qr, aF, qs, dG, dH, aG, qt, iM, iN, F, qu, qv int32
	var iO, qw, iP, iQ, iR, ca, iS, qx, qy, qz, qA, dI, qB, qC, aH, qD int32
	var iT, iU, iV, iW, qE, iX, qF, O, qG, qH, aI, bB, iY, iZ, dJ, dK int32
	var i0, i1, bC, Z, cb, cc, qI, qJ, dL, i2, i3, qK, dM, cd, qL, qM int32
	var qN, dN, bD, qO, i4, qP, i, j, k, dO, dP, dQ, i5, qQ, qR, qS int32
	var qT, i6, i7, i8, ce, i9, qU, qV, qW, ja, jb, qX, v, qY, jc, jd int32
	var cf, je, qZ, q0, q1, jf, q2, G, q3, q4, cg, dR, jg, jh, ji, jj int32
	var jk, dS, jl, bE, jm, jn, jo, jp, jq, jr, js, jt, q5, dT, ju, q6 int32
	var q7, bF, jv, dU, dV, jw, jx, q8, q9, ra, rb, jy, jz, jA, jB, rc int32
	var dW, jC, rd, re, bG, rf, aJ, dX, jD, jE, jF, dY, jG, jH, rg, rh int32
	var bH, bI, jI, jJ, dZ, d0, jK, jL, ch, bJ, aa, ci, jM, jN, jO, jP int32
	var jQ, jR, jS, bK, bL, ri, rj, d1, bM, jT, jU, d2, d3, jV, jW, aK int32
	var aL, aM, aN, d4, d5, cj, jX, jY, d6, rk, rl, rm, rn, ro, q, r int32
	var s, t, jZ, j0, j1, j2, j3, ck, e, f, w, x, y, cl, cm, cn int32
	var co, bN, ab, ac, ad, ae, H, I, af, J, aO, cp, j4, j5, cq, j6 int32
	var j7, cr, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, aP, aQ, aR, cs int32
	var ct, cu, cv, d7, ki, kj, kk, kl, km, kn, ko, cw, cx, cy, cz, cA int32
	var cB, kp, kq, cC, ag, ah, ai, aj, ak, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA int32
	var rp, rq, kB, kC, rr, rs, kD, kE, rt, ru, rv, kF, kG int64
	var rw, rx, ry float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lb, lC, lV, me, mi, mm, mq, mu, mP, m5, m9, oq, oE, oH, pj, pY
	_, _, _, _ = qz, qW, q1, ro
	cD = 0
	kH = m.G0
	b = kH - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cD
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cE = b + 320 | 4
	al = b + 324
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cF = kI
bn:
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	if P == 0 {
		goto bo
	}
	kJ = m.G5
	if P != kJ {
		goto bp
	}
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if d8 != 0 {
		cF = d8
		goto bn
	}
	cG = 0
	Q = cG
	R = cG
	S = cG
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ao
	}
	kL = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = kL
ap:
	if c != 0 {
		goto br
	}
	bO = 0
	Fn12453(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G19
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn12462(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn12465(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 31
a:
	w = 0
	x = e
	y = f
d:
	cl = 0
	cm = w
	cn = x
	co = y
D:
	bN = 0
	ab = bN
	ac = bN
	ad = bN
	ae = bN
	H = cl
	I = cm
	af = bN
	J = cn
	aO = co
g:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cp == 0 {
		goto E
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j4 {
		goto E
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j5
	if j5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
E:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cq == 0 {
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j6 {
		goto F
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j7
	if j7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cr == 0 {
		goto G
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		goto G
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	ka = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ka {
		goto H
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kb
	if kb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto I
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if J == 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto J
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	kg = m.G1
	Fn12463(m, kg+73708, aO, kg+2304)
	a = m.M
	kh = 0
	if c != 0 {
		cw = kh
		cx = ab
		cy = ac
		cz = ad
		cA = ae
		cB = af
		goto aq
	}
	cC = kh
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
K:
	if ak == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ai == 0 {
		goto M
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kt {
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ku
	if ku != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ag == 0 {
		goto N
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kv {
		goto N
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kw
	if kw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kx {
		goto O
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ky
	if ky != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if aj == 0 {
		goto P
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kz {
		goto P
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kA
	if kA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	m.G0 = b + 368
	return cC
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9 + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ea + 1
bu:
	kK = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	R = cH
	S = kK
	goto bq
ao:
	if ec == 0 {
		goto bv
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if kM != 0 {
		kN = Fn12527(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn12528(m, l1, l2)
	a = m.M
	c = kO
	goto ap
aq:
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kq
	if kq != 0 {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cC = cw
	ag = cx
	ah = cy
	ai = cz
	aj = cA
	ak = cB
	goto K
ar:
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	cw = ki
	cx = kj
	cy = kk
	cz = kl
	cA = km
	cB = ko
	goto aq
l:
	d7 = 0
	ki = cs
	kj = d7
	kk = d7
	kl = ct
	km = d7
	kn = cu
	ko = cv
	goto ar
e:
	cs = aP
	ct = 0
	cu = aQ
	cv = aR
	goto l
as:
	ck = 0
	ab = ck
	ac = ck
	ad = ck
	ae = ck
	H = jZ
	I = j0
	af = j1
	J = j2
	aO = j3
	goto g
c:
	jZ = 0
	j0 = q
	j1 = r
	j2 = s
	j3 = t
	goto as
Q:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d6
	rk = Fn12537(m)
	a = m.M
	if rk != 0 {
		q = cj
		r = g
		s = d6
		t = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d5
	rl = m.G1
	rm = m.G34
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+55352, b+304)
	a = m.M
	q = cj
	r = g
	s = d6
	t = L
	goto c
f:
	ab = n
	ac = h
	ad = C
	ae = 0
	H = aK
	I = aL
	af = g
	J = aM
	aO = aN
	goto g
au:
	if i5 != 0 {
		goto bw
	}
	qQ = m.G26
	if h == qQ {
		goto av
	}
	qR = m.G14
	if h == qR {
		goto av
	}
	qS = m.G5
	if h != qS {
		goto bx
	}
av:
	qT = m.G26
	i8 = base.B2i32(h == qT)
by:
	if i8 == 0 {
		goto bz
	}
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ce != 0 {
		goto bA
	}
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 14620
	qU = m.G17
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+67446, b+256)
	a = m.M
	ja = 0
	aK = ja
	aL = ja
	aM = ax
	aN = 53
	goto f
R:
	q = dO
	r = dP
	s = 0
	t = dQ
	goto c
b:
	q = 0
	r = i
	s = j
	t = k
	goto c
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != 0 {
		goto bB
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 44441
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+67446, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[73])))
	bd = Fn12532(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn12533(m, l1, b+364, b+352)
	a = m.M
	if av == 0 {
		e = dd
		f = dc
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = de
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[74])))
	gV = Fn12534(m, av, oi)
	a = m.M
	if gV < de {
		w = av
		x = de
		y = dc
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gW {
		goto ax
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gX
	if gX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if gV == 0 {
		goto m
	}
	gY = 47
	df = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[73])))
	dg = Fn12532(m, l2, ok, 5)
	a = m.M
	if dg == df {
		e = df
		f = gY
		goto a
	}
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = be
	if be == 0 {
		w = dg
		x = df
		y = gY
		goto d
	}
	ol = m.G14
	gZ = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < gZ {
		goto bC
	}
	om = m.G14
	*(*int32)(unsafe.Add(a, uint32(om))) = gZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = dg
	on = m.G14
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = on
	aP = be
	aQ = b + 352
	aR = 0
	goto e
ay:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[75])))
	if c != oe {
		goto m
	}
	goto n
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G33
	if n1 != n2 {
		goto bD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n3 != 1 {
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = bb & 32
	gK = int32(uint32(bb)>>2) & 7
	if gK == 1 {
		goto bF
	}
	if gK != 2 {
		goto bG
	}
	if db == 0 {
		goto bH
	}
	if bb&64 != 0 {
		goto bI
	}
	gL = 28
bJ:
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+gL))))
	bc = n4
o:
	if bc == 102 {
		gP = 1
		goto bK
	}
bE:
	gP = 0
bK:
	gS = gP
bL:
	if gS == 0 {
		goto m
	}
	goto n
p:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[76])))
	a9 = Fn12532(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn12533(m, l1, b+364, b+352)
	a = m.M
	if au == 0 {
		e = c7
		f = c6
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c8
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[77])))
	gD = Fn12534(m, au, nT)
	a = m.M
	if gD < c8 {
		w = au
		x = c8
		y = c6
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gE {
		goto aB
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gF
	if gF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if gD == 0 {
		goto bM
	}
	gG = 45
	c9 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[76])))
	da = Fn12532(m, l2, nV, 4)
	a = m.M
	if da == c9 {
		e = c9
		f = gG
		goto a
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ba
	if ba == 0 {
		w = da
		x = c9
		y = gG
		goto d
	}
	nW = m.G26
	gH = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < gH {
		goto bN
	}
	nX = m.G26
	*(*int32)(unsafe.Add(a, uint32(nX))) = gH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = da
	nY = m.G26
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nY
	aP = ba
	aQ = b + 352
	aR = 0
	goto e
aC:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = m.G33
	if nD != nE {
		goto bO
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nF != 1 {
		goto bP
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = a7 & 32
	gr = int32(uint32(a7)>>2) & 7
	if gr == 1 {
		goto bQ
	}
	if gr != 2 {
		goto bR
	}
	if c5 == 0 {
		goto bS
	}
	if a7&64 != 0 {
		goto bT
	}
	gs = 28
bU:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(c+gs))))
	a8 = nG
q:
	if a8 == 116 {
		gw = 1
		goto bV
	}
bP:
	gw = 0
bV:
	gz = gw
bW:
	if gz != 0 {
		goto p
	}
	nP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[75])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[76])))
	a5 = Fn12532(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn12533(m, l1, b+364, b+352)
	a = m.M
	if at == 0 {
		e = c1
		f = c0
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gh {
		goto aD
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gi
	if gi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c2
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[78])))
	gj = Fn12534(m, at, nv)
	a = m.M
	if gj < c2 {
		w = at
		x = c2
		y = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gk {
		goto aE
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gl
	if gl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if gj == 0 {
		goto bX
	}
	gm = 43
	c3 = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[76])))
	c4 = Fn12532(m, l2, nx, 4)
	a = m.M
	if c4 == c3 {
		e = c3
		f = gm
		goto a
	}
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a6
	if a6 == 0 {
		w = c4
		x = c3
		y = gm
		goto d
	}
	ny = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < gn {
		goto bY
	}
	nz = m.G5
	*(*int32)(unsafe.Add(a, uint32(nz))) = gn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c4
	nA = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = nA
	aP = a6
	aQ = b + 352
	aR = 0
	goto e
T:
	ne = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[79])))
	if c == f6 {
		goto S
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = m.G33
	if nf != ng {
		goto bZ
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nh != 1 {
		goto b0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = a3 & 32
	f7 = int32(uint32(a3)>>2) & 7
	if f7 == 1 {
		goto b1
	}
	if f7 != 2 {
		goto b2
	}
	if cZ == 0 {
		goto b3
	}
	if a3&64 != 0 {
		goto b4
	}
	f8 = 28
b5:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(c+f8))))
	a4 = ni
r:
	if a4 == 110 {
		gc = 1
		goto b6
	}
b0:
	gc = 0
b6:
	gf = gc
b7:
	if gf != 0 {
		goto S
	}
	nr = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[80])))
	if c != gg {
		gq = gg
		goto aC
	}
	goto p
b8:
	aP = cX
	aQ = b + 352
	aR = cY
	goto e
aF:
	i = f4
	j = 0
	k = f5
	goto b
s:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bV != 0 {
		goto b9
	}
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fE + 4599
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, fE+67446, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[81])))
	if c == fw {
		goto s
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mC = m.G33
	if mB != mC {
		goto ca
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mD != 1 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = a0 & 32
	fx = int32(uint32(a0)>>2) & 7
	if fx == 1 {
		goto cb
	}
	if fx != 2 {
		goto cc
	}
	if cT == 0 {
		goto cd
	}
	if a0&64 != 0 {
		goto ce
	}
	fy = 28
cf:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(c+fy))))
	a1 = mE
t:
	if a1 == 91 {
		goto s
	}
	goto T
cg:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mf != 0 {
		goto ch
	}
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 73737
	mg = m.G17
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+67446, b+64)
	a = m.M
V:
	cl = p
	cm = A
	cn = 0
	co = 39
	goto D
W:
	ff = 0
	cl = cO
	cm = ff
	cn = ff
	co = cP
	goto D
u:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e2
	bT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bT != 0 {
		goto ci
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 14107
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+67446, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[82])))
	if c == eU {
		goto u
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = m.G33
	if lH != lI {
		goto cj
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lJ != 1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = aX & 32
	eV = int32(uint32(aX)>>2) & 7
	if eV == 1 {
		goto ck
	}
	if eV != 2 {
		goto cl
	}
	if cL == 0 {
		goto cm
	}
	if aX&64 != 0 {
		goto cn
	}
	eW = 28
co:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(c+eW))))
	aY = lK
v:
	if aY == 123 {
		goto u
	}
	goto U
Y:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if lz != 0 {
		goto cp
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 13632
	lA = m.G17
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+67446, b+16)
	a = m.M
	cO = T
	cP = 36
	goto W
h:
	if an != 0 {
		T = an
		goto Y
	}
	e = 0
	f = 36
	goto a
cq:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eD != 0 {
		goto cr
	}
	eG = eF
cs:
	ly = m.Env.PyLong_FromLong(m, eG+1)
	a = m.M
	an = ly
	goto h
ct:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[82])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[81])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[79])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[80])))
	lx = m.G5
	if lw == lx {
		goto p
	}
	goto ay
Z:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ey
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bP != 0 {
		goto cu
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 58557
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+67446, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn12530(m, k8)
	a = m.M
	if ew <= ex {
		goto cw
	}
	e = ew
	f = 35
	goto a
i:
	if aV == 34 {
		goto Z
	}
	goto X
cx:
	if cI == 0 {
		goto cy
	}
	if aT&64 != 0 {
		goto cz
	}
	eu = 28
cA:
	ev = c + eu
cB:
	k7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	aV = k7
	goto i
cC:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4))))
	aV = k5
	goto i
cD:
	if cI == 0 {
		goto cE
	}
	if aT&64 != 0 {
		goto cF
	}
	et = 28
cG:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+et))))
	aV = k1
	goto i
bs:
	ep = m.G1
	Fn12463(m, ep+73708, 31, ep+2304)
	a = m.M
	Fn12464(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G15
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn12468(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn12529(m, aU, k0)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aa:
	Fn12465(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 33
	goto a
br:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	if R == ef {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if Q == 0 {
		goto ac
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if S == 0 {
		goto ad
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	kS = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[83])))
	if c == em {
		goto Z
	}
	kT = m.G5
	if c == kT {
		goto ct
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kV = m.G33
	if kU != kV {
		goto cv
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW != 1 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = aT & 32
	en = int32(uint32(aT)>>2) & 7
	if en == 1 {
		goto cD
	}
	if en != 2 {
		goto cx
	}
	if cI == 0 {
		goto cC
	}
	if aT&64 != 0 {
		goto cH
	}
	eo = 28
cI:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(c+eo))))
	aV = kX
	goto i
cH:
	eo = 20
	goto cI
cE:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	aV = k3
	goto i
cF:
	et = 20
	goto cG
cy:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = k6
	goto cB
cz:
	eu = 20
	goto cA
cw:
	if ex == 0 {
		goto X
	}
	goto Z
cu:
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		z = bP
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA + 1
	lc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = lc
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ld = m.G27
	le = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[84])))
	if eB != ld {
		goto cK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cJ&1 == 0 {
		goto cL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		T = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eC + 1
	T = am
	goto Y
cK:
	lk = m.G25
	if eB != lk {
		goto cM
	}
	rw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ll = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	an = ll
	goto h
cL:
	eD = cJ & 2
	eE = int32(uint32(cJ) >> 3)
	if eE == 1 {
		goto cq
	}
	if eE != 2 {
		goto cN
	}
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kB = rp<<30 | rq
	if eD != 0 {
		goto cO
	}
	kC = kB
cP:
	lf = m.Env.PyLong_FromLongLong(m, kC+1)
	a = m.M
	an = lf
	goto h
cN:
	lg = m.G27
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+48))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.T0[li].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	an = lj
	goto h
cO:
	kC = 0 - kB
	goto cP
cM:
	lm = m.Env.PyNumber_Add(m, l2, am)
	a = m.M
	an = lm
	goto h
cr:
	eG = 0 - eF
	goto cs
cp:
	lD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lE = m.G32
	if lD == lE {
		goto cQ
	}
	ao = 0
	eM = cE
	aW = z
	eN = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
	lF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lF
	cK = Fn12468(m, aW, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cK
	if ao == 0 {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bS
	if cK == bS {
		goto cS
	}
	aP = cK
	aQ = b + 352
	aR = bS
	goto e
cQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eI + 1
cT:
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bR
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	ao = bQ
	eM = b + 320
	aW = bR
	eN = 4
	goto cR
cS:
	i = bS
	j = 0
	k = 36
	goto b
cj:
	e0 = 0
	lS = m.Env.PyObject_RichCompare(m, c, eU, int32(2))
	a = m.M
	e1 = Fn12530(m, lS)
	a = m.M
	if e0 <= e1 {
		goto cV
	}
	e = e0
	f = 37
	goto a
cl:
	if cL == 0 {
		goto cW
	}
	if aX&64 != 0 {
		goto cX
	}
	eY = 28
cY:
	eZ = c + eY
cZ:
	lR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aY = lR
	goto v
cm:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	aY = lP
	goto v
ck:
	if cL == 0 {
		goto c0
	}
	if aX&64 != 0 {
		goto c1
	}
	eX = 28
c2:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+eX))))
	aY = lL
	goto v
cn:
	eW = 20
	goto co
c0:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	aY = lN
	goto v
c1:
	eX = 20
	goto c2
cW:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eZ = lQ
	goto cZ
cX:
	eY = 20
	goto cY
cV:
	if e1 == 0 {
		goto U
	}
	goto u
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		p = bT
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e4 + 1
	lW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = lW
c3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = m.G27
	lY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[84])))
	if e5 != lX {
		goto c4
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM&1 == 0 {
		goto c5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ap
	fb = ap
c7:
	cN = 38
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		cO = p
		cP = cN
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fc {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l1
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fd
	mb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if mb != 0 {
		goto cg
	}
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 13632
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+67446, b+48)
	a = m.M
	cl = p
	cm = A
	cn = fd
	co = cN
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = U
	if U != 0 {
		fb = U
		goto c7
	}
	cO = p
	cP = 38
	goto W
c9:
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e7 != 0 {
		goto da
	}
	fa = e9
db:
	ma = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	U = ma
	goto j
c4:
	l7 = m.G25
	if e5 != l7 {
		goto dc
	}
	rx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	l8 = m.Env.PyFloat_FromDouble(m, base.F64_add(rx, float64(1)))
	a = m.M
	U = l8
	goto j
c5:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto c9
	}
	if e8 != 2 {
		goto dd
	}
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kD = rr<<30 | rs
	if e7 != 0 {
		goto de
	}
	kE = kD
df:
	lZ = m.Env.PyLong_FromLongLong(m, kE+1)
	a = m.M
	U = lZ
	goto j
dd:
	l3 = m.G27
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, ap)
	a = m.M
	U = l6
	goto j
de:
	kE = 0 - kD
	goto df
dc:
	l9 = m.Env.PyNumber_Add(m, l2, ap)
	a = m.M
	U = l9
	goto j
da:
	fa = 0 - e9
	goto db
ch:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if mj == 0 {
		fh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 55003
		mk = m.G17
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+67446, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 55015
		mo = m.G17
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+67446, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 46748
		ms = m.G17
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+67446, b+112)
		a = m.M
		goto V
	}
	mv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G32
	if mv == mw {
		goto dg
	}
	fo = -2147483642
	aq = 0
	fp = cE
	aZ = p
dh:
	mx = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mz
	cR = Fn12468(m, aZ, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cR
	if aq == 0 {
		goto af
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fs {
		goto aJ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ft
	if ft != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aK:
	cS = 0
	if cR == cS {
		f4 = cS
		f5 = cN
		goto aF
	}
	aP = cR
	aQ = b + 352
	aR = cS
	goto e
dg:
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bU
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
di:
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fl + 1
dj:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	fo = 7
	aq = bU
	fp = b + 320
	aZ = cQ
	goto dh
ca:
	fC = 0
	mM = m.Env.PyObject_RichCompare(m, c, fw, int32(2))
	a = m.M
	fD = Fn12530(m, mM)
	a = m.M
	if fC <= fD {
		goto dk
	}
	e = fC
	f = 40
	goto a
cc:
	if cT == 0 {
		goto dl
	}
	if a0&64 != 0 {
		goto dm
	}
	fA = 28
dn:
	fB = c + fA
do:
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	a1 = mL
	goto t
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(mI))))
	a1 = mJ
	goto t
cb:
	if cT == 0 {
		goto dp
	}
	if a0&64 != 0 {
		goto dq
	}
	fz = 28
dr:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c+fz))))
	a1 = mF
	goto t
ce:
	fy = 20
	goto cf
dp:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	a1 = mH
	goto t
dq:
	fz = 20
	goto dr
dl:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = mK
	goto do
dm:
	fA = 20
	goto dn
dk:
	if fD == 0 {
		goto T
	}
	goto s
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fF {
		u = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = mQ
ds:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mR = m.G27
	mS = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[84])))
	if fG != mR {
		goto dt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cU&1 == 0 {
		goto du
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	fM = ar
dw:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = K
	bW = 41
	if K == 0 {
		fQ = bW
		goto aM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fN {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fN + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l1
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fO
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if m2 == 0 {
		fP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 73737
		m3 = m.G17
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+67446, b+144)
		a = m.M
		w = u
		x = fO
		y = bW
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if m6 != 0 {
		goto dy
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 54992
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+67446, b+160)
	a = m.M
	w = u
	x = 0
	y = bW
	goto d
aM:
	w = u
	x = 0
	y = fQ
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = V
	if V != 0 {
		fM = V
		goto dw
	}
	fQ = 41
	goto aM
dz:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fI != 0 {
		goto dA
	}
	fL = fK
dB:
	m1 = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	V = m1
	goto k
dt:
	mY = m.G25
	if fG != mY {
		goto dC
	}
	ry = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	mZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ry, float64(1)))
	a = m.M
	V = mZ
	goto k
du:
	fI = cU & 2
	fJ = int32(uint32(cU) >> 3)
	if fJ == 1 {
		goto dz
	}
	if fJ != 2 {
		goto dD
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kF = ru<<30 | rv
	if fI != 0 {
		goto dE
	}
	kG = kF
dF:
	mT = m.Env.PyLong_FromLongLong(m, kG+1)
	a = m.M
	V = mT
	goto k
dD:
	mU = m.G27
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+48))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, l2, ar)
	a = m.M
	V = mX
	goto k
dE:
	kG = 0 - kF
	goto dF
dC:
	m0 = m.Env.PyNumber_Add(m, l2, ar)
	a = m.M
	V = m0
	goto k
dA:
	fL = 0 - fK
	goto dB
dy:
	na = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nb = m.G32
	if na == nb {
		goto dG
	}
	fW = -2147483645
	as = 0
	fX = cE
	a2 = u
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	nc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nc
	cX = Fn12468(m, a2, fX, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	if as == 0 {
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f0 {
		goto aN
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f1
	if f1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aO:
	if cX != 0 {
		goto b8
	}
	f4 = cY
	f5 = bW
	goto aF
dG:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fT + 1
dJ:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		goto aP
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fV
	if fV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	fW = 4
	as = cW
	fX = b + 320
	a2 = cV
	goto dH
bZ:
	gd = 0
	nq = m.Env.PyObject_RichCompare(m, c, f6, int32(2))
	a = m.M
	ge = Fn12530(m, nq)
	a = m.M
	if gd <= ge {
		gf = ge
		goto b7
	}
	e = gd
	f = 42
	goto a
b2:
	if cZ == 0 {
		goto dK
	}
	if a3&64 != 0 {
		goto dL
	}
	ga = 28
dM:
	gb = c + ga
dN:
	np = *(*int32)(unsafe.Add(a, uint32(gb)))
	a4 = np
	goto r
b3:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(nm))))
	a4 = nn
	goto r
b1:
	if cZ == 0 {
		goto dO
	}
	if a3&64 != 0 {
		goto dP
	}
	f9 = 28
dQ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+f9))))
	a4 = nj
	goto r
b4:
	f8 = 20
	goto b5
dO:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	a4 = nl
	goto r
dP:
	f9 = 20
	goto dQ
dK:
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gb = no
	goto dN
dL:
	ga = 20
	goto dM
bX:
	nB = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[80])))
	if c == gp {
		goto p
	}
	nC = m.G5
	if c == nC {
		goto ay
	}
	gq = gp
	goto aC
bO:
	gx = 0
	nO = m.Env.PyObject_RichCompare(m, c, gq, int32(2))
	a = m.M
	gy = Fn12530(m, nO)
	a = m.M
	if gx <= gy {
		gz = gy
		goto bW
	}
	e = gx
	f = 44
	goto a
bR:
	if c5 == 0 {
		goto dR
	}
	if a7&64 != 0 {
		goto dS
	}
	gu = 28
dT:
	gv = c + gu
dU:
	nN = *(*int32)(unsafe.Add(a, uint32(gv)))
	a8 = nN
	goto q
bS:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	a8 = nL
	goto q
bQ:
	if c5 == 0 {
		goto dV
	}
	if a7&64 != 0 {
		goto dW
	}
	gt = 28
dX:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c+gt))))
	a8 = nH
	goto q
bT:
	gs = 20
	goto bU
dV:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	a8 = nJ
	goto q
dW:
	gt = 20
	goto dX
dR:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gv = nM
	goto dU
dS:
	gu = 20
	goto dT
bM:
	nZ = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[75])))
	if c == gI {
		goto n
	}
	n0 = m.G5
	if c == n0 {
		goto m
	}
	gJ = gI
	goto az
bD:
	gQ = 0
	oc = m.Env.PyObject_RichCompare(m, c, gJ, int32(2))
	a = m.M
	gR = Fn12530(m, oc)
	a = m.M
	if gQ <= gR {
		gS = gR
		goto bL
	}
	e = gQ
	f = 46
	goto a
bG:
	if db == 0 {
		goto dY
	}
	if bb&64 != 0 {
		goto dZ
	}
	gN = 28
d0:
	gO = c + gN
d1:
	ob = *(*int32)(unsafe.Add(a, uint32(gO)))
	bc = ob
	goto o
bH:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	bc = n9
	goto o
bF:
	if db == 0 {
		goto d2
	}
	if bb&64 != 0 {
		goto d3
	}
	gM = 28
d4:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+gM))))
	bc = n5
	goto o
bI:
	gL = 20
	goto bJ
d2:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	bc = n7
	goto o
d3:
	gM = 20
	goto d4
dY:
	oa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = oa
	goto d1
dZ:
	gN = 20
	goto d0
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		B = bX
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g1 + 1
	or = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = or
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = B
	os = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ot = m.G32
	if os == ot {
		goto d6
	}
	g6 = al
	bf = B
	di = 0
	g7 = -2147483646
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	g = Fn12468(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn12453(m, di)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aQ:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ha
	if g != 0 {
		goto d8
	}
	e = ha
	f = 49
	goto a
d6:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
d9:
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bY
	g4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g4 {
		goto aR
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g5
	if g5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	g6 = b + 320
	bf = bY
	di = dh
	g7 = 3
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ou = m.G5
	if g == ou {
		goto eb
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hb + 1
ec:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[85])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn12453(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = W
	L = 51
	if l == W {
		i = g
		j = W
		k = L
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ox = m.G13
	if hc == ox {
		goto ed
	}
	oy = m.G11
	if hc != oy {
		goto ee
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != 3 {
		bh = hd
		goto aS
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hf {
		dj = he
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf + 1
	oz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = oz
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bg
	bZ = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hg {
		hh = dj
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hg + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hh = oA
eg:
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hi <= 1073741823 {
		hp = hi
		hq = bZ
		dn = dk
		hr = bg
		goto aT
	}
	bj = bZ
	bk = dk
	bl = bg
aU:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if hs <= 1073741823 {
		goto eh
	}
	bo = b + 352
	n = bj
	h = bk
	C = bl
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ax
	oO = m.G5
	oP = m.G14
	oQ = m.G26
	hG = base.B2i32(n == oQ) | (base.B2i32(n == oP) | base.B2i32(n == oO))
	if hG != 1 {
		goto ei
	}
	oR = m.G26
	i5 = base.B2i32(n == oR)
	goto au
eb:
	oS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[86])))
	if c == hJ {
		goto ej
	}
	oT = m.G5
	if c == oT {
		goto ek
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G33
	if oU != oV {
		goto el
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oW != 1 {
		goto em
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = bp & 32
	hK = int32(uint32(bp)>>2) & 7
	if hK == 1 {
		goto en
	}
	if hK != 2 {
		goto eo
	}
	if dp == 0 {
		goto ep
	}
	if bp&64 != 0 {
		goto eq
	}
	hL = 28
er:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(c+hL))))
	bq = oX
x:
	if bq == 78 {
		hP = 1
		goto es
	}
em:
	hP = 0
es:
	hS = hP
et:
	if hS == 0 {
		goto eu
	}
ej:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[87])))
	ay = Fn12532(m, l2, pb, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ay
	pc = m.G5
	dq = 57
	dr = 0
	if ay == dr {
		dO = dr
		dP = pc
		dQ = dq
		goto R
	}
	az = Fn12533(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = az
	pd = m.G5
	if az == 0 {
		q = dr
		r = pd
		s = ay
		t = dq
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hT {
		goto aV
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hU
	if hU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aV:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = D
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[88])))
	hV = Fn12534(m, az, pf)
	a = m.M
	pg = m.G5
	if hV < D {
		ab = D
		ac = D
		ad = D
		ae = D
		H = D
		I = D
		af = pg
		J = D
		aO = dq
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hW {
		goto aW
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hX
	if hX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hY
	if hV == hY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b2 != 0 {
		goto ew
	}
	hZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 11043
	ph = m.G17
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+67446, b+224)
	a = m.M
	pk = m.G5
	i = pk
	j = 0
	k = 58
	goto b
aX:
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	bo = hB
	n = hC
	h = hD
	C = hE
	goto w
eh:
	hz = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hz
	hA = b + 352
	if hz != 0 {
		bo = hA
		n = bj
		h = bk
		C = bl
		goto w
	}
	hB = hA
	hC = bj
	hD = bk
	hE = bl
	hF = l
	goto aX
ee:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
	if o == 0 {
		i = g
		j = W
		k = L
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto aY
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = do
	oI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	bm = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bm
	oJ = m.G1
	if bm != 0 {
		goto ex
	}
	d4 = 0
	d5 = oJ + 29262
	cj = do
	goto Q
aT:
	*(*int32)(unsafe.Add(a, uint32(dn))) = hp + 1
	bj = hq
	bk = dn
	bl = hr
	goto aU
ey:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bi
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
ez:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hn {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn + 1
eA:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= ho {
		bj = b0
		bk = dm
		bl = bi
		goto aU
	}
	hp = ho
	hq = b0
	dn = dm
	hr = bi
	goto aT
aS:
	if bh < 4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	oB = m.G1
	oC = m.G34
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+106534, b+272)
	a = m.M
	i = g
	j = W
	k = L
	goto b
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hj == 3 {
		goto ey
	}
	bh = hj
	goto aS
eB:
	dl = 0
	if bh < dl {
		i = g
		j = dl
		k = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bh
	hk = m.G1
	if bh == 1 {
		goto eC
	}
	hl = 29262
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G34
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+55352, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 107070
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 107070
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 29262
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn12535(m, oM)
	a = m.M
	if !(hv <= oN) {
		jZ = bn
		j0 = aw
		j1 = g
		j2 = hv
		j3 = L
		goto as
	}
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(hw <= 1073741823) {
		bo = b + 360
		n = aw
		h = bn
		C = bm
		goto w
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	hy = b + 360
	if hx == 0 {
		hB = hy
		hC = aw
		hD = bn
		hE = bm
		hF = o
		goto aX
	}
	bo = hy
	n = aw
	h = bn
	C = bm
	goto w
ei:
	hH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= hH {
		i5 = hH
		goto au
	}
	hI = 0
	aK = hI
	aL = hI
	aM = ax
	aN = 52
	goto f
eE:
	iX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iX {
		O = ca
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX + 1
	qF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = qF
eF:
	qG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qH = m.G32
	if qG == qH {
		goto eG
	}
	bC = 0
	Z = O
	cb = al
	cc = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn12468(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn12453(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	qK = m.G5
	dM = 62
	cd = 0
	if dL == cd {
		i = qK
		j = cd
		k = dM
		goto b
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[90])))
	qN = m.G5
	dN = Fn12532(m, l2, qM, 9)
	a = m.M
	if dN == 0 {
		i = qN
		j = cd
		k = dM
		goto b
	}
	bD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	qO = m.G5
	if bD == 0 {
		q = dN
		r = qO
		s = cd
		t = dM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = dL
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i4
	qP = m.G5
	cs = bD
	ct = i4
	cu = b + 348
	cv = qP
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	qB = m.G15
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	aH = Fn12468(m, qC, b+324, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aH
	qD = m.G5
	iT = 64
	if aH == dI {
		i = qD
		j = dI
		k = iT
		goto b
	}
	iU = 0
	Fn12529(m, aH, iU)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto a0
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	qE = m.G5
	i = qE
	j = iU
	k = iT
	goto b
z:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[90])))
	aF = Fn12532(m, l2, qr, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aF
	qs = m.G5
	dG = 61
	dH = 0
	if aF == dH {
		dO = dH
		dP = qs
		dQ = dG
		goto R
	}
	aG = Fn12533(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aG
	qt = m.G5
	if aG == 0 {
		q = dH
		r = qt
		s = aF
		t = dG
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iM {
		goto a1
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iN
	if iN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[89])))
	iO = Fn12534(m, aG, qv)
	a = m.M
	qw = m.G5
	if iO < F {
		ab = F
		ac = F
		ad = F
		ae = F
		H = F
		I = F
		af = qw
		J = F
		aO = dG
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iP {
		goto a2
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iQ
	if iQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iR
	if iO == iR {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ca != 0 {
		goto eE
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 11043
	qx = m.G17
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+67446, b+192)
	a = m.M
	qA = m.G5
	i = qA
	j = 0
	k = 62
	goto b
a3:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = m.G33
	if qd != qe {
		goto eH
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qf != 1 {
		goto eI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = bz & 32
	iD = int32(uint32(bz)>>2) & 7
	if iD == 1 {
		goto eJ
	}
	if iD != 2 {
		goto eK
	}
	if dF == 0 {
		goto eL
	}
	if bz&64 != 0 {
		goto eM
	}
	iE = 28
eN:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(c+iE))))
	bA = qg
A:
	if bA == 45 {
		iI = 1
		goto eO
	}
eI:
	iI = 0
eO:
	iL = iI
eP:
	if iL == 0 {
		goto y
	}
	goto z
B:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[91])))
	aB = Fn12532(m, l2, pQ, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aB
	pR = m.G5
	dy = 59
	dz = 0
	if aB == dz {
		dO = dz
		dP = pR
		dQ = dy
		goto R
	}
	pS = m.G5
	aC = Fn12533(m, l1, b+364, b+348)
	a = m.M
	if aC == 0 {
		q = dz
		r = pS
		s = aB
		t = dy
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto a4
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dA
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[92])))
	io = Fn12534(m, aC, pU)
	a = m.M
	pV = m.G5
	if dA <= io {
		goto eQ
	}
	q = aC
	r = pV
	s = dA
	t = dy
	goto c
a5:
	if ik != 0 {
		goto B
	}
	pO = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[93])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[93])))
	if c == pN {
		goto z
	}
	goto y
a7:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G33
	if pz != pA {
		goto eR
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pB != 1 {
		goto eS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = bu & 32
	ib = int32(uint32(bu)>>2) & 7
	if ib == 1 {
		goto eT
	}
	if ib != 2 {
		goto eU
	}
	if dx == 0 {
		goto eV
	}
	if bu&64 != 0 {
		goto eW
	}
	ic = 28
eX:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ic))))
	bv = pC
C:
	if bv == 73 {
		ih = 1
		goto eY
	}
eS:
	ih = 0
eY:
	ik = ih
	goto a5
ev:
	px = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[94])))
	if c == h9 {
		goto B
	}
	py = m.G5
	if c == py {
		goto a6
	}
	ia = h9
	goto a7
eu:
	pw = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[94])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[94])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn12530(m, o5)
	a = m.M
	o6 = m.G5
	if hQ <= hR {
		hS = hR
		goto et
	}
	i = o6
	j = hQ
	k = 57
	goto b
eo:
	if dp == 0 {
		goto eZ
	}
	if bp&64 != 0 {
		goto e0
	}
	hN = 28
e1:
	hO = c + hN
e2:
	o4 = *(*int32)(unsafe.Add(a, uint32(hO)))
	bq = o4
	goto x
ep:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bq = o2
	goto x
en:
	if dp == 0 {
		goto e3
	}
	if bp&64 != 0 {
		goto e4
	}
	hM = 28
e5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c+hM))))
	bq = oY
	goto x
eq:
	hL = 20
	goto er
e3:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bq = o0
	goto x
e4:
	hM = 20
	goto e5
eZ:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hO = o3
	goto e2
e0:
	hN = 20
	goto e1
ew:
	h0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h0 {
		N = b2
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = h0 + 1
	pl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	N = pl
e6:
	pm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G32
	if pm == pn {
		goto e7
	}
	bs = 0
	X = N
	b3 = al
	b4 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bs
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn12468(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn12453(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h5 {
		goto a8
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h6
	if h6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	pq = m.G5
	dv = 58
	b5 = 0
	if du == b5 {
		i = pq
		j = b5
		k = dv
		goto b
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[87])))
	pt = m.G5
	dw = Fn12532(m, l2, ps, 3)
	a = m.M
	if dw == 0 {
		i = pt
		j = b5
		k = dv
		goto b
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bt
	pu = m.G5
	if bt == 0 {
		q = dw
		r = pu
		s = b5
		t = dv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = du
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h7
	pv = m.G5
	cs = bt
	ct = h7
	cu = b + 348
	cv = pv
	goto l
e7:
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aA
	br = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1 + 1
e8:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h2 + 1
e9:
	ds = 2
	dt = b + 320
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bs = aA
	X = br
	b3 = dt
	b4 = ds
	goto ai
eR:
	ii = 0
	pK = m.Env.PyObject_RichCompare(m, c, ia, int32(2))
	a = m.M
	ij = Fn12530(m, pK)
	a = m.M
	pL = m.G5
	if ii <= ij {
		ik = ij
		goto a5
	}
	i = pL
	j = ii
	k = 59
	goto b
eU:
	if dx == 0 {
		goto fa
	}
	if bu&64 != 0 {
		goto fb
	}
	ie = 28
fc:
	ig = c + ie
fd:
	pJ = *(*int32)(unsafe.Add(a, uint32(ig)))
	bv = pJ
	goto C
eV:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	bv = pH
	goto C
eT:
	if dx == 0 {
		goto fe
	}
	if bu&64 != 0 {
		goto ff
	}
	id = 28
fg:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(c+id))))
	bv = pD
	goto C
eW:
	ic = 20
	goto eX
fe:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	bv = pF
	goto C
ff:
	id = 20
	goto fg
fa:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ig = pI
	goto fd
fb:
	ie = 20
	goto fc
eQ:
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto a9
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	if io == 0 {
		goto fh
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ir
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b6 != 0 {
		goto fi
	}
	is = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 11043
	pW = m.G17
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+67446, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[93])))
	if c == iB {
		goto z
	}
	qc = m.G5
	if c == qc {
		goto y
	}
	iC = iB
	goto a3
fi:
	it = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < it {
		E = b6
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = it + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	E = p0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = E
	p1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p2 = m.G32
	if p1 == p2 {
		goto fk
	}
	bw = 0
	Y = E
	b7 = al
	b8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn12468(m, Y, b7, b8)
	a = m.M
	Fn12453(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bx
	p5 = m.G5
	dD = 60
	if b9 == bx {
		i = p5
		j = bx
		k = dD
		goto b
	}
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[91])))
	dE = Fn12532(m, l2, p7, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dE
	p8 = m.G5
	if dE == 0 {
		q = b9
		r = p8
		s = bx
		t = dD
		goto c
	}
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = by
	p9 = m.G5
	if by == 0 {
		q = b9
		r = p9
		s = bx
		t = dD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = b9
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iA
	qa = m.G5
	cs = by
	ct = iA
	cu = b + 348
	cv = qa
	goto l
fk:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iu {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iu + 1
fl:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iv + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	dB = 2
	dC = b + 320
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bw = aD
	Y = aE
	b7 = dC
	b8 = dB
	goto aj
eH:
	iJ = 0
	qo = m.Env.PyObject_RichCompare(m, c, iC, int32(2))
	a = m.M
	iK = Fn12530(m, qo)
	a = m.M
	qp = m.G5
	if iJ <= iK {
		iL = iK
		goto eP
	}
	i = qp
	j = iJ
	k = 61
	goto b
eK:
	if dF == 0 {
		goto fn
	}
	if bz&64 != 0 {
		goto fo
	}
	iG = 28
fp:
	iH = c + iG
fq:
	qn = *(*int32)(unsafe.Add(a, uint32(iH)))
	bA = qn
	goto A
eL:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bA = ql
	goto A
eJ:
	if dF == 0 {
		goto fr
	}
	if bz&64 != 0 {
		goto fs
	}
	iF = 28
ft:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c+iF))))
	bA = qh
	goto A
eM:
	iE = 20
	goto eN
fr:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bA = qj
	goto A
fs:
	iF = 20
	goto ft
fn:
	qm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iH = qm
	goto fq
fo:
	iG = 20
	goto fp
eG:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aI
	bB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iY {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY + 1
fu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iZ {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ + 1
fv:
	dJ = 2
	dK = b + 320
	i0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i1
	if i1 != 0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bC = aI
	Z = bB
	cb = dK
	cc = dJ
	goto ah
bb:
	aK = 0
	aL = v
	aM = jW
	aN = dU
	goto f
ak:
	jV = 0
	aK = jV
	aL = d2
	aM = jV
	aN = d3
	goto f
bc:
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jS {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jS + 1
fw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[95])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn12453(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bL
	if d1 == bL {
		goto bd
	}
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bM
	if bM == 0 {
		goto bd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jT {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jT + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ki = bM
	kj = n
	kk = h
	kl = C
	km = bK
	kn = b + 348
	ko = g
	goto ar
be:
	if js == 0 {
		goto fy
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jt {
		bF = n
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jt + 1
	bF = n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	jv = Fn12536(m, C, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jv
	dU = 53
	if jv == 0 {
		jW = ax
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jw = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	q8 = m.G26
	if h == q8 {
		goto bg
	}
	q9 = m.G14
	if h == q9 {
		goto bg
	}
	ra = m.G5
	if h != ra {
		goto fz
	}
bg:
	rb = m.G26
	jA = base.B2i32(h == rb)
fA:
	if jA == 0 {
		goto fB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		bG = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jB + 1
	bG = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bG
	rf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aJ = Fn12536(m, rf, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
	if aJ == 0 {
		d2 = v
		d3 = dU
		goto ak
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bh:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jF
	dY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jG {
		goto bi
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jH
	if jH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	rg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rh = m.G32
	if rg == rh {
		goto fC
	}
	ch = -2147483647
	bJ = jF
	aa = v
	ci = al
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aJ
	jM = Fn12468(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn12453(m, bJ)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jN {
		goto bj
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jO
	if jO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bj:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jQ {
		goto bk
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jR
	if jR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bk:
	if jM == 0 {
		d2 = jP
		d3 = dU
		goto ak
	}
	goto bc
bz:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cf != 0 {
		goto fD
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 9613
	qZ = m.G17
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+67446, b+240)
	a = m.M
	jq = ax
fE:
	jr = 0
	aK = jr
	aL = jr
	aM = jq
	aN = 55
	goto f
bx:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto by
	}
	d2 = i6
	d3 = 52
	goto ak
bA:
	jb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jb {
		v = ce
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jb + 1
	qX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = qX
fF:
	if hG != 0 {
		qY = m.G26
		js = base.B2i32(n == qY)
		goto be
	}
	jc = 0
	jd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if jc <= jd {
		js = jd
		goto be
	}
	aK = jc
	aL = v
	aM = 0
	aN = 53
	goto f
fD:
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jf {
		G = cf
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jf + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	G = q2
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	q3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q4 = m.G32
	if q3 == q4 {
		goto fH
	}
	jk = -2147483647
	dS = 0
	jl = al
	bE = G
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dS
	jm = Fn12468(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn12453(m, dS)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jn {
		goto bl
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jo
	if jo != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jp
	if jm != 0 {
		goto bc
	}
	jq = jp
	goto fE
fH:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jg {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jg + 1
fJ:
	jh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jh {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jh + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cg
	ji = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ji {
		goto bm
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jj
	if jj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	jk = 2
	dS = dR
	jl = b + 320
	bE = cg
	goto fI
fy:
	q5 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[96])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[96])))
	bF = q7
	goto al
fz:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jz < jy {
		jW = jy
		goto bb
	}
	jA = jz
	goto fA
fB:
	rc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[96])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[96])))
	bG = re
	goto am
fC:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jI + 1
fL:
	jJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jJ + 1
fM:
	dZ = 2
	d0 = b + 320
	jK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jK {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jL
	if jL != 0 {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ch = dZ
	bJ = bI
	aa = bH
	ci = d0
	goto an
bd:
	jU = 0
	ab = n
	ac = h
	ad = C
	ae = bK
	H = jU
	I = jU
	af = g
	J = bL
	aO = 56
	goto g
}
