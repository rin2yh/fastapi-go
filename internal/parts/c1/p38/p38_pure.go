//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p37"
	"unsafe"
)

func Fn1109(m *base.Module, l0 int32) int32 {
	a := m.M
	var mH, b, ef, eg, mI, c3, mJ, a8, eh, ei, mK, mL, mM, ej, ai, mN int32
	var mO, c4, c5, ek, el, em, en, a9, a1, eo, ep, eq, c, er, es, et int32
	var eu, aI, d, e, mP, mQ, mR, ev, mS, ew, ex, ey, c6, w, ez, mT int32
	var eA, mU, mV, mW, mX, ba, c7, eB, eC, mY, eD, mZ, m0, m1, m2, m3 int32
	var eE, m4, eF, m5, bb, eG, m6, eH, ck, eI, eJ, c8, aJ, eK, m7, c9 int32
	var m8, bc, eL, eM, m9, na, nb, eN, aK, eO, eP, eQ, eR, eS, eT, eU int32
	var aL, eV, nc, da, nd, bd, eW, eX, ne, nf, ng, eY, aM, eZ, e0, e1 int32
	var e2, e3, e4, e5, nh, db, ni, be, e6, e7, nj, nk, nl, e8, e9, x int32
	var fa, nm, fb, nn, no, np, nq, bf, dc, fc, fd, nr, fe, ns, nt, nu int32
	var nv, nw, ff, nx, fg, ny, bg, fh, nz, fi, nA, fj, fk, cl, y, nB int32
	var fl, nC, nD, nE, nF, bh, dd, fm, fn, nG, fo, nH, nI, nJ, nK, nL int32
	var fp, nM, fq, nN, bi, fr, nO, fs, cm, ft, fu, nP, nQ, av, nR, fv int32
	var nS, fw, nT, nU, W, fx, fy, fz, nV, cn, fA, nW, nX, aw, fB, nY int32
	var nZ, fC, n0, n1, n2, n3, n4, n5, de, df, fD, fE, fF, fG, fH, dg int32
	var fI, bj, bk, fJ, fK, fL, fM, co, fN, fO, fP, fQ, n6, dh, n7, bl int32
	var fR, fS, n8, n9, oa, fT, X, ob, oc, fU, cp, fV, od, fW, oe, of int32
	var og, di, cq, fX, fY, fZ, f0, f1, oh, dj, oi, bm, f2, f3, oj, ok int32
	var ol, f4, ae, f5, f6, f7, om, on, oo, op, oq, or, os, bn, f8, ot int32
	var ou, dk, dl, f9, ga, gb, gc, gd, a2, bo, ge, s, gf, gg, gh, gi int32
	var gj, gk, gl, ov, ow, gm, gn, cr, gp, ox, gq, dm, gr, gs, bp, oy int32
	var oz, oA, oB, dn, gt, gu, gv, oC, oD, oE, cs, gw, do, gx, gy, dp int32
	var gz, bq, br, gA, gB, R, gC, gD, gE, oF, dq, aN, bs, oG, oH, gF int32
	var gG, gH, gI, gJ, a3, Y, gK, gL, gM, gN, oI, oJ, gO, ct, gP, oK int32
	var oL, oM, oN, gQ, cu, gR, gS, q, n, oO, oP, oQ, oR, gT, gU, dr int32
	var z, gV, oS, gW, oT, oU, oV, oW, bt, ds, gX, gY, oX, gZ, oY, oZ int32
	var o0, o1, o2, g0, o3, g1, o4, bu, g2, o5, g3, cv, g4, g5, g6, o6 int32
	var dt, o7, bv, g7, g8, o8, o9, pa, g9, Z, pb, pc, ha, cw, hb, pd int32
	var hc, pe, pf, pg, du, cx, hd, he, hf, hg, hh, hi, hj, ph, pi, pj int32
	var pk, pl, pm, pn, p, hk, hl, po, pp, pq, pr, hm, hn, ho, aO, hp int32
	var ps, dv, pt, bw, hq, hr, pu, pv, pw, hs, aP, ht, hu, hv, hw, hx int32
	var hy, hz, px, dw, py, bx, hA, hB, pz, pA, pB, hC, aj, pC, pD, dx int32
	var dy, hD, hE, hF, hG, by, hH, a4, hI, t, hJ, hK, hL, hM, hN, pE int32
	var pF, hO, hP, cy, hQ, pG, hR, dz, hS, hT, bz, pH, pI, pJ, pK, dA int32
	var hU, hV, hW, pL, pM, pN, cz, hX, dB, hY, hZ, h0, dC, bA, bB, h1 int32
	var h2, S, h3, h4, pO, dD, ax, bC, h5, pP, pQ, h6, h7, h8, h9, ia int32
	var aa, a5, ib, ic, id, ie, pR, pS, ig, cA, ih, pT, pU, pV, pW, ii int32
	var cB, ij, ik, o, r, pX, pY, pZ, p0, il, im, in, A, io, p1, ip int32
	var p2, p3, p4, p5, bD, dE, iq, ir, p6, is, p7, p8, p9, qa, qb, it int32
	var qc, iu, qd, bE, iv, qe, iw, cC, ix, iy, iz, qf, dF, qg, bF, iA int32
	var iB, qh, qi, qj, iC, ab, qk, ql, iD, cD, iE, qm, iF, qn, qo, qp int32
	var dG, cE, iG, iH, iI, iJ, iK, qq, dH, qr, bG, iL, iM, qs, qt, qu int32
	var iN, af, iO, iP, iQ, qv, qw, qx, qy, qz, qA, qB, bH, iR, qC, qD int32
	var dI, dJ, iS, iT, iU, iV, a6, iW, bI, iX, u, iY, iZ, i0, i1, i2 int32
	var i3, i4, qE, qF, i5, i6, cF, i7, qG, i8, dK, i9, ja, bJ, qH, qI int32
	var qJ, qK, dL, jb, jc, jd, qL, qM, qN, cG, je, dM, jf, jg, jh, dN int32
	var bK, bL, ji, jj, T, jk, jl, qO, dO, ay, bM, jm, qP, qQ, jn, jo int32
	var jp, jq, jr, J, ak, js, jt, ju, jv, qR, qS, jw, cH, jx, qT, qU int32
	var qV, qW, jy, cI, jz, jA, jB, jC, jD, jE, dP, qX, jF, jG, qY, qZ int32
	var q0, jH, jI, jJ, jK, jL, jM, q1, jN, jO, q2, q3, q4, cJ, cK, cL int32
	var cM, cN, aQ, aR, aS, aT, aU, jP, jQ, jR, jS, jT, jU, jV, jW, dQ int32
	var dR, k, l, q5, q6, q7, q8, jX, jY, q9, ra, az, rb, jZ, rc, j0 int32
	var rd, re, al, j1, j2, j3, rf, rg, dS, dT, j4, j5, j6, j7, bN, j8 int32
	var dU, j9, rh, ri, bO, ka, kb, cO, kc, kd, ke, dV, B, rj, kf, rk int32
	var rl, rm, rn, bP, dW, kg, kh, ro, ki, rp, rq, rr, rs, rt, kj, ru int32
	var kk, rv, bQ, kl, km, rw, kn, cP, ko, kp, rx, ry, aA, rz, kq, rA int32
	var kr, rB, rC, ac, ks, kt, rD, cQ, ku, dX, rE, rF, aB, kv, kw, rG int32
	var rH, kx, rI, rJ, rK, rL, rM, rN, dY, dZ, ky, kz, kA, kB, kC, d0 int32
	var bR, kD, bS, kE, kF, kG, kH, cR, kI, kJ, kK, kL, rO, d1, rP, bT int32
	var kM, kN, rQ, rR, rS, kO, U, rT, kP, rU, kQ, d2, rV, rW, d3, kR int32
	var rX, rY, rZ, r0, kS, kT, ag, kU, kV, r1, r2, kW, cS, kX, r3, kY int32
	var r4, r5, r6, d4, cT, kZ, k0, k1, k2, k3, k4, k5, r7, r8, r9, sa int32
	var sb, sc, sd, d5, cU, k6, k7, k8, am, an, ao, k9, la, lb, se, lc int32
	var ld, sf, sg, sh, le, cV, lf, lg, lh, si, d6, sj, bU, li, lj, sk int32
	var sl, sm, lk, ad, sn, so, ll, cW, lm, sp, ln, sq, sr, ss, d7, cX int32
	var lo, lp, lq, lr, ls, lt, lu, st, su, sv, sw, sx, sy, sz, cY, lv int32
	var lw, lx, ap, sA, sB, d8, d9, ly, lz, lA, lB, lC, bV, a7, lD, v int32
	var lE, lF, lG, lH, lI, sC, sD, lJ, lK, cZ, lL, sE, lM, ea, lN, lO int32
	var bW, sF, sG, sH, sI, eb, lP, lQ, lR, lS, lT, lU, sJ, sK, sL, c0 int32
	var lV, ec, lW, ed, lX, lY, bX, bY, lZ, l1, V, l2, l3, l4, sM, ee int32
	var aV, bZ, sN, sO, l5, l6, l7, l8, l9, ah, C, ma, mb, mc, md, sP int32
	var sQ, me, c1, mf, sR, sS, sT, sU, mg, c2, mh, mi, mj, mk, ml, sV int32
	var mm, mn, sW, sX, sY, mo, D, E, F, G, H, I, b0, b1, b2, b3 int32
	var b4, b5, b6, mp, mq, aC, aD, aE, aF, aG, aH, K, L, N, O, P int32
	var Q, mr, ms, aW, aX, aY, aZ, a0, aq, ar, as, at, au, mt, mu, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, mv, mw, mx, f, g, h, i int32
	var j, my, ch, mz, mA, ci, cj, mB, mC, mD, mE, mF, mG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n3, oq, oB, oE, pl, pK, pN, qz, qK, qN, q0, q4, rL, sb, sh, sx
	_, _, _ = sI, sL, sY
	mH = m.G0
	b = mH - 304
	m.G0 = b
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + 1
co:
	eg = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[0])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	mJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mI, c3, mJ)
	a = m.M
	if a8 == 0 {
		goto cp
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eh {
		ai = a8
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eh + 1
	ai = a8
Z:
	mN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mO = m.G32
	if mN == mO {
		goto cq
	}
	a9 = ai
	a1 = 0
	eo = b + 300
	ep = -2147483648
cr:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a1
	c = Fn772(m, a9, eo, ep)
	a = m.M
	if a1 == eq {
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if c == 0 {
		goto E
	}
	aI = b + 300
	d = l0
	e = 0
d:
	mP = m.G5
	mQ = m.G14
	mR = m.G26
	ev = base.B2i32(d == mR) | (base.B2i32(d == mQ) | base.B2i32(d == mP))
	if ev != 1 {
		goto cs
	}
	mS = m.G26
	ex = base.B2i32(d == mS)
ct:
	if ex == 0 {
		goto ab
	}
	ey = 1710
	c6 = 0
	w = Fn948(m, d, c6, c6)
	a = m.M
	if w == c6 {
		f = d
		g = b
		h = c
		i = e
		j = ey
		goto a
	}
	ez = 1
	mT = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[2])))
	if w == eA {
		ck = ez
		goto F
	}
	mU = m.G5
	if w == mU {
		goto ac
	}
	mV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mW = m.G33
	if mV != mW {
		goto cu
	}
	mX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mX != 1 {
		goto ac
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c7 = ba & 32
	eB = int32(uint32(ba)>>2) & 7
	if eB == 1 {
		goto cv
	}
	if eB != 2 {
		goto cw
	}
	if c7 == 0 {
		goto cx
	}
	if ba&64 != 0 {
		goto cy
	}
	eC = 28
cz:
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(w+eC))))
	bb = mY
l:
	if bb == 44 {
		ck = ez
		goto F
	}
ac:
	ck = 0
F:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto ad
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if ck != 0 {
		goto ae
	}
	c8 = 0
	aJ = Fn948(m, d, c8, c8)
	a = m.M
	if aJ == c8 {
		f = d
		g = b
		h = c
		i = e
		j = ey
		goto a
	}
	eK = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[0])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[3])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c9, m8)
	a = m.M
	if bc == 0 {
		goto cA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		aK = bc
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eL + 1
	aK = bc
af:
	eO = 0
	eP = m.Env.PySequence_Contains(m, aK, aJ)
	a = m.M
	if eO <= eP {
		goto cB
	}
	D = d
	E = aJ
	F = aK
	G = eO
	H = e
	I = 1710
b:
	b0 = D
	b1 = E
	b2 = F
	b3 = G
	b4 = H
	b5 = I
	b6 = 0
ag:
	mp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mp {
		aC = b0
		aD = b2
		aE = b3
		aF = b4
		aG = b5
		aH = b6
		goto g
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mq
	if mq != 0 {
		aC = b0
		aD = b2
		aE = b3
		aF = b4
		aG = b5
		aH = b6
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aC = b0
	aD = b2
	aE = b3
	aF = b4
	aG = b5
	aH = b6
g:
	if aE == 0 {
		aW = aC
		aX = aD
		aY = aF
		aZ = aG
		a0 = aH
		goto i
	}
	K = aC
	L = aD
	N = aE
	O = aF
	P = aG
	Q = aH
c:
	mr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mr {
		aW = K
		aX = L
		aY = O
		aZ = P
		a0 = Q
		goto i
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ms
	if ms != 0 {
		aW = K
		aX = L
		aY = O
		aZ = P
		a0 = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aW = K
	aX = L
	aY = O
	aZ = P
	a0 = Q
i:
	if aX == 0 {
		b7 = aW
		b8 = aY
		b9 = aZ
		ca = a0
		goto G
	}
	aq = aW
	ar = aX
	as = aY
	at = aZ
	au = a0
h:
	mt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mt {
		b7 = aq
		b8 = as
		b9 = at
		ca = au
		goto G
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mu
	if mu != 0 {
		b7 = aq
		b8 = as
		b9 = at
		ca = au
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	b7 = aq
	b8 = as
	b9 = at
	ca = au
G:
	if ca == 0 {
		f = b7
		g = b
		h = c
		i = b8
		j = b9
		goto a
	}
	cb = b7
	cc = b
	cd = c
	ce = b8
	cf = b9
	cg = ca
ah:
	mv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mv {
		f = cb
		g = cc
		h = cd
		i = ce
		j = cf
		goto a
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mw
	if mw != 0 {
		f = cb
		g = cc
		h = cd
		i = ce
		j = cf
		goto a
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	f = cb
	g = cc
	h = cd
	i = ce
	j = cf
a:
	my = m.G1
	Fn780(m, my+62413, j, my+2244)
	a = m.M
	ch = f
	mz = g
	mA = 0
	ci = h
	cj = i
cC:
	if ci == 0 {
		goto H
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mB {
		goto H
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mC
	if mC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
H:
	if cj == 0 {
		goto I
	}
	mD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mD {
		goto I
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mE
	if mE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
I:
	if ch == 0 {
		goto J
	}
	mF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mF {
		goto J
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mG
	if mG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
J:
	m.G0 = mz + 304
	return mA
E:
	mx = 0
	f = l0
	g = b
	h = mx
	i = mx
	j = 1709
	goto a
cp:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto cD
	}
	mK = m.G20
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, ei, mL)
	a = m.M
	if mM == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ej = Fn783(m, c3)
	a = m.M
	if ej == 0 {
		goto E
	}
	ai = ej
	goto Z
cq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ek + 1
cE:
	el = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < el {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = el + 1
cF:
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	a9 = c4
	a1 = c5
	eo = b + 296
	ep = 1
	goto cr
aj:
	mo = 0
	D = d
	E = aJ
	F = mo
	G = mo
	H = e
	I = 1710
	goto b
ak:
	aq = d
	ar = aL
	as = e
	at = 1711
	au = 0
	goto h
al:
	mk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mk {
		goto am
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ml
	if ml != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	sV = Fn1035(m)
	a = m.M
	if sV != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mj
	mm = m.G1
	if aV != 0 {
		goto cH
	}
	mn = 29282
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mm + mn
	sW = m.G34
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, mm+56032, b+272)
	a = m.M
cG:
	aC = d
	aD = 0
	aE = aV
	aF = e
	aG = 1712
	aH = 0
	goto g
cJ:
	f = ah
	g = b
	h = c
	i = C
	j = 1713
	goto a
cs:
	ew = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ew {
		ex = ew
		goto ct
	}
	f = d
	g = b
	h = c
	i = e
	j = 1710
	goto a
j:
	if e == 0 {
		goto K
	}
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto K
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	mc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mc {
		goto an
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = md
	if md != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	sP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sQ = m.G11
	if sP != sQ {
		goto cK
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if me <= c1 {
		goto ao
	}
	if c1 <= me>>1 {
		goto ao
	}
	mf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mf {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mf + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c1 + 1
	sR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sR+c1<<2))) = C
	d = ah
	e = C
	goto d
ap:
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	ah = l8
	C = l9
	goto j
cM:
	l3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < l3 {
		goto aq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l4
	if l4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	sM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(sM)+112))
	aV = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aV != 0 {
		goto cN
	}
	mj = 0
	goto al
ar:
	l2 = 0
	D = d
	E = v
	F = l2
	G = l2
	H = e
	I = 1712
	goto b
cO:
	V = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if V != 0 {
		goto cM
	}
	goto ar
L:
	lZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lZ {
		ah = bX
		C = bY
		goto j
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	if l1 == 0 {
		l7 = v
		l8 = bX
		l9 = bY
		goto ap
	}
	ah = bX
	C = bY
	goto j
as:
	*(*int32)(unsafe.Add(a, uint32(ed))) = lY + 1
	bX = ed
	bY = lX
	goto L
cP:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lV {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lV + 1
cQ:
	ec = *(*int32)(unsafe.Add(a, uint32(v)+20))
	lW = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741824 <= lW {
		bX = ec
		bY = c0
		goto L
	}
	ed = ec
	lX = c0
	lY = lW
	goto as
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bW
	lT = m.G1
	if bW == 1 {
		goto cS
	}
	lU = 29282
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lT + lU
	sJ = m.G34
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_Format(m, sK, lT+56032, b+256)
	a = m.M
	D = d
	E = v
	F = 0
	G = eb
	H = e
	I = lP
	goto b
at:
	D = d
	E = lQ
	F = 0
	G = lR
	H = e
	I = lS
	goto b
M:
	sA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sB = m.G32
	if sA == sB {
		goto cU
	}
	lC = -2147483647
	bV = ap
	a7 = 0
	lD = aI
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a7
	v = Fn772(m, bV, lD, lC)
	a = m.M
	if a7 == 0 {
		goto N
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lE {
		goto N
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lF
	if lF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	lG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lG {
		goto au
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lH
	if lH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
au:
	if v != 0 {
		goto cW
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
m:
	lf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lf {
		goto av
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lg
	if lg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if cV == 0 {
		goto d
	}
	lh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[0])))
	d6 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[4])))
	sj = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, si, d6, sj)
	a = m.M
	if bU == 0 {
		goto cX
	}
	li = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < li {
		ad = bU
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = li + 1
	ad = bU
aw:
	sn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	so = m.G11
	if sn != so {
		goto cY
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ll <= cW {
		goto ax
	}
	if cW <= ll>>1 {
		goto ax
	}
	lm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lm {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = lm + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cW + 1
	sp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sp+cW<<2))) = ad
n:
	lq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lq {
		goto ay
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lr
	if lr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+56))
	if lt == 0 {
		goto c0
	}
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	if lu != 0 {
		goto c1
	}
c0:
	st = *(*int32)(unsafe.Add(a, uint32(ls)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = st
	su = m.G1
	sv = m.G16
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, su+72129, b+288)
	a = m.M
c2:
	f = d
	g = b
	h = c
	i = e
	j = 1716
	goto a
ab:
	if ev == 0 {
		goto c3
	}
	nA = m.G26
	fk = base.B2i32(d == nA)
c4:
	if fk == 0 {
		goto az
	}
	cl = 0
	y = Fn948(m, d, cl, cl)
	a = m.M
	if y != 0 {
		goto c5
	}
	f = d
	g = b
	h = c
	i = e
	j = 1717
	goto a
cu:
	eG = 0
	m6 = m.Env.PyObject_RichCompare(m, w, eA, int32(2))
	a = m.M
	eH = Fn963(m, m6)
	a = m.M
	if eG <= eH {
		ck = eH
		goto F
	}
	D = d
	E = w
	F = 0
	G = eG
	H = e
	I = 1710
	goto b
cw:
	if c7 == 0 {
		goto c6
	}
	if ba&64 != 0 {
		goto c7
	}
	eE = 28
c8:
	eF = w + eE
c9:
	m5 = *(*int32)(unsafe.Add(a, uint32(eF)))
	bb = m5
	goto l
cx:
	m2 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2))))
	bb = m3
	goto l
cv:
	if c7 == 0 {
		goto da
	}
	if ba&64 != 0 {
		goto db
	}
	eD = 28
dc:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(w+eD))))
	bb = mZ
	goto l
cy:
	eC = 20
	goto cz
da:
	m0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0))))
	bb = m1
	goto l
db:
	eD = 20
	goto dc
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eF = m4
	goto c9
c7:
	eE = 20
	goto c8
ae:
	eU = 0
	aL = Fn948(m, d, eU, eU)
	a = m.M
	if aL != 0 {
		goto dd
	}
	f = d
	g = b
	h = c
	i = e
	j = 1711
	goto a
cA:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto de
	}
	m9 = m.G20
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eM, na)
	a = m.M
	if nb == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	eN = Fn783(m, c9)
	a = m.M
	if eN == 0 {
		goto aj
	}
	aK = eN
	goto af
cB:
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eQ {
		goto aA
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	if eR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	if eP != 1 {
		goto ab
	}
	goto ae
dd:
	eV = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[0])))
	da = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[3])))
	nd = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, nc, da, nd)
	a = m.M
	if bd == 0 {
		goto df
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		aM = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW + 1
	aM = bd
aC:
	eZ = 0
	e0 = m.Env.PySequence_Contains(m, aM, aL)
	a = m.M
	if eZ <= e0 {
		goto dg
	}
	D = d
	E = aM
	F = aL
	G = eZ
	H = e
	I = 1711
	goto b
df:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto dh
	}
	ne = m.G20
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_GivenExceptionMatches(m, eX, nf)
	a = m.M
	if ng == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eY = Fn783(m, da)
	a = m.M
	if eY == 0 {
		goto ak
	}
	aM = eY
	goto aC
dg:
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aD:
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		goto aE
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	if e0 != 1 {
		goto di
	}
	e5 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[0])))
	db = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[5])))
	ni = *(*int32)(unsafe.Add(a, uint32(db)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, db, ni)
	a = m.M
	if be == 0 {
		goto dj
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		ap = be
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e6 + 1
	ap = be
	goto M
di:
	e9 = 0
	x = Fn948(m, d, e9, e9)
	a = m.M
	if x != 0 {
		goto dk
	}
	f = d
	g = b
	h = c
	i = e
	j = 1714
	goto a
dj:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	nj = m.G20
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, e7, nk)
	a = m.M
	if nl != 0 {
		goto dl
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
aF:
	e8 = Fn783(m, db)
	a = m.M
	if e8 != 0 {
		ap = e8
		goto M
	}
	f = d
	g = b
	h = c
	i = e
	j = 1712
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
dk:
	fa = 1
	nm = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[2])))
	if x == fb {
		cV = fa
		goto m
	}
	nn = m.G5
	if x == nn {
		goto aG
	}
	no = *(*int32)(unsafe.Add(a, uint32(x)+4))
	np = m.G33
	if no != np {
		goto dm
	}
	nq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if nq != 1 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = bf & 32
	fc = int32(uint32(bf)>>2) & 7
	if fc == 1 {
		goto dn
	}
	if fc != 2 {
		goto do
	}
	if dc == 0 {
		goto dp
	}
	if bf&64 != 0 {
		goto dq
	}
	fd = 28
dr:
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(x+fd))))
	bg = nr
o:
	if bg == 44 {
		cV = fa
		goto m
	}
aG:
	cV = 0
	goto m
dm:
	fh = 0
	nz = m.Env.PyObject_RichCompare(m, x, fb, int32(2))
	a = m.M
	fi = Fn963(m, nz)
	a = m.M
	if fh <= fi {
		cV = fi
		goto m
	}
	D = d
	E = x
	F = 0
	G = fh
	H = e
	I = 1714
	goto b
do:
	if dc == 0 {
		goto ds
	}
	if bf&64 != 0 {
		goto dt
	}
	ff = 28
du:
	fg = x + ff
dv:
	ny = *(*int32)(unsafe.Add(a, uint32(fg)))
	bg = ny
	goto o
dp:
	nv = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(nv))))
	bg = nw
	goto o
dn:
	if dc == 0 {
		goto dw
	}
	if bf&64 != 0 {
		goto dx
	}
	fe = 28
dy:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(x+fe))))
	bg = ns
	goto o
dq:
	fd = 20
	goto dr
dw:
	nt = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt))))
	bg = nu
	goto o
dx:
	fe = 20
	goto dy
ds:
	nx = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fg = nx
	goto dv
dt:
	ff = 20
	goto du
c3:
	fj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto c4
	}
	f = d
	g = b
	h = c
	i = e
	j = 1717
	goto a
dz:
	fQ = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[0])))
	dh = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[6])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, n6, dh, n7)
	a = m.M
	if bl == 0 {
		goto dA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fR {
		X = bl
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fR + 1
	X = bl
aH:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oc = m.G11
	if ob != oc {
		goto dB
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fU <= cp {
		goto aI
	}
	if cp <= fU>>1 {
		goto aI
	}
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fV + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	od = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(od+cp<<2))) = X
p:
	fZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fZ {
		goto aJ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f0
	if f0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	f1 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[0])))
	dj = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[7])))
	oi = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oh, dj, oi)
	a = m.M
	if bm == 0 {
		goto dD
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < f2 {
		ae = bm
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = f2 + 1
	ae = bm
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	if f6 == 0 {
		goto dE
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		goto dF
	}
dE:
	om = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = om
	on = m.G1
	oo = m.G16
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, on+72129, b+16)
	a = m.M
dG:
	f8 = 0
	K = d
	L = f8
	N = ae
	O = e
	P = 1721
	Q = f8
	goto c
az:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[8])))
	av = Fn769(m, nQ)
	a = m.M
	if av != 0 {
		goto dH
	}
	f = d
	g = b
	h = c
	i = e
	j = 1718
	goto a
c5:
	nB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[9])))
	if y == fl {
		cm = cl
		goto O
	}
	nC = m.G5
	if y == nC {
		goto aL
	}
	nD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nE = m.G33
	if nD != nE {
		goto dI
	}
	nF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if nF != 1 {
		goto aL
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dd = bh & 32
	fm = int32(uint32(bh)>>2) & 7
	if fm == 1 {
		goto dJ
	}
	if fm != 2 {
		goto dK
	}
	if dd == 0 {
		goto dL
	}
	if bh&64 != 0 {
		goto dM
	}
	fn = 28
dN:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(y+fn))))
	bi = nG
q:
	if bi == 64 {
		cm = cl
		goto O
	}
aL:
	cm = 1
O:
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	if cm == 0 {
		goto dz
	}
	goto az
dI:
	fr = 0
	nO = m.Env.PyObject_RichCompare(m, y, fl, int32(3))
	a = m.M
	fs = Fn963(m, nO)
	a = m.M
	if fr <= fs {
		cm = fs
		goto O
	}
	D = d
	E = y
	F = 0
	G = fr
	H = e
	I = 1717
	goto b
dK:
	if dd == 0 {
		goto dO
	}
	if bh&64 != 0 {
		goto dP
	}
	fp = 28
dQ:
	fq = y + fp
dR:
	nN = *(*int32)(unsafe.Add(a, uint32(fq)))
	bi = nN
	goto q
dL:
	nK = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	bi = nL
	goto q
dJ:
	if dd == 0 {
		goto dS
	}
	if bh&64 != 0 {
		goto dT
	}
	fo = 28
dU:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(y+fo))))
	bi = nH
	goto q
dM:
	fn = 20
	goto dN
dS:
	nI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	bi = nJ
	goto q
dT:
	fo = 20
	goto dU
dO:
	nM = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fq = nM
	goto dR
dP:
	fp = 20
	goto dQ
dH:
	nR = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[10])))
	nS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if fw == 0 {
		goto dV
	}
	nT = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, av, fv)
	a = m.M
	W = nT
dW:
	if W != 0 {
		goto dX
	}
	fx = 0
	K = d
	L = fx
	N = av
	O = e
	P = 1718
	Q = fx
	goto c
dV:
	nU = m.Env.PyObject_GetAttr(m, av, fv)
	a = m.M
	W = nU
	goto dW
dX:
	fy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fy {
		goto aN
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fz
	if fz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aN:
	nV = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[11])))
	fA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fA + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cn
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[12])))
	aw = m.Env.PyObject_VectorcallMethod(m, nX, b+296, int32(-2147483646), int32(0))
	a = m.M
	Fn746(m, cn)
	a = m.M
	if aw == 0 {
		cb = d
		cc = b
		cd = c
		ce = e
		cf = 1719
		cg = W
		goto ah
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nY = m.G33
	if fB == nY {
		goto dZ
	}
	nZ = m.G5
	if aw != nZ {
		fC = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fC + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G16
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, fC+29047, b)
		a = m.M
		aC = d
		aD = 0
		aE = aw
		aF = e
		aG = 1719
		aH = W
		goto g
	}
dZ:
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G32
	if n4 == n5 {
		goto d0
	}
	fH = -2147483647
	dg = 0
	fI = aI
	bj = W
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aw
	bk = Fn772(m, bj, fI, fH)
	a = m.M
	Fn746(m, dg)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto aO
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aO:
	fL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fL {
		goto aP
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fM
	if fM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aP:
	co = 1718
	if bk == 0 {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	fN = 0
	Fn815(m, bk, fN, fN)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fO {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fP
	if fP != 0 {
		f = d
		g = b
		h = c
		i = e
		j = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = d
	g = b
	h = c
	i = e
	j = co
	goto a
d0:
	de = *(*int32)(unsafe.Add(a, uint32(W)+8))
	df = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fD {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fD + 1
d2:
	fE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fE {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fE + 1
d3:
	fF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fH = 2
	dg = df
	fI = b + 296
	bj = de
	goto d1
dA:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto aR
	}
	n8 = m.G20
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, fS, n9)
	a = m.M
	if oa != 0 {
		goto d4
	}
	f = d
	g = b
	h = c
	i = e
	j = 1720
	goto a
aR:
	fT = Fn783(m, dh)
	a = m.M
	if fT != 0 {
		X = fT
		goto aH
	}
	f = d
	g = b
	h = c
	i = e
	j = 1720
	goto a
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
aS:
	D = d
	E = X
	F = 0
	G = le
	H = e
	I = 1720
	goto b
dB:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	di = 0
	cq = m.Env.PyObject_VectorcallMethod(m, og, b+296, int32(-2147483646), di)
	a = m.M
	if cq == di {
		le = di
		goto aS
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fX {
		goto p
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fY
	if fY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto p
aI:
	fW = 0
	oe = m.Env.PyList_Append(m, c, X)
	a = m.M
	if fW <= oe {
		goto p
	}
	le = fW
	goto aS
dD:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto aT
	}
	oj = m.G20
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, f3, ok)
	a = m.M
	if ol != 0 {
		goto d5
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
aT:
	f4 = Fn783(m, dj)
	a = m.M
	if f4 != 0 {
		ae = f4
		goto aK
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
d5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
d6:
	ot = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ou = m.G32
	if ot == ou {
		goto d7
	}
	gd = -2147483647
	a2 = 0
	bo = ae
	ge = aI
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a2
	s = Fn772(m, bo, ge, gd)
	a = m.M
	if a2 == 0 {
		goto P
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gf {
		goto P
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gg
	if gg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
P:
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto aU
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gi
	if gi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aU:
	gj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gj {
		goto aV
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gk
	if gk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aV:
	if s != 0 {
		goto d9
	}
	f = d
	g = b
	h = c
	i = e
	j = 1721
	goto a
dF:
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[14])))
	bn = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, os)
	a = m.M
	if bn != 0 {
		goto d6
	}
	goto dG
d7:
	dk = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f9 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = f9 + 1
ea:
	ga = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ga {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ga + 1
eb:
	gb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	gd = 2
	a2 = dl
	bo = dk
	ge = b + 296
	goto d8
d9:
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ov = m.G13
	if gl == ov {
		goto ec
	}
	ow = m.G11
	if gl != ow {
		goto ed
	}
	gm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gm != 2 {
		bp = gm
		goto aX
	}
	gn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gp {
		gq = gn
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gp + 1
	ox = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gq = ox
ee:
	dm = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if gr <= 1073741823 {
		gy = gr
		dp = dm
		gz = cr
		goto aY
	}
	bq = dm
	br = cr
aZ:
	gA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gA {
		a3 = bq
		Y = br
		goto r
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gB
	if gB == 0 {
		gH = s
		gI = bq
		gJ = br
		goto a0
	}
	a3 = bq
	Y = br
r:
	if e == 0 {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gK {
		goto Q
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gL
	if gL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G11
	if oI != oJ {
		goto ef
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gO <= ct {
		goto a2
	}
	if ct <= gO>>1 {
		goto a2
	}
	gP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gP {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct + 1
	oK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oK+ct<<2))) = Y
s:
	q = a3
	n = Y
k:
	oO = m.G26
	if q == oO {
		goto a3
	}
	oP = m.G14
	if q == oP {
		goto a3
	}
	oQ = m.G5
	if q != oQ {
		goto eh
	}
a3:
	oR = m.G26
	gU = base.B2i32(q == oR)
ei:
	if gU == 0 {
		dQ = q
		dR = n
		goto R
	}
	dr = 0
	z = Fn948(m, q, dr, dr)
	a = m.M
	if z == dr {
		goto a4
	}
	gV = 1
	oS = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[2])))
	if z == gW {
		cv = gV
		goto S
	}
	oT = m.G5
	if z == oT {
		goto a5
	}
	oU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oV = m.G33
	if oU != oV {
		goto ej
	}
	oW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if oW != 1 {
		goto a5
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ds = bt & 32
	gX = int32(uint32(bt)>>2) & 7
	if gX == 1 {
		goto ek
	}
	if gX != 2 {
		goto el
	}
	if ds == 0 {
		goto em
	}
	if bt&64 != 0 {
		goto en
	}
	gY = 28
eo:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(z+gY))))
	bu = oX
t:
	if bu == 44 {
		cv = gV
		goto S
	}
a5:
	cv = 0
S:
	g4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g4 {
		goto a6
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g5
	if g5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	if cv == 0 {
		dQ = q
		dR = n
		goto R
	}
	g6 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[0])))
	dt = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[4])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, o6, dt, o7)
	a = m.M
	if bv == 0 {
		goto ep
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g7 {
		Z = bv
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = g7 + 1
	Z = bv
a7:
	pb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pc = m.G11
	if pb != pc {
		goto eq
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ha <= cw {
		goto a8
	}
	if cw <= ha>>1 {
		goto a8
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb + 1
er:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pd+cw<<2))) = Z
u:
	hf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hf {
		goto a9
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hg
	if hg != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	hh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+56))
	if hi == 0 {
		goto es
	}
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	if hj != 0 {
		goto et
	}
es:
	ph = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ph
	pi = m.G1
	pj = m.G16
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, pi+72129, b+64)
	a = m.M
	am = q
	an = 1725
	ao = n
e:
	f = am
	g = b
	h = c
	i = ao
	j = an
	goto a
ba:
	la = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < la {
		goto bb
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lb
	if lb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	se = Fn1035(m)
	a = m.M
	if se != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k9
	lc = m.G1
	if aN != 0 {
		goto ev
	}
	ld = 29282
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lc + ld
	sf = m.G34
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_Format(m, sg, lc+56032, b+224)
	a = m.M
eu:
	aC = d
	aD = 0
	aE = aN
	aF = e
	aG = 1721
	aH = 0
	goto g
a0:
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	a3 = gI
	Y = gJ
	goto r
ex:
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto bc
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	oF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(oF)+112))
	aN = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if aN != 0 {
		goto ey
	}
	k9 = 0
	goto ba
bd:
	gC = 0
	D = d
	E = s
	F = gC
	G = gC
	H = e
	I = 1721
	goto b
ed:
	R = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if R != 0 {
		goto ex
	}
	goto bd
aY:
	*(*int32)(unsafe.Add(a, uint32(dp))) = gy + 1
	bq = dp
	br = gz
	goto aZ
ez:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gw {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gw + 1
eA:
	do = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= gx {
		bq = do
		br = cs
		goto aZ
	}
	gy = gx
	dp = do
	gz = cs
	goto aY
aX:
	if bp < 3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	oy = m.G1
	oz = m.G34
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+107293, b+192)
	a = m.M
	goto bd
ec:
	gs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gs == 2 {
		goto ez
	}
	bp = gs
	goto aX
eB:
	dn = 0
	gt = 1721
	if bp < dn {
		lQ = s
		lR = dn
		lS = gt
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bp
	gu = m.G1
	if bp == 1 {
		goto eC
	}
	gv = 29282
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gu + gv
	oC = m.G34
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, gu+56032, b+208)
	a = m.M
	D = d
	E = s
	F = 0
	G = dn
	H = e
	I = gt
	goto b
eC:
	gv = 107829
	goto eD
ey:
	bs = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if bs == 0 {
		k9 = 1
		goto ba
	}
	oG = m.T0[dq].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	oH = Fn1038(m, oG, 2)
	a = m.M
	if !(0 <= oH) {
		K = d
		L = bs
		N = aN
		O = e
		P = 1721
		Q = R
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gF {
		a3 = bs
		Y = aN
		goto r
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gG
	if gG != 0 {
		a3 = bs
		Y = aN
		goto r
	}
	gH = R
	gI = bs
	gJ = aN
	goto a0
be:
	am = a3
	an = 1722
	ao = Y
	goto e
ef:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	gQ = 0
	cu = m.Env.PyObject_VectorcallMethod(m, oN, b+296, int32(-2147483646), gQ)
	a = m.M
	if cu == gQ {
		goto be
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gR {
		goto s
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gS
	if gS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto s
a2:
	oL = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if 0 <= oL {
		goto s
	}
	goto be
bf:
	q5 = m.G26
	if k == q5 {
		goto bg
	}
	q6 = m.G14
	if k == q6 {
		goto bg
	}
	q7 = m.G5
	if k != q7 {
		goto eE
	}
bg:
	q8 = m.G26
	jY = base.B2i32(k == q8)
eF:
	if jY != 0 {
		goto eG
	}
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[8])))
	az = Fn769(m, ra)
	a = m.M
	if az != 0 {
		goto eH
	}
	f = k
	g = b
	h = c
	i = l
	j = 1738
	goto a
R:
	k = dQ
	l = dR
	goto bf
a4:
	am = q
	an = 1723
	ao = n
	goto e
bh:
	D = jT
	E = jU
	F = 0
	G = jV
	H = n
	I = jW
	goto b
bi:
	jT = q
	jU = jQ
	jV = jR
	jW = jS
	goto bh
bj:
	am = q
	an = 1724
	ao = n
	goto e
bk:
	jQ = Z
	jR = jP
	jS = 1724
	goto bi
bl:
	jT = p
	jU = aO
	jV = 0
	jW = 1728
	goto bh
T:
	f = p
	g = b
	h = c
	i = n
	j = 1729
	goto a
f:
	aq = aQ
	ar = aR
	as = aT
	at = aS
	au = aU
	goto h
v:
	aC = cJ
	aD = cK
	aE = cL
	aF = cN
	aG = cM
	aH = 0
	goto g
bm:
	jJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jJ {
		goto bn
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jK
	if jK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	jL = 1729
	jM = 0
	q1 = Fn1035(m)
	a = m.M
	if q1 != 0 {
		cJ = p
		cK = jM
		cL = ax
		cM = jL
		cN = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jI
	jN = m.G1
	if ax != 0 {
		goto eI
	}
	jO = 29282
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jN + jO
	q2 = m.G34
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jN+56032, b+176)
	a = m.M
	cJ = p
	cK = jM
	cL = ax
	cM = jL
	cN = n
	goto v
bo:
	f = a5
	g = b
	h = c
	i = aa
	j = 1730
	goto a
bp:
	am = o
	an = 1734
	ao = r
	goto e
bq:
	aQ = o
	aR = ab
	aS = 1734
	aT = r
	aU = jH
	goto f
U:
	am = o
	an = 1735
	ao = r
	goto e
eK:
	jC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jC {
		goto br
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jD
	if jD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
br:
	jE = 1735
	dP = 0
	qX = Fn1035(m)
	a = m.M
	if qX == dP {
		goto eL
	}
	cJ = o
	cK = dP
	cL = ay
	cM = jE
	cN = r
	goto v
eh:
	gT = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gT < 0 {
		goto a4
	}
	gU = gT
	goto ei
ej:
	g2 = 0
	o5 = m.Env.PyObject_RichCompare(m, z, gW, int32(2))
	a = m.M
	g3 = Fn963(m, o5)
	a = m.M
	if g2 <= g3 {
		cv = g3
		goto S
	}
	jQ = z
	jR = g2
	jS = 1723
	goto bi
el:
	if ds == 0 {
		goto eM
	}
	if bt&64 != 0 {
		goto eN
	}
	g0 = 28
eO:
	g1 = z + g0
eP:
	o4 = *(*int32)(unsafe.Add(a, uint32(g1)))
	bu = o4
	goto t
em:
	o1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bu = o2
	goto t
ek:
	if ds == 0 {
		goto eQ
	}
	if bt&64 != 0 {
		goto eR
	}
	gZ = 28
eS:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(z+gZ))))
	bu = oY
	goto t
en:
	gY = 20
	goto eo
eQ:
	oZ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bu = o0
	goto t
eR:
	gZ = 20
	goto eS
eM:
	o3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	g1 = o3
	goto eP
eN:
	g0 = 20
	goto eO
ep:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto eT
	}
	o8 = m.G20
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, g8, o9)
	a = m.M
	if pa == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	g9 = Fn783(m, dt)
	a = m.M
	if g9 == 0 {
		goto bj
	}
	Z = g9
	goto a7
eq:
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	du = 0
	cx = m.Env.PyObject_VectorcallMethod(m, pg, b+296, int32(-2147483646), du)
	a = m.M
	if cx == du {
		jP = du
		goto bk
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto u
a8:
	hc = 0
	pe = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if hc <= pe {
		goto u
	}
	jP = hc
	goto bk
et:
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[14])))
	p = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, q, pn)
	a = m.M
	if p == 0 {
		am = q
		an = 1725
		ao = n
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto bs
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	po = m.G26
	if p == po {
		goto bt
	}
	pp = m.G14
	if p == pp {
		goto bt
	}
	pq = m.G5
	if p != pq {
		goto eU
	}
bt:
	pr = m.G26
	hn = base.B2i32(p == pr)
eV:
	if hn != 0 {
		goto eW
	}
	k = p
	l = n
	goto bf
eU:
	hm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= hm {
		hn = hm
		goto eV
	}
	f = p
	g = b
	h = c
	i = n
	j = 1726
	goto a
eW:
	ho = 0
	aO = Fn948(m, p, ho, ho)
	a = m.M
	if aO == 0 {
		f = p
		g = b
		h = c
		i = n
		j = 1728
		goto a
	}
	hp = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[0])))
	dv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[3])))
	pt = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ps, dv, pt)
	a = m.M
	if bw == 0 {
		goto eX
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hq {
		aP = bw
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hq + 1
	aP = bw
bu:
	ht = 0
	hu = m.Env.PySequence_Contains(m, aP, aO)
	a = m.M
	if ht <= hu {
		goto eY
	}
	D = p
	E = aO
	F = aP
	G = ht
	H = n
	I = 1728
	goto b
eX:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto eZ
	}
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hr, pv)
	a = m.M
	if pw == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	hs = Fn783(m, dv)
	a = m.M
	if hs == 0 {
		goto bl
	}
	aP = hs
	goto bu
eY:
	hv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hv {
		goto bv
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hw
	if hw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bv:
	hx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hx {
		goto bw
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy
	if hy != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bw:
	if hu == 1 {
		goto e0
	}
	o = p
	r = n
e1:
	pX = m.G26
	if o == pX {
		goto bx
	}
	pY = m.G14
	if o == pY {
		goto bx
	}
	pZ = m.G5
	if o != pZ {
		goto e2
	}
bx:
	p0 = m.G26
	im = base.B2i32(o == p0)
e3:
	if im == 0 {
		dQ = o
		dR = r
		goto R
	}
	in = 0
	A = Fn948(m, o, in, in)
	a = m.M
	if A != 0 {
		goto e4
	}
	am = o
	an = 1733
	ao = r
	goto e
e0:
	hz = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[0])))
	dw = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[5])))
	py = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, px, dw, py)
	a = m.M
	if bx == 0 {
		goto e5
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hA {
		aj = bx
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hA + 1
	aj = bx
by:
	pC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pD = m.G32
	if pC == pD {
		goto e6
	}
	by = aj
	hH = -2147483647
	a4 = 0
	hI = aI
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a4
	t = Fn772(m, by, hI, hH)
	a = m.M
	if a4 == 0 {
		goto V
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hJ {
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hK
	if hK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	hL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hL {
		goto bz
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hM
	if hM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bz:
	if t == 0 {
		goto T
	}
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pE = m.G13
	if hN == pE {
		goto e8
	}
	pF = m.G11
	if hN != pF {
		goto e9
	}
	hO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hO != 2 {
		bz = hO
		goto bA
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hQ {
		hR = hP
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hQ + 1
	pG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hR = pG
fa:
	dz = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hS <= 1073741823 {
		hZ = hS
		h0 = cy
		dC = dz
		goto bB
	}
	bA = cy
	bB = dz
bC:
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		aa = bA
		a5 = bB
		goto w
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 == 0 {
		h8 = t
		h9 = bA
		ia = bB
		goto bD
	}
	aa = bA
	a5 = bB
w:
	ib = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ib {
		goto bE
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ic
	if ic != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bE:
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto bF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	pR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pS = m.G11
	if pR != pS {
		goto fb
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= cA {
		goto bG
	}
	if cA <= ig>>1 {
		goto bG
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ih {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ih + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA + 1
	pT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pT+cA<<2))) = aa
x:
	o = a5
	r = aa
	goto e1
e5:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto fd
	}
	pz = m.G20
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, hB, pA)
	a = m.M
	if pB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	hC = Fn783(m, dw)
	a = m.M
	if hC == 0 {
		goto T
	}
	aj = hC
	goto by
e6:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hD {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hD + 1
fe:
	hE = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hE {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hE + 1
ff:
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hF {
		goto bH
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hG
	if hG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	by = dx
	hH = 2
	a4 = dy
	hI = b + 296
	goto e7
bD:
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	aa = h9
	a5 = ia
	goto w
fg:
	h3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h3 {
		goto bI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h4
	if h4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bI:
	pO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(pO)+112))
	ax = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if ax != 0 {
		goto fh
	}
	jI = 0
	goto bm
bJ:
	aQ = p
	aR = t
	aS = 1729
	aT = n
	aU = 0
	goto f
e9:
	S = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if S != 0 {
		goto fg
	}
	goto bJ
bB:
	*(*int32)(unsafe.Add(a, uint32(dC))) = hZ + 1
	bA = h0
	bB = dC
	goto bC
fi:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hX {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hX + 1
fj:
	dB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= hY {
		bA = cz
		bB = dB
		goto bC
	}
	hZ = hY
	h0 = cz
	dC = dB
	goto bB
bA:
	if bz < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	pH = m.G1
	pI = m.G34
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_Format(m, pJ, pH+107293, b+144)
	a = m.M
	goto bJ
e8:
	hT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hT == 2 {
		goto fi
	}
	bz = hT
	goto bA
fk:
	dA = 0
	hU = 1729
	if bz < dA {
		aQ = p
		aR = t
		aS = hU
		aT = n
		aU = dA
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	hV = m.G1
	if bz == 1 {
		goto fl
	}
	hW = 29282
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV + hW
	pL = m.G34
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, hV+56032, b+160)
	a = m.M
	aQ = p
	aR = t
	aS = hU
	aT = n
	aU = dA
	goto f
fl:
	hW = 107829
	goto fm
fh:
	bC = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bC == 0 {
		jI = 1
		goto bm
	}
	h5 = 0
	pP = m.T0[dD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	pQ = Fn1038(m, pP, 2)
	a = m.M
	if !(h5 <= pQ) {
		b0 = p
		b1 = bC
		b2 = h5
		b3 = ax
		b4 = n
		b5 = 1729
		b6 = S
		goto ag
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h6 {
		aa = ax
		a5 = bC
		goto w
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h7
	if h7 != 0 {
		aa = ax
		a5 = bC
		goto w
	}
	h8 = S
	h9 = ax
	ia = bC
	goto bD
fb:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	ii = 0
	cB = m.Env.PyObject_VectorcallMethod(m, pW, b+296, int32(-2147483646), ii)
	a = m.M
	if cB == ii {
		goto bo
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ij {
		goto x
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ik
	if ik != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	goto x
bG:
	pU = m.Env.PyList_Append(m, c, aa)
	a = m.M
	if 0 <= pU {
		goto x
	}
	goto bo
e2:
	il = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= il {
		im = il
		goto e3
	}
	am = o
	an = 1731
	ao = r
	goto e
e4:
	io = 1
	p1 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[9])))
	if A == ip {
		cC = io
		goto W
	}
	p2 = m.G5
	if A == p2 {
		goto bK
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p4 = m.G33
	if p3 != p4 {
		goto fn
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if p5 != 1 {
		goto bK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dE = bD & 32
	iq = int32(uint32(bD)>>2) & 7
	if iq == 1 {
		goto fo
	}
	if iq != 2 {
		goto fp
	}
	if dE == 0 {
		goto fq
	}
	if bD&64 != 0 {
		goto fr
	}
	ir = 28
fs:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(A+ir))))
	bE = p6
y:
	if bE == 64 {
		cC = io
		goto W
	}
bK:
	cC = 0
W:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ix {
		goto bL
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iy
	if iy != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bL:
	if cC == 0 {
		q = o
		n = r
		goto k
	}
	iz = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[0])))
	dF = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[6])))
	qg = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qf, dF, qg)
	a = m.M
	if bF == 0 {
		goto ft
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iA {
		ab = bF
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iA + 1
	ab = bF
bM:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ql = m.G11
	if qk != ql {
		goto fu
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iD <= cD {
		goto bN
	}
	if cD <= iD>>1 {
		goto bN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iE + 1
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cD + 1
	qm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qm+cD<<2))) = ab
z:
	iI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iI {
		goto bO
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iJ
	if iJ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	iK = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[0])))
	dH = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[7])))
	qr = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, qq, dH, qr)
	a = m.M
	if bG == 0 {
		goto fw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iL {
		af = bG
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iL + 1
	af = bG
bP:
	iO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+56))
	if iP == 0 {
		goto fx
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	if iQ != 0 {
		goto fy
	}
fx:
	qv = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qv
	qw = m.G1
	qx = m.G16
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+72129, b+80)
	a = m.M
fz:
	iR = 0
	K = o
	L = iR
	N = af
	O = r
	P = 1735
	Q = iR
	goto c
fn:
	iv = 0
	qe = m.Env.PyObject_RichCompare(m, A, ip, int32(2))
	a = m.M
	iw = Fn963(m, qe)
	a = m.M
	if iv <= iw {
		cC = iw
		goto W
	}
	aW = o
	aX = A
	aY = r
	aZ = 1733
	a0 = iv
	goto i
fp:
	if dE == 0 {
		goto fA
	}
	if bD&64 != 0 {
		goto fB
	}
	it = 28
fC:
	iu = A + it
fD:
	qd = *(*int32)(unsafe.Add(a, uint32(iu)))
	bE = qd
	goto y
fq:
	qa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(qa))))
	bE = qb
	goto y
fo:
	if dE == 0 {
		goto fE
	}
	if bD&64 != 0 {
		goto fF
	}
	is = 28
fG:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+is))))
	bE = p7
	goto y
fr:
	ir = 20
	goto fs
fE:
	p8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(p8))))
	bE = p9
	goto y
fF:
	is = 20
	goto fG
fA:
	qc = *(*int32)(unsafe.Add(a, uint32(A)+28))
	iu = qc
	goto fD
fB:
	it = 20
	goto fC
ft:
	iB = m.Env.PyErr_Occurred(m)
	a = m.M
	if iB == 0 {
		goto fH
	}
	qh = m.G20
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iB, qi)
	a = m.M
	if qj == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	iC = Fn783(m, dF)
	a = m.M
	if iC == 0 {
		goto bp
	}
	ab = iC
	goto bM
fu:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	dG = 0
	cE = m.Env.PyObject_VectorcallMethod(m, qp, b+296, int32(-2147483646), dG)
	a = m.M
	if cE == dG {
		jH = dG
		goto bq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iG {
		goto z
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iH
	if iH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto z
bN:
	iF = 0
	qn = m.Env.PyList_Append(m, c, ab)
	a = m.M
	if iF <= qn {
		goto z
	}
	jH = iF
	goto bq
fw:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto fI
	}
	qs = m.G20
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iM, qt)
	a = m.M
	if qu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	iN = Fn783(m, dH)
	a = m.M
	if iN == 0 {
		goto U
	}
	af = iN
	goto bP
fJ:
	qC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qD = m.G32
	if qC == qD {
		goto fK
	}
	a6 = 0
	iW = -2147483647
	bI = af
	iX = aI
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a6
	u = Fn772(m, bI, iX, iW)
	a = m.M
	if a6 == 0 {
		goto X
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iY {
		goto X
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	if iZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
X:
	i0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i0 {
		goto bQ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i1
	if i1 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bQ:
	i2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i2 {
		goto bR
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i3
	if i3 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bR:
	if u == 0 {
		goto U
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qE = m.G13
	if i4 == qE {
		goto fM
	}
	qF = m.G11
	if i4 != qF {
		goto fN
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if i5 != 2 {
		bJ = i5
		goto bS
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i7 {
		i8 = i6
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = i7 + 1
	qG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i8 = qG
fO:
	dK = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if i9 <= 1073741823 {
		jg = i9
		jh = cF
		dN = dK
		goto bT
	}
	bK = cF
	bL = dK
bU:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		J = bK
		ak = bL
		goto A
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj == 0 {
		jp = u
		jq = bK
		jr = bL
		goto bV
	}
	J = bK
	ak = bL
A:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto bW
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bW:
	ju = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ju {
		goto bX
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jv
	if jv != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bX:
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qS = m.G11
	if qR != qS {
		goto fP
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jw <= cH {
		goto bY
	}
	if cH <= jw>>1 {
		goto bY
	}
	jx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jx {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jx + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cH + 1
	qT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qT+cH<<2))) = J
fR:
	q = ak
	n = J
	goto k
fy:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[14])))
	bH = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, o, qB)
	a = m.M
	if bH != 0 {
		goto fJ
	}
	goto fz
fK:
	dI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iS {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iS + 1
fS:
	iT = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT + 1
fT:
	iU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iU {
		goto bZ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iV
	if iV != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bZ:
	a6 = dJ
	iW = 2
	bI = dI
	iX = b + 296
	goto fL
b0:
	goto eK
bV:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	J = jq
	ak = jr
	goto A
fU:
	jk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jk {
		goto b1
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jl
	if jl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b1:
	qO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(qO)+112))
	ay = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if ay != 0 {
		goto fV
	}
	jB = 0
	goto b0
b2:
	aQ = o
	aR = u
	aS = 1735
	aT = r
	aU = 0
	goto f
fN:
	T = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if T != 0 {
		goto fU
	}
	goto b2
bT:
	*(*int32)(unsafe.Add(a, uint32(dN))) = jg + 1
	bK = jh
	bL = dN
	goto bU
fW:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	je = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < je {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = je + 1
fX:
	dM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	jf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741824 <= jf {
		bK = cG
		bL = dM
		goto bU
	}
	jg = jf
	jh = cG
	dN = dM
	goto bT
bS:
	if bJ < 3 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	qH = m.G1
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, qH+107293, b+96)
	a = m.M
	goto b2
fM:
	ja = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ja == 2 {
		goto fW
	}
	bJ = ja
	goto bS
fY:
	dL = 0
	jb = 1735
	if !(dL <= bJ) {
		aQ = o
		aR = u
		aS = jb
		aT = r
		aU = dL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	jc = m.G1
	if bJ == 1 {
		goto fZ
	}
	jd = 29282
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc + jd
	qL = m.G34
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, jc+56032, b+112)
	a = m.M
	aQ = o
	aR = u
	aS = jb
	aT = r
	aU = dL
	goto f
fZ:
	jd = 107829
	goto f0
fV:
	bM = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if bM == 0 {
		jB = 1
		goto b0
	}
	jm = 0
	qP = m.T0[dO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	qQ = Fn1038(m, qP, 2)
	a = m.M
	if !(jm <= qQ) {
		b0 = o
		b1 = T
		b2 = jm
		b3 = ay
		b4 = r
		b5 = 1735
		b6 = bM
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jn {
		J = ay
		ak = bM
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jo
	if jo != 0 {
		J = ay
		ak = bM
		goto A
	}
	jp = T
	jq = ay
	jr = bM
	goto bV
b3:
	f = ak
	g = b
	h = c
	i = J
	j = 1736
	goto a
fP:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	jy = 0
	cI = m.Env.PyObject_VectorcallMethod(m, qW, b+296, int32(-2147483646), jy)
	a = m.M
	if cI == jy {
		goto b3
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jz {
		q = ak
		n = J
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jA
	if jA != 0 {
		q = ak
		n = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto fR
bY:
	qU = m.Env.PyList_Append(m, c, J)
	a = m.M
	if 0 <= qU {
		q = ak
		n = J
		goto k
	}
	goto b3
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jB
	jF = m.G1
	if ay != 0 {
		goto f1
	}
	jG = 29282
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jF + jG
	qY = m.G34
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, jF+56032, b+128)
	a = m.M
	cJ = o
	cK = dP
	cL = ay
	cM = jE
	cN = r
	goto v
f1:
	jG = 107829
	goto f2
eI:
	jO = 107829
	goto eJ
eE:
	jX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= jX {
		jY = jX
		goto eF
	}
	f = k
	g = b
	h = c
	i = l
	j = 1737
	goto a
eG:
	dV = 0
	B = Fn948(m, k, dV, dV)
	a = m.M
	if B != 0 {
		goto f3
	}
	f = k
	g = b
	h = c
	i = l
	j = 1739
	goto a
eH:
	rb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[10])))
	rc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if j0 == 0 {
		goto f4
	}
	rd = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, az, jZ)
	a = m.M
	al = rd
f5:
	if al != 0 {
		goto f6
	}
	j1 = 0
	K = k
	L = j1
	N = az
	O = l
	P = 1738
	Q = j1
	goto c
f4:
	re = m.Env.PyObject_GetAttr(m, az, jZ)
	a = m.M
	al = re
	goto f5
f6:
	j2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j2 {
		goto b4
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j3
	if j3 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b4:
	rf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rg = m.G32
	if rf == rg {
		goto f7
	}
	bN = al
	j8 = -2147483647
	dU = 0
	j9 = aI
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dU
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ri
	bO = Fn772(m, bN, j9, j8)
	a = m.M
	Fn746(m, dU)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ka {
		goto b5
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kb
	if kb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
b5:
	cO = 1738
	if bO == 0 {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	kc = 0
	Fn815(m, bO, kc, kc)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kd {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ke
	if ke != 0 {
		f = k
		g = b
		h = c
		i = l
		j = cO
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = cO
	goto a
f7:
	dS = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j4 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j4 + 1
f9:
	j5 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < j5 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = j5 + 1
ga:
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto b6
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b6:
	bN = dS
	j8 = 2
	dU = dT
	j9 = b + 296
	goto f8
f3:
	rj = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[16])))
	if B == kf {
		cP = dV
		goto Y
	}
	rk = m.G5
	if B != rk {
		goto gb
	}
	cP = 1
Y:
	ko = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b7:
	if cP == 0 {
		goto gc
	}
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[8])))
	aA = Fn769(m, ry)
	a = m.M
	if aA != 0 {
		goto gd
	}
	f = k
	g = b
	h = c
	i = l
	j = 1740
	goto a
gb:
	rl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rm = m.G33
	if rl != rm {
		goto ge
	}
	rn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if rn != 1 {
		goto gf
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dW = bP & 32
	kg = int32(uint32(bP)>>2) & 7
	if kg == 1 {
		goto gg
	}
	if kg != 2 {
		goto gh
	}
	if dW == 0 {
		goto gi
	}
	if bP&64 != 0 {
		goto gj
	}
	kh = 28
gk:
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(B+kh))))
	bQ = ro
B:
	if bQ == 58 {
		kl = 2
		goto gl
	}
gf:
	kl = 3
gl:
	cP = base.B2i32(3 == kl)
	goto Y
ge:
	km = 0
	rw = m.Env.PyObject_RichCompare(m, B, kf, int32(3))
	a = m.M
	kn = Fn963(m, rw)
	a = m.M
	if km <= kn {
		cP = kn
		goto Y
	}
	aW = k
	aX = B
	aY = l
	aZ = 1739
	a0 = km
	goto i
gh:
	if dW == 0 {
		goto gm
	}
	if bP&64 != 0 {
		goto gn
	}
	kj = 28
gp:
	kk = B + kj
gq:
	rv = *(*int32)(unsafe.Add(a, uint32(kk)))
	bQ = rv
	goto B
gi:
	rs = *(*int32)(unsafe.Add(a, uint32(B)+28))
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(rs))))
	bQ = rt
	goto B
gg:
	if dW == 0 {
		goto gr
	}
	if bP&64 != 0 {
		goto gs
	}
	ki = 28
gt:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(B+ki))))
	bQ = rp
	goto B
gj:
	kh = 20
	goto gk
gr:
	rq = *(*int32)(unsafe.Add(a, uint32(B)+28))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(rq))))
	bQ = rr
	goto B
gs:
	ki = 20
	goto gt
gm:
	ru = *(*int32)(unsafe.Add(a, uint32(B)+28))
	kk = ru
	goto gq
gn:
	kj = 20
	goto gp
gc:
	kL = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[0])))
	d1 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[17])))
	rP = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, rO, d1, rP)
	a = m.M
	if bT == 0 {
		goto gu
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kM {
		U = bT
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = kM + 1
	U = bT
b8:
	rT = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[18])))
	rU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(rU)+64))
	if kQ == 0 {
		goto gv
	}
	d2 = 1742
	rV = m.G1
	rW = m.Env.Py_EnterRecursiveCall(m, rV+14230)
	a = m.M
	if rW == 0 {
		goto gw
	}
	aq = k
	ar = U
	as = l
	at = d2
	au = 0
	goto h
gd:
	rz = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[10])))
	rA = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if kr == 0 {
		goto gx
	}
	rB = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, aA, kq)
	a = m.M
	ac = rB
gy:
	if ac != 0 {
		goto gz
	}
	cb = k
	cc = b
	cd = c
	ce = l
	cf = 1740
	cg = aA
	goto ah
gx:
	rC = m.Env.PyObject_GetAttr(m, aA, kq)
	a = m.M
	ac = rC
	goto gy
gz:
	ks = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ks {
		goto b9
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kt
	if kt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b9:
	rD = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[19])))
	ku = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ku {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ku + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cQ
	dX = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[12])))
	aB = m.Env.PyObject_VectorcallMethod(m, rF, b+296, int32(-2147483646), dX)
	a = m.M
	Fn746(m, cQ)
	a = m.M
	kv = 1741
	if aB == 0 {
		K = k
		L = dX
		N = ac
		O = l
		P = kv
		Q = 0
		goto c
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	rG = m.G33
	if kw == rG {
		goto gB
	}
	rH = m.G5
	if aB != rH {
		kx = m.G1
		rI = *(*int32)(unsafe.Add(a, uint32(kw)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
		rJ = m.G16
		rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
		rL = m.Env.PyErr_Format(m, rK, kx+29047, b+48)
		a = m.M
		K = k
		L = dX
		N = ac
		O = l
		P = kv
		Q = aB
		goto c
	}
gB:
	rM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	rN = m.G32
	if rM == rN {
		goto gC
	}
	kC = -2147483647
	d0 = 0
	bR = ac
	kD = aI
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bS = Fn772(m, bR, kD, kC)
	a = m.M
	Fn746(m, d0)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kE {
		goto ca
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kF
	if kF != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ca:
	kG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kG {
		goto cb
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kH
	if kH != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cb:
	cR = 1740
	if bS == 0 {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	kI = 0
	Fn815(m, bS, kI, kI)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kJ {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kK
	if kK != 0 {
		f = k
		g = b
		h = c
		i = l
		j = cR
		goto a
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = cR
	goto a
gC:
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ky {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ky + 1
gE:
	kz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kz {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kz + 1
gF:
	kA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kA {
		goto cc
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kB
	if kB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cc:
	kC = 2
	d0 = dZ
	bR = dY
	kD = b + 296
	goto gD
gu:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto cd
	}
	rQ = m.G20
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_GivenExceptionMatches(m, kN, rR)
	a = m.M
	if rS != 0 {
		goto gG
	}
	f = k
	g = b
	h = c
	i = l
	j = 1742
	goto a
cd:
	kO = Fn783(m, d1)
	a = m.M
	if kO != 0 {
		U = kO
		goto b8
	}
	f = k
	g = b
	h = c
	i = l
	j = 1742
	goto a
gG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
ce:
	kU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kU {
		goto cf
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kV
	if kV != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cf:
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r2 = m.G11
	if r1 != r2 {
		goto gH
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW <= cS {
		goto cg
	}
	if cS <= kW>>1 {
		goto cg
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kX {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kX + 1
gI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r3+cS<<2))) = ag
C:
	k1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k1 {
		goto ch
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k2
	if k2 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+56))
	if k4 == 0 {
		goto gJ
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	if k5 != 0 {
		goto gK
	}
gJ:
	r7 = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r7
	r8 = m.G1
	r9 = m.G16
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_Format(m, sa, r8+72129, b+32)
	a = m.M
	f = k
	g = b
	h = c
	i = l
	j = 1743
	goto a
gv:
	kS = 0
	kT = m.Env.PyObject_Call(m, U, kP, kS)
	a = m.M
	if kT != 0 {
		ag = kT
		goto ce
	}
	aq = k
	ar = U
	as = l
	at = 1742
	au = kS
	goto h
gw:
	d3 = 0
	kR = m.T0[kQ].(func(*base.Module, int32, int32, int32) int32)(m, U, kP, d3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kR != 0 {
		ag = kR
		goto ce
	}
	rX = m.Env.PyErr_Occurred(m)
	a = m.M
	if rX != 0 {
		aq = k
		ar = U
		as = l
		at = d2
		au = d3
		goto h
	}
	rY = m.G1
	rZ = m.G24
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	m.Env.PyErr_SetString(m, r0, rY+53462)
	a = m.M
	aq = k
	ar = U
	as = l
	at = d2
	au = d3
	goto h
ci:
	K = k
	L = 0
	N = ag
	O = l
	P = 1742
	Q = k8
	goto c
gH:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	d4 = 0
	cT = m.Env.PyObject_VectorcallMethod(m, r6, b+296, int32(-2147483646), d4)
	a = m.M
	if cT == d4 {
		k8 = d4
		goto ci
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kZ {
		goto C
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = k0
	if k0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	goto C
cg:
	kY = 0
	r4 = m.Env.PyList_Append(m, c, ag)
	a = m.M
	if kY <= r4 {
		goto C
	}
	k8 = kY
	goto ci
gK:
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[14])))
	d5 = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, k, sd)
	a = m.M
	if d5 == 0 {
		f = k
		g = b
		h = c
		i = l
		j = 1743
		goto a
	}
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU == 0 {
		k6 = 0
		K = k
		L = k6
		N = d5
		O = l
		P = 1743
		Q = k6
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k7 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k7 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(cU)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = c
	ch = k
	mz = b
	mA = cU
	ci = c
	cj = l
	goto cC
ev:
	ld = 107829
	goto ew
cX:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto cj
	}
	sk = m.G20
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = m.Env.PyErr_GivenExceptionMatches(m, lj, sl)
	a = m.M
	if sm != 0 {
		goto gM
	}
	f = d
	g = b
	h = c
	i = e
	j = 1715
	goto a
cj:
	lk = Fn783(m, d6)
	a = m.M
	if lk != 0 {
		ad = lk
		goto aw
	}
	f = d
	g = b
	h = c
	i = e
	j = 1715
	goto a
gM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
ck:
	D = d
	E = ad
	F = 0
	G = lx
	H = e
	I = 1715
	goto b
cY:
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	d7 = 0
	cX = m.Env.PyObject_VectorcallMethod(m, ss, b+296, int32(-2147483646), d7)
	a = m.M
	if cX == d7 {
		lx = d7
		goto ck
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lo {
		goto n
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lp
	if lp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto n
ax:
	ln = 0
	sq = m.Env.PyList_Append(m, c, ad)
	a = m.M
	if ln <= sq {
		goto n
	}
	lx = ln
	goto ck
c1:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[14])))
	cY = m.T0[lu].(func(*base.Module, int32, int32) int32)(m, d, sz)
	a = m.M
	if cY == 0 {
		goto c2
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lv {
		d = cY
		goto d
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lw
	if lw != 0 {
		d = cY
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = cY
	goto d
cU:
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ly {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = ly + 1
gN:
	lz = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < lz {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = lz + 1
gO:
	lA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lA {
		goto cl
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lB
	if lB != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cl:
	lC = 2
	bV = d8
	a7 = d9
	lD = b + 296
	goto cV
cW:
	lI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sC = m.G13
	if lI == sC {
		goto gP
	}
	sD = m.G11
	if lI != sD {
		goto cO
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lJ != 2 {
		bW = lJ
		goto cm
	}
	lK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lL {
		lM = lK
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lL + 1
	sE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	lM = sE
gQ:
	ea = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if lN <= 1073741823 {
		ed = ea
		lX = cZ
		lY = lN
		goto as
	}
	bX = ea
	bY = cZ
	goto L
cm:
	if bW < 3 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 2
	sF = m.G1
	sG = m.G34
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = m.Env.PyErr_Format(m, sH, sF+107293, b+240)
	a = m.M
	goto ar
gP:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lO == 2 {
		goto cP
	}
	bW = lO
	goto cm
gR:
	eb = 0
	lP = 1712
	if eb <= bW {
		goto cR
	}
	lQ = v
	lR = eb
	lS = lP
	goto at
cS:
	lU = 107829
	goto cT
cN:
	bZ = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bZ == 0 {
		mj = 1
		goto al
	}
	sN = m.T0[ee].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	sO = Fn1038(m, sN, 2)
	a = m.M
	if !(0 <= sO) {
		K = d
		L = bZ
		N = aV
		O = e
		P = 1712
		Q = V
		goto c
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l5 {
		ah = bZ
		C = aV
		goto j
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l6
	if l6 != 0 {
		ah = bZ
		C = aV
		goto j
	}
	l7 = V
	l8 = bZ
	l9 = aV
	goto ap
cn:
	goto cJ
cK:
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	mg = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, sU, b+296, int32(-2147483646), mg)
	a = m.M
	if c2 == mg {
		goto cn
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mh {
		d = ah
		e = C
		goto d
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = mi
	if mi != 0 {
		d = ah
		e = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	d = ah
	e = C
	goto d
ao:
	sS = m.Env.PyList_Append(m, c, C)
	a = m.M
	if 0 <= sS {
		d = ah
		e = C
		goto d
	}
	goto cn
cH:
	mn = 107829
	goto cI
}
func Fn1527(m *base.Module, l0 int32) int32 {
	a := m.M
	var j2, c, j3, co, j4, j5, j6, cp, cq, bm, bn, cr, cs, ct, cu, cv int32
	var cw, bC, j7, j8, j9, ka, bD, cx, bE, cy, kb, cz, bF, kc, bG, kd int32
	var cA, bH, cB, cC, bI, cD, cE, bJ, t, a1, cF, cG, bK, ke, kf, ai int32
	var bo, J, kg, kh, cH, cI, ki, cJ, cK, bL, a2, kj, kk, bM, bp, bN int32
	var bO, bq, br, bP, bQ, bs, bR, kl, km, cL, cM, bt, kn, bu, cN, cO int32
	var ko, cP, cQ, bS, bv, cR, kp, cS, cT, bT, bU, cU, cV, cW, cX, cY int32
	var bV, a3, kq, kr, ks, cZ, a4, kt, c0, ku, c1, kv, c2, kw, c3, kx int32
	var c4, ky, a5, a6, c5, c6, c7, c8, c9, kz, da, kA, kB, kC, db, a7 int32
	var dc, dd, de, df, kD, kE, dg, kF, kG, kH, kI, bW, kJ, kK, kL, kM int32
	var bX, kN, kO, dh, kP, kQ, v, kR, bY, di, kS, kT, kU, K, kV, bZ int32
	var kW, kX, aj, dj, dk, kY, kZ, k0, dl, dm, bw, k1, k2, ak, dn, k3 int32
	var k4, k5, do, dp, dq, k6, k7, L, dr, k8, ds, al, dt, k9, la, lb int32
	var du, dv, dw, dx, b0, lc, ld, am, dy, le, lf, lg, dz, dA, bx, lh int32
	var li, an, dB, lj, lk, ll, dC, dD, dE, lm, ln, N, dF, lo, dG, ao int32
	var dH, lp, lq, lr, dI, dJ, dK, dL, dM, ls, lt, O, dN, lu, dO, ap int32
	var dP, lv, lw, lx, dQ, dR, dS, dT, b1, ly, lz, lA, lB, b2, lC, lD int32
	var lE, lF, b3, lG, lH, lI, lJ, b4, lK, lL, lM, lN, b5, lO, lP, lQ int32
	var lR, b6, lS, lT, lU, lV, b7, lW, lX, lY, lZ, d, r, by, l1, l2 int32
	var P, l3, l4, aq, l5, ar, dU, dV, dW, dX, dY, l6, l7, l8, dZ, d0 int32
	var b8, l9, ma, Q, d1, mb, mc, as, md, at, d2, d3, d4, d5, d6, me int32
	var mf, mg, d7, d8, d9, mh, mi, R, mj, mk, au, ea, ml, av, eb, ec int32
	var ed, ee, ef, mm, mn, mo, eg, eh, b9, mp, mq, S, ei, mr, ms, aw int32
	var mt, ax, ej, ek, el, em, en, mu, mv, mw, eo, ep, eq, mx, my, T int32
	var mz, mA, ay, er, mB, az, es, et, eu, ev, ew, mC, mD, mE, ex, ey int32
	var ca, mF, mG, U, ez, mH, mI, aA, mJ, aB, eA, eB, eC, eD, eE, mK int32
	var mL, mM, eF, eG, eH, mN, mO, V, mP, mQ, aC, eI, mR, aD, eJ, eK int32
	var eL, eM, eN, mS, mT, mU, eO, eP, cb, mV, mW, W, eQ, mX, mY, aE int32
	var mZ, aF, eR, eS, eT, eU, eV, m0, m1, m2, eW, eX, eY, m3, m4, X int32
	var m5, m6, aG, eZ, m7, aH, e0, e1, e2, e3, e4, m8, m9, na, e5, e6 int32
	var cc, nb, nc, Y, e7, nd, ne, aI, nf, aJ, e8, e9, fa, fb, fc, ng int32
	var nh, ni, fd, fe, ff, nj, nk, Z, nl, nm, aK, fg, nn, aL, fh, fi int32
	var fj, fk, fl, no, np, nq, fm, fn, cd, nr, ns, aa, fo, nt, nu, aM int32
	var nv, aN, fp, fq, fr, fs, ft, nw, nx, ny, fu, fv, bz, fw, nz, nA int32
	var nB, nC, nD, ab, nE, nF, aO, fx, nG, aP, fy, fz, fA, fB, fC, nH int32
	var nI, nJ, fD, fE, ce, nK, nL, ac, fF, nM, nN, aQ, nO, aR, fG, fH int32
	var fI, fJ, fK, nP, nQ, nR, fL, fM, nS, nT, aS, nU, nV, nW, aT, fN int32
	var fO, fP, fQ, nX, nY, nZ, fR, fS, n0, n1, aU, n2, n3, n4, aV, fT int32
	var fU, fV, fW, n5, n6, n7, fX, fY, n8, n9, aW, fZ, aX, f0, f1, f2 int32
	var f3, oa, ob, oc, f4, f5, cf, od, oe, ad, f6, of, og, aY, oh, aZ int32
	var f7, f8, f9, ga, gb, oi, oj, ok, gc, gd, ge, gf, ol, om, on, gg int32
	var gh, b, gi, q, gj, oo, op, oq, gk, gl, or, os, ot, gm, gn, ou int32
	var ov, ow, gp, gq, ox, oy, oz, gr, gs, oA, oB, oC, gt, gu, oD, oE int32
	var oF, gv, gw, oG, oH, oI, gx, gy, oJ, oK, oL, gz, gA, oM, oN, oO int32
	var gB, gC, oP, oQ, oR, gD, gE, oS, oT, oU, gF, gG, oV, oW, oX, gH int32
	var gI, oY, oZ, o0, gJ, gK, o1, o2, o3, gL, gM, o4, o5, o6, gN, gO int32
	var o7, o8, o9, gP, gQ, pa, pb, pc, gR, gS, pd, pe, pf, gT, gU, pg int32
	var ph, pi, gV, gW, pj, pk, pl, gX, gY, pm, pn, po, gZ, g0, pp, pq int32
	var pr, g1, g2, ps, pt, pu, g3, g4, pv, pw, px, g5, g6, py, pz, pA int32
	var g7, g8, pB, pC, pD, g9, ha, pE, pF, pG, hb, hc, pH, pI, pJ, hd int32
	var he, pK, pL, pM, hf, hg, pN, pO, pP, hh, hi, pQ, pR, pS, hj, hk int32
	var pT, pU, pV, hl, hm, pW, pX, pY, hn, ho, pZ, p0, p1, hp, hq, p2 int32
	var p3, p4, hr, hs, p5, p6, p7, ht, hu, p8, p9, qa, hv, hw, qb, qc int32
	var qd, hx, hy, qe, qf, qg, hz, hA, qh, qi, qj, hB, hC, qk, ql, qm int32
	var hD, hE, qn, qo, qp, hF, hG, qq, qr, qs, hH, hI, qt, qu, qv, hJ int32
	var hK, qw, qx, qy, hL, hM, qz, qA, qB, hN, hO, qC, qD, qE, hP, hQ int32
	var qF, qG, qH, hR, hS, qI, qJ, qK, hT, hU, qL, qM, qN, hV, hW, qO int32
	var qP, qQ, hX, hY, qR, qS, qT, hZ, h0, qU, qV, qW, h1, h2, qX, qY int32
	var qZ, h3, h4, q0, q1, q2, h5, h6, q3, q4, q5, h7, h8, q6, q7, q8 int32
	var h9, ia, q9, ra, rb, ib, ic, z, id, rc, rd, re, rf, ie, ig, rg int32
	var rh, ri, ih, ii, a8, rj, rk, rl, rm, A, rn, ro, cg, ij, ik, il int32
	var rp, rq, rr, im, in, a9, rs, rt, ru, rv, ae, rw, io, ip, rx, ry int32
	var rz, iq, ir, ba, rA, rB, rC, rD, af, rE, is, it, rF, rG, rH, iu int32
	var iv, bb, rI, rJ, rK, rL, ag, rM, ch, iw, rN, rO, rP, ix, iy, ci int32
	var rQ, rR, rS, j, bA, bc, rT, rU, rV, rW, u, iz, rX, cj, rY, rZ int32
	var iA, r0, r1, iB, r2, r3, r4, r5, r6, iC, r7, r8, iD, iE, iF, iG int32
	var iH, bd, r9, sa, sb, sc, B, sd, se, sf, sg, iI, sh, si, iJ, iK int32
	var iL, iM, iN, be, sj, sk, sl, sm, C, sn, so, sp, sq, iO, sr, ss int32
	var iP, iQ, iR, iS, iT, bf, st, su, sv, sw, D, sx, sy, sz, sA, iU int32
	var sB, sC, iV, iW, iX, iY, iZ, bg, sD, sE, sF, sG, E, sH, sI, sJ int32
	var sK, i0, sL, sM, i1, i2, i3, i4, i5, bh, sN, sO, sP, sQ, F, sR int32
	var sS, sT, sU, i6, sV, sW, i7, i8, i9, ja, jb, bi, sX, sY, sZ, s0 int32
	var G, s1, s2, s3, s4, jc, s5, s6, jd, je, jf, jg, jh, bj, s7, s8 int32
	var s9, ta, H, tb, tc, td, te, ji, tf, tg, jj, jk, jl, jm, jn, bk int32
	var th, ti, tj, tk, I, tl, tm, tn, to, jo, tp, tq, jp, jq, jr, js int32
	var jt, ju, tr, ts, ah, tt, jv, jw, tu, tv, tw, jx, jy, jz, jA, a0 int32
	var jB, jC, tx, ty, tz, jD, jE, bl, jF, s, jG, jH, jI, w, x, k int32
	var l, n, jJ, e, i, f, g, h, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, tA, tB, tC, ck, cl, jT, jU, jV, jW, y, o, p, tD, jX, tE int32
	var tF, cm, jY, bB, tG, jZ, j0, tH, tI, tJ, tK, tL, tM, j1, cn int32
	var tN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kb, rn, rw, rE, rM, rX, sd, sn, sx, sH, sR, s1, tb, tl, tt
	j2 = m.G0
	c = j2 - 256
	m.G0 = c
	j3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[20])))
	if co == 0 {
		goto aY
	}
	if co != l0 {
		goto aZ
	}
	cn = 0
m:
	m.G0 = c + 256
	return cn
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
a0:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[20]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[21]))) = bm
	bn = 0
	if bm == bn {
		y = bn
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
a1:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[22]))) = ct
	if ct == 0 {
		y = bn
		goto e
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[23]))) = cv
	if cv == 0 {
		y = bn
		goto e
	}
	cw = 0
	bC = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, bC+88977, j8)
	a = m.M
	if j9 < cw {
		y = cw
		goto e
	}
	ka = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(ka)))
	if bD&-65536 == 51314688 {
		goto a2
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bD)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 12809
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE + 58431
	cy = c + 48
	kb = m.Env.PyOS_snprintf(m, cy, int32(200), bE+79963, c+cx)
	a = m.M
	cz = 1
	bF = 0
	kc = m.Env.PyErr_WarnEx(m, bF, cy, cz)
	a = m.M
	if kc < bF {
		o = cz
		p = bF
		goto c
	}
a2:
	bG = 0
	kd = m.G1
	cA = m.Env.PyTuple_New(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[24]))) = cA
	if cA == bG {
		y = bG
		goto e
	}
	bH = 0
	cB = m.G1
	cC = m.Env.PyBytes_FromStringAndSize(m, cB+107829, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[25]))) = cC
	if cC == bH {
		y = bH
		goto e
	}
	bI = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+107829, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[26]))) = cE
	if cE == bI {
		y = bI
		goto e
	}
	bJ = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bJ, int32(5601))
	a = m.M
	if t == bJ {
		o = 1
		p = bJ
		goto c
	}
	a1 = t + 16
	cF = 0
	cG = cF
	bK = cF
a3:
	ke = m.G1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+187664+bK))))
	ai = cG
	bo = kf | 65280
	J = bK + 1
a4:
	if bo&1 == 0 {
		goto a5
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+187664+J))))
	*(*uint8)(unsafe.Add(a, uint32(a1+ai))) = uint8(kh)
	cH = 1
	bq = ai + cH
	br = J + cH
a6:
	if 5601 <= uint32(bq) {
		goto a7
	}
	if bo&512 == 0 {
		cG = bq
		bK = br
		goto a3
	}
	ai = bq
	bo = int32(uint32(bo) >> 1)
	J = br
	goto a4
aZ:
	j4 = m.G1
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.Env.PyErr_SetString(m, j6, j4+101047)
	a = m.M
	cn = -1
	goto m
g:
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[20])))
	if tM != 0 {
		goto a8
	}
	j1 = -1
a9:
	cn = j1
	goto m
c:
	tD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[20])))
	if jX == 0 {
		goto ba
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[21])))
	if p^1|base.B2i32(tF == 0) != 0 {
		bB = jX
		goto bb
	}
	cm = m.G1
	Fn1541(m, cm+12804, o, cm+1088)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[20])))
	if jY == 0 {
		goto g
	}
	bB = jY
bb:
	tG = m.G1
	*(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[20]))) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jZ {
		goto g
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = j0
	if j0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
e:
	o = 1
	p = y
	goto c
a7:
	if br != 3381 {
		goto bc
	}
	bP = 0
	bQ = bP
	bs = bP
	bR = bP
bd:
	kl = m.G1
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+186624+bs))))
	cL = km & 4095
	cM = 0
	bt = m.Env.PyUnicode_DecodeUTF8(m, a1+bQ, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bt
	if bt == cM {
		bu = bt
		goto n
	}
	if uint32(bR) < 64 {
		bu = bt
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = kn
n:
	if bu != 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	y = 0
	goto e
a5:
	cI = J + 2
	ki = m.G1
	cJ = ki + 187664 + J
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bL = cK & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto bf
	}
	bM = cI
	bp = a2
	bN = bL
p:
	bO = bp + 3
	if bO == 0 {
		goto bg
	}
	base.MemoryCopy(m, a1+ai, a1+(ai-(bN+bp))+-3, bO)
bg:
	bq = bO + ai
	br = bM
	goto a6
bf:
	if !(base.I32_extend8_s(a2) < 0) {
		bM = cI
		bp = a2 & 31
		bN = a2<<2&384 + bL
		goto p
	}
	kj = m.G1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+187664+J+2))))
	bM = J + 3
	bp = kk
	bN = a2<<7&16256 + bL
	goto p
q:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = jV
	p = jW
	goto c
bc:
	tA = m.G1
	tB = m.G6
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	m.Env.PyErr_SetString(m, tC, tA+78467)
	a = m.M
	ck = 0
	cl = 1
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		o = cl
		p = ck
		goto c
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jU
	if jU != 0 {
		o = cl
		p = ck
		goto c
	}
	jV = cl
	jW = ck
	goto q
bh:
	bS = cP
	bv = -52
bi:
	cR = m.G1
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(cR+187600+bv+52))))
	cS = kp & 511
	cT = m.Env.PyBytes_FromStringAndSize(m, a1+bS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+922724+bv+1196))) = cT
	if cT != 0 {
		goto bj
	}
	bT = 0
	bU = 1
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		o = bU
		p = bT
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV == 0 {
		jV = bU
		jW = bT
		goto q
	}
	o = bU
	p = bT
	goto c
be:
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(ko+922724+bs+176))) = bu
	cP = bQ + cL
	cQ = bR + 1
	if cQ != 242 {
		bQ = cP
		bs = bs + 4
		bR = cQ
		goto bd
	}
	goto bh
bk:
	cX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cX {
		goto r
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bV = 176
bl:
	a3 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+922724+bV)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		y = a3
		goto e
	}
	cZ = bV + 4
	if cZ != 1196 {
		bV = cZ
		goto bl
	}
	a4 = 1
	kt = m.G1
	c0 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[27]))) = c0
	if c0 == 0 {
		o = a4
		p = a3
		goto c
	}
	ku = m.G1
	c1 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[28]))) = c1
	if c1 == 0 {
		o = a4
		p = a3
		goto c
	}
	kv = m.G1
	c2 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[29]))) = c2
	if c2 == 0 {
		o = a4
		p = a3
		goto c
	}
	kw = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[30]))) = c3
	if c3 == 0 {
		o = a4
		p = a3
		goto c
	}
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx != 0 {
		goto h
	}
	c4 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if c4 == 0 {
		goto j
	}
	ky = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, ky+95778, int32(9))
	a = m.M
	if a5 == 0 {
		goto j
	}
	a6 = m.Env.PyObject_GetItem(m, c4, a5)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c6
	if c6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a6 == 0 {
		goto j
	}
	c7 = m.Env.PyObject_IsTrue(m, a6)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	if c7 == -1 {
		goto j
	}
	kz = m.G1
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[31]))) = c7
bm:
	kC = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = kC
	db = 1
	a7 = m.Env.PyTuple_Pack(m, db, c)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	dc = m.G1
	dd = Fn1528(m, 0, dc+727264, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[32]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < de {
		dg = dd
		goto bo
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = df
	if df != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bp:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[32])))
	dg = kE
bo:
	if dg != 0 {
		goto u
	}
bn:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto u
	}
	o = db
	p = 1
	goto c
bj:
	cW = bv + 4
	if cW != 0 {
		bS = bS + cS
		bv = cW
		goto bi
	}
	goto bk
h:
	jS = 1
	o = jS
	p = jS
	goto c
j:
	da = 1
	kA = m.G1
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[31]))) = da
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto bm
	}
	o = da
	p = 1
	goto c
u:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG != 0 {
		goto h
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[33])))
	if kI == 0 {
		goto bq
	}
	bW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	kL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	kM = m.Env.PyObject_SetAttr(m, kJ, kK, kL)
	a = m.M
	if kM < 0 {
		goto h
	}
bq:
	bX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bX == 0 {
		goto h
	}
	kN = m.G1
	kO = m.Env.PyDict_GetItemString(m, bX, kN+12809)
	a = m.M
	if kO != 0 {
		goto br
	}
	dh = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[20])))
	kQ = m.Env.PyDict_SetItemString(m, bX, dh+12809, kP)
	a = m.M
	if kQ < 0 {
		goto h
	}
br:
	v = m.G1
	kR = m.G11
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))) = kR
	bY = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))) = bY
	di = v + 923828
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[41]))) = v + 923860
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))) = v + 923748
	kS = Fn1529(m)
	a = m.M
	if kS < 0 {
		goto h
	}
	kT = Fn1530(m)
	a = m.M
	if kT < 0 {
		goto h
	}
	kU = Fn1531(m)
	a = m.M
	if kU < 0 {
		goto h
	}
	K = 1
	kV = Fn1532(m)
	a = m.M
	if kV < 0 {
		y = K
		goto e
	}
	bZ = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kX
	tN = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = tN
	aj = Fn1533(m, c+48, 4)
	a = m.M
	if aj == 0 {
		o = 5
		p = K
		goto c
	}
	dj = 0
	dk = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[21])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[47])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, aj)
	a = m.M
	if dj <= k0 {
		goto bs
	}
	k = 5
	l = aj
	n = dj
b:
	jJ = 0
	e = k
	i = l
	f = n
	g = jJ
	h = jJ
a:
	jK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jK {
		goto v
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jL
	if jL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if f == 0 {
		goto k
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jM {
		goto k
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jN
	if jN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jO {
		goto l
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		o = e
		p = K
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jQ {
		o = e
		p = K
		goto c
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	if jR != 0 {
		o = e
		p = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = e
	p = K
	goto c
bs:
	dl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	bw = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[48])))
	ak = Fn1534(m, k2, bw, bw)
	a = m.M
	if ak == 0 {
		o = 12
		p = K
		goto c
	}
	dn = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[21])))
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[48])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, ak)
	a = m.M
	if !(0 <= k5) {
		k = 12
		l = ak
		n = bw
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	dq = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[50])))
	L = Fn1534(m, k7, c+48, 1)
	a = m.M
	if L == 0 {
		o = 13
		p = 1
		goto c
	}
	dr = 13
	k8 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[49])))
	al = Fn1535(m, L, ds)
	a = m.M
	if al == 0 {
		k = dr
		l = L
		n = bw
		goto b
	}
	dt = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[21])))
	lb = m.Env.PyDict_SetItem(m, la, ds, al)
	a = m.M
	if !(dt <= lb) {
		e = dr
		i = L
		f = al
		g = dt
		h = 0
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto y
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto z
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
z:
	b0 = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[51])))
	am = Fn1534(m, ld, b0, b0)
	a = m.M
	if am == 0 {
		o = 15
		p = 1
		goto c
	}
	dy = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[21])))
	lf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[52])))
	lg = m.Env.PyDict_SetItem(m, le, lf, am)
	a = m.M
	if !(0 <= lg) {
		k = 15
		l = am
		n = b0
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		goto A
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	bx = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[53])))
	an = Fn1534(m, li, bx, bx)
	a = m.M
	if an == 0 {
		o = 16
		p = 1
		goto c
	}
	dB = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21])))
	lk = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[52])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, an)
	a = m.M
	if !(0 <= ll) {
		k = 16
		l = an
		n = bx
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	dE = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[52])))
	N = Fn1534(m, ln, c+48, 1)
	a = m.M
	if N == 0 {
		o = 18
		p = 1
		goto c
	}
	dF = 18
	lo = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[54])))
	ao = Fn1535(m, N, dG)
	a = m.M
	if ao == 0 {
		k = dF
		l = N
		n = bx
		goto b
	}
	dH = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[21])))
	lr = m.Env.PyDict_SetItem(m, lq, dG, ao)
	a = m.M
	if !(dH <= lr) {
		e = dF
		i = N
		f = ao
		g = dH
		h = 0
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	dM = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[56])))
	O = Fn1534(m, lt, c+48, 1)
	a = m.M
	if O == 0 {
		o = 19
		p = 1
		goto c
	}
	dN = 19
	lu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[55])))
	ap = Fn1535(m, O, dO)
	a = m.M
	if ap == 0 {
		w = dN
		x = O
		goto f
	}
	dP = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[21])))
	lx = m.Env.PyDict_SetItem(m, lw, dO, ap)
	a = m.M
	if dP <= lx {
		goto bt
	}
	e = dN
	i = O
	f = ap
	g = dP
	h = 0
	goto a
f:
	k = w
	l = x
	n = 0
	goto b
bt:
	dQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	dS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	b1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[21])))
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[57])))
	lA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[27])))
	lB = m.Env.PyDict_SetItem(m, ly, lz, lA)
	a = m.M
	if !(0 <= lB) {
		o = 23
		p = 1
		goto c
	}
	b2 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[21])))
	lD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	lE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	lF = m.Env.PyDict_SetItem(m, lC, lD, lE)
	a = m.M
	if !(0 <= lF) {
		o = 24
		p = 1
		goto c
	}
	b3 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[21])))
	lH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59])))
	lI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[29])))
	lJ = m.Env.PyDict_SetItem(m, lG, lH, lI)
	a = m.M
	if !(0 <= lJ) {
		o = 25
		p = 1
		goto c
	}
	b4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[21])))
	lL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[60])))
	lM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[30])))
	lN = m.Env.PyDict_SetItem(m, lK, lL, lM)
	a = m.M
	if !(0 <= lN) {
		o = 28
		p = 1
		goto c
	}
	b5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[21])))
	lP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[61])))
	lQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[62])))
	lR = m.Env.PyDict_SetItem(m, lO, lP, lQ)
	a = m.M
	if !(0 <= lR) {
		o = 30
		p = 1
		goto c
	}
	b6 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[21])))
	lT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	lU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[64])))
	lV = m.Env.PyDict_SetItem(m, lS, lT, lU)
	a = m.M
	if !(0 <= lV) {
		o = 31
		p = 1
		goto c
	}
	b7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[21])))
	lX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[65])))
	lY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[66])))
	lZ = m.Env.PyDict_SetItem(m, lW, lX, lY)
	a = m.M
	if !(0 <= lZ) {
		o = 32
		p = 1
		goto c
	}
	d = m.Env.X_PyDict_NewPresized(m, int32(19))
	a = m.M
	if d == 0 {
		o = 38
		p = 1
		goto c
	}
	r = 38
	by = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[57])))
	P = Fn1536(m, l2)
	a = m.M
	if P == by {
		jH = by
		goto G
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[57])))
	aq = Fn1536(m, l4)
	a = m.M
	if aq != 0 {
		goto bu
	}
	e = r
	i = d
	f = P
	g = 0
	h = by
	goto a
G:
	jI = 0
	e = r
	i = d
	f = jI
	g = jI
	h = jH
	goto a
bu:
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ar == 0 {
		e = r
		i = d
		f = P
		g = aq
		h = by
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dY = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[67])))
	l8 = m.Env.PyDict_SetItem(m, d, l7, ar)
	a = m.M
	if !(dY <= l8) {
		e = r
		i = d
		f = dY
		g = 0
		h = ar
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	b8 = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[57])))
	Q = Fn1536(m, ma)
	a = m.M
	if Q == 0 {
		d1 = 0
		e = 39
		i = d
		f = b8
		g = d1
		h = d1
		goto a
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[57])))
	as = Fn1536(m, mc)
	a = m.M
	if as == 0 {
		e = 39
		i = d
		f = b8
		g = 0
		h = Q
		goto a
	}
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = md
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	at = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if at == 0 {
		e = 39
		i = d
		f = b8
		g = as
		h = Q
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	d6 = 0
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[68])))
	mg = m.Env.PyDict_SetItem(m, d, mf, at)
	a = m.M
	if !(d6 <= mg) {
		e = r
		i = d
		f = at
		g = d6
		h = 0
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto M
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	d9 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[57])))
	R = Fn1536(m, mi)
	a = m.M
	if R != 0 {
		goto bv
	}
	ea = 0
bw:
	e = 40
	i = d
	f = ea
	g = 0
	h = d9
	goto a
bx:
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ml
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	av = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if av != 0 {
		goto by
	}
	e = 40
	i = d
	f = R
	g = au
	h = d9
	goto a
bv:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[57])))
	au = Fn1536(m, mk)
	a = m.M
	if au != 0 {
		goto bx
	}
	ea = R
	goto bw
by:
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		goto O
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	ef = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[69])))
	mo = m.Env.PyDict_SetItem(m, d, mn, av)
	a = m.M
	if !(ef <= mo) {
		e = r
		i = d
		f = ef
		g = 0
		h = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eg {
		goto P
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eh
	if eh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	b9 = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[57])))
	S = Fn1536(m, mq)
	a = m.M
	if S == 0 {
		ei = 0
		e = 41
		i = d
		f = b9
		g = ei
		h = ei
		goto a
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[57])))
	aw = Fn1536(m, ms)
	a = m.M
	if aw == 0 {
		e = 41
		i = d
		f = b9
		g = 0
		h = S
		goto a
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mt
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	ax = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if ax == 0 {
		e = 41
		i = d
		f = b9
		g = aw
		h = S
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	el = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < el {
		goto R
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = em
	if em != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	en = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[70])))
	mw = m.Env.PyDict_SetItem(m, d, mv, ax)
	a = m.M
	if !(en <= mw) {
		e = r
		i = d
		f = ax
		g = en
		h = 0
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eo {
		goto S
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ep
	if ep != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	eq = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[57])))
	T = Fn1536(m, my)
	a = m.M
	if T != 0 {
		goto bz
	}
	er = 0
bA:
	e = 46
	i = d
	f = er
	g = 0
	h = eq
	goto a
bB:
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	az = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if az != 0 {
		goto bC
	}
	e = 46
	i = d
	f = T
	g = ay
	h = eq
	goto a
bz:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[57])))
	ay = Fn1536(m, mA)
	a = m.M
	if ay != 0 {
		goto bB
	}
	er = T
	goto bA
bC:
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	eu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	ew = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[71])))
	mE = m.Env.PyDict_SetItem(m, d, mD, az)
	a = m.M
	if !(ew <= mE) {
		e = r
		i = d
		f = ew
		g = 0
		h = az
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	ca = 0
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[57])))
	U = Fn1536(m, mG)
	a = m.M
	if U == 0 {
		ez = 0
		e = 47
		i = d
		f = ca
		g = ez
		h = ez
		goto a
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[57])))
	aA = Fn1536(m, mI)
	a = m.M
	if aA == 0 {
		e = 47
		i = d
		f = ca
		g = 0
		h = U
		goto a
	}
	mJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	aB = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aB == 0 {
		e = 47
		i = d
		f = ca
		g = aA
		h = U
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	eE = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[72])))
	mM = m.Env.PyDict_SetItem(m, d, mL, aB)
	a = m.M
	if !(eE <= mM) {
		e = r
		i = d
		f = aB
		g = eE
		h = 0
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Y:
	eH = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[57])))
	V = Fn1536(m, mO)
	a = m.M
	if V != 0 {
		goto bD
	}
	eI = 0
bE:
	e = 49
	i = d
	f = eI
	g = 0
	h = eH
	goto a
bF:
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mR
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	aD = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aD != 0 {
		goto bG
	}
	e = 49
	i = d
	f = V
	g = aC
	h = eH
	goto a
bD:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[57])))
	aC = Fn1536(m, mQ)
	a = m.M
	if aC != 0 {
		goto bF
	}
	eI = V
	goto bE
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	eN = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[73])))
	mU = m.Env.PyDict_SetItem(m, d, mT, aD)
	a = m.M
	if !(eN <= mU) {
		e = r
		i = d
		f = eN
		g = 0
		h = aD
		goto a
	}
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
	cb = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[57])))
	W = Fn1536(m, mW)
	a = m.M
	if W == 0 {
		eQ = 0
		e = 50
		i = d
		f = cb
		g = eQ
		h = eQ
		goto a
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[57])))
	aE = Fn1536(m, mY)
	a = m.M
	if aE == 0 {
		e = 50
		i = d
		f = cb
		g = 0
		h = W
		goto a
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	aF = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aF == 0 {
		e = 50
		i = d
		f = cb
		g = aE
		h = W
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	eV = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[74])))
	m2 = m.Env.PyDict_SetItem(m, d, m1, aF)
	a = m.M
	if !(eV <= m2) {
		e = r
		i = d
		f = aF
		g = eV
		h = 0
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	eY = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[57])))
	X = Fn1536(m, m4)
	a = m.M
	if X != 0 {
		goto bH
	}
	eZ = 0
bI:
	e = 51
	i = d
	f = eZ
	g = 0
	h = eY
	goto a
bJ:
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = m7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	aH = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aH != 0 {
		goto bK
	}
	e = 51
	i = d
	f = X
	g = aG
	h = eY
	goto a
bH:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[57])))
	aG = Fn1536(m, m6)
	a = m.M
	if aG != 0 {
		goto bJ
	}
	eZ = X
	goto bI
bK:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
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
	e4 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[75])))
	na = m.Env.PyDict_SetItem(m, d, m9, aH)
	a = m.M
	if !(e4 <= na) {
		e = r
		i = d
		f = e4
		g = 0
		h = aH
		goto a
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
	cc = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[57])))
	Y = Fn1536(m, nc)
	a = m.M
	if Y == 0 {
		e7 = 0
		e = 52
		i = d
		f = cc
		g = e7
		h = e7
		goto a
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[57])))
	aI = Fn1536(m, ne)
	a = m.M
	if aI == 0 {
		e = 52
		i = d
		f = cc
		g = 0
		h = Y
		goto a
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nf
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	aJ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aJ == 0 {
		e = 52
		i = d
		f = cc
		g = aI
		h = Y
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	fa = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fa {
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	if fb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	fc = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[76])))
	ni = m.Env.PyDict_SetItem(m, d, nh, aJ)
	a = m.M
	if !(fc <= ni) {
		e = r
		i = d
		f = aJ
		g = fc
		h = 0
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	ff = 0
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[57])))
	Z = Fn1536(m, nk)
	a = m.M
	if Z != 0 {
		goto bL
	}
	fg = 0
bM:
	e = 53
	i = d
	f = fg
	g = 0
	h = ff
	goto a
bN:
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nn
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aL = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aL != 0 {
		goto bO
	}
	e = 53
	i = d
	f = Z
	g = aK
	h = ff
	goto a
bL:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[57])))
	aK = Fn1536(m, nm)
	a = m.M
	if aK != 0 {
		goto bN
	}
	fg = Z
	goto bM
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto am
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	fl = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[77])))
	nq = m.Env.PyDict_SetItem(m, d, np, aL)
	a = m.M
	if !(fl <= nq) {
		e = r
		i = d
		f = fl
		g = 0
		h = aL
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	cd = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[57])))
	aa = Fn1536(m, ns)
	a = m.M
	if aa == 0 {
		fo = 0
		e = 54
		i = d
		f = cd
		g = fo
		h = fo
		goto a
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[57])))
	aM = Fn1536(m, nu)
	a = m.M
	if aM == 0 {
		e = 54
		i = d
		f = cd
		g = 0
		h = aa
		goto a
	}
	nv = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	aN = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aN == 0 {
		e = 54
		i = d
		f = cd
		g = aM
		h = aa
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fr {
		goto ap
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fs
	if fs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	ft = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[78])))
	ny = m.Env.PyDict_SetItem(m, d, nx, aN)
	a = m.M
	if !(ft <= ny) {
		e = r
		i = d
		f = aN
		g = ft
		h = 0
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	bz = 0
	fw = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[62])))
	nA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[79])))
	nB = m.Env.PyDict_SetItem(m, d, nz, nA)
	a = m.M
	if nB < bz {
		jH = bz
		goto G
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[58])))
	ab = Fn1536(m, nD)
	a = m.M
	if ab != 0 {
		goto bP
	}
	fx = 0
bQ:
	e = 56
	i = d
	f = fx
	g = 0
	h = bz
	goto a
bR:
	nG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nG
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aP != 0 {
		goto bS
	}
	e = 56
	i = d
	f = ab
	g = aO
	h = bz
	goto a
bP:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[58])))
	aO = Fn1536(m, nF)
	a = m.M
	if aO != 0 {
		goto bR
	}
	fx = ab
	goto bQ
bS:
	fy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	fC = 0
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[80])))
	nJ = m.Env.PyDict_SetItem(m, d, nI, aP)
	a = m.M
	if !(fC <= nJ) {
		e = r
		i = d
		f = fC
		g = 0
		h = aP
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fD {
		goto at
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fE
	if fE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	ce = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[58])))
	ac = Fn1536(m, nL)
	a = m.M
	if ac == 0 {
		fF = 0
		e = 57
		i = d
		f = ce
		g = fF
		h = fF
		goto a
	}
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[58])))
	aQ = Fn1536(m, nN)
	a = m.M
	if aQ == 0 {
		e = 57
		i = d
		f = ce
		g = 0
		h = ac
		goto a
	}
	nO = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nO
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	aR = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aR == 0 {
		e = 57
		i = d
		f = ce
		g = aQ
		h = ac
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fG {
		goto au
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fH
	if fH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto av
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
av:
	fK = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[81])))
	nR = m.Env.PyDict_SetItem(m, d, nQ, aR)
	a = m.M
	if !(fK <= nR) {
		e = r
		i = d
		f = aR
		g = fK
		h = 0
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		goto aw
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aw:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[58])))
	aS = Fn1536(m, nT)
	a = m.M
	if aS != 0 {
		goto bT
	}
	fN = 0
bU:
	e = 58
	i = d
	f = fN
	g = 0
	h = 0
	goto a
bV:
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fO {
		goto ax
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fP
	if fP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	fQ = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[82])))
	nZ = m.Env.PyDict_SetItem(m, d, nY, aT)
	a = m.M
	if fQ <= nZ {
		goto bW
	}
	e = r
	i = d
	f = fQ
	g = aT
	h = 0
	goto a
bT:
	nU = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nW
	aT = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aT != 0 {
		goto bV
	}
	fN = aS
	goto bU
bW:
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto ay
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[58])))
	aU = Fn1536(m, n1)
	a = m.M
	if aU != 0 {
		goto bX
	}
	fT = 0
bY:
	e = 59
	i = d
	f = 0
	g = fT
	h = 0
	goto a
bZ:
	fU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	fW = 0
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[84])))
	n7 = m.Env.PyDict_SetItem(m, d, n6, aV)
	a = m.M
	if fW <= n7 {
		goto b0
	}
	e = r
	i = d
	f = aV
	g = fW
	h = 0
	goto a
bX:
	n2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aU
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n4
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aV != 0 {
		goto bZ
	}
	fT = aU
	goto bY
b0:
	fX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fX {
		goto aA
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fY
	if fY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aA:
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[58])))
	aW = Fn1536(m, n9)
	a = m.M
	if aW != 0 {
		goto b1
	}
	f0 = 0
b2:
	e = 60
	i = d
	f = f0
	g = 0
	h = 0
	goto a
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aB
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	f3 = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[83])))
	oc = m.Env.PyDict_SetItem(m, d, ob, aX)
	a = m.M
	if f3 <= oc {
		goto b4
	}
	e = r
	i = d
	f = f3
	g = aX
	h = 0
	goto a
b1:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	aX = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aX != 0 {
		goto b3
	}
	f0 = aW
	goto b2
b4:
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto aC
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f5
	if f5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aC:
	cf = 0
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[58])))
	ad = Fn1536(m, oe)
	a = m.M
	if ad == 0 {
		f6 = 0
		e = 61
		i = d
		f = f6
		g = f6
		h = cf
		goto a
	}
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[58])))
	aY = Fn1536(m, og)
	a = m.M
	if aY == 0 {
		e = 61
		i = d
		f = 0
		g = ad
		h = cf
		goto a
	}
	oh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	aZ = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aZ == 0 {
		e = 61
		i = d
		f = aY
		g = ad
		h = cf
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aD
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	f9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	gb = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[85])))
	ok = m.Env.PyDict_SetItem(m, d, oj, aZ)
	a = m.M
	if !(gb <= ok) {
		e = r
		i = d
		f = gb
		g = 0
		h = aZ
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gc {
		goto aF
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gd
	if gd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	ge = 0
	gf = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[21])))
	om = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[86])))
	on = m.Env.PyDict_SetItem(m, ol, om, d)
	a = m.M
	if !(ge <= on) {
		k = 36
		l = d
		n = ge
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aG
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	b = m.Env.X_PyDict_NewPresized(m, int32(57))
	a = m.M
	if b == 0 {
		o = 66
		p = 1
		goto c
	}
	gi = 0
	q = 66
	gj = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[87])))
	op = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[62])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < gi {
		k = q
		l = b
		n = gi
		goto b
	}
	gk = 0
	gl = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[88])))
	os = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[89])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < gk {
		k = q
		l = b
		n = gk
		goto b
	}
	gm = 0
	gn = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[90])))
	ov = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[91])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < gm {
		k = q
		l = b
		n = gm
		goto b
	}
	gp = 0
	gq = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[92])))
	oy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[93])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < gp {
		k = q
		l = b
		n = gp
		goto b
	}
	gr = 0
	gs = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[94])))
	oB = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[95])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < gr {
		k = q
		l = b
		n = gr
		goto b
	}
	gt = 0
	gu = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[96])))
	oE = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[97])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < gt {
		k = q
		l = b
		n = gt
		goto b
	}
	gv = 0
	gw = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[98])))
	oH = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[99])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < gv {
		k = q
		l = b
		n = gv
		goto b
	}
	gx = 0
	gy = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[100])))
	oK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[77])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < gx {
		k = q
		l = b
		n = gx
		goto b
	}
	gz = 0
	gA = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[101])))
	oN = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[102])))
	oO = m.Env.PyDict_SetItem(m, b, oM, oN)
	a = m.M
	if oO < gz {
		k = q
		l = b
		n = gz
		goto b
	}
	gB = 0
	gC = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[103])))
	oQ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[104])))
	oR = m.Env.PyDict_SetItem(m, b, oP, oQ)
	a = m.M
	if oR < gB {
		k = q
		l = b
		n = gB
		goto b
	}
	gD = 0
	gE = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[105])))
	oT = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[106])))
	oU = m.Env.PyDict_SetItem(m, b, oS, oT)
	a = m.M
	if oU < gD {
		k = q
		l = b
		n = gD
		goto b
	}
	gF = 0
	gG = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[107])))
	oW = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[108])))
	oX = m.Env.PyDict_SetItem(m, b, oV, oW)
	a = m.M
	if oX < gF {
		k = q
		l = b
		n = gF
		goto b
	}
	gH = 0
	gI = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[109])))
	oZ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[110])))
	o0 = m.Env.PyDict_SetItem(m, b, oY, oZ)
	a = m.M
	if o0 < gH {
		k = q
		l = b
		n = gH
		goto b
	}
	gJ = 0
	gK = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[111])))
	o2 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[112])))
	o3 = m.Env.PyDict_SetItem(m, b, o1, o2)
	a = m.M
	if o3 < gJ {
		k = q
		l = b
		n = gJ
		goto b
	}
	gL = 0
	gM = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[113])))
	o5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[114])))
	o6 = m.Env.PyDict_SetItem(m, b, o4, o5)
	a = m.M
	if o6 < gL {
		k = q
		l = b
		n = gL
		goto b
	}
	gN = 0
	gO = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[115])))
	o8 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[116])))
	o9 = m.Env.PyDict_SetItem(m, b, o7, o8)
	a = m.M
	if o9 < gN {
		k = q
		l = b
		n = gN
		goto b
	}
	gP = 0
	gQ = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[117])))
	pb = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[118])))
	pc = m.Env.PyDict_SetItem(m, b, pa, pb)
	a = m.M
	if pc < gP {
		k = q
		l = b
		n = gP
		goto b
	}
	gR = 0
	gS = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[119])))
	pe = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[120])))
	pf = m.Env.PyDict_SetItem(m, b, pd, pe)
	a = m.M
	if pf < gR {
		k = q
		l = b
		n = gR
		goto b
	}
	gT = 0
	gU = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[121])))
	ph = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[122])))
	pi = m.Env.PyDict_SetItem(m, b, pg, ph)
	a = m.M
	if pi < gT {
		k = q
		l = b
		n = gT
		goto b
	}
	gV = 0
	gW = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[123])))
	pk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[124])))
	pl = m.Env.PyDict_SetItem(m, b, pj, pk)
	a = m.M
	if pl < gV {
		k = q
		l = b
		n = gV
		goto b
	}
	gX = 0
	gY = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[125])))
	pn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[126])))
	po = m.Env.PyDict_SetItem(m, b, pm, pn)
	a = m.M
	if po < gX {
		k = q
		l = b
		n = gX
		goto b
	}
	gZ = 0
	g0 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[127])))
	pq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[128])))
	pr = m.Env.PyDict_SetItem(m, b, pp, pq)
	a = m.M
	if pr < gZ {
		k = q
		l = b
		n = gZ
		goto b
	}
	g1 = 0
	g2 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[129])))
	pt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[130])))
	pu = m.Env.PyDict_SetItem(m, b, ps, pt)
	a = m.M
	if pu < g1 {
		k = q
		l = b
		n = g1
		goto b
	}
	g3 = 0
	g4 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[131])))
	pw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[132])))
	px = m.Env.PyDict_SetItem(m, b, pv, pw)
	a = m.M
	if px < g3 {
		k = q
		l = b
		n = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[133])))
	pz = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[134])))
	pA = m.Env.PyDict_SetItem(m, b, py, pz)
	a = m.M
	if pA < g5 {
		k = q
		l = b
		n = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[135])))
	pC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[136])))
	pD = m.Env.PyDict_SetItem(m, b, pB, pC)
	a = m.M
	if pD < g7 {
		k = q
		l = b
		n = g7
		goto b
	}
	g9 = 0
	ha = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[137])))
	pF = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[138])))
	pG = m.Env.PyDict_SetItem(m, b, pE, pF)
	a = m.M
	if pG < g9 {
		k = q
		l = b
		n = g9
		goto b
	}
	hb = 0
	hc = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[139])))
	pI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[140])))
	pJ = m.Env.PyDict_SetItem(m, b, pH, pI)
	a = m.M
	if pJ < hb {
		k = q
		l = b
		n = hb
		goto b
	}
	hd = 0
	he = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[141])))
	pL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[142])))
	pM = m.Env.PyDict_SetItem(m, b, pK, pL)
	a = m.M
	if pM < hd {
		k = q
		l = b
		n = hd
		goto b
	}
	hf = 0
	hg = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[143])))
	pO = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[144])))
	pP = m.Env.PyDict_SetItem(m, b, pN, pO)
	a = m.M
	if pP < hf {
		k = q
		l = b
		n = hf
		goto b
	}
	hh = 0
	hi = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[145])))
	pR = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[146])))
	pS = m.Env.PyDict_SetItem(m, b, pQ, pR)
	a = m.M
	if pS < hh {
		k = q
		l = b
		n = hh
		goto b
	}
	hj = 0
	hk = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[147])))
	pU = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[148])))
	pV = m.Env.PyDict_SetItem(m, b, pT, pU)
	a = m.M
	if pV < hj {
		k = q
		l = b
		n = hj
		goto b
	}
	hl = 0
	hm = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[149])))
	pX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[150])))
	pY = m.Env.PyDict_SetItem(m, b, pW, pX)
	a = m.M
	if pY < hl {
		k = q
		l = b
		n = hl
		goto b
	}
	hn = 0
	ho = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[151])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[82])))
	p1 = m.Env.PyDict_SetItem(m, b, pZ, p0)
	a = m.M
	if p1 < hn {
		s = hn
		goto d
	}
	hp = 0
	hq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[152])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[153])))
	p4 = m.Env.PyDict_SetItem(m, b, p2, p3)
	a = m.M
	if p4 < hp {
		s = hp
		goto d
	}
	hr = 0
	hs = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[154])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[155])))
	p7 = m.Env.PyDict_SetItem(m, b, p5, p6)
	a = m.M
	if p7 < hr {
		s = hr
		goto d
	}
	ht = 0
	hu = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[156])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[83])))
	qa = m.Env.PyDict_SetItem(m, b, p8, p9)
	a = m.M
	if qa < ht {
		s = ht
		goto d
	}
	hv = 0
	hw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[157])))
	qc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[158])))
	qd = m.Env.PyDict_SetItem(m, b, qb, qc)
	a = m.M
	if qd < hv {
		s = hv
		goto d
	}
	hx = 0
	hy = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[159])))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[160])))
	qg = m.Env.PyDict_SetItem(m, b, qe, qf)
	a = m.M
	if qg < hx {
		s = hx
		goto d
	}
	hz = 0
	hA = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[161])))
	qi = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[67])))
	qj = m.Env.PyDict_SetItem(m, b, qh, qi)
	a = m.M
	if qj < hz {
		s = hz
		goto d
	}
	hB = 0
	hC = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[162])))
	ql = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[72])))
	qm = m.Env.PyDict_SetItem(m, b, qk, ql)
	a = m.M
	if qm < hB {
		s = hB
		goto d
	}
	hD = 0
	hE = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[163])))
	qo = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[164])))
	qp = m.Env.PyDict_SetItem(m, b, qn, qo)
	a = m.M
	if qp < hD {
		s = hD
		goto d
	}
	hF = 0
	hG = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[165])))
	qr = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[73])))
	qs = m.Env.PyDict_SetItem(m, b, qq, qr)
	a = m.M
	if qs < hF {
		s = hF
		goto d
	}
	hH = 0
	hI = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[166])))
	qu = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[74])))
	qv = m.Env.PyDict_SetItem(m, b, qt, qu)
	a = m.M
	if qv < hH {
		s = hH
		goto d
	}
	hJ = 0
	hK = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[167])))
	qx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[75])))
	qy = m.Env.PyDict_SetItem(m, b, qw, qx)
	a = m.M
	if qy < hJ {
		s = hJ
		goto d
	}
	hL = 0
	hM = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[168])))
	qA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[76])))
	qB = m.Env.PyDict_SetItem(m, b, qz, qA)
	a = m.M
	if qB < hL {
		s = hL
		goto d
	}
	hN = 0
	hO = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[169])))
	qD = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[68])))
	qE = m.Env.PyDict_SetItem(m, b, qC, qD)
	a = m.M
	if qE < hN {
		s = hN
		goto d
	}
	hP = 0
	hQ = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[170])))
	qG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[69])))
	qH = m.Env.PyDict_SetItem(m, b, qF, qG)
	a = m.M
	if qH < hP {
		s = hP
		goto d
	}
	hR = 0
	hS = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[171])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[70])))
	qK = m.Env.PyDict_SetItem(m, b, qI, qJ)
	a = m.M
	if qK < hR {
		s = hR
		goto d
	}
	hT = 0
	hU = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[172])))
	qM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[173])))
	qN = m.Env.PyDict_SetItem(m, b, qL, qM)
	a = m.M
	if qN < hT {
		s = hT
		goto d
	}
	hV = 0
	hW = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[174])))
	qP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[175])))
	qQ = m.Env.PyDict_SetItem(m, b, qO, qP)
	a = m.M
	if qQ < hV {
		s = hV
		goto d
	}
	hX = 0
	hY = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[176])))
	qS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[177])))
	qT = m.Env.PyDict_SetItem(m, b, qR, qS)
	a = m.M
	if qT < hX {
		s = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[178])))
	qV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[179])))
	qW = m.Env.PyDict_SetItem(m, b, qU, qV)
	a = m.M
	if qW < hZ {
		bl = hZ
		goto i
	}
	h1 = 0
	h2 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[180])))
	qY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[71])))
	qZ = m.Env.PyDict_SetItem(m, b, qX, qY)
	a = m.M
	if qZ < h1 {
		bl = h1
		goto i
	}
	h3 = 0
	h4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[181])))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[182])))
	q2 = m.Env.PyDict_SetItem(m, b, q0, q1)
	a = m.M
	if q2 < h3 {
		bl = h3
		goto i
	}
	h5 = 0
	h6 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[183])))
	q4 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[184])))
	q5 = m.Env.PyDict_SetItem(m, b, q3, q4)
	a = m.M
	if q5 < h5 {
		bl = h5
		goto i
	}
	h7 = 0
	h8 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[185])))
	q7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[186])))
	q8 = m.Env.PyDict_SetItem(m, b, q6, q7)
	a = m.M
	if q8 < h7 {
		bl = h7
		goto i
	}
	h9 = 0
	ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[21])))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[187])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, b)
	a = m.M
	if h9 <= rb {
		goto b5
	}
	k = 65
	l = b
	n = h9
	goto b
d:
	jG = 0
	e = q
	i = b
	f = jG
	g = s
	h = jG
	goto a
i:
	jF = 0
	e = q
	i = b
	f = jF
	g = bl
	h = jF
	goto a
b5:
	ib = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ib {
		goto aH
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		o = 134
		p = 1
		goto c
	}
	id = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[62])))
	re = m.G5
	rf = m.Env.PyDict_SetItem(m, z, rd, re)
	a = m.M
	if !(id <= rf) {
		k = 134
		l = z
		n = id
		goto b
	}
	ie = 0
	ig = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[21])))
	rh = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[188])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, z)
	a = m.M
	if !(ie <= ri) {
		k = 130
		l = z
		n = ie
		goto b
	}
	ih = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ih {
		goto aI
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ii
	if ii != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	a8 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[46])))
	rk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[189])))
	rl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
	rm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[190])))
	A = Fn1537(m, a8+727056, rj, rk, rl, rm)
	a = m.M
	if A == 0 {
		o = 139
		p = 1
		goto c
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ro = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cg
	ij = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ij {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij + 1
b6:
	ik = 0
	il = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[21])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[46])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, A)
	a = m.M
	if !(ik <= rr) {
		k = 139
		l = A
		n = ik
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	a9 = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45])))
	rt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[189])))
	ru = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[21])))
	rv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[191])))
	ae = Fn1537(m, a9+727072, rs, rt, ru, rv)
	a = m.M
	if ae == 0 {
		o = 167
		p = 1
		goto c
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	io = 0
	ip = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[21])))
	ry = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[45])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, ae)
	a = m.M
	if !(io <= rz) {
		k = 167
		l = ae
		n = io
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iq {
		goto aK
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ir
	if ir != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	ba = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[192])))
	rB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[189])))
	rC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	rD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[193])))
	af = Fn1537(m, ba+727088, rA, rB, rC, rD)
	a = m.M
	if af == 0 {
		o = 176
		p = 1
		goto c
	}
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	is = 0
	it = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[21])))
	rG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[192])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, af)
	a = m.M
	if !(is <= rH) {
		k = 176
		l = af
		n = is
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	bb = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[194])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[189])))
	rK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	rL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[195])))
	ag = Fn1537(m, bb+727104, rI, rJ, rK, rL)
	a = m.M
	if ag == 0 {
		o = 188
		p = 1
		goto c
	}
	rM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ch = 0
	iw = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[21])))
	rO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[194])))
	rP = m.Env.PyDict_SetItem(m, rN, rO, ag)
	a = m.M
	if !(ch <= rP) {
		k = 188
		l = ag
		n = ch
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	ci = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[44])))
	rR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[189])))
	rS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[196])))
	j = Fn1538(m, rQ, rR, rS)
	a = m.M
	if j == 0 {
		o = 195
		p = 1
		goto c
	}
	bA = 239
	bc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[197])))
	rU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[189])))
	rV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21])))
	rW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[198])))
	u = Fn1537(m, bc+727120, rT, rU, rV, rW)
	a = m.M
	if u == 0 {
		iz = 0
		e = bA
		i = j
		f = ch
		g = iz
		h = iz
		goto a
	}
	rX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	cj = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[199])))
	iA = m.Env.PyObject_CallObject(m, rZ, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = iA
	if iA == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[61])))
	iB = Fn1536(m, r1)
	a = m.M
	if iB == 0 {
		e = bA
		i = j
		f = 0
		g = cj
		h = u
		goto a
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(r2)+8)) = iB
	r3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = r3 + 739
	r4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r5 = m.G9
	r6 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[200])))
	if r4 != r5 {
		goto b7
	}
	r7 = m.Env.PyDict_SetItem(m, j, iC, u)
	a = m.M
	iD = r7
b8:
	iE = 0
	if iE <= iD {
		goto b9
	}
	e = bA
	i = j
	f = 0
	g = iE
	h = u
	goto a
b7:
	r8 = m.Env.PyObject_SetItem(m, j, iC, u)
	a = m.M
	iD = r8
	goto b8
b9:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iF {
		goto aN
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	iH = 283
	bd = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[201])))
	sa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[189])))
	sb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[21])))
	sc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[202])))
	B = Fn1537(m, bd+727136, r9, sa, sb, sc)
	a = m.M
	if B == 0 {
		w = iH
		x = j
		goto f
	}
	sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sf = m.G9
	sg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[203])))
	if se != sf {
		goto ca
	}
	sh = m.Env.PyDict_SetItem(m, j, iI, B)
	a = m.M
	iJ = sh
cb:
	iK = 0
	if iK <= iJ {
		goto cc
	}
	e = iH
	i = j
	f = 0
	g = iK
	h = B
	goto a
ca:
	si = m.Env.PyObject_SetItem(m, j, iI, B)
	a = m.M
	iJ = si
	goto cb
cc:
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	iN = 286
	be = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[204])))
	sk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[189])))
	sl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	sm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[205])))
	C = Fn1537(m, be+727152, sj, sk, sl, sm)
	a = m.M
	if C == 0 {
		w = iN
		x = j
		goto f
	}
	sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sp = m.G9
	sq = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[206])))
	if so != sp {
		goto cd
	}
	sr = m.Env.PyDict_SetItem(m, j, iO, C)
	a = m.M
	iP = sr
ce:
	iQ = 0
	if iQ <= iP {
		goto cf
	}
	e = iN
	i = j
	f = 0
	g = iQ
	h = C
	goto a
cd:
	ss = m.Env.PyObject_SetItem(m, j, iO, C)
	a = m.M
	iP = ss
	goto ce
cf:
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto aP
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iS
	if iS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	iT = 289
	bf = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[207])))
	su = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[189])))
	sv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	sw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[208])))
	D = Fn1537(m, bf+727168, st, su, sv, sw)
	a = m.M
	if D == 0 {
		w = iT
		x = j
		goto f
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sz = m.G9
	sA = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[209])))
	if sy != sz {
		goto cg
	}
	sB = m.Env.PyDict_SetItem(m, j, iU, D)
	a = m.M
	iV = sB
ch:
	iW = 0
	if iW <= iV {
		goto ci
	}
	e = iT
	i = j
	f = 0
	g = iW
	h = D
	goto a
cg:
	sC = m.Env.PyObject_SetItem(m, j, iU, D)
	a = m.M
	iV = sC
	goto ch
ci:
	iX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iX {
		goto aQ
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iY
	if iY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	iZ = 310
	bg = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[210])))
	sE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[189])))
	sF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[21])))
	sG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[211])))
	E = Fn1537(m, bg+727184, sD, sE, sF, sG)
	a = m.M
	if E == 0 {
		w = iZ
		x = j
		goto f
	}
	sH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sJ = m.G9
	sK = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[212])))
	if sI != sJ {
		goto cj
	}
	sL = m.Env.PyDict_SetItem(m, j, i0, E)
	a = m.M
	i1 = sL
ck:
	i2 = 0
	if i2 <= i1 {
		goto cl
	}
	e = iZ
	i = j
	f = 0
	g = i2
	h = E
	goto a
cj:
	sM = m.Env.PyObject_SetItem(m, j, i0, E)
	a = m.M
	i1 = sM
	goto ck
cl:
	i3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i3 {
		goto aR
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i4
	if i4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	i5 = 318
	bh = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[213])))
	sO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[189])))
	sP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[21])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[214])))
	F = Fn1537(m, bh+727200, sN, sO, sP, sQ)
	a = m.M
	if F == 0 {
		w = i5
		x = j
		goto f
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sT = m.G9
	sU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[215])))
	if sS != sT {
		goto cm
	}
	sV = m.Env.PyDict_SetItem(m, j, i6, F)
	a = m.M
	i7 = sV
cn:
	i8 = 0
	if i8 <= i7 {
		goto co
	}
	e = i5
	i = j
	f = 0
	g = i8
	h = F
	goto a
cm:
	sW = m.Env.PyObject_SetItem(m, j, i6, F)
	a = m.M
	i7 = sW
	goto cn
co:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto aS
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	jb = 337
	bi = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[216])))
	sY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[189])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[21])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[217])))
	G = Fn1537(m, bi+727216, sX, sY, sZ, s0)
	a = m.M
	if G == 0 {
		w = jb
		x = j
		goto f
	}
	s1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s3 = m.G9
	s4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[218])))
	if s2 != s3 {
		goto cp
	}
	s5 = m.Env.PyDict_SetItem(m, j, jc, G)
	a = m.M
	jd = s5
cq:
	je = 0
	if je <= jd {
		goto cr
	}
	e = jb
	i = j
	f = 0
	g = je
	h = G
	goto a
cp:
	s6 = m.Env.PyObject_SetItem(m, j, jc, G)
	a = m.M
	jd = s6
	goto cq
cr:
	jf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	jh = 398
	bj = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[219])))
	s8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[21])))
	ta = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[220])))
	H = Fn1537(m, bj+727232, s7, s8, s9, ta)
	a = m.M
	if H == 0 {
		w = jh
		x = j
		goto f
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	td = m.G9
	te = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[221])))
	if tc != td {
		goto cs
	}
	tf = m.Env.PyDict_SetItem(m, j, ji, H)
	a = m.M
	jj = tf
ct:
	jk = 0
	if jk <= jj {
		goto cu
	}
	e = jh
	i = j
	f = 0
	g = jk
	h = H
	goto a
cs:
	tg = m.Env.PyObject_SetItem(m, j, ji, H)
	a = m.M
	jj = tg
	goto ct
cu:
	jl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jl {
		goto aU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jm
	if jm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	jn = 413
	bk = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[222])))
	ti = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[189])))
	tj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[21])))
	tk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[223])))
	I = Fn1537(m, bk+727248, th, ti, tj, tk)
	a = m.M
	if I == 0 {
		w = jn
		x = j
		goto f
	}
	tl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tn = m.G9
	to = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[224])))
	if tm != tn {
		goto cv
	}
	tp = m.Env.PyDict_SetItem(m, j, jo, I)
	a = m.M
	jp = tp
cw:
	jq = 0
	if jq <= jp {
		goto cx
	}
	e = jn
	i = j
	f = 0
	g = jq
	h = I
	goto a
cv:
	tq = m.Env.PyObject_SetItem(m, j, jo, I)
	a = m.M
	jp = tq
	goto cw
cx:
	jr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jr {
		goto aV
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = js
	if js != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	jt = 195
	ju = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[44])))
	ts = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[24])))
	ah = Fn1540(m, tr, ts, j)
	a = m.M
	if ah == 0 {
		w = jt
		x = j
		goto f
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	jv = 0
	jw = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[21])))
	tv = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[44])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, ah)
	a = m.M
	if !(jv <= tw) {
		e = jt
		i = j
		f = 0
		g = jv
		h = ah
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jx {
		goto aW
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jy
	if jy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	jz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aX:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto h
	}
	jB = 0
	jC = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[21])))
	ty = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[225])))
	tz = m.Env.PyDict_SetItem(m, tx, ty, a0)
	a = m.M
	if !(jB <= tz) {
		k = 1
		l = a0
		n = jB
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto g
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
ba:
	tH = m.Env.PyErr_Occurred(m)
	a = m.M
	if tH != 0 {
		goto g
	}
	tI = m.G1
	tJ = m.G3
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	m.Env.PyErr_SetString(m, tK, tI+12804)
	a = m.M
	goto g
a8:
	j1 = 0
	goto a9
}
func Fn5900(m *base.Module, l0 int32) {
	a := m.M
	var ao, ap, aq, ar, as, at, au, b, x, y, c, z, A, d, B, C int32
	var e, D, E, f, F, G, g, H, I, h, J, K, i, L, N, j int32
	var O, P, k, Q, R, l, S, T, n, U, V, o, W, X, p, Y int32
	var Z, q, aa, ab, r, ac, ad, s, ae, af, t, ag, ah, u, ai, aj int32
	var v, ak, al, w, am, an, av, aw int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+196))
	if ap == 0 {
		goto a
	}
	aq = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aq != 0 {
		goto a
	}
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if at != ar+3219 {
		goto a
	}
	au = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if au != 0 {
		goto w
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+160))
	m.T0[aw].(func(*base.Module, int32))(m, l0)
	a = m.M
w:
	return
}
func Fn7138(m *base.Module, l0 int32) int32 {
	a := m.M
	var lK, b, lL, dE, lM, lN, lO, dF, dG, cd, cM, dH, dI, dJ, dK, dL int32
	var dM, cN, lP, lQ, lR, lS, cO, dN, cP, dO, lT, dP, cQ, lU, dQ, lV int32
	var dR, dS, dT, dU, dV, dW, dX, cR, aa, bx, dY, dZ, cS, lW, lX, bd int32
	var ce, aQ, lY, lZ, d0, d1, l1, d2, d3, cT, by, l2, l3, cU, cf, cV int32
	var cW, cg, ch, cX, ci, cY, cZ, l4, l5, d4, d5, cj, l6, ck, d6, d7 int32
	var l7, d8, d9, l8, aN, ea, l9, eb, ma, ec, mb, ed, mc, ee, md, ef int32
	var me, eg, mf, eh, ei, ej, c0, mg, mh, mi, ek, mj, el, bz, em, en int32
	var eo, ep, mk, ml, eq, mm, mn, c1, mo, er, es, et, eu, ev, mp, mq int32
	var mr, c2, ms, mt, mu, mv, c3, mw, mx, ew, my, mz, aB, c4, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, c5, be, c6, ex, mJ, mK, mL, ey, ez int32
	var eA, mM, eB, mN, aR, eC, mO, eD, bf, eE, mP, mQ, mR, eF, eG, eH int32
	var eI, eJ, mS, eK, mT, aS, eL, mU, eM, bg, eN, mV, mW, mX, eO, eP int32
	var eQ, eR, eS, mY, eT, mZ, aT, eU, m0, eV, bh, eW, m1, m2, m3, eX int32
	var eY, eZ, e0, e1, m4, e2, m5, aU, e3, m6, e4, bi, e5, m7, m8, m9 int32
	var e6, e7, e8, e9, fa, na, fb, nb, aV, fc, nc, nd, bj, fd, fe, ne int32
	var nf, ng, ff, fg, fh, fi, fj, nh, fk, ni, aW, fl, nj, nk, bk, fm int32
	var fn, nl, nm, nn, fo, fp, fq, fr, fs, no, ft, np, aX, fu, nq, fv int32
	var bl, fw, nr, ns, nt, fx, fy, fz, fA, fB, nu, fC, nv, aY, fD, nw int32
	var fE, bm, fF, nx, ny, nz, fG, fH, fI, fJ, fK, nA, fL, nB, aZ, fM int32
	var nC, fN, bn, fO, nD, nE, nF, fP, fQ, fR, fS, fT, nG, fU, nH, a0 int32
	var fV, nI, fW, bo, fX, nJ, nK, nL, fY, fZ, f0, f1, f2, nM, c7, nN int32
	var a1, f3, nO, f4, bp, f5, nP, nQ, nR, f6, f7, f8, f9, nS, nT, bq int32
	var ga, gb, L, gc, gd, ge, S, gf, gg, ab, a2, c8, gh, nU, nV, W int32
	var gi, nW, nX, gj, gk, af, gl, gm, nY, nZ, n0, gn, gp, n1, n2, n3 int32
	var n4, n5, n6, gq, n7, n8, gr, gs, gt, gu, n9, oa, a3, ob, gv, gw int32
	var oc, od, oe, gx, gy, gz, gA, gB, gC, gD, gE, of, og, br, N, gF int32
	var gG, gH, cl, T, gI, gJ, gK, ac, gL, c9, gM, oh, oi, X, gN, oj int32
	var ok, gO, gP, ag, gQ, da, gR, ol, om, on, gS, gT, oo, op, oq, or int32
	var os, ot, gU, ou, ov, gV, gW, gX, gY, ow, ox, a4, oy, gZ, g0, oz int32
	var oA, oB, g1, g2, g3, g4, g5, g6, g7, g8, oC, oD, bs, O, g9, ha int32
	var hb, hc, y, hd, he, hf, hg, B, hh, hi, hj, oE, n, hk, oF, oG int32
	var hl, hm, bA, aC, hn, ho, oH, oI, oJ, oK, oL, oM, hp, oN, oO, hq int32
	var hr, hs, ht, Y, hu, hv, oP, oQ, oR, oS, hw, oT, oU, oV, oW, db int32
	var oX, oY, oZ, o0, ad, hx, hy, o1, o2, o3, hz, hA, o4, o5, o6, hB int32
	var hC, o7, o8, o9, hD, hE, pa, pb, pc, dc, bB, pd, pe, pf, pg, ak int32
	var ph, hF, hG, hH, hI, hJ, hK, pi, pj, pk, hL, pl, pm, hM, hN, hO int32
	var hP, aO, hQ, hR, hS, pn, po, pp, dd, bC, pq, pr, ps, pt, aD, pu int32
	var bD, pv, pw, px, hT, py, pz, hU, hV, hW, hX, hY, hZ, aE, h0, h1 int32
	var h2, pA, pB, pC, de, bE, pD, pE, pF, pG, aF, pH, bF, pI, pJ, pK int32
	var h3, pL, pM, h4, h5, h6, h7, aG, h8, h9, ia, pN, pO, pP, df, ib int32
	var pQ, pR, pS, bG, pT, pU, pV, pW, aH, pX, bH, pY, pZ, p0, ic, p1 int32
	var p2, id, ie, ig, ih, ii, ij, p3, p4, a5, p5, ik, il, p6, p7, p8 int32
	var im, in, io, ip, iq, ir, is, it, p9, qa, bt, iu, dg, P, iv, iw int32
	var ix, v, iy, iz, iA, u, iB, dh, iC, qb, qc, d, iD, qd, qe, iE int32
	var iF, ae, C, iG, qf, qg, qh, qi, iH, qj, qk, ql, qm, iI, qn, qo int32
	var qp, qq, di, qr, qs, qt, qu, U, iJ, iK, qv, qw, qx, iL, iM, qy int32
	var qz, qA, iN, iO, qB, qC, qD, iP, iQ, qE, qF, qG, dj, bI, qH, qI int32
	var qJ, qK, al, qL, iR, iS, iT, iU, iV, iW, qM, qN, qO, iX, qP, qQ int32
	var iY, iZ, i0, i1, cm, aI, i2, i3, qR, qS, qT, dk, bJ, qU, qV, qW int32
	var qX, aJ, qY, bK, qZ, q0, q1, i4, q2, q3, i5, i6, i7, i8, bL, ah int32
	var i9, ja, q4, q5, q6, dl, jb, q7, q8, q9, bM, ra, rb, rc, rd, aK int32
	var re, bN, rf, rg, rh, jc, ri, rj, jd, je, jf, jg, rk, rl, a6, jh int32
	var rm, ji, jj, rn, ro, rp, jk, jl, jm, jn, jo, jp, jq, jr, rq, rr int32
	var bu, js, jt, Q, ju, jv, jw, D, jx, jy, J, dm, cn, dn, jz, rs int32
	var rt, A, jA, ru, rv, jB, jC, E, jD, jE, rw, rx, ry, rz, jF, rA int32
	var rB, rC, rD, jG, rE, rF, rG, rH, do, rI, rJ, rK, rL, V, jH, jI int32
	var rM, rN, rO, jJ, jK, rP, rQ, rR, jL, jM, rS, rT, rU, jN, jO, rV int32
	var rW, rX, jP, bO, rY, rZ, r0, r1, am, r2, jQ, jR, jS, jT, jU, jV int32
	var r3, r4, r5, jW, r6, r7, jX, jY, jZ, j0, ai, j1, j2, j3, r8, r9 int32
	var sa, dp, j4, sb, sc, sd, bP, se, sf, sg, sh, aL, si, bQ, sj, sk int32
	var sl, j5, sm, sn, j6, j7, j8, j9, so, sp, a7, ka, sq, kb, kc, sr int32
	var ss, st, kd, ke, kf, kg, kh, ki, kj, kk, su, sv, bv, R, kl, km int32
	var kn, co, x, dq, ko, kp, dr, z, ds, kq, sw, sx, w, kr, sy, sz int32
	var ks, kt, K, ku, aP, sA, sB, sC, sD, kv, sE, sF, sG, sH, dt, sI int32
	var sJ, sK, sL, Z, kw, kx, sM, sN, sO, ky, kz, sP, sQ, sR, kA, kB int32
	var sS, sT, sU, bR, sV, sW, sX, sY, an, sZ, kC, kD, kE, kF, kG, kH int32
	var s0, s1, s2, kI, s3, s4, kJ, kK, kL, kM, aj, kN, du, kO, s5, s6 int32
	var s7, kP, s8, s9, ta, bS, tb, tc, td, te, aM, tf, bT, tg, th, ti int32
	var kQ, tj, tk, kR, kS, kT, kU, tl, tm, a8, tn, kV, to, tp, tq, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, bw, k4, k5, tr, ts, tt, k6, k7, k8 int32
	var k9, la, lb, cp, cq, a9, ba, cr, cs, ct, cu, lc, bU, bV, bW, bX int32
	var dv, dw, dx, ld, bY, bZ, b0, cv, cw, cx, cy, le, lf, lg, lh, cz int32
	var cA, cB, cC, li, lj, ao, ap, lk, F, G, H, I, ll, o, p, q int32
	var r, s, t, e, f, c, g, h, i, j, lm, ln, aq, ar, as, at int32
	var au, av, lo, lp, b1, b2, b3, b4, b5, aw, ax, ay, az, aA, lq, lr int32
	var b6, b7, b8, b9, cD, cE, cF, cG, ls, lt, ca, cb, cc, cH, cI, cJ int32
	var lu, lv, bb, bc, cK, lw, lx, ly, dy, dz, lz, lA, tu, tv, tw, dA int32
	var dB, lB, lC, lD, lE, k, l, tx, lF, ty, tz, dC, lG, cL, tA, lH int32
	var lI, tB, tC, tD, tE, tF, tG, lJ, dD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lT, ob, oy, ph, pu, pH, pX, p5, qL, qY, re, rm, r2, si, sq, sZ
	_, _ = tf, tn
	lK = m.G0
	b = lK - 256
	m.G0 = b
	lL = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[226])))
	if dE == 0 {
		goto bq
	}
	if dE != l0 {
		goto br
	}
	dD = 0
G:
	m.G0 = b + 256
	return dD
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dF + 1
bs:
	dG = m.G1
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[226]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[227]))) = cd
	cM = 0
	if cd != 0 {
		goto bt
	}
	k = cM
	l = 1
a:
	tx = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[226])))
	if lF == 0 {
		goto bu
	}
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[227])))
	if k^1|base.B2i32(tz == 0) != 0 {
		cL = lF
		goto bv
	}
	dC = m.G1
	Fn7155(m, dC+45500, l, dC+2472)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[226])))
	if lG == 0 {
		goto g
	}
	cL = lG
bv:
	tA = m.G1
	*(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[226]))) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto g
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
g:
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[226])))
	if tG != 0 {
		goto bw
	}
	lJ = -1
bx:
	dD = lJ
	goto G
br:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+104574)
	a = m.M
	dD = -1
	goto G
bt:
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
by:
	dI = m.G1
	dJ = m.Env.PyImport_AddModuleRef(m, dI+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[228]))) = dJ
	if dJ == 0 {
		k = cM
		l = 1
		goto a
	}
	dK = m.G1
	dL = m.Env.PyImport_AddModuleRef(m, dK+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[229]))) = dL
	if dL == 0 {
		k = cM
		l = 1
		goto a
	}
	dM = 0
	cN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[226])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[228])))
	lR = m.Env.PyObject_SetAttrString(m, lP, cN+88977, lQ)
	a = m.M
	if !(dM <= lR) {
		k = dM
		l = 1
		goto a
	}
	lS = m.G7
	cO = *(*int32)(unsafe.Add(a, uint32(lS)))
	if cO&-65536 == 51314688 {
		goto bz
	}
	dN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cO)>>(uint(dN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cP + 45505
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cP + 58431
	dO = b + 48
	lT = m.Env.PyOS_snprintf(m, dO, int32(200), cP+79963, b+dN)
	a = m.M
	dP = 1
	cQ = 0
	lU = m.Env.PyErr_WarnEx(m, cQ, dO, dP)
	a = m.M
	if lU < cQ {
		k = cQ
		l = dP
		goto a
	}
bz:
	dQ = 0
	lV = m.G1
	dR = m.Env.PyTuple_New(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[230]))) = dR
	if dR == 0 {
		k = dQ
		l = 1
		goto a
	}
	dS = 0
	dT = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, dT+107829, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[231]))) = dU
	if dU == 0 {
		k = dS
		l = 1
		goto a
	}
	dV = 0
	dW = m.G1
	dX = m.Env.PyUnicode_FromStringAndSize(m, dW+107829, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[232]))) = dX
	if dX == 0 {
		k = dV
		l = 1
		goto a
	}
	cR = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cR, int32(8194))
	a = m.M
	if aa == cR {
		k = cR
		l = 1
		goto a
	}
	bx = aa + 16
	dY = 0
	dZ = dY
	cS = dY
bA:
	lW = m.G1
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW+422720+cS))))
	bd = dZ
	ce = lX | 65280
	aQ = cS + 1
bB:
	if ce&1 == 0 {
		goto bC
	}
	lY = m.G1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY+422720+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+bd))) = uint8(lZ)
	d0 = 1
	cg = bd + d0
	ch = aQ + d0
bD:
	if 8194 <= uint32(cg) {
		goto bE
	}
	if ce&512 == 0 {
		dZ = cg
		cS = ch
		goto bA
	}
	bd = cg
	ce = int32(uint32(ce) >> 1)
	aQ = ch
	goto bB
bE:
	if ch != 2911 {
		goto bF
	}
	cX = 0
	ci = cX
	cY = cX
	cZ = cX
bG:
	l4 = m.G1
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4+422160+ci))))
	d4 = l5 & 1023
	d5 = 0
	cj = m.Env.PyUnicode_DecodeUTF8(m, bx+cY, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if cj == d5 {
		ck = cj
		goto H
	}
	if uint32(cZ) < 32 {
		ck = cj
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = l6
H:
	if ck != 0 {
		goto bH
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d6 {
		goto r
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d7
	if d7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	k = 0
	l = 1
	goto a
bC:
	d1 = aQ + 2
	l1 = m.G1
	d2 = l1 + 422720 + aQ
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	cT = d3 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d2+1))))
	if d3 <= -1 {
		goto bI
	}
	cU = d1
	cf = by
	cV = cT
I:
	cW = cf + 3
	if cW == 0 {
		goto bJ
	}
	base.MemoryCopy(m, bx+bd, bx+(bd-(cV+cf))+-3, cW)
bJ:
	cg = cW + bd
	ch = cU
	goto bD
bI:
	if !(base.I32_extend8_s(by) < 0) {
		cU = d1
		cf = by & 31
		cV = by<<2&384 + cT
		goto I
	}
	l2 = m.G1
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+422720+aQ+2))))
	cU = aQ + 3
	cf = l3
	cV = by<<7&16256 + cT
	goto I
J:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = lD
	l = lE
	goto a
bF:
	tu = m.G1
	tv = m.G6
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	m.Env.PyErr_SetString(m, tw, tu+78467)
	a = m.M
	dA = 0
	dB = 1
	lB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lB {
		k = dA
		l = dB
		goto a
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lC
	if lC != 0 {
		k = dA
		l = dB
		goto a
	}
	lD = dA
	lE = dB
	goto J
bK:
	l8 = m.G1
	aN = bx + d8
	ea = m.Env.PyBytes_FromStringAndSize(m, aN, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[233]))) = ea
	if ea == 0 {
		goto h
	}
	l9 = m.G1
	eb = m.Env.PyBytes_FromStringAndSize(m, aN+78, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[234]))) = eb
	if eb == 0 {
		goto h
	}
	ma = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, aN+142, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[235]))) = ec
	if ec == 0 {
		goto h
	}
	mb = m.G1
	ed = m.Env.PyBytes_FromStringAndSize(m, aN+211, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[236]))) = ed
	if ed == 0 {
		goto h
	}
	mc = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, aN+272, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[237]))) = ee
	if ee == 0 {
		goto h
	}
	md = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aN+280, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[238]))) = ef
	if ef == 0 {
		goto h
	}
	me = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aN+314, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[239]))) = eg
	if eg == 0 {
		goto h
	}
	mf = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aN+337, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[240]))) = eh
	if eh == 0 {
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	c0 = 180
bL:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg+974132+c0)))
	mi = m.Env.PyObject_Hash(m, mh)
	a = m.M
	if mi == -1 {
		goto r
	}
	ek = c0 + 4
	if ek != 760 {
		c0 = ek
		goto bL
	}
	mj = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = mj
	el = 1
	bz = m.Env.PyTuple_Pack(m, el, b)
	a = m.M
	if bz == 0 {
		goto bM
	}
	em = m.G1
	en = Fn7139(m, 0, em+824208, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[241]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eo {
		eq = en
		goto bN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ep
	if ep != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bO:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[241])))
	eq = ml
bN:
	if eq != 0 {
		goto L
	}
bM:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto L
	}
	k = 1
	l = el
	goto a
bH:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7+974132+ci+180))) = ck
	d8 = cY + d4
	d9 = cZ + 1
	if d9 != 137 {
		ci = ci + 4
		cY = d8
		cZ = d9
		goto bG
	}
	goto bK
h:
	dy = 0
	dz = 1
	lz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lz {
		k = dy
		l = dz
		goto a
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lA
	if lA == 0 {
		lD = dy
		lE = dz
		goto J
	}
	k = dy
	l = dz
	goto a
L:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn != 0 {
		goto e
	}
	c1 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[241])))
	er = 0
	es = Fn7139(m, mo, c1+824296, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[242]))) = es
	if es == er {
		goto bP
	}
	et = m.G1
	eu = 0
	ev = Fn7139(m, eu, et+824316, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[243]))) = ev
	if ev != 0 {
		goto bQ
	}
bP:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp != 0 {
		goto e
	}
bQ:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[244])))
	if mr == 0 {
		goto bR
	}
	c2 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[226])))
	mt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[245])))
	mu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[246])))
	mv = m.Env.PyObject_SetAttr(m, ms, mt, mu)
	a = m.M
	if mv < 0 {
		goto e
	}
bR:
	c3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c3 == 0 {
		goto e
	}
	mw = m.G1
	mx = m.Env.PyDict_GetItemString(m, c3, mw+45505)
	a = m.M
	if mx != 0 {
		goto bS
	}
	ew = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[226])))
	mz = m.Env.PyDict_SetItemString(m, c3, ew+45505, my)
	a = m.M
	if mz < 0 {
		goto e
	}
bS:
	aB = m.G1
	c4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[247]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[248]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[249]))) = c4
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[250]))) = aB + 974856
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[251]))) = aB + 974776
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[252]))) = aB + 974740
	mA = Fn7140(m)
	a = m.M
	if mA < 0 {
		goto e
	}
	mB = Fn7141(m)
	a = m.M
	if mB < 0 {
		goto e
	}
	mC = Fn7142(m)
	a = m.M
	if mC < 0 {
		goto e
	}
	mD = Fn7143(m)
	a = m.M
	if mD < 0 {
		goto e
	}
	mE = Fn7144(m)
	a = m.M
	if mE < 0 {
		goto e
	}
	mF = Fn7145(m)
	a = m.M
	if mF < 0 {
		goto e
	}
	mG = Fn7146(m)
	a = m.M
	if mG < 0 {
		goto e
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[253])))
	c5 = 0
	be = Fn7147(m, mI, c5, c5)
	a = m.M
	if be == c5 {
		goto e
	}
	c6 = 0
	ex = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[227])))
	mK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[253])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, be)
	a = m.M
	if c6 <= mL {
		goto bT
	}
	F = 1
	G = be
	H = 0
	I = c6
d:
	ll = 0
	o = ll
	p = F
	q = G
	r = H
	s = I
	t = ll
c:
	e = o
	f = p
	c = q
	g = r
	h = s
	i = t
	j = 0
b:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if h == 0 {
		b1 = e
		b2 = f
		b3 = g
		b4 = i
		b5 = j
		goto s
	}
	aq = e
	ar = f
	as = g
	at = h
	au = i
	av = j
i:
	lo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lo {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lp
	if lp != 0 {
		b1 = aq
		b2 = ar
		b3 = as
		b4 = au
		b5 = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	b1 = aq
	b2 = ar
	b3 = as
	b4 = au
	b5 = av
s:
	if b3 == 0 {
		b6 = b1
		b7 = b2
		b8 = b4
		b9 = b5
		goto t
	}
	aw = b1
	ax = b2
	ay = b3
	az = b4
	aA = b5
j:
	lq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lq {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lr
	if lr != 0 {
		b6 = aw
		b7 = ax
		b8 = az
		b9 = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b6 = aw
	b7 = ax
	b8 = az
	b9 = aA
t:
	if b6 == 0 {
		ca = b7
		cb = b8
		cc = b9
		goto u
	}
	cD = b6
	cE = b7
	cF = b8
	cG = b9
bU:
	ls = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ls {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lt
	if lt != 0 {
		ca = cE
		cb = cF
		cc = cG
		goto u
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ca = cE
	cb = cF
	cc = cG
u:
	if cb == 0 {
		bb = ca
		bc = cc
		goto v
	}
	cH = ca
	cI = cb
	cJ = cc
bV:
	lu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lu {
		bb = cH
		bc = cJ
		goto v
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lv
	if lv != 0 {
		bb = cH
		bc = cJ
		goto v
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	bb = cH
	bc = cJ
v:
	cK = 1
	if bc == 0 {
		k = cK
		l = bb
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		k = cK
		l = bb
		goto a
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		k = cK
		l = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	k = cK
	l = bb
	goto a
e:
	ly = 1
	k = ly
	l = ly
	goto a
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
N:
	eA = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	eB = 1
	mN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[255])))
	aR = Fn7147(m, mN, b+48, eB)
	a = m.M
	if aR == 0 {
		k = eB
		l = 2
		goto a
	}
	eC = 2
	mO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[254])))
	bf = Fn7148(m, aR, eD)
	a = m.M
	if bf == 0 {
		F = eC
		G = aR
		H = 0
		I = c6
		goto d
	}
	eE = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[227])))
	mR = m.Env.PyDict_SetItem(m, mQ, eD, bf)
	a = m.M
	if !(eE <= mR) {
		F = eC
		G = aR
		H = eE
		I = bf
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mS
	eK = 1
	mT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[257])))
	aS = Fn7147(m, mT, b+48, eK)
	a = m.M
	if aS == 0 {
		k = eK
		l = 3
		goto a
	}
	eL = 3
	mU = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[256])))
	bg = Fn7148(m, aS, eM)
	a = m.M
	if bg == 0 {
		ao = eL
		ap = aS
		goto f
	}
	eN = 0
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[227])))
	mX = m.Env.PyDict_SetItem(m, mW, eM, bg)
	a = m.M
	if mX < eN {
		F = eL
		G = aS
		H = eN
		I = bg
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Q:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	eS = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mY
	eT = 1
	mZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[259])))
	aT = Fn7147(m, mZ, b+48, eT)
	a = m.M
	if aT != 0 {
		goto bW
	}
	k = eT
	l = 5
	goto a
f:
	lk = 0
	F = ao
	G = ap
	H = lk
	I = lk
	goto d
bW:
	eU = 5
	m0 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[258])))
	bh = Fn7148(m, aT, eV)
	a = m.M
	if bh == 0 {
		ao = eU
		ap = aT
		goto f
	}
	eW = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[227])))
	m3 = m.Env.PyDict_SetItem(m, m2, eV, bh)
	a = m.M
	if m3 < eW {
		F = eU
		G = aT
		H = eW
		I = bh
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eX {
		goto S
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eY
	if eY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	e1 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m4
	e2 = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[261])))
	aU = Fn7147(m, m5, b+48, e2)
	a = m.M
	if aU == 0 {
		k = e2
		l = 6
		goto a
	}
	e3 = 6
	m6 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[260])))
	bi = Fn7148(m, aU, e4)
	a = m.M
	if bi == 0 {
		ao = e3
		ap = aU
		goto f
	}
	e5 = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[227])))
	m9 = m.Env.PyDict_SetItem(m, m8, e4, bi)
	a = m.M
	if m9 < e5 {
		F = e3
		G = aU
		H = e5
		I = bi
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto V
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e9
	if e9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	fa = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	fb = 1
	nb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[263])))
	aV = Fn7147(m, nb, b+48, fb)
	a = m.M
	if aV == 0 {
		k = fb
		l = 7
		goto a
	}
	fc = 7
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[262])))
	bj = Fn7148(m, aV, nd)
	a = m.M
	if bj == 0 {
		ao = fc
		ap = aV
		goto f
	}
	fd = 0
	fe = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[227])))
	nf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[264])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, bj)
	a = m.M
	if ng < fd {
		F = fc
		G = aV
		H = fd
		I = bj
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
W:
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto X
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	fj = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	fk = 1
	ni = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[263])))
	aW = Fn7147(m, ni, b+48, fk)
	a = m.M
	if aW == 0 {
		k = fk
		l = 8
		goto a
	}
	fl = 8
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[265])))
	bk = Fn7148(m, aW, nk)
	a = m.M
	if bk == 0 {
		ao = fl
		ap = aW
		goto f
	}
	fm = 0
	fn = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[227])))
	nm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[266])))
	nn = m.Env.PyDict_SetItem(m, nl, nm, bk)
	a = m.M
	if nn < fm {
		F = fl
		G = aW
		H = fm
		I = bk
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Y:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	fs = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	ft = 1
	np = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[268])))
	aX = Fn7147(m, np, b+48, ft)
	a = m.M
	if aX == 0 {
		k = ft
		l = 9
		goto a
	}
	fu = 9
	nq = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[267])))
	bl = Fn7148(m, aX, fv)
	a = m.M
	if bl == 0 {
		ao = fu
		ap = aX
		goto f
	}
	fw = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[227])))
	nt = m.Env.PyDict_SetItem(m, ns, fv, bl)
	a = m.M
	if nt < fw {
		F = fu
		G = aX
		H = fw
		I = bl
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fx {
		goto aa
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fy
	if fy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto ab
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	fB = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nu
	fC = 1
	nv = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[270])))
	aY = Fn7147(m, nv, b+48, fC)
	a = m.M
	if aY == 0 {
		k = fC
		l = 10
		goto a
	}
	fD = 10
	nw = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[269])))
	bm = Fn7148(m, aY, fE)
	a = m.M
	if bm == 0 {
		ao = fD
		ap = aY
		goto f
	}
	fF = 0
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[227])))
	nz = m.Env.PyDict_SetItem(m, ny, fE, bm)
	a = m.M
	if nz < fF {
		F = fD
		G = aY
		H = fF
		I = bm
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ad
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	fK = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nA
	fL = 1
	nB = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[272])))
	aZ = Fn7147(m, nB, b+48, fL)
	a = m.M
	if aZ == 0 {
		k = fL
		l = 11
		goto a
	}
	fM = 11
	nC = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[271])))
	bn = Fn7148(m, aZ, fN)
	a = m.M
	if bn == 0 {
		ao = fM
		ap = aZ
		goto f
	}
	fO = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[227])))
	nF = m.Env.PyDict_SetItem(m, nE, fN, bn)
	a = m.M
	if nF < fO {
		F = fM
		G = aZ
		H = fO
		I = bn
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ae:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		goto af
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fS
	if fS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
af:
	fT = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nG
	fU = 1
	nH = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[274])))
	a0 = Fn7147(m, nH, b+48, fU)
	a = m.M
	if a0 == 0 {
		k = fU
		l = 12
		goto a
	}
	fV = 12
	nI = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[273])))
	bo = Fn7148(m, a0, fW)
	a = m.M
	if bo == 0 {
		ao = fV
		ap = a0
		goto f
	}
	fX = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[227])))
	nL = m.Env.PyDict_SetItem(m, nK, fW, bo)
	a = m.M
	if nL < fX {
		F = fV
		G = a0
		H = fX
		I = bo
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto ah
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ah:
	f2 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nM
	c7 = 1
	nN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[276])))
	a1 = Fn7147(m, nN, b+48, c7)
	a = m.M
	if a1 == 0 {
		k = c7
		l = 13
		goto a
	}
	f3 = 13
	nO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[275])))
	bp = Fn7148(m, a1, f4)
	a = m.M
	if bp == 0 {
		ao = f3
		ap = a1
		goto f
	}
	f5 = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[227])))
	nR = m.Env.PyDict_SetItem(m, nQ, f4, bp)
	a = m.M
	if nR < f5 {
		F = f3
		G = a1
		H = f5
		I = bp
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f6 {
		goto ai
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f7
	if f7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto aj
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[271])))
	bq = Fn7149(m, nT)
	a = m.M
	if bq == 0 {
		k = c7
		l = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	ga = 16
	gb = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L != 0 {
		goto bX
	}
	cv = gb
	cw = ga
	cx = bq
	cy = 0
w:
	le = 0
	o = cv
	p = cw
	q = cx
	r = le
	s = cy
	t = le
	goto c
ak:
	lj = 0
	o = W
	p = a2
	q = ab
	r = S
	s = lj
	t = lj
	goto c
o:
	li = 0
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = li
	av = li
	goto i
al:
	cz = T
	cA = 29
	cB = ac
	cC = X
	goto o
am:
	cz = 0
	cA = lf
	cB = lg
	cC = lh
	goto o
bX:
	gc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gc {
		goto an
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gd
	if gd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
an:
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ge + 1
bY:
	S = Fn7150(m, L)
	a = m.M
	if S == 0 {
		cv = gb
		cw = ga
		cx = L
		cy = L
		goto w
	}
	gf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	ab = Fn7151(m, S)
	a = m.M
	if ab == 0 {
		cz = 0
		cA = 16
		cB = S
		cC = L
		goto o
	}
	a2 = 16
	c8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[277])))
	nU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[278])))
	nV = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[279])))
	W = Fn7152(m, ab, S, gh, gh, nU, nV)
	a = m.M
	if W == 0 {
		F = a2
		G = ab
		H = S
		I = L
		goto d
	}
	if S == L {
		goto bZ
	}
	gi = 0
	nW = m.G1
	nX = m.Env.PyDict_SetItemString(m, W, nW+89309, L)
	a = m.M
	if nX < gi {
		o = W
		p = a2
		q = ab
		r = S
		s = L
		t = gi
		goto c
	}
bZ:
	gj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto ak
	}
	gl = 0
	gm = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[280])))
	nZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[281])))
	n0 = m.Env.PyDict_SetItem(m, af, nY, nZ)
	a = m.M
	if n0 < gl {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gl
		goto c
	}
	gn = 0
	gp = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[282])))
	n2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[283])))
	n3 = m.Env.PyDict_SetItem(m, af, n1, n2)
	a = m.M
	if n3 < gn {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gn
		goto c
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n5 = m.G9
	n6 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[284])))
	if n4 != n5 {
		goto b0
	}
	n7 = m.Env.PyDict_SetItem(m, W, gq, af)
	a = m.M
	gr = n7
b1:
	gs = 0
	if gr < gs {
		o = W
		p = a2
		q = ab
		r = S
		s = af
		t = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[277])))
	a3 = Fn7153(m, ab, oa, S, W)
	a = m.M
	if a3 == 0 {
		goto ak
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	gv = 0
	gw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[227])))
	od = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[277])))
	oe = m.Env.PyDict_SetItem(m, oc, od, a3)
	a = m.M
	if oe < gv {
		o = W
		p = a2
		q = ab
		r = S
		s = a3
		t = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ar:
	gz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	gB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	gD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[271])))
	br = Fn7149(m, og)
	a = m.M
	if br != 0 {
		goto b2
	}
	k = 1
	l = 29
	goto a
b0:
	n8 = m.Env.PyObject_SetItem(m, W, gq, af)
	a = m.M
	gr = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto b3
	}
	k6 = 29
	k7 = br
	k8 = 0
b4:
	k9 = 0
	aw = k9
	ax = k6
	ay = k7
	az = k9
	aA = k8
	goto j
l:
	e = B
	f = 72
	c = n
	g = bZ
	h = y
	i = b0
	j = 0
	goto b
m:
	e = B
	f = 72
	c = n
	g = Y
	h = y
	i = ad
	j = bY
	goto b
av:
	e = B
	f = 84
	c = n
	g = ld
	h = y
	i = 0
	j = aO
	goto b
x:
	e = B
	f = 87
	c = n
	g = dw
	h = y
	i = dx
	j = 0
	goto b
y:
	e = B
	f = 94
	c = n
	g = dv
	h = y
	i = 0
	j = aG
	goto b
n:
	e = bU
	f = 107
	c = v
	g = bV
	h = bW
	i = bX
	j = 0
	goto b
p:
	lc = 0
	o = lc
	p = cr
	q = cs
	r = lc
	s = ct
	t = cu
	goto c
k:
	e = a9
	f = 256
	c = J
	g = A
	h = ba
	i = D
	j = 0
	goto b
q:
	e = cp
	f = 305
	c = J
	g = A
	h = cq
	i = D
	j = 0
	goto b
b5:
	la = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < la {
		goto g
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb
	if lb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b3:
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		goto aw
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aw:
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gH + 1
b6:
	cl = 29
	T = Fn7150(m, N)
	a = m.M
	if T == 0 {
		F = cl
		G = N
		H = N
		I = 0
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gI {
		goto ax
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gJ
	if gJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	gK = 0
	ac = Fn7151(m, T)
	a = m.M
	if ac == 0 {
		gL = 0
		o = T
		p = cl
		q = N
		r = gL
		s = gL
		t = gK
		goto c
	}
	c9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[285])))
	oh = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[278])))
	oi = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[286])))
	X = Fn7152(m, ac, T, gM, gM, oh, oi)
	a = m.M
	if X == 0 {
		o = T
		p = cl
		q = N
		r = ac
		s = 0
		t = gK
		goto c
	}
	if T == N {
		goto b7
	}
	gN = 0
	oj = m.G1
	ok = m.Env.PyDict_SetItemString(m, X, oj+89309, N)
	a = m.M
	if ok < gN {
		o = T
		p = cl
		q = N
		r = ac
		s = X
		t = gN
		goto c
	}
b7:
	gO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gO {
		goto ay
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gP
	if gP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto al
	}
	gQ = 0
	da = 29
	gR = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[287])))
	om = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[288])))
	on = m.Env.PyDict_SetItem(m, ag, ol, om)
	a = m.M
	if on < gQ {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gQ
		goto c
	}
	gS = 0
	gT = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[289])))
	op = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[290])))
	oq = m.Env.PyDict_SetItem(m, ag, oo, op)
	a = m.M
	if oq < gS {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gS
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	os = m.G9
	ot = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[284])))
	if or != os {
		goto b8
	}
	ou = m.Env.PyDict_SetItem(m, X, gU, ag)
	a = m.M
	gV = ou
b9:
	gW = 0
	if gV < gW {
		o = T
		p = da
		q = ag
		r = ac
		s = X
		t = gW
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[285])))
	a4 = Fn7153(m, ac, ox, T, X)
	a = m.M
	if a4 == 0 {
		goto al
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	gZ = 0
	g0 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[227])))
	oA = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[285])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, a4)
	a = m.M
	if gZ <= oB {
		goto ca
	}
	o = T
	p = 29
	q = a4
	r = ac
	s = X
	t = gZ
	goto c
b8:
	ov = m.Env.PyObject_SetItem(m, X, gU, ag)
	a = m.M
	gV = ov
	goto b9
ca:
	g1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g3 {
		goto aB
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g4
	if g4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	g5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g5 {
		goto aC
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g6
	if g6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto aD
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g8
	if g8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[267])))
	bs = Fn7149(m, oD)
	a = m.M
	if bs == 0 {
		k = 1
		l = 69
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		g9 = 0
		cD = bs
		cE = 69
		cF = g9
		cG = g9
		goto bU
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ha {
		goto aE
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hb
	if hb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aE:
	hc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hc + 1
cb:
	y = Fn7150(m, O)
	a = m.M
	if y == 0 {
		hd = 0
		aw = O
		ax = 69
		ay = O
		az = hd
		aA = hd
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < he {
		goto aF
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hf
	if hf != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	hg = 69
	B = Fn7151(m, y)
	a = m.M
	if B == 0 {
		lf = hg
		lg = O
		lh = y
		goto am
	}
	hh = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[262])))
	oE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[278])))
	n = Fn7152(m, B, y, hj, hj, oE, hh)
	a = m.M
	if n == 0 {
		aq = B
		ar = hg
		as = O
		at = y
		au = hh
		av = 0
		goto i
	}
	if y == O {
		goto cc
	}
	hk = 0
	oF = m.G1
	oG = m.Env.PyDict_SetItemString(m, n, oF+89309, O)
	a = m.M
	if !(hk <= oG) {
		o = B
		p = 69
		q = n
		r = O
		s = y
		t = hk
		goto c
	}
cc:
	hl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hl {
		goto aG
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hm
	if hm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	bA = 69
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	hn = 0
	ho = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[291])))
	oI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[264])))
	oJ = m.Env.PyDict_SetItem(m, aC, oH, oI)
	a = m.M
	if oJ < hn {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hn
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G9
	oM = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[284])))
	if oK != oL {
		goto cd
	}
	oN = m.Env.PyDict_SetItem(m, n, hp, aC)
	a = m.M
	hq = oN
ce:
	hr = 0
	if hq < hr {
		o = B
		p = bA
		q = n
		r = aC
		s = y
		t = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto aH
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y != 0 {
		goto cf
	}
	hu = 0
	bZ = hu
	b0 = hu
	goto l
cd:
	oO = m.Env.PyObject_SetItem(m, n, hp, aC)
	a = m.M
	hq = oO
	goto ce
cf:
	hv = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[292])))
	oR = m.G5
	oS = m.Env.PyDict_SetItem(m, Y, oQ, oR)
	a = m.M
	if oS < hv {
		bZ = Y
		b0 = hv
		goto l
	}
	hw = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[293])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, Y, oU, oV)
	a = m.M
	if oW < hw {
		bZ = Y
		b0 = hw
		goto l
	}
	db = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[294])))
	oZ = m.G26
	o0 = m.Env.PyDict_SetItem(m, Y, oY, oZ)
	a = m.M
	if o0 < db {
		bZ = Y
		b0 = db
		goto l
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bZ = Y
		b0 = db
		goto l
	}
	hx = 0
	hy = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[287])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[295])))
	o3 = m.Env.PyDict_SetItem(m, ad, o1, o2)
	a = m.M
	if o3 < hx {
		bY = hx
		goto m
	}
	hz = 0
	hA = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[292])))
	o5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[296])))
	o6 = m.Env.PyDict_SetItem(m, ad, o4, o5)
	a = m.M
	if o6 < hz {
		bY = hz
		goto m
	}
	hB = 0
	hC = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[293])))
	o8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[296])))
	o9 = m.Env.PyDict_SetItem(m, ad, o7, o8)
	a = m.M
	if o9 < hB {
		bY = hB
		goto m
	}
	hD = 0
	hE = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[294])))
	pb = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[297])))
	pc = m.Env.PyDict_SetItem(m, ad, pa, pb)
	a = m.M
	if pc < hD {
		bY = hD
		goto m
	}
	dc = 0
	bB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[298])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[278])))
	pf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[227])))
	pg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[299])))
	ak = Fn7154(m, bB+824032, dc, pd, pe, pf, pg)
	a = m.M
	if ak == dc {
		bY = dc
		goto m
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = Y
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hF + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = ad
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hG + 1
ch:
	hH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hH {
		goto aI
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	if hI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hJ {
		goto aJ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hK
	if hK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	pi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pj = m.G9
	pk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[300])))
	if pi != pj {
		goto ci
	}
	pl = m.Env.PyDict_SetItem(m, n, hL, ak)
	a = m.M
	hM = pl
cj:
	hN = 0
	if hN <= hM {
		goto ck
	}
	e = B
	f = 72
	c = n
	g = hN
	h = y
	i = 0
	j = ak
	goto b
ci:
	pm = m.Env.PyObject_SetItem(m, n, hL, ak)
	a = m.M
	hM = pm
	goto cj
ck:
	hO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hO {
		goto aK
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hP
	if hP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto cl
	}
	hQ = 0
	hW = hQ
	hX = hQ
cm:
	e = B
	f = 84
	c = n
	g = hW
	h = y
	i = hX
	j = 0
	goto b
cn:
	hY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto co
	}
	h0 = 0
	dw = h0
	dx = h0
	goto x
cl:
	hR = 0
	hS = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[301])))
	po = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[302])))
	pp = m.Env.PyDict_SetItem(m, aO, pn, po)
	a = m.M
	if pp < hR {
		ld = hR
		goto av
	}
	dd = 0
	bC = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[303])))
	pr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[278])))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[227])))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[304])))
	aD = Fn7154(m, bC+824048, dd, pq, pr, ps, pt)
	a = m.M
	if aD == dd {
		ld = dd
		goto av
	}
	pu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aO
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
	if bD == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD
	if bD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pw = m.G9
	px = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[305])))
	if pv != pw {
		goto cp
	}
	py = m.Env.PyDict_SetItem(m, n, hT, aD)
	a = m.M
	hU = py
cq:
	hV = 0
	if hV <= hU {
		goto cn
	}
	hW = hV
	hX = aD
	goto cm
cp:
	pz = m.Env.PyObject_SetItem(m, n, hT, aD)
	a = m.M
	hU = pz
	goto cq
co:
	h1 = 0
	h2 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[301])))
	pB = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[260])))
	pC = m.Env.PyDict_SetItem(m, aE, pA, pB)
	a = m.M
	if pC < h1 {
		dw = h1
		dx = aE
		goto x
	}
	de = 0
	bE = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[306])))
	pE = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[278])))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[227])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[307])))
	aF = Fn7154(m, bE+824064, de, pD, pE, pF, pG)
	a = m.M
	if aF == de {
		dw = de
		dx = aE
		goto x
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	bF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bF {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	if bF == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF
	if bF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	pI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pJ = m.G9
	pK = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[308])))
	if pI != pJ {
		goto cr
	}
	pL = m.Env.PyDict_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pL
cs:
	h5 = 0
	if h5 <= h4 {
		goto ct
	}
	e = B
	f = 87
	c = n
	g = h5
	h = y
	i = 0
	j = aF
	goto b
cr:
	pM = m.Env.PyObject_SetItem(m, n, h3, aF)
	a = m.M
	h4 = pM
	goto cs
ct:
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG != 0 {
		goto cu
	}
	h8 = 0
	ig = h8
	ih = h8
cv:
	e = B
	f = 94
	c = n
	g = ig
	h = y
	i = ih
	j = 0
	goto b
cw:
	ii = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ii {
		goto aN
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ij
	if ij != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[262])))
	a5 = Fn7153(m, B, p4, y, n)
	a = m.M
	if a5 == 0 {
		cv = B
		cw = bA
		cx = n
		cy = y
		goto w
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	ik = 0
	il = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[227])))
	p7 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[262])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, a5)
	a = m.M
	if p8 < ik {
		o = B
		p = bA
		q = n
		r = ik
		s = y
		t = a5
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < im {
		goto aO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = in
	if in != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aO:
	io = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < io {
		goto aP
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ip
	if ip != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		goto aQ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	is = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < is {
		goto aR
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = it
	if it != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[262])))
	bt = Fn7149(m, qa)
	a = m.M
	if bt != 0 {
		goto cx
	}
	k = 1
	l = 107
	goto a
cu:
	h9 = 0
	ia = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[309])))
	pO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[273])))
	pP = m.Env.PyDict_SetItem(m, aG, pN, pO)
	a = m.M
	if pP < h9 {
		dv = h9
		goto y
	}
	df = 0
	ib = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[301])))
	pR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[310])))
	pS = m.Env.PyDict_SetItem(m, aG, pQ, pR)
	a = m.M
	if pS < df {
		dv = df
		goto y
	}
	bG = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[311])))
	pU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[278])))
	pV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[227])))
	pW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[312])))
	aH = Fn7154(m, bG+824080, 8, pT, pU, pV, pW)
	a = m.M
	if aH == 0 {
		dv = df
		goto y
	}
	pX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = aG
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bH {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH + 1
	if bH == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	pY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pZ = m.G9
	p0 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[313])))
	if pY != pZ {
		goto cy
	}
	p1 = m.Env.PyDict_SetItem(m, n, ic, aH)
	a = m.M
	id = p1
cz:
	ie = 0
	if ie <= id {
		goto cw
	}
	ig = ie
	ih = aH
	goto cv
cy:
	p2 = m.Env.PyObject_SetItem(m, n, ic, aH)
	a = m.M
	id = p2
	goto cz
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	iu = 107
	dg = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == dg {
		lf = iu
		lg = dg
		lh = bt
		goto am
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iv {
		goto aS
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw
	if iw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	ix = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ix {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ix + 1
cA:
	v = Fn7150(m, P)
	a = m.M
	if v == 0 {
		cz = P
		cA = iu
		cB = dg
		cC = P
		goto o
	}
	iy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iy {
		goto aT
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iz
	if iz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	iA = 0
	u = Fn7151(m, v)
	a = m.M
	if u == 0 {
		iB = 0
		bU = P
		bV = iA
		bW = iB
		bX = iB
		goto n
	}
	dh = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[314])))
	qb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[278])))
	qc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[315])))
	d = Fn7152(m, u, v, iC, iC, qb, qc)
	a = m.M
	if d == 0 {
		bU = P
		bV = iA
		bW = u
		bX = 0
		goto n
	}
	if v == P {
		goto cB
	}
	iD = 0
	qd = m.G1
	qe = m.Env.PyDict_SetItemString(m, d, qd+89309, P)
	a = m.M
	if qe < iD {
		bU = P
		bV = iD
		bW = u
		bX = d
		goto n
	}
cB:
	iE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iE {
		goto aU
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iF
	if iF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	ae = 142
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		cr = ae
		cs = v
		ct = u
		cu = d
		goto p
	}
	iG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[292])))
	qh = m.G5
	qi = m.Env.PyDict_SetItem(m, C, qg, qh)
	a = m.M
	if qi < iG {
		o = C
		p = ae
		q = v
		r = iG
		s = u
		t = d
		goto c
	}
	iH = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[316])))
	ql = m.G5
	qm = m.Env.PyDict_SetItem(m, C, qk, ql)
	a = m.M
	if qm < iH {
		o = C
		p = ae
		q = v
		r = iH
		s = u
		t = d
		goto c
	}
	iI = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[293])))
	qp = m.G5
	qq = m.Env.PyDict_SetItem(m, C, qo, qp)
	a = m.M
	if qq < iI {
		o = C
		p = ae
		q = v
		r = iI
		s = u
		t = d
		goto c
	}
	di = 0
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[294])))
	qt = m.G26
	qu = m.Env.PyDict_SetItem(m, C, qs, qt)
	a = m.M
	if qu < di {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		o = C
		p = ae
		q = v
		r = di
		s = u
		t = d
		goto c
	}
	iJ = 0
	iK = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[292])))
	qw = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[317])))
	qx = m.Env.PyDict_SetItem(m, U, qv, qw)
	a = m.M
	if qx < iJ {
		e = C
		f = ae
		c = v
		g = iJ
		h = u
		i = d
		j = U
		goto b
	}
	iL = 0
	iM = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[316])))
	qz = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[318])))
	qA = m.Env.PyDict_SetItem(m, U, qy, qz)
	a = m.M
	if qA < iL {
		e = C
		f = ae
		c = v
		g = iL
		h = u
		i = d
		j = U
		goto b
	}
	iN = 0
	iO = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[293])))
	qC = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[319])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iN {
		e = C
		f = ae
		c = v
		g = iN
		h = u
		i = d
		j = U
		goto b
	}
	iP = 0
	iQ = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[294])))
	qF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[320])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iP {
		e = C
		f = ae
		c = v
		g = iP
		h = u
		i = d
		j = U
		goto b
	}
	dj = 0
	bI = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[321])))
	qI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[278])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[227])))
	qK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[322])))
	al = Fn7154(m, bI+824096, dj, qH, qI, qJ, qK)
	a = m.M
	if al == dj {
		e = C
		f = ae
		c = v
		g = dj
		h = u
		i = d
		j = U
		goto b
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iR + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = U
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iS + 1
cD:
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	iV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iV {
		goto aW
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iW
	if iW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[300])))
	if qM != qN {
		goto cE
	}
	qP = m.Env.PyDict_SetItem(m, d, iX, al)
	a = m.M
	iY = qP
cF:
	iZ = 0
	if iZ <= iY {
		goto cG
	}
	o = iZ
	p = ae
	q = v
	r = al
	s = u
	t = d
	goto c
cE:
	qQ = m.Env.PyObject_SetItem(m, d, iX, al)
	a = m.M
	iY = qQ
	goto cF
cG:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cm = 199
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		cr = cm
		cs = v
		ct = u
		cu = d
		goto p
	}
	i2 = 0
	i3 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[301])))
	qS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[302])))
	qT = m.Env.PyDict_SetItem(m, aI, qR, qS)
	a = m.M
	if qT < i2 {
		o = i2
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	dk = 0
	bJ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[323])))
	qV = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[278])))
	qW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[227])))
	qX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[324])))
	aJ = Fn7154(m, bJ+824112, dk, qU, qV, qW, qX)
	a = m.M
	if aJ == dk {
		o = dk
		p = cm
		q = v
		r = aI
		s = u
		t = d
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aI
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK + 1
	if bK == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bK
	if bK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	qZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q0 = m.G9
	q1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[305])))
	if qZ != q0 {
		goto cH
	}
	q2 = m.Env.PyDict_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q2
cI:
	i6 = 0
	if i6 <= i5 {
		goto cJ
	}
	e = 0
	f = cm
	c = v
	g = i6
	h = u
	i = d
	j = aJ
	goto b
cH:
	q3 = m.Env.PyObject_SetItem(m, d, i4, aJ)
	a = m.M
	i5 = q3
	goto cI
cJ:
	i7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i7 {
		goto aY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i8
	if i8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	bL = 204
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cr = bL
		cs = v
		ct = u
		cu = d
		goto p
	}
	i9 = 0
	ja = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[309])))
	q5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[273])))
	q6 = m.Env.PyDict_SetItem(m, ah, q4, q5)
	a = m.M
	if !(i9 <= q6) {
		e = 0
		f = bL
		c = v
		g = i9
		h = u
		i = d
		j = ah
		goto b
	}
	dl = 0
	jb = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[301])))
	q8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[325])))
	q9 = m.Env.PyDict_SetItem(m, ah, q7, q8)
	a = m.M
	if !(dl <= q9) {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	bM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[326])))
	rb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[278])))
	rc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[227])))
	rd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[327])))
	aK = Fn7154(m, bM+824128, 8, ra, rb, rc, rd)
	a = m.M
	if aK == 0 {
		e = 0
		f = bL
		c = v
		g = dl
		h = u
		i = d
		j = ah
		goto b
	}
	re = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ah
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	if bN == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	rf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rg = m.G9
	rh = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[313])))
	if rf != rg {
		goto cK
	}
	ri = m.Env.PyDict_SetItem(m, d, jc, aK)
	a = m.M
	jd = ri
cL:
	je = 0
	if je <= jd {
		goto cM
	}
	o = je
	p = bL
	q = v
	r = aK
	s = u
	t = d
	goto c
cK:
	rj = m.Env.PyObject_SetItem(m, d, jc, aK)
	a = m.M
	jd = rj
	goto cL
cM:
	jf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jf {
		goto aZ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jg
	if jg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[314])))
	a6 = Fn7153(m, u, rl, v, d)
	a = m.M
	if a6 == 0 {
		jh = 0
		bU = jh
		bV = jh
		bW = u
		bX = d
		goto n
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	ji = 0
	jj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[227])))
	ro = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[314])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, a6)
	a = m.M
	if rp < ji {
		bU = ji
		bV = a6
		bW = u
		bX = d
		goto n
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto a1
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	jo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jo {
		goto a2
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a2:
	jq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jq {
		goto a3
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jr
	if jr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[262])))
	bu = Fn7149(m, rr)
	a = m.M
	if bu == 0 {
		k = 1
		l = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	js = 224
	jt = 0
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		F = js
		G = bu
		H = jt
		I = 0
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ju {
		goto a4
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jv
	if jv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jw + 1
cN:
	D = Fn7150(m, Q)
	a = m.M
	if D == 0 {
		F = js
		G = Q
		H = jt
		I = Q
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jx {
		goto a5
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jy
	if jy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a5:
	J = Fn7151(m, D)
	a = m.M
	if J == 0 {
		dm = 0
		aq = dm
		ar = 224
		as = dm
		at = Q
		au = D
		av = dm
		goto i
	}
	cn = 224
	dn = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[265])))
	rs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[278])))
	rt = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[328])))
	A = Fn7152(m, J, D, jz, jz, rs, rt)
	a = m.M
	if A == 0 {
		cr = cn
		cs = J
		ct = Q
		cu = D
		goto p
	}
	if D == Q {
		goto cO
	}
	jA = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, A, ru+89309, Q)
	a = m.M
	if rv < jA {
		o = jA
		p = cn
		q = J
		r = A
		s = Q
		t = D
		goto c
	}
cO:
	jB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jB {
		goto a6
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jC
	if jC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		jD = 0
		a9 = jD
		ba = jD
		goto k
	}
	jE = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[329])))
	ry = m.G5
	rz = m.Env.PyDict_SetItem(m, E, rx, ry)
	a = m.M
	if rz < jE {
		a9 = jE
		ba = E
		goto k
	}
	jF = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[292])))
	rC = m.G5
	rD = m.Env.PyDict_SetItem(m, E, rB, rC)
	a = m.M
	if rD < jF {
		a9 = jF
		ba = E
		goto k
	}
	jG = 0
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[293])))
	rG = m.G5
	rH = m.Env.PyDict_SetItem(m, E, rF, rG)
	a = m.M
	if rH < jG {
		a9 = jG
		ba = E
		goto k
	}
	do = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[294])))
	rK = m.G26
	rL = m.Env.PyDict_SetItem(m, E, rJ, rK)
	a = m.M
	if rL < do {
		a9 = do
		ba = E
		goto k
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		a9 = do
		ba = E
		goto k
	}
	jH = 0
	jI = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[329])))
	rN = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[330])))
	rO = m.Env.PyDict_SetItem(m, V, rM, rN)
	a = m.M
	if !(jH <= rO) {
		e = jH
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jJ = 0
	jK = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[292])))
	rQ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[317])))
	rR = m.Env.PyDict_SetItem(m, V, rP, rQ)
	a = m.M
	if !(jJ <= rR) {
		e = jJ
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jL = 0
	jM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[293])))
	rT = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[319])))
	rU = m.Env.PyDict_SetItem(m, V, rS, rT)
	a = m.M
	if !(jL <= rU) {
		e = jL
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jN = 0
	jO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[294])))
	rW = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[331])))
	rX = m.Env.PyDict_SetItem(m, V, rV, rW)
	a = m.M
	if !(jN <= rX) {
		e = jN
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	jP = 0
	bO = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[332])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[278])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[227])))
	r1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[333])))
	am = Fn7154(m, bO+824144, jP, rY, rZ, r0, r1)
	a = m.M
	if am == 0 {
		e = jP
		f = 256
		c = J
		g = A
		h = E
		i = D
		j = V
		goto b
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = E
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = V
	jR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jR {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jR + 1
cQ:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto a7
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a7:
	jU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jU {
		goto a8
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jV
	if jV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	r3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	r4 = m.G9
	r5 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[300])))
	if r3 != r4 {
		goto cR
	}
	r6 = m.Env.PyDict_SetItem(m, A, jW, am)
	a = m.M
	jX = r6
cS:
	jY = 0
	if jY <= jX {
		goto cT
	}
	a9 = am
	ba = jY
	goto k
cR:
	r7 = m.Env.PyObject_SetItem(m, A, jW, am)
	a = m.M
	jX = r7
	goto cS
cT:
	jZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		j1 = 0
		cp = j1
		cq = j1
		goto q
	}
	j2 = 0
	j3 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[309])))
	r9 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[273])))
	sa = m.Env.PyDict_SetItem(m, ai, r8, r9)
	a = m.M
	if sa < j2 {
		cp = ai
		cq = j2
		goto q
	}
	dp = 0
	j4 = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[301])))
	sc = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[310])))
	sd = m.Env.PyDict_SetItem(m, ai, sb, sc)
	a = m.M
	if sd < dp {
		cp = ai
		cq = dp
		goto q
	}
	bP = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[334])))
	sf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[278])))
	sg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[227])))
	sh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[335])))
	aL = Fn7154(m, bP+824160, 8, se, sf, sg, sh)
	a = m.M
	if aL == 0 {
		cp = ai
		cq = dp
		goto q
	}
	si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ai
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bQ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ + 1
	if bQ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	sj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sk = m.G9
	sl = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[313])))
	if sj != sk {
		goto cU
	}
	sm = m.Env.PyDict_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sm
cV:
	j7 = 0
	if j7 <= j6 {
		goto cW
	}
	e = 0
	f = 305
	c = J
	g = A
	h = j7
	i = D
	j = aL
	goto b
cU:
	sn = m.Env.PyObject_SetItem(m, A, j5, aL)
	a = m.M
	j6 = sn
	goto cV
cW:
	j8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[265])))
	a7 = Fn7153(m, J, sp, D, A)
	a = m.M
	if a7 == 0 {
		ka = 0
		o = ka
		p = cn
		q = J
		r = A
		s = ka
		t = D
		goto c
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kb = 0
	kc = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[227])))
	ss = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[265])))
	st = m.Env.PyDict_SetItem(m, sr, ss, a7)
	a = m.M
	if !(kb <= st) {
		e = 0
		f = cn
		c = J
		g = A
		h = kb
		i = D
		j = a7
		goto b
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kd {
		goto bb
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ke
	if ke != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	kf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kf {
		goto bc
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kg
	if kg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bd:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		goto be
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kk
	if kk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[262])))
	bv = Fn7149(m, sv)
	a = m.M
	if bv == 0 {
		k = 1
		l = 323
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		cH = 323
		cI = bv
		cJ = 0
		goto bV
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kl {
		goto bf
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = km
	if km != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bf:
	kn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kn + 1
cX:
	co = 323
	x = Fn7150(m, R)
	a = m.M
	if x == 0 {
		dq = 0
		o = dq
		p = co
		q = R
		r = dq
		s = dq
		t = R
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ko {
		goto bg
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kp
	if kp != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dr = 0
	z = Fn7151(m, x)
	a = m.M
	if z == dr {
		F = co
		G = R
		H = x
		I = dr
		goto d
	}
	ds = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[336])))
	sw = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[278])))
	sx = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[337])))
	w = Fn7152(m, z, x, kq, kq, sw, sx)
	a = m.M
	if w == 0 {
		o = 0
		p = co
		q = R
		r = x
		s = dr
		t = z
		goto c
	}
	if x == R {
		goto cY
	}
	kr = 0
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, w, sy+89309, R)
	a = m.M
	if !(kr <= sz) {
		e = 0
		f = co
		c = R
		g = x
		h = kr
		i = z
		j = w
		goto b
	}
cY:
	ks = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ks {
		goto bh
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kt
	if kt != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		aw = 0
		ax = 361
		ay = x
		az = z
		aA = w
		goto j
	}
	ku = 0
	aP = 361
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[292])))
	sC = m.G5
	sD = m.Env.PyDict_SetItem(m, K, sB, sC)
	a = m.M
	if !(ku <= sD) {
		e = 0
		f = aP
		c = K
		g = x
		h = ku
		i = z
		j = w
		goto b
	}
	kv = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[293])))
	sG = m.G5
	sH = m.Env.PyDict_SetItem(m, K, sF, sG)
	a = m.M
	if !(kv <= sH) {
		e = 0
		f = aP
		c = K
		g = x
		h = kv
		i = z
		j = w
		goto b
	}
	dt = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[294])))
	sK = m.G26
	sL = m.Env.PyDict_SetItem(m, K, sJ, sK)
	a = m.M
	if !(dt <= sL) {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		e = 0
		f = aP
		c = K
		g = x
		h = dt
		i = z
		j = w
		goto b
	}
	kw = 0
	kx = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[292])))
	sN = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[317])))
	sO = m.Env.PyDict_SetItem(m, Z, sM, sN)
	a = m.M
	if sO < kw {
		e = Z
		f = aP
		c = K
		g = x
		h = kw
		i = z
		j = w
		goto b
	}
	ky = 0
	kz = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[293])))
	sQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[319])))
	sR = m.Env.PyDict_SetItem(m, Z, sP, sQ)
	a = m.M
	if sR < ky {
		e = Z
		f = aP
		c = K
		g = x
		h = ky
		i = z
		j = w
		goto b
	}
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[294])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[338])))
	sU = m.Env.PyDict_SetItem(m, Z, sS, sT)
	a = m.M
	if sU < kA {
		e = Z
		f = aP
		c = K
		g = x
		h = kA
		i = z
		j = w
		goto b
	}
	bR = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[339])))
	sW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[278])))
	sX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[227])))
	sY = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[340])))
	an = Fn7154(m, bR+824176, 0, sV, sW, sX, sY)
	a = m.M
	if an == 0 {
		e = Z
		f = aP
		c = K
		g = x
		h = 0
		i = z
		j = w
		goto b
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = K
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kC {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = Z
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kD + 1
c0:
	kE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kE {
		goto bi
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kF
	if kF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bi:
	kG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kG {
		goto bj
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kH
	if kH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bj:
	s0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s1 = m.G9
	s2 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[300])))
	if s0 != s1 {
		goto c1
	}
	s3 = m.Env.PyDict_SetItem(m, w, kI, an)
	a = m.M
	kJ = s3
c2:
	kK = 0
	if kK <= kJ {
		goto c3
	}
	aq = kK
	ar = 361
	as = x
	at = an
	au = z
	av = w
	goto i
c1:
	s4 = m.Env.PyObject_SetItem(m, w, kI, an)
	a = m.M
	kJ = s4
	goto c2
c3:
	kL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kL {
		goto bk
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kM
	if kM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bk:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aw = 0
		ax = 408
		ay = x
		az = z
		aA = w
		goto j
	}
	kN = 0
	du = 408
	kO = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[309])))
	s6 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[273])))
	s7 = m.Env.PyDict_SetItem(m, aj, s5, s6)
	a = m.M
	if s7 < kN {
		aq = kN
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	kP = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[301])))
	s9 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[310])))
	ta = m.Env.PyDict_SetItem(m, aj, s8, s9)
	a = m.M
	if !(0 <= ta) {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	bS = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[341])))
	tc = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[278])))
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[227])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[342])))
	aM = Fn7154(m, bS+824192, 8, tb, tc, td, te)
	a = m.M
	if aM == 0 {
		aq = 0
		ar = du
		as = x
		at = aj
		au = z
		av = w
		goto i
	}
	tf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = aj
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
	if bT == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	tg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	th = m.G9
	ti = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[313])))
	if tg != th {
		goto c4
	}
	tj = m.Env.PyDict_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tj
c5:
	if 0 <= kR {
		goto c6
	}
	aw = aM
	ax = 408
	ay = x
	az = z
	aA = w
	goto j
c4:
	tk = m.Env.PyObject_SetItem(m, w, kQ, aM)
	a = m.M
	kR = tk
	goto c5
c6:
	kS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kS {
		goto bl
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kT
	if kT != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bl:
	kU = 323
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[336])))
	a8 = Fn7153(m, z, tm, x, w)
	a = m.M
	if a8 == 0 {
		aw = 0
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kV = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[227])))
	tp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[336])))
	tq = m.Env.PyDict_SetItem(m, to, tp, a8)
	a = m.M
	if tq < 0 {
		aw = a8
		ax = kU
		ay = x
		az = z
		aA = w
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bm
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bm:
	kY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kY {
		goto bn
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kZ
	if kZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto bo
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	k2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k2 {
		goto bp
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k3
	if k3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto e
	}
	k4 = 0
	k5 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[227])))
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[343])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, bw)
	a = m.M
	if k4 <= tt {
		goto b5
	}
	k6 = 1
	k7 = bw
	k8 = k4
	goto b4
bu:
	tB = m.Env.PyErr_Occurred(m)
	a = m.M
	if tB != 0 {
		goto g
	}
	tC = m.G1
	tD = m.G3
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	m.Env.PyErr_SetString(m, tE, tC+45500)
	a = m.M
	goto g
bw:
	lJ = 0
	goto bx
}
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var sf, b, sg, jk, jl, sh, si, sj, sk, jm, sl, jn, gD, jo, aQ, jp int32
	var sm, sn, aR, gE, so, aS, jq, sp, sq, ab, jr, js, gF, jt, gG, ju int32
	var sr, b6, aT, ss, gH, aU, st, jv, gI, jw, gJ, jx, su, ac, q, r int32
	var jy, gK, jz, sv, jA, sw, sx, sy, sz, sA, jB, b7, jC, jD, jE, sB int32
	var gL, sC, aV, jF, sD, sE, cO, jG, jH, el, em, jI, en, jJ, jK, jL int32
	var jM, jN, eo, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, ep int32
	var j0, j1, j2, j3, j4, sF, e, j5, d, gM, cP, gN, sG, sH, j6, sI int32
	var sJ, gO, sK, sL, j7, sM, j8, sN, sO, sP, sQ, b8, j9, ka, kb, kc int32
	var eq, gP, sR, sS, sT, kd, ke, sU, sV, w, kf, kg, er, kh, sW, sX int32
	var ki, kj, kk, es, cQ, sY, kl, cR, sZ, et, gQ, eu, ev, km, x, ew int32
	var cS, kn, ad, ae, aW, s0, s1, ko, s2, gR, kp, gS, kq, gT, kr, gU int32
	var ks, kt, s3, s4, s5, gV, ku, kv, s6, s7, s8, s9, kw, kx, ky, kz int32
	var kA, ta, tb, af, tc, td, gW, gX, kB, kC, kD, kE, gY, cT, kF, kG int32
	var ex, kH, kI, kJ, kK, te, tf, ey, kL, kM, kN, aX, gZ, b9, ez, kO int32
	var kP, g0, cU, tg, th, i, kQ, ti, tj, kR, kS, kT, eA, tk, kU, aY int32
	var g1, s, eB, eC, eD, g, t, R, aZ, tl, tm, kV, tn, g2, kW, g3 int32
	var kX, g4, kY, g5, kZ, k0, to, tp, tq, ca, k1, k2, k3, tr, ts, a0 int32
	var k4, tt, tu, eE, k5, k6, k7, k8, k9, la, K, eF, lb, tv, tw, lc int32
	var ld, le, ag, eG, a1, tx, lf, g6, y, eH, lg, a2, cV, cW, ty, tz int32
	var lh, tA, g7, li, g8, lj, g9, lk, ha, ll, lm, tB, tC, tD, ln, lo int32
	var lp, hb, j, lq, lr, tE, tF, ls, lt, eI, lu, tG, lv, hc, lw, lx int32
	var cX, tH, tI, tJ, tK, hd, ly, lz, tL, tM, tN, eJ, lA, he, lB, lC int32
	var hf, lD, cY, cZ, lE, lF, C, lG, lH, tO, hg, cb, c0, lI, tP, tQ int32
	var lJ, lK, lL, lM, lN, cc, a3, tR, eK, lO, lP, lQ, tS, lR, lS, tT int32
	var tU, tV, lT, lU, lV, lW, c1, c2, lX, cd, ce, cf, cg, ch, ci, cj int32
	var c3, D, lY, lZ, hh, l3, l4, l5, a4, eL, l6, l7, tW, tX, c4, c5 int32
	var l8, l9, hi, hj, ma, mb, a5, ah, eM, eN, eO, mc, md, me, mf, mg int32
	var mh, mi, mj, tY, tZ, eP, mk, ml, mm, a6, hk, c6, mn, mo, mp, mq int32
	var mr, t0, t1, ms, hl, t2, mt, mu, t3, t4, t5, t6, t7, t8, t9, ua int32
	var mv, mw, ub, S, mx, my, hm, hn, mz, mA, mB, c7, l, mC, mD, uc int32
	var ud, mE, mF, eQ, mG, ue, mH, ho, mI, mJ, c8, uf, ug, uh, ui, hp int32
	var mK, mL, uj, uk, ul, eR, mM, hq, mN, mO, mP, hr, c9, da, mQ, mR int32
	var E, mS, mT, um, hs, a7, db, mU, un, uo, mV, mW, mX, mY, mZ, L int32
	var N, m0, m1, m2, m3, m4, T, ht, m5, m6, up, hu, uq, hv, m7, m8 int32
	var eS, hw, m9, c, dc, hx, ur, us, na, ut, uu, hy, uv, uw, nb, ux int32
	var nc, uy, uz, uA, uB, ck, nd, ne, nf, ng, eT, hz, uC, uD, uE, nh int32
	var ni, uF, uG, z, nj, nk, nl, uH, uI, nm, nn, no, np, nq, eU, dd int32
	var uJ, nr, de, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, uK, hA, eV int32
	var eW, eX, nC, F, eY, df, nD, ai, a8, aj, uL, uM, nE, uN, hB, nF int32
	var hC, nG, nH, hD, hE, nI, nJ, uO, uP, uQ, nK, nL, nM, uR, uS, uT int32
	var uU, nN, nO, nP, nQ, nR, uV, uW, ak, uX, uY, hF, hG, nS, nT, nU int32
	var nV, hH, dg, nW, nX, eZ, nY, nZ, n0, n1, uZ, u0, e0, n2, n3, n4 int32
	var a9, hI, cl, U, n5, n6, hJ, dh, u1, u2, h, n7, u3, u4, n8, n9 int32
	var oa, e1, u5, ob, hK, n, hL, e2, oc, e3, f, e4, p, e5, V, ba int32
	var O, u6, u7, od, u8, hM, oe, hN, of, og, hO, hP, oh, oi, u9, va int32
	var vb, oj, ok, ol, vc, vd, bb, om, ve, vf, e6, on, oo, op, hQ, oq int32
	var or, e7, e8, os, vg, vh, ot, ou, ov, e9, al, vi, ow, hR, u, fa int32
	var hS, bc, cm, cn, co, vj, vk, ox, vl, hT, oy, hU, oz, hV, oA, hW int32
	var oB, oC, vm, vn, vo, hX, oD, oE, oF, oG, k, oH, vp, vq, oI, oJ int32
	var fb, oK, vr, hY, fc, oL, vs, oM, hZ, oN, oO, di, vt, vu, vv, vw int32
	var h0, oP, oQ, vx, vy, vz, fd, oR, fe, oS, h1, oT, h2, oU, oV, oW int32
	var dj, dk, dl, oX, oY, A, oZ, o0, vA, vB, ff, cp, o1, vC, cq, vD int32
	var dm, o2, vE, vF, o3, o4, o5, o6, o7, o8, bd, cr, cs, vG, dn, h3 int32
	var h4, h5, o9, pa, vH, vI, vJ, vK, vL, pb, fg, pc, pd, pe, pf, am int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, do, v, pg, ph, pi, vM, vN int32
	var dp, dq, pj, pk, h6, h7, pl, pm, fh, an, be, fi, B, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, ao, pw, px, py, pz, vO, vP, dr, ds, pA int32
	var pB, h8, h9, pC, pD, bf, ap, fj, fk, fl, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, vQ, vR, fm, pM, pN, pO, bg, ia, dt, ib, pP, pQ, pR, pS int32
	var pT, vS, vT, pU, ic, vU, pV, pW, vV, vW, vX, vY, vZ, v0, v1, v2 int32
	var pX, pY, v3, W, pZ, p0, id, ie, o, p1, p2, v4, v5, p3, p4, fn int32
	var p5, v6, p6, ig, p7, p8, du, v7, v8, v9, wa, ih, p9, qa, wb, wc int32
	var wd, fo, qb, ii, qc, qd, ij, qe, dv, dw, qf, qg, G, qh, qi, we int32
	var ik, bh, dx, qj, wf, wg, qk, ql, qm, qn, qo, I, P, qp, qq, qr int32
	var qs, qt, wh, wi, dy, dz, qu, qv, il, im, qw, qx, aq, fp, fq, bi int32
	var in, qy, qz, qA, qB, qC, Q, qD, qE, qF, qG, wj, io, wk, ip, qH int32
	var qI, fr, iq, qJ, qK, qL, wl, qM, qN, wm, wn, wo, qO, qP, qQ, fs int32
	var qR, ft, fu, fv, fw, ir, dA, is, it, iu, iv, qS, qT, qU, qV, dB int32
	var qW, qX, qY, qZ, q0, J, fx, fy, dC, bj, q1, q2, q3, wp, q4, q5 int32
	var wq, wr, ws, fz, q6, q7, q8, q9, fA, fB, fC, fD, iw, ix, iy, dD int32
	var iz, iA, ra, rb, iB, iC, dE, iD, iE, iF, rc, rd, re, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, cC, rf, dF, rg, rh, ri, rj, rk, rl, rm, rn int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, ro, rp, rq, rr, rs, rt, ru int32
	var rv, rw, rx, ry, rz, iO, H, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, rA, rB, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, rC, rD, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, by, rE, rF, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, rG, rH int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, rI, rJ, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, rK, rL, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var dV, rM, rN, rO, rP, gs, i2, i3, i4, i5, i6, X, Y, Z, aa, dW int32
	var dX, dY, dZ, d0, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int32
	var jj, rQ, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, rR, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, rS, rT, bV, bW, bX, bY, bZ, b0, b1, b2, b3, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, b4, b5 int32
	var wt, wu, wv float64
	var ww, wx, sb, sc, wy, wz, sd, se int64
	_, _, _, _, _, _, _, _, _, _, _, _ = tK, tN, tV, ui, ul, vw, vz, vL, wa, wd, wo, ws
	sf = m.G0
	b = sf - 208
	m.G0 = b
	sg = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[344])))
	if l0 == jk {
		goto cu
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = m.G27
	if jl != sh {
		goto cv
	}
	si = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if si&-6 != 8 {
		goto aG
	}
	sj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gD = base.B2i32(sj == 1)
aH:
	if gD == 0 {
		goto aG
	}
cu:
	jo = 0
	aQ = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if aQ != 0 {
		goto cw
	}
	jp = 0
	X = jo
	Y = jp
	Z = 545
	aa = jp
a:
	dW = X
	dX = Y
	dY = Z
	dZ = aa
	d0 = 0
l:
	i7 = dW
	i8 = dX
	i9 = dY
	ja = dZ
	jb = d0
	jc = 0
aI:
	jd = i7
	je = i8
	jf = i9
	jg = ja
	jh = jb
	ji = 0
	jj = jc
aJ:
	rQ = 0
	d1 = rQ
	d2 = b
	d3 = jd
	d4 = je
	d5 = jf
	d6 = jg
	d7 = jh
	d8 = rQ
	d9 = ji
	ea = jj
m:
	rR = m.G1
	Fn9598(m, rR+8465, d5, rR+2456)
	a = m.M
	eb = d1
	ec = d2
	ed = 0
	ee = d3
	ef = d4
	eg = d6
	eh = d7
	ei = d8
	ej = d9
	ek = ea
F:
	if ef == 0 {
		bV = eb
		bW = ec
		bX = ed
		bY = ee
		bZ = eg
		b0 = eh
		b1 = ei
		b2 = ej
		b3 = ek
		goto G
	}
	gt = eb
	gu = ec
	gv = ed
	gw = ee
	gx = ef
	gy = eg
	gz = eh
	gA = ei
	gB = ej
	gC = ek
cx:
	rS = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < rS {
		bV = gt
		bW = gu
		bX = gv
		bY = gw
		bZ = gy
		b0 = gz
		b1 = gA
		b2 = gB
		b3 = gC
		goto G
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = rT
	if rT != 0 {
		bV = gt
		bW = gu
		bX = gv
		bY = gw
		bZ = gy
		b0 = gz
		b1 = gA
		b2 = gB
		b3 = gC
		goto G
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
	bV = gt
	bW = gu
	bX = gv
	bY = gw
	bZ = gy
	b0 = gz
	b1 = gA
	b2 = gB
	b3 = gC
G:
	if bZ == 0 {
		goto H
	}
	rU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rU {
		goto H
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rV
	if rV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
H:
	if bY == 0 {
		goto I
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rW {
		goto I
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rX
	if rX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
I:
	if b0 == 0 {
		goto J
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rY {
		goto J
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rZ
	if rZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	if b3 == 0 {
		goto K
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < r0 {
		goto K
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = r1
	if r1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
K:
	if b2 == 0 {
		goto L
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < r2 {
		goto L
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = r3
	if r3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
L:
	if bV == 0 {
		goto M
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < r4 {
		goto M
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = r5
	if r5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
M:
	if b1 == 0 {
		b4 = bW
		b5 = bX
		goto b
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r6 {
		b4 = bW
		b5 = bX
		goto b
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r7
	if r7 != 0 {
		b4 = bW
		b5 = bX
		goto b
	}
	r8 = bW
	r9 = bX
	sa = b1
cy:
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
	b4 = r8
	b5 = r9
b:
	m.G0 = b4 + 208
	return b5
N:
	X = 0
	Y = i4
	Z = i5
	aa = i6
	goto a
O:
	i4 = i2
	i5 = i3
	i6 = 0
	goto N
aK:
	gs = 0
	gt = gs
	gu = b
	gv = rO
	gw = ab
	gx = aQ
	gy = aR
	gz = rP
	gA = gs
	gB = gs
	gC = gs
	goto cx
aG:
	b6 = b + 196
	aT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	gH = ss
cz:
	aU = *(*int32)(unsafe.Add(a, uint32(gH)))
	if aU == 0 {
		goto cA
	}
	st = m.G5
	if aU != st {
		goto cB
	}
cA:
	jv = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	if jv != 0 {
		gH = jv
		goto cz
	}
	gI = 0
	ac = gI
	q = gI
	r = gI
cC:
	jy = m.Env.PyObject_Size(m, l1)
	a = m.M
	if jy != -1 {
		goto cD
	}
	gK = 0
	jz = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	if jz == gK {
		jA = gK
		goto cE
	}
	sv = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jA = sv
cE:
	sw = m.G4
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.G16
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = Fn9633(m, jA, sz, sx)
	a = m.M
	if sA != 0 {
		goto cF
	}
	el = 552
	em = gK
P:
	jI = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	en = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = ac
	if en == 0 {
		goto Q
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jJ {
		goto Q
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jK
	if jK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	jL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jL {
		goto R
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jM
	if jM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if r != 0 {
		goto cG
	}
S:
	H = 0
	dG = H
	dH = H
	dI = H
	dJ = H
	dK = el
	dL = H
	dM = em
	dN = H
	dO = 0
	dP = H
	dQ = H
	dR = H
	dS = H
	dT = H
	dU = H
T:
	if dM == 0 {
		bk = dG
		bl = dH
		bm = dI
		bn = dJ
		bo = dK
		bp = dL
		bq = dN
		br = dO
		bs = dP
		bt = dQ
		bu = dR
		bv = dS
		bw = dT
		bx = dU
		goto c
	}
	fN = dG
	fO = dH
	fP = dI
	fQ = dJ
	fR = dK
	fS = dL
	fT = dM
	fU = dN
	fV = dO
	fW = dP
	fX = dQ
	fY = dR
	fZ = dS
	f0 = dT
	f1 = dU
cH:
	rA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < rA {
		bk = fN
		bl = fO
		bm = fP
		bn = fQ
		bo = fR
		bp = fS
		bq = fU
		br = fV
		bs = fW
		bt = fX
		bu = fY
		bv = fZ
		bw = f0
		bx = f1
		goto c
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = rB
	if rB != 0 {
		bk = fN
		bl = fO
		bm = fP
		bn = fQ
		bo = fR
		bp = fS
		bq = fU
		br = fV
		bs = fW
		bt = fX
		bu = fY
		bv = fZ
		bw = f0
		bx = f1
		goto c
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	bk = fN
	bl = fO
	bm = fP
	bn = fQ
	bo = fR
	bp = fS
	bq = fU
	br = fV
	bs = fW
	bt = fX
	bu = fY
	bv = fZ
	bw = f0
	bx = f1
c:
	if bm == 0 {
		f2 = bk
		f3 = bl
		f4 = bn
		f5 = bo
		f6 = bp
		f7 = bq
		f8 = br
		f9 = bs
		ga = bt
		gb = bu
		gc = bv
		gd = bw
		by = bx
		goto U
	}
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	ay = br
	az = bs
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
d:
	rC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < rC {
		f2 = ar
		f3 = as
		f4 = au
		f5 = av
		f6 = aw
		f7 = ax
		f8 = ay
		f9 = az
		ga = aA
		gb = aB
		gc = aC
		gd = aD
		by = aE
		goto U
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = rD
	if rD != 0 {
		f2 = ar
		f3 = as
		f4 = au
		f5 = av
		f6 = aw
		f7 = ax
		f8 = ay
		f9 = az
		ga = aA
		gb = aB
		gc = aC
		gd = aD
		by = aE
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	f2 = ar
	f3 = as
	f4 = au
	f5 = av
	f6 = aw
	f7 = ax
	f8 = ay
	f9 = az
	ga = aA
	gb = aB
	gc = aC
	gd = aD
	by = aE
U:
	if by == 0 {
		goto V
	}
	rE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < rE {
		goto V
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = rF
	if rF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	iP = f2
	iQ = f3
	iR = b
	iS = ga
	iT = f4
	iU = f5
	iV = f6
	iW = f7
	iX = f8
	iY = f9
	iZ = gb
	i0 = gc
	i1 = gd
cI:
	if iV == 0 {
		bz = iP
		bA = iQ
		bB = iR
		bC = iS
		bD = iT
		bE = iU
		bF = iW
		bG = iX
		bH = iY
		bI = iZ
		bJ = i0
		bK = i1
		goto W
	}
	ge = iP
	gf = iQ
	gg = iR
	gh = iS
	gi = iT
	gj = iU
	gk = iV
	gl = iW
	gm = iX
	gn = iY
	gp = iZ
	gq = i0
	gr = i1
cJ:
	rG = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < rG {
		bz = ge
		bA = gf
		bB = gg
		bC = gh
		bD = gi
		bE = gj
		bF = gl
		bG = gm
		bH = gn
		bI = gp
		bJ = gq
		bK = gr
		goto W
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = rH
	if rH != 0 {
		bz = ge
		bA = gf
		bB = gg
		bC = gh
		bD = gi
		bE = gj
		bF = gl
		bG = gm
		bH = gn
		bI = gp
		bJ = gq
		bK = gr
		goto W
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	bz = ge
	bA = gf
	bB = gg
	bC = gh
	bD = gi
	bE = gj
	bF = gl
	bG = gm
	bH = gn
	bI = gp
	bJ = gq
	bK = gr
W:
	if bK == 0 {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rI {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rJ
	if rJ != 0 {
		cD = bz
		cE = bA
		cF = bB
		cG = bC
		cH = bD
		cI = bE
		cJ = bF
		cK = bG
		cL = bH
		cM = bI
		cN = bJ
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	cD = bz
	cE = bA
	cF = bB
	cG = bC
	cH = bD
	cI = bE
	cJ = bF
	cK = bG
	cL = bH
	cM = bI
	cN = bJ
n:
	if cE == 0 {
		bL = cD
		bM = cF
		bN = cG
		bO = cH
		bP = cI
		bQ = cJ
		bR = cK
		bS = cL
		bT = cM
		bU = cN
		goto X
	}
	aF = cD
	aG = cE
	aH = cF
	aI = cG
	aJ = cH
	aK = cI
	aL = cJ
	aM = cK
	aN = cL
	aO = cM
	aP = cN
e:
	rK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < rK {
		bL = aF
		bM = aH
		bN = aI
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		goto X
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = rL
	if rL != 0 {
		bL = aF
		bM = aH
		bN = aI
		bO = aJ
		bP = aK
		bQ = aL
		bR = aM
		bS = aN
		bT = aO
		bU = aP
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	bL = aF
	bM = aH
	bN = aI
	bO = aJ
	bP = aK
	bQ = aL
	bR = aM
	bS = aN
	bT = aO
	bU = aP
X:
	dV = 0
	if bR == dV {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < rM {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = rN
	if rN != 0 {
		d1 = bL
		d2 = bM
		d3 = bN
		d4 = bO
		d5 = bP
		d6 = dV
		d7 = bQ
		d8 = bS
		d9 = bT
		ea = bU
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	d1 = bL
	d2 = bM
	d3 = bN
	d4 = bO
	d5 = bP
	d6 = dV
	d7 = bQ
	d8 = bS
	d9 = bT
	ea = bU
	goto m
cv:
	sk = m.G25
	if jl == sk {
		wt = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		gD = base.F64_eq(wt, float64(1))
		goto aH
	}
	jm = 0
	sl = m.Env.PyObject_RichCompare(m, l0, jk, int32(2))
	a = m.M
	jn = Fn9702(m, sl)
	a = m.M
	if jm <= jn {
		gD = jn
		goto aH
	}
	i2 = jm
	i3 = 544
	goto O
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[345])))
	aR = Fn9597(m, sn, b+196, -2147483648)
	a = m.M
	if aR == 0 {
		X = jo
		Y = aQ
		Z = 546
		aa = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aQ
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gE
	so = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[346])))
	if aS == gE {
		goto cK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jq {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jq + 1
cL:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[347])))
	ab = m.Env.PyObject_Vectorcall(m, sq, b+192|4, int32(-2147483647), aS)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jr {
		goto aL
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = js
	if js != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	if ab != 0 {
		goto cM
	}
cK:
	X = gE
	Y = aQ
	Z = 547
	aa = aR
	goto a
cM:
	if ab != aR {
		goto cN
	}
	gF = 0
	jt = m.Env.PyList_New(m, gF)
	a = m.M
	if jt != 0 {
		rO = jt
		rP = gF
		goto aK
	}
	dW = ab
	dX = aQ
	dY = 548
	dZ = aR
	d0 = gF
	goto l
cN:
	gG = m.Env.PyList_New(m, int32(1))
	a = m.M
	if gG == 0 {
		dW = ab
		dX = aQ
		dY = 548
		dZ = aR
		d0 = 0
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ju {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ju + 1
cO:
	sr = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	*(*int32)(unsafe.Add(a, uint32(sr))) = ab
	rO = gG
	rP = 0
	goto aK
cB:
	jw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jw {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = jw + 1
cP:
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < jx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = jx + 1
cQ:
	su = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	ac = aU
	q = gJ
	r = su
	goto cC
f:
	sF = m.G5
	e = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if l2 != sF {
		goto cR
	}
	if e != 0 {
		goto cS
	}
	i2 = 0
	i3 = 561
	goto O
cG:
	j3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j3 {
		goto S
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j4
	if j4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto S
cF:
	ep = *(*int32)(unsafe.Add(a, uint32(aT)+88))
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+88)) = j0
	if ep == j0 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j1 {
		goto Y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = j2
	if j2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
Y:
	Fn9594(m, aT, q, ac, r)
	a = m.M
	goto f
cT:
	if q == 0 {
		goto Z
	}
	jU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jU {
		goto Z
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jV
	if jV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if ac == 0 {
		goto aa
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jW {
		goto aa
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jX
	if jX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	if r == 0 {
		goto f
	}
	jY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jY {
		goto f
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jZ
	if jZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
cU:
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = ac
	if eo == 0 {
		goto ab
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jO {
		goto ab
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jP
	if jP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ab:
	if q == 0 {
		goto ac
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jQ {
		goto ac
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jR
	if jR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if r == 0 {
		b4 = b
		b5 = cO
		goto b
	}
	jS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jS {
		b4 = b
		b5 = cO
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jT
	if jT == 0 {
		r8 = b
		r9 = cO
		sa = r
		goto cy
	}
	b4 = b
	b5 = cO
	goto b
cD:
	jB = 556
	b7 = m.Env.PyLong_FromSsize_t(m, jy)
	a = m.M
	if b7 == 0 {
		el = jB
		em = 0
		goto P
	}
	jC = Fn9734(m, l0, b7)
	a = m.M
	if jC < 0 {
		el = jB
		em = b7
		goto P
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jD {
		goto aM
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE
	if jE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aM:
	if jC == 0 {
		goto cT
	}
	sB = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	sC = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[348])))
	if aV == gL {
		goto cV
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = jF + 1
cW:
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[349])))
	cO = m.Env.PyObject_Vectorcall(m, sE, b+192|4, int32(-2147483647), aV)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jG {
		goto aN
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jH
	if jH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aN:
	if cO != 0 {
		goto cU
	}
cV:
	el = 557
	em = gL
	goto P
aO:
	iO = 0
	fN = rp
	fO = iO
	fP = rq
	fQ = e
	fR = rr
	fS = rs
	fT = rt
	fU = ru
	fV = iO
	fW = rv
	fX = rw
	fY = rx
	fZ = ry
	f0 = iO
	f1 = rz
	goto cH
o:
	ro = 0
	rp = fE
	rq = fF
	rr = fG
	rs = ro
	rt = fH
	ru = fI
	rv = fJ
	rw = fK
	rx = fL
	ry = fM
	rz = ro
	goto aO
aP:
	fE = rg
	fF = 0
	fG = rh
	fH = ri
	fI = rj
	fJ = rk
	fK = rl
	fL = rm
	fM = rn
	goto o
aQ:
	dF = 0
	rg = dF
	rh = gM
	ri = d
	rj = dF
	rk = dF
	rl = rf
	rm = dF
	rn = dF
	goto aP
aR:
	rf = 0
	goto aQ
ad:
	cC = 0
	dG = cC
	dH = iG
	dI = iH
	dJ = e
	dK = iI
	dL = iJ
	dM = iK
	dN = cC
	dO = iL
	dP = cC
	dQ = cC
	dR = cC
	dS = cC
	dT = iM
	dU = iN
	goto T
aS:
	iF = 0
	rc = 562
	if dE == iF {
		goto ae
	}
	rd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rd {
		goto ae
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = re
	if re != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	iG = iB
	iH = iC
	iI = rc
	iJ = x
	iK = d
	iL = iF
	iM = iD
	iN = iE
	goto ad
af:
	ra = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ra {
		goto aT
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = rb
	if rb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aT:
	iB = iw
	iC = iy
	dE = ix
	iD = iz
	iE = iA
	goto aS
ag:
	if ae == 0 {
		iB = fA
		iC = fB
		dE = ad
		iD = fC
		iE = fD
		goto aS
	}
	iw = fA
	ix = ad
	iy = fB
	dD = ae
	iz = fC
	iA = fD
	goto af
aU:
	fA = q7
	fB = 0
	fC = q8
	fD = q9
	goto ag
p:
	q6 = 0
	fA = fz
	fB = l
	fC = q6
	fD = q6
	goto ag
aV:
	q2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q2 {
		goto aW
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = q3
	if q3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	wp = Fn9728(m)
	a = m.M
	if wp != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q1
	q4 = m.G1
	if a7 != 0 {
		goto cY
	}
	q5 = 29282
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q4 + q5
	wq = m.G34
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_Format(m, wr, q4+56032, b+32)
	a = m.M
cX:
	q7 = 0
	q8 = 0
	q9 = a7
	goto aU
q:
	bj = 0
	Fn9580(m, bj)
	a = m.M
	eb = bj
	ec = b
	ed = dC
	ee = dC
	ef = e
	eg = bj
	eh = bj
	ei = bj
	ej = bj
	ek = bj
	goto F
r:
	X = fx
	Y = e
	Z = fy
	aa = 0
	goto a
ah:
	J = 0
	ar = J
	as = J
	at = c
	au = e
	av = 579
	aw = J
	ax = J
	ay = J
	az = J
	aA = J
	aB = J
	aC = J
	aD = J
	aE = J
	goto d
s:
	nD = 0
	ai = nD
	a8 = eY
	aj = nD
c0:
	if df != 0 {
		goto c1
	}
	uL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uM = m.G11
	nE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uL != uM {
		goto c2
	}
	if nE <= a8 {
		goto t
	}
	uN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(uN+a8<<2)))
	nF = *(*int32)(unsafe.Add(a, uint32(hB)))
	if nF < 1073741824 {
		nH = nF
		hD = hB
		goto aX
	}
	hE = hB
aY:
	o = hE
	p1 = a8 + 1
c3:
	p2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v4 = m.G13
	if p2 == v4 {
		goto c4
	}
	v5 = m.G11
	if p2 != v5 {
		goto c5
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p3 != 2 {
		du = p3
		goto aZ
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(p4)))
	p5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < p5 {
		p6 = p4
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = p5 + 1
	v6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p6 = v6
c6:
	ig = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if p7 <= 1073741823 {
		qd = p7
		ij = ig
		qe = fn
		goto a0
	}
	dv = ig
	dw = fn
a1:
	qf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qf {
		I = dv
		P = dw
		goto u
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qg
	if qg == 0 {
		qm = dv
		qn = o
		qo = dw
		goto a2
	}
	I = dv
	P = dw
u:
	if aj == 0 {
		goto ai
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < qp {
		goto ai
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = qq
	if qq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	if ai == 0 {
		goto aj
	}
	qr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qr {
		goto aj
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qs
	if qs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	qt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = qt + 1
c7:
	wh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	wi = m.G32
	if wh == wi {
		goto c8
	}
	aq = 0
	fp = -2147483647
	fq = b6
	bi = l2
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	in = Fn9597(m, bi, fq, fp)
	a = m.M
	if aq == 0 {
		goto al
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < qy {
		goto al
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = qz
	if qz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
al:
	qA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qA {
		goto a3
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = qB
	if qB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a3:
	qC = 0
	if in != 0 {
		goto c9
	}
	qD = 0
da:
	qE = 0
	ir = qE
	dA = I
	is = qD
	it = P
	iu = qE
	iv = qC
a4:
	qS = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qS {
		goto a5
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = qT
	if qT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
a5:
	qU = ir
	qV = is
	dB = it
	qW = iu
	qX = iv
db:
	qY = 0
	if dB == qY {
		goto am
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < qZ {
		goto am
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = q0
	if q0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
am:
	iG = qU
	iH = c
	iI = 579
	iJ = F
	iK = qV
	iL = qY
	iM = qW
	iN = qX
	goto ad
a6:
	if 1073741823 < hA {
		F = eV
		eY = eW
		df = eX
		goto s
	}
	nC = hA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nC
	if nC != 0 {
		F = eV
		eY = eW
		df = eX
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	F = eV
	eY = eW
	df = eX
	goto s
dc:
	uK = *(*int32)(unsafe.Add(a, uint32(z)))
	hA = uK
	eV = eU
	eW = -1
	eX = nr
	goto a6
a7:
	rp = ns
	rq = nt
	rr = nu
	rs = nv
	rt = nw
	ru = nx
	rv = ny
	rw = nz
	rx = nA
	ry = nB
	rz = 0
	goto aO
cR:
	if e != 0 {
		goto dd
	}
	i2 = 0
	i3 = 578
	goto O
cS:
	j5 = 0
	d = m.Env.PyList_New(m, j5)
	a = m.M
	if d == 0 {
		i4 = e
		i5 = 562
		i6 = j5
		goto N
	}
	gM = 562
	cP = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if cP == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cP
	gN = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sH
	j6 = b + 192 | 4
	sI = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[352])))
	sJ = m.G41
	gO = *(*int32)(unsafe.Add(a, uint32(sJ)+4))
	if sI != gO {
		goto de
	}
	j7 = 24
df:
	sM = m.G41
	j8 = *(*int32)(unsafe.Add(a, uint32(sM+j7)))
	if j8 == 0 {
		goto a8
	}
	sN = m.G41
	sO = m.T0[j8].(func(*base.Module, int32, int32, int32, int32) int32)(m, sN, j6, -2147483645, 0)
	a = m.M
	b8 = sO
dg:
	j9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j9 {
		goto a9
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ka
	if ka != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a9:
	if b8 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	kb = b + 196
	kc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[353])))
	gP = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[352])))
	if gP != sR {
		goto dh
	}
	kd = 24
di:
	ke = *(*int32)(unsafe.Add(a, uint32(eq+kd)))
	if ke == 0 {
		goto ba
	}
	sU = m.T0[ke].(func(*base.Module, int32, int32, int32, int32) int32)(m, eq, kb, -2147483646, 0)
	a = m.M
	w = sU
dj:
	kf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kf {
		goto bb
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kg
	if kg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bb:
	er = 0
	if w == er {
		rf = er
		goto aQ
	}
	kh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sW = m.G11
	if kh == sW {
		goto dk
	}
	sX = m.G13
	if kh != sX {
		goto dl
	}
dk:
	ki = *(*int32)(unsafe.Add(a, uint32(w)))
	if ki <= 1073741823 {
		goto dm
	}
	x = w
	ew = 0
	cS = 0
an:
	kn = 0
	ad = kn
	ae = kn
	aW = ew
dn:
	if cS != 0 {
		goto do
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s1 = m.G11
	ko = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if s0 != s1 {
		goto dp
	}
	if ko <= aW {
		goto v
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(s2+aW<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(gR)))
	if kp < 1073741824 {
		gT = gR
		kr = kp
		goto bc
	}
	gU = gR
bd:
	l = gU
	mC = aW + 1
dq:
	mD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uc = m.G13
	if mD == uc {
		goto dr
	}
	ud = m.G11
	if mD != ud {
		goto ds
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mE != 2 {
		c8 = mE
		goto be
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < mG {
		mH = mF
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = mG + 1
	ue = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mH = ue
dt:
	ho = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(ho)))
	if mI <= 1073741823 {
		mO = mI
		mP = eQ
		hr = ho
		goto bf
	}
	c9 = eQ
	da = ho
bg:
	mQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mQ {
		L = c9
		N = da
		goto w
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mR
	if mR == 0 {
		mX = c9
		mY = l
		mZ = da
		goto bh
	}
	L = c9
	N = da
w:
	if ad == 0 {
		goto ao
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < m0 {
		goto ao
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = m1
	if m1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	if ae == 0 {
		goto ap
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < m2 {
		goto ap
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = m3
	if m3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	m4 = 0
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T != 0 {
		goto du
	}
	ht = 0
	iw = ht
	ix = L
	iy = ht
	dD = N
	iz = ht
	iA = m4
	goto af
a8:
	sP = m.G41
	sQ = m.Env.PyObject_VectorcallDict(m, sP, j6, int32(-2147483645), int32(0))
	a = m.M
	b8 = sQ
	goto dg
de:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+85)))
	if sK&8 == 0 {
		goto a8
	}
	sL = *(*int32)(unsafe.Add(a, uint32(gO)+28))
	j7 = sL
	goto df
ba:
	sV = m.Env.PyObject_VectorcallDict(m, eq, kb, int32(-2147483646), int32(0))
	a = m.M
	w = sV
	goto dj
dh:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+85)))
	if sS&8 == 0 {
		goto ba
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gP)+28))
	kd = sT
	goto di
bi:
	if 1073741823 < gQ {
		x = et
		ew = eu
		cS = ev
		goto an
	}
	km = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = km
	if km != 0 {
		x = et
		ew = eu
		cS = ev
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = et
	ew = eu
	cS = ev
	goto an
dl:
	es = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if es != 0 {
		goto dv
	}
	cQ = 0
	fE = cQ
	fF = w
	fG = gM
	fH = d
	fI = cQ
	fJ = cQ
	fK = er
	fL = cQ
	fM = cQ
	goto o
dm:
	kj = ki + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = kj
	kk = 0
	et = w
	gQ = kj
	eu = kk
	ev = kk
	goto bi
dv:
	sY = *(*int32)(unsafe.Add(a, uint32(es)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(sY)+112))
	if kl == 0 {
		cR = 0
		ns = cR
		nt = w
		nu = gM
		nv = es
		nw = d
		nx = cR
		ny = cR
		nz = er
		nA = cR
		nB = cR
		goto a7
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(w)))
	et = es
	gQ = sZ
	eu = -1
	ev = kl
	goto bi
v:
	ku = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ku {
		goto bj
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kv
	if kv != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bj:
	Fn9580(m, ae)
	a = m.M
	Fn9580(m, ad)
	a = m.M
	s6 = m.G26
	if d == s6 {
		goto bk
	}
	s7 = m.G14
	if d == s7 {
		goto bk
	}
	s8 = m.G5
	if d != s8 {
		goto dw
	}
bk:
	s9 = m.G26
	ky = base.B2i32(d == s9)
dx:
	if ky != 0 {
		goto dy
	}
	kz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kz {
		dC = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kz + 1
	dC = d
	goto q
do:
	ks = m.T0[cS].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if ks != 0 {
		l = ks
		mC = aW
		goto dq
	}
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto v
	}
	s3 = m.G15
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = Fn9624(m, kt, s4)
	a = m.M
	if s5 != 0 {
		goto dz
	}
	gV = 0
	q7 = gV
	q8 = gV
	q9 = gV
	goto aU
bc:
	*(*int32)(unsafe.Add(a, uint32(gT))) = kr + 1
	gU = gT
	goto bd
dp:
	if ko <= aW {
		goto v
	}
	gS = *(*int32)(unsafe.Add(a, uint32(x+16+aW<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < kq {
		gU = gS
		goto bd
	}
	gT = gS
	kr = kq
	goto bc
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dw:
	kw = 0
	kx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kw <= kx {
		ky = kx
		goto dx
	}
	X = d
	Y = e
	Z = 563
	aa = kw
	goto a
dy:
	kA = 565
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[354])))
	af = Fn9595(m, tb)
	a = m.M
	if af == 0 {
		fx = d
		fy = kA
		goto r
	}
	tc = *(*int32)(unsafe.Add(a, uint32(af)+4))
	td = m.G32
	if tc == td {
		goto dA
	}
	gY = 0
	cT = af
	kF = -2147483647
	kG = b6
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gY
	ex = Fn9597(m, cT, kG, kF)
	a = m.M
	Fn9580(m, gY)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kH {
		goto bl
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kI
	if kI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bl:
	if ex == 0 {
		fx = d
		fy = kA
		goto r
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bm:
	te = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if te == 0 {
		goto dC
	}
	tf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(tf)))
	kL = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kL {
		aX = ey
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kL + 1
	aX = ey
bn:
	gZ = 0
	b9 = Fn9685(m, aX, gZ, gZ)
	a = m.M
	if b9 != 0 {
		goto dD
	}
	ez = 0
	rg = ez
	rh = 566
	ri = aX
	rj = ez
	rk = ez
	rl = d
	rm = ez
	rn = gZ
	goto aP
dA:
	gW = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < kB {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = kB + 1
dE:
	kC = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < kC {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = kC + 1
dF:
	kD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kD {
		goto bo
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kE
	if kE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	gY = gX
	cT = gW
	kF = 2
	kG = b + 192
	goto dB
dC:
	kM = 0
	kN = Fn9689(m, d, kM)
	a = m.M
	if kN != 0 {
		aX = kN
		goto bn
	}
	X = d
	Y = e
	Z = 566
	aa = kM
	goto a
dD:
	kO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kO {
		goto bp
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kP
	if kP != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	g0 = 0
	cU = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if cU == 0 {
		dW = d
		dX = e
		dY = 567
		dZ = g0
		d0 = b9
		goto l
	}
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[355])))
	i = Fn9595(m, th)
	a = m.M
	if i == 0 {
		i7 = d
		i8 = e
		i9 = 568
		ja = g0
		jb = b9
		jc = cU
		goto aI
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ti = m.G11
	if kQ == ti {
		goto dG
	}
	tj = m.G13
	if kQ != tj {
		goto dH
	}
dG:
	kR = 0
	kS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kS {
		g1 = kR
		s = e
		eB = kR
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kS + 1
	kT = 0
	g1 = kT
	s = e
	eB = kT
bq:
	eC = 0
	eD = g1
	g = cU
	t = b9
aq:
	R = eC
	aZ = eD
dI:
	if eB != 0 {
		goto dJ
	}
	tl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tm = m.G11
	kV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tl != tm {
		goto dK
	}
	if kV <= aZ {
		goto x
	}
	tn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(tn+aZ<<2)))
	kW = *(*int32)(unsafe.Add(a, uint32(g2)))
	if kW < 1073741824 {
		g4 = g2
		kY = kW
		goto br
	}
	g5 = g2
bs:
	c3 = aZ + 1
	D = g5
dL:
	if R == 0 {
		goto ar
	}
	lY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lY {
		goto ar
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lZ
	if lZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	hh = 0
	l3 = Fn9696(m, t, D)
	a = m.M
	if hh <= l3 {
		goto dM
	}
	hm = 570
	hn = hh
bt:
	mz = hm
	mA = t
	mB = hn
dN:
	c7 = 0
	bk = D
	bl = c7
	bm = s
	bn = e
	bo = mz
	bp = c7
	bq = mA
	br = c7
	bs = mB
	bt = d
	bu = i
	bv = g
	bw = c7
	bx = c7
	goto c
dH:
	eA = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if eA == 0 {
		jd = d
		je = e
		jf = 569
		jg = g0
		jh = b9
		ji = i
		jj = cU
		goto aJ
	}
	tk = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(tk)+112))
	if kU != 0 {
		g1 = -1
		s = eA
		eB = kU
		goto bq
	}
	aY = 0
	ar = aY
	as = aY
	at = eA
	au = e
	av = 569
	aw = aY
	ax = b9
	ay = aY
	az = aY
	aA = d
	aB = i
	aC = cU
	aD = aY
	aE = aY
	goto d
dO:
	l4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l4 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l4 + 1
dP:
	l5 = 571
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 != 0 {
		goto dQ
	}
	eL = 0
	bk = D
	bl = i
	bm = s
	bn = e
	bo = l5
	bp = eL
	bq = t
	br = eL
	bs = hh
	bt = d
	bu = i
	bv = g
	bw = eL
	bx = eL
	goto c
x:
	k1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < k1 {
		goto bu
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = k2
	if k2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k3 + 1
dR:
	tr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	ts = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[356])))
	if a0 == 0 {
		k7 = d
		goto dS
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k4 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = k4 + 1
dT:
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[357])))
	eE = m.Env.PyObject_VectorcallMethod(m, tu, b+192, int32(-2147483647), a0)
	a = m.M
	Fn9580(m, d)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k5 {
		goto bv
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k6
	if k6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	if eE != 0 {
		goto dU
	}
	k7 = 0
dS:
	k8 = 0
	cD = R
	cE = k7
	cF = b
	cG = d
	cH = e
	cI = 574
	cJ = t
	cK = k8
	cL = k8
	cM = i
	cN = g
	goto n
dJ:
	kZ = m.T0[eB].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if kZ != 0 {
		c3 = aZ
		D = kZ
		goto dL
	}
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 == 0 {
		goto x
	}
	to = m.G15
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = Fn9624(m, k0, tp)
	a = m.M
	if tq != 0 {
		goto dV
	}
	ca = 0
	ar = R
	as = ca
	at = s
	au = e
	av = 569
	aw = ca
	ax = t
	ay = ca
	az = ca
	aA = d
	aB = i
	aC = g
	aD = ca
	aE = ca
	goto d
br:
	*(*int32)(unsafe.Add(a, uint32(g4))) = kY + 1
	g5 = g4
	goto bs
dK:
	if kV <= aZ {
		goto x
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s+16+aZ<<2)))
	kX = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < kX {
		g5 = g3
		goto bs
	}
	g4 = g3
	kY = kX
	goto br
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
dU:
	k9 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < k9 {
		goto bw
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = la
	if la != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bw:
	K = 0
	eF = m.Env.PyList_New(m, K)
	a = m.M
	if eF == K {
		cd = K
		ce = K
		cf = K
		cg = K
		ch = K
		ci = K
		cj = K
		goto g
	}
	lb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tv = m.G11
	if lb == tv {
		goto dW
	}
	tw = m.G13
	if lb != tw {
		goto dX
	}
dW:
	lc = 0
	ld = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ld {
		g6 = lc
		y = d
		eH = lc
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ld + 1
	le = 0
	g6 = le
	y = d
	eH = le
bx:
	lg = 0
	a2 = g6
	cV = lg
	cW = lg
dY:
	if eH != 0 {
		goto dZ
	}
	ty = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tz = m.G11
	lh = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ty != tz {
		goto d0
	}
	if lh <= a2 {
		goto y
	}
	tA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(tA+a2<<2)))
	li = *(*int32)(unsafe.Add(a, uint32(g7)))
	if li < 1073741824 {
		g9 = g7
		lk = li
		goto by
	}
	ha = g7
bz:
	j = ha
	lq = a2 + 1
d1:
	lr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tE = m.G13
	if lr == tE {
		goto d2
	}
	tF = m.G11
	if lr != tF {
		goto d3
	}
	ls = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ls != 2 {
		cX = ls
		goto bA
	}
	lt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(lt)))
	lu = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lu {
		lv = lt
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lu + 1
	tG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lv = tG
d4:
	hc = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if lw <= 1073741823 {
		lC = lw
		hf = hc
		lD = eI
		goto bB
	}
	cY = hc
	cZ = eI
bC:
	lE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lE {
		cc = cY
		a3 = cZ
		goto z
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lF
	if lF == 0 {
		lL = j
		lM = cY
		lN = cZ
		goto bD
	}
	cc = cY
	a3 = cZ
z:
	Fn9580(m, cW)
	a = m.M
	Fn9580(m, cV)
	a = m.M
	tR = Fn9735(m, eF, a3)
	a = m.M
	if tR == 0 {
		a2 = lq
		cV = cc
		cW = a3
		goto dY
	}
	eK = 0
	cd = eK
	ce = eK
	cf = y
	cg = cc
	ch = a3
	ci = eK
	cj = eK
g:
	Fn9580(m, ch)
	a = m.M
	Fn9580(m, cg)
	a = m.M
	dG = R
	dH = cd
	dI = eF
	dJ = e
	dK = 575
	dL = ce
	dM = cf
	dN = t
	dO = K
	dP = 0
	dQ = d
	dR = i
	dS = g
	dT = ci
	dU = cj
	goto T
dX:
	ag = 0
	eG = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if eG == ag {
		cd = ag
		ce = ag
		cf = ag
		cg = ag
		ch = ag
		ci = ag
		cj = ag
		goto g
	}
	a1 = 0
	tx = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(tx)+112))
	if lf == a1 {
		cd = a1
		ce = a1
		cf = eG
		cg = a1
		ch = a1
		ci = a1
		cj = a1
		goto g
	}
	g6 = -1
	y = eG
	eH = lf
	goto bx
h:
	lX = 0
	cd = c1
	ce = lX
	cf = y
	cg = cV
	ch = cW
	ci = c2
	cj = lX
	goto g
bE:
	cd = lU
	ce = lV
	cf = y
	cg = cV
	ch = cW
	ci = lW
	cj = cb
	goto g
bF:
	lP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lP {
		goto bG
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ
	if lQ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bG:
	tS = Fn9728(m)
	a = m.M
	if tS != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	lR = m.G1
	if cb != 0 {
		goto d6
	}
	lS = 29282
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR + lS
	tT = m.G34
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, lR+56032, b+80)
	a = m.M
d5:
	lT = 0
	lU = 0
	lV = lT
	lW = lT
	goto bE
y:
	lo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lo {
		goto bH
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lp
	if lp != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bH:
	Fn9580(m, cW)
	a = m.M
	Fn9580(m, cV)
	a = m.M
	hb = 0
	Fn9580(m, hb)
	a = m.M
	eb = R
	ec = b
	ed = eF
	ee = d
	ef = e
	eg = hb
	eh = t
	ei = hb
	ej = i
	ek = g
	goto F
dZ:
	ll = m.T0[eH].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ll != 0 {
		j = ll
		lq = a2
		goto d1
	}
	lm = m.Env.PyErr_Occurred(m)
	a = m.M
	if lm == 0 {
		goto y
	}
	tB = m.G15
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = Fn9624(m, lm, tC)
	a = m.M
	if tD != 0 {
		goto d8
	}
	ln = 0
	c1 = ln
	c2 = ln
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(g9))) = lk + 1
	ha = g9
	goto bz
d0:
	if lh <= a2 {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(y+16+a2<<2)))
	lj = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < lj {
		ha = g8
		goto bz
	}
	g9 = g8
	lk = lj
	goto by
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
bD:
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
	cc = lM
	a3 = lN
	goto z
d3:
	C = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if C != 0 {
		goto d9
	}
	c1 = j
	c2 = 0
	goto h
bB:
	*(*int32)(unsafe.Add(a, uint32(hf))) = lC + 1
	cY = hf
	cZ = lD
	goto bC
ea:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < lA {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = lA + 1
eb:
	he = *(*int32)(unsafe.Add(a, uint32(j)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741824 <= lB {
		cY = he
		cZ = eJ
		goto bC
	}
	lC = lB
	hf = he
	lD = eJ
	goto bB
bA:
	if cX < 3 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tH = m.G1
	tI = m.G34
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, tH+107293, b+48)
	a = m.M
	c1 = j
	c2 = 0
	goto h
d2:
	lx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx == 2 {
		goto ea
	}
	cX = lx
	goto bA
ec:
	hd = 0
	if cX < hd {
		c1 = j
		c2 = hd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cX
	ly = m.G1
	if cX == 1 {
		goto ed
	}
	lz = 29282
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ly + lz
	tL = m.G34
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ly+56032, b+64)
	a = m.M
	c1 = j
	c2 = hd
	goto h
ed:
	lz = 107829
	goto ee
d9:
	lG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lG {
		goto bI
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lH
	if lH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bI:
	tO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(tO)+112))
	cb = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cb == 0 {
		lO = 0
		goto bF
	}
	c0 = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if c0 == 0 {
		lO = 1
		goto bF
	}
	lI = 0
	tP = m.T0[hg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	tQ = Fn9727(m, tP, 2)
	a = m.M
	if !(lI <= tQ) {
		lU = lI
		lV = c0
		lW = C
		goto bE
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lJ {
		cc = c0
		a3 = cb
		goto z
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lK
	if lK != 0 {
		cc = c0
		a3 = cb
		goto z
	}
	lL = C
	lM = c0
	lN = cb
	goto bD
d6:
	lS = 107829
	goto d7
dM:
	if l3 == 0 {
		R = D
		aZ = c3
		goto dI
	}
	goto dO
dQ:
	l6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < l6 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = l6 + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = D
	l7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l7 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l7 + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = g
	tW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	tX = m.G32
	if tW == tX {
		goto eh
	}
	a5 = i
	ah = 0
	eM = -2147483646
	eN = b6
as:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ah
	eO = Fn9597(m, a5, eN, eM)
	a = m.M
	if ah == 0 {
		goto at
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mc {
		goto at
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = md
	if md != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	me = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < me {
		goto bJ
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mf
	if mf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bJ:
	mg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mg {
		goto bK
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mh
	if mh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bK:
	if eO != 0 {
		goto ei
	}
	hm = l5
	hn = 0
	goto bt
eh:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = l8 + 1
ej:
	l9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < l9 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = l9 + 1
ek:
	hi = 3
	hj = b + 192
	ma = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ma {
		a5 = c4
		ah = c5
		eM = hi
		eN = hj
		goto as
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mb
	if mb != 0 {
		a5 = c4
		ah = c5
		eM = hi
		eN = hj
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a5 = c4
	ah = c5
	eM = hi
	eN = hj
	goto as
ei:
	mi = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < mi {
		goto bL
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = mj
	if mj != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bL:
	tY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tY == 0 {
		goto el
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(tZ)))
	mk = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < mk {
		a6 = eP
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = mk + 1
	a6 = eP
bM:
	hk = 0
	c6 = Fn9685(m, a6, hk, hk)
	a = m.M
	if c6 != 0 {
		goto em
	}
	fE = D
	fF = s
	fG = 572
	fH = a6
	fI = t
	fJ = hk
	fK = d
	fL = i
	fM = g
	goto o
el:
	ml = 0
	mm = Fn9689(m, d, ml)
	a = m.M
	if mm != 0 {
		a6 = mm
		goto bM
	}
	hm = 572
	hn = ml
	goto bt
em:
	mn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mn {
		goto bN
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mo
	if mo != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bN:
	mp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mp {
		goto bO
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mq
	if mq != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bO:
	mr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t0 = m.G27
	t1 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[344])))
	if mr != t0 {
		goto en
	}
	hl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hl&1 == 0 {
		goto eo
	}
	t2 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	S = t2
i:
	if S != 0 {
		goto ep
	}
	mz = 573
	mA = c6
	mB = 0
	goto dN
eq:
	mv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if mt != 0 {
		goto er
	}
	mw = mv
es:
	ub = m.Env.PyLong_FromLong(m, mw+-1)
	a = m.M
	S = ub
	goto i
en:
	t8 = m.G25
	if mr != t8 {
		goto et
	}
	wu = *(*float64)(unsafe.Add(a, uint32(g)+8))
	t9 = m.Env.PyFloat_FromDouble(m, base.F64_add(wu, float64(-1)))
	a = m.M
	S = t9
	goto i
eo:
	mt = hl & 2
	mu = int32(uint32(hl) >> 3)
	if mu == 1 {
		goto eq
	}
	if mu != 2 {
		goto eu
	}
	ww = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	wx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	sb = ww<<30 | wx
	if mt != 0 {
		goto ev
	}
	sc = sb
ew:
	t3 = m.Env.PyLong_FromLongLong(m, sc+-1)
	a = m.M
	S = t3
	goto i
eu:
	t4 = m.G27
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+48))
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+4))
	t7 = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, g, ms)
	a = m.M
	S = t7
	goto i
ev:
	sc = 0 - sb
	goto ew
et:
	ua = m.Env.PyNumber_InPlaceSubtract(m, g, ms)
	a = m.M
	S = ua
	goto i
er:
	mw = 0 - mv
	goto es
ep:
	mx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mx {
		eC = D
		eD = c3
		g = S
		t = c6
		goto aq
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = my
	if my != 0 {
		eC = D
		eD = c3
		g = S
		t = c6
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	eC = D
	eD = c3
	g = S
	t = c6
	goto aq
bh:
	m.Env.X_Py_Dealloc(m, mY)
	a = m.M
	L = mX
	N = mZ
	goto w
ds:
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if E != 0 {
		goto ex
	}
	fz = 0
	goto p
bf:
	*(*int32)(unsafe.Add(a, uint32(hr))) = mO + 1
	c9 = mP
	da = hr
	goto bg
ey:
	eR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < mM {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = mM + 1
ez:
	hq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741824 <= mN {
		c9 = eR
		da = hq
		goto bg
	}
	mO = mN
	mP = eR
	hr = hq
	goto bf
be:
	if c8 < 3 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uf = m.G1
	ug = m.G34
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_Format(m, uh, uf+107293, b)
	a = m.M
	fz = 0
	goto p
dr:
	mJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mJ == 2 {
		goto ey
	}
	c8 = mJ
	goto be
eA:
	hp = 0
	if c8 < hp {
		fz = hp
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	mK = m.G1
	if c8 == 1 {
		goto eB
	}
	mL = 29282
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK + mL
	uj = m.G34
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_Format(m, uk, mK+56032, b+16)
	a = m.M
	fz = hp
	goto p
eB:
	mL = 107829
	goto eC
ex:
	mS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mS {
		goto bP
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mT
	if mT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bP:
	um = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(um)+112))
	a7 = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if a7 == 0 {
		q1 = 0
		goto aV
	}
	db = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if db == 0 {
		q1 = 1
		goto aV
	}
	mU = 0
	un = m.T0[hs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	uo = Fn9727(m, un, 2)
	a = m.M
	if !(mU <= uo) {
		fA = db
		fB = mU
		fC = E
		fD = a7
		goto ag
	}
	mV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mV {
		L = a7
		N = db
		goto w
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mW
	if mW != 0 {
		L = a7
		N = db
		goto w
	}
	mX = a7
	mY = E
	mZ = db
	goto bh
du:
	m5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < m5 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = m5 + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = N
	m6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m6 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = m6 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = L
	up = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if up <= hu {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hu + 1
	uq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uq+hu<<2))) = T
	eS = 0
au:
	hw = 0
	if eS == hw {
		ad = L
		ae = N
		aW = mC
		goto dn
	}
	iw = hw
	ix = L
	iy = T
	dD = N
	iz = hw
	iA = m4
	goto af
eF:
	hv = m.Env.PyList_Append(m, d, T)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < m7 {
		eS = hv
		goto au
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = m8
	if m8 != 0 {
		eS = hv
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	eS = hv
	goto au
dd:
	m9 = 0
	c = m.Env.PyList_New(m, m9)
	a = m.M
	if c == 0 {
		i4 = e
		i5 = 579
		i6 = m9
		goto N
	}
	dc = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if dc == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dc
	hx = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = us
	na = b + 192 | 4
	ut = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[352])))
	uu = m.G41
	hy = *(*int32)(unsafe.Add(a, uint32(uu)+4))
	if ut != hy {
		goto eG
	}
	nb = 24
eH:
	ux = m.G41
	nc = *(*int32)(unsafe.Add(a, uint32(ux+nb)))
	if nc == 0 {
		goto bQ
	}
	uy = m.G41
	uz = m.T0[nc].(func(*base.Module, int32, int32, int32, int32) int32)(m, uy, na, -2147483645, 0)
	a = m.M
	ck = uz
eI:
	nd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nd {
		goto bR
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ne
	if ne != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bR:
	if ck == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nf = b + 196
	ng = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[353])))
	hz = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[352])))
	if hz != uC {
		goto eJ
	}
	nh = 24
eK:
	ni = *(*int32)(unsafe.Add(a, uint32(eT+nh)))
	if ni == 0 {
		goto bS
	}
	uF = m.T0[ni].(func(*base.Module, int32, int32, int32, int32) int32)(m, eT, nf, -2147483646, 0)
	a = m.M
	z = uF
eL:
	nj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nj {
		goto bT
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nk
	if nk != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bT:
	if z == 0 {
		goto ah
	}
	nl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	uH = m.G11
	if nl == uH {
		goto eM
	}
	uI = m.G13
	if nl != uI {
		goto eN
	}
eM:
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if nm <= 1073741823 {
		goto eO
	}
	F = z
	eY = 0
	df = 0
	goto s
bQ:
	uA = m.G41
	uB = m.Env.PyObject_VectorcallDict(m, uA, na, int32(-2147483645), int32(0))
	a = m.M
	ck = uB
	goto eI
eG:
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+85)))
	if uv&8 == 0 {
		goto bQ
	}
	uw = *(*int32)(unsafe.Add(a, uint32(hy)+28))
	nb = uw
	goto eH
bS:
	uG = m.Env.PyObject_VectorcallDict(m, eT, nf, int32(-2147483646), int32(0))
	a = m.M
	z = uG
	goto eL
eJ:
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+85)))
	if uD&8 == 0 {
		goto bS
	}
	uE = *(*int32)(unsafe.Add(a, uint32(hz)+28))
	nh = uE
	goto eK
eN:
	np = 579
	nq = 0
	eU = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if eU != 0 {
		goto eP
	}
	dd = 0
	fE = dd
	fF = c
	fG = np
	fH = z
	fI = dd
	fJ = dd
	fK = nq
	fL = dd
	fM = dd
	goto o
eO:
	nn = nm + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	no = 0
	hA = nn
	eV = z
	eW = no
	eX = no
	goto a6
eP:
	uJ = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	if nr != 0 {
		goto dc
	}
	de = 0
	ns = de
	nt = c
	nu = np
	nv = eU
	nw = z
	nx = de
	ny = de
	nz = nq
	nA = de
	nB = de
	goto a7
av:
	if ai == 0 {
		qU = ft
		qV = fu
		dB = aj
		qW = fv
		qX = fw
		goto db
	}
	ir = ft
	dA = ai
	is = fu
	it = aj
	iu = fv
	iv = fw
	goto a4
A:
	qR = 0
	ft = fs
	fu = o
	fv = qR
	fw = qR
	goto av
bU:
	qQ = 0
	ft = qO
	fu = qQ
	fv = qP
	fw = qQ
	goto av
eQ:
	qK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qK {
		goto bV
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qL
	if qL != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bV:
	wl = Fn9728(m)
	a = m.M
	if wl != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qJ
	qM = m.G1
	if bh != 0 {
		goto eS
	}
	qN = 29282
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qM + qN
	wm = m.G34
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_Format(m, wn, qM+56032, b+128)
	a = m.M
eR:
	qO = bh
	qP = 0
	goto bU
t:
	nL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nL {
		goto bW
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nM
	if nM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bW:
	Fn9580(m, ai)
	a = m.M
	Fn9580(m, aj)
	a = m.M
	uR = m.G26
	if c == uR {
		goto bX
	}
	uS = m.G14
	if c == uS {
		goto bX
	}
	uT = m.G5
	if c != uT {
		goto eU
	}
bX:
	uU = m.G26
	nP = base.B2i32(c == uU)
eV:
	if nP != 0 {
		goto eW
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nQ {
		dC = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nQ + 1
	dC = c
	goto q
c1:
	nI = m.T0[df].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if nI != 0 {
		o = nI
		p1 = a8
		goto c3
	}
	nJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nJ == 0 {
		goto t
	}
	uO = m.G15
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn9624(m, nJ, uP)
	a = m.M
	if uQ != 0 {
		goto eX
	}
	nK = 0
	qO = nK
	qP = nK
	goto bU
aX:
	*(*int32)(unsafe.Add(a, uint32(hD))) = nH + 1
	hE = hD
	goto aY
c2:
	if nE <= a8 {
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(F+16+a8<<2)))
	nG = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < nG {
		hE = hC
		goto aY
	}
	nH = nG
	hD = hC
	goto aX
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
eU:
	nN = 0
	nO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if nN <= nO {
		nP = nO
		goto eV
	}
	X = c
	Y = e
	Z = 580
	aa = nN
	goto a
eW:
	nR = 582
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[354])))
	ak = Fn9595(m, uW)
	a = m.M
	if ak == 0 {
		fx = c
		fy = nR
		goto r
	}
	uX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	uY = m.G32
	if uX == uY {
		goto eY
	}
	hH = 0
	dg = ak
	nW = -2147483647
	nX = b6
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hH
	eZ = Fn9597(m, dg, nX, nW)
	a = m.M
	Fn9580(m, hH)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nY {
		goto bY
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nZ
	if nZ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bY:
	if eZ == 0 {
		fx = c
		fy = nR
		goto r
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < n0 {
		goto bZ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = n1
	if n1 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bZ:
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uZ == 0 {
		goto e0
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(u0)))
	n2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < n2 {
		a9 = e0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = n2 + 1
	a9 = e0
b0:
	hI = 0
	cl = Fn9685(m, a9, hI, hI)
	a = m.M
	if cl != 0 {
		goto e1
	}
	U = 0
	ar = U
	as = U
	at = a9
	au = e
	av = 583
	aw = U
	ax = U
	ay = hI
	az = U
	aA = c
	aB = U
	aC = U
	aD = U
	aE = U
	goto d
eY:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < nS {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = nS + 1
e2:
	nT = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nT {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = nT + 1
e3:
	nU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nU {
		goto b1
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nV
	if nV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	hH = hG
	dg = hF
	nW = 2
	nX = b + 192
	goto eZ
e0:
	n3 = 0
	n4 = Fn9689(m, c, n3)
	a = m.M
	if n4 != 0 {
		a9 = n4
		goto b0
	}
	X = c
	Y = e
	Z = 583
	aa = n3
	goto a
e1:
	n5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < n5 {
		goto b2
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = n6
	if n6 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b2:
	hJ = 0
	dh = m.Env.PyNumber_Negative(m, l0)
	a = m.M
	if dh == 0 {
		dW = c
		dX = e
		dY = 584
		dZ = hJ
		d0 = cl
		goto l
	}
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[355])))
	h = Fn9595(m, u2)
	a = m.M
	if h == 0 {
		i7 = c
		i8 = e
		i9 = 585
		ja = hJ
		jb = cl
		jc = dh
		goto aI
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u3 = m.G11
	if n7 == u3 {
		goto e4
	}
	u4 = m.G13
	if n7 != u4 {
		goto e5
	}
e4:
	n8 = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n9 {
		n = e
		hL = n8
		e2 = n8
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n9 + 1
	oa = 0
	n = e
	hL = oa
	e2 = oa
b3:
	oc = 0
	e3 = oc
	f = dh
	e4 = hL
	p = cl
	e5 = oc
aw:
	V = e3
	ba = e4
	O = e5
e6:
	if e2 != 0 {
		goto e7
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u7 = m.G11
	od = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u6 != u7 {
		goto e8
	}
	if od <= ba {
		goto B
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(u8+ba<<2)))
	oe = *(*int32)(unsafe.Add(a, uint32(hM)))
	if oe < 1073741824 {
		og = oe
		hO = hM
		goto b4
	}
	hP = hM
b5:
	do = ba + 1
	v = hP
e9:
	if V == 0 {
		goto ax
	}
	pg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pg {
		goto ax
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ph
	if ph != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	pi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pi {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pi + 1
fa:
	vM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	vN = m.G32
	if vM == vN {
		goto fb
	}
	fh = -2147483647
	an = 0
	be = l2
	fi = b6
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	B = Fn9597(m, be, fi, fh)
	a = m.M
	if an == 0 {
		goto az
	}
	pn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pn {
		goto az
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = po
	if po != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	pp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pp {
		goto b6
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pq
	if pq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
b6:
	if B != 0 {
		goto fc
	}
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 587
	aL = p
	aM = 0
	aN = O
	aO = h
	aP = f
	goto e
e5:
	e1 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if e1 == 0 {
		jd = c
		je = e
		jf = 586
		jg = hJ
		jh = cl
		ji = h
		jj = dh
		goto aJ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(u5)+112))
	if ob != 0 {
		n = e1
		hL = -1
		e2 = ob
		goto b3
	}
	hK = 0
	aF = hK
	aG = e1
	aH = b
	aI = c
	aJ = e
	aK = 586
	aL = cl
	aM = hK
	aN = hK
	aO = h
	aP = dh
	goto e
fd:
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = id
	aL = p
	aM = ie
	aN = B
	aO = h
	aP = f
	goto e
aA:
	goto fd
fe:
	pv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pv {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pv + 1
ff:
	ao = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ao != 0 {
		goto fg
	}
	pw = 0
	ge = v
	gf = n
	gg = b
	gh = c
	gi = e
	gj = 589
	gk = h
	gl = p
	gm = pw
	gn = B
	gp = h
	gq = f
	gr = pw
	goto cJ
B:
	oj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oj {
		goto b7
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ok
	if ok != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b7:
	ol = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ol {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ol + 1
fh:
	vc = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	vd = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[356])))
	if bb == 0 {
		op = c
		goto fi
	}
	om = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < om {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = om + 1
fj:
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[357])))
	e6 = m.Env.PyObject_VectorcallMethod(m, vf, b+192, int32(-2147483647), bb)
	a = m.M
	Fn9580(m, c)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < on {
		goto b8
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oo
	if oo != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b8:
	if e6 != 0 {
		goto fk
	}
	op = 0
fi:
	hQ = 0
	iP = V
	iQ = hQ
	iR = b
	iS = c
	iT = e
	iU = 592
	iV = op
	iW = p
	iX = hQ
	iY = O
	iZ = h
	i0 = f
	i1 = hQ
	goto cI
e7:
	oh = m.T0[e2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if oh != 0 {
		do = ba
		v = oh
		goto e9
	}
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi == 0 {
		goto B
	}
	u9 = m.G15
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = Fn9624(m, oi, va)
	a = m.M
	if vb != 0 {
		goto fl
	}
	aF = V
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 586
	aL = p
	aM = 0
	aN = O
	aO = h
	aP = f
	goto e
b4:
	*(*int32)(unsafe.Add(a, uint32(hO))) = og + 1
	hP = hO
	goto b5
e8:
	if od <= ba {
		goto B
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n+16+ba<<2)))
	of = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < of {
		hP = hN
		goto b5
	}
	og = of
	hO = hN
	goto b4
fl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
fk:
	oq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oq {
		goto b9
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = or
	if or != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b9:
	e7 = 0
	e8 = m.Env.PyList_New(m, e7)
	a = m.M
	if e8 == e7 {
		goto ca
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vg = m.G11
	if os == vg {
		goto fm
	}
	vh = m.G13
	if os != vh {
		goto fn
	}
fm:
	ot = 0
	ou = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ou {
		hR = ot
		u = c
		fa = ot
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ou + 1
	ov = 0
	hR = ov
	u = c
	fa = ov
cb:
	hS = 0
	bc = hR
	cm = hS
	cn = hS
	co = hS
fo:
	if fa != 0 {
		goto fp
	}
	vj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vk = m.G11
	ox = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if vj != vk {
		goto fq
	}
	if ox <= bc {
		goto C
	}
	vl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(vl+bc<<2)))
	oy = *(*int32)(unsafe.Add(a, uint32(hT)))
	if oy < 1073741824 {
		hV = hT
		oA = oy
		goto cc
	}
	hW = hT
cd:
	oG = bc + 1
	k = hW
fr:
	oH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vp = m.G13
	if oH == vp {
		goto fs
	}
	vq = m.G11
	if oH != vq {
		goto ft
	}
	oI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oI != 3 {
		di = oI
		goto ce
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oK = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < oK {
		hY = oJ
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = oK + 1
	vr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hY = vr
fu:
	fc = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < oL {
		oM = hY
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = oL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	oM = vs
fv:
	hZ = *(*int32)(unsafe.Add(a, uint32(oM)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if oN <= 1073741823 {
		h2 = hZ
		oU = oN
		oV = fb
		oW = fc
		goto cf
	}
	dj = hZ
	dk = fb
	dl = fc
cg:
	oX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oX {
		bd = dj
		cr = dk
		cs = dl
		goto D
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oY
	if oY == 0 {
		o5 = dj
		o6 = k
		o7 = dk
		o8 = dl
		goto ch
	}
	bd = dj
	cr = dk
	cs = dl
D:
	Fn9580(m, cn)
	a = m.M
	Fn9580(m, co)
	a = m.M
	Fn9580(m, cm)
	a = m.M
	vG = Fn9735(m, e8, bd)
	a = m.M
	if vG == 0 {
		bc = oG
		cm = bd
		cn = cr
		co = cs
		goto fo
	}
	dn = 0
	ct = u
	cu = dn
	cv = dn
	cw = cs
	cx = dn
	cy = bd
	cz = cr
	cA = dn
	cB = dn
j:
	Fn9580(m, cy)
	a = m.M
	Fn9580(m, cz)
	a = m.M
	Fn9580(m, cw)
	a = m.M
	dG = V
	dH = e8
	dI = ct
	dJ = e
	dK = 593
	dL = cu
	dM = cv
	dN = p
	dO = cx
	dP = O
	dQ = c
	dR = h
	dS = f
	dT = cA
	dU = cB
	goto T
ca:
	am = 0
	ct = am
	cu = am
	cv = am
	cw = am
	cx = e7
	cy = am
	cz = am
	cA = am
	cB = am
	goto j
fn:
	e9 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e9 == 0 {
		goto ca
	}
	al = 0
	vi = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(vi)+112))
	if ow == al {
		ct = e9
		cu = al
		cv = al
		cw = al
		cx = e7
		cy = al
		cz = al
		cA = al
		cB = al
		goto j
	}
	hR = -1
	u = e9
	fa = ow
	goto cb
ci:
	pf = 0
	ct = u
	cu = pc
	cv = pf
	cw = co
	cx = pd
	cy = cm
	cz = cn
	cA = pe
	cB = pf
	goto j
E:
	pc = k
	pd = fg
	pe = 0
	goto ci
aB:
	o9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o9 {
		goto cj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = pa
	if pa != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cj:
	vH = Fn9728(m)
	a = m.M
	if vH != 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h4
	vI = m.G1
	vJ = m.G34
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = m.Env.PyErr_Format(m, vK, vI+56032, b+176)
	a = m.M
fw:
	pb = 0
	ct = u
	cu = pb
	cv = h5
	cw = co
	cx = 0
	cy = cm
	cz = cn
	cA = cp
	cB = pb
	goto j
C:
	oD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oD {
		goto ck
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oE
	if oE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ck:
	Fn9580(m, cm)
	a = m.M
	Fn9580(m, cn)
	a = m.M
	Fn9580(m, co)
	a = m.M
	oF = 0
	Fn9580(m, oF)
	a = m.M
	eb = V
	ec = b
	ed = e8
	ee = c
	ef = e
	eg = oF
	eh = p
	ei = O
	ej = h
	ek = f
	goto F
fp:
	oB = m.T0[fa].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if oB != 0 {
		oG = bc
		k = oB
		goto fr
	}
	oC = m.Env.PyErr_Occurred(m)
	a = m.M
	if oC == 0 {
		goto C
	}
	vm = m.G15
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = Fn9624(m, oC, vn)
	a = m.M
	if vo != 0 {
		goto fx
	}
	hX = 0
	pc = hX
	pd = hX
	pe = hX
	goto ci
cc:
	*(*int32)(unsafe.Add(a, uint32(hV))) = oA + 1
	hW = hV
	goto cd
fq:
	if ox <= bc {
		goto C
	}
	hU = *(*int32)(unsafe.Add(a, uint32(u+16+bc<<2)))
	oz = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < oz {
		hW = hU
		goto cd
	}
	hV = hU
	oA = oz
	goto cc
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ch:
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	bd = o5
	cr = o7
	cs = o8
	goto D
ft:
	A = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if A != 0 {
		goto fy
	}
	fg = 0
	goto E
cf:
	*(*int32)(unsafe.Add(a, uint32(h2))) = oU + 1
	dj = h2
	dk = oV
	dl = oW
	goto cg
fz:
	fd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < oR {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = oR + 1
fA:
	fe = *(*int32)(unsafe.Add(a, uint32(k)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < oS {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = oS + 1
fB:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	oT = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741824 <= oT {
		dj = h1
		dk = fd
		dl = fe
		goto cg
	}
	h2 = h1
	oU = oT
	oV = fd
	oW = fe
	goto cf
ce:
	if di < 4 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	vt = m.G1
	vu = m.G34
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+107293, b+144)
	a = m.M
	fg = 0
	goto E
fs:
	oO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oO == 3 {
		goto fz
	}
	di = oO
	goto ce
fC:
	h0 = 0
	if di < h0 {
		fg = h0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	oP = m.G1
	if di == 1 {
		goto fD
	}
	oQ = 29282
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oP + oQ
	vx = m.G34
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, oP+56032, b+160)
	a = m.M
	fg = h0
	goto E
fD:
	oQ = 107829
	goto fE
fy:
	oZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oZ {
		goto cl
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o0
	if o0 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cl:
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(vB)+112))
	cp = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cp == 0 {
		o1 = 0
		h3 = o1
		h4 = vA + 29282
		h5 = o1
		goto aB
	}
	vC = m.G1
	cq = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cq == 0 {
		h3 = 1
		h4 = vC + 107829
		h5 = 0
		goto aB
	}
	vD = m.G1
	dm = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dm == 0 {
		h3 = 2
		h4 = vD + 29282
		h5 = cq
		goto aB
	}
	o2 = 0
	vE = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	vF = Fn9727(m, vE, 3)
	a = m.M
	if !(o2 <= vF) {
		ct = u
		cu = o2
		cv = cq
		cw = co
		cx = A
		cy = cm
		cz = cn
		cA = cp
		cB = dm
		goto j
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < o3 {
		bd = dm
		cr = cp
		cs = cq
		goto D
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = o4
	if o4 != 0 {
		bd = dm
		cr = cp
		cs = cq
		goto D
	}
	o5 = dm
	o6 = A
	o7 = cp
	o8 = cq
	goto ch
fb:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	pj = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pj {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = pj + 1
fF:
	pk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pk {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = pk + 1
fG:
	h6 = 2
	h7 = b + 192
	pl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pl {
		fh = h6
		an = dq
		be = dp
		fi = h7
		goto ay
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pm
	if pm != 0 {
		fh = h6
		an = dq
		be = dp
		fi = h7
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	fh = h6
	an = dq
	be = dp
	fi = h7
	goto ay
fc:
	if O == 0 {
		goto aC
	}
	pr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pr {
		goto aC
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ps
	if ps != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	pt = 0
	pu = Fn9696(m, p, B)
	a = m.M
	if !(pt <= pu) {
		id = 588
		ie = pt
		goto aA
	}
	if pu == 0 {
		V = v
		ba = do
		O = B
		goto e6
	}
	goto fe
fg:
	px = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < px {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = px + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = B
	py = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < py {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = py + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = f
	pz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pz {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = pz + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = v
	vO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	vP = m.G32
	if vO == vP {
		goto fK
	}
	bf = h
	ap = 0
	fj = -2147483646
	fk = b6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ap
	fl = Fn9597(m, bf, fk, fj)
	a = m.M
	if ap == 0 {
		goto aE
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pE {
		goto aE
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pF
	if pF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	pG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pG {
		goto cm
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pH
	if pH != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cm:
	pI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pI {
		goto cn
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pJ
	if pJ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cn:
	if fl != 0 {
		goto fL
	}
	id = 589
	ie = 0
	goto aA
fK:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < pA {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = pA + 1
fM:
	pB = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pB {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = pB + 1
fN:
	h8 = 3
	h9 = b + 192
	pC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pC {
		bf = dr
		ap = ds
		fj = h8
		fk = h9
		goto aD
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pD
	if pD != 0 {
		bf = dr
		ap = ds
		fj = h8
		fk = h9
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = dr
	ap = ds
	fj = h8
	fk = h9
	goto aD
fL:
	pK = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pK {
		goto co
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pL
	if pL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
co:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if vQ == 0 {
		goto fO
	}
	vR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(vR)))
	pM = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pM {
		bg = fm
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = pM + 1
	bg = fm
cp:
	ia = 0
	dt = Fn9685(m, bg, ia, ia)
	a = m.M
	if dt != 0 {
		goto fP
	}
	ib = 0
	ar = v
	as = n
	at = bg
	au = e
	av = 590
	aw = ib
	ax = p
	ay = ia
	az = B
	aA = c
	aB = h
	aC = f
	aD = ib
	aE = ib
	goto d
fO:
	pN = 0
	pO = Fn9689(m, c, pN)
	a = m.M
	if pO != 0 {
		bg = pO
		goto cp
	}
	id = 590
	ie = pN
	goto aA
fP:
	pP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pP {
		goto cq
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pQ
	if pQ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cq:
	pR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pR {
		goto cr
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pS
	if pS != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cr:
	pT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vS = m.G27
	vT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[344])))
	if pT != vS {
		goto fQ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ic&1 == 0 {
		goto fR
	}
	vU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	W = vU
k:
	if W != 0 {
		goto fS
	}
	aF = v
	aG = n
	aH = b
	aI = c
	aJ = e
	aK = 591
	aL = dt
	aM = 0
	aN = B
	aO = h
	aP = f
	goto e
fT:
	pX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if pV != 0 {
		goto fU
	}
	pY = pX
fV:
	v3 = m.Env.PyLong_FromLong(m, pY+-1)
	a = m.M
	W = v3
	goto k
fQ:
	v0 = m.G25
	if pT != v0 {
		goto fW
	}
	wv = *(*float64)(unsafe.Add(a, uint32(f)+8))
	v1 = m.Env.PyFloat_FromDouble(m, base.F64_add(wv, float64(-1)))
	a = m.M
	W = v1
	goto k
fR:
	pV = ic & 2
	pW = int32(uint32(ic) >> 3)
	if pW == 1 {
		goto fT
	}
	if pW != 2 {
		goto fX
	}
	wy = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	wz = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	sd = wy<<30 | wz
	if pV != 0 {
		goto fY
	}
	se = sd
fZ:
	vV = m.Env.PyLong_FromLongLong(m, se+-1)
	a = m.M
	W = vV
	goto k
fX:
	vW = m.G27
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+48))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+4))
	vZ = m.T0[vY].(func(*base.Module, int32, int32) int32)(m, f, pU)
	a = m.M
	W = vZ
	goto k
fY:
	se = 0 - sd
	goto fZ
fW:
	v2 = m.Env.PyNumber_InPlaceSubtract(m, f, pU)
	a = m.M
	W = v2
	goto k
fU:
	pY = 0 - pX
	goto fV
fS:
	pZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pZ {
		e3 = v
		f = W
		e4 = do
		p = dt
		e5 = B
		goto aw
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p0
	if p0 != 0 {
		e3 = v
		f = W
		e4 = do
		p = dt
		e5 = B
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e3 = v
	f = W
	e4 = do
	p = dt
	e5 = B
	goto aw
cs:
	goto eQ
a2:
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
	I = qm
	P = qo
	goto u
c5:
	G = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if G != 0 {
		goto f0
	}
	fs = 0
	goto A
a0:
	*(*int32)(unsafe.Add(a, uint32(ij))) = qd + 1
	dv = ij
	dw = qe
	goto a1
f1:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	qb = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < qb {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = qb + 1
f2:
	ii = *(*int32)(unsafe.Add(a, uint32(o)+20))
	qc = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741824 <= qc {
		dv = ii
		dw = fo
		goto a1
	}
	qd = qc
	ij = ii
	qe = fo
	goto a0
aZ:
	if du < 3 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	v7 = m.G1
	v8 = m.G34
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_Format(m, v9, v7+107293, b+96)
	a = m.M
	fs = 0
	goto A
c4:
	p8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p8 == 2 {
		goto f1
	}
	du = p8
	goto aZ
f3:
	ih = 0
	if du < ih {
		fs = ih
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = du
	p9 = m.G1
	if du == 1 {
		goto f4
	}
	qa = 29282
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p9 + qa
	wb = m.G34
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_Format(m, wc, p9+56032, b+112)
	a = m.M
	fs = ih
	goto A
f4:
	qa = 107829
	goto f5
f0:
	qh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qh {
		goto ct
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qi
	if qi != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ct:
	we = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(we)+112))
	bh = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bh == 0 {
		qJ = 0
		goto cs
	}
	dx = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if dx == 0 {
		qJ = 1
		goto cs
	}
	qj = 0
	wf = m.T0[ik].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	wg = Fn9727(m, wf, 2)
	a = m.M
	if !(qj <= wg) {
		ft = bh
		fu = qj
		fv = dx
		fw = G
		goto av
	}
	qk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qk {
		I = dx
		P = bh
		goto u
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ql
	if ql != 0 {
		I = dx
		P = bh
		goto u
	}
	qm = dx
	qn = G
	qo = bh
	goto a2
c8:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	qu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qu {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = qu + 1
f6:
	qv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < qv {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = qv + 1
f7:
	il = 2
	im = b + 192
	qw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < qw {
		aq = dz
		fp = il
		fq = im
		bi = dy
		goto ak
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = qx
	if qx != 0 {
		aq = dz
		fp = il
		fq = im
		bi = dy
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aq = dz
	fp = il
	fq = im
	bi = dy
	goto ak
f8:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = in
	qF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qF {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = qF + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = P
	qG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qG {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = qG + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = I
	wj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if wj <= io {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = io + 1
	wk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(wk+io<<2))) = Q
	fr = 0
aF:
	iq = 0
	if fr == iq {
		ai = I
		a8 = p1
		aj = P
		goto c0
	}
	ir = Q
	dA = I
	is = iq
	it = P
	iu = iq
	iv = qC
	goto a4
c9:
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto f8
	}
	qD = in
	goto da
gb:
	ip = m.Env.PyList_Append(m, c, Q)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qH {
		fr = ip
		goto aF
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qI
	if qI != 0 {
		fr = ip
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	fr = ip
	goto aF
eS:
	qN = 107829
	goto eT
cY:
	q5 = 107829
	goto cZ
ae:
	iG = iB
	iH = iC
	iI = rc
	iJ = x
	iK = d
	iL = iF
	iM = iD
	iN = iE
	goto ad
}
