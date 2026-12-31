//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p44"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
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
	Fn780(m, ku+51439, aJ, ku+2244)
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
	od = m.Env.PyErr_Format(m, oc, kd+55781, b+240)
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
	k6 = m.Env.PyErr_Format(m, k5, k3+107006, b+208)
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
	k9 = m.Env.PyErr_Format(m, k8, eI+55781, b+224)
	a = m.M
	aU = j
	aV = ct
	aW = V
	goto h
co:
	eJ = 107542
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
	n9 = m.Env.PyErr_Format(m, n8, jY+55781, b+128)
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
	me = m.Env.PyErr_Format(m, md, gr+55781, b+176)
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
	l6 = m.Env.PyErr_Format(m, l5, l3+107006, b+144)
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
	l9 = m.Env.PyErr_Format(m, l8, gc+55781, b+160)
	a = m.M
	cP = cO
	goto G
dv:
	gd = 107542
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
	gs = 107542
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
	mC = m.Env.PyErr_Format(m, mB, hg+55781, b+80)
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
	mu = m.Env.PyErr_Format(m, mt, mr+107006, b+48)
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
	mx = m.Env.PyErr_Format(m, mw, g3+55781, b+64)
	a = m.M
	f = c
	g = cX
	h = d
	i = ab
	goto a
dI:
	g4 = 107542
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
	hh = 107542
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
	Fn780(m, bX+51439, 1356, bX+2244)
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
	nh = m.Env.PyErr_Format(m, ng, ne+107006, b+96)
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
	nk = m.Env.PyErr_Format(m, nj, iq+55781, b+112)
	a = m.M
	b0 = dl
	goto q
ei:
	ir = 107542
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
	n1 = m.Env.PyErr_Format(m, n0, jB+55781, b+32)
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
	nT = m.Env.PyErr_Format(m, nS, nQ+107006, b)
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
	nW = m.Env.PyErr_Format(m, nV, jo+55781, b+16)
	a = m.M
	t = dw
	u = af
	goto b
ew:
	jp = 107542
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
	jC = 107542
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
	jZ = 107542
	goto c4
b0:
	ke = 107542
	goto b1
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
	c7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[14]))) = l0
	bE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[15]))) = bE
	b7 = 0
	if bE != 0 {
		goto a6
	}
	d = b7
	c = b
	e = 1
a:
	pj = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[14])))
	if i6 == 0 {
		goto a7
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[15])))
	if d^1|base.B2i32(pl == 0) != 0 {
		b6 = i6
		goto a8
	}
	c4 = m.G1
	Fn1659(m, c4+43534, e, c4+2352)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[14])))
	if i7 == 0 {
		K = c
		goto e
	}
	b6 = i7
a8:
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[14]))) = 0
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
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[14])))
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
	m.Env.PyErr_SetString(m, jf, jd+103880)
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
	dc = m.Env.PyImport_AddModuleRef(m, db+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[16]))) = dc
	if dc == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	dd = m.G1
	de = m.Env.PyImport_AddModuleRef(m, dd+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[17]))) = de
	if de == 0 {
		d = b7
		c = b
		e = 1
		goto a
	}
	df = 0
	b8 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	jh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[16])))
	ji = m.Env.PyObject_SetAttrString(m, jg, b8+88690, jh)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca + 43539
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 58180
	dg = b + 80
	jk = m.Env.PyOS_snprintf(m, dg, int32(200), ca+79676, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[18]))) = dj
	if dj == 0 {
		d = di
		c = b
		e = 1
		goto a
	}
	dk = 0
	dl = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, dl+107542, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[19]))) = dm
	if dm == 0 {
		d = dk
		c = b
		e = 1
		goto a
	}
	dn = 0
	do = m.G1
	dp = m.Env.PyUnicode_FromStringAndSize(m, do+107542, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[20]))) = dp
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
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+195552+ce))))
	aC = dr
	bF = jo | 65280
	ah = ce + 1
be:
	if bF&1 == 0 {
		goto bf
	}
	jp = m.G1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp+195552+ah))))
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
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju+194768+bJ))))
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
	du = jr + 195552 + ah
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
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+195552+ah+2))))
	cg = ah + 3
	bG = jt
	ch = aR<<7&16256 + cf
	goto w
bi:
	pg = m.G1
	ph = m.G6
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	m.Env.PyErr_SetString(m, pi, pg+78180)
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
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dC+195472+bM+76))))
	dD = jy & 511
	dE = m.Env.PyBytes_FromStringAndSize(m, aQ+cm, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC+922500+bM+988))) = dE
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
	*(*int32)(unsafe.Add(a, uint32(jx+922500+bJ+220))) = bL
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz+922500+cp)))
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
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[21]))) = dL
	if dL == bN {
		d = bN
		c = b
		e = cq
		goto a
	}
	jD = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[22]))) = dM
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
	dP = Fn1646(m, 0, dO+727772, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[23]))) = dP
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
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[23])))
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
	pf = m.Env.PyErr_Format(m, pe, pc+29047, b)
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
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[24])))
	if jL == 0 {
		goto bw
	}
	cr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[14])))
	jN = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	jO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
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
	jR = m.Env.PyDict_GetItemString(m, cs, jQ+43539)
	a = m.M
	if jR != 0 {
		goto bx
	}
	dT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[14])))
	jT = m.Env.PyDict_SetItemString(m, cs, dT+43539, jS)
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
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[27])))
	ct = 0
	aD = Fn1652(m, j0, ct, ct)
	a = m.M
	if aD == ct {
		goto c
	}
	dU = 0
	dV = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[15])))
	j2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[28])))
	aE = Fn1652(m, j5, cu, cu)
	a = m.M
	if aE == 0 {
		d = bO
		c = b
		e = 2
		goto a
	}
	dY = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[15])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[29])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[30])))
	aF = Fn1652(m, ka, cv, cv)
	a = m.M
	if aF == 0 {
		d = bO
		c = b
		e = 3
		goto a
	}
	d1 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[15])))
	kc = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[29])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[31])))
	aG = Fn1652(m, kf, cw, cw)
	a = m.M
	if aG == 0 {
		d = bO
		c = b
		e = 4
		goto a
	}
	d4 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[15])))
	kh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[29])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[32])))
	aH = Fn1652(m, kk, bP, bP)
	a = m.M
	if aH == 0 {
		d = bO
		c = b
		e = 5
		goto a
	}
	d7 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[15])))
	km = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[32])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	u = 1
	kp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[29])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[33])))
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
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[15])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[34])))
	kv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[35])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[15])))
	kz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
	L = Fn1655(m, aT+727504, kw, cx, kx, ky, kz)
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
	ek = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[38])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	kH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	kI = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[15])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[40])))
	N = Fn1655(m, aU+727520, kG, cy, kH, kI, kJ)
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
	eq = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[41])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[42])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	kS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	kT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[43])))
	O = Fn1655(m, aV+727536, kQ, cz, kR, kS, kT)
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
	ew = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[44])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[45])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[15])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[46])))
	P = Fn1655(m, aW+727552, k0, cA, k1, k2, k3)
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
	eC = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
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
	la = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[48])))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	lc = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[15])))
	ld = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	Q = Fn1655(m, aX+727568, la, cB, lb, lc, ld)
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
	eI = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[50])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[51])))
	ll = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	lm = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[15])))
	ln = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[52])))
	R = Fn1655(m, aY+727584, lk, cC, ll, lm, ln)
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
	eO = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[53])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[34])))
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[18])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[15])))
	ly = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[34])))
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
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[34])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[15])))
	lD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[54])))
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
	lF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[55])))
	lG = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	lH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	lI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[56])))
	S = Fn1655(m, a0+727600, lF, 0, lG, lH, lI)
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
	cD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cD
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e9 + 1
bQ:
	fa = 0
	fb = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[15])))
	lM = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[54])))
	T = Fn1657(m, lP)
	a = m.M
	if T == 0 {
		d = u
		c = b
		e = 69
		goto a
	}
	lQ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[41])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[55])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[58])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[59])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[15])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[60])))
	al = Fn1655(m, a2+727616, lY, fo, lZ, l1, l2)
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
	l4 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[15])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[61])))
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
		b3 = l9 + 8167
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
	b3 = me + 29556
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[62])))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[14])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[15])))
	mh = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[54])))
	U = Fn1657(m, mk)
	a = m.M
	if U == 0 {
		goto A
	}
	ml = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[41])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[62])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[59])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[63])))
	mA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
	mB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	mC = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[64])))
	am = Fn1655(m, a6+727632, mz, 0, mA, mB, mC)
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
	mE = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[15])))
	mF = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[65])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f9 + 8167
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK
		mL = m.G16
		mM = *(*int32)(unsafe.Add(a, uint32(mL)))
		mN = m.Env.PyErr_Format(m, mM, f9+29047, b+16)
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
	b3 = mR + 29556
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[66])))
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[66])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[54])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[41])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[66])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[67])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[63])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	nf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	ng = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	nh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[69])))
	an = Fn1655(m, ba+727648, ne, 0, nf, ng, nh)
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
	nj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[15])))
	nk = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[68])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[54])))
	W = Fn1657(m, nn)
	a = m.M
	if W == 0 {
		d = o
		c = b
		e = 94
		goto a
	}
	no = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[41])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[68])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[70])))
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
	nw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
	nx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	ny = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[15])))
	nz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	ap = Fn1655(m, bc+727664, nw, g2, nx, ny, nz)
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
	nB = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[15])))
	nC = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[71])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	nF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	nG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	nH = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[74])))
	aq = Fn1655(m, bd+727680, nE, g6, nF, nG, nH)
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
	nJ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[15])))
	nK = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[73])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	nN = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	nO = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	nP = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	ar = Fn1655(m, be+727696, nM, ha, nN, nO, nP)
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
	nR = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[15])))
	nS = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[75])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[77])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
	nX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[78])))
	X = Fn1655(m, bf+727712, nU, 0, nV, nW, nX)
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
	cS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cS
	he = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < he {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = he + 1
cm:
	hf = 0
	hg = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[15])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[77])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[54])))
	Y = Fn1657(m, n4)
	a = m.M
	if Y == 0 {
		d = o
		c = b
		e = 184
		goto a
	}
	n5 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[47])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[77])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	od = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[35])))
	oe = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	Z = Fn1655(m, bh+727728, oc, 0, od, oe, of)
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
	cT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cT
	ht = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ht {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ht + 1
cq:
	hu = 0
	hv = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[15])))
	oj = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[80])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[54])))
	aa = Fn1657(m, om)
	a = m.M
	if aa == 0 {
		d = o
		c = b
		e = 217
		goto a
	}
	on = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[47])))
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
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[29])))
	ab = Fn1657(m, os)
	a = m.M
	if ab == 0 {
		ae = b
		af = 217
		ag = x
		goto h
	}
	ot = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[70])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[83])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[80])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
	oE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	oF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	oG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	ac = Fn1655(m, bj+727744, oD, 0, oE, oF, oG)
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
	cU = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cU
	hU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hU {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hU + 1
cA:
	hV = 0
	hW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[15])))
	oK = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[84])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = oM
	pt = *(*int64)(unsafe.Add(a, uint32(hZ)+uint32(_consts[88])))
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
	b3 = oO + 67629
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[89])))
	cZ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[14])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[15])))
	oR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[89])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[54])))
	ad = Fn1657(m, oU)
	a = m.M
	if ad == 0 {
		ae = b
		af = 241
		ag = n
		goto h
	}
	oV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[47])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[89])))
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
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[84])))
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
	o8 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[15])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[90])))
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
	m.Env.PyErr_SetString(m, pq, po+43534)
	a = m.M
	K = c
	goto e
a9:
	ja = 0
	goto ba
}
func Fn2044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lq, b, eo, lr, bJ, ep, cV, eq, cW, er, ls, lt, cX, es, cY, et int32
	var bK, lu, lv, lw, lx, ly, eu, cZ, c0, ev, lz, ew, ex, c1, aR, aS int32
	var lA, lB, lC, lD, ey, lE, aH, i, c2, ez, lF, lG, bL, aT, c3, aU int32
	var lH, c4, eA, lI, lJ, c5, eB, lK, lL, eC, eD, eE, bM, lM, eF, eG int32
	var bN, bO, c6, j, bP, bk, t, p, f, v, u, q, c, r, g, w int32
	var o, E, l, aI, e, z, y, s, lN, lO, eH, lP, c7, eI, c8, eJ int32
	var c9, eK, da, eL, eM, lQ, lR, lS, eN, eO, eP, eQ, lT, lU, lV, lW int32
	var eR, eS, lX, eT, lY, eU, lZ, l4, as, l5, eV, l6, eW, l7, l8, ae int32
	var eX, eY, eZ, l9, e0, ma, e1, mb, mc, Y, e2, e3, md, me, db, Z int32
	var e4, dc, e5, e6, e7, mf, mg, e8, e9, fa, mh, dd, bQ, fb, I, mi int32
	var fc, mj, mk, de, fd, ml, mm, mn, mo, df, fe, bR, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, aV, aW, fp, fq, d, C, fr, fs, ft, fu int32
	var fv, fw, mp, mq, aX, dg, fx, fy, fz, mr, ms, mt, mu, mv, mw, mx int32
	var my, fA, fB, mz, aY, h, fC, fD, fE, bS, aJ, mA, fF, fG, fH, fI int32
	var fJ, fK, mB, mC, mD, fL, mE, fM, fN, mF, fO, fP, fQ, mG, fR, mH int32
	var fS, mI, mJ, at, aZ, bl, mK, fT, mL, fU, mM, mN, J, fV, fW, mO int32
	var fX, mP, fY, mQ, mR, aa, fZ, mS, mT, ab, f0, dh, f1, f2, f3, mU int32
	var mV, f4, f5, f6, mW, bT, di, f7, af, mX, f8, mY, mZ, f9, m0, m1 int32
	var m2, m3, ga, gb, bU, gc, gd, ge, gf, gg, gh, m4, a0, gi, gj, bV int32
	var gk, gl, gm, gn, n, k, gp, gq, m5, m6, ag, gr, gs, gt, au, m7 int32
	var m8, m9, na, gu, gv, gw, gx, gy, nb, gz, gA, nc, nd, ne, gB, nf int32
	var gC, gD, gE, ng, nh, A, gF, gG, gH, gI, ni, gJ, gK, nj, nk, nl int32
	var gL, nm, gM, dj, nn, no, gN, gO, np, nq, gP, gQ, nr, dk, ns, bm int32
	var gR, gS, nt, nu, nv, gT, av, nw, gU, nx, gV, ny, nz, aw, gW, gX int32
	var gY, nA, nB, dl, dm, gZ, g0, g1, g2, bn, a1, g3, g4, nC, nD, aK int32
	var g5, g6, g7, g8, bW, g9, ha, nE, hb, nF, hc, nG, nH, F, hd, he int32
	var nI, hf, nJ, hg, nK, nL, a2, nM, nN, bX, hh, hi, hj, hk, hl, hm int32
	var hn, ho, nO, nP, hp, nQ, nR, hq, dn, nS, hr, bo, nT, bp, hs, ht int32
	var hu, hv, bq, hw, nU, hx, hy, nV, nW, nX, nY, nZ, bY, bZ, hz, hA int32
	var hB, b0, b1, hC, hD, hE, hF, do, dp, dq, dr, ds, dt, du, b2, hG int32
	var B, n0, n1, hH, n2, dv, n3, br, hI, hJ, n4, n5, n6, hK, ax, n7 int32
	var hL, n8, hM, n9, oa, ay, hN, hO, hP, ob, oc, dw, dx, hQ, hR, hS int32
	var hT, a3, bs, hU, hV, x, hW, hX, hY, hZ, a4, h0, h1, od, oe, of int32
	var og, h2, h3, h4, oh, dy, h5, oi, h6, az, h7, oj, ok, ol, om, on int32
	var b3, h8, h9, oo, b4, dz, ia, ib, ic, id, ie, bt, ig, ih, dA, dB int32
	var dC, op, oq, ii, ij, or, os, bu, ik, ot, ou, ah, il, im, ov, in int32
	var ow, io, ox, oy, ac, ip, iq, oz, oA, ir, b5, is, dD, it, iu, iv int32
	var iw, ix, oB, iy, oC, iz, iA, iB, oD, iC, oE, oF, dE, iD, oG, dF int32
	var oH, bv, iE, iF, oI, oJ, oK, iG, aA, oL, iH, oM, iI, oN, oO, aB int32
	var iJ, iK, iL, oP, oQ, dG, dH, iM, iN, iO, iP, bw, a5, iQ, iR, aL int32
	var iS, iT, iU, iV, b6, iW, iX, oR, iY, oS, iZ, oT, oU, G, i0, i1 int32
	var oV, i2, oW, i3, oX, oY, a6, oZ, o0, b7, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, b8, b9, je, jf, jg, o1, o2, a7, jh, ji, dI, jj int32
	var jk, jl, jm, dJ, o3, jn, bx, jo, by, jp, jq, o4, ca, jr, js, jt int32
	var ju, aF, o5, jv, o6, jw, o7, o8, ad, jx, o9, pa, cb, jy, dK, jz int32
	var jA, jB, jC, jD, jE, jF, jG, jH, pb, pc, pd, pe, pf, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, cc, jQ, jR, jS, jT, jU, jV, bz, bA, bB, bC int32
	var jW, jX, pg, dL, ph, bD, jY, jZ, pi, pj, pk, j0, aC, pl, j1, pm int32
	var j2, pn, po, aD, j3, j4, j5, pp, pq, dM, dN, j6, j7, j8, j9, a8 int32
	var bE, ka, kb, aM, kc, kd, ke, kf, cd, kg, kh, pr, ki, ps, kj, pt int32
	var pu, H, kk, kl, pv, km, pw, kn, px, py, a9, pz, pA, ce, ko, kp int32
	var kq, kr, ks, kt, ku, kv, kw, cf, kx, pB, dO, dP, dQ, dR, pC, ky int32
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, kM, aE, ba, bb, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, kN int32
	var K, L, N, O, P, Q, D, R, S, T, U, V, W, X, kO, kP int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, kQ, kR, cG, cH int32
	var cI, aN, cJ, aO, cK, cL, cM, cN, cO, aP, cP, aQ, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, ee, ef, eg, eh, ei, ej, ek, el, em, en, k0, bc int32
	var bd, aG, be, bf, bg, bh, bi, bj, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, lb, lc, ld, le, cQ, lf, lg, cR, lh, li, bF, cS, pD, pE int32
	var pF, cT, lj, lk, cU, ll, lm, ln, bG, bH int32
	var pG, pH, pI, lo, lp int64
	var pJ, pK, pL, bI float64
	_, _, _, _ = lw, nZ, pf, pF
	lq = m.G0
	b = lq - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	eo = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lr
	pG = *(*int64)(unsafe.Add(a, uint32(eo)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pG
	if l3 == 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto k
	}
	if bJ == 0 {
		goto ag
	}
	ep = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto ah
	case 2:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK + 19861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK + 29282
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, bK+106922, b+32)
	a = m.M
l:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cU == 0 {
		goto w
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ll {
		goto w
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lm
	if lm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
w:
	ln = m.G1
	Fn1914(m, ln+19833, 472, ln+2217)
	a = m.M
	bG = b
	bH = 0
m:
	m.G0 = bG + 112
	return bH
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == 0 {
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lj {
		goto l
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lk
	if lk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS + 19861
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS + 29282
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, cS+106922, b+64)
	a = m.M
	goto k
bR:
	bF = aR + 2
	goto h
bS:
	bF = aR + 3
	goto h
n:
	lE = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[93])))
	ez = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ez {
		bL = c2
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ez + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[93])))
	bL = lG
bT:
	aT = 0
	c3 = m.Env.PyList_New(m, aT)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	aU = 0
	ee = aU
	ef = aU
	eg = b
	eh = bL
	ei = aT
	ej = 475
	ek = aU
	el = aU
	em = aU
	en = aU
ai:
	k0 = m.G1
	Fn1914(m, k0+19833, ej, k0+2217)
	a = m.M
	bc = ee
	bd = ef
	aG = eg
	be = eh
	bf = ei
	bg = ek
	bh = el
	bi = em
	bj = en
aj:
	if be == 0 {
		goto x
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k1 {
		goto x
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k2
	if k2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bj == 0 {
		goto y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k3 {
		goto y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k4
	if k4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k5 {
		goto z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k6
	if k6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if bc == 0 {
		goto A
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < k7 {
		goto A
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = k8
	if k8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto B
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if bh == 0 {
		goto C
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lb {
		goto C
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lc
	if lc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
C:
	if bg == 0 {
		goto D
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ld {
		goto D
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = le
	if le != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if cQ == 0 {
		goto E
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lf {
		goto E
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lg
	if lg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	if cR == 0 {
		bG = aG
		bH = bf
		goto m
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lh {
		bG = aG
		bH = bf
		goto m
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = li
	if li != 0 {
		bG = aG
		bH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bG = aG
	bH = bf
	goto m
ak:
	eu = (2 - l2) & 3
	if eu == 0 {
		c1 = l2
		goto bV
	}
	cZ = l2
	c0 = b + 88 + l2<<2
	ev = eu
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lz == 0 {
		bF = cZ
		goto h
	}
	ew = cZ + 1
	ex = ev + -1
	if ex != 0 {
		cZ = ew
		c0 = c0 + 4
		ev = ex
		goto bW
	}
	c1 = ew
bV:
	if uint32(l2+1) < 3 {
		goto n
	}
	aR = c1
	aS = b + 88 + c1<<2
bX:
	lA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if lA == 0 {
		bF = aR
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	if lB != 0 {
		goto bY
	}
	bF = aR + 1
	goto h
bO:
	lx = m.G1
	ly = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, lx+19861)
	a = m.M
	if ly < 0 {
		goto k
	}
	goto ak
ag:
	if l2 != 2 {
		goto bQ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < es {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = es + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	goto n
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < er {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = er + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ls = m.G1
	lt = Fn2001(m, l3, ep, b+96, b+88, l2, bJ, ls+19861)
	a = m.M
	if lt < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ak
bP:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eq + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	goto ah
bY:
	lC = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if lC == 0 {
		goto bR
	}
	lD = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if lD == 0 {
		goto bS
	}
	ey = aR + 4
	if ey != 2 {
		aR = ey
		aS = aS + 16
		goto bX
	}
	goto n
bU:
	lH = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[94])))
	eA = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eA {
		c5 = c4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eA + 1
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[94])))
	c5 = lJ
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lK = m.G11
	if eB == lK {
		goto b4
	}
	lL = m.G13
	if eB != lL {
		goto b5
	}
b4:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eD {
		bO = eC
		c6 = eC
		j = aH
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eD + 1
	eE = 0
	bO = eE
	c6 = eE
	j = aH
al:
	bP = b + 100
	bk = 0
	p = bk
	v = bL
	q = bk
	r = c5
	w = c3
	E = bk
	aI = bk
	z = bk
	s = c6
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
a:
	if bO != 0 {
		goto b6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lO = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lN != lO {
		goto b7
	}
	if eH <= y {
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(lP+y<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(c7)))
	if eI < 1073741824 {
		c9 = c7
		eK = eI
		goto am
	}
	da = c7
an:
	d = da
	C = y + 1
b8:
	if t == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b9:
	if u == 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto G
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = m.G27
	mq = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[95])))
	if fw != mp {
		goto ca
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dg&1 == 0 {
		goto cb
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		h = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fx + 1
	h = aX
ao:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	fE = 478
	bS = 0
	aJ = Fn2018(m, d, bS, bS)
	a = m.M
	if aJ == bS {
		ba = bS
		bb = fE
		goto e
	}
	mA = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[96])))
	if aJ != fF {
		goto cc
	}
	fI = 0
cd:
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	mB = m.G5
	mC = m.G14
	mD = m.G26
	fL = base.B2i32(f == mD) | (base.B2i32(f == mC) | base.B2i32(f == mB))
	if fI != 0 {
		goto ce
	}
	if fL == 0 {
		goto cf
	}
	mE = m.G26
	jW = base.B2i32(f == mE)
cg:
	if jW != 0 {
		goto ch
	}
	jX = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[97])))
	dL = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[98])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bD == 0 {
		goto ci
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jY {
		aC = bD
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jY + 1
	aC = bD
ar:
	pl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[99])))
	pm = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if j2 == 0 {
		goto cj
	}
	pn = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aC, j1)
	a = m.M
	aD = pn
ck:
	j3 = 483
	if aD != 0 {
		goto cl
	}
	ky = 0
	kz = j3
	kA = aC
cm:
	kB = ky
	kC = f
	kD = kz
	kE = g
	kF = kA
cn:
	kG = kB
	kH = kC
	kI = kD
	kJ = kE
	kK = kF
co:
	kL = 0
	K = d
	L = kL
	N = c
	O = kG
	P = kH
	Q = kL
	D = h
	R = kI
	S = o
	T = e
	U = kJ
	V = j
	W = l
	X = kK
b:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto as
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	d1 = K
	d2 = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
	d8 = T
	d9 = U
	ea = X
	eb = V
	ec = W
	ed = L
cp:
	if eb == 0 {
		cG = d1
		cH = d2
		cI = b
		aN = d3
		cJ = d4
		aO = d5
		cK = aT
		cL = d6
		cM = d7
		cN = d8
		cO = d9
		aP = ea
		cP = ec
		aQ = ed
		goto H
	}
	cr = d1
	cs = d2
	ct = b
	cu = d3
	cv = d4
	cw = d5
	cx = aT
	cy = d6
	cz = d7
	cA = d8
	cB = d9
	cC = ea
	cD = eb
	cE = ec
	cF = ed
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kQ {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kR
	if kR != 0 {
		cG = cr
		cH = cs
		cI = ct
		aN = cu
		cJ = cv
		aO = cw
		cK = cx
		cL = cy
		cM = cz
		cN = cA
		cO = cB
		aP = cC
		cP = cE
		aQ = cF
		goto H
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cG = cr
	cH = cs
	cI = ct
	aN = cu
	cJ = cv
	aO = cw
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	aP = cC
	cP = cE
	aQ = cF
H:
	if aN == 0 {
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kS {
		goto I
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kT
	if kT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	if aQ == 0 {
		goto J
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kU {
		goto J
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kV
	if kV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kW {
		goto K
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kX
	if kX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aO == 0 {
		goto L
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kY {
		goto L
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kZ
	if kZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
L:
	ee = cG
	ef = cH
	eg = cI
	eh = cJ
	ei = cK
	ej = cL
	ek = cM
	el = cP
	em = cN
	en = cO
	goto ai
p:
	kN = 0
	K = cg
	L = ch
	N = ci
	O = cj
	P = ck
	Q = kN
	D = cl
	R = cm
	S = o
	T = cn
	U = co
	V = cp
	W = cq
	X = kN
	goto b
c:
	cg = ai
	ch = 0
	ci = aj
	cj = ak
	ck = al
	cl = am
	cm = an
	cn = ao
	co = ap
	cp = aq
	cq = ar
	goto p
e:
	ai = d
	aj = c
	ak = ba
	al = f
	am = h
	an = bb
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
at:
	kM = 476
	aE = 0
	if dV == aE {
		d1 = dS
		d2 = dT
		d3 = aE
		d4 = dU
		d5 = aE
		d6 = kM
		d7 = dX
		d8 = dY
		d9 = dW
		ea = aE
		eb = dZ
		ec = d0
		ed = aE
		goto cp
	}
	K = dS
	L = aE
	N = dT
	O = aE
	P = dU
	Q = aE
	D = dV
	R = kM
	S = dX
	T = dY
	U = dW
	V = dZ
	W = d0
	X = aE
	goto b
b5:
	bM = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if bM != 0 {
		goto cr
	}
	eG = 0
cs:
	bN = 0
	dS = bN
	dT = bN
	dU = bL
	dV = c5
	dW = c3
	dX = 0
	dY = bN
	dZ = eG
	d0 = bN
	goto at
cr:
	lM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lM)+112))
	if eF != 0 {
		bO = eF
		c6 = -1
		j = bM
		goto al
	}
	eG = bM
	goto cs
au:
	ba = 0
	bb = 483
	goto e
av:
	ai = d
	aj = c
	ak = cd
	al = f
	am = h
	an = kk
	ao = aM
	ap = g
	aq = j
	ar = l
	goto c
ct:
	ba = 0
	bb = 486
	goto e
o:
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto ax
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	lT = m.G26
	if f == lT {
		goto ay
	}
	lU = m.G14
	if f == lU {
		goto ay
	}
	lV = m.G5
	if f != lV {
		goto cu
	}
ay:
	lW = m.G26
	eS = base.B2i32(f == lW)
cv:
	if eS == 0 {
		goto q
	}
	lX = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[100])))
	lY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if eU == 0 {
		goto cw
	}
	lZ = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, i, eT)
	a = m.M
	as = lZ
cx:
	if as != 0 {
		goto cy
	}
	fq = 529
cz:
	ee = t
	ef = u
	eg = b
	eh = f
	ei = aT
	ej = fq
	ek = o
	el = l
	em = e
	en = g
	goto ai
b6:
	eL = m.T0[bO].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eL != 0 {
		d = eL
		C = y
		goto b8
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto o
	}
	lQ = m.G15
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = Fn1937(m, eM, lR)
	a = m.M
	if lS != 0 {
		goto cA
	}
	dS = t
	dT = u
	dU = f
	dV = c
	dW = g
	dX = o
	dY = e
	dZ = j
	d0 = l
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(c9))) = eK + 1
	da = c9
	goto an
b7:
	if eH <= y {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j+16+y<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eJ {
		da = c8
		goto an
	}
	c9 = c8
	eK = eJ
	goto am
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cu:
	eR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eR {
		eS = eR
		goto cv
	}
	fq = 528
	goto cz
f:
	fp = 0
	cr = t
	cs = u
	ct = b
	cu = fp
	cv = f
	cw = aV
	cx = aT
	cy = 529
	cz = o
	cA = e
	cB = g
	cC = aW
	cD = ae
	cE = l
	cF = fp
	goto cq
q:
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		fo = fl
		goto cB
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	fo = fn
cB:
	bc = t
	bd = u
	aG = b
	be = f
	bf = fo
	bg = o
	bh = l
	bi = e
	bj = g
	goto aj
cw:
	l4 = m.Env.PyObject_GetAttr(m, i, eT)
	a = m.M
	as = l4
	goto cx
cy:
	l5 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[101])))
	l6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if eW == 0 {
		goto cC
	}
	l7 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, as, eV)
	a = m.M
	ae = l7
cD:
	if ae != 0 {
		goto cE
	}
	eX = 0
	ai = t
	aj = u
	ak = eX
	al = f
	am = as
	an = 529
	ao = e
	ap = g
	aq = eX
	ar = l
	goto c
cC:
	l8 = m.Env.PyObject_GetAttr(m, as, eV)
	a = m.M
	ae = l8
	goto cD
cE:
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	l9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[102])))
	ma = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if e1 == 0 {
		goto cF
	}
	mb = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = mb
cG:
	if Y != 0 {
		goto cH
	}
	e2 = 0
	aV = e2
	aW = e2
	goto f
cF:
	mc = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = mc
	goto cG
cH:
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = e3 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	db = 0
	Z = m.Env.PyObject_VectorcallMethod(m, me, b+96, int32(-2147483646), db)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto M
	}
	dc = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dc
	if dc != 0 {
		e6 = dc
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5
cJ:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if Z == 0 {
		aV = db
		aW = 0
		goto f
	}
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G13
	if mf != mg {
		goto cK
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e8 <= 1073741823 {
		goto cL
	}
	I = Z
N:
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mi)+64))
	if fc == 0 {
		goto cM
	}
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+14230)
	a = m.M
	if mk != 0 {
		aV = db
		aW = I
		goto f
	}
	de = 0
	fd = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, de)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fd != 0 {
		bR = fd
		goto aA
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		aV = de
		aW = I
		goto f
	}
	mm = m.G1
	mn = m.G24
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+53211)
	a = m.M
	aV = de
	aW = I
	goto f
aB:
	if 1073741823 < dd {
		I = bQ
		goto N
	}
	fb = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		I = bQ
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	I = bQ
	goto N
cK:
	fa = m.Env.PySequence_Tuple(m, Z)
	a = m.M
	if fa != 0 {
		goto cN
	}
	ai = t
	aj = u
	ak = 0
	al = f
	am = Z
	an = 529
	ao = e
	ap = g
	aq = ae
	ar = l
	goto c
cL:
	e9 = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e9
	dd = e9
	bQ = Z
	goto aB
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = mh
	bQ = fa
	goto aB
aA:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aD
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto q
cM:
	df = 0
	fe = m.Env.PyObject_Call(m, ae, I, df)
	a = m.M
	if fe == df {
		aV = df
		aW = I
		goto f
	}
	bR = fe
	goto aA
i:
	if aY != 0 {
		h = aY
		goto ao
	}
	ai = d
	aj = c
	ak = 0
	al = f
	am = c
	an = 476
	ao = e
	ap = g
	aq = j
	ar = l
	goto c
cO:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy != 0 {
		goto cP
	}
	fB = fA
cQ:
	mz = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	aY = mz
	goto i
ca:
	mw = m.G25
	if fw != mw {
		goto cR
	}
	pJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mx = m.Env.PyFloat_FromDouble(m, base.F64_add(pJ, float64(1)))
	a = m.M
	aY = mx
	goto i
cb:
	fy = dg & 2
	fz = int32(uint32(dg) >> 3)
	if fz == 1 {
		goto cO
	}
	if fz != 2 {
		goto cS
	}
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lo = pH<<30 | pI
	if fy != 0 {
		goto cT
	}
	lp = lo
cU:
	mr = m.Env.PyLong_FromLongLong(m, lp+1)
	a = m.M
	aY = mr
	goto i
cS:
	ms = m.G27
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.T0[mu].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	aY = mv
	goto i
cT:
	lp = 0 - lo
	goto cU
cR:
	my = m.Env.PyNumber_Add(m, c, aX)
	a = m.M
	aY = my
	goto i
cP:
	fB = 0 - fA
	goto cQ
cc:
	fG = 0
	fH = m.Env.PyUnicode_Contains(m, fF, aJ)
	a = m.M
	if !(fG <= fH) {
		cg = d
		ch = fG
		ci = c
		cj = aJ
		ck = f
		cl = h
		cm = fE
		cn = e
		co = g
		cp = j
		cq = l
		goto p
	}
	fI = base.B2i32(fH != 1)
	goto cd
aE:
	pC = m.Env.PyList_Append(m, g, d)
	a = m.M
	if pC != -1 {
		p = d
		q = c
		r = h
		s = C
		t = p
		u = q
		c = r
		y = s
		goto a
	}
	goto ct
O:
	p = d
	v = dO
	q = c
	r = h
	w = dP
	E = dQ
	z = dR
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	e = z
	y = s
	goto a
ce:
	if fL == 0 {
		goto cV
	}
	mF = m.G26
	fQ = base.B2i32(f == mF)
cW:
	if fQ != 0 {
		goto cX
	}
	n = g
	k = f
P:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp + 1
cY:
	gq = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	ag = m.Env.PyObject_VectorcallMethod(m, m6, b+96, int32(-2147483646), int32(0))
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto aF
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gt = 492
	au = 0
	if ag == au {
		cc = gt
		goto r
	}
	m7 = m.G26
	if ag == m7 {
		goto aG
	}
	m8 = m.G14
	if ag == m8 {
		goto aG
	}
	m9 = m.G5
	if ag != m9 {
		goto cZ
	}
aG:
	na = m.G26
	gw = base.B2i32(ag == na)
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	if gw == 0 {
		goto c1
	}
	nb = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[94])))
	if c == gz {
		goto aI
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G27
	if gA != nc {
		goto c2
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = nd & 1
aJ:
	if du != 0 {
		goto aI
	}
	b2 = 500
	hG = m.Env.PyObject_Size(m, aH)
	a = m.M
	if hG == -1 {
		cc = b2
		goto r
	}
	B = m.Env.PyLong_FromSsize_t(m, hG+-1)
	a = m.M
	if B == 0 {
		cc = b2
		goto r
	}
	n0 = m.G5
	if B != n0 {
		goto c3
	}
	n1 = m.G5
	if c != n1 {
		goto aK
	}
	ah = 1
d:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto aL
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	if ah == 0 {
		goto c4
	}
	ov = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[106])))
	ow = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if io == 0 {
		goto c5
	}
	ox = m.T0[io].(func(*base.Module, int32, int32) int32)(m, i, in)
	a = m.M
	ac = ox
c6:
	ip = 504
	if ac == 0 {
		cc = ip
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ir = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, oA, b+96, int32(-2147483646), ir)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < is {
		goto Q
	}
	dD = is + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		iu = dD
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < it {
		goto Q
	}
	iu = it
c8:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if b5 == 0 {
		b8 = ir
		b9 = ip
		goto s
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aM:
	oB = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < iy {
		goto c9
	}
	oC = m.G5
	*(*int32)(unsafe.Add(a, uint32(oC))) = iy + 1
c9:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	iB = *(*int32)(unsafe.Add(a, uint32(j)))
	oD = m.G5
	if 1073741823 < iB {
		dE = oD
		goto aO
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iC
	oE = m.G5
	if iC != 0 {
		dE = oE
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	oF = m.G5
	dE = oF
aO:
	bc = d
	bd = c
	aG = b
	be = k
	bf = dE
	bg = o
	bh = l
	bi = e
	bj = n
	goto aj
cf:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fM <= fN {
		jW = fN
		goto cg
	}
	ba = fM
	bb = 479
	goto e
cV:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cW
	}
	ba = fO
	bb = 488
	goto e
j:
	kG = 0
	kH = bz
	kI = bA
	kJ = bB
	kK = bC
	goto co
aP:
	jV = 0
	K = d
	L = jQ
	N = c
	O = jV
	P = jR
	Q = jV
	D = h
	R = jS
	S = o
	T = e
	U = jT
	V = j
	W = l
	X = jU
	goto b
aQ:
	jQ = J
	jR = f
	jS = aZ
	jT = g
	jU = bl
	goto aP
R:
	K = d
	L = J
	N = c
	O = 0
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
cX:
	mG = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[100])))
	mH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if fS == 0 {
		goto da
	}
	mI = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, i, fR)
	a = m.M
	at = mI
db:
	aZ = 489
	bl = 0
	if at != 0 {
		goto dc
	}
	bz = f
	bA = aZ
	bB = g
	bC = bl
	goto j
da:
	mJ = m.Env.PyObject_GetAttr(m, i, fR)
	a = m.M
	at = mJ
	goto db
dc:
	mK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[101])))
	mL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fU == 0 {
		goto dd
	}
	mM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, at, fT)
	a = m.M
	J = mM
de:
	if J == 0 {
		ky = at
		kz = aZ
		kA = bl
		goto cm
	}
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[102])))
	mP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fY == 0 {
		goto df
	}
	mQ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, i, fX)
	a = m.M
	aa = mQ
dg:
	if aa == 0 {
		goto aQ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fZ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = m.Env.PyObject_VectorcallMethod(m, mT, b+96, int32(-2147483646), int32(0))
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f0 {
		goto S
	}
	dh = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		f2 = dh
		goto di
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1
di:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	if ab == 0 {
		goto aQ
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mV = m.G13
	if mU != mV {
		goto dj
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f4 <= 1073741823 {
		goto dk
	}
	af = ab
T:
	mX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mX)+64))
	if f8 == 0 {
		goto dl
	}
	mY = m.G1
	mZ = m.Env.Py_EnterRecursiveCall(m, mY+14230)
	a = m.M
	if mZ != 0 {
		goto R
	}
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, J, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f9 != 0 {
		bU = f9
		goto aS
	}
	m0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m0 != 0 {
		goto R
	}
	m1 = m.G1
	m2 = m.G24
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m.Env.PyErr_SetString(m, m3, m1+53211)
	a = m.M
	goto R
dd:
	mN = m.Env.PyObject_GetAttr(m, at, fT)
	a = m.M
	J = mN
	goto de
df:
	mR = m.Env.PyObject_GetAttr(m, i, fX)
	a = m.M
	aa = mR
	goto dg
aT:
	if 1073741823 < di {
		af = bT
		goto T
	}
	f7 = di + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f7
	if f7 != 0 {
		af = bT
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	af = bT
	goto T
dj:
	f6 = m.Env.PySequence_Tuple(m, ab)
	a = m.M
	if f6 != 0 {
		goto dm
	}
	K = d
	L = J
	N = c
	O = ab
	P = f
	Q = 0
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = bl
	goto b
dk:
	f5 = f4 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	bT = ab
	di = f5
	goto aT
dm:
	mW = *(*int32)(unsafe.Add(a, uint32(ab)))
	bT = f6
	di = mW
	goto aT
aS:
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aU
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	ge = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aV:
	gg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aW:
	m4 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[93])))
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gi + 1
dn:
	gj = 0
	bV = m.Env.PyList_New(m, gj)
	a = m.M
	if bV != 0 {
		goto do
	}
	cg = d
	ch = gj
	ci = c
	cj = a0
	ck = f
	cl = h
	cm = 490
	cn = e
	co = g
	cp = j
	cq = l
	goto p
dl:
	ga = 0
	gb = m.Env.PyObject_Call(m, J, af, ga)
	a = m.M
	if gb != 0 {
		bU = gb
		goto aS
	}
	K = d
	L = J
	N = c
	O = ga
	P = f
	Q = af
	D = h
	R = aZ
	S = o
	T = e
	U = g
	V = j
	W = l
	X = 0
	goto b
do:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		n = bV
		k = a0
		goto P
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		n = bV
		k = a0
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = bV
	k = a0
	goto P
r:
	bz = k
	bA = cc
	bB = n
	bC = au
	goto j
aY:
	jP = 0
	K = d
	L = jP
	N = c
	O = jL
	P = k
	Q = jM
	D = h
	R = jN
	S = o
	T = e
	U = n
	V = j
	W = jO
	X = jP
	goto b
aZ:
	jL = jI
	jM = jJ
	jN = jK
	jO = l
	goto aY
cZ:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if gv < gu {
		jI = gu
		jJ = ag
		jK = gt
		goto aZ
	}
	gw = gv
	goto c0
a0:
	bz = k
	bA = 495
	bB = n
	bC = au
	goto j
t:
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a1:
	ai = aF
	aj = c
	ak = a4
	al = k
	am = h
	an = 498
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a2:
	pb = *(*int32)(unsafe.Add(a, uint32(jm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pb
	pc = m.G1
	pd = m.G16
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+71878, b+16)
	a = m.M
	ai = d
	aj = c
	ak = a4
	al = k
	am = h
	an = dI
	ao = e
	ap = n
	aq = j
	ar = x
	goto c
a3:
	p = jE
	v = k
	q = c
	r = h
	w = n
	E = jF
	aI = jG
	z = jH
	s = C
	t = p
	f = v
	u = q
	c = r
	g = w
	o = E
	l = aI
	e = z
	y = s
	goto a
a4:
	if je != 0 {
		goto dp
	}
	aF = d
U:
	o5 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[100])))
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if jw == 0 {
		goto dq
	}
	o7 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, i, jv)
	a = m.M
	ad = o7
dr:
	if ad == 0 {
		goto a1
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jx {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = jx + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	cb = m.Env.PyObject_VectorcallMethod(m, pa, b+96, int32(-2147483646), int32(0))
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto V
	}
	dK = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		jA = dK
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jz {
		goto V
	}
	jA = jz
dt:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jB
	if jB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	if cb == 0 {
		goto a1
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jC {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jD
	if jD != 0 {
		p = aF
		v = k
		q = c
		r = h
		w = n
		aI = x
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		l = aI
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	jE = aF
	jF = o
	jG = x
	jH = e
	goto a3
s:
	ai = d
	aj = c
	ak = b8
	al = k
	am = h
	an = b9
	ao = e
	ap = n
	aq = j
	ar = l
	goto c
a5:
	bz = k
	bA = 508
	bB = n
	bC = au
	goto j
a6:
	ai = d
	aj = c
	ak = b6
	al = k
	am = h
	an = i0
	ao = aL
	ap = n
	aq = j
	ar = l
	goto c
a7:
	jE = d
	jF = jc
	jG = l
	jH = jd
	goto a3
g:
	ah = 0
	goto d
du:
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ah = base.B2i32(ot-ou == 0)
	goto d
u:
	ik = 0
	if bu < ik {
		jI = ik
		jJ = B
		jK = b2
		goto aZ
	}
	ah = bu
	goto d
aK:
	or = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	os = Fn2026(m, or)
	a = m.M
	bu = os
	goto u
c3:
	if c == B {
		ah = 1
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G25
	if h4 != oh {
		goto dv
	}
	bI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(dy) {
		goto dw
	}
	h5 = 1
	oi = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_eq(bI, base.F64_convert_i32_s(oi*(h5-dy&3))) != 0 {
		ah = h5
		goto d
	}
	goto g
aI:
	hH = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[97])))
	dv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dv, n3)
	a = m.M
	if br == 0 {
		goto dx
	}
	hI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hI {
		ax = br
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hI + 1
	ax = br
a8:
	n7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[110])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hM == 0 {
		goto dy
	}
	n9 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ax, hL)
	a = m.M
	ay = n9
dz:
	hN = 495
	if ay != 0 {
		goto dA
	}
	jQ = ax
	jR = k
	jS = hN
	jT = n
	jU = au
	goto aP
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gD + 1
dB:
	gE = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	A = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if A != 0 {
		goto dC
	}
	bz = k
	bA = 514
	bB = n
	bC = au
	goto j
c2:
	ne = m.G25
	if gA == ne {
		pK = *(*float64)(unsafe.Add(a, uint32(c)+8))
		du = base.F64_eq(pK, float64(0))
		goto aJ
	}
	gB = 0
	nf = m.Env.PyObject_RichCompare(m, c, gz, int32(2))
	a = m.M
	gC = Fn2026(m, nf)
	a = m.M
	if gB <= gC {
		du = gC
		goto aJ
	}
	b8 = gB
	b9 = 493
	goto s
dC:
	if o == 0 {
		goto W
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gH {
		goto W
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gI
	if gI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	ni = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[94])))
	if A == gJ {
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nj = m.G27
	if gK != nj {
		goto dD
	}
	nk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dj = nk & 1
bb:
	if dj != 0 {
		goto ba
	}
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[113])))
	if no == 0 {
		goto bc
	}
	gN = 0
	gO = 524
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[94])))
	gP = Fn2045(m, A, nq)
	a = m.M
	if gN <= gP {
		goto dE
	}
	b0 = gN
	b1 = gO
X:
	hC = b0
	hD = b1
	hE = e
dF:
	hF = 0
	do = hF
	dp = hC
	dq = k
	dr = hD
	ds = hE
	dt = hF
bd:
	K = d
	L = do
	N = c
	O = dp
	P = dq
	Q = 0
	D = h
	R = dr
	S = A
	T = ds
	U = n
	V = j
	W = l
	X = dt
	goto b
be:
	do = 0
	dp = hz
	dq = hA
	dr = hB
	ds = e
	dt = au
	goto bd
v:
	hz = 0
	hA = bY
	hB = bZ
	goto be
bf:
	bY = k
	bZ = 520
	goto v
bg:
	hC = bW
	hD = hd
	hE = aK
	goto dF
bc:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if dn == 0 {
		goto bh
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	if nS == 0 {
		goto bh
	}
	hr = m.G5
	bo = m.Env.PySlice_New(m, hr, A, hr)
	a = m.M
	if bo == 0 {
		goto bi
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bp = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	if bp == 0 {
		goto bi
	}
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hu {
		goto bk
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hv
	if hv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	bq = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bq != 0 {
		goto dG
	}
	bY = bp
	bZ = 526
	goto v
dE:
	if gP != 0 {
		goto bc
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[114])))
	hp = 0
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	Fn1948(m, nR, nP, hp)
	a = m.M
	b0 = hp
	b1 = gO
	goto X
ba:
	gQ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[97])))
	dk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[98])))
	ns = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dk, ns)
	a = m.M
	if bm == 0 {
		goto dH
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gR {
		av = bm
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gR + 1
	av = bm
bl:
	nw = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[115])))
	nx = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gV == 0 {
		goto dI
	}
	ny = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, av, gU)
	a = m.M
	aw = ny
dJ:
	gW = 520
	if aw != 0 {
		goto dK
	}
	hz = av
	hA = k
	hB = gW
	goto be
dD:
	nl = m.G25
	if gK == nl {
		pL = *(*float64)(unsafe.Add(a, uint32(A)+8))
		dj = base.F64_eq(pL, float64(0))
		goto bb
	}
	gL = 0
	nm = m.Env.PyObject_RichCompare(m, A, gJ, int32(2))
	a = m.M
	gM = Fn2026(m, nm)
	a = m.M
	if gL <= gM {
		dj = gM
		goto bb
	}
	b0 = gL
	b1 = 519
	goto X
dH:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dL
	}
	nt = m.G20
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, gS, nu)
	a = m.M
	if nv == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gT = Fn1917(m, dk)
	a = m.M
	if gT == 0 {
		goto bf
	}
	av = gT
	goto bl
dI:
	nz = m.Env.PyObject_GetAttr(m, av, gU)
	a = m.M
	aw = nz
	goto dJ
dK:
	gX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gX {
		goto bm
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gY
	if gY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bm:
	nA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nB = m.G32
	if nA == nB {
		goto dM
	}
	bn = aw
	a1 = 0
	g3 = -2147483647
	g4 = bP
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nD
	aK = Fn1906(m, bn, g4, g3)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Y:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto bn
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	bW = 0
	if aK == bW {
		b0 = bW
		b1 = gW
		goto X
	}
	if e == 0 {
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g9 {
		goto Z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ha
	if ha != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	nE = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[102])))
	nF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if hc == 0 {
		goto dO
	}
	nG = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, i, hb)
	a = m.M
	F = nG
dP:
	hd = 521
	if F == 0 {
		goto bg
	}
	he = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < he {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = he + 1
dQ:
	nI = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[100])))
	nJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if hg == 0 {
		goto dR
	}
	nK = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, i, hf)
	a = m.M
	a2 = nK
dS:
	if a2 != 0 {
		goto dT
	}
	do = F
	dp = bW
	dq = k
	dr = hd
	ds = aK
	dt = F
	goto bd
dM:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gZ {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gZ + 1
dU:
	g0 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g0 + 1
dV:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		goto bo
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	bn = dl
	a1 = dm
	g3 = 2
	g4 = b + 96
	goto dN
dO:
	nH = m.Env.PyObject_GetAttr(m, i, hb)
	a = m.M
	F = nH
	goto dP
dR:
	nL = m.Env.PyObject_GetAttr(m, i, hf)
	a = m.M
	a2 = nL
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	bX = m.Env.PyObject_VectorcallMethod(m, nN, b+96, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto bp
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hi
	if hi != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hj {
		goto bq
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hk
	if hk != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bq:
	hl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hl {
		goto br
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hm
	if hm != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	if bX == 0 {
		goto bg
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hn {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ho
	if ho != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		E = A
		z = aK
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	jc = A
	jd = aK
	goto a7
bi:
	bY = k
	bZ = 525
	goto v
bh:
	nV = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	nW = m.G1
	nX = m.G16
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_Format(m, nY, nW+71878, b)
	a = m.M
	bY = k
	bZ = 525
	goto v
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
dW:
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(nU))) = d
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		p = d
		v = bp
		q = c
		r = h
		w = bq
		E = A
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		o = E
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dO = bp
	dP = bq
	dQ = A
	dR = e
	goto O
dx:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto dX
	}
	n4 = m.G20
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hJ, n5)
	a = m.M
	if n6 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hK = Fn1917(m, dv)
	a = m.M
	if hK == 0 {
		goto a0
	}
	ax = hK
	goto a8
dy:
	oa = m.Env.PyObject_GetAttr(m, ax, hL)
	a = m.M
	ay = oa
	goto dz
dA:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bs
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	ob = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oc = m.G32
	if ob == oc {
		goto dY
	}
	a3 = 0
	bs = ay
	hU = -2147483647
	hV = bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a3
	x = Fn1906(m, bs, hV, hU)
	a = m.M
	if a3 == 0 {
		goto aa
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hW {
		goto aa
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hX
	if hX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	hY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hY {
		goto bt
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hZ
	if hZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bt:
	a4 = 0
	if x == a4 {
		b8 = a4
		b9 = hN
		goto s
	}
	if l == 0 {
		goto ab
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h0 {
		goto ab
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h1
	if h1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	od = m.G26
	if x == od {
		goto bu
	}
	oe = m.G14
	if x == oe {
		goto bu
	}
	of = m.G5
	if x != of {
		goto d0
	}
bu:
	og = m.G26
	je = base.B2i32(x == og)
	goto a4
dY:
	dw = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ + 1
d1:
	hR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hR + 1
d2:
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hS {
		goto bv
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	if hT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	a3 = dx
	bs = dw
	hU = 2
	hV = b + 96
	goto dZ
d0:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if h2 <= h3 {
		je = h3
		goto a4
	}
	cg = d
	ch = h2
	ci = c
	cj = 0
	ck = k
	cl = h
	cm = 496
	cn = e
	co = n
	cp = j
	cq = x
	goto p
dv:
	oo = m.G27
	if h4 != oo {
		goto aK
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if b4 != dz {
		goto d3
	}
	bt = int32(uint32(b4) >> 3)
d4:
	if bt == 0 {
		ah = 1
		goto d
	}
	if bt == 1 {
		goto du
	}
	ig = bt << 2
	ih = 8
	dA = c + ig + ih
	dB = bt
	dC = B + ig + ih
d5:
	op = *(*int32)(unsafe.Add(a, uint32(dA)))
	oq = *(*int32)(unsafe.Add(a, uint32(dC)))
	ii = op - oq
	if uint32(dB) < 2 {
		goto d6
	}
	ij = -4
	if ii == 0 {
		dA = dA + ij
		dB = dB + -1
		dC = dC + ij
		goto d5
	}
d6:
	ah = base.B2i32(ii == 0)
	goto d
dw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bI)<<1) {
		goto g
	}
	h6 = dy & 3
	if base.F64_ge(bI, float64(0)) == 0 {
		goto d7
	}
	if 1 < uint32(h6) {
		goto g
	}
	if base.F64_lt(bI, float64(1.073741824e+09)) != 0 {
		goto g
	}
d8:
	az = m.Env.PyObject_RichCompare(m, c, B, int32(2))
	a = m.M
	if az != 0 {
		goto d9
	}
	h7 = 0
	K = d
	L = h7
	N = c
	O = h7
	P = k
	Q = B
	D = h
	R = b2
	S = o
	T = e
	U = n
	V = j
	W = l
	X = au
	goto b
d7:
	if h6 == 0 {
		goto g
	}
	if base.F64_gt(bI, float64(-1.073741824e+09)) != 0 {
		goto g
	}
	goto d8
d9:
	oj = m.G26
	if az == oj {
		goto bw
	}
	ok = m.G14
	if az == ok {
		goto bw
	}
	ol = m.G5
	if az != ol {
		goto ea
	}
bw:
	om = m.G26
	b3 = base.B2i32(az == om)
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		bu = b3
		goto u
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		bu = b3
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	bu = b3
	goto u
ea:
	on = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	b3 = on
	goto eb
d3:
	ia = 3
	ib = b4 & ia
	if ib != dz&ia {
		ah = 0
		goto d
	}
	ic = 0
	id = 3
	ie = int32(uint32(b4) >> (uint(id) % 32))
	if base.B2i32(ie-int32(uint32(dz)>>(uint(id)%32)) != ic)&base.B2i32(ib != 1) != 0 {
		ah = ic
		goto d
	}
	bt = ie
	goto d4
c4:
	iD = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[97])))
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[98])))
	oH = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, oG, dF, oH)
	a = m.M
	if bv == 0 {
		goto ec
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iE {
		aA = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iE + 1
	aA = bv
bx:
	oL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[118])))
	oM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iI == 0 {
		goto ed
	}
	oN = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aA, iH)
	a = m.M
	aB = oN
ee:
	iJ = 508
	if aB != 0 {
		goto ef
	}
	kB = aA
	kC = k
	kD = iJ
	kE = n
	kF = au
	goto cn
c5:
	oy = m.Env.PyObject_GetAttr(m, i, in)
	a = m.M
	ac = oy
	goto c6
ec:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto eg
	}
	oI = m.G20
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, iF, oJ)
	a = m.M
	if oK == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	iG = Fn1917(m, dF)
	a = m.M
	if iG == 0 {
		goto a5
	}
	aA = iG
	goto bx
ed:
	oO = m.Env.PyObject_GetAttr(m, aA, iH)
	a = m.M
	aB = oO
	goto ee
ef:
	iK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iK {
		goto by
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iL
	if iL != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	oP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oQ = m.G32
	if oP == oQ {
		goto eh
	}
	bw = aB
	a5 = 0
	iQ = -2147483647
	iR = bP
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	aL = Fn1906(m, bw, iR, iQ)
	a = m.M
	if a5 == 0 {
		goto ac
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iS {
		goto ac
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iT
	if iT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ac:
	iU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iU {
		goto bz
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iV
	if iV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bz:
	b6 = 0
	if aL == b6 {
		b8 = b6
		b9 = iJ
		goto s
	}
	if e == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	oR = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[102])))
	oS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iZ == 0 {
		goto ej
	}
	oT = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, i, iY)
	a = m.M
	G = oT
ek:
	i0 = 509
	if G == 0 {
		goto a6
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i1 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i1 + 1
el:
	oV = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[100])))
	oW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i3 == 0 {
		goto em
	}
	oX = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, i, i2)
	a = m.M
	a6 = oX
en:
	if a6 != 0 {
		goto eo
	}
	K = d
	L = G
	N = c
	O = b6
	P = k
	Q = 0
	D = h
	R = i0
	S = o
	T = aL
	U = n
	V = j
	W = l
	X = G
	goto b
eh:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iN {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iN + 1
eq:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bA
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	bw = dG
	a5 = dH
	iQ = 2
	iR = b + 96
	goto ei
ej:
	oU = m.Env.PyObject_GetAttr(m, i, iY)
	a = m.M
	G = oU
	goto ek
em:
	oY = m.Env.PyObject_GetAttr(m, i, i2)
	a = m.M
	a6 = oY
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	b7 = m.Env.PyObject_VectorcallMethod(m, o0, b+96, int32(-2147483645), int32(0))
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i4 {
		goto bB
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i5
	if i5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bB:
	i6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i6 {
		goto bC
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i7
	if i7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bC:
	i8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bD:
	if b7 == 0 {
		goto a6
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ja {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jb
	if jb != 0 {
		p = d
		v = k
		q = c
		r = h
		w = n
		z = aL
		s = C
		t = p
		f = v
		u = q
		c = r
		g = w
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	jc = o
	jd = aL
	goto a7
dp:
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
er:
	jg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	a7 = m.Env.PyObject_VectorcallMethod(m, o2, b+96, int32(-2147483646), int32(0))
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jh {
		goto bE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ji
	if ji != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bE:
	dI = 497
	if a7 == 0 {
		goto t
	}
	jj = m.Env.PyObject_Size(m, a7)
	a = m.M
	if jj == -1 {
		jL = a4
		jM = a7
		jN = dI
		jO = x
		goto aY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jk {
		goto bF
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jl
	if jl != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(jm)+56))
	if dJ == 0 {
		goto a2
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if o3 == 0 {
		goto a2
	}
	jn = 0
	bx = m.Env.PyLong_FromSsize_t(m, jn-jj)
	a = m.M
	if bx == jn {
		goto t
	}
	jo = m.G5
	by = m.Env.PySlice_New(m, jo, bx, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jp {
		goto bG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jq
	if jq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	if by == 0 {
		goto t
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ca = m.T0[o4].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jr {
		goto bH
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = js
	if js != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bH:
	if ca == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		aF = ca
		goto U
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		aF = ca
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = ca
	goto U
dq:
	o8 = m.Env.PyObject_GetAttr(m, i, jv)
	a = m.M
	ad = o8
	goto dr
ch:
	kw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kw <= cf {
		goto aE
	}
	if cf <= kw>>1 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kx {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kx + 1
es:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf + 1
	pB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+cf<<2))) = d
	dO = f
	dP = g
	dQ = o
	dR = e
	goto O
ci:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto et
	}
	pi = m.G20
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, jZ, pj)
	a = m.M
	if pk == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	j0 = Fn1917(m, dL)
	a = m.M
	if j0 == 0 {
		goto au
	}
	aC = j0
	goto ar
cj:
	po = m.Env.PyObject_GetAttr(m, aC, j1)
	a = m.M
	aD = po
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j4 {
		goto bI
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j5
	if j5 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bI:
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G32
	if pp == pq {
		goto eu
	}
	a8 = 0
	bE = aD
	ka = -2147483647
	kb = bP
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	aM = Fn1906(m, bE, kb, ka)
	a = m.M
	if a8 == 0 {
		goto ae
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kc {
		goto ae
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kd
	if kd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ae:
	ke = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ke {
		goto bJ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kf
	if kf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bJ:
	cd = 0
	if aM == cd {
		ba = cd
		bb = j3
		goto e
	}
	if e == 0 {
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kg {
		goto af
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kh
	if kh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	pr = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[102])))
	ps = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if kj == 0 {
		goto ew
	}
	pt = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, i, ki)
	a = m.M
	H = pt
ex:
	kk = 484
	if H == 0 {
		goto av
	}
	kl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kl {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kl + 1
ey:
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[100])))
	pw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto ez
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, i, km)
	a = m.M
	a9 = px
eA:
	if a9 != 0 {
		goto eB
	}
	K = d
	L = H
	N = c
	O = cd
	P = f
	Q = H
	D = h
	R = kk
	S = o
	T = aM
	U = g
	V = j
	W = l
	X = 0
	goto b
eu:
	dM = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < j6 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = j6 + 1
eC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j7 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = j7 + 1
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j8 {
		goto bK
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j9
	if j9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	a8 = dN
	bE = dM
	ka = 2
	kb = b + 96
	goto ev
ew:
	pu = m.Env.PyObject_GetAttr(m, i, ki)
	a = m.M
	H = pu
	goto ex
ez:
	py = m.Env.PyObject_GetAttr(m, i, km)
	a = m.M
	a9 = py
	goto eA
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	ce = m.Env.PyObject_VectorcallMethod(m, pA, b+96, int32(-2147483645), int32(0))
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ko {
		goto bL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kp
	if kp != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bM
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bM:
	ks = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ks {
		goto bN
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kt
	if kt != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bN:
	if ce == 0 {
		goto av
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ku {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kv
	if kv != 0 {
		p = d
		q = c
		r = h
		z = aM
		s = C
		t = p
		u = q
		c = r
		e = z
		y = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	dO = f
	dP = g
	dQ = o
	dR = aM
	goto O
}
func Fn3379(m *base.Module, l0 int32) int32 {
	a := m.M
	var iD, b, iE, c3, iF, iG, iH, c4, c5, bG, bY, c6, c7, c8, c9, da int32
	var db, bZ, iI, iJ, iK, iL, b0, b1, dc, iM, dd, b2, iN, de, iO, df int32
	var dg, dh, di, dj, dk, dl, b3, p, a4, dm, dn, b4, iP, iQ, aI, bH int32
	var av, iR, iS, do, dp, iT, dq, dr, b5, a5, iU, iV, b6, bI, b7, b8 int32
	var bJ, bK, b9, ca, bL, cb, iW, iX, ds, dt, bM, iY, bN, du, dv, iZ int32
	var dw, dx, cc, bO, dy, dz, dA, cd, ce, dB, dC, dD, dE, dF, cf, dG int32
	var dH, i0, i1, i2, dI, i3, dJ, i4, i5, dK, a6, dL, dM, dN, dO, i6 int32
	var i7, dP, i8, i9, cg, ja, dQ, jb, jc, jd, ch, je, jf, jg, jh, ci int32
	var ji, jj, dR, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var cj, aJ, dS, dT, jx, jy, jz, dU, dV, dW, ck, jA, jB, aK, dX, jC int32
	var jD, jE, dY, dZ, bP, jF, jG, aL, d0, jH, jI, jJ, d1, d2, d3, jK int32
	var cl, jL, aw, d4, jM, d5, aM, d6, jN, jO, jP, d7, d8, d9, ea, cm int32
	var jQ, jR, jS, I, eb, ec, bQ, ed, aN, ee, jT, jU, jV, ef, eg, aO int32
	var eh, jW, jX, jY, ei, ej, ek, el, em, jZ, cn, j0, ax, en, j1, eo int32
	var aP, ep, j2, j3, j4, eq, er, es, et, a7, j5, eu, j6, aQ, bR, j7 int32
	var co, ev, aR, j8, j9, ka, ew, ex, ey, ez, eA, eB, kb, eC, kc, ay int32
	var eD, kd, eE, aS, eF, ke, kf, kg, eG, eH, eI, eJ, eK, kh, eL, ki int32
	var az, eM, kj, eN, aT, eO, kk, kl, km, eP, eQ, eR, eS, eT, kn, eU int32
	var ko, aA, eV, kp, kq, aU, eW, eX, kr, ks, kt, eY, eZ, e0, e1, e2 int32
	var ku, n, kv, aB, e3, kw, e4, aV, e5, kx, ky, kz, e6, e7, e8, e9 int32
	var fa, kA, kB, a8, kC, kD, aW, fb, fc, cp, fd, kE, kF, kG, fe, ff int32
	var kH, kI, U, kJ, fg, kK, fh, kL, kM, r, fi, fj, kN, kO, V, kP int32
	var fk, kQ, fl, kR, kS, N, fm, fn, fo, kT, kU, W, kV, fp, kW, fq int32
	var kX, kY, aC, fr, fs, aX, ft, fu, fv, fw, fx, fy, fz, fA, kZ, k0 int32
	var k1, fB, fC, k2, k3, X, k4, fD, k5, fE, k6, k7, aY, fF, fG, fH int32
	var k8, k9, Y, fI, fJ, fK, fL, fM, la, lb, lc, ld, le, lf, lg, aZ int32
	var fN, fO, fP, s, fQ, fR, lh, li, fS, fT, fU, lj, cq, bS, fV, Z int32
	var cr, fW, lk, ll, lm, fX, fY, o, ln, lo, a0, fZ, lp, lq, f0, f1 int32
	var f2, bT, f3, lr, f4, f5, ls, f6, f7, lt, cs, f8, lu, lv, lw, aD int32
	var lx, ly, a1, f9, ga, lz, gb, gc, gd, ge, gf, gg, lA, lB, lC, gh int32
	var gi, lD, lE, aa, lF, gj, lG, gk, lH, lI, a2, gl, gm, t, gn, gp int32
	var lJ, lK, gq, gr, gs, lL, ct, bU, gt, ab, gu, gv, lM, lN, lO, gw int32
	var gx, q, gy, bV, gz, lP, lQ, lR, gA, gB, lS, lT, lU, cu, gC, lV int32
	var lW, lX, a9, lY, lZ, l1, l2, ac, l3, ba, gD, gE, l4, l5, l6, gF int32
	var gG, u, gH, cv, gI, l7, l8, l9, cw, gJ, ma, mb, mc, bb, md, me int32
	var mf, mg, ad, mh, bc, gK, gL, mi, mj, mk, gM, gN, v, gO, cx, gP int32
	var ml, mm, mn, cy, gQ, mo, mp, mq, bd, mr, ms, mt, mu, ae, mv, be int32
	var gR, gS, mw, mx, my, gT, gU, w, gV, cz, gW, mz, mA, mB, cA, gX int32
	var mC, mD, mE, bf, mF, mG, mH, mI, af, mJ, bg, gY, gZ, mK, mL, mM int32
	var g0, g1, x, g2, cB, g3, mN, mO, mP, cC, g4, mQ, mR, mS, bh, mT int32
	var mU, mV, mW, ag, mX, bi, g5, g6, mY, mZ, m0, g7, g8, y, g9, cD int32
	var ha, m1, m2, m3, cE, hb, m4, m5, m6, bj, m7, m8, m9, na, ah, nb int32
	var bk, hc, hd, nc, nd, ne, he, hf, z, hg, cF, hh, nf, ng, nh, cG int32
	var hi, ni, nj, nk, bl, nl, nm, nn, no, ai, np, bm, hj, hk, nq, nr int32
	var ns, hl, hm, A, hn, cH, ho, nt, nu, nv, cI, hp, nw, nx, ny, bn int32
	var nz, nA, nB, nC, aj, nD, bo, hq, hr, nE, nF, nG, hs, ht, B, hu int32
	var cJ, hv, nH, nI, nJ, cK, hw, nK, nL, nM, bp, nN, nO, nP, nQ, ak int32
	var nR, bq, hx, hy, nS, nT, nU, hz, hA, C, hB, cL, hC, nV, nW, nX int32
	var cM, hD, nY, nZ, n0, br, n1, n2, n3, n4, al, n5, bs, hE, hF, n6 int32
	var n7, n8, hG, hH, D, hI, cN, hJ, n9, oa, ob, cO, hK, oc, od, oe int32
	var bt, of, og, oh, oi, am, oj, bu, hL, hM, ok, ol, om, hN, hO, E int32
	var hP, cP, hQ, on, oo, op, cQ, hR, oq, or, os, bv, ot, ou, ov, ow int32
	var an, ox, bw, hS, hT, oy, oz, oA, hU, hV, F, hW, cR, hX, oB, oC int32
	var oD, cS, hY, oE, oF, oG, bx, oH, oI, oJ, oK, ao, oL, by, hZ, h0 int32
	var oM, oN, oO, h1, h2, G, h3, cT, h4, oP, oQ, oR, cU, h5, oS, oT int32
	var oU, bz, oV, oW, oX, oY, ap, oZ, bA, h6, h7, o0, o1, o2, h8, h9 int32
	var H, ia, cV, ib, o3, o4, o5, cW, ic, o6, o7, o8, bB, o9, pa, pb int32
	var pc, aq, pd, bC, id, ie, pe, pf, pg, ig, ih, a3, ii, ij, ph, pi int32
	var pj, ik, il, O, P, Q, R, cX, aE, aF, J, K, L, im, S, ar int32
	var as, at, au, in, io, i, j, k, l, ip, iq, bD, bE, bF, f, g int32
	var h, ir, is, aG, aH, bW, it, iu, iv, pk, pl, pm, cY, cZ, iw, ix int32
	var c, d, e, pn, iy, po, pp, c0, iz, bX, pq, iA, iB, pr, ps, pt int32
	var pu, T, pv, pw, iC, c1, c2 int32
	var px, py, pz, pA, pB, pC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iM, le, l3, mh, mv, mJ, mX, nb, np, nD, nR, n5, oj, ox, oL, oZ
	_ = pd
	iD = m.G0
	b = iD - 272
	m.G0 = b
	iE = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[120])))
	if c3 == 0 {
		goto aR
	}
	if c3 != l0 {
		goto aS
	}
	c1 = 0
	c2 = b
D:
	m.G0 = c2 + 272
	return c1
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c4 + 1
aT:
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[120]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[121]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[120])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[121])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn3396(m, c0+77821, e, c0+2957)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[120])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[120]))) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iA {
		T = c
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iB
	if iB != 0 {
		T = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	T = c
g:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[120])))
	if pw != 0 {
		goto aX
	}
	iC = -1
aY:
	c1 = iC
	c2 = T
	goto D
aS:
	iF = m.G1
	iG = m.G6
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+105973)
	a = m.M
	c1 = -1
	c2 = b
	goto D
aU:
	c6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c6 + 1
aZ:
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[122]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[123]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[120])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[122])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+88690, iJ)
	a = m.M
	if !(db <= iK) {
		c = b
		d = db
		e = 1
		goto a
	}
	iL = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if b0&-65536 == 51314688 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(b0)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 77826
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 58180
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+79676, b+32)
	a = m.M
	dd = 1
	b2 = 0
	iN = m.Env.PyErr_WarnEx(m, b2, dc, dd)
	a = m.M
	if iN < b2 {
		c = b
		d = b2
		e = dd
		goto a
	}
a0:
	de = 0
	iO = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[124]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+107542, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[125]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+107542, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[126]))) = dl
	if dl == 0 {
		c = b
		d = dj
		e = 1
		goto a
	}
	b3 = 0
	p = m.Env.PyBytes_FromStringAndSize(m, b3, int32(2658))
	a = m.M
	if p == b3 {
		c = b
		d = b3
		e = 1
		goto a
	}
	a4 = p + 16
	dm = 0
	dn = dm
	b4 = dm
a1:
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+276704+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+276704+av))))
	*(*uint8)(unsafe.Add(a, uint32(a4+aI))) = uint8(iS)
	do = 1
	bJ = aI + do
	bK = av + do
a4:
	if 2658 <= uint32(bJ) {
		goto a5
	}
	if bH&512 == 0 {
		dn = bJ
		b4 = bK
		goto a1
	}
	aI = bJ
	bH = int32(uint32(bH) >> 1)
	av = bK
	goto a2
a5:
	if bK != 1527 {
		goto a6
	}
	b9 = 0
	ca = b9
	bL = b9
	cb = b9
a7:
	iW = m.G1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+276192+bL))))
	ds = iX & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, a4+ca, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if bM == dt {
		bN = bM
		goto E
	}
	if uint32(cb) < 9 {
		bN = bM
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bN = iY
E:
	if bN != 0 {
		goto a8
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	c = b
	d = 0
	e = 1
	goto a
a3:
	dp = av + 2
	iT = m.G1
	dq = iT + 276704 + av
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	b5 = dr & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a9
	}
	b6 = dp
	bI = a5
	b7 = b5
G:
	b8 = bI + 3
	if b8 == 0 {
		goto ba
	}
	base.MemoryCopy(m, a4+aI, a4+(aI-(b7+bI))+-3, b8)
ba:
	bJ = b8 + aI
	bK = b6
	goto a4
a9:
	if !(base.I32_extend8_s(a5) < 0) {
		b6 = dp
		bI = a5 & 31
		b7 = a5<<2&384 + b5
		goto G
	}
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+276704+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+78180)
	a = m.M
	cY = 0
	cZ = 1
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		c = b
		d = cY
		e = cZ
		goto a
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		c = b
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cY
	e = cZ
	goto a
bb:
	cc = dw
	bO = -80
bc:
	dy = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+276624+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+936692+bO+720))) = dA
	if dA != 0 {
		goto bd
	}
	cd = 0
	ce = 1
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dB {
		c = b
		d = cd
		e = ce
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dC
	if dC != 0 {
		c = b
		d = cd
		e = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = b
	d = cd
	e = ce
	goto a
a8:
	iZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iZ+936692+bL+212))) = bN
	dw = ca + ds
	dx = cb + 1
	if dx != 107 {
		ca = dw
		bL = bL + 4
		cb = dx
		goto a7
	}
	goto bb
be:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cf = 212
bf:
	dG = 0
	dH = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+936692+cf)))
	i2 = m.Env.PyObject_Hash(m, i1)
	a = m.M
	if i2 == -1 {
		c = b
		d = dG
		e = dH
		goto a
	}
	dI = cf + 4
	if dI != 720 {
		cf = dI
		goto bf
	}
	i3 = m.G1
	dJ = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[127]))) = dJ
	if dJ == 0 {
		c = b
		d = dG
		e = dH
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto d
	}
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	dK = 1
	a6 = m.Env.PyTuple_Pack(m, dK, b+16)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dL = m.G1
	dM = Fn3380(m, 0, dL+753520, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[128]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dN {
		dP = dM
		goto bh
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO
	if dO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[128])))
	dP = i7
bh:
	if dP != 0 {
		goto I
	}
bg:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto I
	}
	c = b
	d = 1
	e = dK
	goto a
bd:
	dD = bO + 4
	if dD != 0 {
		cc = cc + dz
		bO = dD
		goto bc
	}
	goto be
d:
	iv = 1
	c = b
	d = iv
	e = iv
	goto a
I:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 != 0 {
		goto d
	}
	cg = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[128])))
	dQ = Fn3380(m, ja, cg+753608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[129]))) = dQ
	if dQ != 0 {
		goto bj
	}
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto d
	}
bj:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[130])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[120])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[131])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[132])))
	jh = m.Env.PyObject_SetAttr(m, je, jf, jg)
	a = m.M
	if jh < 0 {
		goto d
	}
bk:
	ci = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ci == 0 {
		goto d
	}
	ji = m.G1
	jj = m.Env.PyDict_GetItemString(m, ci, ji+77826)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[120])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+77826, jk)
	a = m.M
	if jl < 0 {
		goto d
	}
bl:
	jm = Fn3381(m)
	a = m.M
	if jm < 0 {
		goto d
	}
	jn = Fn3382(m)
	a = m.M
	if jn < 0 {
		goto d
	}
	jo = Fn3383(m)
	a = m.M
	if jo < 0 {
		goto d
	}
	jp = Fn3384(m)
	a = m.M
	if jp < 0 {
		goto d
	}
	jq = Fn3385(m)
	a = m.M
	if jq < 0 {
		goto d
	}
	jr = Fn3386(m)
	a = m.M
	if jr < 0 {
		goto d
	}
	js = Fn3387(m)
	a = m.M
	if js < 0 {
		goto d
	}
	jt = Fn3388(m)
	a = m.M
	if jt < 0 {
		goto d
	}
	ju = Fn3389(m)
	a = m.M
	if ju < 0 {
		goto d
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[133])))
	cj = 0
	aJ = Fn3390(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[121])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[133])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, aJ)
	a = m.M
	if dS <= jz {
		goto bm
	}
	J = aJ
	K = 1
	L = dS
e:
	im = 0
	S = J
	ar = K
	as = L
	at = im
	au = im
i:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto J
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = io
	if io != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if at == 0 {
		bD = ar
		bE = as
		bF = au
		goto j
	}
	i = ar
	j = as
	k = at
	l = au
c:
	ip = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ip {
		bD = i
		bE = j
		bF = l
		goto j
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iq
	if iq != 0 {
		bD = i
		bE = j
		bF = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bD = i
	bE = j
	bF = l
j:
	if bF == 0 {
		aG = bD
		aH = bE
		goto k
	}
	f = bD
	g = bE
	h = bF
b:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		aG = f
		aH = g
		goto k
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		aG = f
		aH = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = f
	aH = g
k:
	bW = 1
	if aH == 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < it {
		c = b
		d = bW
		e = aG
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iu
	if iu != 0 {
		c = b
		d = bW
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	c = b
	d = bW
	e = aG
	goto a
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	dW = 1
	ck = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[134])))
	aK = Fn3390(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[121])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[134])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, aK)
	a = m.M
	if !(0 <= jE) {
		J = aK
		K = 2
		L = ck
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	bP = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[135])))
	aL = Fn3390(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[121])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[135])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, aL)
	a = m.M
	if !(0 <= jJ) {
		J = aL
		K = 3
		L = bP
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	d3 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[137])))
	aw = Fn3390(m, jL, b+64, cl)
	a = m.M
	if aw == 0 {
		c = b
		d = cl
		e = 4
		goto a
	}
	d4 = 4
	jM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[136])))
	aM = Fn3391(m, aw, d5)
	a = m.M
	if aM == 0 {
		J = aw
		K = d4
		L = bP
		goto e
	}
	d6 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[121])))
	jP = m.Env.PyDict_SetItem(m, jO, d5, aM)
	a = m.M
	if jP < d6 {
		O = aw
		P = d4
		Q = d6
		R = aM
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	cm = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[140])))
	I = Fn3390(m, jS, b+64, 2)
	a = m.M
	if I != 0 {
		goto bn
	}
	c = b
	d = cl
	e = 5
	goto a
h:
	J = aE
	K = aF
	L = 0
	goto e
l:
	J = cX
	K = 31
	L = 0
	goto e
f:
	S = O
	ar = P
	as = Q
	at = R
	au = 0
	goto i
bn:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[139])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[138])))
	aN = Fn3391(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[121])))
	jV = m.Env.PyDict_SetItem(m, jU, ed, aN)
	a = m.M
	if jV < ee {
		O = I
		P = bQ
		Q = ee
		R = aN
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ef {
		goto P
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	aO = Fn3391(m, I, ec)
	a = m.M
	if aO == 0 {
		aE = I
		aF = bQ
		goto h
	}
	eh = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[121])))
	jY = m.Env.PyDict_SetItem(m, jX, ec, aO)
	a = m.M
	if jY < eh {
		O = I
		P = bQ
		Q = eh
		R = aO
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	em = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[142])))
	ax = Fn3390(m, j0, b+64, cn)
	a = m.M
	if ax == 0 {
		c = b
		d = cn
		e = 6
		goto a
	}
	en = 6
	j1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[141])))
	aP = Fn3391(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[121])))
	j4 = m.Env.PyDict_SetItem(m, j3, eo, aP)
	a = m.M
	if j4 < ep {
		O = ax
		P = en
		Q = ep
		R = aP
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	a7 = m.G1
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
	aQ = Fn3390(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pC
	co = 0
bo:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+co)))
	aR = Fn3391(m, aQ, ev)
	a = m.M
	if aR == 0 {
		goto U
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[121])))
	ka = m.Env.PyDict_SetItem(m, j9, ev, aR)
	a = m.M
	if ka < 0 {
		goto U
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
V:
	ey = co + 4
	if ey != 28 {
		co = ey
		goto bo
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ez {
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eA
	if eA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	eB = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[148])))
	ay = Fn3390(m, kc, b+64, eC)
	a = m.M
	if ay != 0 {
		goto bp
	}
	c = b
	d = eC
	e = 17
	goto a
U:
	O = aQ
	P = 7
	Q = 0
	R = aR
	goto f
bp:
	eD = 17
	kd = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[147])))
	aS = Fn3391(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[121])))
	kg = m.Env.PyDict_SetItem(m, kf, eE, aS)
	a = m.M
	if kg < eF {
		O = ay
		P = eD
		Q = eF
		R = aS
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	eK = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[150])))
	az = Fn3390(m, ki, b+64, eL)
	a = m.M
	if az == 0 {
		c = b
		d = eL
		e = 18
		goto a
	}
	eM = 18
	kj = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[149])))
	aT = Fn3391(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[121])))
	km = m.Env.PyDict_SetItem(m, kl, eN, aT)
	a = m.M
	if km < eO {
		O = az
		P = eM
		Q = eO
		R = aT
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aa:
	eT = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[152])))
	aA = Fn3390(m, ko, b+64, eU)
	a = m.M
	if aA == 0 {
		c = b
		d = eU
		e = 19
		goto a
	}
	eV = 19
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[151])))
	aU = Fn3391(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[121])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[153])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, aU)
	a = m.M
	if kt < eW {
		O = aA
		P = eV
		Q = eW
		R = aU
		goto f
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e0 {
		goto ac
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1
	if e1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	e2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[155])))
	aB = Fn3390(m, kv, b+64, n)
	a = m.M
	if aB == 0 {
		c = b
		d = n
		e = 20
		goto a
	}
	e3 = 20
	kw = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[154])))
	aV = Fn3391(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[121])))
	kz = m.Env.PyDict_SetItem(m, ky, e4, aV)
	a = m.M
	if kz < e5 {
		O = aB
		P = e3
		Q = e5
		R = aV
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	fa = 22
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[145])))
	a8 = Fn3392(m, kB)
	a = m.M
	if a8 == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	aW = Fn3393(m, a8, b+68, -2147483647)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		goto af
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fc
	if fc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	if aW == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	cp = 0
	fd = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[121])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[156])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aW)
	a = m.M
	if !(cp <= kG) {
		J = aW
		K = 22
		L = cp
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[134])))
	U = Fn3392(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[157])))
	kK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fh == 0 {
		goto bq
	}
	kL = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, U, fg)
	a = m.M
	r = kL
br:
	if r != 0 {
		goto bs
	}
	J = U
	K = 26
	L = cp
	goto e
bq:
	kM = m.Env.PyObject_GetAttr(m, U, fg)
	a = m.M
	r = kM
	goto br
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[133])))
	V = Fn3392(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[158])))
	kQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fl == 0 {
		goto bt
	}
	kR = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, V, fk)
	a = m.M
	N = kR
bu:
	if N != 0 {
		goto bv
	}
	fm = 0
	S = V
	ar = 27
	as = fm
	at = fm
	au = r
	goto i
bt:
	kS = m.Env.PyObject_GetAttr(m, V, fk)
	a = m.M
	N = kS
	goto bu
bv:
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[133])))
	W = Fn3392(m, kU)
	a = m.M
	if W == 0 {
		i = 28
		j = 0
		k = N
		l = r
		goto c
	}
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[147])))
	kW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if fq == 0 {
		goto bw
	}
	kX = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, W, fp)
	a = m.M
	aC = kX
bx:
	if aC != 0 {
		goto by
	}
	S = W
	ar = 28
	as = 0
	at = N
	au = r
	goto i
bw:
	kY = m.Env.PyObject_GetAttr(m, W, fp)
	a = m.M
	aC = kY
	goto bx
by:
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aX == 0 {
		i = 26
		j = aC
		k = N
		l = r
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	fx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	fz = 0
	fA = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[121])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[159])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aX)
	a = m.M
	if !(fz <= k1) {
		J = aX
		K = 25
		L = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[153])))
	X = Fn3392(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[160])))
	k5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if fE == 0 {
		goto bz
	}
	k6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, X, fD)
	a = m.M
	aY = k6
bA:
	if aY != 0 {
		goto bB
	}
	fF = 0
	i = 31
	j = fF
	k = X
	l = fF
	goto c
bz:
	k7 = m.Env.PyObject_GetAttr(m, X, fD)
	a = m.M
	aY = k7
	goto bA
bB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	Y = Fn3393(m, aY, b+68, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ap
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ap:
	if Y == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+56))
	if fL == 0 {
		goto bC
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM != 0 {
		goto bD
	}
bC:
	la = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = la
	lb = m.G1
	lc = m.G16
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, lb+71878, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[162])))
	aZ = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, Y, lg)
	a = m.M
	if aZ == 0 {
		cX = Y
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fP = 31
	s = Fn3394(m, aZ)
	a = m.M
	if s == 0 {
		f = fP
		g = 0
		h = aZ
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	lh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	li = m.G13
	if lh != li {
		goto bE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if fS <= 1073741823 {
		goto bF
	}
	Z = s
m:
	cr = 0
	fW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[121])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[163])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, Z)
	a = m.M
	if lm < cr {
		f = fP
		g = cr
		h = Z
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto bG
	}
	c = b
	d = n
	e = 35
	goto a
at:
	if 1073741823 < cq {
		Z = bS
		goto m
	}
	fV = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		Z = bS
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = bS
	goto m
bE:
	fU = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if fU == 0 {
		cX = s
		goto l
	}
	lj = *(*int32)(unsafe.Add(a, uint32(s)))
	cq = lj
	bS = fU
	goto at
bF:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	cq = fT
	bS = s
	goto at
bG:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[139])))
	a0 = Fn3392(m, lo)
	a = m.M
	if a0 == 0 {
		f = 35
		g = cr
		h = o
		goto b
	}
	fZ = 0
	lp = m.G11
	lq = m.Env.PyDict_SetItem(m, o, a0, lp)
	a = m.M
	if !(fZ <= lq) {
		S = a0
		ar = 35
		as = fZ
		at = 0
		au = o
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto au
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	f2 = 0
	bT = 35
	f3 = m.G11
	lr = m.Env.PyDict_SetItem(m, o, f3, f3)
	a = m.M
	if lr < f2 {
		f = bT
		g = f2
		h = o
		goto b
	}
	f4 = 0
	f5 = m.G13
	ls = m.Env.PyDict_SetItem(m, o, f5, f5)
	a = m.M
	if ls < f4 {
		f = bT
		g = f4
		h = o
		goto b
	}
	f6 = 0
	f7 = m.G44
	lt = m.Env.PyDict_SetItem(m, o, f7, f7)
	a = m.M
	if lt < f6 {
		f = bT
		g = f6
		h = o
		goto b
	}
	cs = 0
	f8 = m.G45
	lu = m.Env.PyDict_SetItem(m, o, f8, f8)
	a = m.M
	if lu < cs {
		f = bT
		g = cs
		h = o
		goto b
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[136])))
	aD = Fn3392(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[136])))
	a1 = Fn3392(m, ly)
	a = m.M
	if a1 == 0 {
		f9 = 0
		S = aD
		ar = 40
		as = f9
		at = f9
		au = o
		goto i
	}
	ga = 0
	lz = m.Env.PyDict_SetItem(m, o, aD, a1)
	a = m.M
	if !(ga <= lz) {
		S = aD
		ar = 35
		as = a1
		at = ga
		au = o
		goto i
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	gf = 0
	gg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[121])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[164])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, o)
	a = m.M
	if !(gf <= lC) {
		f = 34
		g = gf
		h = o
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[164])))
	aa = Fn3392(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[165])))
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if gk == 0 {
		goto bH
	}
	lH = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, aa, gj)
	a = m.M
	a2 = lH
bI:
	if a2 != 0 {
		goto bJ
	}
	J = aa
	K = 43
	L = 0
	goto e
bH:
	lI = m.Env.PyObject_GetAttr(m, aa, gj)
	a = m.M
	a2 = lI
	goto bI
bJ:
	gl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn3393(m, a2, b+68, -2147483648)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
az:
	if t == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lK = m.G13
	if lJ != lK {
		goto bK
	}
	gq = *(*int32)(unsafe.Add(a, uint32(t)))
	if gq <= 1073741823 {
		goto bL
	}
	ab = t
n:
	gu = 0
	gv = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[121])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[166])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ab)
	a = m.M
	if gu <= lO {
		goto bM
	}
	i = 43
	j = 0
	k = ab
	l = gu
	goto c
aA:
	if 1073741823 < ct {
		ab = bU
		goto n
	}
	gt = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		ab = bU
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ab = bU
	goto n
bK:
	gs = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if gs != 0 {
		goto bN
	}
	f = 43
	g = 0
	h = t
	goto b
bL:
	gr = gq + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = gr
	ct = gr
	bU = t
	goto aA
bN:
	lL = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = lL
	bU = gs
	goto aA
bM:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = b
		d = n
		e = 47
		goto a
	}
	gy = 0
	bV = 47
	gz = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[167])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[168])))
	lR = m.Env.PyDict_SetItem(m, q, lP, lQ)
	a = m.M
	if !(gy <= lR) {
		i = bV
		j = 0
		k = q
		l = gy
		goto c
	}
	gA = 0
	gB = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[169])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[170])))
	lU = m.Env.PyDict_SetItem(m, q, lS, lT)
	a = m.M
	if !(gA <= lU) {
		i = bV
		j = 0
		k = q
		l = gA
		goto c
	}
	cu = 0
	gC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[171])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[172])))
	lX = m.Env.PyDict_SetItem(m, q, lV, lW)
	a = m.M
	if !(cu <= lX) {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	a9 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[174])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[175])))
	ac = Fn3395(m, a9+753280, lY, lZ, l1, l2)
	a = m.M
	if ac == 0 {
		i = bV
		j = cu
		k = q
		l = 0
		goto c
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = q
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba + 1
	if ba == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	gD = 0
	gE = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[121])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[173])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ac)
	a = m.M
	if !(gD <= l6) {
		f = 47
		g = gD
		h = ac
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gF {
		goto aC
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	if gG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = n
		e = 58
		goto a
	}
	gH = 0
	cv = 58
	gI = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[176])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[177])))
	l9 = m.Env.PyDict_SetItem(m, u, l7, l8)
	a = m.M
	if l9 < gH {
		f = cv
		g = gH
		h = u
		goto b
	}
	cw = 0
	gJ = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[171])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[178])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[179])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[121])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[180])))
	ad = Fn3395(m, bb+753296, md, me, mf, mg)
	a = m.M
	if ad == 0 {
		f = cv
		g = cw
		h = u
		goto b
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = u
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
	if bc == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	gK = 0
	gL = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[121])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[179])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ad)
	a = m.M
	if !(gK <= mk) {
		i = 58
		j = 0
		k = ad
		l = gK
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto aD
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gN
	if gN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = b
		d = n
		e = 64
		goto a
	}
	gO = 0
	cx = 64
	gP = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[176])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[177])))
	mn = m.Env.PyDict_SetItem(m, v, ml, mm)
	a = m.M
	if !(gO <= mn) {
		i = cx
		j = 0
		k = v
		l = gO
		goto c
	}
	cy = 0
	gQ = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[171])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[178])))
	mq = m.Env.PyDict_SetItem(m, v, mo, mp)
	a = m.M
	if !(cy <= mq) {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	bd = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[174])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[121])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	ae = Fn3395(m, bd+753312, mr, ms, mt, mu)
	a = m.M
	if ae == 0 {
		i = cx
		j = cy
		k = v
		l = 0
		goto c
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = v
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be + 1
	if be == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	gR = 0
	gS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[121])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[181])))
	my = m.Env.PyDict_SetItem(m, mw, mx, ae)
	a = m.M
	if !(gR <= my) {
		f = 64
		g = gR
		h = ae
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gT {
		goto aE
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gU
	if gU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c = b
		d = n
		e = 80
		goto a
	}
	gV = 0
	cz = 80
	gW = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[183])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[168])))
	mB = m.Env.PyDict_SetItem(m, w, mz, mA)
	a = m.M
	if mB < gV {
		f = cz
		g = gV
		h = w
		goto b
	}
	cA = 0
	gX = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[171])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[178])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[184])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[174])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[121])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[185])))
	af = Fn3395(m, bf+753328, mF, mG, mH, mI)
	a = m.M
	if af == 0 {
		f = cz
		g = cA
		h = w
		goto b
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = w
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg + 1
	if bg == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	gY = 0
	gZ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[121])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[184])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, af)
	a = m.M
	if !(gY <= mM) {
		i = 80
		j = 0
		k = af
		l = gY
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = n
		e = 84
		goto a
	}
	g2 = 0
	cB = 84
	g3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[176])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[177])))
	mP = m.Env.PyDict_SetItem(m, x, mN, mO)
	a = m.M
	if !(g2 <= mP) {
		i = cB
		j = 0
		k = x
		l = g2
		goto c
	}
	cC = 0
	g4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[171])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[178])))
	mS = m.Env.PyDict_SetItem(m, x, mQ, mR)
	a = m.M
	if !(cC <= mS) {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	bh = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[186])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[174])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[121])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[187])))
	ag = Fn3395(m, bh+753344, mT, mU, mV, mW)
	a = m.M
	if ag == 0 {
		i = cB
		j = cC
		k = x
		l = 0
		goto c
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = x
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
	if bi == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	g5 = 0
	g6 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[121])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[186])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, ag)
	a = m.M
	if !(g5 <= m0) {
		f = 84
		g = g5
		h = ag
		goto b
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g7 {
		goto aG
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g8
	if g8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aG:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = n
		e = 92
		goto a
	}
	g9 = 0
	cD = 92
	ha = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[176])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[177])))
	m3 = m.Env.PyDict_SetItem(m, y, m1, m2)
	a = m.M
	if m3 < g9 {
		f = cD
		g = g9
		h = y
		goto b
	}
	cE = 0
	hb = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[171])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[178])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[188])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[174])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[121])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	ah = Fn3395(m, bj+753360, m7, m8, m9, na)
	a = m.M
	if ah == 0 {
		f = cD
		g = cE
		h = y
		goto b
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = y
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk + 1
	if bk == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	hc = 0
	hd = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[121])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[188])))
	ne = m.Env.PyDict_SetItem(m, nc, nd, ah)
	a = m.M
	if !(hc <= ne) {
		i = 92
		j = 0
		k = ah
		l = hc
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		c = b
		d = n
		e = 108
		goto a
	}
	hg = 0
	cF = 108
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[176])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[168])))
	nh = m.Env.PyDict_SetItem(m, z, nf, ng)
	a = m.M
	if !(hg <= nh) {
		i = cF
		j = 0
		k = z
		l = hg
		goto c
	}
	cG = 0
	hi = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[171])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[178])))
	nk = m.Env.PyDict_SetItem(m, z, ni, nj)
	a = m.M
	if !(cG <= nk) {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[190])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[174])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[121])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[191])))
	ai = Fn3395(m, bl+753376, nl, nm, nn, no)
	a = m.M
	if ai == 0 {
		i = cF
		j = cG
		k = z
		l = 0
		goto c
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = z
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	if bm == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	hj = 0
	hk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[121])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[190])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, ai)
	a = m.M
	if !(hj <= ns) {
		f = 108
		g = hj
		h = ai
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto aI
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = b
		d = n
		e = 113
		goto a
	}
	hn = 0
	cH = 113
	ho = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[176])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[177])))
	nv = m.Env.PyDict_SetItem(m, A, nt, nu)
	a = m.M
	if nv < hn {
		f = cH
		g = hn
		h = A
		goto b
	}
	cI = 0
	hp = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[171])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[178])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[192])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[174])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[121])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[193])))
	aj = Fn3395(m, bn+753392, nz, nA, nB, nC)
	a = m.M
	if aj == 0 {
		f = cH
		g = cI
		h = A
		goto b
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	hq = 0
	hr = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[121])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[192])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aj)
	a = m.M
	if !(hq <= nG) {
		i = 113
		j = 0
		k = aj
		l = hq
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hs {
		goto aJ
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ht
	if ht != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = b
		d = n
		e = 134
		goto a
	}
	hu = 0
	cJ = 134
	hv = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[176])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[168])))
	nJ = m.Env.PyDict_SetItem(m, B, nH, nI)
	a = m.M
	if !(hu <= nJ) {
		i = cJ
		j = 0
		k = B
		l = hu
		goto c
	}
	cK = 0
	hw = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[171])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[178])))
	nM = m.Env.PyDict_SetItem(m, B, nK, nL)
	a = m.M
	if !(cK <= nM) {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	bp = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[194])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[174])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[121])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[195])))
	ak = Fn3395(m, bp+753408, nN, nO, nP, nQ)
	a = m.M
	if ak == 0 {
		i = cJ
		j = cK
		k = B
		l = 0
		goto c
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = B
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq + 1
	if bq == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	hx = 0
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[121])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[194])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, ak)
	a = m.M
	if !(hx <= nU) {
		f = 134
		g = hx
		h = ak
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto aK
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		c = b
		d = n
		e = 145
		goto a
	}
	hB = 0
	cL = 145
	hC = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[176])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[168])))
	nX = m.Env.PyDict_SetItem(m, C, nV, nW)
	a = m.M
	if nX < hB {
		f = cL
		g = hB
		h = C
		goto b
	}
	cM = 0
	hD = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[171])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[178])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[196])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[174])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[197])))
	al = Fn3395(m, br+753424, n1, n2, n3, n4)
	a = m.M
	if al == 0 {
		f = cL
		g = cM
		h = C
		goto b
	}
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = C
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
	if bs == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	hE = 0
	hF = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[121])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[196])))
	n8 = m.Env.PyDict_SetItem(m, n6, n7, al)
	a = m.M
	if !(hE <= n8) {
		i = 145
		j = 0
		k = al
		l = hE
		goto c
	}
	hG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hG {
		goto aL
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hH
	if hH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		c = b
		d = n
		e = 156
		goto a
	}
	hI = 0
	cN = 156
	hJ = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[176])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[168])))
	ob = m.Env.PyDict_SetItem(m, D, n9, oa)
	a = m.M
	if !(hI <= ob) {
		i = cN
		j = 0
		k = D
		l = hI
		goto c
	}
	cO = 0
	hK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[171])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[178])))
	oe = m.Env.PyDict_SetItem(m, D, oc, od)
	a = m.M
	if !(cO <= oe) {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	bt = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[198])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[174])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[199])))
	am = Fn3395(m, bt+753440, of, og, oh, oi)
	a = m.M
	if am == 0 {
		i = cN
		j = cO
		k = D
		l = 0
		goto c
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = D
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu + 1
	if bu == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	hL = 0
	hM = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[121])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[198])))
	om = m.Env.PyDict_SetItem(m, ok, ol, am)
	a = m.M
	if !(hL <= om) {
		f = 156
		g = hL
		h = am
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hN {
		goto aM
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hO
	if hO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		c = b
		d = n
		e = 171
		goto a
	}
	hP = 0
	cP = 171
	hQ = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[176])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[168])))
	op = m.Env.PyDict_SetItem(m, E, on, oo)
	a = m.M
	if op < hP {
		f = cP
		g = hP
		h = E
		goto b
	}
	cQ = 0
	hR = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[171])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[178])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[200])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[174])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[121])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[201])))
	an = Fn3395(m, bv+753456, ot, ou, ov, ow)
	a = m.M
	if an == 0 {
		f = cP
		g = cQ
		h = E
		goto b
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = E
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw + 1
	if bw == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	hS = 0
	hT = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[121])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[200])))
	oA = m.Env.PyDict_SetItem(m, oy, oz, an)
	a = m.M
	if !(hS <= oA) {
		i = 171
		j = 0
		k = an
		l = hS
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hU {
		goto aN
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hV
	if hV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		c = b
		d = n
		e = 186
		goto a
	}
	hW = 0
	cR = 186
	hX = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[202])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[168])))
	oD = m.Env.PyDict_SetItem(m, F, oB, oC)
	a = m.M
	if !(hW <= oD) {
		i = cR
		j = 0
		k = F
		l = hW
		goto c
	}
	cS = 0
	hY = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[171])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[178])))
	oG = m.Env.PyDict_SetItem(m, F, oE, oF)
	a = m.M
	if !(cS <= oG) {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	bx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[203])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[174])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[121])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[204])))
	ao = Fn3395(m, bx+753472, oH, oI, oJ, oK)
	a = m.M
	if ao == 0 {
		i = cR
		j = cS
		k = F
		l = 0
		goto c
	}
	oL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = F
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	hZ = 0
	h0 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[121])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[203])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, ao)
	a = m.M
	if !(hZ <= oO) {
		f = 186
		g = hZ
		h = ao
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h1 {
		goto aO
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h2
	if h2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		c = b
		d = n
		e = 198
		goto a
	}
	h3 = 0
	cT = 198
	h4 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[167])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[168])))
	oR = m.Env.PyDict_SetItem(m, G, oP, oQ)
	a = m.M
	if oR < h3 {
		f = cT
		g = h3
		h = G
		goto b
	}
	cU = 0
	h5 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[171])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[178])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[205])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[121])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[206])))
	ap = Fn3395(m, bz+753488, oV, oW, oX, oY)
	a = m.M
	if ap == 0 {
		f = cT
		g = cU
		h = G
		goto b
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	h6 = 0
	h7 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[121])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[205])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, ap)
	a = m.M
	if !(h6 <= o2) {
		i = 198
		j = 0
		k = ap
		l = h6
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		goto aP
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = h9
	if h9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		c = b
		d = n
		e = 210
		goto a
	}
	ia = 0
	cV = 210
	ib = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[176])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[168])))
	o5 = m.Env.PyDict_SetItem(m, H, o3, o4)
	a = m.M
	if !(ia <= o5) {
		i = cV
		j = 0
		k = H
		l = ia
		goto c
	}
	cW = 0
	ic = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[171])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[178])))
	o8 = m.Env.PyDict_SetItem(m, H, o6, o7)
	a = m.M
	if !(cW <= o8) {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	bB = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[207])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[174])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[208])))
	aq = Fn3395(m, bB+753504, o9, pa, pb, pc)
	a = m.M
	if aq == 0 {
		i = cV
		j = cW
		k = H
		l = 0
		goto c
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	id = 0
	ie = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[121])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[207])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aq)
	a = m.M
	if !(id <= pg) {
		f = 210
		g = id
		h = aq
		goto b
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		goto aQ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aQ:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto d
	}
	ii = 0
	ij = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[121])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[209])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, a3)
	a = m.M
	if !(ii <= pj) {
		f = 1
		g = ii
		h = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ik {
		T = b
		goto g
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = il
	if il != 0 {
		T = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	T = b
	goto g
aV:
	pr = m.Env.PyErr_Occurred(m)
	a = m.M
	if pr != 0 {
		T = c
		goto g
	}
	ps = m.G1
	pt = m.G3
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+77821)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, iP, b, iQ, N, bq, br, ci, bs, iR, iS, iT, iU, bt, cj, iV int32
	var iW, ck, iX, iY, iZ, i0, cl, i1, i2, i3, bu, cm, i4, i5, cn, i6 int32
	var i7, i8, i9, co, ja, jb, jc, jd, cp, je, jf, jg, jh, cq, ji, jj int32
	var jk, jl, cr, jm, jn, jo, jp, cs, jq, jr, js, bv, ct, jt, ju, cu int32
	var jv, jw, jx, jy, cv, jz, jA, jB, jC, cw, jD, jE, jF, jG, cx, jH int32
	var jI, jJ, jK, cy, jL, jM, jN, bw, cz, cA, a0, cB, bx, cC, jO, cD int32
	var jP, cE, by, cF, jQ, cG, jR, cH, bz, jS, a1, jT, jU, jV, a2, cI int32
	var jW, jX, bA, cJ, jY, jZ, cK, j0, j1, j2, j3, cL, j4, j5, j6, bB int32
	var cM, j7, j8, cN, j9, ka, kb, kc, cO, kd, ke, kf, kg, cP, kh, ki int32
	var kj, kk, cQ, kl, km, kn, ko, cR, kp, kq, kr, ks, cS, kt, ku, kv int32
	var bC, cT, kw, kx, cU, ky, kz, kA, kB, cV, kC, kD, kE, kF, cW, kG int32
	var kH, kI, kJ, cX, kK, kL, kM, kN, cY, kO, kP, kQ, bD, cZ, c0, a3 int32
	var c1, bE, c2, kR, c3, kS, c4, bF, c5, kT, c6, kU, c7, O, ax, a4 int32
	var c8, c9, da, db, P, dc, dd, de, df, kV, kW, kX, v, w, dg, x int32
	var y, f, c, kY, bG, kZ, ay, dh, a5, k0, k1, k2, bH, a6, di, dj int32
	var dk, dl, dm, k3, k4, k5, dn, z, k6, k7, bI, bJ, do, dp, dq, dr int32
	var ai, az, ds, dt, du, a7, dv, dw, dx, dy, dz, dA, k8, k9, dB, la int32
	var bK, lb, aA, dC, dD, lc, ld, le, dE, lf, bL, lg, aB, dF, dG, lh int32
	var li, lj, dH, A, lk, dI, ll, dJ, lm, ln, B, dK, dL, dM, lo, lp int32
	var bM, bN, dN, dO, dP, dQ, aj, dR, aC, dS, dT, n, dU, dV, dW, dX int32
	var lq, lr, ls, lt, dY, dZ, d0, d1, d2, lu, d3, lv, bO, lw, aD, d4 int32
	var d5, lx, ly, lz, d6, lA, bP, lB, aE, d7, d8, lC, lD, lE, d9, C int32
	var lF, ea, lG, eb, lH, lI, D, aF, ec, ed, lJ, lK, bQ, bR, ee, ef int32
	var eg, eh, aG, ei, ak, ej, ek, o, el, em, en, eo, lL, lM, lN, lO int32
	var ep, eq, er, es, et, eu, lP, bS, lQ, aH, ev, ew, lR, lS, lT, ex int32
	var ey, E, lU, lV, bT, bU, ez, eA, eB, eC, al, aI, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, F, lW, lX, bV, bW, eL, eM, eN, eO, am, aJ, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, G, lY, lZ, bX, bY, eX, eY, eZ, e0 int32
	var e1, an, aK, e2, e3, e4, e5, e6, e7, e8, e, l4, e9, l5, fa, l6 int32
	var l7, fb, fc, R, l8, l9, ma, fd, fe, ff, a8, bZ, mb, mc, md, fg int32
	var fh, me, mf, g, fi, fj, fk, fl, mg, fm, mh, b0, mi, aL, fn, fo int32
	var mj, mk, ml, fp, p, fq, mm, b1, mn, aM, fr, fs, mo, mp, mq, ft int32
	var S, mr, ms, b2, b3, fu, fv, fw, fx, fy, ao, T, fz, mt, U, fA int32
	var b4, fB, fC, fD, fE, fF, fG, fH, fI, b5, fJ, fK, fL, fM, b6, mu int32
	var fN, fO, fP, V, mv, W, fQ, mw, mx, a9, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, my, mz, mA, mB, f1, f2, mC, mD, f3, f4, mE, mF int32
	var q, f5, f6, f7, mG, mH, mI, mJ, f8, f9, ga, gb, mK, mL, mM, mN int32
	var gc, mO, mP, gd, ge, mQ, mR, r, gf, gg, gh, mS, mT, mU, mV, gi int32
	var gj, gk, gl, mW, mX, mY, mZ, gm, m0, gn, gp, X, m1, gq, m2, gr int32
	var m3, m4, gs, gt, gu, m5, gv, gw, Y, m6, gx, m7, gy, m8, m9, gz int32
	var gA, gB, na, gC, nb, gD, nc, nd, gE, ne, nf, ng, nh, gF, gG, gH int32
	var H, aN, j, ni, gI, nj, gJ, nk, nl, gK, gL, gM, nm, nn, no, np int32
	var gN, gO, gP, I, aO, h, nq, nr, ns, gQ, gR, gS, nt, ba, b7, gT int32
	var J, nu, gU, nv, gV, nw, nx, gW, gX, gY, gZ, ny, g0, nz, g1, nA int32
	var nB, g2, nC, g3, nD, g4, nE, nF, g5, nG, nH, nI, nJ, g6, g7, g8 int32
	var K, aP, k, nK, g9, nL, ha, nM, nN, hb, hc, hd, he, nO, nP, nQ int32
	var nR, hf, hg, hh, L, aQ, l, nS, hi, nT, hj, nU, nV, hk, hl, hm int32
	var hn, nW, ho, nX, hp, nY, nZ, hq, n0, hr, n1, hs, n2, n3, ht, n4 int32
	var hu, n5, hv, n6, n7, hw, n8, hx, n9, hy, oa, ob, hz, hA, oc, od int32
	var Q, oe, of, b8, b9, hB, hC, hD, hE, hF, aR, ca, hG, Z, hH, hI int32
	var og, hJ, oh, hK, oi, oj, hL, hM, hN, hO, ok, hP, ol, hQ, om, on int32
	var hR, oo, hS, op, hT, oq, or, hU, hV, hW, hX, os, hY, ot, ou, hZ int32
	var ov, h0, ow, h1, ox, oy, oz, oA, h2, aa, oB, h3, oC, h4, oD, oE int32
	var h5, h6, h7, h8, oF, h9, oG, ia, oH, oI, oJ, oK, ib, ic, id, ie int32
	var ap, aq, ar, as, bb, d, ig, cb, ih, cc, cd, ce, ii, ij, ik, il int32
	var im, in, bc, bd, be, bf, bg, bh, io, ip, aS, at, aT, aU, aV, aW int32
	var aX, aY, iq, ir, bi, bj, bk, bl, bm, bn, bo, is, it, ab, ac, ad int32
	var ae, af, ag, iu, iv, iw, ix, iy, iz, iA, iB, s, t, u, iC, iD int32
	var iE, iF, iG, au, ah, iH, cf, av, aw, iI, iJ, i, iK, aZ, cg, bp int32
	var iL, iM, iN, iO int32
	_, _ = jV, k2
	ch = 0
	iP = m.G0
	b = iP - 256
	m.G0 = b
	base.MemoryFill(m, b+160, ch, int32(84))
	iQ = m.G1
	base.MemoryCopy(m, b+64, iQ+819616, int32(88))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ch {
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto q
	}
	if bq == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 107542
	k0 = m.G16
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, a5+106922, b)
	a = m.M
q:
	bH = 0
a8:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+160+bH)))
	if a6 == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	dk = bH + 4
	if dk != 84 {
		bH = dk
		goto a8
	}
	dl = m.G1
	Fn6255(m, dl+84567, 2662, dl+2714)
	a = m.M
	iO = 0
a9:
	m.G0 = b + 256
	return iO
f:
	cg = 0
ba:
	bp = *(*int32)(unsafe.Add(a, uint32(b+160+cg)))
	if bp == 0 {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iL {
		goto s
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iM
	if iM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	iN = cg + 4
	if iN != 84 {
		cg = iN
		goto ba
	}
	iO = aZ
	goto a9
b:
	iK = m.G1
	Fn6255(m, iK+84567, i, iK+2714)
	a = m.M
	aZ = 0
	goto f
t:
	i = 2918
	goto b
u:
	k6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k7 = m.G32
	if k6 == k7 {
		goto bb
	}
	ai = 0
	az = z
	ds = b + 68
	dt = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	du = 0
	a7 = Fn6235(m, az, ds, dt, du)
	a = m.M
	if ai == du {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
K:
	if a7 == 0 {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	k8 = m.G5
	k9 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[211])))
	if P != k8 {
		goto bd
	}
	la = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[212])))
	lb = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bK, lb)
	a = m.M
	if aA == 0 {
		goto be
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		G = aA
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC + 1
	G = aA
M:
	lY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lZ = m.G32
	if lY == lZ {
		goto bf
	}
	e1 = -2147483647
	an = 0
	aK = G
	e2 = b + 68
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	e3 = 0
	e4 = Fn6235(m, aK, e2, e1, e3)
	a = m.M
	if an == e3 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	e7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e7 {
		goto N
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e8
	if e8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	if e4 != 0 {
		e = e4
		goto k
	}
	i = 2922
	goto b
bh:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bi
	}
	k3 = m.G20
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, dm, k4)
	a = m.M
	if k5 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	dn = Fn6258(m, bG)
	a = m.M
	if dn == 0 {
		goto t
	}
	z = dn
	goto u
l:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	da = *(*int32)(unsafe.Add(a, uint32(b)+224))
	db = *(*int32)(unsafe.Add(a, uint32(b)+220))
	P = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	de = *(*int32)(unsafe.Add(a, uint32(b)+204))
	df = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	w = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kY = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[211])))
	bG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[213])))
	kZ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, kY, bG, kZ)
	a = m.M
	if ay == 0 {
		goto bh
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		z = ay
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh + 1
	z = ay
	goto u
I:
	if l2 != 1 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cI < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
bk:
	jX = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[210])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
bm:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jY != 0 {
		goto bn
	}
	jZ = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < cK {
		goto bo
	}
	j0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j0))) = cK + 1
bo:
	j1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j1
bn:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j2 != 0 {
		goto bp
	}
	j3 = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < cL {
		goto bq
	}
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j4))) = cL + 1
bq:
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j5
bp:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j6 != 0 {
		goto br
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
br:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j7 != 0 {
		goto bt
	}
	j8 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < cN {
		goto bu
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = cN + 1
bu:
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ka
bt:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kb != 0 {
		goto bv
	}
	kc = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < cO {
		goto bw
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = cO + 1
bw:
	ke = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ke
bv:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if kf != 0 {
		goto bx
	}
	kg = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < cP {
		goto by
	}
	kh = m.G5
	*(*int32)(unsafe.Add(a, uint32(kh))) = cP + 1
by:
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ki
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kj != 0 {
		goto bz
	}
	kk = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < cQ {
		goto bA
	}
	kl = m.G26
	*(*int32)(unsafe.Add(a, uint32(kl))) = cQ + 1
bA:
	km = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = km
bz:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kn != 0 {
		goto bB
	}
	ko = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < cR {
		goto bC
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = cR + 1
bC:
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kq
bB:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kr != 0 {
		goto bD
	}
	ks = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < cS {
		goto bE
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = cS + 1
bE:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ku
bD:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if kv != 0 {
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
bF:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if kw != 0 {
		goto bH
	}
	kx = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < cU {
		goto bI
	}
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky))) = cU + 1
bI:
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kz
bH:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if kA != 0 {
		goto bJ
	}
	kB = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < cV {
		goto bK
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = cV + 1
bK:
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kD
bJ:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if kE != 0 {
		goto bL
	}
	kF = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < cW {
		goto bM
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = cW + 1
bM:
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kH
bL:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kI != 0 {
		goto bN
	}
	kJ = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < cX {
		goto bO
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = cX + 1
bO:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kL
bN:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if kM != 0 {
		goto bP
	}
	kN = m.G26
	cY = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < cY {
		goto bQ
	}
	kO = m.G26
	*(*int32)(unsafe.Add(a, uint32(kO))) = cY + 1
bQ:
	kP = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kP
bP:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if kQ != 0 {
		goto bR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c0 != 0 {
		bE = c0
		goto bT
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a3
	bE = a3
bT:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c2 != 0 {
		bF = c2
		goto bV
	}
	kR = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < c3 {
		goto bW
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = c3 + 1
bW:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c4
	bF = c4
bV:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c5 != 0 {
		O = bF
		ax = bE
		a4 = c5
		goto l
	}
	kT = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < c6 {
		goto bX
	}
	kU = m.G5
	*(*int32)(unsafe.Add(a, uint32(kU))) = c6 + 1
bX:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c7
	O = bF
	ax = bE
	a4 = c7
	goto l
J:
	bs = 0
	iR = m.G1
	iS = Fn6687(m, l3, l1+l2<<2, b+64, bs, b+160, l2, bq, iR+87399, bs)
	a = m.M
	if iS < bs {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if iT != 0 {
		goto bY
	}
	iU = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[210])))
	cj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cj + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
bY:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if iV != 0 {
		goto b0
	}
	iW = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < ck {
		goto b1
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = ck + 1
b1:
	iY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iY
b0:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iZ != 0 {
		goto b2
	}
	i0 = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < cl {
		goto b3
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = cl + 1
b3:
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i2
b2:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i3 != 0 {
		goto b4
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if i4 != 0 {
		goto b6
	}
	i5 = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < cn {
		goto b7
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i6))) = cn + 1
b7:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i7
b6:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if i8 != 0 {
		goto b8
	}
	i9 = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < co {
		goto b9
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = co + 1
b9:
	jb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jb
b8:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if jc != 0 {
		goto ca
	}
	jd = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < cp {
		goto cb
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = cp + 1
cb:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
ca:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jg != 0 {
		goto cc
	}
	jh = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < cq {
		goto cd
	}
	ji = m.G26
	*(*int32)(unsafe.Add(a, uint32(ji))) = cq + 1
cd:
	jj = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jj
cc:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if jk != 0 {
		goto ce
	}
	jl = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < cr {
		goto cf
	}
	jm = m.G5
	*(*int32)(unsafe.Add(a, uint32(jm))) = cr + 1
cf:
	jn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jn
ce:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jo != 0 {
		goto cg
	}
	jp = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < cs {
		goto ch
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = cs + 1
ch:
	jr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jr
cg:
	js = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if js != 0 {
		goto ci
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ct {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ct + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
ci:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if jt != 0 {
		goto ck
	}
	ju = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < cu {
		goto cl
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = cu + 1
cl:
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jw
ck:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if jx != 0 {
		goto cm
	}
	jy = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < cv {
		goto cn
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = cv + 1
cn:
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jA
cm:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jB != 0 {
		goto co
	}
	jC = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < cw {
		goto cp
	}
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(jD))) = cw + 1
cp:
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jE
co:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if jF != 0 {
		goto cq
	}
	jG = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < cx {
		goto cr
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = cx + 1
cr:
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jI
cq:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if jJ != 0 {
		goto cs
	}
	jK = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < cy {
		goto ct
	}
	jL = m.G26
	*(*int32)(unsafe.Add(a, uint32(jL))) = cy + 1
ct:
	jM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jM
cs:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if jN != 0 {
		goto cu
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cz + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
cu:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cA != 0 {
		bx = cA
		goto cw
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cB {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cB + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	bx = a0
cw:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		by = cC
		goto cy
	}
	jO = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < cD {
		goto cz
	}
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(jP))) = cD + 1
cz:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cE
	by = cE
cy:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		bz = cF
		goto cA
	}
	jQ = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < cG {
		goto cB
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = cG + 1
cB:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	bz = cH
cA:
	if l2 != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jS != 0 {
		O = by
		ax = bx
		a4 = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 107542
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, a1+106922, b+32)
	a = m.M
	goto q
a6:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	goto J
bj:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	jW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if jW != 0 {
		goto bm
	}
	goto bk
bb:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < do {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = do + 1
cD:
	dp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dp {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dp + 1
cE:
	dq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dq {
		goto O
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dr
	if dr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ai = bJ
	az = bI
	ds = b + 64
	dt = 2
	goto bc
m:
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		aZ = av
		goto f
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		aZ = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aZ = av
	goto f
d:
	iH = m.G1
	Fn6255(m, iH+84567, au, iH+2714)
	a = m.M
	cf = 0
	if ah == cf {
		aZ = cf
		goto f
	}
	av = cf
	aw = ah
	goto m
P:
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
	au = iE
	ah = iG
	goto d
c:
	iC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iC {
		au = s
		ah = u
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iD
	if iD != 0 {
		au = s
		ah = u
		goto d
	}
	iE = s
	iF = t
	iG = u
	goto P
n:
	if ae == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ag == 0 {
		goto y
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iw {
		goto y
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ix
	if ix != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	if af == 0 {
		goto z
	}
	iy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iy {
		goto z
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iz
	if iz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if ac == 0 {
		au = ab
		ah = ad
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iA {
		au = ab
		ah = ad
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iB
	if iB != 0 {
		au = ab
		ah = ad
		goto d
	}
	iE = ab
	iF = ac
	iG = ad
	goto P
Q:
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		ab = bi
		ac = bj
		ad = bk
		ae = bm
		af = bn
		ag = bo
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	ab = bi
	ac = bj
	ad = bk
	ae = bm
	af = bn
	ag = bo
	goto n
o:
	iq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iq {
		goto R
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ir
	if ir != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	if aV == 0 {
		ab = aS
		ac = aT
		ad = aU
		ae = aW
		af = aX
		ag = aY
		goto n
	}
	bi = aS
	bj = aT
	bk = aU
	bl = aV
	bm = aW
	bn = aX
	bo = aY
	goto Q
S:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip
	if ip != 0 {
		aS = bc
		at = g
		aT = bd
		aU = e
		aV = be
		aW = bf
		aX = bg
		aY = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aS = bc
	at = g
	aT = bd
	aU = e
	aV = be
	aW = bf
	aX = bg
	aY = bh
	goto o
T:
	bc = ij
	bd = 0
	be = ik
	bf = il
	bg = im
	bh = in
	goto S
A:
	ii = 0
	ij = cc
	ik = cd
	il = ce
	im = ii
	in = ii
	goto T
U:
	ih = 0
	cc = 2937
	cd = ih
	ce = ih
	goto A
V:
	cb = 0
	ij = 2937
	ik = cb
	il = cb
	im = p
	in = cb
	goto T
a:
	ig = m.G1
	Fn6255(m, ig+84567, d, ig+2714)
	a = m.M
	av = fc
	aw = e
	goto m
e:
	bb = 0
	aS = ap
	at = aq
	aT = bb
	aU = ar
	aV = as
	aW = bb
	aX = bb
	aY = bb
	goto o
k:
	l4 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[214])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	if fa == 0 {
		goto cF
	}
	l6 = m.T0[fa].(func(*base.Module, int32, int32, int32) int32)(m, c, e9, e)
	a = m.M
	fb = l6
cG:
	fc = 0
	if fc <= fb {
		goto cH
	}
	d = 2929
	goto a
bd:
	lf = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[215])))
	lg = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, dB, bL, lg)
	a = m.M
	if aB == 0 {
		goto cI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		A = aB
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF + 1
	A = aB
W:
	lk = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[216])))
	ll = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if dJ == 0 {
		goto cJ
	}
	lm = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, A, dI)
	a = m.M
	B = lm
cK:
	if B != 0 {
		goto cL
	}
	dK = 0
	ap = 2923
	aq = A
	ar = dK
	as = dK
	goto e
be:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto X
	}
	lc = m.G20
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, dD, ld)
	a = m.M
	if le != 0 {
		goto cM
	}
	i = 2922
	goto b
X:
	dE = Fn6258(m, bK)
	a = m.M
	if dE != 0 {
		G = dE
		goto M
	}
	i = 2922
	goto b
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
cI:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto Y
	}
	lh = m.G20
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, dG, li)
	a = m.M
	if lj != 0 {
		goto cN
	}
	i = 2923
	goto b
Y:
	dH = Fn6258(m, bL)
	a = m.M
	if dH != 0 {
		A = dH
		goto W
	}
	i = 2923
	goto b
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
cJ:
	ln = m.Env.PyObject_GetAttr(m, A, dI)
	a = m.M
	B = ln
	goto cK
cL:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto Z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	lo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lp = m.G32
	if lo == lp {
		goto cO
	}
	aj = 0
	dR = b + 68
	aC = B
	dS = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	dT = 0
	n = Fn6235(m, aC, dR, dS, dT)
	a = m.M
	if aj == dT {
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if n != 0 {
		goto cQ
	}
	i = 2923
	goto b
cO:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dN + 1
cR:
	dO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dO {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dO + 1
cS:
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	aj = bN
	dR = b + 64
	aC = bM
	dS = 2
	goto cP
cQ:
	lq = m.G26
	if n == lq {
		goto ac
	}
	lr = m.G14
	if n == lr {
		goto ac
	}
	ls = m.G5
	if n != ls {
		goto cT
	}
ac:
	lt = m.G26
	d0 = base.B2i32(n == lt)
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	lu = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[211])))
	if d0 == 0 {
		goto cV
	}
	lv = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[217])))
	lw = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bO, lw)
	a = m.M
	if aD == 0 {
		goto cW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d4 {
		F = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = d4 + 1
	F = aD
ae:
	lW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lX = m.G32
	if lW == lX {
		goto cX
	}
	am = 0
	aJ = F
	eP = b + 68
	eQ = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	eR = 0
	eS = Fn6235(m, aJ, eP, eQ, eR)
	a = m.M
	if am == eR {
		goto C
	}
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eT {
		goto C
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eU
	if eU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto af
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
af:
	if eS != 0 {
		e = eS
		goto k
	}
	i = 2924
	goto b
cT:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto cU
	}
	s = 2923
	t = n
	u = dY
	goto c
cV:
	lA = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[215])))
	lB = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, d3, bP, lB)
	a = m.M
	if aE == 0 {
		goto cZ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d7 {
		C = aE
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7 + 1
	C = aE
ag:
	lF = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[218])))
	lG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if eb == 0 {
		goto c0
	}
	lH = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, C, ea)
	a = m.M
	D = lH
c1:
	if D != 0 {
		goto c2
	}
	aF = 0
	bi = 2925
	bj = aF
	bk = aF
	bl = C
	bm = aF
	bn = aF
	bo = aF
	goto Q
cW:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ah
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, d5, ly)
	a = m.M
	if lz != 0 {
		goto c3
	}
	i = 2924
	goto b
ah:
	d6 = Fn6258(m, bO)
	a = m.M
	if d6 != 0 {
		F = d6
		goto ae
	}
	i = 2924
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
cZ:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ai
	}
	lC = m.G20
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, d8, lD)
	a = m.M
	if lE != 0 {
		goto c4
	}
	i = 2925
	goto b
ai:
	d9 = Fn6258(m, bP)
	a = m.M
	if d9 != 0 {
		C = d9
		goto ag
	}
	i = 2925
	goto b
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
c0:
	lI = m.Env.PyObject_GetAttr(m, C, ea)
	a = m.M
	D = lI
	goto c1
c2:
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto aj
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lK = m.G32
	if lJ == lK {
		goto c5
	}
	aG = D
	ei = b + 68
	ak = 0
	ej = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	ek = 0
	o = Fn6235(m, aG, ei, ej, ek)
	a = m.M
	if ak == ek {
		goto D
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto D
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if o != 0 {
		goto c7
	}
	i = 2925
	goto b
c5:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ee {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ee + 1
c8:
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ef {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ef + 1
c9:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	aG = bQ
	ei = b + 64
	ak = bR
	ej = 2
	goto c6
c7:
	lL = m.G26
	if o == lL {
		goto am
	}
	lM = m.G14
	if o == lM {
		goto am
	}
	lN = m.G5
	if o != lN {
		goto da
	}
am:
	lO = m.G26
	er = base.B2i32(o == lO)
db:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if er == 0 {
		goto dc
	}
	eu = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[211])))
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[219])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, lP, bS, lQ)
	a = m.M
	if aH == 0 {
		goto dd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		E = aH
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ev + 1
	E = aH
ao:
	lU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lV = m.G32
	if lU == lV {
		goto de
	}
	al = 0
	aI = E
	eD = b + 68
	eE = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	eF = 0
	eG = Fn6235(m, aI, eD, eE, eF)
	a = m.M
	if al == eF {
		goto E
	}
	eH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eH {
		goto E
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eI
	if eI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ap
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	if eG != 0 {
		e = eG
		goto k
	}
	i = 2926
	goto b
da:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ep <= eq {
		er = eq
		goto db
	}
	s = 2925
	t = o
	u = ep
	goto c
dc:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ey + 1
dg:
	e = P
	goto k
dd:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aq
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, ew, lS)
	a = m.M
	if lT != 0 {
		goto dh
	}
	i = 2926
	goto b
aq:
	ex = Fn6258(m, bS)
	a = m.M
	if ex != 0 {
		E = ex
		goto ao
	}
	i = 2926
	goto b
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
de:
	bT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ez {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ez + 1
di:
	eA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eA + 1
dj:
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	al = bU
	aI = bT
	eD = b + 64
	eE = 2
	goto df
cX:
	bV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eL + 1
dk:
	eM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eM {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eM + 1
dl:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	am = bW
	aJ = bV
	eP = b + 64
	eQ = 2
	goto cY
bf:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eX + 1
dm:
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY + 1
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	e1 = 2
	an = bY
	aK = bX
	e2 = b + 64
	goto bg
cF:
	l7 = m.Env.PyObject_SetAttr(m, c, e9, e)
	a = m.M
	fb = l7
	goto cG
cH:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == 0 {
		l8 = m.G1
		l9 = m.G6
		ma = *(*int32)(unsafe.Add(a, uint32(l9)))
		m.Env.PyErr_SetString(m, ma, l8+53058)
		a = m.M
		d = 2931
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fd + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fe = b + 68
	ff = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[220])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[221])))
	if bZ != mb {
		goto dp
	}
	fg = 24
dq:
	fh = *(*int32)(unsafe.Add(a, uint32(a8+fg)))
	if fh == 0 {
		goto au
	}
	me = m.T0[fh].(func(*base.Module, int32, int32, int32, int32) int32)(m, a8, fe, -2147483646, 0)
	a = m.M
	g = me
dr:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	fk = 2931
	if g == 0 {
		d = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fl + 1
ds:
	mg = m.G5
	if O == mg {
		goto dt
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[211])))
	b0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[222])))
	mi = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, mh, b0, mi)
	a = m.M
	if aL == 0 {
		goto du
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		p = aL
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn + 1
	p = aL
aw:
	fq = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[211])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[223])))
	mn = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mm, b1, mn)
	a = m.M
	if aM == 0 {
		goto dv
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		S = aM
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr + 1
	S = aM
ax:
	mr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ms = m.G32
	if mr == ms {
		goto dw
	}
	fy = b + 68
	ao = p
	T = 0
	fz = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	mt = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[224])))
	if U == 0 {
		fJ = S
		fK = ao
		fL = T
		goto dy
	}
	fA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fA {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fA + 1
dz:
	b4 = m.Env.PyObject_Vectorcall(m, ao, fy, fz, U)
	a = m.M
	if T == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto ay
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aA:
	if b4 != 0 {
		goto dA
	}
	b5 = 0
	fJ = b5
	fK = b5
	fL = b5
dy:
	fM = 0
	bc = 2937
	bd = fJ
	be = fM
	bf = fM
	bg = fK
	bh = fL
	goto S
au:
	mf = m.Env.PyObject_VectorcallDict(m, a8, fe, int32(-2147483646), int32(0))
	a = m.M
	g = mf
	goto dr
dp:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if mc&8 == 0 {
		goto au
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	fg = md
	goto dq
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[225])))
	if W == 0 {
		goto dB
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fQ + 1
dC:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[226])))
	a9 = m.Env.PyObject_VectorcallMethod(m, mx, b+64, int32(-2147483647), W)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aE:
	if a9 == 0 {
		d = fk
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aF:
	my = m.G26
	if f == my {
		goto aG
	}
	mz = m.G14
	if f == mz {
		goto aG
	}
	mA = m.G5
	if f != mA {
		goto dD
	}
aG:
	mB = m.G26
	f2 = base.B2i32(f == mB)
dE:
	mC = m.G1
	if f2 == 0 {
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[227])))
	if mD == 0 {
		goto p
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f3 + 1
dF:
	f4 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, mF, b+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto aH
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	f7 = 2943
	if q == 0 {
		d = f7
		goto a
	}
	mG = m.G26
	if q == mG {
		goto aI
	}
	mH = m.G14
	if q == mH {
		goto aI
	}
	mI = m.G5
	if q != mI {
		goto dG
	}
aI:
	mJ = m.G26
	f9 = base.B2i32(q == mJ)
dH:
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto aJ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	if f9 != 0 {
		goto dI
	}
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[230])))
	mM = m.G12
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	gc = 0
	Fn6291(m, mN, mL, gc, gc)
	a = m.M
	d = f7
	goto a
dt:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		V = fN
		goto G
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO + 1
	V = fP
	goto G
du:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto dJ
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	fp = Fn6258(m, b0)
	a = m.M
	if fp == 0 {
		goto U
	}
	p = fp
	goto aw
dv:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto dK
	}
	mo = m.G20
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fs, mp)
	a = m.M
	if mq == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	ft = Fn6258(m, b1)
	a = m.M
	if ft == 0 {
		goto V
	}
	S = ft
	goto ax
dw:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fu {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fu + 1
dL:
	fv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fv {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fv + 1
dM:
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	fy = b + 64
	ao = b2
	T = b3
	fz = 2
	goto dx
dA:
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		cc = 2937
		cd = b4
		ce = 0
		goto A
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(mu))) = b4
	V = b6
	goto G
dB:
	cc = 2931
	cd = 0
	ce = V
	goto A
dD:
	f1 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= f1 {
		f2 = f1
		goto dE
	}
	d = 2942
	goto a
p:
	m0 = m.G5
	if dd != m0 {
		goto dN
	}
	gn = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gn != 0 {
		X = gn
		goto aL
	}
	d = 2952
	goto a
dG:
	f8 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= f8 {
		f9 = f8
		goto dH
	}
	s = 2943
	t = q
	u = e
	goto c
dI:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[227])))
	if mP == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gd + 1
dO:
	ge = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	r = m.Env.PyObject_VectorcallMethod(m, mR, b+64, int32(-2147483646), int32(0))
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aM
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	gh = 2944
	if r == 0 {
		d = gh
		goto a
	}
	mS = m.G26
	if r == mS {
		goto aN
	}
	mT = m.G14
	if r == mT {
		goto aN
	}
	mU = m.G5
	if r != mU {
		goto dP
	}
aN:
	mV = m.G26
	gj = base.B2i32(r == mV)
dQ:
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aO
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	if gj == 0 {
		goto p
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[232])))
	mY = m.G12
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	gm = 0
	Fn6291(m, mZ, mX, gm, gm)
	a = m.M
	d = gh
	goto a
dP:
	gi = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto dQ
	}
	s = 2944
	t = r
	u = e
	goto c
aL:
	m1 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[233])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(m2)+76))
	if gr == 0 {
		goto dR
	}
	m3 = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, X)
	a = m.M
	gs = m3
dS:
	if 0 <= gs {
		goto dT
	}
	s = 2951
	t = X
	u = e
	goto c
dN:
	gp = m.Env.PySequence_List(m, dd)
	a = m.M
	if gp != 0 {
		X = gp
		goto aL
	}
	d = 2952
	goto a
dR:
	m4 = m.Env.PyObject_SetAttr(m, c, gq, X)
	a = m.M
	gs = m4
	goto dS
dT:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto aP
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	m5 = m.G5
	if dc != m5 {
		goto dU
	}
	gv = m.Env.PyList_New(m, int32(0))
	a = m.M
	if gv != 0 {
		Y = gv
		goto aQ
	}
	d = 2955
	goto a
aQ:
	m6 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[234])))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if gy == 0 {
		goto dV
	}
	m8 = m.T0[gy].(func(*base.Module, int32, int32, int32) int32)(m, c, gx, Y)
	a = m.M
	gz = m8
dW:
	if 0 <= gz {
		goto dX
	}
	s = 2954
	t = Y
	u = e
	goto c
dU:
	gw = m.Env.PySequence_List(m, dc)
	a = m.M
	if gw != 0 {
		Y = gw
		goto aQ
	}
	d = 2955
	goto a
dV:
	m9 = m.Env.PyObject_SetAttr(m, c, gx, Y)
	a = m.M
	gz = m9
	goto dW
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gA {
		goto aR
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gB
	if gB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	na = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[235])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if gD == 0 {
		goto dY
	}
	nc = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, c, gC, f)
	a = m.M
	gE = nc
dZ:
	if 0 <= gE {
		goto d0
	}
	d = 2958
	goto a
dY:
	nd = m.Env.PyObject_SetAttr(m, c, gC, f)
	a = m.M
	gE = nd
	goto dZ
d0:
	ne = m.G26
	if y == ne {
		goto aS
	}
	nf = m.G14
	if y == nf {
		goto aS
	}
	ng = m.G5
	if y != ng {
		goto d1
	}
aS:
	nh = m.G26
	gG = base.B2i32(y == nh)
d2:
	if gG == 0 {
		goto d3
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		j = y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gH + 1
	j = y
g:
	ni = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[236])))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(nj)+76))
	if gJ == 0 {
		goto d4
	}
	nk = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, c, gI, j)
	a = m.M
	gK = nk
d5:
	if 0 <= gK {
		goto d6
	}
	s = 2959
	t = j
	u = e
	goto c
d1:
	gF = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= gF {
		gG = gF
		goto d2
	}
	d = 2959
	goto a
d3:
	H = m.Env.PyList_New(m, int32(0))
	a = m.M
	if H == 0 {
		d = 2959
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN + 1
	if aN == 1073741823 {
		j = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		j = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = H
	goto g
d4:
	nl = m.Env.PyObject_SetAttr(m, c, gI, j)
	a = m.M
	gK = nl
	goto d5
d6:
	gL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	nm = m.G26
	if x == nm {
		goto aU
	}
	nn = m.G14
	if x == nn {
		goto aU
	}
	no = m.G5
	if x != no {
		goto d7
	}
aU:
	np = m.G26
	gO = base.B2i32(x == np)
d8:
	if gO == 0 {
		goto d9
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		h = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
	h = x
h:
	nq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nr = m.G11
	if nq != nr {
		goto aV
	}
	ns = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if ns == 0 {
		goto aV
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gQ <= 1073741823 {
		goto ea
	}
	J = h
H:
	nu = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[237])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if gV == 0 {
		goto eb
	}
	nw = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, J)
	a = m.M
	gW = nw
ec:
	gX = 0
	if gX <= gW {
		goto ed
	}
	ap = 2960
	aq = J
	ar = e
	as = gX
	goto e
d7:
	gN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= gN {
		gO = gN
		goto d8
	}
	d = 2960
	goto a
d9:
	I = m.Env.PyList_New(m, int32(0))
	a = m.M
	if I == 0 {
		d = 2960
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aO {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO + 1
	if aO == 1073741823 {
		h = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aO
	if aO != 0 {
		h = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = I
	goto h
aW:
	if 1073741823 < b7 {
		J = ba
		goto H
	}
	gT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		J = ba
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = ba
	goto H
aV:
	gS = m.Env.PySequence_List(m, h)
	a = m.M
	if gS != 0 {
		goto ee
	}
	s = 2960
	t = h
	u = e
	goto c
ea:
	gR = gQ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	ba = h
	b7 = gR
	goto aW
ee:
	nt = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = gS
	b7 = nt
	goto aW
eb:
	nx = m.Env.PyObject_SetAttr(m, c, gU, J)
	a = m.M
	gW = nx
	goto ec
ed:
	gY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	ny = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[238])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if g1 == 0 {
		goto ef
	}
	nA = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, c, g0, db)
	a = m.M
	g2 = nA
eg:
	if 0 <= g2 {
		goto eh
	}
	d = 2961
	goto a
ef:
	nB = m.Env.PyObject_SetAttr(m, c, g0, db)
	a = m.M
	g2 = nB
	goto eg
eh:
	nC = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[239])))
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(nD)+76))
	if g4 == 0 {
		goto ei
	}
	nE = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, c, g3, da)
	a = m.M
	g5 = nE
ej:
	if 0 <= g5 {
		goto ek
	}
	d = 2962
	goto a
ei:
	nF = m.Env.PyObject_SetAttr(m, c, g3, da)
	a = m.M
	g5 = nF
	goto ej
ek:
	nG = m.G26
	if w == nG {
		goto aY
	}
	nH = m.G14
	if w == nH {
		goto aY
	}
	nI = m.G5
	if w != nI {
		goto el
	}
aY:
	nJ = m.G26
	g7 = base.B2i32(w == nJ)
em:
	if g7 == 0 {
		goto en
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		k = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = g8 + 1
	k = w
i:
	nK = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[240])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nL)+76))
	if ha == 0 {
		goto eo
	}
	nM = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, c, g9, k)
	a = m.M
	hb = nM
ep:
	hc = 0
	if hc <= hb {
		goto eq
	}
	ap = 2963
	aq = k
	ar = e
	as = hc
	goto e
el:
	g6 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= g6 {
		g7 = g6
		goto em
	}
	d = 2963
	goto a
en:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = 2963
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
	if aP == 1073741823 {
		k = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = K
	goto i
eo:
	nN = m.Env.PyObject_SetAttr(m, c, g9, k)
	a = m.M
	hb = nN
	goto ep
eq:
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	nO = m.G26
	if v == nO {
		goto a0
	}
	nP = m.G14
	if v == nP {
		goto a0
	}
	nQ = m.G5
	if v != nQ {
		goto er
	}
a0:
	nR = m.G26
	hg = base.B2i32(v == nR)
es:
	if hg == 0 {
		goto et
	}
	hh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hh {
		l = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hh + 1
	l = v
j:
	nS = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[241])))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if hj == 0 {
		goto eu
	}
	nU = m.T0[hj].(func(*base.Module, int32, int32, int32) int32)(m, c, hi, l)
	a = m.M
	hk = nU
ev:
	hl = 0
	if hl <= hk {
		goto ew
	}
	ap = 2964
	aq = l
	ar = e
	as = hl
	goto e
er:
	hf = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto es
	}
	d = 2964
	goto a
et:
	L = m.Env.PyList_New(m, int32(0))
	a = m.M
	if L == 0 {
		d = 2964
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
	if aQ == 1073741823 {
		l = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		l = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	l = L
	goto j
eu:
	nV = m.Env.PyObject_SetAttr(m, c, hi, l)
	a = m.M
	hk = nV
	goto ev
ew:
	hm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hm {
		goto a1
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hn
	if hn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a1:
	nW = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[242])))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nX)+76))
	if hp == 0 {
		goto ex
	}
	nY = m.T0[hp].(func(*base.Module, int32, int32, int32) int32)(m, c, ho, df)
	a = m.M
	hq = nY
ey:
	if 0 <= hq {
		goto ez
	}
	d = 2965
	goto a
ex:
	nZ = m.Env.PyObject_SetAttr(m, c, ho, df)
	a = m.M
	hq = nZ
	goto ey
ez:
	n0 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[243])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(n1)+76))
	if hs == 0 {
		goto eA
	}
	n2 = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, c, hr, de)
	a = m.M
	ht = n2
eB:
	if 0 <= ht {
		goto eC
	}
	d = 2966
	goto a
eA:
	n3 = m.Env.PyObject_SetAttr(m, c, hr, de)
	a = m.M
	ht = n3
	goto eB
eC:
	n4 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[244])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(n5)+76))
	if hv == 0 {
		goto eD
	}
	n6 = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, c, hu, dg)
	a = m.M
	hw = n6
eE:
	if 0 <= hw {
		goto eF
	}
	d = 2967
	goto a
eD:
	n7 = m.Env.PyObject_SetAttr(m, c, hu, dg)
	a = m.M
	hw = n7
	goto eE
eF:
	n8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[245])))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(n9)+76))
	if hy == 0 {
		goto eG
	}
	oa = m.T0[hy].(func(*base.Module, int32, int32, int32) int32)(m, c, hx, c9)
	a = m.M
	hz = oa
eH:
	if 0 <= hz {
		goto eI
	}
	d = 2968
	goto a
eG:
	ob = m.Env.PyObject_SetAttr(m, c, hx, c9)
	a = m.M
	hz = ob
	goto eH
eI:
	hA = 2969
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[246])))
	Q = Fn6228(m, od)
	a = m.M
	if Q == 0 {
		d = hA
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	of = m.G32
	if oe == of {
		goto eJ
	}
	hF = b + 68
	aR = Q
	ca = 0
	hG = -2147483647
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	Z = Fn6235(m, aR, hF, hG, 0)
	a = m.M
	Fn6160(m, ca)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hH {
		goto a2
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hI
	if hI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	if Z == 0 {
		d = hA
		goto a
	}
	og = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[247])))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oh)+76))
	if hK == 0 {
		goto eL
	}
	oi = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, c, hJ, Z)
	a = m.M
	hL = oi
eM:
	hM = 0
	if hM <= hL {
		goto eN
	}
	ap = 2969
	aq = Z
	ar = e
	as = hM
	goto e
eJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hB {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hB + 1
eO:
	hC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hC + 1
eP:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto a3
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	hF = b + 64
	aR = b8
	ca = b9
	hG = 2
	goto eK
eL:
	oj = m.Env.PyObject_SetAttr(m, c, hJ, Z)
	a = m.M
	hL = oj
	goto eM
eN:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hN {
		goto a4
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hO
	if hO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	ok = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[248])))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if hQ == 0 {
		goto eQ
	}
	om = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, c, hP, ax)
	a = m.M
	hR = om
eR:
	if 0 <= hR {
		goto eS
	}
	d = 2970
	goto a
eQ:
	on = m.Env.PyObject_SetAttr(m, c, hP, ax)
	a = m.M
	hR = on
	goto eR
eS:
	oo = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[249])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(op)+76))
	if hT == 0 {
		goto eT
	}
	oq = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, c, hS, O)
	a = m.M
	hU = oq
eU:
	if 0 <= hU {
		goto eV
	}
	d = 2971
	goto a
eT:
	or = m.Env.PyObject_SetAttr(m, c, hS, O)
	a = m.M
	hU = or
	goto eU
eV:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[250])))
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[251])))
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(os)+76))
	if hY == 0 {
		goto eW
	}
	ot = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, c, hX, hW)
	a = m.M
	hZ = ot
eX:
	if 0 <= hZ {
		goto eY
	}
	d = 2972
	goto a
eW:
	ou = m.Env.PyObject_SetAttr(m, c, hX, hW)
	a = m.M
	hZ = ou
	goto eX
eY:
	ov = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[252])))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(ow)+76))
	if h1 == 0 {
		goto eZ
	}
	ox = m.G5
	oy = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, c, h0, ox)
	a = m.M
	h2 = oy
e0:
	if 0 <= h2 {
		goto e1
	}
	d = 2973
	goto a
eZ:
	oz = m.G5
	oA = m.Env.PyObject_SetAttr(m, c, h0, oz)
	a = m.M
	h2 = oA
	goto e0
e1:
	aa = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aa == 0 {
		d = 2974
		goto a
	}
	oB = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[253])))
	oC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oC)+76))
	if h4 == 0 {
		goto e2
	}
	oD = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, c, h3, aa)
	a = m.M
	h5 = oD
e3:
	h6 = 0
	if h6 <= h5 {
		goto e4
	}
	ap = 2974
	aq = aa
	ar = e
	as = h6
	goto e
e2:
	oE = m.Env.PyObject_SetAttr(m, c, h3, aa)
	a = m.M
	h5 = oE
	goto e3
e4:
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a5:
	oF = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[254])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oG)+76))
	if ia == 0 {
		goto e5
	}
	oH = m.G5
	oI = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, c, h9, oH)
	a = m.M
	ib = oI
e6:
	if 0 <= ib {
		goto e7
	}
	d = 2975
	goto a
e5:
	oJ = m.G5
	oK = m.Env.PyObject_SetAttr(m, c, h9, oJ)
	a = m.M
	ib = oK
	goto e6
e7:
	ic = m.G5
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < id {
		av = ic
		aw = e
		goto m
	}
	ie = m.G5
	*(*int32)(unsafe.Add(a, uint32(ie))) = id + 1
	av = ie
	aw = e
	goto m
}
