//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p31"
	"unsafe"
)

func Fn2376(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, kS, b, kT, dZ, kU, d0, kV, kW, k, d1, d2, d3, kX, kY, a4 int32
	var d4, cI, d5, d6, d7, f, d8, d9, ea, kZ, eb, k0, ec, k1, k2, l int32
	var ed, ee, ef, k3, k4, c, eg, cJ, eh, ei, ej, a5, k5, ek, k6, el int32
	var k7, k8, A, k9, em, la, en, lb, lc, B, eo, ep, ld, eq, le, er int32
	var lf, lg, es, lh, li, lj, lk, et, eu, cK, ev, h, ew, ex, ey, ll int32
	var ez, lm, eA, ln, lo, C, cL, lp, eB, lq, eC, lr, ls, D, eD, eE int32
	var lt, eF, lu, eG, lv, lw, eH, lx, ly, lz, lA, eI, cM, cN, e, eJ int32
	var eK, eL, lB, eM, lC, eN, lD, lE, E, cO, lF, eO, lG, eP, lH, lI int32
	var F, eQ, eR, lJ, eS, lK, eT, lL, lM, eU, lN, lO, lP, lQ, eV, cP int32
	var cQ, ai, eW, eX, eY, lR, eZ, lS, lT, lU, lV, lW, lX, e0, e1, lY int32
	var e2, lZ, e3, l1, e4, l2, l3, ao, l4, e5, e6, l5, l6, e7, l7, e8 int32
	var l8, l9, n, ma, e9, fa, fb, mb, mc, a6, fc, cR, fd, fe, ff, cS int32
	var md, fg, fh, me, mf, mg, mh, fi, fj, mi, fk, mj, bU, mk, bV, ml int32
	var mm, ap, mn, cT, cU, mo, fl, mp, fm, mq, mr, aq, ms, mt, cV, bW int32
	var fn, fo, fp, fq, mu, mv, cW, mw, ar, fr, fs, mx, cX, my, a7, ft int32
	var fu, mz, mA, mB, fv, mC, cY, mD, as, mE, fw, mF, fx, mG, mH, i int32
	var mI, cZ, fy, fz, fA, fB, mJ, c0, mK, a8, fC, fD, mL, mM, mN, mO int32
	var mP, fE, G, mQ, fF, mR, fG, mS, mT, w, mU, fH, fI, mV, mW, bX int32
	var c1, fJ, fK, fL, fM, aE, a9, fN, fO, fP, aF, fQ, fR, fS, fT, c2 int32
	var mX, mY, mZ, H, fU, fV, fW, fX, fY, fZ, f0, m0, bY, bZ, b0, f1 int32
	var b1, m1, c3, at, m2, f2, c4, f3, c5, f4, m3, c6, c7, c8, m4, f5 int32
	var m5, f6, m6, m7, u, f7, f8, f9, m8, m9, b2, ga, c9, gb, gc, gd int32
	var ge, gf, b3, gg, na, nb, gh, b4, I, nc, nd, ne, nf, gi, ng, ba int32
	var nh, ni, nj, nk, gj, nl, gk, nm, nn, gl, no, gm, np, da, nq, J int32
	var gn, gp, gq, nr, ns, gr, b5, gs, gt, gu, gv, nt, nu, K, aG, nv int32
	var db, nw, gw, nx, ny, nz, nA, aH, nB, nC, aI, bb, gx, gy, dc, gz int32
	var gA, au, b6, bc, b7, bd, gB, gC, gD, gE, gF, gG, gH, gI, L, nD int32
	var b8, gJ, dd, de, gK, gL, gM, gN, gO, df, nE, nF, nG, nH, gP, gQ int32
	var nI, gR, nJ, gS, nK, gT, nL, nM, g, nN, be, b9, gU, gV, nO, dg int32
	var nP, bf, gW, gX, nQ, nR, nS, nT, nU, gY, N, nV, gZ, nW, g0, nX int32
	var nY, x, nZ, g1, g2, n0, n1, ca, dh, g3, g4, g5, g6, aJ, g7, bg int32
	var g8, di, aK, g9, ha, hb, hc, dj, n2, n3, n4, dk, hd, he, hf, hg int32
	var hh, hi, hj, n5, hk, hl, hm, O, n6, hn, ho, hp, n7, n8, hq, hr int32
	var hs, n9, dl, oa, bh, ht, hu, ob, oc, od, hv, oe, dm, of, hw, av int32
	var og, hx, oh, hy, oi, oj, y, ok, hz, hA, hB, ol, om, cb, cc, hC int32
	var hD, hE, hF, aL, bi, hG, hH, dn, bj, hI, hJ, hK, hL, hM, hN, on int32
	var oo, op, do, hO, hP, hQ, hR, oq, z, or, hS, os, hT, ot, ou, j int32
	var ov, dp, hU, hV, P, ow, hW, ox, oy, oz, oA, hX, oB, oC, oD, oE int32
	var hY, oF, oG, oH, oI, hZ, oJ, oK, bk, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, oL, h8, h9, ia, cd, ce, oM, dq, aw, oN, ib, dr, ic, ds, id int32
	var oO, dt, du, dv, ie, ig, oP, dw, oQ, bl, ih, ii, oR, oS, oT, ij int32
	var dx, aM, ik, oU, dy, oV, bm, il, im, oW, oX, oY, in, Q, io, ip int32
	var oZ, dz, o0, bn, iq, ir, o1, o2, o3, is, R, o4, it, o5, iu, o6 int32
	var o7, S, iv, iw, o8, o9, cf, dA, ix, iy, iz, iA, iB, iC, aN, iD int32
	var pa, ax, iE, pb, cg, iF, iG, iH, iI, iJ, iK, aj, bo, iL, iM, pc int32
	var pd, pe, aO, aP, iN, iO, dB, iP, iQ, ay, bp, ch, ci, iR, d, iS int32
	var iT, iU, iV, iW, iX, iY, bq, pf, iZ, pg, i0, ph, i1, pi, pj, pk int32
	var cj, pl, pm, pn, po, i2, pp, i3, pq, pr, az, i4, ps, pt, i5, i6 int32
	var ck, pu, i7, pv, i8, pw, px, aQ, cl, i9, cm, py, pz, ak, pA, ja int32
	var pB, jb, pC, pD, T, jc, jd, pE, pF, aR, br, je, jf, dC, jg, jh int32
	var aA, cn, co, cp, dD, bs, pG, ji, jj, jk, pH, pI, jl, dE, jm, jn int32
	var dF, jo, jp, dG, jq, dH, pJ, pK, U, pL, jr, pM, js, pN, pO, aB int32
	var pP, pQ, aS, bt, jt, ju, dI, jv, jw, bu, aC, cq, cr, pR, jx, dJ int32
	var jy, jz, jA, jB, jC, jD, jE, dK, dL, dM, bv, aT, pS, jF, pT, jG int32
	var pU, pV, jH, jI, jJ, jK, jL, jM, cs, dN, bw, bx, by, bz, pW, aU int32
	var pX, pY, pZ, p0, p1, p2, dO, jN, p3, jO, p4, p5, V, jP, jQ, jR int32
	var p6, p7, jS, ct, jT, jU, jV, jW, p8, p9, W, bA, qa, qb, aV, bB int32
	var jX, jY, dP, jZ, j0, bC, cu, aD, cv, qc, qd, bD, j1, j2, j3, j4 int32
	var j5, j6, al, qe, cw, cx, aW, aX, aY, aZ, a0, a1, a2, j7, cy, cz int32
	var cA, dQ, dR, dS, o, p, q, j8, dT, dU, dV, dW, dX, j9, bE, bF int32
	var bG, bH, bI, bJ, bK, ka, cB, am, cC, X, dY, kb, kc, kd, ke, an int32
	var kf, kg, kh, v, r, s, Y, t, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, cD, ki, kj, cE, kk, kl, cF, km, kn, ko, kp, kq, kr, ks, kt int32
	var cG, ku, kv, cH, kw, kx, ky, kz, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR int32
	a3 = 0
	kS = m.G0
	b = kS - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	kT = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[0])))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if d0 == a3 {
		goto bv
	}
	kV = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, l0, dZ)
	a = m.M
	k = kV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	d1 = 541
	if k == 0 {
		kf = d1
		goto Y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d2 + 1
bx:
	d3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	a4 = m.Env.PyObject_VectorcallMethod(m, kY, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d4 < 1073741824 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
m:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if a4 == f {
		r = f
		s = f
		Y = d1
		t = f
		Z = f
		aa = f
		ab = f
		ac = f
		ad = f
		ae = f
		af = f
		ag = f
		ah = f
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ea
	kZ = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[3])))
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if ec == ea {
		goto bz
	}
	k1 = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, l0, eb)
	a = m.M
	l = k1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	ed = 543
	if l == 0 {
		kf = ed
		goto Y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ee + 1
bB:
	ef = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	c = m.Env.PyObject_VectorcallMethod(m, k4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if eg < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
n:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if c == a5 {
		kg = a5
		kh = ed
		goto aa
	}
	k5 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[3])))
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if el == 0 {
		goto bD
	}
	k7 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, l0, ek)
	a = m.M
	A = k7
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if A == 0 {
		dY = a5
		goto ab
	}
	k9 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[5])))
	la = *(*int32)(unsafe.Add(a, uint32(A)+4))
	en = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if en == 0 {
		goto bF
	}
	lb = m.T0[en].(func(*base.Module, int32, int32) int32)(m, A, em)
	a = m.M
	B = lb
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if B == 0 {
		dY = a5
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	ld = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[6])))
	le = *(*int32)(unsafe.Add(a, uint32(B)+4))
	er = *(*int32)(unsafe.Add(a, uint32(le)+64))
	if er == 0 {
		goto bH
	}
	lf = m.G1
	lg = m.Env.Py_EnterRecursiveCall(m, lf+9520)
	a = m.M
	if lg != 0 {
		goto ad
	}
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, B, eq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if es != 0 {
		h = es
		goto ae
	}
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto ad
	}
	li = m.G1
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+36487)
	a = m.M
ad:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	dY = et
ab:
	kb = 0
	kc = dY
	kd = kb
	ke = kb
bI:
	an = 0
	r = kc
	s = kd
	Y = 544
	t = ke
	Z = an
	aa = an
	ab = an
	ac = an
	ad = an
	ae = an
	af = an
	ag = an
	ah = c
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cD == 0 {
		goto o
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ki {
		goto o
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kj
	if kj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
o:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cE == 0 {
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kk {
		goto p
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kl
	if kl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
p:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cF == 0 {
		goto q
	}
	km = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < km {
		goto q
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kn
	if kn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	ko = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ko {
		goto r
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kp
	if kp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kq {
		goto s
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kr
	if kr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	ks = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ks {
		goto t
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kt
	if kt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cG == 0 {
		goto u
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ku {
		goto u
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kv
	if kv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
u:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cH == 0 {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kw {
		goto v
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kx
	if kx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	ky = m.G1
	Fn2215(m, ky+51078, Y, ky+741)
	a = m.M
	kz = 0
	bL = Z
	bM = aa
	bN = ab
	bO = ac
	bP = ad
	bQ = ae
	bR = af
	bS = ag
	bT = ah
bJ:
	if bT == 0 {
		goto w
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto w
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if bS == 0 {
		goto x
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kC {
		goto x
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kD
	if kD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if bR == 0 {
		goto y
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kE {
		goto y
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kF
	if kF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
y:
	if bQ == 0 {
		goto z
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kG {
		goto z
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kH
	if kH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
z:
	if bP == 0 {
		goto A
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kI {
		goto A
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kJ
	if kJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
A:
	if bO == 0 {
		goto B
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kK {
		goto B
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kL
	if kL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
B:
	if bN == 0 {
		goto C
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kM {
		goto C
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kN
	if kN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	if bM == 0 {
		goto D
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kO {
		goto D
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kP
	if kP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
D:
	if bL == 0 {
		goto E
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kQ {
		goto E
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kR
	if kR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	m.G0 = b + 48
	return kz
bv:
	kW = m.Env.PyObject_GetAttr(m, l0, dZ)
	a = m.M
	k = kW
	goto bw
aa:
	v = 0
	r = kg
	s = v
	Y = kh
	t = v
	Z = v
	aa = v
	ab = v
	ac = v
	ad = v
	ae = v
	af = v
	ag = v
	ah = v
	goto b
Y:
	kg = 0
	kh = kf
	goto aa
by:
	cI = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d6 = cI
bL:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
bK:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5
	goto bL
bz:
	k2 = m.Env.PyObject_GetAttr(m, l0, eb)
	a = m.M
	l = k2
	goto bA
bC:
	cJ = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ei = cJ
bN:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto n
bM:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh
	goto bN
bD:
	k8 = m.Env.PyObject_GetAttr(m, l0, ek)
	a = m.M
	A = k8
	goto bE
bF:
	lc = m.Env.PyObject_GetAttr(m, A, em)
	a = m.M
	B = lc
	goto bG
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto af
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ey
	ll = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[3])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if eA == ey {
		goto bO
	}
	ln = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, l0, ez)
	a = m.M
	C = ln
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	cL = 0
	if C == cL {
		cC = cL
		goto F
	}
	lp = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[5])))
	lq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if eC == 0 {
		goto bQ
	}
	lr = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, C, eB)
	a = m.M
	D = lr
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if D == 0 {
		cC = cL
		goto F
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto ag
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	lt = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[7])))
	lu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lu)+64))
	if eG == 0 {
		goto bS
	}
	lv = m.G1
	lw = m.Env.Py_EnterRecursiveCall(m, lv+9520)
	a = m.M
	if lw != 0 {
		goto ah
	}
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, D, eF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH != 0 {
		e = eH
		goto ai
	}
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx != 0 {
		goto ah
	}
	ly = m.G1
	lz = m.G16
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+36487)
	a = m.M
ah:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eI
	cC = eI
F:
	X = 0
	r = cC
	s = X
	Y = 545
	t = X
	Z = X
	aa = X
	ab = X
	ac = X
	ad = X
	ae = X
	af = X
	ag = h
	ah = c
	goto b
bH:
	eu = 0
	cK = m.Env.PyObject_Call(m, B, eq, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cK
	if cK != 0 {
		h = cK
		goto ae
	}
	ev = 0
	kc = ev
	kd = eu
	ke = ev
	goto bI
bO:
	lo = m.Env.PyObject_GetAttr(m, l0, ez)
	a = m.M
	C = lo
	goto bP
bQ:
	ls = m.Env.PyObject_GetAttr(m, C, eB)
	a = m.M
	D = ls
	goto bR
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	lB = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[3])))
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if eN == eL {
		goto bT
	}
	lD = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, l0, eM)
	a = m.M
	E = lD
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	cO = 0
	if E == cO {
		cB = cO
		goto G
	}
	lF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[5])))
	lG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if eP == 0 {
		goto bV
	}
	lH = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, E, eO)
	a = m.M
	F = lH
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if F == 0 {
		cB = cO
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eQ {
		goto ak
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eR
	if eR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	lJ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[8])))
	lK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if eT == 0 {
		goto bX
	}
	lL = m.G1
	lM = m.Env.Py_EnterRecursiveCall(m, lL+9520)
	a = m.M
	if lM != 0 {
		goto al
	}
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, F, eS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eU != 0 {
		ai = eU
		goto am
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN != 0 {
		goto al
	}
	lO = m.G1
	lP = m.G16
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+36487)
	a = m.M
al:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	cB = eV
G:
	am = 0
	r = cB
	s = am
	Y = 546
	t = am
	Z = am
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = e
	ag = h
	ah = c
	goto b
bS:
	cM = 0
	cN = m.Env.PyObject_Call(m, D, eF, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cN
	if cN == cM {
		cC = cM
		goto F
	}
	e = cN
	goto ai
bT:
	lE = m.Env.PyObject_GetAttr(m, l0, eM)
	a = m.M
	E = lE
	goto bU
bV:
	lI = m.Env.PyObject_GetAttr(m, E, eO)
	a = m.M
	F = lI
	goto bW
am:
	eW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eW {
		goto an
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eX
	if eX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	lR = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < eZ {
		goto bY
	}
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(lS))) = eZ + 1
bY:
	lT = m.G5
	if c == lT {
		goto H
	}
	lU = m.G11
	if h == lU {
		goto ao
	}
	lV = m.G12
	if h == lV {
		goto ao
	}
	lW = m.G5
	if h != lW {
		goto bZ
	}
ao:
	lX = m.G11
	e2 = base.B2i32(h == lX)
b0:
	if e2 == 0 {
		goto H
	}
	lZ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[9])))
	l1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e4 == 0 {
		goto b1
	}
	l2 = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, l0, e3)
	a = m.M
	ao = l2
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	l4 = m.G5
	if ao != 0 {
		goto b3
	}
	o = 0
	p = 550
	q = l4
a:
	j8 = 0
	dT = o
	dU = j8
	dV = p
	dW = j8
	dX = q
ap:
	j9 = 0
	bE = dT
	bF = dU
	bG = dV
	bH = dW
	bI = j9
	bJ = j9
	bK = dX
h:
	ka = 0
	r = bE
	s = bF
	Y = bG
	t = bH
	Z = bI
	aa = bJ
	ab = ka
	ac = ka
	ad = bK
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
bX:
	cP = 0
	cQ = m.Env.PyObject_Call(m, F, eS, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	if cQ == cP {
		cB = cP
		goto G
	}
	ai = cQ
	goto am
I:
	dT = dR
	dU = g
	dV = b9
	dW = 0
	dX = dS
	goto ap
i:
	dQ = 0
	bE = cy
	bF = dQ
	bG = cz
	bH = dQ
	bI = dQ
	bJ = O
	bK = cA
	goto h
aq:
	cy = 0
	cz = hz
	cA = j7
	goto i
e:
	bE = aZ
	bF = 0
	bG = a0
	bH = a1
	bI = z
	bJ = O
	bK = a2
	goto h
f:
	aZ = aW
	a0 = aX
	a1 = 0
	a2 = aY
	goto e
j:
	bE = cw
	bF = j
	bG = 580
	bH = 0
	bI = z
	bJ = O
	bK = cx
	goto h
g:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2183(m, pW)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	pX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2183(m, pX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn2183(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2183(m, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2183(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn2183(m, bz)
	a = m.M
	Fn2183(m, by)
	a = m.M
	Fn2183(m, bw)
	a = m.M
	p0 = m.G54
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = Fn2377(m, ce, p1)
	a = m.M
	if p2 != 0 {
		goto b4
	}
	al = 583
d:
	Fn2379(m, ce, du, dt, dv)
	a = m.M
	qe = m.G5
	aZ = aU
	a0 = al
	a1 = 0
	a2 = qe
	goto e
k:
	dN = 0
	bw = dN
	bx = cs
	by = dN
	bz = dN
	goto g
ar:
	jM = 0
	bw = jM
	bx = aM
	by = jM
	bz = Q
	goto g
as:
	jL = 0
	aZ = jL
	a0 = cl
	a1 = jL
	a2 = d
	goto e
at:
	pS = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[10])))
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pT)+76))
	if jG == 0 {
		goto b5
	}
	pU = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, l0, jF, bv)
	a = m.M
	jH = pU
b6:
	jI = 0
	if jI <= jH {
		goto b7
	}
	jJ = 0
	r = jI
	s = jJ
	Y = 595
	t = jJ
	Z = dK
	aa = dL
	ab = dM
	ac = bv
	ad = aT
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
H:
	nE = m.G11
	if e == nE {
		goto au
	}
	nF = m.G12
	if e == nF {
		goto au
	}
	nG = m.G5
	if e != nG {
		goto b8
	}
au:
	nH = m.G11
	gR = base.B2i32(e == nH)
b9:
	if gR == 0 {
		goto ca
	}
	nJ = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[11])))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gT == 0 {
		goto cb
	}
	nL = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l0, gS)
	a = m.M
	g = nL
cc:
	nN = m.G5
	be = 0
	b9 = 569
	if g == be {
		o = be
		p = b9
		q = nN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gU {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gU + 1
cd:
	gV = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[12])))
	dg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[13])))
	nP = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, nO, dg, nP)
	a = m.M
	if bf == 0 {
		goto ce
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gW {
		N = bf
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gW + 1
	N = bf
av:
	nV = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[14])))
	nW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if g0 == 0 {
		goto cf
	}
	nX = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, N, gZ)
	a = m.M
	x = nX
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	nZ = m.G5
	if x == 0 {
		dT = be
		dU = g
		dV = b9
		dW = N
		dX = nZ
		goto ap
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	n0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n1 = m.G28
	if n0 == n1 {
		goto ch
	}
	aJ = 0
	g7 = -2147483648
	bg = x
	g8 = b + 4
ci:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn2205(m, bg, g8, g7, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	if aJ == di {
		goto J
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g9 {
		goto J
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ha
	if ha != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	hb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hb {
		goto ax
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hc
	if hc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ax:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	n2 = m.G5
	if aK == dj {
		dR = dj
		dS = n2
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dk = m.Env.PyObject_VectorcallMethod(m, n4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
az:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hi {
		goto aA
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hj
	if hj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	n5 = m.G5
	if dk == 0 {
		o = hh
		p = b9
		q = n5
		goto a
	}
	O = dk
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	n6 = m.G5
	if c != n6 {
		goto cj
	}
	hn = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < ho {
		z = hn
		goto l
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho + 1
	z = hp
l:
	or = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[0])))
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hT == 0 {
		goto ck
	}
	ot = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, l0, hS)
	a = m.M
	j = ot
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	ov = m.G5
	dp = 0
	hU = 579
	if j == dp {
		aW = dp
		aX = hU
		aY = ov
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hV {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hV + 1
cm:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	ow = m.G5
	if P == 0 {
		cw = dp
		cx = ow
		goto j
	}
	hW = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[16])))
	oz = m.Env.PyDict_SetItem(m, P, oy, O)
	a = m.M
	oA = m.G5
	if oz < hW {
		cw = hW
		cx = oA
		goto j
	}
	hX = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[17])))
	oD = m.Env.PyDict_SetItem(m, P, oC, ai)
	a = m.M
	oE = m.G5
	if oD < hX {
		cw = hX
		cx = oE
		goto j
	}
	hY = 0
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[18])))
	oH = m.Env.PyDict_SetItem(m, P, oG, z)
	a = m.M
	oI = m.G5
	if oH < hY {
		cw = hY
		cx = oI
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	hZ = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bk = m.Env.PyObject_VectorcallMethod(m, oK, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	h0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h0 {
		goto aC
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if h1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	h2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h2 {
		goto aD
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h3
	if h3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h5 {
		goto aE
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h6
	if h6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h7
	oL = m.G5
	if bk == h7 {
		aW = h4
		aX = hU
		aY = oL
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h8 {
		goto aF
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h9
	if h9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aF:
	ia = 4
	cd = b + ia
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oM = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	dq = oM
cn:
	aw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aw == 0 {
		goto co
	}
	oN = m.G5
	if aw != oN {
		goto cp
	}
co:
	ib = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if ib != 0 {
		dq = ib
		goto cn
	}
	dr = 0
	dt = dr
	du = dr
	dv = dr
cq:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ie
	ig = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[12])))
	dw = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[20])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dw, oQ)
	a = m.M
	if bl == ie {
		goto cr
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ih {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ih + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	aM = bl
ct:
	ik = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[21])))
	oV = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oU, dy, oV)
	a = m.M
	if bm == 0 {
		goto cu
	}
	il = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < il {
		Q = bm
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = il + 1
	Q = bm
aG:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[12])))
	dz = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[22])))
	o0 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oZ, dz, o0)
	a = m.M
	if bn == io {
		goto cv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iq {
		R = bn
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq + 1
	R = bn
aH:
	o4 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[23])))
	o5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iu == 0 {
		goto cw
	}
	o6 = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, R, it)
	a = m.M
	S = o6
cx:
	if S != 0 {
		goto cy
	}
	bw = R
	bx = aM
	by = 0
	bz = Q
	goto g
bZ:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	lY = m.G5
	if e0 <= e1 {
		e2 = e1
		goto b0
	}
	o = e0
	p = 550
	q = lY
	goto a
b1:
	l3 = m.Env.PyObject_GetAttr(m, l0, e3)
	a = m.M
	ao = l3
	goto b2
b3:
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	l5 = m.G5
	if ao == l5 {
		goto H
	}
	l6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[0])))
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if e8 == 0 {
		goto cz
	}
	l8 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l0, e7)
	a = m.M
	n = l8
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	ma = m.G5
	e9 = 551
	if n != 0 {
		goto cB
	}
	o = 0
	p = e9
	q = ma
	goto a
cz:
	l9 = m.Env.PyObject_GetAttr(m, l0, e7)
	a = m.M
	n = l9
	goto cA
cB:
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	fb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	a6 = m.Env.PyObject_VectorcallMethod(m, mc, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if fc < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
K:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS
	md = m.G5
	if a6 == cS {
		o = cS
		p = e9
		q = md
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fg {
		goto aJ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fh
	if fh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	me = m.G11
	if e == me {
		goto aK
	}
	mf = m.G12
	if e == mf {
		goto aK
	}
	mg = m.G5
	if e != mg {
		goto cE
	}
aK:
	mh = m.G11
	fk = base.B2i32(e == mh)
cF:
	mj = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[9])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if fk == 0 {
		goto cG
	}
	if bV == 0 {
		goto cH
	}
	ml = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, l0, bU)
	a = m.M
	ap = ml
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	mn = m.G5
	cT = 0
	cU = 554
	if ap == cT {
		o = cT
		p = cU
		q = mn
		goto a
	}
	mo = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[11])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if fm == 0 {
		goto cJ
	}
	mq = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	aq = mq
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	ms = m.G5
	if aq == 0 {
		o = cT
		p = cU
		q = ms
		goto a
	}
	mt = m.G5
	cV = 0
	bW = Fn2336(m, ap, aq, cV)
	a = m.M
	if bW == cV {
		o = cV
		p = cU
		q = mt
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fp {
		ar = bW
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fq
	if fq != 0 {
		ar = bW
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = bW
L:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fr
	fs = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[12])))
	cX = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[25])))
	my = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cX, my)
	a = m.M
	if a7 == fr {
		goto cL
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ft {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	as = a7
cN:
	mE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[26])))
	mF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fx == 0 {
		goto cO
	}
	mG = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, as, fw)
	a = m.M
	i = mG
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	mI = m.G5
	cZ = 556
	if i != 0 {
		goto cQ
	}
	bY = 0
	bZ = cZ
	b0 = mI
M:
	f1 = 0
	gK = bY
	gL = f1
	gM = bZ
	gN = f1
	gO = b0
cR:
	df = 0
	r = gK
	s = gL
	Y = gM
	t = gN
	Z = df
	aa = df
	ab = df
	ac = ar
	ad = gO
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
cD:
	cR = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fe = cR
cT:
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto K
cS:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto K
	}
	fe = fd
	goto cT
cE:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	mi = m.G5
	if fi <= fj {
		fk = fj
		goto cF
	}
	o = fi
	p = 554
	q = mi
	goto a
cG:
	if bV == 0 {
		goto cU
	}
	mu = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, l0, bU)
	a = m.M
	cW = mu
cV:
	mw = m.G5
	if cW != 0 {
		ar = cW
		goto L
	}
	o = 0
	p = 554
	q = mw
	goto a
cH:
	mm = m.Env.PyObject_GetAttr(m, l0, bU)
	a = m.M
	ap = mm
	goto cI
cJ:
	mr = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	aq = mr
	goto cK
cU:
	mv = m.Env.PyObject_GetAttr(m, l0, bU)
	a = m.M
	cW = mv
	goto cV
N:
	gK = dd
	gL = i
	gM = cZ
	gN = 0
	gO = de
	goto cR
aM:
	dd = 0
	de = gJ
	goto N
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	c3 = m1
cX:
	at = *(*int32)(unsafe.Add(a, uint32(c3)))
	if at == 0 {
		goto cY
	}
	m2 = m.G5
	if at != m2 {
		goto cZ
	}
cY:
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if f2 != 0 {
		c3 = f2
		goto cX
	}
	c4 = 0
	c6 = c4
	c7 = c4
	c8 = c4
c0:
	m4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[0])))
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if f6 == 0 {
		goto c1
	}
	m6 = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	u = m6
c2:
	f7 = 558
	if u == 0 {
		b4 = f7
		goto aN
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f8 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f8 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f9 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	b2 = m.Env.PyObject_VectorcallMethod(m, m9, b, int32(-2147483645), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if ga < 1073741824 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
O:
	if b2 == 0 {
		b4 = f7
		goto aN
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ge {
		goto aO
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf
	if gf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	gg = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[29])))
	gh = Fn2205(m, nb, b+4, -2147483646, b3)
	a = m.M
	Fn2183(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if gh != 0 {
		goto c5
	}
	b4 = 559
aN:
	I = 0
	Fn2183(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	Fn2183(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn2183(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2183(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	nd = m.G54
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = Fn2377(m, b1, ne)
	a = m.M
	if nf == I {
		L = b4
		goto c
	}
	gi = m.G1
	Fn2215(m, gi+51078, b4, gi+741)
	a = m.M
	Fn2378(m, b1, b+44, b+40, b+36)
	a = m.M
	ng = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < ba {
		goto P
	}
	nh = m.G5
	*(*int32)(unsafe.Add(a, uint32(nh))) = ba + 1
	if ba == 1073741823 {
		goto P
	}
	ni = m.G5
	*(*int32)(unsafe.Add(a, uint32(ni))) = ba
	if ba != 0 {
		goto P
	}
	nj = m.G5
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
P:
	nk = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[0])))
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gk == 0 {
		goto c6
	}
	nm = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, l0, gj)
	a = m.M
	J = nm
c7:
	gn = 563
	if J == 0 {
		L = gn
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gp {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gp + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	gq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[31])))
	gr = 0
	b5 = m.Env.PyObject_VectorcallMethod(m, ns, b, int32(-2147483646), gr)
	a = m.M
	Fn2183(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto aP
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	if b5 == 0 {
		L = gn
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aQ:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[32])))
	K = Fn2197(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	aG = 564
	if K == 0 {
		L = aG
		goto c
	}
	nv = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[33])))
	nw = m.G5
	if db == nw {
		goto c9
	}
	gw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(gw)+84))
	ny = m.G10
	if gw == ny {
		goto aR
	}
	if nx&268435456 == 0 {
		goto aR
	}
c9:
	nz = m.Env.PyNumber_Remainder(m, db, H)
	a = m.M
	aH = nz
da:
	if aH == 0 {
		L = aG
		goto c
	}
	nB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	nC = m.G28
	if nB == nC {
		goto db
	}
	au = K
	b6 = b + 4
	bc = 0
	b7 = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	bd = Fn2205(m, au, b6, b7, 0)
	a = m.M
	Fn2183(m, bc)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto aS
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gC
	if gC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aS:
	gD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aT:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	if bd == gF {
		L = aG
		goto c
	}
	gG = 0
	Fn2252(m, bd, gG, gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gH {
		L = aG
		goto c
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI
	if gI != 0 {
		L = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	L = aG
c:
	Fn2379(m, b1, c8, c6, c7)
	a = m.M
	nD = m.G5
	b8 = 0
	r = I
	s = b8
	Y = L
	t = b8
	Z = b8
	aa = b8
	ab = H
	ac = ar
	ad = nD
	ae = ai
	af = e
	ag = h
	ah = c
	goto b
cL:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto aU
	}
	mz = m.G15
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, fu, mA)
	a = m.M
	if mB != 0 {
		goto dc
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	mC = m.G5
	bY = fv
	bZ = 556
	b0 = mC
	goto M
aU:
	cY = Fn2218(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	mD = m.G5
	if cY != 0 {
		as = cY
		goto cN
	}
	bY = 0
	bZ = 556
	b0 = mD
	goto M
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cO:
	mH = m.Env.PyObject_GetAttr(m, as, fw)
	a = m.M
	i = mH
	goto cP
cQ:
	fy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fy {
		goto aV
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fz
	if fz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fA + 1
dd:
	fB = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[12])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[25])))
	mK = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c0, mK)
	a = m.M
	if a8 == 0 {
		goto de
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fC {
		G = a8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fC + 1
	G = a8
aW:
	mQ = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[34])))
	mR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if fG == 0 {
		goto df
	}
	mS = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, G, fF)
	a = m.M
	w = mS
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	mU = m.G5
	if w == 0 {
		dd = G
		de = mU
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto aX
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aX:
	mV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mW = m.G28
	if mV == mW {
		goto dh
	}
	aE = 0
	a9 = w
	fN = -2147483647
	fO = b + 4
di:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	fP = 0
	aF = Fn2205(m, a9, fO, fN, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aE == fP {
		goto R
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto R
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	fS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aY:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	mX = m.G5
	if aF == c2 {
		dd = c2
		de = mX
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	H = m.Env.PyObject_VectorcallMethod(m, mZ, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fU {
		goto aZ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fV
	if fV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	fW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fW {
		goto a0
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fX
	if fX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fZ {
		goto a1
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	m0 = m.G5
	if H != 0 {
		goto cW
	}
	bY = fY
	bZ = cZ
	b0 = m0
	goto M
de:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto dj
	}
	mL = m.G15
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.G5
	mO = m.Env.PyErr_GivenExceptionMatches(m, fD, mM)
	a = m.M
	if mO == 0 {
		gJ = mN
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	mP = m.G5
	fE = Fn2218(m, c0)
	a = m.M
	if fE == 0 {
		gJ = mP
		goto aM
	}
	G = fE
	goto aW
df:
	mT = m.Env.PyObject_GetAttr(m, G, fF)
	a = m.M
	w = mT
	goto dg
dh:
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fJ + 1
dk:
	fK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fK {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fK + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto a2
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	aE = c1
	a9 = bX
	fN = 2
	fO = b
	goto di
cZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = f3 + 1
dm:
	c5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f4 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f4 + 1
dn:
	m3 = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	c6 = at
	c7 = m3
	c8 = c5
	goto c0
c1:
	m7 = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	u = m7
	goto c2
c6:
	nq = m.Env.PyObject_GetAttr(m, l0, gj)
	a = m.M
	J = nq
	goto c7
c5:
	nn = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < gl {
		goto a3
	}
	no = m.G5
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = gm
	if gm != 0 {
		goto a3
	}
	np = m.G5
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
a3:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	Fn2183(m, c8)
	a = m.M
	Fn2183(m, c6)
	a = m.M
	Fn2183(m, c7)
	a = m.M
	dK = da
	dL = da
	dM = H
	bv = ar
	aT = gh
	goto at
c4:
	c9 = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 == 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gc = c9
dp:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto O
do:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gb {
		goto O
	}
	gc = gb
	goto dp
aR:
	nA = m.Env.PyUnicode_Format(m, db, H)
	a = m.M
	aH = nA
	goto da
db:
	aI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gx {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx + 1
dq:
	gy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gy {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gy + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	dc = 2
	gz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gz {
		au = aI
		b6 = b
		bc = bb
		b7 = dc
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gA
	if gA != 0 {
		au = aI
		b6 = b
		bc = bb
		b7 = dc
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	au = aI
	b6 = b
	bc = bb
	b7 = dc
	goto Q
b8:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	nI = m.G5
	if gP <= gQ {
		gR = gQ
		goto b9
	}
	o = gP
	p = 569
	q = nI
	goto a
ca:
	hk = m.G5
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < hl {
		O = hk
		goto aB
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = hl + 1
	O = hm
	goto aB
cb:
	nM = m.Env.PyObject_GetAttr(m, l0, gS)
	a = m.M
	g = nM
	goto cc
ce:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto ds
	}
	nQ = m.G15
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.G5
	nT = m.Env.PyErr_GivenExceptionMatches(m, gX, nR)
	a = m.M
	if nT == 0 {
		dR = be
		dS = nS
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	nU = m.G5
	gY = Fn2218(m, dg)
	a = m.M
	if gY == 0 {
		dR = be
		dS = nU
		goto I
	}
	N = gY
	goto av
cf:
	nY = m.Env.PyObject_GetAttr(m, N, gZ)
	a = m.M
	x = nY
	goto cg
ch:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g3 + 1
dt:
	g4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < g4 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = g4 + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a4:
	aJ = dh
	g7 = 1
	bg = ca
	g8 = b
	goto ci
cj:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+87)))
	if n8&8 == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hq {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hq + 1
dw:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hr
	hs = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[12])))
	dl = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[13])))
	oa = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, n9, dl, oa)
	a = m.M
	if bh == hr {
		goto dx
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ht {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ht + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	av = bh
dz:
	og = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[14])))
	oh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hy == 0 {
		goto dA
	}
	oi = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, av, hx)
	a = m.M
	y = oi
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	ok = m.G5
	hz = 574
	if y == 0 {
		j7 = ok
		goto aq
	}
	hA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hA {
		goto a5
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hB
	if hB != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ol = *(*int32)(unsafe.Add(a, uint32(y)+4))
	om = m.G28
	if ol == om {
		goto dC
	}
	aL = 0
	bi = y
	hG = -2147483648
	hH = b + 4
dD:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	bj = Fn2205(m, bi, hH, hG, dn)
	a = m.M
	if aL == dn {
		goto S
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hI {
		goto S
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hJ
	if hJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hN
	on = m.G5
	if bj == hN {
		cy = hK
		cz = hz
		cA = on
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	do = m.Env.PyObject_VectorcallMethod(m, op, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto a7
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hP
	if hP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hQ {
		goto a8
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR
	if hR != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	oq = m.G5
	if do == 0 {
		j7 = oq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	z = do
	goto l
dv:
	hw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hw {
		z = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hw + 1
	z = c
	goto l
dx:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a9
	}
	ob = m.G15
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_GivenExceptionMatches(m, hu, oc)
	a = m.M
	if od != 0 {
		goto dE
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hv
	oe = m.G5
	cy = hv
	cz = 574
	cA = oe
	goto i
a9:
	dm = Fn2218(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dm
	of = m.G5
	if dm != 0 {
		av = dm
		goto dz
	}
	cy = 0
	cz = 574
	cA = of
	goto i
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dA:
	oj = m.Env.PyObject_GetAttr(m, av, hx)
	a = m.M
	y = oj
	goto dB
dC:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hC {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hC + 1
dF:
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hD + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		goto ba
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	aL = cb
	bi = cc
	hG = 1
	hH = b
	goto dD
ck:
	ou = m.Env.PyObject_GetAttr(m, l0, hS)
	a = m.M
	j = ou
	goto cl
cp:
	ic = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ic {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ic + 1
dH:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < id {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = id + 1
dI:
	oO = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	dt = aw
	du = ds
	dv = oO
	goto cq
cr:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto bb
	}
	oR = m.G15
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, ii, oS)
	a = m.M
	if oT != 0 {
		goto dJ
	}
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	cs = ij
	goto k
bb:
	dx = Fn2218(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx
	if dx != 0 {
		aM = dx
		goto ct
	}
	cs = 0
	goto k
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cu:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto dK
	}
	oW = m.G15
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, im, oX)
	a = m.M
	if oY == 0 {
		cs = aM
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	in = Fn2218(m, dy)
	a = m.M
	if in == 0 {
		cs = aM
		goto k
	}
	Q = in
	goto aG
cv:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto dL
	}
	o1 = m.G15
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, ir, o2)
	a = m.M
	if o3 == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	is = Fn2218(m, dz)
	a = m.M
	if is == 0 {
		goto ar
	}
	R = is
	goto aH
cw:
	o7 = m.Env.PyObject_GetAttr(m, R, it)
	a = m.M
	S = o7
	goto cx
cy:
	iv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iv {
		goto bc
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iw
	if iw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bc:
	o8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o9 = m.G28
	if o8 == o9 {
		goto dM
	}
	iB = 0
	iC = -2147483648
	aN = S
	iD = b | ia
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = iB
	pa = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[36])))
	if ax == 0 {
		iL = aM
		iM = aN
		goto dO
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE + 1
dP:
	pb = m.Env.PyObject_Vectorcall(m, aN, iD, iC, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pb
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cg == 0 {
		goto T
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bd:
	iJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iJ {
		goto be
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iK
	if iK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
be:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bo != 0 {
		goto dQ
	}
	iL = aj
	iM = 0
dO:
	bw = 0
	bx = iL
	by = iM
	bz = Q
	goto g
dM:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	dA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ix {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ix + 1
dR:
	iy = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iy {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = iy + 1
dS:
	iz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iz {
		goto bf
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iA
	if iA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bf:
	iB = cf
	iC = 1
	aN = dA
	iD = b
	goto dN
dQ:
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pd = m.G28
	if pc == pd {
		goto dT
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = aj
	bp = pe
	ch = -2147483646
	ci = cd
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	iR = 0
	d = Fn2205(m, ay, ci, ch, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn2183(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iS {
		goto bg
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iT
	if iT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	iU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bh:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bi:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	if d == bq {
		bw = bq
		bx = iW
		by = bq
		bz = bq
		goto g
	}
	pf = m.G5
	iZ = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < iZ {
		goto bj
	}
	pg = m.G5
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = i0
	if i0 != 0 {
		goto bj
	}
	ph = m.G5
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
bj:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i1
	Fn2183(m, du)
	a = m.M
	Fn2183(m, dt)
	a = m.M
	Fn2183(m, dv)
	a = m.M
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[37])))
	if pj == i1 {
		goto bk
	}
	pk = m.G5
	if d != pk {
		goto bk
	}
	cj = 0
	pl = m.G50
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	Fn2252(m, pm, cj, cj)
	a = m.M
	pn = m.G5
	aZ = cj
	a0 = 588
	a1 = cj
	a2 = pn
	goto e
dT:
	aO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iN + 1
dU:
	iO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iO {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = iO + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	dB = 3
	iP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iP {
		ay = aP
		bp = aO
		ch = dB
		ci = b
		goto U
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iQ
	if iQ != 0 {
		ay = aP
		bp = aO
		ch = dB
		ci = b
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ay = aP
	bp = aO
	ch = dB
	ci = b
	goto U
bk:
	po = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[38])))
	pp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if i3 == 0 {
		goto dW
	}
	pq = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, d, i2)
	a = m.M
	az = pq
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	if az != 0 {
		goto dY
	}
	i4 = 0
	aZ = i4
	a0 = 590
	a1 = i4
	a2 = d
	goto e
dW:
	pr = m.Env.PyObject_GetAttr(m, d, i2)
	a = m.M
	az = pr
	goto dX
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+84))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bl:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ck
	if pt&268435456 == ck {
		goto dZ
	}
	pu = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[38])))
	pv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if i8 == 0 {
		goto d0
	}
	pw = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, d, i7)
	a = m.M
	aQ = pw
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	cl = 591
	if aQ == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i9 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i9 + 1
d2:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[13])))
	ak = Fn2197(m, pz)
	a = m.M
	if ak == cm {
		aW = cm
		aX = cl
		aY = d
		goto f
	}
	pA = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[14])))
	pB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if jb == 0 {
		goto d3
	}
	pC = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, ak, ja)
	a = m.M
	T = pC
d4:
	if T == 0 {
		aZ = cm
		a0 = cl
		a1 = ak
		a2 = d
		goto e
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jc {
		goto bm
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jd
	if jd != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	pE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pF = m.G28
	if pE == pF {
		goto d5
	}
	aA = T
	cn = 0
	co = -2147483648
	cp = cd
V:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	bs = Fn2205(m, aA, cp, co, dD)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2183(m, pG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	ji = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ji {
		goto bn
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jj
	if jj != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bn:
	if bs == 0 {
		goto as
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = jk
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	jl = 0
	dE = m.Env.PyObject_VectorcallMethod(m, pI, b, int32(-2147483646), jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dE
	Fn2183(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jm {
		goto bo
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jn
	if jn != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jo = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jo {
		goto bp
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jp
	if jp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bp:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dG
	if dE == dG {
		aW = dG
		aX = cl
		aY = d
		goto f
	}
	jD = dE
d6:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jE
	dK = z
	dL = O
	dM = jE
	bv = jD
	aT = d
	goto at
dZ:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	dH = 593
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[20])))
	U = Fn2197(m, pK)
	a = m.M
	if U == jq {
		aW = ck
		aX = dH
		aY = d
		goto f
	}
	pL = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[38])))
	pM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	js = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if js == 0 {
		goto d7
	}
	pN = m.T0[js].(func(*base.Module, int32, int32) int32)(m, d, jr)
	a = m.M
	aB = pN
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	if aB != 0 {
		goto d9
	}
	bE = ck
	bF = U
	bG = dH
	bH = 0
	bI = z
	bJ = O
	bK = d
	goto h
d0:
	px = m.Env.PyObject_GetAttr(m, d, i7)
	a = m.M
	aQ = px
	goto d1
d3:
	pD = m.Env.PyObject_GetAttr(m, ak, ja)
	a = m.M
	T = pD
	goto d4
d5:
	aR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	br = *(*int32)(unsafe.Add(a, uint32(T)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = je + 1
ea:
	jf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jf {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jf + 1
eb:
	dC = 1
	jg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jg {
		aA = br
		cn = aR
		co = dC
		cp = b
		goto V
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jh
	if jh != 0 {
		aA = br
		cn = aR
		co = dC
		cp = b
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	aA = br
	cn = aR
	co = dC
	cp = b
	goto V
d7:
	pO = m.Env.PyObject_GetAttr(m, d, jr)
	a = m.M
	aB = pO
	goto d8
d9:
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pQ = m.G28
	if pP == pQ {
		goto ec
	}
	bu = 0
	aC = U
	cq = -2147483646
	cr = cd
W:
	pR = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	jx = 0
	dJ = Fn2205(m, aC, cr, cq, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn2183(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jy {
		goto bq
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jz
	if jz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bq:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jB {
		goto br
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jC
	if jC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	if dJ == 0 {
		aW = jA
		aX = dH
		aY = d
		goto f
	}
	jD = dJ
	goto d6
ec:
	aS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	bt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jt {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jt + 1
ed:
	ju = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ju {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ju + 1
ee:
	dI = 3
	jv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jv {
		bu = aS
		aC = bt
		cq = dI
		cr = b
		goto W
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jw
	if jw != 0 {
		bu = aS
		aC = bt
		cq = dI
		cr = b
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bu = aS
	aC = bt
	cq = dI
	cr = b
	goto W
b5:
	pV = m.Env.PyObject_SetAttr(m, l0, jF, bv)
	a = m.M
	jH = pV
	goto b6
b7:
	jK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jK {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK + 1
ef:
	kz = aT
	bL = dK
	bM = dL
	bN = dM
	bO = bv
	bP = aT
	bQ = ai
	bR = e
	bS = h
	bT = c
	goto bJ
b4:
	dO = m.G1
	Fn2215(m, dO+51078, 583, dO+741)
	a = m.M
	Fn2378(m, ce, b+36, b+28, b+32)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[0])))
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(p3)+72))
	if jO == 0 {
		goto eg
	}
	p4 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, l0, jN)
	a = m.M
	V = p4
eh:
	jP = 585
	if V == 0 {
		al = jP
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jQ {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	jR = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[31])))
	jS = 0
	ct = m.Env.PyObject_VectorcallMethod(m, p7, b, int32(-2147483646), jS)
	a = m.M
	Fn2183(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto bs
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bs:
	if ct == 0 {
		al = jP
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bt:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[32])))
	W = Fn2197(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bA = 586
	if W == 0 {
		al = bA
		goto d
	}
	qa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qb = m.G28
	if qa == qb {
		goto ej
	}
	bC = 0
	cu = -2147483647
	aD = W
	cv = cd
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qd
	bD = Fn2205(m, aD, cv, cu, 0)
	a = m.M
	Fn2183(m, bC)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j1 {
		goto bu
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j2
	if j2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	if bD == j3 {
		al = bA
		goto d
	}
	j4 = 0
	Fn2252(m, bD, j4, j4)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < j5 {
		al = bA
		goto d
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = j6
	if j6 != 0 {
		al = bA
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	al = bA
	goto d
eg:
	p5 = m.Env.PyObject_GetAttr(m, l0, jN)
	a = m.M
	V = p5
	goto eh
ej:
	aV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jX + 1
ek:
	jY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	dP = 2
	jZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jZ {
		bC = bB
		cu = dP
		aD = aV
		cv = b
		goto X
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j0
	if j0 != 0 {
		bC = bB
		cu = dP
		aD = aV
		cv = b
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bC = bB
	cu = dP
	aD = aV
	cv = b
	goto X
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var pJ, b, pK, bb, pL, ho, pM, pN, pO, pP, pQ, er, hp, pR, hq, hr int32
	var bC, hs, pS, pT, ht, pU, pV, pW, es, hu, et, pX, pY, hv, pZ, p0 int32
	var bD, i, hw, hx, f, hy, p1, hz, p2, hA, p3, p4, c, bE, p5, aw int32
	var p6, hB, p7, p8, p9, qa, qb, eu, hC, qc, qd, hD, qe, ev, qf, bF int32
	var hE, hF, qg, qh, qi, hG, r, qj, ew, qk, ql, qm, qn, qo, qp, qq int32
	var n, ex, ey, hH, qr, qs, qt, qu, ez, qv, qw, qx, qy, bc, hI, hJ int32
	var qz, qA, eA, eB, hK, hL, hM, hN, bG, hO, hP, bd, q, hQ, hR, hS int32
	var hT, hU, hV, eC, hW, qB, eD, qC, bH, hX, hY, qD, qE, qF, hZ, ax int32
	var v, s, h0, h1, h2, F, ag, bI, be, h3, j, o, t, w, am, G int32
	var h4, qG, qH, bJ, bK, h5, h6, eE, eF, h7, h8, dt, an, du, ay, h9 int32
	var d, ia, ib, ic, id, eG, ie, ig, qI, dv, qJ, ih, qK, qL, qM, qN int32
	var qO, eH, ii, qP, bL, qQ, ij, qR, qS, qT, qU, qV, eI, ik, il, qW int32
	var qX, bM, bN, im, in, eJ, eK, io, ip, dw, ao, dx, az, iq, x, ir int32
	var is, it, iu, iv, qY, qZ, q0, q1, eL, q2, q3, q4, q5, H, iw, ix int32
	var iy, iz, iA, q6, eM, q7, bO, iB, iC, q8, q9, ra, iD, I, iE, rb int32
	var rc, rd, re, eN, rf, rg, rh, ri, ap, dy, bP, bQ, dz, iF, rj, rk int32
	var eO, eP, iG, iH, iI, iJ, iK, bf, iL, bR, bg, iM, iN, iO, iP, iQ int32
	var iR, y, dA, iS, iT, iU, iV, iW, rl, eQ, rm, bS, iX, iY, rn, ro int32
	var rp, iZ, ah, rq, rr, eR, eS, i0, i1, i2, i3, bT, bh, i4, i5, bi int32
	var i6, i7, i8, i9, ja, J, jb, jc, jd, je, jf, bj, jg, jh, p, dB int32
	var ji, jj, jk, jl, jm, bk, jn, jo, bl, jp, jq, ai, bU, jr, js, jt int32
	var ju, jv, rs, eT, rt, bV, jw, jx, ru, rv, rw, jy, aA, jz, bm, jA int32
	var jB, rx, eU, ry, rz, rA, rB, rC, rD, rE, aq, K, jC, jD, jE, jF int32
	var rF, bW, rG, jG, rH, rI, rJ, rK, rL, eV, jH, dC, jI, jJ, jK, rM int32
	var eW, rN, bX, jL, jM, rO, rP, rQ, jN, aj, rR, rS, eX, eY, jO, jP int32
	var jQ, jR, bY, bn, jS, jT, bo, jU, jV, jW, jX, jY, jZ, j0, j1, dD int32
	var j2, j3, j4, j5, j6, eZ, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, fa, kw, kx, ky, kz, kA, kB int32
	var kC, bZ, b0, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, fb, kN, kO int32
	var kP, kQ, kR, kS, kT, kU, b1, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, L, fc, b2, lm, rT, rU, fd, rV, rW, rX, rY, rZ, ln, lo int32
	var lp, lq, dE, b3, z, A, N, aB, l, lr, r0, r1, b4, b5, ls, lt int32
	var fe, ff, lu, lv, aC, ar, dF, dG, lw, k, lx, ly, lz, lA, lB, lC int32
	var lD, lE, r2, fg, r3, b6, lF, lG, r4, r5, r6, lH, aD, lI, aE, lJ int32
	var lK, lL, r7, fh, r8, b7, lM, lN, r9, sa, sb, lO, aF, g, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, b8, e, lX, lY, sc, aG, sd, lZ, se, sf int32
	var sg, sh, si, fi, l3, sj, sk, fj, bp, sl, b9, as, l4, l5, l6, l7 int32
	var l8, sm, fk, sn, ca, l9, ma, so, sp, sq, mb, B, bq, cb, at, mc int32
	var md, sr, ss, fl, fm, me, mf, mg, mh, br, cc, mi, mj, bs, mk, ml int32
	var mm, mn, mo, mp, cd, mq, mr, ms, mt, mu, mv, h, mw, st, su, ce int32
	var cf, mx, my, fn, fo, mz, mA, dH, au, dI, aH, mB, O, mC, mD, mE int32
	var mF, fp, mG, mH, sv, bt, sw, mI, sx, sy, sz, sA, sB, fq, mJ, sC int32
	var sD, mK, mL, sE, sF, fr, sG, sH, sI, sJ, aI, sK, bu, dJ, mM, mN int32
	var mO, mP, mQ, mR, mS, sL, fs, sM, cg, mT, mU, sN, sO, sP, mV, P int32
	var ch, ci, sQ, sR, ft, fu, mW, mX, mY, mZ, m0, bv, cj, m1, bw, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, dK, nc, bx, nd, ne, nf, ck int32
	var dL, dM, ng, nh, ni, nj, fv, fw, fx, fy, nk, nl, nm, nn, no, np int32
	var fz, nq, nr, ns, nt, nu, fA, nv, nw, nx, ny, nz, nA, nB, nC, nD int32
	var nE, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, nF, nG int32
	var sS, fO, sT, cl, nH, nI, sU, sV, sW, nJ, C, nK, sX, sY, cm, cn int32
	var nL, nM, fP, fQ, nN, nO, aJ, dN, dO, av, nP, D, nQ, nR, nS, nT int32
	var nU, sZ, s0, s1, s2, fR, s3, s4, s5, s6, by, nV, nW, s7, s8, fS int32
	var fT, nX, nY, nZ, n0, n1, bz, n2, co, bA, n3, n4, n5, n6, n7, n8 int32
	var bB, Q, n9, oa, ob, oc, od, oe, of, ak, og, oh, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, E, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, oi, oj, d4, d5, d6, d7, al, ok, ol int32
	var om, on, oo, op, oq, or, os, ot, ou, ov, ow, gl, gm, d8, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, ox, oy, gC, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, oz int32
	var oA, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, oS, oT int32
	var oU, oV, gD, gE, gF, aY, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int32
	var pb, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var pc, g6, g7, u, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, pd, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, pe, pf, ep, aZ, a0, eq, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var s9, ta, tb, tc, td, te, tf, tg, th, pE, do, ti, tj, tk, tl, tm float64
	var pF, dp, tn, pG, dq, to, tp, tq, tr, ts, hn, tt, tu, tv, tw, tx float64
	var pH, dr, ty, pI, ds float64
	pJ = m.G0
	b = pJ - 16
	m.G0 = b
	pK = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[41])))
	pL = m.G5
	if bb == pL {
		goto at
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = m.G27
	if ho != pM {
		goto cx
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ta = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	if base.F64_le(s9, ta) == 0 {
		bC = bb
		goto au
	}
d:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pY
	hv = 688
	pZ = m.G38
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	bD = Fn2741(m, p0, b+12, -2147483647)
	a = m.M
	if bD == et {
		g6 = et
		g7 = hv
		goto p
	}
	i = 0
	Fn2788(m, bD, i, i, i)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hw {
		R = i
		S = b
		T = i
		U = i
		V = hv
		W = i
		X = i
		Y = i
		Z = i
		aa = i
		ab = i
		ac = i
		ad = i
		ae = i
		af = i
		goto a
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hx
	f = 0
	hy = 688
	if hx != 0 {
		R = f
		S = b
		T = f
		U = f
		V = hy
		W = f
		X = f
		Y = f
		Z = f
		aa = f
		ab = f
		ac = f
		ad = f
		ae = f
		af = f
		goto a
	}
	oW = f
	oX = b
	oY = f
	oZ = f
	o0 = hy
	o1 = bD
	o2 = f
	o3 = f
	o4 = f
	o5 = f
	o6 = f
	o7 = f
	o8 = f
	o9 = f
	pa = f
	pb = f
cy:
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
	gR = oW
	gS = oX
	gT = oY
	gU = oZ
	gV = o0
	gW = o2
	gX = o3
	gY = o4
	gZ = o5
	g0 = o6
	g1 = o7
	g2 = o8
	g3 = o9
	g4 = pa
	g5 = pb
av:
	R = gT
	S = gS
	T = gR
	U = gU
	V = gV
	W = gW
	X = gX
	Y = gY
	Z = gZ
	aa = g0
	ab = g1
	ac = g2
	ad = g3
	ae = g4
	af = g5
a:
	pd = m.G1
	Fn2755(m, pd+43944, V, pd+1948)
	a = m.M
	g8 = R
	g9 = S
	ha = T
	hb = U
	hc = 0
	hd = W
	he = X
	hf = Y
	hg = Z
	hh = aa
	hi = ab
	hj = ac
	hk = ad
	hl = ae
	hm = af
cz:
	if g8 == 0 {
		ep = g9
		aZ = ha
		a0 = hb
		eq = hc
		a1 = hd
		a2 = he
		a3 = hf
		a4 = hg
		a5 = hh
		a6 = hi
		a7 = hj
		a8 = hk
		a9 = hl
		ba = hm
		goto q
	}
	c9 = g8
	da = g9
	db = ha
	dc = hb
	dd = hc
	de = hd
	df = he
	dg = hf
	dh = hg
	di = hh
	dj = hi
	dk = hj
	dl = hk
	dm = hl
	dn = hm
aw:
	pe = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < pe {
		ep = da
		aZ = db
		a0 = dc
		eq = dd
		a1 = de
		a2 = df
		a3 = dg
		a4 = dh
		a5 = di
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		goto q
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pf
	if pf != 0 {
		ep = da
		aZ = db
		a0 = dc
		eq = dd
		a1 = de
		a2 = df
		a3 = dg
		a4 = dh
		a5 = di
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		goto q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	ep = da
	aZ = db
	a0 = dc
	eq = dd
	a1 = de
	a2 = df
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	a9 = dm
	ba = dn
q:
	if ba == 0 {
		goto r
	}
	pg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pg {
		goto r
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ph
	if ph != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	if a9 == 0 {
		goto s
	}
	pi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pi {
		goto s
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pj
	if pj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	pk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pk {
		goto t
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pl
	if pl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	pm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pm {
		goto u
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pn
	if pn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if a7 == 0 {
		goto v
	}
	po = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < po {
		goto v
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pp
	if pp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
v:
	if a6 == 0 {
		goto w
	}
	pq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pq {
		goto w
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pr
	if pr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ps {
		goto x
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pt
	if pt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a4 == 0 {
		goto y
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pu {
		goto y
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pv
	if pv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
y:
	if a3 == 0 {
		goto z
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pw {
		goto z
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = px
	if px != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	if a2 == 0 {
		goto A
	}
	py = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < py {
		goto A
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pz
	if pz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	pA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pA {
		goto B
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pB
	if pB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	pC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pC {
		goto C
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pD
	if pD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	m.G0 = ep + 16
	return eq
p:
	u = 0
	R = u
	S = b
	T = u
	U = g6
	V = g7
	W = u
	X = u
	Y = u
	Z = u
	aa = u
	ab = u
	ac = u
	ad = u
	ae = u
	af = u
	goto a
ax:
	g6 = pc
	g7 = 687
	goto p
ay:
	p1 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[43])))
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if hA == 0 {
		goto cA
	}
	p3 = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l0, hz)
	a = m.M
	c = p3
cB:
	bE = 0
	if c != 0 {
		goto cC
	}
	g6 = bE
	g7 = 690
	goto p
az:
	hu = 0
	if es < hu {
		pc = hu
		goto ax
	}
	if es == 0 {
		goto ay
	}
	goto d
cD:
	if l2 == bC {
		goto d
	}
	pW = Fn2912(m, l2, bC)
	a = m.M
	es = pW
	goto az
aA:
	pU = m.Env.PyObject_RichCompare(m, l2, ht, int32(1))
	a = m.M
	pV = Fn2846(m, pU)
	a = m.M
	es = pV
	goto az
au:
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pS = m.G27
	if hs != pS {
		goto cE
	}
	tb = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	tc = *(*float64)(unsafe.Add(a, uint32(bC)+8))
	if base.F64_le(tb, tc) != 0 {
		goto d
	}
	goto ay
aB:
	hp = 0
	if er < hp {
		pc = hp
		goto ax
	}
	if er != 0 {
		goto d
	}
	pR = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[41])))
	hr = m.G5
	if hq == hr {
		ht = hr
		goto aA
	}
	bC = hq
	goto au
at:
	pP = m.Env.PyObject_RichCompare(m, l1, bb, int32(1))
	a = m.M
	pQ = Fn2846(m, pP)
	a = m.M
	er = pQ
	goto aB
cx:
	pN = m.G26
	if ho != pN {
		goto at
	}
	if l1 == bb {
		goto d
	}
	pO = Fn2912(m, l1, bb)
	a = m.M
	er = pO
	goto aB
cE:
	pT = m.G26
	if hs == pT {
		goto cD
	}
	ht = bC
	goto aA
cA:
	p4 = m.Env.PyObject_GetAttr(m, l0, hz)
	a = m.M
	c = p4
	goto cB
cC:
	p5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[44])))
	p6 = m.G5
	if aw == p6 {
		goto aC
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p7 = m.G27
	if hB != p7 {
		goto cF
	}
	td = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	te = *(*float64)(unsafe.Add(a, uint32(aw)+8))
	if base.F64_gt(td, te) != 0 {
		goto aD
	}
	b2 = aw
aE:
	if l1 == b2 {
		goto aF
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rT = m.G27
	if lm != rT {
		goto cG
	}
	ts = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	hn = ts
aG:
	lq = base.F64_eq(hn, float64(1))
cH:
	if lq != 0 {
		goto aF
	}
	dE = b + 12
	b3 = 0
	z = b3
	A = b3
	N = b3
	aB = b3
	l = b3
aH:
	lr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lr {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lr + 1
cI:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r1 = m.G28
	if r0 == r1 {
		goto cJ
	}
	aC = c
	ar = 0
	dF = -2147483648
	dG = dE
D:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	k = Fn2741(m, aC, dG, dF)
	a = m.M
	if ar == lw {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	lz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lz {
		goto aI
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lA
	if lA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	lB = 0
	if k != 0 {
		goto cK
	}
	fC = A
	fD = 721
	fE = N
	fF = aB
	fG = lB
aJ:
	fH = fC
	fI = fD
	fJ = fE
	fK = fF
	fL = fG
	fM = 0
	fN = l
aK:
	nF = 0
	gG = z
	gH = fH
	gI = fI
	gJ = fJ
	gK = fK
	gL = fL
	gM = fM
	gN = fN
	gO = nF
	gP = nF
aL:
	gQ = 0
	R = c
	S = b
	T = gG
	U = gH
	V = gI
	W = gJ
	X = gK
	Y = gL
	Z = gM
	aa = gN
	ab = gO
	ac = gP
	ad = gQ
	ae = gQ
	af = gQ
	goto a
F:
	aY = 0
	gG = aY
	gH = gD
	gI = gE
	gJ = gF
	gK = aY
	gL = aY
	gM = aY
	gN = aY
	gO = aY
	gP = aY
	goto aL
aM:
	gD = 0
	gE = oU
	gF = oV
	goto F
aN:
	oS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < oS {
		gR = d9
		gS = ea
		gT = eb
		gU = ec
		gV = ed
		gW = ef
		gX = eg
		gY = eh
		gZ = ei
		g0 = ej
		g1 = ek
		g2 = el
		g3 = em
		g4 = en
		g5 = eo
		goto av
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = oT
	if oT == 0 {
		oW = d9
		oX = ea
		oY = eb
		oZ = ec
		o0 = ed
		o1 = ee
		o2 = ef
		o3 = eg
		o4 = eh
		o5 = ei
		o6 = ej
		o7 = ek
		o8 = el
		o9 = em
		pa = en
		pb = eo
		goto cy
	}
	R = eb
	S = ea
	T = d9
	U = ec
	V = ed
	W = ef
	X = eg
	Y = eh
	Z = ei
	aa = ej
	ab = ek
	ac = el
	ad = em
	ae = en
	af = eo
	goto a
c:
	if aN == 0 {
		gR = aK
		gS = b
		gT = c
		gU = aL
		gV = aM
		gW = aO
		gX = aP
		gY = aQ
		gZ = aR
		g0 = aS
		g1 = aT
		g2 = aU
		g3 = aV
		g4 = aW
		g5 = aX
		goto av
	}
	d9 = aK
	ea = b
	eb = c
	ec = aL
	ed = aM
	ee = aN
	ef = aO
	eg = aP
	eh = aQ
	ei = aR
	ej = aS
	ek = aT
	el = aU
	em = aV
	en = aW
	eo = aX
	goto aN
aO:
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
	aK = oD
	aL = oE
	aM = oF
	aN = oG
	aO = oI
	aP = oJ
	aQ = oK
	aR = oL
	aS = oM
	aT = oN
	aU = oO
	aV = oP
	aW = oQ
	aX = oR
	goto c
G:
	oB = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < oB {
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cZ
		aP = c0
		aQ = c1
		aR = c2
		aS = c3
		aT = c4
		aU = c5
		aV = c6
		aW = c7
		aX = c8
		goto c
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = oC
	if oC != 0 {
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cZ
		aP = c0
		aQ = c1
		aR = c2
		aS = c3
		aT = c4
		aU = c5
		aV = c6
		aW = c7
		aX = c8
		goto c
	}
	oD = cU
	oE = cV
	oF = cW
	oG = cX
	oH = cY
	oI = cZ
	oJ = c0
	oK = c1
	oL = c2
	oM = c3
	oN = c4
	oO = c5
	oP = c6
	oQ = c7
	oR = c8
	goto aO
h:
	if cJ == 0 {
		aK = cF
		aL = cG
		aM = cH
		aN = cI
		aO = cK
		aP = cL
		aQ = cM
		aR = cN
		aS = cO
		aT = cP
		aU = cQ
		aV = cR
		aW = cS
		aX = cT
		goto c
	}
	cU = cF
	cV = cG
	cW = cH
	cX = cI
	cY = cJ
	cZ = cK
	c0 = cL
	c1 = cM
	c2 = cN
	c3 = cO
	c4 = cP
	c5 = cQ
	c6 = cR
	c7 = cS
	c8 = cT
	goto G
H:
	oz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oz {
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		cJ = cu
		cK = cv
		cL = cw
		cM = cx
		cN = cy
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = cD
		cT = cE
		goto h
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oA
	if oA != 0 {
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		cJ = cu
		cK = cv
		cL = cw
		cM = cx
		cN = cy
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = cD
		cT = cE
		goto h
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	cF = cp
	cG = cq
	cH = cr
	cI = cs
	cJ = cu
	cK = cv
	cL = cw
	cM = cx
	cN = cy
	cO = cz
	cP = cA
	cQ = cB
	cR = cC
	cS = cD
	cT = cE
	goto h
aP:
	ox = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aQ:
	gC = 0
	if gq == gC {
		cF = gm
		cG = gn
		cH = gp
		cI = gC
		cJ = gr
		cK = gs
		cL = gt
		cM = gu
		cN = gv
		cO = gw
		cP = gx
		cQ = gy
		cR = gz
		cS = gA
		cT = gB
		goto h
	}
	cp = gm
	cq = gn
	cr = gp
	cs = gC
	ct = gq
	cu = gr
	cv = gs
	cw = gt
	cx = gu
	cy = gv
	cz = gw
	cA = gx
	cB = gy
	cC = gz
	cD = gA
	cE = gB
	goto H
aR:
	gl = 0
	gm = ok
	d8 = ol
	gn = om
	gp = on
	gq = oo
	gr = op
	gs = oq
	gt = or
	gu = os
	gv = ot
	gw = ou
	gx = ov
	gy = ow
	gz = gl
	gA = gl
	gB = gl
	goto aP
i:
	al = 0
	ok = al
	ol = d4
	om = al
	on = d5
	oo = d6
	op = d7
	oq = al
	or = al
	os = al
	ot = al
	ou = al
	ov = al
	ow = al
	goto aR
aS:
	oi = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oi {
		aK = dP
		aL = dQ
		aM = dR
		aN = dS
		aO = dU
		aP = dV
		aQ = dW
		aR = dX
		aS = dY
		aT = dZ
		aU = d0
		aV = d1
		aW = d2
		aX = d3
		goto c
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oj
	if oj != 0 {
		aK = dP
		aL = dQ
		aM = dR
		aN = dS
		aO = dU
		aP = dV
		aQ = dW
		aR = dX
		aS = dY
		aT = dZ
		aU = d0
		aV = d1
		aW = d2
		aX = d3
		goto c
	}
	oD = dP
	oE = dQ
	oF = dR
	oG = dS
	oH = dT
	oI = dU
	oJ = dV
	oK = dW
	oL = dX
	oM = dY
	oN = dZ
	oO = d0
	oP = d1
	oQ = d2
	oR = d3
	goto aO
I:
	gk = 0
	cU = f8
	cV = gk
	cW = f9
	cX = gk
	cY = ga
	cZ = gk
	c0 = gb
	c1 = gc
	c2 = gd
	c3 = ge
	c4 = gf
	c5 = gg
	c6 = gh
	c7 = gi
	c8 = gj
	goto G
aD:
	hD = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[45])))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[46])))
	qf = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qe, ev, qf)
	a = m.M
	if bF == 0 {
		goto cL
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		r = bF
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hE + 1
	r = bF
aT:
	qj = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[47])))
	qk = m.G5
	if ew == qk {
		goto cM
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qm = m.G27
	if ql != qm {
		goto cN
	}
	tf = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	tg = *(*float64)(unsafe.Add(a, uint32(ew)+8))
	qn = m.Env.PyFloat_FromDouble(m, base.F64_mul(tf, tg))
	a = m.M
	n = qn
aU:
	ex = 0
	ey = 697
	if n != 0 {
		goto cO
	}
	d4 = r
	d5 = ey
	d6 = 0
	d7 = ex
	goto i
aV:
	hC = 0
	if hC <= eu {
		goto cP
	}
	oU = 691
	oV = hC
	goto aM
aC:
	qa = m.Env.PyObject_RichCompare(m, l1, aw, int32(4))
	a = m.M
	qb = Fn2846(m, qa)
	a = m.M
	eu = qb
	goto aV
cF:
	p8 = m.G26
	if hB != p8 {
		goto aC
	}
	if l1 == aw {
		b2 = aw
		goto aE
	}
	p9 = Fn2924(m, l1, aw)
	a = m.M
	eu = p9
	goto aV
cP:
	if eu != 0 {
		goto aD
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[44])))
	b2 = qd
	goto aE
J:
	gD = fc
	gE = 697
	gF = 0
	goto F
cL:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto cQ
	}
	qg = m.G15
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_GivenExceptionMatches(m, hF, qh)
	a = m.M
	if qi == 0 {
		fc = bE
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	hG = Fn2758(m, ev)
	a = m.M
	if hG == 0 {
		fc = bE
		goto J
	}
	r = hG
	goto aT
cM:
	qp = m.G5
	qq = m.Env.PyNumber_Multiply(m, qp, l1)
	a = m.M
	n = qq
	goto aU
cN:
	qo = Fn2883(m, ew, l1, 0)
	a = m.M
	n = qo
	goto aU
cO:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qr = m.G27
	qs = m.G1
	if hH != qr {
		goto cR
	}
	th = *(*float64)(unsafe.Add(a, uint32(n)+8))
	do = th
j:
	qy = m.Env.PyFloat_FromDouble(m, base.F64_add(do, float64(-1)))
	a = m.M
	bc = qy
cS:
	if bc == 0 {
		d4 = r
		d5 = ey
		d6 = n
		d7 = ex
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hI {
		goto aW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hJ
	if hJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	qz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qA = m.G28
	if qz == qA {
		goto cT
	}
	bG = r
	hO = b + 12
	hP = -2147483647
	bd = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	q = Fn2741(m, bG, hO, hP)
	a = m.M
	if bd == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
K:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hS {
		goto aX
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hT
	if hT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aX:
	hU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hU {
		goto aY
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hV
	if hV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aY:
	eC = 0
	if q == eC {
		fc = eC
		goto J
	}
	hW = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[45])))
	eD = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[48])))
	qC = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, qB, eD, qC)
	a = m.M
	if bH == 0 {
		goto cV
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hX {
		ax = bH
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hX + 1
	ax = bH
aZ:
	v = Fn2882(m, l1, ax)
	a = m.M
	if v != 0 {
		goto cW
	}
	s = 0
	k8 = s
	k9 = s
	la = 698
	lb = s
	lc = ax
	ld = s
	le = s
	lf = s
	lg = s
	lh = s
	li = s
	lj = s
	lk = s
	ll = s
cX:
	dP = k8
	dQ = k9
	dR = la
	dS = lb
	dT = lc
	dU = ld
	dV = le
	dW = lf
	dX = lg
	dY = lh
	dZ = li
	d0 = lj
	d1 = lk
	d2 = ll
	d3 = q
	goto aS
cR:
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[44])))
	qu = m.G26
	if hH != qu {
		goto cY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ez&1 != 0 {
		do = float64(0)
		goto j
	}
	if 15 < uint32(ez) {
		goto cZ
	}
	qv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	do = base.F64_convert_i32_s(qv * (1 - ez&2))
	goto j
cY:
	qx = m.Env.PyNumber_Subtract(m, n, qt)
	a = m.M
	bc = qx
	goto cS
cZ:
	pE = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(pE, float64(-1)) != 0 {
		do = pE
		goto j
	}
	qw = m.Env.PyErr_Occurred(m)
	a = m.M
	if qw == 0 {
		do = float64(-1)
		goto j
	}
	d4 = r
	d5 = ey
	d6 = n
	d7 = ex
	goto i
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hK {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = hK + 1
c0:
	hL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hL {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = hL + 1
c1:
	hM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hM {
		goto a0
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hN
	if hN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	bG = eA
	hO = b + 8
	hP = 2
	bd = eB
	goto cU
a1:
	L = 0
	R = c
	S = b
	T = L
	U = eC
	V = 698
	W = L
	X = L
	Y = L
	Z = L
	aa = L
	ab = L
	ac = L
	ad = L
	ae = L
	af = q
	goto a
cV:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto c2
	}
	qD = m.G15
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hY, qE)
	a = m.M
	if qF == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	hZ = Fn2758(m, eD)
	a = m.M
	if hZ == 0 {
		goto a1
	}
	ax = hZ
	goto aZ
cW:
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < h0 {
		goto a2
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = h1
	if h1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	h2 = 0
	F = Fn2852(m, l1, q, h2)
	a = m.M
	if F == 0 {
		ag = 0
		R = c
		S = b
		T = ag
		U = h2
		V = 699
		W = ag
		X = ag
		Y = ag
		Z = ag
		aa = ag
		ab = ag
		ac = ag
		ad = ag
		ae = v
		af = q
		goto a
	}
	bI = b + 12
	be = 0
	h3 = be
	j = be
	o = be
	t = be
	w = be
	am = be
c3:
	G = h3
e:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h4 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h4 + 1
c4:
	qG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qH = m.G28
	if qG == qH {
		goto c5
	}
	dt = -2147483648
	an = 0
	du = bI
	ay = c
L:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	d = Fn2741(m, ay, du, dt)
	a = m.M
	if an == h9 {
		goto M
	}
	ia = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ia {
		goto M
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ib
	if ib != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ic = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ic {
		goto a3
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = id
	if id != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	if d != 0 {
		goto c6
	}
	eG = 0
	R = c
	S = b
	T = G
	U = eG
	V = 702
	W = eG
	X = eG
	Y = j
	Z = o
	aa = t
	ab = w
	ac = am
	ad = F
	ae = v
	af = q
	goto a
a4:
	R = c
	S = b
	T = d
	U = kZ
	V = k0
	W = k1
	X = k2
	Y = k3
	Z = k4
	aa = k5
	ab = k6
	ac = k7
	ad = F
	ae = v
	af = q
	goto a
a5:
	kY = 0
	kZ = kW
	k0 = kX
	k1 = kY
	k2 = kY
	k3 = j
	k4 = o
	k5 = t
	k6 = w
	k7 = am
	goto a4
a6:
	kW = kV
	kX = 703
	goto a5
a7:
	b1 = 0
	gm = d
	d8 = x
	gn = b1
	gp = 705
	gq = b1
	gr = b1
	gs = b1
	gt = b1
	gu = j
	gv = o
	gw = t
	gx = w
	gy = am
	gz = F
	gA = v
	gB = q
	goto aP
a8:
	kZ = kN
	k0 = kO
	k1 = kP
	k2 = kQ
	k3 = kR
	k4 = kS
	k5 = kT
	k6 = kU
	k7 = H
	goto a4
N:
	fb = 0
	kN = fb
	kO = 706
	kP = fb
	kQ = fb
	kR = j
	kS = o
	kT = t
	kU = w
	goto a8
a9:
	f8 = d
	f9 = kH
	ga = kI
	gb = kJ
	gc = j
	gd = kK
	ge = kL
	gf = kM
	gg = H
	gh = F
	gi = v
	gj = q
	goto I
ba:
	kH = kD
	kI = kE
	kJ = kF
	kK = o
	kL = t
	kM = kG
	goto a9
f:
	kD = bZ
	kE = I
	kF = b0
	kG = w
	goto ba
bb:
	kN = kw
	kO = kx
	kP = ky
	kQ = kz
	kR = kA
	kS = kB
	kT = kC
	kU = y
	goto a8
O:
	fa = 0
	kw = fa
	kx = 707
	ky = fa
	kz = fa
	kA = j
	kB = o
	kC = t
	goto bb
bc:
	kw = kq
	kx = kr
	ky = ks
	kz = kt
	kA = ku
	kB = kv
	kC = J
	goto bb
bd:
	kq = kl
	kr = km
	ks = kn
	kt = ko
	ku = kp
	kv = p
	goto bc
be:
	kk = 0
	kl = ki
	km = kj
	kn = kk
	ko = kk
	kp = ai
	goto bd
g:
	ki = 0
	kj = 710
	goto be
P:
	cp = d
	cq = e1
	cr = e2
	cs = e3
	ct = e4
	cu = e5
	cv = e6
	cw = e7
	cx = e8
	cy = e9
	cz = J
	cA = y
	cB = H
	cC = F
	cD = v
	cE = q
	goto H
bf:
	e0 = 0
	e1 = e0
	e2 = 710
	e3 = 0
	e4 = bm
	e5 = kh
	e6 = e0
	e7 = e0
	e8 = ai
	e9 = p
	goto P
bg:
	k8 = d
	k9 = j7
	la = j8
	lb = j9
	lc = ka
	ld = kb
	le = kc
	lf = kd
	lg = ke
	lh = kf
	li = kg
	lj = H
	lk = F
	ll = v
	goto cX
bh:
	eZ = 0
	j7 = eZ
	j8 = 710
	j9 = j5
	ka = j6
	kb = eZ
	kc = eZ
	kd = ai
	ke = p
	kf = J
	kg = y
	goto bg
c7:
	if 1073741823 < dz {
		bZ = dy
		b0 = bP
		goto f
	}
	j4 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j4
	if j4 != 0 {
		bZ = dy
		b0 = bP
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bZ = dy
	b0 = bP
	goto f
c8:
	dD = 0
	j2 = Fn2881(m, J, l2, dD)
	a = m.M
	if j2 == dD {
		goto c9
	}
	j3 = 0
	c9 = c
	da = b
	db = d
	dc = dD
	dd = j2
	de = j3
	df = j3
	dg = ai
	dh = p
	di = J
	dj = y
	dk = H
	dl = F
	dm = v
	dn = q
	goto aw
da:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
db:
	qW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qX = m.G28
	if qW == qX {
		goto dc
	}
	dw = -2147483648
	ao = 0
	dx = bI
	az = c
Q:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	x = Fn2741(m, az, dx, dw)
	a = m.M
	if ao == iq {
		goto R
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ir {
		goto R
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = is
	if is != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	it = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < it {
		goto bi
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iu
	if iu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bi:
	if x != 0 {
		goto dd
	}
	kW = 0
	kX = 705
	goto a5
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = h5 + 1
de:
	h6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6 + 1
df:
	eE = 1
	eF = b + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		dt = eE
		an = bK
		du = eF
		ay = bJ
		goto L
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		dt = eE
		an = bK
		du = eF
		ay = bJ
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dt = eE
	an = bK
	du = eF
	ay = bJ
	goto L
c6:
	if G == 0 {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	qI = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[49])))
	qJ = m.G5
	if dv == qJ {
		goto bj
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qK = m.G27
	if ih != qK {
		goto dg
	}
	ti = *(*float64)(unsafe.Add(a, uint32(dv)+8))
	tj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(ti, tj) == 0 {
		G = d
		goto e
	}
dh:
	qP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[50])))
	qQ = m.G5
	if bL == qQ {
		goto bk
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qR = m.G27
	if ij != qR {
		goto di
	}
	tk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	tl = *(*float64)(unsafe.Add(a, uint32(bL)+8))
	if base.F64_lt(tk, tl) == 0 {
		G = d
		goto e
	}
dj:
	goto da
bl:
	ii = 0
	if eH < ii {
		kV = ii
		goto a6
	}
	if eH == 0 {
		G = d
		goto e
	}
	goto dh
bj:
	qN = m.Env.PyObject_RichCompare(m, dv, d, int32(0))
	a = m.M
	qO = Fn2846(m, qN)
	a = m.M
	eH = qO
	goto bl
dg:
	qL = m.G26
	if ih != qL {
		goto bj
	}
	qM = Fn2891(m, dv, d)
	a = m.M
	eH = qM
	goto bl
bm:
	ik = 0
	if eI < ik {
		kV = ik
		goto a6
	}
	if eI == 0 {
		G = d
		goto e
	}
	goto dj
bk:
	qU = m.Env.PyObject_RichCompare(m, d, bL, int32(0))
	a = m.M
	qV = Fn2846(m, qU)
	a = m.M
	eI = qV
	goto bm
di:
	qS = m.G26
	if ij != qS {
		goto bk
	}
	if d == bL {
		G = d
		goto e
	}
	qT = Fn2896(m, d, bL)
	a = m.M
	eI = qT
	goto bm
dc:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < im {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = im + 1
dk:
	in = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < in {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = in + 1
dl:
	eJ = 1
	eK = b + 8
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < io {
		dw = eJ
		ao = bN
		dx = eK
		az = bM
		goto Q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ip
	if ip != 0 {
		dw = eJ
		ao = bN
		dx = eK
		az = bM
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dw = eJ
	ao = bN
	dx = eK
	az = bM
	goto Q
dd:
	iv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qY = m.G27
	qZ = m.G1
	if iv != qY {
		goto dm
	}
	tm = *(*float64)(unsafe.Add(a, uint32(x)+8))
	dp = tm
k:
	q5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dp))
	a = m.M
	H = q5
dn:
	if H == 0 {
		goto a7
	}
	iw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iw {
		goto bn
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ix
	if ix != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	if am == 0 {
		goto T
	}
	iy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iy {
		goto T
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iz
	if iz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	iA = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[45])))
	eM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[51])))
	q7 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, q6, eM, q7)
	a = m.M
	if bO == 0 {
		goto do
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iB {
		I = bO
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = iB + 1
	I = bO
bo:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rb = m.G27
	rc = m.G1
	if iE != rb {
		goto dp
	}
	tn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dq = tn
l:
	ri = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dq))
	a = m.M
	ap = ri
dq:
	dy = 706
	bP = 0
	if ap == bP {
		bZ = dy
		b0 = bP
		goto f
	}
	bQ = m.Env.PyNumber_TrueDivide(m, d, ap)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bQ == 0 {
		goto c7
	}
	if 1073741823 < dz {
		goto bp
	}
	iF = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iF
	if iF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	rj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	rk = m.G28
	if rj == rk {
		goto dr
	}
	iK = -2147483647
	bf = 0
	iL = bI
	bR = I
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = Fn2741(m, bR, iL, iK)
	a = m.M
	if bf == 0 {
		goto U
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iM {
		goto U
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iN
	if iN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
U:
	iO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iO {
		goto bq
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iP
	if iP != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bq:
	iQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iQ {
		goto br
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iR
	if iR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
br:
	if bg == 0 {
		goto N
	}
	y = m.Env.PyNumber_TrueDivide(m, bg, q)
	a = m.M
	if y != 0 {
		goto dt
	}
	dA = 0
	j7 = dA
	j8 = 706
	j9 = dA
	ka = bg
	kb = dA
	kc = dA
	kd = j
	ke = o
	kf = t
	kg = w
	goto bg
dm:
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[44])))
	q1 = m.G26
	if iv != q1 {
		goto du
	}
	eL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if eL&1 == 0 {
		goto dv
	}
	dp = float64(0)
	goto k
dw:
	dp = float64(-1)
	goto k
du:
	q4 = m.Env.PyNumber_Subtract(m, q0, x)
	a = m.M
	H = q4
	goto dn
dv:
	if !(15 < uint32(eL)) {
		q2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
		dp = base.F64_convert_i32_s(q2 * (1 - eL&2))
		goto k
	}
	pF = m.Env.PyLong_AsDouble(m, x)
	a = m.M
	if base.F64_ne(pF, float64(-1)) != 0 {
		dp = pF
		goto k
	}
	q3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q3 == 0 {
		goto dw
	}
	goto a7
do:
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC == 0 {
		goto dx
	}
	q8 = m.G15
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, iC, q9)
	a = m.M
	if ra == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	iD = Fn2758(m, eM)
	a = m.M
	if iD == 0 {
		goto N
	}
	I = iD
	goto bo
dp:
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[44])))
	re = m.G26
	if iE != re {
		goto dy
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eN&1 == 0 {
		goto dz
	}
	dq = float64(0)
	goto l
dA:
	dq = float64(-1)
	goto l
dy:
	rh = m.Env.PyNumber_Subtract(m, rd, d)
	a = m.M
	ap = rh
	goto dq
dz:
	if !(15 < uint32(eN)) {
		rf = *(*int32)(unsafe.Add(a, uint32(d)+12))
		dq = base.F64_convert_i32_s(rf * (1 - eN&2))
		goto l
	}
	pG = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(pG, float64(-1)) != 0 {
		dq = pG
		goto l
	}
	rg = m.Env.PyErr_Occurred(m)
	a = m.M
	if rg == 0 {
		goto dA
	}
	bZ = 706
	b0 = 0
	goto f
dr:
	eO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < iG {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = iG + 1
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iH {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = iH + 1
dC:
	iI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iI {
		goto bs
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iJ
	if iJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	iK = 2
	bf = eP
	iL = b + 8
	bR = eO
	goto ds
dt:
	iS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iS {
		goto bt
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iT
	if iT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bt:
	if w == 0 {
		goto V
	}
	iU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iU {
		goto V
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iV
	if iV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	iW = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[45])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[52])))
	rm = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, rl, eQ, rm)
	a = m.M
	if bS == 0 {
		goto dD
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iX {
		ah = bS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iX + 1
	ah = bS
bu:
	rq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rr = m.G28
	if rq == rr {
		goto dE
	}
	bT = ah
	bh = 0
	i4 = bI
	i5 = -2147483647
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = Fn2741(m, bT, i4, i5)
	a = m.M
	if bh == 0 {
		goto W
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i6 {
		goto W
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i7
	if i7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i8 {
		goto bv
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = i9
	if i9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bv:
	if bi == 0 {
		goto O
	}
	ja = 0
	J = Fn2881(m, l1, bi, ja)
	a = m.M
	if J != 0 {
		goto dG
	}
	kD = 707
	kE = bi
	kF = ja
	kG = y
	goto ba
dD:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto dH
	}
	rn = m.G15
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = m.Env.PyErr_GivenExceptionMatches(m, iY, ro)
	a = m.M
	if rp == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	iZ = Fn2758(m, eQ)
	a = m.M
	if iZ == 0 {
		goto O
	}
	ah = iZ
	goto bu
dE:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = i0 + 1
dI:
	i1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < i1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = i1 + 1
dJ:
	i2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i2 {
		goto bw
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i3
	if i3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bw:
	bT = eR
	bh = eS
	i4 = b + 8
	i5 = 2
	goto dF
dG:
	jb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jb {
		goto bx
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jc
	if jc != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bx:
	if t == 0 {
		goto X
	}
	jd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jd {
		goto X
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = je
	if je != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	jf = 0
	bj = Fn2881(m, d, d, jf)
	a = m.M
	if bj == 0 {
		jg = 0
		kq = jf
		kr = 708
		ks = jg
		kt = jg
		ku = j
		kv = o
		goto bc
	}
	jh = 0
	p = Fn2881(m, bj, H, jh)
	a = m.M
	if p == 0 {
		dB = 0
		e1 = dB
		e2 = 708
		e3 = jh
		e4 = bj
		e5 = dB
		e6 = dB
		e7 = dB
		e8 = j
		e9 = o
		goto P
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ji {
		goto by
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jj
	if jj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
by:
	if o == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	jm = 0
	bk = Fn2881(m, F, y, jm)
	a = m.M
	if bk == 0 {
		jn = 0
		kl = jm
		km = 709
		kn = jn
		ko = jn
		kp = j
		goto bd
	}
	jo = 0
	bl = Fn2852(m, v, bk, jo)
	a = m.M
	if bl == 0 {
		kH = 709
		kI = bk
		kJ = jo
		kK = p
		kL = J
		kM = y
		goto a9
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jp {
		goto bz
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jq
	if jq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bz:
	ai = Fn2882(m, bl, J)
	a = m.M
	if ai == 0 {
		bU = 0
		e1 = bU
		e2 = 709
		e3 = bU
		e4 = bl
		e5 = bU
		e6 = bU
		e7 = bU
		e8 = j
		e9 = p
		goto P
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jr {
		goto bA
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = js
	if js != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bA:
	if j == 0 {
		goto Z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jt {
		goto Z
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ju
	if ju != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	jv = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[45])))
	eT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[53])))
	rt = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, rs, eT, rt)
	a = m.M
	if bV == 0 {
		goto dK
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jw {
		aA = bV
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = jw + 1
	aA = bV
bB:
	jz = 0
	bm = Fn2852(m, ai, aA, jz)
	a = m.M
	if bm != 0 {
		goto dL
	}
	f8 = d
	f9 = 710
	ga = aA
	gb = jz
	gc = ai
	gd = p
	ge = J
	gf = y
	gg = H
	gh = F
	gi = v
	gj = q
	goto I
dK:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto dM
	}
	ru = m.G15
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_GivenExceptionMatches(m, jx, rv)
	a = m.M
	if rw == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	jy = Fn2758(m, eT)
	a = m.M
	if jy == 0 {
		goto g
	}
	aA = jy
	goto bB
dL:
	jA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jA {
		goto bC
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jB
	if jB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	rx = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[54])))
	ry = m.G5
	if eU == ry {
		goto dN
	}
	rz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rA = m.G27
	if rz != rA {
		goto dO
	}
	to = *(*float64)(unsafe.Add(a, uint32(p)+8))
	tp = *(*float64)(unsafe.Add(a, uint32(eU)+8))
	rB = m.Env.PyFloat_FromDouble(m, base.F64_mul(to, tp))
	a = m.M
	aq = rB
bD:
	if aq != 0 {
		goto dP
	}
	kh = 0
	goto bf
dN:
	rD = m.G5
	rE = m.Env.PyNumber_Multiply(m, rD, p)
	a = m.M
	aq = rE
	goto bD
dO:
	rC = Fn2883(m, eU, p, 0)
	a = m.M
	aq = rC
	goto bD
dP:
	K = Fn2882(m, bm, aq)
	a = m.M
	if K == 0 {
		kh = aq
		goto bf
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jC {
		goto bE
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jD
	if jD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bE:
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jE {
		goto bF
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	if jF != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bF:
	rF = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[41])))
	rG = m.G5
	if bW == rG {
		goto bG
	}
	jG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rH = m.G27
	if jG != rH {
		goto dQ
	}
	tq = *(*float64)(unsafe.Add(a, uint32(K)+8))
	tr = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	if base.F64_ge(tq, tr) == 0 {
		goto dR
	}
	dC = 1
aa:
	jI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jI {
		goto bH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	if jJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	if dC != 0 {
		goto dS
	}
	jK = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[45])))
	eW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[51])))
	rN = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, rM, eW, rN)
	a = m.M
	if bX == 0 {
		goto dT
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jL {
		aj = bX
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jL + 1
	aj = bX
bI:
	rR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rS = m.G28
	if rR == rS {
		goto dU
	}
	bY = aj
	bn = 0
	jS = bI
	jT = -2147483647
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = Fn2741(m, bY, jS, jT)
	a = m.M
	if bn == 0 {
		goto ab
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jU {
		goto ab
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jV
	if jV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	jW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jW {
		goto bJ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jX
	if jX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bJ:
	if bo == 0 {
		goto g
	}
	jY = 0
	jZ = Fn2874(m, ai, bo)
	a = m.M
	if jZ < jY {
		j5 = jY
		j6 = bo
		goto bh
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j0 {
		goto bK
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = j1
	if j1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bK:
	if jZ == 0 {
		h3 = d
		j = ai
		o = p
		t = J
		w = y
		am = H
		goto c3
	}
dS:
	goto c8
dR:
	dC = 0
	goto aa
bL:
	jH = 0
	if jH <= eV {
		dC = eV
		goto aa
	}
	j5 = jH
	j6 = K
	goto bh
dW:
	rL = Fn2875(m, K, bW)
	a = m.M
	eV = rL
	goto bL
bG:
	rJ = m.Env.PyObject_RichCompare(m, K, bW, int32(5))
	a = m.M
	rK = Fn2846(m, rJ)
	a = m.M
	eV = rK
	goto bL
dQ:
	rI = m.G26
	if jG != rI {
		goto bG
	}
	if K != bW {
		goto dW
	}
	dC = 1
	goto aa
dT:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto dX
	}
	rO = m.G15
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, jM, rP)
	a = m.M
	if rQ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	jN = Fn2758(m, eW)
	a = m.M
	if jN == 0 {
		goto g
	}
	aj = jN
	goto bI
dU:
	eX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jO {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jO + 1
dY:
	jP = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < jP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = jP + 1
dZ:
	jQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jQ {
		goto bM
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jR
	if jR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bM:
	bY = eX
	bn = eY
	jS = b + 8
	jT = 2
	goto dV
c9:
	ki = dD
	kj = 711
	goto be
ac:
	gD = f7
	gE = 715
	gF = 0
	goto F
bN:
	d4 = D
	d5 = 715
	d6 = 0
	d7 = C
	goto i
ad:
	E = 0
	c9 = c
	da = b
	db = E
	dc = E
	dd = oc
	de = E
	df = E
	dg = E
	dh = E
	di = E
	dj = E
	dk = E
	dl = E
	dm = E
	dn = 0
	goto aw
ae:
	f6 = 0
	dP = fU
	dQ = fV
	dR = fW
	dS = fX
	dT = fY
	dU = fZ
	dV = f0
	dW = f1
	dX = f2
	dY = f3
	dZ = f4
	d0 = f5
	d1 = f6
	d2 = f6
	d3 = f6
	goto aS
aF:
	nG = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[45])))
	fO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[51])))
	sT = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sS, fO, sT)
	a = m.M
	if cl == 0 {
		goto d0
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nH {
		C = cl
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nH + 1
	C = cl
bO:
	nK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nK {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nK + 1
d1:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sY = m.G28
	if sX == sY {
		goto d2
	}
	aJ = c
	dN = -2147483648
	dO = b + 12
	av = 0
af:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	D = Fn2741(m, aJ, dO, dN)
	a = m.M
	if av == nP {
		goto ag
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nQ {
		goto ag
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nR
	if nR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	nS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nS {
		goto bP
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nT
	if nT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bP:
	if D != 0 {
		goto d3
	}
	od = 715
	oe = C
	of = 0
d4:
	ak = 0
	f8 = ak
	f9 = od
	ga = oe
	gb = ak
	gc = ak
	gd = ak
	ge = ak
	gf = ak
	gg = ak
	gh = ak
	gi = ak
	gj = of
	goto I
bQ:
	lo = 0
	lp = Fn2846(m, ln)
	a = m.M
	if lo <= lp {
		lq = lp
		goto cH
	}
	oU = 713
	oV = lo
	goto aM
d5:
	rZ = m.Env.PyObject_RichCompare(m, l1, b2, int32(2))
	a = m.M
	ln = rZ
	goto bQ
d6:
	rW = m.G27
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+100))
	rY = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, b2, l1, 2)
	a = m.M
	ln = rY
	goto bQ
cG:
	rU = m.G26
	if lm != rU {
		goto d5
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fd&1 != 0 {
		hn = float64(0)
		goto aG
	}
	if 15 < uint32(fd) {
		goto d6
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hn = base.F64_convert_i32_s(rV * (1 - fd&2))
	goto aG
bR:
	fC = A
	fD = 722
	fE = N
	fF = k
	fG = lB
	goto aJ
bS:
	fB = 0
	d9 = nv
	ea = b
	eb = c
	ec = nw
	ed = nx
	ee = ny
	ef = nz
	eg = k
	eh = nA
	ei = nB
	ej = nC
	ek = nD
	el = nE
	em = fB
	en = fB
	eo = fB
	goto aN
bT:
	fA = 0
	nv = z
	nw = nq
	nx = nr
	ny = ns
	nz = nt
	nA = nu
	nB = fA
	nC = l
	nD = fA
	nE = fA
	goto bS
bU:
	nq = A
	nr = 722
	ns = aE
	nt = N
	nu = 0
	goto bT
bV:
	fz = 0
	fU = z
	fV = nk
	fW = nl
	fX = nm
	fY = nn
	fZ = no
	f0 = k
	f1 = np
	f2 = fz
	f3 = l
	f4 = fz
	f5 = fz
	goto ae
ah:
	fC = fw
	fD = fx
	fE = g
	fF = k
	fG = fy
	goto aJ
ai:
	fw = e
	fx = 727
	fy = fv
	goto ah
bW:
	nj = 0
	gG = O
	gH = e
	gI = ng
	gJ = g
	gK = k
	gL = nh
	gM = ni
	gN = h
	gO = nj
	gP = nj
	goto aL
m:
	ng = dL
	nh = dM
	ni = 0
	goto bW
bX:
	ck = 0
	ok = O
	ol = nd
	om = e
	on = ne
	oo = ck
	op = nf
	oq = g
	or = k
	os = ck
	ot = ck
	ou = h
	ov = ck
	ow = ck
	goto aR
bY:
	dL = 732
	dM = fp
	goto m
d7:
	dK = 0
	nc = Fn2881(m, h, l2, dK)
	a = m.M
	if nc == dK {
		goto d8
	}
	bx = 0
	g8 = c
	g9 = b
	ha = O
	hb = e
	hc = nc
	hd = g
	he = k
	hf = dK
	hg = bx
	hh = h
	hi = bx
	hj = bx
	hk = bx
	hl = bx
	hm = bx
	goto cz
cJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ls {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ls + 1
d9:
	lt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lt {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = lt + 1
ea:
	fe = 1
	ff = b + 8
	lu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lu {
		aC = b4
		ar = b5
		dF = fe
		dG = ff
		goto D
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lv
	if lv != 0 {
		aC = b4
		ar = b5
		dF = fe
		dG = ff
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = b4
	ar = b5
	dF = fe
	dG = ff
	goto D
cK:
	if aB == 0 {
		goto aj
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lC {
		goto aj
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lD
	if lD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	lE = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[45])))
	fg = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[55])))
	r3 = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, r2, fg, r3)
	a = m.M
	if b6 == 0 {
		goto eb
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lF {
		aD = b6
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lF + 1
	aD = b6
bZ:
	lI = 0
	aE = Fn2852(m, aD, l1, lI)
	a = m.M
	if aE != 0 {
		goto ec
	}
	lP = 0
	lQ = aD
ed:
	nk = A
	nl = 722
	nm = lP
	nn = lQ
	no = N
	np = lI
	goto bV
eb:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto ee
	}
	r4 = m.G15
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, lG, r5)
	a = m.M
	if r6 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	lH = Fn2758(m, fg)
	a = m.M
	if lH == 0 {
		goto bR
	}
	aD = lH
	goto bZ
ef:
	lR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lR {
		goto b0
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lS
	if lS != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b0:
	lT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lT {
		goto b1
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lU
	if lU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b1:
	if N == 0 {
		goto ak
	}
	lV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lV {
		goto ak
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lW
	if lW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	b8 = 0
	e = Fn2881(m, g, k, b8)
	a = m.M
	if e != 0 {
		goto eg
	}
	fw = A
	fx = 723
	fy = b8
	goto ah
ec:
	lJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lJ {
		goto b2
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lK
	if lK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	lL = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[45])))
	fh = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[55])))
	r8 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, r7, fh, r8)
	a = m.M
	if b7 == 0 {
		goto eh
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lM {
		aF = b7
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = lM + 1
	aF = b7
b3:
	g = m.Env.PyNumber_TrueDivide(m, aE, aF)
	a = m.M
	if g != 0 {
		goto ef
	}
	lP = aE
	lQ = aF
	goto ed
eh:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto ei
	}
	r9 = m.G15
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, lN, sa)
	a = m.M
	if sb == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	lO = Fn2758(m, fh)
	a = m.M
	if lO == 0 {
		goto bU
	}
	aF = lO
	goto b3
eg:
	if A == 0 {
		goto al
	}
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lX {
		goto al
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lY
	if lY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	sc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[44])))
	sd = m.G5
	if aG == sd {
		goto b4
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	se = m.G27
	if lZ != se {
		goto ej
	}
	tt = *(*float64)(unsafe.Add(a, uint32(e)+8))
	tu = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	if base.F64_le(tt, tu) != 0 {
		fj = aG
		goto am
	}
ek:
	l8 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[45])))
	fk = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[51])))
	sn = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, sm, fk, sn)
	a = m.M
	if ca == 0 {
		goto el
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l9 {
		B = ca
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = l9 + 1
	B = ca
b5:
	bq = Fn2882(m, g, e)
	a = m.M
	if bq != 0 {
		goto em
	}
	nq = e
	nr = 727
	ns = B
	nt = g
	nu = 0
	goto bT
b:
	mw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mw {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mw + 1
en:
	st = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = m.G28
	if st == su {
		goto eo
	}
	dH = -2147483648
	au = 0
	dI = dE
	aH = c
an:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	O = Fn2741(m, aH, dI, dH)
	a = m.M
	if au == mB {
		goto ao
	}
	mC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mC {
		goto ao
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mD
	if mD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	mE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mE {
		goto b6
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mF
	if mF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b6:
	fp = 0
	if O != 0 {
		goto ep
	}
	fH = e
	fI = 728
	fJ = g
	fK = k
	fL = fp
	fM = 0
	fN = h
	goto aK
b7:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = mv
	goto b
am:
	bp = Fn2941(m, fj, l1, float64(1))
	a = m.M
	if bp != 0 {
		goto eq
	}
	fw = e
	fx = 725
	fy = b8
	goto ah
b8:
	l3 = 0
	if l3 <= fi {
		goto er
	}
	fH = e
	fI = 724
	fJ = g
	fK = k
	fL = 0
	fM = l3
	fN = l
	goto aK
b4:
	sh = m.Env.PyObject_RichCompare(m, e, aG, int32(1))
	a = m.M
	si = Fn2846(m, sh)
	a = m.M
	fi = si
	goto b8
ej:
	sf = m.G26
	if lZ != sf {
		goto b4
	}
	if e == aG {
		fj = aG
		goto am
	}
	sg = Fn2912(m, e, aG)
	a = m.M
	fi = sg
	goto b8
er:
	if fi == 0 {
		goto ek
	}
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[44])))
	fj = sk
	goto am
eq:
	sl = m.G5
	b9 = m.Env.PyNumber_Power(m, e, bp, sl)
	a = m.M
	if b9 == 0 {
		as = 0
		cU = z
		cV = e
		cW = 725
		cX = as
		cY = bp
		cZ = g
		c0 = k
		c1 = as
		c2 = as
		c3 = l
		c4 = as
		c5 = as
		c6 = as
		c7 = as
		c8 = as
		goto G
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l4 {
		goto b9
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l5
	if l5 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b9:
	if l == 0 {
		h = b9
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < l6 {
		h = b9
		goto b
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = l7
	if l7 == 0 {
		mv = b9
		goto b7
	}
	h = b9
	goto b
el:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto es
	}
	so = m.G15
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	sq = m.Env.PyErr_GivenExceptionMatches(m, ma, sp)
	a = m.M
	if sq == 0 {
		fv = b8
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	mb = Fn2758(m, fk)
	a = m.M
	if mb == 0 {
		fv = b8
		goto ai
	}
	B = mb
	goto b5
em:
	cb = m.Env.PyNumber_TrueDivide(m, bq, l1)
	a = m.M
	if cb == 0 {
		at = 0
		cp = z
		cq = e
		cr = 727
		cs = B
		ct = bq
		cu = at
		cv = g
		cw = k
		cx = at
		cy = at
		cz = l
		cA = at
		cB = at
		cC = at
		cD = at
		cE = at
		goto H
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mc {
		goto ca
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = md
	if md != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ca:
	sr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ss = m.G28
	if sr == ss {
		goto et
	}
	br = 0
	cc = B
	mi = -2147483647
	mj = dE
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	bs = Fn2741(m, cc, mj, mi)
	a = m.M
	if br == 0 {
		goto ap
	}
	mk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mk {
		goto ap
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ml
	if ml != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	mm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mm {
		goto cb
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mn
	if mn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cb:
	mo = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mo {
		goto cc
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = mp
	if mp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cc:
	if bs != 0 {
		goto ev
	}
	fv = 0
	goto ai
et:
	fl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	me = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < me {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = me + 1
ew:
	mf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mf {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mf + 1
ex:
	mg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mg {
		goto cd
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mh
	if mh != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cd:
	br = fm
	cc = fl
	mi = 2
	mj = b + 8
	goto eu
ev:
	cd = m.Env.PyNumber_Negative(m, bs)
	a = m.M
	if cd == 0 {
		mq = 0
		nk = e
		nl = 727
		nm = mq
		nn = bs
		no = g
		np = mq
		goto bV
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mr {
		goto ce
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ms
	if ms != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ce:
	if l == 0 {
		h = cd
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mt {
		h = cd
		goto b
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mu
	if mu != 0 {
		h = cd
		goto b
	}
	mv = cd
	goto b7
eo:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mx + 1
ey:
	my = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < my {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = my + 1
ez:
	fn = 1
	fo = b + 8
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		dH = fn
		au = cf
		dI = fo
		aH = ce
		goto an
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mA
	if mA != 0 {
		dH = fn
		au = cf
		dI = fo
		aH = ce
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dH = fn
	au = cf
	dI = fo
	aH = ce
	goto an
ep:
	if z == 0 {
		goto aq
	}
	mG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mG {
		goto aq
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mH
	if mH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	sv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[44])))
	sw = m.G5
	if bt == sw {
		goto cf
	}
	mI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sx = m.G27
	if mI != sx {
		goto eA
	}
	tv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	tw = *(*float64)(unsafe.Add(a, uint32(bt)+8))
	if base.F64_gt(tv, tw) != 0 {
		mK = bt
		goto cg
	}
ch:
	mS = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[45])))
	fs = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[52])))
	sM = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sL, fs, sM)
	a = m.M
	if cg == 0 {
		goto eB
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mT {
		P = cg
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = mT + 1
	P = cg
ci:
	ch = m.Env.PyNumber_Negative(m, h)
	a = m.M
	if ch != 0 {
		goto eC
	}
	ci = 0
	fU = O
	fV = e
	fW = 732
	fX = ci
	fY = P
	fZ = g
	f0 = k
	f1 = ci
	f2 = ci
	f3 = h
	f4 = ci
	f5 = ci
	goto ae
cj:
	goto d7
cg:
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sE = m.G27
	if mL != sE {
		goto eD
	}
	tx = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	dr = tx
n:
	sJ = m.Env.PyFloat_FromDouble(m, base.F64_add(dr, float64(-1)))
	a = m.M
	aI = sJ
eE:
	if aI == 0 {
		goto ck
	}
	sK = m.G5
	bu = m.Env.PyNumber_Power(m, h, aI, sK)
	a = m.M
	if bu != 0 {
		goto eF
	}
	dJ = 0
	nv = O
	nw = e
	nx = 730
	ny = aI
	nz = g
	nA = dJ
	nB = dJ
	nC = h
	nD = dJ
	nE = dJ
	goto bS
cl:
	mJ = 0
	if mJ <= fq {
		goto eG
	}
	ng = 729
	nh = 0
	ni = mJ
	goto bW
cf:
	sA = m.Env.PyObject_RichCompare(m, e, bt, int32(4))
	a = m.M
	sB = Fn2846(m, sA)
	a = m.M
	fq = sB
	goto cl
eA:
	sy = m.G26
	if mI != sy {
		goto cf
	}
	if e == bt {
		goto ch
	}
	sz = Fn2924(m, e, bt)
	a = m.M
	fq = sz
	goto cl
eG:
	if fq == 0 {
		goto ch
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[44])))
	mK = sD
	goto cg
ck:
	dL = 730
	dM = fp
	goto m
eD:
	sF = m.G26
	if mL != sF {
		goto eH
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fr&1 == 0 {
		goto eI
	}
	dr = float64(0)
	goto n
eJ:
	dr = float64(-1)
	goto n
eH:
	sI = m.Env.PyNumber_Subtract(m, l1, mK)
	a = m.M
	aI = sI
	goto eE
eI:
	if !(15 < uint32(fr)) {
		sG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		dr = base.F64_convert_i32_s(sG * (1 - fr&2))
		goto n
	}
	pH = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(pH, float64(-1)) != 0 {
		dr = pH
		goto n
	}
	sH = m.Env.PyErr_Occurred(m)
	a = m.M
	if sH == 0 {
		goto eJ
	}
	goto ck
eF:
	mM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mM {
		goto cm
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mN
	if mN != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cm:
	mO = 0
	mP = Fn2931(m, O, bu)
	a = m.M
	if !(mO <= mP) {
		nd = bu
		ne = 730
		nf = mO
		goto bX
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mQ {
		goto cn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mR
	if mR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cn:
	if mP == 0 {
		z = O
		A = e
		N = g
		aB = k
		l = h
		goto aH
	}
	goto cj
eB:
	mU = m.Env.PyErr_Occurred(m)
	a = m.M
	if mU == 0 {
		goto eK
	}
	sN = m.G15
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, mU, sO)
	a = m.M
	if sP == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mV = Fn2758(m, fs)
	a = m.M
	if mV == 0 {
		goto bY
	}
	P = mV
	goto ci
eC:
	sQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	sR = m.G28
	if sQ == sR {
		goto eL
	}
	m0 = -2147483647
	bv = 0
	cj = P
	m1 = dE
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = Fn2741(m, cj, m1, m0)
	a = m.M
	if bv == 0 {
		goto ar
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m2 {
		goto ar
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m3
	if m3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	m4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < m4 {
		goto co
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = m5
	if m5 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
co:
	m6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m6 {
		goto cp
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = m7
	if m7 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cp:
	if bw != 0 {
		goto eN
	}
	dL = 732
	dM = 0
	goto m
eL:
	ft = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mW {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mW + 1
eO:
	mX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mX {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mX + 1
eP:
	mY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mY {
		goto cq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mZ
	if mZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cq:
	m0 = 2
	bv = fu
	cj = ft
	m1 = b + 8
	goto eM
eN:
	m8 = 0
	m9 = Fn2931(m, O, bw)
	a = m.M
	if !(m8 <= m9) {
		nd = bw
		ne = 732
		nf = m8
		goto bX
	}
	na = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < na {
		goto cr
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nb
	if nb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cr:
	if m9 == 0 {
		z = O
		A = e
		N = g
		aB = k
		l = h
		goto aH
	}
	goto cj
d8:
	dL = 734
	dM = dK
	goto m
d0:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI == 0 {
		goto eQ
	}
	sU = m.G15
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = m.Env.PyErr_GivenExceptionMatches(m, nI, sV)
	a = m.M
	if sW == 0 {
		f7 = bE
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	nJ = Fn2758(m, fO)
	a = m.M
	if nJ == 0 {
		f7 = bE
		goto ac
	}
	C = nJ
	goto bO
d2:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nL {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = nL + 1
eR:
	nM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nM {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = nM + 1
eS:
	fP = 1
	fQ = b + 8
	nN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nN {
		aJ = cm
		dN = fP
		dO = fQ
		av = cn
		goto af
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nO
	if nO != 0 {
		aJ = cm
		dN = fP
		dO = fQ
		av = cn
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = cm
	dN = fP
	dO = fQ
	av = cn
	goto af
eT:
	og = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < og {
		goto ad
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = oh
	if oh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto ad
d3:
	nU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sZ = m.G27
	s0 = m.G1
	if nU != sZ {
		goto eU
	}
	ty = *(*float64)(unsafe.Add(a, uint32(D)+8))
	ds = ty
o:
	s6 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ds))
	a = m.M
	by = s6
eV:
	if by == 0 {
		goto bN
	}
	nV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nV {
		goto cs
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nW
	if nW != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cs:
	s7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s8 = m.G28
	if s7 == s8 {
		goto eW
	}
	n1 = -2147483647
	bz = 0
	n2 = b + 12
	co = C
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = Fn2741(m, co, n2, n1)
	a = m.M
	if bz == 0 {
		goto as
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < n3 {
		goto as
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = n4
	if n4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	n5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < n5 {
		goto ct
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = n6
	if n6 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ct:
	n7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < n7 {
		goto cu
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = n8
	if n8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cu:
	if bA != 0 {
		goto eY
	}
	f7 = 0
	goto ac
eU:
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[44])))
	s2 = m.G26
	if nU != s2 {
		goto eZ
	}
	fR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fR&1 != 0 {
		ds = float64(0)
		goto o
	}
	if 15 < uint32(fR) {
		goto e0
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ds = base.F64_convert_i32_s(s3 * (1 - fR&2))
	goto o
eZ:
	s5 = m.Env.PyNumber_Subtract(m, s1, D)
	a = m.M
	by = s5
	goto eV
e0:
	pI = m.Env.PyLong_AsDouble(m, D)
	a = m.M
	if base.F64_ne(pI, float64(-1)) != 0 {
		ds = pI
		goto o
	}
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 == 0 {
		ds = float64(-1)
		goto o
	}
	goto bN
eW:
	fS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nX {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nX + 1
e1:
	nY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nY {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = nY + 1
e2:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nZ {
		goto cv
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = n0
	if n0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cv:
	n1 = 2
	bz = fT
	n2 = b + 8
	co = fS
	goto eX
eY:
	bB = m.Env.PyNumber_Negative(m, bA)
	a = m.M
	if bB == 0 {
		Q = 0
		fU = Q
		fV = Q
		fW = 715
		fX = Q
		fY = bA
		fZ = Q
		f0 = Q
		f1 = Q
		f2 = Q
		f3 = Q
		f4 = Q
		f5 = Q
		goto ae
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n9 {
		goto cw
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oa
	if oa != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cw:
	ob = 0
	oc = Fn2881(m, bB, l2, ob)
	a = m.M
	if oc != 0 {
		goto eT
	}
	od = 715
	oe = bB
	of = ob
	goto d4
}
func Fn4342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G13
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+57730)
	a = m.M
	return 0
}
func Fn5407(m *base.Module, l0 int32) int32 {
	a := m.M
	var fD, j, fE, bw, fF, fG, fH, bx, by, aK, aY, bz, bA, bB, bC, bD int32
	var bE, aZ, fI, fJ, fK, fL, a0, bF, a1, bG, fM, bH, a2, fN, bI, fO int32
	var bJ, bK, bL, bM, bN, bO, bP, a3, x, ao, bQ, bR, a4, fP, fQ, aa int32
	var aL, Q, fR, fS, bS, bT, fT, bU, bV, a5, ap, fU, fV, a6, aM, a7 int32
	var a8, aN, aO, a9, aP, ba, bb, fW, fX, bW, bX, aQ, fY, aR, bY, bZ int32
	var fZ, b0, b1, f0, R, b2, f1, b3, f2, b4, f3, b5, f4, b6, f5, b7 int32
	var f6, b8, b9, ca, bc, aS, aT, f7, f8, f9, cb, ga, cc, gb, cd, gc int32
	var ce, gd, ge, cf, aq, cg, ch, ci, cj, gf, gg, bd, gh, gi, gj, ck int32
	var cl, cm, cn, co, cp, cq, gk, gl, gm, gn, gp, be, gq, gr, gs, gt int32
	var bf, gu, gv, cr, gw, gx, gy, gz, gA, gB, gC, gD, S, gE, gF, gG int32
	var cs, ab, ct, cu, gH, gI, gJ, cv, cw, aU, gK, gL, ac, cx, gM, gN int32
	var gO, cy, cz, cA, gP, gQ, T, cB, gR, cC, ad, cD, gS, gT, gU, cE int32
	var cF, cG, cH, bg, gV, gW, gX, F, cI, cJ, aV, cK, ae, cL, gY, gZ int32
	var g0, cM, cN, af, cO, g1, g2, g3, cP, cQ, cR, cS, bh, g4, g5, g6 int32
	var G, cT, cU, aW, cV, ag, cW, g7, g8, g9, cX, cY, ah, cZ, ha, hb int32
	var hc, c0, c1, c2, c3, ar, hd, he, hf, hg, q, as, c4, c5, c6, c7 int32
	var H, c8, ai, c9, hh, hi, hj, da, db, aj, dc, hk, hl, hm, dd, de int32
	var ak, df, hn, ho, hp, dg, dh, al, di, hq, hr, hs, dj, dk, am, dl int32
	var ht, hu, hv, dm, dn, do, dp, bi, hw, hx, hy, hz, w, dq, at, hA int32
	var hB, hC, dr, hD, hE, hF, ds, hG, hH, hI, dt, hJ, hK, hL, bj, du int32
	var hM, hN, hO, dv, dw, dx, hP, hQ, b, y, k, dy, dz, hR, hS, hT int32
	var dA, dB, hU, hV, hW, dC, dD, hX, hY, hZ, dE, dF, h0, h1, h2, dG int32
	var dH, h3, h4, h5, dI, dJ, h6, h7, h8, dK, dL, h9, ia, ib, dM, dN int32
	var ic, id, ie, dO, dP, ig, ih, ii, dQ, dR, ij, ik, il, dS, au, im int32
	var in, io, ip, I, iq, ir, bk, dT, av, is, it, iu, dU, iv, iw, dV int32
	var dW, dX, dY, U, u, dZ, d0, ix, iy, iz, d1, d2, iA, iB, iC, d3 int32
	var d4, iD, iE, iF, bl, d5, iG, iH, iI, aw, iJ, iK, iL, iM, J, iN int32
	var ax, iO, iP, iQ, d6, iR, iS, d7, d8, d9, ea, ay, D, eb, ec, iT int32
	var iU, iV, ed, ee, iW, iX, iY, ef, az, iZ, i0, i1, i2, K, i3, aA int32
	var i4, i5, i6, eg, i7, i8, eh, ei, ej, ek, aB, E, el, em, i9, ja int32
	var jb, en, eo, jc, jd, je, bm, aC, jf, jg, jh, ji, L, jj, aD, jk int32
	var jl, jm, ep, jn, jo, eq, er, es, et, P, r, eu, ev, jp, jq, jr int32
	var ew, ex, js, jt, ju, ey, ez, jv, jw, jx, eA, eB, jy, jz, jA, bn int32
	var eC, jB, jC, jD, aE, jE, jF, jG, jH, N, jI, aF, jJ, jK, jL, eD int32
	var jM, jN, eE, eF, eG, eH, V, v, eI, eJ, jO, jP, jQ, eK, eL, jR int32
	var jS, jT, eM, eN, jU, jV, jW, bo, eO, jX, jY, jZ, aG, j0, j1, j2 int32
	var j3, O, j4, aH, j5, j6, j7, eP, j8, j9, eQ, eR, eS, eT, W, z int32
	var eU, eV, ka, kb, kc, eW, eX, kd, ke, kf, bp, eY, kg, kh, ki, aI int32
	var kj, kk, kl, km, X, kn, aJ, eZ, ko, kp, Y, e0, e1, kq, kr, ks int32
	var e2, kt, ku, e3, e4, e5, e6, e7, e8, kv, kw, Z, kx, e9, fa, ky int32
	var kz, kA, fb, fc, fd, fe, an, ff, fg, kB, kC, kD, fh, fi, s, t int32
	var A, B, C, l, n, o, p, g, c, d, e, f, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, bq, br, fs, ft, kE, kF, kG, bs, bt, fu, fv int32
	var fw, fx, h, i, kH, fy, kI, kJ, bu, fz, aX, kK, fA, fB, kL, kM int32
	var kN, kO, kP, kQ, fC, bv int32
	var kR int64
	_, _, _, _, _, _, _, _, _ = fM, iq, iN, i3, jj, jI, j4, kn, kx
	fD = m.G0
	j = fD - 256
	m.G0 = j
	fE = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[56])))
	if bw == 0 {
		goto aa
	}
	if bw != l0 {
		goto ab
	}
	bv = 0
r:
	m.G0 = j + 256
	return bv
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + 1
ac:
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[56]))) = l0
	aK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[57]))) = aK
	aY = 0
	if aK != 0 {
		goto ad
	}
	h = aY
	i = 1
b:
	kH = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[56])))
	if fy == 0 {
		goto ae
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[57])))
	if h^1|base.B2i32(kJ == 0) != 0 {
		aX = fy
		goto af
	}
	bu = m.G1
	Fn5422(m, bu+12311, i, bu+1140)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[56])))
	if fz == 0 {
		goto g
	}
	aX = fz
af:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[56]))) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fA {
		goto g
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fB
	if fB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
g:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[56])))
	if kQ != 0 {
		goto ag
	}
	fC = -1
ah:
	bv = fC
	goto r
ab:
	fF = m.G1
	fG = m.G6
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+85085)
	a = m.M
	bv = -1
	goto r
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bz {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bz + 1
ai:
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[58]))) = bB
	if bB == 0 {
		h = aY
		i = 1
		goto b
	}
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59]))) = bD
	if bD == 0 {
		h = aY
		i = 1
		goto b
	}
	bE = 0
	aZ = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[56])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[58])))
	fK = m.Env.PyObject_SetAttrString(m, fI, aZ+71284, fJ)
	a = m.M
	if !(bE <= fK) {
		h = bE
		i = 1
		goto b
	}
	fL = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if a0&-65536 == 51314688 {
		goto aj
	}
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(j+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(j+36))) = int32(uint32(a0)>>(uint(bF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a1 + 12316
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a1 + 38923
	bG = j + 48
	fM = m.Env.PyOS_snprintf(m, bG, int32(200), a1+58098, j+bF)
	a = m.M
	bH = 1
	a2 = 0
	fN = m.Env.PyErr_WarnEx(m, a2, bG, bH)
	a = m.M
	if fN < a2 {
		h = a2
		i = bH
		goto b
	}
aj:
	bI = 0
	fO = m.G1
	bJ = m.Env.PyTuple_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[60]))) = bJ
	if bJ == 0 {
		h = bI
		i = 1
		goto b
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, bL+89434, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[61]))) = bM
	if bM == 0 {
		h = bK
		i = 1
		goto b
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyUnicode_FromStringAndSize(m, bO+89434, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[62]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto b
	}
	a3 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2757))
	a = m.M
	if x == a3 {
		h = a3
		i = 1
		goto b
	}
	ao = x + 16
	bQ = 0
	bR = bQ
	a4 = bQ
ak:
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+382160+a4))))
	aa = bR
	aL = fQ | 65280
	Q = a4 + 1
al:
	if aL&1 == 0 {
		goto am
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+382160+Q))))
	*(*uint8)(unsafe.Add(a, uint32(ao+aa))) = uint8(fS)
	bS = 1
	aN = aa + bS
	aO = Q + bS
an:
	if 2757 <= uint32(aN) {
		goto ao
	}
	if aL&512 == 0 {
		bR = aN
		a4 = aO
		goto ak
	}
	aa = aN
	aL = int32(uint32(aL) >> 1)
	Q = aO
	goto al
ao:
	if aO != 1835 {
		goto ap
	}
	a9 = 0
	aP = a9
	ba = a9
	bb = a9
aq:
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+381552+aP))))
	bW = fX & 127
	bX = 0
	aQ = m.Env.PyUnicode_DecodeUTF8(m, ao+ba, bW, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aQ
	if aQ == bX {
		aR = aQ
		goto s
	}
	if uint32(bb) < 29 {
		aR = aQ
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, j+48)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(j)+48))
	aR = fY
s:
	if aR != 0 {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	h = 0
	i = 1
	goto b
am:
	bT = Q + 2
	fT = m.G1
	bU = fT + 382160 + Q
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	a5 = bV & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(bU+1))))
	if bV <= -1 {
		goto as
	}
	a6 = bT
	aM = ap
	a7 = a5
u:
	a8 = aM + 3
	if a8 == 0 {
		goto at
	}
	base.MemoryCopy(m, ao+aa, ao+(aa-(a7+aM))+-3, a8)
at:
	aN = a8 + aa
	aO = a6
	goto an
as:
	if !(base.I32_extend8_s(ap) < 0) {
		a6 = bT
		aM = ap & 31
		a7 = ap<<2&384 + a5
		goto u
	}
	fU = m.G1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+382160+Q+2))))
	a6 = Q + 3
	aM = fV
	a7 = ap<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = fw
	i = fx
	goto b
ap:
	kE = m.G1
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	m.Env.PyErr_SetString(m, kG, kE+57320)
	a = m.M
	bs = 0
	bt = 1
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		h = bs
		i = bt
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		h = bs
		i = bt
		goto b
	}
	fw = bs
	fx = bt
	goto v
au:
	f0 = m.G1
	R = ao + b0
	b2 = m.Env.PyBytes_FromStringAndSize(m, R, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[63]))) = b2
	if b2 == 0 {
		goto h
	}
	f1 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, R+44, int32(393))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[64]))) = b3
	if b3 == 0 {
		goto h
	}
	f2 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, R+437, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[65]))) = b4
	if b4 == 0 {
		goto h
	}
	f3 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, R+499, int32(310))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[66]))) = b5
	if b5 == 0 {
		goto h
	}
	f4 = m.G1
	b6 = m.Env.PyBytes_FromStringAndSize(m, R+809, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[67]))) = b6
	if b6 == 0 {
		goto h
	}
	f5 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, R+822, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[68]))) = b7
	if b7 == 0 {
		goto h
	}
	f6 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, R+834, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[69]))) = b8
	if b8 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		goto w
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	bc = 188
av:
	aS = 0
	aT = 1
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+800916+bc)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		h = aS
		i = aT
		goto b
	}
	cb = bc + 4
	if cb != 812 {
		bc = cb
		goto av
	}
	ga = m.G1
	cc = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[70]))) = cc
	if cc == 0 {
		h = aS
		i = aT
		goto b
	}
	gb = m.G1
	cd = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[71]))) = cd
	if cd == 0 {
		h = aS
		i = aT
		goto b
	}
	gc = m.G1
	ce = m.Env.PyLong_FromLong(m, int32(600))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[72]))) = ce
	if ce == 0 {
		h = aS
		i = aT
		goto b
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		goto e
	}
	ge = m.G8
	*(*int32)(unsafe.Add(a, uint32(j))) = ge
	cf = 1
	aq = m.Env.PyTuple_Pack(m, cf, j)
	a = m.M
	if aq == 0 {
		goto aw
	}
	cg = m.G1
	ch = Fn5408(m, 0, cg+673312, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		bd = ch
		goto ax
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cj
	if cj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[73])))
	bd = gg
ax:
	if bd != 0 {
		ck = bd
		goto x
	}
aw:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto az
	}
	h = 1
	i = cf
	goto b
ar:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+800916+aP+188))) = aR
	b0 = ba + bW
	b1 = bb + 1
	if b1 != 149 {
		aP = aP + 4
		ba = b0
		bb = b1
		goto aq
	}
	goto au
h:
	bq = 0
	br = 1
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		h = bq
		i = br
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ft
	if ft == 0 {
		fw = bq
		fx = br
		goto v
	}
	h = bq
	i = br
	goto b
e:
	fr = 1
	h = fr
	i = fr
	goto b
x:
	cl = m.G1
	cm = 0
	cn = Fn5408(m, ck, cl+673400, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74]))) = cn
	if cn == cm {
		goto aA
	}
	co = m.G1
	cp = 0
	cq = Fn5408(m, cp, co+673420, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[75]))) = cq
	if cq != 0 {
		goto aB
	}
aA:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto e
	}
aB:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl != 0 {
		goto e
	}
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm != 0 {
		goto e
	}
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[76])))
	if gp == 0 {
		goto aC
	}
	be = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[56])))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	gt = m.Env.PyObject_SetAttr(m, gq, gr, gs)
	a = m.M
	if gt < 0 {
		goto e
	}
aC:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto e
	}
	gu = m.G1
	gv = m.Env.PyDict_GetItemString(m, bf, gu+12316)
	a = m.M
	if gv != 0 {
		goto aD
	}
	cr = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[56])))
	gx = m.Env.PyDict_SetItemString(m, bf, cr+12316, gw)
	a = m.M
	if gx < 0 {
		goto e
	}
aD:
	gy = Fn5409(m)
	a = m.M
	if gy < 0 {
		goto e
	}
	gz = Fn5410(m)
	a = m.M
	if gz < 0 {
		goto e
	}
	gA = Fn5411(m)
	a = m.M
	if gA < 0 {
		goto e
	}
	gB = Fn5412(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn5413(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn5414(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	S = 1
	gE = Fn5415(m)
	a = m.M
	if 0 <= gE {
		goto aE
	}
	h = S
	i = 1
	goto b
az:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[73])))
	ck = gj
	goto x
aE:
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[79])))
	cs = 0
	ab = Fn5416(m, gG, cs, cs)
	a = m.M
	if ab == 0 {
		h = S
		i = 3
		goto b
	}
	ct = 0
	cu = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[57])))
	gI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[79])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ab)
	a = m.M
	if ct <= gJ {
		goto aF
	}
	A = ab
	B = 3
	C = ct
f:
	l = A
	n = B
	o = C
	p = 0
c:
	g = l
	c = n
	d = 0
	e = o
	f = p
a:
	fj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if d == 0 {
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto i
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fn {
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fo
	if fo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		h = S
		i = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		h = S
		i = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		h = S
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = S
	i = c
	goto b
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	aU = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[80])))
	ac = Fn5416(m, gL, aU, aU)
	a = m.M
	if ac == 0 {
		h = S
		i = 4
		goto b
	}
	cx = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[57])))
	gN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, ac)
	a = m.M
	if !(0 <= gO) {
		A = ac
		B = 4
		C = aU
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	cA = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[82])))
	T = Fn5416(m, gQ, j+48, 1)
	a = m.M
	if T == 0 {
		h = 1
		i = 5
		goto b
	}
	cB = 5
	gR = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[81])))
	ad = Fn5417(m, T, cC)
	a = m.M
	if ad == 0 {
		A = T
		B = cB
		C = aU
		goto f
	}
	cD = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[57])))
	gU = m.Env.PyDict_SetItem(m, gT, cC, ad)
	a = m.M
	if !(cD <= gU) {
		g = T
		c = cB
		d = ad
		e = cD
		f = 0
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bg = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[85])))
	F = Fn5416(m, gX, j+48, 2)
	a = m.M
	if F == 0 {
		h = 1
		i = 7
		goto b
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[84])))
	aV = 7
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[83])))
	ae = Fn5417(m, F, cK)
	a = m.M
	if ae == 0 {
		s = F
		t = aV
		goto d
	}
	cL = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[57])))
	g0 = m.Env.PyDict_SetItem(m, gZ, cK, ae)
	a = m.M
	if cL <= g0 {
		goto aG
	}
	g = F
	c = aV
	d = ae
	e = cL
	f = 0
	goto a
d:
	A = s
	B = t
	C = 0
	goto f
aG:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	af = Fn5417(m, F, cJ)
	a = m.M
	if af == 0 {
		s = F
		t = aV
		goto d
	}
	cO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[57])))
	g3 = m.Env.PyDict_SetItem(m, g2, cJ, af)
	a = m.M
	if !(cO <= g3) {
		g = F
		c = aV
		d = af
		e = cO
		f = 0
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto F
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	bh = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[88])))
	G = Fn5416(m, g6, j+48, 2)
	a = m.M
	if G == 0 {
		h = 1
		i = 8
		goto b
	}
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
	aW = 8
	cV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[86])))
	ag = Fn5417(m, G, cV)
	a = m.M
	if ag == 0 {
		s = G
		t = aW
		goto d
	}
	cW = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[57])))
	g9 = m.Env.PyDict_SetItem(m, g8, cV, ag)
	a = m.M
	if !(cW <= g9) {
		g = G
		c = aW
		d = ag
		e = cW
		f = 0
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto G
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	ah = Fn5417(m, G, cU)
	a = m.M
	if ah == 0 {
		s = G
		t = aW
		goto d
	}
	cZ = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[57])))
	hc = m.Env.PyDict_SetItem(m, hb, cU, ah)
	a = m.M
	if !(cZ <= hc) {
		g = G
		c = aW
		d = ah
		e = cZ
		f = 0
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	ar = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = hf
	kR = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = kR
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	q = Fn5416(m, hg, j+48, 5)
	a = m.M
	if q == 0 {
		h = 1
		i = 9
		goto b
	}
	as = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[91])))
	c7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	H = 9
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	ai = Fn5417(m, q, c8)
	a = m.M
	if ai == 0 {
		s = q
		t = H
		goto d
	}
	c9 = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[57])))
	hj = m.Env.PyDict_SetItem(m, hi, c8, ai)
	a = m.M
	if !(c9 <= hj) {
		g = q
		c = H
		d = ai
		e = c9
		f = 0
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn5417(m, q, c7)
	a = m.M
	if aj == 0 {
		s = q
		t = H
		goto d
	}
	dc = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[57])))
	hm = m.Env.PyDict_SetItem(m, hl, c7, aj)
	a = m.M
	if !(dc <= hm) {
		g = q
		c = H
		d = aj
		e = dc
		f = 0
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto K
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ak = Fn5417(m, q, c6)
	a = m.M
	if ak == 0 {
		s = q
		t = H
		goto d
	}
	df = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[57])))
	hp = m.Env.PyDict_SetItem(m, ho, c6, ak)
	a = m.M
	if !(df <= hp) {
		g = q
		c = H
		d = ak
		e = df
		f = 0
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto L
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	al = Fn5417(m, q, c5)
	a = m.M
	if al == 0 {
		s = q
		t = H
		goto d
	}
	di = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[57])))
	hs = m.Env.PyDict_SetItem(m, hr, c5, al)
	a = m.M
	if !(di <= hs) {
		g = q
		c = H
		d = al
		e = di
		f = 0
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	am = Fn5417(m, q, c4)
	a = m.M
	if am == 0 {
		s = q
		t = H
		goto d
	}
	dl = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[57])))
	hv = m.Env.PyDict_SetItem(m, hu, c4, am)
	a = m.M
	if !(dl <= hv) {
		g = q
		c = H
		d = am
		e = dl
		f = 0
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bi = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	hx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
	hy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	hz = m.Env.PyDict_SetItem(m, hw, hx, hy)
	a = m.M
	if !(0 <= hz) {
		h = 1
		i = 11
		goto b
	}
	w = m.Env.PySet_New(m, int32(0))
	a = m.M
	if w == 0 {
		h = 1
		i = 12
		goto b
	}
	dq = 0
	at = 12
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[97])))
	hC = m.Env.PySet_Add(m, w, hB)
	a = m.M
	if hC < dq {
		A = w
		B = at
		C = dq
		goto f
	}
	dr = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[98])))
	hF = m.Env.PySet_Add(m, w, hE)
	a = m.M
	if hF < dr {
		A = w
		B = at
		C = dr
		goto f
	}
	ds = 0
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[99])))
	hI = m.Env.PySet_Add(m, w, hH)
	a = m.M
	if hI < ds {
		A = w
		B = at
		C = ds
		goto f
	}
	dt = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[100])))
	hL = m.Env.PySet_Add(m, w, hK)
	a = m.M
	if hL < dt {
		A = w
		B = at
		C = dt
		goto f
	}
	bj = 0
	du = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[57])))
	hN = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, w)
	a = m.M
	if hO < bj {
		A = w
		B = at
		C = bj
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	dx = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[102])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[103])))
	b = Fn5418(m, hP, hQ)
	a = m.M
	if b == 0 {
		h = 1
		i = 15
		goto b
	}
	y = 16
	k = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if k == 0 {
		A = b
		B = y
		C = bj
		goto f
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[104])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[89])))
	hT = m.Env.PyDict_SetItem(m, k, hR, hS)
	a = m.M
	if !(dy <= hT) {
		g = b
		c = y
		d = k
		e = dy
		f = 0
		goto a
	}
	dA = 0
	dB = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[105])))
	hV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[106])))
	hW = m.Env.PyDict_SetItem(m, k, hU, hV)
	a = m.M
	if !(dA <= hW) {
		g = b
		c = y
		d = k
		e = dA
		f = 0
		goto a
	}
	dC = 0
	dD = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[107])))
	hY = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[106])))
	hZ = m.Env.PyDict_SetItem(m, k, hX, hY)
	a = m.M
	if !(dC <= hZ) {
		g = b
		c = y
		d = k
		e = dC
		f = 0
		goto a
	}
	dE = 0
	dF = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[108])))
	h1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[106])))
	h2 = m.Env.PyDict_SetItem(m, k, h0, h1)
	a = m.M
	if !(dE <= h2) {
		g = b
		c = y
		d = k
		e = dE
		f = 0
		goto a
	}
	dG = 0
	dH = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[109])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[110])))
	h5 = m.Env.PyDict_SetItem(m, k, h3, h4)
	a = m.M
	if !(dG <= h5) {
		g = b
		c = y
		d = k
		e = dG
		f = 0
		goto a
	}
	dI = 0
	dJ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[111])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[112])))
	h8 = m.Env.PyDict_SetItem(m, k, h6, h7)
	a = m.M
	if !(dI <= h8) {
		g = b
		c = y
		d = k
		e = dI
		f = 0
		goto a
	}
	dK = 0
	dL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[113])))
	ia = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[110])))
	ib = m.Env.PyDict_SetItem(m, k, h9, ia)
	a = m.M
	if !(dK <= ib) {
		g = b
		c = y
		d = k
		e = dK
		f = 0
		goto a
	}
	dM = 0
	dN = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[114])))
	id = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[106])))
	ie = m.Env.PyDict_SetItem(m, k, ic, id)
	a = m.M
	if !(dM <= ie) {
		g = b
		c = y
		d = k
		e = dM
		f = 0
		goto a
	}
	dO = 0
	dP = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[115])))
	ih = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[116])))
	ii = m.Env.PyDict_SetItem(m, k, ig, ih)
	a = m.M
	if !(dO <= ii) {
		g = b
		c = y
		d = k
		e = dO
		f = 0
		goto a
	}
	dQ = 0
	dR = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[117])))
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[118])))
	il = m.Env.PyDict_SetItem(m, k, ij, ik)
	a = m.M
	if !(dQ <= il) {
		g = b
		c = y
		d = k
		e = dQ
		f = 0
		goto a
	}
	dS = 0
	au = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[119])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[103])))
	io = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[57])))
	ip = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	I = Fn5419(m, au+673200, dS, im, in, io, ip)
	a = m.M
	if I == 0 {
		g = b
		c = y
		d = k
		e = dS
		f = 0
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	ir = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = k
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
	if av == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	it = m.G9
	iu = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[122])))
	if is != it {
		goto aI
	}
	iv = m.Env.PyDict_SetItem(m, b, dU, I)
	a = m.M
	dV = iv
aJ:
	dW = 0
	if dV < dW {
		l = b
		n = y
		o = dW
		p = I
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dX {
		goto Q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dY
	if dY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	U = 77
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = b
		t = U
		goto d
	}
	dZ = 0
	d0 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[123])))
	iy = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[92])))
	iz = m.Env.PyDict_SetItem(m, u, ix, iy)
	a = m.M
	if iz < dZ {
		l = b
		n = U
		o = dZ
		p = u
		goto c
	}
	d1 = 0
	d2 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[124])))
	iB = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[91])))
	iC = m.Env.PyDict_SetItem(m, u, iA, iB)
	a = m.M
	if iC < d1 {
		l = b
		n = U
		o = d1
		p = u
		goto c
	}
	d3 = 0
	d4 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[125])))
	iE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[94])))
	iF = m.Env.PyDict_SetItem(m, u, iD, iE)
	a = m.M
	if iF < d3 {
		l = b
		n = U
		o = d3
		p = u
		goto c
	}
	bl = 0
	d5 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[117])))
	iH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[118])))
	iI = m.Env.PyDict_SetItem(m, u, iG, iH)
	a = m.M
	if iI < bl {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	aw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[103])))
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[127])))
	J = Fn5419(m, aw+673216, 8, iJ, iK, iL, iM)
	a = m.M
	if J == 0 {
		l = b
		n = U
		o = bl
		p = u
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G9
	iQ = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[128])))
	if iO != iP {
		goto aK
	}
	iR = m.Env.PyDict_SetItem(m, b, d6, J)
	a = m.M
	d7 = iR
aL:
	d8 = 0
	if d8 <= d7 {
		goto aM
	}
	g = b
	c = U
	d = J
	e = d8
	f = 0
	goto a
aI:
	iw = m.Env.PyObject_SetItem(m, b, dU, I)
	a = m.M
	dV = iw
	goto aJ
aK:
	iS = m.Env.PyObject_SetItem(m, b, d6, J)
	a = m.M
	d7 = iS
	goto aL
aM:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	ay = 93
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		s = b
		t = ay
		goto d
	}
	eb = 0
	ec = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[129])))
	iU = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[130])))
	iV = m.Env.PyDict_SetItem(m, D, iT, iU)
	a = m.M
	if !(eb <= iV) {
		g = b
		c = ay
		d = D
		e = eb
		f = 0
		goto a
	}
	ed = 0
	ee = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[117])))
	iX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[110])))
	iY = m.Env.PyDict_SetItem(m, D, iW, iX)
	a = m.M
	if !(ed <= iY) {
		g = b
		c = ay
		d = D
		e = ed
		f = 0
		goto a
	}
	ef = 0
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[131])))
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	K = Fn5419(m, az+673232, ef, iZ, i0, i1, i2)
	a = m.M
	if K == 0 {
		g = b
		c = ay
		d = D
		e = ef
		f = 0
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[133])))
	if i4 != i5 {
		goto aN
	}
	i7 = m.Env.PyDict_SetItem(m, b, eg, K)
	a = m.M
	eh = i7
aO:
	ei = 0
	if eh < ei {
		l = b
		n = ay
		o = ei
		p = K
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	aB = 102
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		s = b
		t = aB
		goto d
	}
	el = 0
	em = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[134])))
	ja = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[83])))
	jb = m.Env.PyDict_SetItem(m, E, i9, ja)
	a = m.M
	if jb < el {
		l = b
		n = aB
		o = el
		p = E
		goto c
	}
	en = 0
	eo = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[117])))
	jd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[87])))
	je = m.Env.PyDict_SetItem(m, E, jc, jd)
	a = m.M
	if je < en {
		l = b
		n = aB
		o = en
		p = E
		goto c
	}
	bm = 0
	aC = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[135])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[103])))
	jh = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	ji = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[136])))
	L = Fn5419(m, aC+673248, bm, jf, jg, jh, ji)
	a = m.M
	if L == bm {
		l = b
		n = aB
		o = bm
		p = E
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G9
	jm = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[137])))
	if jk != jl {
		goto aP
	}
	jn = m.Env.PyDict_SetItem(m, b, ep, L)
	a = m.M
	eq = jn
aQ:
	er = 0
	if er <= eq {
		goto aR
	}
	g = b
	c = aB
	d = L
	e = er
	f = 0
	goto a
aN:
	i8 = m.Env.PyObject_SetItem(m, b, eg, K)
	a = m.M
	eh = i8
	goto aO
aP:
	jo = m.Env.PyObject_SetItem(m, b, ep, L)
	a = m.M
	eq = jo
	goto aQ
aR:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	P = 147
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		s = b
		t = P
		goto d
	}
	eu = 0
	ev = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[123])))
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[92])))
	jr = m.Env.PyDict_SetItem(m, r, jp, jq)
	a = m.M
	if !(eu <= jr) {
		g = b
		c = P
		d = r
		e = eu
		f = 0
		goto a
	}
	ew = 0
	ex = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[124])))
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[91])))
	ju = m.Env.PyDict_SetItem(m, r, js, jt)
	a = m.M
	if !(ew <= ju) {
		g = b
		c = P
		d = r
		e = ew
		f = 0
		goto a
	}
	ey = 0
	ez = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[125])))
	jw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[94])))
	jx = m.Env.PyDict_SetItem(m, r, jv, jw)
	a = m.M
	if !(ey <= jx) {
		g = b
		c = P
		d = r
		e = ey
		f = 0
		goto a
	}
	eA = 0
	eB = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[134])))
	jz = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	jA = m.Env.PyDict_SetItem(m, r, jy, jz)
	a = m.M
	if !(eA <= jA) {
		g = b
		c = P
		d = r
		e = eA
		f = 0
		goto a
	}
	bn = 0
	eC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[117])))
	jC = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[118])))
	jD = m.Env.PyDict_SetItem(m, r, jB, jC)
	a = m.M
	if !(bn <= jD) {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	aE = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[138])))
	jF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[103])))
	jG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	jH = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[139])))
	N = Fn5419(m, aE+673264, 8, jE, jF, jG, jH)
	a = m.M
	if N == 0 {
		g = b
		c = P
		d = r
		e = bn
		f = 0
		goto a
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = r
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = m.G9
	jL = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[140])))
	if jJ != jK {
		goto aS
	}
	jM = m.Env.PyDict_SetItem(m, b, eD, N)
	a = m.M
	eE = jM
aT:
	eF = 0
	if eE < eF {
		l = b
		n = P
		o = eF
		p = N
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	V = 151
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = b
		t = V
		goto d
	}
	eI = 0
	eJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[141])))
	jP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[90])))
	jQ = m.Env.PyDict_SetItem(m, v, jO, jP)
	a = m.M
	if jQ < eI {
		l = b
		n = V
		o = eI
		p = v
		goto c
	}
	eK = 0
	eL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[125])))
	jS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[94])))
	jT = m.Env.PyDict_SetItem(m, v, jR, jS)
	a = m.M
	if jT < eK {
		l = b
		n = V
		o = eK
		p = v
		goto c
	}
	eM = 0
	eN = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[134])))
	jV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[83])))
	jW = m.Env.PyDict_SetItem(m, v, jU, jV)
	a = m.M
	if jW < eM {
		l = b
		n = V
		o = eM
		p = v
		goto c
	}
	bo = 0
	eO = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[117])))
	jY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[118])))
	jZ = m.Env.PyDict_SetItem(m, v, jX, jY)
	a = m.M
	if jZ < bo {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	aG = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[103])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[57])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	O = Fn5419(m, aG+673280, 8, j0, j1, j2, j3)
	a = m.M
	if O == 0 {
		l = b
		n = V
		o = bo
		p = v
		goto c
	}
	j4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH + 1
	if aH == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j6 = m.G9
	j7 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[125])))
	if j5 != j6 {
		goto aU
	}
	j8 = m.Env.PyDict_SetItem(m, b, eP, O)
	a = m.M
	eQ = j8
aV:
	eR = 0
	if eR <= eQ {
		goto aW
	}
	g = b
	c = V
	d = O
	e = eR
	f = 0
	goto a
aS:
	jN = m.Env.PyObject_SetItem(m, b, eD, N)
	a = m.M
	eE = jN
	goto aT
aU:
	j9 = m.Env.PyObject_SetItem(m, b, eP, O)
	a = m.M
	eQ = j9
	goto aV
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto V
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	W = 174
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		s = b
		t = W
		goto d
	}
	eU = 0
	eV = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[144])))
	kb = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[84])))
	kc = m.Env.PyDict_SetItem(m, z, ka, kb)
	a = m.M
	if kc < eU {
		l = b
		n = W
		o = z
		p = eU
		goto c
	}
	eW = 0
	eX = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[129])))
	ke = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[130])))
	kf = m.Env.PyDict_SetItem(m, z, kd, ke)
	a = m.M
	if kf < eW {
		l = b
		n = W
		o = z
		p = eW
		goto c
	}
	bp = 0
	eY = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[117])))
	kh = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[118])))
	ki = m.Env.PyDict_SetItem(m, z, kg, kh)
	a = m.M
	if ki < bp {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	aI = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[145])))
	kk = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	kl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	km = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[146])))
	X = Fn5419(m, aI+673296, 1, kj, kk, kl, km)
	a = m.M
	if X == 0 {
		l = b
		n = W
		o = z
		p = bp
		goto c
	}
	kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eZ
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = X
	Y = Fn5420(m, kp, j+52, -2147483647)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if Y == 0 {
		A = b
		B = W
		C = eZ
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G9
	ks = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[148])))
	if kq != kr {
		goto aX
	}
	kt = m.Env.PyDict_SetItem(m, b, e2, Y)
	a = m.M
	e3 = kt
aY:
	e4 = 0
	if e4 <= e3 {
		goto aZ
	}
	g = b
	c = W
	d = Y
	e = e4
	f = 0
	goto a
aX:
	ku = m.Env.PyObject_SetItem(m, b, e2, Y)
	a = m.M
	e3 = ku
	goto aY
aZ:
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	e7 = 15
	e8 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[102])))
	kw = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[60])))
	Z = Fn5421(m, kv, kw, b)
	a = m.M
	if Z == 0 {
		s = b
		t = e7
		goto d
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	e9 = 0
	fa = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[57])))
	kz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[102])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, Z)
	a = m.M
	if !(e9 <= kA) {
		g = b
		c = e7
		d = Z
		e = e9
		f = 0
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fb {
		goto Y
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fc
	if fc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	ff = 0
	fg = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[57])))
	kC = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[149])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, an)
	a = m.M
	if !(ff <= kD) {
		A = an
		B = 1
		C = ff
		goto f
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
ae:
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		goto g
	}
	kM = m.G1
	kN = m.G3
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+12311)
	a = m.M
	goto g
ag:
	fC = 0
	goto ah
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fP, qQ, b, hQ, hR, qR, qS, qT, qU, hS, hT, hU, qV, qW, qX, qY int32
	var hV, hW, hX, hY, hZ, qZ, fQ, q0, cg, h0, h1, q1, q2, q3, h2, ac int32
	var q4, q5, fR, fS, h3, h4, h5, h6, h7, ch, h8, bc, y, h9, ia, ib int32
	var ic, id, q6, q7, ie, ig, eq, ih, q8, fT, er, ii, q9, ij, fU, ik int32
	var il, ci, ra, rb, rc, rd, fV, im, in, io, re, rf, rg, es, ip, et int32
	var iq, fW, ir, is, fX, it, iu, cj, ck, cl, iv, iw, F, ix, iy, rh int32
	var ri, eu, bd, iz, rj, be, rk, cm, iA, rl, rm, I, iB, iC, iD, iE int32
	var iF, iG, c, p, o, iH, iI, iJ, iK, iL, rn, fY, ro, cn, iM, iN int32
	var rp, rq, rr, iO, ad, rs, rt, fZ, f0, iP, iQ, iR, iS, co, bf, iT int32
	var iU, ru, t, iV, iW, iX, iY, ev, iZ, rv, rw, i0, i1, ew, i2, rx int32
	var f1, ex, i3, ry, f2, ey, i4, rz, f3, ez, i5, rA, i6, f4, i7, i8 int32
	var cp, rB, rC, rD, rE, f5, i9, ja, jb, rF, rG, rH, eA, jc, eB, jd int32
	var eC, je, eD, jf, f6, jg, jh, ji, f7, jj, jk, jl, cq, cr, cs, ct int32
	var cu, jm, jn, C, jo, jp, rI, rJ, bg, bh, eE, rK, f8, ai, jq, rL int32
	var aq, rM, bi, rN, cv, jr, rO, rP, ae, js, jt, ju, jv, jw, jx, jy int32
	var jz, g, i, j, e, h, jA, rQ, f9, rR, cw, jB, jC, rS, rT, rU int32
	var jD, af, rV, rW, ga, gb, jE, jF, jG, jH, cx, bj, jI, jJ, rX, u int32
	var jK, jL, jM, jN, jO, rY, rZ, jP, jQ, eF, jR, r0, gc, eG, jS, r1 int32
	var gd, eH, jT, r2, ge, eI, jU, r3, jV, gf, jW, jX, cy, r4, r5, r6 int32
	var r7, gg, jY, jZ, j0, r8, r9, sa, eJ, j1, eK, j2, eL, j3, eM, j4 int32
	var gh, j5, j6, j7, j8, j9, ka, gi, cz, cA, cB, cC, cD, kb, kc, D int32
	var kd, ke, sb, sc, bk, bl, eN, sd, gj, aj, kf, se, ar, sf, bm, sg int32
	var cE, kg, sh, si, eO, kh, ki, kj, kk, kl, km, kn, ko, d, bn, z int32
	var l, k, sj, kp, sk, kq, sl, kr, sm, f, ks, gk, kt, sn, so, sp int32
	var ku, sq, kv, kw, kx, sr, ss, bo, ky, kz, kA, kB, kC, st, su, cF int32
	var cG, kD, kE, gl, gm, kF, kG, as, cH, eP, eQ, kH, kI, kJ, kK, sv int32
	var kL, kM, kN, sw, sx, bp, kO, kP, kQ, kR, sy, sz, sA, sB, kS, kT int32
	var kU, kV, sC, sD, ak, sE, sF, gn, gp, kW, kX, kY, kZ, cI, k0, gq int32
	var k1, cJ, k2, k3, sG, sH, cK, cL, k4, k5, gr, gs, k6, k7, at, eR int32
	var cM, eS, k8, k9, la, lb, lc, ld, le, lf, lg, q, sI, sJ, sK, sL int32
	var lh, li, lj, eT, lk, ll, sM, lm, sN, ln, sO, lo, sP, sQ, lp, sR int32
	var lq, sS, lr, sT, al, am, ls, sU, sV, an, sW, sX, gt, gu, lt, lu int32
	var lv, lw, cN, lx, gv, ly, cO, lz, lA, sY, sZ, cP, cQ, lB, lC, gw int32
	var gx, lD, lE, au, eU, eV, cR, lF, lG, lH, lI, lJ, gy, gz, lK, s0 int32
	var gA, s1, r, bq, lL, s2, s3, lM, lN, lO, lP, s4, lQ, gB, lR, lS int32
	var lT, s5, s6, A, s7, lU, s8, s9, ta, tb, cS, gC, lV, lW, tc, lX int32
	var td, te, tf, tg, th, lY, ti, lZ, tj, cT, l3, l4, tk, l5, eW, l6 int32
	var l7, eX, l8, tl, l9, tm, ma, mb, tn, mc, to, br, md, J, me, mf int32
	var mg, gD, mh, mi, mj, tp, tq, cU, mk, tr, ml, ts, tt, bs, mm, mn int32
	var mo, tu, mp, mq, mr, s, gE, w, ms, tv, tw, mt, mu, mv, eY, tx int32
	var mw, gF, gG, eZ, G, aa, E, ty, tz, tA, tB, gH, mx, tC, gI, my int32
	var mz, gJ, gK, mA, mB, tD, tE, tF, mC, mD, v, tG, mE, tH, tI, tJ int32
	var tK, cV, gL, mF, mG, tL, mH, tM, tN, tO, tP, tQ, mI, tR, mJ, tS int32
	var cW, mK, mL, tT, mM, gM, mN, mO, tU, tV, mP, mQ, mR, mS, gN, mT int32
	var mU, mV, mW, tW, tX, tY, mX, gO, tZ, t0, ab, t1, t2, B, mY, t3 int32
	var t4, t5, t6, mZ, m0, av, m1, t7, gP, m2, t8, t9, ag, ua, ub, gQ int32
	var gR, m3, m4, m5, m6, m7, gS, cX, m8, cY, m9, na, nb, nc, uc, ud int32
	var cZ, c0, nd, ne, gT, gU, nf, ng, aw, e0, c1, e1, nh, ni, nj, nk int32
	var nl, bt, x, nm, ue, uf, nn, bu, no, ug, np, uh, ui, uj, c2, bv int32
	var uk, ul, um, e2, nq, nr, ns, un, uo, up, nt, nu, uq, gV, ur, us int32
	var ut, uu, uv, uw, nv, ux, uy, uz, uA, c3, gW, nw, nx, uB, ny, uC int32
	var uD, uE, uF, uG, nz, uH, nA, uI, c4, nB, nC, uJ, nD, nE, uK, gX int32
	var nF, nG, nH, nI, e3, e4, e5, uL, uM, uN, uO, uP, nJ, nK, nL, gY int32
	var gZ, g0, e6, e7, nM, nN, nO, g1, c5, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, c6 int32
	var ob, oc, od, oe, of, og, oh, oi, g2, oj, ok, ol, g3, bw, bx, by int32
	var om, c7, c8, c9, da, db, on, oo, uQ, uR, uS, uT, uU, ah, g4, g5 int32
	var g6, ao, dc, dd, de, df, dg, op, oq, uV, uW, uX, uY, uZ, g7, g8 int32
	var or, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, os, g9, ha, hb, ot, ou, u0, u1, u2, u3, u4, ov, hc, hd, he int32
	var hf, hg, hh, hi, hj, n, dh, di, dj, ax, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ow, ox, hk, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, oy, oz, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, hl, oA, oB, hm, hn, ho, oC, oD, oE, oF, oG, oH, dX int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, dY, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, hp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, pK, pL, e8, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, e9, fa, aU, fb, fc, aV, fd, aW, aX int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, p9, qa, qb int32
	var qc, qd, qe, qf, qg, fr, fs, ft, fu, fv, fw, fx, fy, hM, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, qh, hN, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, qi, qj, aY, fI int32
	var fJ, aZ, a0, a1, a2, fK, fL, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, ek, qM, cf, el int32
	var em, en, u5, hO, fM, fN, fO, hP, qN, ap, eo, ep, qO, qP int32
	_, _, _, _, _, _, _, _, _, _ = rd, rg, rE, rH, r7, sa, uP, uU, uZ, u4
	fP = 0
	qQ = m.G0
	b = qQ - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fP
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ + 1
bT:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hR + 1
bU:
	qR = m.G11
	if l0 == qR {
		goto ao
	}
	qS = m.G12
	if l0 == qS {
		goto ao
	}
	qT = m.G5
	if l0 != qT {
		goto bV
	}
ao:
	qU = m.G11
	hT = base.B2i32(l0 == qU)
bW:
	if hT != 0 {
		goto bX
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hU <= 1073741823 {
		goto bY
	}
	cf = l0
	el = l1
	em = b
	en = l1
y:
	if cf == 0 {
		ap = el
		eo = em
		ep = en
		goto i
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	hO = cf
	fM = el
	fN = em
	fO = en
	hP = u5
bZ:
	if 1073741823 < hP {
		ap = fM
		eo = fN
		ep = fO
		goto i
	}
	qN = hP + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qN
	if qN != 0 {
		ap = fM
		eo = fN
		ep = fO
		goto i
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	ap = fM
	eo = fN
	ep = fO
i:
	if ap == 0 {
		goto z
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qO {
		goto z
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qP
	if qP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	m.G0 = eo + 208
	return ep
c:
	qM = m.G1
	Fn8555(m, qM+34453, ek, qM+2168)
	a = m.M
	cf = l0
	el = l1
	em = b
	en = 0
	goto y
bV:
	hS = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if 0 <= hS {
		hT = hS
		goto bW
	}
	ek = 700
	goto c
bX:
	qV = m.G11
	if l1 == qV {
		goto ap
	}
	qW = m.G12
	if l1 == qW {
		goto ap
	}
	qX = m.G5
	if l1 != qX {
		goto b0
	}
ap:
	qY = m.G11
	hW = base.B2i32(l1 == qY)
b1:
	if hW != 0 {
		goto b2
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hX <= 1073741823 {
		goto b3
	}
	ap = l1
	eo = b
	ep = l0
	goto i
bY:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hU + 1
	cf = l0
	el = l1
	em = b
	en = l1
	goto y
b0:
	hV = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto b1
	}
	ek = 702
	goto c
b2:
	hZ = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[150])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[151])))
	q0 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, qZ, fQ, q0)
	a = m.M
	if cg == 0 {
		goto b4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h0 {
		ac = cg
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = h0 + 1
	ac = cg
aq:
	q4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q5 = m.G28
	if q4 == q5 {
		goto b5
	}
	h7 = b + 164
	ch = ac
	h8 = -2147483646
	bc = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	y = Fn8545(m, ch, h7, h8)
	a = m.M
	if bc == 0 {
		goto A
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h9 {
		goto A
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ia
	if ia != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	ib = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ib {
		goto ar
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ic
	if ic != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ar:
	if y != 0 {
		goto b7
	}
	ek = 705
	goto c
b3:
	hY = hX + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
	hO = l0
	fM = l1
	fN = b
	fO = l0
	hP = hY
	goto bZ
b4:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto as
	}
	q1 = m.G15
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, h1, q2)
	a = m.M
	if q3 != 0 {
		goto b8
	}
	ek = 705
	goto c
as:
	h2 = Fn8562(m, fQ)
	a = m.M
	if h2 != 0 {
		ac = h2
		goto aq
	}
	ek = 705
	goto c
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < h3 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = h3 + 1
b9:
	h4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < h4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = h4 + 1
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h5 {
		goto at
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h6
	if h6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	h7 = b + 160
	ch = fR
	h8 = 3
	bc = fS
	goto b6
b7:
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q6 = m.G21
	if id == q6 {
		goto cb
	}
	q7 = m.G20
	if id != q7 {
		goto cc
	}
	ie = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ie != 3 {
		ci = ie
		goto au
	}
	ig = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ih {
		fT = ig
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = ih + 1
	q8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fT = q8
cd:
	er = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ii {
		ij = fT
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ii + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ij = q9
ce:
	fU = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(fU)))
	if ik <= 1073741823 {
		is = ik
		fX = fU
		it = eq
		iu = er
		goto av
	}
	cj = fU
	ck = eq
	cl = er
aw:
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		c = cj
		p = ck
		o = cl
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw == 0 {
		iD = y
		iE = cj
		iF = ck
		iG = cl
		goto ax
	}
	c = cj
	p = ck
	o = cl
j:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iH {
		goto ay
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI
	if iI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iJ {
		goto az
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iK
	if iK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
az:
	iL = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[150])))
	fY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[152])))
	ro = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rn, fY, ro)
	a = m.M
	if cn == 0 {
		goto cf
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iM {
		ad = cn
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iM + 1
	ad = cn
aA:
	rs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	rt = m.G28
	if rs == rt {
		goto cg
	}
	co = ad
	bf = 0
	iT = b + 160 | 4
	iU = -2147483645
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	ru = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	t = Fn8545(m, co, iT, iU)
	a = m.M
	if bf == 0 {
		goto B
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iV {
		goto B
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iW
	if iW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	iX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iX {
		goto aB
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iY
	if iY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aB:
	ev = 0
	if t == ev {
		or = ev
		goto aC
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rv = m.G21
	if iZ == rv {
		goto ci
	}
	rw = m.G20
	if iZ != rw {
		goto cj
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if i0 != 5 {
		cp = i0
		goto aD
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < i2 {
		f1 = i1
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = i2 + 1
	rx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f1 = rx
ck:
	ex = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < i3 {
		f2 = f1
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = i3 + 1
	ry = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f2 = ry
cl:
	ey = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < i4 {
		f3 = f2
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = i4 + 1
	rz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f3 = rz
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i5 {
		i6 = f3
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i5 + 1
	rA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i6 = rA
cn:
	f4 = *(*int32)(unsafe.Add(a, uint32(i6)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if i7 <= 1073741823 {
		jh = i7
		ji = ew
		f7 = f4
		jj = ex
		jk = ey
		jl = ez
		goto aE
	}
	cq = ew
	cr = f4
	cs = ex
	ct = ey
	cu = ez
aF:
	jm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jm {
		g = cq
		i = cr
		j = cs
		e = ct
		h = cu
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jn
	if jn == 0 {
		ju = t
		jv = cq
		jw = cr
		jx = cs
		jy = ct
		jz = cu
		goto aG
	}
	g = cq
	i = cr
	j = cs
	e = ct
	h = cu
k:
	jA = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[150])))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[152])))
	rR = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, rQ, f9, rR)
	a = m.M
	if cw == 0 {
		goto co
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jB {
		af = cw
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jB + 1
	af = cw
aH:
	rV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rW = m.G28
	if rV == rW {
		goto cp
	}
	cx = af
	bj = 0
	jI = b + 160 | 4
	jJ = -2147483645
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	rX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	u = Fn8545(m, cx, jI, jJ)
	a = m.M
	if bj == 0 {
		goto C
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jK {
		goto C
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jL
	if jL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	jM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jM {
		goto aI
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jN
	if jN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aI:
	if u != 0 {
		goto cr
	}
	g6 = 0
aJ:
	ao = 0
	K = 709
	L = ao
	N = ao
	O = g6
	P = g
	Q = ao
	R = i
	S = j
	T = e
	U = h
	V = ao
	W = ao
	X = ao
	Y = ao
	Z = ao
a:
	os = m.G1
	Fn8555(m, os+34453, K, os+2168)
	a = m.M
	bW = L
	bX = b
	bY = 0
	bZ = N
	b0 = c
	b1 = O
	b2 = P
	b3 = Q
	b4 = p
	b5 = o
	b6 = R
	b7 = S
	b8 = T
	b9 = U
	ca = V
	cb = W
	cc = X
	cd = Y
	ce = Z
D:
	qi = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qi {
		aY = bW
		fI = bX
		fJ = bY
		aZ = bZ
		a0 = b1
		a1 = b2
		a2 = b3
		fK = b4
		fL = b5
		a3 = b6
		a4 = b7
		a5 = b8
		a6 = b9
		a7 = ca
		a8 = cb
		a9 = cc
		ba = cd
		bb = ce
		goto E
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qj
	if qj != 0 {
		aY = bW
		fI = bX
		fJ = bY
		aZ = bZ
		a0 = b1
		a1 = b2
		a2 = b3
		fK = b4
		fL = b5
		a3 = b6
		a4 = b7
		a5 = b8
		a6 = b9
		a7 = ca
		a8 = cb
		a9 = cc
		ba = cd
		bb = ce
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aY = bW
	fI = bX
	fJ = bY
	aZ = bZ
	a0 = b1
	a1 = b2
	a2 = b3
	fK = b4
	fL = b5
	a3 = b6
	a4 = b7
	a5 = b8
	a6 = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	bb = ce
E:
	if a1 == 0 {
		goto F
	}
	qk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qk {
		goto F
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ql
	if ql != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	qm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < qm {
		goto G
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = qn
	if qn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a5 == 0 {
		goto H
	}
	qo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < qo {
		goto H
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = qp
	if qp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
H:
	if a6 == 0 {
		goto I
	}
	qq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < qq {
		goto I
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = qr
	if qr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
I:
	if a3 == 0 {
		goto J
	}
	qs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qs {
		goto J
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qt
	if qt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if aZ == 0 {
		goto K
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qu {
		goto K
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qv
	if qv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	if ba == 0 {
		goto L
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qw {
		goto L
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qx
	if qx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qy {
		goto M
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qz
	if qz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	qA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qA {
		goto N
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = qB
	if qB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	if a8 == 0 {
		goto O
	}
	qC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < qC {
		goto O
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = qD
	if qD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	if bb == 0 {
		goto P
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qE {
		goto P
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qF
	if qF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	if a9 == 0 {
		goto Q
	}
	qG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qG {
		goto Q
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qH
	if qH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	if a2 == 0 {
		goto R
	}
	qI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < qI {
		goto R
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qJ
	if qJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	if a0 == 0 {
		goto S
	}
	qK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qK {
		goto S
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qL
	if qL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
S:
	cf = fK
	el = fL
	em = fI
	en = fJ
	goto y
T:
	qh = m.G1
	Fn8555(m, qh+34453, hM, qh+2168)
	a = m.M
	hN = 0
	if ft == hN {
		aY = fr
		fI = b
		fJ = hN
		aZ = fs
		a0 = fu
		a1 = fv
		a2 = fw
		fK = fx
		fL = fy
		a3 = fz
		a4 = fA
		a5 = fB
		a6 = fC
		a7 = fD
		a8 = fE
		a9 = fF
		ba = fG
		bb = fH
		goto E
	}
	bW = fr
	bX = b
	bY = hN
	bZ = fs
	b0 = ft
	b1 = fu
	b2 = fv
	b3 = fw
	b4 = fx
	b5 = fy
	b6 = fz
	b7 = fA
	b8 = fB
	b9 = fC
	ca = fD
	cb = fE
	cc = fF
	cd = fG
	ce = fH
	goto D
l:
	if aV == 0 {
		goto U
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < p9 {
		goto U
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qa
	if qa != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	if aU == 0 {
		goto V
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qb {
		goto V
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qc
	if qc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	if aW == 0 {
		goto W
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qd {
		goto W
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qe
	if qe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	if aX == 0 {
		goto X
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qf {
		goto X
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qg
	if qg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	fr = fq
	fs = fp
	ft = fe
	fu = fb
	fv = fn
	fw = fc
	fx = e9
	fy = fa
	hM = fd
	fz = fo
	fA = ff
	fB = fg
	fC = fh
	fD = fi
	fE = fj
	fF = fk
	fG = fl
	fH = fm
	goto T
Y:
	e9 = hq
	fa = hr
	aU = hC
	fb = hs
	fc = ht
	aV = hu
	fd = hv
	aW = hw
	aX = hx
	fe = hy
	ff = hz
	fg = hA
	fh = hB
	fi = hD
	fj = hE
	fk = hF
	fl = hG
	fm = hH
	fn = hI
	fo = hJ
	fp = hK
	fq = hL
	goto l
aK:
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
	hq = pM
	hr = pN
	hs = pP
	ht = pQ
	hu = pR
	hv = pS
	hw = pT
	hx = pU
	hy = pV
	hz = pW
	hA = pX
	hB = pY
	hC = pZ
	hD = p0
	hE = p1
	hF = p2
	hG = p3
	hH = p4
	hI = p5
	hJ = p6
	hK = p7
	hL = p8
	goto Y
Z:
	pK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if pK <= 1073741823 {
		goto cs
	}
	e9 = dZ
	fa = d0
	aU = 0
	fb = d2
	fc = d3
	aV = d4
	fd = d5
	aW = 0
	aX = d6
	fe = d7
	ff = d8
	fg = d9
	fh = ea
	fi = eb
	fj = ec
	fk = ed
	fl = ee
	fm = ef
	fn = eg
	fo = eh
	fp = ei
	fq = ej
	goto l
aL:
	dZ = pq
	d0 = pr
	d1 = ps
	d2 = pt
	d3 = pu
	d4 = pv
	d5 = pw
	d6 = 0
	d7 = px
	d8 = py
	d9 = pz
	ea = pA
	eb = pB
	ec = pC
	ed = pD
	ee = pE
	ef = pF
	eg = pG
	eh = pH
	ei = pI
	ej = pJ
	goto Z
aM:
	hp = 0
	pq = o9
	pr = pa
	ps = pb
	pt = hp
	pu = hp
	pv = pc
	pw = pd
	px = pe
	py = pf
	pz = pg
	pA = ph
	pB = pi
	pC = pj
	pD = hp
	pE = pk
	pF = pl
	pG = pm
	pH = pn
	pI = po
	pJ = pp
	goto aL
aN:
	o9 = oT
	pa = oU
	pb = oV
	pc = oW
	pd = oX
	pe = oY
	pf = oZ
	pg = o0
	ph = o1
	pi = o2
	pj = o3
	pk = o4
	pl = 0
	pm = o5
	pn = o6
	po = o7
	pp = o8
	goto aM
aO:
	dY = 0
	oT = oI
	oU = oJ
	oV = oK
	oW = oL
	oX = oM
	oY = oN
	oZ = oO
	o0 = oP
	o1 = oQ
	o2 = dY
	o3 = dY
	o4 = dY
	o5 = oR
	o6 = oS
	o7 = dY
	o8 = dY
	goto aN
aP:
	dX = 0
	oI = oC
	oJ = oD
	oK = oE
	oL = oF
	oM = oG
	oN = oH
	oO = dX
	oP = dX
	oQ = dX
	oR = dX
	oS = dX
	goto aO
aa:
	oC = l0
	oD = l1
	oE = y
	oF = hn
	oG = ho
	oH = 0
	goto aP
m:
	hl = 0
	if aA == hl {
		hq = ay
		hr = az
		hs = aB
		ht = aC
		hu = aD
		hv = aE
		hw = aF
		hx = hl
		hy = aG
		hz = aH
		hA = aI
		hB = aJ
		hC = aK
		hD = aL
		hE = aM
		hF = aN
		hG = aO
		hH = aP
		hI = aQ
		hJ = aR
		hK = aS
		hL = aT
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oA {
		hq = ay
		hr = az
		hs = aB
		ht = aC
		hu = aD
		hv = aE
		hw = aF
		hx = hl
		hy = aG
		hz = aH
		hA = aI
		hB = aJ
		hC = aK
		hD = aL
		hE = aM
		hF = aN
		hG = aO
		hH = aP
		hI = aQ
		hJ = aR
		hK = aS
		hL = aT
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oB
	hm = 0
	if oB == hm {
		pM = ay
		pN = az
		pO = aA
		pP = aB
		pQ = aC
		pR = aD
		pS = aE
		pT = aF
		pU = hm
		pV = aG
		pW = aH
		pX = aI
		pY = aJ
		pZ = aK
		p0 = aL
		p1 = aM
		p2 = aN
		p3 = aO
		p4 = aP
		p5 = aQ
		p6 = aR
		p7 = aS
		p8 = aT
		goto aK
	}
	e9 = ay
	fa = az
	aU = aK
	fb = aB
	fc = aC
	aV = aD
	fd = aE
	aW = aF
	aX = hm
	fe = aG
	ff = aH
	fg = aI
	fh = aJ
	fi = aL
	fj = aM
	fk = aN
	fl = aO
	fm = aP
	fn = aQ
	fo = aR
	fp = aS
	fq = aT
	goto l
n:
	oy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oy {
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		aE = bF
		aF = bG
		aG = bH
		aH = bJ
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		goto m
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oz
	if oz != 0 {
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		aE = bF
		aF = bG
		aG = bH
		aH = bJ
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ay = bz
	az = bA
	aA = bB
	aB = bC
	aC = bD
	aD = bE
	aE = bF
	aF = bG
	aG = bH
	aH = bJ
	aI = bK
	aJ = bL
	aK = bM
	aL = bN
	aM = bO
	aN = bP
	aO = bQ
	aP = bR
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	goto m
o:
	if dJ == 0 {
		ay = dA
		az = dB
		aA = dC
		aB = dD
		aC = dE
		aD = dF
		aE = dG
		aF = dH
		aG = dI
		aH = dK
		aI = dL
		aJ = dM
		aK = dN
		aL = dO
		aM = dP
		aN = dQ
		aO = dR
		aP = dS
		aQ = dT
		aR = dU
		aS = dV
		aT = dW
		goto m
	}
	bz = dA
	bA = dB
	bB = dC
	bC = dD
	bD = dE
	bE = dF
	bF = dG
	bG = dH
	bH = dI
	bI = dJ
	bJ = dK
	bK = dL
	bL = dM
	bM = dN
	bN = dO
	bO = dP
	bP = dQ
	bQ = dR
	bR = dS
	bS = dT
	bT = dU
	bU = dV
	bV = dW
	goto n
d:
	ow = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ow {
		goto aQ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ox
	if ox != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aQ:
	hk = 0
	dA = dh
	dB = di
	dC = dj
	dD = 0
	dE = hk
	dF = dk
	dG = dl
	dH = dm
	dI = dx
	dJ = dy
	dK = dv
	dL = du
	dM = dt
	dN = dz
	dO = do
	dP = dn
	dQ = hk
	dR = dq
	dS = hk
	dT = dw
	dU = ds
	dV = dr
	dW = dp
	goto o
aR:
	n = 0
	if hf == n {
		dA = hc
		dB = hd
		dC = he
		dD = n
		dE = n
		dF = hg
		dG = hh
		dH = n
		dI = hi
		dJ = hj
		dK = n
		dL = n
		dM = n
		dN = n
		dO = n
		dP = n
		dQ = n
		dR = n
		dS = n
		dT = n
		dU = n
		dV = n
		dW = n
		goto o
	}
	dh = hc
	di = hd
	dj = he
	ax = hf
	dk = hg
	dl = hh
	dm = n
	dn = n
	do = n
	dp = n
	dq = n
	dr = n
	ds = n
	dt = n
	du = n
	dv = n
	dw = n
	dx = hi
	dy = hj
	dz = n
	goto d
ab:
	ot = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ot {
		goto aS
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ou
	if ou != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	u0 = Fn8717(m)
	a = m.M
	if u0 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g9
	u1 = m.G1
	u2 = m.G38
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+37992, b+144)
	a = m.M
ct:
	ov = 0
	hc = l0
	hd = l1
	he = ov
	hf = hb
	hg = 0
	hh = 705
	hi = ov
	hj = bd
	goto aR
ax:
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	c = iE
	p = iF
	o = iG
	goto j
cu:
	ix = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ix {
		goto aT
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iy
	if iy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aT:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ri)+112))
	bd = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bd != 0 {
		goto cv
	}
	iz = 0
	g9 = rh + 18628
	ha = iz
	hb = iz
	goto ab
aU:
	hn = 0
	ho = 705
	goto aa
cc:
	F = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if F != 0 {
		goto cu
	}
	goto aU
av:
	*(*int32)(unsafe.Add(a, uint32(fX))) = is + 1
	cj = fX
	ck = it
	cl = iu
	goto aw
cw:
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ip {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ip + 1
cx:
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iq {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iq + 1
cy:
	fW = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ir = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741824 <= ir {
		cj = fW
		ck = es
		cl = et
		goto aw
	}
	is = ir
	fX = fW
	it = es
	iu = et
	goto av
au:
	if ci < 4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	ra = m.G1
	rb = m.G38
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+88972, b+112)
	a = m.M
	goto aU
cb:
	il = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if il == 3 {
		goto cw
	}
	ci = il
	goto au
cz:
	fV = 0
	im = 705
	if ci < fV {
		hn = fV
		ho = im
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ci
	in = m.G1
	if ci == 1 {
		goto cA
	}
	io = 18628
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = in + io
	re = m.G38
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, in+37992, b+128)
	a = m.M
	hn = fV
	ho = im
	goto aa
cA:
	io = 89434
	goto cB
cv:
	rj = m.G1
	be = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if be == 0 {
		g9 = rj + 89434
		ha = 1
		hb = 0
		goto ab
	}
	rk = m.G1
	cm = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		g9 = rk + 18628
		ha = 2
		hb = be
		goto ab
	}
	iA = 0
	rl = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rm = Fn8715(m, rl, 3)
	a = m.M
	if !(iA <= rm) {
		I = 0
		dh = l0
		di = l1
		dj = cm
		ax = be
		dk = F
		dl = 705
		dm = iA
		dn = I
		do = I
		dp = I
		dq = I
		dr = I
		ds = I
		dt = I
		du = I
		dv = I
		dw = I
		dx = I
		dy = bd
		dz = I
		goto d
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iB {
		c = cm
		p = bd
		o = be
		goto j
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iC
	if iC != 0 {
		c = cm
		p = bd
		o = be
		goto j
	}
	iD = F
	iE = cm
	iF = bd
	iG = be
	goto ax
aC:
	H = 0
	K = 707
	L = H
	N = H
	O = or
	P = H
	Q = H
	R = H
	S = H
	T = H
	U = H
	V = H
	W = H
	X = H
	Y = H
	Z = H
	goto a
aV:
	or = 0
	goto aC
cf:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto cC
	}
	rp = m.G15
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, iN, rq)
	a = m.M
	if rr == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	iO = Fn8562(m, fY)
	a = m.M
	if iO == 0 {
		goto aV
	}
	ad = iO
	goto aA
cg:
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < iP {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = iP + 1
cD:
	iQ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < iQ {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iQ + 1
cE:
	iR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iR {
		goto aW
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iS
	if iS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aW:
	co = fZ
	bf = f0
	iT = b + 160
	iU = 4
	goto ch
ac:
	oC = p
	oD = o
	oE = t
	oF = g7
	oG = g8
	oH = c
	goto aP
e:
	op = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < op {
		goto aX
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oq
	if oq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	uV = Fn8717(m)
	a = m.M
	if uV != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	uW = m.G1
	uX = m.G38
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, uW+37992, b+96)
	a = m.M
cF:
	hc = p
	hd = o
	he = df
	hf = bh
	hg = de
	hh = 706
	hi = c
	hj = dg
	goto aR
aG:
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	g = jv
	i = jw
	j = jx
	e = jy
	h = jz
	goto k
cG:
	jo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aY:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(rJ)+112))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bh != 0 {
		goto cH
	}
	eE = 0
	dc = rI + 18628
	dd = eE
	de = eE
	df = eE
	dg = eE
	goto e
aZ:
	g7 = 0
	g8 = 706
	goto ac
cj:
	C = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if C != 0 {
		goto cG
	}
	goto aZ
aE:
	*(*int32)(unsafe.Add(a, uint32(f7))) = jh + 1
	cq = ji
	cr = f7
	cs = jj
	ct = jk
	cu = jl
	goto aF
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jc {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jc + 1
cJ:
	eB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jd {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jd + 1
cK:
	eC = *(*int32)(unsafe.Add(a, uint32(t)+24))
	je = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < je {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = je + 1
cL:
	eD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jf {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jf + 1
cM:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741824 <= jg {
		cq = eA
		cr = f6
		cs = eB
		ct = eC
		cu = eD
		goto aF
	}
	jh = jg
	ji = eA
	f7 = f6
	jj = eB
	jk = eC
	jl = eD
	goto aE
aD:
	if cp < 6 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	rB = m.G1
	rC = m.G38
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_Format(m, rD, rB+88972, b+64)
	a = m.M
	goto aZ
ci:
	i8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if i8 == 5 {
		goto cI
	}
	cp = i8
	goto aD
cN:
	f5 = 0
	i9 = 706
	if cp < f5 {
		g7 = f5
		g8 = i9
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	ja = m.G1
	if cp == 1 {
		goto cO
	}
	jb = 18628
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ja + jb
	rF = m.G38
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, ja+37992, b+80)
	a = m.M
	g7 = f5
	g8 = i9
	goto ac
cO:
	jb = 89434
	goto cP
cH:
	rK = m.G1
	f8 = 0
	ai = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		jq = 0
		dc = rK + 89434
		dd = 1
		de = f8
		df = jq
		dg = jq
		goto e
	}
	rL = m.G1
	aq = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aq == 0 {
		dc = rL + 18628
		dd = 2
		de = f8
		df = ai
		dg = 0
		goto e
	}
	rM = m.G1
	bi = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bi == 0 {
		dc = rM + 18628
		dd = 3
		de = f8
		df = ai
		dg = aq
		goto e
	}
	rN = m.G1
	cv = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cv == 0 {
		dc = rN + 18628
		dd = 4
		de = bi
		df = ai
		dg = aq
		goto e
	}
	jr = 0
	rO = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	rP = Fn8715(m, rO, 5)
	a = m.M
	if !(jr <= rP) {
		ae = 0
		dh = p
		di = o
		dj = ai
		ax = bh
		dk = bi
		dl = 706
		dm = C
		dn = jr
		do = ae
		dp = ae
		dq = ae
		dr = ae
		ds = ae
		dt = ae
		du = ae
		dv = ae
		dw = ae
		dx = c
		dy = aq
		dz = cv
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < js {
		g = bh
		i = cv
		j = ai
		e = aq
		h = bi
		goto k
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jt
	if jt != 0 {
		g = bh
		i = cv
		j = ai
		e = aq
		h = bi
		goto k
	}
	ju = C
	jv = bh
	jw = cv
	jx = ai
	jy = aq
	jz = bi
	goto aG
co:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto cQ
	}
	rS = m.G15
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_GivenExceptionMatches(m, jC, rT)
	a = m.M
	if rU == 0 {
		g6 = ev
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	jD = Fn8562(m, f9)
	a = m.M
	if jD == 0 {
		g6 = ev
		goto aJ
	}
	af = jD
	goto aH
cp:
	ga = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < jE {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = jE + 1
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < jF {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = jF + 1
cS:
	jG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	cx = ga
	bj = gb
	jI = b + 160
	jJ = 4
	goto cq
cr:
	jO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rY = m.G21
	if jO == rY {
		goto cT
	}
	rZ = m.G20
	if jO != rZ {
		goto cU
	}
	jP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if jP != 5 {
		cy = jP
		goto a1
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jR {
		gc = jQ
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jR + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gc = r0
cV:
	eG = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jS {
		gd = gc
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jS + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gd = r1
cW:
	eH = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jT {
		ge = gd
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jT + 1
	r2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ge = r2
cX:
	eI = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jU {
		jV = ge
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jU + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jV = r3
cY:
	gf = *(*int32)(unsafe.Add(a, uint32(jV)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(gf)))
	if jW <= 1073741823 {
		j6 = jW
		j7 = eH
		j8 = eF
		j9 = eG
		ka = eI
		gi = gf
		goto a2
	}
	cz = eH
	cA = eF
	cB = eG
	cC = eI
	cD = gf
a3:
	kb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kb {
		d = cz
		bn = cA
		z = cB
		l = cC
		k = cD
		goto p
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kc
	if kc == 0 {
		kj = cz
		kk = u
		kl = cA
		km = cB
		kn = cC
		ko = cD
		goto a4
	}
	d = cz
	bn = cA
	z = cB
	l = cC
	k = cD
p:
	sj = m.G5
	if bn != sj {
		f = bn
		goto ad
	}
	kp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kp + 1
cZ:
	sk = m.G5
	kq = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < kq {
		f = g
		goto ad
	}
	sl = m.G5
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = kr
	if kr != 0 {
		f = g
		goto ad
	}
	sm = m.G5
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
	f = g
ad:
	ks = 0
	gk = 713
	kt = Fn8766(m, f, g)
	a = m.M
	if kt < ks {
		g3 = gk
		goto ae
	}
	if kt != 0 {
		goto a5
	}
	sn = m.G5
	so = m.G12
	sp = m.G11
	ku = base.B2i32(f == sp) | (base.B2i32(f == so) | base.B2i32(f == sn))
	if ku != 1 {
		goto c0
	}
	sq = m.G11
	kx = base.B2i32(f == sq)
c1:
	if kx == 0 {
		goto a6
	}
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[153])))
	bo = Fn8538(m, ss)
	a = m.M
	if bo == 0 {
		g3 = gk
		goto ae
	}
	ky = 0
	kz = m.Env.PySequence_Contains(m, bo, f)
	a = m.M
	if ky <= kz {
		goto c2
	}
	oj = bo
	ok = ky
	ol = 713
c3:
	oT = p
	oU = o
	oV = oj
	oW = ok
	oX = ol
	oY = c
	oZ = j
	o0 = e
	o1 = h
	o2 = l
	o3 = k
	o4 = z
	o5 = g
	o6 = i
	o7 = f
	o8 = d
	goto aN
af:
	oI = p
	oJ = o
	oK = u
	oL = g4
	oM = g5
	oN = c
	oO = j
	oP = e
	oQ = h
	oR = g
	oS = i
	goto aO
f:
	on = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < on {
		goto a7
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oo
	if oo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	uQ = Fn8717(m)
	a = m.M
	if uQ != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uR = m.G1
	uS = m.G38
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_Format(m, uT, uR+37992, b+48)
	a = m.M
c4:
	ah = 0
	dA = p
	dB = o
	dC = c9
	dD = ah
	dE = ah
	dF = bl
	dG = 708
	dH = 0
	dI = c
	dJ = c8
	dK = j
	dL = e
	dM = h
	dN = db
	dO = ah
	dP = ah
	dQ = ah
	dR = ah
	dS = ah
	dT = g
	dU = i
	dV = ah
	dW = ah
	goto o
a4:
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
	d = kj
	bn = kl
	z = km
	l = kn
	k = ko
	goto p
c5:
	kd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kd {
		goto a8
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ke
	if ke != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bl != 0 {
		goto c6
	}
	eN = 0
	c7 = sb + 18628
	c8 = eN
	c9 = eN
	da = eN
	db = eN
	goto f
a9:
	g4 = 0
	g5 = 708
	goto af
cU:
	D = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if D != 0 {
		goto c5
	}
	goto a9
a2:
	*(*int32)(unsafe.Add(a, uint32(gi))) = j6 + 1
	cz = j7
	cA = j8
	cB = j9
	cC = ka
	cD = gi
	goto a3
c7:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < j1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j1 + 1
c8:
	eK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j2 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = j2 + 1
c9:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = j3 + 1
da:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	j4 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < j4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = j4 + 1
db:
	gh = *(*int32)(unsafe.Add(a, uint32(u)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741824 <= j5 {
		cz = eL
		cA = eJ
		cB = eK
		cC = eM
		cD = gh
		goto a3
	}
	j6 = j5
	j7 = eL
	j8 = eJ
	j9 = eK
	ka = eM
	gi = gh
	goto a2
a1:
	if cy < 6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	r4 = m.G1
	r5 = m.G38
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_Format(m, r6, r4+88972, b+16)
	a = m.M
	goto a9
cT:
	jX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if jX == 5 {
		goto c7
	}
	cy = jX
	goto a1
dc:
	gg = 0
	jY = 708
	if cy < gg {
		g4 = gg
		g5 = jY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	jZ = m.G1
	if cy == 1 {
		goto dd
	}
	j0 = 18628
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jZ + j0
	r8 = m.G38
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_Format(m, r9, jZ+37992, b+32)
	a = m.M
	g4 = gg
	g5 = jY
	goto af
dd:
	j0 = 89434
	goto de
c6:
	sd = m.G1
	gj = 0
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aj == 0 {
		kf = 0
		c7 = sd + 89434
		c8 = kf
		c9 = gj
		da = 1
		db = kf
		goto f
	}
	se = m.G1
	ar = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ar == 0 {
		c7 = se + 18628
		c8 = 0
		c9 = gj
		da = 2
		db = aj
		goto f
	}
	sf = m.G1
	bm = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bm == 0 {
		c7 = sf + 18628
		c8 = ar
		c9 = gj
		da = 3
		db = aj
		goto f
	}
	sg = m.G1
	cE = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cE == 0 {
		c7 = sg + 18628
		c8 = ar
		c9 = bm
		da = 4
		db = aj
		goto f
	}
	kg = 0
	sh = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	si = Fn8715(m, sh, 5)
	a = m.M
	if !(kg <= si) {
		eO = 0
		dh = p
		di = o
		dj = bm
		ax = cE
		dk = bl
		dl = 708
		dm = D
		dn = kg
		do = eO
		dp = eO
		dq = eO
		dr = eO
		ds = i
		dt = h
		du = e
		dv = j
		dw = g
		dx = c
		dy = ar
		dz = aj
		goto d
	}
	kh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kh {
		d = ar
		bn = bl
		z = aj
		l = bm
		k = cE
		goto p
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ki
	if ki != 0 {
		d = ar
		bn = bl
		z = aj
		l = bm
		k = cE
		goto p
	}
	kj = ar
	kk = D
	kl = bl
	km = aj
	kn = bm
	ko = cE
	goto a4
b:
	om = 0
	K = bw
	L = d
	N = f
	O = bx
	P = g
	Q = by
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = om
	Y = z
	Z = om
	goto a
ae:
	bw = g3
	bx = 0
	by = ks
	goto b
ba:
	g2 = 0
	bW = od
	bX = b
	bY = oe
	bZ = f
	b0 = c
	b1 = of
	b2 = g
	b3 = g2
	b4 = p
	b5 = o
	b6 = i
	b7 = j
	b8 = e
	b9 = h
	ca = og
	cb = oh
	cc = g2
	cd = oi
	ce = g2
	goto D
bb:
	od = d
	oe = ob
	of = oc
	og = l
	oh = k
	oi = z
	goto ba
a6:
	if ku == 0 {
		goto df
	}
	sv = m.G11
	kN = base.B2i32(f == sv)
dg:
	if kN == 0 {
		goto bc
	}
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[154])))
	bp = Fn8538(m, sx)
	a = m.M
	if bp != 0 {
		goto dh
	}
	g3 = 715
	goto ae
a5:
	kC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kC {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kC + 1
di:
	st = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = m.G28
	if st == su {
		goto dj
	}
	as = c
	cH = 0
	eP = b + 164
	eQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	kH = Fn8545(m, as, eP, eQ)
	a = m.M
	Fn8517(m, cH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kI {
		goto bd
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kJ
	if kJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bd:
	kK = 0
	if kH != 0 {
		ob = kH
		oc = kK
		goto bb
	}
	bw = 714
	bx = kK
	by = 0
	goto b
c0:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c1
	}
	bw = gk
	bx = kv
	by = 0
	goto b
c2:
	kA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kA {
		goto be
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kB
	if kB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	if kz != 0 {
		goto a6
	}
	goto a5
dj:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = kD + 1
dk:
	kE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = kE + 1
dl:
	gl = 2
	gm = b + 160
	kF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kF {
		as = cF
		cH = cG
		eP = gm
		eQ = gl
		goto ag
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kG
	if kG != 0 {
		as = cF
		cH = cG
		eP = gm
		eQ = gl
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = cF
	cH = cG
	eP = gm
	eQ = gl
	goto ag
df:
	kL = 0
	kM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kL <= kM {
		kN = kM
		goto dg
	}
	bw = 715
	bx = kL
	by = 0
	goto b
bf:
	c6 = 0
	dh = p
	di = o
	dj = c6
	ax = c
	dk = c6
	dl = 717
	dm = c6
	dn = k
	do = l
	dp = d
	dq = z
	dr = f
	ds = i
	dt = h
	du = e
	dv = j
	dw = g
	dx = c
	dy = c6
	dz = c6
	goto d
q:
	sI = m.G11
	if d == sI {
		goto bg
	}
	sJ = m.G12
	if d == sJ {
		goto bg
	}
	sK = m.G5
	if d != sK {
		goto dm
	}
bg:
	sL = m.G11
	lj = base.B2i32(d == sL)
dn:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if lj != 0 {
		goto do
	}
	if 1073741823 < eT {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
dp:
	lk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lk {
		goto bh
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ll
	if ll != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	sM = m.G5
	if l != sM {
		al = l
		am = k
		goto r
	}
	lm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lm {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lm + 1
dq:
	sN = m.G5
	ln = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < ln {
		goto bi
	}
	sO = m.G5
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(sO))) = lo
	if lo != 0 {
		goto bi
	}
	sP = m.G5
	m.Env.X_Py_Dealloc(m, sP)
	a = m.M
bi:
	sQ = m.G5
	if k != sQ {
		al = h
		am = k
		goto r
	}
	lp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lp {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lp + 1
dr:
	sR = m.G5
	lq = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < lq {
		al = h
		am = i
		goto r
	}
	sS = m.G5
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = lr
	if lr != 0 {
		al = h
		am = i
		goto r
	}
	sT = m.G5
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
	al = h
	am = i
r:
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ls {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ls + 1
ds:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[155])))
	an = Fn8538(m, sV)
	a = m.M
	if an == 0 {
		goto bj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sX = m.G28
	if sW == sX {
		goto dt
	}
	cN = an
	lx = b + 160 | 4
	gv = 0
	ly = -2147483643
du:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gv
	cO = Fn8545(m, cN, lx, ly)
	a = m.M
	Fn8517(m, gv)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lz {
		goto bk
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lA
	if lA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bk:
	if cO == 0 {
		goto bj
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sZ = m.G28
	if sY == sZ {
		goto dv
	}
	au = c
	eU = -2147483647
	eV = b + 164
	cR = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	lF = Fn8545(m, au, eV, eU)
	a = m.M
	Fn8517(m, cR)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lG {
		goto bl
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lH
	if lH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bl:
	lI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lI {
		goto bm
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lJ
	if lJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	gy = 0
	if lF == gy {
		goto dw
	}
	od = e
	oe = lF
	of = gy
	og = al
	oh = am
	oi = q
	goto ba
bc:
	sy = m.G11
	if z == sy {
		goto bn
	}
	sz = m.G12
	if z == sz {
		goto bn
	}
	sA = m.G5
	if z != sA {
		goto dx
	}
bn:
	sB = m.G11
	kU = base.B2i32(z == sB)
dy:
	if kU == 0 {
		goto dz
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kV {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kV + 1
dA:
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[155])))
	ak = Fn8538(m, sD)
	a = m.M
	if ak == 0 {
		goto bf
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sF = m.G28
	if sE == sF {
		goto dB
	}
	cI = ak
	k0 = b + 160 | 4
	gq = 0
	k1 = -2147483643
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gq
	cJ = Fn8545(m, cI, k0, k1)
	a = m.M
	Fn8517(m, gq)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k2 {
		goto bo
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k3
	if k3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bo:
	if cJ == 0 {
		goto bf
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G28
	if sG == sH {
		goto dD
	}
	at = c
	eR = b + 164
	cM = 0
	eS = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cJ
	k8 = Fn8545(m, at, eR, eS)
	a = m.M
	Fn8517(m, cM)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k9 {
		goto bp
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = la
	if la != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bp:
	lb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lb {
		goto bq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lc
	if lc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	ld = 0
	if k8 != 0 {
		ob = k8
		oc = ld
		goto bb
	}
	bw = 717
	bx = ld
	by = 0
	goto b
dh:
	kO = 0
	kP = m.Env.PySequence_Contains(m, bp, f)
	a = m.M
	if !(kO <= kP) {
		oj = bp
		ok = kO
		ol = 715
		goto c3
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kQ {
		goto br
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kR
	if kR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	if kP == 1 {
		goto bc
	}
	q = z
	goto q
dx:
	kS = 0
	kT = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if kS <= kT {
		kU = kT
		goto dy
	}
	bw = 716
	bx = kS
	by = 0
	goto b
dz:
	le = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < le {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = le + 1
dE:
	lf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lf {
		q = j
		goto q
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lg
	if lg != 0 {
		q = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto q
dB:
	gn = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kW {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kW + 1
dF:
	kX = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kX {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = kX + 1
dG:
	kY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kY {
		goto bs
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kZ
	if kZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	cI = gn
	k0 = b + 160
	gq = gp
	k1 = 6
	goto dC
dD:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < k4 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = k4 + 1
dH:
	k5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = k5 + 1
dI:
	gr = 2
	gs = b + 160
	k6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k6 {
		at = cK
		eR = gs
		cM = cL
		eS = gr
		goto ai
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k7
	if k7 != 0 {
		at = cK
		eR = gs
		cM = cL
		eS = gr
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	at = cK
	eR = gs
	cM = cL
	eS = gr
	goto ai
bt:
	oa = 0
	bz = p
	bA = o
	bB = nZ
	bC = oa
	bD = n0
	bE = n1
	bF = n2
	bG = oa
	bH = c
	bI = n3
	bJ = j
	bK = e
	bL = h
	bM = n4
	bN = n5
	bO = n6
	bP = n7
	bQ = q
	bR = n8
	bS = g
	bT = i
	bU = f
	bV = n9
	goto n
bu:
	nZ = nP
	n0 = 0
	n1 = nQ
	n2 = nR
	n3 = nS
	n4 = nT
	n5 = nU
	n6 = nV
	n7 = nW
	n8 = nX
	n9 = nY
	goto bt
bj:
	c5 = 0
	nP = c5
	nQ = c5
	nR = 727
	nS = c
	nT = c5
	nU = al
	nV = am
	nW = c5
	nX = c5
	nY = e
	goto bu
bv:
	g1 = 0
	K = nN
	L = d
	N = f
	O = nO
	P = g
	Q = g1
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = g1
	Y = q
	Z = g1
	goto a
dm:
	lh = 0
	li = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if lh <= li {
		lj = li
		goto dn
	}
	nN = 721
	nO = lh
	goto bv
do:
	if 1073741823 < eT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	lK = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s0
	gA = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[157])))
	r = m.Env.PyObject_VectorcallMethod(m, s1, b+160, int32(-2147483646), gA)
	a = m.M
	Fn8517(m, e)
	a = m.M
	if r != 0 {
		goto dK
	}
	nN = 730
	nO = gA
	goto bv
dt:
	gt = *(*int32)(unsafe.Add(a, uint32(an)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < lt {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = lt + 1
dL:
	lu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < lu {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = lu + 1
dM:
	lv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bw:
	cN = gt
	lx = b + 160
	gv = gu
	ly = 6
	goto du
dv:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lB {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lB + 1
dN:
	lC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lC {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lC + 1
dO:
	gw = 2
	gx = b + 160
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lD {
		au = cP
		eU = gw
		eV = gx
		cR = cQ
		goto ah
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lE
	if lE != 0 {
		au = cP
		eU = gw
		eV = gx
		cR = cQ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = cP
	eU = gw
	eV = gx
	cR = cQ
	goto ah
dw:
	gz = 0
	K = 727
	L = e
	N = f
	O = gy
	P = g
	Q = gz
	R = i
	S = j
	T = e
	U = h
	V = al
	W = am
	X = gz
	Y = q
	Z = gz
	goto a
dK:
	bq = Fn8709(m, r, -1, 1)
	a = m.M
	if bq != 0 {
		goto dP
	}
	e6 = 731
	e7 = gA
aj:
	nM = 0
	K = e6
	L = d
	N = f
	O = e7
	P = g
	Q = nM
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = nM
	Y = q
	Z = r
	goto a
dP:
	lL = 0
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[158])))
	lM = Fn8767(m, bq, s3)
	a = m.M
	if lL <= lM {
		goto dQ
	}
	gY = bq
	gZ = lL
	g0 = 731
bx:
	o9 = p
	pa = o
	pb = gY
	pc = gZ
	pd = g0
	pe = c
	pf = j
	pg = e
	ph = h
	pi = l
	pj = k
	pk = q
	pl = r
	pm = g
	pn = i
	po = f
	pp = d
	goto aM
dQ:
	lN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lN {
		goto by
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lO
	if lO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	if lM == 0 {
		goto dR
	}
	lP = 0
	s4 = Fn8768(m, r)
	a = m.M
	if !(lP <= s4) {
		e6 = 734
		e7 = lP
		goto aj
	}
dR:
	lQ = 737
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if lR != 0 {
		goto dS
	}
	e3 = lQ
	e4 = gB
	e5 = 0
ak:
	uL = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uL
	uM = m.G1
	uN = m.G13
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+52105, b)
	a = m.M
	nJ = e3
	nK = 0
	nL = e5
dT:
	K = nJ
	L = d
	N = f
	O = nK
	P = g
	Q = 0
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = nL
	Y = q
	Z = r
	goto a
dS:
	lS = 0
	lT = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if lT == lS {
		e3 = lQ
		e4 = gB
		e5 = lS
		goto ak
	}
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[159])))
	A = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, d, s6)
	a = m.M
	if A == 0 {
		e6 = 737
		e7 = 0
		goto aj
	}
	s7 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[156])))
	if A != lU {
		goto dU
	}
	eW = 1
al:
	l6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < l6 {
		goto bz
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = l7
	if l7 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if eW == 0 {
		goto dV
	}
	if 1073741823 < eX {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eX + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	l8 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tl
	l9 = 0
	tm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[157])))
	ma = m.Env.PyObject_VectorcallMethod(m, tm, b+160, int32(-2147483646), l9)
	a = m.M
	Fn8517(m, d)
	a = m.M
	if ma != 0 {
		s = ma
		goto s
	}
	e6 = 738
	e7 = l9
	goto aj
dU:
	s8 = m.G5
	if A == s8 {
		eW = 0
		goto al
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ta = m.G10
	if s9 != ta {
		goto dX
	}
	tb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if tb != 1 {
		goto dY
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gC = cS & 32
	lV = int32(uint32(cS)>>2) & 7
	if lV == 1 {
		goto dZ
	}
	if lV != 2 {
		goto d0
	}
	if gC == 0 {
		goto d1
	}
	if cS&64 != 0 {
		goto d2
	}
	lW = 28
d3:
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(A+lW))))
	cT = tc
t:
	if cT == 47 {
		l3 = 2
		goto d4
	}
dY:
	l3 = 3
d4:
	eW = base.B2i32(2 == l3)
	goto al
dX:
	l4 = 0
	tk = m.Env.PyObject_RichCompare(m, A, lU, int32(2))
	a = m.M
	l5 = Fn8699(m, tk)
	a = m.M
	if l4 <= l5 {
		eW = l5
		goto al
	}
	gY = A
	gZ = l4
	g0 = 737
	goto bx
d0:
	if gC == 0 {
		goto d5
	}
	if cS&64 != 0 {
		goto d6
	}
	lY = 28
d7:
	lZ = A + lY
d8:
	tj = *(*int32)(unsafe.Add(a, uint32(lZ)))
	cT = tj
	goto t
d1:
	tg = *(*int32)(unsafe.Add(a, uint32(A)+28))
	th = int32(*(*uint16)(unsafe.Add(a, uint32(tg))))
	cT = th
	goto t
dZ:
	if gC == 0 {
		goto d9
	}
	if cS&64 != 0 {
		goto ea
	}
	lX = 28
eb:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(A+lX))))
	cT = td
	goto t
d2:
	lW = 20
	goto d3
d9:
	te = *(*int32)(unsafe.Add(a, uint32(A)+28))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te))))
	cT = tf
	goto t
ea:
	lX = 20
	goto eb
d5:
	ti = *(*int32)(unsafe.Add(a, uint32(A)+28))
	lZ = ti
	goto d8
d6:
	lY = 20
	goto d7
s:
	gE = 0
	w = m.Env.PyList_New(m, gE)
	a = m.M
	if w != 0 {
		goto ec
	}
	K = 745
	L = d
	N = f
	O = gE
	P = g
	Q = 0
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = s
	Y = q
	Z = r
	goto a
dV:
	if 1073741823 < eX {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eX + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	mb = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tn
	mc = 0
	to = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[157])))
	br = m.Env.PyObject_VectorcallMethod(m, to, b+160, int32(-2147483646), mc)
	a = m.M
	Fn8517(m, d)
	a = m.M
	if br == 0 {
		md = 0
		K = 740
		L = d
		N = f
		O = md
		P = g
		Q = mc
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = md
		Y = q
		Z = r
		goto a
	}
	J = Fn8716(m, r, br)
	a = m.M
	if J == 0 {
		gY = br
		gZ = 0
		g0 = 740
		goto bx
	}
	me = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < me {
		goto bA
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mf
	if mf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bA:
	mg = 743
	gD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(gD)+56))
	if mh == 0 {
		e3 = mg
		e4 = gD
		e5 = J
		goto ak
	}
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if mi == 0 {
		e3 = mg
		e4 = gD
		e5 = J
		goto ak
	}
	mj = 743
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[160])))
	cU = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, J, tq)
	a = m.M
	if cU == 0 {
		mk = 0
		K = mj
		L = d
		N = f
		O = mk
		P = g
		Q = mk
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = J
		Y = q
		Z = r
		goto a
	}
	tr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tr
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ml
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bs = Fn8545(m, tt, b+164, -2147483646)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mm {
		goto bB
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mn
	if mn != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bB:
	if bs == 0 {
		nJ = mj
		nK = ml
		nL = J
		goto dT
	}
	mo = 0
	tu = Fn8769(m, J, bs)
	a = m.M
	if !(mo <= tu) {
		mp = 0
		nP = mp
		nQ = mo
		nR = 743
		nS = bs
		nT = mp
		nU = l
		nV = k
		nW = J
		nX = r
		nY = d
		goto bu
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mq {
		s = J
		goto s
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mr
	if mr != 0 {
		s = J
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	s = J
	goto s
ec:
	ms = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tv = m.G20
	if ms == tv {
		goto ee
	}
	tw = m.G21
	if ms != tw {
		goto ef
	}
ee:
	mt = 0
	mu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mu {
		gG = mt
		eZ = mt
		G = s
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = mu + 1
	mv = 0
	gG = mv
	eZ = mv
	G = s
bC:
	aa = gG
	E = 0
g:
	if eZ != 0 {
		goto eg
	}
	ty = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tz = m.G20
	if ty != tz {
		goto eh
	}
	tA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tA <= aa {
		goto u
	}
	tB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(tB+aa<<2)))
	mx = *(*int32)(unsafe.Add(a, uint32(gH)))
	if mx < 1073741824 {
		mz = mx
		gJ = gH
		goto bD
	}
	gK = gH
bE:
	bt = aa + 1
	x = gK
ei:
	Fn8517(m, E)
	a = m.M
	nm = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[162])))
	nn = Fn8758(m, x, uf)
	a = m.M
	if nm <= nn {
		goto ej
	}
	gX = 748
bF:
	nF = nm
	nG = gX
	nH = 0
ek:
	nI = 0
	bz = p
	bA = o
	bB = nI
	bC = x
	bD = w
	bE = nF
	bF = nG
	bG = nI
	bH = c
	bI = G
	bJ = j
	bK = e
	bL = h
	bM = nH
	bN = l
	bO = k
	bP = s
	bQ = q
	bR = r
	bS = g
	bT = i
	bU = f
	bV = d
	goto n
ef:
	eY = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if eY == 0 {
		K = 747
		L = d
		N = f
		O = gE
		P = g
		Q = w
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = s
		Y = q
		Z = r
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(tx)+112))
	if mw != 0 {
		gG = -1
		eZ = mw
		G = eY
		goto bC
	}
	gF = 0
	nZ = gF
	n0 = w
	n1 = gF
	n2 = 747
	n3 = eY
	n4 = gF
	n5 = l
	n6 = k
	n7 = s
	n8 = r
	n9 = d
	goto bt
el:
	gX = 758
	goto bF
bG:
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mX {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mX + 1
em:
	gO = 765
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[155])))
	ab = Fn8538(m, t0)
	a = m.M
	if ab != 0 {
		goto en
	}
	mY = 0
eo:
	dZ = p
	d0 = o
	d1 = c
	d2 = E
	d3 = w
	d4 = mY
	d5 = gO
	d6 = 0
	d7 = c
	d8 = j
	d9 = e
	ea = h
	eb = l
	ec = k
	ed = s
	ee = q
	ef = r
	eg = g
	eh = i
	ei = f
	ej = d
	goto Z
v:
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[158])))
	tY = Fn8770(m, w, tX)
	a = m.M
	if tY != -1 {
		goto bG
	}
	fr = d
	fs = f
	ft = c
	fu = E
	fv = g
	fw = w
	fx = p
	fy = o
	hM = 763
	fz = i
	fA = j
	fB = e
	fC = h
	fD = l
	fE = k
	fF = s
	fG = q
	fH = r
	goto T
bH:
	mV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mV {
		goto v
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mW
	if mW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto v
ep:
	mT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mT {
		goto bI
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mU
	if mU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bI:
	if mP != 0 {
		goto v
	}
	goto bG
bJ:
	gN = 0
	bz = p
	bA = o
	bB = gN
	bC = E
	bD = w
	bE = mQ
	bF = mR
	bG = gN
	bH = c
	bI = mS
	bJ = j
	bK = e
	bL = h
	bM = gN
	bN = l
	bO = k
	bP = s
	bQ = q
	bR = r
	bS = g
	bT = i
	bU = f
	bV = d
	goto n
u:
	mC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mC {
		goto bK
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mD
	if mD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bK:
	v = Fn8709(m, s, -1, 1)
	a = m.M
	if v != 0 {
		goto eq
	}
	fr = d
	fs = f
	ft = c
	fu = E
	fv = g
	fw = w
	fx = p
	fy = o
	hM = 760
	fz = i
	fA = j
	fB = e
	fC = h
	fD = l
	fE = k
	fF = s
	fG = q
	fH = r
	goto T
eg:
	mA = m.T0[eZ].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if mA != 0 {
		bt = aa
		x = mA
		goto ei
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto u
	}
	tD = m.G37
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn8577(m, mB, tE)
	a = m.M
	if tF != 0 {
		goto er
	}
	mQ = 0
	mR = 747
	mS = G
	goto bJ
bD:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mz + 1
	gK = gJ
	goto bE
eh:
	tC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tC <= aa {
		goto u
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G+16+aa<<2)))
	my = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < my {
		gK = gI
		goto bE
	}
	mz = my
	gJ = gI
	goto bD
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
eq:
	tG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[163])))
	if v == mE {
		goto bH
	}
	tH = m.G5
	if v == tH {
		goto es
	}
	tI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tJ = m.G10
	if tI != tJ {
		goto et
	}
	tK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if tK != 1 {
		goto eu
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gL = cV & 32
	mF = int32(uint32(cV)>>2) & 7
	if mF == 1 {
		goto ev
	}
	if mF != 2 {
		goto ew
	}
	if gL == 0 {
		goto ex
	}
	if cV&64 != 0 {
		goto ey
	}
	mG = 28
ez:
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(v+mG))))
	cW = tL
w:
	if cW == 46 {
		mK = 2
		goto eA
	}
eu:
	mK = 3
eA:
	mN = base.B2i32(2 == mK)
eB:
	if mN != 0 {
		goto bH
	}
es:
	mO = 0
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[162])))
	mP = Fn8758(m, v, tV)
	a = m.M
	if mO <= mP {
		goto ep
	}
	mQ = mO
	mR = 760
	mS = v
	goto bJ
et:
	mL = 0
	tT = m.Env.PyObject_RichCompare(m, v, mE, int32(2))
	a = m.M
	mM = Fn8699(m, tT)
	a = m.M
	if mL <= mM {
		mN = mM
		goto eB
	}
	gM = 0
	dA = p
	dB = o
	dC = gM
	dD = E
	dE = w
	dF = gM
	dG = 760
	dH = mL
	dI = c
	dJ = v
	dK = j
	dL = e
	dM = h
	dN = gM
	dO = l
	dP = k
	dQ = s
	dR = q
	dS = r
	dT = g
	dU = i
	dV = f
	dW = d
	goto o
ew:
	if gL == 0 {
		goto eC
	}
	if cV&64 != 0 {
		goto eD
	}
	mI = 28
eE:
	mJ = v + mI
eF:
	tS = *(*int32)(unsafe.Add(a, uint32(mJ)))
	cW = tS
	goto w
ex:
	tP = *(*int32)(unsafe.Add(a, uint32(v)+28))
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(tP))))
	cW = tQ
	goto w
ev:
	if gL == 0 {
		goto eG
	}
	if cV&64 != 0 {
		goto eH
	}
	mH = 28
eI:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(v+mH))))
	cW = tM
	goto w
ey:
	mG = 20
	goto ez
eG:
	tN = *(*int32)(unsafe.Add(a, uint32(v)+28))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(tN))))
	cW = tO
	goto w
eH:
	mH = 20
	goto eI
eC:
	tR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	mJ = tR
	goto eF
eD:
	mI = 20
	goto eE
eJ:
	t3 = m.G11
	if B == t3 {
		goto bL
	}
	t4 = m.G12
	if B == t4 {
		goto bL
	}
	t5 = m.G5
	if B != t5 {
		goto eK
	}
bL:
	t6 = m.G11
	m0 = base.B2i32(B == t6)
eL:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if m0 != 0 {
		goto eM
	}
	if 1073741823 < av {
		goto bM
	}
	m1 = av + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m1
	if m1 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	t7 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[156])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m2 {
		ag = gP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m2 + 1
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[156])))
	ag = t9
h:
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ub = m.G28
	if ua == ub {
		goto eN
	}
	m7 = -2147483643
	gS = 0
	cX = ab
	m8 = b + 160 | 4
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ag
	cY = Fn8545(m, cX, m8, m7)
	a = m.M
	Fn8517(m, gS)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m9 {
		goto bN
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = na
	if na != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bN:
	nb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nb {
		goto bO
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nc
	if nc != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bO:
	if cY != 0 {
		goto eP
	}
	pq = p
	pr = o
	ps = c
	pt = E
	pu = w
	pv = 0
	pw = gO
	px = c
	py = j
	pz = e
	pA = h
	pB = l
	pC = k
	pD = s
	pE = q
	pF = r
	pG = g
	pH = i
	pI = f
	pJ = d
	goto aL
en:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[156])))
	B = m.Env.PyUnicode_Join(m, t2, w)
	a = m.M
	if B != 0 {
		goto eJ
	}
	mY = ab
	goto eo
eK:
	mZ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= mZ {
		m0 = mZ
		goto eL
	}
	dZ = p
	d0 = o
	d1 = c
	d2 = E
	d3 = w
	d4 = ab
	d5 = gO
	d6 = B
	d7 = c
	d8 = j
	d9 = e
	ea = h
	eb = l
	ec = k
	ed = s
	ee = q
	ef = r
	eg = g
	eh = i
	ei = f
	ej = d
	goto Z
eM:
	if 1073741823 < av {
		ag = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	if av == 1073741823 {
		ag = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		ag = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = B
	goto h
eN:
	gQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < m3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = m3 + 1
eQ:
	m4 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m4 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m4 + 1
eR:
	m5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < m5 {
		goto bP
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = m6
	if m6 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bP:
	m7 = 6
	gS = gR
	cX = gQ
	m8 = b + 160
	goto eO
eP:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ud = m.G28
	if uc == ud {
		goto eS
	}
	aw = c
	e0 = -2147483647
	c1 = 0
	e1 = b + 164
am:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	nh = Fn8545(m, aw, e1, e0)
	a = m.M
	Fn8517(m, c1)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ni {
		goto bQ
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nj
	if nj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bQ:
	nk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nk {
		goto bR
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nl
	if nl != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bR:
	if nh != 0 {
		bW = d
		bX = b
		bY = nh
		bZ = f
		b0 = c
		b1 = E
		b2 = g
		b3 = w
		b4 = p
		b5 = o
		b6 = i
		b7 = j
		b8 = e
		b9 = h
		ca = l
		cb = k
		cc = s
		cd = q
		ce = r
		goto D
	}
	K = 765
	L = d
	N = f
	O = E
	P = g
	Q = w
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = s
	Y = q
	Z = r
	goto a
eS:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nd {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = nd + 1
eT:
	ne = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ne {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ne + 1
eU:
	gT = 2
	gU = b + 160
	nf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nf {
		aw = cZ
		e0 = gT
		c1 = c0
		e1 = gU
		goto am
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ng
	if ng != 0 {
		aw = cZ
		e0 = gT
		c1 = c0
		e1 = gU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aw = cZ
	e0 = gT
	c1 = c0
	e1 = gU
	goto am
ej:
	if nn == 0 {
		goto eV
	}
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8703(m, bu, b+204, b+200, b+196)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if no <= ug>>1 {
		goto eW
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = np
	uh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(uh+np<<2)))
	c2 = ui
eX:
	if c2 != 0 {
		goto eY
	}
	bv = 0
	Fn8517(m, bv)
	a = m.M
	Fn8517(m, bv)
	a = m.M
	Fn8517(m, bv)
	a = m.M
	Fn8517(m, bv)
	a = m.M
	Fn8517(m, bv)
	a = m.M
	uk = m.G24
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = Fn8704(m, bu, ul)
	a = m.M
	if um == bv {
		goto eZ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = nq
	if e2 == nq {
		goto an
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nr {
		goto an
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ns
	if ns != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
an:
	un = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	up = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8705(m, bu, un, uo, up)
	a = m.M
	aa = bt
	E = x
	goto g
eV:
	uw = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[163])))
	if x == nv {
		aa = bt
		E = x
		goto g
	}
	ux = m.G5
	if x == ux {
		goto e0
	}
	uy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	uz = m.G10
	if uy != uz {
		goto e1
	}
	uA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uA != 1 {
		goto e2
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gW = c3 & 32
	nw = int32(uint32(c3)>>2) & 7
	if nw == 1 {
		goto e3
	}
	if nw != 2 {
		goto e4
	}
	if gW == 0 {
		goto e5
	}
	if c3&64 != 0 {
		goto e6
	}
	nx = 28
e7:
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(x+nx))))
	c4 = uB
x:
	if c4 == 46 {
		nB = 2
		goto e8
	}
e2:
	nB = 3
e8:
	nE = base.B2i32(2 == nB)
e9:
	if nE != 0 {
		aa = bt
		E = x
		goto g
	}
e0:
	uK = Fn8770(m, w, x)
	a = m.M
	if uK != -1 {
		aa = bt
		E = x
		goto g
	}
	goto el
eZ:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	uv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8705(m, bu, ut, uu, uv)
	a = m.M
	gX = 750
	goto bF
eY:
	nt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nt {
		goto bS
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nu
	if nu != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bS:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8517(m, uq)
	a = m.M
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gV
	ur = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8517(m, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gV
	us = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8517(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gV
	aa = bt
	E = x
	goto g
eW:
	uj = Fn8778(m, w)
	a = m.M
	c2 = uj
	goto eX
e1:
	nC = 0
	uJ = m.Env.PyObject_RichCompare(m, x, nv, int32(2))
	a = m.M
	nD = Fn8699(m, uJ)
	a = m.M
	if nC <= nD {
		nE = nD
		goto e9
	}
	nF = 0
	nG = 755
	nH = nC
	goto ek
e4:
	if gW == 0 {
		goto fa
	}
	if c3&64 != 0 {
		goto fb
	}
	nz = 28
fc:
	nA = x + nz
fd:
	uI = *(*int32)(unsafe.Add(a, uint32(nA)))
	c4 = uI
	goto x
e5:
	uF = *(*int32)(unsafe.Add(a, uint32(x)+28))
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(uF))))
	c4 = uG
	goto x
e3:
	if gW == 0 {
		goto fe
	}
	if c3&64 != 0 {
		goto ff
	}
	ny = 28
fg:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(x+ny))))
	c4 = uC
	goto x
e6:
	nx = 20
	goto e7
fe:
	uD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(uD))))
	c4 = uE
	goto x
ff:
	ny = 20
	goto fg
fa:
	uH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nA = uH
	goto fd
fb:
	nz = 20
	goto fc
cs:
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pL
	e8 = 0
	if pL != 0 {
		e9 = dZ
		fa = d0
		aU = e8
		fb = d2
		fc = d3
		aV = d4
		fd = d5
		aW = e8
		aX = d6
		fe = d7
		ff = d8
		fg = d9
		fh = ea
		fi = eb
		fj = ec
		fk = ed
		fl = ee
		fm = ef
		fn = eg
		fo = eh
		fp = ei
		fq = ej
		goto l
	}
	pM = dZ
	pN = d0
	pO = d1
	pP = d2
	pQ = d3
	pR = d4
	pS = d5
	pT = e8
	pU = d6
	pV = d7
	pW = d8
	pX = d9
	pY = ea
	pZ = e8
	p0 = eb
	p1 = ec
	p2 = ed
	p3 = ee
	p4 = ef
	p5 = eg
	p6 = eh
	p7 = ei
	p8 = ej
	goto aK
}
func Fn9707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q7, e, h7, q8, h8, q9, h9, ra, rb, E, fg, z, ia, ib, ic, rc int32
	var rd, id, fh, re, ie, ig, rf, rg, rh, ri, rj, rk, rl, rm, ih, ii int32
	var rn, H, ij, ik, il, ro, rp, ap, im, in, fi, fj, bz, rq, rr, bA int32
	var io, ip, fk, aW, iq, ir, is, it, iu, iv, bB, iw, ix, iy, bC, iz int32
	var c, b6, iA, iB, iC, iD, iE, iF, iG, iH, iI, O, iJ, iK, iL, iM int32
	var iN, bD, rs, rt, aq, iO, iP, iQ, bE, b7, ru, rv, bF, iR, iS, iT int32
	var ar, x, iU, iV, iW, iX, fl, fm, t, em, en, eo, ep, aX, rw, rx int32
	var ry, iY, fn, iZ, i0, i1, i2, rz, rA, rB, rC, rD, rE, i3, fo, i4 int32
	var rF, b8, i5, i6, i7, i8, i9, as, rG, eq, fp, ja, at, jb, f, jc int32
	var jd, je, jf, rH, jg, rI, jh, rJ, rK, aY, ji, rL, fq, rM, b9, jj int32
	var jk, rN, rO, rP, jl, aZ, P, bG, jm, jn, jo, jp, rQ, rR, rS, rT int32
	var jq, jr, ca, js, jt, ju, rU, cb, jv, rV, a0, jw, rW, cc, jx, rX int32
	var jy, rY, jz, rZ, r0, cd, jA, r1, jB, r2, jC, r3, r4, er, jD, jE int32
	var r5, jF, r6, jG, r7, r8, fr, r9, sa, n, o, g, sb, jH, sc, jI int32
	var sd, se, p, jJ, jK, sf, fs, jL, sg, sh, q, si, jM, sj, ft, sk int32
	var ce, jN, jO, sl, sm, sn, so, sp, jP, a1, sq, u, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, es, jZ, j0, sr, ss, st, su, j1, j2, sv, Y int32
	var j3, a2, j4, j5, sw, fu, sx, cf, j6, j7, sy, sz, sA, sB, sC, j8 int32
	var j9, a3, sD, au, Q, ka, kb, cg, fv, a4, sE, kc, sF, kd, sG, h int32
	var sH, sI, sJ, sK, ke, kf, kg, sL, fw, kh, sM, sN, I, ki, sO, fx int32
	var sP, ch, kj, kk, sQ, sR, sS, kl, Z, sT, km, sU, kn, sV, sW, A int32
	var ko, kp, kq, sX, fy, sY, ci, kr, ks, sZ, s0, s1, kt, aa, s2, ku int32
	var s3, kv, s4, s5, ab, kw, kx, ky, s6, s7, fz, fA, kz, kA, kB, kC int32
	var kD, cj, bH, kE, B, kF, kG, kH, kI, kJ, s8, s9, kK, fB, ta, kL int32
	var kM, tb, tc, td, te, tf, tg, th, ti, kN, kO, tj, R, kP, kQ, kR int32
	var av, kS, kT, tk, tl, fC, fD, kU, kV, kW, kX, bI, kY, ck, kZ, tm int32
	var tn, bJ, k0, k1, k2, k3, k4, k5, k6, fE, k7, k8, k9, la, to, fF int32
	var lb, tp, tq, fG, lc, ld, tr, fH, le, ts, tt, fI, lf, lg, lh, tu int32
	var fJ, tv, cl, li, lj, tw, tx, ty, lk, fK, ll, lm, l, b, i, j int32
	var k, tz, ln, tA, lo, tB, tC, aw, lp, tD, fL, tE, cm, lq, lr, tF int32
	var tG, tH, ls, a5, lt, lu, lv, lw, lx, ly, lz, lA, tI, fM, tJ, cn int32
	var lB, lC, tK, tL, tM, lD, J, lE, lF, lG, tN, lH, lI, fN, et, lJ int32
	var S, lK, lL, co, lM, lN, tO, lO, tP, lP, tQ, tR, ax, lQ, tS, fO int32
	var tT, cp, lR, lS, tU, tV, tW, lT, a6, lU, lV, fP, lW, lX, lY, lZ int32
	var l2, l3, tX, fQ, tY, cq, l4, l5, tZ, t0, t1, l6, K, l7, l8, cr int32
	var l9, t2, ma, mb, fR, eu, mc, T, md, me, cs, mf, mg, t3, mh, t4 int32
	var mi, t5, t6, ay, mj, t7, fS, t8, ct, mk, ml, t9, ua, ub, mm, a7 int32
	var mn, mo, mp, mq, mr, ms, mt, mu, uc, fT, ud, cu, mv, mw, ue, uf int32
	var ug, mx, L, my, mz, mA, uh, mB, mC, fU, ev, mD, U, mE, mF, cv int32
	var mG, mH, fV, d, ui, mI, uj, mJ, uk, ul, V, mK, mL, mM, mN, um int32
	var mO, mP, ew, fW, mQ, C, mR, mS, cw, un, mT, uo, mU, up, uq, mV int32
	var mW, mX, mY, ur, mZ, us, m0, ut, uu, W, m1, m2, m3, m4, m5, uv int32
	var m6, m7, ex, fX, m8, D, m9, na, cx, uw, nb, ux, nc, uy, uz, nd int32
	var ne, nf, ng, nh, ey, uA, uB, r, ni, nj, nk, nl, uC, uD, nm, nn int32
	var ez, no, uE, np, fY, nq, nr, cy, uF, uG, uH, uI, fZ, ns, nt, nu int32
	var uJ, uK, uL, eA, nv, f0, nw, nx, ny, f1, cz, cA, nz, nA, F, nB int32
	var nC, uM, f2, a8, cB, nD, uN, uO, nE, nF, nG, nH, nI, nJ, s, v int32
	var nK, uP, f3, uQ, cC, nL, nM, uR, uS, uT, nN, ac, uU, nO, uV, nP int32
	var uW, uX, w, nQ, a9, nR, nS, nT, uY, f4, uZ, cD, nU, nV, u0, u1 int32
	var u2, nW, G, nX, u3, f5, u4, cE, nY, nZ, u5, u6, u7, n0, N, u8 int32
	var n1, u9, n2, va, vb, X, n3, vc, n4, vd, n5, ve, vf, ad, eB, vg int32
	var n6, vh, n7, vi, vj, az, f6, n8, n9, bK, oa, cF, vk, vl, f7, f8 int32
	var ob, oc, od, oe, of, cG, bL, og, cH, oh, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, bM, oA, eC, oB int32
	var oC, oD, f9, ga, oE, oF, oG, vm, oH, oI, vn, vo, vp, cI, cJ, cK int32
	var oJ, oK, oL, oM, oN, oO, cL, oP, oQ, cM, cN, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, eD, eE, eF, eG, eH, eI, o1, gb, gc, gd, ge int32
	var gf, gg, gh, gi, cO, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg int32
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, gw, gx, gy, gz int32
	var gA, gB, gC, pt, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, cP, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, pE, pF, pG, cQ, pH, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var y, ba, pI, pJ, pK, pL, pM, pN, pO, pP, aA, pQ, pR, pS, pT, pU int32
	var pV, pW, pX, pY, pZ, p0, aB, p1, p2, p3, p4, p5, p6, p7, p8, p9 int32
	var qa, qb, qc, qd, qe, qf, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, bb, bc, ae, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, qg int32
	var qh, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, qi, qj, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, qk, ql, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, dq, dr, hJ, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, qm, qn, ds, dt, du, dv, dw int32
	var bv, bw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, qo, qp, qq int32
	var qr, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, qs, qt, e2, e3, e4, e5, e6, bx, by, e7, e8, e9, fa, fb, fc int32
	var fd, fe, qu, qv, qw, qx, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, af, ag, ah, ai, aj, ak, al, am, an, ao, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, qy, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, qz, eb, ff, qA, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0 int32
	var vq, vr, q1, q2, vs, vt, q3, h6, q4, vu, vv, q5, q6 int64
	var vw, vx float64
	_, _, _ = uI, uL, vp
	q7 = m.G0
	e = q7 - 112
	m.G0 = e
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h7 + 1
b9:
	q8 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[164])))
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if h9 == 0 {
		goto ca
	}
	ra = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, l0, h8)
	a = m.M
	E = ra
cb:
	if E != 0 {
		goto cc
	}
	ia = 525
	ib = 0
cd:
	hK = ia
	hL = ib
	hM = 0
ad:
	hN = 0
	hO = hK
	hP = hL
	hQ = hM
	hR = hN
	hS = hN
	hT = hN
ae:
	hU = 0
	af = l1
	ag = hO
	ah = hP
	ai = hQ
	aj = hU
	ak = hU
	al = hU
	am = hR
	an = hS
	ao = hT
a:
	hV = af
	hW = ag
	hX = ah
	hY = ai
	hZ = 0
	h0 = aj
	h1 = ak
	h2 = al
	h3 = am
	h4 = an
	h5 = ao
af:
	qy = 0
	dY = qy
	dZ = hV
	d0 = hW
	d1 = hX
	d2 = hY
	d3 = hZ
	d4 = h0
	d5 = h1
	d6 = h2
	d7 = h3
	d8 = h4
	d9 = h5
	ea = qy
h:
	qz = m.G1
	Fn9467(m, qz+28421, d0, qz+2593)
	a = m.M
	eb = dY
	ff = dZ
	qA = 0
	ec = d1
	ed = d2
	ee = d3
	ef = d4
	eg = d5
	eh = d6
	ei = d7
	ej = d8
	ek = d9
	el = ea
ce:
	if E == 0 {
		goto n
	}
	qB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qB {
		goto n
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qC
	if qC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if ec == 0 {
		goto o
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qD {
		goto o
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qE
	if qE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
o:
	if ed == 0 {
		goto p
	}
	qF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qF {
		goto p
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qG
	if qG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
p:
	if ek == 0 {
		goto q
	}
	qH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qH {
		goto q
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qI
	if qI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
q:
	if ej == 0 {
		goto r
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qJ {
		goto r
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qK
	if qK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
r:
	if ei == 0 {
		goto s
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qL {
		goto s
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qM
	if qM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
s:
	if eh == 0 {
		goto t
	}
	qN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qN {
		goto t
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qO
	if qO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
t:
	if eg == 0 {
		goto u
	}
	qP = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < qP {
		goto u
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = qQ
	if qQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
u:
	if ef == 0 {
		goto v
	}
	qR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qR {
		goto v
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qS
	if qS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	if ee == 0 {
		goto w
	}
	qT = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qT {
		goto w
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qU
	if qU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
w:
	if eb == 0 {
		goto x
	}
	qV = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qV {
		goto x
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qW
	if qW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
x:
	if el == 0 {
		goto y
	}
	qX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < qX {
		goto y
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = qY
	if qY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
y:
	qZ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < qZ {
		goto ag
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = q0
	if q0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
ag:
	m.G0 = e + 112
	return qA
ca:
	rb = m.Env.PyObject_GetAttr(m, l0, h8)
	a = m.M
	E = rb
	goto cb
cf:
	ic = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rc = m.G26
	rd = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[165])))
	if ic != rc {
		goto cg
	}
	fh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if fh&1 == 0 {
		goto ch
	}
	re = m.Env.PyLong_FromLong(m, int32(-1980))
	a = m.M
	H = re
e:
	if H != 0 {
		goto ci
	}
	ij = 0
	em = z
	en = 526
	eo = ij
	ep = ij
z:
	aX = 0
	gj = l1
	gk = em
	gl = en
	gm = eo
	gn = ep
	gp = aX
	gq = aX
	gr = aX
	gs = aX
	gt = aX
	gu = aX
	gv = aX
ah:
	o2 = gj
	o3 = gk
	o4 = gl
	o5 = gm
	o6 = gn
	o7 = gp
	o8 = 0
	o9 = gq
	pa = gr
	pb = gs
	pc = gt
	pd = gu
	pe = gv
cj:
	pf = o2
	pg = 0
	ph = o3
	pi = o4
	pj = o5
	pk = o6
	pl = o7
	pm = o8
	pn = o9
	po = pa
	pp = pb
	pq = pc
	pr = pd
	ps = pe
ck:
	p1 = pf
	p2 = pg
	p3 = ph
	p4 = pi
	p5 = pj
	p6 = pk
	p7 = 0
	p8 = pl
	p9 = pm
	qa = pn
	qb = po
	qc = pp
	qd = pq
	qe = pr
	qf = ps
cl:
	g5 = 0
	g6 = p1
	g7 = p2
	g8 = p3
	g9 = p4
	ha = p5
	hb = p6
	hc = p7
	hd = p8
	he = g5
	hf = g5
	hg = p9
	hh = qa
	hi = qb
	hj = qc
	hk = qd
	hl = qe
	hm = qf
	hn = g5
ai:
	ho = 0
	bb = g6
	bc = g7
	ae = g8
	bd = g9
	be = ha
	bf = hb
	bg = hc
	bh = ho
	bi = ho
	bj = ho
	bk = hd
	bl = he
	bm = hf
	bn = hg
	bo = hh
	bp = hi
	bq = hj
	br = hk
	bs = hl
	bt = hm
	bu = hn
d:
	qg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qg {
		goto aj
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qh
	if qh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	hp = bb
	hq = bc
	hr = bk
	hs = bd
	ht = be
	hu = bf
	hv = bg
	hw = bh
	hx = bi
	hy = bj
	hz = bu
	hA = bl
	hB = bm
	hC = bn
	hD = bo
	hE = bp
	hF = bq
	hG = br
	hH = bs
	hI = bt
cm:
	if hq == 0 {
		cR = hp
		cS = hr
		cT = hs
		cU = ht
		cV = hu
		cW = hv
		cX = hw
		cY = hx
		cZ = hy
		c0 = hz
		c1 = hA
		c2 = hB
		c3 = hC
		c4 = hD
		c5 = hE
		c6 = hF
		c7 = hG
		c8 = hH
		c9 = hI
		goto A
	}
	aC = hp
	aD = hq
	aE = hr
	aF = hs
	aG = ht
	aH = hu
	aI = hv
	aJ = hw
	aK = hx
	aL = hy
	aM = hz
	aN = hA
	aO = hB
	aP = hC
	aQ = hD
	aR = hE
	aS = hF
	aT = hG
	aU = hH
	aV = hI
f:
	qi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qi {
		cR = aC
		cS = aE
		cT = aF
		cU = aG
		cV = aH
		cW = aI
		cX = aJ
		cY = aK
		cZ = aL
		c0 = aM
		c1 = aN
		c2 = aO
		c3 = aP
		c4 = aQ
		c5 = aR
		c6 = aS
		c7 = aT
		c8 = aU
		c9 = aV
		goto A
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qj
	if qj != 0 {
		cR = aC
		cS = aE
		cT = aF
		cU = aG
		cV = aH
		cW = aI
		cX = aJ
		cY = aK
		cZ = aL
		c0 = aM
		c1 = aN
		c2 = aO
		c3 = aP
		c4 = aQ
		c5 = aR
		c6 = aS
		c7 = aT
		c8 = aU
		c9 = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cR = aC
	cS = aE
	cT = aF
	cU = aG
	cV = aH
	cW = aI
	cX = aJ
	cY = aK
	cZ = aL
	c0 = aM
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
	c8 = aU
	c9 = aV
A:
	if cW == 0 {
		da = cR
		db = cS
		dc = cT
		dd = cU
		de = cV
		df = cX
		dg = cY
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		goto B
	}
	eJ = cR
	eK = cS
	eL = cT
	eM = cU
	eN = cV
	eO = cW
	eP = cX
	eQ = cY
	eR = cZ
	eS = c0
	eT = c1
	eU = c2
	eV = c3
	eW = c4
	eX = c5
	eY = c6
	eZ = c7
	e0 = c8
	e1 = c9
cn:
	qk = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < qk {
		da = eJ
		db = eK
		dc = eL
		dd = eM
		de = eN
		df = eP
		dg = eQ
		dh = eR
		di = eS
		dj = eT
		dk = eU
		dl = eV
		dm = eW
		dn = eX
		do = eY
		dp = eZ
		dq = e0
		dr = e1
		goto B
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ql
	if ql != 0 {
		da = eJ
		db = eK
		dc = eL
		dd = eM
		de = eN
		df = eP
		dg = eQ
		dh = eR
		di = eS
		dj = eT
		dk = eU
		dl = eV
		dm = eW
		dn = eX
		do = eY
		dp = eZ
		dq = e0
		dr = e1
		goto B
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	da = eJ
	db = eK
	dc = eL
	dd = eM
	de = eN
	df = eP
	dg = eQ
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eW
	dn = eX
	do = eY
	dp = eZ
	dq = e0
	dr = e1
B:
	hJ = 0
	if df == hJ {
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		bv = dg
		bw = dh
		dx = di
		dy = dj
		dz = dk
		dA = dl
		dB = dm
		dC = dn
		dD = do
		dE = dp
		dF = dq
		dG = dr
		dH = hJ
		goto C
	}
	bN = da
	bO = db
	bP = dc
	bQ = dd
	bR = de
	bS = df
	bT = dg
	bU = dh
	bV = di
	bW = dj
	bX = dk
	bY = dl
	bZ = dm
	b0 = dn
	b1 = do
	b2 = dp
	b3 = dq
	b4 = dr
	b5 = hJ
D:
	qm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qm {
		ds = bN
		dt = bO
		du = bP
		dv = bQ
		dw = bR
		bv = bT
		bw = bU
		dx = bV
		dy = bW
		dz = bX
		dA = bY
		dB = bZ
		dC = b0
		dD = b1
		dE = b2
		dF = b3
		dG = b4
		dH = b5
		goto C
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qn
	if qn != 0 {
		ds = bN
		dt = bO
		du = bP
		dv = bQ
		dw = bR
		bv = bT
		bw = bU
		dx = bV
		dy = bW
		dz = bX
		dA = bY
		dB = bZ
		dC = b0
		dD = b1
		dE = b2
		dF = b3
		dG = b4
		dH = b5
		goto C
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	ds = bN
	dt = bO
	du = bP
	dv = bQ
	dw = bR
	bv = bT
	bw = bU
	dx = bV
	dy = bW
	dz = bX
	dA = bY
	dB = bZ
	dC = b0
	dD = b1
	dE = b2
	dF = b3
	dG = b4
	dH = b5
C:
	if bv == 0 {
		goto E
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qo {
		goto E
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qp
	if qp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
E:
	if bw == 0 {
		goto F
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qq {
		goto F
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qr
	if qr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	if dx == 0 {
		e2 = ds
		e3 = dt
		e4 = du
		e5 = dv
		e6 = dw
		bx = dy
		by = dz
		e7 = dA
		e8 = dB
		e9 = dC
		fa = dD
		fb = dE
		fc = dF
		fd = dG
		fe = dH
		goto G
	}
	dI = ds
	dJ = dt
	dK = du
	dL = dv
	dM = dw
	dN = dx
	dO = dy
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
ak:
	qs = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < qs {
		e2 = dI
		e3 = dJ
		e4 = dK
		e5 = dL
		e6 = dM
		bx = dO
		by = dP
		e7 = dQ
		e8 = dR
		e9 = dS
		fa = dT
		fb = dU
		fc = dV
		fd = dW
		fe = dX
		goto G
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = qt
	if qt != 0 {
		e2 = dI
		e3 = dJ
		e4 = dK
		e5 = dL
		e6 = dM
		bx = dO
		by = dP
		e7 = dQ
		e8 = dR
		e9 = dS
		fa = dT
		fb = dU
		fc = dV
		fd = dW
		fe = dX
		goto G
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	e2 = dI
	e3 = dJ
	e4 = dK
	e5 = dL
	e6 = dM
	bx = dO
	by = dP
	e7 = dQ
	e8 = dR
	e9 = dS
	fa = dT
	fb = dU
	fc = dV
	fd = dW
	fe = dX
G:
	if bx == 0 {
		goto H
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qu {
		goto H
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qv
	if qv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
H:
	if by == 0 {
		goto I
	}
	qw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qw {
		goto I
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qx
	if qx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	dY = e7
	dZ = e2
	d0 = e4
	d1 = e5
	d2 = e6
	d3 = e3
	d4 = e8
	d5 = e9
	d6 = fa
	d7 = fb
	d8 = fc
	d9 = fd
	ea = fe
	goto h
cc:
	fg = 0
	z = Fn9657(m, E, fg, fg)
	a = m.M
	if z != 0 {
		goto cf
	}
	ia = 526
	ib = fg
	goto cd
co:
	ih = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ie != 0 {
		goto cp
	}
	ii = ih
cq:
	rn = m.Env.PyLong_FromLong(m, ii+-1980)
	a = m.M
	H = rn
	goto e
cg:
	rk = m.G27
	if ic != rk {
		goto cr
	}
	vw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	rl = m.Env.PyFloat_FromDouble(m, base.F64_add(vw, float64(-1980)))
	a = m.M
	H = rl
	goto e
ch:
	ie = fh & 2
	ig = int32(uint32(fh) >> 3)
	if ig == 1 {
		goto co
	}
	if ig != 2 {
		goto cs
	}
	vq = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	vr = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	q1 = vq<<30 | vr
	if ie != 0 {
		goto ct
	}
	q2 = q1
cu:
	rf = m.Env.PyLong_FromLongLong(m, q2+-1980)
	a = m.M
	H = rf
	goto e
cs:
	rg = m.G26
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+48))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	rj = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, z, id)
	a = m.M
	H = rj
	goto e
ct:
	q2 = 0 - q1
	goto cu
cr:
	rm = m.Env.PyNumber_Subtract(m, z, id)
	a = m.M
	H = rm
	goto e
cp:
	ii = 0 - ih
	goto cq
al:
	aB = 0
	p1 = l1
	p2 = aB
	p3 = pV
	p4 = pW
	p5 = pX
	p6 = pY
	p7 = pZ
	p8 = aB
	p9 = aB
	qa = aB
	qb = aB
	qc = aB
	qd = aB
	qe = aB
	qf = p0
	goto cl
am:
	pU = 0
	pV = pQ
	pW = pR
	pX = pS
	pY = pU
	pZ = pT
	p0 = pU
	goto al
an:
	aA = 0
	aC = l1
	aD = aY
	aE = aA
	aF = pI
	aG = c
	aH = f
	aI = pJ
	aJ = pK
	aK = pL
	aL = pM
	aM = pN
	aN = pO
	aO = pP
	aP = aA
	aQ = aA
	aR = aA
	aS = aA
	aT = aA
	aU = aA
	aV = aA
	goto f
ao:
	ba = 0
	pI = 528
	pJ = ba
	pK = ba
	pL = ba
	pM = ba
	pN = ba
	pO = ba
	pP = ba
	goto an
ap:
	y = 0
	if gX == y {
		dY = y
		dZ = gW
		d0 = gY
		d1 = c
		d2 = f
		d3 = y
		d4 = gZ
		d5 = g0
		d6 = g1
		d7 = g2
		d8 = g3
		d9 = g4
		ea = y
		goto h
	}
	bb = gW
	bc = y
	ae = gX
	bd = gY
	be = c
	bf = f
	bg = y
	bh = y
	bi = y
	bj = y
	bk = y
	bl = y
	bm = y
	bn = y
	bo = gZ
	bp = g0
	bq = g1
	br = g2
	bs = g3
	bt = g4
	bu = y
	goto d
aq:
	af = pH
	ag = 542
	ah = c
	ai = f
	aj = jJ
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
ar:
	cQ = 0
	eJ = pu
	eK = pv
	eL = pw
	eM = c
	eN = px
	eO = py
	eP = cQ
	eQ = cQ
	eR = cQ
	eS = cQ
	eT = cQ
	eU = pz
	eV = pA
	eW = pB
	eX = pC
	eY = pD
	eZ = pE
	e0 = pF
	e1 = pG
	goto cn
J:
	af = h
	ag = 545
	ah = c
	ai = f
	aj = I
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
K:
	cP = 0
	bN = h
	bO = cP
	bP = gM
	bQ = c
	bR = f
	bS = gN
	bT = gO
	bU = gP
	bV = gQ
	bW = cP
	bX = cP
	bY = cP
	bZ = gR
	b0 = gS
	b1 = gT
	b2 = gU
	b3 = gV
	b4 = g
	b5 = cP
	goto D
L:
	gM = gD
	gN = gE
	gO = gF
	gP = gG
	gQ = 0
	gR = gH
	gS = gI
	gT = gJ
	gU = gK
	gV = gL
	goto K
M:
	pt = 0
	gD = gw
	gE = gx
	gF = pt
	gG = pt
	gH = gy
	gI = gz
	gJ = gA
	gK = gB
	gL = gC
	goto L
as:
	gw = 546
	gx = A
	gy = I
	gz = q
	gA = p
	gB = n
	gC = o
	goto M
at:
	sH = m.G11
	if h == sH {
		goto au
	}
	sI = m.G12
	if h == sI {
		goto au
	}
	sJ = m.G5
	if h != sJ {
		goto cv
	}
au:
	sK = m.G11
	kg = base.B2i32(h == sK)
cw:
	if kg != 0 {
		goto cx
	}
	l = 0
	b = q
	i = p
	j = n
	k = o
cy:
	tz = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[173])))
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(tA)+72))
	if lo == 0 {
		goto cz
	}
	tB = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, l0, ln)
	a = m.M
	aw = tB
cA:
	if aw != 0 {
		goto cB
	}
	af = h
	ag = 551
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
cC:
	jZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jZ {
		goto av
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j0
	if j0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
av:
	sr = m.G11
	if u == sr {
		goto aw
	}
	ss = m.G12
	if u == ss {
		goto aw
	}
	st = m.G5
	if u != st {
		goto cD
	}
aw:
	su = m.G11
	j3 = base.B2i32(u == su)
cE:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j3 != 0 {
		goto cF
	}
	if 1073741823 < a2 {
		goto ax
	}
	j4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j4
	if j4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	j5 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[171])))
	fu = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[174])))
	sx = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sw, fu, sx)
	a = m.M
	if cf == 0 {
		goto cG
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j6 {
		a3 = cf
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j6 + 1
	a3 = cf
ay:
	sD = m.G5
	au = Fn9711(m, o, a3)
	a = m.M
	if au != 0 {
		goto cH
	}
	Q = 0
	aC = sD
	aD = a3
	aE = Q
	aF = 542
	aG = c
	aH = f
	aI = Q
	aJ = Q
	aK = Q
	aL = Q
	aM = Q
	aN = Q
	aO = Q
	aP = Q
	aQ = Q
	aR = q
	aS = p
	aT = n
	aU = o
	aV = g
	goto f
az:
	es = 0
	pu = jQ
	pv = es
	pw = jR
	px = jS
	py = jT
	pz = es
	pA = es
	pB = es
	pC = jU
	pD = jV
	pE = jW
	pF = jX
	pG = jY
	goto ar
i:
	jb = 0
	f = Fn9709(m, ar, at, jb)
	a = m.M
	if f != 0 {
		goto cI
	}
	pV = ar
	pW = fl
	pX = c
	pY = 0
	pZ = at
	p0 = jb
	goto al
aA:
	if 1073741823 < fp {
		at = eq
		goto i
	}
	ja = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ja
	if ja != 0 {
		at = eq
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	at = eq
	goto i
cJ:
	rG = *(*int32)(unsafe.Add(a, uint32(t)))
	eq = b8
	fp = rG
	goto aA
aB:
	as = 0
	pf = l1
	pg = i5
	ph = i6
	pi = i7
	pj = i8
	pk = i9
	pl = as
	pm = as
	pn = as
	po = as
	pp = as
	pq = as
	pr = as
	ps = as
	goto ck
cK:
	rw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rx = m.G26
	ry = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[169])))
	if rw != rx {
		goto cL
	}
	fn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fn&1 == 0 {
		goto cM
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if iZ <= 1073741823 {
		goto cN
	}
	at = t
	goto i
ci:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ik {
		goto aC
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = il
	if il != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[166])))
	ap = Fn9708(m, H, rp, 9)
	a = m.M
	if ap != 0 {
		goto cO
	}
	iw = H
	ix = 526
	iy = 0
cP:
	bC = 0
	iA = iw
	iB = ix
	iC = bC
	iD = iy
	iE = bC
	iF = bC
	iG = bC
	iH = bC
	iI = bC
cQ:
	O = 0
	aC = l1
	aD = iA
	aE = O
	aF = iB
	aG = O
	aH = O
	aI = iC
	aJ = iD
	aK = iE
	aL = iF
	aM = iG
	aN = iH
	aO = iI
	aP = O
	aQ = O
	aR = O
	aS = O
	aT = O
	aU = O
	aV = O
	goto f
cR:
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto aD
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aD:
	iL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iL {
		goto aE
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM
	if iM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aE:
	iN = 0
	bD = Fn9657(m, E, 3, iN)
	a = m.M
	if bD != 0 {
		goto cS
	}
	hK = 527
	hL = c
	hM = iN
	goto ad
cT:
	iz = 0
	c = Fn9709(m, aW, bB, iz)
	a = m.M
	if c != 0 {
		goto cR
	}
	b6 = 0
	iA = aW
	iB = iu
	iC = bB
	iD = iz
	iE = b6
	iF = b6
	iG = b6
	iH = b6
	iI = b6
	goto cQ
cO:
	im = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < im {
		goto aF
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = in
	if in != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	fi = 526
	fj = 0
	bz = Fn9657(m, E, 1, fj)
	a = m.M
	if bz == 0 {
		em = ap
		en = fi
		eo = fj
		ep = 0
		goto z
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[167])))
	bA = Fn9708(m, bz, rr, 5)
	a = m.M
	if bA == 0 {
		i5 = bz
		i6 = ap
		i7 = fi
		i8 = fj
		i9 = 0
		goto aB
	}
	io = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aG:
	fk = 0
	aW = Fn9709(m, ap, bA, fk)
	a = m.M
	if aW == fk {
		pQ = ap
		pR = fi
		pS = fk
		pT = bA
		goto am
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iq {
		goto aH
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ir
	if ir != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	is = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < is {
		goto aI
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = it
	if it != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	iu = 526
	iv = 0
	bB = Fn9657(m, E, 2, iv)
	a = m.M
	if bB != 0 {
		goto cT
	}
	iw = aW
	ix = iu
	iy = iv
	goto cP
cS:
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[168])))
	aq = Fn9708(m, bD, rt, 11)
	a = m.M
	if aq == 0 {
		em = bD
		en = 527
		eo = c
		ep = 0
		goto z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iO {
		goto aJ
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iP
	if iP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aJ:
	iQ = 0
	bE = Fn9657(m, E, 4, iQ)
	a = m.M
	if bE == 0 {
		b7 = 0
		jQ = l1
		jR = 527
		jS = iQ
		jT = aq
		jU = b7
		jV = b7
		jW = b7
		jX = b7
		jY = b7
		goto az
	}
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[167])))
	bF = Fn9708(m, bE, rv, 5)
	a = m.M
	if bF == 0 {
		pQ = bE
		pR = 527
		pS = c
		pT = aq
		goto am
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iR {
		goto aK
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iS
	if iS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	iT = 0
	ar = Fn9709(m, aq, bF, iT)
	a = m.M
	if ar == 0 {
		x = 0
		aC = l1
		aD = bF
		aE = x
		aF = 527
		aG = c
		aH = x
		aI = aq
		aJ = iT
		aK = x
		aL = x
		aM = x
		aN = x
		aO = x
		aP = x
		aQ = x
		aR = x
		aS = x
		aT = x
		aU = x
		aV = x
		goto f
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iU {
		goto aL
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iV
	if iV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	iW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iW {
		goto aM
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iX
	if iX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aM:
	fl = 527
	fm = 0
	t = Fn9657(m, E, 5, fm)
	a = m.M
	if t != 0 {
		goto cK
	}
	em = ar
	en = fl
	eo = c
	ep = fm
	goto z
j:
	if b8 != 0 {
		goto cJ
	}
	i5 = t
	i6 = ar
	i7 = fl
	i8 = c
	i9 = fm
	goto aB
cU:
	i3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if i1 != 0 {
		goto cV
	}
	fo = i3
cW:
	i4 = base.I32_div_s(fo, int32(2))
	rF = m.Env.PyLong_FromLong(m, i4-base.B2i32(fo < i4<<1))
	a = m.M
	b8 = rF
	goto j
cL:
	rE = m.Env.PyNumber_FloorDivide(m, t, iY)
	a = m.M
	b8 = rE
	goto j
cM:
	i1 = fn & 2
	i2 = int32(uint32(fn) >> 3)
	if i2 == 1 {
		goto cU
	}
	if i2 != 2 {
		goto cX
	}
	vs = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	vt = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	q3 = vs<<30 | vt
	if i1 != 0 {
		goto cY
	}
	h6 = q3
cZ:
	q4 = base.I64_div_s(h6, int64(2))
	rz = m.Env.PyLong_FromLongLong(m, q4-base.I64_extend_i32_u(base.B2i32(h6 < q4<<1)))
	a = m.M
	b8 = rz
	goto j
cN:
	i0 = iZ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = i0
	eq = t
	fp = i0
	goto aA
cX:
	rA = m.G26
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+48))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+116))
	rD = m.T0[rC].(func(*base.Module, int32, int32) int32)(m, t, iY)
	a = m.M
	b8 = rD
	goto j
cY:
	h6 = 0 - q3
	goto cZ
cV:
	fo = 0 - i3
	goto cW
cI:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jc {
		goto aN
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jd
	if jd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aN:
	je = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < je {
		goto aO
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jf
	if jf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aO:
	rH = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[170])))
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if jh == 0 {
		goto c0
	}
	rJ = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l0, jg)
	a = m.M
	aY = rJ
c1:
	if aY != 0 {
		goto c2
	}
	hK = 528
	hL = c
	hM = f
	goto ad
c0:
	rK = m.Env.PyObject_GetAttr(m, l0, jg)
	a = m.M
	aY = rK
	goto c1
c2:
	ji = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[171])))
	fq = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[172])))
	rM = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, rL, fq, rM)
	a = m.M
	if b9 == 0 {
		goto c3
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jj {
		aZ = b9
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jj + 1
	aZ = b9
aP:
	P = Fn9710(m, aY, aZ)
	a = m.M
	if P != 0 {
		goto c4
	}
	bG = 0
	pI = 528
	pJ = aZ
	pK = bG
	pL = bG
	pM = bG
	pN = bG
	pO = bG
	pP = bG
	goto an
c3:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto c5
	}
	rN = m.G15
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jk, rO)
	a = m.M
	if rP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	jl = Fn9486(m, fq)
	a = m.M
	if jl == 0 {
		goto ao
	}
	aZ = jl
	goto aP
c4:
	jm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jm {
		goto aQ
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jn
	if jn != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jo {
		goto aR
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jp
	if jp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	rQ = m.G11
	if P == rQ {
		goto aS
	}
	rR = m.G12
	if P == rR {
		goto aS
	}
	rS = m.G5
	if P != rS {
		goto c6
	}
aS:
	rT = m.G11
	js = base.B2i32(P == rT)
c7:
	jt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jt {
		goto aT
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ju
	if ju != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	if js == 0 {
		goto c8
	}
	rU = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[175])))
	jv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jv <= 1073741823 {
		goto c9
	}
	n = cb
	o = cb
	g = cb
k:
	sb = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[176])))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if jI == 0 {
		goto da
	}
	sd = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	p = sd
db:
	jJ = 0
	if p != 0 {
		goto dc
	}
	jK = 0
	af = l1
	ag = 536
	ah = c
	ai = f
	aj = jJ
	ak = jK
	al = jK
	am = n
	an = o
	ao = g
	goto a
c6:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if jq <= jr {
		js = jr
		goto c7
	}
	ca = 0
	gW = l1
	gX = P
	gY = 528
	gZ = jq
	g0 = ca
	g1 = ca
	g2 = ca
	g3 = ca
	g4 = ca
	goto ap
dd:
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx + 1
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[175])))
	n = sa
	o = cc
	g = a0
	goto k
c8:
	rX = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[177])))
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if jz == 0 {
		goto de
	}
	rZ = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, l0, jy)
	a = m.M
	cd = rZ
df:
	jA = 0
	if cd != 0 {
		goto dg
	}
	jD = 532
	jE = 0
dh:
	hO = jD
	hP = c
	hQ = f
	hR = jA
	hS = 0
	hT = jE
	goto ae
c9:
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv + 1
	rV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[175])))
	jw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(jw <= 1073741823) {
		n = a0
		o = a0
		g = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jw + 1
	rW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[175])))
	jx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if jx <= 1073741823 {
		goto dd
	}
	n = cc
	o = cc
	g = a0
	goto k
de:
	r0 = m.Env.PyObject_GetAttr(m, l0, jy)
	a = m.M
	cd = r0
	goto df
di:
	r5 = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[178])))
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if jG == 0 {
		goto dj
	}
	r7 = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, l0, jF)
	a = m.M
	fr = r7
dk:
	if fr == 0 {
		goto dl
	}
	n = fr
	o = er
	g = cd
	goto k
dg:
	r1 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[179])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if jC == 0 {
		goto dm
	}
	r3 = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	er = r3
dn:
	if er != 0 {
		goto di
	}
	jD = 533
	jE = cd
	goto dh
dm:
	r4 = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	er = r4
	goto dn
dj:
	r8 = m.Env.PyObject_GetAttr(m, l0, jF)
	a = m.M
	fr = r8
	goto dk
dl:
	hO = 534
	hP = c
	hQ = f
	hR = jA
	hS = er
	hT = cd
	goto ae
da:
	se = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	p = se
	goto db
dc:
	sf = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[175])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < jL {
		q = fs
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = jL + 1
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[175])))
	q = sh
do:
	si = m.G5
	if l1 != si {
		h = l1
		goto at
	}
	jM = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[171])))
	ft = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[174])))
	sk = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, sj, ft, sk)
	a = m.M
	if ce == 0 {
		goto dp
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		a1 = ce
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jN + 1
	a1 = ce
aU:
	sq = m.G5
	u = Fn9711(m, n, a1)
	a = m.M
	if u != 0 {
		goto cC
	}
	jQ = sq
	jR = 542
	jS = f
	jT = a1
	jU = q
	jV = p
	jW = n
	jX = o
	jY = g
	goto az
dp:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == 0 {
		goto dq
	}
	sl = m.G15
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.G5
	so = m.Env.PyErr_GivenExceptionMatches(m, jO, sm)
	a = m.M
	if so == 0 {
		pH = sn
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	sp = m.G5
	jP = Fn9486(m, ft)
	a = m.M
	if jP == 0 {
		pH = sp
		goto aq
	}
	a1 = jP
	goto aU
cD:
	j1 = 0
	j2 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	sv = m.G5
	if j1 <= j2 {
		j3 = j2
		goto cE
	}
	Y = 0
	hp = sv
	hq = u
	hr = Y
	hs = 542
	ht = c
	hu = f
	hv = Y
	hw = Y
	hx = Y
	hy = Y
	hz = Y
	hA = Y
	hB = Y
	hC = Y
	hD = j1
	hE = q
	hF = p
	hG = n
	hH = o
	hI = g
	goto cm
c:
	sE = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < kc {
		goto aV
	}
	sF = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(sF))) = kd
	if kd != 0 {
		goto aV
	}
	sG = m.G5
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
aV:
	h = a4
	goto at
aW:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	a4 = fv
	goto c
aX:
	af = j9
	ag = 542
	ah = c
	ai = f
	aj = 0
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
cF:
	if 1073741823 < a2 {
		a4 = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
	if a2 == 1073741823 {
		a4 = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 == 0 {
		fv = u
		goto aW
	}
	a4 = u
	goto c
cG:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto dr
	}
	sy = m.G15
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.G5
	sB = m.Env.PyErr_GivenExceptionMatches(m, j7, sz)
	a = m.M
	if sB == 0 {
		j9 = sA
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	sC = m.G5
	j8 = Fn9486(m, fu)
	a = m.M
	if j8 != 0 {
		a3 = j8
		goto ay
	}
	j9 = sC
	goto aX
cH:
	ka = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ka {
		goto aY
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kb
	if kb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		a4 = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
	if cg == 1073741823 {
		a4 = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		a4 = au
		goto c
	}
	fv = au
	goto aW
cv:
	ke = 0
	kf = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ke <= kf {
		kg = kf
		goto cw
	}
	af = h
	ag = 543
	ah = c
	ai = f
	aj = ke
	ak = q
	al = p
	am = n
	an = o
	ao = g
	goto a
aZ:
	hV = h
	hW = 549
	hX = c
	hY = f
	hZ = 0
	h0 = I
	h1 = q
	h2 = fE
	h3 = fG
	h4 = fI
	h5 = g
	goto af
cx:
	sL = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[180])))
	kh = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kh {
		I = fw
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kh + 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[180])))
	I = sN
ds:
	ki = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[171])))
	fx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[181])))
	sP = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, sO, fx, sP)
	a = m.M
	if ch == 0 {
		goto dt
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kj {
		Z = ch
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = kj + 1
	Z = ch
a0:
	sT = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[182])))
	sU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if kn == 0 {
		goto du
	}
	sV = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, Z, km)
	a = m.M
	A = sV
dv:
	if A != 0 {
		goto dw
	}
	kP = Z
	kQ = 545
	kR = 0
dx:
	av = 0
	aC = h
	aD = kP
	aE = av
	aF = kQ
	aG = c
	aH = f
	aI = av
	aJ = kR
	aK = av
	aL = av
	aM = av
	aN = av
	aO = av
	aP = av
	aQ = I
	aR = q
	aS = p
	aT = n
	aU = o
	aV = g
	goto f
dt:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto dy
	}
	sQ = m.G15
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, kk, sR)
	a = m.M
	if sS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	kl = Fn9486(m, fx)
	a = m.M
	if kl == 0 {
		goto J
	}
	Z = kl
	goto a0
du:
	sW = m.Env.PyObject_GetAttr(m, Z, km)
	a = m.M
	A = sW
	goto dv
dz:
	kS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kS {
		goto a1
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kT
	if kT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a1:
	tk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tl = m.G28
	if tk == tl {
		goto dA
	}
	bI = 0
	kY = e + 48 | 4
	ck = A
	kZ = -2147483643
dB:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = R
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = tn
	bJ = Fn9476(m, ck, kY, kZ)
	a = m.M
	if bI == 0 {
		goto N
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < k0 {
		goto N
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = k1
	if k1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
N:
	k2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k2 {
		goto a2
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k3
	if k3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	k4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k4 {
		goto a3
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k5
	if k5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	if bJ == 0 {
		goto J
	}
	k6 = 0
	fE = Fn9667(m, p, bJ, k6)
	a = m.M
	if fE != 0 {
		goto dC
	}
	gj = h
	gk = bJ
	gl = 545
	gm = c
	gn = f
	gp = k6
	gq = I
	gr = q
	gs = p
	gt = n
	gu = o
	gv = g
	goto ah
dw:
	ko = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ko {
		goto a4
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kp
	if kp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	kq = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[171])))
	fy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[181])))
	sY = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, sX, fy, sY)
	a = m.M
	if ci == 0 {
		goto dD
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kr {
		aa = ci
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kr + 1
	aa = ci
a5:
	s2 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[184])))
	s3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(s3)+72))
	if kv == 0 {
		goto dE
	}
	s4 = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, aa, ku)
	a = m.M
	ab = s4
dF:
	kw = 546
	if ab != 0 {
		goto dG
	}
	gD = kw
	gE = A
	gF = 0
	gG = aa
	gH = I
	gI = q
	gJ = p
	gK = n
	gL = o
	goto L
dD:
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto dH
	}
	sZ = m.G15
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_GivenExceptionMatches(m, ks, s0)
	a = m.M
	if s1 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	kt = Fn9486(m, fy)
	a = m.M
	if kt == 0 {
		goto as
	}
	aa = kt
	goto a5
dE:
	s5 = m.Env.PyObject_GetAttr(m, aa, ku)
	a = m.M
	ab = s5
	goto dF
dG:
	kx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kx {
		goto a6
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ky
	if ky != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	s6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s7 = m.G28
	if s6 == s7 {
		goto dI
	}
	kD = e + 52
	cj = ab
	bH = 0
	kE = -2147483647
dJ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bH
	B = Fn9476(m, cj, kD, kE)
	a = m.M
	if bH == 0 {
		goto O
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kF {
		goto O
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kG
	if kG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
O:
	kH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kH {
		goto a7
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kI
	if kI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	if B == 0 {
		gw = kw
		gx = A
		gy = I
		gz = q
		gA = p
		gB = n
		gC = o
		goto M
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	s8 = m.G26
	s9 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[185])))
	if kJ != s8 {
		goto dK
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fB&1 == 0 {
		goto dL
	}
	ta = m.Env.PyLong_FromLong(m, int32(-4))
	a = m.M
	R = ta
g:
	if R != 0 {
		goto dz
	}
	kP = B
	kQ = 546
	kR = A
	goto dx
dI:
	fz = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < kz {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = kz + 1
dM:
	kA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kA {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kA + 1
dN:
	kB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kB {
		goto a8
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kC
	if kC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	kD = e + 48
	cj = fz
	bH = fA
	kE = 2
	goto dJ
dO:
	kN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kL != 0 {
		goto dP
	}
	kO = kN
dQ:
	tj = m.Env.PyLong_FromLong(m, kO+-4)
	a = m.M
	R = tj
	goto g
dK:
	tg = m.G27
	if kJ != tg {
		goto dR
	}
	vx = *(*float64)(unsafe.Add(a, uint32(B)+8))
	th = m.Env.PyFloat_FromDouble(m, base.F64_add(vx, float64(-4)))
	a = m.M
	R = th
	goto g
dL:
	kL = fB & 2
	kM = int32(uint32(fB) >> 3)
	if kM == 1 {
		goto dO
	}
	if kM != 2 {
		goto dS
	}
	vu = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	vv = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	q5 = vu<<30 | vv
	if kL != 0 {
		goto dT
	}
	q6 = q5
dU:
	tb = m.Env.PyLong_FromLongLong(m, q6+-4)
	a = m.M
	R = tb
	goto g
dS:
	tc = m.G26
	td = *(*int32)(unsafe.Add(a, uint32(tc)+48))
	te = *(*int32)(unsafe.Add(a, uint32(td)+4))
	tf = m.T0[te].(func(*base.Module, int32, int32) int32)(m, B, kK)
	a = m.M
	R = tf
	goto g
dT:
	q6 = 0 - q5
	goto dU
dR:
	ti = m.Env.PyNumber_Subtract(m, B, kK)
	a = m.M
	R = ti
	goto g
dP:
	kO = 0 - kN
	goto dQ
dA:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < kU {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = kU + 1
dV:
	kV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kV {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kV + 1
dW:
	kW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kW {
		goto a9
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kX
	if kX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a9:
	bI = fD
	kY = e + 48
	ck = fC
	kZ = 6
	goto dB
dC:
	k7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < k7 {
		goto ba
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = k8
	if k8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	k9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k9 {
		goto bb
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = la
	if la != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bb:
	to = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[186])))
	lb = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lb {
		fG = fF
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lb + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[186])))
	fG = tq
dX:
	lc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lc {
		goto bc
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ld
	if ld != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	tr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[186])))
	le = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < le {
		fI = fH
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = le + 1
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[186])))
	fI = tt
dY:
	lf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	lh = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[171])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[187])))
	tv = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, tu, fJ, tv)
	a = m.M
	if cl == 0 {
		goto dZ
	}
	li = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < li {
		fK = cl
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = li + 1
	fK = cl
be:
	ll = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ll {
		goto bf
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lm
	if lm != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bf:
	l = I
	b = fK
	i = fE
	j = fG
	k = fI
	goto cy
dZ:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto d0
	}
	tw = m.G15
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_GivenExceptionMatches(m, lj, tx)
	a = m.M
	if ty == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lk = Fn9486(m, fJ)
	a = m.M
	if lk == 0 {
		goto aZ
	}
	fK = lk
	goto be
cz:
	tC = m.Env.PyObject_GetAttr(m, l0, ln)
	a = m.M
	aw = tC
	goto cA
cB:
	lp = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[171])))
	fL = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[188])))
	tE = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tD, fL, tE)
	a = m.M
	if cm == 0 {
		goto d1
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lq {
		a5 = cm
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = lq + 1
	a5 = cm
bg:
	lt = 0
	lu = Fn9641(m, aw, a5)
	a = m.M
	if lt <= lu {
		goto d2
	}
	eD = a5
	eE = 551
	eF = aw
	eG = lt
	eH = 0
	eI = b
P:
	o1 = 0
	gb = o1
	gc = eD
	gd = eE
	ge = o1
	gf = eF
	gg = eG
	gh = eH
	gi = eI
bh:
	cO = 0
	bb = h
	bc = gb
	ae = gc
	bd = gd
	be = c
	bf = f
	bg = ge
	bh = gf
	bi = cO
	bj = cO
	bk = gg
	bl = cO
	bm = cO
	bn = gh
	bo = l
	bp = gi
	bq = i
	br = j
	bs = k
	bt = g
	bu = cO
	goto d
bi:
	gw = 551
	gx = aw
	gy = l
	gz = b
	gA = i
	gB = j
	gC = k
	goto M
d1:
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr == 0 {
		goto d3
	}
	tF = m.G15
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, lr, tG)
	a = m.M
	if tH == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ls = Fn9486(m, fL)
	a = m.M
	if ls == 0 {
		goto bi
	}
	a5 = ls
	goto bg
d2:
	lv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lv {
		goto bj
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lw
	if lw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bj:
	lx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lx {
		goto bk
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ly
	if ly != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bk:
	if lu == 0 {
		goto d4
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = lz + 1
d5:
	lA = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[171])))
	fM = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[189])))
	tJ = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, tI, fM, tJ)
	a = m.M
	if cn == 0 {
		goto d6
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lB {
		J = cn
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = lB + 1
	J = cn
bl:
	lE = 0
	lF = Fn9677(m, b, J)
	a = m.M
	if lE <= lF {
		goto d7
	}
	eD = b
	eE = 552
	eF = J
	eG = lE
	eH = 0
	eI = b
	goto P
bm:
	o0 = 0
	o2 = h
	o3 = b
	o4 = 552
	o5 = c
	o6 = f
	o7 = o0
	o8 = o0
	o9 = l
	pa = b
	pb = i
	pc = j
	pd = k
	pe = g
	goto cj
bn:
	gj = h
	gk = ax
	gl = 553
	gm = c
	gn = f
	gp = 0
	gq = l
	gr = b
	gs = i
	gt = j
	gu = k
	gv = g
	goto ah
bo:
	oZ = 0
	g6 = h
	g7 = oR
	g8 = oS
	g9 = oT
	ha = c
	hb = f
	hc = oU
	hd = oV
	he = oZ
	hf = oZ
	hg = oW
	hh = l
	hi = oX
	hj = i
	hk = j
	hl = k
	hm = g
	hn = oY
	goto ai
bp:
	cN = 0
	dI = h
	dJ = cN
	dK = 554
	dL = c
	dM = f
	dN = b
	dO = cN
	dP = cN
	dQ = cN
	dR = l
	dS = b
	dT = i
	dU = j
	dV = k
	dW = g
	dX = cN
	goto ak
bq:
	cM = 0
	dI = h
	dJ = cM
	dK = 555
	dL = c
	dM = f
	dN = ay
	dO = cM
	dP = cM
	dQ = cM
	dR = l
	dS = b
	dT = i
	dU = j
	dV = k
	dW = g
	dX = cM
	goto ak
br:
	oQ = 0
	gD = 556
	gE = b
	gF = oQ
	gG = oQ
	gH = l
	gI = b
	gJ = i
	gK = j
	gL = k
	goto L
b:
	ui = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[190])))
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if mJ == 0 {
		goto d8
	}
	uk = m.T0[mJ].(func(*base.Module, int32, int32) int32)(m, l0, mI)
	a = m.M
	V = uk
d9:
	if V != 0 {
		goto ea
	}
	oP = 558
eb:
	hV = h
	hW = oP
	hX = c
	hY = f
	hZ = 0
	h0 = l
	h1 = d
	h2 = i
	h3 = j
	h4 = k
	h5 = g
	goto af
Q:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = fV
	goto b
d4:
	tO = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[173])))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if lP == 0 {
		goto ec
	}
	tQ = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, l0, lO)
	a = m.M
	ax = tQ
ed:
	if ax != 0 {
		goto ee
	}
	af = h
	ag = 553
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
d6:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto ef
	}
	tK = m.G15
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_GivenExceptionMatches(m, lC, tL)
	a = m.M
	if tM == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	lD = Fn9486(m, fM)
	a = m.M
	if lD == 0 {
		goto bm
	}
	J = lD
	goto bl
d7:
	if lF == 0 {
		goto eg
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lG {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = lG + 1
eh:
	tN = *(*int32)(unsafe.Add(a, uint32(J)))
	fN = tN
	et = b
ei:
	if 1073741823 < fN {
		S = et
		goto R
	}
	lJ = fN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lJ
	if lJ != 0 {
		S = et
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	S = et
R:
	lK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lK {
		goto bs
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lL
	if lL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bs:
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = co + 1
	if co == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	lM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lM {
		d = S
		goto b
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = lN
	if lN == 0 {
		fV = S
		goto Q
	}
	d = S
	goto b
eg:
	lH = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(lH <= 1073741823) {
		S = J
		goto R
	}
	lI = lH + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = lI
	fN = lI
	et = J
	goto ei
ec:
	tR = m.Env.PyObject_GetAttr(m, l0, lO)
	a = m.M
	ax = tR
	goto ed
ee:
	lQ = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[171])))
	fO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[191])))
	tT = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cp = m.Env.X_PyDict_GetItem_KnownHash(m, tS, fO, tT)
	a = m.M
	if cp == 0 {
		goto ej
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lR {
		a6 = cp
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = lR + 1
	a6 = cp
bt:
	lU = 0
	lV = Fn9641(m, ax, a6)
	a = m.M
	if lU <= lV {
		goto ek
	}
	fP = 0
	oR = fP
	oS = ax
	oT = 553
	oU = fP
	oV = lU
	oW = fP
	oX = b
	oY = a6
	goto bo
ej:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto el
	}
	tU = m.G15
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, lS, tV)
	a = m.M
	if tW == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	lT = Fn9486(m, fO)
	a = m.M
	if lT == 0 {
		goto bn
	}
	a6 = lT
	goto bt
ek:
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lW {
		goto bu
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lX
	if lX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	lY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lY {
		goto bv
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lZ
	if lZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	if lV == 0 {
		goto em
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l2 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2 + 1
en:
	l3 = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[171])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[192])))
	tY = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, tX, fQ, tY)
	a = m.M
	if cq == 0 {
		goto eo
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < l4 {
		K = cq
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = l4 + 1
	K = cq
bw:
	l7 = 0
	l8 = Fn9677(m, b, K)
	a = m.M
	if l7 <= l8 {
		goto ep
	}
	cr = 0
	g6 = h
	g7 = cr
	g8 = K
	g9 = 554
	ha = c
	hb = f
	hc = cr
	hd = l7
	he = cr
	hf = cr
	hg = cr
	hh = l
	hi = b
	hj = i
	hk = j
	hl = k
	hm = g
	hn = b
	goto ai
em:
	t3 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[173])))
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(t4)+72))
	if mi == 0 {
		goto eq
	}
	t5 = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l0, mh)
	a = m.M
	ay = t5
er:
	if ay != 0 {
		goto es
	}
	af = h
	ag = 555
	ah = c
	ai = f
	aj = l
	ak = b
	al = i
	am = j
	an = k
	ao = g
	goto a
eo:
	l5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l5 == 0 {
		goto et
	}
	tZ = m.G15
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_GivenExceptionMatches(m, l5, t0)
	a = m.M
	if t1 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	l6 = Fn9486(m, fQ)
	a = m.M
	if l6 == 0 {
		goto bp
	}
	K = l6
	goto bw
ep:
	if l8 == 0 {
		goto eu
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l9 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l9 + 1
ev:
	t2 = *(*int32)(unsafe.Add(a, uint32(K)))
	fR = t2
	eu = b
ew:
	if 1073741823 < fR {
		T = eu
		goto T
	}
	mc = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mc
	if mc != 0 {
		T = eu
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	T = eu
T:
	md = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < md {
		goto bx
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = me
	if me != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs + 1
	if cs == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mf {
		d = T
		goto b
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mg
	if mg == 0 {
		fV = T
		goto Q
	}
	d = T
	goto b
eu:
	ma = *(*int32)(unsafe.Add(a, uint32(K)))
	if !(ma <= 1073741823) {
		T = K
		goto T
	}
	mb = ma + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = mb
	fR = mb
	eu = K
	goto ew
eq:
	t6 = m.Env.PyObject_GetAttr(m, l0, mh)
	a = m.M
	ay = t6
	goto er
es:
	mj = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[171])))
	fS = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[193])))
	t8 = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, t7, fS, t8)
	a = m.M
	if ct == 0 {
		goto ex
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mk {
		a7 = ct
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = mk + 1
	a7 = ct
by:
	mn = 0
	mo = Fn9641(m, ay, a7)
	a = m.M
	if mn <= mo {
		goto ey
	}
	gM = 555
	gN = a7
	gO = mn
	gP = 0
	gQ = ay
	gR = l
	gS = b
	gT = i
	gU = j
	gV = k
	goto K
ex:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto ez
	}
	t9 = m.G15
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, ml, ua)
	a = m.M
	if ub == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	mm = Fn9486(m, fS)
	a = m.M
	if mm == 0 {
		goto bq
	}
	a7 = mm
	goto by
ey:
	mp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mp {
		goto bz
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mq
	if mq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bz:
	mr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mr {
		goto bA
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ms
	if ms != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bA:
	if mo == 0 {
		d = b
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mt {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = mt + 1
eA:
	mu = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[171])))
	fT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[194])))
	ud = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uc, fT, ud)
	a = m.M
	if cu == 0 {
		goto eB
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mv {
		L = cu
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = mv + 1
	L = cu
bB:
	my = 0
	mz = Fn9677(m, b, L)
	a = m.M
	if my <= mz {
		goto eC
	}
	gM = 556
	gN = b
	gO = my
	gP = 0
	gQ = L
	gR = l
	gS = b
	gT = i
	gU = j
	gV = k
	goto K
eB:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto eD
	}
	ue = m.G15
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, mw, uf)
	a = m.M
	if ug == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	mx = Fn9486(m, fT)
	a = m.M
	if mx == 0 {
		goto br
	}
	L = mx
	goto bB
eC:
	if mz == 0 {
		goto eE
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mA {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = mA + 1
eF:
	uh = *(*int32)(unsafe.Add(a, uint32(L)))
	fU = uh
	ev = b
eG:
	if 1073741823 < fU {
		U = ev
		goto V
	}
	mD = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mD
	if mD != 0 {
		U = ev
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	U = ev
V:
	mE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mE {
		goto bC
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mF
	if mF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cv + 1
	if cv == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	mG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mG {
		d = U
		goto b
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = mH
	if mH != 0 {
		d = U
		goto b
	}
	fV = U
	goto Q
eE:
	mB = *(*int32)(unsafe.Add(a, uint32(L)))
	if !(mB <= 1073741823) {
		U = L
		goto V
	}
	mC = mB + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = mC
	fU = mC
	ev = L
	goto eG
d8:
	ul = m.Env.PyObject_GetAttr(m, l0, mI)
	a = m.M
	V = ul
	goto d9
ea:
	mK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mK {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mK + 1
eH:
	mL = 0
	mM = Fn9677(m, V, d)
	a = m.M
	if !(mL <= mM) {
		eD = d
		eE = 558
		eF = V
		eG = mL
		eH = 0
		eI = d
		goto P
	}
	if mM == 0 {
		goto eI
	}
	mN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mN {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = mN + 1
eJ:
	um = *(*int32)(unsafe.Add(a, uint32(d)))
	ew = V
	fW = um
eK:
	if 1073741823 < fW {
		C = ew
		goto X
	}
	mQ = fW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mQ
	if mQ != 0 {
		C = ew
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = ew
X:
	mR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mR {
		goto bD
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mS
	if mS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	if cw == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	un = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[190])))
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(uo)+76))
	if mU == 0 {
		goto eL
	}
	up = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, l0, mT, C)
	a = m.M
	mV = up
eM:
	mW = 0
	if mW <= mV {
		goto eN
	}
	cI = 558
	cJ = C
	cK = mW
l:
	oJ = 0
	oK = cI
	oL = cJ
	oM = cK
	oN = oJ
	oO = oJ
eO:
	cL = 0
	bN = h
	bO = cL
	bP = oK
	bQ = c
	bR = f
	bS = oL
	bT = oM
	bU = oN
	bV = oO
	bW = cL
	bX = cL
	bY = cL
	bZ = l
	b0 = d
	b1 = i
	b2 = j
	b3 = k
	b4 = g
	b5 = cL
	goto D
eI:
	mO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mO {
		C = d
		goto X
	}
	mP = mO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = mP
	ew = d
	fW = mP
	goto eK
eL:
	uq = m.Env.PyObject_SetAttr(m, l0, mT, C)
	a = m.M
	mV = uq
	goto eM
eN:
	mX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mX {
		goto bE
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mY
	if mY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bE:
	ur = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[195])))
	us = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(us)+72))
	if m0 == 0 {
		goto eP
	}
	ut = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, l0, mZ)
	a = m.M
	W = ut
eQ:
	if W != 0 {
		goto eR
	}
	oP = 559
	goto eb
eP:
	uu = m.Env.PyObject_GetAttr(m, l0, mZ)
	a = m.M
	W = uu
	goto eQ
eR:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
eS:
	m2 = 0
	m3 = 559
	m4 = Fn9677(m, W, d)
	a = m.M
	if !(m2 <= m4) {
		oK = m3
		oL = W
		oM = m2
		oN = 0
		oO = d
		goto eO
	}
	if m4 == 0 {
		goto eT
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m5 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = m5 + 1
eU:
	uv = *(*int32)(unsafe.Add(a, uint32(d)))
	ex = W
	fX = uv
eV:
	if 1073741823 < fX {
		D = ex
		goto Z
	}
	m8 = fX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m8
	if m8 != 0 {
		D = ex
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ex
Z:
	m9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m9 {
		goto bF
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = na
	if na != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bF:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
	if cx == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	uw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[195])))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(ux)+76))
	if nc == 0 {
		goto eW
	}
	uy = m.T0[nc].(func(*base.Module, int32, int32, int32) int32)(m, l0, nb, D)
	a = m.M
	nd = uy
eX:
	ne = 0
	if ne <= nd {
		goto eY
	}
	cI = m3
	cJ = D
	cK = ne
	goto l
eT:
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		D = d
		goto Z
	}
	m7 = m6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	ex = d
	fX = m7
	goto eV
eW:
	uz = m.Env.PyObject_SetAttr(m, l0, nb, D)
	a = m.M
	nd = uz
	goto eX
eY:
	nf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nf {
		goto bG
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ng
	if ng != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bG:
	nh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nh {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nh + 1
eZ:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ey
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	r = m.Env.PyObject_VectorcallMethod(m, uB, e+48, int32(-2147483647), ey)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ni {
		goto bH
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = nj
	if nj != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bH:
	if r == 0 {
		nk = 0
		dY = nk
		dZ = h
		d0 = 560
		d1 = c
		d2 = f
		d3 = nk
		d4 = l
		d5 = d
		d6 = i
		d7 = j
		d8 = k
		d9 = g
		ea = ey
		goto h
	}
	nl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	uC = m.G21
	if nl == uC {
		goto e0
	}
	uD = m.G20
	if nl != uD {
		goto e1
	}
	nm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nm != 2 {
		cy = nm
		goto bI
	}
	nn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < no {
		np = nn
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = no + 1
	uE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	np = uE
e2:
	fY = *(*int32)(unsafe.Add(a, uint32(np)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(fY)))
	if nq <= 1073741823 {
		nx = nq
		ny = ez
		f1 = fY
		goto bJ
	}
	cz = ez
	cA = fY
bK:
	nz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nz {
		s = cz
		v = cA
		goto m
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nA
	if nA == 0 {
		nH = cz
		nI = r
		nJ = cA
		goto bL
	}
	s = cz
	v = cA
m:
	nK = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[171])))
	f3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[181])))
	uQ = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, uP, f3, uQ)
	a = m.M
	if cC == 0 {
		goto e3
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nL {
		ac = cC
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = nL + 1
	ac = cC
bM:
	uU = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[182])))
	uV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if nP == 0 {
		goto e4
	}
	uW = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, ac, nO)
	a = m.M
	w = uW
e5:
	nQ = 561
	a9 = 0
	if w != 0 {
		goto e6
	}
	eD = ac
	eE = nQ
	eF = a9
	eG = s
	eH = v
	eI = d
	goto P
bN:
	oF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oF {
		goto bO
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oG
	if oG != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bO:
	vm = Fn9628(m)
	a = m.M
	if vm != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oE
	oH = m.G1
	if a8 != 0 {
		goto e8
	}
	oI = 18628
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oH + oI
	vn = m.G38
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, oH+37992, e+32)
	a = m.M
e7:
	gW = h
	gX = a8
	gY = 560
	gZ = l
	g0 = d
	g1 = i
	g2 = j
	g3 = k
	g4 = g
	goto ap
bL:
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
	s = nH
	v = nJ
	goto m
fa:
	nB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nB {
		goto bP
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nC
	if nC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bP:
	uM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(uM)+112))
	a8 = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if a8 != 0 {
		goto fb
	}
	oE = 0
	goto bN
bQ:
	cI = 560
	cJ = r
	cK = 0
	goto l
e1:
	F = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if F != 0 {
		goto fa
	}
	goto bQ
bJ:
	*(*int32)(unsafe.Add(a, uint32(f1))) = nx + 1
	cz = ny
	cA = f1
	goto bK
fc:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < nv {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = nv + 1
fd:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	nw = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741824 <= nw {
		cz = eA
		cA = f0
		goto bK
	}
	nx = nw
	ny = eA
	f1 = f0
	goto bJ
bI:
	if cy < 3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	uF = m.G1
	uG = m.G38
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+88972, e)
	a = m.M
	goto bQ
e0:
	nr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if nr == 2 {
		goto fc
	}
	cy = nr
	goto bI
fe:
	fZ = 0
	ns = 560
	if cy < fZ {
		cI = ns
		cJ = r
		cK = fZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cy
	nt = m.G1
	if cy == 1 {
		goto ff
	}
	nu = 18628
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = nt + nu
	uJ = m.G38
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, nt+37992, e+16)
	a = m.M
	cI = ns
	cJ = r
	cK = fZ
	goto l
ff:
	nu = 89434
	goto fg
fb:
	cB = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cB == 0 {
		oE = 1
		goto bN
	}
	nD = 0
	uN = m.T0[f2].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	uO = Fn9627(m, uN, 2)
	a = m.M
	if !(nD <= uO) {
		nE = 0
		oR = nE
		oS = a8
		oT = 560
		oU = F
		oV = nD
		oW = nE
		oX = d
		oY = cB
		goto bo
	}
	nF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nF {
		s = a8
		v = cB
		goto m
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nG
	if nG != 0 {
		s = a8
		v = cB
		goto m
	}
	nH = a8
	nI = F
	nJ = cB
	goto bL
ab:
	dY = v
	dZ = h
	d0 = f9
	d1 = c
	d2 = f
	d3 = s
	d4 = l
	d5 = d
	d6 = i
	d7 = j
	d8 = k
	d9 = g
	ea = ga
	goto h
bR:
	f9 = 561
	ga = ey
	goto ab
e3:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto fh
	}
	uR = m.G15
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, nM, uS)
	a = m.M
	if uT == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	nN = Fn9486(m, f3)
	a = m.M
	if nN == 0 {
		goto bR
	}
	ac = nN
	goto bM
e4:
	uX = m.Env.PyObject_GetAttr(m, ac, nO)
	a = m.M
	w = uX
	goto e5
e6:
	nR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nR {
		goto bS
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nS
	if nS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bS:
	nT = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[171])))
	f4 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[197])))
	uZ = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, uY, f4, uZ)
	a = m.M
	if cD == 0 {
		goto fi
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nU {
		G = cD
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = nU + 1
	G = cD
bT:
	nX = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[171])))
	f5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[198])))
	u4 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, u3, f5, u4)
	a = m.M
	if cE == 0 {
		goto fj
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nY {
		N = cE
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nY + 1
	N = cE
bU:
	u8 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[190])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if n2 == 0 {
		goto fk
	}
	va = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, l0, n1)
	a = m.M
	X = va
fl:
	n3 = 562
	if X != 0 {
		goto fm
	}
	gb = N
	gc = G
	gd = n3
	ge = w
	gf = a9
	gg = s
	gh = v
	gi = d
	goto bh
bV:
	pu = h
	pv = s
	pw = 561
	px = f
	py = w
	pz = 0
	pA = v
	pB = l
	pC = d
	pD = i
	pE = j
	pF = k
	pG = g
	goto ar
fi:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto fn
	}
	u0 = m.G15
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_GivenExceptionMatches(m, nV, u1)
	a = m.M
	if u2 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	nW = Fn9486(m, f4)
	a = m.M
	if nW == 0 {
		goto bV
	}
	G = nW
	goto bT
bW:
	gb = 0
	gc = G
	gd = nQ
	ge = w
	gf = a9
	gg = s
	gh = v
	gi = d
	goto bh
fj:
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ == 0 {
		goto fo
	}
	u5 = m.G15
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_GivenExceptionMatches(m, nZ, u6)
	a = m.M
	if u7 == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fo:
	n0 = Fn9486(m, f5)
	a = m.M
	if n0 == 0 {
		goto bW
	}
	N = n0
	goto bU
fk:
	vb = m.Env.PyObject_GetAttr(m, l0, n1)
	a = m.M
	X = vb
	goto fl
fm:
	vc = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[199])))
	vd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if n5 == 0 {
		goto fp
	}
	ve = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, l0, n4)
	a = m.M
	ad = ve
fq:
	if ad != 0 {
		goto fr
	}
	eB = 0
	bb = h
	bc = N
	ae = G
	bd = n3
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = eB
	bk = s
	bl = eB
	bm = eB
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = eB
	goto d
fp:
	vf = m.Env.PyObject_GetAttr(m, l0, n4)
	a = m.M
	ad = vf
	goto fq
fr:
	vg = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[173])))
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if n7 == 0 {
		goto fs
	}
	vi = m.T0[n7].(func(*base.Module, int32, int32) int32)(m, l0, n6)
	a = m.M
	az = vi
ft:
	if az != 0 {
		goto fu
	}
	f6 = 0
	bb = h
	bc = N
	ae = G
	bd = 563
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = f6
	bm = f6
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = f6
	goto d
fs:
	vj = m.Env.PyObject_GetAttr(m, l0, n6)
	a = m.M
	az = vj
	goto ft
fu:
	n8 = 565
	n9 = m.Env.PyObject_Size(m, s)
	a = m.M
	if n9 == -1 {
		goto bX
	}
	bK = m.Env.PyLong_FromSsize_t(m, n9)
	a = m.M
	if bK == 0 {
		goto bX
	}
	oa = m.Env.PyObject_Size(m, i)
	a = m.M
	if oa == -1 {
		goto bY
	}
	cF = m.Env.PyLong_FromSsize_t(m, oa)
	a = m.M
	if cF == 0 {
		goto bY
	}
	vk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	vl = m.G28
	if vk == vl {
		goto fv
	}
	of = -2147483635
	cG = w
	bL = 0
	og = e + 48 | 4
fw:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cF
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bL
	cH = Fn9476(m, cG, og, of)
	a = m.M
	if bL == 0 {
		goto ac
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oh {
		goto ac
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oi
	if oi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	oj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oj {
		goto bZ
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ok
	if ok != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bZ:
	ol = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ol {
		goto b0
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = om
	if om != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b0:
	on = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < on {
		goto b1
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oo
	if oo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b1:
	op = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < op {
		goto b2
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oq
	if oq != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b2:
	or = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < or {
		goto b3
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = os
	if os != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b3:
	ot = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ot {
		goto b4
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ou
	if ou != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b4:
	ov = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ov {
		goto b5
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ow
	if ow != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
b5:
	ox = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ox {
		goto b6
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oy
	if oy != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b6:
	if cH != 0 {
		goto fx
	}
	f9 = 561
	ga = 0
	goto ab
bX:
	oD = 0
	bb = h
	bc = N
	ae = G
	bd = n8
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = az
	bm = oD
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = oD
	goto d
bY:
	bb = h
	bc = N
	ae = G
	bd = n8
	be = c
	bf = f
	bg = w
	bh = a9
	bi = X
	bj = ad
	bk = s
	bl = az
	bm = bK
	bn = v
	bo = l
	bp = d
	bq = i
	br = j
	bs = k
	bt = g
	bu = 0
	goto d
fv:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < ob {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = ob + 1
fy:
	oc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < oc {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = oc + 1
fz:
	od = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < od {
		goto b7
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = oe
	if oe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b7:
	of = 14
	cG = f7
	bL = f8
	og = e + 48
	goto fw
fx:
	oz = 0
	bM = Fn9667(m, cH, s, oz)
	a = m.M
	if bM == 0 {
		f9 = 566
		ga = cH
		goto ab
	}
	oA = Fn9667(m, bM, i, 0)
	a = m.M
	if oA == 0 {
		eC = 0
		bN = h
		bO = s
		bP = 566
		bQ = c
		bR = f
		bS = bM
		bT = oz
		bU = eC
		bV = eC
		bW = eC
		bX = eC
		bY = v
		bZ = l
		b0 = d
		b1 = i
		b2 = j
		b3 = k
		b4 = g
		b5 = cH
		goto D
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oB {
		goto b8
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oC
	if oC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b8:
	eb = v
	ff = h
	qA = oA
	ec = c
	ed = f
	ee = s
	ef = l
	eg = d
	eh = i
	ei = j
	ej = k
	ek = g
	el = cH
	goto ce
e8:
	oI = 89434
	goto e9
}
