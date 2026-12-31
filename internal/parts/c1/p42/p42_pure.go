//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p41"
	"unsafe"
)

func Fn304(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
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
	Fn619(m, gS+81039, ab, gS+2155)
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
	Fn619(m, mi+81039, aP, mi+2155)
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
	Fn619(m, iA+81039, N, iA+2155)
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
	Fn619(m, cM+81039, s, cM+2155)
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
func Fn1081(m *base.Module, l0 int32) int32 {
	a := m.M
	var nj, b, ff, fg, nk, dC, nl, bh, fh, fi, nm, nn, no, fj, Z, np int32
	var nq, dD, dE, fk, fl, fm, fn, bi, aB, fo, fp, fq, d, fr, fs, ft int32
	var fu, an, cr, c, f, g, h, e, nr, ns, nt, nu, fv, fw, fx, as int32
	var fy, nv, dF, nw, bj, fz, fA, nx, ny, nz, fB, at, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, nA, dG, nB, bk, fK, fL, nC, nD, nE, fM, fN, fO int32
	var nF, nG, Q, fP, fQ, nH, nI, nJ, nK, fR, fS, fT, fU, fV, fW, fX int32
	var A, nL, dH, au, nM, fY, dI, fZ, dJ, f0, nN, cs, B, C, f1, nO int32
	var dK, nP, bl, f2, f3, nQ, nR, nS, f4, aa, nT, nU, dL, dM, f5, f6 int32
	var f7, f8, aC, bm, f9, ga, nV, nW, k, gb, gc, gd, ge, gf, nX, nY int32
	var gg, gh, ct, gi, nZ, gj, dN, gk, gl, bn, n0, n1, n2, n3, gm, gn int32
	var n4, n5, n6, cu, gp, dO, gq, dP, gr, gs, bo, bp, gt, gu, J, gv int32
	var gw, n7, dQ, ab, av, n8, n9, gx, gy, gz, gA, gB, R, y, gC, gD int32
	var gE, gF, ao, gG, cv, ap, oa, gH, ob, gI, oc, od, D, gJ, gK, oe int32
	var bq, of, og, dR, oh, oi, oj, ac, ok, ol, om, on, oo, dS, gL, gM int32
	var gN, op, br, gO, gP, oq, gQ, or, gR, os, ot, l, aD, gS, ou, dT int32
	var ov, bs, gT, gU, ow, ox, oy, gV, ad, oz, gW, oA, gX, oB, oC, ae int32
	var gY, gZ, oD, oE, dU, dV, g0, g1, g2, g3, g4, bt, aE, g5, oF, oG int32
	var S, g6, g7, g8, g9, ha, oH, oI, hb, cw, hc, oJ, hd, oK, oL, oM int32
	var he, cx, hf, hg, hh, hi, hj, hk, hl, hm, cy, aq, oN, hn, oO, ho int32
	var oP, oQ, E, hp, hq, oR, bu, oS, oT, dW, oU, oV, oW, af, oX, oY int32
	var oZ, o0, o1, dX, hr, hs, ht, o2, bv, hu, hv, hw, o3, dY, o4, bw int32
	var hx, hy, o5, o6, o7, hz, T, bx, o8, o9, dZ, d0, hA, hB, hC, hD int32
	var hE, aF, by, hF, pa, pb, aG, hG, hH, hI, hJ, hK, hL, hM, hN, pc int32
	var hO, hP, hQ, pd, pe, hR, cz, hS, pf, hT, pg, ph, pi, d1, cA, hU int32
	var hV, hW, cB, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cC int32
	var cD, h9, ia, ib, ic, id, ie, ig, ih, d2, aw, ax, ay, bz, bA, bB int32
	var bC, ii, ij, ik, il, im, in, io, ip, pj, iq, ir, pk, pl, pm, is int32
	var bD, it, iu, iv, iw, ix, iy, iz, ar, iA, bE, iB, bF, iC, U, j int32
	var iD, pn, d3, po, bG, iE, iF, pp, pq, pr, iG, n, ps, pt, pu, pv int32
	var iH, pw, iI, d4, iJ, d5, d6, iK, iL, d7, iM, px, bH, iN, d8, d9 int32
	var iO, py, iP, ea, aH, pz, pA, pB, cE, eb, iQ, ec, iR, pC, iS, ed int32
	var iT, pD, iU, bI, ee, pE, cF, iV, iW, pF, pG, cG, iX, iY, iZ, i0 int32
	var i1, i2, F, i3, ef, i4, i5, i6, i7, bJ, i8, bK, i9, i, N, ja int32
	var pH, eg, pI, bL, jb, jc, pJ, pK, pL, jd, ag, pM, je, pN, jf, pO int32
	var pP, o, jg, jh, pQ, pR, pS, pT, ji, pU, jj, eh, jk, ei, ej, jl int32
	var jm, ek, jn, pV, bM, jo, el, em, jp, pW, jq, en, aI, pX, pY, pZ int32
	var cH, eo, jr, ep, js, p0, jt, eq, ju, p1, jv, bN, er, p2, cI, jw int32
	var jx, p3, p4, cJ, jy, jz, jA, jB, jC, jD, bO, cK, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, V, jM, cL, jN, jO, jP, jQ, jR, jS, bP, jT, p5 int32
	var es, p6, bQ, jU, jV, p7, p8, p9, jW, ah, qa, qb, et, eu, jX, jY int32
	var jZ, j0, j1, bR, aJ, j2, qc, qd, aK, j3, j4, j5, j6, O, j7, j8 int32
	var qe, qf, K, W, j9, ka, kb, ev, kc, kd, qg, qh, qi, cM, ke, kf int32
	var kg, kh, qj, qk, ql, ki, kj, kk, kl, km, kn, ko, qm, ew, qn, bS int32
	var kp, kq, qo, qp, qq, kr, ai, qr, ks, qs, kt, qt, qu, aj, ex, ku int32
	var kv, qv, qw, ey, ez, kw, kx, ky, kz, kA, bT, aL, kB, X, kC, kD int32
	var kE, kF, qx, qy, qz, qA, kG, kH, eA, kI, kJ, kK, kL, kM, qB, qC int32
	var aM, kN, kO, P, kP, kQ, kR, qD, qE, bU, cN, kS, kT, eB, kU, kV int32
	var qF, qG, qH, cO, kW, kX, kY, kZ, qI, qJ, qK, k0, k1, k2, k3, k4 int32
	var k5, eC, G, H, k6, qL, eD, qM, bV, k7, k8, qN, qO, qP, k9, ak int32
	var qQ, qR, eE, eF, la, lb, lc, ld, bW, le, aN, lf, qS, qT, I, lg int32
	var lh, li, lj, lk, ll, lm, qU, eG, qV, bX, ln, lo, qW, qX, qY, lp int32
	var al, qZ, q0, eH, eI, lq, lr, ls, lt, bY, aO, lu, lv, cP, lw, lx int32
	var ly, lz, lA, lB, q1, q2, lC, cQ, lD, q3, q4, q5, q6, lE, cR, lF int32
	var lG, q7, q8, cS, lH, lI, lJ, cT, cU, cV, cW, cX, cY, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, lK, cZ, lL, lM, lN, lO, lP, lQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, am, q9, ra, e1, e2, lR, lS, lT, lU int32
	var bZ, lV, aP, lW, q, lX, lY, lZ, l1, l2, rb, rc, l3, l4, c0, l5 int32
	var rd, l6, e3, l7, l8, b0, re, rf, rg, rh, e4, l9, ma, mb, ri, rj int32
	var rk, c1, mc, e5, md, e6, me, mf, b1, b2, mg, mh, L, mi, mj, rl int32
	var e7, az, b3, mk, rm, rn, ml, mm, mn, mo, mp, Y, z, mq, mr, ms int32
	var mt, ro, rp, mu, c2, mv, rq, rr, rs, rt, mw, c3, mx, my, mz, mA int32
	var mB, mC, ru, mD, mE, rv, rw, rx, mF, e8, e9, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, mO, mP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, mQ int32
	var mR, a0, a1, a2, a3, a4, a5, a6, a7, a8, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, mS, mT, a9, ba, bb, bc, bd, be, bf, bg, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, mU, mV, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, df, dg, dh, di, dj, dk, dl, dm, dn, do, mW, mX int32
	var dp, dq, dr, aA, ds, dt, du, dv, dw, mY, mZ, r, s, p, t, u int32
	var v, w, x, m0, ry, fa, m1, m2, m3, fb, m4, m5, m6, m7, m8, fc int32
	var fd, fe, cn, co, cp, cq, m9, na, nb, nc, nd, ne, nf, ng, dx, dy int32
	var dz, nh, ni, dA, dB int32
	_, _, _, _, _, _, _, _, _, _ = n3, n6, pm, pG, p4, ql, qK, rh, rk, rx
	nj = m.G0
	b = nj - 144
	m.G0 = b
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cx:
	fg = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[14])))
	dC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[15])))
	nl = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dC, nl)
	a = m.M
	if bh == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fh {
		Z = bh
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fh + 1
	Z = bh
aF:
	np = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nq = m.G32
	if np == nq {
		goto cz
	}
	bi = Z
	aB = 0
	fo = b + 136
	fp = -2147483648
cA:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	d = Fn772(m, bi, fo, fp)
	a = m.M
	if aB == fq {
		goto J
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fr {
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fs
	if fs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ft {
		goto aG
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fu
	if fu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aG:
	if d == 0 {
		goto K
	}
	an = b + 136
	cr = 0
	c = l0
	f = cr
	g = cr
	h = cr
	e = cr
b:
	nr = m.G26
	if c == nr {
		goto aH
	}
	ns = m.G14
	if c == ns {
		goto aH
	}
	nt = m.G5
	if c != nt {
		goto cB
	}
aH:
	nu = m.G26
	fw = base.B2i32(c == nu)
cC:
	if fw == 0 {
		goto cD
	}
	fx = 0
	as = Fn948(m, c, fx, fx)
	a = m.M
	if as != 0 {
		goto cE
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1154
a:
	m0 = m.G1
	Fn780(m, m0+77987, x, m0+2244)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(p)))
	fa = ry
	m1 = r
	m2 = 0
	m3 = s
	fb = p
	m4 = t
	m5 = u
	m6 = v
	m7 = w
cF:
	if 1073741823 < fa {
		goto aI
	}
	m8 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = m8
	if m8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
aI:
	fc = m3
	fd = m1
	fe = m2
	cn = m4
	co = m5
	cp = m6
	cq = m7
cG:
	if cq == 0 {
		goto L
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto L
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < nb {
		goto M
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nc
	if nc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if co == 0 {
		goto N
	}
	nd = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nd {
		goto N
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ne
	if ne != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
N:
	if cn == 0 {
		goto O
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nf {
		goto O
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ng
	if ng != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if fc == 0 {
		dA = fd
		dB = fe
		goto P
	}
	dx = fc
	dy = fd
	dz = fe
cH:
	nh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nh {
		dA = dy
		dB = dz
		goto P
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = ni
	if ni != 0 {
		dA = dy
		dB = dz
		goto P
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dy
	dB = dz
P:
	m.G0 = dA + 144
	return dB
r:
	if aA == 0 {
		goto Q
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mY {
		goto Q
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mZ
	if mZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	r = dp
	s = dq
	p = dr
	t = ds
	u = dt
	v = dw
	w = du
	x = dv
	goto a
aJ:
	mW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mW {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mX
	if mX != 0 {
		dp = df
		dq = dg
		dr = dh
		aA = di
		ds = dj
		dt = dk
		du = dl
		dv = dm
		dw = dn
		goto r
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dp = df
	dq = dg
	dr = dh
	aA = di
	ds = dj
	dt = dk
	du = dl
	dv = dm
	dw = dn
	goto r
s:
	if cm == 0 {
		dp = cd
		dq = ce
		dr = cf
		aA = cg
		ds = ch
		dt = ci
		du = cj
		dv = ck
		dw = cl
		goto r
	}
	df = cd
	dg = ce
	dh = cf
	di = cg
	dj = ch
	dk = ci
	dl = cj
	dm = ck
	dn = cl
	do = cm
	goto aJ
aK:
	mU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mU {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mV
	if mV != 0 {
		cd = c4
		ce = c6
		cf = c7
		cg = c8
		ch = c9
		ci = da
		cj = db
		ck = dc
		cl = dd
		cm = de
		goto s
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	cd = c4
	ce = c6
	cf = c7
	cg = c8
	ch = c9
	ci = da
	cj = db
	ck = dc
	cl = dd
	cm = de
	goto s
g:
	if a9 == 0 {
		cd = b
		ce = ba
		cf = d
		cg = bb
		ch = f
		ci = bc
		cj = bd
		ck = be
		cl = bf
		cm = bg
		goto s
	}
	c4 = b
	c5 = a9
	c6 = ba
	c7 = d
	c8 = bb
	c9 = f
	da = bc
	db = bd
	dc = be
	dd = bf
	de = bg
	goto aK
R:
	mS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mS {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mT
	if mT != 0 {
		a9 = b4
		ba = b5
		bb = b6
		bc = b8
		bd = b9
		be = ca
		bf = cb
		bg = cc
		goto g
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	a9 = b4
	ba = b5
	bb = b6
	bc = b8
	bd = b9
	be = ca
	bf = cb
	bg = cc
	goto g
h:
	if a3 == 0 {
		a9 = a0
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		bg = a8
		goto g
	}
	b4 = a0
	b5 = a1
	b6 = a2
	b7 = a3
	b8 = a4
	b9 = a5
	ca = a6
	cb = a7
	cc = a8
	goto R
t:
	mQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mQ {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mR
	if mR != 0 {
		a0 = aR
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
	goto h
aL:
	mP = 0
	aQ = mJ
	aR = mP
	aS = c
	aT = mK
	aU = mL
	aV = mM
	aW = e
	aX = mN
	aY = mO
	aZ = mP
	goto t
aM:
	mI = 0
	mJ = mG
	mK = mI
	mL = mI
	mM = g
	mN = mH
	mO = h
	goto aL
aN:
	mG = as
	mH = 1154
	goto aM
S:
	c4 = b
	c5 = q
	c6 = c
	c7 = d
	c8 = e8
	c9 = f
	da = g
	db = e
	dc = e9
	dd = h
	de = 0
	goto aK
aO:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mB {
		goto aP
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	if mC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	ru = Fn1035(m)
	a = m.M
	if ru != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mA
	mD = m.G1
	if az != 0 {
		goto cJ
	}
	mE = 29282
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mD + mE
	rv = m.G34
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, mD+56102, b+32)
	a = m.M
cI:
	mF = 0
	a0 = mF
	a1 = c
	a2 = 0
	a3 = az
	a4 = g
	a5 = e
	a6 = 1155
	a7 = h
	a8 = mF
	goto h
aQ:
	r = b
	s = Y
	p = d
	t = f
	u = g
	v = h
	w = z
	x = 1156
	goto a
K:
	mz = m.G1
	Fn780(m, mz+77987, 1152, mz+2244)
	a = m.M
	dx = l0
	dy = b
	dz = 0
	goto cH
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cL
	}
	nm = m.G20
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, fi, nn)
	a = m.M
	if no == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	fj = Fn783(m, dC)
	a = m.M
	if fj == 0 {
		goto K
	}
	Z = fj
	goto aF
cz:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fk {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fk + 1
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fl {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fl + 1
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bi = dD
	aB = dE
	fo = b + 132
	fp = 1
	goto cA
cB:
	fv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= fv {
		fw = fv
		goto cC
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1153
	goto a
T:
	q9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ra = m.G32
	if q9 == ra {
		goto cO
	}
	bZ = am
	lV = -2147483647
	aP = 0
	lW = an
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	q = Fn772(m, bZ, lW, lV)
	a = m.M
	if aP == 0 {
		goto U
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lX {
		goto U
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lY
	if lY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	lZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lZ {
		goto aS
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = l1
	if l1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	if q != 0 {
		goto cQ
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
aT:
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	if fV != 0 {
		goto cR
	}
	bP = 1
u:
	jT = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[14])))
	es = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[16])))
	p6 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, p5, es, p6)
	a = m.M
	if bQ == 0 {
		goto cS
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jU {
		ah = bQ
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jU + 1
	ah = bQ
aV:
	qa = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qb = m.G32
	if qa == qb {
		goto cT
	}
	j1 = -2147483646
	bR = ah
	aJ = 0
	j2 = an
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qd
	aK = Fn772(m, bR, j2, j1)
	a = m.M
	if aJ == 0 {
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto V
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j4
	if j4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j5 {
		goto aW
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j6
	if j6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aW:
	if aK == 0 {
		goto i
	}
	O = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if O != 0 {
		goto cV
	}
	mG = aK
	mH = 1181
	goto aM
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if fT <= 1073741823 {
		goto cW
	}
	fc = c
	fd = b
	fe = d
	cn = f
	co = g
	cp = h
	cq = e
	goto cG
cE:
	fy = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[14])))
	dF = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[18])))
	nw = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dF, nw)
	a = m.M
	if bj == 0 {
		goto cX
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		at = bj
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
	at = bj
aX:
	fC = 0
	fD = m.Env.PySequence_Contains(m, at, as)
	a = m.M
	if fC <= fD {
		goto cY
	}
	fE = 0
	aQ = as
	aR = at
	aS = c
	aT = fC
	aU = fE
	aV = g
	aW = e
	aX = 1154
	aY = h
	aZ = fE
	goto t
cX:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cZ
	}
	nx = m.G20
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, fA, ny)
	a = m.M
	if nz == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fB = Fn783(m, dF)
	a = m.M
	if fB == 0 {
		goto aN
	}
	at = fB
	goto aX
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fF {
		goto aY
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fG
	if fG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	fH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	if fD != 1 {
		goto c0
	}
	fJ = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[19])))
	nB = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nA, dG, nB)
	a = m.M
	if bk == 0 {
		goto c1
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fK {
		am = bk
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fK + 1
	am = bk
	goto T
c0:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
c2:
	fO = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, nG, b+132, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if Q != 0 {
		goto c3
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1159
	goto a
c1:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL == 0 {
		goto a1
	}
	nC = m.G20
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_GivenExceptionMatches(m, fL, nD)
	a = m.M
	if nE != 0 {
		goto c4
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
a1:
	fM = Fn783(m, dG)
	a = m.M
	if fM != 0 {
		am = fM
		goto T
	}
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1155
	goto a
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
c3:
	nH = m.G26
	if Q == nH {
		goto a2
	}
	nI = m.G14
	if Q == nI {
		goto a2
	}
	nJ = m.G5
	if Q != nJ {
		goto c5
	}
a2:
	nK = m.G26
	fV = base.B2i32(Q == nK)
	goto aT
c5:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if fR <= fS {
		fV = fS
		goto aT
	}
	a9 = Q
	ba = c
	bb = 0
	bc = g
	bd = e
	be = 1159
	bf = h
	bg = fR
	goto g
cW:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	fa = fU
	m1 = b
	m2 = d
	m3 = c
	fb = d
	m4 = f
	m5 = g
	m6 = h
	m7 = e
	goto cF
a3:
	if eR == 0 {
		a0 = eS
		a1 = eT
		a2 = eU
		a3 = eV
		a4 = eW
		a5 = eX
		a6 = eY
		a7 = eZ
		a8 = e0
		goto h
	}
	aQ = eR
	aR = eS
	aS = eT
	aT = eU
	aU = eV
	aV = eW
	aW = eX
	aX = eY
	aY = eZ
	aZ = e0
	goto t
W:
	lK = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = cs
	if cZ == 0 {
		goto X
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		goto X
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lM
	if lM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
X:
	if B == 0 {
		goto Y
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lN {
		goto Y
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lO
	if lO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	if C == 0 {
		goto Z
	}
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto Z
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	eR = eP
	eS = eJ
	eT = eK
	eU = eL
	eV = eM
	eW = g
	eX = eQ
	eY = eN
	eZ = h
	e0 = eO
	goto a3
v:
	eJ = cT
	eK = c
	eL = cU
	eM = cV
	eN = cW
	eO = cX
	eP = cY
	eQ = e
	goto W
a4:
	lJ = 0
	cT = lJ
	cU = ar
	cV = U
	cW = 1162
	cX = lJ
	cY = j
	goto v
cR:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(A)+92))
	dH = nL
c6:
	au = *(*int32)(unsafe.Add(a, uint32(dH)))
	if au == 0 {
		goto c7
	}
	nM = m.G5
	if au != nM {
		goto c8
	}
c7:
	fY = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if fY != 0 {
		dH = fY
		goto c6
	}
	dI = 0
	cs = dI
	B = dI
	C = dI
c9:
	f1 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[14])))
	dK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[22])))
	nP = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dK, nP)
	a = m.M
	if bl == 0 {
		goto da
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f2 {
		aa = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f2 + 1
	aa = bl
a5:
	nT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nU = m.G32
	if nT == nU {
		goto db
	}
	aC = 0
	bm = aa
	f9 = -2147483646
	ga = an
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nW
	k = Fn772(m, bm, ga, f9)
	a = m.M
	if aC == 0 {
		goto aa
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aa
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gd {
		goto a6
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ge
	if ge != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a6:
	if k == 0 {
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nX = m.G13
	if gf == nX {
		goto dd
	}
	nY = m.G11
	if gf != nY {
		goto de
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != 2 {
		bn = gg
		goto a7
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gi {
		gj = gh
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gi + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gj = nZ
df:
	dN = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gk <= 1073741823 {
		dP = dN
		gr = gk
		gs = ct
		goto a8
	}
	bo = dN
	bp = ct
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		R = bo
		y = bp
		goto w
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu == 0 {
		gz = bo
		gA = k
		gB = bp
		goto ba
	}
	R = bo
	y = bp
w:
	if e == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	ao = 0
	gG = m.Env.PyObject_Size(m, d)
	a = m.M
	if gG != -1 {
		goto dg
	}
	aw = 0
	ax = ao
	ay = 1170
e:
	bz = aw
	bA = ax
	bB = ay
	bC = 0
x:
	ii = bz
	ij = bA
	ik = bB
	il = 0
	im = bC
dh:
	eJ = 0
	eK = R
	eL = ii
	eM = ij
	eN = ik
	eO = il
	eP = im
	eQ = y
	goto W
c8:
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ + 1
di:
	dJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < f0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = f0 + 1
dj:
	nN = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cs = au
	B = dJ
	C = nN
	goto c9
c:
	ar = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if ar != 0 {
		goto dk
	}
	iA = 0
	U = iA
	j = iA
ac:
	iD = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[14])))
	d3 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[24])))
	po = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, pn, d3, po)
	a = m.M
	if bG == 0 {
		goto dl
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iE {
		n = bG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iE + 1
	n = bG
bc:
	if j == n {
		cF = 1
		goto ad
	}
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	if -1 < pt {
		goto ae
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pu&64 == 0 {
		goto ae
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if -1 < iH {
		goto bd
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if pw&64 == 0 {
		goto bd
	}
	iI = 1
	if j == n {
		bH = iI
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if d4 == 0 {
		goto dm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if 1 <= iJ {
		goto dn
	}
	iN = 0
do:
	cF = iN
ad:
	iV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
be:
	if ar == 0 {
		goto bf
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if pF == U {
		goto bf
	}
	pG = m.Env.PyException_SetTraceback(m, ar, U)
	a = m.M
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = ar
	if cG == 0 {
		goto af
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iX {
		goto af
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iY
	if iY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iZ {
		goto ag
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i0
	if i0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if U == 0 {
		goto ah
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto ah
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	F = *(*int32)(unsafe.Add(a, uint32(A)+88))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = i3
	if cF == i3 {
		goto dp
	}
	ef = 0
	if F == ef {
		V = ef
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i4 {
		V = ef
		goto f
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i5
	i6 = 0
	if i5 != 0 {
		V = i6
		goto f
	}
	jK = F
	jL = i6
dq:
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	V = jL
f:
	jM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = cs
	if cL == 0 {
		goto ai
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jN {
		goto ai
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jO
	if jO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ai:
	if B == 0 {
		goto aj
	}
	jP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jP {
		goto aj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jQ
	if jQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if C == 0 {
		bP = V
		goto u
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		bP = V
		goto u
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		bP = V
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bP = V
	goto u
da:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dr
	}
	nQ = m.G20
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, f3, nR)
	a = m.M
	if nS == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	f4 = Fn783(m, dK)
	a = m.M
	if f4 == 0 {
		goto c
	}
	aa = f4
	goto a5
db:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < f5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = f5 + 1
ds:
	f6 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < f6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = f6 + 1
dt:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto bg
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	aC = dM
	bm = dL
	f9 = 3
	ga = b + 132
	goto dc
bh:
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
	goto c
y:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto c
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto c
	}
	iz = k
	goto bh
bi:
	it = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	if bD == 0 {
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iv {
		goto c
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iw
	if iw != 0 {
		goto c
	}
	iz = bD
	goto bh
bk:
	io = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bl:
	pj = Fn1035(m)
	a = m.M
	if pj != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = in
	iq = m.G1
	if ab != 0 {
		goto dv
	}
	ir = 29282
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	pk = m.G34
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = m.Env.PyErr_Format(m, pl, iq+56102, b+112)
	a = m.M
du:
	is = 0
	if ab == is {
		goto c
	}
	bD = is
	goto bi
ak:
	aw = 0
	ax = ao
	ay = d2
	goto e
bm:
	eJ = ic
	eK = R
	eL = id
	eM = ie
	eN = ig
	eO = 0
	eP = ih
	eQ = y
	goto W
bn:
	ib = 0
	ic = h9
	id = ib
	ie = ao
	ig = ia
	ih = ib
	goto bm
z:
	bz = 0
	bA = ao
	bB = cC
	bC = cD
	goto x
bo:
	bz = h6
	bA = 0
	bB = h7
	bC = h8
	goto x
bp:
	aw = 0
	ax = ao
	ay = 1177
	goto e
bq:
	aw = h5
	ax = 0
	ay = 1179
	goto e
dx:
	h3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h3 {
		goto br
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h4
	if h4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	bD = J
	goto bi
ba:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	R = gz
	y = gB
	goto w
de:
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if J == 0 {
		goto y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gv {
		goto bs
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gw
	if gw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bs:
	n7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(n7)+112))
	ab = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ab != 0 {
		goto dy
	}
	in = 0
	goto bk
a8:
	*(*int32)(unsafe.Add(a, uint32(dP))) = gr + 1
	bo = dP
	bp = gs
	goto a9
dz:
	cu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gp + 1
dA:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741824 <= gq {
		bo = dO
		bp = cu
		goto a9
	}
	dP = dO
	gr = gq
	gs = cu
	goto a8
a7:
	if bn < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	n0 = m.G1
	n1 = m.G34
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, n0+107363, b+80)
	a = m.M
	goto y
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gl == 2 {
		goto dz
	}
	bn = gl
	goto a7
dB:
	if bn < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	gm = m.G1
	if bn == 1 {
		goto dC
	}
	gn = 29282
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm + gn
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, gm+56102, b+96)
	a = m.M
	goto y
dC:
	gn = 107899
	goto dD
dy:
	av = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if av == 0 {
		in = 1
		goto bk
	}
	n8 = m.T0[dQ].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	n9 = Fn1038(m, n8, 2)
	a = m.M
	if n9 < 0 {
		goto dx
	}
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		R = av
		y = ab
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		R = av
		y = ab
		goto w
	}
	gz = av
	gA = J
	gB = ab
	goto ba
dg:
	if gG < 1 {
		goto bt
	}
	cv = 1171
	ap = Fn948(m, d, -1, 1)
	a = m.M
	if ap == 0 {
		d2 = cv
		goto ak
	}
	oa = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[25])))
	ob = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gI == 0 {
		goto dE
	}
	oc = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, ap, gH)
	a = m.M
	D = oc
dF:
	if D == 0 {
		h9 = ap
		ia = cv
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gJ {
		goto bu
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gK
	if gK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	oe = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[26])))
	of = m.G5
	if bq != of {
		goto dG
	}
	og = m.G5
	if D != og {
		goto A
	}
	br = 0
B:
	gO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gO {
		goto bv
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gP
	if gP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	if br == 0 {
		goto bt
	}
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[27])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gR == 0 {
		goto dH
	}
	os = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	l = os
dI:
	aD = 1172
	if l == 0 {
		d2 = aD
		goto ak
	}
	gS = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[14])))
	dT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[28])))
	ov = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dT, ov)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gT {
		ad = bs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT + 1
	ad = bs
bw:
	oz = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[29])))
	oA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gX == 0 {
		goto dK
	}
	oB = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ad, gW)
	a = m.M
	ae = oB
dL:
	if ae != 0 {
		goto dM
	}
	ii = 0
	ij = ao
	ik = aD
	il = ad
	im = l
	goto dh
d:
	pd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = m.G11
	if pd != pe {
		goto dN
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hR <= cz {
		goto bx
	}
	if cz <= hR>>1 {
		goto bx
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hS + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cz<<2))) = y
C:
	hW = *(*int32)(unsafe.Add(a, uint32(A)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cs
	if cB == 0 {
		goto al
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
al:
	if B == 0 {
		goto am
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if C == 0 {
		c = R
		e = y
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h1 {
		c = R
		e = y
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h2
	if h2 != 0 {
		c = R
		e = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = R
	e = y
	goto b
by:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
bt:
	hm = m.Env.PyObject_Size(m, d)
	a = m.M
	if hm != -1 {
		goto dP
	}
	aw = 0
	ax = ao
	ay = 1175
	goto e
dE:
	od = m.Env.PyObject_GetAttr(m, ap, gH)
	a = m.M
	D = od
	goto dF
dQ:
	op = m.Env.PyUnicode_Equal(m, D, bq)
	a = m.M
	br = base.B2i32(op == 0)
	goto B
A:
	ac = m.Env.PyObject_RichCompare(m, D, bq, int32(3))
	a = m.M
	if ac == 0 {
		cC = cv
		cD = D
		goto z
	}
	ok = m.G26
	if ac == ok {
		goto bz
	}
	ol = m.G14
	if ac == ol {
		goto bz
	}
	om = m.G5
	if ac != om {
		goto dR
	}
bz:
	on = m.G26
	dS = base.B2i32(ac == on)
dS:
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto bA
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bA:
	gN = 0
	if gN <= dS {
		br = dS
		goto B
	}
	h6 = gN
	h7 = cv
	h8 = D
	goto bo
dG:
	dR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oh = m.G25
	if dR == oh {
		goto A
	}
	oi = m.G27
	if dR != oi {
		goto dT
	}
	if D != bq {
		goto A
	}
	br = 0
	goto B
dT:
	oj = m.G33
	if dR != oj {
		goto A
	}
	if D != bq {
		goto dQ
	}
	br = 0
	goto B
dR:
	oo = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	dS = oo
	goto dS
dH:
	ot = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	l = ot
	goto dI
dJ:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dU
	}
	ow = m.G20
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gU, ox)
	a = m.M
	if oy == 0 {
		cC = aD
		cD = l
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	gV = Fn783(m, dT)
	a = m.M
	if gV == 0 {
		cC = aD
		cD = l
		goto z
	}
	ad = gV
	goto bw
dK:
	oC = m.Env.PyObject_GetAttr(m, ad, gW)
	a = m.M
	ae = oC
	goto dL
dM:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto bB
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	oD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	oE = m.G32
	if oD == oE {
		goto dV
	}
	g4 = -2147483647
	bt = ae
	aE = 0
	g5 = an
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oG
	S = Fn772(m, bt, g5, g4)
	a = m.M
	if aE == 0 {
		goto an
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g6 {
		goto an
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g7
	if g7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto bC
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g9
	if g9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	if S != 0 {
		goto dX
	}
	ha = 0
	bz = ha
	bA = ha
	bB = aD
	bC = l
	goto x
dV:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < g0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = g0 + 1
dY:
	g1 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < g1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = g1 + 1
dZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g2 {
		goto bD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g3
	if g3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	g4 = 2
	bt = dU
	aE = dV
	g5 = b + 132
	goto dW
dX:
	oH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oI = m.G11
	if oH != oI {
		goto d0
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hb <= cw {
		goto bE
	}
	if cw <= hb>>1 {
		goto bE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hc {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hc + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cw + 1
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oJ+cw<<2))) = S
D:
	hi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hi {
		goto bF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hj
	if hj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl == 0 {
		hQ = S
		goto by
	}
	goto d
d2:
	hg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hg {
		goto D
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh
	if hh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto D
bG:
	ic = S
	id = hf
	ie = 0
	ig = aD
	ih = l
	goto bm
d0:
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	he = 0
	cx = m.Env.PyObject_VectorcallMethod(m, oM, b+132, int32(-2147483646), he)
	a = m.M
	if cx != 0 {
		goto d2
	}
	hf = he
	goto bG
bE:
	hd = 0
	oK = m.Env.PyList_Append(m, l, S)
	a = m.M
	if oK < hd {
		hf = hd
		goto bG
	}
	goto D
dP:
	if hm < 2 {
		goto d
	}
	cy = 1176
	aq = Fn948(m, d, -2, 1)
	a = m.M
	if aq == 0 {
		d2 = cy
		goto ak
	}
	oN = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[25])))
	oO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if ho == 0 {
		goto d3
	}
	oP = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aq, hn)
	a = m.M
	E = oP
d4:
	if E == 0 {
		h9 = aq
		ia = cy
		goto bn
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hp {
		goto bH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hq
	if hq != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bH:
	oR = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[32])))
	oS = m.G5
	if bu != oS {
		goto d5
	}
	oT = m.G5
	if E != oT {
		goto E
	}
	bv = 1
F:
	hu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hu {
		goto bI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hv
	if hv != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bI:
	if bv == 0 {
		goto d
	}
	hw = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[14])))
	dY = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[33])))
	o4 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, o3, dY, o4)
	a = m.M
	if bw == 0 {
		goto d6
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hx {
		T = bw
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hx + 1
	T = bw
bJ:
	bx = Fn948(m, d, -1, 1)
	a = m.M
	if bx != 0 {
		goto d7
	}
	aw = T
	ax = ao
	ay = 1178
	goto e
d3:
	oQ = m.Env.PyObject_GetAttr(m, aq, hn)
	a = m.M
	E = oQ
	goto d4
d8:
	o2 = m.Env.PyUnicode_Equal(m, E, bu)
	a = m.M
	bv = base.B2i32(o2 != 0)
	goto F
E:
	af = m.Env.PyObject_RichCompare(m, E, bu, int32(2))
	a = m.M
	if af == 0 {
		cC = cy
		cD = E
		goto z
	}
	oX = m.G26
	if af == oX {
		goto bK
	}
	oY = m.G14
	if af == oY {
		goto bK
	}
	oZ = m.G5
	if af != oZ {
		goto d9
	}
bK:
	o0 = m.G26
	dX = base.B2i32(af == o0)
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hr {
		goto bL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hs
	if hs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bL:
	ht = 0
	if dX < ht {
		h6 = ht
		h7 = cy
		h8 = E
		goto bo
	}
	bv = dX
	goto F
d5:
	dW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G25
	if dW == oU {
		goto E
	}
	oV = m.G27
	if dW != oV {
		goto eb
	}
	if E != bu {
		goto E
	}
	bv = 1
	goto F
eb:
	oW = m.G33
	if dW != oW {
		goto E
	}
	if E != bu {
		goto d8
	}
	bv = 1
	goto F
d9:
	o1 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	dX = o1
	goto ea
d6:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto ec
	}
	o5 = m.G20
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_GivenExceptionMatches(m, hy, o6)
	a = m.M
	if o7 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hz = Fn783(m, dY)
	a = m.M
	if hz == 0 {
		goto bp
	}
	T = hz
	goto bJ
d7:
	o8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = m.G32
	if o8 == o9 {
		goto ed
	}
	hE = -2147483646
	aF = 0
	by = T
	hF = an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pb
	aG = Fn772(m, by, hF, hE)
	a = m.M
	if aF == 0 {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ao:
	hI = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hI {
		goto bM
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hJ
	if hJ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hK {
		goto bN
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hL
	if hL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bN:
	hM = 1177
	hN = 0
	if aG != 0 {
		goto ef
	}
	aw = hN
	ax = 0
	ay = hM
	goto e
ed:
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hA {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hA + 1
eg:
	hB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hB + 1
eh:
	hC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hC {
		goto bO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hD
	if hD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	hE = 3
	aF = d0
	by = dZ
	hF = b + 132
	goto ee
ef:
	pc = Fn1016(m, d, -1, aG, 1)
	a = m.M
	if !(0 <= pc) {
		bz = hN
		bA = 0
		bB = hM
		bC = aG
		goto x
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hO {
		goto d
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hP
	if hP != 0 {
		goto d
	}
	hQ = aG
	goto by
dN:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	d1 = 0
	cA = m.Env.PyObject_VectorcallMethod(m, pi, b+132, int32(-2147483646), d1)
	a = m.M
	if cA == d1 {
		h5 = d1
		goto bq
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hU {
		goto C
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hV
	if hV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto C
bx:
	hT = 0
	pg = m.Env.PyList_Append(m, d, y)
	a = m.M
	if hT <= pg {
		goto C
	}
	h5 = hT
	goto bq
dv:
	ir = 107899
	goto dw
dk:
	bE = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iB {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iB + 1
ei:
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bF == 0 {
		U = 0
		j = bE
		goto ac
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iC {
		U = bF
		j = bE
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iC + 1
	U = bF
	j = bE
	goto ac
dl:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto ej
	}
	pp = m.G20
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, iF, pq)
	a = m.M
	if pr == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	iG = Fn783(m, d3)
	a = m.M
	if iG == 0 {
		goto a4
	}
	n = iG
	goto bc
ae:
	pE = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	cF = pE
	goto ad
bd:
	if iH&67108864 == 0 {
		goto ae
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= d8 {
		goto ek
	}
	ee = 0
bP:
	cF = ee
	goto ad
j:
	iN = bH
	goto do
dm:
	d7 = j
el:
	if d7 == 0 {
		goto em
	}
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+128))
	if iM != n {
		d7 = iM
		goto el
	}
	bH = iI
	goto j
dn:
	d5 = d4 + 16
	d6 = iJ + -1
en:
	iK = *(*int32)(unsafe.Add(a, uint32(d5)))
	iL = base.B2i32(iK == n)
	if iK == n {
		bH = iL
		goto j
	}
	if d6 != 0 {
		d5 = d5 + 4
		d6 = d6 + -1
		goto en
	}
	bH = iL
	goto j
em:
	px = m.G23
	bH = base.B2i32(n == px)
	goto j
ek:
	d9 = n + 16
	iO = d8
eo:
	py = *(*int32)(unsafe.Add(a, uint32(d9)))
	if j == py {
		goto ep
	}
	iP = iO + -1
	if iP != 0 {
		d9 = d9 + 4
		iO = iP
		goto eo
	}
	ea = 0
eq:
	aH = *(*int32)(unsafe.Add(a, uint32(n+16+ea<<2)))
	pz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+84))
	if -1 < pA {
		goto k
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if pB&64 == 0 {
		goto k
	}
	cE = 1
	if j == aH {
		bI = cE
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eb == 0 {
		goto er
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if iQ < 1 {
		goto k
	}
	ec = eb + 16
	iR = iQ
es:
	pC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if pC == aH {
		bI = cE
		goto l
	}
	iS = iR + -1
	if iS == 0 {
		goto k
	}
	ec = ec + 4
	iR = iS
	goto es
ep:
	ee = 1
	goto bP
l:
	ee = bI
	goto bP
et:
	bI = 0
	goto l
k:
	iU = ea + 1
	if iU != d8 {
		ea = iU
		goto eq
	}
	goto et
er:
	ed = j
eu:
	if ed == 0 {
		goto ev
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if iT != aH {
		ed = iT
		goto eu
	}
	bI = cE
	goto l
ev:
	pD = m.G23
	if aH == pD {
		bI = cE
		goto l
	}
	goto k
dp:
	if F != 0 {
		goto ew
	}
	i7 = 0
	i = i7
	N = i7
ap:
	ja = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[14])))
	eg = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[28])))
	pI = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pH, eg, pI)
	a = m.M
	if bL == 0 {
		goto ex
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jb {
		ag = bL
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jb + 1
	ag = bL
bQ:
	pM = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[34])))
	pN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if jf == 0 {
		goto ey
	}
	pO = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, ag, je)
	a = m.M
	o = pO
ez:
	if o != 0 {
		goto eA
	}
	cT = ag
	cU = F
	cV = i
	cW = 1164
	cX = 0
	cY = N
	goto v
ew:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i8 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i8 + 1
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bK == 0 {
		i = bJ
		N = 0
		goto ap
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i9 {
		i = bJ
		N = bK
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = i9 + 1
	i = bJ
	N = bK
	goto ap
bR:
	jJ = 0
	cT = jJ
	cU = F
	cV = i
	cW = 1164
	cX = jJ
	cY = N
	goto v
ex:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto eC
	}
	pJ = m.G20
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, jc, pK)
	a = m.M
	if pL == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	jd = Fn783(m, eg)
	a = m.M
	if jd == 0 {
		goto bR
	}
	ag = jd
	goto bQ
ey:
	pP = m.Env.PyObject_GetAttr(m, ag, je)
	a = m.M
	o = pP
	goto ez
eA:
	jg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jg {
		goto bS
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jh
	if jh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bS:
	if i == o {
		cI = 1
		goto aq
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < pR {
		goto ar
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if pS&64 == 0 {
		goto ar
	}
	pT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(pT)+84))
	if -1 < ji {
		goto bT
	}
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if pU&64 == 0 {
		goto bT
	}
	jj = 1
	if i == o {
		bM = jj
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eh == 0 {
		goto eD
	}
	jk = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if 1 <= jk {
		goto eE
	}
	jo = 0
eF:
	cI = jo
aq:
	jw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jw {
		goto bU
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jx
	if jx != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bU:
	if F == 0 {
		goto bV
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if p3 == N {
		goto bV
	}
	p4 = m.Env.PyException_SetTraceback(m, F, N)
	a = m.M
bV:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = F
	if cJ == 0 {
		goto as
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jy {
		goto as
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jz
	if jz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
as:
	if i == 0 {
		goto at
	}
	jA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jA {
		goto at
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jB
	if jB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	if N == 0 {
		goto au
	}
	jC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jC {
		goto au
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jD
	if jD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	if cI != 0 {
		goto eG
	}
	bO = 0
	cT = bO
	cU = bO
	cV = bO
	cW = 1161
	cX = bO
	cY = bO
	goto v
ar:
	p2 = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	cI = p2
	goto aq
bT:
	if ji&67108864 == 0 {
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= el {
		goto eH
	}
	er = 0
bW:
	cI = er
	goto aq
m:
	jo = bM
	goto eF
eD:
	ek = i
eI:
	if ek == 0 {
		goto eJ
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ek)+128))
	if jn != o {
		ek = jn
		goto eI
	}
	bM = jj
	goto m
eE:
	ei = eh + 16
	ej = jk + -1
eK:
	jl = *(*int32)(unsafe.Add(a, uint32(ei)))
	jm = base.B2i32(jl == o)
	if jl == o {
		bM = jm
		goto m
	}
	if ej != 0 {
		ei = ei + 4
		ej = ej + -1
		goto eK
	}
	bM = jm
	goto m
eJ:
	pV = m.G23
	bM = base.B2i32(o == pV)
	goto m
eH:
	em = o + 16
	jp = el
eL:
	pW = *(*int32)(unsafe.Add(a, uint32(em)))
	if i == pW {
		goto eM
	}
	jq = jp + -1
	if jq != 0 {
		em = em + 4
		jp = jq
		goto eL
	}
	en = 0
eN:
	aI = *(*int32)(unsafe.Add(a, uint32(o+16+en<<2)))
	pX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	if -1 < pY {
		goto n
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if pZ&64 == 0 {
		goto n
	}
	cH = 1
	if i == aI {
		bN = cH
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eo == 0 {
		goto eO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if jr < 1 {
		goto n
	}
	ep = eo + 16
	js = jr
eP:
	p0 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if p0 == aI {
		bN = cH
		goto o
	}
	jt = js + -1
	if jt == 0 {
		goto n
	}
	ep = ep + 4
	js = jt
	goto eP
eM:
	er = 1
	goto bW
o:
	er = bN
	goto bW
eQ:
	bN = 0
	goto o
n:
	jv = en + 1
	if jv != el {
		en = jv
		goto eN
	}
	goto eQ
eO:
	eq = i
eR:
	if eq == 0 {
		goto eS
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if ju != aI {
		eq = ju
		goto eR
	}
	bN = cH
	goto o
eS:
	p1 = m.G23
	if aI == p1 {
		bN = cH
		goto o
	}
	goto n
eG:
	cK = *(*int32)(unsafe.Add(a, uint32(A)+88))
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = jE
	jF = 1
	if cK == jE {
		V = jF
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jG {
		V = jF
		goto f
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jH
	jI = 1
	if jH == 0 {
		jK = cK
		jL = jI
		goto dq
	}
	V = jI
	goto f
eT:
	ki = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ki {
		goto bX
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kj
	if kj != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bX:
	if h == 0 {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if g == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if bP == 0 {
		goto bY
	}
	ko = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[14])))
	ew = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[35])))
	qn = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ew, qn)
	a = m.M
	if bS == 0 {
		goto eU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kp {
		ai = bS
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kp + 1
	ai = bS
bZ:
	qr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[36])))
	qs = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if kt == 0 {
		goto eV
	}
	qt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, ai, ks)
	a = m.M
	aj = qt
eW:
	if aj != 0 {
		goto eX
	}
	ex = 0
	b4 = ex
	b5 = c
	b6 = ex
	b7 = ai
	b8 = W
	b9 = e
	ca = 1188
	cb = K
	cc = ex
	goto R
i:
	r = b
	s = c
	p = d
	t = f
	u = g
	v = h
	w = e
	x = 1181
	goto a
cS:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto eY
	}
	p7 = m.G20
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_GivenExceptionMatches(m, jV, p8)
	a = m.M
	if p9 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jW = Fn783(m, es)
	a = m.M
	if jW == 0 {
		goto i
	}
	ah = jW
	goto aV
cT:
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jX {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = jX + 1
eZ:
	jY = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jY {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jY + 1
e0:
	jZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jZ {
		goto b0
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j0
	if j0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	j1 = 3
	bR = et
	aJ = eu
	j2 = b + 132
	goto cU
cV:
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j7 {
		goto b1
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j8
	if j8 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b1:
	qe = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+112))
	K = m.T0[qf].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if K == 0 {
		goto e1
	}
	W = m.Env.PySequence_List(m, O)
	a = m.M
	if W != 0 {
		goto eT
	}
	j9 = 0
	b4 = j9
	b5 = c
	b6 = O
	b7 = K
	b8 = g
	b9 = e
	ca = 1181
	cb = h
	cc = j9
	goto R
e1:
	ka = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ka {
		goto b2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kb
	if kb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b2:
	ev = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	if kc == 0 {
		goto p
	}
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	if kd == 0 {
		goto p
	}
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = Fn804(m, kd, qh)
	a = m.M
	if qi == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ev)+88))
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(ev)+88)) = ke
	if cM == ke {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kf {
		goto p
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kg
	if kg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh + 29282
	qj = m.G34
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, kh+56102, b+48)
	a = m.M
	goto i
G:
	k6 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[14])))
	eD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[37])))
	qM = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qL, eD, qM)
	a = m.M
	if bV == 0 {
		goto e2
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		ak = bV
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = k7 + 1
	ak = bV
b3:
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qR = m.G32
	if qQ == qR {
		goto e3
	}
	bW = ak
	le = -2147483646
	aN = 0
	lf = an
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qT
	I = Fn772(m, bW, lf, le)
	a = m.M
	if aN == 0 {
		goto ax
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto ax
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	li = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < li {
		goto b4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
b4:
	if I != 0 {
		goto e5
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
bY:
	G = W
	H = K
	goto G
ay:
	r = b
	s = c
	p = d
	t = f
	u = W
	v = K
	w = e
	x = eC
	goto a
az:
	eC = 1188
	goto ay
eU:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto e6
	}
	qo = m.G20
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, kq, qp)
	a = m.M
	if qq == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e6:
	kr = Fn783(m, ew)
	a = m.M
	if kr == 0 {
		goto az
	}
	ai = kr
	goto bZ
eV:
	qu = m.Env.PyObject_GetAttr(m, ai, ks)
	a = m.M
	aj = qu
	goto eW
eX:
	ku = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ku {
		goto b5
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kv
	if kv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b5:
	qv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	qw = m.G32
	if qv == qw {
		goto e7
	}
	kA = -2147483647
	bT = aj
	aL = 0
	kB = an
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	X = Fn772(m, bT, kB, kA)
	a = m.M
	if aL == 0 {
		goto aA
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kC {
		goto aA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kD
	if kD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b6:
	if X == 0 {
		goto az
	}
	qx = m.G26
	if X == qx {
		goto b7
	}
	qy = m.G14
	if X == qy {
		goto b7
	}
	qz = m.G5
	if X != qz {
		goto e9
	}
b7:
	qA = m.G26
	kI = base.B2i32(X == qA)
fa:
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto b8
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b8:
	if kI == 0 {
		goto bY
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kL {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kL + 1
fb:
	kM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, qC, b+132, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b9
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b9:
	if aM == 0 {
		goto ca
	}
	P = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	if P != 0 {
		goto fc
	}
	kP = 0
	mJ = aM
	mK = kP
	mL = kP
	mM = W
	mN = 1189
	mO = K
	goto aL
e7:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kw + 1
fd:
	kx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kx {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx + 1
fe:
	ky = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ky {
		goto cb
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kz
	if kz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cb:
	kA = 2
	bT = ey
	aL = ez
	kB = b + 132
	goto e8
e9:
	kG = 0
	kH = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if kG <= kH {
		kI = kH
		goto fa
	}
	eA = 0
	eR = X
	eS = eA
	eT = c
	eU = kG
	eV = eA
	eW = W
	eX = e
	eY = 1188
	eZ = K
	e0 = eA
	goto a3
ca:
	eC = 1189
	goto ay
fc:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cc:
	qD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+112))
	bU = m.T0[qE].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bU == 0 {
		goto ff
	}
	cN = m.Env.PySequence_List(m, P)
	a = m.M
	if cN == 0 {
		df = b
		dg = c
		dh = d
		di = bU
		dj = f
		dk = W
		dl = e
		dm = 1189
		dn = K
		do = P
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto cd
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k1
	if k1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cd:
	k2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k2 {
		goto ce
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = k3
	if k3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ce:
	k4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k4 {
		G = cN
		H = bU
		goto G
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k5
	if k5 != 0 {
		G = cN
		H = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	G = cN
	H = bU
	goto G
ff:
	kS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kS {
		goto cf
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kT
	if kT != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	eB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	if kU == 0 {
		goto q
	}
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	if kV == 0 {
		goto q
	}
	qF = m.G15
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = Fn804(m, kV, qG)
	a = m.M
	if qH == 0 {
		goto ca
	}
	cO = *(*int32)(unsafe.Add(a, uint32(eB)+88))
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(eB)+88)) = kW
	if cO == kW {
		goto q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto q
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kZ + 29282
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, kZ+56102, b+64)
	a = m.M
	eC = 1189
	goto ay
e2:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto cg
	}
	qN = m.G20
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, k8, qO)
	a = m.M
	if qP != 0 {
		goto fg
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
cg:
	k9 = Fn783(m, eD)
	a = m.M
	if k9 != 0 {
		ak = k9
		goto b3
	}
	r = b
	s = c
	p = d
	t = f
	u = G
	v = H
	w = e
	x = 1190
	goto a
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
e3:
	eE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < la {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = la + 1
fh:
	lb = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < lb {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = lb + 1
fi:
	lc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lc {
		goto ch
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ld
	if ld != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ch:
	bW = eE
	le = 3
	aN = eF
	lf = b + 132
	goto e4
e5:
	if f == 0 {
		goto aB
	}
	lk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lk {
		goto aB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ll
	if ll != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	lm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[14])))
	eG = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[39])))
	qV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qU, eG, qV)
	a = m.M
	if bX == 0 {
		goto fj
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ln {
		al = bX
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ln + 1
	al = bX
ci:
	qZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q0 = m.G32
	if qZ == q0 {
		goto fk
	}
	bY = al
	aO = 0
	lu = -2147483647
	lv = an
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	cP = Fn772(m, bY, lv, lu)
	a = m.M
	if aO == 0 {
		goto aC
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lw {
		goto aC
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lx
	if lx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aC:
	ly = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ly {
		goto cj
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz
	if lz != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cj:
	if cP == 0 {
		goto aD
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lA {
		goto ck
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lB
	if lB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ck:
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q2 = m.G11
	if q1 != q2 {
		goto fm
	}
	lC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lC <= cQ {
		goto cl
	}
	if cQ <= lC>>1 {
		goto cl
	}
	lD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lD {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = lD + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cQ + 1
	q3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q3+cQ<<2))) = I
H:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[40])))
	cS = m.Env.PyUnicode_Join(m, q8, G)
	a = m.M
	if cS != 0 {
		goto fo
	}
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1193
	goto a
aD:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1191
	goto a
fj:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fp
	}
	qW = m.G20
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, lo, qX)
	a = m.M
	if qY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	lp = Fn783(m, eG)
	a = m.M
	if lp == 0 {
		goto aD
	}
	al = lp
	goto ci
fk:
	eH = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lq {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lq + 1
fq:
	lr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < lr {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = lr + 1
fr:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto cm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lt
	if lt != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cm:
	bY = eH
	aO = eI
	lu = 2
	lv = b + 132
	goto fl
cn:
	r = b
	s = c
	p = d
	t = I
	u = G
	v = H
	w = e
	x = 1192
	goto a
fm:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	lE = 0
	cR = m.Env.PyObject_VectorcallMethod(m, q6, b+132, int32(-2147483646), lE)
	a = m.M
	if cR == lE {
		goto cn
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lF {
		goto H
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lG
	if lG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto H
cl:
	q4 = m.Env.PyList_Append(m, d, I)
	a = m.M
	if 0 <= q4 {
		goto H
	}
	goto cn
fo:
	lH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lH {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lI
	if lI != 0 {
		c = cS
		f = I
		g = G
		h = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = cS
	f = I
	g = G
	h = H
	goto b
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = lR + 1
fs:
	lS = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lS {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = lS + 1
ft:
	lT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lT {
		goto co
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lU
	if lU != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
co:
	bZ = e1
	lV = 2
	aP = e2
	lW = b + 132
	goto cP
cQ:
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rb = m.G13
	if l2 == rb {
		goto fu
	}
	rc = m.G11
	if l2 != rc {
		goto fv
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l3 != 2 {
		b0 = l3
		goto cp
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l5 {
		l6 = l4
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = l5 + 1
	rd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	l6 = rd
fw:
	e3 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if l7 <= 1073741823 {
		e6 = e3
		me = l7
		mf = c0
		goto cq
	}
	b1 = e3
	b2 = c0
cr:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mg {
		Y = b1
		z = b2
		goto I
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mh
	if mh == 0 {
		mn = b1
		mo = q
		mp = b2
		goto cs
	}
	Y = b1
	z = b2
I:
	if e == 0 {
		goto aE
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mq {
		goto aE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mr
	if mr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto ct
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mt
	if mt != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ct:
	ro = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rp = m.G11
	if ro != rp {
		goto fx
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mu <= c2 {
		goto cu
	}
	if c2 <= mu>>1 {
		goto cu
	}
	mv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mv {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = mv + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c2 + 1
	rq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rq+c2<<2))) = z
	c = Y
	e = z
	goto b
cs:
	m.Env.X_Py_Dealloc(m, mo)
	a = m.M
	Y = mn
	z = mp
	goto I
fz:
	mi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mi {
		goto cv
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mj
	if mj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(rl)+112))
	az = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if az != 0 {
		goto fA
	}
	mA = 0
	goto aO
cw:
	e8 = 0
	e9 = 1155
	goto S
fv:
	L = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if L != 0 {
		goto fz
	}
	goto cw
cq:
	*(*int32)(unsafe.Add(a, uint32(e6))) = me + 1
	b1 = e6
	b2 = mf
	goto cr
fB:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = mc + 1
fC:
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	md = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741824 <= md {
		b1 = e5
		b2 = c1
		goto cr
	}
	e6 = e5
	me = md
	mf = c1
	goto cq
cp:
	if b0 < 3 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	re = m.G1
	rf = m.G34
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_Format(m, rg, re+107363, b)
	a = m.M
	goto cw
fu:
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l8 == 2 {
		goto fB
	}
	b0 = l8
	goto cp
fD:
	e4 = 0
	l9 = 1155
	if b0 < e4 {
		e8 = e4
		e9 = l9
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b0
	ma = m.G1
	if b0 == 1 {
		goto fE
	}
	mb = 29282
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ma + mb
	ri = m.G34
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, ma+56102, b+16)
	a = m.M
	e8 = e4
	e9 = l9
	goto S
fE:
	mb = 107899
	goto fF
fA:
	b3 = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if b3 == 0 {
		mA = 1
		goto aO
	}
	mk = 0
	rm = m.T0[e7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	rn = Fn1038(m, rm, 2)
	a = m.M
	if !(mk <= rn) {
		aQ = b3
		aR = 0
		aS = c
		aT = mk
		aU = az
		aV = g
		aW = e
		aX = 1155
		aY = h
		aZ = L
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		Y = b3
		z = az
		goto I
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		Y = b3
		z = az
		goto I
	}
	mn = b3
	mo = L
	mp = az
	goto cs
fx:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	mw = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rt, b+132, int32(-2147483646), mw)
	a = m.M
	if c3 == mw {
		goto aQ
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mx {
		c = Y
		e = z
		goto b
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = my
	if my != 0 {
		c = Y
		e = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	c = Y
	e = z
	goto b
cu:
	rr = m.Env.PyList_Append(m, d, z)
	a = m.M
	if 0 <= rr {
		c = Y
		e = z
		goto b
	}
	goto aQ
cJ:
	mE = 107899
	goto cK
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
	Fn6255(m, mO+41049, af, mO+2714)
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
	mt = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[41])))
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
	Fn6255(m, lD+40992, 677, lD+2714)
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
	ll = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[41])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[42])))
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
	Fn6255(m, kM+40992, fe, kM+2714)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f0 + 52505
	ne = m.G17
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, f0+68239, c+16)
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
	m.Env.PyErr_SetString(m, mX, mV+68829)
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
		*(*int32)(unsafe.Add(a, uint32(c))) = fq + 60783
		mZ = m.G17
		m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
		m1 = m.Env.PyErr_Format(m, m0, fq+68239, c)
		a = m.M
		goto r
	}
	m2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[43])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[44])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[43])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[44])))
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
	Fn6255(m, j5+40992, aq, j5+2714)
	a = m.M
	Fn6697(m, l1, c+100, c+96, c+104)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o6)+28))
	if a4 != 0 {
		goto cY
	}
	j6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j6 + 60783
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_Format(m, o8, j6+68239, c+32)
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jD + 81534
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jy + 60783
	oK = m.G17
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, jy+68239, c+48)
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
	m.Env.PyErr_SetString(m, oI, oG+53532)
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
	iW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[41])))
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
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[46])))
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
	Fn6255(m, iK+40992, 682, iK+2714)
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
	nK = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[47])))
	eJ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[42])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[48])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[47])))
	eK = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[49])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[50])))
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
	io = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iJ + 52505
	n9 = m.G17
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, iJ+68239, c+80)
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
	m.Env.PyErr_SetString(m, ot, or+53532)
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
	pa = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[47])))
	e8 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[52])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[45])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[53])))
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
	m.Env.PyErr_SetString(m, pY, pW+53532)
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
	m.Env.PyErr_SetString(m, qa, p8+53532)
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
	m.Env.PyErr_SetString(m, qw, qu+53532)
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
func Fn12150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, iC, b, iD, cb, cc, de, iE, iF, al, bq, iG, iH, iI, br, df int32
	var am, a3, an, bs, iJ, iK, iL, dg, dh, di, e, cd, g, ce, dj, iM int32
	var iN, dk, dl, bt, dm, iO, dn, do, d, dp, cf, cg, f, q, iP, iQ int32
	var dq, iR, ch, dr, ci, ds, dt, cj, bu, ck, du, iS, iT, iU, dv, dw int32
	var aM, dx, l, dy, dz, dA, iV, dB, dC, bv, iW, dD, iX, cl, iY, a4 int32
	var dE, dF, iZ, i0, i1, dG, K, i2, i3, cm, cn, dH, dI, dJ, dK, aN int32
	var a5, dL, dM, i4, dN, dO, dP, dQ, ao, co, C, dR, i5, i6, dS, dT int32
	var dU, bw, i7, dV, dW, i8, cp, bx, by, bz, dX, bA, a6, n, dY, o int32
	var L, p, i9, ja, dZ, jb, cq, d0, cr, d1, cs, d2, bB, ct, d3, jc int32
	var jd, je, d4, d5, r, bC, d6, jf, jg, d7, d8, cu, d9, jh, ea, cv int32
	var eb, ec, a7, ji, jj, jk, jl, cw, ed, ee, jm, jn, jo, bD, ef, cx int32
	var eg, cy, eh, ei, u, ej, ek, cz, jp, cA, ap, el, em, en, eo, jq int32
	var jr, js, ep, eq, N, er, es, aO, et, eu, ev, ew, jt, cB, ju, a8 int32
	var ex, ey, jv, jw, jx, ez, O, jy, jz, bE, cC, eA, eB, eC, eD, eE int32
	var a9, eF, eG, jA, bF, eH, eI, eJ, eK, eL, ba, jB, eM, eN, eO, eP int32
	var jC, jD, jE, aP, aQ, eQ, eR, jF, cD, jG, bb, eS, eT, jH, jI, jJ int32
	var eU, D, cE, eV, jK, jL, bG, cF, eW, eX, eY, eZ, bc, e0, e1, e2 int32
	var e3, bH, e4, e5, cG, e6, e7, e8, e9, fa, fb, fc, c, E, fd, fe int32
	var ff, jM, cH, jN, bd, fg, fh, jO, jP, jQ, cI, be, cJ, fi, fj, fk int32
	var fl, fm, jR, P, fn, jS, fo, jT, fp, jU, jV, aa, cK, cL, fq, fr int32
	var jW, fs, jX, ft, jY, jZ, aq, fu, fv, fw, fx, fy, fz, j0, bf, fA int32
	var fB, j1, j2, cM, aR, bI, j3, j4, j5, fC, v, fD, fE, fF, j6, bJ int32
	var fG, j7, fH, ar, j8, bg, j9, ka, kb, cN, kc, kd, fI, ke, fJ, kf int32
	var kg, as, cO, kh, fK, ki, fL, kj, kk, at, bK, fM, fN, fO, fP, fQ int32
	var fR, fS, kl, Q, fT, km, fU, kn, fV, ko, kp, au, cP, fW, fX, kq int32
	var fY, kr, fZ, ks, kt, av, f0, f1, f2, f3, f4, f5, f6, ab, ku, bh int32
	var bL, kv, kw, kx, f7, w, f8, f9, ga, ky, bM, gb, kz, gc, aw, kA int32
	var bN, kB, kC, kD, gd, ac, ge, gf, gg, kE, kF, gh, kG, kH, gi, gj int32
	var gk, gl, gm, aS, gn, gp, gq, gr, gs, cQ, kI, kJ, aT, gt, gu, gv int32
	var bi, gw, gx, gy, gz, bj, kK, cR, ax, kL, gA, cS, gB, cT, gC, kM int32
	var ay, az, aA, kN, gD, kO, gE, kP, kQ, F, gF, bO, gG, kR, kS, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, kT, bP, kU, kV, kW, cU, gQ, kX int32
	var gR, kY, kZ, aB, gS, k0, gT, gU, k1, cV, k2, k3, gV, k4, R, gW int32
	var k5, gX, k6, gY, k7, k8, aC, cW, cX, gZ, g0, k9, g1, la, g2, lb int32
	var lc, aD, g3, g4, g5, g6, g7, g8, ld, bk, g9, ha, le, hb, lf, bl int32
	var lg, lh, li, cY, lj, aE, cZ, bQ, hc, hd, he, lk, bR, hf, ll, hg int32
	var ad, lm, bS, ln, lo, lp, hh, ae, hi, hj, hk, lq, lr, hl, hm, ls int32
	var lt, hn, ho, hp, hq, hr, bm, hs, ht, hu, hv, hw, lu, lv, aU, hx int32
	var hy, bn, hz, hA, hB, hC, hD, hE, hF, hG, c0, c1, c2, c3, c4, c5 int32
	var c6, hH, aF, hI, hJ, hK, lw, lx, hL, ly, lz, hM, hN, hO, hP, hQ int32
	var aV, hR, hS, hT, hU, hV, c7, lA, lB, aW, hW, hX, hY, bo, hZ, h0 int32
	var h1, h2, c8, c9, da, G, H, I, h3, aX, aY, aZ, h4, a0, a1, a2 int32
	var h5, h, i, j, k, db, S, T, U, V, W, X, Y, Z, h6, h7 int32
	var bT, bU, bV, bW, bX, bY, bZ, h8, h9, ia, b0, af, ag, ah, ai, aj int32
	var ak, ib, x, y, z, J, A, B, s, t, b1, ic, id, ie, ig, ih int32
	var ii, b2, ij, ik, b3, il, im, in, dc, b4, b5, b6, b7, b8, b9, io int32
	var ip, aG, aH, aI, aJ, aK, aL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, ca, iA, iB, bp int32
	var lC int64
	_, _, _, _, _ = iI, iL, jl, jo, jE
	dd = 0
	iC = m.G0
	b = iC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	iD = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(iD)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	if l3 == dd {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto f
	}
	if cb == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 25180
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs + 107899
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bs+107279, b+48)
	a = m.M
f:
	h8 = m.G1
	Fn11890(m, h8+25170, 301, h8+1278)
	a = m.M
	bp = 0
j:
	m.G0 = b + 144
	return bp
k:
	if aJ == 0 {
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iq {
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ir
	if ir != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < is {
		goto p
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = it
	if it != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aI == 0 {
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iu {
		goto q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iv
	if iv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	if aG == 0 {
		goto r
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	if aL == 0 {
		goto s
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iy {
		goto s
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iz
	if iz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca == 0 {
		bp = aH
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iA {
		bp = aH
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB
	if iB != 0 {
		bp = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bp = aH
	goto j
P:
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	goto k
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 == 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto u
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto v
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ii
	if ii != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b2 == 0 {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto w
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b3 == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto x
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	in = m.G1
	Fn11890(m, in+25170, J, in+1278)
	a = m.M
	dc = 0
	if an == dc {
		aG = x
		aH = dc
		aI = y
		aJ = z
		aK = A
		aL = B
		goto k
	}
	b4 = x
	b5 = dc
	b6 = y
	b7 = z
	b8 = A
	b9 = B
	goto P
e:
	ib = 0
	x = af
	y = ag
	z = ah
	J = ai
	A = aj
	B = ak
	s = ib
	t = ib
	goto b
Q:
	b0 = 0
	af = b0
	ag = b0
	ah = h9
	ai = ia
	aj = b0
	ak = b0
	goto e
bb:
	di = 0
	e = m.Env.PyList_New(m, di)
	a = m.M
	if e != 0 {
		goto bc
	}
	h9 = di
	ia = 320
	goto Q
bd:
	if al == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	an = m.Env.PyList_New(m, a3)
	a = m.M
	if an != 0 {
		goto bb
	}
	h9 = a3
	ia = 319
	goto Q
N:
	if l2 != 1 {
		goto ba
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	am = br
	goto y
O:
	iE = m.G1
	iF = Fn12076(m, l3, l1+l2<<2, b+112, b+100, l2, cb, iE+25180)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iF < 0 {
		goto bd
	}
	if l2 != 0 {
		am = al
		goto y
	}
	if al != 0 {
		am = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq + 25180
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq + 107899
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_Format(m, iH, bq+107279, b+80)
	a = m.M
	goto f
a9:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	goto O
bc:
	cd = 0
	g = m.Env.PyList_New(m, cd)
	a = m.M
	if g == 0 {
		ce = 0
		af = ce
		ag = cd
		ah = e
		ai = 321
		aj = ce
		ak = ce
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iM = m.G11
	if dj == iM {
		goto bg
	}
	iN = m.G13
	if dj != iN {
		goto bh
	}
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		dl = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	dl = 0
bi:
	d = am
	dp = 0
	cf = dl
bj:
	cg = b + 116
	f = 0
	q = dp
d:
	if cf != 0 {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != iQ {
		goto bl
	}
	if dq <= q {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(iR+q<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dr < 1073741824 {
		dt = dr
		cj = ch
		goto R
	}
	bu = ch
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	c = bu
	E = q + 1
bm:
	if f == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ff = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[55])))
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[56])))
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cH, jN)
	a = m.M
	if bd == 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = bd
bp:
	cJ = 0
	fi = m.Env.PyObject_IsInstance(m, c, be)
	a = m.M
	if fi != -1 {
		goto bq
	}
	h = cJ
	i = c
	j = d
	k = 325
a:
	db = 0
	S = h
	T = i
	U = j
	V = e
	W = k
	X = db
	Y = db
	Z = db
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h6 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h7
	if h7 != 0 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bT = S
	bU = T
	bV = V
	bW = W
	bX = X
	bY = Y
	bZ = Z
A:
	x = bT
	y = bU
	z = bV
	J = bW
	A = g
	B = bX
	s = bY
	t = bZ
	goto b
bh:
	bt = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if bt == 0 {
		dm = 0
		af = dm
		ag = cd
		ah = e
		ai = 324
		aj = g
		ak = dm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	if dn != 0 {
		d = bt
		dp = -1
		cf = dn
		goto bj
	}
	do = 0
	h = do
	i = do
	j = bt
	k = 324
	goto a
h:
	h5 = 0
	S = a0
	T = c
	U = d
	V = e
	W = a1
	X = h5
	Y = a2
	Z = h5
	goto g
i:
	h4 = 0
	S = aX
	T = c
	U = d
	V = e
	W = aY
	X = h4
	Y = h4
	Z = aZ
	goto g
c:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = h3
	aX = h3
	aY = H
	aZ = I
	goto i
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	G = c9
	H = da
	I = 0
	goto c
T:
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto U
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	hK = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	ly = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	hN = 25
	hO = 31
	hP = 2
	hQ = 7
	aV = Fn12120(m, b+112, 4, ly+lz+33, hM<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hM)>>(uint(hP)%32))&hQ|(hL<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hL)>>(uint(hP)%32))&hQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	hR = 327
	if aV == 0 {
		aX = aR
		aY = hR
		aZ = v
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hU {
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hV
	if hV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	aW = Fn11883(m, lB, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hY
	if aW == hY {
		h = c7
		i = c
		j = d
		k = hR
		goto a
	}
	bo = 0
	Fn11924(m, aW, bo, bo, bo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hZ <= 1073741823 {
		goto br
	}
	G = b + 140
	H = 327
	I = bo
	goto c
Y:
	hH = 0
	if c2 != 0 {
		S = c0
		T = c1
		U = c2
		V = c3
		W = c4
		X = c5
		Y = hH
		Z = c6
		goto g
	}
	bT = c0
	bU = c1
	bV = c3
	bW = c4
	bX = c5
	bY = hH
	bZ = c6
	goto A
Z:
	Fn12084(m, bj, aA, ay, az)
	a = m.M
	c0 = 0
	c1 = c
	c2 = d
	c3 = e
	c4 = hF
	c5 = bP
	c6 = hG
	goto Y
aa:
	hF = hE
	hG = 0
	goto Z
bs:
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	hC = b + 140
	hD = 340
	if hB == 0 {
		c8 = aU
		c9 = hC
		da = hD
		goto B
	}
	G = hC
	H = hD
	I = bn
	goto c
ab:
	h = 0
	i = c
	j = d
	k = hA
	goto a
ac:
	cZ = 341
	bQ = 0
	hc = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	he = hd + hc
	if uint32(hd) <= uint32(he) {
		goto bt
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(lk+he<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		hg = bR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf + 1
	ad = bR
bu:
	if ad == 0 {
		h = bQ
		i = c
		j = d
		k = cZ
		goto a
	}
	lm = m.G1
	bS = m.Env.PyObject_Str(m, ad)
	a = m.M
	if bS == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[59])))
	lo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lp = m.G33
	if lo == lp {
		ae = bS
		goto bv
	}
	hh = Fn12077(m, bS, ln)
	a = m.M
	if hh == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ae = hh
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	hk = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	hl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	hm = 340
	ls = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	bm = Fn12120(m, b+112, 4, ls+lt+33, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hl<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hl)>>(uint(hq)%32))&hr))
	a = m.M
	if bm == 0 {
		a0 = bQ
		a1 = hm
		a2 = ae
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	aU = Fn11883(m, lv, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ah:
	if aU == 0 {
		hA = hm
		goto ab
	}
	bn = 0
	Fn11924(m, aU, bn, bn, bn)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hz <= 1073741823 {
		goto bs
	}
	G = b + 140
	H = 340
	I = bn
	goto c
bw:
	h = 0
	i = c
	j = d
	k = 342
	goto a
ai:
	h = 0
	i = f
	j = fb
	k = fc
	goto a
l:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	aM = m.Env.PySet_New(m, e)
	a = m.M
	if aM != 0 {
		goto bx
	}
	dx = 0
	af = dx
	ag = f
	ah = e
	ai = 345
	aj = g
	ak = dx
	goto e
bk:
	ck = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck != 0 {
		c = ck
		E = q
		goto bm
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto l
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn11913(m, du, iT)
	a = m.M
	if iU != 0 {
		goto by
	}
	fb = d
	fc = 324
	goto ai
R:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dt + 1
	bu = cj
	goto S
bl:
	if dq <= q {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ds {
		bu = ci
		goto S
	}
	dt = ds
	cj = ci
	goto R
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bx:
	l = m.Env.PySequence_List(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if l == 0 {
		fb = aM
		fc = 345
		goto ai
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	dA = 0
	iV = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(dA <= iV) {
		af = dA
		ag = f
		ah = e
		ai = 345
		aj = g
		ak = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	iW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iW == bv {
		aP = bv
		aQ = bv
		goto m
	}
	dD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[55])))
	cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[60])))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cl, iY)
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dE {
		K = a4
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE + 1
	K = a4
am:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bA
	}
	aN = 0
	a5 = K
	dL = -2147483647
	dM = cg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	i4 = Fn11883(m, a5, dM, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i4
	if aN == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
an:
	ao = 349
	co = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == co {
		goto ao
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G11
	if dR == i5 {
		goto bC
	}
	i6 = m.G13
	if dR != i6 {
		goto bD
	}
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if dS <= 1073741823 {
		goto bE
	}
	bA = 0
	a6 = 0
	n = C
D:
	dY = 0
	o = dY
	L = bA
	p = dY
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if a6 != 0 {
		goto bF
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ja = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != ja {
		goto bG
	}
	if dZ <= L {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jb+L<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if d0 < 1073741824 {
		cs = cq
		d2 = d0
		goto ap
	}
	bB = cq
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	r = bB
	bC = L + 1
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jf = m.G13
	if d6 == jf {
		goto bI
	}
	jg = m.G11
	if d6 != jg {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d7 != 2 {
		a7 = d7
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d9 {
		ea = d8
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d9 + 1
	jh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ea = jh
bK:
	cv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cy = cu
as:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	N = cy
F:
	if o == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	ew = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[55])))
	cB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[61])))
	ju = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cB, ju)
	a = m.M
	if a8 == ev {
		goto bM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ex {
		O = a8
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex + 1
	O = a8
au:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jz = m.G32
	if jy == jz {
		goto bN
	}
	eE = 0
	a9 = O
	eF = cg
	eG = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	jA = Fn11883(m, a9, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bF == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	eL = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == eL {
		goto aw
	}
	jB = m.Env.PyList_Extend(m, an, ba)
	a = m.M
	if jB == -1 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		o = N
		L = bC
		p = aO
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		o = N
		L = bC
		p = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = N
	L = bC
	p = aO
	goto E
ax:
	fa = 0
	af = fa
	ag = f
	ah = l
	ai = 349
	aj = g
	ak = fa
	goto e
ao:
	af = co
	ag = f
	ah = l
	ai = ao
	aj = g
	ak = 0
	goto e
ay:
	c0 = o
	c1 = f
	c2 = ap
	c3 = l
	c4 = 349
	c5 = p
	c6 = n
	goto Y
az:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = 0
	t = n
	goto b
aw:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = eL
	t = n
	goto b
m:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[55])))
	cD = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[62])))
	jG = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cD, jG)
	a = m.M
	if bb == eQ {
		goto bP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		D = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS + 1
	D = bb
aA:
	cE = m.Env.PyNumber_Add(m, an, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	if cE != 0 {
		goto bQ
	}
	eV = 0
	S = aP
	T = f
	U = D
	V = l
	W = 352
	X = aQ
	Y = eV
	Z = eV
	goto g
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bR
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dF, i0)
	a = m.M
	if i1 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dG = Fn11897(m, cl)
	a = m.M
	if dG == 0 {
		goto ax
	}
	K = dG
	goto am
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	aN = cn
	a5 = cm
	dL = 2
	dM = b + 112
	goto bB
aC:
	if 1073741823 < cp {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	dX = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bA = bx
	a6 = by
	n = bz
	goto D
bD:
	bw = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bw == 0 {
		goto ao
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i7)+112))
	if dV != 0 {
		goto bU
	}
	dW = 0
	x = co
	y = f
	z = l
	J = ao
	A = g
	B = dW
	s = dW
	t = bw
	goto b
bE:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	dU = 0
	cp = dT
	bx = dU
	by = dU
	bz = C
	goto aC
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(C)))
	cp = i8
	bx = -1
	by = dV
	bz = bw
	goto aC
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	eO = m.G1
	if ap != 0 {
		goto bW
	}
	eP = 29282
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO + eP
	jC = m.G34
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, eO+56102, b+32)
	a = m.M
	goto ay
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		aP = o
		aQ = p
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		aP = o
		aQ = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aP = o
	aQ = p
	goto m
bF:
	ct = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct != 0 {
		r = ct
		bC = L
		goto bH
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto n
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = Fn11913(m, d3, jd)
	a = m.M
	if je != 0 {
		goto bY
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
	bB = cs
	goto aq
bG:
	if dZ <= L {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+L<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		bB = cr
		goto aq
	}
	cs = cr
	d2 = d1
	goto ap
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bJ:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if u != 0 {
		goto bZ
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
b0:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef + 1
b1:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eg {
		cy = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eg + 1
	cy = bD
	goto as
ar:
	if a7 < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ji = m.G1
	jj = m.G34
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+107363, b)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ec == 2 {
		goto b0
	}
	a7 = ec
	goto ar
b2:
	cw = 0
	if a7 < cw {
		x = o
		y = f
		z = l
		J = ao
		A = g
		B = p
		s = cw
		t = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	ed = m.G1
	if a7 == 1 {
		goto b3
	}
	ee = 29282
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + ee
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, ed+56102, b+16)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = cw
	t = n
	goto b
b3:
	ee = 107899
	goto b4
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	jp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	ap = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ap == cz {
		em = cz
		goto b5
	}
	el = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if el != 0 {
		goto b6
	}
	em = 1
b5:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jq = Fn12151(m)
	a = m.M
	if jq == 0 {
		goto bV
	}
	goto ay
b6:
	jr = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	js = Fn12152(m, jr, 2)
	a = m.M
	if !(0 <= js) {
		S = o
		T = f
		U = ap
		V = l
		W = 349
		X = p
		Y = u
		Z = n
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		N = ap
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		N = ap
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	N = ap
	goto F
bM:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto b7
	}
	jv = m.G20
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ey, jw)
	a = m.M
	if jx == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ez = Fn11897(m, cB)
	a = m.M
	if ez == 0 {
		goto az
	}
	O = ez
	goto au
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA + 1
b8:
	eB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eB + 1
b9:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eE = bE
	a9 = cC
	eF = b + 112
	eG = 3
	goto bO
bW:
	eP = 107899
	goto bX
J:
	af = aP
	ag = f
	ah = l
	ai = 352
	aj = g
	ak = aQ
	goto e
bP:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ca
	}
	jH = m.G20
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eT, jI)
	a = m.M
	if jJ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eU = Fn11897(m, cD)
	a = m.M
	if eU == 0 {
		goto J
	}
	D = eU
	goto aA
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G32
	if jK == jL {
		goto cb
	}
	bc = D
	e0 = 0
	e1 = -2147483647
	e2 = cg
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	e3 = Fn11883(m, bc, e2, e1)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH == 0 {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e5
	if e5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if e3 != 0 {
		b4 = aP
		b5 = e3
		b6 = f
		b7 = l
		b8 = g
		b9 = aQ
		goto P
	}
	goto J
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eW + 1
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eX + 1
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	bc = cF
	e0 = bG
	e1 = 2
	e2 = b + 112
	goto cc
bn:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aJ
	}
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fh, jP)
	a = m.M
	if jQ != 0 {
		goto cf
	}
	G = b + 140
	H = 325
	I = 0
	goto c
aJ:
	cI = Fn11897(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI != 0 {
		be = cI
		goto bp
	}
	h = 0
	i = c
	j = d
	k = 325
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fl
	if fi == fl {
		goto cg
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		goto ch
	}
	bf = 0
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fA <= bf {
		goto aL
	}
	if bf <= fA>>1 {
		goto aL
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j1+bf<<2))) = c
	f = c
	q = E
	goto d
cg:
	kd = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[63])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fJ == 0 {
		goto ck
	}
	kf = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	as = kf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	cO = 330
	if as == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	kh = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[64])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fL == 0 {
		goto cm
	}
	kj = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	at = kj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if at == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	bK = 0
	fM = Fn12119(m, as, at)
	a = m.M
	if fM < bK {
		h = bK
		i = c
		j = d
		k = cO
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	if fM == fR {
		goto co
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto aO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(kl+fS<<2+-4)))
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT + 1
cp:
	km = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fV == 0 {
		goto cq
	}
	ko = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Q, fU)
	a = m.M
	au = ko
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	cP = 331
	if au == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aP
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	kq = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[65])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fZ == 0 {
		goto cs
	}
	ks = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	av = ks
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if av == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	f0 = 0
	f1 = Fn12097(m, au, av)
	a = m.M
	if f1 < f0 {
		h = f0
		i = c
		j = d
		k = cP
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto aQ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	if f1 == f6 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ku = m.G1
	bh = 333
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == ab {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[59])))
	kw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kx = m.G33
	if kw == kx {
		w = bL
		goto cu
	}
	f7 = Fn12077(m, bL, kv)
	a = m.M
	if f7 == 0 {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	w = f7
cu:
	f8 = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = f9 + f8
	if uint32(f9) <= uint32(ga) {
		goto cv
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ky+ga<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		gc = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	aw = bM
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	if aw == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kA = m.G1
	bN = m.Env.PyObject_Str(m, aw)
	a = m.M
	if bN == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[59])))
	kC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	kD = m.G33
	if kC == kD {
		ac = bN
		goto cx
	}
	gd = Fn12077(m, bN, kB)
	a = m.M
	if gd == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	ac = gd
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aT
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gg = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	gh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	kG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gj = 25
	gk = 31
	gl = 2
	gm = 7
	aS = Fn12120(m, b+112, 4, kG+kH+33, gi<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gi)>>(uint(gl)%32))&gm|(gh<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gh)>>(uint(gl)%32))&gm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	gn = 332
	if aS != 0 {
		goto cy
	}
	S = ab
	T = c
	U = d
	V = e
	W = gn
	X = 0
	Y = w
	Z = ac
	goto g
aL:
	kc = m.Env.PyList_Append(m, e, c)
	a = m.M
	if kc != -1 {
		f = c
		q = E
		goto d
	}
	h = 0
	i = c
	j = d
	k = 329
	goto a
cz:
	j2 = m.G1
	cM = 328
	aR = 0
	bI = m.Env.PyObject_Str(m, c)
	a = m.M
	if bI == aR {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[59])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j5 = m.G33
	if j4 == j5 {
		v = bI
		goto cA
	}
	fC = Fn12077(m, bI, j3)
	a = m.M
	if fC == 0 {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	v = fC
cA:
	fD = -1
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fF = fE + fD
	if uint32(fE) <= uint32(fF) {
		goto cB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j6+fF<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fG {
		fH = bJ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fG + 1
	ar = bJ
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	if ar == 0 {
		aX = aR
		aY = cM
		aZ = v
		goto i
	}
	j8 = m.G1
	bg = m.Env.PyObject_Str(m, ar)
	a = m.M
	if bg != 0 {
		goto cD
	}
	G = b + 132
	H = 328
	I = v
	goto c
ch:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(jR+fm<<2+-4)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fn + 1
cE:
	jS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	jT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fp == 0 {
		goto cF
	}
	jU = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	aa = jU
cG:
	cK = 326
	cL = 0
	if aa == cL {
		h = cL
		i = c
		j = d
		k = cK
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	jW = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[65])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ft == 0 {
		goto cH
	}
	jY = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	aq = jY
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		a0 = cL
		a1 = cK
		a2 = aa
		goto h
	}
	fu = 0
	fv = Fn12097(m, aa, aq)
	a = m.M
	if fv < fu {
		a0 = fu
		a1 = cK
		a2 = aa
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto aX
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if fv != 0 {
		goto cz
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = j0
	goto ci
cF:
	jV = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	aa = jV
	goto cG
cH:
	jZ = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	aq = jZ
	goto cI
aU:
	ar = fH
	goto cC
cB:
	j7 = Fn12154(m, e, fD)
	a = m.M
	fH = j7
	goto aU
cD:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[59])))
	ka = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kb = m.G33
	if ka == kb {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
		aF = bg
		goto T
	}
	cN = Fn12077(m, bg, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	if cN != 0 {
		aF = cN
		goto T
	}
	aX = aR
	aY = 328
	aZ = v
	goto i
ck:
	kg = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	as = kg
	goto cl
cm:
	kk = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	at = kk
	goto cn
co:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gV != 0 {
		goto cJ
	}
	bk = 0
cK:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if g9 <= bk {
		goto aY
	}
	if bk <= g9>>1 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	le = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(le+bk<<2))) = c
	f = c
	q = E
	goto d
aO:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cR = kK
cM:
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ax == 0 {
		goto cN
	}
	kL = m.G5
	if ax != kL {
		goto cO
	}
cN:
	gA = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gA != 0 {
		cR = gA
		goto cM
	}
	cS = 0
	ay = cS
	az = cS
	aA = cS
cP:
	kN = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[66])))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gE == 0 {
		goto cQ
	}
	kP = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	F = kP
cR:
	if F == 0 {
		goto aZ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF <= bO {
		goto a0
	}
	if bO <= gF>>1 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gG + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO + 1
	kR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kR+bO<<2))) = F
cT:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto a1
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
	if aA == gJ {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL
	if gL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gM {
		goto M
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN
	if gN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if az == 0 {
		f = c
		q = E
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		f = c
		q = E
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		f = c
		q = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = c
	q = E
	goto d
cq:
	kp = m.Env.PyObject_GetAttr(m, Q, fU)
	a = m.M
	au = kp
	goto cr
cs:
	kt = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	av = kt
	goto ct
aS:
	aw = gc
	goto cw
cv:
	kz = Fn12154(m, e, f8)
	a = m.M
	gc = kz
	goto aS
cy:
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	kI = m.G16
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aT = Fn11883(m, kJ, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	gt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a4:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gv
	if aT == gv {
		h = cQ
		i = c
		j = d
		k = gn
		goto a
	}
	bi = 0
	Fn11924(m, aT, bi, bi, bi)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if !(gw <= 1073741823) {
		G = b + 136
		H = 332
		I = bi
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gx
	gy = b + 136
	gz = 332
	if gx == 0 {
		c8 = aT
		c9 = gy
		da = gz
		goto B
	}
	G = gy
	H = gz
	I = bi
	goto c
cO:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB + 1
cU:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gC + 1
cV:
	kM = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	ay = ax
	az = kM
	aA = cT
	goto cP
cQ:
	kQ = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	F = kQ
	goto cR
aZ:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11849(m, kT)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	Fn11849(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn12090(m, bj, kV)
	a = m.M
	if kW != 0 {
		goto cW
	}
	hE = 335
	goto aa
a0:
	kS = m.Env.PyList_Append(m, e, F)
	a = m.M
	if kS == -1 {
		goto aZ
	}
	goto cT
cW:
	cU = m.G1
	Fn11890(m, cU+25170, 335, cU+1278)
	a = m.M
	Fn12089(m, bj, b+136, b+132, b+140)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[67])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gR == 0 {
		goto cX
	}
	kY = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	aB = kY
cY:
	gS = 337
	if aB == 0 {
		hE = gS
		goto aa
	}
	k0 = Fn12147(m, e, aB)
	a = m.M
	if k0 == -1 {
		hF = gS
		hG = aB
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11849(m, k1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11849(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11849(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	Fn12084(m, bj, aA, ay, az)
	a = m.M
	f = c
	q = E
	goto d
cX:
	kZ = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	aB = kZ
	goto cY
aY:
	lj = m.Env.PyList_Append(m, g, c)
	a = m.M
	if lj != -1 {
		f = c
		q = E
		goto d
	}
	goto bw
cZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	lf = m.G1
	bl = m.Env.PyObject_Str(m, c)
	a = m.M
	if bl != 0 {
		goto c0
	}
	G = b + 136
	H = 341
	I = hb
	goto c
cJ:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k4+gV<<2+-4)))
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gW + 1
c1:
	k5 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gY == 0 {
		goto c2
	}
	k7 = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, R, gX)
	a = m.M
	aC = k7
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	cW = 339
	cX = 0
	if aC == cX {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	k9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[65])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if g2 == 0 {
		goto c4
	}
	lb = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	aD = lb
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	if aD == 0 {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	g3 = 0
	g4 = Fn12097(m, aC, aD)
	a = m.M
	if g4 < g3 {
		h = g3
		i = c
		j = d
		k = cW
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto a8
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g8
	if g8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if g4 != 0 {
		goto cZ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = ld
	goto cK
c2:
	k8 = m.Env.PyObject_GetAttr(m, R, gX)
	a = m.M
	aC = k8
	goto c3
c4:
	lc = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	aD = lc
	goto c5
c0:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[59])))
	lh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	li = m.G33
	if lh == li {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
		aE = bl
		goto ac
	}
	cY = Fn12077(m, bl, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	if cY != 0 {
		aE = cY
		goto ac
	}
	hA = 341
	goto ab
ad:
	ad = hg
	goto bu
bt:
	ll = Fn12154(m, g, hc)
	a = m.M
	hg = ll
	goto ad
br:
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h0
	h1 = b + 140
	h2 = 327
	if h0 != 0 {
		G = h1
		H = h2
		I = bo
		goto c
	}
	c8 = aW
	c9 = h1
	da = h2
	goto B
}
func Fn12527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn12438(m, jK+58755, E, jK+2383)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[68])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[69])))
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
	e = Fn12450(m, ax, bX, bY)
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
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[70])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[71])))
	ae = Fn12442(m, kR)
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
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn12450(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn12425(m, cI)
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
	Fn12525(m, aV, eu)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[73])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[74])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[75])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[76])))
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
	Fn12425(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12425(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12425(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G19
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn12437(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn12440(m, b1, aX, aZ, aY)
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
	le = Fn12528(m)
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
	e2 = 29282
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+56102, b+80)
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
	k9 = m.Env.PyErr_Format(m, k8, k6+107363, b+48)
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
	eQ = 29282
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+56102, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 107899
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn12529(m, li)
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
	e2 = 107899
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[76])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn12530(m, lD)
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
	fD = Fn12530(m, lQ)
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
		lZ = Fn12531(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn12532(m, l0, c)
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
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[77])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[78])))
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
	r = Fn12450(m, bK, g0, gZ)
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
	Fn12425(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn12425(m, ai)
	a = m.M
	Fn12425(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12425(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn12425(m, ai)
	a = m.M
	Fn12425(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G21
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn12437(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn12440(m, az, af, ah, ag)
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
	gb = Fn12530(m, mu)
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
	Fn12438(m, cX+58755, 105, cX+2383)
	a = m.M
	Fn12439(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[71])))
	ap = Fn12442(m, mh)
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn12450(m, bD, f1, f2)
	a = m.M
	Fn12425(m, c0)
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
	Fn12525(m, bE, mm)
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
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[79])))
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
		mA = Fn12531(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn12532(m, l3, g)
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
	Fn12438(m, c5+58755, 112, c5+2383)
	a = m.M
	Fn12439(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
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
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[81])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn12425(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn12440(m, az, af, ah, ag)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[69])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G16
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+29047, b+16)
		a = m.M
		Fn12440(m, az, af, ah, ag)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[71])))
	ar = Fn12442(m, mR)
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
	bH = Fn12450(m, bG, gD, gE)
	a = m.M
	Fn12425(m, c9)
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
	Fn12440(m, az, af, ah, ag)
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
	Fn12525(m, bH, b3)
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
	db = Fn12460(m, da)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[82])))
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[83])))
	hf = Fn12533(m, nm, r)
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[84])))
	hg = Fn12534(m, r, no)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[85])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[86])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[77])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[78])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[69])))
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
	G = Fn12450(m, aG, b7, b8)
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[87])))
	hW = Fn12533(m, of, G)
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
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[88])))
	hX = Fn12534(m, G, oh)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[83])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[89])))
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
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[87])))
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
	H = Fn12443(m, ia, av)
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
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[90])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[91])))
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
	nK = m.Env.PyErr_Format(m, nJ, nH+72199, b)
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
	dl = Fn12460(m, dk)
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
	ph = Fn12535(m, U)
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
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[92])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[81])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn12425(m, cc)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G16
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+29047, b+32)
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
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[71])))
	al = Fn12442(m, pu)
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[69])))
	bl = Fn12536(m, c, pw, 1)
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
	bm = Fn12450(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn12425(m, dM)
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
	Fn12525(m, bm, jf)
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
