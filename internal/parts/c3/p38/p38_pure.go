//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p37"
	"unsafe"
)

func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[0])))
	pL = m.G5
	if bb == pL {
		goto at
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = m.G34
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
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pY
	hv = 688
	pZ = m.G26
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	bD = Fn3320(m, p0, b+12, -2147483647)
	a = m.M
	if bD == et {
		g6 = et
		g7 = hv
		goto p
	}
	i = 0
	Fn3367(m, bD, i, i, i)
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
	Fn3334(m, pd+49080, V, pd+2103)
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
	hz = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[2])))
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
	pW = Fn3491(m, l2, bC)
	a = m.M
	es = pW
	goto az
aA:
	pU = m.Env.PyObject_RichCompare(m, l2, ht, int32(1))
	a = m.M
	pV = Fn3425(m, pU)
	a = m.M
	es = pV
	goto az
au:
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pS = m.G34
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
	hq = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[0])))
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
	pQ = Fn3425(m, pP)
	a = m.M
	er = pQ
	goto aB
cx:
	pN = m.G12
	if ho != pN {
		goto at
	}
	if l1 == bb {
		goto d
	}
	pO = Fn3491(m, l1, bb)
	a = m.M
	er = pO
	goto aB
cE:
	pT = m.G12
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
	aw = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[3])))
	p6 = m.G5
	if aw == p6 {
		goto aC
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p7 = m.G34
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
	rT = m.G34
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
	r1 = m.G23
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
	k = Fn3320(m, aC, dG, dF)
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
	qe = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[4])))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[5])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[6])))
	qk = m.G5
	if ew == qk {
		goto cM
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qm = m.G34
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
	qb = Fn3425(m, qa)
	a = m.M
	eu = qb
	goto aV
cF:
	p8 = m.G12
	if hB != p8 {
		goto aC
	}
	if l1 == aw {
		b2 = aw
		goto aE
	}
	p9 = Fn3503(m, l1, aw)
	a = m.M
	eu = p9
	goto aV
cP:
	if eu != 0 {
		goto aD
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[3])))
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
	qg = m.G18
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
	hG = Fn3337(m, ev)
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
	qo = Fn3462(m, ew, l1, 0)
	a = m.M
	n = qo
	goto aU
cO:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qr = m.G34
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
	qA = m.G23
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
	q = Fn3320(m, bG, hO, hP)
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
	qB = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[4])))
	eD = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[7])))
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
	v = Fn3461(m, l1, ax)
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
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[3])))
	qu = m.G12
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
	qD = m.G18
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hY, qE)
	a = m.M
	if qF == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	hZ = Fn3337(m, eD)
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
	F = Fn3431(m, l1, q, h2)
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
	qH = m.G23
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
	d = Fn3320(m, ay, du, dt)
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
	j2 = Fn3460(m, J, l2, dD)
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
	qX = m.G23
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
	x = Fn3320(m, az, dx, dw)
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
	dv = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[8])))
	qJ = m.G5
	if dv == qJ {
		goto bj
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qK = m.G34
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
	bL = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[9])))
	qQ = m.G5
	if bL == qQ {
		goto bk
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qR = m.G34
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
	qO = Fn3425(m, qN)
	a = m.M
	eH = qO
	goto bl
dg:
	qL = m.G12
	if ih != qL {
		goto bj
	}
	qM = Fn3470(m, dv, d)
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
	qV = Fn3425(m, qU)
	a = m.M
	eI = qV
	goto bm
di:
	qS = m.G12
	if ij != qS {
		goto bk
	}
	if d == bL {
		G = d
		goto e
	}
	qT = Fn3475(m, d, bL)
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
	qY = m.G34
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
	q6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[4])))
	eM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[10])))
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
	rb = m.G34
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
	rk = m.G23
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
	bg = Fn3320(m, bR, iL, iK)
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
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[3])))
	q1 = m.G12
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
	q8 = m.G18
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, iC, q9)
	a = m.M
	if ra == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	iD = Fn3337(m, eM)
	a = m.M
	if iD == 0 {
		goto N
	}
	I = iD
	goto bo
dp:
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[3])))
	re = m.G12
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
	rl = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[4])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[11])))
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
	rr = m.G23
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
	bi = Fn3320(m, bT, i4, i5)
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
	J = Fn3460(m, l1, bi, ja)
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
	rn = m.G18
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = m.Env.PyErr_GivenExceptionMatches(m, iY, ro)
	a = m.M
	if rp == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	iZ = Fn3337(m, eQ)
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
	bj = Fn3460(m, d, d, jf)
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
	p = Fn3460(m, bj, H, jh)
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
	bk = Fn3460(m, F, y, jm)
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
	bl = Fn3431(m, v, bk, jo)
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
	ai = Fn3461(m, bl, J)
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
	rs = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[4])))
	eT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[12])))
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
	bm = Fn3431(m, ai, aA, jz)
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
	ru = m.G18
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_GivenExceptionMatches(m, jx, rv)
	a = m.M
	if rw == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	jy = Fn3337(m, eT)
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
	eU = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[13])))
	ry = m.G5
	if eU == ry {
		goto dN
	}
	rz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rA = m.G34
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
	rC = Fn3462(m, eU, p, 0)
	a = m.M
	aq = rC
	goto bD
dP:
	K = Fn3461(m, bm, aq)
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
	bW = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[0])))
	rG = m.G5
	if bW == rG {
		goto bG
	}
	jG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rH = m.G34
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
	rM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[4])))
	eW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[10])))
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
	rS = m.G23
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
	bo = Fn3320(m, bY, jS, jT)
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
	jZ = Fn3453(m, ai, bo)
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
	rL = Fn3454(m, K, bW)
	a = m.M
	eV = rL
	goto bL
bG:
	rJ = m.Env.PyObject_RichCompare(m, K, bW, int32(5))
	a = m.M
	rK = Fn3425(m, rJ)
	a = m.M
	eV = rK
	goto bL
dQ:
	rI = m.G12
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
	rO = m.G18
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, jM, rP)
	a = m.M
	if rQ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	jN = Fn3337(m, eW)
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
	sS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[4])))
	fO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[10])))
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
	sY = m.G23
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
	D = Fn3320(m, aJ, dO, dN)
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
	lp = Fn3425(m, ln)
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
	rW = m.G34
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+100))
	rY = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, b2, l1, 2)
	a = m.M
	ln = rY
	goto bQ
cG:
	rU = m.G12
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
	nc = Fn3460(m, h, l2, dK)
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
	r2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[14])))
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
	aE = Fn3431(m, aD, l1, lI)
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
	r4 = m.G18
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, lG, r5)
	a = m.M
	if r6 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	lH = Fn3337(m, fg)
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
	e = Fn3460(m, g, k, b8)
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
	r7 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[4])))
	fh = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[14])))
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
	r9 = m.G18
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, lN, sa)
	a = m.M
	if sb == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	lO = Fn3337(m, fh)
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
	aG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[3])))
	sd = m.G5
	if aG == sd {
		goto b4
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	se = m.G34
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
	sm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[4])))
	fk = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[10])))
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
	bq = Fn3461(m, g, e)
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
	su = m.G23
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
	O = Fn3320(m, aH, dI, dH)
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
	bp = Fn3520(m, fj, l1, float64(1))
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
	si = Fn3425(m, sh)
	a = m.M
	fi = si
	goto b8
ej:
	sf = m.G12
	if lZ != sf {
		goto b4
	}
	if e == aG {
		fj = aG
		goto am
	}
	sg = Fn3491(m, e, aG)
	a = m.M
	fi = sg
	goto b8
er:
	if fi == 0 {
		goto ek
	}
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[3])))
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
	so = m.G18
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
	mb = Fn3337(m, fk)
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
	ss = m.G23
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
	bs = Fn3320(m, cc, mj, mi)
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
	bt = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[3])))
	sw = m.G5
	if bt == sw {
		goto cf
	}
	mI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sx = m.G34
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
	sL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[4])))
	fs = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[11])))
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
	sE = m.G34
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
	sB = Fn3425(m, sA)
	a = m.M
	fq = sB
	goto cl
eA:
	sy = m.G12
	if mI != sy {
		goto cf
	}
	if e == bt {
		goto ch
	}
	sz = Fn3503(m, e, bt)
	a = m.M
	fq = sz
	goto cl
eG:
	if fq == 0 {
		goto ch
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[3])))
	mK = sD
	goto cg
ck:
	dL = 730
	dM = fp
	goto m
eD:
	sF = m.G12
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
	mP = Fn3510(m, O, bu)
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
	sN = m.G18
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, mU, sO)
	a = m.M
	if sP == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mV = Fn3337(m, fs)
	a = m.M
	if mV == 0 {
		goto bY
	}
	P = mV
	goto ci
eC:
	sQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	sR = m.G23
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
	bw = Fn3320(m, cj, m1, m0)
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
	m9 = Fn3510(m, O, bw)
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
	sU = m.G18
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
	nJ = Fn3337(m, fO)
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
	sZ = m.G34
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
	s8 = m.G23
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
	bA = Fn3320(m, co, n2, n1)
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
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[3])))
	s2 = m.G12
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
	oc = Fn3460(m, bB, l2, ob)
	a = m.M
	if oc != 0 {
		goto eT
	}
	od = 715
	oe = bB
	of = ob
	goto d4
}
func Fn4320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var is, b, b2, it, b3, b4, c2, b5, c3, b6, c4, iu, c5, iv, c6, iw int32
	var c7, ix, c8, b7, c9, iy, da, iz, db, b8, dc, iA, dd, iB, de, b9 int32
	var iC, bp, iD, iE, iF, bq, df, dg, ca, br, dh, di, bs, dj, cb, cc int32
	var cd, dk, iG, dl, iH, dm, dn, iI, do, iJ, dp, dq, iK, dr, iL, ds int32
	var c, v, bt, G, dt, du, dv, dw, dx, dy, iM, ce, iN, aL, dz, am int32
	var iO, dA, dB, dC, iP, iQ, iR, bu, dD, dE, bv, dF, dG, bw, dH, dI int32
	var dJ, dK, iS, iT, iU, dL, H, iV, dM, iW, dN, iX, iY, w, dO, dP int32
	var dQ, iZ, i0, bx, by, dR, dS, dT, dU, aM, an, dV, dW, i1, i2, dX int32
	var aN, dY, dZ, d0, d1, d2, d3, d4, d5, i3, d6, d7, i4, cf, i5, aO int32
	var d8, d9, i6, i7, i8, cg, i9, ch, ja, ea, Z, jb, eb, jc, ec, jd int32
	var je, I, jf, ed, ee, ef, eg, jg, jh, bz, ci, eh, ei, ej, ek, el int32
	var em, aP, en, cj, ji, bA, eo, ep, eq, er, es, et, jj, jk, eu, jl int32
	var ev, jm, O, ew, jn, ck, jo, aQ, ex, ey, jp, jq, jr, ez, cl, eA int32
	var aa, js, eB, jt, eC, ju, jv, x, eD, eE, eF, eG, jw, jx, bB, cm int32
	var eH, eI, eJ, eK, eL, ao, aR, eM, eN, d, eO, eP, eQ, eR, cn, eS int32
	var eT, co, eU, jy, cp, jz, aS, eV, eW, jA, jB, jC, eX, J, jD, eY int32
	var jE, eZ, jF, jG, y, e0, e1, e2, jH, jI, bC, bD, e3, e4, e5, e6 int32
	var ap, e7, e8, aT, e9, g, fa, fb, bE, fc, fd, fe, ff, fg, fh, fi int32
	var e, jJ, fj, fk, jK, jL, jM, jN, P, jO, cq, ab, jP, fl, cr, fm int32
	var cs, fn, jQ, z, A, B, fo, jR, ct, jS, aU, fp, fq, jT, jU, jV int32
	var fr, cu, fs, K, ft, fu, fv, fw, jW, jX, jY, jZ, l, fx, fy, cv int32
	var fz, fA, fB, fC, fD, fE, fF, f, cw, cx, fG, bF, fH, aV, bG, j0 int32
	var Q, fI, fJ, fK, j1, bH, fL, fM, C, cy, j2, j3, j4, j5, j6, j7 int32
	var fN, fO, j8, j9, aq, ar, fP, fQ, cz, cA, fR, fS, bI, ac, aW, bJ int32
	var aX, fT, fU, fV, fW, cB, fX, fY, fZ, cC, f0, f1, ka, cD, kb, aY int32
	var f2, f3, kc, kd, ke, kf, kg, f4, L, kh, ki, bK, cE, f5, f6, f7 int32
	var f8, aZ, f9, ga, gb, gc, kj, bL, gd, ge, gf, gg, gh, h, kk, bM int32
	var kl, gi, km, gj, kn, gk, ko, kp, kq, N, kr, a0, ks, as, gl, kt int32
	var ku, cF, R, gm, gn, kv, gp, kw, kx, gq, ky, kz, kA, kB, kC, kD int32
	var kE, bN, cG, gr, gs, gt, gu, a1, cH, gv, gw, at, gx, gy, gz, gA int32
	var gB, gC, kF, bO, gD, gE, kG, gF, kH, cI, kI, a2, gG, gH, kJ, kK int32
	var kL, gI, cJ, S, gJ, gK, gL, gM, kM, kN, kO, kP, T, gN, gO, gP int32
	var cK, i, gQ, gR, cL, gS, kQ, cM, kR, a3, gT, gU, kS, kT, kU, cN int32
	var cO, gV, U, gW, gX, gY, gZ, kV, kW, kX, kY, V, cP, g0, g1, g2 int32
	var cQ, au, g3, g4, bP, kZ, av, g5, g6, g7, ad, g8, g9, cR, ha, a4 int32
	var k0, k1, aw, ax, hb, hc, cS, cT, hd, he, bQ, W, ae, bR, a5, hf int32
	var hg, hh, hi, hj, hk, cU, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var ay, a6, az, aA, aB, hv, hw, hx, hy, hz, a7, a8, a9, hA, hB, D int32
	var E, F, hC, hD, cV, X, k2, k3, k4, k5, cW, aC, hE, k6, k7, Y int32
	var hF, hG, bS, hH, k8, k9, hI, la, lb, lc, ld, hJ, le, lf, ba, hK int32
	var hL, cX, lg, hM, hN, aD, aE, aF, aG, cY, cZ, c0, bb, hO, aH, aI int32
	var aJ, aK, bT, hP, hQ, hR, hS, bc, bd, be, bf, bU, n, j, o, p int32
	var k, q, u, r, s, t, bV, hT, hU, bW, hV, hW, hX, hY, bX, hZ int32
	var h0, h1, h2, h3, c1, bg, bh, bi, bj, bk, bl, bm, bn, h4, h5, af int32
	var ag, ah, ai, aj, ak, al, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, bY, ij, ik, bZ, il, im, b0, in, io, b1, ip, iq, bo int32
	var ir, lh, li int64
	_, _, _, _, _ = iF, iO, iR, kB, ld
	is = m.G0
	b = is - 144
	m.G0 = b
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ir
	b2 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = it
	lh = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = li
	if l3 == 0 {
		goto R
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto k
	}
	if b3 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 46347
	iO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto be
	}
	dA = am + 4790
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dA
	if l2 < 1 {
		goto bg
	}
	dB = 3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	if l2 < 1 {
		goto bi
	}
	dC = am + 20997
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dC
	iP = m.G15
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, am+99579, b)
	a = m.M
h:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bu == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dD {
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dE
	if dE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
l:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bv == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
m:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bw == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
n:
	dJ = m.G1
	Fn4056(m, dJ+46340, 1382, dJ+2134)
	a = m.M
	bo = 0
i:
	m.G0 = b + 144
	return bo
j:
	if aj == 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h6 {
		goto o
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h7
	if h7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if ak == 0 {
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h8 {
		goto p
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h9
	if h9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if al == 0 {
		goto q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ia {
		goto q
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ib
	if ib != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ic {
		goto r
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = id
	if id != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if af == 0 {
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if ah == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bY == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bZ == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b0 == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		bo = ag
		goto i
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ip {
		bo = ag
		goto i
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iq
	if iq != 0 {
		bo = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bo = ag
	goto i
x:
	h4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h4 {
		af = bg
		ag = bh
		ah = bi
		ai = bj
		aj = bk
		ak = bl
		al = bn
		goto j
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h5
	if h5 != 0 {
		af = bg
		ag = bh
		ah = bi
		ai = bj
		aj = bk
		ak = bl
		al = bn
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	af = bg
	ag = bh
	ah = bi
	ai = bj
	aj = bk
	ak = bl
	al = bn
	goto j
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bV == 0 {
		goto y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hT {
		goto y
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hU
	if hU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW == 0 {
		goto z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hV {
		goto z
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hW
	if hW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	hX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hX {
		goto A
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hY
	if hY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bX == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	h3 = m.G1
	Fn4056(m, h3+46340, u, h3+2134)
	a = m.M
	c1 = 0
	if s == c1 {
		af = n
		ag = c1
		ah = o
		ai = p
		aj = q
		ak = r
		al = t
		goto j
	}
	bg = n
	bh = c1
	bi = o
	bj = p
	bk = q
	bl = r
	bm = s
	bn = t
	goto x
c:
	bU = 0
	n = bd
	j = bc
	o = c
	p = G
	k = be
	q = bU
	u = bf
	r = bU
	s = bU
	t = bU
	goto a
V:
	hS = 0
	bc = hS
	bd = v
	be = hS
	bf = 1400
	goto c
D:
	iV = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[18])))
	iW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if dN == 0 {
		goto bk
	}
	iX = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, H, dM)
	a = m.M
	w = iX
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	dO = 1400
	if w != 0 {
		goto bm
	}
	bc = H
	bd = v
	be = 0
	bf = dO
	goto c
bn:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bo
	}
	iS = m.G18
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dK, iT)
	a = m.M
	if iU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dL = Fn4080(m, ce)
	a = m.M
	if dL == 0 {
		goto V
	}
	H = dL
	goto D
E:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = du + 1
bp:
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dv + 1
bq:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
br:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	dy = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[20])))
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iM, ce, iN)
	a = m.M
	if aL == dx {
		goto bn
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dz {
		H = aL
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dz + 1
	H = aL
	goto D
R:
	ca = 0
	switch l2 + -1 {
	case 0:
		cb = ca
		cc = ca
		goto W
	case 1:
		di = ca
		goto X
	case 2:
		goto bs
	default:
		goto bd
	}
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto h
S:
	iu = m.G1
	c5 = 0
	iv = Fn4199(m, l3, l1+l2<<2, b+112, b+96, l2, b3, iu+46347, c5)
	a = m.M
	if iv < c5 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c6 != 0 {
		b7 = c6
		goto bt
	}
	iw = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < c7 {
		goto bu
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = c7 + 1
bu:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	b7 = c8
bt:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c9 != 0 {
		b8 = c9
		goto bv
	}
	iy = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < da {
		goto bw
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = da + 1
bw:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	b8 = db
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dc != 0 {
		b9 = dc
		goto bx
	}
	iA = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < dd {
		goto by
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = dd + 1
by:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = de
	b9 = de
bx:
	if l2 != 0 {
		c = b8
		v = b7
		bt = b9
		goto E
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if iC != 0 {
		c = b8
		v = b7
		bt = b9
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp + 46347
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 100125
	iD = m.G15
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, bp+99579, b+64)
	a = m.M
	goto k
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < c4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = c4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	goto S
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	goto T
bc:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	goto U
W:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	if cc != 0 {
		dn = cc
		goto bD
	}
	iG = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < dl {
		goto bE
	}
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = dl + 1
bE:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	dn = dm
bD:
	if cb != 0 {
		dq = cb
		goto bF
	}
	iI = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < do {
		goto bG
	}
	iJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iJ))) = do + 1
bG:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	dq = dp
bF:
	iK = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < dr {
		goto bH
	}
	iL = m.G5
	*(*int32)(unsafe.Add(a, uint32(iL))) = dr + 1
bH:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	c = dq
	v = dn
	bt = ds
	goto E
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dj + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	cb = di
	cc = bs
	goto W
bs:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dh {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dh + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	di = br
	goto X
be:
	dA = am + 5543
	goto bf
bg:
	dB = 1
	goto bh
bi:
	dC = am + 100125
	goto bj
bk:
	iY = m.Env.PyObject_GetAttr(m, H, dM)
	a = m.M
	w = iY
	goto bl
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i0 = m.G23
	if iZ == i0 {
		goto bK
	}
	aM = w
	an = 0
	dV = b + 112 | 4
	dW = -2147483644
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i2
	dX = 0
	aN = Fn4081(m, aM, dV, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aN
	if an == dX {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d1 {
		goto Z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d2
	if d2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Z:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	if aN == d3 {
		hP = v
		hQ = d0
		hR = dO
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		goto ab
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d5
	if d5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i3 = m.G5
	if v != i3 {
		O = v
		goto ac
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	cf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[22])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cf, i5)
	a = m.M
	if aO == d6 {
		goto bM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	Z = aO
bO:
	jb = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[23])))
	jc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if ec == 0 {
		goto bP
	}
	jd = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, Z, eb)
	a = m.M
	I = jd
bQ:
	jf = m.G5
	ed = 1403
	if I != 0 {
		goto bR
	}
	ee = 0
	aH = jf
	aI = ee
	aJ = ee
	aK = ed
d:
	bT = 0
	n = aH
	j = aI
	o = c
	p = G
	k = aJ
	q = bT
	u = aK
	r = bT
	s = bT
	t = bT
	goto a
bK:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dR + 1
bS:
	dS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dS + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	aM = by
	an = bx
	dV = b + 112
	dW = 5
	goto bL
aa:
	bc = 0
	bd = hP
	be = hQ
	bf = hR
	goto c
ae:
	hO = 0
	aH = d
	aI = hO
	aJ = hO
	aK = 1406
	goto d
bU:
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto af
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	jJ = m.G5
	if bt != jJ {
		goto bV
	}
	if e != 0 {
		goto ag
	}
	cZ = bE
	c0 = 1409
ah:
	bb = 0
	n = d
	j = bb
	o = c
	p = g
	k = cZ
	q = bb
	u = c0
	r = bb
	s = bb
	t = bb
	goto a
ai:
	aH = fe
	aI = 0
	aJ = ff
	aK = fg
	goto d
ac:
	ew = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[19])))
	ck = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[22])))
	jo = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jn, ck, jo)
	a = m.M
	if aQ == 0 {
		goto bW
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ex {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ex + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	aa = aQ
bY:
	js = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[24])))
	jt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eC == 0 {
		goto bZ
	}
	ju = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, aa, eB)
	a = m.M
	x = ju
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	eD = 1405
	if x != 0 {
		goto b1
	}
	eE = 0
	bc = eE
	bd = O
	be = eE
	bf = eD
	goto c
bM:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aj
	}
	i6 = m.G18
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, d9, i7)
	a = m.M
	if i8 != 0 {
		goto b2
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	i9 = m.G5
	aH = i9
	aI = cg
	aJ = cg
	aK = 1403
	goto d
aj:
	ch = Fn4080(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ch
	ja = m.G5
	if ch != 0 {
		Z = ch
		goto bO
	}
	ea = 0
	aH = ja
	aI = ea
	aJ = ea
	aK = 1403
	goto d
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bP:
	je = m.Env.PyObject_GetAttr(m, Z, eb)
	a = m.M
	I = je
	goto bQ
bR:
	ef = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ef {
		goto ak
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg
	if eg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jh = m.G23
	if jg == jh {
		goto b3
	}
	el = b + 116
	em = 0
	aP = I
	en = -2147483648
b4:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	ji = Fn4081(m, aP, el, en, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ji
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bA == cj {
		goto G
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eo {
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ep
	if ep != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	et = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jj = m.G5
	if et == 0 {
		fe = jj
		ff = eq
		fg = ed
		goto ai
	}
	jk = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < eu {
		goto am
	}
	jl = m.G5
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = ev
	if ev != 0 {
		goto am
	}
	jm = m.G5
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	O = et
	goto ac
b3:
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	ci = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eh {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eh + 1
b5:
	ei = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ei + 1
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	el = b + 112
	em = bz
	aP = ci
	en = 1
	goto b4
bW:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ao
	}
	jp = m.G18
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, ey, jq)
	a = m.M
	if jr != 0 {
		goto b7
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez
	eA = ez
b8:
	bc = 0
	bd = O
	be = eA
	bf = 1405
	goto c
ao:
	cl = Fn4080(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	if cl != 0 {
		aa = cl
		goto bY
	}
	eA = 0
	goto b8
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bZ:
	jv = m.Env.PyObject_GetAttr(m, aa, eB)
	a = m.M
	x = jv
	goto b0
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jx = m.G23
	if jw == jx {
		goto b9
	}
	eL = b + 116
	ao = 0
	aR = x
	eM = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	eN = 0
	d = Fn4081(m, aR, eL, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	if ao == eN {
		goto H
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eO {
		goto H
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	if eP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eQ {
		goto aq
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eR
	if eR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aq:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	if d == cn {
		hP = O
		hQ = cn
		hR = eD
		goto aa
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ar
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = co
	eU = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[19])))
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[22])))
	jz = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jy, cp, jz)
	a = m.M
	if aS == co {
		goto cb
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		J = aS
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eV + 1
	J = aS
as:
	jD = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[24])))
	jE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eZ == 0 {
		goto cc
	}
	jF = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, J, eY)
	a = m.M
	y = jF
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	e0 = 1406
	if y != 0 {
		goto ce
	}
	aH = d
	aI = J
	aJ = 0
	aK = e0
	goto d
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eH {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eH + 1
cf:
	eI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eI {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eI + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	eJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	eL = b + 112
	ao = cm
	aR = bB
	eM = 2
	goto ca
cb:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto ch
	}
	jA = m.G18
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, eW, jB)
	a = m.M
	if jC == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eX = Fn4080(m, cp)
	a = m.M
	if eX == 0 {
		goto ae
	}
	J = eX
	goto as
cc:
	jG = m.Env.PyObject_GetAttr(m, J, eY)
	a = m.M
	y = jG
	goto cd
ce:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		goto au
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	jH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jI = m.G23
	if jH == jI {
		goto ci
	}
	ap = 0
	e7 = b + 116
	e8 = -2147483647
	aT = y
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	e9 = 0
	g = Fn4081(m, aT, e7, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	if ap == e9 {
		goto I
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto I
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fc {
		goto av
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fd
	if fd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if g != 0 {
		goto bU
	}
	fe = d
	ff = bE
	fg = e0
	goto ai
ci:
	bC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e3 + 1
ck:
	e4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e4 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = e4 + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	e5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e5 {
		goto aw
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e6
	if e6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	ap = bC
	e7 = b + 112
	e8 = 2
	aT = bD
	goto cj
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jN = m.G5
	if c == jN {
		goto cm
	}
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(P)+92))
	cq = jO
cn:
	ab = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ab == 0 {
		goto co
	}
	jP = m.G5
	if ab != jP {
		goto cp
	}
co:
	fl = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if fl != 0 {
		cq = fl
		goto cn
	}
	cr = 0
	z = cr
	A = cr
	B = cr
cq:
	fo = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[19])))
	ct = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[25])))
	jS = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jR, ct, jS)
	a = m.M
	if aU == 0 {
		goto cr
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fp {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fp + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	K = aU
ct:
	ft = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fv == 0 {
		goto ax
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto ax
	}
	jW = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, K, c)
	a = m.M
	l = jW
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	if l != 0 {
		goto cu
	}
	cV = K
az:
	Fn4038(m, cV)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4038(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	k3 = m.G38
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn4055(m, P, k4)
	a = m.M
	if k5 != 0 {
		goto cv
	}
	Fn4058(m, P, A, z, B)
	a = m.M
	aD = X
	aE = c
	aF = 0
	aG = 1414
e:
	cY = 0
	n = d
	j = aD
	o = aE
	p = g
	k = aF
	q = cY
	u = aG
	r = cY
	s = e
	t = cY
	goto a
bV:
	fj = 1411
	if e == 0 {
		cZ = bE
		c0 = fj
		goto ah
	}
	fk = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[26])))
	jM = m.Env.PyDict_SetItem(m, e, jL, bt)
	a = m.M
	if jM < fk {
		cZ = fk
		c0 = fj
		goto ah
	}
	goto ag
aA:
	hD = 0
	n = d
	j = hD
	o = c
	p = g
	k = hC
	q = l
	u = bF
	r = f
	s = e
	t = hD
	goto a
b:
	aD = 0
	aE = D
	aF = E
	aG = F
	goto e
aB:
	D = hB
	E = 0
	F = 1422
	goto b
f:
	hA = 0
	n = d
	j = a7
	o = h
	p = g
	k = a8
	q = hA
	u = a9
	r = i
	s = e
	t = hA
	goto a
aC:
	a7 = 0
	a8 = bP
	a9 = cP
	goto f
aD:
	hz = 0
	n = d
	j = hz
	o = h
	p = g
	k = hy
	q = hz
	u = 1428
	r = i
	s = e
	t = ad
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	hv = m.G5
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < hw {
		bg = d
		bh = hv
		bi = ay
		bj = g
		bk = az
		bl = aA
		bm = e
		bn = aB
		goto x
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = hw + 1
	bg = d
	bh = hx
	bi = ay
	bj = g
	bk = az
	bl = aA
	bm = e
	bn = aB
	goto x
aE:
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
	ay = hq
	a6 = hr
	az = hs
	aA = ht
	aB = hu
	goto g
cm:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f0
	f1 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[19])))
	cD = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[27])))
	kb = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cD, kb)
	a = m.M
	if aY == f0 {
		goto cw
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f2 {
		L = aY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = f2 + 1
	L = aY
aF:
	kh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ki = m.G23
	if kh == ki {
		goto cx
	}
	aZ = L
	f9 = 0
	ga = b + 116
	gb = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	gc = 0
	kj = Fn4081(m, aZ, ga, gb, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kj
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gc {
		goto J
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gd {
		goto J
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ge
	if ge != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gg {
		goto aG
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gh
	if gh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kk = m.G5
	if h != 0 {
		goto cz
	}
	bM = 0
	n = d
	j = bM
	o = kk
	p = g
	k = gf
	q = bM
	u = 1422
	r = bM
	s = e
	t = bM
	goto a
cp:
	fm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fm {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fm + 1
cA:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fn {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fn + 1
cB:
	jQ = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	z = ab
	A = cs
	B = jQ
	goto cq
cr:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aH
	}
	jT = m.G18
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, fq, jU)
	a = m.M
	if jV != 0 {
		goto cC
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fr
	cV = fr
	goto az
aH:
	cu = Fn4080(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	fs = 0
	if cu == fs {
		cV = fs
		goto az
	}
	K = cu
	goto ct
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ax:
	if fu == 0 {
		goto cD
	}
	jX = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if jX != 0 {
		jY = Fn4308(m, K, c)
		a = m.M
		l = jY
		goto ay
	}
cD:
	jZ = Fn4309(m, K, c)
	a = m.M
	l = jZ
	goto ay
cu:
	fx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cv
	if A == cv {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fz {
		goto K
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fA
	if fA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if z == 0 {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if B == 0 {
		goto M
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto M
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	fF = 0
	f = Fn4259(m, l, 1, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	if f == 0 {
		cw = 0
		n = d
		j = cw
		o = c
		p = g
		k = fF
		q = l
		u = 1418
		r = cw
		s = e
		t = cw
		goto a
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	fG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fG {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fG + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	bF = 1419
	fH = 0
	aV = Fn4259(m, l, 2, fH)
	a = m.M
	if aV == fH {
		hC = cx
		goto aA
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	j0 = m.G11
	Q = Fn4081(m, j0, b+116, -2147483647, bG)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fI {
		goto aJ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fJ
	if fJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	if Q == 0 {
		fK = 0
		n = d
		j = bG
		o = c
		p = g
		k = fK
		q = l
		u = bF
		r = f
		s = e
		t = fK
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j1 != 1 {
		goto cF
	}
	C = Q
N:
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(cy)+84))
	j3 = m.G33
	if cy == j3 {
		goto aK
	}
	if j2&536870912 != 0 {
		goto aK
	}
	j4 = m.G33
	j5 = m.Env.PyType_IsSubtype(m, cy, j4)
	a = m.M
	if j5 == 0 {
		goto cG
	}
aK:
	j6 = Fn4321(m, C, e)
	a = m.M
	fN = j6
cH:
	fO = 0
	if fO <= fN {
		goto cI
	}
	n = d
	j = C
	o = c
	p = g
	k = fO
	q = l
	u = bF
	r = f
	s = e
	t = 0
	goto a
cF:
	bH = m.Env.PyDict_Copy(m, Q)
	a = m.M
	if bH == 0 {
		n = d
		j = bG
		o = c
		p = g
		k = Q
		q = l
		u = bF
		r = f
		s = e
		t = 0
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		C = bH
		goto N
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		C = bH
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = bH
	goto N
cG:
	j7 = Fn4322(m, C, e)
	a = m.M
	fN = j7
	goto cH
cI:
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j9 = m.G23
	if j8 != j9 {
		bI = -2147483646
		ac = f
		aW = 0
		bJ = b + 116
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fP {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fP + 1
cJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fQ + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	cz = 3
	cA = b + 112
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		bI = cz
		ac = ar
		aW = aq
		bJ = cA
		goto O
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	if fS != 0 {
		bI = cz
		ac = ar
		aW = aq
		bJ = cA
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bI = cz
	ac = ar
	aW = aq
	bJ = cA
O:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = Fn4081(m, ac, bJ, bI, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn4038(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	fV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fV {
		goto aM
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fW
	if fW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cB
	if aX == cB {
		hC = cB
		goto aA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if !(fX <= 1073741823) {
		ay = c
		a6 = b + 136
		az = l
		aA = f
		aB = 0
		goto g
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	fZ = b + 136
	cC = 0
	if fY == cC {
		hp = aX
		hq = c
		hr = fZ
		hs = l
		ht = f
		hu = cC
		goto aE
	}
	ay = c
	a6 = fZ
	az = l
	aA = f
	aB = cC
	goto g
cw:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto cL
	}
	kc = m.G18
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.G5
	kf = m.Env.PyErr_GivenExceptionMatches(m, f3, kd)
	a = m.M
	if kf == 0 {
		hB = ke
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	kg = m.G5
	f4 = Fn4080(m, cD)
	a = m.M
	if f4 == 0 {
		hB = kg
		goto aB
	}
	L = f4
	goto aF
cx:
	bK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	cE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f5 + 1
cM:
	f6 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f6 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f6 + 1
cN:
	f7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	aZ = cE
	f9 = bK
	ga = b + 112
	gb = 2
	goto cy
cz:
	kl = m.G5
	gi = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < gi {
		goto aO
	}
	km = m.G5
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = gj
	if gj != 0 {
		goto aO
	}
	kn = m.G5
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
aO:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gk
	ko = m.G5
	if h != ko {
		goto cO
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[28])))
	N = Fn4060(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	kr = m.G5
	a0 = 1424
	if N == 0 {
		D = kr
		E = gk
		F = a0
		goto b
	}
	ks = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[29])))
	gl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gl {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gl + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	cF = 0
	R = m.Env.PyObject_VectorcallMethod(m, ku, b+112, int32(-2147483646), cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	gm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gm {
		goto aP
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gn
	if gn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aP:
	kv = m.G5
	if R == 0 {
		D = kv
		E = cF
		F = a0
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kw = m.G14
	if gp == kw {
		goto aQ
	}
	kx = m.G5
	if R == kx {
		goto aQ
	}
	gq = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq + 21140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ky
	kz = m.G15
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, gq+20768, b+32)
	a = m.M
	kC = m.G5
	D = kC
	E = cF
	F = a0
	goto b
cO:
	gF = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[19])))
	cI = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[25])))
	kI = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kH, cI, kI)
	a = m.M
	if a2 == 0 {
		goto cQ
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a2
	S = a2
cS:
	gJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+52))
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)+56))
	if gL == 0 {
		goto aR
	}
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	if gM == 0 {
		goto aR
	}
	kM = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, S, h)
	a = m.M
	T = kM
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	gN = 1426
	if T != 0 {
		goto cT
	}
	D = h
	E = 0
	F = gN
	goto b
aQ:
	kD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kE = m.G23
	if kD == kE {
		goto cU
	}
	a1 = N
	cH = 0
	gv = b + 116
	gw = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	at = Fn4081(m, a1, gv, gw, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	Fn4038(m, cH)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gx {
		goto aT
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gy
	if gy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gA {
		goto aU
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gB
	if gB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aU:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gC
	kF = m.G5
	if at == gC {
		D = kF
		E = gz
		F = a0
		goto b
	}
	bO = 0
	Fn4110(m, at, bO, bO, bO)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gD {
		goto aV
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gE
	if gE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	kG = m.G5
	D = kG
	E = bO
	F = a0
	goto b
cU:
	bN = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gr {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gr + 1
cW:
	gs = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gs {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gs + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	gt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gt {
		goto aW
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gu
	if gu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aW:
	a1 = bN
	cH = cG
	gv = b + 112
	gw = 2
	goto cV
cQ:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto aX
	}
	kJ = m.G18
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_GivenExceptionMatches(m, gH, kK)
	a = m.M
	if kL != 0 {
		goto cY
	}
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gI
	D = h
	E = gI
	F = 1426
	goto b
aX:
	cJ = Fn4080(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	if cJ != 0 {
		S = cJ
		goto cS
	}
	D = h
	E = 0
	F = 1426
	goto b
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
aR:
	if gK == 0 {
		goto cZ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	if kN != 0 {
		kO = Fn4308(m, S, h)
		a = m.M
		T = kO
		goto aS
	}
cZ:
	kP = Fn4309(m, S, h)
	a = m.M
	T = kP
	goto aS
cT:
	gO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gO {
		goto aY
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gP
	if gP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aY:
	cK = 0
	i = Fn4259(m, T, 1, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	if i == cK {
		D = h
		E = cK
		F = gN
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gQ {
		goto aZ
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gR
	if gR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aZ:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	gS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[19])))
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[25])))
	kR = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cM, kR)
	a = m.M
	if a3 == cL {
		goto c0
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gT {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gT + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	U = a3
c2:
	gW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(gW)+56))
	if gY == 0 {
		goto a0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	if gZ == 0 {
		goto a0
	}
	kV = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, U, h)
	a = m.M
	V = kV
a1:
	cP = 1427
	if V != 0 {
		goto c3
	}
	g0 = 0
	a7 = g0
	a8 = g0
	a9 = cP
	goto f
c0:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto a2
	}
	kS = m.G18
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_GivenExceptionMatches(m, gU, kT)
	a = m.M
	if kU != 0 {
		goto c4
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
	a7 = cN
	a8 = cN
	a9 = 1427
	goto f
a2:
	cO = Fn4080(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cO
	if cO != 0 {
		U = cO
		goto c2
	}
	gV = 0
	a7 = gV
	a8 = gV
	a9 = 1427
	goto f
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
a0:
	if gX == 0 {
		goto c5
	}
	kW = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	if kW != 0 {
		kX = Fn4308(m, U, h)
		a = m.M
		V = kX
		goto a1
	}
c5:
	kY = Fn4309(m, U, h)
	a = m.M
	V = kY
	goto a1
c3:
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g1 {
		goto a3
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g2
	if g2 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	cQ = 0
	au = Fn4259(m, V, 2, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	if au == cQ {
		a7 = V
		a8 = cQ
		a9 = cP
		goto f
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g3 {
		goto a4
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g4
	if g4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	kZ = m.G11
	av = Fn4081(m, kZ, b+116, -2147483647, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	g5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g5 {
		goto a5
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g6
	if g6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g7
	if av == g7 {
		goto aC
	}
	ad = m.Env.PyNumber_Or(m, av, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	if ad == 0 {
		goto aC
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g8 {
		goto a6
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g9
	if g9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a6:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	ha = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ha {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ha + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	a4 = m.Env.PyDict_Copy(m, ad)
	a = m.M
	if a4 == 0 {
		hy = cR
		goto aD
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k1 = m.G23
	if k0 == k1 {
		goto c7
	}
	bQ = b + 116
	W = 0
	ae = i
	bR = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a5 = m.Env.PyObject_VectorcallDict(m, ae, bQ, bR, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	if W == 0 {
		goto Q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hf {
		goto Q
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hg
	if hg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a8:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cU
	if a5 == cU {
		hy = cU
		goto aD
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hl <= 1073741823 {
		goto c8
	}
	ay = h
	a6 = b + 140
	az = 0
	aA = i
	aB = ad
	goto g
c7:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hb {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hb + 1
c9:
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hc + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	cS = 3
	cT = b + 112
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hd {
		bQ = cT
		W = aw
		ae = ax
		bR = cS
		goto P
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = he
	if he != 0 {
		bQ = cT
		W = aw
		ae = ax
		bR = cS
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bQ = cT
	W = aw
	ae = ax
	bR = cS
	goto P
c8:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hm
	hn = b + 140
	ho = 0
	if hm != 0 {
		ay = h
		a6 = hn
		az = ho
		aA = i
		aB = ad
		goto g
	}
	hp = a5
	hq = h
	hr = hn
	hs = ho
	ht = i
	hu = ad
	goto aE
cv:
	cW = m.G1
	Fn4056(m, cW+46340, 1414, cW+2134)
	a = m.M
	Fn4057(m, P, b+132, b+140, b+136)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[31])))
	hE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hE {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hE + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	Y = m.Env.PyObject_VectorcallMethod(m, k7, b+112, int32(-2147483646), int32(0))
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto a9
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	bS = 1416
	if Y == 0 {
		Fn4058(m, P, A, z, B)
		a = m.M
		aD = X
		aE = c
		aF = 0
		aG = bS
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k8 = m.G14
	if hH == k8 {
		goto dc
	}
	k9 = m.G5
	if Y != k9 {
		hI = m.G1
		la = *(*int32)(unsafe.Add(a, uint32(hH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = hI + 21140
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = la
		lb = m.G15
		lc = *(*int32)(unsafe.Add(a, uint32(lb)))
		ld = m.Env.PyErr_Format(m, lc, hI+20768, b+48)
		a = m.M
		Fn4058(m, P, A, z, B)
		a = m.M
		aD = X
		aE = c
		aF = Y
		aG = bS
		goto e
	}
dc:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	le = m.G26
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	ba = Fn4081(m, lf, b+116, -2147483647, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hK {
		goto ba
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hL
	if hL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	if ba == 0 {
		Fn4058(m, P, A, z, B)
		a = m.M
		aD = X
		aE = c
		aF = 0
		aG = bS
		goto e
	}
	cX = 0
	lg = m.G5
	Fn4110(m, ba, cX, cX, lg)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hM {
		goto bb
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hN
	if hN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bb:
	Fn4058(m, P, A, z, B)
	a = m.M
	aD = X
	aE = c
	aF = cX
	aG = bS
	goto e
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oW, b, gF, oX, oY, oZ, o0, o1, o2, o3, gG, gH, o4, W, o5, o6 int32
	var o7, o8, o9, pa, gI, gJ, gK, pb, pc, gL, pd, pe, gM, pf, fa, pg int32
	var cY, gN, gO, ph, pi, pj, gP, ay, pk, pl, fb, fc, gQ, gR, gS, gT int32
	var gU, cZ, bO, gV, pm, pn, gW, aV, gX, gY, gZ, g0, po, g1, pp, g2 int32
	var pq, pr, ap, N, g3, g4, a2, X, ps, g5, pt, g6, fd, fe, pu, pv int32
	var g7, pw, px, py, pz, g8, aW, g9, ha, hb, hc, pA, hd, pB, he, pC int32
	var pD, aj, Q, hf, hg, hh, ff, pE, pF, d7, hi, fg, hj, hk, hl, hm int32
	var Y, hn, n, d8, d9, S, ho, pG, pH, hp, pI, pJ, hq, pK, pL, pM int32
	var pN, pO, hr, pP, pQ, pR, hs, pS, ht, pT, pU, az, fh, pV, hu, pW int32
	var hv, fi, pX, pY, hw, fj, hx, pZ, p0, p1, p2, hy, hz, c, hA, hB int32
	var p3, hC, p4, hD, p5, p6, ak, al, p7, hE, p8, hF, p9, qa, fk, hG int32
	var hH, qb, hI, hJ, hK, hL, T, e, hM, hN, hO, qc, qd, hP, qe, qf int32
	var qg, aA, aq, qh, hQ, qi, hR, qj, qk, ab, hS, hT, hU, ql, hV, qm int32
	var hW, qn, qo, hX, hY, hZ, qp, fl, h0, aX, h1, h2, qq, h3, qr, h4 int32
	var qs, qt, ac, h5, h6, qu, h7, qv, h8, qw, qx, h9, ia, ib, qy, fm int32
	var ic, aY, id, ie, qz, ig, qA, ih, qB, qC, ad, ii, ij, qD, ik, qE int32
	var il, qF, qG, im, in, io, qH, fn, ip, d, iq, ir, qI, is, qJ, it int32
	var qK, qL, ar, iu, aB, qM, iv, qN, iw, fo, qO, qP, fp, ix, qQ, qR int32
	var qS, qT, iy, iz, f, iA, iB, qU, iC, qV, iD, qW, qX, iE, qY, qZ int32
	var q0, Z, q1, a3, iF, q2, q3, iG, iH, iI, q4, ea, am, q5, iJ, q6 int32
	var fq, q7, fr, eb, ec, ed, iK, u, ee, c0, iL, ae, a4, af, q8, q9 int32
	var iM, ra, fs, iN, ft, iO, iP, fu, fv, iQ, iR, rb, rc, rd, re, iS int32
	var rf, iT, rg, rh, O, iU, iV, ri, rj, iW, iX, ef, iY, rk, iZ, fw int32
	var i0, i1, c1, rl, rm, rn, ro, rp, fx, i2, rq, i3, i4, rr, rs, rt int32
	var ru, eg, i5, fy, i6, i7, i8, fz, c2, c3, i9, ja, fA, rv, ag, jb int32
	var jc, rw, fB, a5, c4, jd, rx, ry, rz, bP, je, jf, jg, jh, ji, P int32
	var U, jj, jk, jl, jm, rA, a6, rB, rC, fC, rD, rE, rF, fD, fE, rG int32
	var rH, rI, jn, rJ, rK, aC, rL, rM, rN, rO, rP, fF, jo, jp, jq, rQ int32
	var jr, js, eh, jt, ju, rR, rS, jv, jw, jx, jy, rT, bQ, rU, jz, rV int32
	var jA, rW, jB, jC, j, k, i, jD, rX, fG, rY, c5, jE, jF, rZ, r0 int32
	var r1, jG, aD, r2, r3, c6, c7, jH, jI, fH, fI, jJ, jK, a7, aZ, ei int32
	var ej, jL, g, jM, jN, jO, jP, c8, r4, r5, jQ, r6, jR, r7, r8, an int32
	var r9, sa, sb, sc, jS, jT, jU, jV, jW, sd, jX, se, jY, sf, sg, fJ int32
	var jZ, fK, sh, j0, si, sj, j1, j2, ek, j3, sk, j4, el, j5, j6, c9 int32
	var sl, sm, sn, so, fL, j7, j8, j9, sp, sq, sr, em, ka, en, kb, ah int32
	var ss, fM, bR, fN, kc, st, su, bS, kd, ke, o, l, fO, kf, sv, sw int32
	var kg, kh, ki, sx, fP, sy, as, sz, sA, sB, sC, kj, kk, eo, kl, km int32
	var kn, fQ, ko, kp, kq, kr, fR, sD, ks, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, ep, aE, kt, sP, sQ, sR, ku, kv, eq, da, kw, kx int32
	var ky, kz, p, at, kA, kB, sS, sT, sU, kC, kD, sV, sW, sX, kE, kF int32
	var sY, sZ, s0, fS, kG, s1, s2, s3, au, kH, kI, fT, kJ, kK, kL, fU int32
	var s4, kM, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, er, av, fV int32
	var tg, kN, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, es, aF, ts int32
	var tt, kO, tu, tv, kP, kQ, kR, kS, kT, et, kU, kV, kW, kX, q, r int32
	var s, R, t, kY, kZ, tw, tx, h, k0, k1, ty, k2, tz, fW, tA, db int32
	var k3, k4, tB, tC, tD, k5, k6, k7, tE, tF, aw, k8, k9, tG, tH, tI int32
	var tJ, tK, la, lb, tL, lc, ld, le, lf, lg, lh, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, bT, tV, tW, tX, li, lj, lk, ll, lm, v, tY, tZ int32
	var t0, t1, ln, t2, lo, fX, t3, lp, t4, t5, t6, t7, t8, t9, ua, ub int32
	var uc, ud, ue, eu, uf, lq, ax, fY, ug, lr, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, ev, us, aG, ut, uu, ls, lt, uv, uw, ux, lu int32
	var lv, lw, lx, ew, ly, lz, lA, lB, lC, a8, lD, uy, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, aH, uz, uA, fZ, f0, lM, lN, lO, lP, a9, lQ, bU int32
	var lR, lS, uB, ba, lT, a0, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7 int32
	var l8, uC, uD, ex, l9, ma, mb, mc, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, ao, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, uE, md, uF, me, uG, uH, mf, mg, mh, mi, mj, dc int32
	var mk, ml, mm, mn, mo, mp, uI, mq, mr, uJ, uK, uL, gf, gg, gh, dd int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, de, bV, bW int32
	var gi, bX, bY, bZ, b0, b1, ms, df, mt, mu, mv, uM, uN, mw, mx, uO int32
	var uP, uQ, uR, my, b2, eL, eM, eN, mz, mA, mB, mC, mD, mE, mF, eO int32
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, gj, gk, gl, gm, gn int32
	var dg, dh, di, aa, gp, eP, eQ, eR, uS, uT, uU, mR, mS, mT, V, gq int32
	var gr, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int32
	var dj, b3, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, of, og, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, oh, oi, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, gE, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, oj, ok, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ol, om, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a1, on, oo, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var op, oq, bM, bN, ai, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, or, e9, os, ot, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, oV int32
	_, _, _, _, _, _, _ = ro, rt, so, sr, tQ, uL, uQ
	oW = m.G0
	b = oW - 160
	m.G0 = b
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
bS:
	oX = m.G5
	if l2 == oX {
		goto bT
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[32])))
	if oZ == 0 {
		goto A
	}
	o0 = m.G9
	if l1 == o0 {
		goto ai
	}
	o1 = m.G10
	if l1 == o1 {
		goto ai
	}
	o2 = m.G5
	if l1 != o2 {
		goto bU
	}
ai:
	o3 = m.G9
	ho = base.B2i32(l1 == o3)
bV:
	if ho == 0 {
		goto bW
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[33])))
	hp = 0
	pI = m.G37
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	Fn5457(m, pJ, pH, hp)
	a = m.M
	hq = hp
bX:
	bM = hq
	bN = 35
c:
	ai = 0
	w = l1
	x = b
	y = bM
	z = ai
	A = ai
	B = ai
	C = ai
	D = ai
	E = ai
	F = ai
	G = ai
	H = ai
	I = ai
	J = ai
	K = ai
	L = bN
a:
	or = m.G1
	Fn5423(m, or+76418, L, or+1681)
	a = m.M
	e9 = w
	os = x
	ot = 0
	dU = y
	dV = z
	dW = A
	dX = B
	dY = C
	dZ = D
	d0 = E
	d1 = F
	d2 = G
	d3 = H
	d4 = I
	d5 = J
	d6 = K
bY:
	if d6 == 0 {
		goto B
	}
	ou = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ou {
		goto B
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ov
	if ov != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
B:
	if d5 == 0 {
		goto C
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ow {
		goto C
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ox
	if ox != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
C:
	if d4 == 0 {
		goto D
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < oy {
		goto D
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = oz
	if oz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d3 == 0 {
		goto E
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < oA {
		goto E
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = oB
	if oB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
E:
	if d2 == 0 {
		goto F
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oC {
		goto F
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oD
	if oD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
F:
	if d1 == 0 {
		goto G
	}
	oE = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oE {
		goto G
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oF
	if oF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
G:
	if d0 == 0 {
		goto H
	}
	oG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oG {
		goto H
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oH
	if oH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
H:
	if dZ == 0 {
		goto I
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oI {
		goto I
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oJ
	if oJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
I:
	if dY == 0 {
		goto J
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oK {
		goto J
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oL
	if oL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
J:
	if dX == 0 {
		goto K
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oM {
		goto K
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oN
	if oN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
K:
	if dW == 0 {
		goto L
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oO {
		goto L
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oP
	if oP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
L:
	if dV == 0 {
		goto M
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oQ {
		goto M
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oR
	if oR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
M:
	if dU == 0 {
		goto N
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oS {
		goto N
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = oT
	if oT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
N:
	oU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < oU {
		goto aj
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = oV
	if oV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
aj:
	m.G0 = os + 160
	return ot
ak:
	op = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < op {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oq
	if oq != 0 {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	w = eS
	x = eT
	y = eV
	z = eW
	A = eX
	B = eY
	C = eZ
	D = e0
	E = e1
	F = e2
	G = e3
	H = e4
	I = e5
	J = e6
	K = e7
	L = e8
	goto a
h:
	if a1 == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if cJ == 0 {
		w = cH
		x = cI
		y = cK
		z = cL
		A = cM
		B = cN
		C = cO
		D = cP
		E = cQ
		F = cR
		G = cS
		H = cT
		I = cU
		J = cV
		K = cW
		L = cX
		goto a
	}
	eS = cH
	eT = cI
	eU = cJ
	eV = cK
	eW = cL
	eX = cM
	eY = cN
	eZ = cO
	e0 = cP
	e1 = cQ
	e2 = cR
	e3 = cS
	e4 = cT
	e5 = cU
	e6 = cV
	e7 = cW
	e8 = cX
	goto ak
o:
	ol = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ol {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = om
	if om != 0 {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	cH = co
	cI = cp
	cJ = cq
	cK = cr
	cL = cs
	cM = ct
	cN = cu
	cO = cv
	cP = cw
	cQ = cx
	cR = cy
	cS = cz
	cT = cA
	cU = cB
	cV = cC
	cW = cD
	cX = cE
	a1 = cG
	goto h
d:
	if bK == 0 {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bH
		cW = bI
		cX = bJ
		a1 = bL
		goto h
	}
	co = bt
	cp = bu
	cq = bv
	cr = bw
	cs = bx
	ct = by
	cu = bz
	cv = bA
	cw = bB
	cx = bC
	cy = bD
	cz = bE
	cA = bF
	cB = bG
	cC = bH
	cD = bI
	cE = bJ
	cF = bK
	cG = bL
	goto o
p:
	oj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oj {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ok
	if ok != 0 {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bt = b4
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	bB = cd
	bC = ce
	bD = cf
	bE = cg
	bF = ch
	bG = ci
	bH = cj
	bI = ck
	bJ = cl
	bK = cm
	bL = cn
	goto d
q:
	gE = 0
	if dC == gE {
		bt = dB
		bu = dD
		bv = gE
		bw = dE
		bx = dF
		by = dG
		bz = dH
		bA = dI
		bB = dJ
		bC = dK
		bD = dL
		bE = dM
		bF = dN
		bG = dO
		bH = dP
		bI = dQ
		bJ = dR
		bK = dS
		bL = dT
		goto d
	}
	b4 = dB
	b5 = dC
	b6 = dD
	b7 = gE
	b8 = dE
	b9 = dF
	ca = dG
	cb = dH
	cc = dI
	cd = dJ
	ce = dK
	cf = dL
	cg = dM
	ch = dN
	ci = dO
	cj = dP
	ck = dQ
	cl = dR
	cm = dS
	cn = dT
	goto p
i:
	oh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oh {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oi
	if oi != 0 {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	dB = l1
	dC = bb
	dD = b
	dE = bd
	dF = be
	dG = bf
	dH = bg
	dI = bh
	dJ = bi
	dK = bj
	dL = bk
	dM = bl
	dN = bm
	dO = bn
	dP = bo
	dQ = bp
	dR = bq
	dS = br
	dT = bs
	goto q
r:
	of = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < of {
		goto al
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = og
	if og != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
al:
	if dk == 0 {
		dB = l1
		dC = dj
		dD = b
		dE = dl
		dF = dm
		dG = dn
		dH = do
		dI = dp
		dJ = dq
		dK = dr
		dL = ds
		dM = dt
		dN = du
		dO = dv
		dP = dw
		dQ = dx
		dR = dy
		dS = dz
		dT = dA
		goto q
	}
	bb = dj
	bc = dk
	bd = dl
	be = dm
	bf = dn
	bg = do
	bh = dp
	bi = dq
	bj = dr
	bk = ds
	bl = dt
	bm = du
	bn = dv
	bo = dw
	bp = dx
	bq = dy
	br = dz
	bs = dA
	goto i
am:
	oe = 0
	dj = nX
	b3 = nY
	dk = nZ
	dl = n0
	dm = n1
	dn = n2
	do = n3
	dp = n4
	dq = n5
	dr = n6
	ds = n7
	dt = n8
	du = n9
	dv = oa
	dw = ob
	dx = oc
	dy = od
	dz = oe
	dA = oe
	goto r
an:
	nX = 0
	nY = nH
	nZ = nI
	n0 = nJ
	n1 = nK
	n2 = nL
	n3 = nM
	n4 = nN
	n5 = nO
	n6 = nP
	n7 = nQ
	n8 = nR
	n9 = nS
	oa = nT
	ob = nU
	oc = nV
	od = nW
	goto am
ao:
	nG = 0
	nH = ns
	nI = nG
	nJ = nG
	nK = nt
	nL = nu
	nM = nv
	nN = nw
	nO = nx
	nP = ny
	nQ = nz
	nR = nA
	nS = nB
	nT = nC
	nU = nD
	nV = nE
	nW = nF
	goto an
ap:
	ns = nf
	nt = 0
	nu = ng
	nv = nh
	nw = ni
	nx = nj
	ny = nk
	nz = nl
	nA = nm
	nB = nn
	nC = no
	nD = np
	nE = nq
	nF = nr
	goto ao
P:
	gD = 0
	nf = gt
	ng = gD
	nh = gD
	ni = gD
	nj = gu
	nk = gv
	nl = gw
	nm = gx
	nn = gy
	no = gz
	np = gA
	nq = gB
	nr = gC
	goto ap
aq:
	gs = 0
	gt = m8
	gu = gs
	gv = gs
	gw = gs
	gx = m9
	gy = na
	gz = nb
	gA = nc
	gB = nd
	gC = ne
	goto P
ar:
	m8 = m2
	m9 = 0
	na = m3
	nb = m4
	nc = m5
	nd = m6
	ne = m7
	goto aq
as:
	m2 = mX
	m3 = 0
	m4 = mY
	m5 = mZ
	m6 = m0
	m7 = m1
	goto ar
at:
	mX = az
	mY = 0
	mZ = mU
	m0 = mV
	m1 = mW
	goto as
Q:
	mU = gq
	mV = 0
	mW = gr
	goto at
au:
	V = 0
	bb = V
	bc = mR
	bd = V
	be = V
	bf = V
	bg = V
	bh = V
	bi = V
	bj = V
	bk = V
	bl = V
	bm = V
	bn = V
	bo = mS
	bp = c
	bq = mT
	br = V
	bs = V
	goto i
s:
	uS = m.G1
	uT = m.G19
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+41256)
	a = m.M
	mR = eP
	mS = eQ
	mT = eR
	goto au
R:
	mX = gp
	mY = hS
	mZ = e
	m0 = c
	m1 = 39
	goto as
j:
	aa = 0
	bb = aa
	bc = dg
	bd = aa
	be = aa
	bf = aa
	bg = aa
	bh = aa
	bi = aa
	bj = aa
	bk = aa
	bl = aa
	bm = aa
	bn = aa
	bo = e
	bp = c
	bq = dh
	br = aa
	bs = di
	goto i
S:
	dg = gn
	dh = 39
	di = 0
	goto j
T:
	dg = gl
	dh = 39
	di = gm
	goto j
U:
	m8 = ar
	m9 = gj
	na = 0
	nb = d
	nc = e
	nd = c
	ne = gk
	goto aq
av:
	nH = mG
	nI = mH
	nJ = 0
	nK = mI
	nL = mJ
	nM = mK
	nN = mL
	nO = mM
	nP = mN
	nQ = mO
	nR = mP
	nS = f
	nT = d
	nU = e
	nV = c
	nW = mQ
	goto an
aw:
	eO = 0
	mG = mz
	mH = mA
	mI = eO
	mJ = eO
	mK = eO
	mL = eO
	mM = mB
	mN = mC
	mO = mD
	mP = mE
	mQ = mF
	goto av
t:
	mz = u
	mA = O
	mB = eL
	mC = af
	mD = ae
	mE = eM
	mF = eN
	goto aw
ax:
	mu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mu {
		goto ay
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mv
	if mv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	uM = m.G5
	uN = Fn5550(m)
	a = m.M
	if uN != 0 {
		my = uM
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mt
	mw = m.G1
	if a5 != 0 {
		goto b0
	}
	mx = 20997
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mw + mx
	uO = m.G26
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, mw+42843, b+96)
	a = m.M
	uR = m.G5
	my = uR
bZ:
	b2 = 0
	nX = a5
	nY = u
	nZ = b2
	n0 = b2
	n1 = b2
	n2 = b2
	n3 = b2
	n4 = b2
	n5 = 0
	n6 = af
	n7 = ae
	n8 = my
	n9 = f
	oa = d
	ob = e
	oc = c
	od = fA
	goto am
az:
	df = 0
	w = l1
	x = b
	y = ms
	z = df
	A = df
	B = df
	C = df
	D = df
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = 48
	goto a
aA:
	ms = 0
	goto az
e:
	w = l1
	x = b
	y = bX
	z = bY
	A = bZ
	B = b0
	C = 0
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = b1
	goto a
f:
	gi = 0
	bX = bV
	bY = gi
	bZ = gi
	b0 = gi
	b1 = bW
	goto e
V:
	de = 0
	if ey == de {
		cH = l1
		cI = b
		cJ = de
		cK = ez
		cL = eA
		cM = eB
		cN = eC
		cO = eD
		cP = eE
		cQ = eF
		cR = eG
		cS = eH
		cT = f
		cU = d
		cV = eI
		cW = c
		cX = eJ
		a1 = eK
		goto h
	}
	dj = de
	b3 = ey
	dk = de
	dl = ez
	dm = eA
	dn = eB
	do = eC
	dp = eD
	dq = eE
	dr = eF
	ds = eG
	dt = eH
	du = f
	dv = d
	dw = eI
	dx = c
	dy = eJ
	dz = de
	dA = eK
	goto r
W:
	dd = 0
	ey = gf
	ez = dd
	eA = dd
	eB = dd
	eC = dd
	eD = dd
	eE = g
	eF = j
	eG = k
	eH = i
	eI = e
	eJ = gg
	eK = gh
	goto V
aB:
	mm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mm {
		goto aC
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mn
	if mn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	mo = 52
	mp = 0
	uI = Fn5550(m)
	a = m.M
	if uI != 0 {
		gf = bR
		gg = mo
		gh = mp
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ml
	mq = m.G1
	if bR != 0 {
		goto b2
	}
	mr = 20997
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mq + mr
	uJ = m.G26
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, mq+42843, b+48)
	a = m.M
	gf = bR
	gg = mo
	gh = mp
	goto W
aD:
	bX = fP
	bY = 0
	bZ = l
	b0 = o
	b1 = mk
	goto e
k:
	nf = at
	ng = l
	nh = p
	ni = dc
	nj = g
	nk = j
	nl = k
	nm = i
	nn = f
	no = d
	np = e
	nq = c
	nr = 55
	goto ap
b:
	uE = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[34])))
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if me == 0 {
		goto b4
	}
	uG = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, l0, md, ao)
	a = m.M
	mf = uG
b5:
	if 0 <= mf {
		goto b6
	}
	w = ao
	x = b
	y = aI
	z = aJ
	A = aK
	B = aL
	C = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	K = aU
	L = 72
	goto a
X:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ao = f1
	aI = f2
	aJ = f3
	aK = f4
	aL = f5
	aM = f6
	aN = f7
	aO = f8
	aP = f9
	aQ = ga
	aR = gb
	aS = gc
	aT = gd
	aU = ge
	goto b
A:
	pR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[35])))
	pS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ht == 0 {
		goto b7
	}
	pT = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l2, hs)
	a = m.M
	az = pT
b8:
	fh = 0
	if az != 0 {
		goto b9
	}
	bM = fh
	bN = 37
	goto c
bW:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[32])))
	if pL == 0 {
		goto A
	}
	pM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pM == 0 {
		goto A
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[36])))
	hr = 0
	pP = m.G37
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	Fn5457(m, pQ, pO, hr)
	a = m.M
	bM = hr
	bN = 36
	goto c
bT:
	o4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o4 != 0 {
		goto ca
	}
	W = 0
	ao = l1
	aI = W
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	aO = W
	aP = W
	aQ = W
	aR = W
	aS = W
	aT = W
	aU = W
	goto b
bU:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gG <= gH {
		ho = gH
		goto bV
	}
	hq = gG
	goto bX
ca:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[32])))
	if o6 == 0 {
		goto cb
	}
	o7 = m.G9
	if l1 == o7 {
		goto aE
	}
	o8 = m.G10
	if l1 == o8 {
		goto aE
	}
	o9 = m.G5
	if l1 != o9 {
		goto cc
	}
aE:
	pa = m.G9
	gK = base.B2i32(l1 == pa)
cd:
	if gK != 0 {
		pb = m.G1
		pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[37])))
		gL = 0
		pd = m.G37
		pe = *(*int32)(unsafe.Add(a, uint32(pd)))
		Fn5457(m, pe, pc, gL)
		a = m.M
		bM = gL
		bN = 69
		goto c
	}
cb:
	gM = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[38])))
	fa = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[39])))
	pg = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, pf, fa, pg)
	a = m.M
	if cY == 0 {
		goto ce
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gN {
		ay = cY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gN + 1
	ay = cY
aF:
	pk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pl = m.G23
	if pk == pl {
		goto cf
	}
	gU = b + 116
	cZ = ay
	bO = 0
	gV = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	gW = 0
	aV = Fn5418(m, cZ, gU, gV, gW)
	a = m.M
	if bO == gW {
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto Y
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	gZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gZ {
		goto aG
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = g0
	if g0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aG:
	if aV == 0 {
		goto Z
	}
	po = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[41])))
	pp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if g2 == 0 {
		goto ch
	}
	pq = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aV, g1)
	a = m.M
	ap = pq
ci:
	if ap != 0 {
		goto cj
	}
	N = 0
	b4 = l1
	b5 = aV
	b6 = b
	b7 = N
	b8 = N
	b9 = N
	ca = N
	cb = N
	cc = N
	cd = N
	ce = N
	cf = N
	cg = N
	ch = N
	ci = N
	cj = N
	ck = N
	cl = 70
	cm = N
	cn = N
	goto p
cc:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cd
	}
	bM = gI
	bN = 69
	goto c
Z:
	bM = 0
	bN = 70
	goto c
ce:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto ck
	}
	ph = m.G18
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gO, pi)
	a = m.M
	if pj == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gP = Fn5426(m, fa)
	a = m.M
	if gP == 0 {
		goto Z
	}
	ay = gP
	goto aF
cf:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < gQ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = gQ + 1
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < gR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = gR + 1
cm:
	gS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gS {
		goto aH
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gT
	if gT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aH:
	gU = b + 112
	cZ = fb
	bO = fc
	gV = 2
	goto cg
ch:
	pr = m.Env.PyObject_GetAttr(m, aV, g1)
	a = m.M
	ap = pr
	goto ci
cj:
	g3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aI:
	a2 = m.Env.PyDict_Copy(m, l3)
	a = m.M
	if a2 == 0 {
		X = 0
		eS = l1
		eT = b
		eU = ap
		eV = X
		eW = X
		eX = X
		eY = X
		eZ = X
		e0 = X
		e1 = X
		e2 = X
		e3 = X
		e4 = X
		e5 = X
		e6 = X
		e7 = X
		e8 = 70
		goto ak
	}
	ps = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[42])))
	pt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pt)+64))
	if g6 == 0 {
		goto cn
	}
	fd = 70
	fe = 0
	pu = m.G1
	pv = m.Env.Py_EnterRecursiveCall(m, pu+10430)
	a = m.M
	if pv != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, ap, g5, a2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		aW = g7
		goto aJ
	}
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	px = m.G1
	py = m.G19
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+41256)
	a = m.M
	d8 = fe
	d9 = fd
aa:
	S = 0
	b4 = l1
	b5 = a2
	b6 = b
	b7 = ap
	b8 = S
	b9 = S
	ca = S
	cb = S
	cc = S
	cd = S
	ce = S
	cf = S
	cg = S
	ch = S
	ci = S
	cj = S
	ck = d8
	cl = d9
	cm = S
	cn = S
	goto p
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	hb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hb {
		goto aL
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hc
	if hc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aL:
	pA = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[43])))
	pB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	he = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if he == 0 {
		goto co
	}
	pC = m.T0[he].(func(*base.Module, int32, int32) int32)(m, aW, hd)
	a = m.M
	aj = pC
cp:
	if aj != 0 {
		goto cq
	}
	Q = 0
	co = l1
	cp = b
	cq = Q
	cr = Q
	cs = Q
	ct = Q
	cu = Q
	cv = Q
	cw = Q
	cx = Q
	cy = Q
	cz = Q
	cA = Q
	cB = Q
	cC = Q
	cD = Q
	cE = 70
	cF = aW
	cG = Q
	goto o
cn:
	g8 = m.Env.PyObject_Call(m, ap, g5, a2)
	a = m.M
	if g8 != 0 {
		aW = g8
		goto aJ
	}
	d8 = 0
	d9 = 70
	goto aa
co:
	pD = m.Env.PyObject_GetAttr(m, aW, hd)
	a = m.M
	aj = pD
	goto cp
cq:
	hf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh + 1
cr:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	d7 = m.Env.PyObject_VectorcallMethod(m, pF, b+112, int32(-2147483647), ff)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hi {
		goto ab
	}
	fg = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		hk = fg
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj
cs:
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if d7 == 0 {
		bM = ff
		bN = 70
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(hm <= 1073741823) {
		Y = 0
		ao = d7
		aI = Y
		aJ = Y
		aK = Y
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = Y
		aQ = Y
		aR = Y
		aS = Y
		aT = Y
		aU = Y
		goto b
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hn
	n = 0
	if hn != 0 {
		ao = d7
		aI = n
		aJ = n
		aK = n
		aL = n
		aM = n
		aN = n
		aO = n
		aP = n
		aQ = n
		aR = n
		aS = n
		aT = n
		aU = n
		goto b
	}
	f1 = d7
	f2 = n
	f3 = n
	f4 = n
	f5 = n
	f6 = n
	f7 = n
	f8 = n
	f9 = n
	ga = n
	gb = n
	gc = n
	gd = n
	ge = n
	goto X
b7:
	pU = m.Env.PyObject_GetAttr(m, l2, hs)
	a = m.M
	az = pU
	goto b8
b9:
	pV = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[45])))
	pW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(pW)+64))
	if hv == 0 {
		goto ct
	}
	fi = 37
	pX = m.G1
	pY = m.Env.Py_EnterRecursiveCall(m, pX+10430)
	a = m.M
	if pY == 0 {
		goto cu
	}
	hw = 0
	mU = hw
	mV = hw
	mW = fi
	goto at
aN:
	hA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[35])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto cv
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l2, hC)
	a = m.M
	ak = p5
cw:
	if ak != 0 {
		goto cx
	}
	al = 0
	w = l1
	x = b
	y = fh
	z = al
	A = al
	B = al
	C = al
	D = al
	E = al
	F = al
	G = al
	H = al
	I = al
	J = al
	K = c
	L = 38
	goto a
ct:
	hy = 0
	hz = m.Env.PyObject_Call(m, az, hu, hy)
	a = m.M
	if hz != 0 {
		c = hz
		goto aN
	}
	gq = hy
	gr = 37
	goto Q
cu:
	fj = 0
	hx = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, az, hu, fj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		c = hx
		goto aN
	}
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		gq = fj
		gr = fi
		goto Q
	}
	p0 = m.G1
	p1 = m.G19
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+41256)
	a = m.M
	gq = fj
	gr = fi
	goto Q
cv:
	p6 = m.Env.PyObject_GetAttr(m, l2, hC)
	a = m.M
	ak = p6
	goto cw
cx:
	p7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[46])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(p8)+64))
	if hF == 0 {
		goto cy
	}
	p9 = m.G1
	qa = m.Env.Py_EnterRecursiveCall(m, p9+10430)
	a = m.M
	if qa == 0 {
		goto cz
	}
	hK = 38
	hL = 0
cA:
	T = 0
	bb = T
	bc = ak
	bd = T
	be = T
	bf = T
	bg = T
	bh = T
	bi = T
	bj = T
	bk = T
	bl = T
	bm = T
	bn = T
	bo = T
	bp = c
	bq = hK
	br = T
	bs = hL
	goto i
aP:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	hO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qc = m.G11
	qd = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[47])))
	if hO == qc {
		goto cB
	}
	qe = m.G33
	if hO != qe {
		goto cC
	}
cB:
	qf = Fn5546(m, l2, hP)
	a = m.M
	aA = qf
cD:
	if aA != 0 {
		goto cE
	}
	aq = 0
	w = l1
	x = b
	y = fh
	z = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	G = aq
	H = aq
	I = aq
	J = e
	K = c
	L = 39
	goto a
cy:
	hI = 0
	hJ = m.Env.PyObject_Call(m, ak, hE, hI)
	a = m.M
	if hJ != 0 {
		e = hJ
		goto aP
	}
	hK = 38
	hL = hI
	goto cA
cz:
	fk = 0
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, ak, hE, fk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hG != 0 {
		e = hG
		goto aP
	}
	hH = 38
	qb = m.Env.PyErr_Occurred(m)
	a = m.M
	if qb != 0 {
		mR = ak
		mS = fk
		mT = hH
		goto au
	}
	eP = ak
	eQ = fk
	eR = hH
	goto s
cC:
	qg = m.Env.PyObject_GetItem(m, l2, hP)
	a = m.M
	aA = qg
	goto cD
cE:
	qh = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[41])))
	qi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if hR == 0 {
		goto cF
	}
	qj = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, aA, hQ)
	a = m.M
	ab = qj
cG:
	hS = 0
	if ab == hS {
		gp = aA
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hT {
		goto aR
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hU
	if hU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	ql = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[48])))
	qm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(qm)+64))
	if hW == 0 {
		goto cH
	}
	qn = m.G1
	qo = m.Env.Py_EnterRecursiveCall(m, qn+10430)
	a = m.M
	if qo != 0 {
		gn = ab
		goto S
	}
	hX = 0
	hY = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, ab, hV, hX)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		aX = hY
		goto aS
	}
	hZ = 39
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		eP = ab
		eQ = e
		eR = hZ
		goto s
	}
	dg = ab
	dh = hZ
	di = hX
	goto j
cF:
	qk = m.Env.PyObject_GetAttr(m, aA, hQ)
	a = m.M
	ab = qk
	goto cG
aS:
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		goto aT
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	qq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[41])))
	qr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if h4 == 0 {
		goto cI
	}
	qs = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, aX, h3)
	a = m.M
	ac = qs
cJ:
	if ac == 0 {
		gp = aX
		goto R
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto aU
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aU:
	qu = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[49])))
	qv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(qv)+64))
	if h8 == 0 {
		goto cK
	}
	qw = m.G1
	qx = m.Env.Py_EnterRecursiveCall(m, qw+10430)
	a = m.M
	if qx != 0 {
		gn = ac
		goto S
	}
	h9 = 0
	ia = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, ac, h7, h9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ia != 0 {
		aY = ia
		goto aV
	}
	ib = 39
	qy = m.Env.PyErr_Occurred(m)
	a = m.M
	if qy == 0 {
		eP = ac
		eQ = e
		eR = ib
		goto s
	}
	dg = ac
	dh = ib
	di = h9
	goto j
cH:
	fl = 0
	h0 = m.Env.PyObject_Call(m, ab, hV, fl)
	a = m.M
	if h0 == fl {
		gl = ab
		gm = fl
		goto T
	}
	aX = h0
	goto aS
cI:
	qt = m.Env.PyObject_GetAttr(m, aX, h3)
	a = m.M
	ac = qt
	goto cJ
aV:
	id = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < id {
		goto aW
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ie
	if ie != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	qz = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[41])))
	qA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(qA)+72))
	if ih == 0 {
		goto cL
	}
	qB = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, aY, ig)
	a = m.M
	ad = qB
cM:
	if ad == 0 {
		gp = aY
		goto R
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ii {
		goto aX
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ij
	if ij != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	qD = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[50])))
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qE)+64))
	if il == 0 {
		goto cN
	}
	qF = m.G1
	qG = m.Env.Py_EnterRecursiveCall(m, qF+10430)
	a = m.M
	if qG != 0 {
		gn = ad
		goto S
	}
	im = 0
	in = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, ad, ik, im)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if in != 0 {
		d = in
		goto aY
	}
	io = 39
	qH = m.Env.PyErr_Occurred(m)
	a = m.M
	if qH == 0 {
		eP = ad
		eQ = e
		eR = io
		goto s
	}
	dg = ad
	dh = io
	di = im
	goto j
cK:
	fm = 0
	ic = m.Env.PyObject_Call(m, ac, h7, fm)
	a = m.M
	if ic == fm {
		gl = ac
		gm = fm
		goto T
	}
	aY = ic
	goto aV
cL:
	qC = m.Env.PyObject_GetAttr(m, aY, ig)
	a = m.M
	ad = qC
	goto cM
aY:
	iq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iq {
		goto aZ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ir
	if ir != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	qI = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[35])))
	qJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if it == 0 {
		goto cO
	}
	qK = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l2, is)
	a = m.M
	ar = qK
cP:
	iu = 0
	if ar != 0 {
		goto cQ
	}
	aB = 0
	w = l1
	x = b
	y = iu
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = aB
	G = aB
	H = aB
	I = d
	J = e
	K = c
	L = 40
	goto a
cN:
	fn = 0
	ip = m.Env.PyObject_Call(m, ad, ik, fn)
	a = m.M
	if ip == fn {
		gl = ad
		gm = fn
		goto T
	}
	d = ip
	goto aY
cO:
	qL = m.Env.PyObject_GetAttr(m, l2, is)
	a = m.M
	ar = qL
	goto cP
cQ:
	qM = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[51])))
	qN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qN)+64))
	if iw == 0 {
		goto cR
	}
	fo = 40
	qO = m.G1
	qP = m.Env.Py_EnterRecursiveCall(m, qO+10430)
	a = m.M
	if qP == 0 {
		goto cS
	}
	m2 = ar
	m3 = 0
	m4 = d
	m5 = e
	m6 = c
	m7 = fo
	goto ar
a0:
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto a1
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	qU = m.G5
	iC = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 1073741823 < iC {
		goto cT
	}
	qV = m.G5
	*(*int32)(unsafe.Add(a, uint32(qV))) = iC + 1
cT:
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G11
	qX = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[52])))
	if iD == qW {
		goto cU
	}
	qY = m.G33
	if iD != qY {
		goto cV
	}
cU:
	qZ = Fn5546(m, l2, iE)
	a = m.M
	Z = qZ
cW:
	q1 = m.G5
	if Z != 0 {
		goto cX
	}
	a3 = 0
	w = l1
	x = b
	y = iu
	z = a3
	A = a3
	B = a3
	C = a3
	D = a3
	E = a3
	F = a3
	G = q1
	H = f
	I = d
	J = e
	K = c
	L = 43
	goto a
cR:
	iy = 0
	iz = m.Env.PyObject_Call(m, ar, iv, iy)
	a = m.M
	if iz != 0 {
		f = iz
		goto a0
	}
	gj = iy
	gk = 40
	goto U
cS:
	fp = 0
	ix = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, ar, iv, fp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ix != 0 {
		f = ix
		goto a0
	}
	qQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qQ != 0 {
		gj = fp
		gk = fo
		goto U
	}
	qR = m.G1
	qS = m.G19
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetString(m, qT, qR+41256)
	a = m.M
	gj = fp
	gk = fo
	goto U
cV:
	q0 = m.Env.PyObject_GetItem(m, l2, iE)
	a = m.M
	Z = q0
	goto cW
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q2 = m.G31
	if iF == q2 {
		goto cY
	}
	q3 = m.G32
	if iF != q3 {
		goto cZ
	}
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if iG <= 1073741823 {
		goto c0
	}
	u = Z
	ee = 0
	c0 = 0
ac:
	iL = 0
	ae = iL
	a4 = ee
	af = iL
c1:
	if c0 != 0 {
		goto c2
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q9 = m.G31
	iM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if q8 != q9 {
		goto c3
	}
	if iM <= a4 {
		goto u
	}
	ra = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ra+a4<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if iN < 1073741824 {
		iP = iN
		fu = fs
		goto a2
	}
	fv = fs
a3:
	O = fv
	iU = a4 + 1
c4:
	iV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ri = m.G32
	if iV == ri {
		goto c5
	}
	rj = m.G31
	if iV != rj {
		goto c6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iW != 2 {
		c1 = iW
		goto a4
	}
	iX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iY {
		iZ = iX
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iY + 1
	rk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iZ = rk
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if i0 <= 1073741823 {
		i7 = ef
		i8 = i0
		fz = fw
		goto a5
	}
	c2 = ef
	c3 = fw
a6:
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i9 {
		P = c2
		U = c3
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ja
	if ja == 0 {
		jg = c2
		jh = O
		ji = c3
		goto a7
	}
	P = c2
	U = c3
v:
	if ae == 0 {
		goto ad
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jj {
		goto ad
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jk
	if jk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if af == 0 {
		goto ae
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ae
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	rA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[53])))
	rB = m.G5
	if a6 != rB {
		goto c8
	}
	rC = m.G5
	if P != rC {
		goto w
	}
l:
	jt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jt {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = jt + 1
c9:
	ju = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	jv = 0
	jw = m.Env.PyObject_VectorcallMethod(m, rS, b+112, int32(-2147483646), jv)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jx {
		goto a8
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jy
	if jy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	rT = m.G5
	if jw != 0 {
		goto da
	}
	bQ = 0
	ey = u
	ez = bQ
	eA = bQ
	eB = bQ
	eC = bQ
	eD = bQ
	eE = bQ
	eF = U
	eG = P
	eH = rT
	eI = e
	eJ = 45
	eK = jv
	goto V
a9:
	if 1073741823 < fr {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	iK = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iK
	if iK != 0 {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	u = eb
	ee = ec
	c0 = ed
	goto ac
cZ:
	q4 = m.G5
	ea = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if ea != 0 {
		goto db
	}
	am = 0
	bb = am
	bc = Z
	bd = am
	be = am
	bf = am
	bg = am
	bh = am
	bi = am
	bj = am
	bk = am
	bl = q4
	bm = f
	bn = d
	bo = e
	bp = c
	bq = 43
	br = am
	bs = am
	goto i
c0:
	iH = iG + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iH
	iI = 0
	fr = iH
	eb = Z
	ec = iI
	ed = iI
	goto a9
db:
	q5 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(q5)+112))
	q6 = m.G5
	if iJ == 0 {
		fq = 0
		mz = ea
		mA = Z
		mB = fq
		mC = fq
		mD = fq
		mE = q6
		mF = 43
		goto aw
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	fr = q7
	eb = ea
	ec = -1
	ed = iJ
	goto a9
x:
	jD = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[38])))
	fG = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[56])))
	rY = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, rX, fG, rY)
	a = m.M
	if c5 == 0 {
		goto dc
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jE {
		aD = c5
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jE + 1
	aD = c5
ba:
	r2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	r3 = m.G23
	if r2 == r3 {
		goto dd
	}
	a7 = aD
	aZ = 0
	ei = -2147483647
	ej = b + 116
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	jL = 0
	g = Fn5418(m, a7, ej, ei, jL)
	a = m.M
	if aZ == jL {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jM {
		goto ag
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jN
	if jN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	jO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jO {
		goto bb
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jP
	if jP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	c8 = 0
	if g == c8 {
		ms = c8
		goto az
	}
	r4 = m.G5
	if g == r4 {
		goto bc
	}
	r5 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[57])))
	r6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if jR == 0 {
		goto de
	}
	r7 = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, g, jQ)
	a = m.M
	an = r7
df:
	if an != 0 {
		goto dg
	}
	bV = c8
	bW = 49
	goto f
u:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	rf = m.G5
	if 1073741823 < iS {
		j = af
		k = ae
		i = rf
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	rg = m.G5
	if iT != 0 {
		j = af
		k = ae
		i = rg
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	rh = m.G5
	j = af
	k = ae
	i = rh
	goto x
c2:
	iQ = m.T0[c0].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iQ != 0 {
		O = iQ
		iU = a4
		goto c4
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto u
	}
	rb = m.G27
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.G5
	re = Fn5458(m, iR, rc)
	a = m.M
	if re != 0 {
		goto dh
	}
	gt = u
	gu = 0
	gv = af
	gw = ae
	gx = rd
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 43
	goto P
a2:
	*(*int32)(unsafe.Add(a, uint32(fu))) = iP + 1
	fv = fu
	goto a3
c3:
	if iM <= a4 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+16+a4<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < iO {
		fv = ft
		goto a3
	}
	iP = iO
	fu = ft
	goto a2
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
a7:
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
	P = jg
	U = ji
	goto v
c6:
	fA = 43
	rv = m.G5
	ag = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ag != 0 {
		goto di
	}
	eL = 0
	eM = rv
	eN = fA
	goto t
a5:
	*(*int32)(unsafe.Add(a, uint32(fz))) = i8 + 1
	c2 = i7
	c3 = fz
	goto a6
dj:
	eg = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i5 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i5 + 1
dk:
	fy = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741824 <= i6 {
		c2 = eg
		c3 = fy
		goto a6
	}
	i7 = eg
	i8 = i6
	fz = fy
	goto a5
a4:
	if c1 < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rl = m.G1
	rm = m.G26
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+99663, b+64)
	a = m.M
	rp = m.G5
	eL = 0
	eM = rp
	eN = 43
	goto t
c5:
	i1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if i1 == 2 {
		goto dj
	}
	c1 = i1
	goto a4
dl:
	fx = 0
	i2 = 43
	rq = m.G5
	if c1 < fx {
		eL = fx
		eM = rq
		eN = i2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	i3 = m.G1
	if c1 == 1 {
		goto dm
	}
	i4 = 20997
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3 + i4
	rr = m.G26
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.Env.PyErr_Format(m, rs, i3+42843, b+80)
	a = m.M
	ru = m.G5
	eL = fx
	eM = ru
	eN = i2
	goto t
dm:
	i4 = 100125
	goto dn
di:
	jb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jb {
		goto bd
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jc
	if jc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	rw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	a5 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if a5 == 0 {
		mt = 0
		goto ax
	}
	c4 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if c4 == 0 {
		mt = 1
		goto ax
	}
	jd = 0
	rx = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	ry = Fn5547(m, rx, 2)
	a = m.M
	rz = m.G5
	if !(jd <= ry) {
		bP = 0
		dj = a5
		b3 = u
		dk = bP
		dl = bP
		dm = bP
		dn = bP
		do = bP
		dp = bP
		dq = jd
		dr = af
		ds = ae
		dt = rz
		du = f
		dv = d
		dw = e
		dx = c
		dy = fA
		dz = c4
		dA = ag
		goto r
	}
	je = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < je {
		P = a5
		U = c4
		goto v
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jf
	if jf != 0 {
		P = a5
		U = c4
		goto v
	}
	jg = a5
	jh = ag
	ji = c4
	goto a7
y:
	if eh == 0 {
		ae = P
		a4 = iU
		af = U
		goto c1
	}
	goto l
w:
	rK = m.G5
	aC = m.Env.PyObject_RichCompare(m, P, a6, int32(2))
	a = m.M
	if aC != 0 {
		goto do
	}
	jr = 0
	js = rK
dp:
	gt = u
	gu = jr
	gv = U
	gw = P
	gx = js
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 44
	goto P
c8:
	fC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	rD = m.G34
	if fC == rD {
		goto w
	}
	rE = m.G12
	if fC != rE {
		goto dq
	}
	if P == a6 {
		goto l
	}
	goto w
dq:
	rF = m.G13
	if fC != rF {
		goto w
	}
	if P == a6 {
		goto l
	}
	fD = 0
	fE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fE != rG {
		eh = fD
		goto y
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if rH != rI {
		eh = fD
		goto y
	}
	if fE == 1 {
		goto l
	}
	jn = 16
	rJ = m.Env.Memcmp(m, P+jn, a6+jn, fE)
	a = m.M
	if rJ == 0 {
		goto l
	}
	eh = fD
	goto y
do:
	rL = m.G9
	if aC == rL {
		goto be
	}
	rM = m.G10
	if aC == rM {
		goto be
	}
	rN = m.G5
	if aC != rN {
		goto dr
	}
be:
	rO = m.G9
	fF = base.B2i32(aC == rO)
ds:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bf
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bf:
	jq = 0
	rQ = m.G5
	if jq <= fF {
		eh = fF
		goto y
	}
	jr = jq
	js = rQ
	goto dp
dr:
	rP = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	fF = rP
	goto ds
da:
	rU = m.G5
	jz = *(*int32)(unsafe.Add(a, uint32(rU)))
	if 1073741823 < jz {
		goto bg
	}
	rV = m.G5
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = jA
	if jA != 0 {
		goto bg
	}
	rW = m.G5
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
bg:
	jB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jB {
		goto bh
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jC
	if jC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	j = U
	k = P
	i = jw
	goto x
dc:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF == 0 {
		goto dt
	}
	rZ = m.G18
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = m.Env.PyErr_GivenExceptionMatches(m, jF, r0)
	a = m.M
	if r1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	jG = Fn5426(m, fG)
	a = m.M
	if jG == 0 {
		goto aA
	}
	aD = jG
	goto ba
dd:
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jH {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jH + 1
du:
	jI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jI {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = jI + 1
dv:
	fH = 2
	fI = b + 112
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jJ {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jK
	if jK != 0 {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	a7 = c6
	aZ = c7
	ei = fH
	ej = fI
	goto af
g:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kY + 1
dw:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kZ
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, tx, b+112, int32(-2147483647), kZ)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k0 {
		goto bi
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k1
	if k1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	if h != 0 {
		goto dx
	}
	w = l1
	x = b
	y = 0
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 60
	goto a
bc:
	sh = m.G5
	if e == sh {
		goto dy
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	si = m.G32
	if j0 == si {
		goto dz
	}
	sj = m.G31
	if j0 != sj {
		goto dA
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j1 != 2 {
		c9 = j1
		goto bj
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < j3 {
		j4 = j2
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = j3 + 1
	sk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j4 = sk
dB:
	el = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < j5 {
		o = ek
		l = el
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = j5 + 1
	o = ek
	l = el
z:
	fO = 0
	kf = 53
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[58])))
	kg = m.Env.PySequence_Contains(m, o, sw)
	a = m.M
	if fO <= kg {
		goto dC
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = o
	b1 = kf
	goto e
de:
	r8 = m.Env.PyObject_GetAttr(m, g, jQ)
	a = m.M
	an = r8
	goto df
dg:
	r9 = m.G9
	if an == r9 {
		goto bk
	}
	sa = m.G10
	if an == sa {
		goto bk
	}
	sb = m.G5
	if an != sb {
		goto dD
	}
bk:
	sc = m.G9
	jU = base.B2i32(an == sc)
dE:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	if jU == 0 {
		goto bc
	}
	sd = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[59])))
	se = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if jY == 0 {
		goto dF
	}
	sf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, g, jX)
	a = m.M
	fJ = sf
dG:
	jZ = 0
	if fJ == jZ {
		goto dH
	}
	fK = 0
	q = fK
	r = fK
	s = fK
	R = fJ
	t = e
	goto g
dD:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if jS <= jT {
		jU = jT
		goto dE
	}
	gf = an
	gg = 49
	gh = jS
	goto W
dF:
	sg = m.Env.PyObject_GetAttr(m, g, jX)
	a = m.M
	fJ = sg
	goto dG
dH:
	bV = jZ
	bW = 50
	goto f
m:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at != 0 {
		goto dI
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = p
	b1 = 55
	goto e
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	if kp == 0 {
		goto dJ
	}
	p = o
	goto m
dy:
	kl = m.G5
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < km {
		fQ = kl
		goto dK
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = km + 1
	fQ = kn
dK:
	ko = 0
	q = 0
	r = ko
	s = ko
	R = fQ
	t = fQ
	goto g
dA:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto dL
	}
	bV = c8
	bW = 52
	goto f
dM:
	em = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ka {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ka + 1
dN:
	en = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < kb {
		o = em
		l = en
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = kb + 1
	o = em
	l = en
	goto z
bj:
	if c9 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sl = m.G1
	sm = m.G26
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+99663, b+16)
	a = m.M
	bV = c8
	bW = 52
	goto f
dz:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 2 {
		goto dM
	}
	c9 = j6
	goto bj
dO:
	fL = 0
	j7 = 52
	if c9 < fL {
		bV = fL
		bW = j7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	j8 = m.G1
	if c9 == 1 {
		goto dP
	}
	j9 = 20997
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j8 + j9
	sp = m.G26
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, j8+42843, b+32)
	a = m.M
	bV = fL
	bW = j7
	goto f
dP:
	j9 = 100125
	goto dQ
dL:
	ss = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ss)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if bR == 0 {
		ml = 0
		goto aB
	}
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if fN == 0 {
		ml = 1
		goto aB
	}
	kc = 0
	st = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	su = Fn5547(m, st, 2)
	a = m.M
	if !(kc <= su) {
		bS = 0
		dj = bS
		b3 = bR
		dk = ah
		dl = bS
		dm = bS
		dn = bS
		do = bS
		dp = kc
		dq = g
		dr = j
		ds = k
		dt = i
		du = f
		dv = d
		dw = e
		dx = c
		dy = 52
		dz = fN
		dA = bS
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bo
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	o = bR
	l = fN
	goto z
dC:
	if kg != 1 {
		p = o
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kh + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ki = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sx
	fP = 0
	sy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[61])))
	as = m.Env.PyObject_VectorcallMethod(m, sy, b+112, int32(-2147483646), fP)
	a = m.M
	Fn5398(m, o)
	a = m.M
	if as == fP {
		mk = kf
		goto aD
	}
	sz = m.G9
	if as == sz {
		goto bp
	}
	sA = m.G10
	if as == sA {
		goto bp
	}
	sB = m.G5
	if as != sB {
		goto dS
	}
bp:
	sC = m.G9
	kp = base.B2i32(as == sC)
	goto bm
dS:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if kj <= kk {
		kp = kk
		goto bm
	}
	eo = 0
	bt = l1
	bu = b
	bv = eo
	bw = eo
	bx = eo
	by = l
	bz = o
	bA = kj
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = e
	bI = c
	bJ = 53
	bK = as
	bL = eo
	goto d
dJ:
	fR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sD = m.G14
	if fR != sD {
		goto dT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ks {
		aE = o
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ks + 1
	aE = o
bq:
	kt = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sQ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	sR = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ku = 2
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	eq = Fn5548(m, b+148, 3, sR+ku, kv<<25>>31+int32(uint32(kv)>>(uint(ku)%32))&7)
	a = m.M
	if eq != 0 {
		goto dU
	}
	da = 0
	co = l1
	cp = b
	cq = da
	cr = da
	cs = da
	ct = l
	cu = o
	cv = da
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = d
	cC = e
	cD = c
	cE = 54
	cF = aE
	cG = da
	goto o
dT:
	sE = m.G12
	if fR != sE {
		goto dV
	}
	sF = m.G12
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+44))
	sH = m.T0[sG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ep = sH
br:
	if ep != 0 {
		aE = ep
		goto bq
	}
	mk = 54
	goto aD
dV:
	sI = m.G34
	if fR == sI {
		sJ = m.G34
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)+44))
		sL = m.T0[sK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ep = sL
		goto br
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[63])))
	sO = m.Env.PyObject_Format(m, o, sN)
	a = m.M
	ep = sO
	goto br
dU:
	kw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kw {
		goto bs
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kx
	if kx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bs:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		p = eq
		goto m
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		p = eq
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = eq
	goto m
dI:
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[64])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[65])))
	sU = m.Env.PyDict_SetItem(m, at, sS, sT)
	a = m.M
	if sU < kA {
		dc = kA
		goto k
	}
	kC = 0
	kD = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[66])))
	sW = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[67])))
	sX = m.Env.PyDict_SetItem(m, at, sV, sW)
	a = m.M
	if sX < kC {
		dc = kC
		goto k
	}
	kE = 0
	kF = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[68])))
	sZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[65])))
	s0 = m.Env.PyDict_SetItem(m, at, sY, sZ)
	a = m.M
	if s0 < kE {
		dc = kE
		goto k
	}
	fS = 0
	kG = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[69])))
	s2 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[67])))
	s3 = m.Env.PyDict_SetItem(m, at, s1, s2)
	a = m.M
	if s3 < fS {
		dc = fS
		goto k
	}
	au = Fn5546(m, at, c)
	a = m.M
	if au == 0 {
		dc = fS
		goto k
	}
	kH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kH {
		goto bt
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kI
	if kI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	fT = 0
	kJ = 56
	kK = Fn5549(m, l, au)
	a = m.M
	if kK < fT {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	if kK == 0 {
		goto dW
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kL + 1
dX:
	q = au
	r = l
	s = p
	R = p
	t = e
	goto g
dW:
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s4 = m.G14
	if fU != s4 {
		goto dY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		av = p
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kM + 1
	av = p
bu:
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tg = m.G14
	if fV != tg {
		goto dZ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		aF = l
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kN + 1
	aF = l
bv:
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	kO = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	tu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kQ = 25
	kR = 31
	kS = 2
	kT = 7
	et = Fn5548(m, b+148, 3, tu+tv+1, kP<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kP)>>(uint(kS)%32))&kT|(kO<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kO)>>(uint(kS)%32))&kT))
	a = m.M
	if et != 0 {
		goto d0
	}
	mG = av
	mH = aF
	mI = au
	mJ = l
	mK = p
	mL = 0
	mM = g
	mN = j
	mO = k
	mP = i
	mQ = 56
	goto av
dY:
	s5 = m.G12
	if fU != s5 {
		goto d1
	}
	s6 = m.G12
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+44))
	s8 = m.T0[s7].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	er = s8
bw:
	if er == 0 {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	av = er
	goto bu
d1:
	s9 = m.G34
	if fU == s9 {
		ta = m.G34
		tb = *(*int32)(unsafe.Add(a, uint32(ta)+44))
		tc = m.T0[tb].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		er = tc
		goto bw
	}
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[63])))
	tf = m.Env.PyObject_Format(m, p, te)
	a = m.M
	er = tf
	goto bw
dZ:
	th = m.G12
	if fV != th {
		goto d2
	}
	ti = m.G12
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+44))
	tk = m.T0[tj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	es = tk
bx:
	if es != 0 {
		aF = es
		goto bv
	}
	ns = av
	nt = au
	nu = l
	nv = p
	nw = 0
	nx = g
	ny = j
	nz = k
	nA = i
	nB = f
	nC = d
	nD = e
	nE = c
	nF = 56
	goto ao
d2:
	tl = m.G34
	if fV == tl {
		tm = m.G34
		tn = *(*int32)(unsafe.Add(a, uint32(tm)+44))
		to = m.T0[tn].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		es = to
		goto bx
	}
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[63])))
	tr = m.Env.PyObject_Format(m, l, tq)
	a = m.M
	es = tr
	goto bx
d0:
	kU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if !(kW <= 1073741823) {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kX
	if kX != 0 {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = au
	r = l
	s = p
	R = et
	t = e
	goto g
dx:
	ty = m.G5
	if R == ty {
		goto d3
	}
	k2 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[38])))
	fW = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[70])))
	tA = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, tz, fW, tA)
	a = m.M
	if db == 0 {
		goto d4
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k3 {
		aH = db
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = k3 + 1
	aH = db
bz:
	uz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	uA = m.G23
	if uz == uA {
		goto d5
	}
	a9 = 0
	lQ = -2147483648
	bU = aH
	lR = b + 112 | 4
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	lS = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = uB
	ba = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[71])))
	if ba == 0 {
		l5 = a9
		l6 = bU
		goto d7
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = lT + 1
d8:
	a0 = m.Env.PyObject_Vectorcall(m, bU, lR, lQ, ba)
	a = m.M
	if a9 == 0 {
		goto ah
	}
	lU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lU {
		goto ah
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lV
	if lV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	lW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lW {
		goto bA
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lX
	if lX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	lY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lY {
		goto bB
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lZ
	if lZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bB:
	if a0 != 0 {
		goto d9
	}
	l4 = 0
	l5 = l4
	l6 = l4
d7:
	ey = l5
	ez = h
	eA = q
	eB = r
	eC = s
	eD = R
	eE = g
	eF = j
	eG = k
	eH = i
	eI = t
	eJ = 62
	eK = l6
	goto V
d3:
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k6 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 1
ea:
	k7 = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, tF, b+112, int32(-2147483646), int32(0))
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		goto bC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k9
	if k9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	tG = m.G5
	if aw != 0 {
		goto eb
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = tG
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 64
	goto a
d4:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto bD
	}
	tB = m.G18
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, k4, tC)
	a = m.M
	if tD != 0 {
		goto ec
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
bD:
	k5 = Fn5426(m, fW)
	a = m.M
	if k5 != 0 {
		aH = k5
		goto bz
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eb:
	tH = m.G9
	if aw == tH {
		goto bE
	}
	tI = m.G10
	if aw == tI {
		goto bE
	}
	tJ = m.G5
	if aw != tJ {
		goto ed
	}
bE:
	tK = m.G9
	lc = base.B2i32(aw == tK)
ee:
	ld = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ld {
		goto bF
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = le
	if le != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bF:
	if lc == 0 {
		v = d
		goto bG
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+56))
	if lg == 0 {
		goto ef
	}
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	if lh != 0 {
		goto eg
	}
ef:
	tM = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = tM
	tN = m.G1
	tO = m.G15
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_Format(m, tP, tN+58385, b)
	a = m.M
	tR = m.G5
	lL = tR
eh:
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = lL
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 66
	goto a
ed:
	la = 0
	lb = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	tL = m.G5
	if la <= lb {
		lc = lb
		goto ee
	}
	bt = l1
	bu = b
	bv = la
	bw = h
	bx = q
	by = r
	bz = s
	bA = tL
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = t
	bI = c
	bJ = 64
	bK = aw
	bL = 0
	goto d
bH:
	lK = 0
	co = l1
	cp = b
	cq = lK
	cr = h
	cs = q
	ct = r
	cu = s
	cv = lG
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = lH
	cC = t
	cD = c
	cE = lI
	cF = lJ
	cG = lK
	goto o
bG:
	tY = m.G9
	if h == tY {
		goto bI
	}
	tZ = m.G10
	if h == tZ {
		goto bI
	}
	t0 = m.G5
	if h != t0 {
		goto ei
	}
bI:
	t1 = m.G9
	lo = base.B2i32(h == t1)
ej:
	if lo == 0 {
		goto ek
	}
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t3 = m.G14
	if fX != t3 {
		goto el
	}
	lp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lp {
		ax = v
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lp + 1
	ax = v
bJ:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ug = m.G14
	if fY != ug {
		goto em
	}
	lr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lr {
		aG = h
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lr + 1
	aG = h
bK:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	lt = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	uv = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ux = m.G5
	lu = 25
	lv = 31
	lw = 2
	lx = 7
	ew = Fn5548(m, b+148, 3, uw+uv+1, lt<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(lt)>>(uint(lw)%32))&lx|(ls<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(ls)>>(uint(lw)%32))&lx))
	a = m.M
	if ew != 0 {
		goto en
	}
	ly = 0
	b4 = l1
	b5 = aG
	b6 = b
	b7 = ly
	b8 = h
	b9 = q
	ca = r
	cb = s
	cc = ux
	cd = g
	ce = j
	cf = k
	cg = i
	ch = f
	ci = v
	cj = t
	ck = c
	cl = 67
	cm = ax
	cn = ly
	goto p
eg:
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[74])))
	tU = m.G5
	bT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, tT)
	a = m.M
	if bT == 0 {
		lL = tU
		goto eh
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[75])))
	tX = m.G5
	li = m.Env.PyNumber_Add(m, tW, bT)
	a = m.M
	if li == 0 {
		lG = tX
		lH = d
		lI = 66
		lJ = bT
		goto bH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bL:
	ll = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bM:
	v = li
	goto bG
ei:
	ln = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	t2 = m.G5
	if 0 <= ln {
		lo = ln
		goto ej
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = t2
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
n:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	uy = m.G5
	if 1073741823 < lD {
		ao = a8
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = uy
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = v
		aT = t
		aU = c
		goto b
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lE
	lF = m.G5
	if lE == 0 {
		f1 = a8
		f2 = h
		f3 = q
		f4 = r
		f5 = s
		f6 = lF
		f7 = g
		f8 = j
		f9 = k
		ga = i
		gb = f
		gc = v
		gd = t
		ge = c
		goto X
	}
	ao = a8
	aI = h
	aJ = q
	aK = r
	aL = s
	aM = lF
	aN = g
	aO = j
	aP = k
	aQ = i
	aR = f
	aS = v
	aT = t
	aU = c
	goto b
ek:
	lq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lq {
		a8 = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lq + 1
	a8 = v
	goto n
el:
	t4 = m.G12
	if fX != t4 {
		goto eo
	}
	t5 = m.G12
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+44))
	t7 = m.T0[t6].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	eu = t7
bN:
	uf = m.G5
	if eu != 0 {
		ax = eu
		goto bJ
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = uf
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
eo:
	t8 = m.G34
	if fX == t8 {
		t9 = m.G34
		ua = *(*int32)(unsafe.Add(a, uint32(t9)+44))
		ub = m.T0[ua].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		eu = ub
		goto bN
	}
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[63])))
	ue = m.Env.PyObject_Format(m, v, ud)
	a = m.M
	eu = ue
	goto bN
em:
	uh = m.G12
	if fY != uh {
		goto ep
	}
	ui = m.G12
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+44))
	uk = m.T0[uj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ev = uk
bO:
	us = m.G5
	if ev != 0 {
		aG = ev
		goto bK
	}
	lG = us
	lH = v
	lI = 67
	lJ = ax
	goto bH
ep:
	ul = m.G34
	if fY == ul {
		um = m.G34
		un = *(*int32)(unsafe.Add(a, uint32(um)+44))
		uo = m.T0[un].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ev = uo
		goto bO
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[63])))
	ur = m.Env.PyObject_Format(m, h, uq)
	a = m.M
	ev = ur
	goto bO
en:
	lz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lz {
		goto bP
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lA
	if lA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bP:
	lB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lB {
		a8 = ew
		goto n
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lC
	if lC != 0 {
		a8 = ew
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	a8 = ew
	goto n
d5:
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < lM {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = lM + 1
eq:
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < lN {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = lN + 1
er:
	lO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lO {
		goto bQ
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lP
	if lP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bQ:
	a9 = f0
	lQ = 1
	bU = fZ
	lR = b + 112
	goto d6
d9:
	l7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l7 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = l7 + 1
es:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[44])))
	ex = m.Env.PyObject_VectorcallMethod(m, uD, b+112, int32(-2147483647), l8)
	a = m.M
	Fn5398(m, a0)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l9 {
		goto bR
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ma
	if ma != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bR:
	if ex == 0 {
		w = l1
		x = b
		y = h
		z = q
		A = r
		B = s
		C = R
		D = g
		E = j
		F = k
		G = i
		H = f
		I = d
		J = t
		K = c
		L = 62
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < mb {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = mc
	if mc != 0 {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	f1 = ex
	f2 = h
	f3 = q
	f4 = r
	f5 = s
	f6 = R
	f7 = g
	f8 = j
	f9 = k
	ga = i
	gb = f
	gc = d
	gd = t
	ge = c
	goto X
b4:
	uH = m.Env.PyObject_SetAttr(m, l0, md, ao)
	a = m.M
	mf = uH
	goto b5
b6:
	mg = m.G5
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < mh {
		mj = mg
		goto et
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = mh + 1
	mj = mi
et:
	e9 = ao
	os = b
	ot = mj
	dU = aI
	dV = aJ
	dW = aK
	dX = aL
	dY = aM
	dZ = aN
	d0 = aO
	d1 = aP
	d2 = aQ
	d3 = aR
	d4 = aS
	d5 = aT
	d6 = aU
	goto bY
b2:
	mr = 100125
	goto b3
b0:
	mx = 100125
	goto b1
}
func Fn7988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ne, b, b0, nf, er, es, fO, et, fP, eu, fQ, ev, ng, nh, fR, ni int32
	var fS, nj, fT, b1, fU, nk, fV, nl, fW, b2, fX, nm, fY, nn, fZ, b3 int32
	var f0, no, f1, np, f2, b4, f3, nq, f4, nr, f5, b5, ns, ew, nt, ex int32
	var nu, ey, f6, ez, f7, eA, f8, nv, cS, nw, f9, nx, ny, nz, ga, nA int32
	var nB, nC, cT, nD, gb, nE, b6, nF, cU, nG, nH, nI, bg, i, S, bh int32
	var bi, T, U, c, gc, nJ, nK, gd, ge, nL, nM, gf, N, gg, gh, gi int32
	var nN, nO, nP, nQ, gj, gk, ao, gl, gm, gn, nR, nS, gp, nT, nU, nV int32
	var gq, nW, gr, nX, nY, gs, gt, nZ, gu, n0, gv, n1, n2, gw, eB, n3 int32
	var gx, n4, eC, n5, b7, gy, gz, n6, n7, n8, gA, V, n9, oa, eD, eE int32
	var gB, gC, gD, gE, bj, gF, b8, gG, gH, gI, gJ, gK, gL, gM, gN, ai int32
	var ob, gO, oc, gP, od, oe, gQ, gR, cV, gS, gT, of, gU, og, gV, oh int32
	var oi, gW, eF, gX, b9, d, gY, oj, eG, ok, ca, gZ, g0, ol, om, on int32
	var g1, W, oo, g2, op, g3, oq, or, ap, g4, g5, g6, g7, g8, os, g9 int32
	var ot, ha, ou, ov, cb, hb, hc, hd, ow, eH, ox, cc, he, hf, oy, oz int32
	var oA, hg, X, oB, hh, oC, hi, oD, oE, Y, cd, hj, hk, oF, oG, ce int32
	var cf, hl, hm, eI, eJ, hn, ho, aq, aj, cW, cX, hp, O, hq, hr, hs int32
	var ht, cg, eK, oH, oI, oJ, oK, hu, hv, hw, hx, hy, hz, oL, eL, oM int32
	var ch, hA, hB, oN, oO, oP, hC, Z, oQ, hD, oR, hE, oS, oT, aa, hF int32
	var hG, oU, oV, ci, cj, hH, hI, eM, eN, hJ, hK, ar, ak, cY, cZ, hL int32
	var P, hM, hN, hO, hP, oW, oX, oY, oZ, hQ, hR, hS, hT, hU, hV, o0 int32
	var eO, o1, ck, hW, hX, o2, o3, o4, hY, ab, o5, o6, cl, cm, hZ, h0 int32
	var eP, eQ, h1, h2, c0, al, as, c1, h3, at, h4, h5, h6, h7, o7, h8 int32
	var o8, h9, o9, pa, ia, ib, ic, id, pb, pc, eR, pd, eS, ie, pe, pf int32
	var ig, pg, ph, ih, pi, ii, pj, pk, ij, pl, ik, pm, pn, il, im, e int32
	var po, eT, eU, pp, pq, D, in, pr, ps, io, ip, iq, ir, is, c2, eV int32
	var eW, eX, eY, eZ, pt, it, iu, iv, iw, ix, iy, iz, iA, iB, e0, pu int32
	var e1, c3, c4, c5, iC, j, c6, cn, e2, q, r, s, ac, pv, pw, iD int32
	var px, e3, iE, e4, iF, e5, iG, e6, iH, iI, py, pz, pA, iJ, iK, n int32
	var c7, iL, pB, pC, iM, iN, c8, iO, pD, e7, c9, iP, pE, iQ, e8, iR int32
	var iS, co, pF, pG, pH, pI, e9, iT, iU, iV, pJ, pK, pL, da, iW, db int32
	var iX, fa, iY, iZ, i0, i1, fb, cp, cq, cr, i2, i3, u, i4, i5, pM int32
	var i6, pN, dc, bk, pO, bl, pP, cs, i7, pQ, pR, i8, i9, ja, jb, jc int32
	var jd, l, p, o, je, jf, jg, jh, ji, jj, pS, jk, pT, jl, pU, pV int32
	var dd, jm, jn, am, pW, pX, jo, jp, au, Q, jq, jr, js, jt, ju, jv int32
	var pY, pZ, p0, p1, p2, jw, fc, p3, jx, jy, jz, ad, p4, jA, p5, p6 int32
	var jB, p7, p8, p9, jC, av, jD, jE, jF, jG, qa, jH, qb, jI, qc, qd int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, f, g, h, qe, qf, qg, ae int32
	var qh, jS, qi, jT, qj, qk, aw, de, ql, qm, fd, fe, jU, jV, jW, jX int32
	var bm, jY, df, jZ, qn, ax, j0, ay, j1, j2, j3, j4, j5, j6, ff, j7 int32
	var j8, j9, ka, qo, kb, qp, kc, qq, qr, kd, ke, kf, kg, qs, qt, kh int32
	var qu, ki, qv, qw, qx, qy, kj, qz, bn, af, kk, qA, qB, kl, km, kn int32
	var dg, dh, fg, qC, ko, fh, E, di, ag, ah, qD, qE, kp, qF, fi, kq int32
	var fj, kr, ks, fk, fl, kt, ku, qG, qH, qI, kv, kw, qJ, kx, qK, ky int32
	var qL, qM, kz, kA, kB, kC, qN, kD, qO, kE, qP, qQ, az, kF, qR, qS int32
	var kG, kH, kI, qT, kJ, qU, kK, qV, qW, G, kL, kM, kN, qX, qY, dj int32
	var kO, fm, kP, kQ, kR, kS, kT, H, dk, kU, kV, kW, kX, qZ, q0, bo int32
	var kY, kZ, q1, k0, k1, k2, k3, q2, q3, an, q4, q5, ct, cu, k4, k5 int32
	var fn, fo, k6, k7, aA, dl, cv, dm, k, k8, k9, la, q6, q7, lb, lc int32
	var dn, ld, q8, fp, do, le, q9, lf, fq, lg, lh, cw, ra, rb, rc, rd int32
	var fr, li, lj, lk, re, rf, rg, dp, ll, dq, lm, fs, ln, lo, ft, lp int32
	var lq, cx, cy, cz, lr, ls, v, lt, lu, rh, ri, dr, aB, lv, rj, bp int32
	var rk, cA, lw, rl, rm, lx, ly, lz, lA, lB, lC, R, F, I, rn, lD int32
	var ro, lE, rp, rq, lF, lG, fu, lH, lI, rr, lJ, rs, lK, rt, ru, lL int32
	var lM, lN, lO, rv, lP, rw, lQ, rx, ry, lR, lS, lT, lU, lV, lW, lX int32
	var fv, ds, fw, lY, lZ, l4, fx, rz, rA, rB, rC, rD, aC, aD, aE, aF int32
	var aG, aH, l5, cB, cC, cD, l6, l7, l8, l9, rE, fy, fz, fA, ma, mb int32
	var rF, rG, rH, rI, rJ, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var fB, fC, fD, mc, md, me, cE, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var mf, mg, dN, fE, fF, fG, fH, fI, fJ, fK, fL, mh, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, mi, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, mj, mk, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ml, mm, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, mn, mo, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, mp, mq, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, mr, ms, mt, mu, J, K, L, mv, be, bf, fM, w, x int32
	var y, z, A, B, C, mw, bV, bW, t, bX, bY, cP, bZ, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, mG, d9, mH, mI, ea, mJ, mK, eb, mL, mM int32
	var ec, mN, mO, ed, mP, mQ, ee, mR, mS, ef, mT, mU, eg, mV, mW, fN int32
	var eh, rK, rL, rM, ei, mX, mY, ej, mZ, m0, ek, m1, m2, el, m3, m4 int32
	var em, m5, m6, en, m7, m8, eo, m9, na, ep, nb, nc, nd, cQ, cR int32
	var eq, rN, rO, rP, rQ int64
	_, _, _, _, _, _, _, _ = nI, pI, pL, rd, rg, rD, rJ, rM
	ne = m.G0
	b = ne - 240
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eq
	b0 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nf
	rN = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rQ
	if l3 == 0 {
		goto as
	}
	er = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if er < 0 {
		goto y
	}
	if er == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU + 20997
	nG = m.G15
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_Format(m, nH, cU+99579, b+96)
	a = m.M
m:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ej == 0 {
		goto z
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mZ {
		goto z
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = m0
	if m0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ek == 0 {
		goto A
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < m1 {
		goto A
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = m2
	if m2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if el == 0 {
		goto B
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < m3 {
		goto B
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = m4
	if m4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
B:
	em = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if em == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
C:
	en = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if en == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
D:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ep == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
F:
	nd = m.G1
	Fn7746(m, nd+74594, 221, nd+2212)
	a = m.M
	cQ = b
	cR = 0
n:
	m.G0 = cQ + 240
	return cR
y:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ei == 0 {
		goto m
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mX {
		goto m
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mY
	if mY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh + 20997
	rK = m.G15
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, eh+99579, b+128)
	a = m.M
	goto y
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	U = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gc + 1
bQ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[81])))
	if nK == 0 {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gd {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gd + 1
bR:
	ge = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	gf = 0
	N = m.Env.PyObject_VectorcallMethod(m, nM, b+160, int32(-2147483646), gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	gi = 232
	if N == 0 {
		be = gf
		bf = gi
		goto d
	}
	nN = m.G9
	if N == nN {
		goto ay
	}
	nO = m.G10
	if N == nO {
		goto ay
	}
	nP = m.G5
	if N != nP {
		goto bS
	}
ay:
	nQ = m.G9
	gl = base.B2i32(N == nQ)
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if gl != 0 {
		goto aw
	}
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[84])))
	gp = 0
	nT = m.G37
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	Fn7781(m, nU, nS, gp)
	a = m.M
	be = gp
	bf = gi
d:
	fM = 0
	w = fM
	x = fM
	y = b
	z = be
	A = i
	B = fM
	C = bf
a:
	mw = m.G1
	Fn7746(m, mw+74594, C, mw+2212)
	a = m.M
	bV = w
	bW = x
	t = y
	bX = 0
	bY = z
	cP = A
	bZ = B
aA:
	if bV == 0 {
		goto H
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < mx {
		goto H
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = my
	if my != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	if bW == 0 {
		goto I
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mz {
		goto I
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mA
	if mA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if bZ == 0 {
		goto J
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mB {
		goto J
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mC
	if mC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
J:
	if bY == 0 {
		goto K
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mD {
		goto K
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mE
	if mE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
K:
	mF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mF {
		goto aB
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = mG
	if mG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+208))
	if d9 == 0 {
		goto L
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mH {
		goto L
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mI
	if mI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if ea == 0 {
		goto M
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mJ {
		goto M
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mK
	if mK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
M:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if eb == 0 {
		goto N
	}
	mL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mL {
		goto N
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = mM
	if mM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
N:
	ec = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if ec == 0 {
		goto O
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mN {
		goto O
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mO
	if mO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
O:
	ed = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if ed == 0 {
		goto P
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mP {
		goto P
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mQ
	if mQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
P:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+228))
	if ee == 0 {
		goto Q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mR {
		goto Q
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mS
	if mS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+232))
	if ef == 0 {
		goto R
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mT {
		goto R
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mU
	if mU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
R:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+236))
	if eg == 0 {
		cQ = t
		cR = bX
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mV {
		cQ = t
		cR = bX
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mW
	if mW != 0 {
		cQ = t
		cR = bX
		goto n
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	cQ = t
	cR = bX
	goto n
as:
	if l2 != 3 {
		goto bP
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < f6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = f6 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < f7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = f7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < f8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = f8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eA
	nv = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(nv)))
	if cS < 1073741824 {
		goto bX
	}
	nw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nw
aC:
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ny
	nz = m.G9
	ga = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < ga {
		goto bY
	}
	nA = m.G9
	*(*int32)(unsafe.Add(a, uint32(nA))) = ga + 1
bY:
	nB = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	nC = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(nC)))
	if cT < 1073741824 {
		goto bZ
	}
	nD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nD
aD:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b6
	nF = m.G9
	bg = nF
	i = b6
	S = b6
	bh = b6
	bi = b6
	goto f
at:
	ev = 0
	ng = m.G1
	nh = Fn7943(m, l3, l1+l2<<2, b+160, ev, b+208, l2, er, ng+76841, ev)
	a = m.M
	if nh < ev {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if fR != 0 {
		b1 = fR
		goto b0
	}
	ni = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fS {
		goto b1
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fS + 1
b1:
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fT
	b1 = fT
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fU != 0 {
		b2 = fU
		goto b2
	}
	nk = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < fV {
		goto b3
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = fV + 1
b3:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fW
	b2 = fW
b2:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fX != 0 {
		b3 = fX
		goto b4
	}
	nm = m.G9
	fY = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < fY {
		goto b5
	}
	nn = m.G9
	*(*int32)(unsafe.Add(a, uint32(nn))) = fY + 1
b5:
	fZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fZ
	b3 = fZ
b4:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if f0 != 0 {
		b4 = f0
		goto b6
	}
	no = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < f1 {
		goto b7
	}
	np = m.G5
	*(*int32)(unsafe.Add(a, uint32(np))) = f1 + 1
b7:
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f2
	b4 = f2
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if f3 != 0 {
		b5 = f3
		goto b8
	}
	nq = m.G5
	f4 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < f4 {
		goto b9
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = f4 + 1
b9:
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f5
	b5 = f5
b8:
	if 2 < uint32(l2) {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b+208+l2<<2)))
	if ns != 0 {
		goto ca
	}
	fN = l2
	goto G
au:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	fQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = fQ + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eu
	goto at
av:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < fP {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = fP + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et
	goto au
bO:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = fO + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = es
	goto av
ca:
	ew = l2 + 1
	if ew == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b+208+ew<<2)))
	if nt == 0 {
		fN = ew
		goto G
	}
	ex = l2 + 2
	if ex == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b+208+ex<<2)))
	if nu == 0 {
		fN = ex
		goto G
	}
	bg = b3
	i = b1
	S = b2
	bh = b4
	bi = b5
	goto f
bX:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f9
	if cS == 1073741823 {
		goto aC
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = cS + 2
	goto aC
bZ:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gb
	if cT == 1073741823 {
		goto aD
	}
	nE = m.G5
	*(*int32)(unsafe.Add(a, uint32(nE))) = cT + 2
	goto aD
aE:
	be = eB
	bf = 235
	goto d
b:
	mv = 0
	w = d
	x = mv
	y = b
	z = J
	A = K
	B = mv
	C = L
	goto a
aF:
	J = eF
	K = i
	L = 239
	goto b
o:
	if bc == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	if bd == 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mt {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mu
	if mu != 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	w = a5
	x = a6
	y = a7
	z = a8
	A = a9
	B = ba
	C = bb
	goto a
aG:
	mp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mp {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = mq
	if mq != 0 {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d5
	bb = d6
	bc = d7
	bd = d8
	goto o
p:
	if cK == 0 {
		a5 = cF
		a6 = cG
		a7 = cH
		a8 = cI
		a9 = cJ
		ba = cL
		bb = cM
		bc = cN
		bd = cO
		goto o
	}
	dZ = cF
	d0 = cG
	d1 = cH
	d2 = cI
	d3 = cJ
	d4 = cK
	d5 = cL
	d6 = cM
	d7 = cN
	d8 = cO
	goto aG
aH:
	mn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mn {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mo
	if mo != 0 {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	cF = dO
	cG = dP
	cH = dQ
	cI = dR
	cJ = dS
	cK = dT
	cL = dV
	cM = dW
	cN = dX
	cO = dY
	goto p
g:
	if bQ == 0 {
		cF = bL
		cG = bM
		cH = b
		cI = bN
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bT
		cO = bU
		goto p
	}
	dO = bL
	dP = bM
	dQ = b
	dR = bN
	dS = bO
	dT = bP
	dU = bQ
	dV = bR
	dW = bS
	dX = bT
	dY = bU
	goto aH
h:
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ml {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mm
	if mm != 0 {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bL = aU
	bM = aW
	bN = aX
	bO = aY
	bP = aZ
	bQ = a0
	bR = a1
	bS = a2
	bT = a3
	bU = a4
	goto g
i:
	if bB == 0 {
		bL = bA
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		goto g
	}
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	aY = bE
	aZ = bF
	a0 = bG
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	goto h
j:
	mj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mj {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mk
	if mk != 0 {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bA = aI
	bB = aJ
	bC = aK
	bD = aM
	bE = aN
	bF = aO
	bG = aP
	bH = aQ
	bI = aR
	bJ = aS
	bK = aT
	goto i
e:
	mi = 0
	aI = bq
	aJ = br
	aK = bs
	aL = bt
	aM = bu
	aN = bv
	aO = bw
	aP = bx
	aQ = by
	aR = bz
	aS = mi
	aT = mi
	goto j
T:
	mh = 0
	bq = fE
	br = fF
	bs = fG
	bt = fH
	bu = fI
	bv = fJ
	bw = mh
	bx = mh
	by = fK
	bz = fL
	goto e
aI:
	dN = 0
	fE = d
	fF = dN
	fG = dN
	fH = mf
	fI = dN
	fJ = i
	fK = dN
	fL = mg
	goto T
U:
	J = 0
	K = i
	L = 241
	goto b
q:
	bA = d
	bB = dE
	bC = dF
	bD = dG
	bE = dH
	bF = dI
	bG = dJ
	bH = dK
	bI = dL
	bJ = dM
	bK = 0
	goto i
aJ:
	cE = 0
	dE = md
	dF = me
	dG = cE
	dH = i
	dI = cE
	dJ = cE
	dK = cE
	dL = 241
	dM = cE
	goto q
aK:
	J = cg
	K = i
	L = 243
	goto b
V:
	mc = 0
	aU = d
	aV = n
	aW = q
	aX = r
	aY = e
	aZ = mc
	a0 = j
	a1 = s
	a2 = fC
	a3 = mc
	a4 = fD
	goto h
W:
	fB = 0
	if dw == fB {
		bA = dt
		bB = du
		bC = dv
		bD = dx
		bE = dy
		bF = dz
		bG = dA
		bH = dB
		bI = dC
		bJ = dD
		bK = fB
		goto i
	}
	aI = dt
	aJ = du
	aK = dv
	aL = dw
	aM = dx
	aN = dy
	aO = dz
	aP = dA
	aQ = dB
	aR = dC
	aS = dD
	aT = fB
	goto j
aw:
	nV = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[85])))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if gr == 0 {
		goto ce
	}
	nX = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, U)
	a = m.M
	gs = nX
cf:
	gt = 0
	if gt <= gs {
		goto cg
	}
	be = gt
	bf = 233
	goto d
bS:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gj <= gk {
		gl = gk
		goto bT
	}
	ao = 0
	dt = ao
	du = ao
	dv = ao
	dw = N
	dx = ao
	dy = i
	dz = ao
	dA = ao
	dB = ao
	dC = 232
	dD = gj
	goto W
ce:
	nY = m.Env.PyObject_SetAttr(m, c, gq, U)
	a = m.M
	gs = nY
	goto cf
cg:
	nZ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[86])))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if gv == 0 {
		goto ch
	}
	n1 = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, c, gu, T)
	a = m.M
	gw = n1
ci:
	eB = 0
	if eB <= gw {
		goto cj
	}
	be = eB
	bf = 234
	goto d
ch:
	n2 = m.Env.PyObject_SetAttr(m, c, gu, T)
	a = m.M
	gw = n2
	goto ci
cj:
	n3 = m.G5
	if S != n3 {
		goto ck
	}
	gx = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[87])))
	eC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[88])))
	n5 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, n4, eC, n5)
	a = m.M
	if b7 == 0 {
		goto cl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		V = b7
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gy + 1
	V = b7
aL:
	n9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oa = m.G23
	if n9 == oa {
		goto cm
	}
	bj = 0
	gF = b + 164
	b8 = V
	gG = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	gH = 0
	gI = Fn7744(m, b8, gF, gG, gH)
	a = m.M
	if bj == gH {
		goto X
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gJ {
		goto X
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gK
	if gK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
X:
	gL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aM:
	if gI != 0 {
		ai = gI
		goto Y
	}
	be = 0
	bf = 235
	goto d
Y:
	ob = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[89])))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oc)+76))
	if gP == 0 {
		goto co
	}
	od = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, c, gO, ai)
	a = m.M
	gQ = od
cp:
	gR = 0
	if gR <= gQ {
		goto cq
	}
	cV = 0
	fE = gR
	fF = cV
	fG = cV
	fH = ai
	fI = cV
	fJ = i
	fK = cV
	fL = 235
	goto T
ck:
	gN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gN {
		ai = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gN + 1
	ai = S
	goto Y
cl:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cr
	}
	n6 = m.G18
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gz, n7)
	a = m.M
	if n8 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	gA = Fn7753(m, eC)
	a = m.M
	if gA == 0 {
		goto aE
	}
	V = gA
	goto aL
cm:
	eD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gB {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gB + 1
cs:
	gC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gC {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gC + 1
ct:
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto aN
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gE
	if gE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bj = eE
	gF = b + 160
	b8 = eD
	gG = 2
	goto cn
co:
	oe = m.Env.PyObject_SetAttr(m, c, gO, ai)
	a = m.M
	gQ = oe
	goto cp
cq:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	of = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[90])))
	og = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(og)+76))
	if gV == 0 {
		goto cu
	}
	oh = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, bg)
	a = m.M
	gW = oh
cv:
	eF = 0
	if eF <= gW {
		goto cw
	}
	be = eF
	bf = 236
	goto d
cu:
	oi = m.Env.PyObject_SetAttr(m, c, gU, bg)
	a = m.M
	gW = oi
	goto cv
cw:
	gX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gX + 1
cx:
	b9 = b + 164
	d = T
Z:
	gY = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[87])))
	eG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[91])))
	ok = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eG, ok)
	a = m.M
	if ca == 0 {
		goto cy
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		W = ca
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gZ + 1
	W = ca
aP:
	oo = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[92])))
	op = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if g3 == 0 {
		goto cz
	}
	oq = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, W, g2)
	a = m.M
	ap = oq
cA:
	if ap != 0 {
		goto cB
	}
	mf = W
	mg = 239
	goto aI
aa:
	ma = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ma {
		goto aQ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mb
	if mb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	rF = Fn7977(m)
	a = m.M
	if rF != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	rG = m.G1
	rH = m.G26
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_Format(m, rI, rG+42843, b+80)
	a = m.M
cC:
	dt = d
	du = 0
	dv = q
	dw = fy
	dx = r
	dy = e
	dz = bk
	dA = j
	dB = s
	dC = 251
	dD = 0
	goto W
aR:
	rE = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, rE, l9)
	a = m.M
	bq = d
	br = l7
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
aS:
	l6 = 0
	aI = d
	aJ = ad
	aK = p
	aL = Q
	aM = o
	aN = e
	aO = l6
	aP = j
	aQ = l
	aR = 252
	aS = l6
	aT = 0
	goto j
k:
	Fn7707(m, cD)
	a = m.M
	dE = cB
	dF = f
	dG = g
	dH = e
	dI = cC
	dJ = af
	dK = h
	dL = 259
	dM = bn
	goto q
c:
	l5 = 0
	dO = d
	dP = aC
	dQ = b
	dR = aD
	dS = e
	dT = aE
	dU = aF
	dV = aG
	dW = aH
	dX = l5
	dY = l5
	goto aH
r:
	qe = m.G5
	if bi == qe {
		goto s
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[93])))
	ae = Fn7743(m, qg)
	a = m.M
	if ae != 0 {
		goto cD
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 254
	goto a
t:
	e2 = 0
	q = e2
	r = e2
	s = e2
	ac = c6
ab:
	if cn != 0 {
		goto cE
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = m.G31
	iD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if pv != pw {
		goto cF
	}
	if iD <= ac {
		goto u
	}
	px = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(px+ac<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(e3)))
	if iE < 1073741824 {
		e5 = e3
		iG = iE
		goto aT
	}
	e6 = e3
aU:
	n = e6
	c7 = ac + 1
cG:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pB = m.G32
	if iL == pB {
		goto cH
	}
	pC = m.G31
	if iL != pC {
		goto cI
	}
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iM != 3 {
		co = iM
		goto aV
	}
	iN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iO {
		e7 = iN
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iO + 1
	pD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e7 = pD
cJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iP {
		iQ = e7
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iP + 1
	pE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iQ = pE
cK:
	e8 = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(e8)))
	if iR <= 1073741823 {
		iZ = iR
		i0 = c9
		i1 = c8
		fb = e8
		goto aW
	}
	cp = c9
	cq = c8
	cr = e8
aX:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		l = cp
		p = cq
		o = cr
		goto v
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 == 0 {
		ja = n
		jb = cp
		jc = cq
		jd = cr
		goto aY
	}
	l = cp
	p = cq
	o = cr
v:
	if q == 0 {
		goto ac
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < je {
		goto ac
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jf
	if jf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if s == 0 {
		goto ad
	}
	jg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jg {
		goto ad
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jh
	if jh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if r == 0 {
		goto ae
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ji {
		goto ae
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jj
	if jj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	pS = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[94])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if jl == 0 {
		goto cL
	}
	pU = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	dd = pU
cM:
	jm = 0
	jn = 252
	if dd != 0 {
		goto cN
	}
	jN = jn
	jO = 0
	jP = jm
cO:
	bL = d
	bM = p
	bN = o
	bO = e
	bP = 0
	bQ = j
	bR = l
	bS = jN
	bT = jO
	bU = jP
	goto g
aZ:
	if 1073741823 < e1 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	iC = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iC
	if iC != 0 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = c3
	c6 = c4
	cn = c5
	goto t
cP:
	pu = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = pu
	c3 = c2
	c4 = -1
	c5 = it
	goto aZ
a0:
	e0 = 0
	aU = d
	aV = iv
	aW = e0
	aX = e0
	aY = iw
	aZ = ix
	a0 = iy
	a1 = e0
	a2 = iz
	a3 = iA
	a4 = iB
	goto h
cQ:
	pt = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pt)+112))
	if it != 0 {
		goto cP
	}
	iu = 0
	iv = D
	iw = e
	ix = iu
	iy = c2
	iz = is
	iA = iu
	iB = ir
	goto a0
af:
	eZ = 0
	iv = eV
	iw = eW
	ix = eZ
	iy = eZ
	iz = eX
	iA = eZ
	iB = eY
	goto a0
cR:
	hd = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[87])))
	eH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[95])))
	ox = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, ow, eH, ox)
	a = m.M
	if cc == 0 {
		goto cS
	}
	he = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < he {
		X = cc
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = he + 1
	X = cc
a1:
	oB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[96])))
	oC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hi == 0 {
		goto cT
	}
	oD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, X, hh)
	a = m.M
	Y = oD
cU:
	if Y != 0 {
		goto cV
	}
	cd = 0
	dZ = d
	d0 = cd
	d1 = b
	d2 = cd
	d3 = i
	d4 = X
	d5 = cd
	d6 = 241
	d7 = cd
	d8 = cd
	goto aG
cy:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto cW
	}
	ol = m.G18
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, g0, om)
	a = m.M
	if on == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g1 = Fn7753(m, eG)
	a = m.M
	if g1 == 0 {
		goto aF
	}
	W = g1
	goto aP
cz:
	or = m.Env.PyObject_GetAttr(m, W, g2)
	a = m.M
	ap = or
	goto cA
cB:
	g4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g4 {
		goto a2
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g5
	if g5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	g6 = m.Env.PyObject_IsInstance(m, d, ap)
	a = m.M
	if g6 == -1 {
		eV = ap
		eW = i
		eX = 239
		eY = 0
		goto af
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g7 {
		goto a3
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g8
	if g8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	if g6 == 0 {
		goto cR
	}
	os = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[97])))
	ot = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ha == 0 {
		goto cX
	}
	ou = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	cb = ou
cY:
	if cb != 0 {
		goto cZ
	}
	J = 0
	K = i
	L = 240
	goto b
cX:
	ov = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	cb = ov
	goto cY
cZ:
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hb {
		d = cb
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hc
	if hc != 0 {
		d = cb
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = cb
	goto Z
cS:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto c0
	}
	oy = m.G18
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, hf, oz)
	a = m.M
	if oA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	hg = Fn7753(m, eH)
	a = m.M
	if hg == 0 {
		goto U
	}
	X = hg
	goto a1
cT:
	oE = m.Env.PyObject_GetAttr(m, X, hh)
	a = m.M
	Y = oE
	goto cU
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hj {
		goto a4
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hk
	if hk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	oF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	oG = m.G23
	if oF == oG {
		goto c1
	}
	aq = Y
	aj = 0
	cW = -2147483647
	cX = b9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	hp = 0
	O = Fn7744(m, aq, cX, cW, hp)
	a = m.M
	if aj == hp {
		goto ah
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto ah
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a5:
	cg = 0
	eK = 241
	if O == cg {
		J = cg
		K = i
		L = eK
		goto b
	}
	oH = m.G9
	if O == oH {
		goto a6
	}
	oI = m.G10
	if O == oI {
		goto a6
	}
	oJ = m.G5
	if O != oJ {
		goto c2
	}
a6:
	oK = m.G9
	hw = base.B2i32(O == oK)
c3:
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hx {
		goto a7
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hy
	if hy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	if hw != 0 {
		goto a8
	}
	hz = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[87])))
	eL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[95])))
	oM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, oL, eL, oM)
	a = m.M
	if ch == 0 {
		goto c4
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hA {
		Z = ch
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hA + 1
	Z = ch
a9:
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[98])))
	oR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hE == 0 {
		goto c5
	}
	oS = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, Z, hD)
	a = m.M
	aa = oS
c6:
	if aa != 0 {
		goto c7
	}
	mf = Z
	mg = 241
	goto aI
c1:
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hl + 1
c8:
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hm {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hm + 1
c9:
	eI = 2
	eJ = b + 160
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aq = ce
	aj = cf
	cW = eI
	cX = eJ
	goto ag
c2:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if hv < hu {
		md = O
		me = hu
		goto aJ
	}
	hw = hv
	goto c3
ai:
	po = m.G5
	if bh != po {
		goto da
	}
	eT = 0
	f = eT
	g = eT
	h = eT
	goto r
db:
	pk = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[94])))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(pl)+76))
	if ik == 0 {
		goto dc
	}
	pm = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, c, ij, T)
	a = m.M
	il = pm
dd:
	im = 0
	if im <= il {
		e = i
		goto ai
	}
	J = im
	K = i
	L = 248
	goto b
a8:
	hV = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[87])))
	eO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[99])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eO, o1)
	a = m.M
	if ck == 0 {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hW {
		ab = ck
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW + 1
	ab = ck
ba:
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o6 = m.G23
	if o5 == o6 {
		goto df
	}
	c0 = -2147483647
	al = 0
	as = ab
	c1 = b9
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	h3 = 0
	at = Fn7744(m, as, c1, c0, h3)
	a = m.M
	if al == h3 {
		goto ak
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h4 {
		goto ak
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h5
	if h5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	if at != 0 {
		goto dg
	}
	J = 0
	K = i
	L = 243
	goto b
c4:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	oN = m.G18
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hB, oO)
	a = m.M
	if oP == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	hC = Fn7753(m, eL)
	a = m.M
	if hC == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	Z = hC
	goto a9
c5:
	oT = m.Env.PyObject_GetAttr(m, Z, hD)
	a = m.M
	aa = oT
	goto c6
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hF {
		goto bc
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hG
	if hG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bc:
	oU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oV = m.G23
	if oU == oV {
		goto di
	}
	ar = aa
	ak = 0
	cY = -2147483647
	cZ = b9
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	hL = 0
	P = Fn7744(m, ar, cZ, cY, hL)
	a = m.M
	if ak == hL {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hO {
		goto bd
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hP
	if hP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	if P == 0 {
		goto U
	}
	oW = m.G9
	if P == oW {
		goto be
	}
	oX = m.G10
	if P == oX {
		goto be
	}
	oY = m.G5
	if P != oY {
		goto dj
	}
be:
	oZ = m.G9
	hS = base.B2i32(P == oZ)
dk:
	hT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hT {
		goto bf
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hU
	if hU != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	if hS == 0 {
		goto db
	}
	goto a8
di:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hH + 1
dl:
	hI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hI + 1
dm:
	eM = 2
	eN = b + 160
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hJ {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hK
	if hK != 0 {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ar = ci
	ak = cj
	cY = eM
	cZ = eN
	goto al
dj:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hR < hQ {
		md = P
		me = hQ
		goto aJ
	}
	hS = hR
	goto dk
de:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto dn
	}
	o2 = m.G18
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hX, o3)
	a = m.M
	if o4 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hY = Fn7753(m, eO)
	a = m.M
	if hY == 0 {
		goto aK
	}
	ab = hY
	goto ba
df:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hZ + 1
do:
	h0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = h0 + 1
dp:
	eP = 2
	eQ = b + 160
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c0 = eP
	al = cm
	as = cl
	c1 = eQ
	goto aj
dg:
	o7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[94])))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(o8)+76))
	if h9 == 0 {
		goto dq
	}
	o9 = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, c, h8, at)
	a = m.M
	ia = o9
dr:
	ib = 0
	if ib <= ia {
		goto ds
	}
	eV = at
	eW = i
	eX = 243
	eY = ib
	goto af
dq:
	pa = m.Env.PyObject_SetAttr(m, c, h8, at)
	a = m.M
	ia = pa
	goto dr
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ic {
		goto bg
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = id
	if id != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	pb = m.G5
	if i != pb {
		e = i
		goto ai
	}
	pc = m.G5
	eR = m.Env.PyList_New(m, int32(1))
	a = m.M
	if eR == 0 {
		J = 0
		K = pc
		L = 245
		goto b
	}
	pd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[100])))
	ie = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ie {
		ig = eS
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = ie + 1
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[100])))
	ig = pf
dt:
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(pg))) = ig
	ph = m.G5
	ih = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < ih {
		goto bh
	}
	pi = m.G5
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = ii
	if ii != 0 {
		goto bh
	}
	pj = m.G5
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
bh:
	e = eR
	goto ai
dc:
	pn = m.Env.PyObject_SetAttr(m, c, ij, T)
	a = m.M
	il = pn
	goto dd
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[101])))
	D = Fn7744(m, pq, b+164, -2147483647, eU)
	a = m.M
	if D == 0 {
		J = eU
		K = e
		L = 251
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pr = m.G31
	if in == pr {
		goto du
	}
	ps = m.G32
	if in != ps {
		goto dv
	}
du:
	io = *(*int32)(unsafe.Add(a, uint32(D)))
	if io <= 1073741823 {
		goto dw
	}
	j = D
	c6 = 0
	cn = 0
	goto t
dv:
	ir = 0
	is = 251
	c2 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if c2 != 0 {
		goto cQ
	}
	eV = D
	eW = e
	eX = is
	eY = ir
	goto af
dw:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ip
	iq = 0
	e1 = ip
	c3 = D
	c4 = iq
	c5 = iq
	goto aZ
u:
	iJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iJ {
		f = q
		g = r
		h = s
		goto r
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iK
	if iK != 0 {
		f = q
		g = r
		h = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = q
	g = r
	h = s
	goto r
cE:
	iH = m.T0[cn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if iH != 0 {
		n = iH
		c7 = ac
		goto cG
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto u
	}
	py = m.G27
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn7782(m, iI, pz)
	a = m.M
	if pA != 0 {
		goto dx
	}
	aC = q
	aD = r
	aE = 0
	aF = j
	aG = s
	aH = 251
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(e5))) = iG + 1
	e6 = e5
	goto aU
cF:
	if iD <= ac {
		goto u
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j+16+ac<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iF {
		e6 = e4
		goto aU
	}
	e5 = e4
	iG = iF
	goto aT
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aY:
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	l = jb
	p = jc
	o = jd
	goto v
dy:
	i4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i4 {
		goto bi
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i5
	if i5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bi:
	pM = m.G1
	i6 = 0
	pN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(pN)+112))
	bk = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bk != 0 {
		goto dz
	}
	fy = i6
	fz = pM + 20997
	fA = 0
	goto aa
bj:
	fC = 251
	fD = 0
	goto V
cI:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dy
	}
	goto bj
aW:
	*(*int32)(unsafe.Add(a, uint32(fb))) = iZ + 1
	cp = i0
	cq = i1
	cr = fb
	goto aX
dA:
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iW {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iW + 1
dB:
	db = *(*int32)(unsafe.Add(a, uint32(n)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iX {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iX + 1
dC:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741824 <= iY {
		cp = db
		cq = da
		cr = fa
		goto aX
	}
	iZ = iY
	i0 = db
	i1 = da
	fb = fa
	goto aW
aV:
	if co < 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	pF = m.G1
	pG = m.G26
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_Format(m, pH, pF+99663, b+48)
	a = m.M
	goto bj
cH:
	iS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iS == 3 {
		goto dA
	}
	co = iS
	goto aV
dD:
	e9 = 0
	iT = 251
	if co < e9 {
		fC = iT
		fD = e9
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	iU = m.G1
	if co == 1 {
		goto dE
	}
	iV = 20997
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iU + iV
	pJ = m.G26
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_Format(m, pK, iU+42843, b+64)
	a = m.M
	fC = iT
	fD = e9
	goto V
dE:
	iV = 100125
	goto dF
dz:
	pO = m.G1
	bl = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bl == 0 {
		fy = i6
		fz = pO + 100125
		fA = 1
		goto aa
	}
	pP = m.G1
	cs = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cs == 0 {
		fy = bl
		fz = pP + 20997
		fA = 2
		goto aa
	}
	i7 = 0
	pQ = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	pR = Fn7976(m, pQ, 3)
	a = m.M
	if !(i7 <= pR) {
		aI = d
		aJ = i7
		aK = q
		aL = bl
		aM = r
		aN = e
		aO = bk
		aP = j
		aQ = s
		aR = 251
		aS = cs
		aT = u
		goto j
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i8 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i9
	if i9 != 0 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	ja = u
	jb = bl
	jc = bk
	jd = cs
	goto aY
cL:
	pV = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	dd = pV
	goto cM
dG:
	jQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jQ {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jR
	if jR != 0 {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = p
	r = o
	s = l
	ac = c7
	goto ab
cN:
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am != 0 {
		goto dH
	}
	jq = dd
	jr = 0
dI:
	aU = d
	aV = jq
	aW = p
	aX = o
	aY = e
	aZ = 0
	a0 = j
	a1 = l
	a2 = jn
	a3 = jr
	a4 = jm
	goto h
bk:
	jN = 252
	jO = jL
	jP = jM
	goto cO
dJ:
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < js {
		goto bl
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jt
	if jt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ju {
		goto bm
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jv
	if jv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	pY = m.G1
	pZ = m.G5
	p0 = m.G15
	if o != pZ {
		goto dK
	}
	l7 = 0
	l8 = p0
	l9 = pY + 53884
	goto aR
dH:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = dd
	pW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pX = m.G32
	if pW != pX {
		goto dL
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jo {
		au = l
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jo + 1
	au = l
bn:
	Q = m.Env.PyNumber_Add(m, am, au)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	jq = au
	jr = am
	goto dI
dL:
	jp = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if jp != 0 {
		au = jp
		goto bn
	}
	jL = am
	jM = 0
	goto bk
dK:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p2 = m.G11
	if p1 != p2 {
		goto dM
	}
	jw = m.Env.PyDict_Copy(m, o)
	a = m.M
	if jw != 0 {
		ad = jw
		goto bo
	}
	jy = 0
	jz = 252
dN:
	bq = d
	br = jy
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = jz
	goto e
bo:
	p4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(p4)+64))
	if jA == 0 {
		goto dO
	}
	p5 = m.G1
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+10430)
	a = m.M
	if p6 != 0 {
		goto aS
	}
	jB = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, p, Q, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jB != 0 {
		av = jB
		goto bp
	}
	p7 = m.G1
	p8 = m.G19
	p9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p9 != 0 {
		goto aS
	}
	l7 = ad
	l8 = p8
	l9 = p7 + 41256
	goto aR
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fc
	p3 = m.G11
	jx = Fn7744(m, p3, b+164, -2147483647, fc)
	a = m.M
	if jx != 0 {
		ad = jx
		goto bo
	}
	jy = fc
	jz = 252
	goto dN
bp:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jD {
		goto bq
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jE
	if jE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bq:
	jF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jF {
		goto br
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jG
	if jG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	qa = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[94])))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(qb)+76))
	if jI == 0 {
		goto dP
	}
	qc = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, c, jH, av)
	a = m.M
	jJ = qc
dQ:
	jK = 0
	if jK <= jJ {
		goto dG
	}
	jL = av
	jM = jK
	goto bk
dO:
	jC = m.Env.PyObject_Call(m, p, Q, ad)
	a = m.M
	if jC != 0 {
		av = jC
		goto bp
	}
	bq = d
	br = ad
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
dP:
	qd = m.Env.PyObject_SetAttr(m, c, jH, av)
	a = m.M
	jJ = qd
	goto dQ
s:
	qs = m.G5
	if e != qs {
		goto dR
	}
	qt = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[102])))
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ki == 0 {
		goto dS
	}
	qv = m.G5
	qw = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, c, kh, qv)
	a = m.M
	kj = qw
dT:
	qz = m.G5
	if 0 <= kj {
		goto l
	}
	w = d
	x = f
	y = b
	z = g
	A = qz
	B = h
	C = 257
	goto a
cD:
	qh = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[94])))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jT == 0 {
		goto dU
	}
	qj = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, c, jS)
	a = m.M
	aw = qj
dV:
	if aw != 0 {
		goto dW
	}
	de = 0
	aU = d
	aV = ae
	aW = f
	aX = g
	aY = e
	aZ = de
	a0 = de
	a1 = h
	a2 = 254
	a3 = de
	a4 = de
	goto h
dU:
	qk = m.Env.PyObject_GetAttr(m, c, jS)
	a = m.M
	aw = qk
	goto dV
dW:
	ql = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qm = m.G23
	if ql == qm {
		goto dX
	}
	bm = ae
	jY = -2147483647
	df = 0
	jZ = b9
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	qn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[103])))
	if ax == 0 {
		j7 = bm
		j8 = aw
		j9 = df
		goto dZ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0 + 1
d0:
	ay = m.Env.PyObject_Vectorcall(m, bm, jZ, jY, ax)
	a = m.M
	Fn7707(m, df)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j1 {
		goto bs
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j2
	if j2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	j3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j3 {
		goto bt
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j4
	if j4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bt:
	j5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j5 {
		goto bu
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = j6
	if j6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bu:
	if ay != 0 {
		goto d1
	}
	ff = 0
	j7 = ff
	j8 = ff
	j9 = ff
dZ:
	ka = 0
	dt = d
	du = j7
	dv = f
	dw = j8
	dx = g
	dy = e
	dz = ka
	dA = ka
	dB = h
	dC = 254
	dD = j9
	goto W
dX:
	fd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jU {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jU + 1
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jV {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = jV + 1
d3:
	jW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jW {
		goto bv
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jX
	if jX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bv:
	bm = fd
	jY = 2
	df = fe
	jZ = b + 160
	goto dY
d1:
	qo = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[94])))
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(qp)+76))
	if kc == 0 {
		goto d4
	}
	qq = m.T0[kc].(func(*base.Module, int32, int32, int32) int32)(m, c, kb, ay)
	a = m.M
	kd = qq
d5:
	ke = 0
	if ke <= kd {
		goto d6
	}
	aC = f
	aD = g
	aE = ke
	aF = ay
	aG = h
	aH = 254
	goto c
d4:
	qr = m.Env.PyObject_SetAttr(m, c, kb, ay)
	a = m.M
	kd = qr
	goto d5
d6:
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kf {
		goto s
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kg
	if kg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto s
l:
	k3 = 263
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[104])))
	an = Fn7743(m, q3)
	a = m.M
	if an == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	q5 = m.G23
	if q4 == q5 {
		goto d7
	}
	aA = an
	dl = -2147483647
	cv = 0
	dm = b9
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	k = Fn7744(m, aA, dm, dl, 0)
	a = m.M
	Fn7707(m, cv)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k8 {
		goto bw
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k9
	if k9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	if k == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q6 = m.G32
	if la == q6 {
		goto d8
	}
	q7 = m.G31
	if la != q7 {
		goto d9
	}
	lb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lb != 3 {
		cw = lb
		goto bx
	}
	lc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ld {
		fp = lc
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ld + 1
	q8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fp = q8
ea:
	do = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	le = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < le {
		lf = fp
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = le + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lf = q9
eb:
	fq = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lg <= 1073741823 {
		lo = dn
		ft = fq
		lp = do
		lq = lg
		goto by
	}
	cx = dn
	cy = fq
	cz = do
bz:
	lr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lr {
		R = cx
		F = cy
		I = cz
		goto w
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ls
	if ls == 0 {
		lz = cx
		lA = cy
		lB = cz
		lC = k
		goto bA
	}
	R = cx
	F = cy
	I = cz
w:
	rn = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[105])))
	ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(ro)+76))
	if lE == 0 {
		goto ec
	}
	rp = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, c, lD, R)
	a = m.M
	lF = rp
ed:
	lG = 0
	fu = 263
	if lF < lG {
		bq = d
		br = R
		bs = f
		bt = F
		bu = g
		bv = e
		bw = I
		bx = lG
		by = h
		bz = fu
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lH {
		goto bB
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lI
	if lI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bB:
	rr = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[106])))
	rs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(rs)+76))
	if lK == 0 {
		goto ee
	}
	rt = m.T0[lK].(func(*base.Module, int32, int32, int32) int32)(m, c, lJ, I)
	a = m.M
	lL = rt
ef:
	lM = 0
	if lM <= lL {
		goto eg
	}
	bq = d
	br = lM
	bs = f
	bt = F
	bu = g
	bv = e
	bw = I
	bx = 0
	by = h
	bz = fu
	goto e
dR:
	bn = 0
	af = m.Env.PySet_New(m, bn)
	a = m.M
	if af == bn {
		cB = bn
		cC = bn
		cD = bn
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qA = m.G31
	if kk == qA {
		goto eh
	}
	qB = m.G32
	if kk != qB {
		goto ei
	}
eh:
	kl = 0
	km = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < km {
		fh = kl
		E = e
		di = kl
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = km + 1
	kn = 0
	fh = kn
	E = e
	di = kn
bC:
	ag = fh
	ah = 0
ao:
	if di != 0 {
		goto ej
	}
	qD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	qE = m.G31
	kp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if qD != qE {
		goto ek
	}
	if kp <= ag {
		goto x
	}
	qF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(qF+ag<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(fi)))
	if kq < 1073741824 {
		ks = kq
		fk = fi
		goto bD
	}
	fl = fi
bE:
	H = fl
	dk = ag + 1
el:
	if ah == 0 {
		goto ap
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kU {
		goto ap
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kV
	if kV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	kW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kW {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kW + 1
em:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kX
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	bo = m.Env.PyObject_VectorcallMethod(m, q0, b+160, int32(-2147483647), kX)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kY {
		goto bF
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kZ
	if kZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bF:
	if bo != 0 {
		goto en
	}
	k0 = 0
eo:
	cB = E
	cC = k0
	cD = H
	goto k
dS:
	qx = m.G5
	qy = m.Env.PyObject_SetAttr(m, c, kh, qx)
	a = m.M
	kj = qy
	goto dT
ei:
	dg = 0
	dh = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dh == dg {
		cB = dg
		cC = dg
		cD = dg
		goto k
	}
	fg = 0
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(qC)+112))
	if ko == fg {
		cB = dh
		cC = fg
		cD = fg
		goto k
	}
	fh = -1
	E = dh
	di = ko
	goto bC
x:
	kv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kv {
		goto bG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kw
	if kw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bG:
	Fn7707(m, ah)
	a = m.M
	qJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[102])))
	qK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if ky == 0 {
		goto ep
	}
	qL = m.T0[ky].(func(*base.Module, int32, int32, int32) int32)(m, c, kx, af)
	a = m.M
	kz = qL
eq:
	kA = 0
	if kA <= kz {
		goto er
	}
	aC = f
	aD = g
	aE = kA
	aF = af
	aG = h
	aH = 259
	goto c
ej:
	kt = m.T0[di].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if kt != 0 {
		H = kt
		dk = ag
		goto el
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto x
	}
	qG = m.G27
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = Fn7782(m, ku, qH)
	a = m.M
	if qI != 0 {
		goto es
	}
	cB = E
	cC = 0
	cD = ah
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(fk))) = ks + 1
	fl = fk
	goto bE
ek:
	if kp <= ag {
		goto x
	}
	fj = *(*int32)(unsafe.Add(a, uint32(E+16+ag<<2)))
	kr = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kr {
		fl = fj
		goto bE
	}
	ks = kr
	fk = fj
	goto bD
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ep:
	qM = m.Env.PyObject_SetAttr(m, c, kx, af)
	a = m.M
	kz = qM
	goto eq
er:
	kB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kB {
		goto bH
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kC
	if kC != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bH:
	qN = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[102])))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qO)+72))
	if kE == 0 {
		goto et
	}
	qP = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	az = qP
eu:
	if az != 0 {
		goto ev
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 260
	goto a
et:
	qQ = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	az = qQ
	goto eu
ev:
	kF = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[100])))
	kG = m.Env.PySequence_Contains(m, az, qS)
	a = m.M
	if !(kF <= kG) {
		aC = f
		aD = g
		aE = kF
		aF = az
		aG = h
		aH = 260
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		goto bI
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bI:
	if kG != 1 {
		goto l
	}
	qT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[102])))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if kK == 0 {
		goto ew
	}
	qV = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, c, kJ)
	a = m.M
	G = qV
ex:
	kL = 261
	if G == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kM {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kM + 1
ey:
	kN = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	dj = m.Env.PyObject_VectorcallMethod(m, qY, b+160, int32(-2147483646), int32(0))
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kO {
		goto aq
	}
	fm = kO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		kQ = fm
		goto ez
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aq
	}
	kQ = kP
ez:
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kR
	if kR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	if dj == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kS {
		goto l
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kT
	if kT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto l
ew:
	qW = m.Env.PyObject_GetAttr(m, c, kJ)
	a = m.M
	G = qW
	goto ex
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k1 {
		ag = dk
		ah = H
		goto ao
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k2
	if k2 != 0 {
		ag = dk
		ah = H
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ag = dk
	ah = H
	goto ao
en:
	q1 = m.Env.PySet_Add(m, af, bo)
	a = m.M
	if q1 == 0 {
		goto eA
	}
	k0 = bo
	goto eo
d7:
	ct = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k4 + 1
eB:
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k5 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = k5 + 1
eC:
	fn = 2
	fo = b + 160
	k6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k6 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k7
	if k7 != 0 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aA = ct
	dl = fn
	cv = cu
	dm = fo
	goto an
ar:
	lY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lY {
		goto bJ
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ
	if lZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bJ:
	l4 = 263
	fx = 0
	rz = Fn7977(m)
	a = m.M
	if rz == fx {
		goto eD
	}
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
bA:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	R = lz
	F = lA
	I = lB
	goto w
eE:
	lt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lt {
		goto bK
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lu
	if lu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bK:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ri)+112))
	aB = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aB != 0 {
		goto eF
	}
	lv = 0
	fv = rh + 20997
	ds = lv
	fw = lv
	goto ar
bL:
	aC = f
	aD = g
	aE = 0
	aF = k
	aG = h
	aH = 263
	goto c
d9:
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto eE
	}
	goto bL
by:
	*(*int32)(unsafe.Add(a, uint32(ft))) = lq + 1
	cx = lo
	cy = ft
	cz = lp
	goto bz
eG:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ll {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ll + 1
eH:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	lm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lm {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lm + 1
eI:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ln = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741824 <= ln {
		cx = dp
		cy = fs
		cz = dq
		goto bz
	}
	lo = dp
	ft = fs
	lp = dq
	lq = ln
	goto by
bx:
	if cw < 4 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ra = m.G1
	rb = m.G26
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+99663, b)
	a = m.M
	goto bL
d8:
	lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lh == 3 {
		goto eG
	}
	cw = lh
	goto bx
eJ:
	fr = 0
	li = 263
	if cw < fr {
		aC = f
		aD = g
		aE = fr
		aF = k
		aG = h
		aH = li
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	lj = m.G1
	if cw == 1 {
		goto eK
	}
	lk = 20997
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lj + lk
	re = m.G26
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, lj+42843, b+16)
	a = m.M
	aC = f
	aD = g
	aE = fr
	aF = k
	aG = h
	aH = li
	goto c
eK:
	lk = 100125
	goto eL
eF:
	rj = m.G1
	bp = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bp == 0 {
		fv = rj + 100125
		ds = 0
		fw = 1
		goto ar
	}
	rk = m.G1
	cA = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cA == 0 {
		fv = rk + 20997
		ds = bp
		fw = 2
		goto ar
	}
	lw = 0
	rl = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rm = Fn7976(m, rl, 3)
	a = m.M
	if !(lw <= rm) {
		aI = d
		aJ = aB
		aK = f
		aL = cA
		aM = g
		aN = e
		aO = bp
		aP = lw
		aQ = h
		aR = 263
		aS = v
		aT = 0
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lx {
		R = aB
		F = cA
		I = bp
		goto w
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ly
	if ly != 0 {
		R = aB
		F = cA
		I = bp
		goto w
	}
	lz = aB
	lA = cA
	lB = bp
	lC = v
	goto bA
ec:
	rq = m.Env.PyObject_SetAttr(m, c, lD, R)
	a = m.M
	lF = rq
	goto ed
ee:
	ru = m.Env.PyObject_SetAttr(m, c, lJ, I)
	a = m.M
	lL = ru
	goto ef
eg:
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lN {
		goto bM
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lO
	if lO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	rv = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[110])))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rw)+76))
	if lQ == 0 {
		goto eM
	}
	rx = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, c, lP, F)
	a = m.M
	lR = rx
eN:
	lS = 0
	if lR < lS {
		fE = d
		fF = lS
		fG = f
		fH = F
		fI = g
		fJ = e
		fK = h
		fL = fu
		goto T
	}
	lT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lT {
		goto bN
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lU
	if lU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	lV = m.G5
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < lW {
		bV = d
		bW = f
		t = b
		bX = lV
		bY = g
		cP = e
		bZ = h
		goto aA
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = lW + 1
	bV = d
	bW = f
	t = b
	bX = lX
	bY = g
	cP = e
	bZ = h
	goto aA
eM:
	ry = m.Env.PyObject_SetAttr(m, c, lP, F)
	a = m.M
	lR = ry
	goto eN
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	rA = m.G1
	rB = m.G26
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+42843, b+32)
	a = m.M
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b7, j7, b, i, db, j8, S, bo, T, b8, dc, dd, b9, de, j9, df int32
	var ka, kb, bp, ca, dg, kc, dh, di, dj, cb, dk, kd, dl, ke, aK, dm int32
	var kf, kg, kh, ki, kj, kk, kl, dn, do, cc, km, bq, kn, dp, dq, dr int32
	var cd, ds, ko, dt, ce, du, kp, aL, dv, kq, kr, ks, kt, ku, kv, kw int32
	var dw, dx, dy, dz, dA, f, dB, kx, ky, kz, a5, kA, dC, kB, kC, cf int32
	var kD, dD, U, kE, kF, kG, kH, kI, br, dE, dF, kJ, dG, kK, bs, cg int32
	var dH, dI, dJ, dK, a6, dL, ch, ci, cj, kL, kM, dM, dN, kN, ck, kO int32
	var dO, V, kP, kQ, kR, kS, kT, bt, dP, dQ, kU, kV, kW, kX, kY, dR int32
	var kZ, k0, k1, k2, k3, dS, k4, k5, k6, k7, W, k8, k9, la, lb, lc int32
	var bu, dT, dU, cl, cm, al, dV, ld, le, am, aM, dW, lf, lg, lh, li int32
	var lj, lk, ll, dX, dY, dZ, d0, d1, d2, lm, d3, ln, lo, lp, an, d4 int32
	var lq, lr, ls, d5, d6, d7, d8, d9, cn, lt, a7, ea, a8, eb, ec, lu int32
	var aN, ed, ee, ef, lv, lw, lx, ly, lz, co, lA, c, eg, eh, lB, ei int32
	var lC, cp, lD, a9, ej, ek, lE, lF, lG, el, cq, X, lH, lI, lJ, lK int32
	var em, en, eo, ep, eq, er, lL, es, lM, et, eu, lN, lO, ev, lP, ew int32
	var lQ, ex, lR, lS, bv, d, e, ey, w, lT, cr, ay, lU, ez, cs, eA int32
	var ct, eB, lV, Y, g, h, eC, eD, lW, lX, lY, eE, eF, eG, eH, eI int32
	var lZ, cu, l5, ba, eJ, eK, l6, l7, l8, cv, ao, eL, l9, cw, ma, bb int32
	var eM, eN, mb, mc, md, eO, Z, me, eP, mf, eQ, mg, mh, C, eR, eS int32
	var eT, eU, mi, mj, eV, bc, eW, cx, eX, eY, eZ, bw, mk, ml, bx, by int32
	var e0, e1, e2, e3, aO, bd, e4, e5, be, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, mm, cy, mn, bf, fg, fh, mo, mp, mq, fi, aa, mr, ms int32
	var bz, cz, fj, fk, fl, fm, bg, fn, fo, fp, mt, bA, fq, fr, fs, ft int32
	var fu, bB, fv, fw, ap, mu, cA, az, mv, fx, cB, fy, cC, fz, mw, aq int32
	var q, o, fA, mx, cD, my, bh, fB, fC, mz, mA, mB, cE, ar, mC, fD int32
	var mD, fE, mE, mF, L, fF, fG, mG, mH, bC, cF, fH, fI, fJ, fK, bi int32
	var N, fL, fM, mI, as, fN, fO, fP, fQ, fR, fS, fT, fU, fV, cG, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, bD, f6, f7, f8, f9, ga, bE int32
	var gb, gc, p, bF, gd, ge, gf, gg, mJ, bj, aA, at, mK, gh, mL, mM int32
	var mN, mO, mP, cH, gi, cI, gj, mQ, gk, cJ, gl, mR, mS, cK, gm, D int32
	var gn, mT, mU, mV, gp, gq, mW, gr, mX, mY, mZ, gs, gt, m0, m1, m2 int32
	var aP, m3, m4, aB, gu, m5, m6, bG, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, bH, gG, gH, gI, bI, gJ, gK, gL, bJ, bK, gM, gN, m7 int32
	var gO, aC, au, m8, gP, m9, na, nb, nc, nd, cL, gQ, cM, gR, ne, gS int32
	var cN, gT, nf, ng, cO, bL, nh, cP, ni, bk, gU, gV, nj, nk, nl, gW int32
	var ab, nm, gX, nn, gY, no, np, E, cQ, gZ, g0, g1, nq, nr, bM, O int32
	var g2, cR, g3, g4, g5, ns, nt, nu, nv, g6, g7, g8, g9, ha, hb, bN int32
	var nw, nx, av, ny, hc, nz, hd, nA, nB, F, he, hf, hg, nC, nD, aQ int32
	var P, hh, cS, hi, hj, hk, nE, nF, nG, nH, hl, hm, hn, ho, hp, hq int32
	var aR, hr, nI, nJ, nK, nL, nM, nN, nO, hs, ht, hu, hv, Q, hw, nP int32
	var nQ, nR, hx, hy, nS, hz, nT, nU, nV, hA, hB, nW, nX, nY, aS, nZ int32
	var n0, aD, hC, n1, n2, bO, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, n3, hO, n4, n5, bl, hP, hQ, bP, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, n6, h4, n7, cT, h5, h6, cU, h7, h8, cV int32
	var h9, ia, ib, ic, bQ, id, ie, ig, ih, n8, ii, n9, ij, oa, ob, oc int32
	var od, oe, aT, ik, il, im, aU, aV, in, j, k, l, n, aW, aX, aY int32
	var aZ, a0, io, bR, ip, iq, ir, is, it, iu, bS, bT, iv, iw, ix, iy int32
	var ac, ad, ae, af, ag, bU, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, R, bV, iK, iL, iM, bW, iN, iO, iP, cW, of, aE, aw, og, iQ int32
	var oh, oi, oj, ok, ol, cX, iR, cY, iS, om, iT, cZ, iU, on, oo, c0 int32
	var iV, op, c1, oq, aF, ax, or, iW, os, ot, ou, ov, ow, c2, iX, c3 int32
	var iY, ox, iZ, c4, i0, oy, oz, c5, i1, a1, i2, oA, oB, oC, oD, oE int32
	var oF, oG, i3, i4, oH, i5, oI, c6, i6, i7, c7, i8, i9, c8, ja, jb int32
	var jc, bX, jd, je, jf, jg, jh, oJ, ji, oK, jj, oL, jk, jl, jm, jn int32
	var oM, jo, a2, bY, bZ, oN, oO, b0, jp, jq, jr, js, jt, ju, c9, G int32
	var jv, b1, jw, jx, jy, jz, jA, jB, oP, da, jC, b2, jD, jE, jF, b3 int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, x, y, z, A, jQ, jR int32
	var jS, jT, ah, ai, H, B, I, J, K, b4, jU, jV, aG, aj, aH, aI int32
	var aJ, b5, jW, jX, b6, jY, jZ, j0, r, s, t, u, v, j1, j2, j3 int32
	var j4, a3, ak, a4, j5, j6 int32
	var oQ, oR, bm, bn float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kh, ks, kz, lh, lp, ls, lz, lY, mV, mZ, m2, nK, nR, nV, nY, oC
	_ = oO
	b7 = 0
	j7 = m.G0
	b = j7 - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b7
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	db = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = db + 1
bT:
	j8 = m.G66
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(j8)))
	if S == bo {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if T != 0 {
		goto bU
	}
	b8 = S
bV:
	if b8 == 0 {
		goto bW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b8)+128))
	if dc != bo {
		b8 = dc
		goto bV
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aK != 0 {
		goto bX
	}
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dm + 63963
	kf = m.G16
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dm+54049, b)
	a = m.M
t:
	ah = 0
	ai = 978
f:
	H = l4
	B = b
	I = 0
	J = ah
	K = ai
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+300))
	if b4 == 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jU {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jV
	if jV != 0 {
		aG = H
		aj = B
		aH = I
		aI = J
		aJ = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	aG = H
	aj = B
	aH = I
	aI = J
	aJ = K
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)+296))
	if b5 == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jW {
		goto B
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jX
	if jX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+292))
	if b6 == 0 {
		goto C
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto C
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
C:
	j0 = m.G1
	Fn8917(m, j0+65239, aJ, j0+2374)
	a = m.M
	r = 0
	s = aG
	t = aj
	u = aH
	v = aI
d:
	if u == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if v == 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j3 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j4
	if j4 != 0 {
		a3 = r
		ak = s
		a4 = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a3 = r
	ak = s
	a4 = t
q:
	if ak == 0 {
		goto E
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j5 {
		goto E
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j6
	if j6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
E:
	m.G0 = a4 + 304
	return a3
aB:
	ah = jT
	ai = 978
	goto f
u:
	ah = 0
	ai = 984
	goto f
c:
	jQ = m.G5
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < jR {
		r = jQ
		s = x
		t = y
		u = z
		v = A
		goto d
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = jR + 1
	r = jS
	s = x
	t = y
	u = z
	v = A
	goto d
aC:
	if dA == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if f != 0 {
		goto bY
	}
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB + 56238
	kx = m.G16
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, dB+54049, b+208)
	a = m.M
	goto t
F:
	dz = 0
	x = l4
	y = b
	z = dz
	A = dz
	goto c
G:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aL != 0 {
		goto bZ
	}
	dv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv + 13880
	kq = m.G16
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, dv+54049, b+240)
	a = m.M
	ah = 0
	ai = 1032
	goto f
b0:
	ce = S
b1:
	if ce == 0 {
		goto b2
	}
	du = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if du != bq {
		ce = du
		goto b1
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dr < 1 {
		goto G
	}
	cd = T + 16
	ds = dr
b3:
	ko = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ko == dq {
		goto F
	}
	dt = ds + -1
	if dt == 0 {
		goto G
	}
	cd = cd + 4
	ds = dt
	goto b3
b4:
	if T == 0 {
		goto b0
	}
	dq = bq
	goto aD
b5:
	kn = m.G62
	dp = *(*int32)(unsafe.Add(a, uint32(kn)))
	if S != dp {
		dq = dp
		goto aD
	}
	goto F
aE:
	cc = 0
	km = m.G62
	bq = *(*int32)(unsafe.Add(a, uint32(km)))
	if S != bq {
		goto b4
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
b6:
	ke = m.G21
	if bp != ke {
		goto aE
	}
	goto e
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dj < 1 {
		goto b5
	}
	cb = T + 16
	dk = dj
b7:
	kd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if kd == di {
		goto e
	}
	dl = dk + -1
	if dl == 0 {
		goto aE
	}
	cb = cb + 4
	dk = dl
	goto b7
b8:
	kc = m.G61
	dh = *(*int32)(unsafe.Add(a, uint32(kc)))
	if S == dh {
		goto e
	}
	di = dh
	goto aF
aG:
	kb = m.G61
	bp = *(*int32)(unsafe.Add(a, uint32(kb)))
	if S == bp {
		goto e
	}
	if T != 0 {
		di = bp
		goto aF
	}
	ca = S
b9:
	if ca == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if dg != bp {
		ca = dg
		goto b9
	}
	goto e
bW:
	ka = m.G21
	if bo == ka {
		goto e
	}
	goto aG
bU:
	dd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dd < 1 {
		goto b8
	}
	b9 = T + 16
	de = dd
ca:
	j9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if j9 == bo {
		goto e
	}
	df = de + -1
	if df == 0 {
		goto aG
	}
	b9 = b9 + 4
	de = df
	goto ca
bX:
	ki = m.G9
	if aK == ki {
		goto aH
	}
	kj = m.G10
	if aK == kj {
		goto aH
	}
	kk = m.G5
	if aK != kk {
		goto cb
	}
aH:
	kl = m.G9
	dA = base.B2i32(aK == kl)
	goto aC
cb:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if dn <= do {
		dA = do
		goto aC
	}
	jT = dn
	goto aB
b2:
	kp = m.G21
	if bq != kp {
		goto G
	}
	x = l4
	y = b
	z = 0
	A = cc
	goto c
bZ:
	kt = m.G9
	if aL == kt {
		goto aI
	}
	ku = m.G10
	if aL == ku {
		goto aI
	}
	kv = m.G5
	if aL != kv {
		goto cc
	}
aI:
	kw = m.G9
	dy = base.B2i32(aL == kw)
cd:
	if dy != 0 {
		goto F
	}
	Fn9150(m)
	a = m.M
	ah = 0
	ai = 1033
	goto f
cc:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if dw <= dx {
		dy = dx
		goto cd
	}
	ah = dw
	ai = 1032
	goto f
a:
	lm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lm != 0 {
		goto ce
	}
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d3 + 55222
	ln = m.G16
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, d3+54049, b+16)
	a = m.M
	goto u
bY:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kA = m.G34
	if a5 != kA {
		goto cf
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kB = m.G34
	if dC != kB {
		goto cg
	}
	oQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	oR = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(oQ, oR) != 0 {
		goto a
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aM != 0 {
		goto ch
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dW + 13880
	lf = m.G16
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, dW+54049, b+224)
	a = m.M
	ah = 0
	ai = 979
	goto f
h:
	if am == 0 {
		goto a
	}
	goto g
ci:
	ld = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	le = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = base.B2i32(ld-le == 0)
	goto h
k:
	dV = 0
	if al < dV {
		jT = dV
		goto aB
	}
	am = al
	goto h
H:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	al = cm
	goto k
n:
	W = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if W == 0 {
		goto t
	}
	k8 = m.G9
	if W == k8 {
		goto aJ
	}
	k9 = m.G10
	if W == k9 {
		goto aJ
	}
	la = m.G5
	if W != la {
		goto cj
	}
aJ:
	lb = m.G9
	bu = base.B2i32(W == lb)
ck:
	dT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dT {
		al = bu
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dU
	if dU != 0 {
		al = bu
		goto k
	}
	cl = W
	cm = bu
	goto H
cf:
	kJ = m.G12
	if a5 != kJ {
		goto cl
	}
	if l1 == f {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kK = m.G12
	if dG != kK {
		goto cm
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs != cg {
		goto cn
	}
	a6 = int32(uint32(bs) >> 3)
co:
	if a6 == 0 {
		goto g
	}
	if a6 == 1 {
		goto ci
	}
	dL = a6<<2 + 8
	ch = f + dL
	ci = a6
	cj = l1 + dL
cp:
	kL = *(*int32)(unsafe.Add(a, uint32(cj)))
	kM = *(*int32)(unsafe.Add(a, uint32(ch)))
	dM = kL - kM
	if uint32(ci) < 2 {
		goto cq
	}
	dN = -4
	if dM == 0 {
		ch = ch + dN
		ci = ci + -1
		cj = cj + dN
		goto cp
	}
cq:
	am = base.B2i32(dM == 0)
	goto h
cg:
	kC = m.G12
	if dC != kC {
		goto n
	}
	bm = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto cr
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(bm, base.F64_convert_i32_s(kD*(1-cf&3))) != 0 {
		goto a
	}
	goto g
cr:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bm)<<1) {
		goto a
	}
	dD = cf & 3
	if base.F64_ge(bm, float64(0)) == 0 {
		goto cs
	}
	if 1 < uint32(dD) {
		goto a
	}
	if base.F64_lt(bm, float64(1.073741824e+09)) != 0 {
		goto a
	}
ct:
	U = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if U == 0 {
		goto t
	}
	kE = m.G9
	if U == kE {
		goto aK
	}
	kF = m.G10
	if U == kF {
		goto aK
	}
	kG = m.G5
	if U != kG {
		goto cu
	}
aK:
	kH = m.G9
	br = base.B2i32(U == kH)
cv:
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		al = br
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF == 0 {
		cl = U
		cm = br
		goto H
	}
	al = br
	goto k
cs:
	if dD == 0 {
		goto a
	}
	if base.F64_gt(bm, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ct
cu:
	kI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	br = kI
	goto cv
cl:
	kU = m.G14
	if a5 != kU {
		goto cw
	}
	if l1 == f {
		goto g
	}
	kV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kW = m.G14
	if kV != kW {
		goto n
	}
	kX = m.Env.PyUnicode_Equal(m, l1, f)
	a = m.M
	am = base.B2i32(kX != 0)
	goto h
cm:
	kN = m.G34
	if dG != kN {
		goto n
	}
	bn = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(ck) {
		goto cx
	}
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(bn, base.F64_convert_i32_s(kO*(1-ck&3))) != 0 {
		goto g
	}
	goto a
cn:
	dH = 3
	dI = bs & dH
	if dI != cg&dH {
		goto a
	}
	dJ = 3
	dK = int32(uint32(bs) >> (uint(dJ) % 32))
	if base.B2i32(dK-int32(uint32(cg)>>(uint(dJ)%32)) != 0)&base.B2i32(dI != 1) != 0 {
		goto a
	}
	a6 = dK
	goto co
cx:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bn)<<1) {
		goto a
	}
	dO = ck & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cy
	}
	if 1 < uint32(dO) {
		goto a
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		goto a
	}
cz:
	V = m.Env.PyObject_RichCompare(m, l1, f, int32(2))
	a = m.M
	if V == 0 {
		goto t
	}
	kP = m.G9
	if V == kP {
		goto aL
	}
	kQ = m.G10
	if V == kQ {
		goto aL
	}
	kR = m.G5
	if V != kR {
		goto cA
	}
aL:
	kS = m.G9
	bt = base.B2i32(V == kS)
cB:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		al = bt
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ == 0 {
		cl = V
		cm = bt
		goto H
	}
	al = bt
	goto k
cy:
	if dO == 0 {
		goto a
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cz
cA:
	kT = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	bt = kT
	goto cB
cw:
	kY = m.G13
	if a5 != kY {
		goto cC
	}
	if l1 == f {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G13
	if dR != kZ {
		goto cD
	}
	k0 = Fn9151(m, l1, f)
	a = m.M
	am = k0
	goto h
cC:
	k3 = m.G36
	if a5 != k3 {
		goto n
	}
	if l1 == f {
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k4 = m.G36
	if dS != k4 {
		goto cE
	}
	k5 = Fn9153(m, l1, f)
	a = m.M
	am = k5
	goto h
cD:
	k1 = m.G36
	if dR != k1 {
		goto n
	}
	k2 = Fn9152(m, l1, f)
	a = m.M
	am = k2
	goto h
cE:
	k6 = m.G13
	if dS != k6 {
		goto n
	}
	k7 = Fn9154(m, l1, f)
	a = m.M
	am = k7
	goto h
cj:
	lc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bu = lc
	goto ck
ch:
	li = m.G9
	if aM == li {
		goto aM
	}
	lj = m.G10
	if aM == lj {
		goto aM
	}
	lk = m.G5
	if aM != lk {
		goto cF
	}
aM:
	ll = m.G9
	dZ = base.B2i32(aM == ll)
cG:
	if dZ == 0 {
		goto cH
	}
	d0 = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		a3 = d0
		ak = l4
		a4 = b
		goto q
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = d1 + 1
	a3 = d2
	ak = l4
	a4 = b
	goto q
cF:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto cG
	}
	ah = dX
	ai = 979
	goto f
cH:
	Fn9150(m)
	a = m.M
	ah = 0
	ai = 981
	goto f
ce:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if an == 0 {
		d4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d4 + 56238
		lq = m.G16
		lr = *(*int32)(unsafe.Add(a, uint32(lq)))
		ls = m.Env.PyErr_Format(m, lr, d4+54049, b+32)
		a = m.M
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = an
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d5 + 1
cI:
	d6 = m.Env.PyObject_Size(m, an)
	a = m.M
	if d6 == -1 {
		goto u
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d7 {
		goto aN
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d8
	if d8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aN:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d9)+56))
	if cn == 0 {
		goto aO
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if lt == 0 {
		goto aO
	}
	a7 = m.Env.PyLong_FromSsize_t(m, d6)
	a = m.M
	if a7 == 0 {
		goto I
	}
	ea = m.G5
	a8 = m.Env.PySlice_New(m, a7, ea, ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aP:
	if a8 == 0 {
		goto I
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aN = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, l1, a8)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		goto aQ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ee
	if ee != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aN
	if aN == 0 {
		ef = 0
		aG = l4
		aj = b
		aH = ef
		aI = ef
		aJ = 984
		goto m
	}
	lA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9066(m, lA, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eg {
		goto aR
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eh
	if eh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lB = m.G5
	if l4 == lB {
		goto cJ
	}
	ei = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[111])))
	cp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[112])))
	lD = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lC, cp, lD)
	a = m.M
	if a9 == 0 {
		goto cK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ej {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ej + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a9
	X = a9
cM:
	lH = m.G9
	if X == lH {
		goto aS
	}
	lI = m.G10
	if X == lI {
		goto aS
	}
	lJ = m.G5
	if X != lJ {
		goto cN
	}
aS:
	lK = m.G9
	eo = base.B2i32(X == lK)
cO:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aT
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if eo != 0 {
		goto cP
	}
cJ:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cQ:
	lL = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < es {
		goto cR
	}
	lM = m.G5
	*(*int32)(unsafe.Add(a, uint32(lM))) = es + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	lN = m.G5
	d = lN
	e = l1
J:
	ey = b + 260
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cr = lT
cS:
	ay = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ay == 0 {
		goto cT
	}
	lU = m.G5
	if ay != lU {
		goto cU
	}
cT:
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if ez != 0 {
		cr = ez
		goto cS
	}
	cs = 0
	Y = cs
	g = cs
	h = cs
cV:
	eC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if eC != 0 {
		goto cW
	}
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD + 56238
	lW = m.G16
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, eD+54049, b+80)
	a = m.M
	eG = 0
cX:
	bS = 995
	bT = eG
K:
	iv = 0
	iw = bS
	ix = bT
cY:
	iy = 0
	ac = iv
	ad = iw
	ae = ix
	af = iy
	ag = iy
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bU == 0 {
		goto L
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto L
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iB
	if ag == iB {
		goto M
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iC {
		goto M
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iD
	if iD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	if af == 0 {
		goto N
	}
	iE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iE {
		goto N
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iF
	if iF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto O
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if ae == 0 {
		R = ad
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		R = ad
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iJ
	if iJ != 0 {
		R = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
v:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bV == 0 {
		goto P
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iK {
		goto P
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iL
	if iL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
P:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	bW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bW == iM {
		goto Q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iN {
		goto Q
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iO
	if iO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Q:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	cW = *(*int32)(unsafe.Add(a, uint32(w)+88))
	of = m.G62
	if cW == iP {
		G = R
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(of)))
	if aE != aw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
	b2 = cW
c0:
	jD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jD {
		goto R
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jE
	if jE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	jF = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = Y
	if b3 == 0 {
		goto S
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jG {
		goto S
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jH
	if jH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
S:
	if g == 0 {
		goto T
	}
	jI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jI {
		goto T
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jJ
	if jJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jK {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jL
	if jL != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
c1:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = jM
	y = jN
	z = jO
	A = jP
	goto c
I:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = co
	aG = l4
	aj = b
	aH = co
	aI = co
	aJ = 984
	goto m
aO:
	lv = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = m.G1
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_Format(m, ly, lw+58385, b+48)
	a = m.M
	goto I
cP:
	lO = m.G5
	if l3 != lO {
		goto c2
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ev <= 1073741823 {
		goto c3
	}
	d = l4
	e = l1
	goto J
cK:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aV
	}
	lE = m.G18
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.Env.PyErr_GivenExceptionMatches(m, ek, lF)
	a = m.M
	if lG != 0 {
		goto c4
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = el
	H = l4
	B = b
	I = c
	J = el
	K = 987
	goto j
aV:
	cq = Fn8930(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cq
	if cq != 0 {
		X = cq
		goto cM
	}
	H = l4
	B = b
	I = c
	J = 0
	K = 987
	goto j
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cN:
	em = 0
	en = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if em <= en {
		eo = en
		goto cO
	}
	H = l4
	B = b
	I = c
	J = em
	K = 987
	goto j
c2:
	lP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[113])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ex == 0 {
		goto c5
	}
	lR = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, l3, ew)
	a = m.M
	bv = lR
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bv
	if bv != 0 {
		goto c7
	}
	aG = l4
	aj = b
	aH = c
	aI = 0
	aJ = 992
	goto m
c3:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ev + 1
	d = l4
	e = l1
	goto J
c5:
	lS = m.Env.PyObject_GetAttr(m, l3, ew)
	a = m.M
	bv = lS
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	d = l4
	e = bv
	goto J
cU:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eA + 1
c8:
	ct = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eB {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB + 1
c9:
	lV = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	Y = ay
	g = ct
	h = lV
	goto cV
aW:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = jC
	if da == jC {
		goto R
	}
	b2 = da
	goto c0
aX:
	oP = *(*int32)(unsafe.Add(a, uint32(w)+88))
	da = oP
	goto aW
i:
	jv = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = Y
	if b1 == 0 {
		goto U
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jw {
		goto U
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jx
	if jx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jy {
		goto V
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jz
	if jz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if h == 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jA {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jB
	if jB != 0 {
		H = d
		B = b
		I = c
		J = e
		K = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = d
	B = b
	I = c
	J = e
	K = G
	goto j
da:
	jo = m.Env.PyThreadState_Get(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bZ == 0 {
		goto aY
	}
	oN = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if oN == a2 {
		goto aY
	}
	oO = m.Env.PyException_SetTraceback(m, bZ, a2)
	a = m.M
aY:
	b0 = *(*int32)(unsafe.Add(a, uint32(jo)+88))
	*(*int32)(unsafe.Add(a, uint32(jo)+88)) = bZ
	if b0 == 0 {
		goto W
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jp {
		goto W
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jq
	if jq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if bY == 0 {
		goto X
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jr {
		goto X
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = js
	if js != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
X:
	if a2 == 0 {
		goto Y
	}
	jt = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jt {
		goto Y
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ju
	if ju != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c9
	G = 1028
	goto i
aZ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	oM = m.G5
	r = oM
	s = jk
	t = jl
	u = jm
	v = jn
	goto d
db:
	if eF == 0 {
		goto a0
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eH
	eI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[111])))
	cu = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[114])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, cu, l5)
	a = m.M
	if ba == eH {
		goto dc
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eJ + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	ao = ba
de:
	eL = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[111])))
	cw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[115])))
	ma = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cw, ma)
	a = m.M
	if bb == 0 {
		goto df
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eM {
		Z = bb
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eM + 1
	Z = bb
a1:
	me = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[116])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eQ == 0 {
		goto dg
	}
	mg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	C = mg
dh:
	eR = 998
	if C != 0 {
		goto di
	}
	iv = Z
	iw = eR
	ix = 0
	goto cY
cW:
	eE = 0
	eF = Fn9051(m, l1, eC)
	a = m.M
	if eE <= eF {
		goto db
	}
	eG = eE
	goto cX
a2:
	bS = 998
	bT = 0
	goto K
a3:
	bS = 999
	bT = 0
	goto K
Z:
	io = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = aq
	if bR == 0 {
		goto aa
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ip {
		goto aa
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iq
	if iq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto ab
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = is
	if is != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	if q == 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iu
	if iu != 0 {
		ac = aW
		ad = aX
		ae = aY
		af = aZ
		ag = a0
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ac = aW
	ad = aX
	ae = aY
	af = aZ
	ag = a0
	goto r
b:
	aW = j
	aX = k
	aY = l
	aZ = n
	a0 = 0
	goto Z
o:
	in = 0
	j = aU
	k = aV
	l = in
	n = in
	goto b
a4:
	im = 0
	j = p
	k = 1015
	l = im
	n = im
	goto b
a5:
	il = 0
	j = il
	k = ik
	l = bM
	n = il
	goto b
a6:
	if h3 == 0 {
		goto dj
	}
	n6 = m.G5
	h4 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < h4 {
		goto dk
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = h4 + 1
dk:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	h5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h5 {
		goto a7
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h6
	if h6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	h7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < h9 {
		goto a9
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ia
	if ia != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
a9:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	Fn8919(m, ap, o, aq, q)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = Y
	if bQ == ib {
		goto ac
	}
	id = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < id {
		goto ac
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ie
	if ie != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ig {
		goto ad
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ih
	if ih != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	n8 = m.G5
	if h == 0 {
		r = n8
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)))
	n9 = m.G5
	if 1073741823 < ii {
		r = n9
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ij
	oa = m.G5
	if ij == 0 {
		jk = d
		jl = b
		jm = c
		jn = e
		goto aZ
	}
	r = oa
	s = d
	t = b
	u = c
	v = e
	goto d
l:
	if g == 0 {
		goto ae
	}
	hX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hX {
		goto ae
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hY
	if hY != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto af
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	if h == 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h2
	if h2 != 0 {
		x = d
		y = b
		z = c
		A = e
		goto c
	}
	jM = d
	jN = b
	jO = c
	jP = e
	goto c1
ba:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
s:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = aq
	if bP == hP {
		goto ag
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hR {
		goto ag
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hS
	if hS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		goto ah
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hU
	if hU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if q == 0 {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hV {
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		goto l
	}
	goto ba
bb:
	ha = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ha {
		goto bc
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hb
	if hb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bc:
	if g9 == 0 {
		goto bd
	}
	bN = 1016
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[115])))
	av = Fn8909(m, nx)
	a = m.M
	if av == 0 {
		ik = bN
		goto a5
	}
	ny = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[116])))
	nz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if hd == 0 {
		goto dl
	}
	nA = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, av, hc)
	a = m.M
	F = nA
dm:
	if F != 0 {
		goto dn
	}
	j = av
	k = bN
	l = bM
	n = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	R = 998
	goto v
a0:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fe
	ff = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[111])))
	cy = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[117])))
	mn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cy, mn)
	a = m.M
	if bf == fe {
		goto do
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fg {
		aa = bf
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fg + 1
	aa = bf
be:
	mr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ms = m.G23
	if mr == ms {
		goto dp
	}
	bg = aa
	fn = -2147483645
	fo = 0
	fp = b + 256 | 4
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fo
	mt = Fn8911(m, bg, fp, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mt
	bA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bA == 0 {
		goto aj
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fq {
		goto aj
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fr
	if fr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aj:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ft {
		goto bf
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fu
	if fu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bB != 0 {
		goto dr
	}
	bS = 999
	bT = fs
	goto K
dc:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto ds
	}
	l6 = m.G18
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, eK, l7)
	a = m.M
	if l8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	cv = Fn8930(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cv
	if cv == 0 {
		goto ai
	}
	ao = cv
	goto de
df:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto dt
	}
	mb = m.G18
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, eN, mc)
	a = m.M
	if md == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	eO = Fn8930(m, cw)
	a = m.M
	if eO == 0 {
		goto a2
	}
	Z = eO
	goto a1
dg:
	mh = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	C = mh
	goto dh
di:
	eS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eS {
		goto bg
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eT
	if eT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eU + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = C
	eV = 0
	bc = m.Env.PyObject_VectorcallMethod(m, mj, b+256, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		goto ak
	}
	cx = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		eY = cx
		goto dv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto ak
	}
	eY = eX
dv:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	bw = 0
	if bc == bw {
		ac = bw
		ad = eR
		ae = eV
		af = bw
		ag = bw
		goto r
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ml = m.G23
	if mk == ml {
		goto dw
	}
	aO = 0
	bd = ao
	e4 = -2147483646
	e5 = ey
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aO
	be = Fn8911(m, bd, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = be
	if aO == 0 {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto al
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto bh
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bh:
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto bi
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bi:
	if be == 0 {
		goto ai
	}
	fc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fc {
		goto bj
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fd
	if fd != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	goto a0
dw:
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e0 + 1
dy:
	e1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e1 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e1 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = by
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		goto bk
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e3
	if e3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bk:
	aO = bx
	bd = by
	e4 = 3
	e5 = b + 256
	goto dx
do:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto dA
	}
	mo = m.G18
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fh, mp)
	a = m.M
	if mq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	fi = Fn8930(m, cy)
	a = m.M
	if fi == 0 {
		goto a3
	}
	aa = fi
	goto be
dp:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bz
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fj {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fj + 1
dB:
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fk {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fk + 1
dC:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto bl
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	bg = cz
	fn = 4
	fo = bz
	fp = b + 256
	goto dq
dr:
	fv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fv {
		goto bm
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fw
	if fw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	cA = mu
dD:
	az = *(*int32)(unsafe.Add(a, uint32(cA)))
	if az == 0 {
		goto dE
	}
	mv = m.G5
	if az != mv {
		goto dF
	}
dE:
	fx = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if fx != 0 {
		cA = fx
		goto dD
	}
	cB = 0
	aq = cB
	q = cB
	o = cB
dG:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[111])))
	cD = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[115])))
	my = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mx, cD, my)
	a = m.M
	if bh == 0 {
		goto dH
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bh
	ar = bh
dJ:
	mC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[119])))
	mD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if fE == 0 {
		goto dK
	}
	mE = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, ar, fD)
	a = m.M
	L = mE
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = L
	if L == 0 {
		bD = ar
		goto bn
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto bo
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bo:
	mG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mH = m.G23
	if mG == mH {
		goto dM
	}
	bi = L
	N = 0
	fL = ey
	fM = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = N
	mI = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = as
	if as == 0 {
		goto dO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fN + 1
dP:
	fO = m.Env.PyObject_Vectorcall(m, bi, fL, fM, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fO
	if N == 0 {
		goto am
	}
	fP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fP {
		goto am
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	fR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fR {
		goto bp
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fS
	if fS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fT {
		goto bq
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fU
	if fU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	if fO == fV {
		goto dQ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fW {
		goto br
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fX
	if fX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fY
	if o == fY {
		goto an
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto an
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f0
	if f0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	if aq == 0 {
		goto ao
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f1 {
		goto ao
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f2
	if f2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	if q == 0 {
		goto l
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto l
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 == 0 {
		goto ba
	}
	goto l
dF:
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fy {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fy + 1
dR:
	cC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz + 1
dS:
	mw = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	aq = az
	q = mw
	o = cC
	goto dG
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bE == 0 {
		goto ap
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ap:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == p {
		goto aq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	mJ = m.G61
	bj = 1002
	if gg == gf {
		aU = p
		aV = bj
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	at = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if aA == at {
		goto ar
	}
	mK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if gh&67108864 == 0 {
		goto dT
	}
	mL = Fn8935(m, aA, at)
	a = m.M
	cK = mL
bs:
	if cK == 0 {
		goto as
	}
ar:
	gm = m.G1
	Fn8917(m, gm+65239, 1002, gm+2374)
	a = m.M
	Fn8918(m, ap, b+300, b+296, b+292)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if D != 0 {
		goto dU
	}
	gn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gn + 16439
	mT = m.G16
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_Format(m, mU, gn+54049, b+96)
	a = m.M
	gp = 0
	j = p
	k = 1004
	l = gp
	n = gp
	goto b
dO:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f8
	if N == f8 {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f9 {
		goto p
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ga
	if ga != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
bn:
	f6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto w
dQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if f5 == 0 {
		goto w
	}
	bD = f5
	goto bn
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto p
dH:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dV
	}
	mz = m.G18
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_GivenExceptionMatches(m, fC, mA)
	a = m.M
	if mB == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	cE = Fn8930(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cE
	if cE == 0 {
		goto bt
	}
	ar = cE
	goto dJ
dK:
	mF = m.Env.PyObject_GetAttr(m, ar, fD)
	a = m.M
	L = mF
	goto dL
dM:
	bC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fH + 1
dW:
	fI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fI {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fI + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bC
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto bu
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bi = bC
	N = cF
	fL = b + 256
	fM = 2
	goto dN
as:
	m7 = m.G66
	gO = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if gO == 0 {
		aU = p
		aV = bj
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(gO)+4))
	au = *(*int32)(unsafe.Add(a, uint32(m7)))
	if aC == au {
		goto at
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(m8)+84))
	if gP&67108864 == 0 {
		goto dY
	}
	m9 = Fn8935(m, aC, au)
	a = m.M
	cO = m9
bv:
	if cO == 0 {
		aU = p
		aV = bj
		goto o
	}
at:
	bL = m.G1
	Fn8917(m, bL+65239, 1002, bL+2374)
	a = m.M
	Fn8918(m, ap, b+292, b+296, b+300)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[111])))
	cP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[115])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, nh, cP, ni)
	a = m.M
	if bk == 0 {
		goto dZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gU {
		ab = bk
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU + 1
	ab = bk
bw:
	nm = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[116])))
	nn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if gY == 0 {
		goto d0
	}
	no = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, ab, gX)
	a = m.M
	E = no
d1:
	cQ = 1015
	if E != 0 {
		goto d2
	}
	j = p
	k = cQ
	l = 0
	n = ab
	goto b
dT:
	mM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+84))
	if -1 < mN {
		goto x
	}
	if -1 < gh {
		goto x
	}
	mO = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if mO&1073741824 == 0 {
		goto x
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if mP&64 == 0 {
		goto x
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if cH == 0 {
		goto d3
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if gi < 1 {
		goto as
	}
	cI = cH + 16
	gj = gi
d4:
	mQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if mQ == at {
		goto ar
	}
	gk = gj + -1
	if gk == 0 {
		goto as
	}
	cI = cI + 4
	gj = gk
	goto d4
x:
	mS = m.Env.PyErr_GivenExceptionMatches(m, aA, at)
	a = m.M
	cK = mS
	goto bs
d3:
	cJ = aA
d5:
	if cJ == 0 {
		goto d6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(cJ)+128))
	if gl != at {
		cJ = gl
		goto d5
	}
	goto ar
d6:
	mR = m.G21
	cK = base.B2i32(at == mR)
	goto bs
dU:
	gq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gq {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gq + 1
d7:
	mW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if mW == 0 {
		gr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = gr + 13880
		mX = m.G16
		mY = *(*int32)(unsafe.Add(a, uint32(mX)))
		mZ = m.Env.PyErr_Format(m, mY, gr+54049, b+112)
		a = m.M
		j = p
		k = 1004
		l = D
		n = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if gs == 0 {
		gt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gt + 56238
		m0 = m.G16
		m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
		m2 = m.Env.PyErr_Format(m, m1, gt+54049, b+128)
		a = m.M
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	aP = Fn9155(m, l1, gs)
	a = m.M
	if aP == 0 {
		j = p
		k = 1005
		l = D
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	m4 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[121])))
	if aB == 0 {
		gC = D
		gD = aP
		goto d8
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gu {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu + 1
d9:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[122])))
	bG = m.Env.PyObject_VectorcallMethod(m, m6, b+256, int32(-2147483646), aB)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto bx
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	gx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gx {
		goto by
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy
	if gy != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
by:
	gz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gz {
		goto bz
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gA
	if gA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bz:
	if bG != 0 {
		goto ea
	}
	gB = 0
	gC = gB
	gD = gB
d8:
	j = p
	k = 1004
	l = gC
	n = gD
	goto b
ea:
	gE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gE {
		goto bA
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gF
	if gF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bA:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bH == 0 {
		goto au
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gG {
		goto au
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gH
	if gH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
au:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gI
	bI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bI == gI {
		goto av
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
av:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gL
	bJ = b + 292
	bK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bK == gL {
		bl = bJ
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gM {
		bl = bJ
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gN
	if gN != 0 {
		bl = bJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bl = bJ
	goto s
dY:
	na = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+84))
	if -1 < nb {
		goto y
	}
	if -1 < gP {
		goto y
	}
	nc = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if nc&1073741824 == 0 {
		goto y
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if nd&64 == 0 {
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if cL == 0 {
		goto eb
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if gQ < 1 {
		aU = p
		aV = bj
		goto o
	}
	cM = cL + 16
	gR = gQ
ec:
	ne = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ne == au {
		goto at
	}
	gS = gR + -1
	if gS == 0 {
		aU = p
		aV = bj
		goto o
	}
	cM = cM + 4
	gR = gS
	goto ec
y:
	ng = m.Env.PyErr_GivenExceptionMatches(m, aC, au)
	a = m.M
	cO = ng
	goto bv
eb:
	cN = aC
ed:
	if cN == 0 {
		goto ee
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	if gT != au {
		cN = gT
		goto ed
	}
	goto at
ee:
	nf = m.G21
	cO = base.B2i32(au == nf)
	goto bv
dZ:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto ef
	}
	nj = m.G18
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, gV, nk)
	a = m.M
	if nl == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	gW = Fn8930(m, cP)
	a = m.M
	if gW == 0 {
		goto a4
	}
	ab = gW
	goto bw
d0:
	np = m.Env.PyObject_GetAttr(m, ab, gX)
	a = m.M
	E = np
	goto d1
d2:
	gZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gZ {
		goto bB
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g0
	if g0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g1 + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = E
	bM = 0
	O = m.Env.PyObject_VectorcallMethod(m, nr, b+256, int32(-2147483646), bM)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g2 {
		goto aw
	}
	cR = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		g4 = cR
		goto eh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3
eh:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g5
	if g5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	if O == 0 {
		ik = cQ
		goto a5
	}
	ns = m.G9
	if O == ns {
		goto bC
	}
	nt = m.G10
	if O == nt {
		goto bC
	}
	nu = m.G5
	if O != nu {
		goto ei
	}
bC:
	nv = m.G9
	g9 = base.B2i32(O == nv)
	goto bb
ei:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if g6 <= g7 {
		g9 = g7
		goto bb
	}
	g8 = 0
	aW = g6
	aX = cQ
	aY = g8
	aZ = g8
	a0 = O
	goto Z
ej:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q != 0 {
		goto ek
	}
	hw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hw + 16439
	nP = m.G16
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, hw+54049, b+160)
	a = m.M
	hx = 0
	j = aQ
	k = 1020
	l = hx
	n = hx
	goto b
bd:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aR != 0 {
		goto el
	}
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hr + 13880
	nI = m.G16
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hr+54049, b+144)
	a = m.M
	hu = bM
em:
	hv = 0
	j = hv
	k = 1017
	l = hu
	n = hv
	goto b
dl:
	nB = m.Env.PyObject_GetAttr(m, av, hc)
	a = m.M
	F = nB
	goto dm
dn:
	he = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < he {
		goto bD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hf
	if hf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bD:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hg {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hg + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	aQ = 0
	P = m.Env.PyObject_VectorcallMethod(m, nD, b+256, int32(-2147483646), aQ)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hh {
		goto ax
	}
	cS = hh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		hj = cS
		goto eo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		goto ax
	}
	hj = hi
eo:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if P == 0 {
		aU = aQ
		aV = bN
		goto o
	}
	nE = m.G9
	if P == nE {
		goto bE
	}
	nF = m.G10
	if P == nF {
		goto bE
	}
	nG = m.G5
	if P != nG {
		goto ep
	}
bE:
	nH = m.G9
	ho = base.B2i32(P == nH)
eq:
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto bF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bF:
	if ho == 0 {
		goto ej
	}
	goto bd
ep:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hl <= hm {
		ho = hm
		goto eq
	}
	hn = 0
	aW = hn
	aX = bN
	aY = hn
	aZ = hl
	a0 = P
	goto Z
el:
	nL = m.G9
	if aR == nL {
		goto bG
	}
	nM = m.G10
	if aR == nM {
		goto bG
	}
	nN = m.G5
	if aR != nN {
		goto er
	}
bG:
	nO = m.G9
	h3 = base.B2i32(aR == nO)
	goto a6
er:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if hs <= ht {
		h3 = ht
		goto a6
	}
	hu = hs
	goto em
ek:
	hy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hy {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy + 1
es:
	nS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if nS == 0 {
		hz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = hz + 13880
		nT = m.G16
		nU = *(*int32)(unsafe.Add(a, uint32(nT)))
		nV = m.Env.PyErr_Format(m, nU, hz+54049, b+176)
		a = m.M
		j = aQ
		k = 1020
		l = 0
		n = Q
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if hA != 0 {
		goto et
	}
	hB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hB + 56238
	nW = m.G16
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hB+54049, b+192)
	a = m.M
eu:
	j = aQ
	k = 1021
	l = 0
	n = Q
	goto b
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aS
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nZ
	n0 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[121])))
	if aD == 0 {
		hK = aS
		hL = Q
		goto ew
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hC {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hC + 1
ex:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[122])))
	bO = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483646), aD)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bH:
	hF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hF {
		goto bI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hG
	if hG != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	hH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hH {
		goto bJ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hI
	if hI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bJ:
	if bO != 0 {
		goto ey
	}
	hJ = 0
	hK = hJ
	hL = hJ
ew:
	j = aQ
	k = 1020
	l = hK
	n = hL
	goto b
et:
	aS = Fn9155(m, l1, hA)
	a = m.M
	if aS != 0 {
		goto ev
	}
	goto eu
ey:
	hM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hM {
		goto bK
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hN
	if hN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bK:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn8892(m, n3)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hO
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn8892(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hO
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn8892(m, n5)
	a = m.M
	bl = b + 300
	goto s
dj:
	ob = m.Env.PyThreadState_Get(m)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	od = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn8952(m, ob, oc, od, oe)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aT
	j = aT
	k = 1019
	l = aT
	n = aT
	goto b
cZ:
	og = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(og)+84))
	if iQ&67108864 == 0 {
		goto ez
	}
	oh = Fn8935(m, aE, aw)
	a = m.M
	c0 = oh
bL:
	iV = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if c0 == 0 {
		c1 = iV
		goto bM
	}
	da = iV
	goto aW
bM:
	oq = m.G54
	if c1 == 0 {
		G = R
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(oq)))
	if aF == ax {
		goto ay
	}
	or = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(or)+84))
	if iW&67108864 == 0 {
		goto eA
	}
	os = Fn8935(m, aF, ax)
	a = m.M
	c5 = os
bN:
	if c5 == 0 {
		G = R
		goto i
	}
ay:
	i1 = m.G1
	Fn8917(m, i1+65239, R, i1+2374)
	a = m.M
	Fn8918(m, w, b+300, b+296, b+292)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a1 != 0 {
		goto eB
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i2 + 13880
	oA = m.G16
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, i2+54049, b+64)
	a = m.M
	G = 1026
	goto i
bO:
	op = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c1 = op
	goto bM
ez:
	oi = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+84))
	if -1 < oj {
		goto z
	}
	if -1 < iQ {
		goto z
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if ok&1073741824 == 0 {
		goto z
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ol&64 == 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if cX == 0 {
		goto eC
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if iR < 1 {
		goto bO
	}
	cY = cX + 16
	iS = iR
eD:
	om = *(*int32)(unsafe.Add(a, uint32(cY)))
	if om == aw {
		goto aX
	}
	iT = iS + -1
	if iT == 0 {
		goto bO
	}
	cY = cY + 4
	iS = iT
	goto eD
eE:
	oo = m.G21
	c0 = base.B2i32(aw == oo)
	goto bL
z:
	on = m.Env.PyErr_GivenExceptionMatches(m, aE, aw)
	a = m.M
	c0 = on
	goto bL
eC:
	cZ = aE
eF:
	if cZ == 0 {
		goto eE
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if iU == aw {
		goto aX
	}
	cZ = iU
	goto eF
eA:
	ot = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if -1 < ou {
		goto A
	}
	if -1 < iW {
		goto A
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if ov&1073741824 == 0 {
		goto A
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if ow&64 == 0 {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if c2 == 0 {
		goto eG
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	if iX < 1 {
		G = R
		goto i
	}
	c3 = c2 + 16
	iY = iX
eH:
	ox = *(*int32)(unsafe.Add(a, uint32(c3)))
	if ox == ax {
		goto ay
	}
	iZ = iY + -1
	if iZ == 0 {
		G = R
		goto i
	}
	c3 = c3 + 4
	iY = iZ
	goto eH
A:
	oz = m.Env.PyErr_GivenExceptionMatches(m, aF, ax)
	a = m.M
	c5 = oz
	goto bN
eG:
	c4 = aF
eI:
	if c4 == 0 {
		goto eJ
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c4)+128))
	if i0 != ax {
		c4 = i0
		goto eI
	}
	goto ay
eJ:
	oy = m.G21
	c5 = base.B2i32(ax == oy)
	goto bN
eB:
	oD = m.G9
	if a1 == oD {
		goto bP
	}
	oE = m.G10
	if a1 == oE {
		goto bP
	}
	oF = m.G5
	if a1 != oF {
		goto eK
	}
bP:
	oG = m.G9
	i4 = base.B2i32(a1 == oG)
eL:
	if i4 == 0 {
		goto da
	}
	oH = m.G5
	i5 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < i5 {
		goto eM
	}
	oI = m.G5
	*(*int32)(unsafe.Add(a, uint32(oI))) = i5 + 1
eM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < i6 {
		goto bQ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = i7
	if i7 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < i8 {
		goto bR
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = i9
	if i9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ja = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ja {
		goto bS
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jb
	if jb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bS:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = Y
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jd
	if bX == jd {
		goto az
	}
	je = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
az:
	if g == 0 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	oJ = m.G5
	if h == 0 {
		r = oJ
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(h)))
	oK = m.G5
	if 1073741823 < ji {
		r = oK
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jj
	oL = m.G5
	if jj != 0 {
		r = oL
		s = d
		t = b
		u = c
		v = e
		goto d
	}
	jk = d
	jl = b
	jm = c
	jn = e
	goto aZ
eK:
	i3 = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	if 0 <= i3 {
		i4 = i3
		goto eL
	}
	G = 1026
	goto i
}
