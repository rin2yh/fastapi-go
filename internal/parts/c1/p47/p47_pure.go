//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p46"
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
	Fn780(m, ku+51760, aJ, ku+2244)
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
	ke = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kd + ke
	ob = m.G34
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, kd+56102, b+240)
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
	k6 = m.Env.PyErr_Format(m, k5, k3+107363, b+208)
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
	eJ = 29282
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eI + eJ
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, eI+56102, b+224)
	a = m.M
	aU = j
	aV = ct
	aW = V
	goto h
co:
	eJ = 107899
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
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = fl + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = lD
		lE = m.G16
		lF = *(*int32)(unsafe.Add(a, uint32(lE)))
		lG = m.Env.PyErr_Format(m, lF, fl+29047, b+192)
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
	jZ = 29282
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jY + jZ
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, jY+56102, b+128)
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
	gs = 29282
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gr + gs
	mc = m.G34
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, gr+56102, b+176)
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
	l6 = m.Env.PyErr_Format(m, l5, l3+107363, b+144)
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
	gd = 29282
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc + gd
	l7 = m.G34
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, gc+56102, b+160)
	a = m.M
	cP = cO
	goto G
dv:
	gd = 107899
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
	gs = 107899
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
	hh = 29282
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hg + hh
	mA = m.G34
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, hg+56102, b+80)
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
	mu = m.Env.PyErr_Format(m, mt, mr+107363, b+48)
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
	g4 = 29282
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3 + g4
	mv = m.G34
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, g3+56102, b+64)
	a = m.M
	f = c
	g = cX
	h = d
	i = ab
	goto a
dI:
	g4 = 107899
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
	hh = 107899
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
	Fn780(m, bX+51760, 1356, bX+2244)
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
	nh = m.Env.PyErr_Format(m, ng, ne+107363, b+96)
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
	ir = 29282
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iq + ir
	ni = m.G34
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, iq+56102, b+112)
	a = m.M
	b0 = dl
	goto q
ei:
	ir = 107899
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
	jC = 29282
es:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB + jC
	nZ = m.G34
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_Format(m, n0, jB+56102, b+32)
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
	nT = m.Env.PyErr_Format(m, nS, nQ+107363, b)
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
	jp = 29282
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo + jp
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, jo+56102, b+16)
	a = m.M
	t = dw
	u = af
	goto b
ew:
	jp = 107899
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
	jC = 107899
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
	jZ = 107899
	goto c4
b0:
	ke = 107899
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp + 7013
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp + 29282
	lk = m.G16
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, cp+107279, b+48)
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
	Fn1659(m, le+6992, 132, le+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dm + 7013
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dm + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm + 29282
	p2 = m.G16
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dm+107279, b+80)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(e7+926340+e8<<2)+1004))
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
	Fn1659(m, kA+6992, eL, kA+2352)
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
	lo = Fn1705(m, l3, eP, b+112, dB, b+144, l2, co, ln+7013, dB)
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
	lj = Fn1705(m, l3, eP, b+112, dw, b+144, l2, co, li+7013, dw)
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
	Fn1659(m, kT+6992, ck, kT+2352)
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
	Fn1659(m, kC+6992, t, kC+2352)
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
	Fn1659(m, jZ+6992, c6, jZ+2352)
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
	Fn1659(m, jM+6992, aZ, jM+2352)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jJ + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pY
	pZ = m.G16
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_Format(m, p0, jJ+29047, b+32)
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
	f = Fn1655(m, ba+731140, lZ, w, l4, l5, l6)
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
	g = Fn1655(m, bb+731156, l7, fM, l8, l9, ma)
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
	mj = m.Env.PyErr_Format(m, mi, mg+78280, b)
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
	nW = m.Env.PyErr_Format(m, nV, nT+72199, b+16)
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
	pc = m.Env.Py_EnterRecursiveCall(m, pb+14230)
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
	m.Env.PyErr_SetString(m, pg, pe+53532)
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
func Fn1894(m *base.Module, l0 int32) int32 {
	a := m.M
	var ip, d, iq, cs, ir, is, it, ct, cu, bu, bQ, cv, cw, cx, cy, cz int32
	var cA, bR, iu, iv, iw, ix, bS, cB, bT, cC, iy, cD, bU, iz, cE, iA int32
	var cF, cG, cH, cI, cJ, cK, cL, bV, w, aT, cM, cN, bW, iB, iC, an int32
	var bv, ae, iD, iE, cO, cP, iF, cQ, cR, bX, aU, iG, iH, bY, bw, bZ int32
	var b0, bx, by, b1, b2, bz, b3, iI, iJ, cS, cT, bA, iK, bB, cU, cV int32
	var iL, cW, cX, b4, bC, cY, iM, cZ, c0, b5, b6, c1, c2, c3, c4, c5 int32
	var b7, c6, iN, iO, iP, c7, bD, iQ, c8, c9, iR, da, db, iS, aV, aW int32
	var dc, dd, de, df, dg, iT, dh, iU, iV, iW, iX, di, aX, dj, dk, dl int32
	var dm, iY, iZ, dn, i0, i1, b8, i2, do, i3, i4, i5, b9, i6, i7, i8 int32
	var i9, ca, ja, jb, dp, jc, jd, je, jf, jg, jh, ji, jj, dq, jk, jl int32
	var ao, ap, dr, ds, jm, jn, jo, dt, du, bE, jp, jq, aq, dv, jr, js int32
	var jt, dw, dx, dy, ju, jv, af, dz, jw, dA, ar, dB, jx, jy, jz, dC int32
	var dD, dE, dF, dG, jA, jB, ag, dH, jC, dI, as, dJ, jD, jE, jF, dK int32
	var dL, dM, dN, dO, jG, jH, ah, dP, jI, dQ, at, dR, jJ, jK, jL, dS int32
	var dT, dU, dV, dW, jM, jN, ai, dX, jO, dY, au, dZ, jP, jQ, jR, d0 int32
	var d1, d2, d3, jS, jT, E, jU, d4, jV, d5, jW, jX, av, d6, d7, d8 int32
	var jY, jZ, aw, d9, ea, eb, ec, j0, j1, j2, ed, ee, j3, j4, F, j5 int32
	var ef, j6, eg, j7, j8, ax, eh, ei, j9, ka, ay, ej, ek, el, em, kb int32
	var kc, kd, en, eo, ke, kf, G, kg, ep, kh, eq, ki, kj, az, er, es int32
	var kk, kl, aA, et, eu, ev, ew, km, kn, ko, ex, ey, kp, kq, H, kr int32
	var ez, ks, eA, kt, ku, aB, eB, eC, eD, kv, kw, aC, eE, eF, eG, eH int32
	var kx, ky, kz, eI, eJ, kA, kB, I, kC, eK, kD, eL, kE, kF, aD, eM int32
	var eN, kG, kH, aE, eO, eP, eQ, eR, kI, kJ, kK, eS, eT, cb, kL, kM int32
	var kN, kO, cc, kP, kQ, kR, kS, kT, kU, J, kV, eU, kW, eV, kX, kY int32
	var aF, eW, eX, kZ, k0, aG, eY, eZ, e0, e1, k1, k2, k3, e2, e3, k4 int32
	var k5, aH, bF, e4, k6, k7, k8, e5, e6, k9, la, g, aY, h, cd, e7 int32
	var lb, lc, b, ld, e8, e9, le, lf, fa, aZ, lg, lh, li, lj, K, lk int32
	var ll, lm, ln, fb, lo, lp, fc, fd, fe, ff, fg, a0, lq, lr, ls, lt int32
	var L, lu, lv, lw, lx, fh, ly, lz, fi, fj, fk, fl, fm, a1, lA, lB int32
	var lC, lD, N, lE, lF, lG, lH, fn, lI, lJ, fo, fp, fq, fr, fs, a2 int32
	var lK, lL, lM, lN, O, lO, lP, lQ, lR, ft, lS, lT, fu, fv, fw, fx int32
	var fy, a3, lU, lV, lW, lX, P, lY, lZ, l1, l2, fz, l3, l4, fA, fB int32
	var fC, fD, fE, a4, l5, l6, l7, l8, Q, l9, ma, mb, mc, fF, md, me int32
	var fG, fH, fI, fJ, fK, a5, mf, mg, mh, mi, R, mj, mk, ml, mm, fL int32
	var mn, mo, fM, fN, fO, fP, fQ, a6, mp, mq, mr, ms, S, mt, mu, mv int32
	var mw, fR, mx, my, fS, fT, fU, fV, fW, a7, mz, mA, mB, mC, T, mD int32
	var mE, mF, mG, fX, mH, mI, fY, fZ, f0, f1, f2, a8, mJ, mK, mL, mM int32
	var U, mN, mO, mP, mQ, f3, mR, mS, f4, f5, f6, f7, mT, mU, aj, mV int32
	var f8, f9, mW, mX, mY, ga, gb, gc, gd, ge, gf, gg, gh, gi, bG, mZ int32
	var gj, m0, m1, c, gk, a9, m2, gl, m3, m4, m5, y, m6, bH, m7, m8 int32
	var gm, m9, na, gn, nb, nc, nd, ne, nf, gp, ng, nh, gq, gr, gs, gt int32
	var gu, ce, ba, ni, nj, nk, nl, V, nm, nn, no, np, gv, nq, nr, gw int32
	var gx, gy, gz, gA, cf, bb, ns, nt, nu, nv, W, nw, nx, ny, nz, gB int32
	var nA, nB, gC, gD, gE, gF, gG, cg, bc, nC, nD, nE, nF, X, nG, nH int32
	var nI, nJ, gH, nK, nL, gI, gJ, gK, gL, gM, ch, bd, nM, nN, nO, nP int32
	var Y, nQ, nR, nS, nT, gN, nU, nV, gO, gP, gQ, gR, gS, ci, be, nW int32
	var nX, nY, nZ, Z, n0, n1, n2, n3, gT, n4, n5, gU, gV, gW, gX, gY int32
	var cj, bf, n6, n7, n8, n9, aa, oa, ob, oc, od, gZ, oe, of, g0, g1 int32
	var g2, g3, g4, ck, bg, og, oh, oi, oj, ab, ok, ol, om, on, g5, oo int32
	var op, g6, g7, g8, g9, ha, cl, bh, oq, or, os, ot, ac, ou, ov, ow int32
	var ox, hb, oy, oz, hc, hd, he, hf, hg, oA, oB, hh, oC, ak, oD, hi int32
	var hj, oE, oF, oG, hk, hl, hm, hn, oH, oI, aI, ho, hp, t, hq, hr int32
	var hs, ht, u, hu, hv, x, bi, cm, hw, oJ, oK, v, hx, oL, oM, hy int32
	var hz, hA, C, hB, bj, oN, oO, oP, oQ, D, oR, oS, oT, oU, oV, hC int32
	var oW, oX, hD, hE, hF, oY, oZ, ad, o0, hG, hH, hI, hJ, o1, o2, o3 int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, aJ, hS, hT, o4, o5, o6, hU, hV int32
	var cn, hW, hX, hY, hZ, h0, h1, bI, bJ, h2, z, A, B, j, k, l int32
	var n, aK, aL, aM, aN, aO, o, i, p, q, r, s, h3, h4, bK, bL int32
	var bM, bN, bO, h5, h6, bk, bl, bm, bn, aP, aQ, aR, aS, h7, h8, bo int32
	var bp, bq, br, bs, bt, h9, ia, al, am, ib, ic, id, o7, o8, o9, co int32
	var cp, ie, ig, ih, ii, ij, e, f, pa, ik, pb, pc, cq, il, bP, pd int32
	var im, in, pe, pf, pg, ph, pi, pj, io, cr int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iy, lk, lu, lE, lO, lY, l9, mj, mt, mD, mN, mV, m6, nm, nw, nG
	_, _, _, _, _, _, _, _, _ = nQ, n0, oa, ok, ou, oD, oR, oS, o0
	ip = m.G0
	d = ip - 256
	m.G0 = d
	iq = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[55])))
	if cs == 0 {
		goto aQ
	}
	if cs != l0 {
		goto aR
	}
	cr = 0
o:
	m.G0 = d + 256
	return cr
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct + 1
aS:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[55]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[56]))) = bu
	bQ = 0
	if bu != 0 {
		goto aT
	}
	e = bQ
	f = 1
a:
	pa = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[55])))
	if ik == 0 {
		goto aU
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[56])))
	if e^1|base.B2i32(pc == 0) != 0 {
		bP = ik
		goto aV
	}
	cq = m.G1
	Fn1914(m, cq+41378, f, cq+2217)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[55])))
	if il == 0 {
		goto f
	}
	bP = il
aV:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[55]))) = 0
	im = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < im {
		goto f
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = in
	if in != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
f:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[55])))
	if pj != 0 {
		goto aW
	}
	io = -1
aX:
	cr = io
	goto o
aR:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+103823)
	a = m.M
	cr = -1
	goto o
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cv {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cv + 1
aY:
	cw = m.G1
	cx = m.Env.PyImport_AddModuleRef(m, cw+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57]))) = cx
	if cx == 0 {
		e = bQ
		f = 1
		goto a
	}
	cy = m.G1
	cz = m.Env.PyImport_AddModuleRef(m, cy+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[58]))) = cz
	if cz == 0 {
		e = bQ
		f = 1
		goto a
	}
	cA = 0
	bR = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[55])))
	iv = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[57])))
	iw = m.Env.PyObject_SetAttrString(m, iu, bR+89047, iv)
	a = m.M
	if !(cA <= iw) {
		e = cA
		f = 1
		goto a
	}
	ix = m.G7
	bS = *(*int32)(unsafe.Add(a, uint32(ix)))
	if bS&-65536 == 51314688 {
		goto aZ
	}
	cB = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bS)>>(uint(cB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bT + 41383
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bT + 58501
	cC = d + 48
	iy = m.Env.PyOS_snprintf(m, cC, int32(200), bT+80033, d+cB)
	a = m.M
	cD = 1
	bU = 0
	iz = m.Env.PyErr_WarnEx(m, bU, cC, cD)
	a = m.M
	if iz < bU {
		e = bU
		f = cD
		goto a
	}
aZ:
	cE = 0
	iA = m.G1
	cF = m.Env.PyTuple_New(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[59]))) = cF
	if cF == 0 {
		e = cE
		f = 1
		goto a
	}
	cG = 0
	cH = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, cH+107899, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[60]))) = cI
	if cI == 0 {
		e = cG
		f = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyUnicode_FromStringAndSize(m, cK+107899, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[61]))) = cL
	if cL == 0 {
		e = cJ
		f = 1
		goto a
	}
	bV = 0
	w = m.Env.PyBytes_FromStringAndSize(m, bV, int32(4126))
	a = m.M
	if w == bV {
		e = bV
		f = 1
		goto a
	}
	aT = w + 16
	cM = 0
	cN = cM
	bW = cM
a0:
	iB = m.G1
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB+203616+bW))))
	an = cN
	bv = iC | 65280
	ae = bW + 1
a1:
	if bv&1 == 0 {
		goto a2
	}
	iD = m.G1
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD+203616+ae))))
	*(*uint8)(unsafe.Add(a, uint32(aT+an))) = uint8(iE)
	cO = 1
	bx = an + cO
	by = ae + cO
a3:
	if 4126 <= uint32(bx) {
		goto a4
	}
	if bv&512 == 0 {
		cN = bx
		bW = by
		goto a0
	}
	an = bx
	bv = int32(uint32(bv) >> 1)
	ae = by
	goto a1
a4:
	if by != 2948 {
		goto a5
	}
	b1 = 0
	b2 = b1
	bz = b1
	b3 = b1
a6:
	iI = m.G1
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(iI+202672+bz))))
	cS = iJ & 511
	cT = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aT+b2, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bA
	if bA == cT {
		bB = bA
		goto p
	}
	if uint32(b3) < 30 {
		bB = bA
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = iK
p:
	if bB != 0 {
		goto a7
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	ij = 1
a8:
	e = 0
	f = ij
	goto a
a2:
	cP = ae + 2
	iF = m.G1
	cQ = iF + 203616 + ae
	cR = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	bX = cR & 255
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+1))))
	if cR <= -1 {
		goto a9
	}
	bY = cP
	bw = aU
	bZ = bX
r:
	b0 = bw + 3
	if b0 == 0 {
		goto ba
	}
	base.MemoryCopy(m, aT+an, aT+(an-(bZ+bw))+-3, b0)
ba:
	bx = b0 + an
	by = bY
	goto a3
a9:
	if !(base.I32_extend8_s(aU) < 0) {
		bY = cP
		bw = aU & 31
		bZ = aU<<2&384 + bX
		goto r
	}
	iG = m.G1
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+203616+ae+2))))
	bY = ae + 3
	bw = iH
	bZ = aU<<7&16256 + bX
	goto r
s:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = ih
	f = ii
	goto a
a5:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+78537)
	a = m.M
	co = 1
	cp = 0
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		e = cp
		f = co
		goto a
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		e = cp
		f = co
		goto a
	}
	ih = cp
	ii = co
	goto s
bb:
	b4 = cW
	bC = -84
bc:
	cY = m.G1
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(cY+203520+bC+84))))
	cZ = iM & 511
	c0 = m.Env.PyBytes_FromStringAndSize(m, aT+b4, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY+928356+bC+1160))) = c0
	if c0 != 0 {
		goto bd
	}
	b5 = 1
	b6 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		e = b6
		f = b5
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 == 0 {
		ih = b6
		ii = b5
		goto s
	}
	e = b6
	f = b5
	goto a
a7:
	iL = m.G1
	*(*int32)(unsafe.Add(a, uint32(iL+928356+bz+232))) = bB
	cW = b2 + cS
	cX = b3 + 1
	if cX != 211 {
		b2 = cW
		bz = bz + 4
		b3 = cX
		goto a6
	}
	goto bb
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto t
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	b7 = 232
bf:
	c6 = 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN+928356+b7)))
	iP = m.Env.PyObject_Hash(m, iO)
	a = m.M
	if iP == -1 {
		ij = c6
		goto a8
	}
	c7 = b7 + 4
	if c7 != 1160 {
		b7 = c7
		goto bf
	}
	bD = 0
	iQ = m.G1
	c8 = m.Env.PyLong_FromLong(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[62]))) = c8
	if c8 == bD {
		e = bD
		f = c6
		goto a
	}
	c9 = 1
	iR = m.G1
	da = m.Env.PyLong_FromLong(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[63]))) = da
	if da == 0 {
		e = bD
		f = c9
		goto a
	}
	db = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if db == 0 {
		goto h
	}
	iS = m.G1
	aV = m.Env.PyUnicode_FromStringAndSize(m, iS+95848, int32(9))
	a = m.M
	if aV == 0 {
		goto h
	}
	aW = m.Env.PyObject_GetItem(m, db, aV)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dc {
		goto u
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dd
	if dd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if aW == 0 {
		goto h
	}
	de = m.Env.PyObject_IsTrue(m, aW)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if de == -1 {
		goto h
	}
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[64]))) = de
bg:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW != 0 {
		goto d
	}
	iX = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = iX
	di = 1
	aX = m.Env.PyTuple_Pack(m, di, d)
	a = m.M
	if aX == 0 {
		goto bh
	}
	dj = m.G1
	dk = Fn1895(m, 0, dj+733520, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[65]))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dl {
		dn = dk
		goto bi
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm
	if dm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bj:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[65])))
	dn = iZ
bi:
	if dn != 0 {
		goto w
	}
bh:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto w
	}
	e = di
	f = 1
	goto a
bd:
	c3 = bC + 4
	if c3 != 0 {
		b4 = b4 + cZ
		bC = c3
		goto bc
	}
	goto be
h:
	dh = 1
	iU = m.G1
	*(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[64]))) = dh
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto bg
	}
	e = dh
	f = 1
	goto a
d:
	id = 1
	e = id
	f = id
	goto a
w:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto d
	}
	b8 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[65])))
	do = Fn1895(m, i2, b8+733608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[66]))) = do
	if do != 0 {
		goto bk
	}
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 != 0 {
		goto d
	}
bk:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[67])))
	if i5 == 0 {
		goto bl
	}
	b9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[55])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[69])))
	i9 = m.Env.PyObject_SetAttr(m, i6, i7, i8)
	a = m.M
	if i9 < 0 {
		goto d
	}
bl:
	ca = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ca == 0 {
		goto d
	}
	ja = m.G1
	jb = m.Env.PyDict_GetItemString(m, ca, ja+41383)
	a = m.M
	if jb != 0 {
		goto bm
	}
	dp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[55])))
	jd = m.Env.PyDict_SetItemString(m, ca, dp+41383, jc)
	a = m.M
	if jd < 0 {
		goto d
	}
bm:
	je = Fn1896(m)
	a = m.M
	if je < 0 {
		goto d
	}
	jf = Fn1897(m)
	a = m.M
	if jf < 0 {
		goto d
	}
	jg = Fn1898(m)
	a = m.M
	if jg < 0 {
		goto d
	}
	jh = Fn1899(m)
	a = m.M
	if jh < 0 {
		goto d
	}
	ji = Fn1900(m)
	a = m.M
	if ji < 0 {
		goto d
	}
	jj = Fn1901(m)
	a = m.M
	if jj < 0 {
		goto d
	}
	dq = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jl
	ao = 1
	ap = Fn1902(m, d+48, 2)
	a = m.M
	if ap == 0 {
		e = ao
		f = 22
		goto a
	}
	dr = 0
	ds = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[56])))
	jn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[72])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, ap)
	a = m.M
	if dr <= jo {
		goto bn
	}
	j = 22
	k = ap
	l = dr
	n = 0
b:
	aK = j
	aL = k
	aM = l
	aN = n
	aO = 0
g:
	o = aK
	i = aL
	p = aM
	q = aN
	r = aO
	s = 0
c:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h3 {
		goto x
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h4
	if h4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if p == 0 {
		bk = o
		bl = q
		bm = r
		bn = s
		goto j
	}
	bK = o
	bL = p
	bM = q
	bN = r
	bO = s
bo:
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h5 {
		bk = bK
		bl = bM
		bm = bN
		bn = bO
		goto j
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h6
	if h6 != 0 {
		bk = bK
		bl = bM
		bm = bN
		bn = bO
		goto j
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bk = bK
	bl = bM
	bm = bN
	bn = bO
j:
	if bl == 0 {
		bo = bk
		bp = bm
		bq = bn
		goto k
	}
	aP = bk
	aQ = bl
	aR = bm
	aS = bn
l:
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		bo = aP
		bp = aR
		bq = aS
		goto k
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		bo = aP
		bp = aR
		bq = aS
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	bo = aP
	bp = aR
	bq = aS
k:
	if bp == 0 {
		al = bo
		am = bq
		goto m
	}
	br = bo
	bs = bp
	bt = bq
y:
	h9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h9 {
		al = br
		am = bt
		goto m
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ia
	if ia != 0 {
		al = br
		am = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	al = br
	am = bt
m:
	if am == 0 {
		e = ao
		f = al
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ib {
		e = ao
		f = al
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ic
	if ic != 0 {
		e = ao
		f = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	e = ao
	f = al
	goto a
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	bE = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[73])))
	aq = Fn1903(m, jq, bE, bE)
	a = m.M
	if aq == 0 {
		e = ao
		f = 24
		goto a
	}
	dv = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[56])))
	js = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	jt = m.Env.PyDict_SetItem(m, jr, js, aq)
	a = m.M
	if !(0 <= jt) {
		j = 24
		k = aq
		l = bE
		n = 0
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	dy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[75])))
	af = Fn1903(m, jv, d+48, 1)
	a = m.M
	if af == 0 {
		e = 1
		f = 26
		goto a
	}
	dz = 26
	jw = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[74])))
	ar = Fn1904(m, af, dA)
	a = m.M
	if ar == 0 {
		z = dz
		A = af
		B = bE
		goto e
	}
	dB = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[56])))
	jz = m.Env.PyDict_SetItem(m, jy, dA, ar)
	a = m.M
	if dB <= jz {
		goto bp
	}
	j = dz
	k = af
	l = ar
	n = dB
	goto b
e:
	j = z
	k = A
	l = B
	n = 0
	goto b
bp:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	dG = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[77])))
	ag = Fn1903(m, jB, d+48, 1)
	a = m.M
	if ag == 0 {
		e = 1
		f = 27
		goto a
	}
	dH = 27
	jC = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[76])))
	as = Fn1904(m, ag, dI)
	a = m.M
	if as == 0 {
		bI = dH
		bJ = ag
		goto i
	}
	dJ = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[56])))
	jF = m.Env.PyDict_SetItem(m, jE, dI, as)
	a = m.M
	if jF < dJ {
		j = dH
		k = ag
		l = as
		n = dJ
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		goto E
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	dO = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[79])))
	ah = Fn1903(m, jH, d+48, 1)
	a = m.M
	if ah != 0 {
		goto bq
	}
	e = 1
	f = 28
	goto a
i:
	h2 = 0
	j = bI
	k = bJ
	l = h2
	n = h2
	goto b
bq:
	dP = 28
	jI = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[78])))
	at = Fn1904(m, ah, dQ)
	a = m.M
	if at == 0 {
		bI = dP
		bJ = ah
		goto i
	}
	dR = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[56])))
	jL = m.Env.PyDict_SetItem(m, jK, dQ, at)
	a = m.M
	if jL < dR {
		j = dP
		k = ah
		l = at
		n = dR
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto G
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	dW = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[81])))
	ai = Fn1903(m, jN, d+48, 1)
	a = m.M
	if ai == 0 {
		e = 1
		f = 29
		goto a
	}
	dX = 29
	jO = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[80])))
	au = Fn1904(m, ai, dY)
	a = m.M
	if au == 0 {
		bI = dX
		bJ = ai
		goto i
	}
	dZ = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[56])))
	jR = m.Env.PyDict_SetItem(m, jQ, dY, au)
	a = m.M
	if jR < dZ {
		j = dX
		k = ai
		l = au
		n = dZ
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[73])))
	E = Fn1905(m, jT)
	a = m.M
	if E == 0 {
		goto J
	}
	jU = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[82])))
	jV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if d5 == 0 {
		goto br
	}
	jW = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, E, d4)
	a = m.M
	av = jW
bs:
	if av != 0 {
		goto bt
	}
	d6 = 0
	aP = 31
	aQ = E
	aR = d6
	aS = d6
	goto l
J:
	e = 1
	f = 31
	goto a
br:
	jX = m.Env.PyObject_GetAttr(m, E, d4)
	a = m.M
	av = jX
	goto bs
bt:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto K
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jZ
	aw = Fn1906(m, av, d+52, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if aw == 0 {
		goto J
	}
	eb = 0
	ec = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[56])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[84])))
	j2 = m.Env.PyDict_SetItem(m, j0, j1, aw)
	a = m.M
	if !(eb <= j2) {
		j = 31
		k = aw
		l = eb
		n = 0
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto M
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[73])))
	F = Fn1905(m, j4)
	a = m.M
	if F == 0 {
		goto N
	}
	j5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[82])))
	j6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if eg == 0 {
		goto bu
	}
	j7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, F, ef)
	a = m.M
	ax = j7
bv:
	if ax != 0 {
		goto bw
	}
	hW = 32
	hX = F
bx:
	hY = hW
	hZ = hX
	h0 = 0
by:
	h1 = 0
	bK = hY
	bL = hZ
	bM = h0
	bN = h1
	bO = h1
	goto bo
N:
	e = 1
	f = 32
	goto a
bu:
	j8 = m.Env.PyObject_GetAttr(m, F, ef)
	a = m.M
	ax = j8
	goto bv
bw:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto O
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ka
	ay = Fn1906(m, ax, d+52, -2147483647)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if ay == 0 {
		goto N
	}
	el = 0
	em = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[56])))
	kc = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[86])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, ay)
	a = m.M
	if !(el <= kd) {
		j = 32
		k = ay
		l = el
		n = 0
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < en {
		goto Q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo
	if eo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[73])))
	G = Fn1905(m, kf)
	a = m.M
	if G == 0 {
		goto R
	}
	kg = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[82])))
	kh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if eq == 0 {
		goto bz
	}
	ki = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, G, ep)
	a = m.M
	az = ki
bA:
	if az != 0 {
		goto bB
	}
	br = 33
	bs = G
	bt = 0
	goto y
R:
	e = 1
	f = 33
	goto a
bz:
	kj = m.Env.PyObject_GetAttr(m, G, ep)
	a = m.M
	az = kj
	goto bA
bB:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto S
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kl
	aA = Fn1906(m, az, d+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < et {
		goto T
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eu
	if eu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if aA == 0 {
		goto R
	}
	ev = 0
	ew = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[56])))
	kn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[88])))
	ko = m.Env.PyDict_SetItem(m, km, kn, aA)
	a = m.M
	if !(ev <= ko) {
		j = 33
		k = aA
		l = ev
		n = 0
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ex {
		goto U
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ey
	if ey != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[73])))
	H = Fn1905(m, kq)
	a = m.M
	if H == 0 {
		goto V
	}
	kr = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[82])))
	ks = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if eA == 0 {
		goto bC
	}
	kt = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, H, ez)
	a = m.M
	aB = kt
bD:
	if aB != 0 {
		goto bE
	}
	eB = 0
	aP = 34
	aQ = H
	aR = eB
	aS = eB
	goto l
V:
	e = 1
	f = 34
	goto a
bC:
	ku = m.Env.PyObject_GetAttr(m, H, ez)
	a = m.M
	aB = ku
	goto bD
bE:
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto W
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kw
	aC = Fn1906(m, aB, d+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	if aC == 0 {
		goto V
	}
	eG = 0
	eH = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[56])))
	ky = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[89])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aC)
	a = m.M
	if !(eG <= kz) {
		j = 34
		k = aC
		l = eG
		n = 0
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[73])))
	I = Fn1905(m, kB)
	a = m.M
	if I == 0 {
		goto Z
	}
	kC = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[82])))
	kD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eL == 0 {
		goto bF
	}
	kE = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, I, eK)
	a = m.M
	aD = kE
bG:
	if aD != 0 {
		goto bH
	}
	hW = 37
	hX = I
	goto bx
Z:
	e = 1
	f = 37
	goto a
bF:
	kF = m.Env.PyObject_GetAttr(m, I, eK)
	a = m.M
	aD = kF
	goto bG
bH:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kH
	aE = Fn1906(m, aD, d+52, -2147483647)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ab:
	if aE == 0 {
		goto Z
	}
	eQ = 0
	eR = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[56])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[91])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, aE)
	a = m.M
	if !(eQ <= kK) {
		j = 37
		k = aE
		l = eQ
		n = 0
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	cb = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[56])))
	kM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[93])))
	kO = m.Env.PyDict_SetItem(m, kL, kM, kN)
	a = m.M
	if !(0 <= kO) {
		e = 1
		f = 38
		goto a
	}
	cc = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[56])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[94])))
	kR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[95])))
	kS = m.Env.PyDict_SetItem(m, kP, kQ, kR)
	a = m.M
	if !(0 <= kS) {
		e = 1
		f = 39
		goto a
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[73])))
	J = Fn1905(m, kU)
	a = m.M
	if J == 0 {
		goto ad
	}
	kV = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[82])))
	kW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if eV == 0 {
		goto bI
	}
	kX = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, J, eU)
	a = m.M
	aF = kX
bJ:
	if aF != 0 {
		goto bK
	}
	br = 40
	bs = J
	bt = 0
	goto y
ad:
	e = 1
	f = 40
	goto a
bI:
	kY = m.Env.PyObject_GetAttr(m, J, eU)
	a = m.M
	aF = kY
	goto bJ
bK:
	eW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = k0
	aG = Fn1906(m, aF, d+52, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
af:
	if aG == 0 {
		goto ad
	}
	e0 = 0
	e1 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[56])))
	k2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[97])))
	k3 = m.Env.PyDict_SetItem(m, k1, k2, aG)
	a = m.M
	if !(e0 <= k3) {
		j = 40
		k = aG
		l = e0
		n = 0
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e2 {
		goto ag
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e3
	if e3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[98])))
	aH = Fn1906(m, k5, d+52, -2147483648)
	a = m.M
	if aH == 0 {
		e = 1
		f = 43
		goto a
	}
	bF = 0
	e4 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[56])))
	k7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[99])))
	k8 = m.Env.PyDict_SetItem(m, k6, k7, aH)
	a = m.M
	if !(bF <= k8) {
		j = 43
		k = aH
		l = 0
		n = bF
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[100])))
	g = Fn1907(m, la)
	a = m.M
	if g == 0 {
		e = 1
		f = 46
		goto a
	}
	aY = 46
	h = Fn1908(m, g)
	a = m.M
	if h == 0 {
		j = aY
		k = g
		l = 0
		n = bF
		goto b
	}
	cd = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[101])))
	lb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	lc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[103])))
	b = Fn1909(m, h, g, e7, e7, lb, lc)
	a = m.M
	if b == 0 {
		j = aY
		k = g
		l = h
		n = bF
		goto b
	}
	ld = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[100])))
	if g == e8 {
		goto bL
	}
	e9 = 0
	le = m.G1
	lf = m.Env.PyDict_SetItemString(m, b, le+89379, e8)
	a = m.M
	if !(e9 <= lf) {
		aK = aY
		aL = g
		aM = h
		aN = b
		aO = e9
		goto g
	}
bL:
	fa = 0
	aZ = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	lh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	li = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	lj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	K = Fn1910(m, aZ+733200, lg, fa, lh, li, lj)
	a = m.M
	if K == 0 {
		o = 54
		i = g
		p = h
		q = b
		r = fa
		s = 0
		goto c
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lm = m.G9
	ln = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[106])))
	if ll != lm {
		goto bM
	}
	lo = m.Env.PyDict_SetItem(m, b, fb, K)
	a = m.M
	fc = lo
bN:
	fd = 0
	if fd <= fc {
		goto bO
	}
	o = 54
	i = g
	p = h
	q = b
	r = K
	s = fd
	goto c
bM:
	lp = m.Env.PyObject_SetItem(m, b, fb, K)
	a = m.M
	fc = lp
	goto bN
bO:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto ai
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	fg = 0
	a0 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[107])))
	lr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[102])))
	ls = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[108])))
	L = Fn1910(m, a0+733216, lq, fg, lr, ls, lt)
	a = m.M
	if L == 0 {
		o = 65
		i = g
		p = h
		q = b
		r = fg
		s = 0
		goto c
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lw = m.G9
	lx = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[109])))
	if lv != lw {
		goto bP
	}
	ly = m.Env.PyDict_SetItem(m, b, fh, L)
	a = m.M
	fi = ly
bQ:
	fj = 0
	if fj <= fi {
		goto bR
	}
	o = 65
	i = g
	p = h
	q = b
	r = L
	s = fj
	goto c
bP:
	lz = m.Env.PyObject_SetItem(m, b, fh, L)
	a = m.M
	fi = lz
	goto bQ
bR:
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fk {
		goto aj
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fl
	if fl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	fm = 0
	a1 = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[110])))
	lB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[102])))
	lC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[56])))
	lD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[111])))
	N = Fn1910(m, a1+733232, lA, fm, lB, lC, lD)
	a = m.M
	if N == 0 {
		o = 68
		i = g
		p = h
		q = b
		r = fm
		s = 0
		goto c
	}
	lE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lG = m.G9
	lH = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[112])))
	if lF != lG {
		goto bS
	}
	lI = m.Env.PyDict_SetItem(m, b, fn, N)
	a = m.M
	fo = lI
bT:
	fp = 0
	if fp <= fo {
		goto bU
	}
	o = 68
	i = g
	p = h
	q = b
	r = N
	s = fp
	goto c
bS:
	lJ = m.Env.PyObject_SetItem(m, b, fn, N)
	a = m.M
	fo = lJ
	goto bT
bU:
	fq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fq {
		goto ak
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fr
	if fr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	fs = 0
	a2 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[102])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[114])))
	O = Fn1910(m, a2+733248, lK, fs, lL, lM, lN)
	a = m.M
	if O == 0 {
		o = 71
		i = g
		p = h
		q = b
		r = fs
		s = 0
		goto c
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G9
	lR = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[115])))
	if lP != lQ {
		goto bV
	}
	lS = m.Env.PyDict_SetItem(m, b, ft, O)
	a = m.M
	fu = lS
bW:
	fv = 0
	if fv <= fu {
		goto bX
	}
	o = 71
	i = g
	p = h
	q = b
	r = O
	s = fv
	goto c
bV:
	lT = m.Env.PyObject_SetItem(m, b, ft, O)
	a = m.M
	fu = lT
	goto bW
bX:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	fy = 0
	a3 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[116])))
	lV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[102])))
	lW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[56])))
	lX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[117])))
	P = Fn1910(m, a3+733264, lU, fy, lV, lW, lX)
	a = m.M
	if P == 0 {
		o = 79
		i = g
		p = h
		q = b
		r = fy
		s = 0
		goto c
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G9
	l2 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[118])))
	if lZ != l1 {
		goto bY
	}
	l3 = m.Env.PyDict_SetItem(m, b, fz, P)
	a = m.M
	fA = l3
bZ:
	fB = 0
	if fB <= fA {
		goto b0
	}
	o = 79
	i = g
	p = h
	q = b
	r = P
	s = fB
	goto c
bY:
	l4 = m.Env.PyObject_SetItem(m, b, fz, P)
	a = m.M
	fA = l4
	goto bZ
b0:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	fE = 0
	a4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[119])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[56])))
	l8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120])))
	Q = Fn1910(m, a4+733280, l5, fE, l6, l7, l8)
	a = m.M
	if Q == 0 {
		o = 97
		i = g
		p = h
		q = b
		r = fE
		s = 0
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G9
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[121])))
	if ma != mb {
		goto b1
	}
	md = m.Env.PyDict_SetItem(m, b, fF, Q)
	a = m.M
	fG = md
b2:
	fH = 0
	if fH <= fG {
		goto b3
	}
	o = 97
	i = g
	p = h
	q = b
	r = Q
	s = fH
	goto c
b1:
	me = m.Env.PyObject_SetItem(m, b, fF, Q)
	a = m.M
	fG = me
	goto b2
b3:
	fI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fI {
		goto an
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fJ
	if fJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	fK = 0
	a5 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	mg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[102])))
	mh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	mi = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	R = Fn1910(m, a5+733296, mf, fK, mg, mh, mi)
	a = m.M
	if R == 0 {
		o = 102
		i = g
		p = h
		q = b
		r = fK
		s = 0
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ml = m.G9
	mm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[124])))
	if mk != ml {
		goto b4
	}
	mn = m.Env.PyDict_SetItem(m, b, fL, R)
	a = m.M
	fM = mn
b5:
	fN = 0
	if fN <= fM {
		goto b6
	}
	o = 102
	i = g
	p = h
	q = b
	r = R
	s = fN
	goto c
b4:
	mo = m.Env.PyObject_SetItem(m, b, fL, R)
	a = m.M
	fM = mo
	goto b5
b6:
	fO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fO {
		goto ao
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fP
	if fP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	fQ = 0
	a6 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[125])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[102])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
	ms = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
	S = Fn1910(m, a6+733312, mp, fQ, mq, mr, ms)
	a = m.M
	if S == 0 {
		o = 123
		i = g
		p = h
		q = b
		r = fQ
		s = 0
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mv = m.G9
	mw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[127])))
	if mu != mv {
		goto b7
	}
	mx = m.Env.PyDict_SetItem(m, b, fR, S)
	a = m.M
	fS = mx
b8:
	fT = 0
	if fT <= fS {
		goto b9
	}
	o = 123
	i = g
	p = h
	q = b
	r = S
	s = fT
	goto c
b7:
	my = m.Env.PyObject_SetItem(m, b, fR, S)
	a = m.M
	fS = my
	goto b8
b9:
	fU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	fW = 0
	a7 = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[128])))
	mA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[102])))
	mB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	mC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[129])))
	T = Fn1910(m, a7+733328, mz, fW, mA, mB, mC)
	a = m.M
	if T == 0 {
		o = 126
		i = g
		p = h
		q = b
		r = fW
		s = 0
		goto c
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mF = m.G9
	mG = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[130])))
	if mE != mF {
		goto ca
	}
	mH = m.Env.PyDict_SetItem(m, b, fX, T)
	a = m.M
	fY = mH
cb:
	fZ = 0
	if fZ <= fY {
		goto cc
	}
	o = 126
	i = g
	p = h
	q = b
	r = T
	s = fZ
	goto c
ca:
	mI = m.Env.PyObject_SetItem(m, b, fX, T)
	a = m.M
	fY = mI
	goto cb
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	f2 = 0
	a8 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[131])))
	mK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[102])))
	mL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	U = Fn1910(m, a8+733344, mJ, f2, mK, mL, mM)
	a = m.M
	if U == 0 {
		o = 129
		i = g
		p = h
		q = b
		r = f2
		s = 0
		goto c
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mP = m.G9
	mQ = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[133])))
	if mO != mP {
		goto cd
	}
	mR = m.Env.PyDict_SetItem(m, b, f3, U)
	a = m.M
	f4 = mR
ce:
	f5 = 0
	if f5 <= f4 {
		goto cf
	}
	o = 129
	i = g
	p = h
	q = b
	r = U
	s = f5
	goto c
cd:
	mS = m.Env.PyObject_SetItem(m, b, f3, U)
	a = m.M
	f4 = mS
	goto ce
cf:
	f6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f6 {
		goto ar
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f7
	if f7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[101])))
	aj = Fn1911(m, h, mU, g, b)
	a = m.M
	if aj == 0 {
		aK = aY
		aL = g
		aM = h
		aN = b
		aO = 0
		goto g
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	f8 = 0
	f9 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[56])))
	mX = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[101])))
	mY = m.Env.PyDict_SetItem(m, mW, mX, aj)
	a = m.M
	if !(f8 <= mY) {
		o = aY
		i = g
		p = h
		q = b
		r = aj
		s = f8
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ga {
		goto as
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gb
	if gb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	gc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gc {
		goto at
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	if gd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
at:
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ge {
		goto au
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gf
	if gf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	gg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	gi = 0
	bG = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	gj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[70])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[102])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[134])))
	c = Fn1909(m, gi, mZ, gj, gj, m0, m1)
	a = m.M
	if c == 0 {
		e = 1
		f = 136
		goto a
	}
	gk = 139
	a9 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[135])))
	gl = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[102])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[56])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[136])))
	y = Fn1910(m, a9+733360, m2, gl, m3, m4, m5)
	a = m.M
	if y == gl {
		z = gk
		A = c
		B = gi
		goto e
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	bH = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[137])))
	gm = m.Env.PyObject_CallObject(m, m8, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = gm
	if gm == bH {
		cn = bH
		goto n
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[76])))
	gn = Fn1905(m, na)
	a = m.M
	if gn == 0 {
		cn = bH
		goto n
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(nb)+8)) = gn
	nc = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = nc + 919
	nd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ne = m.G9
	nf = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[106])))
	if nd != ne {
		goto cg
	}
	ng = m.Env.PyDict_SetItem(m, c, gp, y)
	a = m.M
	gq = ng
ch:
	gr = 0
	if gq < gr {
		cn = gr
		goto n
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto aw
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gt
	if gt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gu = 170
	ce = 0
	ba = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[138])))
	nj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[102])))
	nk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	nl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[139])))
	V = Fn1910(m, ba+733376, ni, ce, nj, nk, nl)
	a = m.M
	if V == ce {
		z = gu
		A = c
		B = ce
		goto e
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	no = m.G9
	np = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[140])))
	if nn != no {
		goto ci
	}
	nq = m.Env.PyDict_SetItem(m, c, gv, V)
	a = m.M
	gw = nq
cj:
	gx = 0
	if gx <= gw {
		goto ck
	}
	j = gu
	k = c
	l = V
	n = gx
	goto b
n:
	j = gk
	k = c
	l = y
	n = cn
	goto b
cg:
	nh = m.Env.PyObject_SetItem(m, c, gp, y)
	a = m.M
	gq = nh
	goto ch
ci:
	nr = m.Env.PyObject_SetItem(m, c, gv, V)
	a = m.M
	gw = nr
	goto cj
ck:
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	gA = 173
	cf = 0
	bb = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[141])))
	nt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[102])))
	nu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[56])))
	nv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[142])))
	W = Fn1910(m, bb+733392, ns, cf, nt, nu, nv)
	a = m.M
	if W == cf {
		z = gA
		A = c
		B = cf
		goto e
	}
	nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ny = m.G9
	nz = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[143])))
	if nx != ny {
		goto cl
	}
	nA = m.Env.PyDict_SetItem(m, c, gB, W)
	a = m.M
	gC = nA
cm:
	gD = 0
	if gD <= gC {
		goto cn
	}
	j = gA
	k = c
	l = W
	n = gD
	goto b
cl:
	nB = m.Env.PyObject_SetItem(m, c, gB, W)
	a = m.M
	gC = nB
	goto cm
cn:
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto ay
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	gG = 178
	cg = 0
	bc = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	nD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[102])))
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[56])))
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[145])))
	X = Fn1910(m, bc+733408, nC, cg, nD, nE, nF)
	a = m.M
	if X == cg {
		z = gG
		A = c
		B = cg
		goto e
	}
	nG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = m.G9
	nJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[146])))
	if nH != nI {
		goto co
	}
	nK = m.Env.PyDict_SetItem(m, c, gH, X)
	a = m.M
	gI = nK
cp:
	gJ = 0
	if gJ <= gI {
		goto cq
	}
	j = gG
	k = c
	l = X
	n = gJ
	goto b
co:
	nL = m.Env.PyObject_SetItem(m, c, gH, X)
	a = m.M
	gI = nL
	goto cp
cq:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
az:
	gM = 184
	ch = 0
	bd = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[147])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[102])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[148])))
	Y = Fn1910(m, bd+733424, nM, ch, nN, nO, nP)
	a = m.M
	if Y == ch {
		z = gM
		A = c
		B = ch
		goto e
	}
	nQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nS = m.G9
	nT = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[115])))
	if nR != nS {
		goto cr
	}
	nU = m.Env.PyDict_SetItem(m, c, gN, Y)
	a = m.M
	gO = nU
cs:
	gP = 0
	if gP <= gO {
		goto ct
	}
	j = gM
	k = c
	l = Y
	n = gP
	goto b
cr:
	nV = m.Env.PyObject_SetItem(m, c, gN, Y)
	a = m.M
	gO = nV
	goto cs
ct:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto aA
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	gS = 197
	ci = 0
	be = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[149])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	nZ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	Z = Fn1910(m, be+733440, nW, ci, nX, nY, nZ)
	a = m.M
	if Z == ci {
		z = gS
		A = c
		B = ci
		goto e
	}
	n0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G9
	n3 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[151])))
	if n1 != n2 {
		goto cu
	}
	n4 = m.Env.PyDict_SetItem(m, c, gT, Z)
	a = m.M
	gU = n4
cv:
	gV = 0
	if gV <= gU {
		goto cw
	}
	j = gS
	k = c
	l = Z
	n = gV
	goto b
cu:
	n5 = m.Env.PyObject_SetItem(m, c, gT, Z)
	a = m.M
	gU = n5
	goto cv
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gW {
		goto aB
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gX
	if gX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	gY = 210
	cj = 0
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[152])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[102])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[153])))
	aa = Fn1910(m, bf+733456, n6, cj, n7, n8, n9)
	a = m.M
	if aa == cj {
		z = gY
		A = c
		B = cj
		goto e
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G9
	od = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[154])))
	if ob != oc {
		goto cx
	}
	oe = m.Env.PyDict_SetItem(m, c, gZ, aa)
	a = m.M
	g0 = oe
cy:
	g1 = 0
	if g1 <= g0 {
		goto cz
	}
	j = gY
	k = c
	l = aa
	n = g1
	goto b
cx:
	of = m.Env.PyObject_SetItem(m, c, gZ, aa)
	a = m.M
	g0 = of
	goto cy
cz:
	g2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g2 {
		goto aC
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g3
	if g3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aC:
	g4 = 218
	ck = 0
	bg = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[155])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[102])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[56])))
	oj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	ab = Fn1910(m, bg+733472, og, ck, oh, oi, oj)
	a = m.M
	if ab == ck {
		z = g4
		A = c
		B = ck
		goto e
	}
	ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	om = m.G9
	on = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[157])))
	if ol != om {
		goto cA
	}
	oo = m.Env.PyDict_SetItem(m, c, g5, ab)
	a = m.M
	g6 = oo
cB:
	g7 = 0
	if g7 <= g6 {
		goto cC
	}
	j = g4
	k = c
	l = ab
	n = g7
	goto b
cA:
	op = m.Env.PyObject_SetItem(m, c, g5, ab)
	a = m.M
	g6 = op
	goto cB
cC:
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g8 {
		goto aD
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9
	if g9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	ha = 472
	cl = 0
	bh = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[158])))
	or = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[102])))
	os = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	ot = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[159])))
	ac = Fn1910(m, bh+733488, oq, cl, or, os, ot)
	a = m.M
	if ac == cl {
		z = ha
		A = c
		B = cl
		goto e
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ow = m.G9
	ox = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[160])))
	if ov != ow {
		goto cD
	}
	oy = m.Env.PyDict_SetItem(m, c, hb, ac)
	a = m.M
	hc = oy
cE:
	hd = 0
	if hd <= hc {
		goto cF
	}
	j = ha
	k = c
	l = ac
	n = hd
	goto b
cD:
	oz = m.Env.PyObject_SetItem(m, c, hb, ac)
	a = m.M
	hc = oz
	goto cE
cF:
	he = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < he {
		goto aE
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hf
	if hf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	hg = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[59])))
	oB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[70])))
	hh = 136
	oC = m.G8
	ak = Fn1911(m, oC, oB, oA, c)
	a = m.M
	if ak == 0 {
		bI = hh
		bJ = c
		goto i
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	hi = 0
	hj = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[56])))
	oF = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[70])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, ak)
	a = m.M
	if oG < hi {
		j = hh
		k = c
		l = ak
		n = hi
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto aG
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[70])))
	aI = Fn1905(m, oI)
	a = m.M
	if aI == 0 {
		e = 1
		f = 532
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aI
	ho = 532
	hp = 0
	t = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if t == 0 {
		hq = 0
		aK = ho
		aL = aI
		aM = hq
		aN = hq
		aO = hp
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hr {
		goto aH
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hs
	if hs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ht + 1
cG:
	u = Fn1907(m, t)
	a = m.M
	if u == 0 {
		aK = ho
		aL = t
		aM = t
		aN = 0
		aO = hp
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto aI
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	x = Fn1908(m, u)
	a = m.M
	if x == 0 {
		hY = 532
		hZ = t
		h0 = u
		goto by
	}
	bi = 532
	cm = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[71])))
	oJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[102])))
	oK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[161])))
	v = Fn1909(m, x, u, hw, hw, oJ, oK)
	a = m.M
	if v == 0 {
		j = bi
		k = x
		l = t
		n = u
		goto b
	}
	if u == t {
		goto cH
	}
	hx = 0
	oL = m.G1
	oM = m.Env.PyDict_SetItemString(m, v, oL+89379, t)
	a = m.M
	if oM < hx {
		o = bi
		i = x
		p = t
		q = u
		r = v
		s = hx
		goto c
	}
cH:
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hy {
		goto aJ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hz
	if hz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	hA = 0
	C = m.Env.PyList_New(m, hA)
	a = m.M
	if C == 0 {
		o = bi
		i = x
		p = 0
		q = u
		r = v
		s = hA
		goto c
	}
	hB = 0
	bj = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[162])))
	oO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	oP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[163])))
	D = Fn1910(m, bj+733504, oN, hB, oO, oP, oQ)
	a = m.M
	if D == 0 {
		o = 535
		i = x
		p = C
		q = u
		r = v
		s = hB
		goto c
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	oS = m.Env.PyList_Append(m, C, D)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oU = m.G9
	oV = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[143])))
	if oT != oU {
		goto cI
	}
	oW = m.Env.PyDict_SetItem(m, v, hC, D)
	a = m.M
	hD = oW
cJ:
	if 0 <= hD {
		goto cK
	}
	o = 535
	i = x
	p = C
	q = u
	r = v
	s = D
	goto c
cI:
	oX = m.Env.PyObject_SetItem(m, v, hC, D)
	a = m.M
	hD = oX
	goto cJ
cK:
	hE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hE {
		goto aK
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hF
	if hF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[71])))
	ad = Fn1911(m, x, oZ, u, v)
	a = m.M
	if ad == 0 {
		aK = bi
		aL = x
		aM = C
		aN = u
		aO = v
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Fn1913(m, C, ad)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	hI = 0
	hJ = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[56])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[71])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, ad)
	a = m.M
	if o3 < hI {
		o = bi
		i = x
		p = hI
		q = u
		r = v
		s = ad
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto aM
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	hM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hM {
		goto aN
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hN
	if hN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	hO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	hQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hQ {
		goto aP
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hR
	if hR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		goto d
	}
	hS = 0
	hT = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[56])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[164])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, aJ)
	a = m.M
	if !(hS <= o6) {
		aP = 1
		aQ = aJ
		aR = 0
		aS = hS
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hU {
		goto f
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hV
	if hV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
aU:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto f
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+41378)
	a = m.M
	goto f
aW:
	io = 0
	goto aX
}
func Fn7295(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, O, P, s, h, Q, R int32
	var S, T, U, V, W, X, Y, t, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, u, f, ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar int32
	var as, at, au, av, aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, x, l, aJ, aK, aL, aM, aN, y, e, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, d, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, A, n, bd, be, bf, bg, B, C, D int32
	var p, E, q, F, G, o int32
	var bh, bi, bj int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	s = Fn7313(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	t = Fn7313(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	u = Fn7313(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	v = Fn7313(m, b+32, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bi = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	w = Fn7313(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	x = Fn7313(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	y = Fn7313(m, b+20, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	z = Fn7313(m, b+16, b+48, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	A = Fn7313(m, b+12, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	bj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bj, int64(32))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	B = Fn7313(m, b+8, b+48, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn9535(m *base.Module, l0 int32) int32 {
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
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[215])))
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
	m.Env.PyErr_SetString(m, jd, jb+106798)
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
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[215]))) = l0
	bs = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[216]))) = bs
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
	dx = m.Env.PyImport_AddModuleRef(m, dw+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[217]))) = dx
	if dx == 0 {
		bp = B
		goto g
	}
	dy = m.G1
	dz = m.Env.PyImport_AddModuleRef(m, dy+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[218]))) = dz
	if dz == 0 {
		bp = B
		goto g
	}
	dA = 0
	cc = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[215])))
	jf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[217])))
	jg = m.Env.PyObject_SetAttrString(m, je, cc+89047, jf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce + 80974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce + 58501
	dC = b + 80
	ji = m.Env.PyOS_snprintf(m, dC, int32(200), ce+80033, b+dB)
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
	i4 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[215])))
	if i4 == 0 {
		goto ba
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[216])))
	if br^1|base.B2i32(pf == 0) != 0 {
		cb = i4
		goto bb
	}
	dq = m.G1
	Fn9547(m, dq+80969, bq, dq+3069)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[215])))
	if i5 == 0 {
		goto d
	}
	cb = i5
bb:
	pg = m.G1
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[215]))) = 0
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[215])))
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
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[219]))) = dD
	if dD == cg {
		g = cg
		h = B
		goto b
	}
	ch = 0
	dE = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, dE+107899, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[220]))) = dF
	if dF == ch {
		g = ch
		h = B
		goto b
	}
	ci = 0
	dG = m.G1
	dH = m.Env.PyUnicode_FromStringAndSize(m, dG+107899, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[221]))) = dH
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
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl+506832+ck))))
	ak = dJ
	bt = jm | 65280
	R = ck + 1
bf:
	if bt&1 == 0 {
		goto bg
	}
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+506832+R))))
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
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(js+506416+bx))))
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
	dM = jp + 506832 + R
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
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+506832+R+2))))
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
	m.Env.PyErr_SetString(m, pc, pa+78537)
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
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[222]))) = dU
	if dU == 0 {
		goto h
	}
	jx = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, aV+409, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[223]))) = dV
	if dV == 0 {
		goto h
	}
	jy = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, aV+495, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[224]))) = dW
	if dW == 0 {
		goto h
	}
	jz = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, aV+581, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[225]))) = dX
	if dX == 0 {
		goto h
	}
	jA = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, aV+601, int32(195))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[226]))) = dY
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB+996484+cs)))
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
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[227]))) = d2
	if d2 == cu {
		g = cu
		h = ct
		goto b
	}
	jF = m.G1
	d3 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[228]))) = d3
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
	aW = m.Env.PyUnicode_FromStringAndSize(m, jG+95848, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[229]))) = d7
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
	ed = Fn9536(m, 0, ec+866144, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[230]))) = ed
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
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(jv+996484+bx+124))) = bz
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
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[231])))
	if jR == 0 {
		goto V
	}
	ei = 0
	cv = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[215])))
	jT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[232])))
	jU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[233])))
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
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[229]))) = ea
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
	jX = m.Env.PyDict_GetItemString(m, cw, jW+80974)
	a = m.M
	if jX != 0 {
		goto by
	}
	ej = 0
	ek = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[215])))
	jZ = m.Env.PyDict_SetItemString(m, cw, ek+80974, jY)
	a = m.M
	if jZ < ej {
		A = ej
		goto e
	}
by:
	el = 0
	j0 = Fn9537(m)
	a = m.M
	if j0 < el {
		A = el
		goto e
	}
	em = 0
	j1 = Fn9538(m)
	a = m.M
	if j1 < em {
		A = em
		goto e
	}
	en = 0
	j2 = Fn9539(m)
	a = m.M
	if j2 < en {
		A = en
		goto e
	}
	eo = 0
	cx = 1
	j3 = Fn9540(m)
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
	j4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[216])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[234])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[235])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[216])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[236])))
	ka = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[237])))
	kb = m.Env.PyDict_SetItem(m, j8, j9, ka)
	a = m.M
	if !(eq <= kb) {
		c = eq
		d = 58
		e = cx
		goto a
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[236])))
	al = Fn9541(m, kd)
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
	ke = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[216])))
	kf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[238])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[236])))
	an = Fn9541(m, ki)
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
	kj = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[216])))
	kk = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[239])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[236])))
	ap = Fn9541(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if ap == 0 {
		dk = 67
		goto A
	}
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[240])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[216])))
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[241])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[216])))
	ku = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[242])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[243])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[244])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[216])))
	kD = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[245])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[246])))
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[247])))
	kH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[216])))
	kI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[248])))
	S = Fn9542(m, aZ+866064, kF, kG, kH, kI)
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
	kK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[216])))
	kL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[246])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[249])))
	kO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[247])))
	kP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[216])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[250])))
	T = Fn9542(m, a0+866080, kN, kO, kP, kQ)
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
	kS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[216])))
	kT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[249])))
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
	kV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[251])))
	kW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[247])))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[216])))
	kY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[252])))
	U = Fn9542(m, a1+866096, kV, kW, kX, kY)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[216])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[251])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[253])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[247])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[216])))
	k6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[254])))
	V = Fn9542(m, a2+866112, k3, k4, k5, k6)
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
	k8 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[216])))
	k9 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[253])))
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
	Fn9543(m, a3, b+76, b+64, b+60)
	a = m.M
	e7 = 190
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[255])))
	cJ = 0
	as = Fn9544(m, lc, cJ, cJ)
	a = m.M
	if as == cJ {
		cL = e7
		goto B
	}
	e8 = 0
	e9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[216])))
	le = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[255])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[253])))
	at = Fn9541(m, lh)
	a = m.M
	if at == 0 {
		cL = fc
		goto B
	}
	fd = 0
	fe = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[216])))
	lj = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[256])))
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[249])))
	au = Fn9541(m, lm)
	a = m.M
	if au == 0 {
		cL = fh
		goto B
	}
	fi = 0
	fj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[216])))
	lo = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[257])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[239])))
	x = Fn9541(m, lr)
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
	Fn9534(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn9534(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Fn9534(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn9534(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	lI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9534(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	lJ = m.G3
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn9546(m, a3, lK)
	a = m.M
	if lL == Y {
		aS = aw
		goto i
	}
	bE = m.G1
	Fn9547(m, bE+80974, aw, bE+3069)
	a = m.M
	Fn9548(m, a3, b+68, b+52, b+48)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[216])))
	lN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[255])))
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
	Fn9549(m, a3, o7, o8, o9)
	a = m.M
	c = 0
	d = aS
	e = f
	goto a
am:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9543(m, az, b+60, b+64, b+76)
	a = m.M
	fN = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l7
	fO = 202
	l8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[255])))
	Z = Fn9544(m, l8, b+80, 1)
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
	Fn9534(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	Fn9534(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	mn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9534(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn9534(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn9534(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	mo = m.G3
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = Fn9546(m, az, mp)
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
	Fn9549(m, az, mr, ms, mt)
	a = m.M
bG:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9543(m, aD, b+76, b+64, b+60)
	a = m.M
	f3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mu
	cP = 210
	mv = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[255])))
	aa = Fn9544(m, mv, b+80, 1)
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
	Fn9534(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn9534(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9534(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9534(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	Fn9534(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	mO = m.G3
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn9546(m, aD, mP)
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
	Fn9549(m, aD, mR, mS, mT)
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
	mU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[260])))
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[228])))
	mW = m.Env.PyDict_SetItem(m, G, mU, mV)
	a = m.M
	if mW < cT {
		c = cT
		d = bJ
		e = ac
		goto a
	}
	bg = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[261])))
	mY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[247])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[216])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[262])))
	H = Fn9542(m, bg+866128, mX, mY, mZ, m0)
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
	m2 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[216])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[261])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[236])))
	u = Fn9541(m, m6)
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
	nC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[216])))
	nD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[263])))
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
	Fn9543(m, bk, b+60, b+64, b+76)
	a = m.M
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[257])))
	z = Fn9541(m, nG)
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
	Fn9534(m, bR)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Fn9534(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Fn9534(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	Fn9534(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	nT = m.G34
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = Fn9546(m, bk, nU)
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
	Fn9549(m, bk, o4, o5, o6)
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
	fm = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[264])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[255])))
	D = Fn9541(m, lx)
	a = m.M
	if D == 0 {
		a7 = av
		aw = 194
		a8 = y
		a9 = 0
		goto m
	}
	ly = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[265])))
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
	X = Fn9545(m, y, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Fn9534(m, bC)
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
	lC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[216])))
	lD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[239])))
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
	Fn9534(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9534(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	lH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9534(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto am
bC:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[251])))
	ax = Fn9541(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	fF = 197
	if ax == 0 {
		aS = fF
		goto i
	}
	fG = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[216])))
	lT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[256])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[246])))
	ay = Fn9541(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	fJ = 198
	if ay == 0 {
		aS = fJ
		goto i
	}
	fK = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[216])))
	lY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[257])))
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
	Fn9534(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9534(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9534(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9549(m, a3, l4, l5, l6)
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
	Fn9549(m, aD, o1, o2, o3)
	a = m.M
	iz = be
	goto aA
b0:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[266])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[216])))
	mI = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[241])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[259])))
	aE = Fn9550(m, aa, f4)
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
	Fn9549(m, az, mw, mx, my)
	a = m.M
	iz = bb
	goto aA
b3:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[216])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[241])))
	aB = Fn9541(m, me)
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
	fP = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[258])))
	aA = Fn9550(m, Z, fP)
	a = m.M
	if aA != 0 {
		goto b3
	}
	fQ = Z
	goto bE
b4:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[267])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[216])))
	mi = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[241])))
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
	Fn9534(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	ml = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9534(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	mm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9534(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto bG
b2:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[216])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[241])))
	aF = Fn9541(m, mE)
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
	Fn9534(m, mK)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS
	mL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9534(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	mM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9534(m, mM)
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[236])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[215])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[263])))
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[215])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[257])))
	c3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[215])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[251])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[215])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[253])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[215])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[249])))
	c7 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[215])))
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
	nz = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[216])))
	nA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[268])))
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
	ng = Fn9551(m, gA, nf)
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
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[263])))
	bl = Fn9541(m, nJ)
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
	K = Fn9545(m, bm, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	Fn9534(m, da)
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
	L = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[216])))
	hs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hs + 1
cn:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[263])))
	aJ = Fn9541(m, nO)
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
	Fn9534(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9534(m, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	nS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9534(m, nS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	I = c9
	goto ao
bT:
	db = m.G1
	Fn9547(m, db+80974, 268, db+3069)
	a = m.M
	Fn9548(m, bk, b+52, b+56, b+72)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[263])))
	j = Fn9541(m, nW)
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
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[263])))
	k = Fn9541(m, ob)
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
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[221])))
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
	op = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[271])))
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
	aK = Fn9552(m, b+80, 5, os+ot+773, hK<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hK)>>(uint(hN)%32))&hO|(hJ<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hJ)>>(uint(hN)%32))&hO))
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
	ou = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[216])))
	ov = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[272])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[272])))
	aL = Fn9541(m, oy)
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[273])))
	aM = Fn9545(m, oA, b+44, -2147483648)
	a = m.M
	if aM == 0 {
		b1 = bn
		b2 = ad
		b3 = t
		goto H
	}
	hX = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[274])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[221])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[216])))
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[275])))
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
	bY = Fn9553(m, aL, t, n)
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
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[275])))
	aN = Fn9541(m, oI)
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[263])))
	aO = Fn9541(m, oK)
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
	N = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[216])))
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ii + 1
cA:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[263])))
	aP = Fn9541(m, oN)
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
	ae = Fn9554(m, aN, aO)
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[272])))
	dh = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[215])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[275])))
	di = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[215])))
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
	Fn9534(m, oV)
	a = m.M
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9534(m, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	oX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9534(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	oY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9549(m, bk, oY, oZ, o0)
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
	m.Env.PyErr_SetString(m, pk, pi+80969)
	a = m.M
	goto d
bc:
	i8 = 0
	goto bd
}
func Fn10795(m *base.Module) int32 {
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
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[278])))
	dD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[279])))
	dE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[280])))
	bk = Fn10834(m, b+460, b+464, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[281]))) = bk
	if bk == 0 {
		goto a
	}
	e = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	bl = Fn10834(m, b+456, b+464, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[278])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[279])))
	dT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[294])))
	bm = Fn10834(m, b+452, b+464, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[295]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[278])))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[279])))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[298])))
	bn = Fn10834(m, b+448, b+464, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[299]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[278])))
	d2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[301])))
	bo = Fn10834(m, b+444, b+464, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[302]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[278])))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[279])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[305])))
	bp = Fn10834(m, b+440, b+464, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[306]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[278])))
	ec = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[279])))
	ed = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[309])))
	bq = Fn10834(m, b+436, b+464, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[310]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[278])))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[279])))
	ei = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[313])))
	br = Fn10834(m, b+432, b+464, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[314]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[278])))
	em = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[317])))
	en = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[318])))
	bs = Fn10834(m, b+428, b+464, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[319]))) = bs
	if bs == 0 {
		goto a
	}
	l = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[324])))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	bt = Fn10834(m, b+424, b+464, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[326]))) = bt
	if bt == 0 {
		goto a
	}
	F = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329])))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[330])))
	bu = Fn10834(m, b+420, b+464, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[331]))) = bu
	if bu == 0 {
		goto a
	}
	ay = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[278])))
	eF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[334])))
	eG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[335])))
	bv = Fn10834(m, b+416, b+464, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[336]))) = bv
	if bv == 0 {
		goto a
	}
	az = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[278])))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[279])))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[338])))
	bw = Fn10834(m, b+412, b+464, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[339]))) = bw
	if bw == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eM
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bz
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eS
	bA = Fn10834(m, b+408, b+464, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348]))) = bA
	if bA == 0 {
		goto a
	}
	aA = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[278])))
	eW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[341])))
	eX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[350])))
	bB = Fn10834(m, b+404, b+464, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[351]))) = bB
	if bB == 0 {
		goto a
	}
	h = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	bC = Fn10834(m, b+400, b+464, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358]))) = bC
	if bC == 0 {
		goto a
	}
	aB = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[278])))
	fa = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[343])))
	fb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[361])))
	bD = Fn10834(m, b+396, b+464, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[362]))) = bD
	if bD == 0 {
		goto a
	}
	aC = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[278])))
	ff = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[317])))
	fg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[365])))
	bE = Fn10834(m, b+392, b+464, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[366]))) = bE
	if bE == 0 {
		goto a
	}
	aD = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[278])))
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[279])))
	fl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[369])))
	bF = Fn10834(m, b+388, b+464, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[370]))) = bF
	if bF == 0 {
		goto a
	}
	aE = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[278])))
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[279])))
	fq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[372])))
	bG = Fn10834(m, b+384, b+464, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[373]))) = bG
	if bG == 0 {
		goto a
	}
	aF = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[278])))
	fu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[279])))
	fv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[376])))
	bH = Fn10834(m, b+380, b+464, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[377]))) = bH
	if bH == 0 {
		goto a
	}
	aG = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[278])))
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[379])))
	fA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[380])))
	bI = Fn10834(m, b+376, b+464, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[381]))) = bI
	if bI == 0 {
		goto a
	}
	aH = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[278])))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[384])))
	fF = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[385])))
	bJ = Fn10834(m, b+372, b+464, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[386]))) = bJ
	if bJ == 0 {
		goto a
	}
	aI = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fG
	bK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bK
	fH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[278])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[388])))
	bL = Fn10834(m, b+368, b+464, fI, bK, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[389]))) = bL
	if bL == 0 {
		goto a
	}
	t = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	fM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[278])))
	fO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[392])))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[393])))
	bN = Fn10834(m, b+364, b+464, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394]))) = bN
	if bN == 0 {
		goto a
	}
	aJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[278])))
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[397])))
	fU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[398])))
	bO = Fn10834(m, b+360, b+464, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[399]))) = bO
	if bO == 0 {
		goto a
	}
	n = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[402])))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[403])))
	bP = Fn10834(m, b+356, b+464, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[404]))) = bP
	if bP == 0 {
		goto a
	}
	u = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[408])))
	f9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[409])))
	bQ = Fn10834(m, b+352, b+464, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[410]))) = bQ
	if bQ == 0 {
		goto a
	}
	aK = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[278])))
	gd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[405])))
	ge = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[412])))
	bR = Fn10834(m, b+348, b+464, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[413]))) = bR
	if bR == 0 {
		goto a
	}
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[278])))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[415])))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[416])))
	bS = Fn10834(m, b+344, b+464, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[417]))) = bS
	if bS == 0 {
		goto a
	}
	aM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[278])))
	gn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[419])))
	gp = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[420])))
	bT = Fn10834(m, b+340, b+464, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[421]))) = bT
	if bT == 0 {
		goto a
	}
	G = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[424])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[425])))
	bU = Fn10834(m, b+336, b+464, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[426]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[278])))
	gA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[428])))
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[429])))
	bV = Fn10834(m, b+332, b+464, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[430]))) = bV
	if bV == 0 {
		goto a
	}
	o = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gE
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bW
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	gH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[433])))
	gI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[434])))
	bX = Fn10834(m, b+328, b+464, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[435]))) = bX
	if bX == 0 {
		goto a
	}
	aN = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[278])))
	gM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[437])))
	gN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[438])))
	bY = Fn10834(m, b+324, b+464, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[439]))) = bY
	if bY == 0 {
		goto a
	}
	aO = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[278])))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[441])))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[442])))
	bZ = Fn10834(m, b+320, b+464, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[443]))) = bZ
	if bZ == 0 {
		goto a
	}
	I = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[278])))
	gX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[446])))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[447])))
	b0 = Fn10834(m, b+316, b+464, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[448]))) = b0
	if b0 == 0 {
		goto a
	}
	J = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[450])))
	g4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[451])))
	b1 = Fn10834(m, b+312, b+464, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[452]))) = b1
	if b1 == 0 {
		goto a
	}
	v = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	ha = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[454])))
	hb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[455])))
	b2 = Fn10834(m, b+308, b+464, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[456]))) = b2
	if b2 == 0 {
		goto a
	}
	aP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[278])))
	hf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[458])))
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[459])))
	b3 = Fn10834(m, b+304, b+464, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[460]))) = b3
	if b3 == 0 {
		goto a
	}
	aQ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[278])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[462])))
	hl = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[463])))
	b4 = Fn10834(m, b+300, b+464, hj, hk, hl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[464]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278])))
	hq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[466])))
	hr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[467])))
	b5 = Fn10834(m, b+296, b+464, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[468]))) = b5
	if b5 == 0 {
		goto a
	}
	aR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[278])))
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[458])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[470])))
	b6 = Fn10834(m, b+292, b+464, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[471]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hy
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b7
	hz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	hB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[473])))
	hC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[474])))
	b8 = Fn10834(m, b+288, b+464, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[475]))) = b8
	if b8 == 0 {
		goto a
	}
	L = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[278])))
	hH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[477])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[478])))
	b9 = Fn10834(m, b+284, b+464, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[479]))) = b9
	if b9 == 0 {
		goto a
	}
	N = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[278])))
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[481])))
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[482])))
	ca = Fn10834(m, b+280, b+464, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[483]))) = ca
	if ca == 0 {
		goto a
	}
	p = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hR
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cb
	hS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	hU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[485])))
	hV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[486])))
	cc = Fn10834(m, b+276, b+464, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[487]))) = cc
	if cc == 0 {
		goto a
	}
	O = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = hW
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cd
	hX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[278])))
	hZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[489])))
	h0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[490])))
	ce = Fn10834(m, b+272, b+464, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[491]))) = ce
	if ce == 0 {
		goto a
	}
	P = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[494])))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[495])))
	cf = Fn10834(m, b+268, b+464, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[496]))) = cf
	if cf == 0 {
		goto a
	}
	aS = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[278])))
	ia = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[498])))
	ib = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[499])))
	cg = Fn10834(m, b+264, b+464, h9, ia, ib, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[500]))) = cg
	if cg == 0 {
		goto a
	}
	aT = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[278])))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[502])))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[503])))
	ch = Fn10834(m, b+260, b+464, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[504]))) = ch
	if ch == 0 {
		goto a
	}
	x = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[278])))
	in = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[402])))
	io = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[508])))
	ci = Fn10834(m, b+256, b+464, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[509]))) = ci
	if ci == 0 {
		goto a
	}
	aU = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[278])))
	is = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[458])))
	it = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[511])))
	cj = Fn10834(m, b+252, b+464, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[512]))) = cj
	if cj == 0 {
		goto a
	}
	Q = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[494])))
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[515])))
	ck = Fn10834(m, b+248, b+464, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[516]))) = ck
	if ck == 0 {
		goto a
	}
	R = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[278])))
	iE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[518])))
	iF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[519])))
	cl = Fn10834(m, b+244, b+464, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[520]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[278])))
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[522])))
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[523])))
	cm = Fn10834(m, b+240, b+464, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[524]))) = cm
	if cm == 0 {
		goto a
	}
	q = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cn
	iP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	iR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[528])))
	iS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[529])))
	co = Fn10834(m, b+236, b+464, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[530]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[278])))
	iY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[535])))
	iZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[536])))
	cp = Fn10834(m, b+232, b+464, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[537]))) = cp
	if cp == 0 {
		goto a
	}
	aV = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[278])))
	i3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[539])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[540])))
	cq = Fn10834(m, b+228, b+464, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[541]))) = cq
	if cq == 0 {
		goto a
	}
	T = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i5
	cr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cr
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[278])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[544])))
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[545])))
	cs = Fn10834(m, b+224, b+464, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[546]))) = cs
	if cs == 0 {
		goto a
	}
	U = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[278])))
	je = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[548])))
	jf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[549])))
	ct = Fn10834(m, b+220, b+464, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[550]))) = ct
	if ct == 0 {
		goto a
	}
	V = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[278])))
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[553])))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[554])))
	cu = Fn10834(m, b+216, b+464, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[555]))) = cu
	if cu == 0 {
		goto a
	}
	W = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[278])))
	jq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[557])))
	jr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[558])))
	cv = Fn10834(m, b+212, b+464, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[559]))) = cv
	if cv == 0 {
		goto a
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[278])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[285])))
	jw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[561])))
	cw = Fn10834(m, b+208, b+464, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[562]))) = cw
	if cw == 0 {
		goto a
	}
	aX = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[278])))
	jA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[564])))
	jB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[565])))
	cx = Fn10834(m, b+204, b+464, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[566]))) = cx
	if cx == 0 {
		goto a
	}
	aY = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[278])))
	jF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[568])))
	jG = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[569])))
	cy = Fn10834(m, b+200, b+464, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[570]))) = cy
	if cy == 0 {
		goto a
	}
	aZ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[278])))
	jK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[572])))
	jL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[573])))
	cz = Fn10834(m, b+196, b+464, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[574]))) = cz
	if cz == 0 {
		goto a
	}
	r = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jM
	cA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cC
	jN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	jP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[576])))
	jQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[577])))
	cD = Fn10834(m, b+192, b+464, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[578]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[278])))
	jV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[580])))
	jW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[581])))
	cE = Fn10834(m, b+188, b+464, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[582]))) = cE
	if cE == 0 {
		goto a
	}
	i = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = j0
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cF
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[586])))
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[587])))
	cG = Fn10834(m, b+184, b+464, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[588]))) = cG
	if cG == 0 {
		goto a
	}
	Y = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[278])))
	j9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[590])))
	ka = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[591])))
	cH = Fn10834(m, b+180, b+464, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[592]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[278])))
	kf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[595])))
	kg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[596])))
	cI = Fn10834(m, b+176, b+464, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[597]))) = cI
	if cI == 0 {
		goto a
	}
	a0 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[278])))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[599])))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[600])))
	cJ = Fn10834(m, b+172, b+464, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[601]))) = cJ
	if cJ == 0 {
		goto a
	}
	aa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[278])))
	kq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[604])))
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[605])))
	cK = Fn10834(m, b+168, b+464, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[606]))) = cK
	if cK == 0 {
		goto a
	}
	ab = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[278])))
	kw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[608])))
	kx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[609])))
	cL = Fn10834(m, b+164, b+464, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[610]))) = cL
	if cL == 0 {
		goto a
	}
	a1 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[278])))
	kB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[612])))
	kC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[613])))
	cM = Fn10834(m, b+160, b+464, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[614]))) = cM
	if cM == 0 {
		goto a
	}
	z = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278])))
	kI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[617])))
	kJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[618])))
	cN = Fn10834(m, b+156, b+464, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[619]))) = cN
	if cN == 0 {
		goto a
	}
	ac = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[278])))
	kO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[402])))
	kP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[621])))
	cO = Fn10834(m, b+152, b+464, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[622]))) = cO
	if cO == 0 {
		goto a
	}
	a2 = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[278])))
	kT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[315])))
	kU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[624])))
	cP = Fn10834(m, b+148, b+464, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[625]))) = cP
	if cP == 0 {
		goto a
	}
	ad = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[278])))
	kZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[627])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[628])))
	cQ = Fn10834(m, b+144, b+464, kY, kZ, k0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[629]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[278])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[632])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[633])))
	cR = Fn10834(m, b+140, b+464, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[634]))) = cR
	if cR == 0 {
		goto a
	}
	ae = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[636])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[278])))
	la = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[637])))
	lb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[638])))
	cS = Fn10834(m, b+136, b+464, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[639]))) = cS
	if cS == 0 {
		goto a
	}
	af = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[278])))
	lg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[402])))
	lh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[641])))
	cT = Fn10834(m, b+132, b+464, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[642]))) = cT
	if cT == 0 {
		goto a
	}
	ag = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[278])))
	lm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[644])))
	ln = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[645])))
	cU = Fn10834(m, b+128, b+464, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[646]))) = cU
	if cU == 0 {
		goto a
	}
	a4 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[278])))
	lr = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[648])))
	ls = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[649])))
	cV = Fn10834(m, b+124, b+464, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[650]))) = cV
	if cV == 0 {
		goto a
	}
	j = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = lw
	cW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cW
	lx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	lz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[654])))
	lA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[655])))
	cX = Fn10834(m, b+120, b+464, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[656]))) = cX
	if cX == 0 {
		goto a
	}
	ah = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[278])))
	lF = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[658])))
	lG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[659])))
	cY = Fn10834(m, b+116, b+464, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[660]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[278])))
	lK = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[662])))
	lL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[663])))
	cZ = Fn10834(m, b+112, b+464, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[664]))) = cZ
	if cZ == 0 {
		goto a
	}
	ai = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[278])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[666])))
	lR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[667])))
	c0 = Fn10834(m, b+108, b+464, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[668]))) = c0
	if c0 == 0 {
		goto a
	}
	d = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = lT
	ou = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ou
	lU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[673])))
	l0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[402])))
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	c1 = Fn10834(m, b+104, b+464, l1, l0, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[675]))) = c1
	if c1 == 0 {
		goto a
	}
	s = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	l9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[658])))
	ma = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[680])))
	c2 = Fn10834(m, b+100, b+464, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[681]))) = c2
	if c2 == 0 {
		goto a
	}
	aj = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[278])))
	mf = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[402])))
	mg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[683])))
	c3 = Fn10834(m, b+96, b+464, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[684]))) = c3
	if c3 == 0 {
		goto a
	}
	ak = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[278])))
	ml = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[686])))
	mm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[687])))
	c4 = Fn10834(m, b+92, b+464, mk, ml, mm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[688]))) = c4
	if c4 == 0 {
		goto a
	}
	a6 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[278])))
	mq = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[690])))
	mr = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[691])))
	c5 = Fn10834(m, b+88, b+464, mp, mq, mr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[692]))) = c5
	if c5 == 0 {
		goto a
	}
	a7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[278])))
	mv = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[694])))
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[695])))
	c6 = Fn10834(m, b+84, b+464, mu, mv, mw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[696]))) = c6
	if c6 == 0 {
		goto a
	}
	A = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	mC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[627])))
	mD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[699])))
	c7 = Fn10834(m, b+80, b+464, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[700]))) = c7
	if c7 == 0 {
		goto a
	}
	k = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = mH
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c8
	mI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[701])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	mK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[702])))
	mL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[703])))
	c9 = Fn10834(m, b+76, b+464, mJ, mK, mL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[704]))) = c9
	if c9 == 0 {
		goto a
	}
	a8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[278])))
	mP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[706])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[707])))
	da = Fn10834(m, b+72, b+464, mO, mP, mQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[708]))) = da
	if da == 0 {
		goto a
	}
	al = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[278])))
	mV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[402])))
	mW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[710])))
	db = Fn10834(m, b+68, b+464, mU, mV, mW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[711]))) = db
	if db == 0 {
		goto a
	}
	am = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[278])))
	m1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[494])))
	m2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[713])))
	dc = Fn10834(m, b+64, b+464, m0, m1, m2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[714]))) = dc
	if dc == 0 {
		goto a
	}
	an = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[278])))
	m7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[518])))
	m8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[716])))
	dd = Fn10834(m, b+60, b+464, m6, m7, m8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[717]))) = dd
	if dd == 0 {
		goto a
	}
	ao = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[278])))
	nd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[564])))
	ne = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[720])))
	de = Fn10834(m, b+56, b+464, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[721]))) = de
	if de == 0 {
		goto a
	}
	g = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[723])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[724])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	nn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[725])))
	no = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[726])))
	df = Fn10834(m, b+52, b+464, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[727]))) = df
	if df == 0 {
		goto a
	}
	a9 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[729])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[278])))
	ns = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[730])))
	nt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[731])))
	dg = Fn10834(m, b+48, b+464, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[732]))) = dg
	if dg == 0 {
		goto a
	}
	ba = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[733])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[278])))
	nx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[734])))
	ny = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[735])))
	dh = Fn10834(m, b+44, b+464, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[736]))) = dh
	if dh == 0 {
		goto a
	}
	bb = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[737])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[278])))
	nC = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[548])))
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[738])))
	di = Fn10834(m, b+40, b+464, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[739]))) = di
	if di == 0 {
		goto a
	}
	bc = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[740])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[278])))
	nH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[568])))
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[741])))
	dj = Fn10834(m, b+36, b+464, nG, nH, nI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[742]))) = dj
	if dj == 0 {
		goto a
	}
	B = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[743])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = nK
	dk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dk
	nL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[278])))
	nN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[572])))
	nO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[745])))
	dl = Fn10834(m, b+32, b+464, nM, nN, nO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[746]))) = dl
	if dl == 0 {
		goto a
	}
	bd = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[747])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[278])))
	nS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[576])))
	nT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[748])))
	dm = Fn10834(m, b+28, b+464, nR, nS, nT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[749]))) = dm
	if dm == 0 {
		goto a
	}
	be = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[750])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[278])))
	nX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[595])))
	nY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[751])))
	dn = Fn10834(m, b+24, b+464, nW, nX, nY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[752]))) = dn
	if dn == 0 {
		goto a
	}
	C = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[753])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[754])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[755])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	n4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[756])))
	n5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[757])))
	do = Fn10834(m, b+20, b+464, n3, n4, n5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[758]))) = do
	if do == 0 {
		goto a
	}
	bf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[759])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[278])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[760])))
	oa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[761])))
	dp = Fn10834(m, b+16, b+464, n8, n9, oa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[762]))) = dp
	if dp == 0 {
		goto a
	}
	D = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[763])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[723])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = od
	oe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[764])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[278])))
	og = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[765])))
	oh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[766])))
	dq = Fn10834(m, b+12, b+464, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[767]))) = dq
	if dq == 0 {
		goto a
	}
	ap = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[768])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[278])))
	om = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[770])))
	on = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[771])))
	dr = Fn10834(m, b+8, b+464, ol, om, on, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[772]))) = dr
	if dr == 0 {
		goto a
	}
	E = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[773])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = op
	ds = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ds
	oq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[278])))
	os = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[775])))
	ot = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[776])))
	dt = Fn10834(m, b+4, b+464, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[777]))) = dt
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
