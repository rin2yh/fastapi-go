//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p33"
	"unsafe"
)

func Fn1337(m *base.Module, l0 int32) int32 {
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
	c = Fn1001(m, a9, eo, ep)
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
	mQ = m.G34
	mR = m.G33
	ev = base.B2i32(d == mR) | (base.B2i32(d == mQ) | base.B2i32(d == mP))
	if ev != 1 {
		goto cs
	}
	mS = m.G33
	ex = base.B2i32(d == mS)
ct:
	if ex == 0 {
		goto ab
	}
	ey = 1710
	c6 = 0
	w = Fn1176(m, d, c6, c6)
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
	mW = m.G15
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
	aJ = Fn1176(m, d, c8, c8)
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
	Fn1009(m, my+54946, j, my+2354)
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
	mK = m.G8
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, ei, mL)
	a = m.M
	if mM == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ej = Fn1012(m, c3)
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
	sV = Fn1263(m)
	a = m.M
	if sV != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mj
	mm = m.G1
	if aV != 0 {
		goto cH
	}
	mn = 26280
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mm + mn
	sW = m.G39
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, mm+49410, b+272)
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
	sQ = m.G22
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
	lU = 26280
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lT + lU
	sJ = m.G39
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_Format(m, sK, lT+49410, b+256)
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
	v = Fn1001(m, bV, lD, lC)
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
	so = m.G22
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
	sv = m.G26
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, su+62991, b+288)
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
	nA = m.G33
	fk = base.B2i32(d == nA)
c4:
	if fk == 0 {
		goto az
	}
	cl = 0
	y = Fn1176(m, d, cl, cl)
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
	eH = Fn1191(m, m6)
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
	aL = Fn1176(m, d, eU, eU)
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
	m9 = m.G8
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eM, na)
	a = m.M
	if nb == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	eN = Fn1012(m, c9)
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
	ne = m.G8
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_GivenExceptionMatches(m, eX, nf)
	a = m.M
	if ng == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eY = Fn1012(m, da)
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
	x = Fn1176(m, d, e9, e9)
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
	nj = m.G8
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
	e8 = Fn1012(m, db)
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
	np = m.G15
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
	fi = Fn1191(m, nz)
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
	oc = m.G22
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
	oo = m.G26
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, on+62991, b+16)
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
	av = Fn998(m, nQ)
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
	nE = m.G15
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
	fs = Fn1191(m, nO)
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
	Fn975(m, cn)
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
	nY = m.G15
	if fB == nY {
		goto dZ
	}
	nZ = m.G5
	if aw != nZ {
		fC = m.G1
		n0 = *(*int32)(unsafe.Add(a, uint32(fB)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fC + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = n0
		n1 = m.G26
		n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
		n3 = m.Env.PyErr_Format(m, n2, fC+26051, b)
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
	bk = Fn1001(m, bj, fI, fH)
	a = m.M
	Fn975(m, dg)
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
	Fn1044(m, bk, fN, fN)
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
	n8 = m.G8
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
	fT = Fn1012(m, dh)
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
	oj = m.G8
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
	f4 = Fn1012(m, dj)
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
	s = Fn1001(m, bo, ge, gd)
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
	ov = m.G16
	if gl == ov {
		goto ec
	}
	ow = m.G22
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
	oJ = m.G22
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
	oO = m.G33
	if q == oO {
		goto a3
	}
	oP = m.G34
	if q == oP {
		goto a3
	}
	oQ = m.G5
	if q != oQ {
		goto eh
	}
a3:
	oR = m.G33
	gU = base.B2i32(q == oR)
ei:
	if gU == 0 {
		dQ = q
		dR = n
		goto R
	}
	dr = 0
	z = Fn1176(m, q, dr, dr)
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
	oV = m.G15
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
	pc = m.G22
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
	pj = m.G26
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, pi+62991, b+64)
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
	se = Fn1263(m)
	a = m.M
	if se != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k9
	lc = m.G1
	if aN != 0 {
		goto ev
	}
	ld = 26280
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lc + ld
	sf = m.G39
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_Format(m, sg, lc+49410, b+224)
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
	oz = m.G39
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+98481, b+192)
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
	gv = 26280
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gu + gv
	oC = m.G39
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, gu+49410, b+208)
	a = m.M
	D = d
	E = s
	F = 0
	G = dn
	H = e
	I = gt
	goto b
eC:
	gv = 99017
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
	oH = Fn1266(m, oG, 2)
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
	q5 = m.G33
	if k == q5 {
		goto bg
	}
	q6 = m.G34
	if k == q6 {
		goto bg
	}
	q7 = m.G5
	if k != q7 {
		goto eE
	}
bg:
	q8 = m.G33
	jY = base.B2i32(k == q8)
eF:
	if jY != 0 {
		goto eG
	}
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[8])))
	az = Fn998(m, ra)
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
	q1 = Fn1263(m)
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
	jO = 26280
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jN + jO
	q2 = m.G39
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jN+49410, b+176)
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
	qX = Fn1263(m)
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
	g3 = Fn1191(m, o5)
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
	o8 = m.G8
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, g8, o9)
	a = m.M
	if pa == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	g9 = Fn1012(m, dt)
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
	po = m.G33
	if p == po {
		goto bt
	}
	pp = m.G34
	if p == pp {
		goto bt
	}
	pq = m.G5
	if p != pq {
		goto eU
	}
bt:
	pr = m.G33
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
	aO = Fn1176(m, p, ho, ho)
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
	pu = m.G8
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hr, pv)
	a = m.M
	if pw == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eZ:
	hs = Fn1012(m, dv)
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
	pX = m.G33
	if o == pX {
		goto bx
	}
	pY = m.G34
	if o == pY {
		goto bx
	}
	pZ = m.G5
	if o != pZ {
		goto e2
	}
bx:
	p0 = m.G33
	im = base.B2i32(o == p0)
e3:
	if im == 0 {
		dQ = o
		dR = r
		goto R
	}
	in = 0
	A = Fn1176(m, o, in, in)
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
	t = Fn1001(m, by, hI, hH)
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
	pE = m.G16
	if hN == pE {
		goto e8
	}
	pF = m.G22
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
	pS = m.G22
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
	pz = m.G8
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, hB, pA)
	a = m.M
	if pB == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fd:
	hC = Fn1012(m, dw)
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
	pI = m.G39
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_Format(m, pJ, pH+98481, b+144)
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
	hW = 26280
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV + hW
	pL = m.G39
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, hV+49410, b+160)
	a = m.M
	aQ = p
	aR = t
	aS = hU
	aT = n
	aU = dA
	goto f
fl:
	hW = 99017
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
	pQ = Fn1266(m, pP, 2)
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
	p4 = m.G15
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
	ql = m.G22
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
	qx = m.G26
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+62991, b+80)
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
	iw = Fn1191(m, qe)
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
	qh = m.G8
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iB, qi)
	a = m.M
	if qj == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	iC = Fn1012(m, dF)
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
	qs = m.G8
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, iM, qt)
	a = m.M
	if qu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fI:
	iN = Fn1012(m, dH)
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
	u = Fn1001(m, bI, iX, iW)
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
	qE = m.G16
	if i4 == qE {
		goto fM
	}
	qF = m.G22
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
	qS = m.G22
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
	qI = m.G39
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, qH+98481, b+96)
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
	jd = 26280
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jc + jd
	qL = m.G39
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, jc+49410, b+112)
	a = m.M
	aQ = o
	aR = u
	aS = jb
	aT = r
	aU = dL
	goto f
fZ:
	jd = 99017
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
	qQ = Fn1266(m, qP, 2)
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
	jG = 26280
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jF + jG
	qY = m.G39
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, jF+49410, b+128)
	a = m.M
	cJ = o
	cK = dP
	cL = ay
	cM = jE
	cN = r
	goto v
f1:
	jG = 99017
	goto f2
eI:
	jO = 99017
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
	B = Fn1176(m, k, dV, dV)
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
	bO = Fn1001(m, bN, j9, j8)
	a = m.M
	Fn975(m, dU)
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
	Fn1044(m, bO, kc, kc)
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
	aA = Fn998(m, ry)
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
	rm = m.G15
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
	kn = Fn1191(m, rw)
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
	rW = m.Env.Py_EnterRecursiveCall(m, rV+12836)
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
	Fn975(m, cQ)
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
	rG = m.G15
	if kw == rG {
		goto gB
	}
	rH = m.G5
	if aB != rH {
		kx = m.G1
		rI = *(*int32)(unsafe.Add(a, uint32(kw)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
		rJ = m.G26
		rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
		rL = m.Env.PyErr_Format(m, rK, kx+26051, b+48)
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
	bS = Fn1001(m, bR, kD, kC)
	a = m.M
	Fn975(m, d0)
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
	Fn1044(m, bS, kI, kI)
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
	rQ = m.G8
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
	kO = Fn1012(m, d1)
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
	r2 = m.G22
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
	r9 = m.G26
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_Format(m, sa, r8+62991, b+32)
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
	rZ = m.G28
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	m.Env.PyErr_SetString(m, r0, rY+47128)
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
	ld = 99017
	goto ew
cX:
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj == 0 {
		goto cj
	}
	sk = m.G8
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
	lk = Fn1012(m, d6)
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
	sC = m.G16
	if lI == sC {
		goto gP
	}
	sD = m.G22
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
	sG = m.G39
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	sI = m.Env.PyErr_Format(m, sH, sF+98481, b+240)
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
	lU = 99017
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
	sO = Fn1266(m, sN, 2)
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
	mn = 99017
	goto cI
}
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, n4, b, fd, n5, fe, n6, ff, n7, n8, O, n9, fg, oa, ob, fh int32
	var fi, fj, oc, ce, fk, bD, od, oe, fl, cf, of, c0, cg, ch, ci, fm int32
	var cj, f, bE, fn, n, j, fo, aC, fp, fq, fr, aD, aE, aF, P, aa int32
	var fs, ft, fu, fv, fw, aL, c1, aM, c2, r, u, v, w, aN, og, oh int32
	var fx, oi, c3, fy, c4, fz, c5, fA, ck, c6, fB, oj, ok, ol, om, fC int32
	var fD, fE, fF, fG, fH, o, cl, fI, on, oo, fJ, fK, c7, fL, op, fM int32
	var c8, fN, fO, bF, fP, oq, or, os, ot, c9, da, fQ, ou, ov, ow, db int32
	var fR, dc, fS, fT, fU, ox, oy, Q, fV, fW, dd, oz, de, bi, fX, fY int32
	var fZ, f0, oA, df, oB, oC, f1, oD, oE, f2, f3, f4, h, f5, f6, f7 int32
	var i, f8, f9, dg, oF, ga, ag, gb, gc, oG, oH, ab, gd, dh, ge, gf int32
	var gg, oI, gh, gi, oJ, oK, R, gj, di, gk, gl, gm, bG, gn, oL, gp int32
	var oM, oN, oO, oP, oQ, gq, gr, dj, gs, oR, oS, oT, gt, gu, gv, bj int32
	var oU, gw, oV, bk, gx, gy, dk, oW, oX, gz, gA, gB, gC, gD, oY, dl int32
	var gE, oZ, o0, ac, gF, gG, bH, bI, bJ, o1, dm, aX, o2, gH, dn, gI int32
	var do, gJ, o3, aY, x, y, gK, o4, o5, bl, gL, gM, o6, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, o7, aO, gW, gX, gY, o8, dp, o9, bK, gZ int32
	var dq, cm, g0, g1, dr, pa, g2, pb, g3, aZ, a0, a1, aP, pc, g4, pd int32
	var pe, pf, pg, ph, ds, pi, g5, dt, g6, pj, g7, du, g8, pk, pl, dv int32
	var dw, pm, dx, pn, bL, g9, ha, po, pp, pq, pr, ps, hb, hc, pt, pu int32
	var pv, pw, px, hd, he, aG, py, hf, pz, hg, pA, pB, aH, pC, dy, hh int32
	var hi, pD, pE, dz, dA, hj, hk, hl, hm, bm, hn, ho, bM, ah, hp, hq int32
	var hr, hs, pF, ht, pG, pH, pI, pJ, pK, hu, hv, hw, hx, hy, pL, dB int32
	var hz, pM, pN, cn, hA, hB, pO, dC, hC, pP, pQ, co, hD, hE, pR, dD int32
	var hF, pS, pT, cp, hG, hH, hI, hJ, hK, s, t, cq, hL, hM, hN, cr int32
	var hO, hP, hQ, cs, hR, hS, hT, ct, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var pU, dE, pV, bN, h2, h3, pW, pX, pY, h4, pZ, dF, p0, a2, p1, h5 int32
	var p2, h6, p3, p4, z, p5, h7, h8, h9, ia, ib, ic, p6, aQ, id, p7 int32
	var p8, aR, ie, ig, ih, ii, ij, ik, il, p9, im, in, qa, bn, io, qb int32
	var qc, aS, ip, iq, qd, ir, qe, qf, dG, qg, qh, qi, qj, is, it, iu int32
	var dH, bO, bP, cu, cv, cw, cx, iv, cy, iw, ix, iy, iz, iA, iB, iC int32
	var aI, qk, ql, cz, dI, iD, iE, iF, iG, bQ, iH, iI, iJ, qm, cA, iK int32
	var iL, iM, iN, qn, iO, bR, iP, qo, qp, a3, iQ, iR, iS, iT, iU, qq int32
	var iV, qr, qs, dJ, qt, qu, qv, qw, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var dK, dL, dM, dN, dO, dP, bo, bp, p, aT, S, T, bq, qx, dQ, qy int32
	var i4, i5, i6, aU, qz, i7, q, qA, qB, dR, i8, qC, bS, dS, i9, dT int32
	var ja, jb, jc, jd, bT, je, dU, dV, dW, qD, qE, dX, jf, qF, qG, qH int32
	var qI, dY, qJ, jg, qK, qL, qM, bU, jh, ji, aJ, a4, jj, jk, jl, br int32
	var qN, cB, jm, qO, bs, jn, jo, bt, qP, jp, jq, dZ, qQ, qR, jr, js int32
	var qS, d0, jt, d1, qT, qU, bV, ju, d2, jv, jw, jx, jy, qV, ai, d3 int32
	var qW, qX, jz, cC, jA, qY, qZ, jB, q0, jC, q1, jD, cD, jE, jF, jG int32
	var jH, q2, d4, jI, q3, q4, d5, jJ, jK, jL, q5, d6, d7, jM, jN, U int32
	var e, ad, aj, ae, ak, al, c, V, q6, q7, q8, q9, ra, jO, jP, jQ int32
	var rb, cE, jR, rc, rd, jS, d8, re, bW, rf, jT, jU, jV, cF, rg, jW int32
	var cG, rh, ri, rj, rk, jX, rl, jY, rm, g, jZ, j0, j1, rn, ro, bu int32
	var d9, j2, j3, j4, rp, rq, rr, rs, rt, ru, rv, rw, j5, j6, rx, a5 int32
	var ry, j7, rz, bX, j8, j9, ka, ea, kb, kc, kd, rA, eb, ke, rB, rC int32
	var kf, kg, kh, A, B, rD, ki, kj, rE, rF, kk, ec, rG, kl, km, rH int32
	var rI, rJ, rK, rL, rM, rN, rO, kn, ko, rP, W, rQ, kp, kq, kr, ks int32
	var kt, X, ku, kv, kw, ed, kx, ky, kz, ee, ef, rR, a6, d, kA, a7 int32
	var kB, bY, rS, k, kC, kD, rT, eg, kE, kF, kG, kH, rU, eh, rV, bZ int32
	var kI, kJ, rW, rX, rY, rZ, r0, kK, kL, aK, r1, kM, r2, kN, r3, r4 int32
	var C, r5, kO, kP, kQ, kR, kS, r6, a8, kT, r7, r8, l, kU, kV, kW int32
	var kX, kY, kZ, k0, r9, k1, k2, ei, sa, ej, k3, bv, sb, sc, aV, k4 int32
	var k5, k6, k7, sd, se, k8, ek, sf, k9, la, sg, sh, si, sj, sk, sl int32
	var sm, sn, so, bw, lb, sp, sq, Y, lc, ld, sr, el, le, ss, st, em int32
	var su, sv, sw, sx, sy, sz, lf, cH, lg, sA, sB, lh, sC, li, sD, lj int32
	var cI, lk, ll, lm, ln, sE, en, lo, sF, sG, aW, lp, lq, lr, sH, sI int32
	var bx, eo, ls, lt, lu, sJ, sK, sL, sM, sN, sO, sP, sQ, lv, lw, sR int32
	var a9, sS, ep, lx, ly, sT, ba, lz, lA, lB, lC, eq, sU, lD, b0, sV int32
	var Z, lE, lF, sW, lG, sX, sY, sZ, s0, s1, cJ, s2, lH, lI, lJ, lK int32
	var lL, lM, lN, s3, s4, s5, s6, s7, lO, lP, lQ, by, s8, lR, lS, s9 int32
	var bz, lT, lU, er, ta, tb, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, mc, md, am, tc, me, mf, mg, es, et, td, cK, cL, cM int32
	var cN, te, tf, tg, th, ti, mh, mi, mj, eu, tj, mk, ml, mm, mn, mo int32
	var mp, mq, bA, bB, bC, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, ev, ew, ex, ey, ez int32
	var eA, cO, cP, cQ, cR, mN, mO, mP, mQ, mR, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, mS, e2, e3, D, E, F, G, mT, mU, mV, cS int32
	var cT, cU, cV, cW, mW, mX, mY, mZ, bb, bc, bd, be, bf, m0, e4, e5 int32
	var e6, e7, e8, e9, fa, bg, bh, fb, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, af, an, H, ao, ap, aq, I, ar, J, K, L int32
	var N, as, at, au, av, aw, ax, ay, az, aA, aB, cX, ne, nf, ng, nh int32
	var cY, ni, nj, cZ, nk, nl, nm, nn, no, np, nq, nr, ns, nt, tk, nu int32
	var b1, nv, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV int32
	var tl, tm, nW, nX, tn, to, nY, nZ, tp, tq, n0, n1, tr, ts, n2, n3 int64
	var tt, tu, tv, tw float64
	_, _, _, _, _, _, _, _ = os, ow, oT, qj, qw, sx, s1, ti
	fc = 0
	n4 = m.G0
	b = n4 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fd {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fd + 1
cc:
	n5 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[20])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if ff == 0 {
		goto cd
	}
	n7 = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, l0, fe)
	a = m.M
	O = n7
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	n9 = m.G1
	if O != 0 {
		goto cf
	}
	fk = n9 + 2354
cg:
	bD = 0
	m7 = fk
	m8 = bD
	m9 = 3158
	na = bD
	nb = bD
	nc = bD
	nd = bD
ch:
	af = 0
	an = l2
	H = b
	ao = af
	ap = 0
	aq = m7
	I = m8
	ar = m9
	J = na
	K = nb
	L = nc
	N = nd
	as = af
	at = af
	au = af
	av = af
	aw = af
	ax = af
	ay = af
	az = af
	aA = af
	aB = af
b:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if cX == 0 {
		goto y
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ne {
		goto y
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nf
	if nf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
y:
	if I == 0 {
		goto z
	}
	ng = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ng {
		goto z
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nh
	if nh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(H)+152))
	if cY == 0 {
		goto A
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ni {
		goto A
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nj
	if nj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+148))
	if cZ == 0 {
		goto B
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nk {
		goto B
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nl
	if nl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
B:
	if N == 0 {
		goto C
	}
	nm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nm {
		goto C
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nn
	if nn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	if L == 0 {
		goto D
	}
	no = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < no {
		goto D
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = np
	if np != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if K == 0 {
		goto E
	}
	nq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nq {
		goto E
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nr
	if nr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	ns = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ns {
		goto F
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = nt
	if nt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	tk = m.G1
	Fn1009(m, tk+17205, ar, aq)
	a = m.M
	nu = 0
	b1 = an
	nv = H
	b2 = ao
	b3 = ap
	b4 = as
	b5 = at
	b6 = au
	b7 = av
	b8 = aw
	b9 = ax
	ca = ay
	cb = az
	cc = aA
	cd = aB
ci:
	if cc == 0 {
		goto G
	}
	nw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nw {
		goto G
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nx
	if nx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
G:
	if b2 == 0 {
		goto H
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ny {
		goto H
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nz
	if nz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
H:
	if cb == 0 {
		goto I
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nA {
		goto I
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nB
	if nB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
I:
	if ca == 0 {
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nC {
		goto J
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nD
	if nD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
J:
	if b9 == 0 {
		goto K
	}
	nE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nE {
		goto K
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nF
	if nF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
K:
	if cd == 0 {
		goto L
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nG {
		goto L
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nH
	if nH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nI {
		goto M
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nJ
	if nJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b7 == 0 {
		goto N
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nK {
		goto N
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nL
	if nL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
N:
	if b6 == 0 {
		goto O
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nM {
		goto O
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nN
	if nN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
O:
	if b3 == 0 {
		goto P
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nO {
		goto P
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nP
	if nP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
P:
	if b5 == 0 {
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nQ {
		goto Q
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nR
	if nR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
Q:
	if b4 == 0 {
		goto R
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nS {
		goto R
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nT
	if nT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
R:
	if b1 == 0 {
		goto S
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < nU {
		goto S
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = nV
	if nV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
S:
	m.G0 = nv + 160
	return nu
cd:
	n8 = m.Env.PyObject_GetAttr(m, l0, fe)
	a = m.M
	O = n8
	goto ce
l:
	fn = b + 132
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	j = l2
	fo = n
	aC = n
	fp = n
	fq = cj
	fr = n
	aD = n
	aE = n
	aF = n
	P = n
	aa = n
	fs = n
	ft = n
	fu = n
	fv = n
	fw = n
cj:
	aL = fo
	c1 = fp
	aM = fq
	c2 = fr
	r = fs
	u = ft
	v = fu
	w = fv
	aN = fw
aD:
	if bE != 0 {
		goto ck
	}
	og = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oh = m.G22
	fx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if og != oh {
		goto cl
	}
	if fx <= aM {
		goto m
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(oi+aM<<2)))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fy < 1073741824 {
		c5 = c3
		fA = fy
		goto aE
	}
	ck = c3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	o = ck
	cl = aM + 1
cm:
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	on = m.G16
	if fI == on {
		goto cn
	}
	oo = m.G22
	if fI != oo {
		goto co
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fJ != 2 {
		bF = fJ
		goto aG
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fL {
		fM = fK
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fL + 1
	op = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fM = op
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fN {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fN + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c8
aH:
	fT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ox = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h = ox
T:
	if aN == 0 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
U:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aL == f7 {
		goto V
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto V
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	oF = m.G1
	ga = 3164
	ag = Fn1176(m, l1, -1, 1)
	a = m.M
	if ag != 0 {
		goto cr
	}
	bb = oF + 2354
	bc = ga
	bd = dg
	be = v
	bf = w
d:
	m0 = 0
	e4 = bb
	e5 = bc
	e6 = bd
	e7 = m0
	e8 = m0
	e9 = be
	fa = bf
aJ:
	an = j
	H = b
	ao = i
	ap = aC
	aq = e4
	I = f
	ar = e5
	J = e6
	K = e7
	L = e8
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = e9
	az = fa
	aA = h
	aB = r
	goto b
aK:
	if 1073741823 < c0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		cj = cg
		f = ch
		bE = ci
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	cj = cg
	f = ch
	bE = ci
	goto l
cs:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(oe)+112))
	if fl != 0 {
		goto ct
	}
	cf = 0
	m7 = od + 2354
	m8 = ce
	m9 = 3158
	na = cf
	nb = cf
	nc = cf
	nd = cf
	goto ch
cf:
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oa = m.G22
	if fg == oa {
		goto cu
	}
	ob = m.G16
	if fg != ob {
		goto cv
	}
cu:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if fh <= 1073741823 {
		goto cw
	}
	cj = 0
	f = O
	bE = 0
	goto l
cv:
	oc = m.G1
	ce = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ce != 0 {
		goto cs
	}
	fk = oc + 2354
	goto cg
cw:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	fj = 0
	c0 = fi
	cg = fj
	ch = O
	ci = fj
	goto aK
ct:
	of = *(*int32)(unsafe.Add(a, uint32(O)))
	c0 = of
	cg = -1
	ch = ce
	ci = fl
	goto aK
aL:
	an = j
	H = b
	ao = aL
	ap = aC
	aq = m1
	I = f
	ar = m2
	J = m3
	K = m4
	L = m5
	N = m6
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = v
	az = w
	aA = aN
	aB = r
	goto b
c:
	fb = 0
	m1 = bg
	m2 = 3158
	m3 = bh
	m4 = fb
	m5 = fb
	m6 = fb
	goto aL
aM:
	mZ = 0
	e4 = mX
	e5 = mY
	e6 = mZ
	e7 = bG
	e8 = mZ
	e9 = v
	fa = w
	goto aJ
aN:
	mX = mW
	mY = 3165
	goto aM
n:
	an = j
	H = b
	ao = i
	ap = aC
	aq = cS
	I = f
	ar = cT
	J = cU
	K = cV
	L = cW
	N = 0
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = u
	ay = ac
	az = l3
	aA = h
	aB = r
	goto b
aO:
	mV = 0
	cS = mU
	cT = iO
	cU = iU
	cV = mV
	cW = mV
	goto n
a:
	mT = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = D
	I = f
	ar = E
	J = F
	K = G
	L = mT
	N = mT
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aT
	ay = S
	az = T
	aA = h
	aB = p
	goto b
cx:
	D = e2
	E = dQ
	F = 0
	G = e3
	goto a
m:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	fE = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		fH = fE
		goto cy
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = fF + 1
	fH = fG
cy:
	nu = fH
	b1 = j
	nv = b
	b2 = aL
	b3 = aC
	b4 = aD
	b5 = aE
	b6 = aF
	b7 = P
	b8 = aa
	b9 = u
	ca = v
	cb = w
	cc = aN
	cd = r
	goto ci
ck:
	c6 = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	if c6 != 0 {
		o = c6
		cl = aM
		goto cm
	}
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto m
	}
	oj = m.G1
	ok = m.G37
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = Fn1033(m, fB, ol)
	a = m.M
	if om != 0 {
		goto cz
	}
	bg = oj + 2354
	bh = 0
	goto c
aE:
	*(*int32)(unsafe.Add(a, uint32(c5))) = fA + 1
	ck = c5
	goto aF
cl:
	if fx <= aM {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f+16+aM<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fz {
		ck = c4
		goto aF
	}
	c5 = c4
	fA = fz
	goto aE
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aQ:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto aR
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if gt != 0 {
		goto aS
	}
	bj = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bj
	oU = m.G1
	if bj != 0 {
		goto cA
	}
	mW = oU + 2354
	goto aN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY
	dj = m.G1
	if bi != 0 {
		goto cC
	}
	gs = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj + gs
	oR = m.G39
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_Format(m, oS, dj+49410, b+112)
	a = m.M
	bg = dj + 2354
	bh = df
	goto c
co:
	oy = m.G1
	Q = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if Q != 0 {
		goto cE
	}
	bg = oy + 2354
	bh = 0
	goto c
cF:
	db = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	fR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fR + 1
cG:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	fS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fS {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fS + 1
	goto aH
aG:
	if bF < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	fP = m.G1
	oq = m.G39
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, fP+98481, b+80)
	a = m.M
	bg = fP + 2354
	bh = 0
	goto c
cn:
	fO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fO == 2 {
		goto cF
	}
	bF = fO
	goto aG
cH:
	ot = m.G1
	c9 = 0
	if !(c9 <= bF) {
		bg = ot + 2354
		bh = c9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	da = m.G1
	if bF == 1 {
		goto cI
	}
	fQ = 26280
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da + fQ
	ou = m.G39
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_Format(m, ov, da+49410, b+96)
	a = m.M
	bg = da + 2354
	bh = c9
	goto c
cI:
	fQ = 99017
	goto cJ
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		goto aT
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	oz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	de = *(*int32)(unsafe.Add(a, uint32(oz)+112))
	bi = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	if bi == dd {
		fY = dd
		goto cK
	}
	fX = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fX
	if fX != 0 {
		goto cL
	}
	fY = 1
cK:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto aU
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0
	if f0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	oA = m.G1
	df = 0
	oB = Fn1263(m)
	a = m.M
	if oB == df {
		goto cB
	}
	bg = oA + 2354
	bh = df
	goto c
cL:
	oC = m.G1
	f1 = 0
	oD = m.T0[de].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	oE = Fn1266(m, oD, 2)
	a = m.M
	if !(f1 <= oE) {
		f2 = 0
		m1 = oC + 2354
		m2 = 3158
		m3 = f1
		m4 = f2
		m5 = f2
		m6 = Q
		goto aL
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f3 {
		h = bi
		goto T
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4
	if f4 != 0 {
		h = bi
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = bi
	goto T
cr:
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gb + 1
cM:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ab = m.Env.PyObject_VectorcallMethod(m, oH, b+128, int32(-2147483647), gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto W
	}
	dh = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		gf = dh
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge
cN:
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	oI = m.G1
	if ab == 0 {
		bb = oI + 2354
		bc = ga
		bd = dg
		be = v
		bf = w
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gh + 1
cO:
	gi = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	R = m.Env.PyObject_VectorcallMethod(m, oK, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gj < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
X:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	gn = 3164
	oL = m.G1
	gp = oL + 2354
	if R != 0 {
		goto cQ
	}
	mX = gp
	mY = gn
	goto aM
cP:
	di = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = di
	if di == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gl = di
cS:
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gm
	if gm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto X
cR:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gk {
		goto X
	}
	gl = gk
	goto cS
cQ:
	oM = m.G33
	if R == oM {
		goto aV
	}
	oN = m.G34
	if R == oN {
		goto aV
	}
	oO = m.G5
	if R != oO {
		goto cT
	}
aV:
	oP = m.G33
	gt = base.B2i32(R == oP)
	goto aQ
cT:
	oQ = m.G1
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gq <= gr {
		gt = gr
		goto aQ
	}
	bb = oQ + 2354
	bc = gn
	bd = gq
	be = v
	bf = w
	goto d
cC:
	gs = 99017
	goto cD
aS:
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gB + 1
cU:
	if w == 0 {
		goto Y
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto Y
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gD
	if gD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	oY = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[24])))
	gE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gE {
		ac = dl
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gE + 1
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[24])))
	ac = o0
cV:
	if v == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if R != 0 {
		goto cW
	}
	bH = 3164
cX:
	if R != 0 {
		goto cY
	}
	bI = gp
cZ:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	dm = o1
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aX == 0 {
		goto c1
	}
	o2 = m.G5
	if aX != o2 {
		goto c2
	}
c1:
	gH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if gH != 0 {
		dm = gH
		goto c0
	}
	dn = 0
	aY = dn
	x = dn
	y = dn
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	gK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gK {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gK + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	bl = m.Env.PyObject_VectorcallMethod(m, o5, b+128, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gL {
		goto aW
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aW:
	o6 = m.G1
	if bl == 0 {
		goto c5
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto aX
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aX:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gP
	if x == gP {
		goto aa
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gQ {
		goto aa
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gR
	if gR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if aY == 0 {
		goto ab
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	if y == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gU {
		goto ac
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gV
	if gV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	o7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[26])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW + 1
c6:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gX
	gY = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[0])))
	dp = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[27])))
	o9 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, o8, dp, o9)
	a = m.M
	if bK == gX {
		goto c7
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gZ {
		aI = bK
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gZ + 1
	aI = bK
aY:
	qk = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ql = m.G32
	if qk == ql {
		goto c8
	}
	bQ = aI
	iH = 0
	iI = fn
	iJ = -2147483647
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	qm = Fn1001(m, bQ, iI, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qm
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cA == 0 {
		goto ad
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iK {
		goto ad
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iL
	if iL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iM {
		goto aZ
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iN
	if iN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aZ:
	qn = m.G1
	iO = 3183
	bR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bR != 0 {
		goto da
	}
	iP = 0
	cS = qn + 2354
	cT = iO
	cU = iP
	cV = iP
	cW = aO
	goto n
cA:
	gw = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[22])))
	bk = m.Env.PyNumber_InPlaceAdd(m, bj, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk == 0 {
		mW = gw + 2354
		goto aN
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dk
	oW = Fn1244(m, l1, -1, bk, 1)
	a = m.M
	oX = m.G1
	if !(dk <= oW) {
		bb = oX + 2354
		bc = 3165
		bd = dk
		be = v
		bf = w
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gz {
		goto a1
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gA
	if gA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto aS
cW:
	bH = c2
	goto cX
cY:
	bI = c1
	goto cZ
c2:
	gI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI + 1
db:
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gJ + 1
dc:
	o3 = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	aY = aX
	x = do
	y = o3
	goto c3
o:
	bq = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	qx = m.G1
	dQ = 3184
	if bq != 0 {
		goto dd
	}
	e2 = qx + 2354
	e3 = bG
a2:
	goto cx
a3:
	bo = bI
	bp = bH
	p = a3
	aT = u
	S = ac
	T = l3
	goto o
ae:
	bo = dL
	bp = dM
	p = dN
	aT = dK
	S = dO
	T = dP
	goto o
a4:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	dK = iY
	dL = iZ
	dM = i0
	dN = i1
	dO = i2
	dP = i3
	goto ae
p:
	iv = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = aY
	if cy == 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iw {
		goto af
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ix
	if ix != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
af:
	if x == 0 {
		goto ag
	}
	iy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iy {
		goto ag
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iz
	if iz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	iA = 0
	if y == iA {
		goto ah
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iB {
		goto ah
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iC
	if iC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	cS = cv
	cT = cw
	cU = iA
	cV = cu
	cW = cx
	goto n
g:
	cu = 0
	cv = bO
	cw = bP
	cx = dr
	goto p
a5:
	bO = a0
	bP = aZ
	goto g
ai:
	py = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[28])))
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if hg == 0 {
		goto de
	}
	pA = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, aG, hf)
	a = m.M
	aH = pA
df:
	pC = m.G1
	dy = 3173
	if aH != 0 {
		goto dg
	}
	cu = aG
	cv = pC + 2354
	cw = dy
	cx = dr
	goto p
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a6
	}
	pt = m.G1
	pu = m.G8
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, hc, pv)
	a = m.M
	if pw != 0 {
		goto dh
	}
	he = pt + 2354
di:
	cS = he
	cT = 3183
	cU = 0
	cV = bG
	cW = aO
	goto n
c5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
	cm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cm == dq {
		goto aj
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g0 {
		goto aj
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g1
	if g1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aj:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	pa = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	pb = m.G54
	g3 = 3169
	if g2 == 0 {
		bO = pa + 2354
		bP = g3
		goto g
	}
	if bl != 0 {
		goto dj
	}
	aZ = 3169
dk:
	if bl != 0 {
		goto dl
	}
	a0 = o6 + 2354
dm:
	a1 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(pb)))
	if a1 == aP {
		goto ak
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(pc)+84))
	if g4&67108864 == 0 {
		goto dn
	}
	pd = Fn1269(m, a1, aP)
	a = m.M
	dv = pd
a7:
	if dv == 0 {
		goto a5
	}
ak:
	dw = m.G1
	Fn1009(m, dw+17205, aZ, a0)
	a = m.M
	Fn1169(m, bJ, b+152, b+156, b+148)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[0])))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[29])))
	pn = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, pm, dx, pn)
	a = m.M
	if bL == 0 {
		goto do
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g9 {
		aG = bL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9 + 1
	aG = bL
	goto ai
dj:
	aZ = bH
	goto dk
dl:
	a0 = bI
	goto dm
dn:
	pe = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+84))
	if -1 < pf {
		goto q
	}
	if -1 < g4 {
		goto q
	}
	pg = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if pg&1073741824 == 0 {
		goto q
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if ph&64 == 0 {
		goto q
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if ds == 0 {
		goto dp
	}
	pi = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if 1 <= g5 {
		goto dq
	}
	bO = pi + 2354
	bP = g3
	goto g
q:
	pl = m.Env.PyErr_GivenExceptionMatches(m, a1, aP)
	a = m.M
	dv = pl
	goto a7
dp:
	du = a1
dr:
	if du == 0 {
		goto ds
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(du)+128))
	if g8 != aP {
		du = g8
		goto dr
	}
	goto ak
dq:
	dt = ds + 16
	g6 = g5
dt:
	pj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if pj == aP {
		goto ak
	}
	g7 = g6 + -1
	if g7 != 0 {
		dt = dt + 4
		g6 = g7
		goto dt
	}
	goto a5
ds:
	pk = m.G30
	dv = base.B2i32(aP == pk)
	goto a7
do:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto a8
	}
	po = m.G1
	pp = m.G8
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ha, pq)
	a = m.M
	if pr != 0 {
		goto du
	}
	bO = po + 2354
	bP = 3173
	goto g
a8:
	ps = m.G1
	hb = Fn1012(m, dx)
	a = m.M
	if hb != 0 {
		aG = hb
		goto ai
	}
	bO = ps + 2354
	bP = 3173
	goto g
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
a6:
	px = m.G1
	hd = Fn1012(m, dp)
	a = m.M
	if hd != 0 {
		aI = hd
		goto aY
	}
	he = px + 2354
	goto di
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
de:
	pB = m.Env.PyObject_GetAttr(m, aG, hf)
	a = m.M
	aH = pB
	goto df
dg:
	hh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	pD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	pE = m.G32
	if pD == pE {
		goto dv
	}
	bm = 0
	hn = -2147483647
	ho = fn
	bM = aH
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	ah = Fn1001(m, bM, ho, hn)
	a = m.M
	if bm == 0 {
		goto al
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	hr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hr {
		goto ba
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hs
	if hs != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ba:
	pF = m.G1
	if ah != 0 {
		goto dx
	}
	ht = 0
	cu = ht
	cv = pF + 2354
	cw = dy
	cx = ht
	goto p
dv:
	dz = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hj {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hj + 1
dy:
	hk = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hk + 1
dz:
	hl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hl {
		goto bb
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hm
	if hm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bb:
	bm = dA
	hn = 2
	ho = b + 128
	bM = dz
	goto dw
dx:
	pG = m.G33
	if ah == pG {
		goto bc
	}
	pH = m.G34
	if ah == pH {
		goto bc
	}
	pI = m.G5
	if ah != pI {
		goto dA
	}
bc:
	pJ = m.G33
	hw = base.B2i32(ah == pJ)
dB:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	if hw == 0 {
		goto dC
	}
	pL = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[30])))
	hz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hz {
		cn = dB
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hz + 1
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[30])))
	cn = pN
dD:
	hA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hA {
		goto be
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hB
	if hB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
be:
	pO = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[31])))
	hC = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hC {
		co = dC
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hC + 1
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[31])))
	co = pQ
dE:
	hD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hD {
		s = co
		t = cn
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hE
	if hE == 0 {
		hI = ac
		hJ = co
		hK = cn
		goto bf
	}
	s = co
	t = cn
r:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cq == 0 {
		goto am
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hL {
		goto am
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hM
	if hM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
am:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hN
	cr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cr == hN {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hQ
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == hQ {
		goto ao
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hR {
		goto ao
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hS
	if hS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ao:
	hT = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aY
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hU
	if ct == hU {
		goto ap
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hV {
		goto ap
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hW
	if hW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	if x == 0 {
		goto aq
	}
	hX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hX {
		goto aq
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hY
	if hY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto ar
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h0
	if h0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	h1 = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[0])))
	dE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[32])))
	pV = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, pU, dE, pV)
	a = m.M
	if bN == 0 {
		goto dF
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = h2 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	a2 = bN
dH:
	p1 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[33])))
	p2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if h6 == 0 {
		goto dI
	}
	p3 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, a2, h5)
	a = m.M
	z = p3
dJ:
	p5 = m.G1
	h7 = 0
	h8 = 3179
	if z != 0 {
		goto dK
	}
	bb = p5 + 2354
	bc = h8
	bd = h7
	be = s
	bf = t
	goto d
dA:
	pK = m.G1
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if hu <= hv {
		hw = hv
		goto dB
	}
	cu = hu
	cv = pK + 2354
	cw = dy
	cx = ah
	goto p
bf:
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	s = hJ
	t = hK
	goto r
dC:
	pR = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[34])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hF {
		cp = dD
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hF + 1
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[34])))
	cp = pT
dL:
	hG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(hG <= 1073741823) {
		s = ac
		t = cp
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = hH
	if hH != 0 {
		s = ac
		t = cp
		goto r
	}
	hI = l3
	hJ = ac
	hK = cp
	goto bf
dF:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto bg
	}
	pW = m.G8
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, h3, pX)
	a = m.M
	if pY != 0 {
		goto dM
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h4
	pZ = m.G1
	bb = pZ + 2354
	bc = 3179
	bd = h4
	be = s
	bf = t
	goto d
bg:
	dF = Fn1012(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dF
	p0 = m.G1
	if dF != 0 {
		a2 = dF
		goto dH
	}
	bb = p0 + 2354
	bc = 3179
	bd = 0
	be = s
	bf = t
	goto d
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dI:
	p4 = m.Env.PyObject_GetAttr(m, a2, h5)
	a = m.M
	z = p4
	goto dJ
dK:
	h9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	ib = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ib {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ib + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	ic = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p6
	aQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	if aQ == 0 {
		il = z
		goto dO
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = id + 1
dP:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[37])))
	aR = m.Env.PyObject_VectorcallMethod(m, p8, b+128, int32(-2147483646), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	ie = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ie {
		goto bi
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ig
	if ig != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ih {
		goto bj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ii
	if ii != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ij {
		goto bk
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ik
	if ik != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bk:
	if aR != 0 {
		goto dQ
	}
	il = 0
dO:
	p9 = m.G1
	e4 = p9 + 2354
	e5 = h8
	e6 = h7
	e7 = 0
	e8 = il
	e9 = s
	fa = t
	goto aJ
dQ:
	if u == 0 {
		goto as
	}
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto as
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = in
	if in != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	qa = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[38])))
	io = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < io {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = io + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	aS = m.Env.PyObject_VectorcallMethod(m, qc, b+128, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto bl
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	qd = m.G1
	if aS != 0 {
		goto dS
	}
	iu = qd + 2354
dT:
	dH = 0
	an = j
	H = b
	ao = i
	ap = aC
	aq = iu
	I = f
	ar = 3181
	J = 0
	K = dH
	L = dH
	N = dH
	as = aD
	at = aE
	au = aF
	av = P
	aw = aa
	ax = aR
	ay = s
	az = t
	aA = h
	aB = r
	goto b
dS:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qe = m.G15
	if ir == qe {
		goto dU
	}
	qf = m.G5
	if aS != qf {
		dG = m.G1
		qg = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
		qh = m.G26
		qi = *(*int32)(unsafe.Add(a, uint32(qh)))
		qj = m.Env.PyErr_Format(m, qi, dG+26051, b+48)
		a = m.M
		iu = dG + 2354
		goto dT
	}
dU:
	if r == 0 {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < is {
		dK = aR
		dL = a0
		dM = aZ
		dN = aS
		dO = s
		dP = t
		goto ae
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	if it == 0 {
		iY = aR
		iZ = a0
		i0 = aZ
		i1 = aS
		i2 = s
		i3 = t
		goto a4
	}
	bo = a0
	bp = aZ
	p = aS
	aT = aR
	S = s
	T = t
	goto o
c8:
	cz = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cz
	dI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = iD + 1
dV:
	iE = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iE {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iE + 1
dW:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iF {
		goto bm
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG
	if iG != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bm:
	bQ = dI
	iH = cz
	iI = b + 128
	iJ = 2
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	a3 = m.Env.PyObject_VectorcallMethod(m, qp, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	iQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iQ {
		goto bn
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iR
	if iR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bn:
	iS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iS {
		goto bo
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iT
	if iT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bo:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iU
	qq = m.G1
	if a3 == 0 {
		mU = qq + 2354
		goto aO
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	qr = m.G15
	if iV == qr {
		goto dX
	}
	qs = m.G5
	if a3 != qs {
		dJ = m.G1
		qt = *(*int32)(unsafe.Add(a, uint32(iV)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = qt
		qu = m.G26
		qv = *(*int32)(unsafe.Add(a, uint32(qu)))
		qw = m.Env.PyErr_Format(m, qv, dJ+26051, b+64)
		a = m.M
		mU = dJ + 2354
		goto aO
	}
dX:
	if r == 0 {
		goto a3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iW {
		goto a3
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iX
	if iX != 0 {
		bo = bI
		bp = bH
		p = a3
		aT = u
		S = ac
		T = l3
		goto o
	}
	iY = u
	iZ = bI
	i0 = bH
	i1 = a3
	i2 = ac
	i3 = l3
	goto a4
dd:
	qy = m.G1
	i4 = m.Env.PyObject_Size(m, bq)
	a = m.M
	if i4 == -1 {
		e2 = qy + 2354
		e3 = bG
		goto a2
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < i5 {
		goto bp
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = i6
	if i6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bp:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	qz = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i7 == -1 {
		D = qz + 2354
		E = dQ
		F = aU
		G = 0
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, i4+i7+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	qA = m.G1
	if q == 0 {
		D = qA + 2354
		E = dQ
		F = aU
		G = 0
		goto a
	}
	qB = m.G5
	if q == qB {
		goto bq
	}
	dR = 0
	if q == j {
		aJ = q
		a4 = dR
		goto e
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qC = m.G11
	if i8 != qC {
		goto dY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bS != dS {
		goto dZ
	}
	bT = int32(uint32(bS) >> 3)
d0:
	if bT == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bT == 1 {
		goto d1
	}
	je = bT << 2
	dU = bT
	dV = j + 8 + je
	dW = q + je + 8
d2:
	qD = *(*int32)(unsafe.Add(a, uint32(dW)))
	qE = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = qD - qE
	if uint32(dU) < 2 {
		bU = dX
		goto br
	}
	jf = -4
	if dX == 0 {
		dU = dU + -1
		dV = dV + jf
		dW = dW + jf
		goto d2
	}
	bU = dX
br:
	if bU == 0 {
		aJ = q
		a4 = dR
		goto e
	}
	if bS&2 != 0 {
		goto d3
	}
	jh = bU
d4:
	ji = jh
d5:
	aJ = q
	a4 = int32(uint32(ji) >> 31)
e:
	jj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jj {
		goto bs
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jk
	if jk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bs:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jl
	if a4 == jl {
		goto d6
	}
	br = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = br
	qN = m.G1
	cB = 3185
	if br != 0 {
		goto d7
	}
	D = qN + 2354
	E = cB
	F = aU
	G = 0
	goto a
d1:
	qL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	qM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = qL - qM
	goto br
bt:
	qJ = m.G1
	jg = 0
	if jg <= dY {
		goto d8
	}
	e2 = qJ + 2354
	e3 = jg
	goto a2
bq:
	qH = m.Env.PyObject_RichCompare(m, q, j, int32(0))
	a = m.M
	qI = Fn1191(m, qH)
	a = m.M
	dY = qI
	goto bt
dY:
	qF = m.G12
	if i8 != qF {
		goto bq
	}
	qG = Fn1404(m, q, j)
	a = m.M
	dY = qG
	goto bt
dZ:
	i9 = 3
	dT = bS & i9
	ja = dS & i9
	if !(uint32(dT) <= uint32(ja)) {
		aJ = q
		a4 = 1
		goto e
	}
	if !(uint32(ja) <= uint32(dT)) {
		aJ = q
		a4 = 0
		goto e
	}
	jb = 3
	jc = int32(uint32(bS) >> (uint(jb) % 32))
	jd = (jc - int32(uint32(dS)>>(uint(jb)%32))) * (1 - dT)
	if jd != 0 {
		ji = jd
		goto d5
	}
	bT = jc
	goto d0
d8:
	qK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aJ = qK
	a4 = dY
	goto e
d3:
	jh = 0 - bU
	goto d4
bu:
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d9:
	q2 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[39])))
	jI = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jI {
		d5 = d4
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = jI + 1
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[39])))
	d5 = q4
ea:
	if aa == 0 {
		goto at
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jJ {
		goto at
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jK
	if jK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	jL = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[40])))
	d6 = m.Env.PyNumber_Add(m, T, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	if d6 != 0 {
		goto eb
	}
	d7 = 0
	eN = j
	eO = i
	eP = aC
	eQ = jL + 2354
	eR = 3193
	eS = bV
	eT = d7
	eU = d7
	eV = d7
	eW = aD
	eX = aE
	eY = aF
	eZ = P
	e0 = aT
	e1 = d5
bv:
	an = eN
	H = b
	ao = eO
	ap = eP
	aq = eQ
	I = f
	ar = eR
	J = eS
	K = eT
	L = eU
	N = eV
	as = eW
	at = eX
	au = eY
	av = eZ
	aw = e1
	ax = e0
	ay = S
	az = T
	aA = h
	aB = p
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = i
	c1 = bo
	aM = cl
	c2 = bp
	r = p
	u = aT
	v = S
	w = T
	aN = h
	goto aD
d6:
	qS = m.G1
	d0 = 3187
	jt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != -1 {
		goto ec
	}
	D = qS + 2354
	E = d0
	F = aU
	G = 0
	goto a
d7:
	jm = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[41])))
	bs = m.Env.PyNumber_Add(m, br, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if bs == 0 {
		D = jm + 2354
		E = cB
		F = aU
		G = 0
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bw:
	bt = m.Env.PyNumber_Add(m, bs, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	qP = m.G1
	if bt == 0 {
		D = qP + 2354
		E = cB
		F = aU
		G = 0
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	qQ = Fn1244(m, l1, -1, bt, 1)
	a = m.M
	qR = m.G1
	if !(dZ <= qQ) {
		D = qR + 2354
		E = cB
		F = dZ
		G = 0
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = js
	if js != 0 {
		goto s
	}
	mS = bt
	goto bu
ec:
	d1 = m.Env.PyLong_FromSsize_t(m, jt+2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	qT = m.G1
	if d1 == 0 {
		D = qT + 2354
		E = d0
		F = aU
		G = 0
		goto a
	}
	qU = m.G1
	bV = 0
	ju = Fn1385(m, d1, j)
	a = m.M
	if !(bV <= ju) {
		D = qU + 2354
		E = d0
		F = bV
		G = 0
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jv {
		goto by
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jw
	if jw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
by:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	if ju == jx {
		goto d9
	}
	jy = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[41])))
	ai = m.Env.PyUnicode_Concat(m, qV, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	d3 = 3188
	if ai == 0 {
		D = jy + 2354
		E = d3
		F = bV
		G = 0
		goto a
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qX = m.G22
	if qW != qX {
		goto ed
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jz <= cC {
		goto bz
	}
	if cC <= jz>>1 {
		goto bz
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jA + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cC + 1
	qY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(qY+cC<<2))) = ai
t:
	jG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jH
	if jH == 0 {
		mS = ai
		goto bu
	}
	goto s
ed:
	jC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	jD = 0
	cD = m.Env.PyObject_VectorcallMethod(m, q1, b+128, int32(-2147483646), jD)
	a = m.M
	if cD != 0 {
		goto ef
	}
	D = jC + 2354
	E = d3
	F = jD
	G = 0
	goto a
bz:
	qZ = m.G1
	jB = 0
	q0 = m.Env.PyList_Append(m, l1, ai)
	a = m.M
	if jB <= q0 {
		goto t
	}
	D = qZ + 2354
	E = d3
	F = jB
	G = 0
	goto a
ef:
	jE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	goto t
eb:
	if P == 0 {
		goto au
	}
	jM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jM {
		goto au
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jN
	if jN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	U = j
	e = i
	ad = aC
	aj = aD
	ae = aE
	ak = aF
	al = aT
	c = d5
	V = d6
u:
	q6 = m.G33
	if e == q6 {
		goto bA
	}
	q7 = m.G34
	if e == q7 {
		goto bA
	}
	q8 = m.G5
	if e != q8 {
		goto eg
	}
bA:
	q9 = m.G33
	jQ = base.B2i32(e == q9)
eh:
	if jQ != 0 {
		goto ei
	}
	j = U
	fo = e
	aC = ad
	fp = bo
	fq = cl
	fr = bp
	aD = aj
	aE = ae
	aF = ak
	P = V
	aa = c
	fs = p
	ft = al
	fu = S
	fv = T
	fw = h
	goto cj
av:
	eN = eB
	eO = e
	eP = eC
	eQ = eD
	eR = eE
	eS = eF
	eT = eG
	eU = eH
	eV = eI
	eW = eJ
	eX = eK
	eY = eL
	eZ = V
	e0 = eM
	e1 = c
	goto bv
bB:
	eB = U
	eC = ad
	eD = mN
	eE = mO
	eF = mP
	eG = mQ
	eH = mR
	eI = 0
	eJ = aj
	eK = ae
	eL = ak
	eM = al
	goto av
v:
	mN = cO
	mO = cP
	mP = cQ
	mQ = cR
	mR = 0
	goto bB
aw:
	cO = eA
	cP = cE
	cQ = bV
	cR = 0
	goto v
ax:
	ez = 0
	eB = ev
	eC = ad
	eD = ew
	eE = ex
	eF = ez
	eG = ey
	eH = ez
	eI = ez
	eJ = aj
	eK = ae
	eL = g
	eM = al
	goto av
bC:
	an = A
	H = b
	ao = e
	ap = d
	aq = mH
	I = f
	ar = mI
	J = mJ
	K = bX
	L = mK
	N = mL
	as = mM
	at = X
	au = g
	av = V
	aw = c
	ax = a7
	ay = S
	az = T
	aA = h
	aB = p
	goto b
bD:
	mH = mD
	mI = mE
	mJ = mF
	mK = mG
	mL = 0
	mM = k
	goto bC
bE:
	mD = mA
	mE = mB
	mF = mC
	mG = 0
	goto bD
bF:
	eB = A
	eC = ms
	eD = mt
	eE = mu
	eF = mv
	eG = mw
	eH = mx
	eI = 0
	eJ = my
	eK = X
	eL = g
	eM = mz
	goto av
f:
	mr = 0
	ms = d
	mt = bA
	mu = bB
	mv = mr
	mw = mr
	mx = bC
	my = k
	mz = l
	goto bF
bG:
	ms = mk
	mt = ml
	mu = mm
	mv = mn
	mw = mo
	mx = 0
	my = mp
	mz = mq
	goto bF
bH:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	tj = m.G1
	mk = mh
	ml = tj + 2354
	mm = 3204
	mn = eu
	mo = eu
	mp = mi
	mq = mj
	goto bG
ej:
	te = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = te
	tf = m.G1
	tg = m.G26
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	ti = m.Env.PyErr_Format(m, th, tf+62991, b)
	a = m.M
	mh = cK
	mi = cL
	mj = cM
	goto bH
eg:
	ra = m.G1
	jO = 0
	jP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jO <= jP {
		jQ = jP
		goto eh
	}
	cO = ra + 2354
	cP = 3194
	cQ = 0
	cR = jO
	goto v
ei:
	rb = m.G1
	cE = 3195
	jR = m.Env.PyObject_Size(m, h)
	a = m.M
	if jR == -1 {
		eA = rb + 2354
		goto aw
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rd = m.G15
	if rc != rd {
		goto ek
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jS {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jS + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	bW = c
em:
	rf = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if jT != -1 {
		goto en
	}
	eA = rf + 2354
	goto aw
ek:
	d8 = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	re = m.G1
	if d8 != 0 {
		bW = d8
		goto em
	}
	eA = re + 2354
	goto aw
en:
	jU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jU {
		goto bI
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jV
	if jV != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cF
	rg = m.G1
	jW = m.Env.PyObject_Size(m, V)
	a = m.M
	if jW == -1 {
		cO = rg + 2354
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	cG = m.Env.PyLong_FromSsize_t(m, jR+jT+jW+3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	rh = m.G1
	if cG == 0 {
		cO = rh + 2354
		cP = cE
		cQ = 0
		cR = cF
		goto v
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	rj = m.G11
	if ri == rj {
		g = cG
		goto bJ
	}
	rk = m.G1
	jX = 0
	rl = Fn1294(m, b+148)
	a = m.M
	if jX <= rl {
		goto eo
	}
	jY = 0
	mN = rk + 2354
	mO = cE
	mP = jY
	mQ = jY
	mR = jX
	goto bB
bJ:
	if ak == 0 {
		goto ay
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jZ {
		goto ay
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j0
	if j0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ay:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rn = m.G11
	ro = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[42])))
	if j1 != rn {
		goto ep
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9&1 == 0 {
		goto eq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < j2 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = j2 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	j7 = bu
es:
	rz = m.G1
	bX = 0
	j8 = Fn1400(m, U, j7)
	a = m.M
	if bX <= j8 {
		goto et
	}
	j9 = rz + 2354
	ka = bX
eu:
	ev = U
	ew = j9
	ex = 3196
	ey = ka
	goto ax
eo:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g = rm
	goto bJ
et:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kb {
		goto bK
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kc
	if kc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bK:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kd
	if j8 == kd {
		A = U
		goto ev
	}
	rA = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[43])))
	ke = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ke {
		kf = eb
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = ke + 1
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[43])))
	kf = rC
ew:
	kg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kg {
		goto bL
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kh
	if kh != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bL:
	A = kf
ev:
	B = Fn1384(m, A, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	rD = m.G1
	ki = 3202
	if B != 0 {
		goto ex
	}
	ev = A
	ew = rD + 2354
	ex = ki
	ey = bX
	goto ax
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	ry = m.G1
	if a5 != 0 {
		j7 = a5
		goto es
	}
	j9 = ry + 2354
	ka = cF
	goto eu
ey:
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j3 != 0 {
		goto ez
	}
	j6 = j5
eA:
	rx = m.Env.PyLong_FromLong(m, j6+3)
	a = m.M
	a5 = rx
	goto h
ep:
	ru = m.G12
	if j1 != ru {
		goto eB
	}
	tt = *(*float64)(unsafe.Add(a, uint32(g)+8))
	rv = m.Env.PyFloat_FromDouble(m, base.F64_add(tt, float64(3)))
	a = m.M
	a5 = rv
	goto h
eq:
	j3 = d9 & 2
	j4 = int32(uint32(d9) >> 3)
	if j4 == 1 {
		goto ey
	}
	if j4 != 2 {
		goto eC
	}
	tl = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nW = tl<<30 | tm
	if j3 != 0 {
		goto eD
	}
	nX = nW
eE:
	rp = m.Env.PyLong_FromLongLong(m, nX+3)
	a = m.M
	a5 = rp
	goto h
eC:
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+48))
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.T0[rs].(func(*base.Module, int32, int32) int32)(m, g, bu)
	a = m.M
	a5 = rt
	goto h
eD:
	nX = 0 - nW
	goto eE
eB:
	rw = m.Env.PyNumber_Add(m, g, bu)
	a = m.M
	a5 = rw
	goto h
ez:
	j6 = 0 - j5
	goto eA
ex:
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rE = m.G11
	rF = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[44])))
	if kj != rE {
		goto eF
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ec&1 == 0 {
		goto eG
	}
	rG = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	W = rG
i:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	rQ = m.G1
	if W != 0 {
		goto eH
	}
	ev = A
	ew = rQ + 2354
	ex = ki
	ey = bX
	goto ax
eI:
	kn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if kl != 0 {
		goto eJ
	}
	ko = kn
eK:
	rP = m.Env.PyLong_FromLong(m, ko+-2)
	a = m.M
	W = rP
	goto i
eF:
	rM = m.G12
	if kj != rM {
		goto eL
	}
	tu = *(*float64)(unsafe.Add(a, uint32(B)+8))
	rN = m.Env.PyFloat_FromDouble(m, base.F64_add(tu, float64(-2)))
	a = m.M
	W = rN
	goto i
eG:
	kl = ec & 2
	km = int32(uint32(ec) >> 3)
	if km == 1 {
		goto eI
	}
	if km != 2 {
		goto eM
	}
	tn = int64(*(*uint32)(unsafe.Add(a, uint32(B)+16)))
	to = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	nY = tn<<30 | to
	if kl != 0 {
		goto eN
	}
	nZ = nY
eO:
	rH = m.Env.PyLong_FromLongLong(m, nZ+-2)
	a = m.M
	W = rH
	goto i
eM:
	rI = m.G11
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+48))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+4))
	rL = m.T0[rK].(func(*base.Module, int32, int32) int32)(m, B, kk)
	a = m.M
	W = rL
	goto i
eN:
	nZ = 0 - nY
	goto eO
eL:
	rO = m.Env.PyNumber_Subtract(m, B, kk)
	a = m.M
	W = rO
	goto i
eJ:
	ko = 0 - kn
	goto eK
eH:
	kp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kp {
		goto bM
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kq
	if kq != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kr + 1
eP:
	if ad == 0 {
		goto az
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ks {
		goto az
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kt
	if kt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ku = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ku {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ku + 1
eQ:
	if ae == 0 {
		goto aA
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kv {
		goto aA
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kw
	if kw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+152))
	kx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kx {
		goto bN
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ky
	if ky != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bN:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kz
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+56))
	if ef == kz {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if rR == 0 {
		cK = W
		cL = aj
		cM = al
		cN = ee
		goto w
	}
	a6 = aj
	d = W
	kA = ef + 4
	a7 = al
eR:
	kB = m.G5
	bY = m.Env.PySlice_New(m, kB, d, kB)
	a = m.M
	if bY != 0 {
		goto eS
	}
	mh = d
	mi = a6
	mj = a7
	goto bH
w:
	goto ej
bO:
	cK = am
	cL = k
	cM = l
	cN = es
	goto w
eS:
	rS = *(*int32)(unsafe.Add(a, uint32(kA)))
	k = m.T0[rS].(func(*base.Module, int32, int32) int32)(m, e, bY)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kC {
		goto bP
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kD
	if kD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	rT = m.G1
	if k == 0 {
		eg = 0
		mH = rT + 2354
		mI = 3204
		mJ = eg
		mK = eg
		mL = eg
		mM = a6
		goto bC
	}
	if a6 == 0 {
		goto aB
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kE {
		goto aB
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kF
	if kF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kG
	kH = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[32])))
	rV = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, rU, eh, rV)
	a = m.M
	if bZ == kG {
		goto eT
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kI {
		aK = bZ
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kI + 1
	aK = bZ
bQ:
	r1 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[33])))
	r2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if kN == 0 {
		goto eU
	}
	r3 = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, aK, kM)
	a = m.M
	C = r3
eV:
	r5 = m.G1
	kO = 3205
	if C != 0 {
		goto eW
	}
	mD = r5 + 2354
	mE = kO
	mF = 0
	mG = aK
	goto bD
eT:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto bR
	}
	rW = m.G1
	rX = m.G8
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, kJ, rY)
	a = m.M
	if rZ != 0 {
		goto eX
	}
	kL = rW + 2354
eY:
	mA = kL
	mB = 3205
	mC = 0
	goto bE
bR:
	r0 = m.G1
	kK = Fn1012(m, eh)
	a = m.M
	if kK != 0 {
		aK = kK
		goto bQ
	}
	kL = r0 + 2354
	goto eY
eX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eU:
	r4 = m.Env.PyObject_GetAttr(m, aK, kM)
	a = m.M
	C = r4
	goto eV
eW:
	kP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kP {
		goto bS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kQ
	if kQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	kR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kR {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = kR + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	kS = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r6
	a8 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[36])))
	if a8 != 0 {
		goto e0
	}
	k0 = C
e1:
	r9 = m.G1
	mA = r9 + 2354
	mB = kO
	mC = k0
	goto bE
e2:
	if a7 == 0 {
		goto aC
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto aC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	sa = m.G1
	ej = 3207
	k3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if k3 != -1 {
		goto e3
	}
	bA = sa + 2354
	bB = ej
	bC = ei
	goto f
e0:
	kT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kT {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = kT + 1
e4:
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[37])))
	l = m.Env.PyObject_VectorcallMethod(m, r8, b+128, int32(-2147483646), a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	kU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kU {
		goto bT
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kV
	if kV != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto bU
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bU:
	kY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kY {
		goto bV
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kZ
	if kZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	if l != 0 {
		goto e2
	}
	k0 = 0
	goto e1
e3:
	bv = m.Env.PyLong_FromSsize_t(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	sb = m.G1
	if bv == 0 {
		bA = sb + 2354
		bB = ej
		bC = ei
		goto f
	}
	sc = m.G1
	aV = 0
	k4 = Fn1385(m, bv, X)
	a = m.M
	if !(aV <= k4) {
		bA = sc + 2354
		bB = ej
		bC = aV
		goto f
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k5 {
		goto bW
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = k6
	if k6 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if k4 != 0 {
		goto e5
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sd = m.G11
	se = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[45])))
	if k7 != sd {
		goto e6
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ek&1 == 0 {
		goto e7
	}
	sf = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	am = sf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	tc = m.G1
	if am != 0 {
		goto e8
	}
	bA = tc + 2354
	bB = 3209
	bC = aV
	goto f
bX:
	mk = d
	ml = mc
	mm = el
	mn = 0
	mo = md
	mp = k
	mq = l
	goto bG
bY:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lz {
		goto bZ
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lA
	if lA != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bZ:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(lC)+56))
	if eq == lB {
		goto b0
	}
	sU = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if sU == 0 {
		goto b0
	}
	lD = m.G5
	b0 = m.Env.PySlice_New(m, d, lD, lD)
	a = m.M
	if b0 == 0 {
		goto b1
	}
	sV = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	Z = m.T0[sV].(func(*base.Module, int32, int32) int32)(m, e, b0)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lE {
		goto b2
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lF
	if lF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	sW = m.G1
	if Z != 0 {
		goto e9
	}
	lG = 0
	lH = sW + 2354
	lI = 3214
	lJ = lG
	lK = lG
	lL = aV
fa:
	an = A
	H = b
	ao = e
	ap = d
	aq = lH
	I = f
	ar = lI
	J = lJ
	K = lK
	L = lL
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
fb:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k9 != 0 {
		goto fc
	}
	ly = lx
fd:
	sT = m.Env.PyLong_FromLong(m, ly+-1)
	a = m.M
	am = sT
	goto j
e5:
	so = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[46])))
	lb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lb {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lb + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	Y = m.Env.PyObject_VectorcallMethod(m, sq, b+128, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	lc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lc {
		goto b3
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ld
	if ld != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b3:
	sr = m.G1
	el = 3210
	if Y != 0 {
		goto ff
	}
	bA = sr + 2354
	bB = el
	bC = aV
	goto f
e6:
	sl = m.G12
	if k7 != sl {
		goto fg
	}
	tv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	sm = m.Env.PyFloat_FromDouble(m, base.F64_add(tv, float64(-1)))
	a = m.M
	am = sm
	goto j
e7:
	k9 = ek & 2
	la = int32(uint32(ek) >> 3)
	if la == 1 {
		goto fb
	}
	if la != 2 {
		goto fh
	}
	tp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	tq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	n0 = tp<<30 | tq
	if k9 != 0 {
		goto fi
	}
	n1 = n0
fj:
	sg = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	am = sg
	goto j
fh:
	sh = m.G11
	si = *(*int32)(unsafe.Add(a, uint32(sh)+48))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+4))
	sk = m.T0[sj].(func(*base.Module, int32, int32) int32)(m, d, k8)
	a = m.M
	am = sk
	goto j
fi:
	n1 = 0 - n0
	goto fj
fg:
	sn = m.Env.PyNumber_InPlaceSubtract(m, d, k8)
	a = m.M
	am = sn
	goto j
ff:
	le = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ss = m.G15
	if le == ss {
		goto fk
	}
	st = m.G5
	if Y != st {
		em = m.G1
		su = *(*int32)(unsafe.Add(a, uint32(le)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = em + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = su
		sv = m.G26
		sw = *(*int32)(unsafe.Add(a, uint32(sv)))
		sx = m.Env.PyErr_Format(m, sw, em+26051, b+32)
		a = m.M
		bA = em + 2354
		bB = el
		bC = aV
		goto f
	}
fk:
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sz = m.G22
	if sy != sz {
		goto fl
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lf <= cH {
		goto b4
	}
	if cH <= lf>>1 {
		goto b4
	}
	lg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lg {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = lg + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cH + 1
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sA+cH<<2))) = Y
x:
	lm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lm {
		goto b5
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ln
	if ln != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	sE = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[35])))
	lo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < lo {
		aW = en
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = lo + 1
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[35])))
	aW = sG
fn:
	lp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lp {
		goto b6
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lq
	if lq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b6:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G11
	sI = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[45])))
	if lr != sH {
		goto fo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo&1 == 0 {
		goto fp
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ls {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ls + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	ba = bx
	goto bY
fl:
	li = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	lj = 0
	cI = m.Env.PyObject_VectorcallMethod(m, sD, b+128, int32(-2147483646), lj)
	a = m.M
	if cI != 0 {
		goto fr
	}
	mc = li + 2354
	md = lj
	goto bX
b4:
	sB = m.G1
	lh = 0
	sC = m.Env.PyList_Append(m, l1, Y)
	a = m.M
	if lh <= sC {
		goto x
	}
	mc = sB + 2354
	md = lh
	goto bX
fr:
	lk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lk {
		goto x
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ll
	if ll != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	sS = m.G1
	if a9 != 0 {
		ba = a9
		goto bY
	}
	ep = 0
	eN = A
	eO = e
	eP = d
	eQ = sS + 2354
	eR = 3213
	eS = ep
	eT = ep
	eU = aV
	eV = ep
	eW = k
	eX = X
	eY = g
	eZ = aW
	e0 = l
	e1 = c
	goto bv
fs:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lt != 0 {
		goto ft
	}
	lw = lv
fu:
	sR = m.Env.PyLong_FromLong(m, lw+1)
	a = m.M
	a9 = sR
	goto k
fo:
	sO = m.G12
	if lr != sO {
		goto fv
	}
	tw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	sP = m.Env.PyFloat_FromDouble(m, base.F64_add(tw, float64(1)))
	a = m.M
	a9 = sP
	goto k
fp:
	lt = eo & 2
	lu = int32(uint32(eo) >> 3)
	if lu == 1 {
		goto fs
	}
	if lu != 2 {
		goto fw
	}
	tr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	n2 = tr<<30 | ts
	if lt != 0 {
		goto fx
	}
	n3 = n2
fy:
	sJ = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	a9 = sJ
	goto k
fw:
	sK = m.G11
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+48))
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.T0[sM].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	a9 = sN
	goto k
fx:
	n3 = 0 - n2
	goto fy
fv:
	sQ = m.Env.PyNumber_InPlaceAdd(m, c, bx)
	a = m.M
	a9 = sQ
	goto k
ft:
	lw = 0 - lv
	goto fu
fc:
	ly = 0 - lx
	goto fd
e9:
	lM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lM {
		goto b7
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lN
	if lN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	s3 = m.G33
	if Z == s3 {
		goto b8
	}
	s4 = m.G34
	if Z == s4 {
		goto b8
	}
	s5 = m.G5
	if Z != s5 {
		goto fz
	}
b8:
	s6 = m.G33
	lQ = base.B2i32(Z == s6)
fA:
	if lQ == 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	by = Fn1176(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	s8 = m.G1
	lR = 3216
	if by != 0 {
		goto fB
	}
	l5 = s8 + 2354
fC:
	l6 = 0
	l7 = l5
	l8 = lR
	l9 = l6
	ma = l6
	mb = aV
fD:
	an = A
	H = b
	ao = Z
	ap = d
	aq = l7
	I = f
	ar = l8
	J = l9
	K = ma
	L = mb
	N = 0
	as = k
	at = X
	au = g
	av = aW
	aw = ba
	ax = l
	ay = S
	az = T
	aA = h
	aB = p
	goto b
b1:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ
	s2 = m.G1
	lH = s2 + 2354
	lI = 3214
	lJ = cJ
	lK = cJ
	lL = cJ
	goto fa
b0:
	sX = *(*int32)(unsafe.Add(a, uint32(lC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = sX
	sY = m.G1
	sZ = m.G26
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, sY+62991, b+16)
	a = m.M
	goto b1
fE:
	lZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lZ {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l4
	if l4 != 0 {
		U = A
		e = Z
		ad = d
		aj = k
		ae = X
		ak = g
		al = l
		c = ba
		V = aW
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	U = A
	e = Z
	ad = d
	aj = k
	ae = X
	ak = g
	al = l
	c = ba
	V = aW
	goto u
b9:
	l7 = lV
	l8 = lW
	l9 = lX
	ma = lY
	mb = 0
	goto fD
fz:
	s7 = m.G1
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if lO <= lP {
		lQ = lP
		goto fA
	}
	lV = s7 + 2354
	lW = 3215
	lX = 0
	lY = lO
	goto b9
fB:
	lS = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[22])))
	bz = m.Env.PyNumber_InPlaceAdd(m, by, s9)
	a = m.M
	if bz == 0 {
		l5 = lS + 2354
		goto fC
	}
	lT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lT {
		goto ca
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lU
	if lU != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ca:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	ta = Fn1244(m, l1, -1, bz, 1)
	a = m.M
	tb = m.G1
	if er <= ta {
		goto fE
	}
	lV = tb + 2354
	lW = lR
	lX = bz
	lY = er
	goto b9
e8:
	me = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < me {
		goto cb
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mf
	if mf != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cb:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mg
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if et == mg {
		cK = am
		cL = k
		cM = l
		cN = es
		goto w
	}
	td = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if td != 0 {
		a6 = k
		d = am
		kA = et + 4
		a7 = l
		goto eR
	}
	goto bO
	goto bO
}
func Fn1754(m *base.Module, l0 int32) int32 {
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
	co = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[47])))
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
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[47]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[48]))) = bm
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
	ct = m.Env.PyImport_AddModuleRef(m, cs+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[49]))) = ct
	if ct == 0 {
		y = bn
		goto e
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[50]))) = cv
	if cv == 0 {
		y = bn
		goto e
	}
	cw = 0
	bC = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[47])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, bC+79331, j8)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE + 11735
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bE + 50919
	cy = c + 48
	kb = m.Env.PyOS_snprintf(m, cy, int32(200), bE+70480, c+cx)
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
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[51]))) = cA
	if cA == bG {
		y = bG
		goto e
	}
	bH = 0
	cB = m.G1
	cC = m.Env.PyBytes_FromStringAndSize(m, cB+99017, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[52]))) = cC
	if cC == bH {
		y = bH
		goto e
	}
	bI = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+99017, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[53]))) = cE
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
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+187216+bK))))
	ai = cG
	bo = kf | 65280
	J = bK + 1
a4:
	if bo&1 == 0 {
		goto a5
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+187216+J))))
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
	m.Env.PyErr_SetString(m, j6, j4+91672)
	a = m.M
	cn = -1
	goto m
g:
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[47])))
	if tM != 0 {
		goto a8
	}
	j1 = -1
a9:
	cn = j1
	goto m
c:
	tD = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[47])))
	if jX == 0 {
		goto ba
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[48])))
	if p^1|base.B2i32(tF == 0) != 0 {
		bB = jX
		goto bb
	}
	cm = m.G1
	Fn1768(m, cm+11730, o, cm+1169)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47])))
	if jY == 0 {
		goto g
	}
	bB = jY
bb:
	tG = m.G1
	*(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[47]))) = 0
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
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+186176+bs))))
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
	cJ = ki + 187216 + J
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
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+187216+J+2))))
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
	m.Env.PyErr_SetString(m, tC, tA+69012)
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
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(cR+187152+bv+52))))
	cS = kp & 511
	cT = m.Env.PyBytes_FromStringAndSize(m, a1+bS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+891828+bv+1196))) = cT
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
	*(*int32)(unsafe.Add(a, uint32(ko+891828+bs+176))) = bu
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq+891828+bV)))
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
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[54]))) = c0
	if c0 == 0 {
		o = a4
		p = a3
		goto c
	}
	ku = m.G1
	c1 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[55]))) = c1
	if c1 == 0 {
		o = a4
		p = a3
		goto c
	}
	kv = m.G1
	c2 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[56]))) = c2
	if c2 == 0 {
		o = a4
		p = a3
		goto c
	}
	kw = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[57]))) = c3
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
	a5 = m.Env.PyUnicode_FromStringAndSize(m, ky+86372, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[58]))) = c7
bm:
	kC = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = kC
	db = 1
	a7 = m.Env.PyTuple_Pack(m, db, c)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	dc = m.G1
	dd = Fn1755(m, 0, dc+713408, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[59]))) = dd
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
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[58]))) = da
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[60])))
	if kI == 0 {
		goto bq
	}
	bW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[47])))
	kK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[61])))
	kL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[62])))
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
	kO = m.Env.PyDict_GetItemString(m, bX, kN+11735)
	a = m.M
	if kO != 0 {
		goto br
	}
	dh = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[47])))
	kQ = m.Env.PyDict_SetItemString(m, bX, dh+11735, kP)
	a = m.M
	if kQ < 0 {
		goto h
	}
br:
	v = m.G1
	kR = m.G22
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63]))) = kR
	bY = m.G23
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = bY
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))) = bY
	di = v + 892932
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68]))) = v + 892964
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69]))) = di
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70]))) = v + 892852
	kS = Fn1756(m)
	a = m.M
	if kS < 0 {
		goto h
	}
	kT = Fn1757(m)
	a = m.M
	if kT < 0 {
		goto h
	}
	kU = Fn1758(m)
	a = m.M
	if kU < 0 {
		goto h
	}
	K = 1
	kV = Fn1759(m)
	a = m.M
	if kV < 0 {
		y = K
		goto e
	}
	bZ = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kX
	tN = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = tN
	aj = Fn1760(m, c+48, 4)
	a = m.M
	if aj == 0 {
		o = 5
		p = K
		goto c
	}
	dj = 0
	dk = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[75])))
	ak = Fn1761(m, k2, bw, bw)
	a = m.M
	if ak == 0 {
		o = 12
		p = K
		goto c
	}
	dn = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[48])))
	k4 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[75])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[77])))
	L = Fn1761(m, k7, c+48, 1)
	a = m.M
	if L == 0 {
		o = 13
		p = 1
		goto c
	}
	dr = 13
	k8 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[76])))
	al = Fn1762(m, L, ds)
	a = m.M
	if al == 0 {
		k = dr
		l = L
		n = bw
		goto b
	}
	dt = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[48])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[78])))
	am = Fn1761(m, ld, b0, b0)
	a = m.M
	if am == 0 {
		o = 15
		p = 1
		goto c
	}
	dy = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[48])))
	lf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[79])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[80])))
	an = Fn1761(m, li, bx, bx)
	a = m.M
	if an == 0 {
		o = 16
		p = 1
		goto c
	}
	dB = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48])))
	lk = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[79])))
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
	lm = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[79])))
	N = Fn1761(m, ln, c+48, 1)
	a = m.M
	if N == 0 {
		o = 18
		p = 1
		goto c
	}
	dF = 18
	lo = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[81])))
	ao = Fn1762(m, N, dG)
	a = m.M
	if ao == 0 {
		k = dF
		l = N
		n = bx
		goto b
	}
	dH = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[48])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[83])))
	O = Fn1761(m, lt, c+48, 1)
	a = m.M
	if O == 0 {
		o = 19
		p = 1
		goto c
	}
	dN = 19
	lu = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[82])))
	ap = Fn1762(m, O, dO)
	a = m.M
	if ap == 0 {
		w = dN
		x = O
		goto f
	}
	dP = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[48])))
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
	ly = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[48])))
	lz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[84])))
	lA = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[54])))
	lB = m.Env.PyDict_SetItem(m, ly, lz, lA)
	a = m.M
	if !(0 <= lB) {
		o = 23
		p = 1
		goto c
	}
	b2 = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[48])))
	lD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[85])))
	lE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[55])))
	lF = m.Env.PyDict_SetItem(m, lC, lD, lE)
	a = m.M
	if !(0 <= lF) {
		o = 24
		p = 1
		goto c
	}
	b3 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[48])))
	lH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[86])))
	lI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[56])))
	lJ = m.Env.PyDict_SetItem(m, lG, lH, lI)
	a = m.M
	if !(0 <= lJ) {
		o = 25
		p = 1
		goto c
	}
	b4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[48])))
	lL = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[87])))
	lM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[57])))
	lN = m.Env.PyDict_SetItem(m, lK, lL, lM)
	a = m.M
	if !(0 <= lN) {
		o = 28
		p = 1
		goto c
	}
	b5 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	lP = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[88])))
	lQ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[89])))
	lR = m.Env.PyDict_SetItem(m, lO, lP, lQ)
	a = m.M
	if !(0 <= lR) {
		o = 30
		p = 1
		goto c
	}
	b6 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[48])))
	lT = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[90])))
	lU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[91])))
	lV = m.Env.PyDict_SetItem(m, lS, lT, lU)
	a = m.M
	if !(0 <= lV) {
		o = 31
		p = 1
		goto c
	}
	b7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[48])))
	lX = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[92])))
	lY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[93])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[84])))
	P = Fn1763(m, l2)
	a = m.M
	if P == by {
		jH = by
		goto G
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[84])))
	aq = Fn1763(m, l4)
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[94])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[84])))
	Q = Fn1763(m, ma)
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[84])))
	as = Fn1763(m, mc)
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
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[95])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[84])))
	R = Fn1763(m, mi)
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[84])))
	au = Fn1763(m, mk)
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[96])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[84])))
	S = Fn1763(m, mq)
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[84])))
	aw = Fn1763(m, ms)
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[97])))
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[84])))
	T = Fn1763(m, my)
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[84])))
	ay = Fn1763(m, mA)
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
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[98])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[84])))
	U = Fn1763(m, mG)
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[84])))
	aA = Fn1763(m, mI)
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[99])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[84])))
	V = Fn1763(m, mO)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[84])))
	aC = Fn1763(m, mQ)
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
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[100])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[84])))
	W = Fn1763(m, mW)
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[84])))
	aE = Fn1763(m, mY)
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
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[101])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[84])))
	X = Fn1763(m, m4)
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[84])))
	aG = Fn1763(m, m6)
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[102])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[84])))
	Y = Fn1763(m, nc)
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[84])))
	aI = Fn1763(m, ne)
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
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[103])))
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
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[84])))
	Z = Fn1763(m, nk)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[84])))
	aK = Fn1763(m, nm)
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[104])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[84])))
	aa = Fn1763(m, ns)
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[84])))
	aM = Fn1763(m, nu)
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[105])))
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
	nz = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[89])))
	nA = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[106])))
	nB = m.Env.PyDict_SetItem(m, d, nz, nA)
	a = m.M
	if nB < bz {
		jH = bz
		goto G
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[85])))
	ab = Fn1763(m, nD)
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
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[85])))
	aO = Fn1763(m, nF)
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
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[107])))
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
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[85])))
	ac = Fn1763(m, nL)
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
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[85])))
	aQ = Fn1763(m, nN)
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[108])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[85])))
	aS = Fn1763(m, nT)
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[109])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[110])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[85])))
	aU = Fn1763(m, n1)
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
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[111])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[110])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[85])))
	aW = Fn1763(m, n9)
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
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[110])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[85])))
	ad = Fn1763(m, oe)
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
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[85])))
	aY = Fn1763(m, og)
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
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[112])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[48])))
	om = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[113])))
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
	oo = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[114])))
	op = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[89])))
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
	or = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[115])))
	os = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[116])))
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
	ou = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[117])))
	ov = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[118])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[119])))
	oy = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[120])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[121])))
	oB = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[122])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[123])))
	oE = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[124])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[125])))
	oH = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[126])))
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
	oJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[127])))
	oK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[104])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[128])))
	oN = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[129])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[130])))
	oQ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[131])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[132])))
	oT = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[133])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[134])))
	oW = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[135])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[136])))
	oZ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[137])))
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
	o1 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[138])))
	o2 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[139])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[140])))
	o5 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[141])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[142])))
	o8 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[143])))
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
	pa = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[144])))
	pb = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[145])))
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
	pd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[146])))
	pe = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[147])))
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
	pg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[148])))
	ph = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[149])))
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
	pj = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[150])))
	pk = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[151])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[152])))
	pn = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[153])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[154])))
	pq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[155])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[156])))
	pt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[157])))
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
	pv = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[158])))
	pw = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[159])))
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
	py = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[160])))
	pz = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[161])))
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
	pB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[162])))
	pC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[163])))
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
	pE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[164])))
	pF = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[165])))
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
	pH = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[166])))
	pI = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[167])))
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
	pK = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[168])))
	pL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[169])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[170])))
	pO = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[171])))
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
	pQ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[172])))
	pR = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[173])))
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
	pT = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[174])))
	pU = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[175])))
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
	pW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[176])))
	pX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[177])))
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
	pZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[178])))
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[109])))
	p1 = m.Env.PyDict_SetItem(m, b, pZ, p0)
	a = m.M
	if p1 < hn {
		s = hn
		goto d
	}
	hp = 0
	hq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[179])))
	p3 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[180])))
	p4 = m.Env.PyDict_SetItem(m, b, p2, p3)
	a = m.M
	if p4 < hp {
		s = hp
		goto d
	}
	hr = 0
	hs = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[181])))
	p6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[182])))
	p7 = m.Env.PyDict_SetItem(m, b, p5, p6)
	a = m.M
	if p7 < hr {
		s = hr
		goto d
	}
	ht = 0
	hu = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[183])))
	p9 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[110])))
	qa = m.Env.PyDict_SetItem(m, b, p8, p9)
	a = m.M
	if qa < ht {
		s = ht
		goto d
	}
	hv = 0
	hw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[184])))
	qc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[185])))
	qd = m.Env.PyDict_SetItem(m, b, qb, qc)
	a = m.M
	if qd < hv {
		s = hv
		goto d
	}
	hx = 0
	hy = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[186])))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[187])))
	qg = m.Env.PyDict_SetItem(m, b, qe, qf)
	a = m.M
	if qg < hx {
		s = hx
		goto d
	}
	hz = 0
	hA = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[188])))
	qi = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[94])))
	qj = m.Env.PyDict_SetItem(m, b, qh, qi)
	a = m.M
	if qj < hz {
		s = hz
		goto d
	}
	hB = 0
	hC = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[189])))
	ql = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[99])))
	qm = m.Env.PyDict_SetItem(m, b, qk, ql)
	a = m.M
	if qm < hB {
		s = hB
		goto d
	}
	hD = 0
	hE = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[190])))
	qo = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[191])))
	qp = m.Env.PyDict_SetItem(m, b, qn, qo)
	a = m.M
	if qp < hD {
		s = hD
		goto d
	}
	hF = 0
	hG = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[192])))
	qr = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[100])))
	qs = m.Env.PyDict_SetItem(m, b, qq, qr)
	a = m.M
	if qs < hF {
		s = hF
		goto d
	}
	hH = 0
	hI = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[193])))
	qu = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[101])))
	qv = m.Env.PyDict_SetItem(m, b, qt, qu)
	a = m.M
	if qv < hH {
		s = hH
		goto d
	}
	hJ = 0
	hK = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[194])))
	qx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[102])))
	qy = m.Env.PyDict_SetItem(m, b, qw, qx)
	a = m.M
	if qy < hJ {
		s = hJ
		goto d
	}
	hL = 0
	hM = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[195])))
	qA = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[103])))
	qB = m.Env.PyDict_SetItem(m, b, qz, qA)
	a = m.M
	if qB < hL {
		s = hL
		goto d
	}
	hN = 0
	hO = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[196])))
	qD = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[95])))
	qE = m.Env.PyDict_SetItem(m, b, qC, qD)
	a = m.M
	if qE < hN {
		s = hN
		goto d
	}
	hP = 0
	hQ = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[197])))
	qG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[96])))
	qH = m.Env.PyDict_SetItem(m, b, qF, qG)
	a = m.M
	if qH < hP {
		s = hP
		goto d
	}
	hR = 0
	hS = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[198])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[97])))
	qK = m.Env.PyDict_SetItem(m, b, qI, qJ)
	a = m.M
	if qK < hR {
		s = hR
		goto d
	}
	hT = 0
	hU = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[199])))
	qM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[200])))
	qN = m.Env.PyDict_SetItem(m, b, qL, qM)
	a = m.M
	if qN < hT {
		s = hT
		goto d
	}
	hV = 0
	hW = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[201])))
	qP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[202])))
	qQ = m.Env.PyDict_SetItem(m, b, qO, qP)
	a = m.M
	if qQ < hV {
		s = hV
		goto d
	}
	hX = 0
	hY = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[203])))
	qS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[204])))
	qT = m.Env.PyDict_SetItem(m, b, qR, qS)
	a = m.M
	if qT < hX {
		s = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[205])))
	qV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[206])))
	qW = m.Env.PyDict_SetItem(m, b, qU, qV)
	a = m.M
	if qW < hZ {
		bl = hZ
		goto i
	}
	h1 = 0
	h2 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[207])))
	qY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[98])))
	qZ = m.Env.PyDict_SetItem(m, b, qX, qY)
	a = m.M
	if qZ < h1 {
		bl = h1
		goto i
	}
	h3 = 0
	h4 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[208])))
	q1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[209])))
	q2 = m.Env.PyDict_SetItem(m, b, q0, q1)
	a = m.M
	if q2 < h3 {
		bl = h3
		goto i
	}
	h5 = 0
	h6 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[210])))
	q4 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[211])))
	q5 = m.Env.PyDict_SetItem(m, b, q3, q4)
	a = m.M
	if q5 < h5 {
		bl = h5
		goto i
	}
	h7 = 0
	h8 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[212])))
	q7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[213])))
	q8 = m.Env.PyDict_SetItem(m, b, q6, q7)
	a = m.M
	if q8 < h7 {
		bl = h7
		goto i
	}
	h9 = 0
	ia = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[48])))
	ra = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[214])))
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
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[89])))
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
	rg = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[48])))
	rh = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[215])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[73])))
	rk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[216])))
	rl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[48])))
	rm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[217])))
	A = Fn1764(m, a8+713200, rj, rk, rl, rm)
	a = m.M
	if A == 0 {
		o = 139
		p = 1
		goto c
	}
	rn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ro = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = cg
	ij = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ij {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij + 1
b6:
	ik = 0
	il = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[48])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[73])))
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
	rs = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[72])))
	rt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[216])))
	ru = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	rv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[218])))
	ae = Fn1764(m, a9+713216, rs, rt, ru, rv)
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
	rx = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[48])))
	ry = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[72])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[219])))
	rB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[216])))
	rC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
	rD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[220])))
	af = Fn1764(m, ba+713232, rA, rB, rC, rD)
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
	rF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[48])))
	rG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[219])))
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
	rI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[221])))
	rJ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[216])))
	rK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[48])))
	rL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[222])))
	ag = Fn1764(m, bb+713248, rI, rJ, rK, rL)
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
	rN = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[48])))
	rO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[221])))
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
	rQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[71])))
	rR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[216])))
	rS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[223])))
	j = Fn1765(m, rQ, rR, rS)
	a = m.M
	if j == 0 {
		o = 195
		p = 1
		goto c
	}
	bA = 239
	bc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[224])))
	rU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[216])))
	rV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
	rW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[225])))
	u = Fn1764(m, bc+713264, rT, rU, rV, rW)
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
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[226])))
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
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[88])))
	iB = Fn1763(m, r1)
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
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = r3 + 836
	r4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r5 = m.G23
	r6 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[227])))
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
	r9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[228])))
	sa = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[216])))
	sb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[48])))
	sc = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
	B = Fn1764(m, bd+713280, r9, sa, sb, sc)
	a = m.M
	if B == 0 {
		w = iH
		x = j
		goto f
	}
	sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sf = m.G23
	sg = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[230])))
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
	sj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[231])))
	sk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[216])))
	sl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[48])))
	sm = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[232])))
	C = Fn1764(m, be+713296, sj, sk, sl, sm)
	a = m.M
	if C == 0 {
		w = iN
		x = j
		goto f
	}
	sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sp = m.G23
	sq = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[233])))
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
	st = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[234])))
	su = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[216])))
	sv = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
	sw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[235])))
	D = Fn1764(m, bf+713312, st, su, sv, sw)
	a = m.M
	if D == 0 {
		w = iT
		x = j
		goto f
	}
	sx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sz = m.G23
	sA = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[236])))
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
	sD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[237])))
	sE = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[216])))
	sF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	sG = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[238])))
	E = Fn1764(m, bg+713328, sD, sE, sF, sG)
	a = m.M
	if E == 0 {
		w = iZ
		x = j
		goto f
	}
	sH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sJ = m.G23
	sK = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[239])))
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
	sN = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[240])))
	sO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[216])))
	sP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[241])))
	F = Fn1764(m, bh+713344, sN, sO, sP, sQ)
	a = m.M
	if F == 0 {
		w = i5
		x = j
		goto f
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sT = m.G23
	sU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[242])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[243])))
	sY = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[216])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[244])))
	G = Fn1764(m, bi+713360, sX, sY, sZ, s0)
	a = m.M
	if G == 0 {
		w = jb
		x = j
		goto f
	}
	s1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s3 = m.G23
	s4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[245])))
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
	s7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[246])))
	s8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[216])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[48])))
	ta = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[247])))
	H = Fn1764(m, bj+713376, s7, s8, s9, ta)
	a = m.M
	if H == 0 {
		w = jh
		x = j
		goto f
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	td = m.G23
	te = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[248])))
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
	th = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[249])))
	ti = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[216])))
	tj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	tk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[250])))
	I = Fn1764(m, bk+713392, th, ti, tj, tk)
	a = m.M
	if I == 0 {
		w = jn
		x = j
		goto f
	}
	tl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	tm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tn = m.G23
	to = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[251])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[71])))
	ts = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[51])))
	ah = Fn1767(m, tr, ts, j)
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
	tu = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[48])))
	tv = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[71])))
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
	tx = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[48])))
	ty = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[252])))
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
	m.Env.PyErr_SetString(m, tK, tI+11730)
	a = m.M
	goto g
a8:
	j1 = 0
	goto a9
}
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[253])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ac, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	c = e
b:
	if d != 0 {
		k = d
		goto o
	}
	ad = m.Env.PyImport_ImportModuleLevelObject(m, l0, Y, j, c, int32(0))
	a = m.M
	k = ad
o:
	if c == 0 {
		f = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = k
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		l = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
p:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto q
	}
	return 0
i:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, aa)
	a = m.M
	if x != 0 {
		goto t
	}
	y = 6
u:
	if x == -1 {
		goto v
	}
	r = y
w:
	if r == 0 {
		goto x
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto p
	}
j:
	v = -1
	goto k
r:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto y
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto z
	}
	E = 0
A:
	p = E
y:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
x:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto s
	}
	n = b
	goto d
t:
	y = 0
	goto u
v:
	r = 5
	goto w
z:
	E = -1
	goto A
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	jk = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[254])))
	if l0 == jk {
		goto cu
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = m.G11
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
	Fn8617(m, rR+7595, d5, rR+2566)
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
	sy = m.G26
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = Fn8652(m, jA, sz, sx)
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
	sk = m.G12
	if jl == sk {
		wt = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		gD = base.F64_eq(wt, float64(1))
		goto aH
	}
	jm = 0
	sl = m.Env.PyObject_RichCompare(m, l0, jk, int32(2))
	a = m.M
	jn = Fn8720(m, sl)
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
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[255])))
	aR = Fn8616(m, sn, b+196, -2147483648)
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
	aS = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[256])))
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
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[257])))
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
	Fn8613(m, aT, q, ac, r)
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
	jC = Fn8752(m, l0, b7)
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
	sB = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gL
	sC = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[258])))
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
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[259])))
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
	wp = Fn8746(m)
	a = m.M
	if wp != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q1
	q4 = m.G1
	if a7 != 0 {
		goto cY
	}
	q5 = 26280
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q4 + q5
	wq = m.G39
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = m.Env.PyErr_Format(m, wr, q4+49410, b+32)
	a = m.M
cX:
	q7 = 0
	q8 = 0
	q9 = a7
	goto aU
q:
	bj = 0
	Fn8599(m, bj)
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
	uM = m.G22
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
	v4 = m.G16
	if p2 == v4 {
		goto c4
	}
	v5 = m.G22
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
	in = Fn8616(m, bi, fq, fp)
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
	sG = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sH
	j6 = b + 192 | 4
	sI = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[262])))
	sJ = m.G20
	gO = *(*int32)(unsafe.Add(a, uint32(sJ)+4))
	if sI != gO {
		goto de
	}
	j7 = 24
df:
	sM = m.G20
	j8 = *(*int32)(unsafe.Add(a, uint32(sM+j7)))
	if j8 == 0 {
		goto a8
	}
	sN = m.G20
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
	eq = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[263])))
	gP = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[262])))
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
	sW = m.G22
	if kh == sW {
		goto dk
	}
	sX = m.G16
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
	s1 = m.G22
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
	uc = m.G16
	if mD == uc {
		goto dr
	}
	ud = m.G22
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
	sP = m.G20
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
	Fn8599(m, ae)
	a = m.M
	Fn8599(m, ad)
	a = m.M
	s6 = m.G33
	if d == s6 {
		goto bk
	}
	s7 = m.G34
	if d == s7 {
		goto bk
	}
	s8 = m.G5
	if d != s8 {
		goto dw
	}
bk:
	s9 = m.G33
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
	s3 = m.G37
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = Fn8643(m, kt, s4)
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
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[264])))
	af = Fn8614(m, tb)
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
	ex = Fn8616(m, cT, kG, kF)
	a = m.M
	Fn8599(m, gY)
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
	b9 = Fn8703(m, aX, gZ, gZ)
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
	kN = Fn8707(m, d, kM)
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
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[265])))
	i = Fn8614(m, th)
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
	ti = m.G22
	if kQ == ti {
		goto dG
	}
	tj = m.G16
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
	tm = m.G22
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
	l3 = Fn8714(m, t, D)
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
	tr = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = tr
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	ts = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[266])))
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
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[267])))
	eE = m.Env.PyObject_VectorcallMethod(m, tu, b+192, int32(-2147483647), a0)
	a = m.M
	Fn8599(m, d)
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
	to = m.G37
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = Fn8643(m, k0, tp)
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
	tv = m.G22
	if lb == tv {
		goto dW
	}
	tw = m.G16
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
	tz = m.G22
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
	tE = m.G16
	if lr == tE {
		goto d2
	}
	tF = m.G22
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
	Fn8599(m, cW)
	a = m.M
	Fn8599(m, cV)
	a = m.M
	tR = Fn8753(m, eF, a3)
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
	Fn8599(m, ch)
	a = m.M
	Fn8599(m, cg)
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
	tS = Fn8746(m)
	a = m.M
	if tS != 0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	lR = m.G1
	if cb != 0 {
		goto d6
	}
	lS = 26280
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR + lS
	tT = m.G39
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, lR+49410, b+80)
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
	Fn8599(m, cW)
	a = m.M
	Fn8599(m, cV)
	a = m.M
	hb = 0
	Fn8599(m, hb)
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
	tB = m.G37
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = Fn8643(m, lm, tC)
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
	tI = m.G39
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, tH+98481, b+48)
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
	lz = 26280
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ly + lz
	tL = m.G39
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, ly+49410, b+64)
	a = m.M
	c1 = j
	c2 = hd
	goto h
ed:
	lz = 99017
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
	tQ = Fn8745(m, tP, 2)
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
	lS = 99017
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
	eO = Fn8616(m, a5, eN, eM)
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
	c6 = Fn8703(m, a6, hk, hk)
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
	mm = Fn8707(m, d, ml)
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
	t0 = m.G11
	t1 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[254])))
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
	t8 = m.G12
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
	t4 = m.G11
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
	ug = m.G39
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_Format(m, uh, uf+98481, b)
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
	mL = 26280
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mK + mL
	uj = m.G39
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_Format(m, uk, mK+49410, b+16)
	a = m.M
	fz = hp
	goto p
eB:
	mL = 99017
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
	uo = Fn8745(m, un, 2)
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
	ur = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = us
	na = b + 192 | 4
	ut = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[262])))
	uu = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(uu)+4))
	if ut != hy {
		goto eG
	}
	nb = 24
eH:
	ux = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(ux+nb)))
	if nc == 0 {
		goto bQ
	}
	uy = m.G20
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
	eT = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[263])))
	hz = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[262])))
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
	uH = m.G22
	if nl == uH {
		goto eM
	}
	uI = m.G16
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
	uA = m.G20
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
	wl = Fn8746(m)
	a = m.M
	if wl != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qJ
	qM = m.G1
	if bh != 0 {
		goto eS
	}
	qN = 26280
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qM + qN
	wm = m.G39
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = m.Env.PyErr_Format(m, wn, qM+49410, b+128)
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
	Fn8599(m, ai)
	a = m.M
	Fn8599(m, aj)
	a = m.M
	uR = m.G33
	if c == uR {
		goto bX
	}
	uS = m.G34
	if c == uS {
		goto bX
	}
	uT = m.G5
	if c != uT {
		goto eU
	}
bX:
	uU = m.G33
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
	uO = m.G37
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn8643(m, nJ, uP)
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
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[264])))
	ak = Fn8614(m, uW)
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
	eZ = Fn8616(m, dg, nX, nW)
	a = m.M
	Fn8599(m, hH)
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
	cl = Fn8703(m, a9, hI, hI)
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
	n4 = Fn8707(m, c, n3)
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
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[265])))
	h = Fn8614(m, u2)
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
	u3 = m.G22
	if n7 == u3 {
		goto e4
	}
	u4 = m.G16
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
	u7 = m.G22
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
	B = Fn8616(m, be, fi, fh)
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
	vc = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	vd = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[266])))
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
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[267])))
	e6 = m.Env.PyObject_VectorcallMethod(m, vf, b+192, int32(-2147483647), bb)
	a = m.M
	Fn8599(m, c)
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
	u9 = m.G37
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	vb = Fn8643(m, oi, va)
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
	vg = m.G22
	if os == vg {
		goto fm
	}
	vh = m.G16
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
	vk = m.G22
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
	vp = m.G16
	if oH == vp {
		goto fs
	}
	vq = m.G22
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
	Fn8599(m, cn)
	a = m.M
	Fn8599(m, co)
	a = m.M
	Fn8599(m, cm)
	a = m.M
	vG = Fn8753(m, e8, bd)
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
	Fn8599(m, cy)
	a = m.M
	Fn8599(m, cz)
	a = m.M
	Fn8599(m, cw)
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
	vH = Fn8746(m)
	a = m.M
	if vH != 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h4
	vI = m.G1
	vJ = m.G39
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vL = m.Env.PyErr_Format(m, vK, vI+49410, b+176)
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
	Fn8599(m, cm)
	a = m.M
	Fn8599(m, cn)
	a = m.M
	Fn8599(m, co)
	a = m.M
	oF = 0
	Fn8599(m, oF)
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
	vm = m.G37
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = Fn8643(m, oC, vn)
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
	vu = m.G39
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+98481, b+144)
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
	oQ = 26280
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oP + oQ
	vx = m.G39
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, oP+49410, b+160)
	a = m.M
	fg = h0
	goto E
fD:
	oQ = 99017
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
		h4 = vA + 26280
		h5 = o1
		goto aB
	}
	vC = m.G1
	cq = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cq == 0 {
		h3 = 1
		h4 = vC + 99017
		h5 = 0
		goto aB
	}
	vD = m.G1
	dm = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dm == 0 {
		h3 = 2
		h4 = vD + 26280
		h5 = cq
		goto aB
	}
	o2 = 0
	vE = m.T0[ff].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	vF = Fn8745(m, vE, 3)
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
	pu = Fn8714(m, p, B)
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
	fl = Fn8616(m, bf, fk, fj)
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
	dt = Fn8703(m, bg, ia, ia)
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
	pO = Fn8707(m, c, pN)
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
	vS = m.G11
	vT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[254])))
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
	v0 = m.G12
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
	vW = m.G11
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
	v8 = m.G39
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_Format(m, v9, v7+98481, b+96)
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
	qa = 26280
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p9 + qa
	wb = m.G39
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_Format(m, wc, p9+49410, b+112)
	a = m.M
	fs = ih
	goto A
f4:
	qa = 99017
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
	wg = Fn8745(m, wf, 2)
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
	qN = 99017
	goto eT
cY:
	q5 = 99017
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
