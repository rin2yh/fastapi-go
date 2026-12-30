//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p45"
	"unsafe"
)

func Fn1091(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, kB, b, dO, dP, dQ, kC, co, kD, aK, dR, dS, kE, kF, kG, dT int32
	var J, kH, kI, bu, cp, dU, dV, dW, dX, aL, dY, dZ, d0, d1, kJ, bv int32
	var d2, d3, d4, d5, d6, e, kK, kL, kM, kN, d7, d8, d9, ap, aq, bw int32
	var ea, kO, cq, kP, aM, eb, ec, kQ, kR, kS, ed, ag, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, kT, cr, kU, aN, en, eo, kV, kW, kX, ep, cs int32
	var U, kY, kZ, bx, by, eq, er, es, et, eu, aO, ar, ev, j, ew, ex int32
	var bz, ey, ez, eA, V, eB, k0, k1, eC, eD, bA, eE, k2, eF, bB, eG int32
	var eH, aP, k3, k4, k5, k6, ct, eI, eJ, k7, k8, k9, aQ, eK, aR, eL int32
	var aS, aT, eM, eN, w, aU, aV, aW, cu, eO, eP, la, cv, bC, cw, eQ int32
	var lb, lc, eR, eS, K, v, eT, eU, ld, le, eV, bD, eW, lf, eX, lg int32
	var lh, li, cx, bE, eY, eZ, c, d, lj, lk, ll, lm, e0, e1, e2, aX int32
	var e3, as, e4, ln, cy, lo, aY, e5, e6, lp, lq, lr, e7, cz, aZ, e8 int32
	var e9, fa, fb, fc, fd, cA, ls, lt, W, bF, lu, fe, lv, ff, lw, cB int32
	var fg, lx, D, fh, fi, ly, bG, fj, cC, lz, lA, X, fk, lB, lC, fl int32
	var lD, lE, lF, lG, lH, lI, bH, cD, fm, fn, fo, fp, a0, cE, fq, fr int32
	var at, fs, ft, fu, fv, fw, fx, cF, fy, fz, fA, fB, lJ, lK, fC, E int32
	var fD, fE, fF, fG, lL, lM, lN, lO, fH, fI, fJ, fK, fL, fM, fN, Y int32
	var lP, cG, ah, lQ, fO, cH, fP, cI, fQ, lR, ai, F, G, fR, fS, lS int32
	var cJ, lT, a1, fT, fU, lU, lV, lW, cK, cL, cM, Z, lX, lY, bI, bJ int32
	var fV, fW, fX, fY, a2, fZ, au, f0, o, f1, f2, bK, f3, f4, f5, lZ int32
	var l1, f6, f7, bL, f8, l2, f9, cN, ga, gb, a3, l3, l4, l5, l6, cO int32
	var gc, gd, l7, l8, l9, cP, a4, ge, cQ, gf, cR, gg, gh, gi, x, gj int32
	var gk, cS, ma, cT, L, gl, gm, gn, gp, gq, mb, gr, gs, mc, md, me int32
	var mf, mg, gt, gu, aj, gv, gw, bM, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, mh, cU, mi, a5, gI, gJ, mj, mk, ml, gK, cV, aa, mm int32
	var mn, bN, bO, gL, gM, gN, gO, gP, a6, av, gQ, p, gR, gS, bP, gT int32
	var gU, gV, ab, gW, mo, mp, gX, gY, bQ, gZ, mq, g0, cW, g1, g2, a7 int32
	var mr, ms, mt, mu, cX, g3, g4, mv, mw, mx, a8, g5, cY, g6, cZ, g7 int32
	var g8, y, g9, ha, c0, my, c1, aw, hb, hc, hd, he, hf, mz, hg, hh int32
	var mA, mB, mC, hi, mD, mE, hj, hk, hl, bR, hm, hn, mF, ho, hp, B int32
	var C, bS, hq, hr, hs, ht, hu, hv, bT, hw, hx, ac, c2, hy, ax, hz int32
	var ay, hA, N, k, hB, mG, c3, mH, a9, hC, hD, mI, mJ, mK, hE, O int32
	var mL, hF, mM, hG, mN, mO, l, c4, hH, hI, mP, mQ, mR, mS, hJ, mT int32
	var hK, c5, hL, c6, c7, hM, hN, c8, hO, mU, ba, hP, c9, da, hQ, mV int32
	var hR, db, az, mW, mX, mY, bU, dc, hS, dd, hT, mZ, hU, de, hV, m0 int32
	var hW, bb, df, m1, bV, hX, hY, m2, m3, bW, hZ, h0, h1, h2, h3, h4 int32
	var bc, bX, m4, dg, m5, bd, h5, h6, m6, m7, m8, h7, P, m9, na, dh int32
	var di, h8, h9, ia, ib, be, aA, ic, id, q, ie, ig, ih, ii, dj, bf int32
	var ij, nb, nc, ik, il, bY, im, nd, in, dk, io, ip, bg, ne, nf, ng int32
	var nh, dl, iq, ir, ni, nj, nk, bZ, is, dm, it, iu, iv, dn, bh, bi int32
	var iw, ix, z, b0, iy, iz, iA, nl, do, ad, bj, iB, nm, nn, iC, iD int32
	var iE, iF, iG, bk, bl, iH, iI, no, dp, np, nq, s, n, nr, ns, iJ int32
	var b1, iK, nt, iL, nu, nv, nw, dq, b2, iM, iN, nx, ny, nz, nA, iO int32
	var iP, iQ, bm, aB, b3, iR, nB, dr, nC, bn, iS, iT, nD, nE, nF, iU int32
	var ds, bo, iV, iW, iX, iY, iZ, i0, i1, i2, nG, dt, nH, bp, i3, i4 int32
	var nI, nJ, nK, i5, du, ae, nL, nM, b4, b5, i6, i7, i8, i9, ja, bq int32
	var jb, aC, r, jc, jd, b6, je, jf, jg, af, jh, nN, nO, ji, jj, b7 int32
	var jk, nP, jl, dv, jm, jn, br, nQ, nR, nS, nT, dw, jo, jp, nU, nV int32
	var nW, bs, jq, dx, jr, dy, js, jt, A, ju, jv, dz, nX, dA, aD, jw int32
	var jx, jy, jz, jA, nY, jB, jC, nZ, n0, n1, jD, n2, n3, jE, jF, aE int32
	var jG, jH, jI, jJ, jK, jL, n4, aF, dB, b8, jM, jN, n5, dC, jO, t int32
	var u, jP, jQ, jR, jS, jT, jU, jV, jW, jX, n6, jY, jZ, n7, n8, n9 int32
	var j0, aG, aH, aI, j1, b9, ca, cb, cc, cd, j2, ce, j3, j4, j5, j6 int32
	var j7, j8, j9, f, g, h, i, dD, ka, kb, kc, dE, oa, kd, ke, ob int32
	var oc, od, H, I, cf, kf, bt, dF, dG, dH, dI, dJ, dK, dL, Q, ak int32
	var R, al, am, aJ, S, T, cg, kg, kh, ch, ki, kj, kk, kl, ci, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, dM, cj, ck, cl, cm, kv, kw, cn int32
	var an, ao, kx, ky, kz, kA int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k6, k9, lG, l6, l9, me, mu, mx, mC, m3, nh, nk, nT, nW, n1, n9
	_ = od
	dN = 0
	kB = m.G0
	b = kB - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dO {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dO + 1
bG:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[0])))
	co = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	kD = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, kC, co, kD)
	a = m.M
	if aK == dP {
		goto bH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dR {
		J = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dR + 1
	J = aK
ae:
	kH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kI = m.G32
	if kH == kI {
		goto bI
	}
	aL = J
	dY = 0
	dZ = b + 268
	d0 = -2147483648
bJ:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	kJ = Fn772(m, aL, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kJ
	bv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bv == d1 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto af
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	e = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if e == 0 {
		kf = d4
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	kK = m.G26
	if l0 == kK {
		goto ah
	}
	kL = m.G14
	if l0 == kL {
		goto ah
	}
	kM = m.G5
	if l0 != kM {
		goto bK
	}
ah:
	kN = m.G26
	d9 = base.B2i32(l0 == kN)
bL:
	if d9 != 0 {
		goto bM
	}
	c = l0
	d = 0
e:
	lj = m.G26
	if c == lj {
		goto ai
	}
	lk = m.G14
	if c == lk {
		goto ai
	}
	ll = m.G5
	if c != ll {
		goto bN
	}
ai:
	lm = m.G26
	e2 = base.B2i32(c == lm)
bO:
	if e2 == 0 {
		goto aj
	}
	aX = 0
	e3 = 1351
	as = Fn948(m, c, aX, aX)
	a = m.M
	if as == aX {
		f = c
		g = aX
		h = d
		i = e3
		goto a
	}
	e4 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[0])))
	cy = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[2])))
	lo = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ln, cy, lo)
	a = m.M
	if aY == 0 {
		goto bP
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e5 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aY
	aZ = aY
bR:
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, aZ, as)
	a = m.M
	if e9 < e8 {
		cB = e8
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fa {
		goto ak
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	if fb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ak:
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	if e9 != 1 {
		goto aj
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[3])))
	W = Fn769(m, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	bF = 1352
	if W == 0 {
		f = c
		g = cA
		h = d
		i = bF
		goto a
	}
	lu = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[4])))
	lv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if ff == 0 {
		goto bS
	}
	lw = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, W, fe)
	a = m.M
	D = lw
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = D
	if D == 0 {
		f = c
		g = cA
		h = d
		i = bF
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fh {
		goto am
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fi
	if fi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ly = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[5])))
	fj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fj {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fj + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	cC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[6])))
	X = m.Env.PyObject_VectorcallMethod(m, lA, b+264, int32(-2147483646), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = X
	Fn746(m, bG)
	a = m.M
	if X != 0 {
		goto bV
	}
	f = c
	g = cC
	h = d
	i = 1353
a:
	dD = 0
	Q = dD
	ak = f
	R = g
	al = e
	am = h
	aJ = i
	S = dD
	T = dD
g:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cg == 0 {
		goto t
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kg {
		goto t
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kh
	if kh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ch == 0 {
		goto u
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ki {
		goto u
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kj
	if kj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	kk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kk {
		goto v
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kl
	if kl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ci == 0 {
		goto w
	}
	km = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < km {
		goto w
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kn
	if kn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
w:
	if S == 0 {
		goto x
	}
	ko = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ko {
		goto x
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kp
	if kp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if T == 0 {
		goto y
	}
	kq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kq {
		goto y
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kr
	if kr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto z
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	ku = m.G1
	Fn780(m, ku+51127, aJ, ku+2244)
	a = m.M
	dM = 0
	if al == dM {
		cn = dM
		an = ak
		ao = am
		goto A
	}
	cj = dM
	ck = ak
	cl = al
	cm = am
bW:
	kv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kv {
		cn = cj
		an = ck
		ao = cm
		goto A
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kw
	if kw != 0 {
		cn = cj
		an = ck
		ao = cm
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	cn = cj
	an = ck
	ao = cm
A:
	if ao == 0 {
		goto B
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kx {
		goto B
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ky
	if ky != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	if an == 0 {
		goto C
	}
	kz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kz {
		goto C
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kA
	if kA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	m.G0 = b + 272
	return cn
D:
	Q = dF
	ak = l0
	R = dG
	al = dH
	am = dI
	aJ = dJ
	S = dK
	T = dL
	goto g
ag:
	bt = 0
	dF = bt
	dG = kf
	dH = bt
	dI = bt
	dJ = 1347
	dK = bt
	dL = bt
	goto D
an:
	kf = 0
	goto ag
bH:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bX
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, dS, kF)
	a = m.M
	if kG == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dT = Fn783(m, co)
	a = m.M
	if dT == 0 {
		goto an
	}
	J = dT
	goto ae
bI:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bu
	cp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dV + 1
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	aL = cp
	dY = bu
	dZ = b + 264
	d0 = 1
	goto bJ
c:
	cf = 0
	dF = cf
	dG = H
	dH = e
	dI = cf
	dJ = I
	dK = cf
	dL = cf
	goto D
bK:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if d7 <= d8 {
		d9 = d8
		goto bL
	}
	H = d7
	I = 1348
	goto c
ap:
	kb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kb {
		goto aq
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kc
	if kc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dE
	oa = Fn1035(m)
	a = m.M
	if oa != 0 {
		H = dE
		I = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ka
	kd = m.G1
	if bC != 0 {
		goto b0
	}
	ke = 29040
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kd + ke
	ob = m.G34
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, kd+55209, b+240)
	a = m.M
	H = dE
	I = V
	goto c
ar:
	f = K
	g = j9
	h = v
	i = 1350
	goto a
bM:
	ap = 0
	aq = Fn948(m, l0, ap, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aq
	bw = 1348
	if aq == ap {
		H = ap
		I = bw
		goto c
	}
	ea = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[0])))
	cq = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[7])))
	kP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kO, cq, kP)
	a = m.M
	if aM == 0 {
		goto b2
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		ag = aM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eb + 1
	ag = aM
as:
	ee = 0
	ef = m.Env.PySequence_Contains(m, ag, aq)
	a = m.M
	if ef < ee {
		aU = ag
		aV = ee
		aW = bw
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eg {
		goto at
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eh
	if eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	if ef == 1 {
		goto b3
	}
	c = l0
	d = ei
	goto e
b2:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b4
	}
	kQ = m.G20
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_GivenExceptionMatches(m, ec, kR)
	a = m.M
	if kS == 0 {
		H = ap
		I = bw
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	ed = Fn783(m, cq)
	a = m.M
	if ed == 0 {
		H = ap
		I = bw
		goto c
	}
	ag = ed
	goto as
m:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = m.G11
	if ld != le {
		goto b5
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV <= bD {
		goto aw
	}
	if bD <= eV>>1 {
		goto aw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD + 1
	lf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lf+bD<<2))) = v
	c = K
	d = v
	goto e
b7:
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		goto ax
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(la)+112))
	bC = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	if bC != 0 {
		goto b8
	}
	ka = 0
	goto ap
h:
	cu = 0
	dF = aU
	dG = aV
	dH = e
	dI = cu
	dJ = aW
	dK = cu
	dL = cu
	goto D
b3:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = el
	em = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[0])))
	cr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[8])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cr, kU)
	a = m.M
	if aN == el {
		goto b9
	}
	en = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < en {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = en + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aN
	U = aN
cb:
	kY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kZ = m.G32
	if kY == kZ {
		goto cc
	}
	eu = b + 268
	aO = U
	ar = 0
	ev = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ar
	j = Fn772(m, aO, eu, ev)
	a = m.M
	if ar == 0 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto E
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bz
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto ay
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	V = 1349
	if j == eA {
		H = bz
		I = V
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G13
	if eB == k0 {
		goto ce
	}
	k1 = m.G11
	if eB != k1 {
		goto cf
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eC != 2 {
		aP = eC
		goto az
	}
	eD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eE {
		eF = eD
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eE + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eF = k2
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eG + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	aS = bB
	aT = bA
aA:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		K = aS
		v = aT
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		K = aS
		v = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	K = aS
	v = aT
	goto m
b9:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aB
	}
	kV = m.G20
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, eo, kW)
	a = m.M
	if kX != 0 {
		goto ci
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	H = ep
	I = 1349
	goto c
aB:
	cs = Fn783(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	if cs != 0 {
		U = cs
		goto cb
	}
	H = 0
	I = 1349
	goto c
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eq {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eq + 1
cj:
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = by
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto aC
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	eu = b + 264
	aO = by
	ar = bx
	ev = 2
	goto cd
cf:
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
	if w != 0 {
		goto b7
	}
	aU = j
	aV = bz
	aW = V
	goto h
cl:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK + 1
cm:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aR
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		aS = aR
		aT = aQ
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eL + 1
	aS = aR
	aT = aQ
	goto aA
az:
	if aP < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	k3 = m.G1
	k4 = m.G34
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+106128, b+208)
	a = m.M
	aU = j
	aV = bz
	aW = V
	goto h
ce:
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eH == 2 {
		goto cl
	}
	aP = eH
	goto az
cn:
	ct = 0
	if aP < ct {
		aU = j
		aV = ct
		aW = V
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aP
	eI = m.G1
	if aP == 1 {
		goto co
	}
	eJ = 29040
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eI + eJ
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, eI+55209, b+224)
	a = m.M
	aU = j
	aV = ct
	aW = V
	goto h
co:
	eJ = 106664
	goto cp
b8:
	cw = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cw
	if cw == 0 {
		ka = 1
		goto ap
	}
	eQ = 0
	lb = m.T0[cv].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lc = Fn1038(m, lb, 2)
	a = m.M
	if lc < eQ {
		H = eQ
		I = V
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	K = cw
	v = bC
	goto m
b5:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	cx = 0
	bE = m.Env.PyObject_VectorcallMethod(m, li, b+264, int32(-2147483646), cx)
	a = m.M
	if bE == cx {
		j9 = cx
		goto ar
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eY {
		c = K
		d = v
		goto e
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eZ
	if eZ != 0 {
		c = K
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	c = K
	d = v
	goto e
aw:
	eX = 0
	lg = m.Env.PyList_Append(m, e, v)
	a = m.M
	if eX <= lg {
		c = K
		d = v
		goto e
	}
	j9 = eX
	goto ar
bN:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto bO
	}
	f = c
	g = e0
	h = d
	i = 1351
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
cq:
	fB = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	fC = 0
	E = m.Env.PyObject_VectorcallMethod(m, lK, b+264, int32(-2147483646), fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = E
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto aE
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	if fE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fF
	fG = 1354
	if E == fF {
		f = c
		g = fC
		h = d
		i = fG
		goto a
	}
	lL = m.G26
	if E == lL {
		goto aF
	}
	lM = m.G14
	if E == lM {
		goto aF
	}
	lN = m.G5
	if E != lN {
		goto cr
	}
aF:
	lO = m.G26
	fJ = base.B2i32(E == lO)
cs:
	fK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fM
	if fJ == fM {
		goto ct
	}
	fN = b + 268
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	cG = lP
cu:
	ah = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ah == 0 {
		goto cv
	}
	lQ = m.G5
	if ah != lQ {
		goto cw
	}
cv:
	fO = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if fO != 0 {
		cG = fO
		goto cu
	}
	cH = 0
	ai = cH
	F = cH
	G = cH
cx:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fR
	fS = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[0])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[12])))
	lT = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cJ, lT)
	a = m.M
	if a1 == fR {
		goto cy
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fT + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a1
	Z = a1
cA:
	lX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lY = m.G32
	if lX == lY {
		goto cB
	}
	a2 = Z
	fZ = -2147483647
	au = 0
	f0 = fN
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = au
	o = Fn772(m, a2, f0, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = o
	if au == 0 {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f1 {
		goto F
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f2
	if f2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	if o == 0 {
		cP = bK
		goto G
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lZ = m.G13
	if f5 == lZ {
		goto cD
	}
	l1 = m.G11
	if f5 != l1 {
		goto cE
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 != 2 {
		a3 = f6
		goto aI
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f8 {
		f9 = f7
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = f8 + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f9 = l2
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL
	cN = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ga {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ga + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	cR = bL
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	aj = cR
H:
	if d == 0 {
		goto I
	}
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto I
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gx {
		goto aL
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gy
	if gy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gz
	if F == gz {
		goto J
	}
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		goto J
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gC {
		goto K
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gD
	if gD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if G == 0 {
		s = aj
		n = bM
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gE {
		s = aj
		n = bM
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gF
	if gF != 0 {
		s = aj
		n = bM
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	s = aj
	n = bM
i:
	nr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ns = m.G11
	if nr != ns {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iJ <= b1 {
		goto aM
	}
	if b1 <= iJ>>1 {
		goto aM
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iK {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = iK + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b1 + 1
	nt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(nt+b1<<2))) = s
n:
	nx = m.G26
	if n == nx {
		goto aN
	}
	ny = m.G14
	if n == ny {
		goto aN
	}
	nz = m.G5
	if n != nz {
		goto cJ
	}
aN:
	nA = m.G26
	iQ = base.B2i32(n == nA)
cK:
	if iQ == 0 {
		goto aO
	}
	bm = 0
	aB = Fn948(m, n, bm, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aB
	b3 = 1364
	if aB == bm {
		t = bm
		u = b3
		goto b
	}
	iR = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[0])))
	dr = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[7])))
	nC = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, nB, dr, nC)
	a = m.M
	if bn == 0 {
		goto cL
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iS + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bn
	bo = bn
cN:
	iV = 0
	iW = m.Env.PySequence_Contains(m, bo, aB)
	a = m.M
	if iW < iV {
		t = iV
		u = b3
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iX {
		goto aP
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iY
	if iY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iZ {
		goto aQ
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i0
	if i0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if iW != 1 {
		goto aO
	}
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i1
	i2 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	dt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[8])))
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dt, nH)
	a = m.M
	if bp == i1 {
		goto cO
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = i3 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bp
	ae = bp
cQ:
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nM = m.G32
	if nL == nM {
		goto cR
	}
	ja = -2147483647
	bq = ae
	jb = b + 268
	aC = 0
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aC
	r = Fn772(m, bq, jb, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	if aC == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	je = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < je {
		goto aR
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jf
	if jf != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jg
	af = 1365
	if r == jg {
		t = b6
		u = af
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nN = m.G13
	if jh == nN {
		goto cT
	}
	nO = m.G11
	if jh != nO {
		goto cU
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ji != 2 {
		br = ji
		goto aS
	}
	jj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jk {
		jl = jj
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = jk + 1
	nP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jl = nP
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b7
	dv = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dv
	dy = b7
aT:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto aU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	aE = dy
M:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aV
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jK {
		goto aW
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jL
	if jL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	n4 = Fn1026(m, e, aE)
	a = m.M
	if n4 != -1 {
		aF = jJ
		dB = aE
		goto aX
	}
	f = jJ
	g = jI
	h = aE
	i = 1366
	goto a
bS:
	lx = m.Env.PyObject_GetAttr(m, W, fe)
	a = m.M
	D = lx
	goto bT
s:
	fg = 0
	Q = as
	ak = c
	R = cB
	al = e
	am = d
	aJ = e3
	S = fg
	T = fg
	goto g
bP:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aY
	}
	lp = m.G20
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_GivenExceptionMatches(m, e6, lq)
	a = m.M
	if lr != 0 {
		goto cX
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	cB = e7
	goto s
aY:
	cz = Fn783(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cz
	if cz == 0 {
		cB = aX
		goto s
	}
	aZ = cz
	goto bR
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
bV:
	fk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lB = m.G33
	if fk == lB {
		goto cY
	}
	lC = m.G5
	if X != lC {
		fl = m.G1
		lD = *(*int32)(unsafe.Add(a, uint32(fk)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD
		lE = m.G16
		lF = *(*int32)(unsafe.Add(a, uint32(lE)))
		lG = m.Env.PyErr_Format(m, lF, fl+28805, b+192)
		a = m.M
		f = c
		g = cC
		h = d
		i = 1353
		goto a
	}
cY:
	lH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lI = m.G32
	if lH == lI {
		goto cZ
	}
	a0 = D
	cE = 0
	fq = b + 268
	fr = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X
	at = Fn772(m, a0, fq, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
	Fn746(m, cE)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fs {
		goto aZ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ft
	if ft != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fv {
		goto a0
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fw
	if fw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fx
	if at == fx {
		f = c
		g = fu
		h = d
		i = bF
		goto a
	}
	cF = 0
	Fn815(m, at, cF, cF)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	f = c
	g = cF
	h = d
	i = bF
	goto a
cZ:
	bH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fm {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fm + 1
c1:
	fn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fn {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fn + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	a0 = bH
	cE = cD
	fq = b + 264
	fr = 2
	goto c0
cr:
	fH = 0
	fI = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fI < fH {
		f = c
		g = fH
		h = d
		i = fG
		goto a
	}
	fJ = fI
	goto cs
o:
	j2 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = ai
	if ce == 0 {
		goto N
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < j3 {
		goto N
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = j4
	if j4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	if F == 0 {
		goto O
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j5 {
		goto O
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j6
	if j6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	if G == 0 {
		goto P
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j7 {
		goto P
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j8
	if j8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	Q = b9
	ak = c
	R = ca
	al = e
	am = d
	aJ = cb
	S = cc
	T = cd
	goto g
f:
	j1 = 0
	b9 = j1
	ca = aG
	cb = aH
	cc = j1
	cd = aI
	goto o
a3:
	j0 = 0
	aG = j0
	aH = 1357
	aI = j0
	goto f
a4:
	aG = bc
	aH = 1360
	aI = 0
	goto f
a5:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto a6
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jW
	if jW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	jX = 0
	n6 = Fn1035(m)
	a = m.M
	if n6 != 0 {
		aG = jX
		aH = bf
		aI = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jU
	jY = m.G1
	if ad != 0 {
		goto c3
	}
	jZ = 29040
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jY + jZ
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, jY+55209, b+128)
	a = m.M
	aG = jX
	aH = bf
	aI = ad
	goto f
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bS == 0 {
		goto Q
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hq {
		goto Q
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hr
	if hr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Q:
	if C == 0 {
		goto R
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hs {
		goto R
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ht
	if ht != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if B == 0 {
		goto S
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hu {
		goto S
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hv
	if hv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bT == 0 {
		goto T
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hw {
		goto T
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hx
	if hx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	ac = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	if ac != 0 {
		goto c5
	}
	hy = 0
	N = hy
	k = hy
U:
	hB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[0])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[3])))
	mH = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, mG, c3, mH)
	a = m.M
	if a9 == 0 {
		goto c6
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hC {
		O = a9
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hC + 1
	O = a9
a7:
	mL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[4])))
	mM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if hG == 0 {
		goto c7
	}
	mN = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, O, hF)
	a = m.M
	l = mN
c8:
	if l != 0 {
		goto c9
	}
	c4 = 0
	b9 = O
	ca = c4
	cb = 1357
	cc = c4
	cd = c4
	goto o
ct:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gG
	gH = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[0])))
	cU = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[13])))
	mi = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mh, cU, mi)
	a = m.M
	if a5 == gG {
		goto da
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gI + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a5
	aa = a5
dc:
	mm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mn = m.G32
	if mm == mn {
		goto dd
	}
	gP = b + 268
	a6 = aa
	av = 0
	gQ = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
	p = Fn772(m, a6, gP, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = p
	if av == 0 {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bP
	gT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gT {
		goto a8
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gU
	if gU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a8:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gV
	ab = 1362
	if p == gV {
		f = c
		g = bP
		h = d
		i = ab
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mo = m.G13
	if gW == mo {
		goto df
	}
	mp = m.G11
	if gW != mp {
		goto dg
	}
	gX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gX != 2 {
		a7 = gX
		goto a9
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gZ {
		g0 = gY
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gZ + 1
	mq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	g0 = mq
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bQ
	cW = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g1 + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cW
	cZ = bQ
ba:
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto bb
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	bR = cZ
W:
	if d == 0 {
		goto X
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hm {
		goto X
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hn
	if hn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ho {
		goto bc
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hp
	if hp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	s = bR
	n = mF
	goto i
cw:
	fP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP + 1
dj:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fQ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fQ + 1
dk:
	lR = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	F = cI
	G = lR
	goto cx
cy:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto bd
	}
	lU = m.G20
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, fU, lV)
	a = m.M
	if lW != 0 {
		goto dl
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	B = cK
	C = cK
	goto d
bd:
	cL = Fn783(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cL
	cM = 0
	if cL == cM {
		B = cM
		C = cM
		goto d
	}
	Z = cL
	goto cA
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cB:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fV {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fV + 1
dm:
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fW {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fW + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bJ
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto be
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	a2 = bJ
	fZ = 2
	au = bI
	f0 = b + 264
	goto cC
cE:
	gi = 0
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x == gi {
		B = gi
		C = bK
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gj {
		goto bf
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gk
	if gk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bf:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cS
	ma = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ma)+112))
	L = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	if L == cS {
		gm = cS
		goto do
	}
	gl = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gl
	if gl != 0 {
		goto dp
	}
	gm = 1
do:
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gn {
		goto bg
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gp
	if gp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bg:
	gq = 0
	mb = Fn1035(m)
	a = m.M
	if mb != 0 {
		B = gq
		C = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gm
	gr = m.G1
	if L != 0 {
		goto dq
	}
	gs = 29040
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gr + gs
	mc = m.G34
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, gr+55209, b+176)
	a = m.M
	B = gq
	C = L
	goto d
ds:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ge {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ge + 1
dt:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	gf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gf {
		cR = a4
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gf + 1
	cR = a4
	goto aJ
G:
	B = 0
	C = cP
	goto d
aI:
	if a3 < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	l3 = m.G1
	l4 = m.G34
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+106128, b+144)
	a = m.M
	B = 0
	C = bK
	goto d
cD:
	gb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gb == 2 {
		goto ds
	}
	a3 = gb
	goto aI
du:
	cO = 0
	if a3 < cO {
		cP = cO
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a3
	gc = m.G1
	if a3 == 1 {
		goto dv
	}
	gd = 29040
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc + gd
	l7 = m.G34
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, gc+55209, b+160)
	a = m.M
	cP = cO
	goto G
dv:
	gd = 106664
	goto dw
dp:
	mf = m.T0[cT].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	mg = Fn1038(m, mf, 2)
	a = m.M
	if 0 <= mg {
		goto dx
	}
	B = x
	C = L
	goto d
dq:
	gs = 106664
	goto dr
dx:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		aj = L
		goto H
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		aj = L
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aj = L
	goto H
da:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto bh
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, gJ, mk)
	a = m.M
	if ml != 0 {
		goto dy
	}
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gK
	f = c
	g = gK
	h = d
	i = 1362
	goto a
bh:
	cV = Fn783(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	if cV != 0 {
		aa = cV
		goto dc
	}
	f = c
	g = 0
	h = d
	i = 1362
	goto a
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
dd:
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gL + 1
dz:
	gM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gM {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gM + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bO
	gN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gN {
		goto bi
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gO
	if gO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bi:
	gP = b + 264
	a6 = bO
	av = bN
	gQ = 2
	goto de
dg:
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y == 0 {
		f = c
		g = bP
		h = d
		i = ab
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bj:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c0
	my = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(my)+112))
	aw = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aw
	if aw == c0 {
		hc = c0
		goto dB
	}
	hb = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hb
	if hb != 0 {
		goto dC
	}
	hc = 1
dB:
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto bk
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	hf = 0
	mz = Fn1035(m)
	a = m.M
	if mz != 0 {
		f = c
		g = hf
		h = d
		i = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hc
	hg = m.G1
	if aw != 0 {
		goto dD
	}
	hh = 29040
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hg + hh
	mA = m.G34
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, hg+55209, b+80)
	a = m.M
	f = c
	g = hf
	h = d
	i = ab
	goto a
dF:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a8
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g5 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g5 + 1
dG:
	cY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cY
	g6 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < g6 {
		cZ = a8
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = g6 + 1
	cZ = a8
	goto ba
a9:
	if a7 < 3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mr = m.G1
	ms = m.G34
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, mr+106128, b+48)
	a = m.M
	f = c
	g = bP
	h = d
	i = ab
	goto a
df:
	g2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if g2 == 2 {
		goto dF
	}
	a7 = g2
	goto a9
dH:
	cX = 0
	if a7 < cX {
		f = c
		g = cX
		h = d
		i = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	g3 = m.G1
	if a7 == 1 {
		goto dI
	}
	g4 = 29040
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3 + g4
	mv = m.G34
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, g3+55209, b+64)
	a = m.M
	f = c
	g = cX
	h = d
	i = ab
	goto a
dI:
	g4 = 106664
	goto dJ
dC:
	hi = 0
	mD = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mE = Fn1038(m, mD, 2)
	a = m.M
	if hi <= mE {
		goto dK
	}
	hj = 0
	Q = hj
	ak = c
	R = hi
	al = e
	am = d
	aJ = ab
	S = y
	T = hj
	goto g
dD:
	hh = 106664
	goto dE
dK:
	hk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hk {
		bR = aw
		goto W
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hl
	if hl != 0 {
		bR = aw
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	bR = aw
	goto W
c5:
	ax = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ax
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz + 1
dL:
	ay = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ay
	if ay == 0 {
		N = 0
		k = ax
		goto U
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hA {
		N = ay
		k = ax
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hA + 1
	N = ay
	k = ax
	goto U
c6:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto dM
	}
	mI = m.G20
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, hD, mJ)
	a = m.M
	if mK == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	hE = Fn783(m, c3)
	a = m.M
	if hE == 0 {
		goto a3
	}
	O = hE
	goto a7
c7:
	mO = m.Env.PyObject_GetAttr(m, O, hF)
	a = m.M
	l = mO
	goto c8
c9:
	hH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hH {
		goto bl
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hI
	if hI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bl:
	if k == l {
		bV = 1
		goto Y
	}
	mP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+84))
	if -1 < mQ {
		goto Z
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mR&64 == 0 {
		goto Z
	}
	mS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	if -1 < hJ {
		goto bm
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if mT&64 == 0 {
		goto bm
	}
	hK = 1
	if k == l {
		ba = hK
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if c5 == 0 {
		goto dN
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if 1 <= hL {
		goto dO
	}
	hP = 0
dP:
	bV = hP
Y:
	hX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hX {
		goto bn
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hY
	if hY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	if ac == 0 {
		goto bo
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if m2 == N {
		goto bo
	}
	m3 = m.Env.PyException_SetTraceback(m, ac, N)
	a = m.M
bo:
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = ac
	if bW == 0 {
		goto aa
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aa:
	if k == 0 {
		goto ab
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto ab
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if N == 0 {
		goto ac
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		goto ac
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bc
	if bV != 0 {
		goto dQ
	}
	aG = bc
	aH = 1356
	aI = 0
	goto f
Z:
	m1 = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	bV = m1
	goto Y
bm:
	if hJ&67108864 == 0 {
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= c9 {
		goto dR
	}
	df = 0
bp:
	bV = df
	goto Y
j:
	hP = ba
	goto dP
dN:
	c8 = k
dS:
	if c8 == 0 {
		goto dT
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if hO != l {
		c8 = hO
		goto dS
	}
	ba = hK
	goto j
dO:
	c6 = c5 + 16
	c7 = hL + -1
dU:
	hM = *(*int32)(unsafe.Add(a, uint32(c6)))
	hN = base.B2i32(hM == l)
	if hM == l {
		ba = hN
		goto j
	}
	if c7 != 0 {
		c6 = c6 + 4
		c7 = c7 + -1
		goto dU
	}
	ba = hN
	goto j
dT:
	mU = m.G23
	ba = base.B2i32(l == mU)
	goto j
dR:
	da = l + 16
	hQ = c9
dV:
	mV = *(*int32)(unsafe.Add(a, uint32(da)))
	if k == mV {
		goto dW
	}
	hR = hQ + -1
	if hR != 0 {
		da = da + 4
		hQ = hR
		goto dV
	}
	db = 0
dX:
	az = *(*int32)(unsafe.Add(a, uint32(l+16+db<<2)))
	mW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+84))
	if -1 < mX {
		goto k
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if mY&64 == 0 {
		goto k
	}
	bU = 1
	if k == az {
		bb = bU
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if dc == 0 {
		goto dY
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if hS < 1 {
		goto k
	}
	dd = dc + 16
	hT = hS
dZ:
	mZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if mZ == az {
		bb = bU
		goto l
	}
	hU = hT + -1
	if hU == 0 {
		goto k
	}
	dd = dd + 4
	hT = hU
	goto dZ
dW:
	df = 1
	goto bp
l:
	df = bb
	goto bp
d0:
	bb = 0
	goto l
k:
	hW = db + 1
	if hW != c9 {
		db = hW
		goto dX
	}
	goto d0
dY:
	de = k
d1:
	if de == 0 {
		goto d2
	}
	hV = *(*int32)(unsafe.Add(a, uint32(de)+128))
	if hV != az {
		de = hV
		goto d1
	}
	bb = bU
	goto l
d2:
	m0 = m.G23
	if az == m0 {
		bb = bU
		goto l
	}
	goto k
dQ:
	bX = m.G1
	Fn780(m, bX+51127, 1356, bX+2244)
	a = m.M
	Fn941(m, Y, b+256, b+252, b+260)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[0])))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[13])))
	m5 = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, m4, dg, m5)
	a = m.M
	if bd == 0 {
		goto d3
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h5 {
		P = bd
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h5 + 1
	P = bd
bq:
	m9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	na = m.G32
	if m9 == na {
		goto d4
	}
	be = P
	aA = 0
	ic = -2147483647
	id = fN
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aA
	q = Fn772(m, be, id, ic)
	a = m.M
	if aA == 0 {
		goto ad
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ie {
		goto ad
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ig
	if ig != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	ih = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ih {
		goto br
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ii
	if ii != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
br:
	dj = 0
	bf = 1360
	if q != 0 {
		goto d6
	}
	aG = dj
	aH = bf
	aI = 0
	goto f
d3:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto d7
	}
	m6 = m.G20
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_GivenExceptionMatches(m, h6, m7)
	a = m.M
	if m8 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	h7 = Fn783(m, dg)
	a = m.M
	if h7 == 0 {
		goto a4
	}
	P = h7
	goto bq
d4:
	dh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	di = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h8 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h8 + 1
d8:
	h9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < h9 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = h9 + 1
d9:
	ia = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ia {
		goto bs
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ib
	if ib != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bs:
	be = dh
	aA = di
	ic = 2
	id = b + 264
	goto d5
d6:
	ij = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nb = m.G13
	if ij == nb {
		goto ea
	}
	nc = m.G11
	if ij != nc {
		goto eb
	}
	ik = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ik != 2 {
		bg = ik
		goto bt
	}
	il = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < im {
		in = il
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = im + 1
	nd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	in = nd
ec:
	dk = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dk)))
	if io <= 1073741823 {
		iu = io
		iv = bY
		dn = dk
		goto bu
	}
	bh = bY
	bi = dk
bv:
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iw {
		bk = bh
		bl = bi
		goto p
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ix
	if ix == 0 {
		iE = q
		iF = bh
		iG = bi
		goto bw
	}
	bk = bh
	bl = bi
p:
	Fn746(m, d)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iH {
		goto bx
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iI
	if iI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	no = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn746(m, no)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	np = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn746(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dp
	nq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn746(m, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	Fn1040(m, Y, F, ai, G)
	a = m.M
	s = bk
	n = bl
	goto i
bw:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	bk = iF
	bl = iG
	goto p
ed:
	iz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iz {
		goto by
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iA
	if iA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
by:
	nl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	do = *(*int32)(unsafe.Add(a, uint32(nl)+112))
	ad = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ad != 0 {
		goto ee
	}
	jU = 0
	goto a5
q:
	iy = 0
	b9 = iy
	ca = b0
	cb = bf
	cc = q
	cd = iy
	goto o
eb:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto ed
	}
	b0 = dj
	goto q
bu:
	*(*int32)(unsafe.Add(a, uint32(dn))) = iu + 1
	bh = iv
	bi = dn
	goto bv
ef:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	is = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < is {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = is + 1
eg:
	dm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	it = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= it {
		bh = bZ
		bi = dm
		goto bv
	}
	iu = it
	iv = bZ
	dn = dm
	goto bu
bt:
	if bg < 3 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	ne = m.G1
	nf = m.G34
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, ne+106128, b+96)
	a = m.M
	b0 = dj
	goto q
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ip == 2 {
		goto ef
	}
	bg = ip
	goto bt
eh:
	dl = 0
	if bg < dl {
		b0 = dl
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	iq = m.G1
	if bg == 1 {
		goto ei
	}
	ir = 29040
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	ni = m.G34
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, iq+55209, b+112)
	a = m.M
	b0 = dl
	goto q
ei:
	ir = 106664
	goto ej
ee:
	bj = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bj == 0 {
		jU = 1
		goto a5
	}
	iB = 0
	nm = m.T0[do].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	nn = Fn1038(m, nm, 2)
	a = m.M
	if !(iB <= nn) {
		b9 = bj
		ca = z
		cb = bf
		cc = iB
		cd = ad
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iC {
		bk = ad
		bl = bj
		goto p
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iD
	if iD != 0 {
		bk = ad
		bl = bj
		goto p
	}
	iE = z
	iF = ad
	iG = bj
	goto bw
bz:
	Q = 0
	ak = n
	R = jQ
	al = e
	am = s
	aJ = jR
	S = jS
	T = jT
	goto g
b:
	jP = 0
	jQ = t
	jR = u
	jS = jP
	jT = jP
	goto bz
bA:
	t = jO
	u = 1363
	goto b
cH:
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	dq = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, nw, b+264, int32(-2147483646), dq)
	a = m.M
	if b2 == dq {
		jO = dq
		goto bA
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iM {
		goto n
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN
	if iN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto n
aM:
	iL = 0
	nu = m.Env.PyList_Append(m, e, s)
	a = m.M
	if iL <= nu {
		goto n
	}
	jO = iL
	goto bA
cJ:
	iO = 0
	iP = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if iO <= iP {
		iQ = iP
		goto cK
	}
	t = iO
	u = 1364
	goto b
aX:
	b8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b8
	if b8 != 0 {
		goto ek
	}
	f = aF
	g = 0
	h = dB
	i = 1367
	goto a
aO:
	aF = n
	dB = s
	goto aX
cL:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto bB
	}
	nD = m.G20
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = m.Env.PyErr_GivenExceptionMatches(m, iT, nE)
	a = m.M
	if nF != 0 {
		goto el
	}
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iU
	t = iU
	u = b3
	goto b
bB:
	ds = Fn783(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ds
	if ds == 0 {
		t = bm
		u = b3
		goto b
	}
	bo = ds
	goto cN
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
cO:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bC
	}
	nI = m.G20
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, i4, nJ)
	a = m.M
	if nK != 0 {
		goto em
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i5
	t = i5
	u = 1365
	goto b
bC:
	du = Fn783(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = du
	if du != 0 {
		ae = du
		goto cQ
	}
	t = 0
	u = 1365
	goto b
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
cR:
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i6 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i6 + 1
en:
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	ja = 2
	bq = b5
	jb = b + 264
	aC = b4
	goto cS
cU:
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A == 0 {
		t = b6
		u = af
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ju {
		goto bE
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jv
	if jv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dz
	nX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(nX)+112))
	aD = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aD
	if aD == dz {
		jx = dz
		goto ep
	}
	jw = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jw
	if jw != 0 {
		goto eq
	}
	jx = 1
ep:
	jy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jy {
		goto bF
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jz
	if jz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bF:
	jA = 0
	nY = Fn1035(m)
	a = m.M
	if nY != 0 {
		t = jA
		u = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jx
	jB = m.G1
	if aD != 0 {
		goto er
	}
	jC = 29040
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB + jC
	nZ = m.G34
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_Format(m, n0, jB+55209, b+32)
	a = m.M
	t = jA
	u = af
	goto b
et:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bs
	jq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jq {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jq + 1
eu:
	dx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dx
	jr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jr {
		dy = bs
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jr + 1
	dy = bs
	goto aT
aS:
	if br < 3 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nQ = m.G1
	nR = m.G34
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+106128, b)
	a = m.M
	t = b6
	u = af
	goto b
cT:
	jn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jn == 2 {
		goto et
	}
	br = jn
	goto aS
ev:
	dw = 0
	if br < dw {
		t = dw
		u = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	jo = m.G1
	if br == 1 {
		goto ew
	}
	jp = 29040
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo + jp
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, jo+55209, b+16)
	a = m.M
	t = dw
	u = af
	goto b
ew:
	jp = 106664
	goto ex
eq:
	jD = 0
	n2 = m.T0[dA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n3 = Fn1038(m, n2, 2)
	a = m.M
	if jD <= n3 {
		goto ey
	}
	jQ = jD
	jR = af
	jS = A
	jT = 0
	goto bz
er:
	jC = 106664
	goto es
ey:
	jE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jE {
		aE = aD
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jF
	if jF != 0 {
		aE = aD
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aE = aD
	goto M
ek:
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jM + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = e
	jN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jN {
		dC = b8
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jN + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dC = n5
eA:
	*(*int32)(unsafe.Add(a, uint32(dC)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	cj = dC
	ck = aF
	cl = e
	cm = dB
	goto bW
c3:
	jZ = 106664
	goto c4
b0:
	ke = 106664
	goto b1
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lg, b, dr, lh, co, eP, ds, eQ, dt, eR, du, eS, dv, eT, dw, li int32
	var lj, dx, eU, dy, eV, dz, eW, dA, eX, cp, lk, ll, lm, dB, ln, lo int32
	var eY, eZ, dC, e0, dD, lp, e1, e2, dE, aC, aD, lq, lr, ls, lt, e3 int32
	var e4, P, C, lu, aE, dF, e5, cq, e6, lv, e7, e8, a6, lw, lx, e9 int32
	var fa, fb, fc, fd, w, fe, ly, ff, lz, fg, lA, lB, y, dG, lC, lD int32
	var lE, lF, fh, fi, dH, fj, al, fk, fl, lG, dI, lH, a7, fm, fn, lI int32
	var lJ, lK, fo, Q, lL, fp, lM, fq, lN, lO, R, a8, fr, fs, a9, dJ int32
	var e, ft, lP, lQ, fu, H, fv, fw, fx, cr, lR, lS, d, fy, dK, fz int32
	var fA, fB, lT, fC, lU, fD, lV, lW, D, fE, fF, fG, lX, lY, dL, fH int32
	var fI, dM, fJ, fK, fL, ba, lZ, l4, l5, l6, f, fM, bb, l7, l8, l9 int32
	var ma, g, cs, mb, fN, fO, mc, fP, md, bc, me, fQ, fR, mf, mg, mh int32
	var mi, mj, mk, fS, fT, ct, dN, ml, mm, mn, fU, fV, mo, mp, am, fW int32
	var fX, mq, cu, fY, fZ, mr, an, f0, ms, mt, u, f1, f2, f3, f4, f5 int32
	var dO, dP, dQ, dR, dS, dT, ao, bd, mu, f6, mv, mw, dU, f7, mx, f8 int32
	var f9, my, S, mz, mA, mB, mC, mD, cv, ga, gb, mE, cw, gc, mF, be int32
	var dV, gd, dW, ge, gf, gg, gh, bf, gi, dX, dY, dZ, mG, mH, d0, gj int32
	var mI, d1, gk, mJ, gl, gm, mK, T, mL, mM, mN, mO, mP, cx, gn, gp int32
	var mQ, mR, mS, gq, mT, mU, mV, gr, mW, mX, mY, mZ, m0, gs, m1, m2 int32
	var m3, m4, m5, U, m6, m7, m8, m9, na, cy, gt, gu, d2, d3, Z, gv int32
	var nb, nc, nd, bg, gw, cz, v, gx, gy, ap, I, gz, gA, ne, nf, gB int32
	var d4, gC, d5, gD, gE, gF, cA, ng, d6, gG, nh, ni, gH, nj, nk, nl int32
	var d7, nm, nn, no, cB, gI, gJ, gK, np, nq, nr, ns, gL, nt, gM, nu int32
	var nv, nw, nx, ny, nz, aq, nA, gN, nB, nC, gO, nD, gP, gQ, nE, aa int32
	var nF, gR, nG, gS, nH, nI, ar, nJ, gT, gU, nK, nL, nM, gV, d8, gW int32
	var gX, nN, cC, nO, d9, gY, nP, nQ, gZ, g0, ea, nR, g1, g2, g3, nS int32
	var nT, nU, nV, nW, nX, nY, nZ, n0, aF, g4, n1, x, g5, g6, n2, n3 int32
	var n4, ab, n5, g7, n6, g8, n7, n8, J, n9, g9, ha, hb, hc, hd, oa int32
	var ob, he, bh, hf, hg, oc, od, oe, eb, ec, hh, hi, hj, hk, ed, hl int32
	var hm, bi, z, hn, ho, hp, hq, of, hr, hs, ht, hu, og, oh, oi, ac int32
	var oj, hv, ok, hw, ol, om, V, on, hx, hy, oo, op, ee, ef, hz, hA int32
	var hB, hC, eg, bj, hD, hE, E, hF, hG, oq, aG, hH, or, hI, hJ, os int32
	var ot, eh, hK, ou, ov, cD, ow, hL, ox, hM, oy, oz, ei, hN, oA, oB int32
	var ad, oC, hO, oD, hP, oE, hQ, cE, hR, hS, hT, hU, hV, hW, hX, c int32
	var h, i, j, oF, bk, oG, oH, ej, oI, oJ, oK, oL, hY, W, oM, oN int32
	var oO, oP, oQ, ek, hZ, h0, h1, h2, h3, K, h4, h5, oR, oS, h6, h7 int32
	var el, h8, h9, ia, oT, bl, oU, oV, em, oW, oX, oY, oZ, ib, X, o0 int32
	var o1, o2, o3, o4, en, ic, id, ie, ig, ae, o5, ih, o6, ii, o7, o8 int32
	var A, ij, ik, o9, il, pa, im, eo, pb, pc, in, io, ip, iq, ir, is int32
	var it, ep, iu, pd, pe, pf, pg, iv, iw, cF, ix, iy, ph, bm, pi, pj int32
	var eq, pk, pl, pm, pn, iz, Y, po, pp, pq, pr, ps, er, iA, iB, iC int32
	var iD, pt, pu, af, pv, iE, pw, iF, px, py, F, iG, iH, iI, L, iJ int32
	var iK, pz, pA, bn, iL, es, iM, iN, iO, pB, pC, et, eu, iP, iQ, iR int32
	var iS, iT, iU, ev, bo, iV, iW, iX, iY, iZ, ew, pD, pE, i0, pF, pG int32
	var ag, pH, i1, pI, i2, pJ, pK, G, i3, i4, i5, ah, pL, pM, cG, bp int32
	var i6, i7, i8, i9, pN, ja, ex, pO, jb, jc, jd, je, as, bq, jf, N int32
	var jg, jh, ji, jj, jk, jl, jm, jn, pP, pQ, jo, jp, ey, jq, jr, js int32
	var pR, aH, jt, pS, pT, ju, ai, jv, jw, br, jx, pU, pV, jy, pW, pX int32
	var bs, jz, jA, cH, jB, jC, aI, aJ, aK, aL, aM, aN, aO, at, jD, jE int32
	var bt, bu, bv, bw, bx, by, bz, jF, jG, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, jH, jI, jJ, pY, pZ, p0, p1, au, av, aw, ax, ay, az, jK, jL int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, jM, O, cU, jN, jO int32
	var jP, jQ, jR, jS, ez, eA, eB, eC, eD, eE, eF, eG, jT, cV, jU, jV int32
	var eH, eI, eJ, eK, jW, cW, cX, cY, cZ, c0, c1, jX, jY, c2, c3, c4 int32
	var c5, c6, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kb, kc, kd, ke, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var kz, c7, c8, c9, da, db, dc, dd, de, df, dg, eL, kA, dh, a0, a1 int32
	var a2, eM, eN, eO, bW, kB, a3, k, l, n, o, p, q, r, s, t int32
	var kC, aA, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, kD, kE, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, kS, cj, ck, kT, aj, B, aB, ak, kU int32
	var kV, kW, kX, di, kY, kZ, dj, k0, k1, dk, k2, k3, dl, k4, k5, cl int32
	var dm, p2, p3, p4, dn, k6, k7, do, k8, k9, dp, la, lb, dq, lc, ld int32
	var le, cm, cn int32
	var lf, p5, p6 int64
	var p7, p8, a4, a5 float64
	_, _, _, _, _, _, _ = lm, lw, md, mj, nW, p1, p4
	lg = m.G0
	b = lg - 176
	m.G0 = b
	lf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lf
	dr = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lh
	p5 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p6
	if l3 == 0 {
		goto ad
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto p
	}
	if co == 0 {
		goto ad
	}
	eP = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp + 6988
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp + 29040
	lk = m.G16
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, cp+106044, b+48)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if do == 0 {
		goto B
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < k8 {
		goto B
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = k9
	if k9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
B:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dp == 0 {
		goto C
	}
	la = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < la {
		goto C
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lb
	if lb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
C:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dq == 0 {
		goto D
	}
	lc = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lc {
		goto D
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ld
	if ld != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
D:
	le = m.G1
	Fn1659(m, le+6967, 132, le+2352)
	a = m.M
	cm = b
	cn = 0
r:
	m.G0 = cm + 176
	return cn
p:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dn == 0 {
		goto q
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k6 {
		goto q
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = k7
	if k7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm + 6988
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm + 29040
	p2 = m.G16
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dm+106044, b+80)
	a = m.M
	goto p
bt:
	cl = aD + 2
	goto j
bu:
	cl = aD + 3
	goto j
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+156))
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	e5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[18])))
	if e6 < 1 {
		goto ah
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	if lv != 12 {
		goto ah
	}
	e7 = m.G1
	e8 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[18]))) = e8
	a6 = *(*int32)(unsafe.Add(a, uint32(e7+917700+e8<<2)+1004))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6))) = 0
	lw = m.Env.PyObject_Init(m, a6, cq)
	a = m.M
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	w = a6
bv:
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fe + 1
bw:
	ly = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[19])))
	lz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fg == 0 {
		goto bx
	}
	lA = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, P, ff)
	a = m.M
	y = lA
by:
	dG = 134
	if y == 0 {
		cj = w
		ck = dG
		goto k
	}
	lC = m.G26
	if y == lC {
		goto ai
	}
	lD = m.G14
	if y == lD {
		goto ai
	}
	lE = m.G5
	if y != lE {
		goto bz
	}
ai:
	lF = m.G26
	fj = base.B2i32(y == lF)
bA:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if fj != 0 {
		goto bB
	}
	if 1073741823 < al {
		goto aj
	}
	fk = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	fl = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[20])))
	dI = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[21])))
	lH = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, dI, lH)
	a = m.M
	if a7 == 0 {
		goto bC
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fm {
		Q = a7
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm + 1
	Q = a7
ak:
	lL = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[22])))
	lM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fq == 0 {
		goto bD
	}
	lN = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, Q, fp)
	a = m.M
	R = lN
bE:
	if R != 0 {
		goto bF
	}
	a8 = 0
	ez = a8
	eA = a8
	eB = C
	eC = a8
	eD = a8
	eE = a8
	eF = 134
	eG = Q
al:
	jT = 0
	bM = ez
	bN = eA
	bO = eB
	bP = jT
	bQ = eC
	bR = eD
	bS = eE
	bT = eF
	bU = eG
	bV = jT
am:
	kb = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kb {
		kp = bM
		kq = bN
		kr = bO
		ks = b
		kt = w
		ku = bP
		kv = bQ
		kw = bR
		kx = bS
		ky = bT
		kz = bV
		goto bG
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kc
	if kc != 0 {
		c7 = bM
		c8 = bN
		c9 = bO
		da = b
		db = w
		dc = bQ
		dd = bR
		de = bV
		df = bS
		dg = bP
		eL = bT
		goto an
	}
	kd = bM
	ke = bN
	kf = bO
	kg = b
	kh = w
	ki = bP
	kj = bQ
	kk = bR
	kl = bS
	km = bT
	kn = bU
	ko = bV
bH:
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
	kp = kd
	kq = ke
	kr = kf
	ks = kg
	kt = kh
	ku = ki
	kv = kj
	kw = kk
	kx = kl
	ky = km
	kz = ko
bG:
	c7 = kp
	c8 = kq
	c9 = kr
	da = ks
	db = kt
	dc = kv
	dd = kw
	de = kz
	df = kx
	dg = ku
	eL = ky
an:
	kA = m.G1
	Fn1659(m, kA+6967, eL, kA+2352)
	a = m.M
	dh = 0
	if c7 != 0 {
		aA = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dh
		b2 = dc
		b3 = dd
		b4 = de
		b5 = df
		b6 = dg
		b7 = dh
		goto l
	}
	b8 = c8
	b9 = c9
	ca = da
	cb = db
	cc = dh
	cd = dc
	ce = dd
	cf = de
	cg = df
	ch = dg
	ci = dh
bI:
	if b8 == 0 {
		goto E
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kF {
		goto E
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kG
	if kG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
E:
	if cg == 0 {
		goto F
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kH {
		goto F
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kI
	if kI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
F:
	if cd == 0 {
		goto G
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kJ {
		goto G
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kK
	if kK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	if ce == 0 {
		goto H
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kL {
		goto H
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kM
	if kM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
H:
	if ch == 0 {
		goto I
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kN {
		goto I
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kO
	if kO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	if cf == 0 {
		goto J
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kP {
		goto J
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kQ
	if kQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
J:
	if cc == 0 {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	kR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kR {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kS
	if kS != 0 {
		aj = b9
		B = ca
		aB = cb
		ak = ci
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	aj = b9
	B = ca
	aB = cb
	ak = ci
t:
	if aj == 0 {
		goto K
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kU {
		goto K
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kV
	if kV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	kW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kW {
		goto ao
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kX
	if kX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	di = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if di == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
L:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+148))
	if dj == 0 {
		goto M
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k0 {
		goto M
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k1
	if k1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
M:
	dk = *(*int32)(unsafe.Add(a, uint32(B)+152))
	if dk == 0 {
		goto N
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k2 {
		goto N
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k3
	if k3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
N:
	dl = *(*int32)(unsafe.Add(a, uint32(B)+156))
	if dl == 0 {
		cm = B
		cn = ak
		goto r
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < k4 {
		cm = B
		cn = ak
		goto r
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = k5
	if k5 != 0 {
		cm = B
		cn = ak
		goto r
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	cm = B
	cn = ak
	goto r
ap:
	eY = 0
	eZ = (eY - l2) & 3
	if eZ == eY {
		dE = l2
		goto bJ
	}
	dC = b + 144 + l2<<2
	e0 = eZ
	dD = l2
bK:
	lp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if lp == 0 {
		cl = dD
		goto j
	}
	e1 = dD + 1
	e2 = e0 + -1
	if e2 != 0 {
		dC = dC + 4
		e0 = e2
		dD = e1
		goto bK
	}
	dE = e1
bJ:
	if uint32(l2+-1) < 3 {
		goto s
	}
	aC = b + 144 + dE<<2
	aD = dE
bL:
	lq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lq == 0 {
		cl = aD
		goto j
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if lr != 0 {
		goto bM
	}
	cl = aD + 1
	goto j
bq:
	dB = 0
	ln = m.G1
	lo = Fn1705(m, l3, eP, b+112, dB, b+144, l2, co, ln+6988, dB)
	a = m.M
	if lo < dB {
		goto p
	}
	goto ap
ad:
	if l2 != 4 {
		goto bs
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < eU {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = eU + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eV + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < eW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = eW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < eX {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = eX + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dA
	goto s
ae:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eT + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = 0
	li = m.G1
	lj = Fn1705(m, l3, eP, b+112, dw, b+144, l2, co, li+6988, dw)
	a = m.M
	if lj < dw {
		goto p
	}
	if 3 < uint32(l2) {
		goto s
	}
	goto ap
af:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eS + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = du
	goto ae
ag:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eR + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto af
br:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eQ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eQ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto ag
bM:
	ls = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	if ls == 0 {
		goto bt
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	if lt == 0 {
		goto bu
	}
	e3 = 4
	e4 = aD + e3
	if e4 != e3 {
		aC = aC + 16
		aD = e4
		goto bL
	}
	goto s
k:
	kT = m.G1
	Fn1659(m, kT+6967, ck, kT+2352)
	a = m.M
	aj = C
	B = b
	aB = cj
	ak = 0
	goto t
ah:
	lx = *(*int32)(unsafe.Add(a, uint32(cq)+152))
	e9 = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, cq, 0)
	a = m.M
	if e9 != 0 {
		w = e9
		goto bv
	}
	fa = 132
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		cj = fb
		ck = fa
		goto k
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	cj = fd
	ck = fa
	goto k
bx:
	lB = m.Env.PyObject_GetAttr(m, P, ff)
	a = m.M
	y = lB
	goto by
l:
	kD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kD {
		goto aq
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kE
	if kE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aq:
	b8 = bX
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	goto bI
a:
	kC = m.G1
	Fn1659(m, kC+6967, t, kC+2352)
	a = m.M
	aA = e
	bX = k
	bY = l
	bZ = b
	b0 = w
	b1 = n
	b2 = o
	b3 = p
	b4 = q
	b5 = r
	b6 = s
	b7 = 0
	goto l
ar:
	a3 = 0
	k = a3
	l = C
	n = kB
	o = a3
	p = a3
	q = a3
	r = a3
	s = a3
	t = 135
	goto a
O:
	bW = 0
	k = d
	l = C
	n = eN
	o = bW
	p = bW
	q = bW
	r = bW
	s = bW
	t = eO
	goto a
f:
	eM = 0
	k = d
	l = a0
	n = a1
	o = g
	p = eM
	q = eM
	r = f
	s = eM
	t = a2
	goto a
as:
	ka = 0
	aA = j0
	bX = j1
	bY = j2
	bZ = j3
	b0 = j4
	b1 = ka
	b2 = j5
	b3 = j6
	b4 = j7
	b5 = j8
	b6 = j9
	b7 = ka
	goto l
u:
	jZ = m.G1
	Fn1659(m, jZ+6967, c6, jZ+2352)
	a = m.M
	j0 = e
	j1 = d
	j2 = c2
	j3 = b
	j4 = w
	j5 = g
	j6 = c3
	j7 = c4
	j8 = f
	j9 = c5
	goto as
at:
	jX = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jX {
		c2 = cW
		c3 = cY
		c4 = cZ
		c5 = c0
		c6 = c1
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jY
	if jY != 0 {
		c2 = cW
		c3 = cY
		c4 = cZ
		c5 = c0
		c6 = c1
		goto u
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	c2 = cW
	c3 = cY
	c4 = cZ
	c5 = c0
	c6 = c1
	goto u
P:
	jW = 0
	cW = eH
	cX = eI
	cY = jW
	cZ = eJ
	c0 = jW
	c1 = eK
	goto at
au:
	eH = jU
	eI = u
	eJ = jV
	eK = 141
	goto P
v:
	jU = cV
	jV = 0
	goto au
av:
	ez = e
	eA = d
	eB = jR
	eC = g
	eD = 0
	eE = f
	eF = 147
	eG = jS
	goto al
aw:
	k = d
	l = jP
	n = jQ
	o = g
	p = x
	q = 0
	r = f
	s = z
	t = 150
	goto a
ax:
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 163
	goto a
g:
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU != 0 {
		goto bV
	}
	k = d
	l = c
	n = O
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 169
	goto a
h:
	jM = m.G1
	Fn1659(m, jM+6967, aZ, jM+2352)
	a = m.M
	j0 = aP
	j1 = aQ
	j2 = aR
	j3 = aS
	j4 = aT
	j5 = aU
	j6 = aV
	j7 = aW
	j8 = aX
	j9 = aY
	goto as
m:
	jK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jK {
		aP = e
		aQ = d
		aR = au
		aS = b
		aT = w
		aU = g
		aV = av
		aW = aw
		aX = f
		aY = ax
		aZ = ay
		goto h
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jL
	if jL != 0 {
		aP = e
		aQ = d
		aR = au
		aS = b
		aT = w
		aU = g
		aV = av
		aW = aw
		aX = f
		aY = ax
		aZ = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aP = e
	aQ = d
	aR = au
	aS = b
	aT = w
	aU = g
	aV = av
	aW = aw
	aX = f
	aY = ax
	aZ = ay
	goto h
bW:
	jJ = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(jx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jJ + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pY
	pZ = m.G16
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_Format(m, p0, jJ+28805, b+32)
	a = m.M
	au = c
	av = h
	aw = i
	ax = j
	ay = 168
	az = ai
	goto m
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jH {
		aP = cI
		aQ = cJ
		aR = cK
		aS = cL
		aT = cM
		aU = cN
		aV = cO
		aW = cP
		aX = cQ
		aY = cR
		aZ = cS
		goto h
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jI
	if jI != 0 {
		aP = cI
		aQ = cJ
		aR = cK
		aS = cL
		aT = cM
		aU = cN
		aV = cO
		aW = cP
		aX = cQ
		aY = cR
		aZ = cS
		goto h
	}
	kd = cI
	ke = cJ
	kf = cK
	kg = cL
	kh = cM
	ki = cR
	kj = cN
	kk = cO
	kl = cQ
	km = cS
	kn = cT
	ko = cP
	goto bH
w:
	if bL == 0 {
		aP = bA
		aQ = bB
		aR = bC
		aS = bD
		aT = bE
		aU = bF
		aV = bG
		aW = bH
		aX = bI
		aY = bJ
		aZ = bK
		goto h
	}
	cI = bA
	cJ = bB
	cK = bC
	cL = bD
	cM = bE
	cN = bF
	cO = bG
	cP = bH
	cQ = bI
	cR = bJ
	cS = bK
	cT = bL
	goto ay
Q:
	jF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jF {
		bA = e
		bB = d
		bC = bt
		bD = b
		bE = w
		bF = g
		bG = bv
		bH = bw
		bI = f
		bJ = bx
		bK = by
		bL = bz
		goto w
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jG
	if jG != 0 {
		bA = e
		bB = d
		bC = bt
		bD = b
		bE = w
		bF = g
		bG = bv
		bH = bw
		bI = f
		bJ = bx
		bK = by
		bL = bz
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bA = e
	bB = d
	bC = bt
	bD = b
	bE = w
	bF = g
	bG = bv
	bH = bw
	bI = f
	bJ = bx
	bK = by
	bL = bz
	goto w
n:
	jD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jD {
		goto az
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jE
	if jE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	if aJ == 0 {
		bA = e
		bB = d
		bC = aI
		bD = b
		bE = w
		bF = g
		bG = aK
		bH = aL
		bI = f
		bJ = aM
		bK = aN
		bL = aO
		goto w
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	goto Q
bX:
	ph = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[23])))
	pi = m.G5
	if bm != pi {
		goto bY
	}
	pj = m.G5
	if c != pj {
		goto x
	}
R:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[24])))
	af = Fn1657(m, pu)
	a = m.M
	if af == 0 {
		goto ax
	}
	pv = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[25])))
	pw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if iF == 0 {
		goto bZ
	}
	px = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, af, iE)
	a = m.M
	F = px
b0:
	if F != 0 {
		goto b1
	}
	cW = c
	cX = af
	cY = h
	cZ = i
	c0 = j
	c1 = 163
	goto at
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ix {
		O = cF
		goto g
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iy
	if iy != 0 {
		O = cF
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	O = cF
	goto g
b2:
	iv = 0
	iw = m.Env.PyObject_Call(m, A, il, iv)
	a = m.M
	if iw != 0 {
		cF = iw
		goto aA
	}
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = 161
	aO = iv
	at = A
	goto n
b3:
	ep = 0
	iu = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, A, il, ep)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iu != 0 {
		cF = iu
		goto aA
	}
	pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if pd == 0 {
		goto b4
	}
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = eo
	aO = ep
	at = A
	goto n
aB:
	it = 0
	aI = in
	aJ = it
	aK = io
	aL = ip
	aM = iq
	aN = ir
	aO = it
	at = is
	goto n
o:
	oF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[26])))
	oG = m.G5
	if bk != oG {
		goto b5
	}
	oH = m.G5
	if c != oH {
		goto y
	}
S:
	h3 = 159
	K = Fn1747(m, d)
	a = m.M
	if K != 0 {
		goto b6
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = h3
	goto a
b7:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mu = m.G25
	if bd != mu {
		goto b8
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mv = m.G25
	if f6 != mv {
		goto b9
	}
	p7 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	p8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_le(p7, p8) == 0 {
		goto c
	}
	v = 1
b:
	gx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	if v == 0 {
		goto aD
	}
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1735(m, ap, b+172, b+168, b+164)
	a = m.M
	I = Fn1747(m, d)
	a = m.M
	if I != 0 {
		goto ca
	}
	d7 = 0
aE:
	Fn1644(m, d7)
	a = m.M
	nm = m.G50
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = Fn1748(m, ap, nn)
	a = m.M
	if no == 0 {
		goto cb
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+88)) = gI
	if cB == gI {
		goto T
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gJ {
		goto T
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gK
	if gK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
T:
	np = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1736(m, ap, np, nq, nr)
	a = m.M
	ns = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[27])))
	nt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gM == 0 {
		goto cc
	}
	nu = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, P, gL)
	a = m.M
	aq = nu
cd:
	nA = m.G5
	if aq != 0 {
		goto ce
	}
	a0 = nA
	a1 = 0
	a2 = 146
	goto f
aF:
	ao = 0
	if dT == ao {
		c7 = dO
		c8 = dP
		c9 = C
		da = b
		db = w
		dc = dQ
		dd = ao
		de = ao
		df = dR
		dg = ao
		eL = dS
		goto an
	}
	bM = dO
	bN = dP
	bO = C
	bP = ao
	bQ = dQ
	bR = ao
	bS = dR
	bT = dS
	bU = dT
	bV = ao
	goto am
bz:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh <= fi {
		fj = fi
		goto bA
	}
	dH = 0
	dO = dH
	dP = dH
	dQ = fh
	dR = dH
	dS = 134
	dT = y
	goto aF
d:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ft {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lu
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	fu = 0
	H = m.Env.PyObject_VectorcallMethod(m, lQ, b+112, int32(-2147483646), fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fv {
		goto aG
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fw
	if fw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	if H == 0 {
		kB = fu
		goto ar
	}
	fx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fx + 1
cg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	d = m.Env.PyObject_VectorcallMethod(m, lS, b+112, int32(-2147483647), cr)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto U
	}
	dK = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		fA = dK
		goto ch
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		goto U
	}
	fA = fz
ch:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fB
	if fB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if d == 0 {
		kB = cr
		goto ar
	}
	lT = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[30])))
	lU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fD == 0 {
		goto ci
	}
	lV = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, P, fC)
	a = m.M
	D = lV
cj:
	fE = 136
	if D == 0 {
		eN = cr
		eO = fE
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fF + 1
ck:
	fG = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	dL = 0
	fH = m.Env.PyObject_VectorcallMethod(m, lY, b+112, int32(-2147483646), dL)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fI {
		goto V
	}
	dM = fI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		fK = dM
		goto cl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto V
	}
	fK = fJ
cl:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fL
	if fL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if fH == 0 {
		eN = dL
		eO = fE
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fH
	ba = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[32])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[33])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	l6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[34])))
	f = Fn1655(m, ba+725956, lZ, w, l4, l5, l6)
	a = m.M
	if f != 0 {
		goto cm
	}
	eN = dL
	eO = 137
	goto O
aH:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	e = dJ
	goto d
bB:
	if 1073741823 < al {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
	if al == 1073741823 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	if al == 0 {
		dJ = y
		goto aH
	}
	e = y
	goto d
bC:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto cn
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fn, lJ)
	a = m.M
	if lK == 0 {
		cj = w
		ck = dG
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fo = Fn1665(m, dI)
	a = m.M
	if fo == 0 {
		cj = w
		ck = dG
		goto k
	}
	Q = fo
	goto ak
bD:
	lO = m.Env.PyObject_GetAttr(m, Q, fp)
	a = m.M
	R = lO
	goto bE
bF:
	fr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		e = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a9 + 1
	if a9 == 1073741823 {
		e = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a9
	if a9 != 0 {
		e = R
		goto d
	}
	dJ = R
	goto aH
ci:
	lW = m.Env.PyObject_GetAttr(m, P, fC)
	a = m.M
	D = lW
	goto cj
cm:
	fM = 0
	bb = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[33])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	ma = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	g = Fn1655(m, bb+725972, l7, fM, l8, l9, ma)
	a = m.M
	if g == 0 {
		cs = 0
		k = d
		l = C
		n = fM
		o = cs
		p = cs
		q = cs
		r = f
		s = cs
		t = 138
		goto a
	}
	mb = m.G5
	if C != mb {
		fN = 0
		c = C
		h = fN
		i = 0
		j = fN
		goto o
	}
	fO = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[37])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[38])))
	md = m.Env.PyObject_GetOptionalAttr(m, mc, fP, b+112)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc != 0 {
		goto co
	}
	me = m.G5
	fQ = 0
	fR = 141
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf != 0 {
		a0 = me
		a1 = fQ
		a2 = fR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	mg = m.G1
	mh = m.G17
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+77078, b)
	a = m.M
	mk = m.G5
	a0 = mk
	a1 = fQ
	a2 = fR
	goto f
co:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fS = b + 116
	fT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[39])))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[40])))
	if dN != ml {
		goto cp
	}
	fU = 24
cq:
	fV = *(*int32)(unsafe.Add(a, uint32(ct+fU)))
	if fV == 0 {
		goto aJ
	}
	mo = m.T0[fV].(func(*base.Module, int32, int32, int32, int32) int32)(m, ct, fS, -2147483646, 0)
	a = m.M
	am = mo
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	mq = m.G5
	if am != 0 {
		goto cs
	}
	cu = 0
	k = d
	l = mq
	n = cu
	o = g
	p = cu
	q = cu
	r = f
	s = cu
	t = 141
	goto a
aJ:
	mp = m.Env.PyObject_VectorcallDict(m, ct, fS, int32(-2147483646), int32(0))
	a = m.M
	am = mp
	goto cr
cp:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mm&8 == 0 {
		goto aJ
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	fU = mn
	goto cq
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	fZ = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mr
	an = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[42])))
	if an == fY {
		f5 = am
		goto ct
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[43])))
	u = m.Env.PyObject_Vectorcall(m, mt, b+116, int32(-2147483647), an)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto aM
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aM:
	if u != 0 {
		goto b7
	}
	f5 = 0
ct:
	dO = e
	dP = d
	dQ = g
	dR = f
	dS = 141
	dT = f5
	goto aF
z:
	v = base.B2i32(cz < 1)
	goto b
W:
	if bg != 0 {
		goto cv
	}
	v = 1
	goto b
c:
	v = 0
	goto b
cw:
	nc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = nc - nd
	goto W
e:
	gv = 0
	nb = m.G5
	if gv <= Z {
		v = Z
		goto b
	}
	jU = nb
	jV = gv
	goto au
X:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	Z = d3
	goto e
i:
	m5 = m.G5
	U = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if U == 0 {
		cV = m5
		goto v
	}
	m6 = m.G26
	if U == m6 {
		goto aN
	}
	m7 = m.G14
	if U == m7 {
		goto aN
	}
	m8 = m.G5
	if U != m8 {
		goto cx
	}
aN:
	m9 = m.G26
	cy = base.B2i32(U == m9)
cy:
	gt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gt {
		Z = cy
		goto e
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gu
	if gu != 0 {
		Z = cy
		goto e
	}
	d2 = U
	d3 = cy
	goto X
b8:
	mE = m.G27
	if bd != mE {
		goto cz
	}
	cw = 1
	if u == e {
		v = cw
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mF = m.G27
	if gc != mF {
		goto cA
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != dV {
		goto cB
	}
	bf = int32(uint32(be) >> 3)
cC:
	if bf == 0 {
		v = cw
		goto b
	}
	if bf == 1 {
		goto cw
	}
	gi = bf<<2 + 8
	dX = bf
	dY = u + gi
	dZ = e + gi
cD:
	mG = *(*int32)(unsafe.Add(a, uint32(dY)))
	mH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = mG - mH
	if uint32(dX) < 2 {
		bg = d0
		goto W
	}
	gj = -4
	if d0 == 0 {
		dX = dX + -1
		dY = dY + gj
		dZ = dZ + gj
		goto cD
	}
	bg = d0
	goto W
b9:
	mw = m.G27
	if f6 != mw {
		goto i
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dU) {
		goto cE
	}
	f7 = 1
	mx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_le(a4, base.F64_convert_i32_s(mx*(f7-dU&3))) == 0 {
		goto c
	}
	v = f7
	goto b
cE:
	if uint64(base.I64_reinterpret_f64(a4)<<1) < 18437736874454810624 {
		goto cF
	}
	if base.F64_le(a4, float64(0)) == 0 {
		goto c
	}
	v = 1
	goto b
cF:
	f8 = dU & 3
	if base.F64_ge(a4, float64(0)) == 0 {
		goto cG
	}
	f9 = 1
	if uint32(f9) < uint32(f8) {
		goto c
	}
	if base.F64_lt(a4, float64(1.073741824e+09)) != 0 {
		v = f9
		goto b
	}
cH:
	my = m.G5
	S = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if S == 0 {
		cV = my
		goto v
	}
	mz = m.G26
	if S == mz {
		goto aO
	}
	mA = m.G14
	if S == mA {
		goto aO
	}
	mB = m.G5
	if S != mB {
		goto cI
	}
aO:
	mC = m.G26
	cv = base.B2i32(S == mC)
cJ:
	ga = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ga {
		Z = cv
		goto e
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gb
	if gb == 0 {
		d2 = S
		d3 = cv
		goto X
	}
	Z = cv
	goto e
cG:
	if f8 == 0 {
		v = 1
		goto b
	}
	if base.F64_gt(a4, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto cH
cI:
	mD = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	cv = mD
	goto cJ
cz:
	mQ = m.G33
	if bd != mQ {
		goto cK
	}
	if u != e {
		goto cL
	}
	v = 1
	goto b
cA:
	mI = m.G25
	if gc != mI {
		goto i
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(d1) {
		goto cM
	}
	gk = 1
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_ge(a5, base.F64_convert_i32_s(mJ*(gk-d1&3))) != 0 {
		v = gk
		goto b
	}
	goto c
cB:
	gd = 3
	dW = be & gd
	ge = dV & gd
	if !(uint32(dW) <= uint32(ge)) {
		cz = -1
		goto z
	}
	if !(uint32(ge) <= uint32(dW)) {
		cz = 1
		goto z
	}
	gf = 3
	gg = int32(uint32(be) >> (uint(gf) % 32))
	gh = (gg - int32(uint32(dV)>>(uint(gf)%32))) * (1 - dW)
	if gh != 0 {
		cz = gh
		goto z
	}
	bf = gg
	goto cC
cM:
	if uint64(base.I64_reinterpret_f64(a5)<<1) < 18437736874454810624 {
		goto cN
	}
	if base.F64_ge(a5, float64(0)) == 0 {
		goto c
	}
	v = cw
	goto b
cN:
	gl = d1 & 3
	if base.F64_ge(a5, float64(0)) == 0 {
		goto cO
	}
	gm = 1
	if uint32(gm) < uint32(gl) {
		v = gm
		goto b
	}
	if base.F64_lt(a5, float64(1.073741824e+09)) != 0 {
		goto c
	}
cP:
	mK = m.G5
	T = m.Env.PyObject_RichCompare(m, u, e, int32(1))
	a = m.M
	if T == 0 {
		cV = mK
		goto v
	}
	mL = m.G26
	if T == mL {
		goto aP
	}
	mM = m.G14
	if T == mM {
		goto aP
	}
	mN = m.G5
	if T != mN {
		goto cQ
	}
aP:
	mO = m.G26
	cx = base.B2i32(T == mO)
cR:
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gn {
		Z = cx
		goto e
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gp
	if gp == 0 {
		d2 = T
		d3 = cx
		goto X
	}
	Z = cx
	goto e
cO:
	if gl == 0 {
		goto c
	}
	if base.F64_gt(a5, float64(-1.073741824e+09)) != 0 {
		v = cw
		goto b
	}
	goto cP
cQ:
	mP = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	cx = mP
	goto cR
cK:
	mV = m.G42
	if bd != mV {
		goto cS
	}
	if u != e {
		goto cT
	}
	v = 1
	goto b
cL:
	mR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mS = m.G33
	if mR != mS {
		goto i
	}
	gq = m.Env.PyUnicode_Compare(m, u, e)
	a = m.M
	if gq != -1 {
		goto cU
	}
	mT = m.G5
	mU = m.Env.PyErr_Occurred(m)
	a = m.M
	if mU != 0 {
		cV = mT
		goto v
	}
cU:
	v = base.B2i32(gq < 1)
	goto b
cS:
	m0 = m.G38
	if bd != m0 {
		goto i
	}
	if u != e {
		goto cV
	}
	v = 1
	goto b
cT:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mW = m.G42
	if gr == mW {
		mX = Fn1743(m, u, e)
		a = m.M
		v = mX
		goto b
	}
	mY = m.G38
	if gr != mY {
		goto i
	}
	mZ = Fn1744(m, u, e)
	a = m.M
	v = mZ
	goto b
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m1 = m.G38
	if gs == m1 {
		m2 = Fn1745(m, u, e)
		a = m.M
		v = m2
		goto b
	}
	m3 = m.G42
	if gs != m3 {
		goto i
	}
	m4 = Fn1746(m, u, e)
	a = m.M
	v = m4
	goto b
cx:
	na = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	cy = na
	goto cy
cv:
	if be&2 != 0 {
		goto cW
	}
	gw = bg
cX:
	cz = gw
	goto z
cW:
	gw = 0 - bg
	goto cX
aQ:
	aA = e
	bX = d
	bY = hT
	bZ = b
	b0 = w
	b1 = 0
	b2 = g
	b3 = hU
	b4 = hV
	b5 = f
	b6 = hW
	b7 = hX
	goto l
aD:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+56))
	if g2 == 0 {
		goto cY
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 != 0 {
		goto cZ
	}
cY:
	nS = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nS
	nT = m.G1
	nU = m.G16
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, nT+71107, b+16)
	a = m.M
	nX = m.G5
	g4 = nX
c0:
	a0 = g4
	a1 = 0
	a2 = 148
	goto f
aR:
	ea = 0
	nR = m.G5
	hT = nR
	hU = ea
	hV = ea
	hW = ea
	hX = g0
	goto aQ
ca:
	gz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gz + 1
c1:
	gA = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	gB = 0
	d4 = m.Env.PyObject_VectorcallMethod(m, nf, b+112, int32(-2147483646), gB)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gC {
		goto Y
	}
	d5 = gC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		gE = d5
		goto c2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD
c2:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if d4 == 0 {
		d7 = gB
		goto aE
	}
	cA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cA == 0 {
		d7 = d4
		goto aE
	}
	ng = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[26])))
	gG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gG {
		gH = d6
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gG + 1
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[26])))
	gH = ni
c3:
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = gH
	nj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1736(m, ap, nj, nk, nl)
	a = m.M
	g0 = cA
	goto aR
cc:
	nz = m.Env.PyObject_GetAttr(m, P, gL)
	a = m.M
	aq = nz
	goto cd
cb:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1736(m, ap, nv, nw, nx)
	a = m.M
	ny = m.G5
	a0 = ny
	a1 = 0
	a2 = 143
	goto f
ce:
	gN = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[45])))
	gO = Fn1724(m, aq, nC)
	a = m.M
	nD = m.G5
	if !(gN <= gO) {
		ez = e
		eA = d
		eB = nD
		eC = g
		eD = gN
		eE = f
		eF = 146
		eG = aq
		goto al
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gP {
		goto aS
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gQ
	if gQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	if gO == 0 {
		goto aD
	}
	nE = m.G5
	aa = Fn1747(m, d)
	a = m.M
	if aa == 0 {
		a0 = nE
		a1 = 0
		a2 = 147
		goto f
	}
	nF = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[44])))
	nG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if gS == 0 {
		goto c4
	}
	nH = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aa, gR)
	a = m.M
	ar = nH
c5:
	nJ = m.G5
	if ar == 0 {
		jR = nJ
		jS = aa
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gT {
		goto aT
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gU
	if gU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aT:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[46])))
	nM = m.G5
	gV = 0
	d8 = Fn1716(m, ar, nL, gV)
	a = m.M
	if d8 != 0 {
		goto c6
	}
	eH = nM
	eI = ar
	eJ = gV
	eK = 147
	goto P
c4:
	nI = m.Env.PyObject_GetAttr(m, aa, gR)
	a = m.M
	ar = nI
	goto c5
c6:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aU:
	nN = m.G5
	cC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cC == 0 {
		jR = nN
		jS = d8
		goto av
	}
	nO = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[45])))
	gY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gY {
		gZ = d9
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gY + 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[45])))
	gZ = nQ
c7:
	*(*int32)(unsafe.Add(a, uint32(cC)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = gZ
	g0 = cC
	goto aR
c8:
	n1 = m.G5
	x = Fn1749(m, f, aF)
	a = m.M
	if x != 0 {
		goto c9
	}
	eH = n1
	eI = aF
	eJ = 0
	eK = 148
	goto P
cZ:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[47])))
	n0 = m.G5
	aF = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, d, nZ)
	a = m.M
	if aF != 0 {
		goto c8
	}
	g4 = n0
	goto c0
c9:
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g5 {
		goto aV
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g6
	if g6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[24])))
	n4 = m.G5
	ab = Fn1657(m, n3)
	a = m.M
	if ab != 0 {
		goto da
	}
	hs = n4
	ht = 0
db:
	hu = 0
	k = d
	l = hs
	n = ht
	o = g
	p = x
	q = hu
	r = f
	s = hu
	t = 149
	goto a
dc:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[48])))
	oi = m.G5
	ac = Fn1657(m, oh)
	a = m.M
	if ac == 0 {
		jP = oi
		jQ = hr
		goto aw
	}
	oj = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[49])))
	ok = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if hw == 0 {
		goto dd
	}
	ol = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, ac, hv)
	a = m.M
	V = ol
de:
	on = m.G5
	if V != 0 {
		goto df
	}
	au = on
	av = x
	aw = 0
	ax = z
	ay = 150
	az = ac
	goto m
da:
	n5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[25])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if g8 == 0 {
		goto dg
	}
	n7 = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, ab, g7)
	a = m.M
	J = n7
dh:
	n9 = m.G5
	if J != 0 {
		goto di
	}
	g9 = 0
	au = n9
	av = x
	aw = g9
	ax = g9
	ay = 149
	az = ab
	goto m
dg:
	n8 = m.Env.PyObject_GetAttr(m, ab, g7)
	a = m.M
	J = n8
	goto dh
di:
	ha = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hc + 1
dj:
	hd = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	he = 0
	bh = m.Env.PyObject_VectorcallMethod(m, ob, b+112, int32(-2147483646), he)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto aX
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	oc = m.G5
	if bh == 0 {
		in = oc
		io = x
		ip = 0
		iq = he
		ir = 149
		is = J
		goto aB
	}
	od = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oe = m.G32
	if od == oe {
		goto dk
	}
	ed = 0
	hl = b + 116
	hm = -2147483646
	bi = J
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	z = Fn1658(m, bi, hl, hm)
	a = m.M
	Fn1644(m, ed)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hn {
		goto aY
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ho
	if ho != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aY:
	hp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hp {
		goto aZ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hq
	if hq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aZ:
	of = m.G5
	hr = 0
	if z != 0 {
		goto dc
	}
	hs = of
	ht = hr
	goto db
dk:
	eb = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
dm:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
dn:
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto a0
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a0:
	ed = ec
	hl = b + 112
	hm = 3
	bi = eb
	goto dl
dd:
	om = m.Env.PyObject_GetAttr(m, ac, hv)
	a = m.M
	V = om
	goto de
df:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hx {
		goto a1
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hy
	if hy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	oo = *(*int32)(unsafe.Add(a, uint32(V)+4))
	op = m.G32
	if oo == op {
		goto do
	}
	eg = 0
	bj = V
	hD = b + 116
	hE = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eg
	E = Fn1658(m, bj, hD, hE)
	a = m.M
	Fn1644(m, eg)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hF {
		goto a2
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hG
	if hG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a2:
	oq = m.G5
	aG = 0
	if E == aG {
		jP = oq
		jQ = aG
		goto aw
	}
	hH = m.Env.PyObject_Size(m, z)
	a = m.M
	or = m.G5
	hI = 152
	if hH == -1 {
		k = d
		l = or
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = hI
		goto a
	}
	hJ = m.Env.PyObject_Size(m, E)
	a = m.M
	os = m.G5
	if hJ == -1 {
		k = d
		l = os
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = hI
		goto a
	}
	if hH <= hJ {
		goto dq
	}
	ot = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[51])))
	hK = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hK {
		cD = eh
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hK + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[51])))
	cD = ov
dr:
	ow = m.G5
	hL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < hL {
		c = cD
		h = x
		i = E
		j = z
		goto o
	}
	ox = m.G5
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = hM
	if hM != 0 {
		c = cD
		h = x
		i = E
		j = z
		goto o
	}
	oy = m.G5
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
	c = cD
	h = x
	i = E
	j = z
	goto o
do:
	ee = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hz {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hz + 1
ds:
	hA = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hA + 1
dt:
	hB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hB {
		goto a3
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hC
	if hC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	eg = ef
	bj = ee
	hD = b + 112
	hE = 2
	goto dp
dq:
	oz = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[23])))
	hN = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hN {
		ad = ei
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hN + 1
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[23])))
	ad = oB
du:
	oC = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < hO {
		goto a4
	}
	oD = m.G5
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = hP
	if hP != 0 {
		goto a4
	}
	oE = m.G5
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
a4:
	hQ = m.Env.PyObject_Size(m, d)
	a = m.M
	if hQ == -1 {
		k = d
		l = ad
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = 156
		goto a
	}
	if 10 < hQ {
		c = ad
		h = x
		i = E
		j = z
		goto o
	}
	cE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cE == 0 {
		k = d
		l = ad
		n = aG
		o = g
		p = x
		q = E
		r = f
		s = z
		t = 157
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hR {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hR + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = ad
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hS + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(cE)+20)) = z
	hT = ad
	hU = x
	hV = E
	hW = z
	hX = cE
	goto aQ
dx:
	oT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[45])))
	oU = m.G5
	if bl != oU {
		goto dy
	}
	oV = m.G5
	if c != oV {
		goto A
	}
Z:
	ae = Fn1747(m, d)
	a = m.M
	if ae != 0 {
		goto dz
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 161
	goto a
a5:
	if h2 == 0 {
		goto dx
	}
	goto S
y:
	hY = 158
	W = m.Env.PyObject_RichCompare(m, c, bk, int32(2))
	a = m.M
	if W != 0 {
		goto dA
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = hY
	goto a
b5:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oI = m.G25
	if ej == oI {
		goto y
	}
	oJ = m.G27
	if ej != oJ {
		goto dB
	}
	if c == bk {
		goto S
	}
	goto y
dB:
	oK = m.G33
	if ej != oK {
		goto y
	}
	if c == bk {
		goto S
	}
	oL = m.Env.PyUnicode_Equal(m, c, bk)
	a = m.M
	h2 = base.B2i32(oL != 0)
	goto a5
dA:
	oM = m.G26
	if W == oM {
		goto a6
	}
	oN = m.G14
	if W == oN {
		goto a6
	}
	oO = m.G5
	if W != oO {
		goto dC
	}
a6:
	oP = m.G26
	ek = base.B2i32(W == oP)
dD:
	hZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hZ {
		goto a7
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h0
	if h0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	h1 = 0
	if ek < h1 {
		k = d
		l = c
		n = h1
		o = g
		p = h
		q = i
		r = f
		s = j
		t = hY
		goto a
	}
	h2 = ek
	goto a5
dC:
	oQ = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	ek = oQ
	goto dD
b6:
	h4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h4 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = h4 + 1
dE:
	h5 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	h6 = m.Env.PyObject_VectorcallMethod(m, oS, b+112, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h7 {
		goto aa
	}
	el = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = el
	if el != 0 {
		h9 = el
		goto dF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h8 {
		goto aa
	}
	h9 = h8
dF:
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ia
	if ia != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	if h6 != 0 {
		O = h6
		goto g
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = h3
	goto a
a8:
	if ig == 0 {
		goto bX
	}
	goto Z
A:
	ib = 160
	X = m.Env.PyObject_RichCompare(m, c, bl, int32(2))
	a = m.M
	if X != 0 {
		goto dG
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = ib
	goto a
dy:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G25
	if em == oW {
		goto A
	}
	oX = m.G27
	if em != oX {
		goto dH
	}
	if c == bl {
		goto Z
	}
	goto A
dH:
	oY = m.G33
	if em != oY {
		goto A
	}
	if c == bl {
		goto Z
	}
	oZ = m.Env.PyUnicode_Equal(m, c, bl)
	a = m.M
	ig = base.B2i32(oZ != 0)
	goto a8
dG:
	o0 = m.G26
	if X == o0 {
		goto a9
	}
	o1 = m.G14
	if X == o1 {
		goto a9
	}
	o2 = m.G5
	if X != o2 {
		goto dI
	}
a9:
	o3 = m.G26
	en = base.B2i32(X == o3)
dJ:
	ic = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ic {
		goto ba
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = id
	if id != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ba:
	ie = 0
	if en < ie {
		k = d
		l = c
		n = ie
		o = g
		p = h
		q = i
		r = f
		s = j
		t = ib
		goto a
	}
	ig = en
	goto a8
dI:
	o4 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	en = o4
	goto dJ
dz:
	o5 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[44])))
	o6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if ii == 0 {
		goto dK
	}
	o7 = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, ae, ih)
	a = m.M
	A = o7
dL:
	if A != 0 {
		goto dM
	}
	bM = e
	bN = d
	bO = c
	bP = j
	bQ = g
	bR = h
	bS = f
	bT = 161
	bU = ae
	bV = i
	goto am
dK:
	o8 = m.Env.PyObject_GetAttr(m, ae, ih)
	a = m.M
	A = o8
	goto dL
dM:
	ij = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	o9 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[46])))
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	im = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	if im == 0 {
		goto b2
	}
	eo = 161
	pb = m.G1
	pc = m.Env.Py_EnterRecursiveCall(m, pb+14034)
	a = m.M
	if pc == 0 {
		goto b3
	}
	in = c
	io = h
	ip = i
	iq = j
	ir = eo
	is = A
	goto aB
b4:
	pe = m.G1
	pf = m.G24
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, pe+52899)
	a = m.M
	aI = c
	aJ = 0
	aK = h
	aL = i
	aM = j
	aN = eo
	aO = ep
	at = A
	goto n
dN:
	ew = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[51])))
	i0 = Fn1724(m, c, pE)
	a = m.M
	if ew <= i0 {
		goto dO
	}
	k = d
	l = c
	n = ew
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 165
	goto a
bc:
	if iD == 0 {
		goto dN
	}
	goto R
x:
	iz = 162
	Y = m.Env.PyObject_RichCompare(m, c, bm, int32(2))
	a = m.M
	if Y != 0 {
		goto dP
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = iz
	goto a
bY:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pk = m.G25
	if eq == pk {
		goto x
	}
	pl = m.G27
	if eq != pl {
		goto dQ
	}
	if c == bm {
		goto R
	}
	goto x
dQ:
	pm = m.G33
	if eq != pm {
		goto x
	}
	if c == bm {
		goto R
	}
	pn = m.Env.PyUnicode_Equal(m, c, bm)
	a = m.M
	iD = base.B2i32(pn != 0)
	goto bc
dP:
	po = m.G26
	if Y == po {
		goto bd
	}
	pp = m.G14
	if Y == pp {
		goto bd
	}
	pq = m.G5
	if Y != pq {
		goto dR
	}
bd:
	pr = m.G26
	er = base.B2i32(Y == pr)
dS:
	iA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iA {
		goto be
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iB
	if iB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
be:
	iC = 0
	if er < iC {
		k = d
		l = c
		n = iC
		o = g
		p = h
		q = i
		r = f
		s = j
		t = iz
		goto a
	}
	iD = er
	goto bc
dR:
	ps = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	er = ps
	goto dS
bZ:
	py = m.Env.PyObject_GetAttr(m, af, iE)
	a = m.M
	F = py
	goto b0
b1:
	iG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iG {
		goto bf
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iH
	if iH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bf:
	iI = 163
	L = Fn1747(m, d)
	a = m.M
	if L == 0 {
		au = c
		av = h
		aw = i
		ax = j
		ay = iI
		az = F
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iJ {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iJ + 1
dT:
	iK = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bn = m.Env.PyObject_VectorcallMethod(m, pA, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iL {
		goto ab
	}
	es = iL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		iN = es
		goto dU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iM {
		goto ab
	}
	iN = iM
dU:
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iO
	if iO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	if bn == 0 {
		au = c
		av = h
		aw = i
		ax = j
		ay = iI
		az = F
		goto m
	}
	pB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pC = m.G32
	if pB == pC {
		goto dV
	}
	iT = b + 116
	iU = -2147483646
	ev = 0
	bo = F
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	iV = Fn1658(m, bo, iT, iU)
	a = m.M
	Fn1644(m, ev)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bg:
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto bh
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iZ
	if iZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	if iV == 0 {
		goto ax
	}
	O = iV
	goto g
dV:
	et = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iP {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iP + 1
dX:
	iQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iQ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iQ + 1
dY:
	iR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iR {
		goto bi
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iS
	if iS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	iT = b + 112
	iU = 3
	ev = eu
	bo = et
	goto dW
dO:
	if i0 == 0 {
		goto dZ
	}
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[48])))
	ag = Fn1657(m, pG)
	a = m.M
	if ag != 0 {
		goto d0
	}
	k = d
	l = c
	n = ew
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 166
	goto a
d1:
	aI = c
	aJ = cG
	aK = h
	aL = i
	aM = j
	aN = 166
	aO = ah
	at = bp
	goto n
dZ:
	pR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[52])))
	jt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jt {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = jt + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	ju = 0
	ai = m.Env.PyObject_VectorcallMethod(m, pT, b+112, int32(-2147483646), ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto bj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	br = 168
	if ai == 0 {
		k = d
		l = c
		n = ju
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pU = m.G33
	if jx == pU {
		goto d3
	}
	pV = m.G5
	if ai != pV {
		goto bW
	}
d3:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	bs = Fn1658(m, pX, b+116, -2147483647)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jz {
		goto bk
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jA
	if jA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bk:
	if bs == 0 {
		k = d
		l = c
		n = jy
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	cH = 0
	Fn1715(m, bs, cH)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jB {
		k = d
		l = c
		n = cH
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jC
	if jC != 0 {
		k = d
		l = c
		n = cH
		o = g
		p = h
		q = i
		r = f
		s = j
		t = br
		goto a
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	k = d
	l = c
	n = cH
	o = g
	p = h
	q = i
	r = f
	s = j
	t = br
	goto a
d0:
	pH = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[49])))
	pI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if i2 == 0 {
		goto d4
	}
	pJ = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, ag, i1)
	a = m.M
	G = pJ
d5:
	if G != 0 {
		goto d6
	}
	cI = e
	cJ = d
	cK = c
	cL = b
	cM = w
	cN = g
	cO = h
	cP = i
	cQ = f
	cR = j
	cS = 166
	cT = ag
	goto ay
d4:
	pK = m.Env.PyObject_GetAttr(m, ag, i1)
	a = m.M
	G = pK
	goto d5
d6:
	i3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < i3 {
		goto bl
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = i4
	if i4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bl:
	i5 = 166
	ah = Fn1749(m, f, d)
	a = m.M
	if ah == 0 {
		bt = c
		bu = G
		bv = h
		bw = i
		bx = j
		by = i5
		bz = 0
		goto Q
	}
	pL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pM = m.G32
	if pL != pM {
		goto d7
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < i6 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = i6 + 1
d8:
	i7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i7 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = i7 + 1
d9:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bm
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	pN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[54])))
	if ja == 0 {
		goto d1
	}
	jc = 2
	jd = bp
	je = b + 112
	as = ja
	bq = cG
ea:
	jf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jf {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = jf + 1
eb:
	N = m.Env.PyObject_Vectorcall(m, bq, je, jc, as)
	a = m.M
	Fn1644(m, jd)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto bn
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bn:
	ji = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	jk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jk {
		goto bp
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jl
	if jl != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	if N != 0 {
		goto ec
	}
	c2 = c
	c3 = h
	c4 = i
	c5 = j
	c6 = 166
	goto u
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	pO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[54])))
	if jb == ex {
		bt = c
		bu = G
		bv = h
		bw = i
		bx = j
		by = i5
		bz = ah
		goto Q
	}
	jc = -2147483647
	jd = ex
	je = b + 116
	as = jb
	bq = G
	goto ea
ec:
	jm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jm {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jm + 1
ed:
	jn = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	jo = m.Env.PyObject_VectorcallMethod(m, pQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jp {
		goto ac
	}
	ey = jp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		jr = ey
		goto ee
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jq {
		goto ac
	}
	jr = jq
ee:
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = js
	if js != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if jo != 0 {
		O = jo
		goto g
	}
	k = d
	l = c
	n = 0
	o = g
	p = h
	q = i
	r = f
	s = j
	t = 166
	goto a
bV:
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jN + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = c
	jO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = O
	aA = e
	bX = d
	bY = c
	bZ = b
	b0 = w
	b1 = O
	b2 = g
	b3 = h
	b4 = i
	b5 = f
	b6 = j
	b7 = cU
	goto l
}
func Fn8401(m *base.Module) int32 {
	a := m.M
	var G, b, q, d, l, H, I, J, K, L, r, j, N, O, P, Q int32
	var R, S, s, k, T, U, V, W, t, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, u, g, ag, ah, ai, aj, ak, al, am, an, ao, v, h int32
	var ap, aq, ar, as, at, au, av, w, i, aw, ax, ay, az, aA, aB, aC int32
	var x, c, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var y, aR, aS, aT, aU, z, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, A, B, C, o, D, p, E, F, n int32
	var a8, a9 int64
	G = m.G0
	b = G - 112
	m.G0 = b
	q = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		n = q
		goto b
	}
	l = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	r = Fn8410(m, b+44, b+48, J, K, L, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	s = Fn8410(m, b+40, b+48, Q, R, S, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(a9, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	t = Fn8410(m, b+36, b+48, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	u = Fn8410(m, b+32, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	v = Fn8410(m, b+28, b+48, am, an, ao, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	w = Fn8410(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	x = Fn8410(m, b+20, b+48, aA, aB, aC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92]))) = x
	if x == 0 {
		goto a
	}
	c = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	z = Fn8410(m, b+16, b+48, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	A = Fn8410(m, b+12, b+48, a5, a6, a7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = A
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		n = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	o = 0
	if C == o {
		F = o
		goto c
	}
	n = o
b:
	m.G0 = b + 112
	return n
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = F
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		n = q
		goto b
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		n = p
		goto b
	}
	F = p
	goto c
}
func Fn9366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, m4, m5, m6, m7, fx, fy, m8, m9, fz, fA int64
	var na, b, eh, nb, ei, ej, fB, nc, nd, fC, ne, fD, nf, fE, ek, fF int32
	var ng, fG, nh, fH, el, fI, ni, fJ, nj, fK, em, nk, do, nl, nm, nn int32
	var dp, fL, fM, en, fN, no, dq, np, fO, nq, nr, ns, fP, nt, fQ, fR int32
	var bp, al, k, nu, fS, nv, nw, nx, ny, dr, nz, nA, nB, ds, fT, fU int32
	var dt, fV, fW, du, fX, fY, fZ, f0, f1, f2, f3, nC, eo, nD, ci, f4 int32
	var f5, nE, nF, nG, f6, am, nH, f7, nI, f8, nJ, nK, an, f9, ga, nL int32
	var gb, nM, gc, nN, nO, Z, gd, ge, nP, nQ, nR, nS, gf, gg, gh, gi int32
	var gj, gk, nT, dv, nU, ac, gl, gm, nV, nW, nX, gn, ao, nY, gp, nZ int32
	var gq, n0, n1, ap, gr, gs, n2, gt, n3, gu, n4, n5, aK, gv, gw, gx int32
	var n6, ep, n7, cj, gy, gz, n8, n9, oa, gA, aq, ob, gB, oc, gC, od int32
	var oe, ar, gD, gE, gF, of, gG, og, gH, oh, oi, dw, z, gI, gJ, bq int32
	var gK, gL, gM, gN, oj, ok, ol, gO, as, om, gP, on, gQ, oo, op, at int32
	var gR, gS, oq, gT, or, gU, os, ot, ck, gV, gW, gX, gY, gZ, h, g0 int32
	var ou, eq, ov, cl, g1, g2, ow, ox, oy, g3, au, oz, g4, oA, g5, oB int32
	var oC, br, g6, g7, g8, g9, dx, er, oD, oE, oF, ha, hb, oG, oH, aL int32
	var hc, hd, oI, oJ, g, he, hf, hg, aa, oK, oL, oM, ad, hh, hi, oN int32
	var oO, oP, hj, hk, dy, hl, hm, hn, f, oQ, oR, oS, ae, ho, hp, oT int32
	var oU, hq, oV, hr, i, W, hs, ht, oW, oX, oY, hu, oZ, hv, hw, hx int32
	var o0, o1, bs, hy, hz, aG, o2, o3, o4, aH, hA, dz, X, hB, hC, o5 int32
	var o6, o7, af, hD, hE, o8, o9, pa, hF, hG, es, av, hH, hI, pb, et int32
	var hJ, pc, pd, pe, pf, pg, ag, hK, eu, ph, pi, pj, hL, hM, pk, pl int32
	var hN, hO, hP, hQ, hR, aw, T, hS, hT, pm, pn, po, aI, hU, aM, ah int32
	var hV, hW, hX, pp, pq, hY, pr, hZ, bt, bu, h0, ps, pt, h1, pu, pv int32
	var h2, h3, h4, h5, h6, h7, cm, o, p, l, n, dA, d, dB, h8, pw int32
	var ev, px, cn, h9, ia, py, pz, pA, ib, ax, pB, ic, pC, id, pD, pE int32
	var ay, ie, ig, pF, pG, ew, ex, ih, ii, ij, ik, il, im, bv, co, j int32
	var in, io, ip, iq, ey, ir, is, pH, ez, it, pI, pJ, dC, iu, pK, pL int32
	var iv, iw, ix, dD, bw, pM, iy, u, eA, dE, eB, pN, pO, iz, iA, iB int32
	var c, q, A, r, v, s, w, t, pP, pQ, iC, pR, eC, iD, eD, iE int32
	var iF, eE, eF, iG, iH, pS, pT, pU, iI, iJ, iK, iL, pV, pW, cp, pX int32
	var pY, pZ, ai, iM, iN, p0, p1, p2, iO, iP, iQ, dF, iR, iS, e, az int32
	var iT, iU, iV, iW, iX, iY, p3, p4, bx, eG, iZ, i0, i1, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, i2, i3, qd, by, i4, i5, i6, i7, eH, y, i8 int32
	var i9, qe, ja, qf, qg, qh, qi, cq, eI, jb, jc, qj, jd, qk, ql, qm int32
	var qn, qo, je, qp, jf, qq, cr, jg, qr, jh, eJ, bz, ji, jj, jk, jl int32
	var eK, eL, eM, jm, jn, aA, dG, jo, dH, qs, qt, jp, jq, jr, js, jt int32
	var qu, cs, qv, qw, eN, qx, qy, qz, qA, ju, aB, qB, qC, qD, qE, qF int32
	var eO, jv, jw, jx, jy, qG, qH, qI, qJ, jz, jA, jB, jC, jD, jE, dI int32
	var jF, aN, qK, jG, jH, jI, jJ, jK, jL, jM, dJ, qL, dK, jN, qM, qN int32
	var jO, qO, eP, qP, ct, jP, jQ, qQ, qR, qS, jR, aC, qT, jS, qU, jT int32
	var qV, qW, aj, dL, jU, jV, qX, qY, cu, qZ, q0, eQ, eR, jW, jX, jY int32
	var jZ, bA, cv, j0, j1, bB, j2, j3, j4, j5, j6, j7, eS, bC, j8, j9 int32
	var ka, q1, kb, kc, kd, bD, ke, kf, kg, kh, ki, dM, kj, q2, q3, kk int32
	var eT, eU, eV, kl, bE, eW, km, kn, ko, kp, q4, q5, bF, eX, kq, kr int32
	var ks, q6, q7, q8, q9, ra, rb, rc, rd, kt, dN, ku, re, rf, kv, kw int32
	var rg, bG, aD, kx, ky, kz, kA, rh, ri, rj, rk, B, eY, kB, kC, rl int32
	var cw, rm, rn, eZ, ro, rp, rq, aE, rr, rs, rt, ru, rv, e0, kD, kE int32
	var kF, dO, dP, dQ, kG, rw, cx, kH, kI, kJ, dR, kK, rx, ry, e1, e2 int32
	var e3, kL, cy, U, V, e4, e5, Y, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, aO, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, bH, k7 int32
	var ak, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, e6, e7, e8, x, lV, lW, e9, fa, fb, fc, C, lX, lY, lZ int32
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, bI int32
	var aJ, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, mj, mk, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ml, mm, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var mn, mo, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, mp, mq, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, mr, ms, mt, mu, ea, eb, ab int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, mv int32
	var c9, aF, da, ec, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, ed, mW, mX, ee, mY, mZ, ef int32
	var m0, m1, eg, m2, m3, dm, dn int32
	var rz, rA float64
	_, _ = nn, nB
	fw = 0
	na = m.G0
	b = na - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	eh = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb
	m4 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m5
	if l3 == 0 {
		goto ai
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei < 0 {
		goto v
	}
	if ei == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto bM
	default:
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 63036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dr + 106664
	nz = m.G16
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, dr+106044, b)
	a = m.M
k:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ds == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if du == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
y:
	fZ = m.G1
	Fn9168(m, fZ+63031, 279, fZ+3054)
	a = m.M
	dm = 0
	dn = b
l:
	m.G0 = dn + 144
	return dm
ak:
	if db == 0 {
		goto z
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto z
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
z:
	if dc == 0 {
		goto A
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto A
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
A:
	if dd == 0 {
		goto B
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto B
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
B:
	if de == 0 {
		goto C
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto C
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
C:
	if df == 0 {
		goto D
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto D
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
D:
	if dg == 0 {
		goto E
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto E
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
E:
	if dh == 0 {
		goto F
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto F
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
F:
	if di == 0 {
		goto G
	}
	mK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mK {
		goto G
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mL
	if mL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
G:
	if dj == 0 {
		goto H
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mM {
		goto H
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mN
	if mN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
H:
	if dk == 0 {
		goto I
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mO {
		goto I
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mP
	if mP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
I:
	if dl == 0 {
		goto J
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mQ {
		goto J
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mR
	if mR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
J:
	if da == 0 {
		goto K
	}
	mS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mS {
		goto K
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mT
	if mT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
K:
	mU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mU {
		goto al
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mV
	if mV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
al:
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if ed == 0 {
		goto L
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mW {
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mX
	if mX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if ee == 0 {
		goto M
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mY {
		goto M
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mZ
	if mZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
M:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if ef == 0 {
		goto N
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < m0 {
		goto N
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = m1
	if m1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
N:
	eg = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if eg == 0 {
		dm = c9
		dn = aF
		goto l
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < m2 {
		dm = c9
		dn = aF
		goto l
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = m3
	if m3 != 0 {
		dm = c9
		dn = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	dm = c9
	dn = aF
	goto l
a:
	mv = m.G1
	Fn9168(m, mv+63031, G, mv+3054)
	a = m.M
	c9 = 0
	aF = D
	da = E
	ec = F
	db = H
	dc = I
	dd = J
	de = K
	df = L
	dg = N
	dh = O
	di = P
	dj = Q
	dk = R
	dl = S
	goto ak
m:
	ab = 0
	D = b
	E = ea
	F = k
	G = eb
	H = ab
	I = ab
	J = ab
	K = ab
	L = ab
	N = ab
	O = ab
	P = ab
	Q = ab
	R = ab
	S = ab
	goto a
am:
	if f2 == 0 {
		goto bO
	}
	h = k
d:
	g0 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[119])))
	eq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[120])))
	ov = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, ou, eq, ov)
	a = m.M
	if cl == 0 {
		goto bP
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g1 {
		au = cl
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g1 + 1
	au = cl
an:
	oz = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[121])))
	oA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if g5 == 0 {
		goto bQ
	}
	oB = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, au, g4)
	a = m.M
	br = oB
bR:
	if br != 0 {
		goto bS
	}
	e9 = au
	fa = h
	fb = 297
	fc = 0
ao:
	C = 0
	lX = e9
	lY = C
	lZ = C
	l4 = fa
	l5 = fb
	l6 = fc
	l7 = C
	l8 = C
	l9 = C
	ma = C
	mb = C
	mc = C
	md = C
	me = C
	mf = C
	mg = C
	mh = C
	mi = C
bT:
	bI = 0
	aJ = lX
	bJ = lY
	bK = lZ
	bL = l4
	bM = l5
	bN = l6
	bO = l7
	bP = l8
	bQ = l9
	bR = ma
	bS = mb
	bT = mc
	bU = md
	bV = me
	bW = mf
	bX = mg
	bY = mh
	bZ = mi
e:
	mj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mj {
		goto ap
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mk
	if mk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ap:
	fd = bI
	fe = bO
	ff = bJ
	fg = bK
	fh = bL
	fi = bM
	fj = bN
	fk = bP
	fl = bQ
	fm = bR
	fn = bS
	fo = bT
	fp = bU
	fq = bV
	fr = bW
	fs = bX
	ft = bY
	fu = bZ
bU:
	fv = 0
	if fd == fv {
		cz = fe
		cA = fv
		cB = ff
		cC = fg
		cD = fh
		cE = fi
		cF = fj
		cG = fk
		cH = fl
		cI = fm
		cJ = fn
		cK = fo
		cL = fp
		cM = fq
		cN = fr
		cO = fs
		cP = ft
		cQ = fu
		goto O
	}
	aP = fd
	aQ = fe
	aR = fv
	aS = ff
	aT = fg
	aU = fh
	aV = fi
	aW = fj
	aX = fk
	aY = fl
	aZ = fm
	a0 = fn
	a1 = fo
	a2 = fp
	a3 = fq
	a4 = fr
	a5 = fs
	a6 = ft
	a7 = fu
n:
	ml = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ml {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mm
	if mm != 0 {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cz = aQ
	cA = aR
	cB = aS
	cC = aT
	cD = aU
	cE = aV
	cF = aW
	cG = aX
	cH = aY
	cI = aZ
	cJ = a0
	cK = a1
	cL = a2
	cM = a3
	cN = a4
	cO = a5
	cP = a6
	cQ = a7
O:
	if cz == 0 {
		cR = b
		cS = cA
		cT = cB
		cU = cC
		cV = cD
		cW = cE
		cX = cF
		cY = cG
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = cM
		c5 = cN
		c6 = cO
		c7 = cP
		c8 = cQ
		goto P
	}
	dS = cz
	dT = cA
	dU = cB
	dV = cC
	dW = cD
	dX = cE
	dY = cF
	dZ = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	d3 = cK
	d4 = cL
	d5 = cM
	d6 = cN
	d7 = cO
	d8 = cP
	d9 = cQ
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mn {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mo
	if mo != 0 {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	cR = b
	cS = dT
	cT = dU
	cU = dV
	cV = dW
	cW = dX
	cX = dY
	cY = dZ
	cZ = d0
	c0 = d1
	c1 = d2
	c2 = d3
	c3 = d4
	c4 = d5
	c5 = d6
	c6 = d7
	c7 = d8
	c8 = d9
P:
	if cT == 0 {
		a8 = cR
		a9 = cS
		ba = cU
		bb = cV
		bc = cW
		bd = cX
		be = cY
		bf = cZ
		bg = c0
		bh = c1
		bi = c2
		bj = c3
		bk = c4
		bl = c5
		bm = c6
		bn = c7
		bo = c8
		goto Q
	}
	b0 = cR
	b1 = cS
	b2 = cT
	b3 = cU
	b4 = cV
	b5 = cW
	b6 = cX
	b7 = cY
	b8 = cZ
	b9 = c0
	ca = c1
	cb = c2
	cc = c3
	cd = c4
	ce = c5
	cf = c6
	cg = c7
	ch = c8
R:
	mp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mp {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mq
	if mq != 0 {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a8 = b0
	a9 = b1
	ba = b3
	bb = b4
	bc = b5
	bd = b6
	be = b7
	bf = b8
	bg = b9
	bh = ca
	bi = cb
	bj = cc
	bk = cd
	bl = ce
	bm = cf
	bn = cg
	bo = ch
Q:
	if bo == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
S:
	if ba == 0 {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mt {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mu
	if mu != 0 {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = a8
	E = a9
	F = bb
	G = bc
	H = bd
	I = be
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	P = bk
	Q = bl
	R = bm
	S = bn
	goto a
bW:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto am
	}
	ea = f0
	eb = 292
	goto m
T:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fS + 1
bX:
	nv = m.G26
	if k == nv {
		goto aq
	}
	nw = m.G14
	if k == nw {
		goto aq
	}
	nx = m.G5
	if k != nx {
		goto bW
	}
aq:
	ny = m.G26
	f2 = base.B2i32(k == ny)
	goto am
ai:
	if l2 != 1 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	fN = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < fN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = fN + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en
	no = m.G14
	dq = *(*int32)(unsafe.Add(a, uint32(no)))
	if dq < 1073741824 {
		goto bZ
	}
	np = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
ar:
	nr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nr
	ns = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < fP {
		goto b0
	}
	nt = m.G5
	*(*int32)(unsafe.Add(a, uint32(nt))) = fP + 1
b0:
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	fR = m.G14
	bp = fR
	al = fR
	k = fQ
	goto T
v:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dp == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fM
	if fM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto k
aj:
	nc = m.G1
	nd = Fn9319(m, l3, l1+l2<<2, b+112, b+64, l2, ei, nc+63036)
	a = m.M
	if nd < 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fC != 0 {
		ek = fC
		goto b1
	}
	ne = m.G14
	fD = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fD {
		goto b2
	}
	nf = m.G14
	*(*int32)(unsafe.Add(a, uint32(nf))) = fD + 1
b2:
	fE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	ek = fE
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fF != 0 {
		el = fF
		goto b3
	}
	ng = m.G14
	fG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < fG {
		goto b4
	}
	nh = m.G14
	*(*int32)(unsafe.Add(a, uint32(nh))) = fG + 1
b4:
	fH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	el = fH
b3:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fI != 0 {
		em = fI
		goto b5
	}
	ni = m.G5
	fJ = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fJ {
		goto b6
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fJ + 1
b6:
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fK
	em = fK
b5:
	if l2 != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if nk != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + 63036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do + 106664
	nl = m.G16
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, do+106044, b+32)
	a = m.M
	goto v
bM:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fB + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	goto aj
bZ:
	fO = m.G14
	*(*int32)(unsafe.Add(a, uint32(fO))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	if dq == 1073741823 {
		goto ar
	}
	nq = m.G14
	*(*int32)(unsafe.Add(a, uint32(nq))) = dq + 2
	goto ar
as:
	ea = 0
	eb = 293
	goto m
at:
	e9 = lV
	fa = k
	fb = lW
	fc = 0
	goto ao
U:
	x = 0
	aP = e7
	aQ = x
	aR = x
	aS = x
	aT = x
	aU = k
	aV = e8
	aW = x
	aX = x
	aY = x
	aZ = x
	a0 = x
	a1 = x
	a2 = x
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	a7 = x
	goto n
au:
	ea = 0
	eb = 294
	goto m
V:
	lV = e6
	lW = 294
	goto at
av:
	lU = 0
	bI = lD
	aJ = lE
	bJ = lU
	bK = lF
	bL = lG
	bM = lH
	bN = lI
	bO = lU
	bP = lJ
	bQ = lK
	bR = lL
	bS = lM
	bT = lN
	bU = lO
	bV = lP
	bW = lQ
	bX = lR
	bY = lS
	bZ = lT
	goto e
aw:
	lD = ln
	lE = lo
	lF = lp
	lG = lq
	lH = lr
	lI = ls
	lJ = lt
	lK = lu
	lL = lv
	lM = lw
	lN = lx
	lO = ly
	lP = lz
	lQ = lA
	lR = lB
	lS = lC
	lT = 0
	goto av
ax:
	lm = 0
	ln = k8
	lo = k9
	lp = lm
	lq = la
	lr = lb
	ls = lc
	lt = ld
	lu = le
	lv = lf
	lw = lg
	lx = lh
	ly = li
	lz = lj
	lA = lk
	lB = ll
	lC = lm
	goto aw
ay:
	ak = 0
	k8 = k7
	k9 = aK
	la = k
	lb = gD
	lc = ak
	ld = ak
	le = ak
	lf = ak
	lg = ak
	lh = ak
	li = ak
	lj = ak
	lk = ak
	ll = ak
	goto ax
az:
	ea = 0
	eb = 296
	goto m
aA:
	bH = 0
	dS = kV
	dT = bH
	dU = bH
	dV = bH
	dW = kW
	dX = kX
	dY = kY
	dZ = kZ
	d0 = k0
	d1 = k1
	d2 = k2
	d3 = k3
	d4 = k4
	d5 = k5
	d6 = k6
	d7 = bH
	d8 = bH
	d9 = bH
	goto bV
aB:
	aO = 0
	kV = kQ
	kW = kR
	kX = kS
	kY = kT
	kZ = kU
	k0 = aO
	k1 = aO
	k2 = aO
	k3 = aO
	k4 = aO
	k5 = aO
	k6 = aO
	goto aA
aC:
	kQ = kM
	kR = kN
	kS = kO
	kT = kP
	kU = 0
	goto aB
bO:
	f3 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[119])))
	eo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[122])))
	nD = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, nC, eo, nD)
	a = m.M
	if ci == 0 {
		goto b8
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f4 {
		am = ci
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f4 + 1
	am = ci
aD:
	nH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[123])))
	nI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if f8 == 0 {
		goto b9
	}
	nJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, am, f7)
	a = m.M
	an = nJ
ca:
	if an != 0 {
		goto cb
	}
	lV = am
	lW = 293
	goto at
b8:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cc
	}
	nE = m.G20
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, f5, nF)
	a = m.M
	if nG == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f6 = Fn9175(m, eo)
	a = m.M
	if f6 == 0 {
		goto as
	}
	am = f6
	goto aD
b9:
	nK = m.Env.PyObject_GetAttr(m, am, f7)
	a = m.M
	an = nK
	goto ca
cb:
	f9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	nL = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[124])))
	nM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gc == 0 {
		goto cd
	}
	nN = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, an, gb)
	a = m.M
	Z = nN
ce:
	if Z != 0 {
		goto cf
	}
	e7 = an
	e8 = 293
	goto U
cd:
	nO = m.Env.PyObject_GetAttr(m, an, gb)
	a = m.M
	Z = nO
	goto ce
cf:
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto aF
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	nP = m.G26
	if Z == nP {
		goto aG
	}
	nQ = m.G14
	if Z == nQ {
		goto aG
	}
	nR = m.G5
	if Z != nR {
		goto cg
	}
aG:
	nS = m.G26
	gh = base.B2i32(Z == nS)
ch:
	gi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gi {
		goto aH
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gj
	if gj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	gk = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[119])))
	dv = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[122])))
	nU = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dv, nU)
	a = m.M
	if gh == 0 {
		goto ci
	}
	if ac == 0 {
		goto cj
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gl {
		ao = ac
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl + 1
	ao = ac
aI:
	nY = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[123])))
	nZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if gq == 0 {
		goto ck
	}
	n0 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, ao, gp)
	a = m.M
	ap = n0
cl:
	if ap == 0 {
		e6 = ao
		goto V
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gr {
		goto aJ
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gs
	if gs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	n2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[125])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gu == 0 {
		goto cm
	}
	n4 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, ap, gt)
	a = m.M
	aK = n4
cn:
	if aK != 0 {
		goto co
	}
	e7 = ap
	e8 = 294
	goto U
cg:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if gf <= gg {
		gh = gg
		goto ch
	}
	e9 = Z
	fa = k
	fb = 293
	fc = gf
	goto ao
aK:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = gZ
	goto d
ci:
	if ac == 0 {
		goto cp
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		as = ac
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM + 1
	as = ac
aL:
	om = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[123])))
	on = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gQ == 0 {
		goto cq
	}
	oo = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	at = oo
cr:
	if at != 0 {
		goto cs
	}
	kM = as
	kN = k
	kO = 296
	kP = 0
	goto aC
cj:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto ct
	}
	nV = m.G20
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, gm, nW)
	a = m.M
	if nX == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	gn = Fn9175(m, dv)
	a = m.M
	if gn == 0 {
		goto au
	}
	ao = gn
	goto aI
ck:
	n1 = m.Env.PyObject_GetAttr(m, ao, gp)
	a = m.M
	ap = n1
	goto cl
cm:
	n5 = m.Env.PyObject_GetAttr(m, ap, gt)
	a = m.M
	aK = n5
	goto cn
co:
	gv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gv {
		goto aM
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gw
	if gw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	gx = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[119])))
	ep = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[122])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, n6, ep, n7)
	a = m.M
	if cj == 0 {
		goto cu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gy {
		aq = cj
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gy + 1
	aq = cj
aN:
	ob = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[123])))
	oc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if gC == 0 {
		goto cv
	}
	od = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aq, gB)
	a = m.M
	ar = od
cw:
	gD = 294
	if ar == 0 {
		k7 = aq
		goto ay
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gE {
		goto aO
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	of = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[124])))
	og = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gH == 0 {
		goto cx
	}
	oh = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ar, gG)
	a = m.M
	dw = oh
cy:
	if dw != 0 {
		goto cz
	}
	z = 0
	lX = aK
	lY = z
	lZ = z
	l4 = k
	l5 = gD
	l6 = z
	l7 = ar
	l8 = z
	l9 = z
	ma = z
	mb = z
	mc = z
	md = z
	me = z
	mf = z
	mg = z
	mh = z
	mi = z
	goto bT
cu:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cA
	}
	n8 = m.G20
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gz, n9)
	a = m.M
	if oa == 0 {
		e6 = aK
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gA = Fn9175(m, ep)
	a = m.M
	if gA == 0 {
		e6 = aK
		goto V
	}
	aq = gA
	goto aN
cv:
	oe = m.Env.PyObject_GetAttr(m, aq, gB)
	a = m.M
	ar = oe
	goto cw
cx:
	oi = m.Env.PyObject_GetAttr(m, ar, gG)
	a = m.M
	dw = oi
	goto cy
cz:
	gI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gI {
		goto aP
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gJ
	if gJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	bq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bq == 0 {
		k7 = dw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = aK
	gK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gK {
		h = bq
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gL
	if gL == 0 {
		gZ = bq
		goto aK
	}
	h = bq
	goto d
cp:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto cB
	}
	oj = m.G20
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, gN, ok)
	a = m.M
	if ol == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	gO = Fn9175(m, dv)
	a = m.M
	if gO == 0 {
		goto az
	}
	as = gO
	goto aL
cq:
	op = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	at = op
	goto cr
cs:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	oq = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[125])))
	or = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gU == 0 {
		goto cC
	}
	os = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, at, gT)
	a = m.M
	ck = os
cD:
	if ck != 0 {
		goto cE
	}
	e7 = at
	e8 = 296
	goto U
cC:
	ot = m.Env.PyObject_GetAttr(m, at, gT)
	a = m.M
	ck = ot
	goto cD
cE:
	gV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gV {
		goto aR
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gW
	if gW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gX {
		h = ck
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gY
	if gY != 0 {
		h = ck
		goto d
	}
	gZ = ck
	goto aK
W:
	Y = 0
	D = b
	E = Y
	F = h
	G = 297
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = Y
	R = Y
	S = Y
	goto a
bP:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cF
	}
	ow = m.G20
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, g2, ox)
	a = m.M
	if oy == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	g3 = Fn9175(m, eq)
	a = m.M
	if g3 == 0 {
		goto W
	}
	au = g3
	goto an
bQ:
	oC = m.Env.PyObject_GetAttr(m, au, g4)
	a = m.M
	br = oC
	goto bR
bS:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto aS
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	g8 = b + 116
	g9 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[126])))
	er = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[127])))
	if er != oD {
		goto cG
	}
	ha = 24
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(dx+ha)))
	if hb == 0 {
		goto aT
	}
	oG = m.T0[hb].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, g8, -2147483646, 0)
	a = m.M
	aL = oG
cI:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aU:
	if aL == 0 {
		goto W
	}
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[128])))
	g = m.Env.PyUnicode_Join(m, oJ, aL)
	a = m.M
	if g != 0 {
		goto cJ
	}
	kM = aL
	kN = h
	kO = 297
	kP = 0
	goto aC
aT:
	oH = m.Env.PyObject_VectorcallDict(m, dx, g8, int32(-2147483646), int32(0))
	a = m.M
	aL = oH
	goto cI
cG:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(er)+85)))
	if oE&8 == 0 {
		goto aT
	}
	oF = *(*int32)(unsafe.Add(a, uint32(er)+28))
	ha = oF
	goto cH
cJ:
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aV
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	hg = m.Env.PyObject_Size(m, h)
	a = m.M
	if hg == -1 {
		aa = 0
		D = b
		E = aa
		F = h
		G = 298
		H = g
		I = aa
		J = aa
		K = aa
		L = aa
		N = aa
		O = aa
		P = aa
		Q = aa
		R = aa
		S = aa
		goto a
	}
	if hg < 2 {
		goto cK
	}
	oK = m.G5
	if g != oK {
		ad = g
		goto cL
	}
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[129])))
	ad = oM
cL:
	hh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hh + 1
cM:
	hi = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	oP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hj = 2
	hk = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dy = Fn9367(m, b+132, 3, oP+hj, hk<<25>>31+int32(uint32(hk)>>(uint(hj)%32))&7)
	a = m.M
	if dy != 0 {
		goto cN
	}
	kQ = ad
	kR = h
	kS = 298
	kT = g
	kU = 0
	goto aB
f:
	oQ = m.G5
	if g != oQ {
		ae = g
		goto cO
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[129])))
	ae = oS
cO:
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ho + 1
cP:
	hp = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	hq = 3
	oV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	i = Fn9367(m, b+132, hq, oV+hq, hr<<25>>31+int32(uint32(hr)>>2)&7)
	a = m.M
	if i != 0 {
		goto cQ
	}
	W = 0
	b0 = b
	b1 = W
	b2 = ae
	b3 = W
	b4 = h
	b5 = 299
	b6 = g
	b7 = f
	b8 = W
	b9 = W
	ca = W
	cb = W
	cc = W
	cd = W
	ce = W
	cf = W
	cg = W
	ch = W
	goto R
cK:
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hn {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hn + 1
	f = g
	goto f
cN:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		f = dy
		goto f
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		f = dy
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = dy
	goto f
cQ:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aW
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	oW = m.G5
	oX = m.G14
	oY = m.G26
	hu = base.B2i32(al == oY) | (base.B2i32(al == oX) | base.B2i32(al == oW))
	if hu != 1 {
		goto cR
	}
	oZ = m.G26
	hx = base.B2i32(al == oZ)
cS:
	if hx == 0 {
		goto cT
	}
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[133])))
	bs = m.Env.PyUnicode_Concat(m, i, o1)
	a = m.M
	if bs != 0 {
		goto cU
	}
	hy = 0
	hz = 301
cV:
	aG = 0
	D = b
	E = hy
	F = h
	G = hz
	H = g
	I = f
	J = i
	K = aG
	L = aG
	N = aG
	O = aG
	P = aG
	Q = aG
	R = aG
	S = aG
	goto a
X:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d != 0 {
		goto cW
	}
	dB = 0
	D = b
	E = dA
	F = h
	G = 311
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = dB
	Q = dB
	R = dB
	S = dB
	goto a
cT:
	pe = m.G5
	if g != pe {
		ag = g
		goto cX
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[129])))
	ag = pg
cX:
	hK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hK {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hK + 1
cY:
	eu = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	hL = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	hM = 5
	pk = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	aw = Fn9367(m, b+112, hM, pk+pl+hM, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hL<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hL)>>(uint(hQ)%32))&hR))
	a = m.M
	if aw != 0 {
		goto cZ
	}
	T = 0
	aP = ag
	aQ = T
	aR = T
	aS = T
	aT = T
	aU = h
	aV = 306
	aW = g
	aX = f
	aY = i
	aZ = T
	a0 = T
	a1 = T
	a2 = T
	a3 = T
	a4 = T
	a5 = T
	a6 = T
	a7 = T
	goto n
cU:
	o2 = m.G5
	if f != o2 {
		aH = f
		goto c0
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[129])))
	aH = o4
c0:
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = hA + 1
c1:
	dz = m.Env.PyUnicode_Concat(m, bs, aH)
	a = m.M
	if dz != 0 {
		goto c2
	}
	X = 0
	aP = aH
	aQ = X
	aR = X
	aS = X
	aT = X
	aU = h
	aV = 302
	aW = g
	aX = f
	aY = i
	aZ = bs
	a0 = X
	a1 = X
	a2 = X
	a3 = X
	a4 = X
	a5 = X
	a6 = X
	a7 = X
	goto n
cR:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hv <= hw {
		hx = hw
		goto cS
	}
	hy = hv
	hz = 300
	goto cV
c2:
	hB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hB {
		goto aX
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hC
	if hC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	o5 = m.G5
	if f != o5 {
		af = f
		goto c3
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[129])))
	af = o7
c3:
	hD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hD {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hD + 1
c4:
	hE = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	pa = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = 7
	hG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	es = Fn9367(m, b+132, 3, pa+hF, hG<<25>>31+int32(uint32(hG)>>2)&hF)
	a = m.M
	if es == 0 {
		av = 0
		b0 = b
		b1 = av
		b2 = af
		b3 = av
		b4 = h
		b5 = 303
		b6 = g
		b7 = f
		b8 = i
		b9 = bs
		ca = dz
		cb = av
		cc = av
		cd = av
		ce = av
		cf = av
		cg = av
		ch = av
		goto R
	}
	hH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hH {
		goto aY
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hI
	if hI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	pb = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[138])))
	hJ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hJ {
		o = bs
		p = dz
		l = es
		n = et
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hJ + 1
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[138])))
	o = bs
	p = dz
	l = es
	n = pd
	goto X
cZ:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		goto aZ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	if hT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aZ:
	pm = m.G5
	if f != pm {
		aI = f
		goto c5
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[129])))
	aI = po
c5:
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU + 1
c6:
	aM = m.Env.PyUnicode_Concat(m, aw, aI)
	a = m.M
	if aM == 0 {
		ah = 0
		b0 = b
		b1 = ah
		b2 = aI
		b3 = ah
		b4 = h
		b5 = 307
		b6 = g
		b7 = f
		b8 = i
		b9 = aw
		ca = ah
		cb = ah
		cc = ah
		cd = ah
		ce = ah
		cf = ah
		cg = ah
		ch = ah
		goto R
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hV {
		goto a0
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hW
	if hW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a0:
	hX = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	hY = 0
	pr = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bt = Fn9367(m, b+132, 3, pr+5, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
	a = m.M
	if bt == 0 {
		bu = 0
		D = b
		E = hY
		F = h
		G = 308
		H = g
		I = f
		J = i
		K = aw
		L = aM
		N = bu
		O = bu
		P = bu
		Q = bu
		R = bu
		S = bu
		goto a
	}
	h0 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	h1 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	pu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	h3 = 25
	h4 = 31
	h5 = 2
	h6 = 7
	h7 = Fn9367(m, b+96, 4, pu+pv+5, h2<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h2)>>(uint(h5)%32))&h6|(h1<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h1)>>(uint(h5)%32))&h6))
	a = m.M
	if h7 != 0 {
		o = aw
		p = aM
		l = bt
		n = h7
		goto X
	}
	cm = 0
	D = b
	E = hY
	F = h
	G = 309
	H = g
	I = f
	J = i
	K = aw
	L = aM
	N = bt
	O = cm
	P = cm
	Q = cm
	R = cm
	S = cm
	goto a
cW:
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[119])))
	ev = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[120])))
	px = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, pw, ev, px)
	a = m.M
	if cn == 0 {
		goto c7
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h9 {
		ax = cn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h9 + 1
	ax = cn
a1:
	pB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[141])))
	pC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	id = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if id == 0 {
		goto c8
	}
	pD = m.T0[id].(func(*base.Module, int32, int32) int32)(m, ax, ic)
	a = m.M
	ay = pD
c9:
	if ay != 0 {
		goto da
	}
	kV = ax
	kW = h
	kX = 312
	kY = g
	kZ = f
	k0 = i
	k1 = o
	k2 = p
	k3 = l
	k4 = n
	k5 = d
	k6 = 0
	goto aA
Y:
	e5 = 0
	D = b
	E = e4
	F = h
	G = 312
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = e5
	R = e5
	S = e5
	goto a
c7:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto db
	}
	py = m.G20
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, ia, pz)
	a = m.M
	if pA == 0 {
		e4 = dA
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	ib = Fn9175(m, ev)
	a = m.M
	if ib == 0 {
		e4 = dA
		goto Y
	}
	ax = ib
	goto a1
c8:
	pE = m.Env.PyObject_GetAttr(m, ax, ic)
	a = m.M
	ay = pE
	goto c9
da:
	ie = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ie {
		goto a2
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ig
	if ig != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	pF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pG = m.G32
	if pF == pG {
		goto dc
	}
	il = -2147483646
	im = b + 84
	bv = 0
	co = ay
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	j = Fn9161(m, co, im, il)
	a = m.M
	if bv == 0 {
		goto Z
	}
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto Z
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Z:
	ip = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ip {
		goto a3
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iq
	if iq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	ey = 0
	if j == ey {
		e4 = ey
		goto Y
	}
	ir = m.Env.PyObject_Size(m, j)
	a = m.M
	if ir != -1 {
		goto de
	}
	is = 0
	D = b
	E = ey
	F = h
	G = 313
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = is
	S = is
	goto a
dc:
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ih {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = ih + 1
df:
	ii = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ii {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ii + 1
dg:
	ij = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ij {
		goto a4
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ik
	if ik != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	il = 3
	im = b + 80
	bv = ex
	co = ew
	goto dd
de:
	pH = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[142])))
	it = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < it {
		dC = ez
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = it + 1
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[142])))
	dC = pJ
dh:
	iu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pK = m.G11
	if iu == pK {
		goto di
	}
	pL = m.G13
	if iu != pL {
		goto dj
	}
di:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		u = j
		eA = iv
		dE = iv
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iw + 1
	ix = 0
	u = j
	eA = ix
	dE = ix
a5:
	eB = ir + -1
	pN = m.G5
	pO = m.G14
	iz = m.G26
	iA = base.B2i32(bp == iz)
	iB = 0
	q = dC
	r = eA
	s = iB
	t = iB
	c = q
	A = r
	v = s
	w = t
c:
	if dE != 0 {
		goto dk
	}
	pP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pQ = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pP != pQ {
		goto dl
	}
	if iC <= A {
		goto o
	}
	pR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(pR+A<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iD < 1073741824 {
		iF = iD
		eE = eC
		goto a6
	}
	eF = eC
a7:
	e = eF
	az = A + 1
dm:
	if w == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iV + 1
dn:
	if v == 0 {
		goto ab
	}
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iW {
		goto ab
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iX
	if iX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p3 = m.G27
	p4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[143])))
	if iY != p3 {
		goto do
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG&1 == 0 {
		goto dp
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iZ {
		y = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iZ + 1
	y = bx
a8:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto a9
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a9:
	qe = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[135])))
	if e == ja {
		goto ba
	}
	qf = m.G5
	if e == qf {
		goto p
	}
	qg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qh = m.G33
	if qg != qh {
		goto dq
	}
	qi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qi != 1 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = cq & 32
	jb = int32(uint32(cq)>>2) & 7
	if jb == 1 {
		goto dr
	}
	if jb != 2 {
		goto ds
	}
	if eI == 0 {
		goto dt
	}
	if cq&64 != 0 {
		goto du
	}
	jc = 28
dv:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(e+jc))))
	cr = qj
q:
	if cr != 42 {
		goto p
	}
ba:
	eJ = 316
	bz = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bz == 0 {
		cy = eJ
		goto g
	}
	ji = 0
	jj = Fn9368(m, c, bz)
	a = m.M
	if jj < ji {
		dO = ji
		dP = eJ
		dQ = bz
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jk {
		goto bb
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jl
	if jl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bb:
	if jj == 0 {
		goto dw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	if eK < 1073741824 {
		eM = p
		jm = eK
		goto bc
	}
	aA = p
	dG = eK
bd:
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jo <= dH {
		goto be
	}
	if dH <= jo>>1 {
		goto be
	}
	if 1073741823 < dG {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dH + 1
	qs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+dH<<2))) = aA
dy:
	jp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jp {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jq
	if jq != 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	q = y
	r = az
	s = c
	t = e
	c = q
	A = r
	v = s
	w = t
	goto c
dj:
	dD = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if dD == 0 {
		bw = 0
		fd = dC
		fe = bw
		ff = bw
		fg = bw
		fh = h
		fi = 314
		fj = g
		fk = f
		fl = i
		fm = o
		fn = p
		fo = l
		fp = n
		fq = d
		fr = j
		fs = bw
		ft = bw
		fu = bw
		goto bU
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pM)+112))
	if iy != 0 {
		u = dD
		eA = -1
		dE = iy
		goto a5
	}
	k8 = dC
	k9 = dD
	la = h
	lb = 314
	lc = g
	ld = f
	le = i
	lf = o
	lg = p
	lh = l
	li = n
	lj = d
	lk = j
	ll = 0
	goto ax
b:
	ln = y
	lo = u
	lp = U
	lq = h
	lr = V
	ls = g
	lt = f
	lu = i
	lv = o
	lw = p
	lx = l
	ly = n
	lz = d
	lA = j
	lB = c
	lC = e
	goto aw
g:
	U = 0
	V = cy
	goto b
ad:
	kL = 0
	bI = y
	aJ = u
	bJ = e1
	bK = e2
	bL = h
	bM = e3
	bN = g
	bO = kL
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kL
	goto e
dz:
	U = 0
	V = 320
	goto b
bf:
	eH = 0
	bI = c
	aJ = u
	bJ = eH
	bK = i4
	bL = h
	bM = i5
	bN = g
	bO = eH
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = i6
	bY = i7
	bZ = eH
	goto e
o:
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto bg
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bg:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto bh
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iL
	if iL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[128])))
	cp = m.Env.PyUnicode_Join(m, pW, d)
	a = m.M
	if cp != 0 {
		goto dA
	}
	D = b
	E = 0
	F = h
	G = 330
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = v
	S = w
	goto a
dk:
	iG = m.T0[dE].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iG != 0 {
		e = iG
		az = A
		goto dm
	}
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto o
	}
	pS = m.G15
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = Fn9192(m, iH, pT)
	a = m.M
	if pU != 0 {
		goto dB
	}
	i4 = 0
	i5 = 314
	i6 = v
	i7 = w
	goto bf
a6:
	*(*int32)(unsafe.Add(a, uint32(eE))) = iF + 1
	eF = eE
	goto a7
dl:
	if iC <= A {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u+16+A<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iE {
		eF = eD
		goto a7
	}
	iF = iE
	eE = eD
	goto a6
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
dA:
	pX = m.G5
	if cp != pX {
		ai = cp
		goto dC
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[129])))
	ai = pZ
dC:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iM + 1
dD:
	iN = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iO = 7
	iP = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iQ = Fn9367(m, b+132, 3, p2+iO, iP<<25>>31+int32(uint32(iP)>>2)&iO)
	a = m.M
	if iQ == 0 {
		dF = 0
		aP = ai
		aQ = dF
		aR = cp
		aS = dF
		aT = dF
		aU = h
		aV = 331
		aW = g
		aX = f
		aY = i
		aZ = o
		a0 = p
		a1 = l
		a2 = n
		a3 = d
		a4 = j
		a5 = v
		a6 = w
		a7 = dF
		goto n
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto bi
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	c9 = iQ
	aF = b
	da = cp
	ec = h
	db = g
	dc = f
	dd = i
	de = o
	df = p
	dg = l
	dh = n
	di = d
	dj = j
	dk = v
	dl = w
	goto ak
h:
	if by != 0 {
		y = by
		goto a8
	}
	i4 = 0
	i5 = 314
	i6 = c
	i7 = e
	goto bf
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i0 != 0 {
		goto dF
	}
	i3 = i2
dG:
	qd = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	by = qd
	goto h
do:
	qa = m.G25
	if iY != qa {
		goto dH
	}
	rz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qb = m.Env.PyFloat_FromDouble(m, base.F64_add(rz, float64(1)))
	a = m.M
	by = qb
	goto h
dp:
	i0 = eG & 2
	i1 = int32(uint32(eG) >> 3)
	if i1 == 1 {
		goto dE
	}
	if i1 != 2 {
		goto dI
	}
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fx = m6<<30 | m7
	if i0 != 0 {
		goto dJ
	}
	fy = fx
dK:
	p5 = m.Env.PyLong_FromLongLong(m, fy+1)
	a = m.M
	by = p5
	goto h
dI:
	p6 = m.G27
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+48))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.T0[p8].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	by = p9
	goto h
dJ:
	fy = 0 - fx
	goto dK
dH:
	qc = m.Env.PyNumber_Add(m, c, bx)
	a = m.M
	by = qc
	goto h
dF:
	i3 = 0 - i2
	goto dG
bj:
	ry = m.Env.PyList_Append(m, d, l)
	a = m.M
	if ry != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	goto dz
i:
	kH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kH {
		goto bk
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kI
	if kI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	if cx == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kJ <= dR {
		goto bj
	}
	if dR <= kJ>>1 {
		goto bj
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dR + 1
	rx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rx+dR<<2))) = l
	goto ac
dM:
	rw = m.Env.PyUnicode_Equal(m, B, cw)
	a = m.M
	cx = base.B2i32(rw == 0)
	goto i
r:
	kG = 0
	bI = y
	aJ = u
	bJ = kG
	bK = dO
	bL = h
	bM = dP
	bN = g
	bO = dQ
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kG
	goto e
p:
	if iA|(base.B2i32(bp == pO)|base.B2i32(bp == pN)) != 0 {
		jt = iA
		goto bl
	}
	jr = 0
	js = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if jr <= js {
		jt = js
		goto bl
	}
	U = jr
	V = 317
	goto b
dq:
	jg = 0
	qr = m.Env.PyObject_RichCompare(m, e, ja, int32(2))
	a = m.M
	jh = Fn9343(m, qr)
	a = m.M
	if jg <= jh {
		goto dN
	}
	U = jg
	V = 315
	goto b
ds:
	if eI == 0 {
		goto dO
	}
	if cq&64 != 0 {
		goto dP
	}
	je = 28
dQ:
	jf = e + je
dR:
	qq = *(*int32)(unsafe.Add(a, uint32(jf)))
	cr = qq
	goto q
dt:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(qn))))
	cr = qo
	goto q
dr:
	if eI == 0 {
		goto dS
	}
	if cq&64 != 0 {
		goto dT
	}
	jd = 28
dU:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(e+jd))))
	cr = qk
	goto q
du:
	jc = 20
	goto dv
dS:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	cr = qm
	goto q
dT:
	jd = 20
	goto dU
dO:
	qp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jf = qp
	goto dR
dP:
	je = 20
	goto dQ
dN:
	if jh == 0 {
		goto p
	}
	goto ba
bc:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = jn
	aA = eM
	dG = jn
	goto bd
dw:
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eL {
		aA = o
		dG = eL
		goto bd
	}
	eM = o
	jm = eL
	goto bc
be:
	qt = m.Env.PyList_Append(m, d, aA)
	a = m.M
	if qt != -1 {
		goto dy
	}
	e1 = aA
	e2 = 0
	e3 = eJ
	goto ad
bl:
	if jt == 0 {
		goto bm
	}
	qu = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[146])))
	qv = m.G5
	if cs != qv {
		goto dV
	}
	qw = m.G5
	if e != qw {
		goto s
	}
ae:
	kl = 318
	bE = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bE == 0 {
		cy = kl
		goto g
	}
	eW = 0
	km = Fn9368(m, c, bE)
	a = m.M
	if km < eW {
		e1 = bE
		e2 = eW
		e3 = kl
		goto ad
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kn {
		goto bn
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ko
	if ko != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bn:
	if km == 0 {
		goto dW
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q4 = m.G27
	q5 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[143])))
	if kp != q4 {
		goto dX
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eX&1 == 0 {
		goto dY
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kq {
		aD = bF
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = kq + 1
	aD = bF
bo:
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(kx)+56))
	if kz == 0 {
		goto bp
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if kA == 0 {
		goto bp
	}
	rh = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	B = rh
bq:
	eY = 319
	if B == 0 {
		e1 = aD
		e2 = eW
		e3 = eY
		goto ad
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kB {
		goto br
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kC
	if kC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
br:
	rl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[146])))
	rm = m.G5
	if cw != rm {
		goto dZ
	}
	rn = m.G5
	if B != rn {
		goto t
	}
	cx = 0
	goto i
bm:
	qG = m.G26
	if e == qG {
		goto bs
	}
	qH = m.G14
	if e == qH {
		goto bs
	}
	qI = m.G5
	if e != qI {
		goto d0
	}
bs:
	qJ = m.G26
	jB = base.B2i32(e == qJ)
d1:
	if jB == 0 {
		goto u
	}
	if hu != 0 {
		jE = base.B2i32(al == iz)
		goto bt
	}
	jC = 0
	jD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if jC <= jD {
		jE = jD
		goto bt
	}
	U = jC
	V = 325
	goto b
bu:
	if jy != 0 {
		goto ae
	}
	goto bm
s:
	ju = 317
	aB = m.Env.PyObject_RichCompare(m, e, cs, int32(2))
	a = m.M
	if aB == 0 {
		cy = ju
		goto g
	}
	qB = m.G26
	if aB == qB {
		goto bv
	}
	qC = m.G14
	if aB == qC {
		goto bv
	}
	qD = m.G5
	if aB != qD {
		goto d2
	}
bv:
	qE = m.G26
	eO = base.B2i32(aB == qE)
d3:
	jv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	jx = 0
	if eO < jx {
		U = jx
		V = ju
		goto b
	}
	jy = eO
	goto bu
dV:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qx = m.G25
	if eN == qx {
		goto s
	}
	qy = m.G27
	if eN != qy {
		goto d4
	}
	if e == cs {
		goto ae
	}
	goto s
d4:
	qz = m.G33
	if eN != qz {
		goto s
	}
	if e == cs {
		goto ae
	}
	qA = m.Env.PyUnicode_Equal(m, e, cs)
	a = m.M
	jy = base.B2i32(qA != 0)
	goto bu
d2:
	qF = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	eO = qF
	goto d3
d0:
	jz = 0
	jA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jz <= jA {
		jB = jA
		goto d1
	}
	U = jz
	V = 324
	goto b
bx:
	U = 0
	V = 327
	goto b
af:
	lD = y
	lE = u
	lF = eT
	lG = h
	lH = eU
	lI = g
	lJ = f
	lK = i
	lL = o
	lM = p
	lN = l
	lO = n
	lP = d
	lQ = j
	lR = c
	lS = e
	lT = eV
	goto av
by:
	eT = kk
	eU = dL
	eV = 0
	goto af
u:
	kd = 328
	bD = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bD == 0 {
		cy = kd
		goto g
	}
	ke = 0
	kf = Fn9368(m, c, bD)
	a = m.M
	if kf < ke {
		eT = bD
		eU = kd
		eV = ke
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kg {
		goto bz
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kh
	if kh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bz:
	if kf == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ki <= dM {
		goto bA
	}
	if dM <= ki>>1 {
		goto bA
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kj + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dM + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q2+dM<<2))) = f
	goto ac
bt:
	if jE != 0 {
		goto ag
	}
	dI = 0
	jF = 325
	aN = Fn9359(m, e, dI, dI)
	a = m.M
	if aN == dI {
		U = dI
		V = jF
		goto b
	}
	qK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[147])))
	if aN != jG {
		goto d6
	}
	jJ = 0
d7:
	jK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jK {
		goto bB
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jL
	if jL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bB:
	if jJ != 0 {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[148])))
	if jM <= dJ {
		goto bC
	}
	if dJ <= jM>>1 {
		goto bC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jN {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jN + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ + 1
	qM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qM+dJ<<2))) = dK
ag:
	jO = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[119])))
	eP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[149])))
	qP = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qO, eP, qP)
	a = m.M
	if ct == 0 {
		goto d9
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jP {
		aC = ct
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = jP + 1
	aC = ct
bD:
	qT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[150])))
	qU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if jT == 0 {
		goto ea
	}
	qV = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aC, jS)
	a = m.M
	aj = qV
eb:
	dL = 327
	if aj != 0 {
		goto ec
	}
	eT = 0
	eU = dL
	eV = aC
	goto af
d6:
	jH = 0
	jI = m.Env.PyUnicode_Contains(m, jG, aN)
	a = m.M
	if jI < jH {
		dO = jH
		dP = jF
		dQ = aN
		goto r
	}
	jJ = base.B2i32(jI != 1)
	goto d7
bC:
	qN = m.Env.PyList_Append(m, d, dK)
	a = m.M
	if qN != -1 {
		goto ag
	}
	U = 0
	V = 326
	goto b
d9:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto ed
	}
	qQ = m.G20
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.Env.PyErr_GivenExceptionMatches(m, jQ, qR)
	a = m.M
	if qS == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	jR = Fn9175(m, eP)
	a = m.M
	if jR == 0 {
		goto bx
	}
	aC = jR
	goto bD
ea:
	qW = m.Env.PyObject_GetAttr(m, aC, jS)
	a = m.M
	aj = qW
	goto eb
ec:
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jU {
		goto bE
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jV
	if jV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bE:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[135])))
	cu = m.Env.PyUnicode_Concat(m, i, qY)
	a = m.M
	if cu == 0 {
		kk = aj
		goto by
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q0 = m.G32
	if qZ == q0 {
		goto ee
	}
	bA = 0
	cv = aj
	j0 = b + 80 | 4
	j1 = -2147483645
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = Fn9161(m, cv, j0, j1)
	a = m.M
	if bA == 0 {
		goto ah
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j2 {
		goto ah
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j3
	if j3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	j4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j4 {
		goto bF
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = j5
	if j5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bF:
	j6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j6 {
		goto bG
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j7
	if j7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	if bB == 0 {
		cy = dL
		goto g
	}
	eS = 0
	bC = Fn9359(m, bB, eS, eS)
	a = m.M
	if bC != 0 {
		goto eg
	}
	j8 = 0
	bI = y
	aJ = u
	bJ = j8
	bK = j8
	bL = h
	bM = dL
	bN = g
	bO = bB
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = eS
	goto e
ee:
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jW {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jW + 1
eh:
	jX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jX {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jX + 1
ei:
	jY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jY {
		goto bH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jZ
	if jZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	bA = eR
	cv = eQ
	j0 = b + 80
	j1 = 4
	goto ef
eg:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto bI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bI:
	q1 = m.Env.PyList_Extend(m, d, bC)
	a = m.M
	if q1 == -1 {
		kk = bC
		goto by
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto u
bA:
	q3 = m.Env.PyList_Append(m, d, f)
	a = m.M
	if q3 != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 329
	goto b
j:
	if bG != 0 {
		aD = bG
		goto bo
	}
	U = 0
	V = 319
	goto b
ej:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kr != 0 {
		goto ek
	}
	kw = kv
el:
	rg = m.Env.PyLong_FromLong(m, kw+1)
	a = m.M
	bG = rg
	goto j
dW:
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kt <= dN {
		goto bJ
	}
	if dN <= kt>>1 {
		goto bJ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ku {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ku + 1
em:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dN + 1
	re = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(re+dN<<2))) = n
	goto ac
dX:
	rb = m.G25
	if kp != rb {
		goto en
	}
	rA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	rc = m.Env.PyFloat_FromDouble(m, base.F64_add(rA, float64(1)))
	a = m.M
	bG = rc
	goto j
dY:
	kr = eX & 2
	ks = int32(uint32(eX) >> 3)
	if ks == 1 {
		goto ej
	}
	if ks != 2 {
		goto eo
	}
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fz = m8<<30 | m9
	if kr != 0 {
		goto ep
	}
	fA = fz
eq:
	q6 = m.Env.PyLong_FromLongLong(m, fA+1)
	a = m.M
	bG = q6
	goto j
eo:
	q7 = m.G27
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+48))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	bG = ra
	goto j
ep:
	fA = 0 - fz
	goto eq
en:
	rd = m.Env.PyNumber_Add(m, c, bF)
	a = m.M
	bG = rd
	goto j
bJ:
	rf = m.Env.PyList_Append(m, d, n)
	a = m.M
	if rf != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 322
	goto b
ek:
	kw = 0 - kv
	goto el
bp:
	if ky == 0 {
		goto er
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	if ri != 0 {
		rj = Fn9369(m, j, aD)
		a = m.M
		B = rj
		goto bq
	}
er:
	rk = Fn9370(m, j, aD)
	a = m.M
	B = rk
	goto bq
t:
	aE = m.Env.PyObject_RichCompare(m, B, cw, int32(3))
	a = m.M
	if aE != 0 {
		goto es
	}
	dO = 0
	dP = eY
	dQ = B
	goto r
dZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ro = m.G25
	if eZ == ro {
		goto t
	}
	rp = m.G27
	if eZ != rp {
		goto et
	}
	if B != cw {
		goto t
	}
	cx = 0
	goto i
et:
	rq = m.G33
	if eZ != rq {
		goto t
	}
	if B != cw {
		goto dM
	}
	cx = 0
	goto i
es:
	rr = m.G26
	if aE == rr {
		goto bK
	}
	rs = m.G14
	if aE == rs {
		goto bK
	}
	rt = m.G5
	if aE != rt {
		goto eu
	}
bK:
	ru = m.G26
	e0 = base.B2i32(aE == ru)
ev:
	kD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kD {
		goto bL
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kE
	if kE != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bL:
	kF = 0
	if kF <= e0 {
		cx = e0
		goto i
	}
	dO = kF
	dP = eY
	dQ = B
	goto r
eu:
	rv = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	e0 = rv
	goto ev
}
func Fn9406(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, i9, b, ja, ds, jb, jc, jd, dt, du, bs, B, dv, dw, dx, dy int32
	var dz, dA, cc, je, jf, jg, jh, cd, dB, ce, dC, ji, cf, jj, cg, jk int32
	var dD, ch, dE, dF, ci, dG, dH, cj, i, aT, dI, dJ, ck, jl, jm, ak int32
	var bt, R, jn, jo, dK, dL, jp, dM, dN, cl, aU, jq, jr, cm, bu, cn int32
	var co, bv, bw, cp, bx, cq, cr, js, jt, dO, dP, by, ju, bz, dQ, dR int32
	var jv, dS, dT, jw, aV, dU, jx, dV, jy, dW, jz, dX, jA, dY, dZ, d0 int32
	var cs, ct, jB, jC, jD, d1, cu, jE, d2, jF, d3, d4, jG, aW, aX, d5 int32
	var d6, d7, d8, d9, jH, ea, jI, jJ, jK, eb, aY, ec, ed, ee, ef, jL int32
	var jM, eg, jN, bA, jO, eh, jP, jQ, jR, ei, cv, jS, jT, jU, jV, cw int32
	var jW, jX, ej, ek, jY, jZ, el, j0, em, j1, en, j2, eo, cx, j3, ep int32
	var cy, j4, j5, j6, j7, eq, cz, j8, j9, ka, kb, kc, kd, al, am, er int32
	var es, cA, et, ke, kf, kg, eu, ev, kh, ki, an, ao, ew, ex, cB, ey int32
	var kj, kk, kl, ez, eA, km, kn, ap, ko, kp, aq, eB, eC, cC, eD, kq int32
	var kr, ks, eE, eF, ar, f, eG, eH, eI, kt, ku, kv, eJ, eK, cD, C int32
	var cE, eL, kw, kx, ky, eM, kz, kA, kB, cF, eN, kC, kD, kE, eO, eP int32
	var aZ, kF, kG, kH, kI, S, eQ, kJ, cG, eR, kK, kL, kM, eS, eT, a0 int32
	var kN, kO, kP, kQ, T, eU, kR, cH, eV, kS, kT, kU, eW, eX, a1, kV int32
	var kW, kX, kY, U, eY, kZ, cI, eZ, k0, k1, k2, e0, e1, a2, k3, k4 int32
	var k5, k6, V, e2, k7, e3, e4, k8, k9, la, e5, e6, a3, e7, lb, lc int32
	var cJ, as, e8, e9, ld, le, lf, fa, fb, fc, lg, lh, at, fd, fe, li int32
	var lj, lk, ff, fg, fh, ll, lm, au, fi, fj, ln, lo, lp, fk, fl, av int32
	var lq, lr, x, bB, ls, fm, lt, fn, lu, lv, y, fo, fp, lw, lx, D int32
	var ly, fq, lz, fr, lA, lB, W, fs, ft, bC, X, fu, fv, fw, fx, cK int32
	var fy, fz, lC, lD, lE, fA, fB, bD, lF, lG, lH, a4, a5, a6, cL, fC int32
	var fD, fE, a7, aw, a8, a9, Y, lI, lJ, lK, lL, bE, lM, lN, lO, lP int32
	var lQ, lR, ax, fF, fG, lS, lT, lU, fH, fI, lV, lW, ay, fJ, fK, lX int32
	var lY, lZ, fL, fM, bF, l1, l2, l3, l4, l5, l6, az, fN, l7, fO, l8 int32
	var Z, l9, fP, aA, fQ, ma, mb, mc, fR, fS, cM, fT, fU, cN, md, me int32
	var aB, mf, mg, aC, fV, fW, cO, fX, mh, mi, mj, fY, fZ, bG, mk, ml int32
	var mm, ba, bb, bc, E, mn, mo, mp, mq, bH, f0, f1, f2, mr, ms, mt int32
	var aD, f3, mu, cP, mv, aa, mw, mx, my, mz, f4, aE, mA, mB, mC, f5 int32
	var f6, f7, f8, cQ, f9, mD, mE, aF, ga, gb, mF, mG, ab, gc, gd, cR int32
	var ge, mH, mI, mJ, gf, gg, mK, cS, mL, mM, bd, be, bf, F, mN, mO int32
	var mP, mQ, bI, gh, gi, gj, mR, mS, mT, G, ac, bJ, cT, gk, mU, mV int32
	var mW, bg, mX, mY, mZ, m0, H, m1, bh, aG, gl, m2, m3, m4, gm, gn int32
	var m5, m6, u, gp, m7, m8, gq, gr, gs, gt, cU, m9, gu, na, cV, bK int32
	var bL, gv, bM, bi, I, J, nb, nc, gw, nd, cW, gx, cX, gy, gz, cY int32
	var bN, cZ, gA, ne, nf, ng, gB, gC, gD, gE, gF, c0, nh, gG, ni, nj int32
	var gH, gI, aH, c1, gJ, gK, c2, nk, gL, nl, nm, gM, gN, gO, gP, c3 int32
	var nn, gQ, no, np, gR, gS, gT, gU, c4, nq, gV, nr, ns, gW, gX, c5 int32
	var gY, gZ, c6, nt, g0, nu, nv, g1, g2, g3, g4, c7, nw, g5, nx, ny int32
	var g6, c8, aI, g7, g8, nz, nA, nB, g9, ha, bj, c9, hb, hc, hd, nC int32
	var nD, nE, he, hf, bk, nF, nG, z, nH, nI, nJ, bl, hg, nK, nL, bO int32
	var bP, hh, hi, hj, hk, bm, hl, da, hm, K, hn, ho, hp, hq, hr, nM int32
	var L, hs, nN, nO, aJ, nP, ht, hu, hv, hw, hx, hy, bQ, nQ, nR, nS int32
	var hz, hA, bR, bS, bT, s, nT, nU, nV, db, nW, j, hB, dc, nX, hC int32
	var hD, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, bU, n9, dd, bV int32
	var hE, l, oa, ob, k, hF, de, oc, hG, hH, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om, on, bW, oo, df, bX, hI, v, dg, op, oq, or, hJ int32
	var os, ot, hK, hL, hM, hN, hO, aK, hP, hQ, hR, hS, hT, bn, hU, ou int32
	var ov, ow, hV, hW, ox, oy, aL, ad, t, oz, oA, aM, hX, oB, oC, oD int32
	var hY, hZ, n, h0, h1, oE, oF, oG, bo, bY, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, bZ, oH, oI, aN, ib, oJ, oK, aO, ae, ic, id, ie, ig int32
	var ih, oL, N, ii, oM, oN, aP, oO, ij, ik, il, im, in, io, ip, iq int32
	var dh, oP, ir, oQ, oR, is, it, iu, iv, iw, di, oS, ix, oT, oU, iy int32
	var b0, oV, dj, oW, oX, oY, oZ, o0, o1, o2, o3, aQ, aR, b1, b2, b3 int32
	var o, p, q, r, o4, o5, o6, b4, b5, iz, aS, o7, o8, o9, iA, iB int32
	var c, d, e, iC, dk, dl, dm, iD, A, iE, iF, iG, iH, iI, dn, iJ int32
	var iK, pa, pb, pc, do, iL, iM, iN, bp, g, h, dp, af, ag, ah, ai int32
	var aj, b6, iO, iP, O, bq, P, Q, br, b7, iQ, iR, b8, iS, iT, b9 int32
	var iU, iV, ca, iW, iX, iY, iZ, i0, i1, i2, i3, pd, i4, pe, pf, dq int32
	var i5, cb, pg, i6, i7, ph, pi, pj, pk, pl, pm, i8, dr int32
	_, _, _, _, _, _ = ji, kJ, kR, kZ, k7, m1
	w = 0
	i9 = m.G0
	b = i9 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	ja = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[151])))
	if ds == w {
		goto a7
	}
	if ds == l0 {
		dr = w
		goto L
	}
	jb = m.G1
	jc = m.G6
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+105563)
	a = m.M
	dr = -1
L:
	m.G0 = b + 288
	return dr
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt + 1
a8:
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[151]))) = l0
	bs = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[152]))) = bs
	B = 1
	if bs == 0 {
		bp = B
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dv {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dv + 1
a9:
	dw = m.G1
	dx = m.Env.PyImport_AddModuleRef(m, dw+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[153]))) = dx
	if dx == 0 {
		bp = B
		goto g
	}
	dy = m.G1
	dz = m.Env.PyImport_AddModuleRef(m, dy+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[154]))) = dz
	if dz == 0 {
		bp = B
		goto g
	}
	dA = 0
	cc = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[151])))
	jf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[153])))
	jg = m.Env.PyObject_SetAttrString(m, je, cc+87812, jf)
	a = m.M
	if jg < dA {
		g = dA
		h = B
		goto b
	}
	jh = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(jh)))
	if cd&-65536 == 51314688 {
		goto M
	}
	dB = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cd)>>(uint(dB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce + 79772
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce + 57452
	dC = b + 80
	ji = m.Env.PyOS_snprintf(m, dC, int32(200), ce+78831, b+dB)
	a = m.M
	cf = 0
	jj = m.Env.PyErr_WarnEx(m, cf, dC, int32(1))
	a = m.M
	if cf <= jj {
		goto M
	}
	g = cf
	h = 1
b:
	dp = 0
	af = g
	ag = h
	ah = dp
	ai = dp
	aj = dp
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b6 == 0 {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iO {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iP
	if iP != 0 {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	O = af
	bq = ag
	P = ah
	Q = ai
	br = aj
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b7 == 0 {
		goto s
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iQ {
		goto s
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iR
	if iR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == 0 {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iS {
		goto t
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iT
	if iT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b9 == 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iU {
		goto u
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iV
	if iV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ca == 0 {
		goto v
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iW {
		goto v
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX
	if iX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iY {
		goto w
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iZ
	if iZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if P == 0 {
		goto x
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i0 {
		goto x
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i1
	if i1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	if O == 0 {
		goto y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i2 {
		goto y
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i3
	if i3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	pd = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[151])))
	if i4 == 0 {
		goto ba
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[152])))
	if br^1|base.B2i32(pf == 0) != 0 {
		cb = i4
		goto bb
	}
	dq = m.G1
	Fn9418(m, dq+79767, bq, dq+3069)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	if i5 == 0 {
		goto d
	}
	cb = i5
bb:
	pg = m.G1
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[151]))) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i6 {
		goto d
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i7
	if i7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
d:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[151])))
	if pm != 0 {
		goto bc
	}
	i8 = -1
bd:
	dr = i8
	goto L
g:
	g = 0
	h = bp
	goto b
M:
	cg = 0
	jk = m.G1
	dD = m.Env.PyTuple_New(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[155]))) = dD
	if dD == cg {
		g = cg
		h = B
		goto b
	}
	ch = 0
	dE = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, dE+106664, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[156]))) = dF
	if dF == ch {
		g = ch
		h = B
		goto b
	}
	ci = 0
	dG = m.G1
	dH = m.Env.PyUnicode_FromStringAndSize(m, dG+106664, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[157]))) = dH
	if dH == ci {
		g = ci
		h = B
		goto b
	}
	cj = 0
	i = m.Env.PyBytes_FromStringAndSize(m, cj, int32(4783))
	a = m.M
	if i == cj {
		g = cj
		h = B
		goto b
	}
	aT = i + 16
	dI = 0
	dJ = dI
	ck = dI
be:
	jl = m.G1
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl+501648+ck))))
	ak = dJ
	bt = jm | 65280
	R = ck + 1
bf:
	if bt&1 == 0 {
		goto bg
	}
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+501648+R))))
	*(*uint8)(unsafe.Add(a, uint32(aT+ak))) = uint8(jo)
	dK = 1
	bv = ak + dK
	bw = R + dK
bh:
	if 4783 <= uint32(bv) {
		goto bi
	}
	if bt&512 == 0 {
		dJ = bv
		ck = bw
		goto be
	}
	ak = bv
	bt = int32(uint32(bt) >> 1)
	R = bw
	goto bf
bi:
	if bw != 3138 {
		goto bj
	}
	cp = 0
	bx = cp
	cq = cp
	cr = cp
bk:
	js = m.G1
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(js+501232+bx))))
	dO = jt & 4095
	dP = 0
	by = m.Env.PyUnicode_DecodeUTF8(m, aT+cq, dO, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if by == dP {
		bz = by
		goto N
	}
	if uint32(cr) < 14 {
		bz = by
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bz = ju
N:
	if bz != 0 {
		goto bl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	g = 0
	h = 1
	goto b
bg:
	dL = R + 2
	jp = m.G1
	dM = jp + 501648 + R
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	cl = dN & 255
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(dM+1))))
	if dN <= -1 {
		goto bm
	}
	cm = dL
	bu = aU
	cn = cl
P:
	co = bu + 3
	if co == 0 {
		goto bn
	}
	base.MemoryCopy(m, aT+ak, aT+(ak-(cn+bu))+-3, co)
bn:
	bv = co + ak
	bw = cm
	goto bh
bm:
	if !(base.I32_extend8_s(aU) < 0) {
		cm = dL
		bu = aU & 31
		cn = aU<<2&384 + cl
		goto P
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+501648+R+2))))
	cm = R + 3
	bu = jr
	cn = aU<<7&16256 + cl
	goto P
Q:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = 0
	h = iN
	goto b
bj:
	pa = m.G1
	pb = m.G6
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	m.Env.PyErr_SetString(m, pc, pa+77335)
	a = m.M
	do = 1
	iL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iL {
		g = 0
		h = do
		goto b
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iM
	if iM != 0 {
		g = 0
		h = do
		goto b
	}
	iN = do
	goto Q
bo:
	jw = m.G1
	aV = aT + dS
	dU = m.Env.PyBytes_FromStringAndSize(m, aV, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[158]))) = dU
	if dU == 0 {
		goto h
	}
	jx = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, aV+409, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[159]))) = dV
	if dV == 0 {
		goto h
	}
	jy = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, aV+495, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[160]))) = dW
	if dW == 0 {
		goto h
	}
	jz = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, aV+581, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[161]))) = dX
	if dX == 0 {
		goto h
	}
	jA = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, aV+601, int32(195))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[162]))) = dY
	if dY == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	cs = 124
bp:
	ct = 1
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB+986148+cs)))
	jD = m.Env.PyObject_Hash(m, jC)
	a = m.M
	if jD == -1 {
		bp = ct
		goto g
	}
	d1 = cs + 4
	if d1 != 552 {
		cs = d1
		goto bp
	}
	cu = 0
	jE = m.G1
	d2 = m.Env.PyLong_FromLong(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[163]))) = d2
	if d2 == cu {
		g = cu
		h = ct
		goto b
	}
	jF = m.G1
	d3 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[164]))) = d3
	if d3 == 0 {
		bp = ct
		goto g
	}
	d4 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if d4 == 0 {
		goto k
	}
	jG = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, jG+94613, int32(9))
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = m.Env.PyObject_GetItem(m, d4, aW)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d5 {
		goto S
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d6
	if d6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aX == 0 {
		goto k
	}
	d7 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d8 {
		goto T
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d9
	if d9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if d7 == -1 {
		goto k
	}
	jH = m.G1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[165]))) = d7
bq:
	jK = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	eb = 1
	aY = m.Env.PyTuple_Pack(m, eb, b)
	a = m.M
	if aY == 0 {
		goto br
	}
	ec = m.G1
	ed = Fn9407(m, 0, ec+857504, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[166]))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ee {
		eg = ed
		goto bs
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ef
	if ef != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[166])))
	eg = jM
bs:
	if eg != 0 {
		goto bu
	}
br:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		eh = eb
		goto U
	}
bu:
	bA = 0
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == bA {
		goto bv
	}
	A = bA
e:
	iE = A
	iF = 1
bw:
	iG = iE
	iH = iF
	iI = 0
bx:
	af = iG
	ag = iH
	ah = iI
	ai = 0
	aj = 1
	goto r
bl:
	jv = m.G1
	*(*int32)(unsafe.Add(a, uint32(jv+986148+bx+124))) = bz
	dS = cq + dO
	dT = cr + 1
	if dT != 102 {
		bx = bx + 4
		cq = dS
		cr = dT
		goto bk
	}
	goto bo
h:
	dn = 1
	iJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iJ {
		g = 0
		h = dn
		goto b
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iK
	if iK != 0 {
		g = 0
		h = dn
		goto b
	}
	iN = dn
	goto Q
bv:
	jP = m.Env.PyErr_Occurred(m)
	a = m.M
	if jP != 0 {
		A = bA
		goto e
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[167])))
	if jR == 0 {
		goto V
	}
	ei = 0
	cv = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[151])))
	jT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[168])))
	jU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[169])))
	jV = m.Env.PyObject_SetAttr(m, jS, jT, jU)
	a = m.M
	if ei <= jV {
		goto V
	}
	iG = 0
	iH = 1
	iI = ei
	goto bx
U:
	iE = 0
	iF = eh
	goto bw
k:
	ea = 1
	jI = m.G1
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[165]))) = ea
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		eh = ea
		goto U
	}
	goto bq
V:
	cw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cw == 0 {
		A = bA
		goto e
	}
	jW = m.G1
	jX = m.Env.PyDict_GetItemString(m, cw, jW+79772)
	a = m.M
	if jX != 0 {
		goto by
	}
	ej = 0
	ek = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[151])))
	jZ = m.Env.PyDict_SetItemString(m, cw, ek+79772, jY)
	a = m.M
	if jZ < ej {
		A = ej
		goto e
	}
by:
	el = 0
	j0 = Fn9408(m)
	a = m.M
	if j0 < el {
		A = el
		goto e
	}
	em = 0
	j1 = Fn9409(m)
	a = m.M
	if j1 < em {
		A = em
		goto e
	}
	en = 0
	j2 = Fn9410(m)
	a = m.M
	if j2 < en {
		A = en
		goto e
	}
	eo = 0
	cx = 1
	j3 = Fn9411(m)
	a = m.M
	if eo <= j3 {
		goto bz
	}
	c = eo
	d = 1
	e = cx
a:
	iC = 0
	af = c
	ag = d
	ah = iC
	ai = iC
	aj = e
	goto r
z:
	iD = 0
	O = iD
	bq = dl
	P = iD
	Q = dm
	br = 1
	goto j
A:
	dl = dk
	dm = 0
	goto z
bz:
	ep = 0
	cy = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[152])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[170])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	j7 = m.Env.PyDict_SetItem(m, j4, j5, j6)
	a = m.M
	if !(ep <= j7) {
		c = ep
		d = 5
		e = cx
		goto a
	}
	eq = 0
	cz = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[152])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[172])))
	ka = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[173])))
	kb = m.Env.PyDict_SetItem(m, j8, j9, ka)
	a = m.M
	if !(eq <= kb) {
		c = eq
		d = 58
		e = cx
		goto a
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[172])))
	al = Fn9412(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	if al == 0 {
		dk = 64
		goto A
	}
	am = m.Env.PySet_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if am == 0 {
		c = 0
		d = 64
		e = 1
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto W
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	et = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[152])))
	kf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[174])))
	kg = m.Env.PyDict_SetItem(m, ke, kf, am)
	a = m.M
	if !(cA <= kg) {
		dl = 64
		dm = cA
		goto z
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[172])))
	an = Fn9412(m, ki)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		c = 0
		d = 65
		e = 1
		goto a
	}
	ao = m.Env.PySet_New(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao == 0 {
		dk = 65
		goto A
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Y:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	ey = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[152])))
	kk = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[175])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ao)
	a = m.M
	if !(cB <= kl) {
		c = cB
		d = 65
		e = 1
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[172])))
	ap = Fn9412(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if ap == 0 {
		dk = 67
		goto A
	}
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[176])))
	aq = m.Env.PyNumber_Add(m, ap, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq == 0 {
		c = 0
		d = 67
		e = 1
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eB {
		goto aa
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eC
	if eC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	eD = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[152])))
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[177])))
	ks = m.Env.PyDict_SetItem(m, kq, kr, aq)
	a = m.M
	if !(cC <= ks) {
		dl = 67
		dm = cC
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	ar = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	f = 1
	eG = 71
	if ar == 0 {
		iA = eG
		iB = f
		goto ac
	}
	eH = 0
	eI = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[152])))
	ku = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[178])))
	kv = m.Env.PyDict_SetItem(m, kt, ku, ar)
	a = m.M
	if kv < eH {
		c = eH
		d = eG
		e = f
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto ad
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	cD = 0
	C = m.Env.PySet_New(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cE = 79
	if C == cD {
		c = cD
		d = cE
		e = f
		goto a
	}
	eL = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[179])))
	ky = m.Env.PySet_Add(m, C, kx)
	a = m.M
	if ky < eL {
		c = eL
		d = cE
		e = f
		goto a
	}
	eM = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[180])))
	kB = m.Env.PySet_Add(m, C, kA)
	a = m.M
	if kB < eM {
		c = eM
		d = cE
		e = f
		goto a
	}
	cF = 0
	eN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[152])))
	kD = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[181])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, C)
	a = m.M
	if cF <= kE {
		goto bA
	}
	c = cF
	d = 78
	e = f
	goto a
ac:
	c = 0
	d = iA
	e = iB
	goto a
bA:
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	aZ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[182])))
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[183])))
	kH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[152])))
	kI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[184])))
	S = Fn9413(m, aZ+857424, kF, kG, kH, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	eQ = 82
	if S == 0 {
		c = cF
		d = eQ
		e = f
		goto a
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	cG = 0
	eR = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[152])))
	kL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[182])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, S)
	a = m.M
	if kM < cG {
		c = cG
		d = eQ
		e = f
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eS {
		goto af
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	a0 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[185])))
	kO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[183])))
	kP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[152])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[186])))
	T = Fn9413(m, a0+857440, kN, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	eU = 132
	if T == 0 {
		c = cG
		d = eU
		e = f
		goto a
	}
	kR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	cH = 0
	eV = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[152])))
	kT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[185])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, T)
	a = m.M
	if kU < cH {
		c = cH
		d = eU
		e = f
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	a1 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[187])))
	kW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[183])))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	kY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[188])))
	U = Fn9413(m, a1+857456, kV, kW, kX, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	eY = 162
	if U == 0 {
		c = cH
		d = eY
		e = f
		goto a
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	cI = 0
	eZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[152])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[187])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, U)
	a = m.M
	if k2 < cI {
		c = cI
		d = eY
		e = f
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e0 {
		goto ah
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e1
	if e1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	a2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[189])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[183])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[152])))
	k6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[190])))
	V = Fn9413(m, a2+857472, k3, k4, k5, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	e2 = 170
	if V == 0 {
		c = cI
		d = e2
		e = f
		goto a
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e3 = 0
	e4 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[152])))
	k9 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[189])))
	la = m.Env.PyDict_SetItem(m, k8, k9, V)
	a = m.M
	if la < e3 {
		c = e3
		d = e2
		e = f
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e5 {
		goto ai
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9414(m, a3, b+76, b+64, b+60)
	a = m.M
	e7 = 190
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[191])))
	cJ = 0
	as = Fn9415(m, lc, cJ, cJ)
	a = m.M
	if as == cJ {
		cL = e7
		goto B
	}
	e8 = 0
	e9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[152])))
	le = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[191])))
	lf = m.Env.PyDict_SetItem(m, ld, le, as)
	a = m.M
	if lf < e8 {
		a4 = as
		a5 = e7
		a6 = e8
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fa {
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	if fb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	fc = 191
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[189])))
	at = Fn9412(m, lh)
	a = m.M
	if at == 0 {
		cL = fc
		goto B
	}
	fd = 0
	fe = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[152])))
	lj = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[192])))
	lk = m.Env.PyDict_SetItem(m, li, lj, at)
	a = m.M
	if lk < fd {
		a4 = at
		a5 = fc
		a6 = fd
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	fh = 192
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[185])))
	au = Fn9412(m, lm)
	a = m.M
	if au == 0 {
		cL = fh
		goto B
	}
	fi = 0
	fj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[152])))
	lo = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[193])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, au)
	a = m.M
	if lp < fi {
		a4 = au
		a5 = fh
		a6 = fi
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fk {
		goto al
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fl
	if fl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[175])))
	x = Fn9412(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bB = 193
	if x != 0 {
		goto bB
	}
	a4 = av
	a5 = bB
	a6 = 0
l:
	a7 = a4
	aw = a5
	a8 = a6
	a9 = 0
m:
	Y = 0
	Fn9405(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9405(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Fn9405(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9405(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	lI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9405(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	lJ = m.G3
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn9417(m, a3, lK)
	a = m.M
	if lL == Y {
		aS = aw
		goto i
	}
	bE = m.G1
	Fn9418(m, bE+79772, aw, bE+3069)
	a = m.M
	Fn9419(m, a3, b+68, b+52, b+48)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[152])))
	lN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[191])))
	lO = m.G5
	lP = m.Env.PyDict_SetItem(m, lM, lN, lO)
	a = m.M
	if 0 <= lP {
		goto bC
	}
	aS = 196
i:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9420(m, a3, o7, o8, o9)
	a = m.M
	c = 0
	d = aS
	e = f
	goto a
am:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9414(m, az, b+60, b+64, b+76)
	a = m.M
	fN = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l7
	fO = 202
	l8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[191])))
	Z = Fn9415(m, l8, b+80, 1)
	a = m.M
	if Z != 0 {
		goto bD
	}
	fQ = 0
bE:
	ba = fQ
	bb = fO
	bc = 0
n:
	E = 0
	Fn9405(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9405(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	mn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9405(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9405(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn9405(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	mo = m.G3
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = Fn9417(m, az, mp)
	a = m.M
	if mq == E {
		goto bF
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az)+88))
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(az)+88)) = f0
	if bH == f0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
C:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9420(m, az, mr, ms, mt)
	a = m.M
bG:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9414(m, aD, b+76, b+64, b+60)
	a = m.M
	f3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mu
	cP = 210
	mv = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[191])))
	aa = Fn9415(m, mv, b+80, 1)
	a = m.M
	if aa != 0 {
		goto bH
	}
	ga = cP
	gb = 0
bI:
	bd = 0
	be = ga
	bf = gb
o:
	F = 0
	Fn9405(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9405(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9405(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9405(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	Fn9405(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	mO = m.G3
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn9417(m, aD, mP)
	a = m.M
	if mQ == F {
		goto bJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = gh
	if bI == gh {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gi {
		goto D
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gj
	if gj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9420(m, aD, mR, mS, mT)
	a = m.M
bK:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	ac = 1
	bJ = 216
	if G == 0 {
		iA = bJ
		iB = ac
		goto ac
	}
	cT = 0
	gk = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[196])))
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[164])))
	mW = m.Env.PyDict_SetItem(m, G, mU, mV)
	a = m.M
	if mW < cT {
		c = cT
		d = bJ
		e = ac
		goto a
	}
	bg = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[197])))
	mY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[183])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[152])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[198])))
	H = Fn9413(m, bg+857488, mX, mY, mZ, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	if H == 0 {
		c = cT
		d = bJ
		e = ac
		goto a
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = G
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
	if bh == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	gl = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[152])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[197])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, H)
	a = m.M
	if m4 < aG {
		c = aG
		d = bJ
		e = ac
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gm {
		goto an
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gn
	if gn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[172])))
	u = Fn9412(m, m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m7 = m.G11
	if gp == m7 {
		goto bL
	}
	m8 = m.G13
	if gp != m8 {
		goto bM
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	gq = 0
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		bM = gq
		bi = gq
		goto F
	}
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	gt = 0
	cV = gs
	bK = gt
	bL = gt
bN:
	if 1073741823 < cV {
		bM = bK
		bi = bL
		goto F
	}
	gv = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gv
	if gv != 0 {
		bM = bK
		bi = bL
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bM = bK
	bi = bL
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	I = bM
ao:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bi != 0 {
		goto bO
	}
	nb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nc = m.G11
	gw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if nb != nc {
		goto bP
	}
	if gw <= I {
		goto q
	}
	nd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(nd+I<<2)))
	gx = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gx < 1073741824 {
		gz = gx
		cY = cW
		goto ap
	}
	bN = cW
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	bj = bN
	c9 = I + 1
bQ:
	hb = 0
	hc = 1
	hd = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[152])))
	nD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[199])))
	nE = m.Env.PyDict_SetItem(m, nC, nD, bj)
	a = m.M
	if nE < hb {
		b4 = hb
		b5 = hc
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < he {
		goto ar
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hf
	if hf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9414(m, bk, b+60, b+64, b+76)
	a = m.M
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[193])))
	z = Fn9412(m, nG)
	a = m.M
	if z != 0 {
		goto bR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hz = 0
	hA = nH
bS:
	bR = 0
	bS = hz
	bT = hA
G:
	Fn9405(m, bR)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9405(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Fn9405(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9405(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	nT = m.G34
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = Fn9417(m, bk, nU)
	a = m.M
	if nV != 0 {
		goto bT
	}
	b1 = s
	b2 = 268
	b3 = 0
H:
	o = b1
	p = b2
	q = b3
	r = 0
c:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9420(m, bk, o4, o5, o6)
	a = m.M
	af = o
	ag = p
	ah = q
	ai = r
	aj = hc
	goto r
as:
	fE = 0
	a7 = fE
	aw = fC
	a8 = fD
	a9 = fE
	goto m
B:
	fC = cL
	fD = 0
	goto as
bB:
	ls = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[200])))
	lt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if fn == 0 {
		goto bU
	}
	lu = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, x, fm)
	a = m.M
	y = lu
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y != 0 {
		goto bW
	}
	a7 = av
	aw = bB
	a8 = 0
	a9 = x
	goto m
bU:
	lv = m.Env.PyObject_GetAttr(m, x, fm)
	a = m.M
	y = lv
	goto bV
bW:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto at
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[191])))
	D = Fn9412(m, lx)
	a = m.M
	if D == 0 {
		a7 = av
		aw = 194
		a8 = y
		a9 = 0
		goto m
	}
	ly = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[201])))
	lz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fr == 0 {
		goto bX
	}
	lA = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, D, fq)
	a = m.M
	W = lA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if W != 0 {
		goto bZ
	}
	a7 = av
	aw = 194
	a8 = y
	a9 = D
	goto m
bX:
	lB = m.Env.PyObject_GetAttr(m, D, fq)
	a = m.M
	W = lB
	goto bY
bZ:
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fs {
		goto au
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ft
	if ft != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = Fn9416(m, y, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Fn9405(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto aw
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if X == cK {
		fC = bB
		fD = cK
		goto as
	}
	fy = 0
	fz = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[152])))
	lD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[175])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, X)
	a = m.M
	if lE < fy {
		a4 = X
		a5 = bB
		a6 = fy
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fA {
		goto ax
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fB
	if fB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	lF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9405(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9405(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	lH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9405(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto am
bC:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[187])))
	ax = Fn9412(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	fF = 197
	if ax == 0 {
		aS = fF
		goto i
	}
	fG = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[152])))
	lT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[192])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, ax)
	a = m.M
	if lU < 0 {
		aS = fF
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fH {
		goto ay
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fI
	if fI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[182])))
	ay = Fn9412(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	fJ = 198
	if ay == 0 {
		aS = fJ
		goto i
	}
	fK = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[152])))
	lY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[193])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, ay)
	a = m.M
	if lZ < 0 {
		aS = fJ
		goto i
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fL {
		goto az
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fM
	if fM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9405(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9405(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9405(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9420(m, a3, l4, l5, l6)
	a = m.M
	goto am
aA:
	c = 0
	d = iz
	e = 1
	goto a
p:
	c = b4
	d = 264
	e = b5
	goto a
f:
	b1 = aQ
	b2 = aR
	b3 = 0
	goto H
bJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9420(m, aD, o1, o2, o3)
	a = m.M
	iz = be
	goto aA
b0:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[202])))
	ab = m.Env.PyNumber_InPlaceAdd(m, aF, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	if ab == 0 {
		bd = aF
		be = cQ
		bf = f9
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gc {
		goto aB
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gd
	if gd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	ge = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[152])))
	mI = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[177])))
	mJ = m.Env.PyDict_SetItem(m, mH, mI, ab)
	a = m.M
	if cR <= mJ {
		goto b1
	}
	bd = cR
	be = cQ
	bf = ab
	goto o
bH:
	mz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[195])))
	aE = Fn9421(m, aa, f4)
	a = m.M
	if aE != 0 {
		goto b2
	}
	bd = aa
	be = cP
	bf = 0
	goto o
bF:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	my = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9420(m, az, mw, mx, my)
	a = m.M
	iz = bb
	goto aA
b3:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[152])))
	mc = m.Env.PyDict_SetItem(m, mb, fP, aA)
	a = m.M
	if mc < 0 {
		ba = Z
		bb = fO
		bc = aA
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto aC
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aD:
	cN = 203
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[177])))
	aB = Fn9412(m, me)
	a = m.M
	if aB != 0 {
		goto b4
	}
	ba = 0
	bb = cN
	bc = cM
	goto n
bD:
	l9 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[194])))
	aA = Fn9421(m, Z, fP)
	a = m.M
	if aA != 0 {
		goto b3
	}
	fQ = Z
	goto bE
b4:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[203])))
	aC = m.Env.PyNumber_InPlaceAdd(m, aB, mg)
	a = m.M
	if aC == 0 {
		ba = aB
		bb = cN
		bc = cM
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	fX = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[152])))
	mi = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[177])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, aC)
	a = m.M
	if !(cO <= mj) {
		ba = cO
		bb = cN
		bc = aC
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto aF
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	mk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9405(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	ml = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9405(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	mm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9405(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto bG
b2:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[152])))
	mC = m.Env.PyDict_SetItem(m, mB, f4, aE)
	a = m.M
	if mC < 0 {
		bd = aa
		be = cP
		bf = aE
		goto o
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f5 {
		goto aG
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f6
	if f6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	cQ = 211
	f9 = 0
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[177])))
	aF = Fn9412(m, mE)
	a = m.M
	if aF != 0 {
		goto b0
	}
	ga = cQ
	gb = f9
	goto bI
b1:
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto aI
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gg
	if gg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9405(m, mK)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS
	mL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9405(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	mM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9405(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	goto bK
bM:
	cU = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(m9)+112))
	if gu == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	na = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = na
	bK = -1
	bL = gu
	goto bN
q:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto aJ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[172])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[151])))
	nh = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(nh)+76))
	if gG == gD {
		goto b5
	}
	ni = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, c0, gF, 0)
	a = m.M
	gH = ni
b6:
	gI = 0
	aH = 1
	c1 = 296
	if gH < gI {
		c = gI
		d = c1
		e = aH
		goto a
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[199])))
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[151])))
	nk = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(nk)+76))
	if gL == 0 {
		goto b7
	}
	nl = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, c2, gK, 0)
	a = m.M
	gM = nl
b8:
	gN = 0
	if gM < gN {
		c = gN
		d = c1
		e = aH
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[193])))
	c3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[151])))
	nn = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if gQ == 0 {
		goto b9
	}
	no = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, c3, gP, 0)
	a = m.M
	gR = no
ca:
	gS = 0
	if gR < gS {
		c = gS
		d = c1
		e = aH
		goto a
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[187])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[151])))
	nq = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if gV == 0 {
		goto cb
	}
	nr = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c4, gU, 0)
	a = m.M
	gW = nr
cc:
	gX = 0
	c5 = 297
	if gW < gX {
		c = gX
		d = c5
		e = aH
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[189])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[151])))
	nt = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if g0 == 0 {
		goto cd
	}
	nu = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, c6, gZ, 0)
	a = m.M
	g1 = nu
ce:
	g2 = 0
	if g1 < g2 {
		c = g2
		d = c5
		e = aH
		goto a
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[185])))
	c7 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[151])))
	nw = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if g5 == 0 {
		goto cf
	}
	nx = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, c7, g4, 0)
	a = m.M
	g6 = nx
cg:
	c8 = 0
	if g6 < c8 {
		c = c8
		d = c5
		e = aH
		goto a
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if aI == 0 {
		A = c8
		goto e
	}
	g7 = 0
	g8 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[152])))
	nA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[204])))
	nB = m.Env.PyDict_SetItem(m, nz, nA, aI)
	a = m.M
	if nB < g7 {
		A = g7
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g9 {
		goto d
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ha
	if ha != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
bO:
	cZ = m.T0[bi].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ != 0 {
		bj = cZ
		c9 = I
		goto bQ
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto q
	}
	ne = m.G15
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn9422(m, gA, nf)
	a = m.M
	if ng != 0 {
		goto ch
	}
	c = 0
	d = 264
	e = 1
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(cY))) = gz + 1
	bN = cY
	goto aq
bP:
	if gw <= I {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J+I<<2+16)))
	gy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gy {
		bN = cX
		goto aq
	}
	gz = gy
	cY = cX
	goto ap
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b5:
	nj = m.Env.PyObject_SetAttr(m, c0, gF, int32(0))
	a = m.M
	gH = nj
	goto b6
b7:
	nm = m.Env.PyObject_SetAttr(m, c2, gK, int32(0))
	a = m.M
	gM = nm
	goto b8
b9:
	np = m.Env.PyObject_SetAttr(m, c3, gP, int32(0))
	a = m.M
	gR = np
	goto ca
cb:
	ns = m.Env.PyObject_SetAttr(m, c4, gU, int32(0))
	a = m.M
	gW = ns
	goto cc
cd:
	nv = m.Env.PyObject_SetAttr(m, c6, gZ, int32(0))
	a = m.M
	g1 = nv
	goto ce
cf:
	ny = m.Env.PyObject_SetAttr(m, c7, g4, int32(0))
	a = m.M
	g6 = ny
	goto cg
bR:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[199])))
	bl = Fn9412(m, nJ)
	a = m.M
	if bl == 0 {
		hg = 0
		bR = z
		bS = hg
		bT = hg
		goto G
	}
	nK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nL = m.G32
	if nK == nL {
		goto ci
	}
	bm = z
	hl = -2147483647
	da = 0
	hm = b + 44
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	K = Fn9416(m, bm, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	Fn9405(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto aK
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hp {
		goto aL
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hq
	if hq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aL:
	hr = 0
	if K != 0 {
		goto ck
	}
	hz = 0
	hA = hr
	goto bS
ci:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hh + 1
cl:
	hi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hi + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	bm = bP
	hl = 2
	da = bO
	hm = b + 40
	goto cj
ck:
	nM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[152])))
	hs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hs + 1
cn:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[199])))
	aJ = Fn9412(m, nO)
	a = m.M
	if aJ == 0 {
		bR = L
		bS = K
		bT = hr
		goto G
	}
	nP = m.Env.PyObject_SetItem(m, L, aJ, K)
	a = m.M
	if !(0 <= nP) {
		bR = L
		bS = K
		bT = aJ
		goto G
	}
	ht = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ht {
		goto aN
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hu
	if hu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hx {
		goto aP
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hy
	if hy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9405(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9405(m, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	nS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9405(m, nS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	I = c9
	goto ao
bT:
	db = m.G1
	Fn9418(m, db+79772, 268, db+3069)
	a = m.M
	Fn9419(m, bk, b+52, b+56, b+72)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[199])))
	j = Fn9412(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	hB = 276
	if j == 0 {
		aQ = s
		aR = hB
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nX = m.G33
	if dc != nX {
		goto co
	}
	hC = *(*int32)(unsafe.Add(a, uint32(j)))
	if hC <= 1073741823 {
		goto cp
	}
	l = j
I:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[199])))
	k = Fn9412(m, ob)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	hF = 289
	if k != 0 {
		goto cq
	}
	o = s
	p = hF
	q = 0
	r = l
	goto c
aQ:
	if 1073741823 < dd {
		l = bV
		goto I
	}
	hE = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hE
	if hE != 0 {
		l = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = bV
	goto I
co:
	nY = m.G27
	if dc != nY {
		goto cr
	}
	nZ = m.G27
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+44))
	n1 = m.T0[n0].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bU = n1
aR:
	if bU == 0 {
		aQ = s
		aR = hB
		goto f
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(j)))
	dd = n9
	bV = bU
	goto aQ
cp:
	hD = hC + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = hD
	dd = hD
	bV = j
	goto aQ
cr:
	n2 = m.G25
	if dc == n2 {
		n3 = m.G25
		n4 = *(*int32)(unsafe.Add(a, uint32(n3)+44))
		n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bU = n5
		goto aR
	}
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[157])))
	n8 = m.Env.PyObject_Format(m, j, n7)
	a = m.M
	bU = n8
	goto aR
cq:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oc = m.G33
	if de != oc {
		goto cs
	}
	hG = *(*int32)(unsafe.Add(a, uint32(k)))
	if hG <= 1073741823 {
		goto ct
	}
	v = k
J:
	dg = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = or
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	os = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hL = 25
	hM = 31
	hN = 2
	hO = 7
	aK = Fn9423(m, b+80, 5, os+ot+773, hK<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hK)>>(uint(hN)%32))&hO|(hJ<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hJ)>>(uint(hN)%32))&hO))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	hP = 275
	if aK == 0 {
		o = s
		p = hP
		q = v
		r = l
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hQ {
		goto aS
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aS:
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto aT
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	bn = 0
	hU = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[152])))
	ov = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[208])))
	ow = m.Env.PyDict_SetItem(m, ou, ov, aK)
	a = m.M
	if ow < bn {
		aQ = bn
		aR = hP
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hV {
		goto aU
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hW
	if hW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[208])))
	aL = Fn9412(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	ad = 291
	if aL == 0 {
		aQ = bn
		aR = ad
		goto f
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		aQ = bn
		aR = ad
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[209])))
	aM = Fn9416(m, oA, b+44, -2147483648)
	a = m.M
	if aM == 0 {
		b1 = bn
		b2 = ad
		b3 = t
		goto H
	}
	hX = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[210])))
	oD = m.Env.PyDict_SetItem(m, t, oC, aM)
	a = m.M
	if oD < hX {
		o = hX
		p = ad
		q = t
		r = aM
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aV
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto cu
	}
	b1 = 0
	b2 = ad
	b3 = t
	goto H
aW:
	if 1073741823 < df {
		v = bX
		goto J
	}
	hI = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hI
	if hI != 0 {
		v = bX
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = bX
	goto J
cs:
	od = m.G27
	if de != od {
		goto cv
	}
	oe = m.G27
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bW = og
aX:
	if bW != 0 {
		goto cw
	}
	o = s
	p = hF
	q = 0
	r = l
	goto c
ct:
	hH = hG + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = hH
	df = hH
	bX = k
	goto aW
cv:
	oh = m.G25
	if de == oh {
		oi = m.G25
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bW = ok
		goto aX
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[157])))
	on = m.Env.PyObject_Format(m, k, om)
	a = m.M
	bW = on
	goto aX
cw:
	oo = *(*int32)(unsafe.Add(a, uint32(k)))
	df = oo
	bX = bW
	goto aW
cu:
	h0 = 0
	h1 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[152])))
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[211])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, n)
	a = m.M
	if !(h0 <= oG) {
		o = h0
		p = ad
		q = t
		r = n
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo + 1
	if bo == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bY = Fn9424(m, aL, t, n)
	a = m.M
	if bY == 0 {
		o = n
		p = ad
		q = t
		r = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h2 {
		goto aY
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h3
	if h3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h4 {
		goto aZ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h5
	if h5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aZ:
	h6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h6 {
		goto a0
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h7
	if h7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	h8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h8 {
		goto a1
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = h9
	if h9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a1:
	ia = 0
	bZ = 292
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[211])))
	aN = Fn9412(m, oI)
	a = m.M
	if aN == 0 {
		ib = 0
		o = ib
		p = bZ
		q = ib
		r = ia
		goto c
	}
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[199])))
	aO = Fn9412(m, oK)
	a = m.M
	if aO != 0 {
		goto cx
	}
	ic = 0
cy:
	o = ic
	p = bZ
	q = 0
	r = aN
	goto c
cz:
	id = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < id {
		goto a2
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ie
	if ie != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	ig = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ig {
		goto a3
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ih
	if ih != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	oL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[152])))
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ii + 1
cA:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[199])))
	aP = Fn9412(m, oN)
	a = m.M
	if aP == 0 {
		o = N
		p = bZ
		q = ae
		r = ia
		goto c
	}
	oO = m.Env.PyObject_SetItem(m, N, aP, ae)
	a = m.M
	if 0 <= oO {
		goto cB
	}
	o = N
	p = bZ
	q = ae
	r = aP
	goto c
cx:
	ae = Fn9425(m, aN, aO)
	a = m.M
	if ae != 0 {
		goto cz
	}
	ic = aO
	goto cy
cB:
	ij = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ij {
		goto a4
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ik
	if ik != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	il = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < il {
		goto a5
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = im
	if im != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	in = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a6:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[208])))
	dh = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[151])))
	oP = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oP)+76))
	if ir == 0 {
		goto cC
	}
	oQ = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, dh, iq, 0)
	a = m.M
	is = oQ
cD:
	it = 0
	iu = 293
	if is < it {
		aQ = it
		aR = iu
		goto f
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[211])))
	di = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[151])))
	oS = *(*int32)(unsafe.Add(a, uint32(di)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oS)+76))
	if ix == 0 {
		goto cE
	}
	oT = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, di, iw, 0)
	a = m.M
	iy = oT
cF:
	b0 = 0
	if iy < b0 {
		o = b0
		p = iu
		q = b0
		r = b0
		goto c
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9405(m, oV)
	a = m.M
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9405(m, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	oX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9405(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	oY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9420(m, bk, oY, oZ, o0)
	a = m.M
	I = c9
	goto ao
cC:
	oR = m.Env.PyObject_SetAttr(m, dh, iq, int32(0))
	a = m.M
	is = oR
	goto cD
cE:
	oU = m.Env.PyObject_SetAttr(m, di, iw, int32(0))
	a = m.M
	iy = oU
	goto cF
ba:
	ph = m.Env.PyErr_Occurred(m)
	a = m.M
	if ph != 0 {
		goto d
	}
	pi = m.G1
	pj = m.G3
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	m.Env.PyErr_SetString(m, pk, pi+79767)
	a = m.M
	goto d
bc:
	i8 = 0
	goto bd
}
func Fn10666(m *base.Module) int32 {
	a := m.M
	var dz, b, bj, c, aq, dA, dB, dC, dD, dE, bk, e, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, bl, ar, dP, dQ, dR, dS, dT, bm, as, dU int32
	var dV, dW, dX, dY, bn, at, dZ, d0, d1, d2, d3, bo, au, d4, d5, d6 int32
	var d7, d8, bp, av, d9, ea, eb, ec, ed, bq, aw, ee, ef, eg, eh, ei int32
	var br, ax, ej, ek, el, em, en, bs, l, eo, ep, eq, er, es, et, eu int32
	var ev, bt, F, ew, ex, ey, ez, eA, eB, bu, ay, eC, eD, eE, eF, eG int32
	var bv, az, eH, eI, eJ, eK, eL, bw, f, eM, bx, by, bz, eN, eO, eP int32
	var eQ, eR, eS, bA, aA, eT, eU, eV, eW, eX, bB, h, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, bC, aB, e7, e8, e9, fa, fb, bD, aC, fc, fd int32
	var fe, ff, fg, bE, aD, fh, fi, fj, fk, fl, bF, aE, fm, fn, fo, fp int32
	var fq, bG, aF, fr, fs, ft, fu, fv, bH, aG, fw, fx, fy, fz, fA, bI int32
	var aH, fB, fC, fD, fE, fF, bJ, aI, fG, bK, fH, fI, fJ, bL, t, fK int32
	var fL, bM, fM, fN, fO, fP, bN, aJ, fQ, fR, fS, fT, fU, bO, n, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bP, u, f3, f4, f5, f6, f7, f8, f9 int32
	var bQ, aK, ga, gb, gc, gd, ge, bR, aL, gf, gg, gh, gi, gj, bS, aM int32
	var gk, gl, gm, gn, gp, bT, G, gq, gr, gs, gt, gu, gv, bU, H, gw int32
	var gx, gy, gz, gA, gB, bV, o, gC, gD, gE, bW, gF, gG, gH, gI, bX int32
	var aN, gJ, gK, gL, gM, gN, bY, aO, gO, gP, gQ, gR, gS, bZ, I, gT int32
	var gU, gV, gW, gX, gY, b0, J, gZ, g0, g1, g2, g3, g4, b1, v, g5 int32
	var g6, g7, g8, g9, ha, hb, b2, aP, hc, hd, he, hf, hg, b3, aQ, hh int32
	var hi, hj, hk, hl, b4, K, hm, hn, ho, hp, hq, hr, b5, aR, hs, ht int32
	var hu, hv, hw, b6, w, hx, hy, b7, hz, hA, hB, hC, b8, L, hD, hE int32
	var hF, hG, hH, hI, b9, N, hJ, hK, hL, hM, hN, hO, ca, p, hP, hQ int32
	var hR, cb, hS, hT, hU, hV, cc, O, hW, cd, hX, hY, hZ, h0, ce, P int32
	var h1, h2, h3, h4, h5, h6, cf, aS, h7, h8, h9, ia, ib, cg, aT, ic int32
	var id, ie, ig, ih, ch, x, ii, ij, ik, il, im, in, io, ci, aU, ip int32
	var iq, ir, is, it, cj, Q, iu, iv, iw, ix, iy, iz, ck, R, iA, iB int32
	var iC, iD, iE, iF, cl, S, iG, iH, iI, iJ, iK, iL, cm, q, iM, iN int32
	var iO, cn, iP, iQ, iR, iS, co, y, iT, iU, iV, iW, iX, iY, iZ, cp int32
	var aV, i0, i1, i2, i3, i4, cq, T, i5, cr, i6, i7, i8, i9, cs, U int32
	var ja, jb, jc, jd, je, jf, ct, V, jg, jh, ji, jj, jk, jl, cu, W int32
	var jm, jn, jo, jp, jq, jr, cv, aW, js, jt, ju, jv, jw, cw, aX, jx int32
	var jy, jz, jA, jB, cx, aY, jC, jD, jE, jF, jG, cy, aZ, jH, jI, jJ int32
	var jK, jL, cz, r, jM, cA, cB, cC, jN, jO, jP, jQ, cD, X, jR, jS int32
	var jT, jU, jV, jW, cE, i, jX, jY, jZ, j0, cF, j1, j2, j3, j4, cG int32
	var Y, j5, j6, j7, j8, j9, ka, cH, Z, kb, kc, kd, ke, kf, kg, cI int32
	var a0, kh, ki, kj, kk, kl, cJ, aa, km, kn, ko, kp, kq, kr, cK, ab int32
	var ks, kt, ku, kv, kw, kx, cL, a1, ky, kz, kA, kB, kC, cM, z, kD int32
	var kE, kF, kG, kH, kI, kJ, cN, ac, kK, kL, kM, kN, kO, kP, cO, a2 int32
	var kQ, kR, kS, kT, kU, cP, ad, kV, kW, kX, kY, kZ, k0, cQ, a3, k1 int32
	var k2, k3, k4, k5, cR, ae, k6, k7, k8, k9, la, lb, cS, af, lc, ld int32
	var le, lf, lg, lh, cT, ag, li, lj, lk, ll, lm, ln, cU, a4, lo, lp int32
	var lq, lr, ls, cV, j, lt, lu, lv, lw, cW, lx, ly, lz, lA, cX, ah int32
	var lB, lC, lD, lE, lF, lG, cY, a5, lH, lI, lJ, lK, lL, cZ, ai, lM int32
	var lN, lO, lP, lQ, lR, c0, d, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int32
	var l1, l2, c1, s, l3, l4, l5, l6, l7, l8, l9, ma, c2, aj, mb, mc int32
	var md, me, mf, mg, c3, ak, mh, mi, mj, mk, ml, mm, c4, a6, mn, mo int32
	var mp, mq, mr, c5, a7, ms, mt, mu, mv, mw, c6, A, mx, my, mz, mA int32
	var mB, mC, mD, c7, k, mE, mF, mG, mH, c8, mI, mJ, mK, mL, c9, a8 int32
	var mM, mN, mO, mP, mQ, da, al, mR, mS, mT, mU, mV, mW, db, am, mX int32
	var mY, mZ, m0, m1, m2, dc, an, m3, m4, m5, m6, m7, m8, dd, ao, m9 int32
	var na, nb, nc, nd, ne, de, g, nf, ng, nh, ni, nj, nk, nl, nm, nn int32
	var no, df, a9, np, nq, nr, ns, nt, dg, ba, nu, nv, nw, nx, ny, dh int32
	var bb, nz, nA, nB, nC, nD, di, bc, nE, nF, nG, nH, nI, dj, B, nJ int32
	var nK, dk, nL, nM, nN, nO, dl, bd, nP, nQ, nR, nS, nT, dm, be, nU int32
	var nV, nW, nX, nY, dn, C, nZ, n0, n1, n2, n3, n4, n5, do, bf, n6 int32
	var n7, n8, n9, oa, dp, D, ob, oc, od, oe, of, og, oh, dq, ap, oi int32
	var oj, ok, ol, om, on, dr, E, oo, op, ds, oq, or, os, ot, dt, du int32
	var dv, bh, dw, bi, dx, dy, bg int32
	var ou int64
	dz = m.G0
	b = dz - 512
	m.G0 = b
	bj = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bg = bj
		goto b
	}
	aq = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[214])))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[215])))
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	bk = Fn10705(m, b+460, b+464, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217]))) = bk
	if bk == 0 {
		goto a
	}
	e = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	bl = Fn10705(m, b+456, b+464, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[214])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[215])))
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	bm = Fn10705(m, b+452, b+464, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215])))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234])))
	bn = Fn10705(m, b+448, b+464, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[214])))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[215])))
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[237])))
	bo = Fn10705(m, b+444, b+464, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[238]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[214])))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[215])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241])))
	bp = Fn10705(m, b+440, b+464, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[242]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[214])))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[215])))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[245])))
	bq = Fn10705(m, b+436, b+464, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[246]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[214])))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[215])))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[249])))
	br = Fn10705(m, b+432, b+464, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[250]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[214])))
	em = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[253])))
	en = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[254])))
	bs = Fn10705(m, b+428, b+464, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[255]))) = bs
	if bs == 0 {
		goto a
	}
	l = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	bt = Fn10705(m, b+424, b+464, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262]))) = bt
	if bt == 0 {
		goto a
	}
	F = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[265])))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266])))
	bu = Fn10705(m, b+420, b+464, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[267]))) = bu
	if bu == 0 {
		goto a
	}
	ay = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[214])))
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[270])))
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[271])))
	bv = Fn10705(m, b+416, b+464, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[272]))) = bv
	if bv == 0 {
		goto a
	}
	az = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[214])))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[274])))
	bw = Fn10705(m, b+412, b+464, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[275]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eM
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eS
	bA = Fn10705(m, b+408, b+464, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = bA
	if bA == 0 {
		goto a
	}
	aA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[214])))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[277])))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[286])))
	bB = Fn10705(m, b+404, b+464, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[287]))) = bB
	if bB == 0 {
		goto a
	}
	h = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	bC = Fn10705(m, b+400, b+464, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294]))) = bC
	if bC == 0 {
		goto a
	}
	aB = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[214])))
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[279])))
	fb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[297])))
	bD = Fn10705(m, b+396, b+464, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[298]))) = bD
	if bD == 0 {
		goto a
	}
	aC = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[214])))
	ff = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[253])))
	fg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[301])))
	bE = Fn10705(m, b+392, b+464, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[302]))) = bE
	if bE == 0 {
		goto a
	}
	aD = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[214])))
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[215])))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[305])))
	bF = Fn10705(m, b+388, b+464, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[306]))) = bF
	if bF == 0 {
		goto a
	}
	aE = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[214])))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[215])))
	fq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[308])))
	bG = Fn10705(m, b+384, b+464, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[309]))) = bG
	if bG == 0 {
		goto a
	}
	aF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[214])))
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[215])))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[312])))
	bH = Fn10705(m, b+380, b+464, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[313]))) = bH
	if bH == 0 {
		goto a
	}
	aG = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[214])))
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[315])))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[316])))
	bI = Fn10705(m, b+376, b+464, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[317]))) = bI
	if bI == 0 {
		goto a
	}
	aH = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[214])))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[320])))
	fF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[321])))
	bJ = Fn10705(m, b+372, b+464, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[322]))) = bJ
	if bJ == 0 {
		goto a
	}
	aI = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fG
	bK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bK
	fH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[214])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[324])))
	bL = Fn10705(m, b+368, b+464, fI, bK, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[325]))) = bL
	if bL == 0 {
		goto a
	}
	t = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	fM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[328])))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	bN = Fn10705(m, b+364, b+464, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[330]))) = bN
	if bN == 0 {
		goto a
	}
	aJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[214])))
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[333])))
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[334])))
	bO = Fn10705(m, b+360, b+464, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[335]))) = bO
	if bO == 0 {
		goto a
	}
	n = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[339])))
	bP = Fn10705(m, b+356, b+464, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[340]))) = bP
	if bP == 0 {
		goto a
	}
	u = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[344])))
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[345])))
	bQ = Fn10705(m, b+352, b+464, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346]))) = bQ
	if bQ == 0 {
		goto a
	}
	aK = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[214])))
	gd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[341])))
	ge = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[348])))
	bR = Fn10705(m, b+348, b+464, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[349]))) = bR
	if bR == 0 {
		goto a
	}
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[214])))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[351])))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[352])))
	bS = Fn10705(m, b+344, b+464, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[353]))) = bS
	if bS == 0 {
		goto a
	}
	aM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[214])))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[355])))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[356])))
	bT = Fn10705(m, b+340, b+464, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[357]))) = bT
	if bT == 0 {
		goto a
	}
	G = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[214])))
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[360])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[361])))
	bU = Fn10705(m, b+336, b+464, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[362]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	gA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[364])))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[365])))
	bV = Fn10705(m, b+332, b+464, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[366]))) = bV
	if bV == 0 {
		goto a
	}
	o = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gE
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bW
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369])))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	bX = Fn10705(m, b+328, b+464, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371]))) = bX
	if bX == 0 {
		goto a
	}
	aN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[214])))
	gM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[373])))
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[374])))
	bY = Fn10705(m, b+324, b+464, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[375]))) = bY
	if bY == 0 {
		goto a
	}
	aO = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[214])))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[377])))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[378])))
	bZ = Fn10705(m, b+320, b+464, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[379]))) = bZ
	if bZ == 0 {
		goto a
	}
	I = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[214])))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[382])))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[383])))
	b0 = Fn10705(m, b+316, b+464, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[384]))) = b0
	if b0 == 0 {
		goto a
	}
	J = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[386])))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[387])))
	b1 = Fn10705(m, b+312, b+464, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[388]))) = b1
	if b1 == 0 {
		goto a
	}
	v = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	ha = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[390])))
	hb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[391])))
	b2 = Fn10705(m, b+308, b+464, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[392]))) = b2
	if b2 == 0 {
		goto a
	}
	aP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[214])))
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[394])))
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[395])))
	b3 = Fn10705(m, b+304, b+464, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[396]))) = b3
	if b3 == 0 {
		goto a
	}
	aQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[214])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[398])))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[399])))
	b4 = Fn10705(m, b+300, b+464, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[400]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	hq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[402])))
	hr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[403])))
	b5 = Fn10705(m, b+296, b+464, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[404]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[214])))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[394])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[406])))
	b6 = Fn10705(m, b+292, b+464, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[407]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hy
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b7
	hz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[409])))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[410])))
	b8 = Fn10705(m, b+288, b+464, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[411]))) = b8
	if b8 == 0 {
		goto a
	}
	L = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214])))
	hH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[413])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[414])))
	b9 = Fn10705(m, b+284, b+464, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[415]))) = b9
	if b9 == 0 {
		goto a
	}
	N = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[417])))
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[418])))
	ca = Fn10705(m, b+280, b+464, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[419]))) = ca
	if ca == 0 {
		goto a
	}
	p = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hR
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cb
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[421])))
	hV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[422])))
	cc = Fn10705(m, b+276, b+464, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[423]))) = cc
	if cc == 0 {
		goto a
	}
	O = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hW
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cd
	hX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[214])))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[425])))
	h0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[426])))
	ce = Fn10705(m, b+272, b+464, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[427]))) = ce
	if ce == 0 {
		goto a
	}
	P = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[430])))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[431])))
	cf = Fn10705(m, b+268, b+464, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[432]))) = cf
	if cf == 0 {
		goto a
	}
	aS = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[214])))
	ia = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[434])))
	ib = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[435])))
	cg = Fn10705(m, b+264, b+464, h9, ia, ib, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[436]))) = cg
	if cg == 0 {
		goto a
	}
	aT = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[214])))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[438])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[439])))
	ch = Fn10705(m, b+260, b+464, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[440]))) = ch
	if ch == 0 {
		goto a
	}
	x = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[444])))
	ci = Fn10705(m, b+256, b+464, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[445]))) = ci
	if ci == 0 {
		goto a
	}
	aU = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[214])))
	is = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[394])))
	it = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[447])))
	cj = Fn10705(m, b+252, b+464, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[448]))) = cj
	if cj == 0 {
		goto a
	}
	Q = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214])))
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[430])))
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[451])))
	ck = Fn10705(m, b+248, b+464, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[452]))) = ck
	if ck == 0 {
		goto a
	}
	R = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[214])))
	iE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[454])))
	iF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[455])))
	cl = Fn10705(m, b+244, b+464, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[456]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[458])))
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[459])))
	cm = Fn10705(m, b+240, b+464, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[460]))) = cm
	if cm == 0 {
		goto a
	}
	q = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cn
	iP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[464])))
	iS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[465])))
	co = Fn10705(m, b+236, b+464, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[466]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[214])))
	iY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[471])))
	iZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[472])))
	cp = Fn10705(m, b+232, b+464, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[473]))) = cp
	if cp == 0 {
		goto a
	}
	aV = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[214])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[475])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[476])))
	cq = Fn10705(m, b+228, b+464, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[477]))) = cq
	if cq == 0 {
		goto a
	}
	T = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i5
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cr
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[480])))
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[481])))
	cs = Fn10705(m, b+224, b+464, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[482]))) = cs
	if cs == 0 {
		goto a
	}
	U = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[214])))
	je = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[484])))
	jf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[485])))
	ct = Fn10705(m, b+220, b+464, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[486]))) = ct
	if ct == 0 {
		goto a
	}
	V = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[214])))
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[489])))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[490])))
	cu = Fn10705(m, b+216, b+464, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[491]))) = cu
	if cu == 0 {
		goto a
	}
	W = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[214])))
	jq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[493])))
	jr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[494])))
	cv = Fn10705(m, b+212, b+464, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[495]))) = cv
	if cv == 0 {
		goto a
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[214])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[221])))
	jw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[497])))
	cw = Fn10705(m, b+208, b+464, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[498]))) = cw
	if cw == 0 {
		goto a
	}
	aX = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[214])))
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[500])))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[501])))
	cx = Fn10705(m, b+204, b+464, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[502]))) = cx
	if cx == 0 {
		goto a
	}
	aY = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[214])))
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[504])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[505])))
	cy = Fn10705(m, b+200, b+464, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[506]))) = cy
	if cy == 0 {
		goto a
	}
	aZ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[214])))
	jK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[508])))
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[509])))
	cz = Fn10705(m, b+196, b+464, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[510]))) = cz
	if cz == 0 {
		goto a
	}
	r = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jM
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	jN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	jP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[512])))
	jQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[513])))
	cD = Fn10705(m, b+192, b+464, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[514]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[214])))
	jV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[516])))
	jW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[517])))
	cE = Fn10705(m, b+188, b+464, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[518]))) = cE
	if cE == 0 {
		goto a
	}
	i = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j0
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cF
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[522])))
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[523])))
	cG = Fn10705(m, b+184, b+464, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[524]))) = cG
	if cG == 0 {
		goto a
	}
	Y = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[214])))
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[526])))
	ka = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[527])))
	cH = Fn10705(m, b+180, b+464, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[528]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[214])))
	kf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[531])))
	kg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[532])))
	cI = Fn10705(m, b+176, b+464, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[533]))) = cI
	if cI == 0 {
		goto a
	}
	a0 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[214])))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[535])))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[536])))
	cJ = Fn10705(m, b+172, b+464, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[537]))) = cJ
	if cJ == 0 {
		goto a
	}
	aa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[214])))
	kq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[540])))
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[541])))
	cK = Fn10705(m, b+168, b+464, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[542]))) = cK
	if cK == 0 {
		goto a
	}
	ab = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[214])))
	kw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[544])))
	kx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[545])))
	cL = Fn10705(m, b+164, b+464, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[546]))) = cL
	if cL == 0 {
		goto a
	}
	a1 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[214])))
	kB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[548])))
	kC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[549])))
	cM = Fn10705(m, b+160, b+464, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[550]))) = cM
	if cM == 0 {
		goto a
	}
	z = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	kI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[553])))
	kJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[554])))
	cN = Fn10705(m, b+156, b+464, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[555]))) = cN
	if cN == 0 {
		goto a
	}
	ac = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[214])))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[338])))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[557])))
	cO = Fn10705(m, b+152, b+464, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[558]))) = cO
	if cO == 0 {
		goto a
	}
	a2 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[214])))
	kT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[251])))
	kU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[560])))
	cP = Fn10705(m, b+148, b+464, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[561]))) = cP
	if cP == 0 {
		goto a
	}
	ad = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[214])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[563])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[564])))
	cQ = Fn10705(m, b+144, b+464, kY, kZ, k0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[565]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[214])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[568])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[569])))
	cR = Fn10705(m, b+140, b+464, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[570]))) = cR
	if cR == 0 {
		goto a
	}
	ae = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[214])))
	la = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[573])))
	lb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[574])))
	cS = Fn10705(m, b+136, b+464, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[575]))) = cS
	if cS == 0 {
		goto a
	}
	af = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[214])))
	lg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[338])))
	lh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[577])))
	cT = Fn10705(m, b+132, b+464, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[578]))) = cT
	if cT == 0 {
		goto a
	}
	ag = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[214])))
	lm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[580])))
	ln = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[581])))
	cU = Fn10705(m, b+128, b+464, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[582]))) = cU
	if cU == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[214])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[584])))
	ls = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[585])))
	cV = Fn10705(m, b+124, b+464, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[586]))) = cV
	if cV == 0 {
		goto a
	}
	j = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = lw
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cW
	lx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	lz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[590])))
	lA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[591])))
	cX = Fn10705(m, b+120, b+464, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[592]))) = cX
	if cX == 0 {
		goto a
	}
	ah = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214])))
	lF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[594])))
	lG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[595])))
	cY = Fn10705(m, b+116, b+464, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[596]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[214])))
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[598])))
	lL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[599])))
	cZ = Fn10705(m, b+112, b+464, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[600]))) = cZ
	if cZ == 0 {
		goto a
	}
	ai = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[214])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[602])))
	lR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[603])))
	c0 = Fn10705(m, b+108, b+464, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[604]))) = c0
	if c0 == 0 {
		goto a
	}
	d = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lT
	ou = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[605])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ou
	lU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[609])))
	l0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	c1 = Fn10705(m, b+104, b+464, l1, l0, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[611]))) = c1
	if c1 == 0 {
		goto a
	}
	s = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	l9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[594])))
	ma = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[616])))
	c2 = Fn10705(m, b+100, b+464, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[617]))) = c2
	if c2 == 0 {
		goto a
	}
	aj = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[214])))
	mf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[338])))
	mg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[619])))
	c3 = Fn10705(m, b+96, b+464, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[620]))) = c3
	if c3 == 0 {
		goto a
	}
	ak = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[214])))
	ml = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[622])))
	mm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[623])))
	c4 = Fn10705(m, b+92, b+464, mk, ml, mm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[624]))) = c4
	if c4 == 0 {
		goto a
	}
	a6 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[214])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[626])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[627])))
	c5 = Fn10705(m, b+88, b+464, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[628]))) = c5
	if c5 == 0 {
		goto a
	}
	a7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[214])))
	mv = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[630])))
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[631])))
	c6 = Fn10705(m, b+84, b+464, mu, mv, mw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[632]))) = c6
	if c6 == 0 {
		goto a
	}
	A = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	mC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[563])))
	mD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[635])))
	c7 = Fn10705(m, b+80, b+464, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[636]))) = c7
	if c7 == 0 {
		goto a
	}
	k = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = mH
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c8
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	mK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[638])))
	mL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[639])))
	c9 = Fn10705(m, b+76, b+464, mJ, mK, mL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[640]))) = c9
	if c9 == 0 {
		goto a
	}
	a8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[214])))
	mP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[642])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[643])))
	da = Fn10705(m, b+72, b+464, mO, mP, mQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[644]))) = da
	if da == 0 {
		goto a
	}
	al = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[214])))
	mV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[338])))
	mW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[646])))
	db = Fn10705(m, b+68, b+464, mU, mV, mW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[647]))) = db
	if db == 0 {
		goto a
	}
	am = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[648])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[214])))
	m1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[430])))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[649])))
	dc = Fn10705(m, b+64, b+464, m0, m1, m2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[650]))) = dc
	if dc == 0 {
		goto a
	}
	an = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[214])))
	m7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[454])))
	m8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[652])))
	dd = Fn10705(m, b+60, b+464, m6, m7, m8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[653]))) = dd
	if dd == 0 {
		goto a
	}
	ao = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[214])))
	nd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[500])))
	ne = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[656])))
	de = Fn10705(m, b+56, b+464, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[657]))) = de
	if de == 0 {
		goto a
	}
	g = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	nn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[661])))
	no = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[662])))
	df = Fn10705(m, b+52, b+464, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[663]))) = df
	if df == 0 {
		goto a
	}
	a9 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[214])))
	ns = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[666])))
	nt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[667])))
	dg = Fn10705(m, b+48, b+464, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[668]))) = dg
	if dg == 0 {
		goto a
	}
	ba = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[214])))
	nx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[670])))
	ny = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[671])))
	dh = Fn10705(m, b+44, b+464, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[672]))) = dh
	if dh == 0 {
		goto a
	}
	bb = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[214])))
	nC = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[484])))
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[674])))
	di = Fn10705(m, b+40, b+464, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[675]))) = di
	if di == 0 {
		goto a
	}
	bc = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[214])))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[504])))
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[677])))
	dj = Fn10705(m, b+36, b+464, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[678]))) = dj
	if dj == 0 {
		goto a
	}
	B = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = nK
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dk
	nL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	nN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[508])))
	nO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[681])))
	dl = Fn10705(m, b+32, b+464, nM, nN, nO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[682]))) = dl
	if dl == 0 {
		goto a
	}
	bd = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[214])))
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[512])))
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[684])))
	dm = Fn10705(m, b+28, b+464, nR, nS, nT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[685]))) = dm
	if dm == 0 {
		goto a
	}
	be = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[214])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[531])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[687])))
	dn = Fn10705(m, b+24, b+464, nW, nX, nY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[688]))) = dn
	if dn == 0 {
		goto a
	}
	C = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[214])))
	n4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[692])))
	n5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[693])))
	do = Fn10705(m, b+20, b+464, n3, n4, n5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[694]))) = do
	if do == 0 {
		goto a
	}
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[214])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[696])))
	oa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[697])))
	dp = Fn10705(m, b+16, b+464, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[698]))) = dp
	if dp == 0 {
		goto a
	}
	D = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[699])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[700])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[214])))
	og = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[701])))
	oh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[702])))
	dq = Fn10705(m, b+12, b+464, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[703]))) = dq
	if dq == 0 {
		goto a
	}
	ap = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[214])))
	om = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[706])))
	on = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[707])))
	dr = Fn10705(m, b+8, b+464, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[708]))) = dr
	if dr == 0 {
		goto a
	}
	E = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = op
	ds = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ds
	oq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[710])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[214])))
	os = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[711])))
	ot = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[712])))
	dt = Fn10705(m, b+4, b+464, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[713]))) = dt
	if dt == 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		bg = 0
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	bh = 0
	if dv == bh {
		dy = bh
		goto c
	}
	bg = bh
b:
	m.G0 = b + 512
	return bg
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bg = dy
	goto b
a:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		bg = bj
		goto b
	}
	bi = -1
	dx = dw + bi
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		bg = bi
		goto b
	}
	dy = bi
	goto c
}
