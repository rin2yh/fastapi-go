//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p39"
	"unsafe"
)

func Fn3243(m *base.Module, l0 int32) int32 {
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
	lg = m.Env.Py_EnterRecursiveCall(m, lf+11065)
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
	lj = m.G19
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+43629)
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
	Fn3081(m, ky+60355, Y, ky+843)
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
	lw = m.Env.Py_EnterRecursiveCall(m, lv+11065)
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
	lz = m.G19
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+43629)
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
	lM = m.Env.Py_EnterRecursiveCall(m, lL+11065)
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
	lP = m.G19
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+43629)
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
	lU = m.G9
	if h == lU {
		goto ao
	}
	lV = m.G10
	if h == lV {
		goto ao
	}
	lW = m.G5
	if h != lW {
		goto bZ
	}
ao:
	lX = m.G9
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
	Fn3049(m, pW)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	pX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3049(m, pX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn3049(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3049(m, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3049(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn3049(m, bz)
	a = m.M
	Fn3049(m, by)
	a = m.M
	Fn3049(m, bw)
	a = m.M
	p0 = m.G55
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = Fn3244(m, ce, p1)
	a = m.M
	if p2 != 0 {
		goto b4
	}
	al = 583
d:
	Fn3246(m, ce, du, dt, dv)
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
	nE = m.G9
	if e == nE {
		goto au
	}
	nF = m.G10
	if e == nF {
		goto au
	}
	nG = m.G5
	if e != nG {
		goto b8
	}
au:
	nH = m.G9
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
	n1 = m.G21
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
	aK = Fn3071(m, bg, g8, g7, di)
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
	me = m.G9
	if e == me {
		goto aK
	}
	mf = m.G10
	if e == mf {
		goto aK
	}
	mg = m.G5
	if e != mg {
		goto cE
	}
aK:
	mh = m.G9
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
	bW = Fn3203(m, ap, aq, cV)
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
	gh = Fn3071(m, nb, b+4, -2147483646, b3)
	a = m.M
	Fn3049(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if gh != 0 {
		goto c5
	}
	b4 = 559
aN:
	I = 0
	Fn3049(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	Fn3049(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3049(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3049(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	nd = m.G55
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = Fn3244(m, b1, ne)
	a = m.M
	if nf == I {
		L = b4
		goto c
	}
	gi = m.G1
	Fn3081(m, gi+60355, b4, gi+843)
	a = m.M
	Fn3245(m, b1, b+44, b+40, b+36)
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
	Fn3049(m, J)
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
	K = Fn3063(m, nu)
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
	ny = m.G27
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
	nC = m.G21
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
	bd = Fn3071(m, au, b6, b7, 0)
	a = m.M
	Fn3049(m, bc)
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
	Fn3118(m, bd, gG, gG)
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
	Fn3246(m, b1, c8, c6, c7)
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
	mz = m.G16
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
	cY = Fn3084(m, cX)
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
	mW = m.G21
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
	aF = Fn3071(m, a9, fO, fN, fP)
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
	mL = m.G16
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
	fE = Fn3084(m, c0)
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
	Fn3049(m, c8)
	a = m.M
	Fn3049(m, c6)
	a = m.M
	Fn3049(m, c7)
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
	nQ = m.G16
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
	gY = Fn3084(m, dg)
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
	om = m.G21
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
	bj = Fn3071(m, bi, hH, hG, dn)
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
	ob = m.G16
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
	dm = Fn3084(m, dl)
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
	oR = m.G16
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
	dx = Fn3084(m, dw)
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
	oW = m.G16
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
	in = Fn3084(m, dy)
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
	o1 = m.G16
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, ir, o2)
	a = m.M
	if o3 == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	is = Fn3084(m, dz)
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
	o9 = m.G21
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
	pd = m.G21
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
	d = Fn3071(m, ay, ci, ch, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn3049(m, bp)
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
	Fn3049(m, du)
	a = m.M
	Fn3049(m, dt)
	a = m.M
	Fn3049(m, dv)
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
	pl = m.G40
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	Fn3118(m, pm, cj, cj)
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
	ak = Fn3063(m, pz)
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
	pF = m.G21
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
	bs = Fn3071(m, aA, cp, co, dD)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3049(m, pG)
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
	Fn3049(m, jk)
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
	U = Fn3063(m, pK)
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
	pQ = m.G21
	if pP == pQ {
		goto ec
	}
	bu = 0
	aC = U
	cq = -2147483646
	cr = cd
W:
	pR = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	jx = 0
	dJ = Fn3071(m, aC, cr, cq, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn3049(m, bu)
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
	Fn3081(m, dO+60355, 583, dO+843)
	a = m.M
	Fn3245(m, ce, b+36, b+28, b+32)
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
	Fn3049(m, V)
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
	W = Fn3063(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bA = 586
	if W == 0 {
		al = bA
		goto d
	}
	qa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qb = m.G21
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
	bD = Fn3071(m, aD, cv, cu, 0)
	a = m.M
	Fn3049(m, bC)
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
	Fn3118(m, bD, j4, j4)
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
func Fn3811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	pM = m.G29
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
	pZ = m.G22
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	bD = Fn3608(m, p0, b+12, -2147483647)
	a = m.M
	if bD == et {
		g6 = et
		g7 = hv
		goto p
	}
	i = 0
	Fn3655(m, bD, i, i, i)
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
	Fn3622(m, pd+52040, V, pd+2194)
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
	pW = Fn3780(m, l2, bC)
	a = m.M
	es = pW
	goto az
aA:
	pU = m.Env.PyObject_RichCompare(m, l2, ht, int32(1))
	a = m.M
	pV = Fn3714(m, pU)
	a = m.M
	es = pV
	goto az
au:
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pS = m.G29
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
	pQ = Fn3714(m, pP)
	a = m.M
	er = pQ
	goto aB
cx:
	pN = m.G28
	if ho != pN {
		goto at
	}
	if l1 == bb {
		goto d
	}
	pO = Fn3780(m, l1, bb)
	a = m.M
	er = pO
	goto aB
cE:
	pT = m.G28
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
	p7 = m.G29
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
	rT = m.G29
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
	r1 = m.G21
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
	k = Fn3608(m, aC, dG, dF)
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
	qm = m.G29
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
	qb = Fn3714(m, qa)
	a = m.M
	eu = qb
	goto aV
cF:
	p8 = m.G28
	if hB != p8 {
		goto aC
	}
	if l1 == aw {
		b2 = aw
		goto aE
	}
	p9 = Fn3792(m, l1, aw)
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
	qg = m.G16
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
	hG = Fn3625(m, ev)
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
	qo = Fn3751(m, ew, l1, 0)
	a = m.M
	n = qo
	goto aU
cO:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qr = m.G29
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
	qA = m.G21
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
	q = Fn3608(m, bG, hO, hP)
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
	v = Fn3750(m, l1, ax)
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
	qu = m.G28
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
	qD = m.G16
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hY, qE)
	a = m.M
	if qF == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	hZ = Fn3625(m, eD)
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
	F = Fn3720(m, l1, q, h2)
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
	qH = m.G21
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
	d = Fn3608(m, ay, du, dt)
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
	j2 = Fn3749(m, J, l2, dD)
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
	qX = m.G21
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
	x = Fn3608(m, az, dx, dw)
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
	qK = m.G29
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
	qR = m.G29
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
	qO = Fn3714(m, qN)
	a = m.M
	eH = qO
	goto bl
dg:
	qL = m.G28
	if ih != qL {
		goto bj
	}
	qM = Fn3759(m, dv, d)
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
	qV = Fn3714(m, qU)
	a = m.M
	eI = qV
	goto bm
di:
	qS = m.G28
	if ij != qS {
		goto bk
	}
	if d == bL {
		G = d
		goto e
	}
	qT = Fn3764(m, d, bL)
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
	qY = m.G29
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
	rb = m.G29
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
	rk = m.G21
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
	bg = Fn3608(m, bR, iL, iK)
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
	q1 = m.G28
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
	q8 = m.G16
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, iC, q9)
	a = m.M
	if ra == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	iD = Fn3625(m, eM)
	a = m.M
	if iD == 0 {
		goto N
	}
	I = iD
	goto bo
dp:
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[44])))
	re = m.G28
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
	rr = m.G21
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
	bi = Fn3608(m, bT, i4, i5)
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
	J = Fn3749(m, l1, bi, ja)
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
	rn = m.G16
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = m.Env.PyErr_GivenExceptionMatches(m, iY, ro)
	a = m.M
	if rp == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	iZ = Fn3625(m, eQ)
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
	bj = Fn3749(m, d, d, jf)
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
	p = Fn3749(m, bj, H, jh)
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
	bk = Fn3749(m, F, y, jm)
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
	bl = Fn3720(m, v, bk, jo)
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
	ai = Fn3750(m, bl, J)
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
	bm = Fn3720(m, ai, aA, jz)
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
	ru = m.G16
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_GivenExceptionMatches(m, jx, rv)
	a = m.M
	if rw == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	jy = Fn3625(m, eT)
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
	rA = m.G29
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
	rC = Fn3751(m, eU, p, 0)
	a = m.M
	aq = rC
	goto bD
dP:
	K = Fn3750(m, bm, aq)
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
	rH = m.G29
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
	rS = m.G21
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
	bo = Fn3608(m, bY, jS, jT)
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
	jZ = Fn3742(m, ai, bo)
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
	rL = Fn3743(m, K, bW)
	a = m.M
	eV = rL
	goto bL
bG:
	rJ = m.Env.PyObject_RichCompare(m, K, bW, int32(5))
	a = m.M
	rK = Fn3714(m, rJ)
	a = m.M
	eV = rK
	goto bL
dQ:
	rI = m.G28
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
	rO = m.G16
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, jM, rP)
	a = m.M
	if rQ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	jN = Fn3625(m, eW)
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
	sY = m.G21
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
	D = Fn3608(m, aJ, dO, dN)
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
	lp = Fn3714(m, ln)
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
	rW = m.G29
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+100))
	rY = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, b2, l1, 2)
	a = m.M
	ln = rY
	goto bQ
cG:
	rU = m.G28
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
	nc = Fn3749(m, h, l2, dK)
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
	aE = Fn3720(m, aD, l1, lI)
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
	r4 = m.G16
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, lG, r5)
	a = m.M
	if r6 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	lH = Fn3625(m, fg)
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
	e = Fn3749(m, g, k, b8)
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
	r9 = m.G16
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, lN, sa)
	a = m.M
	if sb == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	lO = Fn3625(m, fh)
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
	se = m.G29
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
	bq = Fn3750(m, g, e)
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
	su = m.G21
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
	O = Fn3608(m, aH, dI, dH)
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
	bp = Fn3809(m, fj, l1, float64(1))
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
	si = Fn3714(m, sh)
	a = m.M
	fi = si
	goto b8
ej:
	sf = m.G28
	if lZ != sf {
		goto b4
	}
	if e == aG {
		fj = aG
		goto am
	}
	sg = Fn3780(m, e, aG)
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
	so = m.G16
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
	mb = Fn3625(m, fk)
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
	ss = m.G21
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
	bs = Fn3608(m, cc, mj, mi)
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
	sx = m.G29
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
	sE = m.G29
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
	sB = Fn3714(m, sA)
	a = m.M
	fq = sB
	goto cl
eA:
	sy = m.G28
	if mI != sy {
		goto cf
	}
	if e == bt {
		goto ch
	}
	sz = Fn3792(m, e, bt)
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
	sF = m.G28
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
	mP = Fn3799(m, O, bu)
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
	sN = m.G16
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, mU, sO)
	a = m.M
	if sP == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mV = Fn3625(m, fs)
	a = m.M
	if mV == 0 {
		goto bY
	}
	P = mV
	goto ci
eC:
	sQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	sR = m.G21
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
	bw = Fn3608(m, cj, m1, m0)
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
	m9 = Fn3799(m, O, bw)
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
	sU = m.G16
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
	nJ = Fn3625(m, fO)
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
	sZ = m.G29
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
	s8 = m.G21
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
	bA = Fn3608(m, co, n2, n1)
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
	s2 = m.G28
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
	oc = Fn3749(m, bB, l2, ob)
	a = m.M
	if oc != 0 {
		goto eT
	}
	od = 715
	oe = bB
	of = ob
	goto d4
}
func Fn6493(m *base.Module, l0 int32) int32 {
	a := m.M
	var kM, b, kN, dH, kO, kP, kQ, dI, dJ, cv, cL, dK, dL, dM, dN, dO int32
	var dP, cM, kR, kS, kT, kU, cN, dQ, cO, dR, kV, dS, cP, kW, dT, kX int32
	var dU, dV, dW, dX, dY, dZ, d0, cQ, G, bJ, d1, d2, cR, kY, kZ, aT int32
	var cw, aA, k0, k1, d3, d4, k2, d5, d6, cS, bK, k3, k4, cT, cx, cU int32
	var cV, cy, cz, cW, cX, cA, cY, k5, k6, d7, d8, cB, k7, cC, d9, ea int32
	var k8, eb, ec, cZ, cD, ed, k9, ee, ef, c0, c1, eg, eh, ei, ej, ek int32
	var c2, el, em, la, lb, lc, en, ld, eo, le, ep, bL, eq, er, es, et int32
	var lf, lg, c3, lh, li, lj, eu, ev, ew, ex, ey, ez, eA, lk, ll, lm int32
	var ln, eB, lo, bM, bN, eC, eD, eE, eF, eG, lp, eH, lq, lr, c4, ls int32
	var eI, eJ, eK, c5, eL, eM, c6, eN, eO, eP, eQ, lt, lu, lv, c7, lw int32
	var lx, ly, lz, c8, lA, lB, eR, lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, lP, lQ, aU, lR, aV, lS, lT, lU, lV, lW, aW, bO int32
	var lX, lY, lZ, l1, c9, eS, aX, l2, l3, l4, eT, eU, eV, eW, eX, eY int32
	var l5, l6, aB, eZ, l7, e0, aY, e1, l8, l9, ma, e2, e3, e4, e5, da int32
	var mb, mc, md, V, e6, e7, cE, e8, aZ, e9, me, mf, mg, fa, fb, a0 int32
	var fc, mh, mi, mj, fd, fe, ff, fg, cF, mk, ml, a1, fh, mm, mn, mo int32
	var fi, fj, fk, mp, mq, aC, fl, mr, fm, a2, fn, ms, mt, mu, fo, fp int32
	var fq, fr, db, mv, mw, mx, W, fs, ft, cG, fu, a3, fv, my, mz, mA int32
	var fw, fx, a4, fy, mB, mC, mD, fz, fA, fB, fC, fD, mE, mF, aD, fE int32
	var mG, fF, a5, fG, mH, mI, mJ, fH, fI, fJ, fK, bP, mK, mL, mM, mN int32
	var t, bQ, fL, fM, fN, fO, X, fP, a6, fQ, mO, mP, mQ, fR, fS, a7 int32
	var fT, mR, mS, mT, fU, fV, a8, fW, mU, mV, mW, fX, fY, a9, fZ, mX int32
	var mY, mZ, f0, f1, ba, f2, m0, m1, m2, f3, f4, f5, f6, m3, m4, L int32
	var as, aE, m5, m6, bb, ac, f7, f8, m7, m8, aF, m9, na, bc, bd, f9 int32
	var ga, gb, gc, be, gd, ge, gf, gg, bf, gh, gi, gj, gk, dc, gl, nb int32
	var nc, nd, gm, gn, ne, nf, N, ng, nh, aG, ni, nj, bg, ad, gp, gq int32
	var gr, gs, nk, nl, aH, gt, dd, gu, nm, nn, bh, bi, gv, gw, gx, gy int32
	var bj, gz, gA, gB, gC, bk, gD, gE, gF, gG, bl, gH, no, np, nq, gI int32
	var gJ, nr, ns, O, bm, nt, nu, at, nv, nw, bn, gK, nx, bo, gL, gM int32
	var bp, gN, gO, gP, gQ, ny, bq, gR, gS, nz, br, de, df, dg, gT, gU int32
	var gV, bs, gW, gX, gY, gZ, dh, g0, nA, nB, nC, g1, g2, nD, nE, H int32
	var g3, nF, nG, bt, g4, g5, g6, nH, Y, g7, g8, di, nI, nJ, au, nK int32
	var nL, bu, g9, ha, hb, hc, hd, nM, bv, he, hf, bw, hg, hh, hi, hj int32
	var hk, hl, hm, hn, ho, hp, bx, hq, hr, hs, ht, by, hu, hv, hw, hx int32
	var hy, hz, hA, nN, nO, nP, hB, hC, hD, nQ, nR, bR, nS, nT, bz, hE int32
	var hF, dj, hG, nU, nV, nW, hH, hI, nX, nY, bA, v, hJ, hK, hL, r int32
	var hM, hN, hO, hP, s, dk, hQ, nZ, n0, q, hR, hS, n1, n2, hT, hU int32
	var dl, w, bB, I, hV, hW, n3, n4, n5, hX, hY, n6, n7, n8, hZ, h0 int32
	var n9, oa, ob, cH, bS, oc, od, oe, of, Z, og, oh, bT, oi, oj, ok int32
	var h1, ol, om, h2, h3, h4, h5, cI, ae, h6, h7, h8, on, oo, op, dm int32
	var bU, oq, or, os, ot, af, ou, bV, ov, ow, ox, h9, oy, oz, ia, ib int32
	var ic, oA, oB, av, oC, id, ie, ig, ih, oD, oE, oF, ii, ij, ik, il int32
	var im, in, io, ip, dn, do, oG, iq, oH, l, bC, J, ir, is, oI, oJ int32
	var oK, it, iu, oL, oM, oN, iv, iw, oO, oP, oQ, cJ, bW, oR, oS, oT int32
	var oU, aa, oV, oW, dp, ix, bX, oX, oY, oZ, iy, o0, o1, iz, iA, iB int32
	var iC, aI, y, iD, iE, o2, o3, o4, iF, iG, o5, o6, o7, iH, iI, o8 int32
	var o9, pa, iJ, iK, pb, pc, pd, dq, bY, pe, pf, pg, ph, ag, pi, bZ int32
	var pj, pk, pl, iL, pm, pn, iM, iN, iO, iP, bD, K, iQ, iR, po, pp int32
	var pq, iS, iT, pr, ps, pt, iU, iV, pu, pv, pw, dr, b0, px, py, pz int32
	var pA, ah, pB, b1, pC, pD, pE, iW, pF, pG, iX, iY, iZ, i0, i1, pH int32
	var pI, i2, pJ, aJ, pK, i3, i4, pL, pM, pN, i5, i6, i7, i8, pO, pP int32
	var bE, ds, i9, x, ja, jb, jc, o, jd, je, p, jf, jg, jh, pQ, n int32
	var ji, pR, pS, jj, jk, ai, u, jl, jm, pT, pU, pV, jn, jo, pW, pX int32
	var pY, jp, jq, pZ, p0, p1, jr, js, p2, p3, p4, jt, ju, p5, p6, p7 int32
	var jv, jw, p8, p9, qa, dt, b2, qb, qc, qd, qe, ab, qf, qg, du, jx int32
	var b3, qh, qi, qj, jy, qk, ql, jz, jA, jB, jC, aK, z, jD, jE, qm int32
	var qn, qo, jF, jG, qp, qq, qr, jH, jI, qs, qt, qu, jJ, jK, qv, qw int32
	var qx, jL, b4, qy, qz, qA, qB, aj, qC, b5, qD, qE, qF, jM, qG, qH int32
	var jN, jO, jP, jQ, qI, qJ, aL, qK, jR, jS, qL, qM, qN, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, bF, j1, j2, qO, qP, qQ, j3, j4, dv, dw, dx int32
	var dy, ak, al, am, an, j5, j6, j7, j8, j9, ka, kb, kc, dz, dA, dB int32
	var dC, kd, ke, kf, kg, b6, b7, b8, b9, ca, kh, A, B, C, D, ao int32
	var ap, aq, ar, ki, kj, kk, kl, km, kn, E, F, bG, bH, bI, ko, cb int32
	var cc, cd, ce, cf, kp, f, g, h, i, e, j, k, kq, kr, P, Q int32
	var R, S, T, U, ks, kt, cg, ch, ci, cj, ck, aM, aN, aO, aP, aQ int32
	var ku, kv, cl, cm, cn, co, aw, ax, ay, az, kw, kx, cp, cq, cr, cs int32
	var ct, cu, ky, kz, aR, aS, kA, kB, kC, qR, qS, qT, dD, dE, kD, kE int32
	var kF, kG, c, d, qU, kH, qV, qW, dF, kI, cK, qX, kJ, kK, qY, qZ int32
	var q0, q1, q2, q3, kL, dG int32
	var q4, q5, q6 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = kV, og, oh, ou, oC, oV, pi, pB, pK, qf, qC, qK
	kM = m.G0
	b = kM - 256
	m.G0 = b
	kN = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[56])))
	if dH == 0 {
		goto bo
	}
	if dH != l0 {
		goto bp
	}
	dG = 0
E:
	m.G0 = b + 256
	return dG
bo:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI + 1
bq:
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[56]))) = l0
	cv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[57]))) = cv
	cL = 0
	if cv != 0 {
		goto br
	}
	c = cL
	d = 1
a:
	qU = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[56])))
	if kH == 0 {
		goto bs
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[57])))
	if c^1|base.B2i32(qW == 0) != 0 {
		cK = kH
		goto bt
	}
	dF = m.G1
	Fn6522(m, dF+55691, d, dF+2465)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[56])))
	if kI == 0 {
		goto i
	}
	cK = kI
bt:
	qX = m.G1
	*(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[56]))) = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kJ {
		goto i
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kK
	if kK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
i:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[56])))
	if q3 != 0 {
		goto bu
	}
	kL = -1
bv:
	dG = kL
	goto E
bp:
	kO = m.G1
	kP = m.G6
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+103312)
	a = m.M
	dG = -1
	goto E
br:
	dK = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dK + 1
bw:
	dL = m.G1
	dM = m.Env.PyImport_AddModuleRef(m, dL+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58]))) = dM
	if dM == 0 {
		c = cL
		d = 1
		goto a
	}
	dN = m.G1
	dO = m.Env.PyImport_AddModuleRef(m, dN+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[59]))) = dO
	if dO == 0 {
		c = cL
		d = 1
		goto a
	}
	dP = 0
	cM = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[56])))
	kS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[58])))
	kT = m.Env.PyObject_SetAttrString(m, kR, cM+84169, kS)
	a = m.M
	if !(dP <= kT) {
		c = dP
		d = 1
		goto a
	}
	kU = m.G7
	cN = *(*int32)(unsafe.Add(a, uint32(kU)))
	if cN&-65536 == 51314688 {
		goto bx
	}
	dQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cN)>>(uint(dQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO + 55696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO + 46433
	dR = b + 48
	kV = m.Env.PyOS_snprintf(m, dR, int32(200), cO+68343, b+dQ)
	a = m.M
	dS = 1
	cP = 0
	kW = m.Env.PyErr_WarnEx(m, cP, dR, dS)
	a = m.M
	if kW < cP {
		c = cP
		d = dS
		goto a
	}
bx:
	dT = 0
	kX = m.G1
	dU = m.Env.PyTuple_New(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[60]))) = dU
	if dU == 0 {
		c = dT
		d = 1
		goto a
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, dW+104833, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[61]))) = dX
	if dX == 0 {
		c = dV
		d = 1
		goto a
	}
	dY = 0
	dZ = m.G1
	d0 = m.Env.PyUnicode_FromStringAndSize(m, dZ+104833, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[62]))) = d0
	if d0 == 0 {
		c = dY
		d = 1
		goto a
	}
	cQ = 0
	G = m.Env.PyBytes_FromStringAndSize(m, cQ, int32(2823))
	a = m.M
	if G == cQ {
		c = cQ
		d = 1
		goto a
	}
	bJ = G + 16
	d1 = 0
	d2 = d1
	cR = d1
by:
	kY = m.G1
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+444368+cR))))
	aT = d2
	cw = kZ | 65280
	aA = cR + 1
bz:
	if cw&1 == 0 {
		goto bA
	}
	k0 = m.G1
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0+444368+aA))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+aT))) = uint8(k1)
	d3 = 1
	cy = aT + d3
	cz = aA + d3
bB:
	if 2823 <= uint32(cy) {
		goto bC
	}
	if cw&512 == 0 {
		d2 = cy
		cR = cz
		goto by
	}
	aT = cy
	cw = int32(uint32(cw) >> 1)
	aA = cz
	goto bz
bC:
	if cz != 1695 {
		goto bD
	}
	cW = 0
	cX = cW
	cA = cW
	cY = cW
bE:
	k5 = m.G1
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(k5+443616+cA))))
	d7 = k6 & 511
	d8 = 0
	cB = m.Env.PyUnicode_DecodeUTF8(m, bJ+cX, d7, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	if cB == d8 {
		cC = cB
		goto F
	}
	if uint32(cY) < 23 {
		cC = cB
		goto F
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cC = k7
F:
	if cC != 0 {
		goto bF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d9 {
		goto G
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ea
	if ea != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	c = 0
	d = 1
	goto a
bA:
	d4 = aA + 2
	k2 = m.G1
	d5 = k2 + 444368 + aA
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d5))))
	cS = d6 & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d5+1))))
	if d6 <= -1 {
		goto bG
	}
	cT = d4
	cx = bK
	cU = cS
H:
	cV = cx + 3
	if cV == 0 {
		goto bH
	}
	base.MemoryCopy(m, bJ+aT, bJ+(aT-(cU+cx))+-3, cV)
bH:
	cy = cV + aT
	cz = cT
	goto bB
bG:
	if !(base.I32_extend8_s(bK) < 0) {
		cT = d4
		cx = bK & 31
		cU = bK<<2&384 + cS
		goto H
	}
	k3 = m.G1
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3+444368+aA+2))))
	cT = aA + 3
	cx = k4
	cU = bK<<7&16256 + cS
	goto H
I:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	c = kF
	d = kG
	goto a
bD:
	qR = m.G1
	qS = m.G6
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetString(m, qT, qR+67512)
	a = m.M
	dD = 0
	dE = 1
	kD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kD {
		c = dD
		d = dE
		goto a
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kE
	if kE != 0 {
		c = dD
		d = dE
		goto a
	}
	kF = dD
	kG = dE
	goto I
bI:
	cZ = eb
	cD = -52
bJ:
	ed = m.G1
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ed+444304+cD+52))))
	ee = k9 & 127
	ef = m.Env.PyBytes_FromStringAndSize(m, bJ+cZ, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed+931060+cD+972))) = ef
	if ef != 0 {
		goto bK
	}
	c0 = 0
	c1 = 1
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		c = c0
		d = c1
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh == 0 {
		kF = c0
		kG = c1
		goto I
	}
	c = c0
	d = c1
	goto a
bF:
	k8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k8+931060+cA+240))) = cC
	eb = cX + d7
	ec = cY + 1
	if ec != 170 {
		cX = eb
		cA = cA + 4
		cY = ec
		goto bE
	}
	goto bI
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto J
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	c2 = 240
bM:
	el = 0
	em = 1
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la+931060+c2)))
	lc = m.Env.PyObject_Hash(m, lb)
	a = m.M
	if lc == -1 {
		c = el
		d = em
		goto a
	}
	en = c2 + 4
	if en != 972 {
		c2 = en
		goto bM
	}
	ld = m.G1
	eo = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[63]))) = eo
	if eo == 0 {
		c = el
		d = em
		goto a
	}
	le = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = le
	ep = 1
	bL = m.Env.PyTuple_Pack(m, ep, b)
	a = m.M
	if bL == 0 {
		goto bN
	}
	eq = m.G1
	er = Fn6494(m, 0, eq+772352, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[64]))) = er
	es = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < es {
		c3 = er
		goto bO
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = et
	if et != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bP:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[64])))
	c3 = lg
bO:
	if c3 != 0 {
		eu = c3
		goto K
	}
bN:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto bQ
	}
	c = 1
	d = ep
	goto a
bK:
	ei = cD + 4
	if ei != 0 {
		cZ = cZ + ee
		cD = ei
		goto bJ
	}
	goto bL
K:
	ev = m.G1
	ew = 0
	ex = Fn6494(m, eu, ev+772440, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[65]))) = ex
	if ex == ew {
		goto bR
	}
	ey = m.G1
	ez = 0
	eA = Fn6494(m, ez, ey+772460, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[66]))) = eA
	if eA != 0 {
		goto bS
	}
bR:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto c
	}
bS:
	ll = m.Env.PyErr_Occurred(m)
	a = m.M
	if ll != 0 {
		goto c
	}
	lm = m.Env.PyErr_Occurred(m)
	a = m.M
	if lm != 0 {
		goto c
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		goto c
	}
	eB = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eB == 0 {
		goto o
	}
	lo = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, lo+94257, int32(9))
	a = m.M
	if bM == 0 {
		goto o
	}
	bN = m.Env.PyObject_GetItem(m, eB, bM)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if bN == 0 {
		goto o
	}
	eE = m.Env.PyObject_IsTrue(m, bN)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
M:
	if eE == -1 {
		goto o
	}
	lp = m.G1
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[67]))) = eE
bT:
	c4 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[64])))
	eI = 0
	eJ = Fn6494(m, ls, c4+773040, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[68]))) = eJ
	if eJ == eI {
		goto t
	}
	eK = m.G1
	c5 = 0
	eL = Fn6494(m, c5, eK+773060, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[69]))) = eL
	if eL == c5 {
		goto t
	}
	eM = m.G1
	c6 = 0
	eN = Fn6494(m, c6, eM+773080, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[70]))) = eN
	if eN == c6 {
		goto t
	}
	eO = m.G1
	eP = 0
	eQ = Fn6494(m, eP, eO+773100, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[71]))) = eQ
	if eQ != 0 {
		goto bU
	}
t:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt != 0 {
		goto c
	}
bU:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[72])))
	if lv == 0 {
		goto bV
	}
	c7 = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[56])))
	lx = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[73])))
	ly = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[74])))
	lz = m.Env.PyObject_SetAttr(m, lw, lx, ly)
	a = m.M
	if lz < 0 {
		goto c
	}
bV:
	c8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c8 == 0 {
		goto c
	}
	lA = m.G1
	lB = m.Env.PyDict_GetItemString(m, c8, lA+55696)
	a = m.M
	if lB != 0 {
		goto bW
	}
	eR = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[56])))
	lD = m.Env.PyDict_SetItemString(m, c8, eR+55696, lC)
	a = m.M
	if lD < 0 {
		goto c
	}
bW:
	lE = Fn6495(m)
	a = m.M
	if lE < 0 {
		goto c
	}
	lF = Fn6496(m)
	a = m.M
	if lF < 0 {
		goto c
	}
	lG = Fn6497(m)
	a = m.M
	if lG < 0 {
		goto c
	}
	lH = Fn6498(m)
	a = m.M
	if lH < 0 {
		goto c
	}
	lI = Fn6499(m)
	a = m.M
	if lI < 0 {
		goto c
	}
	lJ = Fn6500(m)
	a = m.M
	if lJ < 0 {
		goto c
	}
	lK = Fn6501(m)
	a = m.M
	if lK < 0 {
		goto c
	}
	lL = Fn6502(m)
	a = m.M
	if lL < 0 {
		goto c
	}
	lM = Fn6503(m)
	a = m.M
	if lM < 0 {
		goto c
	}
	lN = Fn6504(m)
	a = m.M
	if lN < 0 {
		goto c
	}
	lO = Fn6505(m)
	a = m.M
	if lO < 0 {
		goto c
	}
	lP = Fn6506(m)
	a = m.M
	if lP < 0 {
		goto c
	}
	lQ = Fn6507(m)
	a = m.M
	if lQ < 0 {
		goto c
	}
	aU = 1
	lR = Fn6508(m)
	a = m.M
	if 0 <= lR {
		goto bX
	}
	c = aU
	d = 1
	goto a
bQ:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[64])))
	eu = lj
	goto K
c:
	kC = 1
	c = kC
	d = kC
	goto a
o:
	eH = 1
	lq = m.G1
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[67]))) = eH
	lr = m.Env.PyErr_Occurred(m)
	a = m.M
	if lr == 0 {
		goto bT
	}
	c = 1
	d = eH
	goto a
bX:
	aV = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lS
	q4 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q4
	lT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	aW = Fn6509(m, lW, b+48, 6)
	a = m.M
	if aW == 0 {
		c = aU
		d = 3
		goto a
	}
	bO = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lX
	q5 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q5
	lY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	c9 = 0
bY:
	eS = *(*int32)(unsafe.Add(a, uint32(b+48+c9)))
	aX = Fn6510(m, aW, eS)
	a = m.M
	if aX == 0 {
		goto N
	}
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	l4 = m.Env.PyDict_SetItem(m, l3, eS, aX)
	a = m.M
	if l4 < 0 {
		goto N
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
O:
	eV = c9 + 4
	if eV != 24 {
		c9 = eV
		goto bY
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
P:
	eY = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[82])))
	aB = Fn6509(m, l6, b+48, 1)
	a = m.M
	if aB != 0 {
		goto bZ
	}
	c = 1
	d = 4
	goto a
p:
	if aS == 0 {
		c = aU
		d = aR
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kA {
		c = aU
		d = aR
		goto a
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kB
	if kB != 0 {
		c = aU
		d = aR
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aU
	d = aR
	goto a
u:
	ky = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ky {
		aR = cs
		aS = cu
		goto p
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kz
	if kz != 0 {
		aR = cs
		aS = cu
		goto p
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	aR = cs
	aS = cu
	goto p
q:
	if cq == 0 {
		aR = cp
		aS = cr
		goto p
	}
	cs = cp
	ct = cq
	cu = cr
	goto u
j:
	kw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kw {
		cp = aw
		cq = ax
		cr = ay
		goto q
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kx
	if kx != 0 {
		cp = aw
		cq = ax
		cr = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	cp = aw
	cq = ax
	cr = ay
	goto q
r:
	if co == 0 {
		cp = cl
		cq = cm
		cr = cn
		goto q
	}
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto j
l:
	ku = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ku {
		cl = aM
		cm = aN
		cn = aP
		co = aQ
		goto r
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kv
	if kv != 0 {
		cl = aM
		cm = aN
		cn = aP
		co = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	cl = aM
	cm = aN
	cn = aP
	co = aQ
	goto r
s:
	if ci == 0 {
		cl = cg
		cm = ch
		cn = cj
		co = ck
		goto r
	}
	aM = cg
	aN = ch
	aO = ci
	aP = cj
	aQ = ck
	goto l
f:
	ks = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ks {
		cg = Q
		ch = R
		ci = S
		cj = T
		ck = U
		goto s
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kt
	if kt != 0 {
		cg = Q
		ch = R
		ci = S
		cj = T
		ck = U
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cg = Q
	ch = R
	ci = S
	cj = T
	ck = U
	goto s
b:
	kq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kq {
		goto Q
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kr
	if kr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if f == 0 {
		cg = g
		ch = h
		ci = i
		cj = j
		ck = k
		goto s
	}
	P = f
	Q = g
	R = h
	S = i
	T = j
	U = k
	goto f
m:
	kp = 0
	f = kp
	g = cb
	h = cc
	i = kp
	e = cd
	j = ce
	k = cf
	goto b
k:
	ko = 0
	cb = bG
	cc = ko
	cd = bH
	ce = bI
	cf = ko
	goto m
d:
	bG = E
	bH = F
	bI = 0
	goto k
R:
	kn = 0
	f = ki
	g = kj
	h = kk
	i = kn
	e = kl
	j = km
	k = kn
	goto b
g:
	ki = ao
	kj = ap
	kk = aq
	kl = ar
	km = 0
	goto R
e:
	ki = A
	kj = B
	kk = 0
	kl = C
	km = D
	goto R
n:
	kh = 0
	f = kh
	g = b6
	h = b7
	i = b8
	e = b9
	j = ca
	k = kh
	goto b
S:
	aw = 15
	ax = N
	ay = 0
	az = kg
	goto j
T:
	kf = 0
	P = O
	Q = bm
	R = ke
	S = kf
	T = bl
	U = kf
	goto f
v:
	kd = 0
	P = dz
	Q = dA
	R = kd
	S = dB
	T = kd
	U = dC
	goto f
U:
	f = q
	g = 21
	h = 0
	i = kb
	e = r
	j = kc
	k = s
	goto b
V:
	ka = 0
	f = j5
	g = j6
	h = ka
	i = ka
	e = j7
	j = j8
	k = j9
	goto b
h:
	cb = ak
	cc = 0
	cd = al
	ce = am
	cf = an
	goto m
w:
	cb = dv
	cc = dw
	cd = dx
	ce = 0
	cf = dy
	goto m
N:
	A = aX
	B = 3
	C = aW
	D = 0
	goto e
bZ:
	eZ = 4
	l7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[81])))
	aY = Fn6510(m, aB, e0)
	a = m.M
	if aY == 0 {
		E = eZ
		F = aB
		goto d
	}
	e1 = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[57])))
	ma = m.Env.PyDict_SetItem(m, l9, e0, aY)
	a = m.M
	if ma < e1 {
		ao = aY
		ap = eZ
		aq = e1
		ar = aB
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e4 {
		goto X
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5
	if e5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	da = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	V = Fn6509(m, md, b+48, 2)
	a = m.M
	if V == 0 {
		c = 1
		d = 5
		goto a
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[84])))
	cE = 5
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[83])))
	aZ = Fn6510(m, V, e8)
	a = m.M
	if aZ == 0 {
		E = cE
		F = V
		goto d
	}
	e9 = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[57])))
	mg = m.Env.PyDict_SetItem(m, mf, e8, aZ)
	a = m.M
	if mg < e9 {
		A = aZ
		B = cE
		C = V
		D = e9
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto Y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Y:
	a0 = Fn6510(m, V, e7)
	a = m.M
	if a0 == 0 {
		E = cE
		F = V
		goto d
	}
	fc = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[57])))
	mj = m.Env.PyDict_SetItem(m, mi, e7, a0)
	a = m.M
	if mj < fc {
		ao = a0
		ap = cE
		aq = fc
		ar = V
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto Z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Z:
	ff = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ff {
		goto aa
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fg
	if fg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	cF = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[86])))
	a1 = Fn6509(m, ml, cF, cF)
	a = m.M
	if a1 == 0 {
		c = 1
		d = 7
		goto a
	}
	fh = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[57])))
	mn = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, a1)
	a = m.M
	if !(0 <= mo) {
		bG = 7
		bH = a1
		bI = cF
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ab:
	fk = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[88])))
	aC = Fn6509(m, mq, b+48, 1)
	a = m.M
	if aC == 0 {
		c = 1
		d = 9
		goto a
	}
	fl = 9
	mr = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[87])))
	a2 = Fn6510(m, aC, fm)
	a = m.M
	if a2 == 0 {
		bG = fl
		bH = aC
		bI = cF
		goto k
	}
	fn = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[57])))
	mu = m.Env.PyDict_SetItem(m, mt, fm, a2)
	a = m.M
	if mu < fn {
		ao = a2
		ap = fl
		aq = fn
		ar = aC
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto ac
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ac:
	fq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	db = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[91])))
	W = Fn6509(m, mx, b+48, 2)
	a = m.M
	if W == 0 {
		c = 1
		d = 10
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[90])))
	cG = 10
	fu = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[89])))
	a3 = Fn6510(m, W, fu)
	a = m.M
	if a3 == 0 {
		E = cG
		F = W
		goto d
	}
	fv = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[57])))
	mA = m.Env.PyDict_SetItem(m, mz, fu, a3)
	a = m.M
	if mA < fv {
		A = a3
		B = cG
		C = W
		D = fv
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fw {
		goto ae
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fx
	if fx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ae:
	a4 = Fn6510(m, W, ft)
	a = m.M
	if a4 == 0 {
		E = cG
		F = W
		goto d
	}
	fy = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[57])))
	mD = m.Env.PyDict_SetItem(m, mC, ft, a4)
	a = m.M
	if mD < fy {
		ao = a4
		ap = cG
		aq = fy
		ar = W
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	fD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[93])))
	aD = Fn6509(m, mF, b+48, 1)
	a = m.M
	if aD == 0 {
		c = 1
		d = 11
		goto a
	}
	fE = 11
	mG = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[92])))
	a5 = Fn6510(m, aD, fF)
	a = m.M
	if a5 == 0 {
		E = fE
		F = aD
		goto d
	}
	fG = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[57])))
	mJ = m.Env.PyDict_SetItem(m, mI, fF, a5)
	a = m.M
	if mJ < fG {
		ao = a5
		ap = fE
		aq = fG
		ar = aD
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fH {
		goto ah
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fI
	if fI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ah:
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	bP = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	q6 = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = q6
	mN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[98])))
	t = Fn6509(m, mN, b+48, 5)
	a = m.M
	if t == 0 {
		c = 1
		d = 12
		goto a
	}
	bQ = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[99])))
	fM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	fN = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[96])))
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	X = 12
	fP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[94])))
	a6 = Fn6510(m, t, fP)
	a = m.M
	if a6 == 0 {
		E = X
		F = t
		goto d
	}
	fQ = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[57])))
	mQ = m.Env.PyDict_SetItem(m, mP, fP, a6)
	a = m.M
	if mQ < fQ {
		A = a6
		B = X
		C = t
		D = fQ
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto aj
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aj:
	a7 = Fn6510(m, t, fO)
	a = m.M
	if a7 == 0 {
		E = X
		F = t
		goto d
	}
	fT = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[57])))
	mT = m.Env.PyDict_SetItem(m, mS, fO, a7)
	a = m.M
	if mT < fT {
		A = a7
		B = X
		C = t
		D = fT
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fU {
		goto ak
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fV
	if fV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	a8 = Fn6510(m, t, fN)
	a = m.M
	if a8 == 0 {
		E = X
		F = t
		goto d
	}
	fW = 0
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[57])))
	mW = m.Env.PyDict_SetItem(m, mV, fN, a8)
	a = m.M
	if mW < fW {
		A = a8
		B = X
		C = t
		D = fW
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	a9 = Fn6510(m, t, fM)
	a = m.M
	if a9 == 0 {
		E = X
		F = t
		goto d
	}
	fZ = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[57])))
	mZ = m.Env.PyDict_SetItem(m, mY, fM, a9)
	a = m.M
	if mZ < fZ {
		A = a9
		B = X
		C = t
		D = fZ
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f0 {
		goto am
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f1
	if f1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
am:
	ba = Fn6510(m, t, fL)
	a = m.M
	if ba == 0 {
		E = X
		F = t
		goto d
	}
	f2 = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[57])))
	m2 = m.Env.PyDict_SetItem(m, m1, fL, ba)
	a = m.M
	if m2 < f2 {
		ao = ba
		ap = X
		aq = f2
		ar = t
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f3 {
		goto an
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f4
	if f4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
an:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f5 {
		goto ao
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f6
	if f6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[77])))
	L = Fn6511(m, m4)
	a = m.M
	if L == 0 {
		c = 1
		d = 14
		goto a
	}
	as = 0
	aE = 14
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[90])))
	bb = Fn6511(m, m6)
	a = m.M
	if bb == as {
		bG = aE
		bH = L
		bI = as
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	ac = Fn6512(m, b+48, 1)
	a = m.M
	if ac == 0 {
		A = bb
		B = aE
		C = L
		D = as
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f7 {
		goto ap
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f8
	if f8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ap:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[100])))
	aF = Fn6511(m, m8)
	a = m.M
	if aF == 0 {
		b6 = aE
		b7 = 0
		b8 = ac
		b9 = L
		ca = as
		goto n
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[92])))
	bc = Fn6511(m, na)
	a = m.M
	if bc != 0 {
		goto b0
	}
	hg = aF
	hh = aE
	hi = 0
	hj = ac
	hk = L
	hl = as
b1:
	f = hg
	g = hh
	h = hi
	i = hj
	e = hk
	j = hl
	k = 0
	goto b
b2:
	hm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hm {
		goto aq
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hn
	if hn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	ho = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ho {
		goto ar
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hp
	if hp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	bx = Fn6514(m, Y, bw)
	a = m.M
	if bx != 0 {
		goto b3
	}
	dz = Y
	dA = 17
	dB = H
	dC = bw
	goto v
b0:
	bd = Fn6513(m, aF, bc)
	a = m.M
	if bd == 0 {
		f = aF
		g = aE
		h = 0
		i = ac
		e = L
		j = as
		k = bc
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f9 {
		goto as
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ga
	if ga != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	gb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gb {
		goto at
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gc
	if gc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	be = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if be == 0 {
		b6 = aE
		b7 = bd
		b8 = ac
		b9 = L
		ca = as
		goto n
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		goto av
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gg
	if gg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
av:
	bf = Fn6513(m, L, be)
	a = m.M
	if bf == 0 {
		ak = aE
		al = L
		am = as
		an = be
		goto h
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto aw
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	gj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ax:
	dc = 0
	gl = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[57])))
	nc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[101])))
	nd = m.Env.PyDict_SetItem(m, nb, nc, bf)
	a = m.M
	if !(dc <= nd) {
		cs = 14
		ct = bf
		cu = dc
		goto u
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		goto ay
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ay:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[77])))
	N = Fn6511(m, nf)
	a = m.M
	if N == 0 {
		c = 1
		d = 15
		goto a
	}
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[90])))
	aG = Fn6511(m, nh)
	a = m.M
	if aG == 0 {
		cs = 15
		ct = N
		cu = dc
		goto u
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[101])))
	bg = Fn6511(m, nj)
	a = m.M
	if bg == 0 {
		kg = aG
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	ad = Fn6512(m, b+48, 2)
	a = m.M
	if ad == 0 {
		cb = 15
		cc = N
		cd = bg
		ce = 0
		cf = aG
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gp {
		goto az
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gq
	if gq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	gr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aA:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[100])))
	aH = Fn6511(m, nl)
	a = m.M
	if aH == 0 {
		gt = 0
		aM = 15
		aN = N
		aO = ad
		aP = gt
		aQ = gt
		goto l
	}
	dd = 0
	gu = 15
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[92])))
	bh = Fn6511(m, nn)
	a = m.M
	if bh == dd {
		b6 = gu
		b7 = N
		b8 = ad
		b9 = aH
		ca = dd
		goto n
	}
	bi = Fn6513(m, aH, bh)
	a = m.M
	if bi == 0 {
		f = 0
		g = gu
		h = N
		i = ad
		e = aH
		j = dd
		k = bh
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	gx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bj != 0 {
		goto b4
	}
	g9 = bi
	ha = 15
	hb = N
	hc = ad
b5:
	hd = 0
	P = g9
	Q = ha
	R = hb
	S = hc
	T = hd
	U = hd
	goto f
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	nM = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nM
	bv = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bv != 0 {
		goto b7
	}
	P = Y
	Q = di
	R = au
	S = H
	T = 0
	U = bu
	goto f
b4:
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto aD
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gA
	if gA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	gB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gB {
		goto aE
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gC
	if gC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aE:
	bk = Fn6513(m, N, bj)
	a = m.M
	if bk == 0 {
		kg = bj
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gD {
		goto aF
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gE
	if gE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	gF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gF {
		goto aG
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gG
	if gG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	bl = 0
	gH = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[57])))
	np = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[102])))
	nq = m.Env.PyDict_SetItem(m, no, np, bk)
	a = m.M
	if bl <= nq {
		goto b8
	}
	de = bk
	df = 15
	dg = 0
aH:
	gT = 0
	P = de
	Q = df
	R = gT
	S = dg
	T = bl
	U = gT
	goto f
b9:
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		goto aI
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gV
	if gV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aI:
	bs = Fn6513(m, O, br)
	a = m.M
	if bs == 0 {
		ke = br
		goto T
	}
	gW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gW {
		goto aJ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gX
	if gX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	gY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gY {
		goto aK
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gZ
	if gZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aK:
	dh = 0
	g0 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[57])))
	nB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[103])))
	nC = m.Env.PyDict_SetItem(m, nA, nB, bs)
	a = m.M
	if dh <= nC {
		goto ca
	}
	g4 = 16
	g5 = bs
cb:
	g6 = 0
	aM = g4
	aN = g6
	aO = g5
	aP = dh
	aQ = g6
	goto l
b8:
	gI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gI {
		goto aL
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gJ
	if gJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aL:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[75])))
	O = Fn6511(m, ns)
	a = m.M
	if O == 0 {
		c = 1
		d = 16
		goto a
	}
	bm = 16
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[79])))
	at = Fn6511(m, nu)
	a = m.M
	if at == 0 {
		de = O
		df = bm
		dg = 0
		goto aH
	}
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[83])))
	bn = Fn6511(m, nw)
	a = m.M
	if bn == 0 {
		gK = 0
		P = O
		Q = bm
		R = gK
		S = gK
		T = bl
		U = at
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	nx = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nx
	bo = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bo == 0 {
		P = O
		Q = bm
		R = bn
		S = 0
		T = bl
		U = at
		goto f
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aM:
	bp = Fn6513(m, at, bo)
	a = m.M
	if bp == 0 {
		P = O
		Q = bm
		R = 0
		S = bo
		T = bl
		U = at
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gN {
		goto aN
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gO
	if gO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	gP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gP {
		goto aO
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gQ
	if gQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aO:
	ny = m.G35
	bq = m.Env.PyNumber_Or(m, ny, bp)
	a = m.M
	if bq == 0 {
		ke = bp
		goto T
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gR {
		goto aP
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gS
	if gS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aP:
	nz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	br = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if br != 0 {
		goto b9
	}
	de = O
	df = bm
	dg = bq
	goto aH
cc:
	nH = m.G77
	Y = m.Env.PyNumber_Or(m, bt, nH)
	a = m.M
	if Y != 0 {
		goto cd
	}
	aM = g3
	aN = bt
	aO = H
	aP = dh
	aQ = 0
	goto l
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto aQ
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aQ:
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[76])))
	H = Fn6511(m, nE)
	a = m.M
	if H == 0 {
		c = 1
		d = 17
		goto a
	}
	g3 = 17
	nF = m.G35
	nG = m.G27
	bt = m.Env.PyNumber_Or(m, nG, nF)
	a = m.M
	if bt != 0 {
		goto cc
	}
	g4 = g3
	g5 = H
	goto cb
cd:
	g7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aR:
	di = 17
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[79])))
	au = Fn6511(m, nJ)
	a = m.M
	if au == 0 {
		dz = Y
		dA = di
		dB = H
		dC = 0
		goto v
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[83])))
	bu = Fn6511(m, nL)
	a = m.M
	if bu != 0 {
		goto b6
	}
	g9 = Y
	ha = di
	hb = au
	hc = H
	goto b5
b7:
	he = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < he {
		goto aS
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hf
	if hf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aS:
	bw = Fn6513(m, au, bv)
	a = m.M
	if bw != 0 {
		goto b2
	}
	hg = Y
	hh = 17
	hi = au
	hj = H
	hk = bv
	hl = 0
	goto b1
b3:
	hq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	hs = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hs {
		goto aU
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ht
	if ht != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aU:
	by = Fn6513(m, H, bx)
	a = m.M
	if by == 0 {
		hu = 0
		b6 = 17
		b7 = hu
		b8 = H
		b9 = bx
		ca = hu
		goto n
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		goto aV
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aW:
	hz = 0
	hA = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[57])))
	nO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[104])))
	nP = m.Env.PyDict_SetItem(m, nN, nO, by)
	a = m.M
	if !(hz <= nP) {
		aw = 17
		ax = hz
		ay = 0
		az = by
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hB {
		goto aX
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hC
	if hC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aX:
	hD = 18
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[84])))
	bR = Fn6511(m, nR)
	a = m.M
	if bR == 0 {
		c = 1
		d = hD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nT
	bz = Fn6515(m, bR, b+52, -2147483647)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hE {
		goto aY
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hF
	if hF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aY:
	if bz == 0 {
		c = 1
		d = hD
		goto a
	}
	dj = 0
	hG = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[57])))
	nV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[105])))
	nW = m.Env.PyDict_SetItem(m, nU, nV, bz)
	a = m.M
	if !(dj <= nW) {
		aw = 18
		ax = dj
		ay = 0
		az = bz
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hH {
		goto aZ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hI
	if hI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[90])))
	bA = Fn6511(m, nY)
	a = m.M
	if bA == 0 {
		c = 1
		d = 21
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	v = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if v == 0 {
		aw = 21
		ax = dj
		ay = 0
		az = bA
		goto j
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hJ {
		goto a0
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hK
	if hK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a0:
	hL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hL {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hL + 1
ce:
	r = Fn6516(m, v)
	a = m.M
	if r == 0 {
		hM = 0
		aM = 21
		aN = hM
		aO = v
		aP = hM
		aQ = v
		goto l
	}
	hN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hN {
		goto a1
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hO
	if hO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a1:
	hP = 0
	s = Fn6517(m, r)
	a = m.M
	if s == 0 {
		b6 = 21
		b7 = 0
		b8 = v
		b9 = r
		ca = hP
		goto n
	}
	dk = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[106])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[107])))
	n0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	q = Fn6518(m, s, r, hQ, hQ, nZ, n0)
	a = m.M
	if q == 0 {
		hR = 0
		f = hR
		g = 21
		h = hR
		i = v
		e = r
		j = hP
		k = s
		goto b
	}
	if r == v {
		goto cf
	}
	hS = 0
	n1 = m.G1
	n2 = m.Env.PyDict_SetItemString(m, q, n1+84701, v)
	a = m.M
	if n2 < hS {
		kb = v
		kc = hS
		goto U
	}
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a2:
	dl = 0
	w = m.Env.PyList_New(m, dl)
	a = m.M
	if w == 0 {
		j5 = q
		j6 = 21
		j7 = r
		j8 = dl
		j9 = s
		goto V
	}
	bB = 29
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		f = q
		g = bB
		h = 0
		i = w
		e = r
		j = dl
		k = s
		goto b
	}
	hV = 0
	hW = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[109])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[97])))
	n5 = m.Env.PyDict_SetItem(m, I, n3, n4)
	a = m.M
	if n5 < hV {
		f = q
		g = bB
		h = I
		i = w
		e = r
		j = hV
		k = s
		goto b
	}
	hX = 0
	hY = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[110])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[96])))
	n8 = m.Env.PyDict_SetItem(m, I, n6, n7)
	a = m.M
	if n8 < hX {
		f = q
		g = bB
		h = I
		i = w
		e = r
		j = hX
		k = s
		goto b
	}
	hZ = 0
	h0 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[111])))
	oa = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[99])))
	ob = m.Env.PyDict_SetItem(m, I, n9, oa)
	a = m.M
	if ob < hZ {
		f = q
		g = bB
		h = I
		i = w
		e = r
		j = hZ
		k = s
		goto b
	}
	cH = 0
	bS = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[112])))
	od = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
	oe = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[57])))
	of = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[113])))
	Z = Fn6519(m, bS+772240, cH, oc, cH, od, oe, of)
	a = m.M
	if Z == cH {
		f = q
		g = bB
		h = I
		i = w
		e = r
		j = cH
		k = s
		goto b
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oh = m.Env.PyList_Append(m, w, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = I
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
	if bT == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	oi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oj = m.G11
	ok = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[114])))
	if oi != oj {
		goto cg
	}
	ol = m.Env.PyDict_SetItem(m, q, h1, Z)
	a = m.M
	h2 = ol
ch:
	h3 = 0
	if h3 <= h2 {
		goto ci
	}
	f = q
	g = bB
	h = h3
	i = w
	e = r
	j = Z
	k = s
	goto b
cg:
	om = m.Env.PyObject_SetItem(m, q, h1, Z)
	a = m.M
	h2 = om
	goto ch
ci:
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto a3
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h5
	if h5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	cI = 34
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		h6 = 0
		f = q
		g = cI
		h = h6
		i = w
		e = r
		j = h6
		k = s
		goto b
	}
	h7 = 0
	h8 = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[115])))
	oo = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[95])))
	op = m.Env.PyDict_SetItem(m, ae, on, oo)
	a = m.M
	if op < h7 {
		f = q
		g = cI
		h = h7
		i = w
		e = r
		j = ae
		k = s
		goto b
	}
	dm = 0
	bU = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[116])))
	or = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	os = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57])))
	ot = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[117])))
	af = Fn6519(m, bU+772256, 8, oq, dm, or, os, ot)
	a = m.M
	if af == dm {
		f = q
		g = cI
		h = dm
		i = w
		e = r
		j = ae
		k = s
		goto b
	}
	ou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = ae
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bV {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV + 1
	if bV == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	ov = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ow = m.G11
	ox = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[118])))
	if ov != ow {
		goto cj
	}
	oy = m.Env.PyDict_SetItem(m, q, h9, af)
	a = m.M
	ia = oy
ck:
	if 0 <= ia {
		goto cl
	}
	f = q
	g = cI
	h = af
	i = w
	e = r
	j = 0
	k = s
	goto b
cj:
	oz = m.Env.PyObject_SetItem(m, q, h9, af)
	a = m.M
	ia = oz
	goto ck
cl:
	ib = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a4:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[106])))
	av = Fn6520(m, s, oB, r, q)
	a = m.M
	if av == 0 {
		kb = w
		kc = 0
		goto U
	}
	oC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn6521(m, w, av)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < id {
		goto a5
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ie
	if ie != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a5:
	ig = 0
	ih = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[57])))
	oE = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[106])))
	oF = m.Env.PyDict_SetItem(m, oD, oE, av)
	a = m.M
	if !(ig <= oF) {
		f = q
		g = 21
		h = av
		i = ig
		e = r
		j = 0
		k = s
		goto b
	}
	ii = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ii {
		goto a6
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ij
	if ij != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a6:
	ik = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ik {
		goto a7
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = il
	if il != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < im {
		goto a8
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = in
	if in != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	io = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < io {
		goto a9
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ip
	if ip != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	dn = 0
	do = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[60])))
	iq = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[119])))
	oH = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[107])))
	l = Fn6518(m, dn, oG, iq, iq, oH, dn)
	a = m.M
	if l == 0 {
		c = 1
		d = 96
		goto a
	}
	bC = 97
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		bG = bC
		bH = l
		bI = dn
		goto k
	}
	ir = 0
	is = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[120])))
	oJ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[94])))
	oK = m.Env.PyDict_SetItem(m, J, oI, oJ)
	a = m.M
	if oK < ir {
		ak = bC
		al = l
		am = ir
		an = J
		goto h
	}
	it = 0
	iu = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[121])))
	oM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[122])))
	oN = m.Env.PyDict_SetItem(m, J, oL, oM)
	a = m.M
	if oN < it {
		ak = bC
		al = l
		am = it
		an = J
		goto h
	}
	iv = 0
	iw = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[115])))
	oP = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[123])))
	oQ = m.Env.PyDict_SetItem(m, J, oO, oP)
	a = m.M
	if oQ < iv {
		ak = bC
		al = l
		am = iv
		an = J
		goto h
	}
	cJ = 0
	bW = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[124])))
	oS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[107])))
	oT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[57])))
	oU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[125])))
	aa = Fn6519(m, bW+772272, cJ, oR, cJ, oS, oT, oU)
	a = m.M
	if aa == cJ {
		ak = bC
		al = l
		am = cJ
		an = J
		goto h
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	oW = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = dp
	ix = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ix {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ix + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = J
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bX + 1
	if bX == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	oX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oY = m.G11
	oZ = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[114])))
	if oX != oY {
		goto cn
	}
	o0 = m.Env.PyDict_SetItem(m, l, iy, aa)
	a = m.M
	iz = o0
co:
	iA = 0
	if iz < iA {
		ao = aa
		ap = bC
		aq = iA
		ar = l
		goto g
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ba:
	aI = 101
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		E = aI
		F = l
		goto d
	}
	iD = 0
	iE = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[109])))
	o3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[97])))
	o4 = m.Env.PyDict_SetItem(m, y, o2, o3)
	a = m.M
	if o4 < iD {
		A = y
		B = aI
		C = l
		D = iD
		goto e
	}
	iF = 0
	iG = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[110])))
	o6 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[96])))
	o7 = m.Env.PyDict_SetItem(m, y, o5, o6)
	a = m.M
	if o7 < iF {
		A = y
		B = aI
		C = l
		D = iF
		goto e
	}
	iH = 0
	iI = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[111])))
	o9 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[99])))
	pa = m.Env.PyDict_SetItem(m, y, o8, o9)
	a = m.M
	if pa < iH {
		A = y
		B = aI
		C = l
		D = iH
		goto e
	}
	iJ = 0
	iK = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[115])))
	pc = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[123])))
	pd = m.Env.PyDict_SetItem(m, y, pb, pc)
	a = m.M
	if pd < iJ {
		A = y
		B = aI
		C = l
		D = iJ
		goto e
	}
	dq = 0
	bY = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[127])))
	pf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[107])))
	pg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[57])))
	ph = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[128])))
	ag = Fn6519(m, bY+772288, 8, pe, dq, pf, pg, ph)
	a = m.M
	if ag == dq {
		A = y
		B = aI
		C = l
		D = dq
		goto e
	}
	pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = y
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ + 1
	if bZ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	pj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pk = m.G11
	pl = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[129])))
	if pj != pk {
		goto cp
	}
	pm = m.Env.PyDict_SetItem(m, l, iL, ag)
	a = m.M
	iM = pm
cq:
	iN = 0
	if iM < iN {
		dv = aI
		dw = iN
		dx = l
		dy = ag
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iO {
		goto bb
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iP
	if iP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	bD = 210
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		E = bD
		F = l
		goto d
	}
	iQ = 0
	iR = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[130])))
	pp = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[90])))
	pq = m.Env.PyDict_SetItem(m, K, po, pp)
	a = m.M
	if pq < iQ {
		ak = bD
		al = l
		am = iQ
		an = K
		goto h
	}
	iS = 0
	iT = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[131])))
	ps = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[101])))
	pt = m.Env.PyDict_SetItem(m, K, pr, ps)
	a = m.M
	if pt < iS {
		ak = bD
		al = l
		am = iS
		an = K
		goto h
	}
	iU = 0
	iV = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[115])))
	pv = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[92])))
	pw = m.Env.PyDict_SetItem(m, K, pu, pv)
	a = m.M
	if pw < iU {
		ak = bD
		al = l
		am = iU
		an = K
		goto h
	}
	dr = 0
	b0 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[132])))
	py = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[107])))
	pz = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
	pA = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[133])))
	ah = Fn6519(m, b0+772304, 8, px, dr, py, pz, pA)
	a = m.M
	if ah == dr {
		ak = bD
		al = l
		am = dr
		an = K
		goto h
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = K
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b1 + 1
	if b1 == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b1
	if b1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	pC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pD = m.G11
	pE = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[121])))
	if pC != pD {
		goto cr
	}
	pF = m.Env.PyDict_SetItem(m, l, iW, ah)
	a = m.M
	iX = pF
cs:
	iY = 0
	if iX < iY {
		ao = ah
		ap = bD
		aq = iY
		ar = l
		goto g
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iZ {
		goto bc
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i0
	if i0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bc:
	i1 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[60])))
	pI = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[119])))
	i2 = 96
	pJ = m.G8
	aJ = Fn6520(m, pJ, pI, pH, l)
	a = m.M
	if aJ == 0 {
		E = i2
		F = l
		goto d
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	i3 = 0
	i4 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[57])))
	pM = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[119])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, aJ)
	a = m.M
	if pN < i3 {
		ao = aJ
		ap = i2
		aq = i3
		ar = l
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i5 {
		goto bd
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i6
	if i6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bd:
	i7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i7 {
		goto be
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i8
	if i8 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[92])))
	bE = Fn6511(m, pP)
	a = m.M
	if bE != 0 {
		goto ct
	}
	c = 1
	d = 214
	goto a
cn:
	o1 = m.Env.PyObject_SetItem(m, l, iy, aa)
	a = m.M
	iz = o1
	goto co
cp:
	pn = m.Env.PyObject_SetItem(m, l, iL, ag)
	a = m.M
	iM = pn
	goto cq
cr:
	pG = m.Env.PyObject_SetItem(m, l, iW, ah)
	a = m.M
	iX = pG
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	ds = 0
	i9 = 214
	x = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if x == ds {
		bG = i9
		bH = bE
		bI = ds
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ja {
		goto bf
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jb
	if jb != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bf:
	jc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jc {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jc + 1
cu:
	o = Fn6516(m, x)
	a = m.M
	if o == 0 {
		A = x
		B = i9
		C = x
		D = ds
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jd {
		goto bg
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = je
	if je != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bg:
	p = Fn6517(m, o)
	a = m.M
	if p == 0 {
		dz = x
		dA = 214
		dB = 0
		dC = o
		goto v
	}
	jf = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[134])))
	pQ = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[107])))
	n = Fn6518(m, p, o, jh, jh, pQ, jf)
	a = m.M
	if n == 0 {
		j5 = x
		j6 = 214
		j7 = p
		j8 = jf
		j9 = o
		goto V
	}
	if o == x {
		goto cv
	}
	ji = 0
	pR = m.G1
	pS = m.Env.PyDict_SetItemString(m, n, pR+84701, x)
	a = m.M
	if !(ji <= pS) {
		f = x
		g = 214
		h = n
		i = 0
		e = p
		j = ji
		k = o
		goto b
	}
cv:
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jj {
		goto bh
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jk
	if jk != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bh:
	ai = 215
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		dv = ai
		dw = n
		dx = p
		dy = o
		goto w
	}
	jl = 0
	jm = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[135])))
	pU = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[104])))
	pV = m.Env.PyDict_SetItem(m, u, pT, pU)
	a = m.M
	if !(jl <= pV) {
		f = u
		g = ai
		h = n
		i = 0
		e = p
		j = jl
		k = o
		goto b
	}
	jn = 0
	jo = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[136])))
	pX = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[137])))
	pY = m.Env.PyDict_SetItem(m, u, pW, pX)
	a = m.M
	if !(jn <= pY) {
		f = u
		g = ai
		h = n
		i = 0
		e = p
		j = jn
		k = o
		goto b
	}
	jp = 0
	jq = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[138])))
	p0 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[139])))
	p1 = m.Env.PyDict_SetItem(m, u, pZ, p0)
	a = m.M
	if !(jp <= p1) {
		f = u
		g = ai
		h = n
		i = jp
		e = p
		j = 0
		k = o
		goto b
	}
	jr = 0
	js = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[140])))
	p3 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[141])))
	p4 = m.Env.PyDict_SetItem(m, u, p2, p3)
	a = m.M
	if !(jr <= p4) {
		f = u
		g = ai
		h = n
		i = jr
		e = p
		j = 0
		k = o
		goto b
	}
	jt = 0
	ju = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[142])))
	p6 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[143])))
	p7 = m.Env.PyDict_SetItem(m, u, p5, p6)
	a = m.M
	if !(jt <= p7) {
		f = u
		g = ai
		h = n
		i = jt
		e = p
		j = 0
		k = o
		goto b
	}
	jv = 0
	jw = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[115])))
	p9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[123])))
	qa = m.Env.PyDict_SetItem(m, u, p8, p9)
	a = m.M
	if !(jv <= qa) {
		f = u
		g = ai
		h = n
		i = jv
		e = p
		j = 0
		k = o
		goto b
	}
	dt = 0
	b2 = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	qc = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[107])))
	qd = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[57])))
	qe = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[145])))
	ab = Fn6519(m, b2+772320, dt, qb, dt, qc, qd, qe)
	a = m.M
	if ab == 0 {
		f = u
		g = ai
		h = n
		i = dt
		e = p
		j = 0
		k = o
		goto b
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	qg = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = du
	jx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jx + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = u
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b3 + 1
	if b3 == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b3
	if b3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	qh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qi = m.G11
	qj = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[114])))
	if qh != qi {
		goto cx
	}
	qk = m.Env.PyDict_SetItem(m, n, jy, ab)
	a = m.M
	jz = qk
cy:
	jA = 0
	if jA <= jz {
		goto cz
	}
	f = jA
	g = ai
	h = n
	i = ab
	e = p
	j = 0
	k = o
	goto b
cx:
	ql = m.Env.PyObject_SetItem(m, n, jy, ab)
	a = m.M
	jz = ql
	goto cy
cz:
	jB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jB {
		goto bi
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jC
	if jC != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	aK = 230
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		dv = aK
		dw = n
		dx = p
		dy = o
		goto w
	}
	jD = 0
	jE = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[109])))
	qn = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[97])))
	qo = m.Env.PyDict_SetItem(m, z, qm, qn)
	a = m.M
	if !(jD <= qo) {
		f = jD
		g = aK
		h = n
		i = z
		e = p
		j = 0
		k = o
		goto b
	}
	jF = 0
	jG = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[110])))
	qq = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[96])))
	qr = m.Env.PyDict_SetItem(m, z, qp, qq)
	a = m.M
	if !(jF <= qr) {
		f = jF
		g = aK
		h = n
		i = z
		e = p
		j = 0
		k = o
		goto b
	}
	jH = 0
	jI = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[111])))
	qt = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[99])))
	qu = m.Env.PyDict_SetItem(m, z, qs, qt)
	a = m.M
	if !(jH <= qu) {
		f = jH
		g = aK
		h = n
		i = z
		e = p
		j = 0
		k = o
		goto b
	}
	jJ = 0
	jK = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[115])))
	qw = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[123])))
	qx = m.Env.PyDict_SetItem(m, z, qv, qw)
	a = m.M
	if !(jJ <= qx) {
		f = jJ
		g = aK
		h = n
		i = z
		e = p
		j = 0
		k = o
		goto b
	}
	jL = 0
	b4 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[147])))
	qz = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[107])))
	qA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[57])))
	qB = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[148])))
	aj = Fn6519(m, b4+772336, 8, qy, jL, qz, qA, qB)
	a = m.M
	if aj == 0 {
		f = jL
		g = aK
		h = n
		i = z
		e = p
		j = 0
		k = o
		goto b
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = z
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b5 + 1
	if b5 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	qD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qE = m.G11
	qF = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[129])))
	if qD != qE {
		goto cA
	}
	qG = m.Env.PyDict_SetItem(m, n, jM, aj)
	a = m.M
	jN = qG
cB:
	jO = 0
	if jO <= jN {
		goto cC
	}
	f = aj
	g = aK
	h = n
	i = jO
	e = p
	j = 0
	k = o
	goto b
cA:
	qH = m.Env.PyObject_SetItem(m, n, jM, aj)
	a = m.M
	jN = qH
	goto cB
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[134])))
	aL = Fn6520(m, p, qJ, o, n)
	a = m.M
	if aL == 0 {
		cb = 214
		cc = n
		cd = p
		ce = 0
		cf = o
		goto m
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	jR = 0
	jS = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[57])))
	qM = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[134])))
	qN = m.Env.PyDict_SetItem(m, qL, qM, aL)
	a = m.M
	if !(jR <= qN) {
		f = aL
		g = 214
		h = n
		i = jR
		e = p
		j = 0
		k = o
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jT {
		goto bk
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jU
	if jU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jX {
		goto bm
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jY
	if jY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bm:
	jZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jZ {
		goto bn
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = j0
	if j0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bn:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		goto c
	}
	j1 = 0
	j2 = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[57])))
	qP = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[149])))
	qQ = m.Env.PyDict_SetItem(m, qO, qP, bF)
	a = m.M
	if !(j1 <= qQ) {
		aw = 1
		ax = j1
		ay = 0
		az = bF
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j3 {
		goto i
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j4
	if j4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto i
bs:
	qY = m.Env.PyErr_Occurred(m)
	a = m.M
	if qY != 0 {
		goto i
	}
	qZ = m.G1
	q0 = m.G3
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	m.Env.PyErr_SetString(m, q1, qZ+55691)
	a = m.M
	goto i
bu:
	kL = 0
	goto bv
}
func Fn7049(m *base.Module, l0 int32) int32 {
	a := m.M
	var fB, i, fC, bC, fD, fE, fF, bD, bE, aG, aY, bF, bG, bH, bI, bJ int32
	var bK, aZ, fG, fH, fI, fJ, a0, bL, a1, bM, fK, bN, a2, fL, bO, fM int32
	var bP, bQ, bR, bS, bT, bU, bV, a3, n, al, bW, bX, a4, fN, fO, Q int32
	var aH, I, fP, fQ, bY, bZ, fR, b0, b1, a5, am, fS, fT, a6, aI, a7 int32
	var a8, aJ, aK, a9, aL, ba, bb, fU, fV, b2, b3, aM, fW, aN, b4, b5 int32
	var fX, b6, b7, fY, w, b8, fZ, b9, f0, ca, f1, cb, f2, cc, f3, cd int32
	var f4, ce, f5, cf, f6, cg, f7, ch, ci, cj, bc, ck, f8, f9, ga, cl int32
	var F, gb, cm, R, gc, cn, gd, co, ge, cp, gf, cq, gg, cr, gh, gi int32
	var cs, an, ct, cu, cv, cw, gj, gk, bd, gl, gm, gn, cx, cy, cz, cA int32
	var cB, cC, cD, gp, gq, gr, be, gs, cE, gt, gu, gv, bf, gw, gx, gy int32
	var gz, bg, gA, gB, cF, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, G int32
	var bh, gM, gN, S, cG, gO, gP, gQ, cH, cI, bi, gR, gS, T, cJ, gT int32
	var gU, gV, cK, cL, bj, gW, gX, U, cM, gY, gZ, g0, cN, cO, aO, g1 int32
	var g2, V, cP, g3, g4, g5, cQ, cR, cS, g6, g7, J, cT, g8, cU, W int32
	var cV, g9, ha, hb, cW, cX, cY, cZ, c0, hc, hd, K, c1, he, c2, X int32
	var c3, hf, hg, hh, c4, c5, c6, c7, c8, hi, hj, L, c9, hk, da, Y int32
	var db, hl, hm, hn, dc, dd, de, df, aP, ho, hp, hq, hr, q, bk, dg int32
	var dh, Z, di, aa, dj, hs, ht, hu, dk, dl, ab, dm, hv, hw, hx, dn int32
	var do, ac, dp, hy, hz, hA, dq, dr, ds, dt, ad, hB, hC, hD, hE, hF int32
	var ae, ao, hG, hH, hI, hJ, bl, du, af, hK, hL, hM, dv, dw, dx, dy int32
	var dz, bm, hN, hO, hP, hQ, bn, hR, hS, hT, hU, bo, hV, hW, hX, hY int32
	var bp, hZ, h0, h1, h2, bq, h3, h4, h5, h6, br, h7, h8, h9, ia, bs int32
	var ib, ic, id, b, N, k, dA, dB, ie, ig, ih, dC, dD, ii, ij, ik int32
	var dE, dF, il, im, in, dG, dH, io, ip, iq, aQ, ap, ir, is, it, iu int32
	var x, iv, iw, bt, dI, aq, ix, iy, iz, dJ, iA, iB, dK, dL, dM, dN int32
	var O, l, dO, dP, iC, iD, iE, dQ, dR, iF, iG, iH, dS, dT, iI, iJ int32
	var iK, dU, dV, iL, iM, iN, bu, ar, iO, iP, iQ, iR, z, iS, as, iT int32
	var iU, iV, dW, iW, iX, dX, dY, dZ, d0, H, j, d1, d2, iY, iZ, i0 int32
	var d3, d4, i1, i2, i3, d5, d6, i4, i5, i6, d7, d8, i7, i8, i9, d9 int32
	var ea, ja, jb, jc, aR, at, jd, je, jf, jg, A, jh, au, ji, jj, jk int32
	var eb, jl, jm, ec, ed, ee, ef, ag, r, eg, eh, jn, jo, jp, ei, ej int32
	var jq, jr, js, ek, el, jt, ju, jv, aS, av, jw, jx, jy, jz, B, jA int32
	var aw, jB, jC, jD, em, jE, jF, en, eo, ep, eq, ah, s, er, es, jG int32
	var jH, jI, et, eu, jJ, jK, jL, ev, ew, jM, jN, jO, aT, ax, jP, jQ int32
	var jR, jS, y, jT, jU, bv, ex, ay, jV, jW, jX, ey, jY, jZ, ez, eA int32
	var eB, eC, az, v, eD, eE, j0, j1, j2, eF, eG, j3, j4, j5, aU, aA int32
	var j6, j7, j8, j9, C, ka, aB, kb, kc, kd, eH, ke, kf, eI, eJ, eK int32
	var eL, ai, t, eM, eN, kg, kh, ki, eO, eP, kj, kk, kl, eQ, eR, km int32
	var kn, ko, aV, aC, kp, kq, kr, ks, D, kt, aD, ku, kv, kw, eS, kx int32
	var ky, eT, eU, eV, eW, aj, u, eX, eY, kz, kA, kB, eZ, e0, kC, kD int32
	var kE, e1, e2, kF, kG, kH, aW, aE, kI, kJ, kK, kL, E, kM, aF, kN int32
	var kO, kP, e3, kQ, kR, e4, e5, e6, e7, e8, e9, kS, kT, P, kU, fa int32
	var fb, kV, kW, kX, fc, fd, fe, ff, ak, fg, fh, kY, kZ, k0, fi, fj int32
	var o, p, fk, c, f, d, e, fl, fm, fn, fo, fp, fq, fr, bw, bx int32
	var fs, ft, k1, k2, k3, by, bz, fu, fv, g, h, k4, fw, k5, k6, bA int32
	var fx, aX, k7, fy, fz, k8, k9, la, lb, lc, ld, fA, bB int32
	var le, lf int64
	_, _, _, _, _, _, _, _, _, _ = fK, iv, iS, jh, jA, jT, ka, kt, kM, kU
	fB = m.G0
	i = fB - 256
	m.G0 = i
	fC = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[150])))
	if bC == 0 {
		goto X
	}
	if bC != l0 {
		goto Y
	}
	bB = 0
p:
	m.G0 = i + 256
	return bB
X:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bD {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD + 1
Z:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[151]))) = aG
	aY = 0
	if aG != 0 {
		goto aa
	}
	g = aY
	h = 1
b:
	k4 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[150])))
	if fw == 0 {
		goto ab
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[151])))
	if g^1|base.B2i32(k6 == 0) != 0 {
		aX = fw
		goto ac
	}
	bA = m.G1
	Fn7064(m, bA+14648, h, bA+1233)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[150])))
	if fx == 0 {
		goto f
	}
	aX = fx
ac:
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[150]))) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz
	if fz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
f:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[150])))
	if ld != 0 {
		goto ad
	}
	fA = -1
ae:
	bB = fA
	goto p
Y:
	fD = m.G1
	fE = m.G6
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	m.Env.PyErr_SetString(m, fF, fD+99930)
	a = m.M
	bB = -1
	goto p
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF + 1
af:
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[152]))) = bH
	if bH == 0 {
		g = aY
		h = 1
		goto b
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[153]))) = bJ
	if bJ == 0 {
		g = aY
		h = 1
		goto b
	}
	bK = 0
	aZ = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[150])))
	fH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[152])))
	fI = m.Env.PyObject_SetAttrString(m, fG, aZ+84169, fH)
	a = m.M
	if !(bK <= fI) {
		g = bK
		h = 1
		goto b
	}
	fJ = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if a0&-65536 == 51314688 {
		goto ag
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(a0)>>(uint(bL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a1 + 14653
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a1 + 46433
	bM = i + 48
	fK = m.Env.PyOS_snprintf(m, bM, int32(200), a1+68343, i+bL)
	a = m.M
	bN = 1
	a2 = 0
	fL = m.Env.PyErr_WarnEx(m, a2, bM, bN)
	a = m.M
	if fL < a2 {
		g = a2
		h = bN
		goto b
	}
ag:
	bO = 0
	fM = m.G1
	bP = m.Env.PyTuple_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[154]))) = bP
	if bP == 0 {
		g = bO
		h = 1
		goto b
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+104833, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[155]))) = bS
	if bS == 0 {
		g = bQ
		h = 1
		goto b
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+104833, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[156]))) = bV
	if bV == 0 {
		g = bT
		h = 1
		goto b
	}
	a3 = 0
	n = m.Env.PyBytes_FromStringAndSize(m, a3, int32(5014))
	a = m.M
	if n == a3 {
		g = a3
		h = 1
		goto b
	}
	al = n + 16
	bW = 0
	bX = bW
	a4 = bW
ah:
	fN = m.G1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN+451536+a4))))
	Q = bX
	aH = fO | 65280
	I = a4 + 1
ai:
	if aH&1 == 0 {
		goto aj
	}
	fP = m.G1
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+451536+I))))
	*(*uint8)(unsafe.Add(a, uint32(al+Q))) = uint8(fQ)
	bY = 1
	aJ = Q + bY
	aK = I + bY
ak:
	if 5014 <= uint32(aJ) {
		goto al
	}
	if aH&512 == 0 {
		bX = aJ
		a4 = aK
		goto ah
	}
	Q = aJ
	aH = int32(uint32(aH) >> 1)
	I = aK
	goto ai
al:
	if aK != 2992 {
		goto am
	}
	a9 = 0
	aL = a9
	ba = a9
	bb = a9
an:
	fU = m.G1
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(fU+450896+aL))))
	b2 = fV & 1023
	b3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, al+ba, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aM
	if aM == b3 {
		aN = aM
		goto q
	}
	if uint32(bb) < 25 {
		aN = aM
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(i)+48))
	aN = fW
q:
	if aN != 0 {
		goto ao
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	g = 0
	h = 1
	goto b
aj:
	bZ = I + 2
	fR = m.G1
	b0 = fR + 451536 + I
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	a5 = b1 & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if b1 <= -1 {
		goto ap
	}
	a6 = bZ
	aI = am
	a7 = a5
s:
	a8 = aI + 3
	if a8 == 0 {
		goto aq
	}
	base.MemoryCopy(m, al+Q, al+(Q-(a7+aI))+-3, a8)
aq:
	aJ = a8 + Q
	aK = a6
	goto ak
ap:
	if !(base.I32_extend8_s(am) < 0) {
		a6 = bZ
		aI = am & 31
		a7 = am<<2&384 + a5
		goto s
	}
	fS = m.G1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(fS+451536+I+2))))
	a6 = I + 3
	aI = fT
	a7 = am<<7&16256 + a5
	goto s
am:
	k1 = m.G1
	k2 = m.G6
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.Env.PyErr_SetString(m, k3, k1+67512)
	a = m.M
	by = 1
	bz = 0
	fu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fu {
		g = bz
		h = by
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fv
	if fv != 0 {
		g = bz
		h = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bz
	h = by
	goto b
ar:
	fY = m.G1
	w = al + b6
	b8 = m.Env.PyBytes_FromStringAndSize(m, w, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[157]))) = b8
	if b8 == 0 {
		goto e
	}
	fZ = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, w+39, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[158]))) = b9
	if b9 == 0 {
		goto e
	}
	f0 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, w+41, int32(185))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[159]))) = ca
	if ca == 0 {
		goto e
	}
	f1 = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, w+226, int32(85))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[160]))) = cb
	if cb == 0 {
		goto e
	}
	f2 = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, w+311, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[161]))) = cc
	if cc == 0 {
		goto e
	}
	f3 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, w+335, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[162]))) = cd
	if cd == 0 {
		goto e
	}
	f4 = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, w+418, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[163]))) = ce
	if ce == 0 {
		goto e
	}
	f5 = m.G1
	cf = m.Env.PyBytes_FromStringAndSize(m, w+453, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[164]))) = cf
	if cf == 0 {
		goto e
	}
	f6 = m.G1
	cg = m.Env.PyBytes_FromStringAndSize(m, w+554, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[165]))) = cg
	if cg == 0 {
		goto e
	}
	f7 = m.G1
	ch = m.Env.PyBytes_FromStringAndSize(m, w+566, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[166]))) = ch
	if ch == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bc = 188
as:
	ck = 1
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+934980+bc)))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		goto at
	}
	cl = bc + 4
	if cl == 860 {
		goto au
	}
	bc = cl
	goto as
ao:
	fX = m.G1
	*(*int32)(unsafe.Add(a, uint32(fX+934980+aL+188))) = aN
	b6 = ba + b2
	b7 = bb + 1
	if b7 != 158 {
		aL = aL + 4
		ba = b6
		bb = b7
		goto an
	}
	goto ar
e:
	bw = 1
	bx = 0
	fs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fs {
		g = bx
		h = bw
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ft
	if ft != 0 {
		g = bx
		h = bw
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = bx
	h = bw
	goto b
au:
	F = 0
	gb = m.G1
	cm = m.Env.PyLong_FromLong(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[167]))) = cm
	if cm == F {
		g = F
		h = ck
		goto b
	}
	R = 1
	gc = m.G1
	cn = m.Env.PyLong_FromLong(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[168]))) = cn
	if cn == 0 {
		g = F
		h = R
		goto b
	}
	gd = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[169]))) = co
	if co == 0 {
		g = F
		h = R
		goto b
	}
	ge = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[170]))) = cp
	if cp == 0 {
		g = F
		h = R
		goto b
	}
	gf = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[171]))) = cq
	if cq == 0 {
		g = F
		h = R
		goto b
	}
	gg = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[172]))) = cr
	if cr == 0 {
		g = F
		h = R
		goto b
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto c
	}
	gi = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = gi
	cs = 1
	an = m.Env.PyTuple_Pack(m, cs, i)
	a = m.M
	if an == 0 {
		goto av
	}
	ct = m.G1
	cu = Fn7050(m, 0, ct+781824, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[173]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cv {
		bd = cu
		goto aw
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cw
	if cw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[173])))
	bd = gk
aw:
	if bd != 0 {
		cx = bd
		goto u
	}
av:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto ay
	}
	g = cs
	h = 1
	goto b
at:
	g = 0
	h = ck
	goto b
c:
	fr = 1
	g = fr
	h = fr
	goto b
u:
	cy = m.G1
	cz = 0
	cA = Fn7050(m, cx, cy+781912, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[174]))) = cA
	if cA == cz {
		goto az
	}
	cB = m.G1
	cC = 0
	cD = Fn7050(m, cC, cB+781932, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[175]))) = cD
	if cD != 0 {
		goto aA
	}
az:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp != 0 {
		goto c
	}
aA:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr != 0 {
		goto c
	}
	be = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[173])))
	cE = Fn7050(m, gs, be+782512, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176]))) = cE
	if cE != 0 {
		goto aB
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto c
	}
aB:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[177])))
	if gv == 0 {
		goto aC
	}
	bf = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[150])))
	gx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[178])))
	gy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[179])))
	gz = m.Env.PyObject_SetAttr(m, gw, gx, gy)
	a = m.M
	if gz < 0 {
		goto c
	}
aC:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto c
	}
	gA = m.G1
	gB = m.Env.PyDict_GetItemString(m, bg, gA+14653)
	a = m.M
	if gB != 0 {
		goto aD
	}
	cF = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[150])))
	gD = m.Env.PyDict_SetItemString(m, bg, cF+14653, gC)
	a = m.M
	if gD < 0 {
		goto c
	}
aD:
	gE = Fn7051(m)
	a = m.M
	if gE < 0 {
		goto c
	}
	gF = Fn7052(m)
	a = m.M
	if gF < 0 {
		goto c
	}
	gG = Fn7053(m)
	a = m.M
	if gG < 0 {
		goto c
	}
	gH = Fn7054(m)
	a = m.M
	if gH < 0 {
		goto c
	}
	gI = Fn7055(m)
	a = m.M
	if gI < 0 {
		goto c
	}
	gJ = Fn7056(m)
	a = m.M
	if gJ < 0 {
		goto c
	}
	gK = Fn7057(m)
	a = m.M
	if gK < 0 {
		goto c
	}
	gL = Fn7058(m)
	a = m.M
	if gL < 0 {
		goto c
	}
	G = 1
	bh = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[180])))
	S = Fn7059(m, gN, bh, bh)
	a = m.M
	if S != 0 {
		goto aE
	}
	g = G
	h = 3
	goto b
ay:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[173])))
	cx = gn
	goto u
aE:
	cG = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[151])))
	gP = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[180])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, S)
	a = m.M
	if 0 <= gQ {
		goto aF
	}
	c = 3
	f = S
	d = 0
	e = bh
a:
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		goto v
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d == 0 {
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		g = G
		h = c
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fp {
		g = G
		h = c
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fq
	if fq != 0 {
		g = G
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	h = c
	goto b
aF:
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	bi = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[181])))
	T = Fn7059(m, gS, bi, bi)
	a = m.M
	if T == 0 {
		g = G
		h = 4
		goto b
	}
	cJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[151])))
	gU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[181])))
	gV = m.Env.PyDict_SetItem(m, gT, gU, T)
	a = m.M
	if !(0 <= gV) {
		c = 4
		f = T
		d = 0
		e = bi
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	bj = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[182])))
	U = Fn7059(m, gX, bj, bj)
	a = m.M
	if U == 0 {
		g = G
		h = 5
		goto b
	}
	cM = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[151])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[182])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, U)
	a = m.M
	if !(0 <= g0) {
		c = 5
		f = U
		d = 0
		e = bj
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	aO = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[183])))
	V = Fn7059(m, g2, aO, aO)
	a = m.M
	if V == 0 {
		g = G
		h = 6
		goto b
	}
	cP = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[151])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[183])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, V)
	a = m.M
	if !(0 <= g5) {
		c = 6
		f = V
		d = 0
		e = aO
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[185])))
	J = Fn7059(m, g7, i+48, 1)
	a = m.M
	if J == 0 {
		g = 1
		h = 8
		goto b
	}
	cT = 8
	g8 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[184])))
	W = Fn7060(m, J, cU)
	a = m.M
	if W == 0 {
		c = cT
		f = J
		d = 0
		e = aO
		goto a
	}
	cV = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[151])))
	hb = m.Env.PyDict_SetItem(m, ha, cU, W)
	a = m.M
	if hb < cV {
		c = cT
		f = J
		d = W
		e = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	c0 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[187])))
	K = Fn7059(m, hd, i+48, 1)
	a = m.M
	if K == 0 {
		g = 1
		h = 9
		goto b
	}
	c1 = 9
	he = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[186])))
	X = Fn7060(m, K, c2)
	a = m.M
	if X == 0 {
		o = c1
		p = K
		goto d
	}
	c3 = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[151])))
	hh = m.Env.PyDict_SetItem(m, hg, c2, X)
	a = m.M
	if hh < c3 {
		c = c1
		f = K
		d = X
		e = c3
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	c8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[189])))
	L = Fn7059(m, hj, i+48, 1)
	a = m.M
	if L != 0 {
		goto aG
	}
	g = 1
	h = 10
	goto b
d:
	fk = 0
	c = o
	f = p
	d = fk
	e = fk
	goto a
aG:
	c9 = 10
	hk = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[188])))
	Y = Fn7060(m, L, da)
	a = m.M
	if Y == 0 {
		o = c9
		p = L
		goto d
	}
	db = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[151])))
	hn = m.Env.PyDict_SetItem(m, hm, da, Y)
	a = m.M
	if hn < db {
		c = c9
		f = L
		d = Y
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto F
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	aP = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[193])))
	q = Fn7059(m, hr, i+48, 3)
	a = m.M
	if q == 0 {
		g = 1
		h = 11
		goto b
	}
	bk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[192])))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[191])))
	Z = 11
	di = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[190])))
	aa = Fn7060(m, q, di)
	a = m.M
	if aa == 0 {
		o = Z
		p = q
		goto d
	}
	dj = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[151])))
	hu = m.Env.PyDict_SetItem(m, ht, di, aa)
	a = m.M
	if hu < dj {
		c = Z
		f = q
		d = aa
		e = dj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ab = Fn7060(m, q, dh)
	a = m.M
	if ab == 0 {
		o = Z
		p = q
		goto d
	}
	dm = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[151])))
	hx = m.Env.PyDict_SetItem(m, hw, dh, ab)
	a = m.M
	if hx < dm {
		c = Z
		f = q
		d = ab
		e = dm
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	ac = Fn7060(m, q, dg)
	a = m.M
	if ac == 0 {
		o = Z
		p = q
		goto d
	}
	dp = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[151])))
	hA = m.Env.PyDict_SetItem(m, hz, dg, ac)
	a = m.M
	if hA < dp {
		c = Z
		f = q
		d = ac
		e = dp
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	ad = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hE
	le = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = le
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	ae = Fn7059(m, hF, i+48, 6)
	a = m.M
	if ae == 0 {
		g = 1
		h = 12
		goto b
	}
	ao = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hJ
	lf = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = lf
	bl = 0
aH:
	du = *(*int32)(unsafe.Add(a, uint32(i+48+bl)))
	af = Fn7060(m, ae, du)
	a = m.M
	if af == 0 {
		goto K
	}
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[151])))
	hM = m.Env.PyDict_SetItem(m, hL, du, af)
	a = m.M
	if hM < 0 {
		goto K
	}
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	dx = bl + 4
	if dx != 24 {
		bl = dx
		goto aH
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto M
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	bm = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[151])))
	hO = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[200])))
	hP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[201])))
	hQ = m.Env.PyDict_SetItem(m, hN, hO, hP)
	a = m.M
	if 0 <= hQ {
		goto aI
	}
	g = 1
	h = 14
	goto b
K:
	c = 12
	f = ae
	d = af
	e = 0
	goto a
aI:
	bn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[151])))
	hS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[202])))
	hT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[203])))
	hU = m.Env.PyDict_SetItem(m, hR, hS, hT)
	a = m.M
	if !(0 <= hU) {
		g = 1
		h = 68
		goto b
	}
	bo = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[151])))
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[204])))
	hX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[205])))
	hY = m.Env.PyDict_SetItem(m, hV, hW, hX)
	a = m.M
	if !(0 <= hY) {
		g = 1
		h = 85
		goto b
	}
	bp = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[151])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[206])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[207])))
	h2 = m.Env.PyDict_SetItem(m, hZ, h0, h1)
	a = m.M
	if !(0 <= h2) {
		g = 1
		h = 105
		goto b
	}
	bq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[151])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[208])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[209])))
	h6 = m.Env.PyDict_SetItem(m, h3, h4, h5)
	a = m.M
	if !(0 <= h6) {
		g = 1
		h = 116
		goto b
	}
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[151])))
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[210])))
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[211])))
	ia = m.Env.PyDict_SetItem(m, h7, h8, h9)
	a = m.M
	if !(0 <= ia) {
		g = 1
		h = 121
		goto b
	}
	bs = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[212])))
	ic = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[213])))
	id = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[214])))
	b = Fn7061(m, ib, ic, id)
	a = m.M
	if b == 0 {
		g = 1
		h = 127
		goto b
	}
	N = 139
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = N
		p = b
		goto d
	}
	dA = 0
	dB = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[215])))
	ig = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[194])))
	ih = m.Env.PyDict_SetItem(m, k, ie, ig)
	a = m.M
	if ih < dA {
		c = N
		f = b
		d = k
		e = dA
		goto a
	}
	dC = 0
	dD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[216])))
	ij = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[217])))
	ik = m.Env.PyDict_SetItem(m, k, ii, ij)
	a = m.M
	if ik < dC {
		c = N
		f = b
		d = k
		e = dC
		goto a
	}
	dE = 0
	dF = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[218])))
	im = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[219])))
	in = m.Env.PyDict_SetItem(m, k, il, im)
	a = m.M
	if in < dE {
		c = N
		f = b
		d = k
		e = dE
		goto a
	}
	dG = 0
	dH = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[220])))
	ip = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[221])))
	iq = m.Env.PyDict_SetItem(m, k, io, ip)
	a = m.M
	if iq < dG {
		c = N
		f = b
		d = k
		e = dG
		goto a
	}
	aQ = 0
	ap = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[222])))
	is = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	it = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[151])))
	iu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[223])))
	x = Fn7062(m, ap+781696, aQ, ir, aQ, is, it, iu)
	a = m.M
	if x == aQ {
		c = N
		f = b
		d = k
		e = aQ
		goto a
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	iw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bt
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dI + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	if aq == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = m.G11
	iz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[225])))
	if ix != iy {
		goto aK
	}
	iA = m.Env.PyDict_SetItem(m, b, dJ, x)
	a = m.M
	dK = iA
aL:
	dL = 0
	if dL <= dK {
		goto aM
	}
	c = N
	f = b
	d = dL
	e = x
	goto a
aK:
	iB = m.Env.PyObject_SetItem(m, b, dJ, x)
	a = m.M
	dK = iB
	goto aL
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	O = 149
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = O
		p = b
		goto d
	}
	dO = 0
	dP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[226])))
	iD = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[198])))
	iE = m.Env.PyDict_SetItem(m, l, iC, iD)
	a = m.M
	if iE < dO {
		c = O
		f = b
		d = dO
		e = l
		goto a
	}
	dQ = 0
	dR = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[227])))
	iG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[197])))
	iH = m.Env.PyDict_SetItem(m, l, iF, iG)
	a = m.M
	if iH < dQ {
		c = O
		f = b
		d = dQ
		e = l
		goto a
	}
	dS = 0
	dT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[228])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[229])))
	iK = m.Env.PyDict_SetItem(m, l, iI, iJ)
	a = m.M
	if iK < dS {
		c = O
		f = b
		d = dS
		e = l
		goto a
	}
	dU = 0
	dV = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[220])))
	iM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[221])))
	iN = m.Env.PyDict_SetItem(m, l, iL, iM)
	a = m.M
	if iN < dU {
		c = O
		f = b
		d = dU
		e = l
		goto a
	}
	bu = 0
	ar = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	iP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[213])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[151])))
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	z = Fn7062(m, ar+781712, 8, iO, bu, iP, iQ, iR)
	a = m.M
	if z == bu {
		c = O
		f = b
		d = bu
		e = l
		goto a
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = l
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	if as == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iU = m.G11
	iV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[232])))
	if iT != iU {
		goto aN
	}
	iW = m.Env.PyDict_SetItem(m, b, dW, z)
	a = m.M
	dX = iW
aO:
	dY = 0
	if dY <= dX {
		goto aP
	}
	c = O
	f = b
	d = z
	e = dY
	goto a
aN:
	iX = m.Env.PyObject_SetItem(m, b, dW, z)
	a = m.M
	dX = iX
	goto aO
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	H = 188
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		o = H
		p = b
		goto d
	}
	d1 = 0
	d2 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[233])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[234])))
	i0 = m.Env.PyDict_SetItem(m, j, iY, iZ)
	a = m.M
	if i0 < d1 {
		c = H
		f = b
		d = j
		e = d1
		goto a
	}
	d3 = 0
	d4 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[235])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[236])))
	i3 = m.Env.PyDict_SetItem(m, j, i1, i2)
	a = m.M
	if i3 < d3 {
		c = H
		f = b
		d = j
		e = d3
		goto a
	}
	d5 = 0
	d6 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[237])))
	i5 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[234])))
	i6 = m.Env.PyDict_SetItem(m, j, i4, i5)
	a = m.M
	if i6 < d5 {
		c = H
		f = b
		d = j
		e = d5
		goto a
	}
	d7 = 0
	d8 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[238])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[234])))
	i9 = m.Env.PyDict_SetItem(m, j, i7, i8)
	a = m.M
	if i9 < d7 {
		c = H
		f = b
		d = j
		e = d7
		goto a
	}
	d9 = 0
	ea = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[220])))
	jb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[236])))
	jc = m.Env.PyDict_SetItem(m, j, ja, jb)
	a = m.M
	if jc < d9 {
		c = H
		f = b
		d = j
		e = d9
		goto a
	}
	aR = 0
	at = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[239])))
	je = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[213])))
	jf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[151])))
	jg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[240])))
	A = Fn7062(m, at+781728, aR, jd, aR, je, jf, jg)
	a = m.M
	if A == aR {
		c = H
		f = b
		d = j
		e = aR
		goto a
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = j
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
	if au == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jj = m.G11
	jk = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[241])))
	if ji != jj {
		goto aQ
	}
	jl = m.Env.PyDict_SetItem(m, b, eb, A)
	a = m.M
	ec = jl
aR:
	ed = 0
	if ed <= ec {
		goto aS
	}
	c = H
	f = b
	d = ed
	e = A
	goto a
aQ:
	jm = m.Env.PyObject_SetItem(m, b, eb, A)
	a = m.M
	ec = jm
	goto aR
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ag = 199
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = ag
		p = b
		goto d
	}
	eg = 0
	eh = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[242])))
	jo = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[243])))
	jp = m.Env.PyDict_SetItem(m, r, jn, jo)
	a = m.M
	if jp < eg {
		c = ag
		f = b
		d = eg
		e = r
		goto a
	}
	ei = 0
	ej = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[244])))
	jr = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[219])))
	js = m.Env.PyDict_SetItem(m, r, jq, jr)
	a = m.M
	if js < ei {
		c = ag
		f = b
		d = ei
		e = r
		goto a
	}
	ek = 0
	el = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[220])))
	ju = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[236])))
	jv = m.Env.PyDict_SetItem(m, r, jt, ju)
	a = m.M
	if jv < ek {
		c = ag
		f = b
		d = ek
		e = r
		goto a
	}
	aS = 0
	av = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[245])))
	jx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[213])))
	jy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[151])))
	jz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[246])))
	B = Fn7062(m, av+781744, aS, jw, aS, jx, jy, jz)
	a = m.M
	if B == aS {
		c = ag
		f = b
		d = aS
		e = r
		goto a
	}
	jA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = r
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	if aw == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G11
	jD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[247])))
	if jB != jC {
		goto aT
	}
	jE = m.Env.PyDict_SetItem(m, b, em, B)
	a = m.M
	en = jE
aU:
	eo = 0
	if eo <= en {
		goto aV
	}
	c = ag
	f = b
	d = B
	e = eo
	goto a
aT:
	jF = m.Env.PyObject_SetItem(m, b, em, B)
	a = m.M
	en = jF
	goto aU
aV:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ah = 224
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = ah
		p = b
		goto d
	}
	er = 0
	es = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[248])))
	jH = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[249])))
	jI = m.Env.PyDict_SetItem(m, s, jG, jH)
	a = m.M
	if jI < er {
		c = ah
		f = b
		d = s
		e = er
		goto a
	}
	et = 0
	eu = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[250])))
	jK = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[234])))
	jL = m.Env.PyDict_SetItem(m, s, jJ, jK)
	a = m.M
	if jL < et {
		c = ah
		f = b
		d = s
		e = et
		goto a
	}
	ev = 0
	ew = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[220])))
	jN = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[236])))
	jO = m.Env.PyDict_SetItem(m, s, jM, jN)
	a = m.M
	if jO < ev {
		c = ah
		f = b
		d = s
		e = ev
		goto a
	}
	aT = 0
	ax = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[251])))
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[213])))
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[151])))
	jS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[252])))
	y = Fn7062(m, ax+781760, aT, jP, aT, jQ, jR, jS)
	a = m.M
	if y == aT {
		c = ah
		f = b
		d = s
		e = aT
		goto a
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	jU = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = bv
	ex = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ex {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ex + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jW = m.G11
	jX = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[254])))
	if jV != jW {
		goto aX
	}
	jY = m.Env.PyDict_SetItem(m, b, ey, y)
	a = m.M
	ez = jY
aY:
	eA = 0
	if eA <= ez {
		goto aZ
	}
	c = ah
	f = b
	d = eA
	e = y
	goto a
aX:
	jZ = m.Env.PyObject_SetItem(m, b, ey, y)
	a = m.M
	ez = jZ
	goto aY
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eB {
		goto R
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eC
	if eC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	az = 246
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = az
		p = b
		goto d
	}
	eD = 0
	eE = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[248])))
	j1 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[249])))
	j2 = m.Env.PyDict_SetItem(m, v, j0, j1)
	a = m.M
	if j2 < eD {
		c = az
		f = b
		d = eD
		e = v
		goto a
	}
	eF = 0
	eG = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[220])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[236])))
	j5 = m.Env.PyDict_SetItem(m, v, j3, j4)
	a = m.M
	if j5 < eF {
		c = az
		f = b
		d = eF
		e = v
		goto a
	}
	aU = 0
	aA = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[255])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[213])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[256])))
	C = Fn7062(m, aA+781776, aU, j6, aU, j7, j8, j9)
	a = m.M
	if C == aU {
		c = az
		f = b
		d = aU
		e = v
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = v
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	if aB == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G11
	kd = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[257])))
	if kb != kc {
		goto a0
	}
	ke = m.Env.PyDict_SetItem(m, b, eH, C)
	a = m.M
	eI = ke
a1:
	eJ = 0
	if eJ <= eI {
		goto a2
	}
	c = az
	f = b
	d = C
	e = eJ
	goto a
a0:
	kf = m.Env.PyObject_SetItem(m, b, eH, C)
	a = m.M
	eI = kf
	goto a1
a2:
	eK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eK {
		goto S
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eL
	if eL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	ai = 249
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		o = ai
		p = b
		goto d
	}
	eM = 0
	eN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[258])))
	kh = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[188])))
	ki = m.Env.PyDict_SetItem(m, t, kg, kh)
	a = m.M
	if ki < eM {
		c = ai
		f = b
		d = t
		e = eM
		goto a
	}
	eO = 0
	eP = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[248])))
	kk = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[249])))
	kl = m.Env.PyDict_SetItem(m, t, kj, kk)
	a = m.M
	if kl < eO {
		c = ai
		f = b
		d = t
		e = eO
		goto a
	}
	eQ = 0
	eR = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[220])))
	kn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[192])))
	ko = m.Env.PyDict_SetItem(m, t, km, kn)
	a = m.M
	if ko < eQ {
		c = ai
		f = b
		d = t
		e = eQ
		goto a
	}
	aV = 0
	aC = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[259])))
	kq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[213])))
	kr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[151])))
	ks = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[260])))
	D = Fn7062(m, aC+781792, aV, kp, aV, kq, kr, ks)
	a = m.M
	if D == aV {
		c = ai
		f = b
		d = t
		e = aV
		goto a
	}
	kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = t
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
	if aD == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G11
	kw = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[261])))
	if ku != kv {
		goto a3
	}
	kx = m.Env.PyDict_SetItem(m, b, eS, D)
	a = m.M
	eT = kx
a4:
	eU = 0
	if eU <= eT {
		goto a5
	}
	c = ai
	f = b
	d = eU
	e = D
	goto a
a3:
	ky = m.Env.PyObject_SetItem(m, b, eS, D)
	a = m.M
	eT = ky
	goto a4
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	aj = 258
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		o = aj
		p = b
		goto d
	}
	eX = 0
	eY = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[258])))
	kA = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[188])))
	kB = m.Env.PyDict_SetItem(m, u, kz, kA)
	a = m.M
	if kB < eX {
		c = aj
		f = b
		d = eX
		e = u
		goto a
	}
	eZ = 0
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[248])))
	kD = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[249])))
	kE = m.Env.PyDict_SetItem(m, u, kC, kD)
	a = m.M
	if kE < eZ {
		c = aj
		f = b
		d = eZ
		e = u
		goto a
	}
	e1 = 0
	e2 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[220])))
	kG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[192])))
	kH = m.Env.PyDict_SetItem(m, u, kF, kG)
	a = m.M
	if kH < e1 {
		c = aj
		f = b
		d = e1
		e = u
		goto a
	}
	aW = 0
	aE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[262])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[213])))
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[151])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[263])))
	E = Fn7062(m, aE+781808, aW, kI, aW, kJ, kK, kL)
	a = m.M
	if E == aW {
		c = aj
		f = b
		d = aW
		e = u
		goto a
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	if aF == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G11
	kP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[264])))
	if kN != kO {
		goto a6
	}
	kQ = m.Env.PyDict_SetItem(m, b, e3, E)
	a = m.M
	e4 = kQ
a7:
	e5 = 0
	if e5 <= e4 {
		goto a8
	}
	c = aj
	f = b
	d = E
	e = e5
	goto a
a6:
	kR = m.Env.PyObject_SetItem(m, b, e3, E)
	a = m.M
	e4 = kR
	goto a7
a8:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	e8 = 127
	e9 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[212])))
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[154])))
	P = Fn7063(m, kS, kT, b)
	a = m.M
	if P == 0 {
		o = e8
		p = b
		goto d
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fa = 0
	fb = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[151])))
	kW = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[212])))
	kX = m.Env.PyDict_SetItem(m, kV, kW, P)
	a = m.M
	if kX < fa {
		c = e8
		f = b
		d = P
		e = fa
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fc {
		goto V
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fd
	if fd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fe {
		goto W
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ff
	if ff != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		goto c
	}
	fg = 0
	fh = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[151])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[265])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ak)
	a = m.M
	if !(fg <= k0) {
		c = 1
		f = ak
		d = 0
		e = fg
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fj
	if fj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
ab:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto f
	}
	k9 = m.G1
	la = m.G3
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	m.Env.PyErr_SetString(m, lb, k9+14648)
	a = m.M
	goto f
ad:
	fA = 0
	goto ae
}
func Fn10922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	qR = m.G9
	if l0 == qR {
		goto ao
	}
	qS = m.G10
	if l0 == qS {
		goto ao
	}
	qT = m.G5
	if l0 != qT {
		goto bV
	}
ao:
	qU = m.G9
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
	Fn10711(m, qM+40665, ek, qM+2414)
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
	qV = m.G9
	if l1 == qV {
		goto ap
	}
	qW = m.G10
	if l1 == qW {
		goto ap
	}
	qX = m.G5
	if l1 != qX {
		goto b0
	}
ap:
	qY = m.G9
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
	qZ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[266])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[267])))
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
	q5 = m.G21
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
	y = Fn10701(m, ch, h7, h8)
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
	q1 = m.G16
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, h1, q2)
	a = m.M
	if q3 != 0 {
		goto b8
	}
	ek = 705
	goto c
as:
	h2 = Fn10718(m, fQ)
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
	q6 = m.G31
	if id == q6 {
		goto cb
	}
	q7 = m.G32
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
	rn = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[266])))
	fY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[268])))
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
	rt = m.G21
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
	t = Fn10701(m, co, iT, iU)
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
	rv = m.G31
	if iZ == rv {
		goto ci
	}
	rw = m.G32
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
	rQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[266])))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[268])))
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
	rW = m.G21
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
	u = Fn10701(m, cx, jI, jJ)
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
	Fn10711(m, os+40665, K, os+2414)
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
	Fn10711(m, qh+40665, hM, qh+2414)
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
	u0 = Fn10874(m)
	a = m.M
	if u0 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g9
	u1 = m.G1
	u2 = m.G22
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+45284, b+144)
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
	g9 = rh + 21920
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
	rb = m.G22
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+104371, b+112)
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
	io = 21920
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = in + io
	re = m.G22
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, in+45284, b+128)
	a = m.M
	hn = fV
	ho = im
	goto aa
cA:
	io = 104833
	goto cB
cv:
	rj = m.G1
	be = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if be == 0 {
		g9 = rj + 104833
		ha = 1
		hb = 0
		goto ab
	}
	rk = m.G1
	cm = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		g9 = rk + 21920
		ha = 2
		hb = be
		goto ab
	}
	iA = 0
	rl = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rm = Fn10872(m, rl, 3)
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
	rp = m.G16
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, iN, rq)
	a = m.M
	if rr == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	iO = Fn10718(m, fY)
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
	uV = Fn10874(m)
	a = m.M
	if uV != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	uW = m.G1
	uX = m.G22
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, uW+45284, b+96)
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
	dc = rI + 21920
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
	rC = m.G22
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_Format(m, rD, rB+104371, b+64)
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
	jb = 21920
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ja + jb
	rF = m.G22
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, ja+45284, b+80)
	a = m.M
	g7 = f5
	g8 = i9
	goto ac
cO:
	jb = 104833
	goto cP
cH:
	rK = m.G1
	f8 = 0
	ai = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		jq = 0
		dc = rK + 104833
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
		dc = rL + 21920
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
		dc = rM + 21920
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
		dc = rN + 21920
		dd = 4
		de = bi
		df = ai
		dg = aq
		goto e
	}
	jr = 0
	rO = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	rP = Fn10872(m, rO, 5)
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
	rS = m.G16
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
	jD = Fn10718(m, f9)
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
	rY = m.G31
	if jO == rY {
		goto cT
	}
	rZ = m.G32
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
	kt = Fn10923(m, f, g)
	a = m.M
	if kt < ks {
		g3 = gk
		goto ae
	}
	if kt != 0 {
		goto a5
	}
	sn = m.G5
	so = m.G10
	sp = m.G9
	ku = base.B2i32(f == sp) | (base.B2i32(f == so) | base.B2i32(f == sn))
	if ku != 1 {
		goto c0
	}
	sq = m.G9
	kx = base.B2i32(f == sq)
c1:
	if kx == 0 {
		goto a6
	}
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[269])))
	bo = Fn10694(m, ss)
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
	uQ = Fn10874(m)
	a = m.M
	if uQ != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uR = m.G1
	uS = m.G22
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_Format(m, uT, uR+45284, b+48)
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
	c7 = sb + 21920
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
	r5 = m.G22
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_Format(m, r6, r4+104371, b+16)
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
	j0 = 21920
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jZ + j0
	r8 = m.G22
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_Format(m, r9, jZ+45284, b+32)
	a = m.M
	g4 = gg
	g5 = jY
	goto af
dd:
	j0 = 104833
	goto de
c6:
	sd = m.G1
	gj = 0
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aj == 0 {
		kf = 0
		c7 = sd + 104833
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
		c7 = se + 21920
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
		c7 = sf + 21920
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
		c7 = sg + 21920
		c8 = ar
		c9 = bm
		da = 4
		db = aj
		goto f
	}
	kg = 0
	sh = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	si = Fn10872(m, sh, 5)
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
	sv = m.G9
	kN = base.B2i32(f == sv)
dg:
	if kN == 0 {
		goto bc
	}
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[270])))
	bp = Fn10694(m, sx)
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
	su = m.G21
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
	kH = Fn10701(m, as, eP, eQ)
	a = m.M
	Fn10673(m, cH)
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
	sI = m.G9
	if d == sI {
		goto bg
	}
	sJ = m.G10
	if d == sJ {
		goto bg
	}
	sK = m.G5
	if d != sK {
		goto dm
	}
bg:
	sL = m.G9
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
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[271])))
	an = Fn10694(m, sV)
	a = m.M
	if an == 0 {
		goto bj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sX = m.G21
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
	cO = Fn10701(m, cN, lx, ly)
	a = m.M
	Fn10673(m, gv)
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
	sZ = m.G21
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
	lF = Fn10701(m, au, eV, eU)
	a = m.M
	Fn10673(m, cR)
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
	sy = m.G9
	if z == sy {
		goto bn
	}
	sz = m.G10
	if z == sz {
		goto bn
	}
	sA = m.G5
	if z != sA {
		goto dx
	}
bn:
	sB = m.G9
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
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[271])))
	ak = Fn10694(m, sD)
	a = m.M
	if ak == 0 {
		goto bf
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sF = m.G21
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
	cJ = Fn10701(m, cI, k0, k1)
	a = m.M
	Fn10673(m, gq)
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
	sH = m.G21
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
	k8 = Fn10701(m, at, eR, eS)
	a = m.M
	Fn10673(m, cM)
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
	s0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s0
	gA = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[273])))
	r = m.Env.PyObject_VectorcallMethod(m, s1, b+160, int32(-2147483646), gA)
	a = m.M
	Fn10673(m, e)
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
	bq = Fn10866(m, r, -1, 1)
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[274])))
	lM = Fn10924(m, bq, s3)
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
	s4 = Fn10925(m, r)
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
	uN = m.G12
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+61493, b)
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
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[275])))
	A = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, d, s6)
	a = m.M
	if A == 0 {
		e6 = 737
		e7 = 0
		goto aj
	}
	s7 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[272])))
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
	tl = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tl
	l9 = 0
	tm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[273])))
	ma = m.Env.PyObject_VectorcallMethod(m, tm, b+160, int32(-2147483646), l9)
	a = m.M
	Fn10673(m, d)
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
	ta = m.G27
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
	l5 = Fn10856(m, tk)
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
	tn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tn
	mc = 0
	to = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[273])))
	br = m.Env.PyObject_VectorcallMethod(m, to, b+160, int32(-2147483646), mc)
	a = m.M
	Fn10673(m, d)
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
	J = Fn10873(m, r, br)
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
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[276])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bs = Fn10701(m, tt, b+164, -2147483646)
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
	tu = Fn10926(m, J, bs)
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
	tv = m.G32
	if ms == tv {
		goto ee
	}
	tw = m.G31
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
	tz = m.G32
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
	Fn10673(m, E)
	a = m.M
	nm = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[278])))
	nn = Fn10915(m, x, uf)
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
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[271])))
	ab = Fn10694(m, t0)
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
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[274])))
	tY = Fn10927(m, w, tX)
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
	v = Fn10866(m, s, -1, 1)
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
	tD = m.G23
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn10733(m, mB, tE)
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
	mE = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[279])))
	if v == mE {
		goto bH
	}
	tH = m.G5
	if v == tH {
		goto es
	}
	tI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tJ = m.G27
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[278])))
	mP = Fn10915(m, v, tV)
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
	mM = Fn10856(m, tT)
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
	t3 = m.G9
	if B == t3 {
		goto bL
	}
	t4 = m.G10
	if B == t4 {
		goto bL
	}
	t5 = m.G5
	if B != t5 {
		goto eK
	}
bL:
	t6 = m.G9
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
	gP = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[272])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m2 {
		ag = gP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m2 + 1
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[272])))
	ag = t9
h:
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ub = m.G21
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
	cY = Fn10701(m, cX, m8, m7)
	a = m.M
	Fn10673(m, gS)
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
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[272])))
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
	ud = m.G21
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
	nh = Fn10701(m, aw, e1, e0)
	a = m.M
	Fn10673(m, c1)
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
	Fn10860(m, bu, b+204, b+200, b+196)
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
	Fn10673(m, bv)
	a = m.M
	Fn10673(m, bv)
	a = m.M
	Fn10673(m, bv)
	a = m.M
	Fn10673(m, bv)
	a = m.M
	Fn10673(m, bv)
	a = m.M
	uk = m.G41
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = Fn10861(m, bu, ul)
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
	Fn10862(m, bu, un, uo, up)
	a = m.M
	aa = bt
	E = x
	goto g
eV:
	uw = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[279])))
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
	uz = m.G27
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
	uK = Fn10927(m, w, x)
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
	Fn10862(m, bu, ut, uu, uv)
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
	Fn10673(m, uq)
	a = m.M
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gV
	ur = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10673(m, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gV
	us = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn10673(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gV
	aa = bt
	E = x
	goto g
eW:
	uj = Fn10935(m, w)
	a = m.M
	c2 = uj
	goto eX
e1:
	nC = 0
	uJ = m.Env.PyObject_RichCompare(m, x, nv, int32(2))
	a = m.M
	nD = Fn10856(m, uJ)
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
