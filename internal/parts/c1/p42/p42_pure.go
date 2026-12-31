//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p41"
	"unsafe"
)

func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 120 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906420+f<<2)+3088))
		base.MemoryFill(m, b, int32(0), int32(120))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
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
	eZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[2])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[3])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[5])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[6])))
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
	nj = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[4])))
	dq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[7])))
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
	gr = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[8])))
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
	Fn619(m, gS+80309, ab, gS+2155)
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
	nK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[4])))
	dG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[5])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[6])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[9])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[4])))
	dI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[10])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[11])))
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
	Fn619(m, mi+80309, aP, mi+2155)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[12])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e2 {
		k = c9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e2 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[12])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[9])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[4])))
	dj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[10])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[13])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[4])))
	dS = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[7])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[8])))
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
	Fn619(m, iA+80309, N, iA+2155)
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
	oB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[4])))
	d8 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[5])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[6])))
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
	pf = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[4])))
	eo = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[7])))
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
	j6 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[8])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[14])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[9])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[4])))
	ea = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[10])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[11])))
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
	o3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[4])))
	ec = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[10])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[13])))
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
	Fn619(m, cM+80309, s, cM+2155)
	a = m.M
	Fn723(m, P, b+28, b+12, b+40)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[4])))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[10])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[15])))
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
func Fn7611(m *base.Module, l0 int32) int32 {
	a := m.M
	var h0, e, h1, cP, h2, h3, h4, cQ, cR, bu, bU, cS, cT, cU, cV, cW int32
	var cX, bV, h5, h6, h7, h8, bW, cY, bX, cZ, h9, c0, bY, ia, c1, ib int32
	var c2, c3, c4, c5, c6, c7, c8, bZ, v, aZ, c9, da, b0, ic, id, aD int32
	var bv, ap, ie, ig, db, dc, ih, dd, de, b1, a0, ii, ij, b2, bw, b3 int32
	var b4, bx, by, b5, bz, b6, b7, ik, il, df, dg, bA, im, bB, dh, di int32
	var in, dj, dk, io, aq, dl, ip, dm, iq, dn, ir, do, is, dp, it, dq int32
	var iu, dr, ds, dt, b8, du, b9, iv, iw, ix, dv, iy, dw, ca, iz, dx int32
	var iA, dy, a1, dz, dA, dB, dC, iB, iC, dD, iD, iE, iF, iG, cb, iH int32
	var iI, iJ, iK, cc, iL, iM, dE, iN, iO, V, cd, iP, iQ, iR, dF, iS int32
	var T, dG, dH, bC, dI, aE, dJ, iT, iU, iV, dK, dL, aF, dM, iW, iX int32
	var iY, dN, dO, dP, dQ, dR, iZ, ce, i0, ar, dS, i1, dT, aG, dU, i2 int32
	var i3, i4, dV, dW, dX, dY, a2, i5, i6, i7, i8, dZ, i9, r, bD, d0 int32
	var d1, d2, aa, d3, aH, d4, ja, jb, jc, d5, d6, aI, d7, jd, je, jf int32
	var d8, d9, aJ, ea, jg, jh, ji, eb, ec, aK, ed, jj, jk, jl, ee, ef int32
	var eg, eh, ei, jm, bE, jn, as, ej, jo, ek, aL, el, jp, jq, jr, em int32
	var en, eo, ep, j, bF, eq, js, jt, ju, o, ab, er, es, jv, jw, jx int32
	var et, jy, jz, jA, eu, ev, ew, ac, ex, ey, jB, jC, jD, ez, jE, jF int32
	var jG, eA, eB, eC, ad, eD, eE, jH, jI, jJ, eF, jK, jL, jM, eG, eH int32
	var cf, U, eI, eJ, jN, jO, jP, eK, eL, jQ, jR, jS, eM, jT, jU, jV int32
	var eN, eO, eP, jW, jX, jY, eQ, eR, bG, eS, jZ, j0, j1, eT, eU, j2 int32
	var j3, aM, eV, p, eW, eX, eY, s, cg, eZ, e0, K, bH, ch, e1, j4 int32
	var j5, w, e2, j6, j7, e3, e4, j8, j9, e5, e6, e7, ka, kb, e8, ci int32
	var kc, kd, at, ke, e9, fa, kf, kg, kh, fb, fc, fd, fe, ff, fg, fh int32
	var fi, bI, x, fj, bJ, fk, ki, kj, kk, fl, fm, kl, km, kn, cj, fn int32
	var ko, kp, kq, a3, kr, ks, kt, ku, ae, kv, a4, fo, fp, kw, kx, ky int32
	var fq, fr, L, fs, ck, ft, kz, kA, kB, cl, fu, kC, kD, kE, a5, kF int32
	var kG, kH, kI, af, kJ, a6, fv, fw, kK, kL, kM, fx, fy, N, fz, cm int32
	var fA, kN, kO, kP, cn, fB, kQ, kR, kS, a7, kT, kU, kV, kW, ag, kX int32
	var a8, bK, fC, kY, kZ, k0, fD, fE, k1, k2, aN, fF, q, fG, fH, fI int32
	var f, co, fJ, fK, g, fL, cp, fM, k3, k4, b, fN, k5, k6, fO, fP int32
	var h, fQ, fR, k7, k8, k9, fS, fT, la, lb, lc, fU, fV, ld, le, lf int32
	var fW, fX, lg, lh, li, fY, fZ, lj, lk, ll, f0, f1, lm, ln, lo, lp int32
	var lq, lr, f2, ls, lt, f3, f4, f5, f6, lu, lv, lw, f7, lx, ly, lz int32
	var lA, f8, f9, lB, lC, lD, ga, lE, lF, lG, lH, gb, gc, lI, lJ, lK int32
	var gd, lL, lM, lN, lO, ge, gf, lP, lQ, lR, gg, lS, lT, lU, lV, gh int32
	var gi, lW, lX, lY, gj, lZ, l1, l2, l3, gk, gl, l4, l5, l6, gm, l7 int32
	var l8, l9, ma, gn, cq, ah, mb, mc, aO, cr, gp, md, au, gq, ai, gr int32
	var gs, gt, gu, W, cs, gv, me, mf, mg, a9, mh, mi, mj, mk, av, ml int32
	var ba, aw, gw, gx, gy, gz, gA, mm, mn, mo, gB, mp, mq, gC, gD, gE int32
	var gF, mr, ms, ax, mt, gG, gH, mu, mv, mw, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, bL, O, gQ, ct, gR, mx, my, mz, cu, gS, mA, mB, mC, bb int32
	var mD, mE, mF, mG, aj, mH, bc, gT, gU, mI, mJ, mK, gV, gW, i, gX int32
	var ay, mL, mM, mN, mO, gY, mP, mQ, mR, mS, gZ, mT, mU, mV, mW, g0 int32
	var mX, mY, mZ, m0, cv, m1, m2, m3, m4, t, g1, g2, m5, m6, m7, g3 int32
	var g4, m8, m9, na, g5, g6, nb, nc, nd, g7, g8, ne, nf, ng, g9, ha int32
	var nh, ni, nj, cw, hb, nk, nl, nm, bd, nn, no, np, nq, X, nr, hc int32
	var hd, he, hf, hg, hh, hi, hj, ns, nt, nu, hk, hl, cx, nv, nw, nx int32
	var ny, cy, nz, nA, nB, nC, aP, hm, hn, nD, nE, nF, ho, hp, az, hq int32
	var Y, Z, ak, al, am, hr, cz, cA, cB, cC, cD, hs, cE, cF, cG, cH int32
	var cI, be, bf, aQ, aR, aS, aT, aU, ht, P, Q, R, S, hu, y, z int32
	var A, B, C, D, an, ao, k, l, n, hv, hw, hx, hy, hz, hA, hB int32
	var E, F, G, H, u, I, J, hC, hD, bM, bN, bO, bP, bQ, bR, hE int32
	var hF, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, hG, hH, bq, br, bs int32
	var bt, aV, aW, aX, aY, hI, hJ, aA, aB, aC, hK, hL, bS, hM, hN, hO int32
	var cJ, cK, hP, hQ, nG, nH, nI, cL, cM, hR, hS, hT, hU, c, d, nJ int32
	var hV, nK, nL, cN, hW, bT, nM, hX, hY, nN, nO, nP, nQ, nR, nS, hZ int32
	var cO int32
	var nT int64
	_, _, _, _, _, _, _, _, _ = h9, ke, kv, kJ, kX, ml, mt, mH, nr
	h0 = m.G0
	e = h0 - 256
	m.G0 = e
	h1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[16])))
	if cP == 0 {
		goto aG
	}
	if cP != l0 {
		goto aH
	}
	cO = 0
A:
	m.G0 = e + 256
	return cO
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aI:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[16]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[17]))) = bu
	bU = 0
	if bu != 0 {
		goto aJ
	}
	c = bU
	d = 1
a:
	nJ = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[16])))
	if hV == 0 {
		goto aK
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[17])))
	if c^1|base.B2i32(nL == 0) != 0 {
		bT = hV
		goto aL
	}
	cN = m.G1
	Fn7625(m, cN+63836, d, cN+2777)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[16])))
	if hW == 0 {
		goto h
	}
	bT = hW
aL:
	nM = m.G1
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[16]))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto h
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hY
	if hY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[16])))
	if nS != 0 {
		goto aM
	}
	hZ = -1
aN:
	cO = hZ
	goto A
aH:
	h2 = m.G1
	h3 = m.G6
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+104921)
	a = m.M
	cO = -1
	goto A
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cS + 1
aO:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[18]))) = cU
	if cU == 0 {
		c = bU
		d = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[19]))) = cW
	if cW == 0 {
		c = bU
		d = 1
		goto a
	}
	cX = 0
	bV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[16])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[18])))
	h7 = m.Env.PyObject_SetAttrString(m, h5, bV+88284, h6)
	a = m.M
	if !(cX <= h7) {
		c = cX
		d = 1
		goto a
	}
	h8 = m.G7
	bW = *(*int32)(unsafe.Add(a, uint32(h8)))
	if bW&-65536 == 51314688 {
		goto aP
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bW)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bX + 63841
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX + 57881
	cZ = e + 48
	h9 = m.Env.PyOS_snprintf(m, cZ, int32(200), bX+79303, e+cY)
	a = m.M
	c0 = 1
	bY = 0
	ia = m.Env.PyErr_WarnEx(m, bY, cZ, c0)
	a = m.M
	if ia < bY {
		c = bY
		d = c0
		goto a
	}
aP:
	c1 = 0
	ib = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[20]))) = c2
	if c2 == 0 {
		c = c1
		d = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+107136, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[21]))) = c5
	if c5 == 0 {
		c = c3
		d = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+107136, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22]))) = c8
	if c8 == 0 {
		c = c6
		d = 1
		goto a
	}
	bZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bZ, int32(5012))
	a = m.M
	if v == bZ {
		c = bZ
		d = 1
		goto a
	}
	aZ = v + 16
	c9 = 0
	da = c9
	b0 = c9
aQ:
	ic = m.G1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic+433680+b0))))
	aD = da
	bv = id | 65280
	ap = b0 + 1
aR:
	if bv&1 == 0 {
		goto aS
	}
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+433680+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aD))) = uint8(ig)
	db = 1
	bx = aD + db
	by = ap + db
aT:
	if 5012 <= uint32(bx) {
		goto aU
	}
	if bv&512 == 0 {
		da = bx
		b0 = by
		goto aQ
	}
	aD = bx
	bv = int32(uint32(bv) >> 1)
	ap = by
	goto aR
aU:
	if by != 2956 {
		goto aV
	}
	b5 = 0
	bz = b5
	b6 = b5
	b7 = b5
aW:
	ik = m.G1
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+433248+bz))))
	df = il & 1023
	dg = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aZ+b6, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bA
	if bA == dg {
		bB = bA
		goto B
	}
	if uint32(b7) < 34 {
		bB = bA
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bB = im
B:
	if bB != 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	c = 0
	d = 1
	goto a
aS:
	dc = ap + 2
	ih = m.G1
	dd = ih + 433680 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	b1 = de & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto aY
	}
	b2 = dc
	bw = a0
	b3 = b1
D:
	b4 = bw + 3
	if b4 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, aZ+aD, aZ+(aD-(b3+bw))+-3, b4)
aZ:
	bx = b4 + aD
	by = b2
	goto aT
aY:
	if !(base.I32_extend8_s(a0) < 0) {
		b2 = dc
		bw = a0 & 31
		b3 = a0<<2&384 + b1
		goto D
	}
	ii = m.G1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+433680+ap+2))))
	b2 = ap + 3
	bw = ij
	b3 = a0<<7&16256 + b1
	goto D
E:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = hT
	d = hU
	goto a
aV:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+77807)
	a = m.M
	cL = 0
	cM = 1
	hR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hR {
		c = cL
		d = cM
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hS
	if hS != 0 {
		c = cL
		d = cM
		goto a
	}
	hT = cL
	hU = cM
	goto E
a0:
	io = m.G1
	aq = aZ + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[23]))) = dl
	if dl == 0 {
		goto k
	}
	ip = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, aq+8, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[24]))) = dm
	if dm == 0 {
		goto k
	}
	iq = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+224, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[25]))) = dn
	if dn == 0 {
		goto k
	}
	ir = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+267, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[26]))) = do
	if do == 0 {
		goto k
	}
	is = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+312, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[27]))) = dp
	if dp == 0 {
		goto k
	}
	it = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+365, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[28]))) = dq
	if dq == 0 {
		goto k
	}
	iu = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+401, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[29]))) = dr
	if dr == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	b8 = 120
a1:
	du = 0
	b9 = 1
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv+973364+b8)))
	ix = m.Env.PyObject_Hash(m, iw)
	a = m.M
	if ix == -1 {
		c = du
		d = b9
		goto a
	}
	dv = b8 + 4
	if dv != 572 {
		b8 = dv
		goto a1
	}
	iy = m.G1
	dw = m.Env.PyFloat_FromDouble(m, float64(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[30]))) = dw
	if dw == 0 {
		c = du
		d = b9
		goto a
	}
	ca = 0
	iz = m.G1
	dx = m.Env.PyLong_FromLong(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[31]))) = dx
	if dx == ca {
		c = ca
		d = b9
		goto a
	}
	iA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	dy = 1
	a1 = m.Env.PyTuple_Pack(m, dy, e)
	a = m.M
	if a1 == 0 {
		goto a2
	}
	dz = m.G1
	dA = Fn7612(m, 0, dz+829808, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[32]))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dB {
		dD = dA
		goto a3
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC
	if dC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[32])))
	dD = iC
a3:
	if dD != 0 {
		goto G
	}
a2:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto G
	}
	c = 1
	d = dy
	goto a
aX:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+973364+bz+120))) = bB
	dj = b6 + df
	dk = b7 + 1
	if dk != 106 {
		bz = bz + 4
		b6 = dj
		b7 = dk
		goto aW
	}
	goto a0
k:
	cJ = 0
	cK = 1
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		c = cJ
		d = cK
		goto a
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ == 0 {
		hT = cJ
		hU = cK
		goto E
	}
	c = cJ
	d = cK
	goto a
G:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto f
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[33])))
	if iG == 0 {
		goto a5
	}
	cb = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[16])))
	iI = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	iK = m.Env.PyObject_SetAttr(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		goto f
	}
a5:
	cc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cc == 0 {
		goto f
	}
	iL = m.G1
	iM = m.Env.PyDict_GetItemString(m, cc, iL+63841)
	a = m.M
	if iM != 0 {
		goto a6
	}
	dE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	iO = m.Env.PyDict_SetItemString(m, cc, dE+63841, iN)
	a = m.M
	if iO < 0 {
		goto f
	}
a6:
	V = m.G1
	cd = m.G9
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39]))) = V + 973904
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40]))) = V + 973836
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[41]))) = V + 973804
	iP = Fn7613(m)
	a = m.M
	if iP < 0 {
		goto f
	}
	iQ = Fn7614(m)
	a = m.M
	if iQ < 0 {
		goto f
	}
	iR = Fn7615(m)
	a = m.M
	if iR < 0 {
		goto f
	}
	dF = m.G1
	nT = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = nT
	iS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[43])))
	T = Fn7616(m, iS, e+48, 2)
	a = m.M
	if T == 0 {
		goto f
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44])))
	bC = 1
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[42])))
	aE = Fn7617(m, T, dI)
	a = m.M
	if aE == 0 {
		an = bC
		ao = T
		goto i
	}
	dJ = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[17])))
	iV = m.Env.PyDict_SetItem(m, iU, dI, aE)
	a = m.M
	if iV < dJ {
		P = aE
		Q = bC
		R = dJ
		S = T
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = Fn7617(m, T, dH)
	a = m.M
	if aF == 0 {
		an = bC
		ao = T
		goto i
	}
	dM = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[17])))
	iY = m.Env.PyDict_SetItem(m, iX, dH, aF)
	a = m.M
	if iY < dM {
		P = aF
		Q = bC
		R = dM
		S = T
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dR = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iZ
	ce = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[46])))
	ar = Fn7616(m, i0, e+48, ce)
	a = m.M
	if ar != 0 {
		goto a7
	}
	c = ce
	d = 3
	goto a
f:
	hO = 1
	c = hO
	d = hO
	goto a
o:
	if aC == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	bS = 1
	if aB == 0 {
		c = bS
		d = aA
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hM {
		c = bS
		d = aA
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hN
	if hN != 0 {
		c = bS
		d = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bS
	d = aA
	goto a
p:
	hI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hI {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hJ
	if hJ != 0 {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aA = aV
	aB = aW
	aC = aX
	goto o
q:
	if bt == 0 {
		aA = bq
		aB = br
		aC = bs
		goto o
	}
	aV = bq
	aW = br
	aX = bs
	aY = bt
	goto p
t:
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bl
	br = bm
	bs = bn
	bt = bp
	goto q
r:
	if bj == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto q
	}
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	goto t
K:
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hE {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	if hF != 0 {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bg = bN
	bh = bO
	bi = bP
	bj = bQ
	bk = bR
	goto r
d:
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto L
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if E == 0 {
		bg = F
		bh = G
		bi = H
		bj = I
		bk = J
		goto r
	}
	bM = E
	bN = F
	bO = G
	bP = H
	bQ = I
	bR = J
	goto K
M:
	hB = 0
	E = hB
	F = hw
	G = hx
	H = hy
	u = hz
	I = hB
	J = hA
	goto d
b:
	hv = 0
	hw = k
	hx = l
	hy = hv
	hz = n
	hA = hv
	goto M
i:
	k = an
	l = 0
	n = ao
	goto b
c:
	E = y
	F = z
	G = A
	H = B
	u = C
	I = 0
	J = D
	goto d
e:
	hu = 0
	y = P
	z = Q
	A = R
	B = hu
	C = S
	D = hu
	goto c
a7:
	dS = 3
	i1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[45])))
	aG = Fn7617(m, ar, dT)
	a = m.M
	if aG == 0 {
		an = dS
		ao = ar
		goto i
	}
	dU = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[17])))
	i4 = m.Env.PyDict_SetItem(m, i3, dT, aG)
	a = m.M
	if i4 < dU {
		P = aG
		Q = dS
		R = dU
		S = ar
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	a2 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i8
	dZ = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[51])))
	r = Fn7616(m, i9, e+48, dZ)
	a = m.M
	if r == 0 {
		c = ce
		d = dZ
		goto a
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[50])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[49])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[48])))
	aa = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[47])))
	aH = Fn7617(m, r, d3)
	a = m.M
	if aH == 0 {
		an = aa
		ao = r
		goto i
	}
	d4 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[17])))
	jc = m.Env.PyDict_SetItem(m, jb, d3, aH)
	a = m.M
	if jc < d4 {
		P = aH
		Q = aa
		R = d4
		S = r
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	aI = Fn7617(m, r, d2)
	a = m.M
	if aI == 0 {
		an = aa
		ao = r
		goto i
	}
	d7 = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[17])))
	jf = m.Env.PyDict_SetItem(m, je, d2, aI)
	a = m.M
	if jf < d7 {
		P = aI
		Q = aa
		R = d7
		S = r
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	aJ = Fn7617(m, r, d1)
	a = m.M
	if aJ == 0 {
		an = aa
		ao = r
		goto i
	}
	ea = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[17])))
	ji = m.Env.PyDict_SetItem(m, jh, d1, aJ)
	a = m.M
	if ji < ea {
		P = aJ
		Q = aa
		R = ea
		S = r
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	aK = Fn7617(m, r, d0)
	a = m.M
	if aK == 0 {
		an = aa
		ao = r
		goto i
	}
	ed = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[17])))
	jl = m.Env.PyDict_SetItem(m, jk, d0, aK)
	a = m.M
	if jl < ed {
		P = aK
		Q = aa
		R = ed
		S = r
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ei = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jm
	bE = 1
	jn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[53])))
	as = Fn7616(m, jn, e+48, bE)
	a = m.M
	if as == 0 {
		c = bE
		d = 5
		goto a
	}
	ej = 5
	jo = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[52])))
	aL = Fn7617(m, as, ek)
	a = m.M
	if aL == 0 {
		an = ej
		ao = as
		goto i
	}
	el = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[17])))
	jr = m.Env.PyDict_SetItem(m, jq, ek, aL)
	a = m.M
	if jr < el {
		P = aL
		Q = ej
		R = el
		S = as
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto U
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = bE
		d = 10
		goto a
	}
	bF = 0
	eq = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
	ju = m.Env.PyDict_SetItem(m, j, js, jt)
	a = m.M
	if !(bF <= ju) {
		k = 10
		l = bF
		n = j
		goto b
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		k = 12
		l = bF
		n = j
		goto b
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		P = o
		Q = 12
		R = bF
		S = j
		goto e
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[54])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[56])))
	jx = m.Env.PyDict_SetItem(m, ab, jv, jw)
	a = m.M
	if jx < er {
		be = er
		bf = ab
		goto n
	}
	et = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[57])))
	jA = m.Env.PyDict_SetItem(m, o, jz, ab)
	a = m.M
	if jA < et {
		be = et
		bf = ab
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	ew = 13
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		cI = ew
		goto u
	}
	ex = 0
	ey = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[54])))
	jC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[56])))
	jD = m.Env.PyDict_SetItem(m, ac, jB, jC)
	a = m.M
	if jD < ex {
		aQ = o
		aR = ew
		aS = ex
		aT = j
		aU = ac
		goto m
	}
	ez = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[58])))
	jG = m.Env.PyDict_SetItem(m, o, jF, ac)
	a = m.M
	if jG < ez {
		be = ez
		bf = ac
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	eC = 14
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		cI = eC
		goto u
	}
	eD = 0
	eE = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[54])))
	jI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[56])))
	jJ = m.Env.PyDict_SetItem(m, ad, jH, jI)
	a = m.M
	if jJ < eD {
		aQ = o
		aR = eC
		aS = eD
		aT = j
		aU = ad
		goto m
	}
	eF = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[59])))
	jM = m.Env.PyDict_SetItem(m, o, jL, ad)
	a = m.M
	if jM < eF {
		be = eF
		bf = ad
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	cf = 15
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cI = cf
		goto u
	}
	eI = 0
	eJ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[54])))
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[60])))
	jP = m.Env.PyDict_SetItem(m, U, jN, jO)
	a = m.M
	if jP < eI {
		aQ = o
		aR = cf
		aS = eI
		aT = j
		aU = U
		goto m
	}
	eK = 0
	eL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[61])))
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[31])))
	jS = m.Env.PyDict_SetItem(m, U, jQ, jR)
	a = m.M
	if jS < eK {
		aQ = o
		aR = cf
		aS = eK
		aT = j
		aU = U
		goto m
	}
	eM = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[62])))
	jV = m.Env.PyDict_SetItem(m, o, jU, U)
	a = m.M
	if jV < eM {
		be = eM
		bf = U
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	eP = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[63])))
	jY = m.Env.PyDict_SetItem(m, j, jX, o)
	a = m.M
	if eP <= jY {
		goto a8
	}
	P = o
	Q = 10
	R = eP
	S = j
	goto e
m:
	ht = 0
	E = aQ
	F = aR
	G = aS
	H = ht
	u = aT
	I = aU
	J = ht
	goto d
n:
	aQ = o
	aR = 12
	aS = be
	aT = j
	aU = bf
	goto m
u:
	P = o
	Q = cI
	R = 0
	S = j
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	bG = 0
	eS = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[17])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[64])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, j)
	a = m.M
	if !(bG <= j1) {
		k = 9
		l = bG
		n = j
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto ab
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[52])))
	aM = Fn7618(m, j3)
	a = m.M
	if aM == 0 {
		c = bE
		d = 20
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	eV = 20
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p == 0 {
		k = eV
		l = bG
		n = aM
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eY + 1
a9:
	s = Fn7619(m, p)
	a = m.M
	if s == 0 {
		cg = 0
		E = p
		F = eV
		G = bG
		H = cg
		u = p
		I = cg
		J = cg
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	K = Fn7620(m, s)
	a = m.M
	if K != 0 {
		goto ba
	}
	cE = p
	cF = 20
	cG = s
ae:
	cH = 0
	bM = cE
	bN = cF
	bO = cH
	bP = cH
	bQ = cG
	bR = cH
	goto K
ba:
	bH = 20
	ch = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[65])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[66])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[67])))
	w = Fn7621(m, K, s, e1, e1, j4, j5)
	a = m.M
	if w == 0 {
		aQ = p
		aR = bH
		aS = 0
		aT = K
		aU = s
		goto m
	}
	if s == p {
		goto bb
	}
	e2 = 0
	j6 = m.G1
	j7 = m.Env.PyDict_SetItemString(m, w, j6+88616, p)
	a = m.M
	if !(e2 <= j7) {
		E = p
		F = bH
		G = e2
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j9 = m.G9
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[68])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[69])))
	if j8 != j9 {
		goto bc
	}
	ka = m.Env.PyDict_SetItem(m, w, e7, e6)
	a = m.M
	e8 = ka
bd:
	ci = 0
	if ci <= e8 {
		goto be
	}
	cz = 33
	cA = ci
	cB = K
	cC = s
	cD = w
ag:
	hs = 0
	E = hs
	F = cz
	G = cA
	H = hs
	u = cB
	I = cC
	J = cD
	goto d
bc:
	kb = m.Env.PyObject_SetItem(m, w, e7, e6)
	a = m.M
	e8 = kb
	goto bd
be:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[65])))
	at = Fn7622(m, K, kd, s, w)
	a = m.M
	if at == 0 {
		cz = bH
		cA = ci
		cB = K
		cC = s
		cD = w
		goto ag
	}
	ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	e9 = 0
	fa = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[17])))
	kg = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[65])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, at)
	a = m.M
	if !(e9 <= kh) {
		E = at
		F = bH
		G = e9
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fb {
		goto ah
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fc
	if fc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		goto ai
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto ak
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bI = 1
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bI
		d = 36
		goto a
	}
	fj = 0
	bJ = 36
	fk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[70])))
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[71])))
	kk = m.Env.PyDict_SetItem(m, x, ki, kj)
	a = m.M
	if kk < fj {
		ak = bJ
		al = fj
		am = x
		goto j
	}
	fl = 0
	fm = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[72])))
	km = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[73])))
	kn = m.Env.PyDict_SetItem(m, x, kl, km)
	a = m.M
	if kn < fl {
		ak = bJ
		al = fl
		am = x
		goto j
	}
	cj = 0
	fn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[74])))
	kp = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[71])))
	kq = m.Env.PyDict_SetItem(m, x, ko, kp)
	a = m.M
	if kq < cj {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	a3 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	ks = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[66])))
	kt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	ku = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	ae = Fn7623(m, a3+829712, kr, ks, kt, ku)
	a = m.M
	if ae == 0 {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	if a4 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	fo = 0
	fp = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[17])))
	kx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[75])))
	ky = m.Env.PyDict_SetItem(m, kw, kx, ae)
	a = m.M
	if fo <= ky {
		goto bf
	}
	k = 36
	l = fo
	n = ae
	goto b
j:
	hr = 0
	bl = ak
	bm = al
	bn = hr
	bo = am
	bp = hr
	goto t
bf:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto al
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fr
	if fr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = bI
		d = 42
		goto a
	}
	fs = 0
	ck = 42
	ft = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[70])))
	kA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[71])))
	kB = m.Env.PyDict_SetItem(m, L, kz, kA)
	a = m.M
	if kB < fs {
		k = ck
		l = fs
		n = L
		goto b
	}
	cl = 0
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[74])))
	kD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[71])))
	kE = m.Env.PyDict_SetItem(m, L, kC, kD)
	a = m.M
	if kE < cl {
		k = ck
		l = cl
		n = L
		goto b
	}
	a5 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[77])))
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[66])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[78])))
	af = Fn7623(m, a5+829728, kF, kG, kH, kI)
	a = m.M
	if af == 0 {
		k = ck
		l = cl
		n = L
		goto b
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	if a6 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	fv = 0
	fw = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	kL = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[77])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, af)
	a = m.M
	if !(fv <= kM) {
		ak = 42
		al = fv
		am = af
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = bI
		d = 46
		goto a
	}
	fz = 0
	cm = 46
	fA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[70])))
	kO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[71])))
	kP = m.Env.PyDict_SetItem(m, N, kN, kO)
	a = m.M
	if kP < fz {
		ak = cm
		al = fz
		am = N
		goto j
	}
	cn = 0
	fB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[74])))
	kR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[71])))
	kS = m.Env.PyDict_SetItem(m, N, kQ, kR)
	a = m.M
	if kS < cn {
		ak = cm
		al = cn
		am = N
		goto j
	}
	a7 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79])))
	kU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	kV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[17])))
	kW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	ag = Fn7623(m, a7+829744, kT, kU, kV, kW)
	a = m.M
	if ag == 0 {
		ak = cm
		al = cn
		am = N
		goto j
	}
	kX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
	if a8 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	fC = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[17])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[79])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ag)
	a = m.M
	if !(bK <= k0) {
		k = 46
		l = bK
		n = ag
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[48])))
	aN = Fn7618(m, k2)
	a = m.M
	if aN == 0 {
		c = bI
		d = 52
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aN
	fF = 52
	q = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if q == 0 {
		k = fF
		l = bK
		n = aN
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fI + 1
bg:
	f = Fn7619(m, q)
	a = m.M
	if f == 0 {
		co = 0
		E = co
		F = fF
		G = bK
		H = co
		u = q
		I = q
		J = co
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	g = Fn7620(m, f)
	a = m.M
	if g == 0 {
		fL = 0
		bl = 52
		bm = fL
		bn = fL
		bo = q
		bp = f
		goto t
	}
	cp = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[81])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[66])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[82])))
	b = Fn7621(m, g, f, fM, fM, k3, k4)
	a = m.M
	if b == 0 {
		cz = 52
		cA = 0
		cB = g
		cC = q
		cD = f
		goto ag
	}
	if f == q {
		goto bh
	}
	fN = 0
	k5 = m.G1
	k6 = m.Env.PyDict_SetItemString(m, b, k5+88616, q)
	a = m.M
	if k6 < fN {
		Y = fN
		Z = q
		goto g
	}
bh:
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto ar
	}
	fQ = 0
	fR = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[57])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[83])))
	k9 = m.Env.PyDict_SetItem(m, h, k7, k8)
	a = m.M
	if k9 < fQ {
		Y = fQ
		Z = h
		goto g
	}
	fS = 0
	fT = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[84])))
	lb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[85])))
	lc = m.Env.PyDict_SetItem(m, h, la, lb)
	a = m.M
	if lc < fS {
		Y = fS
		Z = h
		goto g
	}
	fU = 0
	fV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[58])))
	le = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[86])))
	lf = m.Env.PyDict_SetItem(m, h, ld, le)
	a = m.M
	if lf < fU {
		Y = fU
		Z = h
		goto g
	}
	fW = 0
	fX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[59])))
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[87])))
	li = m.Env.PyDict_SetItem(m, h, lg, lh)
	a = m.M
	if li < fW {
		Y = fW
		Z = h
		goto g
	}
	fY = 0
	fZ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[62])))
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[88])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fY {
		Y = fY
		Z = h
		goto g
	}
	f0 = 0
	f1 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[89])))
	ln = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[90])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < f0 {
		Y = f0
		Z = h
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lq = m.G9
	lr = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[91])))
	if lp != lq {
		goto bi
	}
	ls = m.Env.PyDict_SetItem(m, b, f2, h)
	a = m.M
	f3 = ls
bj:
	f4 = 0
	if f3 < f4 {
		Y = f4
		Z = h
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto as
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lv = m.G9
	lw = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[57])))
	if lu != lv {
		goto bk
	}
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, b, f7, lx)
	a = m.M
	f8 = ly
bl:
	f9 = 0
	if f9 <= f8 {
		goto bm
	}
	y = b
	z = 69
	A = f9
	B = 0
	C = g
	D = f
	goto c
g:
	E = b
	F = 52
	G = Y
	H = 0
	u = g
	I = Z
	J = f
	goto d
ar:
	hq = 0
	y = b
	z = 52
	A = hq
	B = hq
	C = g
	D = f
	goto c
bi:
	lt = m.Env.PyObject_SetItem(m, b, f2, h)
	a = m.M
	f3 = lt
	goto bj
bk:
	lz = m.G5
	lA = m.Env.PyObject_SetItem(m, b, f7, lz)
	a = m.M
	f8 = lA
	goto bl
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[84])))
	if lB != lC {
		goto bn
	}
	lE = m.G5
	lF = m.Env.PyDict_SetItem(m, b, ga, lE)
	a = m.M
	gb = lF
bo:
	gc = 0
	if gc <= gb {
		goto bp
	}
	y = b
	z = 83
	A = gc
	B = 0
	C = g
	D = f
	goto c
bn:
	lG = m.G5
	lH = m.Env.PyObject_SetItem(m, b, ga, lG)
	a = m.M
	gb = lH
	goto bo
bp:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lJ = m.G9
	lK = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[58])))
	if lI != lJ {
		goto bq
	}
	lL = m.G5
	lM = m.Env.PyDict_SetItem(m, b, gd, lL)
	a = m.M
	ge = lM
br:
	gf = 0
	if gf <= ge {
		goto bs
	}
	y = b
	z = 97
	A = gf
	B = 0
	C = g
	D = f
	goto c
bq:
	lN = m.G5
	lO = m.Env.PyObject_SetItem(m, b, gd, lN)
	a = m.M
	ge = lO
	goto br
bs:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G9
	lR = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[59])))
	if lP != lQ {
		goto bt
	}
	lS = m.G5
	lT = m.Env.PyDict_SetItem(m, b, gg, lS)
	a = m.M
	gh = lT
bu:
	gi = 0
	if gi <= gh {
		goto bv
	}
	y = b
	z = 110
	A = gi
	B = 0
	C = g
	D = f
	goto c
bt:
	lU = m.G5
	lV = m.Env.PyObject_SetItem(m, b, gg, lU)
	a = m.M
	gh = lV
	goto bu
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[62])))
	if lW != lX {
		goto bw
	}
	lZ = m.G5
	l1 = m.Env.PyDict_SetItem(m, b, gj, lZ)
	a = m.M
	gk = l1
bx:
	gl = 0
	if gl <= gk {
		goto by
	}
	y = b
	z = 123
	A = gl
	B = 0
	C = g
	D = f
	goto c
bw:
	l2 = m.G5
	l3 = m.Env.PyObject_SetItem(m, b, gj, l2)
	a = m.M
	gk = l3
	goto bx
by:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G9
	l6 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[89])))
	if l4 != l5 {
		goto bz
	}
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, b, gm, l7)
	a = m.M
	gn = l8
bA:
	cq = 0
	if cq <= gn {
		goto bB
	}
	y = b
	z = 135
	A = cq
	B = 0
	C = g
	D = f
	goto c
bz:
	l9 = m.G5
	ma = m.Env.PyObject_SetItem(m, b, gm, l9)
	a = m.M
	gn = ma
	goto bA
bB:
	ah = 148
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[50])))
	aO = Fn7618(m, mc)
	a = m.M
	if aO == 0 {
		y = b
		z = ah
		A = cq
		B = 0
		C = g
		D = f
		goto c
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cr
	gp = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = md
	au = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[93])))
	if au == 0 {
		y = b
		z = ah
		A = aO
		B = cr
		C = g
		D = f
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gq + 1
bC:
	ai = m.Env.PyObject_Vectorcall(m, aO, e+52, int32(-2147483648), au)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
au:
	if ai == 0 {
		y = b
		z = ah
		A = 0
		B = cr
		C = g
		D = f
		goto c
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		y = b
		z = ah
		A = 0
		B = ai
		C = g
		D = f
		goto c
	}
	cs = 0
	gv = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[74])))
	mf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[94])))
	mg = m.Env.PyDict_SetItem(m, W, me, mf)
	a = m.M
	if !(cs <= mg) {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	a9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[95])))
	mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[66])))
	mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[17])))
	mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[96])))
	av = Fn7623(m, a9+829760, mh, mi, mj, mk)
	a = m.M
	if av == 0 {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
	if ba == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aw = Fn7624(m, ai, e+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	gy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gy {
		goto aw
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aw == 0 {
		gA = 0
		y = b
		z = ah
		A = gA
		B = gA
		C = g
		D = f
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mn = m.G9
	mo = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[97])))
	if mm != mn {
		goto bD
	}
	mp = m.Env.PyDict_SetItem(m, b, gB, aw)
	a = m.M
	gC = mp
bE:
	gD = 0
	if gD <= gC {
		goto bF
	}
	E = b
	F = ah
	G = gD
	H = 0
	u = g
	I = aw
	J = f
	goto d
bD:
	mq = m.Env.PyObject_SetItem(m, b, gB, aw)
	a = m.M
	gC = mq
	goto bE
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[81])))
	ax = Fn7622(m, g, ms, f, b)
	a = m.M
	if ax == 0 {
		goto ar
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gG = 0
	gH = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[17])))
	mv = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[81])))
	mw = m.Env.PyDict_SetItem(m, mu, mv, ax)
	a = m.M
	if mw < gG {
		Y = gG
		Z = ax
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto ay
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gJ
	if gJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto aA
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	bL = 1
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		c = bL
		d = 159
		goto a
	}
	gQ = 0
	ct = 159
	gR = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[98])))
	my = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[73])))
	mz = m.Env.PyDict_SetItem(m, O, mx, my)
	a = m.M
	if !(gQ <= mz) {
		aV = ct
		aW = 0
		aX = gQ
		aY = O
		goto p
	}
	cu = 0
	gS = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[74])))
	mB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[99])))
	mC = m.Env.PyDict_SetItem(m, O, mA, mB)
	a = m.M
	if !(cu <= mC) {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	bb = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[100])))
	mE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66])))
	mF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[17])))
	mG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[101])))
	aj = Fn7623(m, bb+829776, mD, mE, mF, mG)
	a = m.M
	if aj == 0 {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = O
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	if bc == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gT = 0
	gU = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[17])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[100])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aj)
	a = m.M
	if !(gT <= mK) {
		k = 159
		l = gT
		n = aj
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gV {
		goto aC
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	if gW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = bL
		d = 165
		goto a
	}
	gX = 0
	ay = 165
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[102])))
	mN = m.G5
	mO = m.Env.PyDict_SetItem(m, i, mM, mN)
	a = m.M
	if mO < gX {
		k = ay
		l = gX
		n = i
		goto b
	}
	gY = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[58])))
	mR = m.G5
	mS = m.Env.PyDict_SetItem(m, i, mQ, mR)
	a = m.M
	if mS < gY {
		k = ay
		l = gY
		n = i
		goto b
	}
	gZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[59])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, i, mU, mV)
	a = m.M
	if mW < gZ {
		k = ay
		l = gZ
		n = i
		goto b
	}
	g0 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[62])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, i, mY, mZ)
	a = m.M
	if m0 < g0 {
		k = ay
		l = g0
		n = i
		goto b
	}
	cv = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[89])))
	m3 = m.G5
	m4 = m.Env.PyDict_SetItem(m, i, m2, m3)
	a = m.M
	if m4 < cv {
		k = ay
		l = cv
		n = i
		goto b
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		k = ay
		l = cv
		n = i
		goto b
	}
	g1 = 0
	g2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[102])))
	m6 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[103])))
	m7 = m.Env.PyDict_SetItem(m, t, m5, m6)
	a = m.M
	if m7 < g1 {
		az = g1
		goto l
	}
	g3 = 0
	g4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[58])))
	m9 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[104])))
	na = m.Env.PyDict_SetItem(m, t, m8, m9)
	a = m.M
	if na < g3 {
		az = g3
		goto l
	}
	g5 = 0
	g6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[59])))
	nc = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[105])))
	nd = m.Env.PyDict_SetItem(m, t, nb, nc)
	a = m.M
	if nd < g5 {
		az = g5
		goto l
	}
	g7 = 0
	g8 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[62])))
	nf = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[106])))
	ng = m.Env.PyDict_SetItem(m, t, ne, nf)
	a = m.M
	if ng < g7 {
		az = g7
		goto l
	}
	g9 = 0
	ha = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[89])))
	ni = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[107])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if nj < g9 {
		az = g9
		goto l
	}
	cw = 0
	hb = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[74])))
	nl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[108])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if nm < cw {
		az = cw
		goto l
	}
	bd = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[109])))
	no = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[66])))
	np = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[17])))
	nq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[110])))
	X = Fn7623(m, bd+829792, nn, no, np, nq)
	a = m.M
	if X == 0 {
		az = cw
		goto l
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
bH:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	hg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hg {
		goto aE
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hh
	if hh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	hi = 0
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[17])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[109])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, X)
	a = m.M
	if hi <= nu {
		goto bI
	}
	cE = X
	cF = 165
	cG = hi
	goto ae
l:
	hw = ay
	hx = az
	hy = 0
	hz = i
	hA = t
	goto M
bI:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	cx = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[17])))
	nw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	nx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[23])))
	ny = m.Env.PyDict_SetItem(m, nv, nw, nx)
	a = m.M
	if !(0 <= ny) {
		c = bL
		d = 237
		goto a
	}
	cy = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[17])))
	nA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[112])))
	nB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = bL
		d = 241
		goto a
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto f
	}
	hm = 0
	hn = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[17])))
	nE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[113])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, aP)
	a = m.M
	if !(hm <= nF) {
		cE = aP
		cF = 1
		cG = hm
		goto ae
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ho {
		goto h
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hp
	if hp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
aK:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto h
	}
	nO = m.G1
	nP = m.G3
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	m.Env.PyErr_SetString(m, nQ, nO+63836)
	a = m.M
	goto h
aM:
	hZ = 0
	goto aN
}
func Fn10166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, kB, b, kC, dD, kD, dE, kE, kF, an, dF, dG, kG, dH, dI, dJ int32
	var kH, dK, kI, dL, kJ, kK, dM, cw, dN, kL, cx, kM, bj, dO, dP, kN int32
	var kO, kP, dQ, cy, dR, bk, bl, kQ, aH, dS, dT, dU, bY, bm, kR, cz int32
	var dV, dW, cA, bZ, aI, aJ, I, bn, b0, f, cB, aK, cC, aL, cD, aM int32
	var cE, bo, cF, dX, dY, dZ, d0, kS, kT, g, d1, d2, bp, d3, kU, kV int32
	var d4, d5, cG, d6, kW, cH, cI, d7, kX, d8, cJ, d9, ea, bq, kY, kZ int32
	var k0, k1, cK, eb, ec, k2, k3, k4, b1, ed, cL, ee, cM, ef, cN, eg int32
	var eh, s, ei, ej, ek, k5, k6, b2, aN, el, k7, em, k8, en, k9, la int32
	var eo, ep, c, eq, er, d, es, et, eu, e, ev, ew, ex, ey, lb, cO int32
	var lc, br, ez, eA, ld, le, lf, cP, cQ, bs, b3, eB, eC, eD, eE, eF int32
	var lg, cR, lh, bt, eG, eH, eI, li, lj, lk, cS, cT, cU, eJ, eK, eL int32
	var ll, eM, lm, eN, ln, lo, eO, eP, eQ, lp, eR, lq, eS, lr, ls, eT int32
	var eU, eV, bu, lt, lu, ao, eW, lv, eX, lw, eY, lx, ly, eZ, e0, e1 int32
	var e2, b4, e3, e4, lz, lA, e5, ap, e6, lB, lC, e7, e8, e9, fa, lD int32
	var cV, fb, lE, b5, lF, J, fc, lG, lH, lI, lJ, fd, fe, ff, fg, fh int32
	var lK, fi, lL, lM, fj, fk, fl, fm, fn, fo, fp, cW, fq, fr, fs, lN int32
	var ft, lO, lP, fu, fv, fw, bv, lQ, lR, V, lS, lT, bw, bx, fx, fy int32
	var cX, cY, fz, fA, aq, by, b6, b7, fB, aO, fC, fD, aP, fE, fF, lU int32
	var lV, O, bz, lW, fG, lX, fH, lY, lZ, ar, l2, l3, b8, cZ, fI, fJ int32
	var fK, fL, b9, bA, fM, fN, l4, W, fO, P, fP, fQ, fR, fS, fT, fU int32
	var fV, bB, bC, l5, fW, l6, fX, l7, l8, fY, fZ, l9, f0, ma, f1, mb int32
	var mc, f2, c0, f3, f4, md, f5, me, f6, mf, mg, as, f7, f8, mh, mi int32
	var f9, ga, gb, ca, gc, mj, gd, mk, ge, ml, mm, X, cb, c1, mn, gf int32
	var mo, mp, mq, mr, ms, Y, gg, gh, K, gi, gj, gk, mt, aQ, bD, aR int32
	var mu, mv, bE, cc, gl, mw, mx, gm, bF, gn, gp, gq, gr, c2, c3, c4 int32
	var gs, c5, gt, c6, c7, bG, c8, bH, gu, c9, cd, at, bI, bJ, my, au int32
	var av, da, mz, mA, bK, ce, gv, mB, mC, bL, gw, gx, gy, gz, gA, gB int32
	var gC, gD, Z, aa, mD, gE, mE, gF, mF, mG, L, gG, gH, gI, mH, db int32
	var mI, i, gJ, gK, gL, mJ, mK, mL, mM, gM, gN, gO, gP, bM, mN, mO int32
	var aS, gQ, gR, mP, mQ, gS, gT, gU, gV, mR, gW, mS, gX, mT, mU, mV int32
	var mW, gY, gZ, mX, g0, mY, g1, mZ, m0, m1, m2, g2, g3, m3, g4, m4 int32
	var g5, m5, m6, m7, m8, g6, g7, g8, bN, m9, na, aw, g9, nb, ha, nc int32
	var hb, nd, ne, hc, hd, he, hf, hg, nf, hh, ng, hi, nh, ni, nj, nk int32
	var hj, dc, nl, hk, nm, hl, nn, no, N, hm, hn, ho, np, dd, nq, h int32
	var hp, hq, hr, nr, ns, nt, nu, hs, ht, hu, nv, hv, nw, hw, nx, ny int32
	var B, hx, nz, nA, nB, nC, hy, hz, hA, hB, hC, bO, nD, nE, hD, de int32
	var nF, hE, nG, hF, nH, nI, nJ, nK, hG, hH, ax, nL, hI, nM, hJ, nN int32
	var nO, hK, hL, hM, nP, hN, nQ, hO, nR, nS, ay, hP, nT, nU, hQ, hR int32
	var hS, hT, nV, hU, nW, hV, nX, nY, nZ, n0, hW, n1, df, n2, n3, hX int32
	var az, n4, n5, n6, n7, hY, dg, hZ, n8, h0, n9, oa, ob, oc, h1, bP int32
	var od, oe, of, og, h2, oh, oi, oj, ok, ol, om, on, aT, cf, h3, h4 int32
	var h5, h6, h7, oo, op, aU, h8, h9, ia, ib, dh, ic, oq, or, id, ie int32
	var os, ot, ig, ih, ou, ii, ov, ij, ow, ox, aA, ik, il, oy, oz, im int32
	var in, io, ip, iq, ir, is, oA, it, oB, oC, iu, iv, oD, iw, oE, ix int32
	var oF, oG, C, iy, oH, oI, oJ, oK, iz, iA, iB, iC, iD, di, oL, iE int32
	var oM, iF, oN, oO, D, iG, oP, oQ, oR, oS, iH, iI, iJ, iK, iL, oT int32
	var iM, oU, iN, oV, oW, aB, iO, iP, oX, oY, iQ, oZ, iR, o0, o1, o2 int32
	var o3, iS, iT, iU, iV, iW, cg, j, k, iX, E, F, dj, ch, ci, dk int32
	var dl, dm, dn, do, dp, dq, cj, ab, o4, iY, o5, iZ, o6, o7, aV, o8 int32
	var o9, ck, cl, i0, i1, i2, i3, bQ, aW, i4, i5, i6, aC, i7, i8, i9 int32
	var ja, jb, jc, cm, pa, jd, pb, je, pc, pd, aD, jf, pe, pf, jg, jh int32
	var ji, dr, pg, cn, ds, ph, pi, pj, jj, jk, pk, pl, aX, jl, jm, jn int32
	var jo, jp, jq, dt, jr, js, jt, bR, du, dv, dw, ju, jv, pm, pn, po int32
	var pp, pq, bS, jw, jx, jy, jz, jA, jB, jC, co, cp, Q, R, S, T int32
	var jD, pr, ps, pt, jE, jF, jG, jH, jI, jJ, jK, jL, aY, pu, pv, ac int32
	var bT, pw, px, t, dx, py, dy, jM, jN, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, bU, pK, aE, dz, jO, jP, pL, pM, pN, jQ, jR, jS int32
	var bV, jT, jU, pO, pP, pQ, pR, aZ, a0, jV, jW, dA, dB, jX, jY, aF int32
	var bW, cq, cr, jZ, a1, j0, j1, j2, j3, dC, a2, j4, j5, aG, a3, a4 int32
	var a5, a6, a7, l, n, o, p, q, r, u, v, w, x, y, z, A int32
	var bX, ad, G, H, ae, af, ag, ah, ai, aj, ak, al, am, cs, j6, j7 int32
	var j8, j9, ct, ka, kb, cu, kc, kd, cv, ke, kf, kg, kh, ki, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bi int32
	_, _, _, _ = k1, k4, mq, pq
	U = 0
	kB = m.G0
	b = kB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	kC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[114])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if dE == U {
		goto bm
	}
	kE = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	an = kE
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto bo
	}
	aI = 0
	aJ = 339
g:
	I = 0
	ad = I
	G = I
	H = aI
	ae = aJ
	af = I
	ag = I
	ah = I
	ai = I
	aj = I
	ak = I
	al = I
	am = I
e:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ct == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
s:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kg {
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kh
	if kh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	ki = m.G1
	Fn10030(m, ki+49831, ae, ki+1036)
	a = m.M
	a8 = 0
	a9 = ad
	ba = af
	bb = ag
	bc = ah
	bd = ai
	be = aj
	bf = ak
	bg = al
	bh = am
S:
	if bf == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bc == 0 {
		goto z
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kp {
		goto z
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kq
	if kq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kr {
		goto A
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ks
	if ks != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if bh == 0 {
		goto B
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kt {
		goto B
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ku
	if ku != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bb == 0 {
		goto C
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kv {
		goto C
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kw
	if kw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	if a9 == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if bg == 0 {
		bi = a8
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kz {
		bi = a8
		goto h
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kA
	if kA != 0 {
		bi = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = a8
h:
	m.G0 = b + 128
	return bi
bm:
	kF = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	an = kF
	goto bn
c:
	bX = 0
	ad = bX
	G = u
	H = v
	ae = w
	af = bX
	ag = bX
	ah = x
	ai = y
	aj = z
	ak = A
	al = bX
	am = bX
	goto e
T:
	u = 0
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
a:
	u = 0
	v = l
	w = n
	x = o
	y = p
	z = q
	A = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	u = 0
	v = aG
	w = a3
	x = a4
	y = a5
	z = a6
	A = a7
	goto c
U:
	jK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jK {
		goto V
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL
	if jL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[115])))
	ac = Fn10011(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	bT = 359
	if ac == aY {
		l = aY
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[116])))
	t = Fn10011(m, px)
	a = m.M
	if t == 0 {
		goto T
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	py = m.G33
	if dx != py {
		goto bp
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		jN = dy
		goto bq
	}
	jM = dy + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = jM
	jN = jM
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aE = t
	dz = jN
br:
	if 1073741823 < dz {
		goto W
	}
	jO = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jO
	if jO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	jP = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	pN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jQ = pN + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	jS = jR<<25>>31 + int32(uint32(jR)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jS
	bV = Fn10134(m, b+64, 3, jQ, jS)
	a = m.M
	if bV == 0 {
		goto T
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jT {
		goto X
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jU
	if jU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pP = m.G32
	if pO == pP {
		goto bs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aF = pQ
	bW = pR
	cq = b + 88
	cr = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	jZ = 0
	a1 = Fn10014(m, aF, cq, cr, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn9997(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j2 {
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j3
	if j3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	if a1 == dC {
		l = dC
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	a2 = 0
	Fn10067(m, a1, a2, a2, a2)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j4 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j5
	if j5 != 0 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aG = a2
	a3 = bT
	a4 = Q
	a5 = R
	a6 = S
	a7 = T
	goto f
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aa:
	jJ = 0
	u = jJ
	v = jJ
	w = jE
	x = jF
	y = jG
	z = jH
	A = jI
	goto c
ab:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto U
	}
	pr = m.G15
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = Fn10058(m, jD, ps)
	a = m.M
	if pt != 0 {
		goto bt
	}
	jE = bY
	jF = Q
	jG = R
	jH = S
	jI = T
	goto aa
bu:
	bn = b + 68
	b0 = 0
	cB = cA
	cC = b0
	cD = b0
	cE = b0
	cF = b0
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
bv:
	if bo == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dY
	if dY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bw:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, kT, b+64, int32(-2147483647), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	bp = 0
	if g == bp {
		bS = bp
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kU = m.G13
	if d3 == kU {
		goto bx
	}
	kV = m.G11
	if d3 != kV {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != 3 {
		bq = d4
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d6 {
		cH = d5
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d6 + 1
	kW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = kW
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d7 {
		d8 = cH
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d7 + 1
	kX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d8 = kX
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d9 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cN = cG
ae:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto af
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = cN
G:
	if aM == 0 {
		goto H
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == eu {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[120])))
	cO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[121])))
	lc = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cO, lc)
	a = m.M
	if br == ex {
		goto bC
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ez + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = br
bE:
	b3 = 0
	eB = Fn10167(m, d, bs)
	a = m.M
	if eB < b3 {
		eH = b3
		goto ag
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if eB != 0 {
		goto bF
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[120])))
	cR = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[122])))
	lh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cR, lh)
	a = m.M
	if bt == eE {
		goto bG
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ab = bt
bI:
	o4 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[123])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iZ == 0 {
		goto bJ
	}
	o6 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, l0, iY)
	a = m.M
	aV = o6
bK:
	if aV == 0 {
		du = b3
		goto K
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o9 = m.G32
	if o8 == o9 {
		goto bL
	}
	bQ = ab
	aW = 0
	i4 = -2147483646
	i5 = bn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	i6 = 0
	aC = Fn10014(m, bQ, i5, i4, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aW == i6 {
		goto L
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i7 {
		goto L
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i8
	if i8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i9 {
		goto ai
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ja
	if ja != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jb {
		goto aj
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jc
	if jc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if aC == cm {
		du = cm
		goto K
	}
	pa = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[124])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if je == 0 {
		goto bN
	}
	pc = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	aD = pc
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	if aD == 0 {
		jr = cm
		goto ak
	}
	jf = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[125])))
	jg = Fn10160(m, aD, pf)
	a = m.M
	if jg < jf {
		jr = jf
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jh {
		goto al
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ji
	if ji != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	if jg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	dr = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	cn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[127])))
	ds = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[128])))
	if ds != ph {
		goto bP
	}
	jj = 24
bQ:
	jk = *(*int32)(unsafe.Add(a, uint32(cn+jj)))
	if jk == 0 {
		goto am
	}
	pk = m.T0[jk].(func(*base.Module, int32, int32, int32, int32) int32)(m, cn, bn, -2147483646, 0)
	a = m.M
	aX = pk
bR:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	if aX != 0 {
		goto bS
	}
	js = jl
	jt = 356
bT:
	bR = 0
	ad = bR
	G = bR
	H = js
	ae = jt
	af = aC
	ag = bR
	ah = e
	ai = d
	aj = c
	ak = f
	al = bR
	am = bR
	goto e
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kG = m.G5
	if an == kG {
		goto bU
	}
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		bi = dH
		goto h
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	bi = dJ
	goto h
bU:
	kH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[129])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if dL == 0 {
		goto bV
	}
	kJ = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, l0, dK, l1)
	a = m.M
	dM = kJ
bW:
	cw = 0
	if cw <= dM {
		goto bX
	}
	aI = cw
	aJ = 346
	goto g
bV:
	kK = m.Env.PyObject_SetAttr(m, l0, dK, l1)
	a = m.M
	dM = kK
	goto bW
bX:
	dN = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[120])))
	cx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[116])))
	kM = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cx, kM)
	a = m.M
	if bj == 0 {
		goto bY
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = bj
b0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	kQ = m.G41
	aH = Fn10014(m, kQ, b+68, -2147483647, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ao:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	bY = 349
	if aH == dU {
		aI = bl
		aJ = bY
		goto g
	}
	bm = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(kR)+112))
	if cz == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	if cA != 0 {
		goto bu
	}
	bZ = 0
	cp = bm
	Q = bZ
	R = bZ
	S = bZ
	T = bZ
	goto ab
bY:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aq
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, dP, kO)
	a = m.M
	if kP != 0 {
		goto b1
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = dQ
b2:
	aI = dR
	aJ = 349
	goto g
aq:
	cy = Fn10033(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	if cy != 0 {
		bk = cy
		goto b0
	}
	dR = cw
	goto b2
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	co = 0
	ad = co
	G = jz
	H = jA
	ae = jB
	af = co
	ag = co
	ah = aK
	ai = aL
	aj = aM
	ak = f
	al = jC
	am = co
	goto e
as:
	jz = jw
	jA = jx
	jB = jy
	jC = 0
	goto ar
i:
	jw = 0
	jx = bS
	jy = 350
	goto as
M:
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ju {
		goto at
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jv
	if jv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	pm = Fn10034(m)
	a = m.M
	if pm != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+55638, b+48)
	a = m.M
b3:
	jw = aN
	jx = 0
	jy = 350
	goto as
K:
	u = 0
	v = du
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
b4:
	js = jr
	jt = 355
	goto bT
by:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		bS = bp
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	aN = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aN != 0 {
		goto b5
	}
	dv = k5 + 29060
	dw = ek
	goto M
b6:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ed + 1
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		cN = b1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
	cN = b1
	goto ae
ad:
	if bq < 4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	kY = m.G1
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+106600, b+16)
	a = m.M
	bS = bp
	goto i
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea == 3 {
		goto b6
	}
	bq = ea
	goto ad
b9:
	cK = 0
	if bq < cK {
		bS = cK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	eb = m.G1
	if bq == 1 {
		goto ca
	}
	ec = 29060
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eb+55638, b+32)
	a = m.M
	bS = cK
	goto i
ca:
	ec = 107136
	goto cb
b5:
	el = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	k7 = m.G1
	if el == 0 {
		dv = k7 + 107136
		dw = 1
		goto M
	}
	em = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	k8 = m.G1
	if em == 0 {
		dv = k8 + 29060
		dw = 2
		goto M
	}
	en = 0
	k9 = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	la = Fn10129(m, k9, 3)
	a = m.M
	if !(en <= la) {
		jz = aN
		jA = s
		jB = 350
		jC = en
		goto ar
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		c = aN
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		c = aN
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = aN
	goto G
bF:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	ll = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[130])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if eN == eL {
		goto cc
	}
	ln = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, l0, eM, d)
	a = m.M
	eO = ln
cd:
	eP = 0
	eQ = 362
	if eO < eP {
		l = eP
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[131])))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if eS == 0 {
		goto ce
	}
	lr = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, l0, eR, d)
	a = m.M
	eT = lr
cf:
	eU = 0
	if eT < eU {
		l = eU
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
cg:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[132])))
	ao = m.Env.PyObject_VectorcallMethod(m, lu, b+64, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn9997(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	eW = 363
	if ao == bu {
		l = bu
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lv = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[133])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if eY == 0 {
		goto ch
	}
	lx = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, ao)
	a = m.M
	eZ = lx
ci:
	e0 = 0
	if eZ < e0 {
		l = e0
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto aw
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e4 = 364
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[134])))
	e5 = Fn10168(m, c, lA)
	a = m.M
	if e5 < 0 {
		bB = b4
		bC = e4
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e5 != 0 {
		goto ck
	}
	e6 = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[135])))
	e7 = Fn10168(m, ap, lC)
	a = m.M
	if e7 < e6 {
		l = e6
		n = e4
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if e7 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		cV = c
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cV = lD
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	fb = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	b5 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[137])))
	J = m.Env.PyObject_VectorcallMethod(m, lF, b+64, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	Fn9997(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	fc = 367
	if J == b5 {
		l = b5
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lG = m.G26
	if J == lG {
		goto az
	}
	lH = m.G14
	if J == lH {
		goto az
	}
	lI = m.G5
	if J != lI {
		goto cm
	}
az:
	lJ = m.G26
	fn = base.B2i32(J == lJ)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if fn == cW {
		goto co
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[138])))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[139])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lN)+76))
	if ft == 0 {
		goto cp
	}
	lO = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l0, fs, fr)
	a = m.M
	fu = lO
cq:
	fv = 0
	if fv <= fu {
		goto aB
	}
	u = 0
	v = fv
	w = 368
	x = e
	y = d
	z = c
	A = f
	goto c
bG:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aC
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eI, lj)
	a = m.M
	if lk != 0 {
		goto cr
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	u = cS
	v = cS
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
ag:
	u = 0
	v = eH
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
bC:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aD
	}
	ld = m.G20
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, eA, le)
	a = m.M
	if lf != 0 {
		goto cs
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	u = cP
	v = cP
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
aD:
	cQ = Fn10033(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cQ == 0 {
		eH = bp
		goto ag
	}
	bs = cQ
	goto bE
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aC:
	cT = Fn10033(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cT
	if cT != 0 {
		ab = cT
		goto bI
	}
	du = b3
	goto K
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cc:
	lo = m.Env.PyObject_SetAttr(m, l0, eM, d)
	a = m.M
	eO = lo
	goto cd
ce:
	ls = m.Env.PyObject_SetAttr(m, l0, eR, d)
	a = m.M
	eT = ls
	goto cf
ch:
	ly = m.Env.PyObject_SetAttr(m, l0, eX, ao)
	a = m.M
	eZ = ly
	goto ci
ct:
	l5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[114])))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(l6)+76))
	if fX == 0 {
		goto cu
	}
	l7 = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l0, fW, P)
	a = m.M
	fY = l7
cv:
	fZ = 0
	if fY < fZ {
		l = fZ
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	l9 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[140])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ma)+76))
	if f1 == 0 {
		goto cw
	}
	mb = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l0, f0, P)
	a = m.M
	f2 = mb
cx:
	c0 = 0
	if f2 < c0 {
		l = c0
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto aE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	md = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[124])))
	me = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if f6 == 0 {
		goto cy
	}
	mf = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	as = mf
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	f7 = 376
	if as == 0 {
		l = c0
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f8 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[125])))
	f9 = Fn10160(m, as, mi)
	a = m.M
	if f9 < f8 {
		l = f8
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		goto aF
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if f9 == ca {
		Z = ca
		aa = ca
		goto aG
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	mj = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[114])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if ge == gc {
		goto cA
	}
	ml = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, l0, gd)
	a = m.M
	X = ml
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	cb = 0
	c1 = 377
	if X == cb {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	mn = m.G5
	if X != mn {
		goto cC
	}
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gf + 21168
	mo = m.G4
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_Format(m, mp, gf+106776, b)
	a = m.M
	u = 0
	v = cb
	w = c1
	x = e
	y = d
	z = c
	A = f
	goto c
j:
	u = bB
	v = 0
	w = bC
	x = e
	y = d
	z = c
	A = f
	goto c
aB:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[141])))
	O = Fn10011(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bz = 372
	if O == 0 {
		bB = b4
		bC = bz
		goto j
	}
	lW = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[123])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if fH == 0 {
		goto cD
	}
	lY = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	ar = lY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar != 0 {
		goto cF
	}
	bB = b4
	bC = 373
	goto j
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fm < fl {
		l = fl
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	fn = fm
	goto cn
ay:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[142])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[139])))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if fi == 0 {
		goto cG
	}
	lL = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, l0, fh, fg)
	a = m.M
	fj = lL
cH:
	fk = 0
	if fk <= fj {
		goto aB
	}
	u = 0
	v = fk
	w = 366
	x = e
	y = d
	z = c
	A = f
	goto c
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
cG:
	lM = m.Env.PyObject_SetAttr(m, l0, fh, fg)
	a = m.M
	fj = lM
	goto cH
co:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	bv = 370
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[143])))
	V = Fn10011(m, lR)
	a = m.M
	if V == fw {
		l = cW
		n = bv
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lT = m.G32
	if lS == lT {
		goto cI
	}
	aq = V
	by = 0
	b6 = -2147483647
	b7 = bn
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	fB = 0
	aO = Fn10014(m, aq, b7, b6, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn9997(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	if aO == 0 {
		jE = bv
		jF = e
		jG = d
		jH = c
		jI = f
		goto aa
	}
	aP = 0
	Fn10067(m, aO, aP, aP, aP)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aG = aP
	a3 = bv
	a4 = e
	a5 = d
	a6 = c
	a7 = f
	goto f
cp:
	lP = m.Env.PyObject_SetAttr(m, l0, fs, fr)
	a = m.M
	fu = lP
	goto cq
cI:
	bw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx + 1
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy + 1
cK:
	cX = 2
	cY = b + 64
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = bw
	by = bx
	b6 = cX
	b7 = cY
	goto N
cD:
	lZ = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	ar = lZ
	goto cE
cF:
	l2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l3 = m.G32
	if l2 == l3 {
		goto cL
	}
	b9 = 0
	bA = O
	fM = bn
	fN = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	l4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		bB = b9
		bC = bz
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fO + 1
cN:
	P = m.Env.PyObject_Vectorcall(m, bA, fM, fN, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Fn9997(m, b9)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aL:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	if P != 0 {
		goto ct
	}
	bB = fV
	bC = bz
	goto j
cL:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	b9 = cZ
	bA = b8
	fM = b + 64
	fN = 2
	goto cM
cu:
	l8 = m.Env.PyObject_SetAttr(m, l0, fW, P)
	a = m.M
	fY = l8
	goto cv
cw:
	mc = m.Env.PyObject_SetAttr(m, l0, f0, P)
	a = m.M
	f2 = mc
	goto cx
cy:
	mg = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	as = mg
	goto cz
O:
	cj = 0
	ad = cj
	G = cj
	H = dn
	ae = do
	af = cj
	ag = dp
	ah = e
	ai = d
	aj = c
	ak = f
	al = cj
	am = dq
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = K
	do = dk
	dp = dl
	dq = dm
	goto O
l:
	dk = 378
	dl = ci
	dm = ch
	goto P
aG:
	mD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[114])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gF == 0 {
		goto cQ
	}
	mF = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l0, gE)
	a = m.M
	L = mF
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	gG = 381
	if L != 0 {
		goto cS
	}
	dn = 0
	do = gG
	dp = Z
	dq = aa
	goto O
cA:
	mm = m.Env.PyObject_GetAttr(m, l0, gd)
	a = m.M
	X = mm
	goto cB
cC:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[145])))
	Y = Fn10012(m, X, ms, b+84, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if Y == 0 {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aN
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn9997(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	gi = 377
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mt = Fn10013(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch mt + 1 {
	case 0:
		dk = gi
		dl = K
		dm = K
		goto P
	case 1:
		gA = K
		gB = K
		goto aO
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = 0
	Fn9997(m, bD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9997(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[146])))
	bE = m.Env.PyNumber_Add(m, aQ, mv)
	a = m.M
	if bE == bD {
		ch = aQ
		ci = aR
		goto l
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	gl = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gm = b + 64 | 4
	bF = Fn10014(m, mx, gm, -2147483645, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn9997(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aP:
	if bF == 0 {
		ch = aQ
		ci = aR
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto cT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto cU
	}
	c2 = aR
	c3 = aQ
	c4 = 0
aQ:
	c5 = bF
	c6 = aQ
	bG = c2
	bH = c3
	c9 = aR
	at = c4
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
Q:
	switch cd {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
	}
	bI = c7
	bJ = c8
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	my = Fn10013(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch my + 1 {
	case 0:
		dk = gi
		dl = bI
		dm = bJ
		goto P
	case 1:
		goto cX
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9997(m, bJ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9997(m, bI)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[146])))
	bK = m.Env.PyNumber_Add(m, au, mA)
	a = m.M
	if bK == da {
		ch = au
		ci = av
		goto l
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	gv = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = Fn10014(m, mC, gm, -2147483645, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn9997(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aS:
	if bL == 0 {
		ch = au
		ci = av
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gy {
		bI = av
		bJ = au
		goto aR
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gz
	if gz == 0 {
		goto cY
	}
	bI = av
	bJ = au
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Z = gA
	aa = gB
	goto aG
cT:
	c2 = K
	c3 = K
	c4 = 1
	goto aQ
cU:
	c2 = aR
	c3 = aQ
	c4 = 2
	goto aQ
cW:
	bG = gu
	bH = gt
	at = 2
	c7 = bG
	c8 = bH
	cd = at
	goto Q
cV:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	at = 1
	cd = at
	goto Q
cY:
	c5 = bL
	c6 = au
	bG = av
	bH = au
	c9 = av
	at = 0
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
	goto Q
cX:
	gA = bI
	gB = bJ
	goto aO
cQ:
	mG = m.Env.PyObject_GetAttr(m, l0, gE)
	a = m.M
	L = mG
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	db = 0
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[149])))
	i = m.Env.PyObject_VectorcallMethod(m, mI, b+64, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	Fn9997(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto aU
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	if i == gL {
		dn = db
		do = gG
		dp = Z
		dq = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mJ = m.G26
	if i == mJ {
		goto aV
	}
	mK = m.G14
	if i == mK {
		goto aV
	}
	mL = m.G5
	if i != mL {
		goto c0
	}
aV:
	mM = m.G26
	gO = base.B2i32(i == mM)
c1:
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
c2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[150])))
	aS = m.Env.PyObject_VectorcallMethod(m, mO, b+64, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn9997(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	gQ = 382
	if aS == bM {
		E = bM
		F = gQ
		goto d
	}
	gR = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[151])))
	gS = Fn10168(m, aS, mQ)
	a = m.M
	if gS < gR {
		E = gR
		F = gQ
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto aX
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gV
	if gS == gV {
		goto aW
	}
	mR = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[151])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mS)+76))
	if gX == 0 {
		goto c3
	}
	mT = m.G26
	mU = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l0, gW, mT)
	a = m.M
	gY = mU
c4:
	gZ = 0
	if gZ <= gY {
		goto c5
	}
	E = gZ
	F = 383
d:
	dj = 0
	ad = i
	G = dj
	H = E
	ae = F
	af = dj
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = dj
	am = aa
	goto e
c0:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gM <= gN {
		gO = gN
		goto c1
	}
	E = gM
	F = 382
	goto d
aY:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
c6:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[152])))
	aw = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn9997(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	g9 = 389
	if aw == bN {
		E = bN
		F = g9
		goto d
	}
	nb = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[153])))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if hb == 0 {
		goto c7
	}
	nd = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, aw)
	a = m.M
	hc = nd
c8:
	hd = 0
	if hc < hd {
		E = hd
		F = g9
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < he {
		goto aZ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hf
	if hf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aZ:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hg
	nf = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[154])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if hi == hg {
		goto c9
	}
	nh = m.G5
	ni = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, l0, hh, nh)
	a = m.M
	hj = ni
da:
	dc = 0
	if dc <= hj {
		goto db
	}
	E = dc
	F = 393
	goto d
aW:
	m3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[151])))
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if g5 == 0 {
		goto dc
	}
	m5 = m.G14
	m6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, l0, g4, m5)
	a = m.M
	g6 = m6
dd:
	g7 = 0
	if g7 <= g6 {
		goto aY
	}
	E = g7
	F = 386
	goto d
c3:
	mV = m.G26
	mW = m.Env.PyObject_SetAttr(m, l0, gW, mV)
	a = m.M
	gY = mW
	goto c4
c5:
	mX = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[155])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mY)+76))
	if g1 == 0 {
		goto de
	}
	mZ = m.G5
	m0 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, l0, g0, mZ)
	a = m.M
	g2 = m0
df:
	g3 = 0
	if g3 <= g2 {
		goto aY
	}
	E = g3
	F = 384
	goto d
de:
	m1 = m.G5
	m2 = m.Env.PyObject_SetAttr(m, l0, g0, m1)
	a = m.M
	g2 = m2
	goto df
dc:
	m7 = m.G14
	m8 = m.Env.PyObject_SetAttr(m, l0, g4, m7)
	a = m.M
	g6 = m8
	goto dd
c7:
	ne = m.Env.PyObject_SetAttr(m, l0, ha, aw)
	a = m.M
	hc = ne
	goto c8
c9:
	nj = m.G5
	nk = m.Env.PyObject_SetAttr(m, l0, hh, nj)
	a = m.M
	hj = nk
	goto da
db:
	nl = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[114])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hl == 0 {
		goto dg
	}
	nn = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	N = nn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	hm = 394
	if N == 0 {
		E = dc
		F = hm
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hn + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ho = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
	dd = 0
	nq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[149])))
	h = m.Env.PyObject_VectorcallMethod(m, nq, b+64, int32(-2147483646), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	Fn9997(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	hp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a0:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	if h == hr {
		E = dd
		F = hm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nr = m.G26
	if h == nr {
		goto a1
	}
	ns = m.G14
	if h == ns {
		goto a1
	}
	nt = m.G5
	if h != nt {
		goto dj
	}
a1:
	nu = m.G26
	hu = base.B2i32(h == nu)
dk:
	if hu == 0 {
		goto a2
	}
	nv = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[151])))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hw == 0 {
		goto dl
	}
	nx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	B = nx
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	hx = 395
	if B == 0 {
		cg = hx
		goto m
	}
	nz = m.G26
	if B == nz {
		goto a3
	}
	nA = m.G14
	if B == nA {
		goto a3
	}
	nB = m.G5
	if B != nB {
		goto dn
	}
a3:
	nC = m.G26
	hA = base.B2i32(B == nC)
do:
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hA != 0 {
		goto a2
	}
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10025(m, bO, b+100, b+96, b+92)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nE = m.G27
	if nD != nE {
		goto dp
	}
	hD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hD + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ax = h
dr:
	nL = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[154])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(nM)+76))
	if hJ == 0 {
		goto ds
	}
	nN = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, hI, ax)
	a = m.M
	hK = nN
dt:
	if hK < 0 {
		hX = ax
		goto a5
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	nP = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[154])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hO == 0 {
		goto du
	}
	nR = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l0, hN)
	a = m.M
	ay = nR
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	hP = 401
	if ay == 0 {
		bP = hP
		goto n
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[125])))
	hQ = Fn10162(m, ay, nU)
	a = m.M
	if hQ < 0 {
		bP = hP
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	if hQ == hT {
		goto a8
	}
	nV = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[154])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if hV == 0 {
		goto dw
	}
	nX = m.G5
	nY = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, nX)
	a = m.M
	hW = nY
dx:
	if 0 <= hW {
		goto a8
	}
	bP = 402
n:
	od = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+96))
	of = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10029(m, bO, od, oe, of)
	a = m.M
	j = 0
	k = bP
b:
	iX = 0
	ad = i
	G = iX
	H = j
	ae = k
	af = iX
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	N = no
	goto dh
dj:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dk
	}
	j = hs
	k = 395
	goto b
m:
	j = 0
	k = cg
	goto b
R:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[157])))
	aT = Fn10011(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	cf = 407
	if aT == 0 {
		cg = cf
		goto m
	}
	h3 = 0
	h4 = Fn10144(m, d, aT)
	a = m.M
	if h4 < h3 {
		j = h3
		k = cf
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a9
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h7
	if h4 != 0 {
		goto o
	}
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[158])))
	aU = Fn10011(m, op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if aU == 0 {
		j = h7
		k = cf
		goto b
	}
	h8 = 0
	h9 = Fn10144(m, d, aU)
	a = m.M
	if h9 < h8 {
		j = h8
		k = cf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if h9 != 0 {
		goto o
	}
	ic = 408
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[159])))
	id = Fn10169(m, or, d)
	a = m.M
	if id < 0 {
		j = dh
		k = ic
		goto b
	}
	if id == 0 {
		goto bb
	}
	ie = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[160])))
	ig = Fn10162(m, d, ot)
	a = m.M
	if ie <= ig {
		goto dy
	}
	ih = 0
	ad = i
	G = ie
	H = ih
	ae = ic
	af = ih
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dz:
	og = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9997(m, og)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9997(m, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	oi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9997(m, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10029(m, bO, oj, ok, ol)
	a = m.M
	goto R
a5:
	az = 0
	Fn9997(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	Fn9997(m, az)
	a = m.M
	Fn9997(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9997(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9997(m, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	Fn9997(m, az)
	a = m.M
	n6 = m.G34
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hY = Fn10028(m, bO, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	if hY != 0 {
		goto dA
	}
	bP = 397
	goto n
a2:
	nF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[154])))
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if hF == 0 {
		goto dB
	}
	nH = m.G5
	nI = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, l0, hE, nH)
	a = m.M
	hG = nI
dC:
	hH = 0
	if hH <= hG {
		goto R
	}
	j = hH
	k = 404
	goto b
dl:
	ny = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	B = ny
	goto dm
dn:
	hy = 0
	hz = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hz < hy {
		j = hy
		k = hx
		goto b
	}
	hA = hz
	goto do
dp:
	de = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	if de != 0 {
		ax = de
		goto dr
	}
	hX = 0
	goto a5
dB:
	nJ = m.G5
	nK = m.Env.PyObject_SetAttr(m, l0, hE, nJ)
	a = m.M
	hG = nK
	goto dC
ds:
	nO = m.Env.PyObject_SetAttr(m, l0, hI, ax)
	a = m.M
	hK = nO
	goto dt
du:
	nS = m.Env.PyObject_GetAttr(m, l0, hN)
	a = m.M
	ay = nS
	goto dv
a8:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9997(m, n1)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9997(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9997(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	goto R
dw:
	nZ = m.G5
	n0 = m.Env.PyObject_SetAttr(m, l0, hU, nZ)
	a = m.M
	hW = n0
	goto dx
dA:
	dg = m.G1
	Fn10030(m, dg+49831, 397, dg+1036)
	a = m.M
	Fn10132(m, bO, b+120, b+116, b+124)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[154])))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(n8)+76))
	if h0 == 0 {
		goto dD
	}
	n9 = m.G5
	oa = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, n9)
	a = m.M
	h1 = oa
dE:
	if 0 <= h1 {
		goto dz
	}
	bP = 399
	goto n
dD:
	ob = m.G5
	oc = m.Env.PyObject_SetAttr(m, l0, hZ, ob)
	a = m.M
	h1 = oc
	goto dE
bc:
	oD = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[153])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if ix == 0 {
		goto dF
	}
	oF = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, iw)
	a = m.M
	C = oF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	iy = 415
	if C == 0 {
		cg = iy
		goto m
	}
	oH = m.G26
	if C == oH {
		goto bd
	}
	oI = m.G14
	if C == oI {
		goto bd
	}
	oJ = m.G5
	if C != oJ {
		goto dH
	}
bd:
	oK = m.G26
	iB = base.B2i32(C == oK)
dI:
	iC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iC {
		goto be
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iD
	if iD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if iB != 0 {
		goto p
	}
	oL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[151])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iF == 0 {
		goto dJ
	}
	oN = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	D = oN
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	iG = 416
	if D == 0 {
		cg = iG
		goto m
	}
	oP = m.G26
	if D == oP {
		goto bf
	}
	oQ = m.G14
	if D == oQ {
		goto bf
	}
	oR = m.G5
	if D != oR {
		goto dL
	}
bf:
	oS = m.G26
	iJ = base.B2i32(D == oS)
dM:
	iK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iK {
		goto bg
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iL
	if iL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if iJ != 0 {
		goto p
	}
	oT = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[154])))
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if iN == 0 {
		goto dN
	}
	oV = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aB = oV
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		goto dP
	}
	j = 0
	k = 417
	goto b
o:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[125])))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[154])))
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(oA)+76))
	if it == 0 {
		goto dQ
	}
	oB = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, l0, is, ir)
	a = m.M
	iu = oB
dR:
	iv = 0
	if iv <= iu {
		goto bc
	}
	j = iv
	k = 410
	goto b
bb:
	ou = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[161])))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if ij == 0 {
		goto dS
	}
	ow = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	aA = ow
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	ik = 409
	if aA == 0 {
		j = dh
		k = ik
		goto b
	}
	il = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[162])))
	im = Fn10168(m, aA, oz)
	a = m.M
	if im < il {
		j = il
		k = ik
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < in {
		goto bh
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = io
	if io != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto bc
	}
	goto o
dy:
	if ig != 0 {
		goto o
	}
	goto bb
dS:
	ox = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	aA = ox
	goto dT
dQ:
	oC = m.Env.PyObject_SetAttr(m, l0, is, ir)
	a = m.M
	iu = oC
	goto dR
dF:
	oG = m.Env.PyObject_GetAttr(m, l0, iw)
	a = m.M
	C = oG
	goto dG
dH:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if iA < iz {
		j = iz
		k = iy
		goto b
	}
	iB = iA
	goto dI
p:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < iV {
		a8 = iU
		a9 = i
		ba = di
		bb = Z
		bc = e
		bd = d
		be = c
		bf = f
		bg = h
		bh = aa
		goto S
	}
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV + 1
	a8 = iW
	a9 = i
	ba = di
	bb = Z
	bc = e
	bd = d
	be = c
	bf = f
	bg = h
	bh = aa
	goto S
dJ:
	oO = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	D = oO
	goto dK
dL:
	iH = 0
	iI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iI < iH {
		j = iH
		k = iG
		goto b
	}
	iJ = iI
	goto dM
dN:
	oW = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aB = oW
	goto dO
dP:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bi
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oX = m.G5
	if aB != oX {
		goto p
	}
	oY = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[153])))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oZ)+76))
	if iR == 0 {
		goto dU
	}
	o0 = m.G26
	o1 = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, l0, iQ, o0)
	a = m.M
	iS = o1
dV:
	iT = 0
	if iT <= iS {
		goto p
	}
	j = iT
	k = 418
	goto b
dU:
	o2 = m.G26
	o3 = m.Env.PyObject_SetAttr(m, l0, iQ, o2)
	a = m.M
	iS = o3
	goto dV
bJ:
	o7 = m.Env.PyObject_GetAttr(m, l0, iY)
	a = m.M
	aV = o7
	goto bK
bL:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0 + 1
dW:
	i1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = i1 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	i2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i2 {
		goto bj
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i3
	if i3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	bQ = cl
	aW = ck
	i4 = 3
	i5 = b + 64
	goto bM
bN:
	pd = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	aD = pd
	goto bO
ak:
	goto b4
k:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bk
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dt = m.T0[cz].(func(*base.Module, int32) int32)(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	if dt == 0 {
		cp = jq
		Q = e
		R = d
		S = c
		T = f
		goto ab
	}
	cB = dt
	cC = e
	cD = d
	cE = c
	cF = f
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
	goto bv
am:
	pl = m.Env.PyObject_VectorcallDict(m, cn, bn, int32(-2147483646), int32(0))
	a = m.M
	aX = pl
	goto bR
bP:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+85)))
	if pi&8 == 0 {
		goto am
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	jj = pj
	goto bQ
bS:
	jm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jm {
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jn
	if jn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto k
bp:
	pz = m.G27
	if dx != pz {
		goto dY
	}
	pA = m.G27
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+44))
	pC = m.T0[pB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bU = pC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if bU != 0 {
		goto dZ
	}
	u = t
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
dY:
	pD = m.G25
	if dx == pD {
		pE = m.G25
		pF = *(*int32)(unsafe.Add(a, uint32(pE)+44))
		pG = m.T0[pF].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bU = pG
		goto bl
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[163])))
	pJ = m.Env.PyObject_Format(m, t, pI)
	a = m.M
	bU = pJ
	goto bl
dZ:
	pK = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = bU
	dz = pK
	goto br
bs:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jV + 1
d0:
	jW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jW {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jW + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	dA = 2
	dB = b + 84
	jX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jX {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jY
	if jY != 0 {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aF = a0
	bW = aZ
	cq = dB
	cr = dA
	goto E
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn12347(m, jK+58135, E, jK+2383)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[164])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[165])))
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
	e = Fn12359(m, ax, bX, bY)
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
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[166])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[167])))
	ae = Fn12351(m, kR)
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
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aV = Fn12359(m, bo, er, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	Fn12334(m, cI)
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
	Fn12434(m, aV, eu)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[169])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[170])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[171])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[172])))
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
	Fn12334(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12334(m, l6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12334(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	l8 = m.G19
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = Fn12346(m, b1, l9)
	a = m.M
	if ma != 0 {
		goto cv
	}
	a0 = 105
f:
	Fn12349(m, b1, aX, aZ, aY)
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
	le = Fn12437(m)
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
	e2 = 29060
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1 + e2
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, e1+55638, b+80)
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
	k9 = m.Env.PyErr_Format(m, k8, k6+106600, b+48)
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
	eQ = 29060
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP + eQ
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, eP+55638, b+64)
	a = m.M
	W = c
	X = cL
	Y = e
	Z = ao
	goto c
cD:
	eQ = 107136
	goto cE
cx:
	e3 = 0
	li = m.T0[cP].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lj = Fn12438(m, li)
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
	e2 = 107136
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[172])))
	lT = m.G5
	if lS != lT {
		goto s
	}
	goto X
ce:
	fu = 0
	lD = m.Env.PyObject_RichCompare(m, d, fo, int32(2))
	a = m.M
	fv = Fn12439(m, lD)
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
	fD = Fn12439(m, lQ)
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
		lZ = Fn12440(m, l0, c)
		a = m.M
		g = lZ
		goto aM
	}
cY:
	l5 = Fn12441(m, l0, c)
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
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[173])))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[174])))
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
	r = Fn12359(m, bK, g0, gZ)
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
	Fn12334(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	Fn12334(m, ai)
	a = m.M
	Fn12334(m, ai)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12334(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn12334(m, ai)
	a = m.M
	Fn12334(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	mD = m.G21
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn12346(m, az, mE)
	a = m.M
	if mF != 0 {
		goto da
	}
	Fn12349(m, az, af, ah, ag)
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
	gb = Fn12439(m, mu)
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
	Fn12347(m, cX+58135, 105, cX+2383)
	a = m.M
	Fn12348(m, b1, b+124, b+120, b+116)
	a = m.M
	bC = 107
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[167])))
	ap = Fn12351(m, mh)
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ml
	bE = Fn12359(m, bD, f1, f2)
	a = m.M
	Fn12334(m, c0)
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
	Fn12434(m, bE, mm)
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
	fU = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[175])))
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
		mA = Fn12440(m, l3, g)
		a = m.M
		aq = mA
		goto aZ
	}
dv:
	mB = Fn12441(m, l3, g)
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
	Fn12347(m, c5+58135, 112, c5+2383)
	a = m.M
	Fn12348(m, az, b+116, b+120, b+124)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[176])))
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
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[177])))
	a2 = m.Env.PyObject_VectorcallMethod(m, mJ, b+96, int32(-2147483646), c6)
	a = m.M
	Fn12334(m, b2)
	a = m.M
	gw = 114
	if a2 != 0 {
		goto dG
	}
	Fn12349(m, az, af, ah, ag)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[165])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM
		mN = m.G16
		mO = *(*int32)(unsafe.Add(a, uint32(mN)))
		mP = m.Env.PyErr_Format(m, mO, gy+28825, b+16)
		a = m.M
		Fn12349(m, az, af, ah, ag)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[167])))
	ar = Fn12351(m, mR)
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
	bH = Fn12359(m, bG, gD, gE)
	a = m.M
	Fn12334(m, c9)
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
	Fn12349(m, az, af, ah, ag)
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
	Fn12434(m, bH, b3)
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
	db = Fn12369(m, da)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[178])))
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[179])))
	hf = Fn12442(m, nm, r)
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[180])))
	hg = Fn12443(m, r, no)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[181])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[182])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[173])))
	dk = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[174])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[165])))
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
	G = Fn12359(m, aG, b7, b8)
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[183])))
	hW = Fn12442(m, of, G)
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
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[184])))
	hX = Fn12443(m, G, oh)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[179])))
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
	h4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[185])))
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
	id = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[183])))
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
	H = Fn12352(m, ia, av)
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
	bc = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[186])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[187])))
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
	nK = m.Env.PyErr_Format(m, nJ, nH+71579, b)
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
	dl = Fn12369(m, dk)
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
	ph = Fn12444(m, U)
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
	cc = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[188])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[177])))
	ak = m.Env.PyObject_VectorcallMethod(m, pm, b+96, int32(-2147483646), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	Fn12334(m, cc)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i3 + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pp
	pq = m.G16
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_Format(m, pr, i3+28825, b+32)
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
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[167])))
	al = Fn12351(m, pu)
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[165])))
	bl = Fn12445(m, c, pw, 1)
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
	bm = Fn12359(m, bU, i8, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Fn12334(m, dM)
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
	Fn12434(m, bm, jf)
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
func Fn12533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12460(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G19
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn12469(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn12472(m, aS, R, Q, S)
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
	Fn12470(m, kg+73807, aO, kg+2304)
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
		kN = Fn12534(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn12535(m, l1, l2)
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
	rk = Fn12544(m)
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
	ro = m.Env.PyErr_Format(m, rn, rl+55638, b+304)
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
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 14424
	qU = m.G17
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+67619, b+256)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 44410
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+67619, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[189])))
	bd = Fn12539(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn12540(m, l1, b+364, b+352)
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
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[190])))
	gV = Fn12541(m, av, oi)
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[189])))
	dg = Fn12539(m, l2, ok, 5)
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[191])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[192])))
	a9 = Fn12539(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn12540(m, l1, b+364, b+352)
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
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[193])))
	gD = Fn12541(m, au, nT)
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[192])))
	da = Fn12539(m, l2, nV, 4)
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
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[191])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[192])))
	a5 = Fn12539(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn12540(m, l1, b+364, b+352)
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[194])))
	gj = Fn12541(m, at, nv)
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[192])))
	c4 = Fn12539(m, l2, nx, 4)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[195])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[196])))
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
	mP = m.Env.PyErr_Format(m, mO, fE+67619, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[197])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 73836
	mg = m.G17
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+67619, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 13911
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+67619, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 13436
	lA = m.G17
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+67619, b+16)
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[198])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[197])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[195])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[196])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 58687
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+67619, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn12537(m, k8)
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
	Fn12470(m, ep+73807, 31, ep+2304)
	a = m.M
	Fn12471(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G15
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn12475(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn12536(m, aU, k0)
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
	Fn12472(m, aS, R, Q, S)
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
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[199])))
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
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[200])))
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
	cK = Fn12475(m, aW, eM, eN)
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
	e1 = Fn12537(m, lS)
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
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 13436
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+67619, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 55029
		mk = m.G17
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+67619, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 55041
		mo = m.G17
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+67619, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 46717
		ms = m.G17
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+67619, b+112)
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
	cR = Fn12475(m, aZ, fp, fo)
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
	fD = Fn12537(m, mM)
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
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[200])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 73836
		m3 = m.G17
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+67619, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 55018
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+67619, b+160)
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
	cX = Fn12475(m, a2, fX, fW)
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
	ge = Fn12537(m, nq)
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
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[196])))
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
	gy = Fn12537(m, nO)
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
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[191])))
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
	gR = Fn12537(m, oc)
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
	g = Fn12475(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn12460(m, di)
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
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[201])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn12460(m, g)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[202])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[203])))
	ay = Fn12539(m, l2, pb, 3)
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
	az = Fn12540(m, l1, b+364, b+348)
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
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[204])))
	hV = Fn12541(m, az, pf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 10871
	ph = m.G17
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+67619, b+224)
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
	d5 = oJ + 29060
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
	oE = m.Env.PyErr_Format(m, oD, oB+106600, b+272)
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
	hl = 29060
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G34
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+55638, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 107136
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 107136
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 29060
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn12542(m, oM)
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
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn12475(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn12460(m, bC)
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
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[206])))
	qN = m.G5
	dN = Fn12539(m, l2, qM, 9)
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
	aH = Fn12475(m, qC, b+324, -2147483647)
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
	Fn12536(m, aH, iU)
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[206])))
	aF = Fn12539(m, l2, qr, 9)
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
	aG = Fn12540(m, l1, b+364, b+348)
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
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[205])))
	iO = Fn12541(m, aG, qv)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 10871
	qx = m.G17
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+67619, b+192)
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
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[207])))
	aB = Fn12539(m, l2, pQ, 8)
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
	aC = Fn12540(m, l1, b+364, b+348)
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
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[208])))
	io = Fn12541(m, aC, pU)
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
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[209])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[209])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[210])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[210])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[210])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn12537(m, o5)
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn12475(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn12460(m, bs)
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
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[203])))
	pt = m.G5
	dw = Fn12539(m, l2, ps, 3)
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
	ij = Fn12537(m, pK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 10871
	pW = m.G17
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+67619, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[209])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn12475(m, Y, b7, b8)
	a = m.M
	Fn12460(m, bw)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[207])))
	dE = Fn12539(m, l2, p7, 8)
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
	iK = Fn12537(m, qo)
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[211])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn12460(m, g)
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
	jv = Fn12543(m, C, bF)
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
	aJ = Fn12543(m, rf, bG)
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
	jM = Fn12475(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn12460(m, bJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 9441
	qZ = m.G17
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+67619, b+240)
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
	jm = Fn12475(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn12460(m, dS)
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
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[212])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[212])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[212])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[212])))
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
