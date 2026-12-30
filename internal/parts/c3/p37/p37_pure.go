//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p36"
	"unsafe"
)

func Fn2955(m *base.Module, l0 int32) int32 {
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
	lg = m.Env.Py_EnterRecursiveCall(m, lf+10430)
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
	m.Env.PyErr_SetString(m, lk, li+41256)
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
	Fn2794(m, ky+57285, Y, ky+779)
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
	lw = m.Env.Py_EnterRecursiveCall(m, lv+10430)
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
	m.Env.PyErr_SetString(m, lA, ly+41256)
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
	lM = m.Env.Py_EnterRecursiveCall(m, lL+10430)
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
	m.Env.PyErr_SetString(m, lQ, lO+41256)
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
	Fn2762(m, pW)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	pX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2762(m, pX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	Fn2762(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2762(m, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2762(m, pZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn2762(m, bz)
	a = m.M
	Fn2762(m, by)
	a = m.M
	Fn2762(m, bw)
	a = m.M
	p0 = m.G54
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = Fn2956(m, ce, p1)
	a = m.M
	if p2 != 0 {
		goto b4
	}
	al = 583
d:
	Fn2958(m, ce, du, dt, dv)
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
	n1 = m.G23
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
	aK = Fn2784(m, bg, g8, g7, di)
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
	bW = Fn2915(m, ap, aq, cV)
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
	gh = Fn2784(m, nb, b+4, -2147483646, b3)
	a = m.M
	Fn2762(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	if gh != 0 {
		goto c5
	}
	b4 = 559
aN:
	I = 0
	Fn2762(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	Fn2762(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	Fn2762(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	nc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2762(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	nd = m.G54
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = Fn2956(m, b1, ne)
	a = m.M
	if nf == I {
		L = b4
		goto c
	}
	gi = m.G1
	Fn2794(m, gi+57285, b4, gi+779)
	a = m.M
	Fn2957(m, b1, b+44, b+40, b+36)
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
	Fn2762(m, J)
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
	K = Fn2776(m, nu)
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
	ny = m.G14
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
	nC = m.G23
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
	bd = Fn2784(m, au, b6, b7, 0)
	a = m.M
	Fn2762(m, bc)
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
	Fn2831(m, bd, gG, gG)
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
	Fn2958(m, b1, c8, c6, c7)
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
	mz = m.G18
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
	cY = Fn2797(m, cX)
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
	mW = m.G23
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
	aF = Fn2784(m, a9, fO, fN, fP)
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
	mL = m.G18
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
	fE = Fn2797(m, c0)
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
	Fn2762(m, c8)
	a = m.M
	Fn2762(m, c6)
	a = m.M
	Fn2762(m, c7)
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
	nQ = m.G18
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
	gY = Fn2797(m, dg)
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
	om = m.G23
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
	bj = Fn2784(m, bi, hH, hG, dn)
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
	ob = m.G18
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
	dm = Fn2797(m, dl)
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
	oR = m.G18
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
	dx = Fn2797(m, dw)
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
	oW = m.G18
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
	in = Fn2797(m, dy)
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
	o1 = m.G18
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, ir, o2)
	a = m.M
	if o3 == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	is = Fn2797(m, dz)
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
	o9 = m.G23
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
	pd = m.G23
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
	d = Fn2784(m, ay, ci, ch, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn2762(m, bp)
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
	Fn2762(m, du)
	a = m.M
	Fn2762(m, dt)
	a = m.M
	Fn2762(m, dv)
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
	pl = m.G37
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	Fn2831(m, pm, cj, cj)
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
	ak = Fn2776(m, pz)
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
	pF = m.G23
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
	bs = Fn2784(m, aA, cp, co, dD)
	a = m.M
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2762(m, pG)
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
	Fn2762(m, jk)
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
	U = Fn2776(m, pK)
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
	pQ = m.G23
	if pP == pQ {
		goto ec
	}
	bu = 0
	aC = U
	cq = -2147483646
	cr = cd
W:
	pR = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pR
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	jx = 0
	dJ = Fn2784(m, aC, cr, cq, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	Fn2762(m, bu)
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
	Fn2794(m, dO+57285, 583, dO+779)
	a = m.M
	Fn2957(m, ce, b+36, b+28, b+32)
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
	Fn2762(m, V)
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
	W = Fn2776(m, p9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bA = 586
	if W == 0 {
		al = bA
		goto d
	}
	qa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qb = m.G23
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
	bD = Fn2784(m, aD, cv, cu, 0)
	a = m.M
	Fn2762(m, bC)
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
	Fn2831(m, bD, j4, j4)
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
func Fn5116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+64786)
	a = m.M
	return 0
}
func Fn6475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, hU, b, dw, cv, cw, dx, cx, dy, cy, dz, hV, hW, dA, hX, bY int32
	var dB, bZ, hY, cz, hZ, b0, dC, cA, cB, dD, cC, dE, h0, b1, dF, a2 int32
	var h1, dG, dH, h2, h3, h4, a3, dI, b2, au, h5, cD, h6, a4, dJ, dK int32
	var h7, h8, h9, dL, u, ia, dM, ib, dN, ic, id, p, cE, dO, dP, dQ int32
	var ie, ig, P, dR, ih, ii, c, dS, dT, dU, dV, dW, dX, cF, v, ij int32
	var cG, dY, ik, il, Q, im, dZ, in, d0, io, ip, h, iq, d1, d2, ir int32
	var cH, is, a5, d3, d4, it, iu, iv, d5, w, iw, d6, ix, d7, iy, iz int32
	var x, d8, d9, ea, eb, ec, ed, ee, ef, iA, iB, cI, cJ, eg, eh, ei int32
	var ej, av, a6, ek, el, I, em, en, eo, ep, eq, iC, iD, q, er, iE int32
	var iF, es, et, eu, ev, ew, b3, cK, iG, ex, iH, cL, b4, b5, b6, ey int32
	var l, b7, a7, iI, y, z, r, A, iJ, iK, ez, iL, cM, eA, cN, eB int32
	var eC, cO, cP, eD, eE, iM, iN, iO, a8, eF, eG, R, b8, eH, eI, eJ int32
	var eK, iP, iQ, aw, eL, eM, eN, eO, a9, b9, eP, eQ, eR, iR, eS, iS int32
	var iT, eT, f, d, g, eU, iU, cQ, iV, ba, eV, eW, iW, iX, iY, eX int32
	var B, iZ, eY, i0, eZ, i1, i2, J, bb, e0, e1, e2, i3, i4, C, i5 int32
	var i6, i7, i8, i9, cR, e3, e4, e5, e6, e7, ja, ca, jb, e8, jc, jd int32
	var cS, e9, je, fa, jf, jg, D, fb, jh, fc, ji, fd, jj, jk, bc, fe int32
	var ff, i, fg, jl, cT, jm, bd, fh, fi, jn, jo, jp, fj, E, jq, fk int32
	var jr, fl, js, jt, S, fm, fn, be, cU, n, fo, fp, cV, ju, fq, fr int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, cb, jG, cc, cW, fs int32
	var e, ft, jH, cX, jI, bf, fu, fv, jJ, jK, jL, fw, F, jM, fx, jN int32
	var fy, jO, jP, K, fz, fA, jQ, jR, fB, fC, cY, T, fD, o, fE, fF int32
	var fG, fH, cZ, jS, fI, fJ, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, cd, fK, j4, ce, c0, fL, j, fM, fN, fO, bg, cf, cg, j5, j6 int32
	var c1, fP, fQ, fR, fS, fT, fU, c2, j7, k, U, fV, fW, j8, ch, ci int32
	var c3, G, c4, fX, j9, fY, fZ, c5, ka, bh, c6, f0, kb, f1, f2, kc int32
	var f3, cj, ck, c7, f4, kd, f5, f6, ke, f7, kf, kg, kh, f8, f9, ga int32
	var gb, gc, gd, ge, ki, c8, kj, bi, gf, gg, kk, kl, km, gh, H, kn int32
	var gi, ko, gj, kp, kq, s, gk, gl, gm, gn, kr, c9, ks, bj, gp, gq int32
	var kt, ku, kv, gr, L, gs, kw, da, kx, bk, gt, gu, ky, kz, kA, gv int32
	var V, kB, kC, db, dc, gw, gx, gy, gz, W, ax, gA, gB, kD, X, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, ay, az, aA, aB, g0, dd, de, df, dg int32
	var dh, di, dj, g1, bl, bm, bn, bo, bp, bq, br, bs, bt, g2, g3, g4 int32
	var g5, g6, g7, g8, cl, aC, aD, N, aE, aF, aG, aH, aI, aJ, aK, g9 int32
	var ha, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, hb, hc, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, hd, he, bF, bG, bH, cm, bI, bJ, bK, bL, bM, ak, al, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, aW, aX, aY, aZ, a0, a1 int32
	var hr, bN, bO, bP, bQ, bR, bS, bT, bU, bV, hs, ht, am, an, ao, ap int32
	var aq, ar, as, at, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var t, O, cn, hG, hH, co, hI, hJ, cp, hK, hL, hM, cq, kE, kF, kG int32
	var cr, hN, hO, cs, hP, hQ, ct, hR, hS, hT, bW, bX int32
	var kH, kI int64
	_, _, _ = h1, h4, kG
	cu = 0
	hU = m.G0
	b = hU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dw = m.G1
	kH = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kI
	if l3 == cu {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto o
	}
	if cv == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 20997
	h1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a5
	}
	dG = a2 + 4790
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	if l2 < 2 {
		goto a7
	}
	dH = 3
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	h2 = m.G15
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, a2+99579, b)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == 0 {
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hP {
		goto p
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hQ
	if hQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ct == 0 {
		goto q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hR {
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hS
	if hS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
q:
	hT = m.G1
	Fn6339(m, hT+40691, 224, hT+1169)
	a = m.M
	bW = b
	bX = 0
g:
	m.G0 = bW + 112
	return bX
o:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cr == 0 {
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq + 40741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq + 20997
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, cq+99579, b+32)
	a = m.M
	goto o
d:
	dI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[43])))
	cD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[44])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, h5, cD, h6)
	a = m.M
	if a4 == 0 {
		goto a9
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dJ {
		u = a4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dJ + 1
	u = a4
V:
	ia = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[45])))
	ib = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dN == 0 {
		goto ba
	}
	ic = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, u, dM)
	a = m.M
	p = ic
bb:
	if p != 0 {
		goto bc
	}
	cE = 0
	d8 = u
	d9 = 225
	ea = cE
	eb = cE
	ec = cE
bd:
	ed = 0
	dd = d8
	de = ed
	df = d9
	dg = ea
	dh = eb
	di = ec
	dj = ed
W:
	g1 = 0
	bl = dd
	bm = de
	bn = g1
	bo = df
	bp = dg
	bq = dh
	br = di
	bs = dj
	bt = g1
h:
	g2 = 0
	aL = bl
	aM = bm
	aN = bn
	aO = bo
	aP = bp
	aQ = bq
	aR = br
	aS = bs
	aT = bt
	aU = g2
	aV = g2
r:
	hd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hd {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = he
	if he != 0 {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bF = aM
	bG = b
	bH = aN
	cm = aO
	bI = aP
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	ak = aU
	al = aV
s:
	if al == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto t
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ak == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	hj = m.G1
	Fn6339(m, hj+40691, cm, hj+1169)
	a = m.M
	hk = 0
	if bI != 0 {
		bN = bF
		bO = bG
		bP = bH
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = hk
		goto v
	}
	am = bF
	an = bG
	ao = bH
	ap = bJ
	aq = bK
	ar = bL
	as = bM
	at = hk
w:
	if ap == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if ar == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto A
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if as == 0 {
		goto B
	}
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto B
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	if ao == 0 {
		t = an
		O = at
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hE {
		t = an
		O = at
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hF
	if hF != 0 {
		t = an
		O = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	t = an
	O = at
i:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if cn == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	co = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if co == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if cp == 0 {
		bW = t
		bX = O
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		bW = t
		bX = O
		goto g
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hL
	if hL != 0 {
		bW = t
		bX = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bW = t
	bX = O
	goto g
Q:
	switch l2 + -2 {
	case 0:
		cA = cu
		goto X
	case 1:
		goto be
	default:
		goto a4
	}
R:
	hV = m.G1
	hW = Fn6448(m, l3, l1+l2<<2, b+80, b+64, l2, cv, hV+40741)
	a = m.M
	if hW < 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dA != 0 {
		bZ = dA
		goto bf
	}
	hX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[46])))
	dB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dB + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = bY
bf:
	if 1 < uint32(l2) {
		a3 = bZ
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if hY == 0 {
		hM = l2
		goto U
	}
	cz = l2 + 1
	if cz == 2 {
		a3 = bZ
		goto d
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b+64+cz<<2)))
	if hZ == 0 {
		hM = cz
		goto U
	}
	a3 = bZ
	goto d
S:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	goto R
T:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	goto S
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dx + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	goto T
X:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dE + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	if cA != 0 {
		a3 = cA
		goto d
	}
	h0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[46])))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	a3 = b1
	goto d
be:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cA = b0
	goto X
a5:
	dG = a2 + 5543
	goto a6
a7:
	dH = 2
	goto a8
v:
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hs {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht
	if ht != 0 {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	am = bN
	an = bO
	ao = bP
	ap = bR
	aq = bS
	ar = bT
	as = bU
	at = bV
	goto w
a:
	hr = m.G1
	Fn6339(m, hr+40691, aW, hr+1169)
	a = m.M
	bN = aX
	bO = b
	bP = aY
	bQ = c
	bR = aZ
	bS = h
	bT = a0
	bU = a1
	bV = 0
	goto v
Y:
	hq = 0
	aW = hn
	aX = ho
	aY = hq
	aZ = Q
	a0 = hp
	a1 = hq
	goto a
Z:
	hn = hl
	ho = 0
	hp = hm
	goto Y
E:
	hl = 231
	hm = 0
	goto Z
j:
	if bu == 0 {
		bF = bv
		bG = b
		bH = bw
		cm = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		ak = bD
		al = bE
		goto s
	}
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto r
e:
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	if hc != 0 {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bu = Y
	bv = aa
	bw = ab
	bx = ac
	by = ad
	bz = ae
	bA = af
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	goto j
aa:
	if dl == 0 {
		bu = dk
		bv = dm
		bw = dn
		bx = do
		by = dp
		bz = dq
		bA = dr
		bB = ds
		bC = dt
		bD = du
		bE = dv
		goto j
	}
	Y = dk
	Z = dl
	aa = dm
	ab = dn
	ac = do
	ad = dp
	ae = dq
	af = dr
	ag = ds
	ah = dt
	ai = du
	aj = dv
	goto e
b:
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g9 {
		goto ab
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ha
	if ha != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	dk = aC
	dl = aD
	dm = aF
	dn = aE
	do = aG
	dp = c
	dq = aK
	dr = h
	ds = aH
	dt = aI
	du = aJ
	dv = 0
	goto aa
ac:
	cl = 0
	aC = cl
	aD = g4
	N = g5
	aE = cl
	aF = g6
	aG = g7
	aH = I
	aI = cl
	aJ = cl
	aK = g8
	goto b
ad:
	g3 = 0
	aW = 236
	aX = f
	aY = g3
	aZ = d
	a0 = g
	a1 = g3
	goto a
ae:
	aW = 242
	aX = f
	aY = 0
	aZ = d
	a0 = g
	a1 = i
	goto a
c:
	g0 = 0
	Y = ay
	Z = az
	aa = f
	ab = g0
	ac = aA
	ad = c
	ae = d
	af = h
	ag = g
	ah = i
	ai = g0
	aj = aB
	goto e
af:
	gZ = 0
	ay = gZ
	az = gY
	aA = 242
	aB = gZ
	goto c
ag:
	gX = 0
	aC = gX
	aD = gX
	N = gP
	aE = gQ
	aF = gR
	aG = gS
	aH = gT
	aI = gU
	aJ = gV
	aK = gW
	goto b
ah:
	eU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[43])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[47])))
	iV = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cQ, iV)
	a = m.M
	if ba == 0 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eV {
		B = ba
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV + 1
	B = ba
ai:
	iZ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[48])))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if eZ == 0 {
		goto bp
	}
	i1 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, B, eY)
	a = m.M
	J = i1
bq:
	if J != 0 {
		goto br
	}
	bb = 0
	Y = bb
	Z = B
	aa = f
	ab = bb
	ac = 236
	ad = c
	ae = d
	af = h
	ag = g
	ah = bb
	ai = bb
	aj = bb
	goto e
aj:
	eT = m.G1
	Fn6339(m, eT+40691, 225, eT+1169)
	a = m.M
	t = b
	O = 0
	goto i
a9:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bs
	}
	h7 = m.G18
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dK, h8)
	a = m.M
	if h9 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dL = Fn6382(m, cD)
	a = m.M
	if dL == 0 {
		goto aj
	}
	u = dL
	goto V
ba:
	id = m.Env.PyObject_GetAttr(m, u, dM)
	a = m.M
	p = id
	goto bb
bt:
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto ak
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ef
	if ef != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iB = m.G23
	if iA == iB {
		goto bu
	}
	av = 0
	a6 = x
	ek = b + 84
	el = -2147483646
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	I = Fn6366(m, a6, ek, el)
	a = m.M
	if av == 0 {
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		goto al
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
al:
	if I == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[49])))
	q = Fn6366(m, iD, b+84, -2147483647)
	a = m.M
	if q != 0 {
		goto bw
	}
	hn = 232
	ho = eq
	hp = I
	goto Y
bc:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ + 1
bx:
	ie = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	ig = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[50])))
	if P == 0 {
		cF = p
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dR + 1
bz:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[51])))
	c = m.Env.PyObject_VectorcallMethod(m, ii, b+80, int32(-2147483646), P)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if c != 0 {
		goto bA
	}
	cF = 0
by:
	v = 0
	dk = v
	dl = cF
	dm = v
	dn = v
	do = 225
	dp = v
	dq = v
	dr = v
	ds = v
	dt = v
	du = v
	dv = cF
	goto aa
bA:
	ij = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[52])))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		Q = cG
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[52])))
	Q = il
bB:
	im = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[53])))
	in = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d0 == 0 {
		goto bC
	}
	io = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, b2, dZ)
	a = m.M
	h = io
bD:
	if h != 0 {
		goto bE
	}
	hl = 229
	hm = 0
	goto Z
bC:
	ip = m.Env.PyObject_GetAttr(m, b2, dZ)
	a = m.M
	h = ip
	goto bD
bE:
	iq = m.G5
	if h == iq {
		d1 = 0
		f = d1
		d = Q
		g = d1
		goto ah
	}
	d2 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43])))
	cH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[54])))
	is = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cH, is)
	a = m.M
	if a5 == 0 {
		goto bF
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d3 {
		w = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d3 + 1
	w = a5
aq:
	iw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[55])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d7 == 0 {
		goto bG
	}
	iy = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	x = iy
bH:
	if x != 0 {
		goto bt
	}
	d8 = w
	d9 = 231
	ea = c
	eb = Q
	ec = h
	goto bd
bF:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bI
	}
	it = m.G18
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, d4, iu)
	a = m.M
	if iv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	d5 = Fn6382(m, cH)
	a = m.M
	if d5 == 0 {
		goto E
	}
	w = d5
	goto aq
bG:
	iz = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	x = iz
	goto bH
bu:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eg + 1
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	av = cJ
	a6 = cI
	ek = b + 80
	el = 3
	goto bv
bw:
	er = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iE = m.G31
	if er == iE {
		goto bL
	}
	iF = m.G32
	if er != iF {
		goto bM
	}
bL:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if es <= 1073741823 {
		goto bN
	}
	l = q
	b7 = 0
	a7 = 0
G:
	iI = m.G10
	y = iI
	z = 0
	r = Q
	A = b7
H:
	if a7 != 0 {
		goto bO
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iK = m.G31
	ez = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iJ != iK {
		goto bP
	}
	if ez <= A {
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(iL+A<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if eA < 1073741824 {
		eC = eA
		cO = cM
		goto as
	}
	cP = cM
at:
	R = cP
	b8 = A + 1
bQ:
	if z == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ + 1
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eK {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eK + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	aw = m.Env.PyObject_VectorcallMethod(m, iQ, b+80, int32(-2147483645), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	if aw != 0 {
		goto bT
	}
	a9 = 0
	Y = a9
	Z = l
	aa = R
	ab = a9
	ac = 233
	ad = c
	ae = r
	af = h
	ag = I
	ah = a9
	ai = a9
	aj = a9
	goto e
aw:
	if 1073741823 < cL {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	ey = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = b4
	b7 = b5
	a7 = b6
	goto G
bM:
	ev = 232
	ew = 0
	b3 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b3 != 0 {
		goto bU
	}
	cK = 0
	gP = q
	gQ = cK
	gR = ew
	gS = ev
	gT = I
	gU = cK
	gV = cK
	gW = Q
	goto ag
bN:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	eu = 0
	cL = et
	b4 = q
	b5 = eu
	b6 = eu
	goto aw
bU:
	iG = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	if ex == 0 {
		g4 = b3
		g5 = q
		g6 = ew
		g7 = ev
		g8 = Q
		goto ac
	}
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	cL = iH
	b4 = b3
	b5 = -1
	b6 = ex
	goto aw
k:
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	f = z
	d = r
	g = I
	goto ah
bO:
	eD = m.T0[a7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eD != 0 {
		R = eD
		b8 = A
		goto bQ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	iM = m.G27
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn6373(m, eE, iN)
	a = m.M
	if iO != 0 {
		goto bV
	}
	a8 = 0
	Y = a8
	Z = l
	aa = z
	ab = a8
	ac = 232
	ad = c
	ae = r
	af = h
	ag = I
	ah = a8
	ai = a8
	aj = a8
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(cO))) = eC + 1
	cP = cO
	goto at
bP:
	if ez <= A {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eB {
		cP = cN
		goto at
	}
	eC = eB
	cO = cN
	goto as
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bT:
	b9 = Fn6468(m, r, aw, 1)
	a = m.M
	if b9 == 0 {
		g4 = l
		g5 = aw
		g6 = R
		g7 = 233
		g8 = r
		goto ac
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto ay
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	iR = m.G9
	if 1073741823 < eR {
		y = iR
		z = R
		r = b9
		A = b8
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	iS = m.G9
	if eS != 0 {
		y = iS
		z = R
		r = b9
		A = b8
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	iT = m.G9
	y = iT
	z = R
	r = b9
	A = b8
	goto H
bo:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto bW
	}
	iW = m.G18
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eW, iX)
	a = m.M
	if iY == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eX = Fn6382(m, cQ)
	a = m.M
	if eX == 0 {
		goto ad
	}
	B = eX
	goto ai
bp:
	i2 = m.Env.PyObject_GetAttr(m, B, eY)
	a = m.M
	J = i2
	goto bq
br:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto az
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	e2 = 236
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[57])))
	C = m.Env.PyObject_RichCompare(m, J, i4, int32(5))
	a = m.M
	if C == 0 {
		dd = J
		de = f
		df = e2
		dg = c
		dh = d
		di = h
		dj = g
		goto W
	}
	i5 = m.G9
	if C == i5 {
		goto aA
	}
	i6 = m.G10
	if C == i6 {
		goto aA
	}
	i7 = m.G5
	if C != i7 {
		goto bX
	}
aA:
	i8 = m.G9
	cR = base.B2i32(C == i8)
bY:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto aB
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	e5 = 0
	if e5 <= cR {
		goto bZ
	}
	bl = J
	bm = f
	bn = e5
	bo = e2
	bp = c
	bq = d
	br = h
	bs = g
	bt = 0
	goto h
bX:
	i9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cR = i9
	goto bY
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto aC
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if cR == 0 {
		goto b0
	}
	jb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[58])))
	if ca == 0 {
		goto b1
	}
	jc = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	cS = jc
b2:
	if cS != 0 {
		i = cS
		goto l
	}
	e9 = 0
	aW = 237
	aX = f
	aY = e9
	aZ = d
	a0 = g
	a1 = e9
	goto a
l:
	fg = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[43])))
	cT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[59])))
	jm = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cT, jm)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fh {
		E = bd
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh + 1
	E = bd
aD:
	jq = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[60])))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fl == 0 {
		goto b4
	}
	js = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, E, fk)
	a = m.M
	S = js
b5:
	if S == 0 {
		gY = E
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aE
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cU = 242
	n = Fn6366(m, S, b+84, -2147483647)
	a = m.M
	if n == be {
		bl = S
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	fo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ju = m.G14
	if cV != ju {
		goto b6
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if fq <= 1073741823 {
		goto b7
	}
	e = n
J:
	ft = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[43])))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	jI = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cX, jI)
	a = m.M
	if bf == 0 {
		goto b8
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fu {
		F = bf
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fu + 1
	F = bf
aG:
	jM = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[60])))
	jN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if fy == 0 {
		goto b9
	}
	jO = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, F, fx)
	a = m.M
	K = jO
ca:
	if K != 0 {
		goto cb
	}
	ay = e
	az = F
	aA = 242
	aB = 0
	goto c
b0:
	je = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[61])))
	if ca == 0 {
		goto cc
	}
	jf = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	D = jf
cd:
	if D != 0 {
		goto ce
	}
	fb = 0
	aW = 239
	aX = f
	aY = fb
	aZ = d
	a0 = g
	a1 = fb
	goto a
b1:
	jd = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	cS = jd
	goto b2
cc:
	jg = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	D = jg
	goto cd
ce:
	jh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[62])))
	ji = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fd == 0 {
		goto cf
	}
	jj = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, D, fc)
	a = m.M
	bc = jj
cg:
	if bc != 0 {
		goto ch
	}
	dd = D
	de = f
	df = 239
	dg = c
	dh = d
	di = h
	dj = g
	goto W
cf:
	jk = m.Env.PyObject_GetAttr(m, D, fc)
	a = m.M
	bc = jk
	goto cg
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		i = bc
		goto l
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		i = bc
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = bc
	goto l
b3:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto ci
	}
	jn = m.G18
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, fi, jo)
	a = m.M
	if jp == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	fj = Fn6382(m, cT)
	a = m.M
	if fj == 0 {
		goto ae
	}
	E = fj
	goto aD
b4:
	jt = m.Env.PyObject_GetAttr(m, E, fk)
	a = m.M
	S = jt
	goto b5
aH:
	if 1073741823 < cW {
		e = cc
		goto J
	}
	fs = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		e = cc
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = cc
	goto J
b6:
	jv = m.G12
	if cV != jv {
		goto cj
	}
	jw = m.G12
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
	jy = m.T0[jx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cb = jy
aI:
	if cb == 0 {
		gY = n
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = cb
	cW = jG
	goto aH
b7:
	fr = fq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	cc = n
	cW = fr
	goto aH
cj:
	jz = m.G34
	if cV == jz {
		jA = m.G34
		jB = *(*int32)(unsafe.Add(a, uint32(jA)+44))
		jC = m.T0[jB].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cb = jC
		goto aI
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[63])))
	jF = m.Env.PyObject_Format(m, n, jE)
	a = m.M
	cb = jF
	goto aI
b8:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ck
	}
	jJ = m.G18
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, fv, jK)
	a = m.M
	if jL == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	fw = Fn6382(m, cX)
	a = m.M
	if fw == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	F = fw
	goto aG
b9:
	jP = m.Env.PyObject_GetAttr(m, F, fx)
	a = m.M
	K = jP
	goto ca
cb:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jR = m.G14
	if jQ != jR {
		goto cl
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		T = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
	T = c
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fD
	o = Fn6366(m, K, b+84, -2147483647)
	a = m.M
	if o != 0 {
		goto cm
	}
	aC = e
	aD = T
	N = K
	aE = fD
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = 0
	aK = d
	goto b
cl:
	fC = m.Env.PyObject_Str(m, c)
	a = m.M
	if fC != 0 {
		T = fC
		goto aK
	}
	cY = 0
	aC = e
	aD = cY
	N = K
	aE = cY
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = cY
	aK = d
	goto b
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jS = m.G14
	if cZ != jS {
		goto cn
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if fI <= 1073741823 {
		goto co
	}
	j = o
K:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fO = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[64])))
	cf = 242
	cg = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c1 = 2
	fP = j5 + j6 + c1
	fQ = 25
	fR = 31
	fS = 7
	fT = fN<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fN)>>(uint(c1)%32))&fS | (fM<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fM)>>(uint(c1)%32))&fS)
	fU = 4
	if fT < fU {
		goto cp
	}
	c2 = fU
cq:
	j7 = *(*int32)(unsafe.Add(a, uint32(fO+430112+c2<<2)))
	k = m.Env.PyUnicode_New(m, fP, j7)
	a = m.M
	if k == 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	U = c2 >> 1
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fV&32 == 0 {
		goto cr
	}
	if fV&64 != 0 {
		goto cs
	}
	fW = 28
ct:
	ch = k + fW
cu:
	ci = int32(base.Ui32(int32(2147483647)) >> (uint(U) % 32))
	if ci < fP {
		goto m
	}
	c3 = int32(1) << (uint(U) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G == 0 {
		goto L
	}
	if ci < G {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c4&32 == 0 {
		goto cv
	}
	if c4&64 != 0 {
		goto cw
	}
	fX = 28
cx:
	fY = e + fX
cy:
	if int32(uint32(c4)>>2)&7 != c3 {
		goto cz
	}
	fZ = G << (uint(U) % 32)
	if fZ == 0 {
		goto L
	}
	base.MemoryCopy(m, ch, fY, fZ)
L:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh == 0 {
		cj = G
		goto aN
	}
	if ci-bh < G {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if c6&32 == 0 {
		goto cA
	}
	if c6&64 != 0 {
		goto cB
	}
	f0 = 28
cC:
	f1 = bg + f0
cD:
	if int32(uint32(c6)>>2)&7 == c3 {
		goto cE
	}
	f2 = 0
	kc = m.Env.PyUnicode_CopyCharacters(m, k, G, bg, f2, bh)
	a = m.M
	if f2 <= kc {
		goto M
	}
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f8 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f9
	if f9 != 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = e
	az = j
	aA = cf
	aB = cg
	goto c
aO:
	if 1073741823 < c0 {
		j = ce
		goto K
	}
	fL = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		j = ce
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = ce
	goto K
cn:
	jT = m.G12
	if cZ != jT {
		goto cF
	}
	jU = m.G12
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cd = jW
aP:
	if cd != 0 {
		goto cG
	}
	fK = 0
	aL = e
	aM = f
	aN = fK
	aO = 242
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = fK
	aV = o
	goto r
co:
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	ce = o
	c0 = fJ
	goto aO
cF:
	jX = m.G34
	if cZ == jX {
		jY = m.G34
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cd = j0
		goto aP
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[63])))
	j3 = m.Env.PyObject_Format(m, o, j2)
	a = m.M
	cd = j3
	goto aP
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = cd
	c0 = j4
	goto aO
cp:
	c2 = fT
	goto cq
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ch = j8
	goto cu
cs:
	fW = 20
	goto ct
n:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	ge = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[43])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[65])))
	kj = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ki, c8, kj)
	a = m.M
	if bi == 0 {
		goto cH
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		H = bi
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf + 1
	H = bi
aS:
	kn = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[66])))
	ko = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if gj == 0 {
		goto cI
	}
	kp = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, H, gi)
	a = m.M
	s = kp
cJ:
	if s != 0 {
		goto cK
	}
	gk = 0
	aL = H
	aM = f
	aN = k
	aO = 244
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = gk
	aV = gk
	goto r
m:
	kf = m.G1
	kg = m.G24
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+44540)
	a = m.M
	goto N
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fY = j9
	goto cy
cw:
	fX = 20
	goto cx
cz:
	c5 = 0
	ka = m.Env.PyUnicode_CopyCharacters(m, k, c5, e, c5, G)
	a = m.M
	if ka < c5 {
		goto N
	}
	goto L
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ck == 0 {
		goto n
	}
	if ci-ck < cj {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c7&32 == 0 {
		goto cL
	}
	if c7&64 != 0 {
		goto cM
	}
	f4 = 28
cN:
	f5 = j + f4
cO:
	if int32(uint32(c7)>>2)&7 == c3 {
		goto cP
	}
	f6 = 0
	ke = m.Env.PyUnicode_CopyCharacters(m, k, cj, j, f6, ck)
	a = m.M
	if ke < f6 {
		goto N
	}
	goto n
cA:
	kb = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	f1 = kb
	goto cD
cB:
	f0 = 20
	goto cC
M:
	cj = bh + G
	goto aN
cE:
	f3 = bh << (uint(U) % 32)
	if f3 == 0 {
		goto M
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(G<<(uint(U)%32))), f1, f3)
	goto M
cL:
	kd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	f5 = kd
	goto cO
cM:
	f4 = 20
	goto cN
cP:
	f7 = ck << (uint(U) % 32)
	if f7 == 0 {
		goto n
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(cj<<(uint(U)%32))), f5, f7)
	goto n
aT:
	gP = s
	gQ = k
	gR = f
	gS = 244
	gT = g
	gU = i
	gV = 0
	gW = d
	goto ag
aU:
	gO = 0
	aC = L
	aD = gO
	N = s
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = gO
	aK = d
	goto b
O:
	aW = 244
	aX = f
	aY = k
	aZ = d
	a0 = g
	a1 = i
	goto a
cH:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cQ
	}
	kk = m.G18
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gg, kl)
	a = m.M
	if km == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gh = Fn6382(m, c8)
	a = m.M
	if gh == 0 {
		goto O
	}
	H = gh
	goto aS
cI:
	kq = m.Env.PyObject_GetAttr(m, H, gi)
	a = m.M
	s = kq
	goto cJ
cK:
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto aV
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	gn = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[43])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[67])))
	ks = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kr, c9, ks)
	a = m.M
	if bj == 0 {
		goto cR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		L = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gp + 1
	L = bj
aW:
	gs = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[43])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[68])))
	kx = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kw, da, kx)
	a = m.M
	if bk == 0 {
		goto cS
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		V = bk
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gt + 1
	V = bk
aX:
	kB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kC = m.G23
	if kB == kC {
		goto cT
	}
	W = 0
	ax = s
	gA = -2147483648
	gB = b + 80 | 4
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	kD = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[69])))
	if X == 0 {
		goto cV
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gC + 1
cW:
	gD = m.Env.PyObject_Vectorcall(m, ax, gB, gA, X)
	a = m.M
	if W == 0 {
		goto P
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto P
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	gG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	gM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if gD == 0 {
		goto O
	}
	bN = f
	bO = b
	bP = k
	bQ = c
	bR = d
	bS = h
	bT = g
	bU = i
	bV = gD
	goto v
cR:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cX
	}
	kt = m.G18
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gq, ku)
	a = m.M
	if kv == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	gr = Fn6382(m, c9)
	a = m.M
	if gr == 0 {
		goto aT
	}
	L = gr
	goto aW
cS:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto cY
	}
	ky = m.G18
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gu, kz)
	a = m.M
	if kA == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gv = Fn6382(m, da)
	a = m.M
	if gv == 0 {
		goto aU
	}
	V = gv
	goto aX
cT:
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gw + 1
cZ:
	gx = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gx {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gx + 1
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gy {
		goto a2
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gz
	if gz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	W = dc
	ax = db
	gA = 1
	gB = b + 80
	goto cU
cV:
	aC = L
	aD = W
	N = ax
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = V
	aK = d
	goto b
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c3, lv, b, eS, bX, eT, lw, eU, eV, bh, lx, ly, eW, eX, eY, eZ int32
	var e0, e1, h, e2, e3, ad, c4, c5, c6, ae, bi, bY, lz, c7, aH, lA int32
	var e4, c8, e5, c9, e6, lB, aS, af, ag, lC, e7, lD, e8, lE, lF, Q int32
	var e9, lG, fa, lH, fb, lI, lJ, fc, da, lK, lL, lM, lN, fd, db, dc int32
	var s, fe, ff, fg, lO, lP, fh, fi, bZ, fj, lQ, fk, b0, fl, fm, bj int32
	var lR, lS, lT, lU, dd, fn, fo, lV, lW, lX, bk, fp, bl, fq, de, df int32
	var fr, fs, ft, J, fu, fv, dg, lY, dh, ah, bm, fw, fx, fy, lZ, fz int32
	var fA, l3, l4, l5, fB, l6, l7, fC, fD, H, g, di, fE, fF, fG, fH int32
	var fI, fJ, fK, dj, l8, l9, R, fL, fM, fN, fO, ma, mb, i, fP, dk int32
	var fQ, fR, fS, dl, fT, fU, mc, bn, md, me, dm, mf, mg, mh, mi, fV int32
	var ai, mj, mk, ml, mm, mn, dn, fW, fX, fY, fZ, do, mo, mp, aj, dp int32
	var mq, mr, aT, bo, f0, f1, dq, dr, f2, f3, bp, aI, b1, b2, ms, mt int32
	var aU, f4, f5, ds, dt, f6, f7, f8, f9, mu, mv, b3, ga, gb, gc, mw int32
	var I, gd, b4, ge, mx, my, aV, du, gf, gg, gh, mz, mA, mB, mC, mD int32
	var mE, mF, mG, gi, gj, mH, aJ, bq, gk, gl, mI, gm, mJ, gn, mK, mL int32
	var b5, gp, gq, gr, gs, dv, gt, gu, gv, dw, aW, gw, mM, mN, mO, gx int32
	var d, gy, gz, gA, gB, as, mP, dx, mQ, mR, ak, dy, mS, mT, aX, br int32
	var gC, gD, dz, dA, gE, gF, b6, aK, bs, b7, mU, mV, aY, gG, gH, dB int32
	var dC, gI, gJ, gK, b8, gL, mW, gM, gN, aZ, mX, mY, gO, gP, gQ, gR int32
	var at, gS, gT, mZ, bt, m0, m1, m2, m3, m4, W, gU, gV, m5, m6, dD int32
	var bu, gW, gX, gY, gZ, g0, b9, m7, m8, X, g1, g2, g3, m9, na, nb int32
	var nc, g4, g5, g6, g7, g8, dE, g9, nd, ne, al, dF, nf, ng, a0, bv int32
	var ha, hb, dG, dH, hc, hd, ca, aL, bw, cb, nh, a1, he, hf, dI, dJ int32
	var hg, hh, hi, cc, hj, ni, hk, hl, a2, nj, nk, hm, hn, ho, hp, aM int32
	var hq, nl, bx, nm, nn, no, np, nq, Y, hr, hs, nr, ns, dK, by, ht int32
	var hu, hv, hw, hx, cd, nt, nu, Z, hy, hz, hA, nv, nw, nx, ny, hB int32
	var hC, hD, hE, hF, ce, hG, nz, nA, am, dL, nB, nC, a3, bz, hH, hI int32
	var dM, dN, hJ, hK, cf, aN, bA, cg, nD, nE, a4, hL, hM, dO, dP, hN int32
	var hO, a5, nF, hP, ch, hQ, bB, hR, ci, nG, nH, bC, hS, hT, bD, dQ int32
	var hU, e, nI, dR, hV, hW, hX, nJ, nK, nL, nM, nN, nO, nP, aa, cj int32
	var au, hY, nQ, nR, hZ, h0, h1, h2, dS, nS, h3, nT, dT, ck, cl, h4 int32
	var cm, bE, cn, t, l, n, u, S, av, nU, nV, h5, nW, dU, h6, dV int32
	var h7, dW, h8, co, dX, h9, nX, nY, nZ, ia, ib, ic, K, a6, id, n0 int32
	var n1, ie, ig, dY, ih, n2, ii, dZ, ij, ik, bF, n3, n4, n5, n6, il int32
	var d0, im, in, n7, n8, n9, d1, io, d2, ip, iq, d3, d4, ir, is, oa int32
	var L, d5, it, iu, d6, ob, d7, a7, bG, iv, iw, ix, iy, oc, iz, iA int32
	var od, oe, of, og, oh, iB, iC, r, f, iD, iE, iF, iG, iH, iI, oi int32
	var cp, iJ, d8, v, iK, oj, ok, iL, iM, d9, iN, ol, iO, ea, iP, iQ int32
	var bH, om, on, oo, op, eb, iR, iS, iT, oq, or, os, cq, iU, ec, iV int32
	var ed, iW, iX, N, iY, iZ, ee, ot, ef, a8, i0, i1, i2, i3, eg, ou int32
	var ov, ow, i4, i5, O, i6, i7, c, i8, i9, bI, ox, ja, oy, oz, eh int32
	var oA, jb, an, oB, oC, oD, oE, oF, cr, jc, jd, oG, je, oH, bJ, ei int32
	var jf, ej, jg, jh, ji, jj, bK, jk, jl, ek, el, em, oI, oJ, en, jm int32
	var oK, oL, oM, oN, oO, jn, oP, oQ, jo, oR, oS, oT, oU, oV, jp, oW int32
	var oX, oY, oZ, ao, o0, o1, o2, o3, o4, cs, jq, jr, aw, js, jt, ju int32
	var o5, o6, o7, o8, o9, bL, jv, jw, ap, ct, jx, jy, jz, pa, aq, jA int32
	var cu, jB, pb, pc, jC, jD, jE, jF, jG, aO, jH, jI, jJ, pd, jK, pe int32
	var jL, jM, eo, ep, jN, ab, eq, jO, jP, er, jQ, pf, w, jR, jS, jT int32
	var a9, pg, jU, jV, ph, jW, es, jX, jY, pi, pj, pk, pl, bM, et, jZ int32
	var j0, pm, j1, j2, j3, bN, eu, j4, j5, cv, pn, j6, j7, j8, po, pp int32
	var pq, ev, pr, ps, j9, ka, pt, bO, ew, kb, kc, T, kd, ke, kf, kg int32
	var ba, ex, ey, kh, ki, kj, ez, eA, eB, eC, eD, eE, eF, eG, eH, kk int32
	var cw, cx, bP, j, k, bb, U, V, bc, kl, bd, be, bf, km, kn, P int32
	var ko, cy, kp, kq, kr, cz, ks, kt, ku, kv, kw, kx, pu, cA, aP, ax int32
	var pv, ky, pw, px, py, pz, pA, eI, kz, kA, eJ, pB, kB, eK, kC, pC int32
	var pD, eL, cB, pE, eM, pF, bQ, kD, kE, pG, pH, pI, kF, ar, pJ, pK int32
	var bR, bS, kG, kH, eN, eO, kI, kJ, cC, ay, aQ, cD, kK, bT, kL, kM int32
	var kN, kO, cE, kP, kQ, kR, ac, kS, cF, kT, kU, kV, kW, kX, kY, kZ int32
	var az, x, y, z, o, A, p, B, C, q, D, E, F, G, cG, k0 int32
	var k1, cH, k2, k3, cI, k4, k5, k6, k7, k8, k9, la, cJ, cK, bU, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, pL, cT, cU, eP, cV, cW, eQ, cX, cY int32
	var cZ, c0, c1, c2, lb, aA, aB, bV, aR, aC, bW, aD, aE, aF, aG, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr int32
	var pM, pN, ls, lt, eR, lu int64
	var pO, pP, pQ, bg float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lx, lU, lX, l5, mX, m8, nj, nu, nN, n6, n9, of, op, os, o7
	c3 = 0
	lv = m.G0
	b = lv - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	eS = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[70])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[71])))
	if eT < 1 {
		goto av
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if lw != 12 {
		goto av
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[71]))) = eV
	bh = *(*int32)(unsafe.Add(a, uint32(eU+897476+eV<<2)+2764))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	lx = m.Env.PyObject_Init(m, bh, bX)
	a = m.M
	m.Env.PyObject_GC_Track(m, bh)
	a = m.M
	h = bh
bF:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e2 + 1
bG:
	e3 = 0
	ad = m.Env.PyList_New(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad != 0 {
		goto bH
	}
	c4 = h
	c5 = e3
	c6 = 543
aw:
	ae = 0
	x = ae
	y = ae
	z = ae
	o = b
	A = c4
	p = c5
	B = ae
	C = c6
	q = ae
	D = ae
	E = ae
	F = ae
	G = ae
b:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if cG == 0 {
		goto u
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k0 {
		goto u
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1
	if k1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
u:
	cH = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if cH == 0 {
		goto v
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k2 {
		goto v
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k3
	if k3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(o)+164))
	if cI == 0 {
		goto w
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k4 {
		goto w
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k5
	if k5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k6 {
		goto x
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = k7
	if k7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < k8 {
		goto y
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k9
	if k9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	la = m.G1
	Fn7374(m, la+32087, C, la+1651)
	a = m.M
	cJ = x
	cK = y
	bU = z
	cL = o
	cM = A
	cN = B
	cO = 0
	cP = D
	cQ = E
	cR = F
	cS = G
ax:
	if bU == 0 {
		aA = cJ
		aB = cK
		bV = cL
		aR = cM
		aC = cN
		bW = cO
		aD = cP
		aE = cQ
		aF = cR
		aG = cS
		goto o
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bU)))
	cT = cJ
	cU = cK
	eP = bU
	cV = cL
	cW = cM
	eQ = pL
	cX = cN
	cY = cO
	cZ = cP
	c0 = cQ
	c1 = cR
	c2 = cS
bI:
	if 1073741823 < eQ {
		aA = cT
		aB = cU
		bV = cV
		aR = cW
		aC = cX
		bW = cY
		aD = cZ
		aE = c0
		aF = c1
		aG = c2
		goto o
	}
	lb = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = lb
	if lb != 0 {
		aA = cT
		aB = cU
		bV = cV
		aR = cW
		aC = cX
		bW = cY
		aD = cZ
		aE = c0
		aF = c1
		aG = c2
		goto o
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	aA = cT
	aB = cU
	bV = cV
	aR = cW
	aC = cX
	bW = cY
	aD = cZ
	aE = c0
	aF = c1
	aG = c2
o:
	if aG == 0 {
		goto z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lc {
		goto z
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ld
	if ld != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	le = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < le {
		goto A
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lf
	if lf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aB == 0 {
		goto B
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lg {
		goto B
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lh
	if lh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	if aA == 0 {
		goto C
	}
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < li {
		goto C
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj
	if lj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	if aF == 0 {
		goto D
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lk {
		goto D
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ll
	if ll != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	if aE == 0 {
		goto E
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lm {
		goto E
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ln
	if ln != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	if aD == 0 {
		goto F
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lo {
		goto F
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lp
	if lp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	lq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lq {
		goto ay
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lr
	if lr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	m.G0 = bV + 176
	return bW
bH:
	bi = b + 156
	bY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(bY)+92))
	c7 = lz
bJ:
	aH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if aH == 0 {
		goto bK
	}
	lA = m.G5
	if aH != lA {
		goto bL
	}
bK:
	e4 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if e4 != 0 {
		c7 = e4
		goto bJ
	}
	c8 = 0
	aS = c8
	af = c8
	ag = c8
bM:
	lC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[72])))
	lD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if e8 == 0 {
		goto bN
	}
	lE = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l1, e7)
	a = m.M
	Q = lE
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	e9 = 0
	if Q == e9 {
		P = e9
		goto f
	}
	lG = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[73])))
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if fb == 0 {
		goto bP
	}
	lI = m.G1
	lJ = m.Env.Py_EnterRecursiveCall(m, lI+10430)
	a = m.M
	if lJ != 0 {
		goto G
	}
	fc = 0
	da = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, Q, fa, fc)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if da == fc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	s = da
bR:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto az
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	fg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lO = m.G32
	if fg == lO {
		goto bS
	}
	lP = m.G31
	if fg != lP {
		goto bT
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fh != 2 {
		bj = fh
		goto aA
	}
	fi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fj {
		fk = fi
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fj + 1
	lQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fk = lQ
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fl {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fl + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	de = bZ
	df = b0
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	H = de
	g = df
H:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	if ag == di {
		goto I
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fE {
		goto I
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fF
	if fF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if aS == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
J:
	if af == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	fK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fK {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fK + 1
bW:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dj
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	R = m.Env.PyObject_VectorcallMethod(m, l9, b+152, int32(-2147483647), dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	fL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fL {
		goto aD
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	if R == 0 {
		kl = dj
		goto aE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fN + 1
bX:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fO
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	i = m.Env.PyObject_VectorcallMethod(m, mb, b+152, int32(-2147483647), fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if fP < 1073741824 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
L:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	if i == dl {
		kl = dl
		goto aE
	}
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fT {
		goto aF
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fU
	if fU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[76])))
	md = m.G5
	if bn != md {
		goto bZ
	}
	me = m.G5
	if i != me {
		goto p
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f8 + 1
b0:
	f9 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	b3 = 0
	ga = m.Env.PyObject_VectorcallMethod(m, mv, b+152, int32(-2147483646), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		I = ga
		goto b1
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b2:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	I = mw
b1:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gd
	b4 = 554
	if I == gd {
		U = b3
		V = b4
		goto e
	}
	ge = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mx = m.G12
	my = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[79])))
	if ge != mx {
		goto b3
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if du&1 == 0 {
		goto b4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	bq = aV
b6:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto aG
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	mI = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[80])))
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if gn == 0 {
		goto b7
	}
	mK = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, l0, gm)
	a = m.M
	b5 = mK
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	if b5 == 0 {
		U = b3
		V = b4
		goto e
	}
	gp = 0
	gq = Fn7685(m, bq, b5)
	a = m.M
	if gq < gp {
		U = gp
		V = b4
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gr {
		goto aH
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gs
	if gs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gt {
		goto aI
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = gu
	if gu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aI:
	if gq == 0 {
		goto b9
	}
	gv = 0
	dw = m.Env.PyList_New(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dw
	if dw != 0 {
		goto ca
	}
	U = gv
	V = 555
e:
	bc = 0
	x = bc
	y = bc
	z = ad
	o = b
	A = h
	p = U
	B = g
	C = V
	q = bc
	D = bc
	E = bc
	F = bc
	G = i
	goto b
av:
	ly = *(*int32)(unsafe.Add(a, uint32(bX)+152))
	eW = m.T0[ly].(func(*base.Module, int32, int32) int32)(m, bX, 0)
	a = m.M
	if eW != 0 {
		h = eW
		goto bF
	}
	eX = 0
	eY = 541
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		c4 = eZ
		c5 = eX
		c6 = eY
		goto aw
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	c4 = e1
	c5 = eX
	c6 = eY
	goto aw
bL:
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5 + 1
cb:
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e6 + 1
cc:
	lB = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	aS = aH
	af = lB
	ag = c9
	goto bM
bN:
	lF = m.Env.PyObject_GetAttr(m, l1, e7)
	a = m.M
	Q = lF
	goto bO
f:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ko
	cy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cy == ko {
		goto N
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kp {
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kq
	if kq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
N:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kr
	cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cz == kr {
		goto O
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ks {
		goto O
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kt
	if kt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
O:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ku
	if P == ku {
		goto P
	}
	kv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kv {
		goto P
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kw
	if kw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	kx = *(*int32)(unsafe.Add(a, uint32(bY)+88))
	pu = m.G26
	cA = 545
	if kx == 0 {
		ac = cA
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(pu)))
	if aP == ax {
		goto Q
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(pv)+84))
	if ky&67108864 == 0 {
		goto cd
	}
	pw = Fn7635(m, aP, ax)
	a = m.M
	eL = pw
aJ:
	if eL == 0 {
		ac = cA
		goto g
	}
Q:
	cB = m.G1
	Fn7374(m, cB+32087, 545, cB+1651)
	a = m.M
	Fn7616(m, bY, b+168, b+164, b+172)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[81])))
	eM = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[82])))
	pF = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, pE, eM, pF)
	a = m.M
	if bQ == 0 {
		goto ce
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kD {
		ar = bQ
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kD + 1
	ar = bQ
aK:
	pJ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pK = m.G23
	if pJ == pK {
		goto cf
	}
	cC = -2147483648
	ay = 0
	aQ = ar
	cD = bi
R:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	bT = Fn7365(m, aQ, cD, cC)
	a = m.M
	if ay == kK {
		goto S
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kL {
		goto S
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kM
	if kM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	kN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kN {
		goto aL
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kO
	if kO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aL:
	cE = 547
	if bT == 0 {
		ac = cE
		goto g
	}
	kP = 0
	Fn7410(m, bT, kP, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kQ {
		ac = cE
		goto g
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kR
	if kR != 0 {
		ac = cE
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	ac = cE
g:
	kS = *(*int32)(unsafe.Add(a, uint32(bY)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = aS
	if cF == 0 {
		goto T
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kT {
		goto T
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kU
	if kU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
T:
	if ag == 0 {
		goto U
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kV {
		goto U
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kW
	if kW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	kX = 0
	if af == kX {
		goto V
	}
	kY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kY {
		goto V
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kZ
	if kZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	az = 0
	x = az
	y = az
	z = ad
	o = b
	A = h
	p = kX
	B = az
	C = ac
	q = az
	D = az
	E = az
	F = az
	G = az
	goto b
q:
	km = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < km {
		P = bf
		goto f
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kn
	if kn != 0 {
		P = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	P = bf
	goto f
bP:
	db = 0
	dc = m.Env.PyObject_Call(m, Q, fa, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc == db {
		be = Q
		bf = db
		goto q
	}
	s = dc
	goto bR
G:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fd
	be = Q
	bf = fd
	goto q
bQ:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK != 0 {
		goto G
	}
	lL = m.G1
	lM = m.G19
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+41256)
	a = m.M
	goto G
bT:
	ft = 0
	J = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if J == ft {
		P = ft
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fu {
		goto aM
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fv
	if fv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dg
	lY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(lY)+112))
	ah = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	if ah == dg {
		fw = dg
		goto cg
	}
	bm = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	if bm != 0 {
		goto ch
	}
	fw = 1
cg:
	fx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fx {
		goto aN
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fy
	if fy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	lZ = Fn7591(m)
	a = m.M
	if lZ != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fw
	fz = m.G1
	if ah != 0 {
		goto cj
	}
	fA = 20997
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fz + fA
	l3 = m.G26
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, fz+42843, b+144)
	a = m.M
ci:
	fB = 0
	if ah != 0 {
		be = ah
		bf = fB
		goto q
	}
	P = fB
	goto f
cl:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	fp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fp {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp + 1
cm:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	fq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fq {
		de = bk
		df = bl
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq + 1
	de = bk
	df = bl
	goto aB
aA:
	if bj < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	lR = m.G1
	lS = m.G26
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+99663, b+112)
	a = m.M
	P = 0
	goto f
bS:
	fm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fm == 2 {
		goto cl
	}
	bj = fm
	goto aA
cn:
	dd = 0
	if bj < dd {
		P = dd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	fn = m.G1
	if bj == 1 {
		goto co
	}
	fo = 20997
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fn + fo
	lV = m.G26
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, fn+42843, b+128)
	a = m.M
	P = dd
	goto f
co:
	fo = 100125
	goto cp
ch:
	l6 = m.T0[dh].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	l7 = Fn7602(m, l6)
	a = m.M
	if 0 <= l7 {
		goto cq
	}
	be = ah
	bf = J
	goto q
cj:
	fA = 100125
	goto ck
cq:
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fC {
		H = ah
		g = bm
		goto H
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	if fD != 0 {
		H = ah
		g = bm
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	H = ah
	g = bm
	goto H
aE:
	bd = 0
	x = bd
	y = bd
	z = ad
	o = b
	A = h
	p = kl
	B = g
	C = 549
	q = bd
	D = bd
	E = bd
	F = bd
	G = H
	goto b
bY:
	dk = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fR = dk
cs:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto L
cr:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fQ {
		goto L
	}
	fR = fQ
	goto cs
aO:
	if fZ == 0 {
		goto M
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[82])))
	aj = Fn7367(m, mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	dp = 552
	if aj == do {
		U = do
		V = dp
		goto e
	}
	mq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mr = m.G23
	if mq == mr {
		goto ct
	}
	bp = 0
	aI = aj
	b1 = bi
	b2 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mt
	aU = Fn7365(m, aI, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	Fn7336(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f4 {
		goto aP
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5
	if f5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	if aU == ds {
		U = ds
		V = dp
		goto e
	}
	dt = 0
	Fn7410(m, aU, dt, dt)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f6 {
		goto aQ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = f7
	if f7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	U = dt
	V = dp
	goto e
p:
	fV = 551
	ai = m.Env.PyObject_RichCompare(m, i, bn, int32(3))
	a = m.M
	if ai != 0 {
		goto cu
	}
	U = 0
	V = fV
	goto e
bZ:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mf = m.G34
	if dm == mf {
		goto p
	}
	mg = m.G12
	if dm != mg {
		goto cv
	}
	if i == bn {
		goto M
	}
	goto p
cv:
	mh = m.G14
	if dm != mh {
		goto p
	}
	if i == bn {
		goto M
	}
	mi = m.Env.PyUnicode_Equal(m, i, bn)
	a = m.M
	fZ = base.B2i32(mi == 0)
	goto aO
cu:
	mj = m.G9
	if ai == mj {
		goto aR
	}
	mk = m.G10
	if ai == mk {
		goto aR
	}
	ml = m.G5
	if ai != ml {
		goto cw
	}
aR:
	mm = m.G9
	dn = base.B2i32(ai == mm)
cx:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto aS
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aS:
	fY = 0
	if dn < fY {
		U = fY
		V = fV
		goto e
	}
	fZ = dn
	goto aO
cw:
	mn = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	dn = mn
	goto cx
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f0 + 1
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f1 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = f1 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	dq = 2
	dr = b + 152
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f2 {
		bp = bo
		aI = aT
		b1 = dr
		b2 = dq
		goto W
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f3
	if f3 != 0 {
		bp = bo
		aI = aT
		b1 = dr
		b2 = dq
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bp = bo
	aI = aT
	b1 = dr
	b2 = dq
	goto W
l:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	if aJ == 0 {
		U = b3
		V = b4
		goto e
	}
	bq = aJ
	goto b6
cA:
	gi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if gg != 0 {
		goto cB
	}
	gj = gi
cC:
	mH = m.Env.PyLong_FromLong(m, gj+1)
	a = m.M
	aJ = mH
	goto l
b3:
	mE = m.G34
	if ge != mE {
		goto cD
	}
	pO = *(*float64)(unsafe.Add(a, uint32(I)+8))
	mF = m.Env.PyFloat_FromDouble(m, base.F64_add(pO, float64(1)))
	a = m.M
	aJ = mF
	goto l
b4:
	gg = du & 2
	gh = int32(uint32(du) >> 3)
	if gh == 1 {
		goto cA
	}
	if gh != 2 {
		goto cE
	}
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(I)+16)))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	ls = pM<<30 | pN
	if gg != 0 {
		goto cF
	}
	lt = ls
cG:
	mz = m.Env.PyLong_FromLongLong(m, lt+1)
	a = m.M
	aJ = mz
	goto l
cE:
	mA = m.G12
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+48))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.T0[mC].(func(*base.Module, int32, int32) int32)(m, I, aV)
	a = m.M
	aJ = mD
	goto l
cF:
	lt = 0 - ls
	goto cG
cD:
	mG = m.Env.PyNumber_Add(m, I, aV)
	a = m.M
	aJ = mG
	goto l
cB:
	gj = 0 - gi
	goto cC
b7:
	mL = m.Env.PyObject_GetAttr(m, l0, gm)
	a = m.M
	b5 = mL
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	gw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	mM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mM
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	gx = 0
	d = m.Env.PyObject_VectorcallMethod(m, mO, b+152, int32(-2147483645), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto cI
	}
	U = gx
	V = 557
	goto e
ca:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	cJ = aW
	cK = aW
	bU = ad
	cL = b
	cM = h
	cN = g
	cO = dw
	cP = aW
	cQ = aW
	cR = aW
	cS = i
	goto ax
cI:
	gA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gA {
		goto aU
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	if gB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	mP = m.Env.PyObject_Size(m, d)
	a = m.M
	switch mP + 1 {
	case 0:
		x = as
		y = as
		z = d
		o = b
		A = h
		p = as
		B = g
		C = 559
		q = as
		D = as
		E = as
		F = as
		G = i
		goto b
	case 1:
		goto cJ
	default:
	}
	gK = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[85])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[86])))
	if gL < 1 {
		goto aV
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	if mW != 24 {
		goto aV
	}
	gM = m.G1
	gN = gL + -1
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[86]))) = gN
	aZ = *(*int32)(unsafe.Add(a, uint32(gM+897476+gN<<2)+2800))
	eR = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = eR
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = eR
	*(*int64)(unsafe.Add(a, uint32(aZ))) = eR
	mX = m.Env.PyObject_Init(m, aZ, b8)
	a = m.M
	m.Env.PyObject_GC_Track(m, aZ)
	a = m.M
	at = aZ
cK:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = h
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gS + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gT + 1
cM:
	mZ = m.G2
	bt = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[87])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[91])))
	W = Fn7611(m, m0, mZ+4075, m1, at, m2, m3, m4)
	a = m.M
	if W == 0 {
		bu = at
		goto X
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		goto aW
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gV
	if gV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+60)))
	m6 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+60)) = uint8(m6)
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dD
	if m5 == dD {
		goto cN
	}
	Fn7393(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	j = dD
	k = 562
a:
	bb = 0
	x = bb
	y = bb
	z = d
	o = b
	A = h
	p = j
	B = g
	C = k
	q = bb
	D = bb
	E = bb
	F = bb
	G = i
	goto b
cJ:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[82])))
	ak = Fn7367(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	dy = 560
	if ak == dx {
		j = dx
		k = dy
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mT = m.G23
	if mS == mT {
		goto cO
	}
	b6 = -2147483647
	aK = ak
	bs = 0
	b7 = bi
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = mV
	aY = Fn7365(m, aK, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	Fn7336(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aX:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	if aY == dB {
		j = dB
		k = dy
		goto a
	}
	dC = 0
	Fn7410(m, aY, dC, dC)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gI {
		goto aY
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gJ
	if gJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j = dC
	k = dy
	goto a
cO:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gC + 1
cP:
	gD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gD + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	dz = 2
	dA = b + 152
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		b6 = dz
		aK = aX
		bs = br
		b7 = dA
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		b6 = dz
		aK = aX
		bs = br
		b7 = dA
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	b6 = dz
	aK = aX
	bs = br
	b7 = dA
	goto Y
cN:
	b9 = 0
	m7 = m.G5
	m8 = Fn7396(m, W, m7, b+152, b9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(W)+60)) = uint8(b9)
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = X
	g1 = 562
	if X == b9 {
		j = b9
		k = g1
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g2 {
		goto aZ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g3
	if g3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	m9 = m.G9
	if X == m9 {
		goto a0
	}
	na = m.G10
	if X == na {
		goto a0
	}
	nb = m.G5
	if X != nb {
		goto cR
	}
a0:
	nc = m.G9
	g6 = base.B2i32(X == nc)
cS:
	g7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	if g6 == dE {
		goto cT
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[93])))
	al = Fn7367(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	dF = 563
	if al == g9 {
		j = dE
		k = dF
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ng = m.G23
	if nf == ng {
		goto cU
	}
	ca = -2147483647
	aL = al
	bw = 0
	cb = bi
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	nh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	a1 = Fn7365(m, aL, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	Fn7336(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto a2
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dI
	if a1 == dI {
		j = dI
		k = dF
		goto a
	}
	dJ = 0
	Fn7410(m, a1, dJ, dJ)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hg {
		goto a3
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hh
	if hh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	j = dJ
	k = dF
	goto a
X:
	gW = 562
	gX = m.G1
	Fn7374(m, gX+24047, gW, gX+1651)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gY {
		goto a4
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gZ
	if gZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	j = g0
	k = gW
	goto a
aV:
	mY = *(*int32)(unsafe.Add(a, uint32(b8)+152))
	gO = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, b8, 0)
	a = m.M
	if gO != 0 {
		at = gO
		goto cK
	}
	gP = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < gQ {
		bu = gP
		goto X
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = gQ + 1
	bu = gR
	goto X
cR:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if g5 < g4 {
		j = g4
		k = g1
		goto a
	}
	g6 = g5
	goto cS
cT:
	hi = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[94])))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[95])))
	if hj < 1 {
		goto a5
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if ni != 20 {
		goto a5
	}
	hk = m.G1
	hl = hj + -1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[95]))) = hl
	a2 = *(*int32)(unsafe.Add(a, uint32(hk+897476+hl<<2)+2836))
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = 0
	lu = 0
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = lu
	*(*int64)(unsafe.Add(a, uint32(a2))) = lu
	nj = m.Env.PyObject_Init(m, a2, cc)
	a = m.M
	m.Env.PyObject_GC_Track(m, a2)
	a = m.M
	aM = a2
cV:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = d
	hq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hq + 1
cW:
	nl = m.G2
	bx = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[87])))
	nn = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[96])))
	no = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	np = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[90])))
	nq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	Y = Fn7611(m, nm, nl+4076, nn, aM, no, np, nq)
	a = m.M
	if Y == 0 {
		by = aM
		goto aa
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hr {
		goto a6
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hs
	if hs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+60)))
	ns = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+60)) = uint8(ns)
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dK
	if nr == dK {
		goto cX
	}
	Fn7393(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j = dK
	k = 565
	goto a
cU:
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ha {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ha + 1
cY:
	hb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hb {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hb + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	dG = 2
	dH = b + 152
	hc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hc {
		ca = dG
		aL = a0
		bw = bv
		cb = dH
		goto Z
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hd
	if hd != 0 {
		ca = dG
		aL = a0
		bw = bv
		cb = dH
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ca = dG
	aL = a0
	bw = bv
	cb = dH
	goto Z
cX:
	cd = 0
	nt = m.G5
	nu = Fn7396(m, Y, nt, b+152, cd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(Y)+60)) = uint8(cd)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Z
	hy = 565
	if Z == cd {
		j = cd
		k = hy
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hz {
		goto a7
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hA
	if hA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	nv = m.G9
	if Z == nv {
		goto a8
	}
	nw = m.G10
	if Z == nw {
		goto a8
	}
	nx = m.G5
	if Z != nx {
		goto c0
	}
a8:
	ny = m.G9
	hD = base.B2i32(Z == ny)
c1:
	hE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	if hD == ce {
		goto c2
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hG
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[82])))
	am = Fn7367(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	dL = 566
	if am == hG {
		j = ce
		k = dL
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nC = m.G23
	if nB == nC {
		goto c3
	}
	cf = -2147483647
	aN = am
	bA = 0
	cg = bi
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nE
	a4 = Fn7365(m, aN, cg, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a4
	Fn7336(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ba:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	if a4 == dO {
		j = dO
		k = dL
		goto a
	}
	dP = 0
	Fn7410(m, a4, dP, dP)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hN {
		goto bb
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hO
	if hO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j = dP
	k = dL
	goto a
aa:
	ht = 565
	hu = m.G1
	Fn7374(m, hu+24047, ht, hu+1651)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hv {
		goto bc
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hw
	if hw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bc:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hx
	j = hx
	k = ht
	goto a
a5:
	nk = *(*int32)(unsafe.Add(a, uint32(cc)+152))
	hm = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, cc, 0)
	a = m.M
	if hm != 0 {
		aM = hm
		goto cV
	}
	hn = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < ho {
		by = hn
		goto aa
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = ho + 1
	by = hp
	goto aa
c0:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hC < hB {
		j = hB
		k = hy
		goto a
	}
	hD = hC
	goto c1
c2:
	a5 = 0
	nF = m.Env.PyObject_Size(m, d)
	a = m.M
	switch nF + 1 {
	case 0:
		x = a5
		y = a5
		z = d
		o = b
		A = h
		p = ce
		B = g
		C = 568
		q = a5
		D = a5
		E = a5
		F = a5
		G = i
		goto b
	default:
	case 2:
		goto c4
	}
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hR {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hR + 1
c5:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[98])))
	bC = m.Env.PyObject_VectorcallMethod(m, nH, b+152, int32(-2147483647), ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	Fn7336(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	if bC != 0 {
		goto c6
	}
	j = ci
	k = 572
	goto a
c3:
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hH {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hH + 1
c7:
	hI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hI + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	dM = 2
	dN = b + 152
	hJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hJ {
		cf = dM
		aN = a3
		bA = bz
		cg = dN
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hK
	if hK != 0 {
		cf = dM
		aN = a3
		bA = bz
		cg = dN
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cf = dM
	aN = a3
	bA = bz
	cg = dN
	goto ab
c4:
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(hP <= 1073741823) {
		ch = 0
		aA = ch
		aB = 0
		bV = b
		aR = h
		aC = g
		bW = d
		aD = ch
		aE = ch
		aF = ch
		aG = i
		goto o
	}
	hQ = hP + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = hQ
	bB = 0
	cT = bB
	cU = bB
	eP = d
	cV = b
	cW = h
	eQ = hQ
	cX = g
	cY = d
	cZ = bB
	c0 = bB
	c1 = bB
	c2 = i
	goto bI
c6:
	hS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hS {
		goto bd
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hT
	if hT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	bD = 0
	dQ = Fn7592(m, d, bD, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dQ
	hU = 573
	if dQ == bD {
		j = bD
		k = hU
		goto a
	}
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e == 0 {
		j = bD
		k = hU
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(nI))) = dQ
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+56))
	if hW == dR {
		goto c9
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX != 0 {
		goto da
	}
c9:
	nJ = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nJ
	nK = m.G1
	nL = m.G15
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, nK+58385, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cw = dR
	cx = 574
ac:
	bP = 0
	x = bP
	y = e
	z = d
	o = b
	A = h
	p = cw
	B = g
	C = cx
	q = bP
	D = bP
	E = bP
	F = bP
	G = i
	goto b
da:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[99])))
	aa = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, d, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aa
	cj = 0
	au = 574
	if aa == cj {
		cw = cj
		cx = au
		goto ac
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nQ = m.G31
	if hY == nQ {
		goto db
	}
	nR = m.G32
	if hY != nR {
		goto dc
	}
db:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h0 {
		cm = hZ
		bE = hZ
		goto ad
	}
	h1 = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h1
	h2 = 0
	dT = h1
	ck = h2
	cl = h2
dd:
	if 1073741823 < dT {
		cm = ck
		bE = cl
		goto ad
	}
	h4 = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h4
	if h4 != 0 {
		cm = ck
		bE = cl
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cm = ck
	bE = cl
ad:
	cn = 0
	t = cn
	l = cn
	n = cn
	u = cn
	S = cm
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bE != 0 {
		goto de
	}
	nU = *(*int32)(unsafe.Add(a, uint32(av)+4))
	nV = m.G31
	h5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if nU != nV {
		goto df
	}
	if h5 <= S {
		goto r
	}
	nW = *(*int32)(unsafe.Add(a, uint32(av)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(nW+S<<2)))
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if h6 < 1073741824 {
		dW = dU
		h8 = h6
		goto be
	}
	co = dU
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	K = co
	a6 = S + 1
dg:
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n0 = m.G32
	if id == n0 {
		goto dh
	}
	n1 = m.G31
	if id != n1 {
		goto di
	}
	ie = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ie != 2 {
		bF = ie
		goto bg
	}
	ig = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ih {
		ii = ig
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ih + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ii = n2
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if ij <= 1073741823 {
		iq = ij
		d3 = dZ
		goto bh
	}
	d4 = dZ
bi:
	ir = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ir {
		goto bj
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = is
	if is != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	r = d4
	f = oa
ae:
	if t == 0 {
		goto af
	}
	iD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iD {
		goto af
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iE
	if iE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	if u == iF {
		goto ag
	}
	iG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iG {
		goto ag
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iH
	if iH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iI == 0 {
		goto dk
	}
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(oi+iI<<2+-4)))
	iJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	v = cp
dm:
	iK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oj = m.G32
	if iK == oj {
		goto dn
	}
	ok = m.G31
	if iK != ok {
		goto do
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iL != 2 {
		bH = iL
		goto bk
	}
	iM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iN {
		iO = iM
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iN + 1
	ol = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iO = ol
dp:
	ea = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	ed = d9
bl:
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iW {
		goto bm
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iX
	if iX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	O = ed
ah:
	if n == 0 {
		goto ai
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto ai
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	c = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l == 0 {
		goto aj
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i8 {
		goto aj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i9
	if i9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ox = m.G34
	if bI != ox {
		goto dr
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oy = m.G34
	if ja != oy {
		goto ds
	}
	pP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	pQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(pP, pQ) != 0 {
		goto c
	}
n:
	ct = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	jx = 0
	if ct == jx {
		goto bn
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jy {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jy + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = f
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jz {
		aq = ct
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jz + 1
	pa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aq = pa
du:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = r
	jA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jA <= cu {
		goto bo
	}
	if cu <= jA>>1 {
		goto bo
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jB {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jB + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cu + 1
	pb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(pb+cu<<2))) = aq
dw:
	jC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jC {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jD
	if jD != 0 {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kg = aq
dx:
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
	t = f
	l = c
	n = O
	u = r
	S = a6
	goto m
dc:
	dS = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dS
	if dS == 0 {
		cw = cj
		cx = au
		goto ac
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(nS)+112))
	if h3 == 0 {
		cw = cj
		cx = au
		goto ac
	}
	nT = *(*int32)(unsafe.Add(a, uint32(aa)))
	dT = nT
	ck = -1
	cl = h3
	goto dd
bp:
	kk = 0
	x = t
	y = e
	z = d
	o = b
	A = h
	p = kk
	B = g
	C = au
	q = kk
	D = l
	E = n
	F = u
	G = i
	goto b
ak:
	x = t
	y = e
	z = d
	o = b
	A = h
	p = eH
	B = g
	C = au
	q = 0
	D = l
	E = n
	F = u
	G = i
	goto b
al:
	x = f
	y = e
	z = d
	o = b
	A = h
	p = eC
	B = g
	C = eD
	q = eE
	D = eF
	E = eG
	F = r
	G = i
	goto b
am:
	eC = eA
	eD = eB
	eE = 0
	eF = l
	eG = n
	goto al
an:
	eA = 0
	eB = 575
	goto am
ao:
	eC = ez
	eD = 575
	eE = a8
	eF = l
	eG = n
	goto al
bq:
	eC = kh
	eD = ki
	eE = kj
	eF = c
	eG = O
	goto al
ap:
	kh = ex
	ki = ey
	kj = 0
	goto bq
dy:
	ex = ba
	ey = 577
	goto ap
r:
	ia = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ia {
		goto br
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ib
	if ib != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ic {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ic + 1
dz:
	cJ = t
	cK = e
	bU = d
	cL = b
	cM = h
	cN = g
	cO = e
	cP = l
	cQ = n
	cR = u
	cS = i
	goto ax
de:
	dX = m.T0[bE].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dX
	if dX != 0 {
		K = dX
		a6 = S
		goto dg
	}
	h9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h9 == 0 {
		goto r
	}
	nX = m.G27
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = Fn7411(m, h9, nY)
	a = m.M
	if nZ == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
be:
	*(*int32)(unsafe.Add(a, uint32(dW))) = h8 + 1
	co = dW
	goto bf
df:
	if h5 <= S {
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av+S<<2+16)))
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h7 {
		co = dV
		goto bf
	}
	dW = dV
	h8 = h7
	goto be
di:
	L = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if L == 0 {
		goto bp
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	it = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < it {
		goto bs
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = iu
	if iu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bs:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	ob = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	a7 = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	if a7 == d6 {
		iv = d6
		goto dA
	}
	bG = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bG != 0 {
		goto dB
	}
	iv = 1
dA:
	iw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iw {
		goto bt
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ix
	if ix != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bt:
	iy = 0
	oc = Fn7591(m)
	a = m.M
	if oc != 0 {
		eH = iy
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iz = m.G1
	if a7 != 0 {
		goto dC
	}
	iA = 20997
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz + iA
	od = m.G26
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, iz+42843, b+96)
	a = m.M
	x = t
	y = e
	z = d
	o = b
	A = h
	p = iy
	B = g
	C = au
	q = 0
	D = l
	E = n
	F = u
	G = i
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(d3))) = iq + 1
	d4 = d3
	goto bi
dE:
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d1
	io = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < io {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = io + 1
dF:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741824 <= ip {
		d4 = d2
		goto bi
	}
	iq = ip
	d3 = d2
	goto bh
bg:
	if bF < 3 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	n3 = m.G1
	n4 = m.G26
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+99663, b+64)
	a = m.M
	il = 0
	x = t
	y = e
	z = d
	o = b
	A = h
	p = il
	B = g
	C = au
	q = il
	D = l
	E = n
	F = u
	G = i
	goto b
dh:
	ik = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ik == 2 {
		goto dE
	}
	bF = ik
	goto bg
dG:
	d0 = 0
	if bF < d0 {
		eH = d0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	im = m.G1
	if bF == 1 {
		goto dH
	}
	in = 20997
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = im + in
	n7 = m.G26
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, im+42843, b+80)
	a = m.M
	eH = d0
	goto ak
dH:
	in = 100125
	goto dI
dB:
	og = m.T0[d7].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oh = Fn7602(m, og)
	a = m.M
	if 0 <= oh {
		goto dJ
	}
	x = t
	y = e
	z = d
	o = b
	A = h
	p = L
	B = g
	C = au
	q = bG
	D = l
	E = n
	F = u
	G = i
	goto b
dC:
	iA = 100125
	goto dD
dJ:
	iB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iB {
		r = bG
		f = a7
		goto ae
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iC
	if iC != 0 {
		r = bG
		f = a7
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = bG
	f = a7
	goto ae
dk:
	d8 = Fn7601(m, e, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	if d8 == 0 {
		goto an
	}
	v = d8
	goto dm
j:
	goto dy
c:
	jF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jF + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jG + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	aO = 0
	jH = Fn7685(m, r, c)
	a = m.M
	if jH < aO {
		ba = aO
		goto j
	}
	if jH == 0 {
		goto dM
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < jJ {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ + 1
dN:
	pd = *(*int32)(unsafe.Add(a, uint32(c)))
	jM = b + 172
	eo = pd
dO:
	ep = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < eo {
		ab = ep
		goto aq
	}
	jN = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jN
	if jN != 0 {
		ab = ep
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = ep
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jO {
		goto bu
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jP
	if jP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bu:
	er = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	if er != 0 {
		goto dP
	}
	kh = aO
	ki = 577
	kj = ab
	goto bq
bv:
	ex = jE
	ey = 576
	goto ap
ar:
	jE = 0
	goto bv
h:
	if ap != 0 {
		goto c
	}
	goto n
bw:
	ap = base.B2i32(jw < 1)
	goto h
as:
	if bL == 0 {
		goto c
	}
	if bJ&2 != 0 {
		goto dQ
	}
	jv = bL
dR:
	jw = jv
	goto bw
dS:
	o8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = o8 - o9
	goto as
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	jt = m.G1
	if a8 != 0 {
		goto dU
	}
	ju = 20997
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jt + ju
	o5 = m.G26
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	o7 = m.Env.PyErr_Format(m, o6, jt+42843, b+48)
	a = m.M
	ez = eg
	goto ao
do:
	N = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if N == 0 {
		goto an
	}
	iY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iY {
		goto bx
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iZ
	if iZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bx:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	ot = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ot)+112))
	a8 = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if a8 == ee {
		i1 = ee
		goto dW
	}
	i0 = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i0
	if i0 != 0 {
		goto dX
	}
	i1 = 1
dW:
	i2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i2 {
		goto by
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i3
	if i3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
by:
	eg = 0
	ou = Fn7591(m)
	a = m.M
	if ou == eg {
		goto dT
	}
	ez = eg
	goto ao
dY:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iU {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iU + 1
dZ:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	iV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iV {
		ed = cq
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = iV + 1
	ed = cq
	goto bl
bk:
	if bH < 3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	om = m.G1
	on = m.G26
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, om+99663, b+16)
	a = m.M
	goto an
dn:
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iQ == 2 {
		goto dY
	}
	bH = iQ
	goto bk
d0:
	eb = 0
	iR = 575
	if bH < eb {
		eA = eb
		eB = iR
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	iS = m.G1
	if bH == 1 {
		goto d1
	}
	iT = 20997
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iS + iT
	oq = m.G26
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, iS+42843, b+32)
	a = m.M
	eA = eb
	eB = iR
	goto am
d1:
	iT = 100125
	goto d2
dX:
	ov = m.T0[ef].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	ow = Fn7602(m, ov)
	a = m.M
	if ow < 0 {
		ez = N
		goto ao
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i4 {
		O = a8
		goto ah
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i5
	if i5 != 0 {
		O = a8
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = a8
	goto ah
i:
	js = 0
	if js <= aw {
		ap = aw
		goto h
	}
	jE = js
	goto bv
k:
	ao = m.Env.PyObject_RichCompare(m, f, c, int32(1))
	a = m.M
	if ao == 0 {
		goto ar
	}
	o0 = m.G9
	if ao == o0 {
		goto bz
	}
	o1 = m.G10
	if ao == o1 {
		goto bz
	}
	o2 = m.G5
	if ao != o2 {
		goto d3
	}
bz:
	o3 = m.G9
	cs = base.B2i32(ao == o3)
d4:
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		aw = cs
		goto i
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		aw = cs
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aw = cs
	goto i
dr:
	oG = m.G12
	if bI != oG {
		goto d5
	}
	if f == c {
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oH = m.G12
	if je != oH {
		goto d6
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ != ei {
		goto d7
	}
	bK = int32(uint32(bJ) >> 3)
d8:
	if bK == 0 {
		goto c
	}
	if bK == 1 {
		goto dS
	}
	jk = bK << 2
	jl = 8
	ek = c + jk + jl
	el = bK
	em = f + jk + jl
d9:
	oI = *(*int32)(unsafe.Add(a, uint32(em)))
	oJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	en = oI - oJ
	if uint32(el) < 2 {
		bL = en
		goto as
	}
	jm = -4
	if en == 0 {
		ek = ek + jm
		el = el + -1
		em = em + jm
		goto d9
	}
	bL = en
	goto as
ds:
	oz = m.G12
	if ja != oz {
		goto k
	}
	bg = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eh) {
		goto ea
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(bg, base.F64_convert_i32_s(oA*(1-eh&3))) == 0 {
		goto n
	}
	goto c
ea:
	if uint64(base.I64_reinterpret_f64(bg)<<1) < 18437736874454810624 {
		goto eb
	}
	if base.F64_le(bg, float64(0)) != 0 {
		goto c
	}
	goto n
eb:
	jb = eh & 3
	if base.F64_ge(bg, float64(0)) == 0 {
		goto ec
	}
	if 1 < uint32(jb) {
		goto n
	}
	if base.F64_lt(bg, float64(1.073741824e+09)) != 0 {
		goto c
	}
ed:
	an = m.Env.PyObject_RichCompare(m, f, c, int32(1))
	a = m.M
	if an == 0 {
		goto ar
	}
	oB = m.G9
	if an == oB {
		goto bA
	}
	oC = m.G10
	if an == oC {
		goto bA
	}
	oD = m.G5
	if an != oD {
		goto ee
	}
bA:
	oE = m.G9
	cr = base.B2i32(an == oE)
ef:
	jc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jc {
		aw = cr
		goto i
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jd
	if jd != 0 {
		aw = cr
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aw = cr
	goto i
ec:
	if jb == 0 {
		goto c
	}
	if base.F64_gt(bg, float64(-1.073741824e+09)) != 0 {
		goto n
	}
	goto ed
ee:
	oF = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	cr = oF
	goto ef
d5:
	oM = m.G14
	if bI != oM {
		goto eg
	}
	if f == c {
		goto c
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oO = m.G14
	if oN != oO {
		goto k
	}
	jn = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if jn != -1 {
		goto eh
	}
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto ar
	}
eh:
	ap = base.B2i32(jn < 1)
	goto h
d6:
	oK = m.G34
	if je != oK {
		goto k
	}
	oL = Fn7688(m, f, c)
	a = m.M
	aw = oL
	goto i
d7:
	jf = 3
	ej = bJ & jf
	jg = ei & jf
	if !(uint32(ej) <= uint32(jg)) {
		ap = 1
		goto h
	}
	if !(uint32(jg) <= uint32(ej)) {
		ap = 0
		goto h
	}
	jh = 3
	ji = int32(uint32(bJ) >> (uint(jh) % 32))
	jj = (ji - int32(uint32(ei)>>(uint(jh)%32))) * (1 - ej)
	if jj != 0 {
		jw = jj
		goto bw
	}
	bK = ji
	goto d8
eg:
	oQ = m.G13
	if bI != oQ {
		goto ei
	}
	if f == c {
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oR = m.G13
	if jo != oR {
		goto ej
	}
	oS = Fn7689(m, f, c)
	a = m.M
	ap = oS
	goto h
ei:
	oV = m.G36
	if bI != oV {
		goto k
	}
	if f == c {
		goto c
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oW = m.G36
	if jp != oW {
		goto ek
	}
	oX = Fn7691(m, f, c)
	a = m.M
	ap = oX
	goto h
ej:
	oT = m.G36
	if jo != oT {
		goto k
	}
	oU = Fn7690(m, f, c)
	a = m.M
	ap = oU
	goto h
ek:
	oY = m.G13
	if jp != oY {
		goto k
	}
	oZ = Fn7692(m, f, c)
	a = m.M
	ap = oZ
	goto h
d3:
	o4 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	cs = o4
	goto d4
dU:
	ju = 100125
	goto dV
dQ:
	jv = 0 - bL
	goto dR
bn:
	ex = jx
	ey = 579
	goto ap
bo:
	pc = m.Env.PyList_Append(m, e, aq)
	a = m.M
	if pc == -1 {
		goto bn
	}
	goto dw
dM:
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(jK < 1073741824) {
		pe = *(*int32)(unsafe.Add(a, uint32(b)+168))
		ab = pe
		goto aq
	}
	jL = jK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jL
	jM = b + 168
	eo = jL
	goto dO
dP:
	jQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jQ {
		w = er
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jQ + 1
	pf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	w = pf
el:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = O
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jR + 1
em:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ab
	jS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jS {
		goto bB
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jT
	if jT != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bB:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G31
	if a9 != pg {
		goto en
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jU == 0 {
		goto s
	}
	jV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jV {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jV + 1
eo:
	ph = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jW = ph + jU<<2 + -4
	es = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = w
	jX = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
at:
	ke = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ke {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kf
	if kf != 0 {
		t = f
		l = c
		n = O
		u = r
		S = a6
		goto m
	}
	kg = w
	goto dx
d:
	kd = 0
	if T < kd {
		ba = kd
		goto j
	}
	goto at
s:
	bO = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bO == 0 {
		ba = aO
		goto j
	}
	ew = m.Env.PyObject_SetItem(m, e, bO, w)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kb {
		T = ew
		goto d
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kc
	if kc != 0 {
		T = ew
		goto d
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	T = ew
	goto d
en:
	pi = m.G11
	if a9 != pi {
		goto ep
	}
	pj = m.G11
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+56))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+8))
	bM = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bM == 0 {
		ba = aO
		goto j
	}
	et = m.T0[pl].(func(*base.Module, int32, int32, int32) int32)(m, e, bM, w)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jZ {
		T = et
		goto d
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j0
	if j0 != 0 {
		T = et
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	T = et
	goto d
ep:
	pm = *(*int32)(unsafe.Add(a, uint32(a9)+84))
	j1 = pm & 96
	if j1 == 32 {
		goto au
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if j2 == 0 {
		goto au
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+8))
	if j3 == 0 {
		goto au
	}
	bN = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	if bN == 0 {
		ba = aO
		goto j
	}
	eu = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, e, bN, w)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j4 {
		T = eu
		goto d
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j5
	if j5 != 0 {
		T = eu
		goto d
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	T = eu
	goto d
au:
	cv = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	if cv == 0 {
		goto bC
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if pn == 0 {
		goto bC
	}
	j6 = -1
	j7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if j7 == 0 {
		ev = j6
		goto bD
	}
	j8 = m.T0[j7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j8 < 0 {
		goto eq
	}
	ev = j8 + -1
bD:
	pr = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	ps = m.T0[pr].(func(*base.Module, int32, int32, int32) int32)(m, e, ev, w)
	a = m.M
	T = ps
	goto d
bC:
	if j1 != 32 {
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if j9 == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	if ka == 0 {
		goto s
	}
	pt = Fn7693(m, e, ka, -1, w)
	a = m.M
	T = pt
	goto d
eq:
	po = m.G24
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_ExceptionMatches(m, pp)
	a = m.M
	if pq == 0 {
		ba = aO
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ev = j6
	goto bD
cd:
	px = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+84))
	if -1 < py {
		goto t
	}
	if -1 < ky {
		goto t
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	if pz&1073741824 == 0 {
		goto t
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if pA&64 == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)+172))
	if eI == 0 {
		goto er
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if kz < 1 {
		ac = cA
		goto g
	}
	kA = kz
	eJ = eI + 16
es:
	pB = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if pB == ax {
		goto Q
	}
	kB = kA + -1
	if kB == 0 {
		ac = cA
		goto g
	}
	kA = kB
	eJ = eJ + 4
	goto es
t:
	pD = m.Env.PyErr_GivenExceptionMatches(m, aP, ax)
	a = m.M
	eL = pD
	goto aJ
er:
	eK = aP
et:
	if eK == 0 {
		goto eu
	}
	kC = *(*int32)(unsafe.Add(a, uint32(eK)+128))
	if kC != ax {
		eK = kC
		goto et
	}
	goto Q
eu:
	pC = m.G21
	eL = base.B2i32(ax == pC)
	goto aJ
ce:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE == 0 {
		goto bE
	}
	pG = m.G18
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_GivenExceptionMatches(m, kE, pH)
	a = m.M
	if pI != 0 {
		goto ev
	}
	ac = 547
	goto g
bE:
	kF = Fn7381(m, eM)
	a = m.M
	if kF != 0 {
		ar = kF
		goto aK
	}
	ac = 547
	goto g
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
cf:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kG {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kG + 1
ew:
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kH + 1
ex:
	eN = 1
	eO = b + 152
	kI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kI {
		cC = eN
		ay = bS
		aQ = bR
		cD = eO
		goto R
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kJ
	if kJ != 0 {
		cC = eN
		ay = bS
		aQ = bR
		cD = eO
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	cC = eN
	ay = bS
	aQ = bR
	cD = eO
	goto R
}
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9973(m, qM+38719, ek, qM+2323)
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
	qZ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[100])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[101])))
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
	q5 = m.G23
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
	y = Fn9963(m, ch, h7, h8)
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
	q1 = m.G18
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, h1, q2)
	a = m.M
	if q3 != 0 {
		goto b8
	}
	ek = 705
	goto c
as:
	h2 = Fn9980(m, fQ)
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
	q6 = m.G32
	if id == q6 {
		goto cb
	}
	q7 = m.G31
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
	rn = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[100])))
	fY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[102])))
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
	rt = m.G23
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
	t = Fn9963(m, co, iT, iU)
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
	rv = m.G32
	if iZ == rv {
		goto ci
	}
	rw = m.G31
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
	rQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[100])))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[102])))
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
	rW = m.G23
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
	u = Fn9963(m, cx, jI, jJ)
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
	Fn9973(m, os+38719, K, os+2323)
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
	Fn9973(m, qh+38719, hM, qh+2323)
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
	u0 = Fn10135(m)
	a = m.M
	if u0 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g9
	u1 = m.G1
	u2 = m.G26
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+42843, b+144)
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
	g9 = rh + 20997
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
	rb = m.G26
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+99663, b+112)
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
	io = 20997
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = in + io
	re = m.G26
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, in+42843, b+128)
	a = m.M
	hn = fV
	ho = im
	goto aa
cA:
	io = 100125
	goto cB
cv:
	rj = m.G1
	be = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if be == 0 {
		g9 = rj + 100125
		ha = 1
		hb = 0
		goto ab
	}
	rk = m.G1
	cm = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		g9 = rk + 20997
		ha = 2
		hb = be
		goto ab
	}
	iA = 0
	rl = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rm = Fn10133(m, rl, 3)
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
	rp = m.G18
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, iN, rq)
	a = m.M
	if rr == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	iO = Fn9980(m, fY)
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
	uV = Fn10135(m)
	a = m.M
	if uV != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	uW = m.G1
	uX = m.G26
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, uW+42843, b+96)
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
	dc = rI + 20997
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
	rC = m.G26
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_Format(m, rD, rB+99663, b+64)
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
	jb = 20997
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ja + jb
	rF = m.G26
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, ja+42843, b+80)
	a = m.M
	g7 = f5
	g8 = i9
	goto ac
cO:
	jb = 100125
	goto cP
cH:
	rK = m.G1
	f8 = 0
	ai = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		jq = 0
		dc = rK + 100125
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
		dc = rL + 20997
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
		dc = rM + 20997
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
		dc = rN + 20997
		dd = 4
		de = bi
		df = ai
		dg = aq
		goto e
	}
	jr = 0
	rO = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	rP = Fn10133(m, rO, 5)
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
	rS = m.G18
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
	jD = Fn9980(m, f9)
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
	rY = m.G32
	if jO == rY {
		goto cT
	}
	rZ = m.G31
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
	kt = Fn10184(m, f, g)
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
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[103])))
	bo = Fn9956(m, ss)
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
	uQ = Fn10135(m)
	a = m.M
	if uQ != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uR = m.G1
	uS = m.G26
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_Format(m, uT, uR+42843, b+48)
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
	c7 = sb + 20997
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
	r5 = m.G26
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_Format(m, r6, r4+99663, b+16)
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
	j0 = 20997
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jZ + j0
	r8 = m.G26
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_Format(m, r9, jZ+42843, b+32)
	a = m.M
	g4 = gg
	g5 = jY
	goto af
dd:
	j0 = 100125
	goto de
c6:
	sd = m.G1
	gj = 0
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aj == 0 {
		kf = 0
		c7 = sd + 100125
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
		c7 = se + 20997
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
		c7 = sf + 20997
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
		c7 = sg + 20997
		c8 = ar
		c9 = bm
		da = 4
		db = aj
		goto f
	}
	kg = 0
	sh = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	si = Fn10133(m, sh, 5)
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
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[104])))
	bp = Fn9956(m, sx)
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
	su = m.G23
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
	kH = Fn9963(m, as, eP, eQ)
	a = m.M
	Fn9935(m, cH)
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
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[105])))
	an = Fn9956(m, sV)
	a = m.M
	if an == 0 {
		goto bj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sX = m.G23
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
	cO = Fn9963(m, cN, lx, ly)
	a = m.M
	Fn9935(m, gv)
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
	sZ = m.G23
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
	lF = Fn9963(m, au, eV, eU)
	a = m.M
	Fn9935(m, cR)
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
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[105])))
	ak = Fn9956(m, sD)
	a = m.M
	if ak == 0 {
		goto bf
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sF = m.G23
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
	cJ = Fn9963(m, cI, k0, k1)
	a = m.M
	Fn9935(m, gq)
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
	sH = m.G23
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
	k8 = Fn9963(m, at, eR, eS)
	a = m.M
	Fn9935(m, cM)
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
	s0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s0
	gA = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[107])))
	r = m.Env.PyObject_VectorcallMethod(m, s1, b+160, int32(-2147483646), gA)
	a = m.M
	Fn9935(m, e)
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
	bq = Fn10127(m, r, -1, 1)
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[108])))
	lM = Fn10185(m, bq, s3)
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
	s4 = Fn10186(m, r)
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
	uN = m.G15
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+58385, b)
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
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[109])))
	A = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, d, s6)
	a = m.M
	if A == 0 {
		e6 = 737
		e7 = 0
		goto aj
	}
	s7 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[106])))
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
	tl = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tl
	l9 = 0
	tm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[107])))
	ma = m.Env.PyObject_VectorcallMethod(m, tm, b+160, int32(-2147483646), l9)
	a = m.M
	Fn9935(m, d)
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
	ta = m.G14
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
	l5 = Fn10117(m, tk)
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
	tn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tn
	mc = 0
	to = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[107])))
	br = m.Env.PyObject_VectorcallMethod(m, to, b+160, int32(-2147483646), mc)
	a = m.M
	Fn9935(m, d)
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
	J = Fn10134(m, r, br)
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
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[110])))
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
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bs = Fn9963(m, tt, b+164, -2147483646)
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
	tu = Fn10187(m, J, bs)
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
	tv = m.G31
	if ms == tv {
		goto ee
	}
	tw = m.G32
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
	tz = m.G31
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
	Fn9935(m, E)
	a = m.M
	nm = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[112])))
	nn = Fn10176(m, x, uf)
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
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[105])))
	ab = Fn9956(m, t0)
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
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[108])))
	tY = Fn10188(m, w, tX)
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
	v = Fn10127(m, s, -1, 1)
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
	tD = m.G27
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn9995(m, mB, tE)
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
	mE = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[113])))
	if v == mE {
		goto bH
	}
	tH = m.G5
	if v == tH {
		goto es
	}
	tI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tJ = m.G14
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[112])))
	mP = Fn10176(m, v, tV)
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
	mM = Fn10117(m, tT)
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
	gP = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[106])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m2 {
		ag = gP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m2 + 1
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[106])))
	ag = t9
h:
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ub = m.G23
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
	cY = Fn9963(m, cX, m8, m7)
	a = m.M
	Fn9935(m, gS)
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
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[106])))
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
	ud = m.G23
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
	nh = Fn9963(m, aw, e1, e0)
	a = m.M
	Fn9935(m, c1)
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
	Fn10121(m, bu, b+204, b+200, b+196)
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
	Fn9935(m, bv)
	a = m.M
	Fn9935(m, bv)
	a = m.M
	Fn9935(m, bv)
	a = m.M
	Fn9935(m, bv)
	a = m.M
	Fn9935(m, bv)
	a = m.M
	uk = m.G25
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = Fn10122(m, bu, ul)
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
	Fn10123(m, bu, un, uo, up)
	a = m.M
	aa = bt
	E = x
	goto g
eV:
	uw = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[113])))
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
	uz = m.G14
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
	uK = Fn10188(m, w, x)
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
	Fn10123(m, bu, ut, uu, uv)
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
	Fn9935(m, uq)
	a = m.M
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gV
	ur = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9935(m, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gV
	us = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9935(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gV
	aa = bt
	E = x
	goto g
eW:
	uj = Fn10196(m, w)
	a = m.M
	c2 = uj
	goto eX
e1:
	nC = 0
	uJ = m.Env.PyObject_RichCompare(m, x, nv, int32(2))
	a = m.M
	nD = Fn10117(m, uJ)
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
func Fn11125(m *base.Module, l0 int32, l1 int32) int32 {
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
	h8 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[114])))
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
	Fn10885(m, qz+32140, d0, qz+2805)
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
	rc = m.G12
	rd = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[115])))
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
	z = Fn11075(m, E, fg, fg)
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
	rk = m.G34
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
	rg = m.G12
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
	sH = m.G9
	if h == sH {
		goto au
	}
	sI = m.G10
	if h == sI {
		goto au
	}
	sJ = m.G5
	if h != sJ {
		goto cv
	}
au:
	sK = m.G9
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
	ln = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[123])))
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
	sr = m.G9
	if u == sr {
		goto aw
	}
	ss = m.G10
	if u == ss {
		goto aw
	}
	st = m.G5
	if u != st {
		goto cD
	}
aw:
	su = m.G9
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
	sw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[121])))
	fu = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[124])))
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
	au = Fn11129(m, o, a3)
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
	f = Fn11127(m, ar, at, jb)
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
	rx = m.G12
	ry = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[119])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[116])))
	ap = Fn11126(m, H, rp, 9)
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
	bD = Fn11075(m, E, 3, iN)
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
	c = Fn11127(m, aW, bB, iz)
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
	bz = Fn11075(m, E, 1, fj)
	a = m.M
	if bz == 0 {
		em = ap
		en = fi
		eo = fj
		ep = 0
		goto z
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[117])))
	bA = Fn11126(m, bz, rr, 5)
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
	aW = Fn11127(m, ap, bA, fk)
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
	bB = Fn11075(m, E, 2, iv)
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
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[118])))
	aq = Fn11126(m, bD, rt, 11)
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
	bE = Fn11075(m, E, 4, iQ)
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
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[117])))
	bF = Fn11126(m, bE, rv, 5)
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
	ar = Fn11127(m, aq, bF, iT)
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
	t = Fn11075(m, E, 5, fm)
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
	rA = m.G12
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
	jg = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[120])))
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
	rL = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[121])))
	fq = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[122])))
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
	P = Fn11128(m, aY, aZ)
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
	rN = m.G18
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.Env.PyErr_GivenExceptionMatches(m, jk, rO)
	a = m.M
	if rP == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	jl = Fn10904(m, fq)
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
	rQ = m.G9
	if P == rQ {
		goto aS
	}
	rR = m.G10
	if P == rR {
		goto aS
	}
	rS = m.G5
	if P != rS {
		goto c6
	}
aS:
	rT = m.G9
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
	cb = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[125])))
	jv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if jv <= 1073741823 {
		goto c9
	}
	n = cb
	o = cb
	g = cb
k:
	sb = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[126])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[125])))
	n = sa
	o = cc
	g = a0
	goto k
c8:
	rX = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[127])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[125])))
	jw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if !(jw <= 1073741823) {
		n = a0
		o = a0
		g = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jw + 1
	rW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[125])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[128])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[129])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[125])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < jL {
		q = fs
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = jL + 1
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[125])))
	q = sh
do:
	si = m.G5
	if l1 != si {
		h = l1
		goto at
	}
	jM = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[121])))
	ft = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[124])))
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
	u = Fn11129(m, n, a1)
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
	sl = m.G18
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
	jP = Fn10904(m, ft)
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
	sy = m.G18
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
	j8 = Fn10904(m, fu)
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
	fw = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[130])))
	kh = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kh {
		I = fw
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kh + 1
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[130])))
	I = sN
ds:
	ki = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[121])))
	fx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[131])))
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
	km = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[132])))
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
	sQ = m.G18
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_GivenExceptionMatches(m, kk, sR)
	a = m.M
	if sS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	kl = Fn10904(m, fx)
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
	tl = m.G23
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
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = tn
	bJ = Fn10894(m, ck, kY, kZ)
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
	fE = Fn11085(m, p, bJ, k6)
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
	sX = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[121])))
	fy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[131])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[134])))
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
	sZ = m.G18
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_GivenExceptionMatches(m, ks, s0)
	a = m.M
	if s1 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	kt = Fn10904(m, fy)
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
	s7 = m.G23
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
	B = Fn10894(m, cj, kD, kE)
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
	s8 = m.G12
	s9 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[135])))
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
	tg = m.G34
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
	tc = m.G12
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
	fF = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[136])))
	lb = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lb {
		fG = fF
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lb + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[136])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[136])))
	le = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < le {
		fI = fH
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = le + 1
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[136])))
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
	tu = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[121])))
	fJ = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[137])))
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
	tw = m.G18
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_GivenExceptionMatches(m, lj, tx)
	a = m.M
	if ty == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lk = Fn10904(m, fJ)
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
	tD = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[121])))
	fL = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[138])))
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
	lu = Fn11059(m, aw, a5)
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
	tF = m.G18
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, lr, tG)
	a = m.M
	if tH == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ls = Fn10904(m, fL)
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
	tI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[121])))
	fM = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[139])))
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
	lF = Fn11095(m, b, J)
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
	mI = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[140])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[123])))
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
	tK = m.G18
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_GivenExceptionMatches(m, lC, tL)
	a = m.M
	if tM == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	lD = Fn10904(m, fM)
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
	tS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[121])))
	fO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[141])))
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
	lV = Fn11059(m, ax, a6)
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
	tU = m.G18
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, lS, tV)
	a = m.M
	if tW == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	lT = Fn10904(m, fO)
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
	tX = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[121])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[142])))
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
	l8 = Fn11095(m, b, K)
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
	mh = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[123])))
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
	tZ = m.G18
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_GivenExceptionMatches(m, l5, t0)
	a = m.M
	if t1 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	l6 = Fn10904(m, fQ)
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
	t7 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[121])))
	fS = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[143])))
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
	mo = Fn11059(m, ay, a7)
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
	t9 = m.G18
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_GivenExceptionMatches(m, ml, ua)
	a = m.M
	if ub == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	mm = Fn10904(m, fS)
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
	uc = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[121])))
	fT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[144])))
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
	mz = Fn11095(m, b, L)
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
	ue = m.G18
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, mw, uf)
	a = m.M
	if ug == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	mx = Fn10904(m, fT)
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
	mM = Fn11095(m, V, d)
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
	mT = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[140])))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[145])))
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
	m4 = Fn11095(m, W, d)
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
	nb = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[145])))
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
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[146])))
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
	uC = m.G32
	if nl == uC {
		goto e0
	}
	uD = m.G31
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
	uP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[121])))
	f3 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[131])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[132])))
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
	vm = Fn11046(m)
	a = m.M
	if vm != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oE
	oH = m.G1
	if a8 != 0 {
		goto e8
	}
	oI = 20997
e9:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = oH + oI
	vn = m.G26
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, oH+42843, e+32)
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
	uG = m.G26
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+99663, e)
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
	nu = 20997
fg:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = nt + nu
	uJ = m.G26
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, nt+42843, e+16)
	a = m.M
	cI = ns
	cJ = r
	cK = fZ
	goto l
ff:
	nu = 100125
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
	uO = Fn11045(m, uN, 2)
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
	uR = m.G18
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, nM, uS)
	a = m.M
	if uT == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	nN = Fn10904(m, f3)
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
	uY = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[121])))
	f4 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[147])))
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
	u3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[121])))
	f5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[148])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[140])))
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
	u0 = m.G18
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_GivenExceptionMatches(m, nV, u1)
	a = m.M
	if u2 == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	nW = Fn10904(m, f4)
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
	u5 = m.G18
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_GivenExceptionMatches(m, nZ, u6)
	a = m.M
	if u7 == 0 {
		goto bW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fo:
	n0 = Fn10904(m, f5)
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
	n4 = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[149])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[123])))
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
	vl = m.G23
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
	cH = Fn10894(m, cG, og, of)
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
	bM = Fn11085(m, cH, s, oz)
	a = m.M
	if bM == 0 {
		f9 = 566
		ga = cH
		goto ab
	}
	oA = Fn11085(m, bM, i, 0)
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
	oI = 100125
	goto e9
}
