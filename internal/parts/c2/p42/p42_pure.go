//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p41"
	"unsafe"
)

func Fn2013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var lz, b, eP, eQ, lA, lB, eR, lC, lD, lE, z, k, lF, bM, lG, lH int32
	var dM, lI, lJ, lK, eS, S, lL, lM, lN, lO, lP, dN, eT, eU, eV, lQ int32
	var bN, eW, eX, lR, eY, lS, eZ, lT, lU, lV, lW, e0, e1, e2, e3, lX int32
	var lY, e4, lZ, l2, l3, bz, l4, l5, bO, e5, e6, e7, e8, e9, dO, l6 int32
	var l7, aE, fa, fb, fc, l8, l9, ma, fd, fe, mb, mc, ff, md, me, mf int32
	var A, mg, bP, mh, mi, dP, mj, mk, ml, fg, T, mm, mn, mo, mp, mq int32
	var dQ, fh, fi, fj, mr, bQ, fk, fl, fm, ms, mt, fn, mu, fo, mv, fp int32
	var mw, mx, my, mz, fq, fr, fs, ft, mA, mB, fu, mC, mD, mE, bA, bR int32
	var mF, mG, bS, fv, fw, fx, fy, fz, dR, mH, mI, aF, fA, fB, fC, mJ int32
	var mK, mL, fD, fE, mM, mN, fF, mO, mP, mQ, B, mR, bT, mS, mT, dS int32
	var mU, mV, mW, fG, U, mX, mY, mZ, m0, m1, dT, fH, fI, fJ, m2, bU int32
	var fK, fL, fM, fN, m3, m4, fO, m5, m6, m7, bB, m8, m9, bV, fP, fQ int32
	var fR, fS, fT, dU, na, nb, aG, fU, fV, fW, nc, nd, ne, fX, fY, nf int32
	var ng, fZ, nh, ni, nj, C, nk, bW, nl, nm, dV, nn, no, np, f0, V int32
	var nq, nr, ns, nt, nu, dW, f1, f2, f3, nv, bX, f4, f5, f6, f7, nw int32
	var nx, f8, ny, nz, nA, h, f9, nB, ga, nC, gb, nD, nE, aH, gc, gd int32
	var ge, gf, dX, nF, nG, at, nH, nI, dY, dZ, gg, gh, gi, gj, d0, bY int32
	var gk, gl, bZ, gm, gn, d1, gp, gq, W, gr, nJ, gs, nK, gt, nL, nM int32
	var L, gu, gv, gw, gx, nN, nO, nP, nQ, i, gy, gz, gA, nR, nS, gB int32
	var nT, nU, nV, D, nW, b0, nX, nY, d2, nZ, n0, n1, gC, X, n2, n3 int32
	var n4, n5, n6, d3, gD, gE, gF, n7, b1, gG, gH, gI, d4, n8, n9, Y int32
	var gJ, gK, gL, gM, gN, gO, oa, ob, gP, cS, gQ, gR, gS, gT, gU, j int32
	var d, e, gV, oc, od, gW, oe, of, og, E, gX, oh, b2, oi, oj, d5 int32
	var ok, ol, om, gY, Z, on, oo, op, oq, or, d6, gZ, g0, g1, os, b3 int32
	var g2, g3, g4, ot, d7, ou, b4, g5, g6, ov, ow, ox, g7, aa, oy, g8 int32
	var oz, g9, oA, oB, N, d8, ha, hb, bC, ab, hc, oC, oD, oE, d9, ea int32
	var hd, he, hf, hg, bD, b5, hh, hi, cT, hj, hk, hl, hm, hn, ho, hp int32
	var hq, c, bE, f, hr, oF, oG, hs, oH, oI, oJ, O, cU, oK, eb, ht int32
	var hu, hv, hw, oL, oM, oN, oO, w, hx, hy, hz, hA, oP, oQ, hB, hC int32
	var hD, cV, hE, oR, hF, oS, cW, ec, cX, cY, hG, cZ, x, b6, aI, P int32
	var oT, oU, hH, oV, ed, hI, ee, hJ, ef, hK, eg, hL, hM, oW, oX, oY int32
	var hN, hO, hP, hQ, oZ, hR, o0, hS, o1, o2, I, hT, o3, o4, hU, c0 int32
	var hV, eh, hW, hX, hY, hZ, h0, h1, g, o5, h2, o6, h3, o7, o8, J int32
	var b7, o9, pa, pb, pc, h4, h5, h6, h7, h8, pd, c1, pe, h9, pf, pg int32
	var F, ph, pi, ia, pj, ib, pk, pl, pm, pn, au, ic, id, ie, ig, ih int32
	var po, pp, c2, ii, ij, ik, il, pq, im, pr, ps, bF, in, io, ip, pt int32
	var pu, iq, pv, ir, pw, px, av, py, is, pz, it, pA, pB, aJ, iu, iv int32
	var iw, ix, iy, iz, pC, iA, pD, iB, pE, pF, c3, bG, pG, pH, iC, pI int32
	var iD, pJ, pK, c4, c5, pL, ei, aK, pM, iE, pN, iF, pO, pP, ej, iG int32
	var G, pQ, pR, aw, pS, iH, pT, iI, pU, pV, l, iJ, iK, pW, iL, pX int32
	var iM, pY, pZ, H, iN, iO, p0, iP, p1, K, iQ, iR, p2, iS, p3, Q int32
	var b8, iT, iU, p4, iV, p5, ac, c6, iW, iX, p6, iY, p7, ax, ek, iZ int32
	var i0, p8, i1, p9, aL, i2, i3, i4, qa, i5, qb, bH, qc, qd, el, em int32
	var i6, i7, i8, i9, bI, c7, ja, jb, qe, qf, qg, aM, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, jz, R, jA, jB, qh, qi, en, jC, jD, ay, qj, eo, qk int32
	var ep, jE, jF, c8, az, aA, aB, eq, er, es, et, eu, ev, aN, b9, ca int32
	var cb, cc, cd, jG, jH, jI, jJ, jK, jL, ew, ex, ey, ez, eA, eB, ce int32
	var cf, eC, c9, da, db, dc, dd, de, df, dg, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, bJ, cg, ch, ci, cj, jV, jW, jX, jY, jZ, j0, aO, bK int32
	var aP, aQ, aR, j1, j2, j3, j4, j5, j6, j7, j8, j9, dh, ka, kb, kc int32
	var kd, ke, kf, kg, kh, aS, aT, aU, aV, aW, aX, aY, aZ, a0, ki, a1 int32
	var kj, y, di, dj, dk, dl, dm, kk, dn, do, dp, dq, dr, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var bL, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, kW, kX, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, kY, kZ, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, lj, lk, ll, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, dI, aC, aD, dJ, n, o, p, q, r, s, t, u, v, lm, eM int32
	var eN, cN, eO, cO, cP, cQ, cR, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var lw, bw, bx, by, lx, ly, dK, dL int32
	lz = m.G0
	b = lz - 48
	m.G0 = b
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eP {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eP + 1
bH:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lA = m.G10
	lB = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[0])))
	if eQ == lA {
		goto bI
	}
	lC = m.G38
	if eQ != lC {
		goto bJ
	}
bI:
	lD = Fn2014(m, l1, eR)
	a = m.M
	z = lD
bK:
	k = 0
	if z != 0 {
		goto bL
	}
	dI = 181
E:
	aC = dI
	aD = 0
b:
	dJ = 0
	n = l1
	o = b
	p = dJ
	q = k
	r = aC
	s = aD
	t = dJ
	u = dJ
	v = dJ
a:
	lm = m.G1
	Fn1960(m, lm+5230, r, lm+2131)
	a = m.M
	eM = n
	eN = o
	cN = p
	eO = q
	cO = s
	cP = t
	cQ = u
	cR = v
bM:
	if cP == 0 {
		goto F
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ln {
		goto F
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lo
	if lo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
F:
	if cQ == 0 {
		goto G
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lp {
		goto G
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lq
	if lq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
G:
	if cN == 0 {
		goto H
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lr {
		goto H
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ls
	if ls != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
H:
	if cR == 0 {
		goto I
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lt {
		goto I
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lu
	if lu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
I:
	if cO == 0 {
		goto J
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lv {
		goto J
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lw
	if lw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
J:
	if eM == 0 {
		dK = eN
		dL = eO
		goto K
	}
	bw = eM
	bx = eN
	by = eO
i:
	lx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lx {
		dK = bx
		dL = by
		goto K
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ly
	if ly != 0 {
		dK = bx
		dL = by
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	dK = bx
	dL = by
K:
	m.G0 = dK + 48
	return dL
bJ:
	lE = m.Env.PyObject_GetItem(m, l1, eR)
	a = m.M
	z = lE
	goto bK
bL:
	lF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[1])))
	lG = m.G5
	if bM != lG {
		goto bN
	}
	lH = m.G5
	if z != lH {
		goto j
	}
	bN = 1
k:
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto af
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eX
	if eX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	if bN == 0 {
		goto bO
	}
	lR = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[2])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if eZ == 0 {
		goto bP
	}
	lT = m.G12
	lU = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eY, lT)
	a = m.M
	e0 = lU
bQ:
	e1 = 0
	if e1 <= e0 {
		goto bR
	}
	aC = 182
	aD = e1
	goto b
L:
	n = eD
	o = eE
	p = eK
	q = eF
	r = eG
	s = eH
	t = eI
	u = eJ
	v = eL
	goto a
ag:
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
	eD = lc
	eE = ld
	eF = le
	eG = lf
	eH = lg
	eI = lh
	eJ = li
	eK = lj
	eL = lk
	goto L
l:
	if br == 0 {
		goto M
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < k0 {
		goto M
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = k1
	if k1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
M:
	if bs == 0 {
		goto N
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < k2 {
		goto N
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = k3
	if k3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if bt == 0 {
		goto O
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < k4 {
		goto O
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = k5
	if k5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if bu == 0 {
		goto P
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < k6 {
		goto P
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = k7
	if k7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
P:
	if bv == 0 {
		goto Q
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k8 {
		goto Q
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = k9
	if k9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if bq == 0 {
		eD = bh
		eE = bi
		eF = bj
		eG = bk
		eH = bl
		eI = bm
		eJ = bn
		eK = bo
		eL = bp
		goto L
	}
	la = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < la {
		eD = bh
		eE = bi
		eF = bj
		eG = bk
		eH = bl
		eI = bm
		eJ = bn
		eK = bo
		eL = bp
		goto L
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lb
	if lb != 0 {
		n = bh
		o = bi
		p = bo
		q = bj
		r = bk
		s = bl
		t = bm
		u = bn
		v = bp
		goto a
	}
	lc = bh
	ld = bi
	le = bj
	lf = bk
	lg = bl
	lh = bm
	li = bn
	lj = bo
	lk = bp
	ll = bq
	goto ag
ah:
	kY = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kY {
		bh = ds
		bi = dt
		bj = dv
		bk = dw
		bl = dx
		bm = dy
		bn = dz
		bo = dA
		bp = dB
		bq = dC
		br = dD
		bs = dE
		bt = dF
		bu = dG
		bv = dH
		goto l
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = kZ
	if kZ != 0 {
		bh = ds
		bi = dt
		bj = dv
		bk = dw
		bl = dx
		bm = dy
		bn = dz
		bo = dA
		bp = dB
		bq = dC
		br = dD
		bs = dE
		bt = dF
		bu = dG
		bv = dH
		goto l
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	bh = ds
	bi = dt
	bj = dv
	bk = dw
	bl = dx
	bm = dy
	bn = dz
	bo = dA
	bp = dB
	bq = dC
	br = dD
	bs = dE
	bt = dF
	bu = dG
	bv = dH
	goto l
m:
	if cA == 0 {
		bh = cz
		bi = b
		bj = k
		bk = cB
		bl = cC
		bm = cD
		bn = cE
		bo = cF
		bp = cG
		bq = cH
		br = cI
		bs = cJ
		bt = cK
		bu = cL
		bv = cM
		goto l
	}
	ds = cz
	dt = b
	du = cA
	dv = k
	dw = cB
	dx = cC
	dy = cD
	dz = cE
	dA = cF
	dB = cG
	dC = cH
	dD = cI
	dE = cJ
	dF = cK
	dG = cL
	dH = cM
	goto ah
R:
	kW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kW {
		cz = cl
		cA = cm
		cB = cn
		cC = co
		cD = cp
		cE = cq
		cF = cr
		cG = cs
		cH = ct
		cI = cu
		cJ = cv
		cK = cw
		cL = cx
		cM = cy
		goto m
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kX
	if kX != 0 {
		cz = cl
		cA = cm
		cB = cn
		cC = co
		cD = cp
		cE = cq
		cF = cr
		cG = cs
		cH = ct
		cI = cu
		cJ = cv
		cK = cw
		cL = cx
		cM = cy
		goto m
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	cz = cl
	cA = cm
	cB = cn
	cC = co
	cD = cp
	cE = cq
	cF = cr
	cG = cs
	cH = ct
	cI = cu
	cJ = cv
	cK = cw
	cL = cx
	cM = cy
	goto m
e:
	if a2 == 0 {
		cz = a3
		cA = a4
		cB = a5
		cC = a6
		cD = a7
		cE = a8
		cF = a9
		cG = ba
		cH = bb
		cI = bc
		cJ = bd
		cK = be
		cL = bf
		cM = bg
		goto m
	}
	ck = a2
	cl = a3
	cm = a4
	cn = a5
	co = a6
	cp = a7
	cq = a8
	cr = a9
	cs = ba
	ct = bb
	cu = bc
	cv = bd
	cw = be
	cx = bf
	cy = bg
	goto R
ai:
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
	a2 = kG
	a3 = kH
	a4 = kJ
	a5 = kK
	a6 = kL
	a7 = kM
	a8 = kN
	a9 = kO
	ba = kP
	bb = kQ
	bc = kR
	bd = kS
	be = kT
	bf = kU
	bg = kV
	goto e
c:
	kE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kE {
		a2 = ad
		a3 = ae
		a4 = ag
		a5 = ah
		a6 = ai
		a7 = aj
		a8 = ak
		a9 = al
		ba = am
		bb = an
		bc = ao
		bd = ap
		be = aq
		bf = ar
		bg = as
		goto e
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kF
	if kF != 0 {
		a2 = ad
		a3 = ae
		a4 = ag
		a5 = ah
		a6 = ai
		a7 = aj
		a8 = ak
		a9 = al
		ba = am
		bb = an
		bc = ao
		bd = ap
		be = aq
		bf = ar
		bg = as
		goto e
	}
	kG = ad
	kH = ae
	kI = af
	kJ = ag
	kK = ah
	kL = ai
	kM = aj
	kN = ak
	kO = al
	kP = am
	kQ = an
	kR = ao
	kS = ap
	kT = aq
	kU = ar
	kV = as
	goto ai
aj:
	bL = 0
	ad = ku
	ae = kv
	af = kw
	ag = bL
	ah = kx
	ai = ky
	aj = kz
	ak = kA
	al = kB
	am = kC
	an = kD
	ao = bL
	ap = bL
	aq = bL
	ar = bL
	as = bL
	goto c
ak:
	ku = kl
	kv = km
	kw = kn
	kx = ko
	ky = kp
	kz = kq
	kA = kr
	kB = ks
	kC = kt
	kD = 0
	goto aj
n:
	dr = 0
	kl = dr
	km = l1
	kn = dn
	ko = do
	kp = dr
	kq = dp
	kr = dq
	ks = dr
	kt = dr
	goto ak
o:
	kk = 0
	dn = dl
	do = dm
	dp = kk
	dq = kk
	goto n
p:
	dn = di
	do = dj
	dp = dk
	dq = 0
	goto n
bS:
	lQ = m.Env.PyUnicode_Equal(m, z, bM)
	a = m.M
	bN = base.B2i32(lQ != 0)
	goto k
j:
	eS = 181
	S = m.Env.PyObject_RichCompare(m, z, bM, int32(2))
	a = m.M
	if S == 0 {
		dl = z
		dm = eS
		goto o
	}
	lL = m.G12
	if S == lL {
		goto al
	}
	lM = m.G11
	if S == lM {
		goto al
	}
	lN = m.G5
	if S != lN {
		goto bT
	}
al:
	lO = m.G12
	dN = base.B2i32(S == lO)
bU:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	eV = 0
	if eV <= dN {
		bN = dN
		goto k
	}
	di = z
	dj = eS
	dk = eV
	goto p
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lI = m.G23
	if dM == lI {
		goto j
	}
	lJ = m.G24
	if dM != lJ {
		goto bV
	}
	if z != bM {
		goto j
	}
	bN = 1
	goto k
bV:
	lK = m.G25
	if dM != lK {
		goto j
	}
	if z != bM {
		goto bS
	}
	bN = 1
	goto k
bT:
	lP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dN = lP
	goto bU
f:
	ki = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ki <= 1073741823 {
		goto bW
	}
	a1 = 0
	a2 = aS
	a3 = aT
	a4 = aV
	a5 = aW
	a6 = a1
	a7 = aX
	a8 = aY
	a9 = aZ
	ba = a0
	bb = a1
	bc = a1
	bd = a1
	be = a1
	bf = a1
	bg = a1
	goto e
an:
	kh = 0
	aS = kh
	aT = ka
	aU = kb
	aV = kh
	aW = kc
	aX = kd
	aY = ke
	aZ = kf
	a0 = kg
	goto f
ao:
	dh = 0
	ka = l1
	kb = l0
	kc = j9
	kd = dh
	ke = dh
	kf = dh
	kg = dh
	goto an
q:
	j1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < j1 {
		goto ap
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = j2
	if j2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ap:
	if aP == 0 {
		goto S
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j3 {
		goto S
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j4
	if j4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	if aQ == 0 {
		goto T
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j5 {
		goto T
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j6
	if j6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	if aO == 0 {
		bw = l1
		bx = b
		by = aR
		goto i
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < j7 {
		bw = l1
		bx = b
		by = aR
		goto i
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j8
	if j8 != 0 {
		bw = l1
		bx = b
		by = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	bw = l1
	bx = b
	by = aR
	goto i
aq:
	j0 = m.G1
	Fn1960(m, j0+5230, jZ, j0+2131)
	a = m.M
	aO = jV
	bK = jW
	aP = jX
	aQ = jY
	aR = 0
	goto q
g:
	jV = 0
	jW = cg
	jX = ch
	jY = ci
	jZ = cj
	goto aq
ar:
	aO = 0
	bK = bO
	aP = aE
	aQ = 0
	aR = aE
	goto q
bO:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mb = m.G10
	mc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[0])))
	if fe == mb {
		goto bX
	}
	md = m.G38
	if fe != md {
		goto bY
	}
bX:
	me = Fn2014(m, l1, ff)
	a = m.M
	A = me
bZ:
	if A != 0 {
		goto b0
	}
	dI = 188
	goto E
bP:
	lV = m.G12
	lW = m.Env.PyObject_SetAttr(m, l0, eY, lV)
	a = m.M
	e0 = lW
	goto bQ
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e2 + 1
b1:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lX = m.G10
	lY = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[3])))
	if e3 == lX {
		goto b2
	}
	lZ = m.G38
	if e3 != lZ {
		goto b3
	}
b2:
	l2 = Fn2014(m, l1, e4)
	a = m.M
	bz = l2
b4:
	if bz != 0 {
		goto b5
	}
	j9 = 183
	goto ao
b3:
	l3 = m.Env.PyObject_GetItem(m, l1, e4)
	a = m.M
	bz = l3
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bO = m.Env.PyObject_VectorcallMethod(m, l5, b, int32(-2147483646), int32(0))
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e5 {
		goto as
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
as:
	e7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	if bO == 0 {
		aC = 183
		aD = 0
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e9 + 1
b6:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aE = m.Env.PyObject_VectorcallMethod(m, l7, b, int32(-2147483647), dO)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fa {
		goto au
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fb
	if fb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
au:
	if aE == 0 {
		cg = bO
		ch = dO
		ci = 0
		cj = 184
		goto g
	}
	fc = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[3])))
	ma = m.Env.PyObject_SetItem(m, aE, l9, bO)
	a = m.M
	if !(fc <= ma) {
		cg = bO
		ch = aE
		ci = fc
		cj = 185
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fd + 1
	goto ar
bY:
	mf = m.Env.PyObject_GetItem(m, l1, ff)
	a = m.M
	A = mf
	goto bZ
b0:
	mg = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[6])))
	mh = m.G5
	if bP != mh {
		goto b7
	}
	mi = m.G5
	if A != mi {
		goto r
	}
	bQ = 1
s:
	fk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fk {
		goto av
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fl
	if fl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	if bQ == 0 {
		goto aw
	}
	fm = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[3])))
	fn = m.Env.PySequence_Contains(m, l1, mt)
	a = m.M
	if fm <= fn {
		goto b8
	}
	aC = 188
	aD = fm
	goto b
b9:
	mr = m.Env.PyUnicode_Equal(m, A, bP)
	a = m.M
	bQ = base.B2i32(mr != 0)
	goto s
r:
	fg = 188
	T = m.Env.PyObject_RichCompare(m, A, bP, int32(2))
	a = m.M
	if T == 0 {
		dl = A
		dm = fg
		goto o
	}
	mm = m.G12
	if T == mm {
		goto ax
	}
	mn = m.G11
	if T == mn {
		goto ax
	}
	mo = m.G5
	if T != mo {
		goto ca
	}
ax:
	mp = m.G12
	dQ = base.B2i32(T == mp)
cb:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto ay
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	fj = 0
	if dQ < fj {
		di = A
		dj = fg
		dk = fj
		goto p
	}
	bQ = dQ
	goto s
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mj = m.G23
	if dP == mj {
		goto r
	}
	mk = m.G24
	if dP != mk {
		goto cc
	}
	if A != bP {
		goto r
	}
	bQ = 1
	goto s
cc:
	ml = m.G25
	if dP != ml {
		goto r
	}
	if A != bP {
		goto b9
	}
	bQ = 1
	goto s
ca:
	mq = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	dQ = mq
	goto cb
az:
	bJ = 0
	ck = jM
	cl = jN
	cm = bJ
	cn = jO
	co = jP
	cp = jQ
	cq = jR
	cr = jS
	cs = jT
	ct = jU
	cu = bJ
	cv = bJ
	cw = bJ
	cx = bJ
	cy = bJ
	goto R
t:
	jM = c9
	jN = da
	jO = db
	jP = dc
	jQ = dd
	jR = de
	jS = df
	jT = dg
	jU = 0
	goto az
aA:
	aO = 0
	bK = bS
	aP = 0
	aQ = aF
	aR = aF
	goto q
aw:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mM = m.G10
	mN = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[0])))
	if fE == mM {
		goto cd
	}
	mO = m.G38
	if fE != mO {
		goto ce
	}
cd:
	mP = Fn2014(m, l1, fF)
	a = m.M
	B = mP
cf:
	if B != 0 {
		goto cg
	}
	dI = 195
	goto E
b8:
	if fn != 1 {
		goto aw
	}
	mu = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[7])))
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if fp == 0 {
		goto ch
	}
	mw = m.G12
	mx = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, l0, fo, mw)
	a = m.M
	fq = mx
ci:
	fr = 0
	if fr <= fq {
		goto cj
	}
	aC = 189
	aD = fr
	goto b
ch:
	my = m.G12
	mz = m.Env.PyObject_SetAttr(m, l0, fo, my)
	a = m.M
	fq = mz
	goto ci
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fs {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fs + 1
ck:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mA = m.G10
	mB = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[3])))
	if ft == mA {
		goto cl
	}
	mC = m.G38
	if ft != mC {
		goto cm
	}
cl:
	mD = Fn2014(m, l1, fu)
	a = m.M
	bA = mD
cn:
	if bA != 0 {
		goto co
	}
	bR = 0
	c9 = l0
	da = l1
	db = 190
	dc = bR
	dd = bR
	de = bR
	df = bR
	dg = bR
	goto t
cm:
	mE = m.Env.PyObject_GetItem(m, l1, fu)
	a = m.M
	bA = mE
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bS = m.Env.PyObject_VectorcallMethod(m, mG, b, int32(-2147483646), int32(0))
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto aB
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw
	if fw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aB:
	fx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fx {
		goto aC
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fy
	if fy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aC:
	if bS == 0 {
		aC = 190
		aD = 0
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fz + 1
cp:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aF = m.Env.PyObject_VectorcallMethod(m, mI, b, int32(-2147483647), dR)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fA {
		goto aD
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fB
	if fB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aD:
	if aF == 0 {
		cg = bS
		ch = dR
		ci = 0
		cj = 191
		goto g
	}
	fC = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[3])))
	mL = m.Env.PyObject_SetItem(m, aF, mK, bS)
	a = m.M
	if !(fC <= mL) {
		cg = bS
		ch = fC
		ci = aF
		cj = 192
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fD + 1
	goto aA
ce:
	mQ = m.Env.PyObject_GetItem(m, l1, fF)
	a = m.M
	B = mQ
	goto cf
cg:
	mR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[8])))
	mS = m.G5
	if bT != mS {
		goto cq
	}
	mT = m.G5
	if B != mT {
		goto u
	}
	bU = 1
v:
	fK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fK {
		goto aE
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fL
	if fL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	if bU == 0 {
		goto cr
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fM {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fM + 1
cs:
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m3 = m.G10
	m4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[3])))
	if fN == m3 {
		goto ct
	}
	m5 = m.G38
	if fN != m5 {
		goto cu
	}
ct:
	m6 = Fn2014(m, l1, fO)
	a = m.M
	bB = m6
cv:
	if bB != 0 {
		goto cw
	}
	j9 = 196
	goto ao
cx:
	m2 = m.Env.PyUnicode_Equal(m, B, bT)
	a = m.M
	bU = base.B2i32(m2 != 0)
	goto v
u:
	fG = 195
	U = m.Env.PyObject_RichCompare(m, B, bT, int32(2))
	a = m.M
	if U == 0 {
		dl = B
		dm = fG
		goto o
	}
	mX = m.G12
	if U == mX {
		goto aF
	}
	mY = m.G11
	if U == mY {
		goto aF
	}
	mZ = m.G5
	if U != mZ {
		goto cy
	}
aF:
	m0 = m.G12
	dT = base.B2i32(U == m0)
cz:
	fH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fH {
		goto aG
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fI
	if fI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	fJ = 0
	if dT < fJ {
		di = B
		dj = fG
		dk = fJ
		goto p
	}
	bU = dT
	goto v
cq:
	dS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mU = m.G23
	if dS == mU {
		goto u
	}
	mV = m.G24
	if dS != mV {
		goto cA
	}
	if B != bT {
		goto u
	}
	bU = 1
	goto v
cA:
	mW = m.G25
	if dS != mW {
		goto u
	}
	if B != bT {
		goto cx
	}
	bU = 1
	goto v
cy:
	m1 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	dT = m1
	goto cz
aH:
	aO = aG
	bK = bV
	aP = 0
	aQ = 0
	aR = aG
	goto q
cr:
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nf = m.G10
	ng = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[0])))
	if fY == nf {
		goto cB
	}
	nh = m.G38
	if fY != nh {
		goto cC
	}
cB:
	ni = Fn2014(m, l1, fZ)
	a = m.M
	C = ni
cD:
	if C != 0 {
		goto cE
	}
	dI = 201
	goto E
cu:
	m7 = m.Env.PyObject_GetItem(m, l1, fO)
	a = m.M
	bB = m7
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bV = m.Env.PyObject_VectorcallMethod(m, m9, b, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto aI
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fQ
	if fQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aJ:
	if bV == 0 {
		aC = 196
		aD = 0
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fT + 1
cF:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dU
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	aG = m.Env.PyObject_VectorcallMethod(m, nb, b, int32(-2147483647), dU)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fU {
		goto aK
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fV
	if fV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aK:
	if aG == 0 {
		cg = bV
		ch = dU
		ci = 0
		cj = 197
		goto g
	}
	fW = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[3])))
	ne = m.Env.PyObject_SetItem(m, aG, nd, bV)
	a = m.M
	if !(fW <= ne) {
		jV = aG
		jW = bV
		jX = fW
		jY = 0
		jZ = 198
		goto aq
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fX + 1
	goto aH
cC:
	nj = m.Env.PyObject_GetItem(m, l1, fZ)
	a = m.M
	C = nj
	goto cD
cE:
	nk = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[9])))
	nl = m.G5
	if bW != nl {
		goto cG
	}
	nm = m.G5
	if C != nm {
		goto w
	}
	bX = 1
x:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto aL
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f5
	if f5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	if bX != 0 {
		goto cH
	}
	f6 = 0
	j = l1
	d = f6
	e = f6
aM:
	gV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oc = m.G10
	od = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[0])))
	if gV == oc {
		goto cI
	}
	oe = m.G38
	if gV != oe {
		goto cJ
	}
cI:
	of = Fn2014(m, j, gW)
	a = m.M
	E = of
cK:
	gX = 0
	if E != 0 {
		goto cL
	}
	b9 = j
	ca = 212
	cb = gX
	cc = d
	cd = e
y:
	jG = 0
	n = b9
	o = b
	p = jG
	q = k
	r = ca
	s = cb
	t = cc
	u = cd
	v = jG
	goto a
cM:
	nv = m.Env.PyUnicode_Equal(m, C, bW)
	a = m.M
	bX = base.B2i32(nv != 0)
	goto x
w:
	f0 = 201
	V = m.Env.PyObject_RichCompare(m, C, bW, int32(2))
	a = m.M
	if V == 0 {
		dl = C
		dm = f0
		goto o
	}
	nq = m.G12
	if V == nq {
		goto aN
	}
	nr = m.G11
	if V == nr {
		goto aN
	}
	ns = m.G5
	if V != ns {
		goto cN
	}
aN:
	nt = m.G12
	dW = base.B2i32(V == nt)
cO:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	f3 = 0
	if dW < f3 {
		di = C
		dj = f0
		dk = f3
		goto p
	}
	bX = dW
	goto x
cG:
	dV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nn = m.G23
	if dV == nn {
		goto w
	}
	no = m.G24
	if dV != no {
		goto cP
	}
	if C != bW {
		goto w
	}
	bX = 1
	goto x
cP:
	np = m.G25
	if dV != np {
		goto w
	}
	if C != bW {
		goto cM
	}
	bX = 1
	goto x
cN:
	nu = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dW = nu
	goto cO
h:
	eC = 0
	n = l1
	o = b
	p = eC
	q = k
	r = ce
	s = cf
	t = h
	u = eC
	v = eC
	goto a
U:
	ka = ew
	kb = ex
	kc = ey
	kd = ez
	ke = eB
	kf = eA
	kg = 0
	goto an
aP:
	ew = jH
	ex = jI
	ey = jJ
	ez = jK
	eA = 0
	eB = jL
	goto U
cH:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nw = m.G10
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[10])))
	if f7 == nw {
		goto cQ
	}
	ny = m.G38
	if f7 != ny {
		goto cR
	}
cQ:
	nz = Fn2014(m, l1, f8)
	a = m.M
	h = nz
cS:
	f9 = 0
	if h != 0 {
		goto cT
	}
	aC = 202
	aD = f9
	goto b
cR:
	nA = m.Env.PyObject_GetItem(m, l1, f8)
	a = m.M
	h = nA
	goto cS
cT:
	nB = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[8])))
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gb == 0 {
		goto cU
	}
	nD = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, l0, ga)
	a = m.M
	aH = nD
cV:
	if aH != 0 {
		goto cW
	}
	ce = 203
	cf = f9
	goto h
cU:
	nE = m.Env.PyObject_GetAttr(m, l0, ga)
	a = m.M
	aH = nE
	goto cV
cW:
	gc = 0
	gd = m.Env.PySequence_Contains(m, aH, h)
	a = m.M
	if !(gc <= gd) {
		dn = aH
		do = 203
		dp = h
		dq = gc
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	if gd != 0 {
		goto cX
	}
	dX = 204
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[11])))
	at = Fn1953(m, nG)
	a = m.M
	if at != 0 {
		goto cY
	}
	ce = dX
	cf = 0
	goto h
cX:
	nJ = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[8])))
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gt == 0 {
		goto cZ
	}
	nL = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, l0, gs)
	a = m.M
	L = nL
c0:
	if L != 0 {
		goto c1
	}
	ce = 206
	cf = 0
	goto h
cY:
	nH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	nI = m.G22
	if nH == nI {
		goto c2
	}
	d0 = 0
	bY = at
	gk = b + 4
	gl = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = d0
	bZ = Fn1963(m, bY, gk, gl)
	a = m.M
	Fn1944(m, d0)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gm {
		goto aR
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gn
	if gn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aR:
	d1 = 0
	if bZ == d1 {
		ce = dX
		cf = d1
		goto h
	}
	Fn2011(m, bZ)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		ce = dX
		cf = d1
		goto h
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	W = 0
	gr = 204
	if gq == W {
		lc = l1
		ld = b
		le = k
		lf = gr
		lg = W
		lh = h
		li = W
		lj = W
		lk = W
		ll = bZ
		goto ag
	}
	n = l1
	o = b
	p = W
	q = k
	r = gr
	s = W
	t = h
	u = W
	v = W
	goto a
c2:
	dY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gg {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gg + 1
c4:
	gh = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gh {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gh + 1
c5:
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	d0 = dZ
	bY = dY
	gk = b
	gl = 2
	goto c3
cZ:
	nM = m.Env.PyObject_GetAttr(m, l0, gs)
	a = m.M
	L = nM
	goto c0
c1:
	gu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+52))
	gw = *(*int32)(unsafe.Add(a, uint32(gu)+56))
	if gw == 0 {
		goto aT
	}
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	if gx == 0 {
		goto aT
	}
	nN = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, L, h)
	a = m.M
	i = nN
aU:
	if i != 0 {
		goto c6
	}
	dn = L
	do = 206
	dp = h
	dq = 0
	goto n
aT:
	if gv == 0 {
		goto c7
	}
	nO = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	if nO != 0 {
		nP = Fn2015(m, L, h)
		a = m.M
		i = nP
		goto aU
	}
c7:
	nQ = Fn2016(m, L, h)
	a = m.M
	i = nQ
	goto aU
c6:
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto aV
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	gA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nR = m.G10
	nS = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
	if gA == nR {
		goto c8
	}
	nT = m.G38
	if gA != nT {
		goto c9
	}
c8:
	nU = Fn2014(m, i, gB)
	a = m.M
	D = nU
da:
	if D != 0 {
		goto db
	}
	b9 = l1
	ca = 208
	cb = 0
	cc = h
	cd = i
	goto y
c9:
	nV = m.Env.PyObject_GetItem(m, i, gB)
	a = m.M
	D = nV
	goto da
db:
	nW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[12])))
	nX = m.G5
	if b0 != nX {
		goto dc
	}
	nY = m.G5
	if D != nY {
		goto z
	}
	b1 = 1
A:
	gG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gG {
		goto aW
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gH
	if gH != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	if b1 == 0 {
		j = l1
		d = h
		e = i
		goto aM
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
dd:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Y = m.Env.PyObject_VectorcallMethod(m, n9, b, int32(-2147483647), d4)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	if Y != 0 {
		goto de
	}
	b9 = l1
	ca = 209
	cb = d4
	cc = h
	cd = i
	goto y
df:
	n7 = m.Env.PyUnicode_Equal(m, D, b0)
	a = m.M
	b1 = base.B2i32(n7 != 0)
	goto A
z:
	gC = 208
	X = m.Env.PyObject_RichCompare(m, D, b0, int32(2))
	a = m.M
	if X == 0 {
		jH = l1
		jI = D
		jJ = gC
		jK = h
		jL = i
		goto aP
	}
	n2 = m.G12
	if X == n2 {
		goto aY
	}
	n3 = m.G11
	if X == n3 {
		goto aY
	}
	n4 = m.G5
	if X != n4 {
		goto dg
	}
aY:
	n5 = m.G12
	d3 = base.B2i32(X == n5)
dh:
	gD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gD {
		goto aZ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gE
	if gE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	gF = 0
	if gF <= d3 {
		b1 = d3
		goto A
	}
	ew = l1
	ex = D
	ey = gC
	ez = h
	eA = gF
	eB = i
	goto U
dc:
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nZ = m.G23
	if d2 == nZ {
		goto z
	}
	n0 = m.G24
	if d2 != n0 {
		goto di
	}
	if D != b0 {
		goto z
	}
	b1 = 1
	goto A
di:
	n1 = m.G25
	if d2 != n1 {
		goto z
	}
	if D != b0 {
		goto df
	}
	b1 = 1
	goto A
dg:
	n6 = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	d3 = n6
	goto dh
de:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN + 1
dj:
	gO = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	gP = 0
	cS = m.Env.PyObject_VectorcallMethod(m, ob, b, int32(-2147483646), gP)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a1:
	if cS == 0 {
		gS = 0
		n = Y
		o = b
		p = gS
		q = k
		r = 210
		s = gP
		t = h
		u = i
		v = gS
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gT {
		goto a2
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gU
	if gU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
a2:
	j = Y
	d = h
	e = i
	goto aM
cJ:
	og = m.Env.PyObject_GetItem(m, j, gW)
	a = m.M
	E = og
	goto cK
cL:
	oh = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[12])))
	oi = m.G5
	if b2 != oi {
		goto dk
	}
	oj = m.G5
	if E != oj {
		goto B
	}
	b3 = 0
C:
	g2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g2 {
		goto a3
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g3
	if g3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a3:
	if b3 != 0 {
		goto dl
	}
	c = j
V:
	bE = 0
	f = m.Env.PyList_New(m, bE)
	a = m.M
	if f == bE {
		az = bE
		aA = bE
		aB = bE
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oF = m.G10
	oG = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[15])))
	if hr == oF {
		goto dm
	}
	oH = m.G38
	if hr != oH {
		goto dn
	}
dm:
	oI = Fn2014(m, c, hs)
	a = m.M
	O = oI
do:
	cU = 0
	if O == cU {
		az = cU
		aA = cU
		aB = cU
		goto d
	}
	oK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[16])))
	ht = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+52))
	hv = *(*int32)(unsafe.Add(a, uint32(ht)+56))
	if hv == 0 {
		goto a4
	}
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	if hw == 0 {
		goto a4
	}
	oL = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, O, eb)
	a = m.M
	w = oL
a5:
	if w != 0 {
		goto dp
	}
	hx = 0
	az = O
	aA = hx
	aB = hx
d:
	Fn1944(m, aA)
	a = m.M
	eq = f
	er = 0
	es = az
	et = 220
	eu = bE
	ev = aB
dq:
	if eq == 0 {
		goto dr
	}
	aS = ev
	aT = c
	aU = eq
	aV = es
	aW = et
	aX = d
	aY = e
	aZ = er
	a0 = eu
	goto f
ds:
	os = m.Env.PyUnicode_Equal(m, E, b2)
	a = m.M
	b3 = base.B2i32(os == 0)
	goto C
B:
	gY = 212
	Z = m.Env.PyObject_RichCompare(m, E, b2, int32(3))
	a = m.M
	if Z == 0 {
		jH = j
		jI = E
		jJ = gY
		jK = d
		jL = e
		goto aP
	}
	on = m.G12
	if Z == on {
		goto a6
	}
	oo = m.G11
	if Z == oo {
		goto a6
	}
	op = m.G5
	if Z != op {
		goto dt
	}
a6:
	oq = m.G12
	d6 = base.B2i32(Z == oq)
du:
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gZ {
		goto a7
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g0
	if g0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a7:
	g1 = 0
	if d6 < g1 {
		ew = j
		ex = E
		ey = gY
		ez = d
		eA = g1
		eB = e
		goto U
	}
	b3 = d6
	goto C
dk:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ok = m.G23
	if d5 == ok {
		goto B
	}
	ol = m.G24
	if d5 != ol {
		goto dv
	}
	if E != b2 {
		goto B
	}
	b3 = 0
	goto C
dv:
	om = m.G25
	if d5 != om {
		goto B
	}
	if E != b2 {
		goto ds
	}
	b3 = 0
	goto C
dt:
	or = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	d6 = or
	goto du
a8:
	b9 = j
	ca = 217
	cb = gX
	cc = d
	cd = e
	goto y
dl:
	g4 = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[17])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[18])))
	ou = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, ot, d7, ou)
	a = m.M
	if b4 == 0 {
		goto dw
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < g5 {
		aa = b4
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = g5 + 1
	aa = b4
a9:
	oy = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[19])))
	oz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if g9 == 0 {
		goto dx
	}
	oA = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, aa, g8)
	a = m.M
	N = oA
dy:
	if N != 0 {
		goto dz
	}
	d8 = 0
	c9 = aa
	da = j
	db = 217
	dc = d8
	dd = d
	de = e
	df = d8
	dg = d8
	goto t
dw:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto dA
	}
	ov = m.G17
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, g6, ow)
	a = m.M
	if ox == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	g7 = Fn1962(m, d7)
	a = m.M
	if g7 == 0 {
		goto a8
	}
	aa = g7
	goto a9
dx:
	oB = m.Env.PyObject_GetAttr(m, aa, g8)
	a = m.M
	N = oB
	goto dy
dz:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ba:
	bC = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bC == 0 {
		ab = 0
		ds = j
		dt = b
		du = N
		dv = k
		dw = 217
		dx = ab
		dy = d
		dz = e
		dA = ab
		dB = ab
		dC = ab
		dD = ab
		dE = ab
		dF = ab
		dG = ab
		dH = ab
		goto ah
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hc {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hc + 1
dB:
	oC = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(oC))) = j
	oD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oE = m.G22
	if oD == oE {
		goto dC
	}
	bD = 0
	b5 = N
	hh = b + 4
	hi = -2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	cT = Fn1963(m, b5, hh, hi)
	a = m.M
	if bD == 0 {
		goto W
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hj {
		goto W
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hk
	if hk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
W:
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto bb
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bb:
	hn = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hn {
		goto bc
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ho
	if ho != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bc:
	if cT != 0 {
		goto dE
	}
	b9 = j
	ca = 217
	cb = 0
	cc = d
	cd = e
	goto y
dC:
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < hd {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = hd + 1
dF:
	he = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < he {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = he + 1
dG:
	hf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hf {
		goto bd
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hg
	if hg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bd:
	bD = ea
	b5 = d9
	hh = b
	hi = 2
	goto dD
dE:
	hp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hp {
		c = cT
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hq
	if hq != 0 {
		c = cT
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = cT
	goto V
dn:
	oJ = m.Env.PyObject_GetItem(m, c, hs)
	a = m.M
	O = oJ
	goto do
a4:
	if hu == 0 {
		goto dH
	}
	oM = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	if oM != 0 {
		oN = Fn2015(m, O, eb)
		a = m.M
		w = oN
		goto a5
	}
dH:
	oO = Fn2016(m, O, eb)
	a = m.M
	w = oO
	goto a5
dp:
	hy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hy {
		goto be
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hz
	if hz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
be:
	hA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oP = m.G37
	if hA == oP {
		goto dI
	}
	oQ = m.G32
	if hA != oQ {
		goto dJ
	}
dI:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	if hB <= 1073741823 {
		goto dK
	}
	cZ = 0
	x = w
	b6 = 0
X:
	aI = cZ
	P = 0
dL:
	if b6 != 0 {
		goto dM
	}
	oT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	oU = m.G37
	hH = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if oT != oU {
		goto dN
	}
	if hH <= aI {
		goto D
	}
	oV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(oV+aI<<2)))
	hI = *(*int32)(unsafe.Add(a, uint32(ed)))
	if hI < 1073741824 {
		ef = ed
		hK = hI
		goto bf
	}
	eg = ed
bg:
	jz = aI + 1
	R = eg
dO:
	if P == 0 {
		goto Y
	}
	jA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jA {
		goto Y
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jB
	if jB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	qh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+87)))
	if qi&4 == 0 {
		goto dP
	}
	en = 0
	jC = Fn2021(m, R, en, en)
	a = m.M
	if jC != 0 {
		ay = jC
		goto Z
	}
	az = x
	aA = R
	aB = en
	goto d
bh:
	if 1073741823 < ec {
		cZ = cW
		x = cX
		b6 = cY
		goto X
	}
	hG = ec + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hG
	if hG != 0 {
		cZ = cW
		x = cX
		b6 = cY
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cZ = cW
	x = cX
	b6 = cY
	goto X
dJ:
	cV = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if cV != 0 {
		goto dQ
	}
	hE = 0
	az = hE
	aA = hE
	aB = w
	goto d
dK:
	hC = hB + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = hC
	hD = 0
	cW = hD
	ec = hC
	cX = w
	cY = hD
	goto bh
dQ:
	oR = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(oR)+112))
	if hF == 0 {
		az = cV
		aA = 0
		aB = w
		goto d
	}
	oS = *(*int32)(unsafe.Add(a, uint32(w)))
	cW = -1
	ec = oS
	cX = cV
	cY = hF
	goto bh
dR:
	az = x
	aA = R
	aB = ay
	goto d
D:
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto bi
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	if P == 0 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hP {
		goto aa
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hQ
	if hQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	oZ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[20])))
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if hS == 0 {
		goto dS
	}
	o1 = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, l0, hR)
	a = m.M
	I = o1
dT:
	if I != 0 {
		goto dU
	}
	hZ = 0
dV:
	n = c
	o = b
	p = f
	q = k
	r = 221
	s = hZ
	t = d
	u = e
	v = 0
	goto a
dM:
	hL = m.T0[b6].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if hL != 0 {
		jz = aI
		R = hL
		goto dO
	}
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto D
	}
	oW = m.G27
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = Fn2017(m, hM, oX)
	a = m.M
	if oY != 0 {
		goto dW
	}
	az = x
	aA = P
	aB = 0
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(ef))) = hK + 1
	eg = ef
	goto bg
dN:
	if hH <= aI {
		goto D
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x+16+aI<<2)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hJ {
		eg = ee
		goto bg
	}
	ef = ee
	hK = hJ
	goto bf
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
dS:
	o2 = m.Env.PyObject_GetAttr(m, l0, hR)
	a = m.M
	I = o2
	goto dT
dX:
	h0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < h0 {
		goto bj
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = h1
	if h1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bj:
	g = 0
ab:
	o5 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[20])))
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if h3 == 0 {
		goto dY
	}
	o7 = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, l0, h2)
	a = m.M
	J = o7
dZ:
	b7 = 0
	if J != 0 {
		goto d0
	}
	n = c
	o = b
	p = f
	q = k
	r = 222
	s = b7
	t = d
	u = e
	v = g
	goto a
dU:
	hT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hT {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hT + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	hU = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, o4, b, int32(-2147483646), hU)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hV {
		goto ac
	}
	eh = hV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		hX = eh
		goto d2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hW {
		goto ac
	}
	hX = hW
d2:
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hY
	if hY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	if c0 != 0 {
		goto dX
	}
	hZ = hU
	goto dV
bk:
	jy = 0
	aS = jy
	aT = c
	aU = jw
	aV = jy
	aW = jx
	aX = d
	aY = e
	aZ = f
	a0 = g
	goto f
d3:
	pq = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[22])))
	if c1 == 0 {
		goto d4
	}
	pr = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, l0, im)
	a = m.M
	bF = pr
d5:
	in = 226
	if bF != 0 {
		goto d6
	}
	n = c
	o = b
	p = f
	q = k
	r = in
	s = b7
	t = d
	u = e
	v = g
	goto a
dY:
	o8 = m.Env.PyObject_GetAttr(m, l0, h2)
	a = m.M
	J = o8
	goto dZ
d0:
	o9 = m.G12
	if J == o9 {
		goto bl
	}
	pa = m.G11
	if J == pa {
		goto bl
	}
	pb = m.G5
	if J != pb {
		goto d7
	}
bl:
	pc = m.G12
	h6 = base.B2i32(J == pc)
d8:
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h7 {
		goto bm
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h8
	if h8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	if h6 == 0 {
		goto d3
	}
	pe = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[20])))
	if c1 == 0 {
		goto d9
	}
	pf = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, l0, h9)
	a = m.M
	F = pf
ea:
	if F != 0 {
		goto eb
	}
	n = c
	o = b
	p = f
	q = k
	r = 223
	s = b7
	t = d
	u = e
	v = g
	goto a
d7:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto d8
	}
	eq = J
	er = f
	es = h4
	et = 222
	eu = g
	ev = 0
	goto dq
d9:
	pg = m.Env.PyObject_GetAttr(m, l0, h9)
	a = m.M
	F = pg
	goto ea
eb:
	ph = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pi = m.G37
	if ph != pi {
		goto ec
	}
	ia = *(*int32)(unsafe.Add(a, uint32(F)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ia <= pj>>1 {
		goto ed
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ib
	pk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pl = *(*int32)(unsafe.Add(a, uint32(pk+ib<<2)))
	au = pl
bn:
	if au != 0 {
		goto ee
	}
	jw = F
	jx = 223
	goto bk
ec:
	pn = Fn2019(m, F)
	a = m.M
	au = pn
	goto bn
ed:
	pm = Fn2018(m, F)
	a = m.M
	au = pm
	goto bn
ee:
	ic = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ic {
		goto bo
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = id
	if id != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bo:
	if g == 0 {
		goto ad
	}
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ie {
		goto ad
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ig
	if ig != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ih {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ih + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	c2 = m.Env.PyObject_VectorcallMethod(m, pp, b, int32(-2147483646), int32(0))
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ii {
		goto bp
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ij
	if ij != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bp:
	if c2 == 0 {
		n = c
		o = b
		p = f
		q = k
		r = 224
		s = 0
		t = d
		u = e
		v = au
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ik {
		g = au
		goto ab
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = il
	if il != 0 {
		g = au
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	g = au
	goto ab
d4:
	ps = m.Env.PyObject_GetAttr(m, l0, im)
	a = m.M
	bF = ps
	goto d5
d6:
	io = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < io {
		goto bq
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ip
	if ip != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bq:
	pt = m.G5
	if bF == pt {
		goto br
	}
	pu = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[22])))
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if ir == 0 {
		goto eg
	}
	pw = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, l0, iq)
	a = m.M
	av = pw
eh:
	if av != 0 {
		goto ei
	}
	n = c
	o = b
	p = f
	q = k
	r = in
	s = b7
	t = d
	u = e
	v = g
	goto a
bs:
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[18])))
	aw = Fn1953(m, pR)
	a = m.M
	if aw == 0 {
		goto bt
	}
	pS = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[24])))
	pT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if iI == 0 {
		goto ej
	}
	pU = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, aw, iH)
	a = m.M
	l = pU
ek:
	if l != 0 {
		goto el
	}
	jM = aw
	jN = c
	jO = 237
	jP = G
	jQ = d
	jR = e
	jS = f
	jT = g
	jU = 0
	goto az
em:
	iG = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	*(*int32)(unsafe.Add(a, uint32(iG)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(iG))) = bG
	G = ei
	goto bs
br:
	pM = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[25])))
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pN)+72))
	if iF == 0 {
		goto en
	}
	pO = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	ej = pO
eo:
	if ej != 0 {
		G = ej
		goto bs
	}
	n = c
	o = b
	p = f
	q = k
	r = 236
	s = b7
	t = d
	u = e
	v = g
	goto a
eg:
	px = m.Env.PyObject_GetAttr(m, l0, iq)
	a = m.M
	av = px
	goto eh
ei:
	py = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[25])))
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if it == 0 {
		goto ep
	}
	pA = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l0, is)
	a = m.M
	aJ = pA
eq:
	if aJ != 0 {
		goto er
	}
	c9 = av
	da = c
	db = 226
	dc = 0
	dd = d
	de = e
	df = f
	dg = g
	goto t
ep:
	pB = m.Env.PyObject_GetAttr(m, l0, is)
	a = m.M
	aJ = pB
	goto eq
er:
	iu = 0
	iv = Fn2020(m, av, aJ)
	a = m.M
	if !(iu <= iv) {
		aS = av
		aT = c
		aU = aJ
		aV = iu
		aW = 226
		aX = d
		aY = e
		aZ = f
		a0 = g
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iw {
		goto bu
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ix
	if ix != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bu:
	iy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iy {
		goto bv
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iz
	if iz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bv:
	if iv == 0 {
		goto br
	}
	pC = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[25])))
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iB == 0 {
		goto es
	}
	pE = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, l0, iA)
	a = m.M
	c3 = pE
et:
	if c3 != 0 {
		goto eu
	}
	n = c
	o = b
	p = f
	q = k
	r = 234
	s = 0
	t = d
	u = e
	v = g
	goto a
es:
	pF = m.Env.PyObject_GetAttr(m, l0, iA)
	a = m.M
	c3 = pF
	goto et
eu:
	bG = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bG == 0 {
		jw = c3
		jx = 234
		goto bk
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(pG))) = c3
	pH = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[22])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iD == 0 {
		goto ev
	}
	pJ = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, l0, iC)
	a = m.M
	c4 = pJ
ew:
	if c4 != 0 {
		goto ex
	}
	c9 = bG
	da = c
	db = 234
	dc = 0
	dd = d
	de = e
	df = f
	dg = g
	goto t
ev:
	pK = m.Env.PyObject_GetAttr(m, l0, iC)
	a = m.M
	c4 = pK
	goto ew
ex:
	c5 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c5 == 0 {
		aS = bG
		aT = c
		aU = c4
		aV = 0
		aW = 234
		aX = d
		aY = e
		aZ = f
		a0 = g
		goto f
	}
	pL = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(pL))) = c4
	ei = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ei != 0 {
		goto em
	}
	aK = 0
	ck = bG
	cl = c
	cm = c5
	cn = 234
	co = aK
	cp = d
	cq = e
	cr = f
	cs = g
	ct = aK
	cu = aK
	cv = aK
	cw = aK
	cx = aK
	cy = aK
	goto R
en:
	pP = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	ej = pP
	goto eo
bt:
	n = c
	o = b
	p = f
	q = k
	r = 237
	s = G
	t = d
	u = e
	v = g
	goto a
ej:
	pV = m.Env.PyObject_GetAttr(m, aw, iH)
	a = m.M
	l = pV
	goto ek
el:
	iJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iJ {
		goto bw
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iK
	if iK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bw:
	pW = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[26])))
	pX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(pX)+72))
	if iM == 0 {
		goto ey
	}
	pY = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l0, iL)
	a = m.M
	H = pY
ez:
	if H != 0 {
		goto eA
	}
	kl = 0
	km = c
	kn = l
	ko = 238
	kp = G
	kq = d
	kr = e
	ks = f
	kt = g
	goto ak
ey:
	pZ = m.Env.PyObject_GetAttr(m, l0, iL)
	a = m.M
	H = pZ
	goto ez
eA:
	iN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iN {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iN + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	iO = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p0
	iP = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[28])))
	K = m.Env.PyObject_VectorcallMethod(m, p1, b, int32(-2147483646), iP)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if K == 0 {
		ku = H
		kv = c
		kw = l
		kx = 240
		ky = G
		kz = d
		kA = e
		kB = f
		kC = g
		kD = iP
		goto aj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iQ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	iR = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p2
	iS = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[28])))
	Q = m.Env.PyObject_VectorcallMethod(m, p3, b, int32(-2147483646), iS)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if Q == 0 {
		b8 = 0
		ad = H
		ae = c
		af = l
		ag = b8
		ah = 241
		ai = G
		aj = d
		ak = e
		al = f
		am = g
		an = iS
		ao = K
		ap = b8
		aq = b8
		ar = b8
		as = b8
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iT + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	iU = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p4
	iV = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[28])))
	ac = m.Env.PyObject_VectorcallMethod(m, p5, b, int32(-2147483646), iV)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if ac == 0 {
		c6 = 0
		ad = H
		ae = c
		af = l
		ag = c6
		ah = 242
		ai = G
		aj = d
		ak = e
		al = f
		am = g
		an = iV
		ao = K
		ap = Q
		aq = c6
		ar = c6
		as = c6
		goto c
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	iX = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p6
	iY = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28])))
	ax = m.Env.PyObject_VectorcallMethod(m, p7, b, int32(-2147483646), iY)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if ax == 0 {
		ek = 0
		ad = H
		ae = c
		af = l
		ag = ek
		ah = 245
		ai = G
		aj = d
		ak = e
		al = f
		am = g
		an = iY
		ao = K
		ap = Q
		aq = ac
		ar = ek
		as = ek
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i0 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p8
	i1 = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[28])))
	aL = m.Env.PyObject_VectorcallMethod(m, p9, b, int32(-2147483646), i1)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if aL == 0 {
		i2 = 0
		ad = H
		ae = c
		af = l
		ag = i2
		ah = 246
		ai = G
		aj = d
		ak = e
		al = f
		am = g
		an = i1
		ao = K
		ap = Q
		aq = ac
		ar = ax
		as = i2
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i3 + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i4 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qa
	i5 = 0
	qb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[28])))
	bH = m.Env.PyObject_VectorcallMethod(m, qb, b, int32(-2147483646), i5)
	a = m.M
	Fn1944(m, c)
	a = m.M
	if bH == 0 {
		ad = H
		ae = c
		af = l
		ag = 0
		ah = 247
		ai = G
		aj = d
		ak = e
		al = f
		am = g
		an = i5
		ao = K
		ap = Q
		aq = ac
		ar = ax
		as = aL
		goto c
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qd = m.G22
	if qc == qd {
		goto eH
	}
	bI = l
	c7 = 0
	ja = -2147483648
	jb = b | 4
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	qe = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qe
	qf = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qf
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	qg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[33])))
	if aM == 0 {
		goto eJ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jc {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jc + 1
eK:
	jd = m.Env.PyObject_Vectorcall(m, bI, jb, ja, aM)
	a = m.M
	Fn1944(m, c7)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < je {
		goto bx
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jf
	if jf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bx:
	jg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jg {
		goto by
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jh
	if jh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
by:
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ji {
		goto bz
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jj
	if jj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bz:
	jk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jk {
		goto bA
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jl
	if jl != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bA:
	jm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jm {
		goto bB
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jn
	if jn != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bB:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bC
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bC:
	jq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jq {
		goto bD
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jr
	if jr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	js = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < js {
		goto bE
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jt
	if jt != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bE:
	ju = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ju {
		goto bF
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jv
	if jv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bF:
	if jd == 0 {
		goto bt
	}
	eM = c
	eN = b
	cN = f
	eO = jd
	cO = G
	cP = d
	cQ = e
	cR = g
	goto bM
eH:
	el = *(*int32)(unsafe.Add(a, uint32(l)+8))
	em = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < i6 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = i6 + 1
eL:
	i7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < i7 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = i7 + 1
eM:
	i8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i8 {
		goto bG
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i9
	if i9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bG:
	bI = el
	c7 = em
	ja = 1
	jb = b
	goto eI
eJ:
	ad = H
	ae = c
	af = bI
	ag = c7
	ah = 237
	ai = G
	aj = d
	ak = e
	al = f
	am = g
	an = bH
	ao = K
	ap = Q
	aq = ac
	ar = ax
	as = aL
	goto c
Z:
	qj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if qj <= eo {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eo + 1
	qk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(qk+eo<<2))) = ay
	c8 = 0
ae:
	if c8 == 0 {
		aI = jz
		P = R
		goto dL
	}
	goto dR
dP:
	jD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jD {
		ay = R
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = jD + 1
	ay = R
	goto Z
eN:
	ep = m.Env.PyList_Append(m, f, ay)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jE {
		c8 = ep
		goto ae
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jF
	if jF != 0 {
		c8 = ep
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	c8 = ep
	goto ae
dr:
	aN = 0
	a2 = ev
	a3 = c
	a4 = es
	a5 = et
	a6 = aN
	a7 = d
	a8 = e
	a9 = er
	ba = eu
	bb = aN
	bc = aN
	bd = aN
	be = aN
	bf = aN
	bg = aN
	goto e
bW:
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kj
	y = 0
	if kj != 0 {
		a2 = aS
		a3 = aT
		a4 = aV
		a5 = aW
		a6 = y
		a7 = aX
		a8 = aY
		a9 = aZ
		ba = a0
		bb = y
		bc = y
		bd = y
		be = y
		bf = y
		bg = y
		goto e
	}
	kG = aS
	kH = aT
	kI = aU
	kJ = aV
	kK = aW
	kL = y
	kM = aX
	kN = aY
	kO = aZ
	kP = a0
	kQ = y
	kR = y
	kS = y
	kT = y
	kU = y
	kV = y
	goto ai
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, kF, b, dS, bJ, dT, cC, dU, cD, dV, cE, dW, kG, kH, cF, dX int32
	var cG, dY, cH, dZ, bK, kI, kJ, kK, kL, kM, d0, d1, cI, cJ, kN, cK int32
	var cL, a2, a3, kO, kP, kQ, kR, d2, u, d3, o, bj, kS, d4, kT, d5 int32
	var kU, kV, F, d6, kW, d7, kX, d8, cM, kY, kZ, cN, d9, k0, k1, k2 int32
	var k3, ea, eb, f, ec, ed, ee, k4, k5, ef, eg, bL, eh, cO, k6, ei int32
	var aj, ej, g, cP, a4, ek, j, i, d, h, k7, k8, el, k9, cQ, em int32
	var cR, en, eo, cS, cT, ep, eq, la, lb, lc, bk, er, es, ld, le, lf int32
	var lg, et, eu, lh, li, lj, ev, ew, ex, c, k, ey, ez, lk, bl, ll int32
	var lm, cU, ln, lo, lp, lq, eA, G, lr, ls, lt, lu, lv, cV, eB, eC int32
	var eD, eE, lw, eF, lx, eG, ly, lz, H, eH, lA, eI, lB, eJ, lC, lD int32
	var p, eK, eL, lE, bm, lF, lG, cW, lH, lI, lJ, I, lK, lL, lM, lN int32
	var lO, cX, eM, eN, eO, eP, lP, bn, eQ, eR, lQ, bo, lR, lS, cY, lT int32
	var lU, lV, lW, eS, J, lX, lY, lZ, l4, l5, cZ, eT, eU, eV, eW, l6 int32
	var eX, l7, eY, l8, l9, K, eZ, e0, ma, e1, mb, e2, mc, md, l, e3 int32
	var e4, me, bp, mf, mg, c0, mh, mi, mj, e5, L, mk, ml, mm, mn, mo int32
	var c1, e6, e7, e8, c2, c3, c4, mp, bq, e9, fa, fb, mq, c5, mr, br int32
	var fc, fd, ms, mt, mu, fe, q, mv, ff, mw, fg, mx, my, N, c6, bM int32
	var c7, mz, fh, mA, fi, mB, mC, O, fj, mD, fk, mE, fl, mF, mG, ak int32
	var fm, fn, mH, mI, c8, c9, fo, fp, fq, fr, al, a5, fs, ft, fu, mJ int32
	var am, fv, e, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bN, fG, fH int32
	var fI, fJ, fK, fL, mK, fM, mL, fN, mM, mN, P, mO, fO, mP, fP, mQ int32
	var mR, r, fQ, fR, mS, bs, mT, mU, da, mV, mW, mX, Q, mY, mZ, m0 int32
	var m1, m2, db, fS, fT, fU, fV, dc, m3, bt, fW, fX, m4, m5, m6, m7 int32
	var fY, fZ, m8, f0, m9, f1, na, nb, R, an, bO, nc, f2, nd, f3, ne int32
	var nf, n, dd, f4, f5, ng, bu, nh, ni, de, nj, nk, nl, S, nm, nn int32
	var no, np, nq, df, f6, f7, f8, nr, bv, f9, ga, ns, nt, nu, nv, gb int32
	var gc, nw, nx, ny, gd, nz, ge, nA, nB, T, gf, dg, nC, gg, nD, gh int32
	var nE, nF, ao, gi, gj, gk, gl, nG, nH, gm, gn, gp, bP, nI, nJ, nK int32
	var nL, nM, nN, gq, gr, gs, gt, nO, bQ, nP, v, gu, gv, nQ, nR, nS int32
	var gw, U, nT, gx, nU, gy, nV, nW, w, dh, gz, gA, nX, gB, nY, gC int32
	var nZ, n0, ap, di, n1, n2, dj, dk, gD, gE, gF, gG, gH, aq, gI, a6 int32
	var n3, ar, gJ, bR, gK, gL, gM, gN, gO, gP, gQ, gR, dl, gS, gT, gU int32
	var gV, gW, gX, gY, n4, n5, n6, gZ, V, n7, g0, n8, g1, n9, oa, x int32
	var dm, g2, g3, ob, g4, oc, g5, od, oe, as, of, og, dn, do, g6, g7 int32
	var g8, g9, ha, a7, hb, at, oh, au, hc, bS, hd, he, hf, hg, hh, hi int32
	var hj, hk, dp, hl, hm, hn, ho, hp, a8, a9, dq, dr, ds, hq, hr, hs int32
	var oi, bT, oj, y, ht, hu, ok, ol, om, hv, W, on, hw, oo, hx, op int32
	var oq, z, hy, hz, or, hA, os, hB, ot, ou, av, hC, ov, ow, dt, du int32
	var hD, hE, hF, hG, aw, hH, hI, ba, ox, ax, hJ, bU, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, dv, hS, hT, hU, hV, hW, hX, hY, hZ, oy, oz, oA int32
	var h0, X, oB, h1, oC, h2, oD, oE, A, h3, h4, oF, h5, oG, h6, oH int32
	var oI, ay, oJ, oK, dw, dx, h7, h8, h9, ia, bb, ib, ic, az, oL, aA int32
	var id, bV, ie, ig, ih, ii, ij, ik, il, im, dy, in, io, ip, iq, ir int32
	var is, it, oM, bW, oN, B, iu, iv, oO, oP, oQ, iw, Y, oR, ix, oS int32
	var iy, oT, oU, C, iz, iA, iB, oV, iC, oW, iD, oX, oY, aB, oZ, o0 int32
	var dz, dA, iE, iF, iG, iH, bc, aC, iI, iJ, o1, aD, iK, bX, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, dB, iT, iU, iV, iW, iX, iY, iZ, i0, dC int32
	var dD, dE, dF, dG, dH, i1, i2, i3, i4, o2, o3, o4, i5, Z, o5, i6 int32
	var o6, i7, o7, o8, D, bY, bZ, b0, i8, i9, ja, o9, jb, pa, jc, pb int32
	var pc, aE, pd, pe, dI, dJ, jd, je, jf, jg, aF, jh, bd, ji, pf, aG int32
	var jj, b1, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, be, aH, aI, b2 int32
	var b3, b4, bf, bg, bh, bi, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, bw, bx, by, dK, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, dL, cg, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, j5, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, aa, ab, s, ac, ad, t, ae, af, ag, ah, ai, j6, j7, j8 int32
	var j9, bz, bA, bB, dM, dN, ka, dO, dP, bC, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, dQ, aT, aU, aV, aW, aX, aY, kk, kl, bD, bE, aZ, bF int32
	var a0, km, kn, ko, kp, cs, ct, cu, kq, kr, a1, E, cv, ks, kt, cw int32
	var ku, kv, cx, kw, kx, bG, cy, pg, ph, pi, cz, ky, kz, cA, kA, kB int32
	var cB, kC, kD, kE, bH, bI int32
	var pj, pk int64
	_, _ = kK, pi
	dR = 0
	kF = m.G0
	b = kF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dS = m.G1
	pj = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pk
	if l3 == dR {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto j
	}
	if bJ == 0 {
		goto ae
	}
	dT = l1 + l2<<2
	switch l2 {
	case 0:
		goto bR
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK + 12807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK + 21106
	kI = m.G13
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, bK+104387, b)
	a = m.M
k:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cA == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cB == 0 {
		goto C
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kC {
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kD
	if kD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
C:
	kE = m.G1
	Fn2460(m, kE+12771, 2721, kE+2690)
	a = m.M
	bH = 0
	bI = b
l:
	m.G0 = bI + 96
	return bH
j:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cz == 0 {
		goto k
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ky {
		goto k
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kz
	if kz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy + 12807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 21106
	pg = m.G13
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, cy+104387, b+32)
	a = m.M
	goto j
bU:
	bG = a3 + 2
	goto g
bV:
	bG = a3 + 3
	goto g
bW:
	bG = l2 + cJ
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d3 + 1
bX:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kS = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[36])))
	kT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if d5 == 0 {
		goto bY
	}
	kU = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	F = kU
bZ:
	if F != 0 {
		goto b0
	}
	d6 = m.G1
	Fn2460(m, d6+12771, 2740, d6+2690)
	a = m.M
	cs = 0
	ct = b
	cu = u
b1:
	kq = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kq {
		a1 = cs
		E = ct
		goto D
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kr
	if kr != 0 {
		a1 = cs
		E = ct
		goto D
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	a1 = cs
	E = ct
D:
	cv = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cv == 0 {
		goto E
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ks {
		goto E
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kt
	if kt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if cw == 0 {
		goto F
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ku {
		goto F
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kv
	if kv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
F:
	cx = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if cx == 0 {
		bH = a1
		bI = E
		goto l
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kw {
		bH = a1
		bI = E
		goto l
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kx
	if kx != 0 {
		bH = a1
		bI = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	bH = a1
	bI = E
	goto l
ah:
	d0 = 3
	d1 = l2 & d0
	if d1 == d0 {
		cL = l2
		goto b2
	}
	cI = b + 64 + l2<<2
	cJ = 0
b3:
	kN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if kN == 0 {
		goto bW
	}
	cK = cJ + 1
	if d1^cK != 3 {
		cI = cI + 4
		cJ = cK
		goto b3
	}
	cL = l2 + cK
b2:
	if uint32(l2) < 3 {
		goto m
	}
	a2 = b + 64 + cL<<2
	a3 = cL
b4:
	kO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if kO == 0 {
		bG = a3
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if kP != 0 {
		goto b5
	}
	bG = a3 + 1
	goto g
bR:
	kL = m.G1
	kM = Fn2662(m, l3, dT, b+80, b+64, l2, bJ, kL+12807)
	a = m.M
	if kM < 0 {
		goto j
	}
	goto ah
ae:
	if l2 != 3 {
		goto bT
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dZ + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	goto m
af:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	kG = m.G1
	kH = Fn2662(m, l3, dT, b+80, b+64, l2, bJ, kG+12807)
	a = m.M
	if kH < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto ah
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	goto af
bS:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	goto ag
b5:
	kQ = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if kQ == 0 {
		goto bU
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	if kR == 0 {
		goto bV
	}
	d2 = a3 + 4
	if d2 != 3 {
		a2 = a2 + 16
		a3 = d2
		goto b4
	}
	goto m
bY:
	kV = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	F = kV
	goto bZ
b0:
	kW = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[37])))
	kX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(kX)+64))
	if d8 == 0 {
		goto cc
	}
	cM = 2740
	kY = m.G1
	kZ = m.Env.Py_EnterRecursiveCall(m, kY+8445)
	a = m.M
	if kZ == 0 {
		goto cd
	}
	b5 = 0
	b6 = cM
G:
	b7 = 0
	b8 = F
	b9 = b7
	ca = b7
	cb = b5
	cc = u
	cd = b7
	ce = b6
	cf = b7
H:
	dL = 0
	cg = b8
	jK = b9
	jL = ca
	jM = cb
	jN = dL
	jO = cc
	jP = cd
	jQ = ce
	jR = cf
	jS = dL
	jT = dL
ce:
	jU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jU {
		goto ai
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jV
	if jV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ai:
	aJ = jK
	aK = jL
	aL = jN
	aM = jP
	aN = jO
	aO = jQ
	aP = jM
	aQ = jS
	aR = jR
	aS = jT
h:
	if aM != 0 {
		jW = aJ
		jX = aK
		jY = aL
		jZ = aM
		j0 = aN
		j1 = aO
		j2 = aP
		j3 = aQ
		j4 = aR
		j5 = aS
		goto aj
	}
	bz = aS
	bA = aK
	bB = aL
	dM = aJ
	dN = aN
	ka = aO
	dO = aP
	dP = aR
	bC = aQ
cf:
	if bA == 0 {
		goto I
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kb {
		goto I
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kc
	if kc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
I:
	if bC == 0 {
		goto J
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kd {
		goto J
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ke
	if ke != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
J:
	if bB == 0 {
		goto K
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kf {
		goto K
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kg
	if kg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	if bz == 0 {
		goto L
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kh {
		goto L
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ki
	if ki != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	kj = m.G1
	Fn2460(m, kj+12771, ka, kj+2690)
	a = m.M
	dQ = 0
	if dO == dQ {
		bD = dQ
		bE = b
		aZ = dM
		bF = dN
		a0 = dP
		goto M
	}
	aT = dQ
	aU = b
	aV = dM
	aW = dN
	aX = dO
	aY = dP
n:
	kk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kk {
		bD = aT
		bE = aU
		aZ = aV
		bF = aW
		a0 = aY
		goto M
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kl
	if kl != 0 {
		bD = aT
		bE = aU
		aZ = aV
		bF = aW
		a0 = aY
		goto M
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	bD = aT
	bE = aU
	aZ = aV
	bF = aW
	a0 = aY
M:
	if aZ == 0 {
		goto N
	}
	km = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
N:
	if a0 == 0 {
		goto O
	}
	ko = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ko {
		goto O
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kp
	if kp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	if bF == 0 {
		a1 = bD
		E = bE
		goto D
	}
	cs = bD
	ct = bE
	cu = bF
	goto b1
b:
	j6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j6 {
		goto ak
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j7
	if j7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	if s == 0 {
		goto P
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < j8 {
		goto P
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = j9
	if j9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bz = aa
	bA = ac
	bB = ad
	dM = ab
	dN = ae
	ka = af
	dO = ag
	dP = ah
	bC = ai
	goto cf
o:
	aa = ch
	ab = ci
	s = cj
	ac = ck
	ad = cl
	t = cm
	ae = cn
	af = co
	ag = cp
	ah = cr
	ai = cq
	goto b
aj:
	ch = j5
	ci = jW
	cj = 0
	ck = jX
	cl = jY
	cm = jZ
	cn = j0
	co = j1
	cp = j2
	cq = j3
	cr = j4
	goto o
al:
	ec = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	ee = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k4 = m.G37
	if ee == k4 {
		goto cg
	}
	k5 = m.G32
	if ee != k5 {
		goto ch
	}
cg:
	ef = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ef {
		eg = 0
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ef + 1
	eg = 0
ci:
	ej = 0
	g = bj
	cP = eg
cj:
	a4 = b + 84
	ek = 0
	j = ej
	i = ek
	d = u
	h = ek
a:
	if cP != 0 {
		goto ck
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k8 = m.G37
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k7 != k8 {
		goto cl
	}
	if el <= j {
		goto p
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k9+j<<2)))
	em = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if em < 1073741824 {
		eo = em
		cS = cQ
		goto an
	}
	cT = cQ
ao:
	c = cT
	k = j + 1
cm:
	if i == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	lk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[38])))
	ll = m.G5
	if bl != ll {
		goto cn
	}
	lm = m.G5
	if o != lm {
		goto q
	}
R:
	lw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[39])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if eG == 0 {
		goto co
	}
	ly = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	H = ly
cp:
	if H != 0 {
		goto cq
	}
	eH = 0
	bw = eH
	bx = eH
	by = 2742
r:
	dK = 0
	aa = bw
	ab = c
	s = dK
	ac = dK
	ad = bx
	t = g
	ae = d
	af = by
	ag = f
	ah = h
	ai = dK
	goto b
cc:
	ea = 0
	eb = m.Env.PyObject_Call(m, F, d7, ea)
	a = m.M
	if eb != 0 {
		f = eb
		goto al
	}
	b5 = ea
	b6 = 2740
	goto G
cd:
	cN = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, F, d7, cN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		f = d9
		goto al
	}
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		b5 = cN
		b6 = cM
		goto G
	}
	k1 = m.G1
	k2 = m.G18
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.Env.PyErr_SetString(m, k3, k1+40250)
	a = m.M
	b5 = cN
	b6 = cM
	goto G
ch:
	bL = m.Env.PyObject_GetIter(m, bj)
	a = m.M
	if bL == 0 {
		eh = m.G1
		Fn2460(m, eh+12771, 2741, eh+2690)
		a = m.M
		cO = 0
		aT = cO
		aU = b
		aV = cO
		aW = u
		aX = f
		aY = cO
		goto n
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if ei != 0 {
		ej = -1
		g = bL
		cP = ei
		goto cj
	}
	aj = 0
	aa = aj
	ab = aj
	s = aj
	ac = aj
	ad = aj
	t = bL
	ae = u
	af = 2741
	ag = f
	ah = aj
	ai = aj
	goto b
ap:
	jJ = 0
	bw = jJ
	bx = jJ
	by = jI
	goto r
aq:
	bw = jG
	bx = 0
	by = jH
	goto r
ar:
	jF = 0
	aa = jB
	ab = c
	s = jC
	ac = jF
	ad = jD
	t = g
	ae = d
	af = jE
	ag = f
	ah = h
	ai = jF
	goto b
as:
	jA = 0
	bw = jA
	bx = jA
	by = 2746
	goto r
at:
	b8 = jx
	b9 = c
	ca = jy
	cb = f
	cc = d
	cd = g
	ce = jz
	cf = e
	goto H
au:
	jx = jv
	jy = 0
	jz = jw
	goto at
d:
	ju = 0
	ch = bf
	ci = c
	cj = ju
	ck = ju
	cl = bg
	cm = g
	cn = d
	co = bh
	cp = f
	cq = bi
	cr = e
	goto o
s:
	bf = b2
	bg = b3
	bh = b4
	bi = 0
	goto d
c:
	b2 = aH
	b3 = 0
	b4 = aI
	goto s
av:
	aH = 0
	aI = 2749
	goto c
cr:
	aH = 0
	aI = 2751
	goto c
p:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	ld = m.G12
	if f == ld {
		goto ax
	}
	le = m.G11
	if f == le {
		goto ax
	}
	lf = m.G5
	if f != lf {
		goto cs
	}
ax:
	lg = m.G12
	eu = base.B2i32(f == lg)
ct:
	if eu == 0 {
		goto ay
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[40])))
	lj = m.Env.PyObject_SetItem(m, d, li, f)
	a = m.M
	if 0 <= lj {
		goto ay
	}
	ev = 2764
cu:
	ew = m.G1
	Fn2460(m, ew+12771, ev, ew+2690)
	a = m.M
	aT = 0
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
ck:
	ep = m.T0[cP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ep != 0 {
		c = ep
		k = j
		goto cm
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto p
	}
	la = m.G27
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = Fn2484(m, eq, lb)
	a = m.M
	if lc != 0 {
		goto cv
	}
	bk = 0
	aa = bk
	ab = i
	s = bk
	ac = bk
	ad = bk
	t = g
	ae = d
	af = 2741
	ag = f
	ah = h
	ai = bk
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eo + 1
	cT = cS
	goto ao
cl:
	if el <= j {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g+16+j<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < en {
		cT = cR
		goto ao
	}
	eo = en
	cS = cR
	goto an
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ay:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if ex <= 1073741823 {
		goto cw
	}
	aT = d
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
cs:
	et = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= et {
		eu = et
		goto ct
	}
	ev = 2763
	goto cu
cw:
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
	aT = d
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
az:
	fb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[41])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[42])))
	mr = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mq, c5, mr)
	a = m.M
	if br == 0 {
		goto cx
	}
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		q = br
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
	q = br
aA:
	mv = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[43])))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if fg == 0 {
		goto cy
	}
	mx = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, c, ff)
	a = m.M
	N = mx
cz:
	c6 = 0
	bM = 2746
	if N != 0 {
		goto cA
	}
	c7 = 0
	aa = c7
	ab = c
	s = c6
	ac = q
	ad = c7
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = c7
	goto b
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	if bq != 0 {
		j = k
		i = c
		goto a
	}
	goto az
cB:
	mp = m.Env.PyUnicode_Equal(m, l, bp)
	a = m.M
	bq = base.B2i32(mp != 0)
	goto i
S:
	b8 = c2
	b9 = c
	ca = c3
	cb = f
	cc = d
	cd = g
	ce = c4
	cf = h
	goto H
aC:
	lQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[44])))
	lR = m.G5
	if bo != lR {
		goto cC
	}
	lS = m.G5
	if o != lS {
		goto t
	}
T:
	l6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[39])))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if eY == 0 {
		goto cD
	}
	l8 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, c, eX)
	a = m.M
	K = l8
cE:
	eZ = 0
	e0 = 2744
	if K != 0 {
		goto cF
	}
	bw = 0
	bx = eZ
	by = e0
	goto r
aD:
	if eE == 0 {
		goto aC
	}
	goto R
q:
	eA = 2742
	G = m.Env.PyObject_RichCompare(m, o, bl, int32(2))
	a = m.M
	if G == 0 {
		jI = eA
		goto ap
	}
	lr = m.G12
	if G == lr {
		goto aE
	}
	ls = m.G11
	if G == ls {
		goto aE
	}
	lt = m.G5
	if G != lt {
		goto cG
	}
aE:
	lu = m.G12
	cV = base.B2i32(G == lu)
cH:
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	eD = 0
	if cV < eD {
		jG = eD
		jH = eA
		goto aq
	}
	eE = cV
	goto aD
cn:
	cU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ln = m.G23
	if cU == ln {
		goto q
	}
	lo = m.G24
	if cU != lo {
		goto cI
	}
	if o == bl {
		goto R
	}
	goto q
cI:
	lp = m.G25
	if cU != lp {
		goto q
	}
	if o == bl {
		goto R
	}
	lq = m.Env.PyUnicode_Equal(m, o, bl)
	a = m.M
	eE = base.B2i32(lq != 0)
	goto aD
cG:
	lv = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cV = lv
	goto cH
co:
	lz = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	H = lz
	goto cp
cq:
	lA = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[45])))
	lB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if eJ == 0 {
		goto cJ
	}
	lC = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, H, eI)
	a = m.M
	p = lC
cK:
	if p != 0 {
		goto cL
	}
	c2 = H
	c3 = 0
	c4 = 2742
	goto S
cJ:
	lD = m.Env.PyObject_GetAttr(m, H, eI)
	a = m.M
	p = lD
	goto cK
cL:
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	lE = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[46])))
	lF = m.G5
	if bm != lF {
		goto cM
	}
	lG = m.G5
	if p != lG {
		goto u
	}
	bn = 0
v:
	eQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eQ {
		goto aH
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eR
	if eR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	if bn != 0 {
		j = k
		i = c
		goto a
	}
	goto aC
cN:
	lP = m.Env.PyUnicode_Equal(m, p, bm)
	a = m.M
	bn = base.B2i32(lP == 0)
	goto v
u:
	I = m.Env.PyObject_RichCompare(m, p, bm, int32(3))
	a = m.M
	if I != 0 {
		goto cO
	}
	eP = 0
cP:
	jB = eP
	jC = p
	jD = 0
	jE = 2742
	goto ar
cM:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lH = m.G23
	if cW == lH {
		goto u
	}
	lI = m.G24
	if cW != lI {
		goto cQ
	}
	if p != bm {
		goto u
	}
	bn = 0
	goto v
cQ:
	lJ = m.G25
	if cW != lJ {
		goto u
	}
	if p != bm {
		goto cN
	}
	bn = 0
	goto v
cO:
	lK = m.G12
	if I == lK {
		goto aI
	}
	lL = m.G11
	if I == lL {
		goto aI
	}
	lM = m.G5
	if I != lM {
		goto cR
	}
aI:
	lN = m.G12
	cX = base.B2i32(I == lN)
cS:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto aJ
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	eO = 0
	if eO <= cX {
		bn = cX
		goto v
	}
	eP = eO
	goto cP
cR:
	lO = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cX = lO
	goto cS
aK:
	if eW == 0 {
		goto az
	}
	goto T
t:
	eS = 2744
	J = m.Env.PyObject_RichCompare(m, o, bo, int32(2))
	a = m.M
	if J == 0 {
		jI = eS
		goto ap
	}
	lX = m.G12
	if J == lX {
		goto aL
	}
	lY = m.G11
	if J == lY {
		goto aL
	}
	lZ = m.G5
	if J != lZ {
		goto cT
	}
aL:
	l4 = m.G12
	cZ = base.B2i32(J == l4)
cU:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	eV = 0
	if cZ < eV {
		jG = eV
		jH = eS
		goto aq
	}
	eW = cZ
	goto aK
cC:
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lT = m.G23
	if cY == lT {
		goto t
	}
	lU = m.G24
	if cY != lU {
		goto cV
	}
	if o == bo {
		goto T
	}
	goto t
cV:
	lV = m.G25
	if cY != lV {
		goto t
	}
	if o == bo {
		goto T
	}
	lW = m.Env.PyUnicode_Equal(m, o, bo)
	a = m.M
	eW = base.B2i32(lW != 0)
	goto aK
cT:
	l5 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cZ = l5
	goto cU
cD:
	l9 = m.Env.PyObject_GetAttr(m, c, eX)
	a = m.M
	K = l9
	goto cE
cF:
	ma = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[45])))
	mb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if e2 == 0 {
		goto cW
	}
	mc = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, K, e1)
	a = m.M
	l = mc
cX:
	if l != 0 {
		goto cY
	}
	jB = 0
	jC = K
	jD = eZ
	jE = e0
	goto ar
cW:
	md = m.Env.PyObject_GetAttr(m, K, e1)
	a = m.M
	l = md
	goto cX
cY:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto aN
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	me = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[46])))
	mf = m.G5
	if bp != mf {
		goto cZ
	}
	mg = m.G5
	if l == mg {
		bq = 1
		goto i
	}
U:
	e5 = 2744
	L = m.Env.PyObject_RichCompare(m, l, bp, int32(2))
	a = m.M
	if L != 0 {
		goto c0
	}
	c2 = l
	c3 = 0
	c4 = e5
	goto S
cZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = m.G23
	if c0 == mh {
		goto U
	}
	mi = m.G24
	if c0 != mi {
		goto c1
	}
	if l != bp {
		goto U
	}
	bq = 1
	goto i
c1:
	mj = m.G25
	if c0 != mj {
		goto U
	}
	if l != bp {
		goto cB
	}
	bq = 1
	goto i
c0:
	mk = m.G12
	if L == mk {
		goto aO
	}
	ml = m.G11
	if L == ml {
		goto aO
	}
	mm = m.G5
	if L != mm {
		goto c2
	}
aO:
	mn = m.G12
	c1 = base.B2i32(L == mn)
c3:
	e6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	e8 = 0
	if e8 <= c1 {
		bq = c1
		goto i
	}
	c2 = l
	c3 = e8
	c4 = e5
	goto S
c2:
	mo = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c1 = mo
	goto c3
cx:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto c4
	}
	ms = m.G17
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_GivenExceptionMatches(m, fd, mt)
	a = m.M
	if mu == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fe = Fn2463(m, c5)
	a = m.M
	if fe == 0 {
		goto as
	}
	q = fe
	goto aA
cy:
	my = m.Env.PyObject_GetAttr(m, c, ff)
	a = m.M
	N = my
	goto cz
cA:
	mz = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[39])))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if fi == 0 {
		goto c5
	}
	mB = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, c, fh)
	a = m.M
	O = mB
c6:
	if O != 0 {
		goto c7
	}
	fj = 0
	aa = fj
	ab = c
	s = c6
	ac = q
	ad = fj
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = N
	goto b
c5:
	mC = m.Env.PyObject_GetAttr(m, c, fh)
	a = m.M
	O = mC
	goto c6
c7:
	mD = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[45])))
	mE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if fl == 0 {
		goto c8
	}
	mF = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, O, fk)
	a = m.M
	ak = mF
c9:
	if ak != 0 {
		goto da
	}
	aa = 0
	ab = c
	s = c6
	ac = q
	ad = O
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = N
	goto b
c8:
	mG = m.Env.PyObject_GetAttr(m, O, fk)
	a = m.M
	ak = mG
	goto c9
da:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aQ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	mH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mI = m.G22
	if mH == mI {
		goto db
	}
	al = 0
	a5 = q
	fs = -2147483647
	ft = b + 80 | 4
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fu = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mJ
	am = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[48])))
	if am == 0 {
		fG = ak
		fH = al
		fI = a5
		fJ = N
		goto dd
	}
	fv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fv {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fv + 1
de:
	e = m.Env.PyObject_Vectorcall(m, a5, ft, fs, am)
	a = m.M
	if al == 0 {
		goto V
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto V
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aS:
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	fE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fE {
		goto aU
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fF
	if fF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aU:
	if e != 0 {
		goto df
	}
	bN = 0
	fG = bN
	fH = bN
	fI = bN
	fJ = bN
dd:
	aa = fG
	ab = c
	s = fH
	ac = fI
	ad = 0
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = fJ
	goto b
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fo {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fo + 1
dg:
	fp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fp {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fp + 1
dh:
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	al = c9
	a5 = c8
	fs = 2
	ft = b + 80
	goto dc
df:
	if h == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	mK = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[39])))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fN == 0 {
		goto di
	}
	mM = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	P = mM
dj:
	if P != 0 {
		goto dk
	}
	aH = 0
	aI = 2747
	goto c
di:
	mN = m.Env.PyObject_GetAttr(m, c, fM)
	a = m.M
	P = mN
	goto dj
dk:
	mO = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[45])))
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fP == 0 {
		goto dl
	}
	mQ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, P, fO)
	a = m.M
	r = mQ
dm:
	if r != 0 {
		goto dn
	}
	jv = P
	jw = 2747
	goto au
dl:
	mR = m.Env.PyObject_GetAttr(m, P, fO)
	a = m.M
	r = mR
	goto dm
dn:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto aW
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	mS = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[49])))
	mT = m.G5
	if bs != mT {
		goto do
	}
	mU = m.G5
	if r != mU {
		goto w
	}
	bt = 1
x:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aX:
	if bt == 0 {
		goto dp
	}
	m4 = m.G12
	if e == m4 {
		goto aY
	}
	m5 = m.G11
	if e == m5 {
		goto aY
	}
	m6 = m.G5
	if e != m6 {
		goto dq
	}
aY:
	m7 = m.G12
	is = base.B2i32(e == m7)
dr:
	it = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[41])))
	bW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[50])))
	oN = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, oM, bW, oN)
	a = m.M
	if is == 0 {
		goto ds
	}
	if B == 0 {
		goto dt
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iu {
		Y = B
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iu + 1
	Y = B
aZ:
	oR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[51])))
	oS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iy == 0 {
		goto du
	}
	oT = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, Y, ix)
	a = m.M
	C = oT
dv:
	iz = 2749
	if C != 0 {
		goto dw
	}
	b2 = 0
	b3 = Y
	b4 = iz
	goto s
dx:
	m3 = m.Env.PyUnicode_Equal(m, r, bs)
	a = m.M
	bt = base.B2i32(m3 != 0)
	goto x
w:
	Q = m.Env.PyObject_RichCompare(m, r, bs, int32(2))
	a = m.M
	if Q != 0 {
		goto dy
	}
	fV = 0
dz:
	dc = 0
	ch = fV
	ci = c
	cj = dc
	ck = r
	cl = dc
	cm = g
	cn = d
	co = 2747
	cp = f
	cq = dc
	cr = e
	goto o
do:
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mV = m.G23
	if da == mV {
		goto w
	}
	mW = m.G24
	if da != mW {
		goto dA
	}
	if r != bs {
		goto w
	}
	bt = 1
	goto x
dA:
	mX = m.G25
	if da != mX {
		goto w
	}
	if r != bs {
		goto dx
	}
	bt = 1
	goto x
dy:
	mY = m.G12
	if Q == mY {
		goto a0
	}
	mZ = m.G11
	if Q == mZ {
		goto a0
	}
	m0 = m.G5
	if Q != m0 {
		goto dB
	}
a0:
	m1 = m.G12
	db = base.B2i32(Q == m1)
dC:
	fS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a1:
	fU = 0
	if fU <= db {
		bt = db
		goto x
	}
	fV = fU
	goto dz
dB:
	m2 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	db = m2
	goto dC
a2:
	goto cr
e:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = k
	i = c
	d = be
	h = e
	goto a
dD:
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i9 {
		goto a3
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ja
	if ja != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	o9 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[43])))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jc == 0 {
		goto dE
	}
	pb = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	aE = pb
dF:
	if aE != 0 {
		goto dG
	}
	b2 = 0
	b3 = D
	b4 = bY
	goto s
y:
	i8 = 0
	bf = i8
	bg = i8
	bh = bZ
	bi = b0
	goto d
ds:
	if B == 0 {
		goto dH
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i3 {
		Z = B
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = i3 + 1
	Z = B
a4:
	o5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[52])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if i7 == 0 {
		goto dI
	}
	o7 = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, Z, i6)
	a = m.M
	D = o7
dJ:
	bY = 2751
	if D != 0 {
		goto dD
	}
	bZ = bY
	b0 = Z
	goto y
dK:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i1 {
		j = k
		i = c
		d = bX
		h = e
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i2
	if i2 != 0 {
		j = k
		i = c
		d = bX
		h = e
		goto a
	}
	be = bX
	goto e
a5:
	if dC == 0 {
		jW = c
		jX = dD
		jY = dE
		jZ = g
		j0 = d
		j1 = dF
		j2 = f
		j3 = dG
		j4 = e
		j5 = dH
		goto aj
	}
	cg = dC
	jK = c
	jL = dD
	jM = f
	jN = dE
	jO = d
	jP = g
	jQ = dF
	jR = e
	jS = dG
	jT = dH
	goto ce
a6:
	dC = iW
	dD = 0
	dE = iX
	dF = iY
	dG = iZ
	dH = i0
	goto a5
dp:
	m8 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[39])))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(m9)+72))
	if f1 == 0 {
		goto dL
	}
	na = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	R = na
dM:
	an = 0
	bO = 2752
	if R == an {
		bZ = bO
		b0 = an
		goto y
	}
	nc = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[45])))
	nd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if f3 == 0 {
		goto dN
	}
	ne = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, R, f2)
	a = m.M
	n = ne
dO:
	if n != 0 {
		goto dP
	}
	dd = 0
	ch = dd
	ci = c
	cj = dd
	ck = R
	cl = dd
	cm = g
	cn = d
	co = bO
	cp = f
	cq = an
	cr = e
	goto o
dq:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fY <= fZ {
		is = fZ
		goto dr
	}
	aH = fY
	aI = 2748
	goto c
dL:
	nb = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	R = nb
	goto dM
dN:
	nf = m.Env.PyObject_GetAttr(m, R, f2)
	a = m.M
	n = nf
	goto dO
dP:
	f4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f4 {
		goto a7
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f5
	if f5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	ng = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[46])))
	nh = m.G5
	if bu != nh {
		goto dQ
	}
	ni = m.G5
	if n != ni {
		goto z
	}
	bv = 1
A:
	f9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f9 {
		goto a8
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ga
	if ga != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	if bv == 0 {
		goto dR
	}
	ns = m.G12
	if e == ns {
		goto a9
	}
	nt = m.G11
	if e == nt {
		goto a9
	}
	nu = m.G5
	if e != nu {
		goto dS
	}
a9:
	nv = m.G12
	hr = base.B2i32(e == nv)
dT:
	hs = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	bT = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[50])))
	oj = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, oi, bT, oj)
	a = m.M
	if hr == 0 {
		goto dU
	}
	if y == 0 {
		goto dV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ht {
		W = y
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ht + 1
	W = y
ba:
	on = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[53])))
	oo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hx == 0 {
		goto dW
	}
	op = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, W, hw)
	a = m.M
	z = op
dX:
	if z != 0 {
		goto dY
	}
	jv = W
	jw = 2754
	goto au
dZ:
	nr = m.Env.PyUnicode_Equal(m, n, bu)
	a = m.M
	bv = base.B2i32(nr != 0)
	goto A
z:
	S = m.Env.PyObject_RichCompare(m, n, bu, int32(2))
	a = m.M
	if S != 0 {
		goto d0
	}
	bf = 0
	bg = n
	bh = bO
	bi = an
	goto d
dQ:
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nj = m.G23
	if de == nj {
		goto z
	}
	nk = m.G24
	if de != nk {
		goto d1
	}
	if n != bu {
		goto z
	}
	bv = 1
	goto A
d1:
	nl = m.G25
	if de != nl {
		goto z
	}
	if n != bu {
		goto dZ
	}
	bv = 1
	goto A
d0:
	nm = m.G12
	if S == nm {
		goto bb
	}
	nn = m.G11
	if S == nn {
		goto bb
	}
	no = m.G5
	if S != no {
		goto d2
	}
bb:
	np = m.G12
	df = base.B2i32(S == np)
d3:
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bc:
	f8 = 0
	if df < f8 {
		b2 = f8
		b3 = n
		b4 = bO
		goto s
	}
	bv = df
	goto A
d2:
	nq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	df = nq
	goto d3
dR:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[54])))
	if nx == 0 {
		goto bd
	}
	ny = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[39])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if ge == 0 {
		goto d4
	}
	nA = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	T = nA
d5:
	gf = 2758
	dg = 0
	if T == dg {
		a8 = dg
		a9 = gf
		goto f
	}
	nC = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[45])))
	nD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if gh == 0 {
		goto d6
	}
	nE = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, T, gg)
	a = m.M
	ao = nE
d7:
	if ao != 0 {
		goto d8
	}
	gi = 0
	aJ = c
	aK = dg
	aL = T
	aM = g
	aN = d
	aO = gf
	aP = f
	aQ = gi
	aR = e
	aS = gi
	goto h
dS:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gb <= gc {
		hr = gc
		goto dT
	}
	aH = gb
	aI = 2753
	goto c
X:
	hq = 0
	aJ = c
	aK = dq
	aL = hq
	aM = g
	aN = d
	aO = dr
	aP = f
	aQ = ds
	aR = e
	aS = hq
	goto h
f:
	dq = a8
	dr = a9
	ds = 0
	goto X
bd:
	nK = m.G12
	if e == nK {
		goto be
	}
	nL = m.G11
	if e == nL {
		goto be
	}
	nM = m.G5
	if e != nM {
		goto d9
	}
be:
	nN = m.G12
	gs = base.B2i32(e == nN)
ea:
	gt = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[41])))
	bQ = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[50])))
	nP = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, nO, bQ, nP)
	a = m.M
	if gs == 0 {
		goto eb
	}
	if v == 0 {
		goto ec
	}
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		U = v
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gu + 1
	U = v
bf:
	nT = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[55])))
	nU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if gy == 0 {
		goto ed
	}
	nV = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, U, gx)
	a = m.M
	w = nV
ee:
	dh = 2760
	if w != 0 {
		goto ef
	}
	dq = U
	dr = dh
	ds = 0
	goto X
d4:
	nB = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	T = nB
	goto d5
d6:
	nF = m.Env.PyObject_GetAttr(m, T, gg)
	a = m.M
	ao = nF
	goto d7
d8:
	gj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gj {
		goto bg
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gk
	if gk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	gl = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[56])))
	gm = Fn2674(m, ao, nH)
	a = m.M
	if !(gl <= gm) {
		jx = ao
		jy = gl
		jz = 2758
		goto at
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gn {
		goto bh
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp
	if gp != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	if gm != 0 {
		goto bd
	}
	bP = 0
	nI = m.G52
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	Fn2495(m, nJ, bP, bP, bP)
	a = m.M
	a8 = bP
	a9 = 2758
	goto f
d9:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gq <= gr {
		gs = gr
		goto ea
	}
	a8 = gq
	a9 = 2759
	goto f
bi:
	a8 = 0
	a9 = 2760
	goto f
eb:
	if v == 0 {
		goto eg
	}
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		V = v
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gX + 1
	V = v
bj:
	n7 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[57])))
	n8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if g1 == 0 {
		goto eh
	}
	n9 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, V, g0)
	a = m.M
	x = n9
ei:
	dm = 2762
	if x != 0 {
		goto ej
	}
	dq = 0
	dr = dm
	ds = V
	goto X
ec:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto ek
	}
	nQ = m.G17
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, gv, nR)
	a = m.M
	if nS == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	gw = Fn2463(m, bQ)
	a = m.M
	if gw == 0 {
		goto bi
	}
	U = gw
	goto bf
ed:
	nW = m.Env.PyObject_GetAttr(m, U, gx)
	a = m.M
	w = nW
	goto ee
ef:
	gz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gz {
		goto bk
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gA
	if gA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	nX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[43])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if gC == 0 {
		goto el
	}
	nZ = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	ap = nZ
em:
	if ap != 0 {
		goto en
	}
	di = 0
	aJ = c
	aK = di
	aL = di
	aM = g
	aN = d
	aO = dh
	aP = f
	aQ = di
	aR = e
	aS = w
	goto h
el:
	n0 = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	ap = n0
	goto em
en:
	n1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n2 = m.G22
	if n1 == n2 {
		goto eo
	}
	gH = -2147483648
	aq = 0
	gI = a4
	a6 = w
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	n3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[58])))
	if ar == 0 {
		gS = ap
		gT = aq
		gU = a6
		goto eq
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gJ {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gJ + 1
er:
	bR = m.Env.PyObject_Vectorcall(m, a6, gI, gH, ar)
	a = m.M
	if aq == 0 {
		goto Y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gK {
		goto Y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gL
	if gL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Y:
	gM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gM {
		goto bl
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gN
	if gN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bl:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gO {
		goto bm
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gP
	if gP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gQ {
		goto bn
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gR
	if gR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bn:
	if bR != 0 {
		goto es
	}
	dl = 0
	gS = dl
	gT = dl
	gU = dl
eq:
	aJ = c
	aK = gS
	aL = gT
	aM = g
	aN = d
	aO = dh
	aP = f
	aQ = 0
	aR = e
	aS = gU
	goto h
eo:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gD {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gD + 1
et:
	gE = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gE {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gE + 1
eu:
	gF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gF {
		goto bo
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gG
	if gG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bo:
	gH = 1
	aq = dk
	gI = b + 80
	a6 = dj
	goto ep
es:
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		j = k
		i = c
		d = bR
		h = e
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if gW != 0 {
		j = k
		i = c
		d = bR
		h = e
		goto a
	}
	be = bR
	goto e
bp:
	a8 = 0
	a9 = 2762
	goto f
eg:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto ev
	}
	n4 = m.G17
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, gY, n5)
	a = m.M
	if n6 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ev:
	gZ = Fn2463(m, bQ)
	a = m.M
	if gZ == 0 {
		goto bp
	}
	V = gZ
	goto bj
eh:
	oa = m.Env.PyObject_GetAttr(m, V, g0)
	a = m.M
	x = oa
	goto ei
ej:
	g2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g2 {
		goto bq
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g3
	if g3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ob = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[43])))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if g5 == 0 {
		goto ew
	}
	od = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	as = od
ex:
	if as == 0 {
		a8 = x
		a9 = dm
		goto f
	}
	of = *(*int32)(unsafe.Add(a, uint32(x)+4))
	og = m.G22
	if of == og {
		goto ey
	}
	ha = -2147483648
	a7 = x
	hb = a4
	at = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	oh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[58])))
	if au == 0 {
		hl = a7
		hm = as
		hn = at
		goto eA
	}
	hc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hc {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hc + 1
eB:
	bS = m.Env.PyObject_Vectorcall(m, a7, hb, ha, au)
	a = m.M
	if at == 0 {
		goto Z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hd {
		goto Z
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = he
	if he != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	hf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hf {
		goto br
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hg
	if hg != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
br:
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hh {
		goto bs
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hi
	if hi != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	hj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hj {
		goto bt
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hk
	if hk != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bt:
	if bS != 0 {
		goto eC
	}
	dp = 0
	hl = dp
	hm = dp
	hn = dp
eA:
	aJ = c
	aK = hl
	aL = 0
	aM = g
	aN = d
	aO = dm
	aP = f
	aQ = hm
	aR = e
	aS = hn
	goto h
ew:
	oe = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	as = oe
	goto ex
ey:
	dn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	do = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g6 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g6 + 1
eD:
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g7 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g7 + 1
eE:
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bu:
	ha = 1
	a7 = dn
	hb = b + 80
	at = do
	goto ez
eC:
	ho = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ho {
		j = k
		i = c
		d = bS
		h = e
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hp
	if hp != 0 {
		j = k
		i = c
		d = bS
		h = e
		goto a
	}
	be = bS
	goto e
bv:
	bZ = 2754
	b0 = an
	goto y
dU:
	if y == 0 {
		goto eF
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		X = y
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hY + 1
	X = y
bw:
	oB = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[59])))
	oC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if h2 == 0 {
		goto eG
	}
	oD = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, X, h1)
	a = m.M
	A = oD
eH:
	if A != 0 {
		goto eI
	}
	bf = X
	bg = 0
	bh = 2756
	bi = an
	goto d
dV:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto eJ
	}
	ok = m.G17
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, hu, ol)
	a = m.M
	if om == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	hv = Fn2463(m, bT)
	a = m.M
	if hv == 0 {
		goto bv
	}
	W = hv
	goto ba
dW:
	oq = m.Env.PyObject_GetAttr(m, W, hw)
	a = m.M
	z = oq
	goto dX
dY:
	hy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hy {
		goto bx
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hz
	if hz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bx:
	or = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[43])))
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hB == 0 {
		goto eK
	}
	ot = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, c, hA)
	a = m.M
	av = ot
eL:
	if av != 0 {
		goto eM
	}
	hC = 0
	bf = hC
	bg = hC
	bh = 2754
	bi = z
	goto d
eK:
	ou = m.Env.PyObject_GetAttr(m, c, hA)
	a = m.M
	av = ou
	goto eL
eM:
	ov = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ow = m.G22
	if ov == ow {
		goto eN
	}
	aw = 0
	hH = -2147483648
	hI = a4
	ba = z
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ox = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[58])))
	if ax == 0 {
		hS = av
		hT = aw
		hU = ba
		goto eP
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hJ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ + 1
eQ:
	bU = m.Env.PyObject_Vectorcall(m, ba, hI, hH, ax)
	a = m.M
	if aw == 0 {
		goto aa
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hK {
		goto aa
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hL
	if hL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	hM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hM {
		goto by
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hN
	if hN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bz
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bz:
	hQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hQ {
		goto bA
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hR
	if hR != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	if bU != 0 {
		goto eR
	}
	dv = 0
	hS = dv
	hT = dv
	hU = dv
eP:
	hV = 0
	dC = hS
	dD = hT
	dE = hV
	dF = 2754
	dG = hU
	dH = hV
	goto a5
eN:
	dt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	du = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hD {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hD + 1
eS:
	hE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hE {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hE + 1
eT:
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		goto bB
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hG
	if hG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bB:
	aw = du
	hH = 1
	hI = b + 80
	ba = dt
	goto eO
eR:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		j = k
		i = c
		d = bU
		h = e
		goto a
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		j = k
		i = c
		d = bU
		h = e
		goto a
	}
	be = bU
	goto e
bC:
	bZ = 2756
	b0 = an
	goto y
eF:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto eU
	}
	oy = m.G17
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, hZ, oz)
	a = m.M
	if oA == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eU:
	h0 = Fn2463(m, bT)
	a = m.M
	if h0 == 0 {
		goto bC
	}
	X = h0
	goto bw
eG:
	oE = m.Env.PyObject_GetAttr(m, X, h1)
	a = m.M
	A = oE
	goto eH
eI:
	h3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h3 {
		goto bD
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h4
	if h4 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	oF = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[43])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if h6 == 0 {
		goto eV
	}
	oH = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, c, h5)
	a = m.M
	ay = oH
eW:
	if ay != 0 {
		goto eX
	}
	b8 = A
	b9 = c
	ca = 0
	cb = f
	cc = d
	cd = g
	ce = 2756
	cf = e
	goto H
eV:
	oI = m.Env.PyObject_GetAttr(m, c, h5)
	a = m.M
	ay = oI
	goto eW
eX:
	oJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oK = m.G22
	if oJ == oK {
		goto eY
	}
	bb = A
	ib = -2147483648
	ic = a4
	az = 0
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	oL = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[58])))
	if aA == 0 {
		in = bb
		io = az
		ip = ay
		goto e0
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = id + 1
e1:
	bV = m.Env.PyObject_Vectorcall(m, bb, ic, ib, aA)
	a = m.M
	if az == 0 {
		goto ab
	}
	ie = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ie {
		goto ab
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ig
	if ig != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ab:
	ih = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ih {
		goto bE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ii
	if ii != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bE:
	ij = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ij {
		goto bF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ik
	if ik != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bF:
	il = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < il {
		goto bG
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = im
	if im != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bG:
	if bV != 0 {
		goto e2
	}
	dy = 0
	in = dy
	io = dy
	ip = dy
e0:
	iW = in
	iX = 0
	iY = 2756
	iZ = io
	i0 = ip
	goto a6
eY:
	dw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < h7 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = h7 + 1
e3:
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < h8 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = h8 + 1
e4:
	h9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h9 {
		goto bH
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ia
	if ia != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bH:
	bb = dw
	ib = 1
	ic = b + 80
	az = dx
	goto eZ
e2:
	iq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iq {
		j = k
		i = c
		d = bV
		h = e
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ir
	if ir != 0 {
		j = k
		i = c
		d = bV
		h = e
		goto a
	}
	be = bV
	goto e
dt:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto e5
	}
	oO = m.G17
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, iv, oP)
	a = m.M
	if oQ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e5:
	iw = Fn2463(m, bW)
	a = m.M
	if iw == 0 {
		goto av
	}
	Y = iw
	goto aZ
du:
	oU = m.Env.PyObject_GetAttr(m, Y, ix)
	a = m.M
	C = oU
	goto dv
dw:
	iA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iA {
		goto bI
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iB
	if iB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	oV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[43])))
	oW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if iD == 0 {
		goto e6
	}
	oX = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, c, iC)
	a = m.M
	aB = oX
e7:
	if aB == 0 {
		aH = C
		aI = iz
		goto c
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o0 = m.G22
	if oZ == o0 {
		goto e8
	}
	bc = C
	aC = 0
	iI = -2147483648
	iJ = a4
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	o1 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[58])))
	if aD != 0 {
		goto fa
	}
	iT = aC
	iU = aB
	iV = bc
fb:
	iW = iT
	iX = iU
	iY = 2749
	iZ = 0
	i0 = iV
	goto a6
e6:
	oY = m.Env.PyObject_GetAttr(m, c, iC)
	a = m.M
	aB = oY
	goto e7
e8:
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iE {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = iE + 1
fc:
	iF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iF {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iF + 1
fd:
	iG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iG {
		goto bJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iH
	if iH != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bJ:
	bc = dz
	aC = dA
	iI = 1
	iJ = b + 80
	goto e9
fa:
	iK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iK {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iK + 1
fe:
	bX = m.Env.PyObject_Vectorcall(m, bc, iJ, iI, aD)
	a = m.M
	if aC == 0 {
		goto ac
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iL {
		goto ac
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iM
	if iM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iN {
		goto bK
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iO
	if iO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	iP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bL:
	iR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bM:
	if bX != 0 {
		goto dK
	}
	dB = 0
	iT = dB
	iU = dB
	iV = dB
	goto fb
dH:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto ff
	}
	o2 = m.G17
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, i4, o3)
	a = m.M
	if o4 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	i5 = Fn2463(m, bW)
	a = m.M
	if i5 == 0 {
		goto a2
	}
	Z = i5
	goto a4
dI:
	o8 = m.Env.PyObject_GetAttr(m, Z, i6)
	a = m.M
	D = o8
	goto dJ
dE:
	pc = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	aE = pc
	goto dF
dG:
	pd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pe = m.G22
	if pd == pe {
		goto fg
	}
	aF = 0
	jh = -2147483648
	bd = D
	ji = a4
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	pf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[58])))
	if aG == 0 {
		bf = aF
		bg = bd
		bh = bY
		bi = aE
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jj {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jj + 1
fi:
	b1 = m.Env.PyObject_Vectorcall(m, bd, ji, jh, aG)
	a = m.M
	if aF == 0 {
		goto ad
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jk {
		goto ad
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jl
	if jl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	jm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jm {
		goto bN
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jn
	if jn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bN:
	jo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jo {
		goto bO
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jp
	if jp != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bO:
	jq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jq {
		goto bP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jr
	if jr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bP:
	if b1 != 0 {
		goto fj
	}
	aH = 0
	aI = bY
	goto c
fg:
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jd {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jd + 1
fk:
	je = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < je {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = je + 1
fl:
	jf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jf {
		goto bQ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jg
	if jg != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	aF = dJ
	jh = 1
	bd = dI
	ji = b + 80
	goto fh
fj:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		j = k
		i = c
		d = b1
		h = e
		goto a
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jt
	if jt != 0 {
		j = k
		i = c
		d = b1
		h = e
		goto a
	}
	be = b1
	goto e
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if b != 0 {
		f = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	g = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	return g
}
func Fn4416(m *base.Module, l0 int32) int32 {
	a := m.M
	var h6, k, h7, bA, h8, h9, ia, bB, bC, aA, aT, bD, bE, bF, bG, bH int32
	var bI, aU, ib, ic, id, ie, aV, aW, bJ, ig, bK, aX, ih, bL, ii, bM int32
	var bN, bO, bP, bQ, bR, bS, aY, s, ap, bT, bU, aZ, ij, ik, ab, aB int32
	var I, il, im, bV, bW, in, bX, bY, a0, aq, io, ip, a1, aC, a2, a3 int32
	var aD, aE, a4, aF, a5, a6, iq, ir, bZ, b0, aG, is, aH, b1, b2, it int32
	var b3, b4, iu, b5, b6, iv, b7, b8, b9, a7, ca, cb, iw, ix, iy, cc int32
	var iz, cd, iA, iB, ce, ar, cf, cg, ch, ci, iC, iD, cj, iE, iF, iG int32
	var iH, a8, iI, iJ, iK, iL, a9, iM, iN, ck, iO, iP, B, ba, iQ, iR int32
	var iS, cl, cm, iT, iU, iV, ac, iW, iX, ad, cn, iY, iZ, i0, co, cp int32
	var cq, i1, bb, cr, i2, J, cs, i3, ct, ae, cu, i4, i5, i6, cv, cw int32
	var cx, cy, cz, i7, bc, cA, i8, K, cB, i9, cC, af, cD, ja, jb, jc int32
	var cE, cF, cG, cH, cI, jd, bd, cJ, je, L, cK, jf, cL, ag, cM, jg int32
	var jh, ji, cN, cO, cP, cQ, be, jj, as, jk, jl, N, cR, jm, cS, ah int32
	var cT, cU, jn, jo, jp, cV, cW, cX, cY, r, cZ, O, c0, jq, jr, js int32
	var c1, c2, jt, ju, jv, c3, c4, jw, jx, jy, c5, c6, jz, jA, jB, c7 int32
	var c8, jC, jD, jE, c9, da, jF, jG, jH, db, dc, jI, jJ, jK, dd, de int32
	var jL, jM, jN, df, dg, p, dh, t, di, jO, jP, jQ, dj, dk, jR, jS int32
	var jT, dl, dm, jU, jV, jW, dn, do, jX, jY, jZ, dp, dq, j0, j1, j2 int32
	var dr, ds, j3, j4, j5, dt, du, j6, j7, j8, dv, dw, j9, ka, kb, dx int32
	var dy, kc, kd, ke, dz, dA, kf, kg, kh, dB, dC, ki, kj, kk, dD, dE int32
	var kl, km, kn, dF, dG, ko, kp, kq, dH, dI, aI, C, bf, kr, z, dJ int32
	var bg, E, dK, dL, ks, kt, dM, ku, kv, kw, kx, dN, bh, dO, dP, ky int32
	var kz, A, bi, kA, dQ, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL int32
	var aJ, P, aK, kM, kN, F, dR, dS, kO, G, bj, kP, dT, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, aL, Q, k1, k2, ai, dU, dV, k3 int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, bk, k4, d4, d5, d6, d7, k5, k6 int32
	var k7, d8, d9, ea, eb, b, c, k8, k9, la, ec, lb, lc, ld, ed, le int32
	var lf, lg, ee, lh, li, lj, ef, lk, ll, lm, eg, ln, lo, lp, eh, lq int32
	var lr, ls, ei, lt, lu, lv, ej, lw, lx, ly, ek, lz, lA, lB, el, lC int32
	var lD, lE, em, lF, lG, lH, en, lI, lJ, lK, eo, lL, lM, lN, ep, lO int32
	var lP, lQ, eq, lR, lS, lT, er, lU, lV, lW, es, lX, lY, lZ, et, l1 int32
	var l2, l3, eu, l4, l5, l6, ev, l7, l8, l9, ew, ma, mb, mc, ex, md int32
	var me, mf, ey, mg, mh, mi, ez, mj, mk, ml, eA, mm, mn, mo, eB, mp int32
	var mq, mr, eC, ms, mt, mu, eD, mv, mw, mx, eE, my, mz, mA, eF, mB int32
	var mC, mD, eG, mE, mF, mG, eH, mH, mI, mJ, eI, mK, mL, mM, eJ, mN int32
	var mO, mP, eK, mQ, mR, mS, eL, mT, mU, mV, eM, mW, mX, mY, eN, mZ int32
	var m0, m1, eO, m2, m3, m4, eP, m5, m6, m7, eQ, m8, m9, na, eR, nb int32
	var nc, nd, eS, ne, nf, ng, eT, nh, ni, nj, eU, nk, nl, nm, eV, nn int32
	var no, np, eW, nq, nr, ns, eX, nt, nu, nv, eY, nw, nx, ny, eZ, nz int32
	var nA, nB, e0, nC, nD, nE, e1, nF, nG, nH, e2, nI, nJ, nK, e3, nL int32
	var nM, nN, e4, nO, nP, nQ, e5, nR, nS, nT, e6, nU, nV, nW, e7, nX int32
	var nY, nZ, e8, n0, n1, n2, e9, n3, n4, n5, fa, n6, n7, n8, fb, n9 int32
	var oa, ob, fc, oc, od, oe, fd, of, og, oh, fe, oi, oj, ok, ff, ol int32
	var om, on, fg, oo, op, oq, fh, or, os, ot, fi, ou, ov, ow, fj, ox int32
	var oy, oz, fk, oA, oB, oC, fl, oD, oE, oF, fm, oG, oH, oI, fn, oJ int32
	var oK, oL, fo, oM, oN, oO, fp, oP, oQ, oR, fq, oS, oT, oU, fr, oV int32
	var oW, oX, fs, oY, oZ, o0, ft, o1, o2, o3, fu, o4, o5, o6, fv, o7 int32
	var o8, o9, fw, pa, pb, pc, fx, pd, pe, pf, fy, pg, ph, pi, fz, pj int32
	var pk, pl, fA, pm, pn, po, fB, pp, pq, pr, fC, ps, pt, pu, fD, pv int32
	var pw, px, fE, py, pz, pA, fF, pB, pC, pD, fG, pE, pF, pG, fH, pH int32
	var pI, pJ, fI, pK, pL, pM, fJ, pN, pO, pP, fK, pQ, pR, pS, fL, pT int32
	var pU, pV, fM, pW, pX, pY, fN, pZ, p0, p1, fO, p2, p3, p4, fP, p5 int32
	var p6, p7, fQ, p8, p9, qa, fR, qb, qc, qd, fS, qe, qf, qg, fT, qh int32
	var qi, qj, fU, qk, ql, qm, fV, qn, qo, qp, fW, qq, qr, qs, fX, qt int32
	var qu, qv, fY, qw, qx, qy, fZ, qz, qA, qB, f0, qC, qD, qE, f1, qF int32
	var qG, qH, f2, qI, qJ, qK, f3, qL, qM, qN, f4, qO, qP, qQ, f5, qR int32
	var qS, qT, f6, qU, qV, qW, f7, qX, qY, qZ, f8, q0, q1, q2, f9, q3 int32
	var q4, q5, ga, q6, q7, q8, gb, q9, ra, rb, gc, rc, rd, re, gd, rf int32
	var rg, rh, ge, ri, rj, rk, gf, rl, rm, rn, gg, ro, rp, rq, gh, rr int32
	var rs, rt, gi, ru, rv, rw, gj, rx, ry, rz, gk, rA, rB, rC, gl, rD int32
	var rE, rF, gm, rG, rH, rI, gn, rJ, rK, rL, gp, rM, rN, rO, gq, rP int32
	var rQ, rR, gr, rS, rT, rU, gs, rV, rW, rX, gt, rY, rZ, r0, gu, r1 int32
	var r2, r3, gv, r4, r5, r6, gw, r7, r8, r9, gx, sa, sb, sc, gy, sd int32
	var se, sf, gz, sg, sh, si, gA, sj, sk, sl, gB, sm, sn, so, gC, sp int32
	var sq, sr, gD, ss, st, su, gE, sv, sw, sx, gF, sy, sz, sA, gG, sB int32
	var sC, sD, gH, sE, sF, sG, gI, sH, sI, sJ, gJ, sK, sL, sM, gK, sN int32
	var sO, sP, gL, sQ, sR, sS, gM, sT, sU, sV, gN, sW, sX, sY, gO, sZ int32
	var s0, s1, gP, s2, s3, s4, gQ, s5, s6, s7, gR, s8, s9, ta, gS, tb int32
	var tc, td, gT, te, tf, tg, gU, th, ti, tj, gV, tk, tl, tm, gW, tn int32
	var to, tp, gX, tq, tr, ts, gY, tt, tu, tv, gZ, tw, tx, ty, g0, tz int32
	var tA, tB, g1, tC, tD, tE, g2, tF, tG, tH, g3, tI, tJ, tK, g4, tL int32
	var tM, tN, g5, tO, tP, tQ, g6, tR, tS, tT, g7, tU, tV, tW, g8, tX int32
	var tY, tZ, g9, t0, t1, t2, ha, t3, t4, t5, hb, t6, t7, t8, hc, t9 int32
	var ua, ub, hd, uc, ud, ue, he, uf, ug, uh, hf, ui, uj, uk, hg, ul int32
	var um, un, hh, uo, up, uq, hi, ur, us, ut, hj, uu, uv, uw, hk, ux int32
	var uy, uz, hl, uA, uB, uC, hm, hn, uD, uE, uF, ho, hp, y, hq, bl int32
	var hr, uG, uH, uI, hs, ht, uJ, uK, uL, bm, at, uM, uN, uO, uP, H int32
	var uQ, au, hu, hv, uR, uS, uT, hw, hx, aj, hy, hz, uU, uV, uW, hA int32
	var hB, hC, hD, hE, hF, h, i, j, bn, l, bo, q, bp, d, bq, br int32
	var ak, al, am, an, ao, hG, bs, uX, hH, hI, e, f, g, u, v, w int32
	var x, hJ, R, S, T, U, V, W, hK, hL, av, aw, ax, ay, az, aM int32
	var aN, aO, aP, aQ, hM, hN, X, Y, Z, aa, hO, hP, hQ, hR, aR, hS int32
	var hT, hU, bt, bu, hV, hW, uY, uZ, u0, bv, bw, hX, hY, hZ, h0, n int32
	var o, u1, h1, u2, u3, bx, h2, aS, u4, h3, h4, u5, u6, u7, u8, D int32
	var u9, va, h5, by, bz int32
	_, _, _ = ig, kx, uQ
	h6 = m.G0
	k = h6 - 272
	m.G0 = k
	h7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[60])))
	if bA == 0 {
		goto aa
	}
	if bA != l0 {
		goto ab
	}
	by = 0
	bz = k
q:
	m.G0 = bz + 272
	return by
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB + 1
ac:
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[60]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[61]))) = aA
	aT = 0
	if aA != 0 {
		goto ad
	}
	n = aT
	o = 1
e:
	u1 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[60])))
	if h1 == 0 {
		goto ae
	}
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[61])))
	if n^1|base.B2i32(u3 == 0) != 0 {
		aS = h1
		goto af
	}
	bx = m.G1
	Fn4425(m, bx+38429, o, bx+2101)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[60])))
	if h2 == 0 {
		D = k
		goto i
	}
	aS = h2
af:
	u4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[60]))) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h3 {
		D = k
		goto i
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h4
	if h4 != 0 {
		D = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	D = k
i:
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[60])))
	if va != 0 {
		goto ag
	}
	h5 = -1
ah:
	by = h5
	bz = D
	goto q
ab:
	h8 = m.G1
	h9 = m.G6
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+102580)
	a = m.M
	by = -1
	bz = k
	goto q
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bD + 1
ai:
	bE = m.G1
	bF = m.Env.PyImport_AddModuleRef(m, bE+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[62]))) = bF
	if bF == 0 {
		n = aT
		o = 1
		goto e
	}
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[63]))) = bH
	if bH == 0 {
		n = aT
		o = 1
		goto e
	}
	bI = 0
	aU = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[60])))
	ic = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62])))
	id = m.Env.PyObject_SetAttrString(m, ib, aU+79008, ic)
	a = m.M
	if !(bI <= id) {
		n = bI
		o = 1
		goto e
	}
	ie = m.G7
	aV = *(*int32)(unsafe.Add(a, uint32(ie)))
	if aV&-65536 == 51314688 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k+48))) = int32(uint32(aV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+52))) = int32(uint32(aV)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 64424509443
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW + 38434
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aW + 43003
	bJ = k + 64
	ig = m.Env.PyOS_snprintf(m, bJ, int32(200), aW+57353, k+32)
	a = m.M
	bK = 1
	aX = 0
	ih = m.Env.PyErr_WarnEx(m, aX, bJ, bK)
	a = m.M
	if ih < aX {
		n = aX
		o = bK
		goto e
	}
aj:
	bL = 0
	ii = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[64]))) = bM
	if bM == 0 {
		n = bL
		o = 1
		goto e
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+104795, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[65]))) = bP
	if bP == 0 {
		n = bN
		o = 1
		goto e
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+104795, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[66]))) = bS
	if bS == 0 {
		n = bQ
		o = 1
		goto e
	}
	aY = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aY, int32(8683))
	a = m.M
	if s == aY {
		n = aY
		o = 1
		goto e
	}
	ap = s + 16
	bT = 0
	bU = bT
	aZ = bT
ak:
	ij = m.G1
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+328848+aZ))))
	ab = bU
	aB = ik | 65280
	I = aZ + 1
al:
	if aB&1 == 0 {
		goto am
	}
	il = m.G1
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il+328848+I))))
	*(*uint8)(unsafe.Add(a, uint32(ap+ab))) = uint8(im)
	bV = 1
	aD = ab + bV
	aE = I + bV
an:
	if 8683 <= uint32(aD) {
		goto ao
	}
	if aB&512 == 0 {
		bU = aD
		aZ = aE
		goto ak
	}
	ab = aD
	aB = int32(uint32(aB) >> 1)
	I = aE
	goto al
ao:
	if aE != 3269 {
		goto ap
	}
	a4 = 0
	aF = a4
	a5 = a4
	a6 = a4
aq:
	iq = m.G1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+327568+aF))))
	bZ = ir & 127
	b0 = 0
	aG = m.Env.PyUnicode_DecodeUTF8(m, ap+a5, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aG
	if aG == b0 {
		aH = aG
		goto r
	}
	if uint32(a6) < 258 {
		aH = aG
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, k+64)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(k)+64))
	aH = is
r:
	if aH != 0 {
		goto ar
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto s
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	n = 0
	o = 1
	goto e
am:
	bW = I + 2
	in = m.G1
	bX = in + 328848 + I
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a0 = bY & 255
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto as
	}
	a1 = bW
	aC = aq
	a2 = a0
t:
	a3 = aC + 3
	if a3 == 0 {
		goto at
	}
	base.MemoryCopy(m, ap+ab, ap+(ab-(a2+aC))+-3, a3)
at:
	aD = a3 + ab
	aE = a1
	goto an
as:
	if !(base.I32_extend8_s(aq) < 0) {
		a1 = bW
		aC = aq & 31
		a2 = aq<<2&384 + a0
		goto t
	}
	io = m.G1
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+328848+I+2))))
	a1 = I + 3
	aC = ip
	a2 = aq<<7&16256 + a0
	goto t
u:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = hZ
	o = h0
	goto e
ap:
	uY = m.G1
	uZ = m.G6
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	m.Env.PyErr_SetString(m, u0, uY+56996)
	a = m.M
	bv = 1
	bw = 0
	hX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hX {
		n = bw
		o = bv
		goto e
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hY
	if hY != 0 {
		n = bw
		o = bv
		goto e
	}
	hZ = bw
	h0 = bv
	goto u
au:
	iu = m.G1
	b5 = ap + b3
	b6 = m.Env.PyBytes_FromStringAndSize(m, b5, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[67]))) = b6
	if b6 == 0 {
		goto v
	}
	iv = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b5+33, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[68]))) = b7
	if b7 == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	a7 = 108
av:
	ca = 1
	cb = 0
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw+826596+a7)))
	iy = m.Env.PyObject_Hash(m, ix)
	a = m.M
	if iy == -1 {
		n = cb
		o = ca
		goto e
	}
	cc = a7 + 4
	if cc != 1396 {
		a7 = cc
		goto av
	}
	iz = m.G1
	cd = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[69]))) = cd
	if cd == 0 {
		n = cb
		o = ca
		goto e
	}
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA != 0 {
		goto g
	}
	iB = m.G8
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iB
	ce = 1
	ar = m.Env.PyTuple_Pack(m, ce, k+16)
	a = m.M
	if ar == 0 {
		goto aw
	}
	cf = m.G1
	cg = Fn4417(m, 0, cf+704512, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[70]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		cj = cg
		goto ax
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[70])))
	cj = iD
ax:
	if cj != 0 {
		goto x
	}
aw:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto x
	}
	n = ce
	o = 1
	goto e
ar:
	it = m.G1
	*(*int32)(unsafe.Add(a, uint32(it+826596+aF+108))) = aH
	b3 = a5 + bZ
	b4 = a6 + 1
	if b4 != 320 {
		aF = aF + 4
		a5 = b3
		a6 = b4
		goto aq
	}
	goto au
v:
	bt = 1
	bu = 0
	hV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hV {
		n = bu
		o = bt
		goto e
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hW
	if hW == 0 {
		hZ = bu
		h0 = bt
		goto u
	}
	n = bu
	o = bt
	goto e
g:
	hU = 1
	n = hU
	o = hU
	goto e
x:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF != 0 {
		goto g
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[71])))
	if iH == 0 {
		goto az
	}
	a8 = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[60])))
	iJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[72])))
	iK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[73])))
	iL = m.Env.PyObject_SetAttr(m, iI, iJ, iK)
	a = m.M
	if iL < 0 {
		goto g
	}
az:
	a9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a9 == 0 {
		goto g
	}
	iM = m.G1
	iN = m.Env.PyDict_GetItemString(m, a9, iM+38434)
	a = m.M
	if iN != 0 {
		goto aA
	}
	ck = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[60])))
	iP = m.Env.PyDict_SetItemString(m, a9, ck+38434, iO)
	a = m.M
	if iP < 0 {
		goto g
	}
aA:
	B = m.G1
	ba = m.G10
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77]))) = B + 827960
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78]))) = B + 827912
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79]))) = B + 827880
	iQ = Fn4418(m)
	a = m.M
	if iQ < 0 {
		goto g
	}
	iR = Fn4419(m)
	a = m.M
	if iR < 0 {
		goto g
	}
	iS = m.G1
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[80]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto aB
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = cm + 1
aB:
	iU = Fn4420(m)
	a = m.M
	if iU < 0 {
		goto g
	}
	iV = Fn4421(m)
	a = m.M
	if iV < 0 {
		goto g
	}
	ac = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[81])))
	ad = Fn4422(m, iX, ac, ac, ac, ac)
	a = m.M
	if ad == ac {
		goto g
	}
	cn = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[61])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[81])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, ad)
	a = m.M
	if 0 <= i0 {
		goto aC
	}
	u = ad
	v = 1
	w = 0
	x = ac
h:
	hJ = 0
	R = u
	S = v
	T = w
	U = x
	V = hJ
	W = hJ
j:
	hK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hK {
		av = S
		aw = T
		ax = U
		ay = V
		az = W
		goto l
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hL
	if hL != 0 {
		av = S
		aw = T
		ax = U
		ay = V
		az = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	av = S
	aw = T
	ax = U
	ay = V
	az = W
l:
	if ax == 0 {
		X = av
		Y = aw
		Z = ay
		aa = az
		goto m
	}
	aM = av
	aN = aw
	aO = ax
	aP = ay
	aQ = az
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hM {
		X = aM
		Y = aN
		Z = aP
		aa = aQ
		goto m
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hN
	if hN != 0 {
		X = aM
		Y = aN
		Z = aP
		aa = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	X = aM
	Y = aN
	Z = aP
	aa = aQ
m:
	if Z == 0 {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hO {
		goto n
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hP
	if hP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hQ {
		goto o
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hR
	if hR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	aR = 1
	if Y == 0 {
		n = aR
		o = X
		goto e
	}
	hS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hS {
		n = aR
		o = X
		goto e
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hT
	if hT != 0 {
		n = aR
		o = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	n = aR
	o = X
	goto e
aC:
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	cq = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = i1
	bb = 0
	cr = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[83])))
	J = Fn4422(m, i2, k+64, cr, bb, bb)
	a = m.M
	if J == 0 {
		n = cr
		o = 2
		goto e
	}
	cs = 2
	i3 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[82])))
	ae = Fn4423(m, J, ct)
	a = m.M
	if ae == 0 {
		e = J
		f = cs
		g = bb
		goto b
	}
	cu = 0
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[61])))
	i6 = m.Env.PyDict_SetItem(m, i5, ct, ae)
	a = m.M
	if cu <= i6 {
		goto aE
	}
	u = J
	v = cs
	w = cu
	x = ae
	goto h
b:
	u = e
	v = f
	w = 0
	x = g
	goto h
aE:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	cz = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = i7
	bc = 0
	cA = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[85])))
	K = Fn4422(m, i8, k+64, cA, bc, bc)
	a = m.M
	if K == 0 {
		n = cA
		o = 3
		goto e
	}
	cB = 3
	i9 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[84])))
	af = Fn4423(m, K, cC)
	a = m.M
	if af == 0 {
		e = K
		f = cB
		g = bc
		goto b
	}
	cD = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[61])))
	jc = m.Env.PyDict_SetItem(m, jb, cC, af)
	a = m.M
	if !(cD <= jc) {
		u = K
		v = cB
		w = cD
		x = af
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	cI = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = jd
	bd = 0
	cJ = 1
	je = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[87])))
	L = Fn4422(m, je, k+64, cJ, bd, bd)
	a = m.M
	if L == 0 {
		n = cJ
		o = 5
		goto e
	}
	cK = 5
	jf = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[86])))
	ag = Fn4423(m, L, cL)
	a = m.M
	if ag == 0 {
		e = L
		f = cK
		g = bd
		goto b
	}
	cM = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[61])))
	ji = m.Env.PyDict_SetItem(m, jh, cL, ag)
	a = m.M
	if !(cM <= ji) {
		u = L
		v = cK
		w = cM
		x = ag
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	be = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = jj
	as = 1
	jk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	jl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	N = Fn4422(m, jk, k+64, as, jl, as)
	a = m.M
	if N == 0 {
		n = as
		o = 7
		goto e
	}
	cR = 7
	jm = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[88])))
	ah = Fn4423(m, N, cS)
	a = m.M
	if ah == 0 {
		cT = 0
		u = N
		v = cR
		w = cT
		x = cT
		goto h
	}
	cU = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[61])))
	jp = m.Env.PyDict_SetItem(m, jo, cS, ah)
	a = m.M
	if jp < cU {
		u = N
		v = cR
		w = cU
		x = ah
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto F
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cX {
		goto G
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cY
	if cY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = as
		o = 10
		goto e
	}
	cZ = 0
	O = 10
	c0 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[91])))
	jr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	js = m.Env.PyDict_SetItem(m, r, jq, jr)
	a = m.M
	if js < cZ {
		e = r
		f = O
		g = cZ
		goto b
	}
	c1 = 0
	c2 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[93])))
	ju = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[94])))
	jv = m.Env.PyDict_SetItem(m, r, jt, ju)
	a = m.M
	if jv < c1 {
		e = r
		f = O
		g = c1
		goto b
	}
	c3 = 0
	c4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[95])))
	jx = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[96])))
	jy = m.Env.PyDict_SetItem(m, r, jw, jx)
	a = m.M
	if jy < c3 {
		e = r
		f = O
		g = c3
		goto b
	}
	c5 = 0
	c6 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[97])))
	jA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[98])))
	jB = m.Env.PyDict_SetItem(m, r, jz, jA)
	a = m.M
	if jB < c5 {
		e = r
		f = O
		g = c5
		goto b
	}
	c7 = 0
	c8 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[99])))
	jD = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[100])))
	jE = m.Env.PyDict_SetItem(m, r, jC, jD)
	a = m.M
	if jE < c7 {
		e = r
		f = O
		g = c7
		goto b
	}
	c9 = 0
	da = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[101])))
	jG = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[100])))
	jH = m.Env.PyDict_SetItem(m, r, jF, jG)
	a = m.M
	if jH < c9 {
		e = r
		f = O
		g = c9
		goto b
	}
	db = 0
	dc = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[102])))
	jJ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[103])))
	jK = m.Env.PyDict_SetItem(m, r, jI, jJ)
	a = m.M
	if jK < db {
		e = r
		f = O
		g = db
		goto b
	}
	dd = 0
	de = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[61])))
	jM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[104])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, r)
	a = m.M
	if !(dd <= jN) {
		u = r
		v = 9
		w = 0
		x = dd
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	p = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if p == 0 {
		n = as
		o = 20
		goto e
	}
	dh = 0
	t = 20
	di = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[105])))
	jP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[106])))
	jQ = m.Env.PyDict_SetItem(m, p, jO, jP)
	a = m.M
	if jQ < dh {
		e = p
		f = t
		g = dh
		goto b
	}
	dj = 0
	dk = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[107])))
	jS = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[108])))
	jT = m.Env.PyDict_SetItem(m, p, jR, jS)
	a = m.M
	if jT < dj {
		e = p
		f = t
		g = dj
		goto b
	}
	dl = 0
	dm = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[109])))
	jV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[110])))
	jW = m.Env.PyDict_SetItem(m, p, jU, jV)
	a = m.M
	if jW < dl {
		e = p
		f = t
		g = dl
		goto b
	}
	dn = 0
	do = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[111])))
	jY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[112])))
	jZ = m.Env.PyDict_SetItem(m, p, jX, jY)
	a = m.M
	if jZ < dn {
		e = p
		f = t
		g = dn
		goto b
	}
	dp = 0
	dq = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[113])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[114])))
	j2 = m.Env.PyDict_SetItem(m, p, j0, j1)
	a = m.M
	if j2 < dp {
		e = p
		f = t
		g = dp
		goto b
	}
	dr = 0
	ds = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[115])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[116])))
	j5 = m.Env.PyDict_SetItem(m, p, j3, j4)
	a = m.M
	if j5 < dr {
		e = p
		f = t
		g = dr
		goto b
	}
	dt = 0
	du = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[117])))
	j7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[118])))
	j8 = m.Env.PyDict_SetItem(m, p, j6, j7)
	a = m.M
	if j8 < dt {
		e = p
		f = t
		g = dt
		goto b
	}
	dv = 0
	dw = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[119])))
	ka = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	kb = m.Env.PyDict_SetItem(m, p, j9, ka)
	a = m.M
	if kb < dv {
		e = p
		f = t
		g = dv
		goto b
	}
	dx = 0
	dy = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[120])))
	kd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[121])))
	ke = m.Env.PyDict_SetItem(m, p, kc, kd)
	a = m.M
	if ke < dx {
		e = p
		f = t
		g = dx
		goto b
	}
	dz = 0
	dA = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[122])))
	kg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[123])))
	kh = m.Env.PyDict_SetItem(m, p, kf, kg)
	a = m.M
	if kh < dz {
		e = p
		f = t
		g = dz
		goto b
	}
	dB = 0
	dC = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[124])))
	kj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[125])))
	kk = m.Env.PyDict_SetItem(m, p, ki, kj)
	a = m.M
	if kk < dB {
		e = p
		f = t
		g = dB
		goto b
	}
	dD = 0
	dE = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[126])))
	km = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[127])))
	kn = m.Env.PyDict_SetItem(m, p, kl, km)
	a = m.M
	if kn < dD {
		e = p
		f = t
		g = dD
		goto b
	}
	dF = 0
	dG = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[61])))
	kp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[128])))
	kq = m.Env.PyDict_SetItem(m, ko, kp, p)
	a = m.M
	if !(dF <= kq) {
		u = p
		v = 19
		w = 0
		x = dF
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		goto I
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	aI = 0
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aF
	}
	bf = 0
	ak = 34
	al = aI
	am = bf
	an = bf
	ao = bf
k:
	hG = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[80])))
	uX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[80]))) = uX
	hH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hH {
		goto J
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hI
	if hI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
J:
	if C == 0 {
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		goto l
	}
	R = C
	S = ak
	T = al
	U = am
	V = an
	W = ao
	goto j
aF:
	kr = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[129])))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ + 1
aG:
	bg = 16
aH:
	E = *(*int32)(unsafe.Add(a, uint32(z+bg)))
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dK + 1
aI:
	dL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ks = m.G25
	if dL == ks {
		goto K
	}
	kt = m.G5
	if E == kt {
		goto K
	}
	dM = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = dM + 21491
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ku
	kv = m.G13
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, dM+21069, k)
	a = m.M
	bq = 36
	br = E
L:
	ak = bq
	al = aI
	am = z
	an = br
	ao = 0
	goto k
aJ:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto M
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	d3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[80])))
	k4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[80]))) = k4
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d4 {
		goto N
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5
	if d5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	d6 = 0
	d7 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[61])))
	k6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[130])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, C)
	a = m.M
	if d6 <= k7 {
		goto aK
	}
	u = C
	v = 34
	w = 0
	x = d6
	goto h
K:
	dN = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[80]))) = E
	dO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dO {
		A = E
		goto O
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dP
	if dP != 0 {
		A = E
		goto O
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[80])))
	A = kz
O:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kA = m.G25
	if bi != kA {
		goto aL
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dQ {
		P = A
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dQ + 1
	P = A
P:
	aK = 35
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[131])))
	F = m.Env.PyUnicode_Concat(m, kN, P)
	a = m.M
	if F == 0 {
		bq = aK
		br = P
		goto L
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	kO = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[80])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kP = m.G25
	if bj != kP {
		goto aM
	}
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dT {
		Q = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dT + 1
	Q = G
R:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[132])))
	ai = m.Env.PyUnicode_Concat(m, k2, Q)
	a = m.M
	if ai == 0 {
		ak = aK
		al = aI
		am = z
		an = Q
		ao = F
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	k3 = m.Env.PyDict_SetItem(m, C, F, ai)
	a = m.M
	if k3 == 0 {
		goto aN
	}
	ak = aK
	al = ai
	am = z
	an = 0
	ao = F
	goto k
aL:
	kB = m.G24
	if bi != kB {
		goto aO
	}
	kC = m.G24
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+44))
	kE = m.T0[kD].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	aJ = kE
T:
	if aJ != 0 {
		P = aJ
		goto P
	}
	bq = 35
	br = 0
	goto L
aO:
	kF = m.G23
	if bi == kF {
		kG = m.G23
		kH = *(*int32)(unsafe.Add(a, uint32(kG)+44))
		kI = m.T0[kH].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		aJ = kI
		goto T
	}
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[66])))
	kL = m.Env.PyObject_Format(m, A, kK)
	a = m.M
	aJ = kL
	goto T
aM:
	kQ = m.G24
	if bj != kQ {
		goto aP
	}
	kR = m.G24
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+44))
	kT = m.T0[kS].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	aL = kT
U:
	if aL != 0 {
		Q = aL
		goto R
	}
	ak = aK
	al = aI
	am = z
	an = 0
	ao = F
	goto k
aP:
	kU = m.G23
	if bj == kU {
		kV = m.G23
		kW = *(*int32)(unsafe.Add(a, uint32(kV)+44))
		kX = m.T0[kW].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		aL = kX
		goto U
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[66])))
	k0 = m.Env.PyObject_Format(m, G, kZ)
	a = m.M
	aL = k0
	goto U
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto V
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto W
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
W:
	d0 = bg + 4
	if d0 != 60 {
		bg = d0
		goto aH
	}
	goto aJ
aK:
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto X
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	ea = 1
	eb = 0
	b = m.Env.PySet_New(m, eb)
	a = m.M
	if b == 0 {
		n = ea
		o = 53
		goto e
	}
	c = 53
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[133])))
	la = m.Env.PySet_Add(m, b, k9)
	a = m.M
	if la < 0 {
		e = b
		f = c
		g = eb
		goto b
	}
	ec = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[134])))
	ld = m.Env.PySet_Add(m, b, lc)
	a = m.M
	if ld < ec {
		e = b
		f = c
		g = ec
		goto b
	}
	ed = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[135])))
	lg = m.Env.PySet_Add(m, b, lf)
	a = m.M
	if lg < ed {
		e = b
		f = c
		g = ed
		goto b
	}
	ee = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[136])))
	lj = m.Env.PySet_Add(m, b, li)
	a = m.M
	if lj < ee {
		e = b
		f = c
		g = ee
		goto b
	}
	ef = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[137])))
	lm = m.Env.PySet_Add(m, b, ll)
	a = m.M
	if lm < ef {
		e = b
		f = c
		g = ef
		goto b
	}
	eg = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[138])))
	lp = m.Env.PySet_Add(m, b, lo)
	a = m.M
	if lp < eg {
		e = b
		f = c
		g = eg
		goto b
	}
	eh = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[139])))
	ls = m.Env.PySet_Add(m, b, lr)
	a = m.M
	if ls < eh {
		e = b
		f = c
		g = eh
		goto b
	}
	ei = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[140])))
	lv = m.Env.PySet_Add(m, b, lu)
	a = m.M
	if lv < ei {
		e = b
		f = c
		g = ei
		goto b
	}
	ej = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[141])))
	ly = m.Env.PySet_Add(m, b, lx)
	a = m.M
	if ly < ej {
		e = b
		f = c
		g = ej
		goto b
	}
	ek = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[142])))
	lB = m.Env.PySet_Add(m, b, lA)
	a = m.M
	if lB < ek {
		e = b
		f = c
		g = ek
		goto b
	}
	el = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[143])))
	lE = m.Env.PySet_Add(m, b, lD)
	a = m.M
	if lE < el {
		e = b
		f = c
		g = el
		goto b
	}
	em = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[144])))
	lH = m.Env.PySet_Add(m, b, lG)
	a = m.M
	if lH < em {
		e = b
		f = c
		g = em
		goto b
	}
	en = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[145])))
	lK = m.Env.PySet_Add(m, b, lJ)
	a = m.M
	if lK < en {
		e = b
		f = c
		g = en
		goto b
	}
	eo = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[146])))
	lN = m.Env.PySet_Add(m, b, lM)
	a = m.M
	if lN < eo {
		e = b
		f = c
		g = eo
		goto b
	}
	ep = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[147])))
	lQ = m.Env.PySet_Add(m, b, lP)
	a = m.M
	if lQ < ep {
		e = b
		f = c
		g = ep
		goto b
	}
	eq = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[148])))
	lT = m.Env.PySet_Add(m, b, lS)
	a = m.M
	if lT < eq {
		e = b
		f = c
		g = eq
		goto b
	}
	er = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[149])))
	lW = m.Env.PySet_Add(m, b, lV)
	a = m.M
	if lW < er {
		e = b
		f = c
		g = er
		goto b
	}
	es = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[150])))
	lZ = m.Env.PySet_Add(m, b, lY)
	a = m.M
	if lZ < es {
		e = b
		f = c
		g = es
		goto b
	}
	et = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[151])))
	l3 = m.Env.PySet_Add(m, b, l2)
	a = m.M
	if l3 < et {
		e = b
		f = c
		g = et
		goto b
	}
	eu = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[152])))
	l6 = m.Env.PySet_Add(m, b, l5)
	a = m.M
	if l6 < eu {
		e = b
		f = c
		g = eu
		goto b
	}
	ev = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[153])))
	l9 = m.Env.PySet_Add(m, b, l8)
	a = m.M
	if l9 < ev {
		e = b
		f = c
		g = ev
		goto b
	}
	ew = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[154])))
	mc = m.Env.PySet_Add(m, b, mb)
	a = m.M
	if mc < ew {
		e = b
		f = c
		g = ew
		goto b
	}
	ex = 0
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[155])))
	mf = m.Env.PySet_Add(m, b, me)
	a = m.M
	if mf < ex {
		e = b
		f = c
		g = ex
		goto b
	}
	ey = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[156])))
	mi = m.Env.PySet_Add(m, b, mh)
	a = m.M
	if mi < ey {
		e = b
		f = c
		g = ey
		goto b
	}
	ez = 0
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[157])))
	ml = m.Env.PySet_Add(m, b, mk)
	a = m.M
	if ml < ez {
		e = b
		f = c
		g = ez
		goto b
	}
	eA = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[158])))
	mo = m.Env.PySet_Add(m, b, mn)
	a = m.M
	if mo < eA {
		e = b
		f = c
		g = eA
		goto b
	}
	eB = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[159])))
	mr = m.Env.PySet_Add(m, b, mq)
	a = m.M
	if mr < eB {
		e = b
		f = c
		g = eB
		goto b
	}
	eC = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[160])))
	mu = m.Env.PySet_Add(m, b, mt)
	a = m.M
	if mu < eC {
		e = b
		f = c
		g = eC
		goto b
	}
	eD = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[161])))
	mx = m.Env.PySet_Add(m, b, mw)
	a = m.M
	if mx < eD {
		e = b
		f = c
		g = eD
		goto b
	}
	eE = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[162])))
	mA = m.Env.PySet_Add(m, b, mz)
	a = m.M
	if mA < eE {
		e = b
		f = c
		g = eE
		goto b
	}
	eF = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[163])))
	mD = m.Env.PySet_Add(m, b, mC)
	a = m.M
	if mD < eF {
		e = b
		f = c
		g = eF
		goto b
	}
	eG = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[164])))
	mG = m.Env.PySet_Add(m, b, mF)
	a = m.M
	if mG < eG {
		e = b
		f = c
		g = eG
		goto b
	}
	eH = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[165])))
	mJ = m.Env.PySet_Add(m, b, mI)
	a = m.M
	if mJ < eH {
		e = b
		f = c
		g = eH
		goto b
	}
	eI = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[166])))
	mM = m.Env.PySet_Add(m, b, mL)
	a = m.M
	if mM < eI {
		d = eI
		goto a
	}
	eJ = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[167])))
	mP = m.Env.PySet_Add(m, b, mO)
	a = m.M
	if mP < eJ {
		d = eJ
		goto a
	}
	eK = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[168])))
	mS = m.Env.PySet_Add(m, b, mR)
	a = m.M
	if mS < eK {
		d = eK
		goto a
	}
	eL = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[169])))
	mV = m.Env.PySet_Add(m, b, mU)
	a = m.M
	if mV < eL {
		d = eL
		goto a
	}
	eM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[170])))
	mY = m.Env.PySet_Add(m, b, mX)
	a = m.M
	if mY < eM {
		d = eM
		goto a
	}
	eN = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[171])))
	m1 = m.Env.PySet_Add(m, b, m0)
	a = m.M
	if m1 < eN {
		d = eN
		goto a
	}
	eO = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[172])))
	m4 = m.Env.PySet_Add(m, b, m3)
	a = m.M
	if m4 < eO {
		d = eO
		goto a
	}
	eP = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[173])))
	m7 = m.Env.PySet_Add(m, b, m6)
	a = m.M
	if m7 < eP {
		d = eP
		goto a
	}
	eQ = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[174])))
	na = m.Env.PySet_Add(m, b, m9)
	a = m.M
	if na < eQ {
		d = eQ
		goto a
	}
	eR = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[175])))
	nd = m.Env.PySet_Add(m, b, nc)
	a = m.M
	if nd < eR {
		d = eR
		goto a
	}
	eS = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[176])))
	ng = m.Env.PySet_Add(m, b, nf)
	a = m.M
	if ng < eS {
		d = eS
		goto a
	}
	eT = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[177])))
	nj = m.Env.PySet_Add(m, b, ni)
	a = m.M
	if nj < eT {
		d = eT
		goto a
	}
	eU = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[178])))
	nm = m.Env.PySet_Add(m, b, nl)
	a = m.M
	if nm < eU {
		d = eU
		goto a
	}
	eV = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[179])))
	np = m.Env.PySet_Add(m, b, no)
	a = m.M
	if np < eV {
		d = eV
		goto a
	}
	eW = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[180])))
	ns = m.Env.PySet_Add(m, b, nr)
	a = m.M
	if ns < eW {
		d = eW
		goto a
	}
	eX = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[181])))
	nv = m.Env.PySet_Add(m, b, nu)
	a = m.M
	if nv < eX {
		d = eX
		goto a
	}
	eY = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[182])))
	ny = m.Env.PySet_Add(m, b, nx)
	a = m.M
	if ny < eY {
		d = eY
		goto a
	}
	eZ = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[183])))
	nB = m.Env.PySet_Add(m, b, nA)
	a = m.M
	if nB < eZ {
		d = eZ
		goto a
	}
	e0 = 0
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[184])))
	nE = m.Env.PySet_Add(m, b, nD)
	a = m.M
	if nE < e0 {
		d = e0
		goto a
	}
	e1 = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[185])))
	nH = m.Env.PySet_Add(m, b, nG)
	a = m.M
	if nH < e1 {
		d = e1
		goto a
	}
	e2 = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[186])))
	nK = m.Env.PySet_Add(m, b, nJ)
	a = m.M
	if nK < e2 {
		d = e2
		goto a
	}
	e3 = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[187])))
	nN = m.Env.PySet_Add(m, b, nM)
	a = m.M
	if nN < e3 {
		d = e3
		goto a
	}
	e4 = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[188])))
	nQ = m.Env.PySet_Add(m, b, nP)
	a = m.M
	if nQ < e4 {
		d = e4
		goto a
	}
	e5 = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[189])))
	nT = m.Env.PySet_Add(m, b, nS)
	a = m.M
	if nT < e5 {
		d = e5
		goto a
	}
	e6 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[190])))
	nW = m.Env.PySet_Add(m, b, nV)
	a = m.M
	if nW < e6 {
		d = e6
		goto a
	}
	e7 = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[191])))
	nZ = m.Env.PySet_Add(m, b, nY)
	a = m.M
	if nZ < e7 {
		d = e7
		goto a
	}
	e8 = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[192])))
	n2 = m.Env.PySet_Add(m, b, n1)
	a = m.M
	if n2 < e8 {
		d = e8
		goto a
	}
	e9 = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[193])))
	n5 = m.Env.PySet_Add(m, b, n4)
	a = m.M
	if n5 < e9 {
		d = e9
		goto a
	}
	fa = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[194])))
	n8 = m.Env.PySet_Add(m, b, n7)
	a = m.M
	if n8 < fa {
		d = fa
		goto a
	}
	fb = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[195])))
	ob = m.Env.PySet_Add(m, b, oa)
	a = m.M
	if ob < fb {
		d = fb
		goto a
	}
	fc = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[196])))
	oe = m.Env.PySet_Add(m, b, od)
	a = m.M
	if oe < fc {
		d = fc
		goto a
	}
	fd = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[197])))
	oh = m.Env.PySet_Add(m, b, og)
	a = m.M
	if oh < fd {
		d = fd
		goto a
	}
	fe = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[198])))
	ok = m.Env.PySet_Add(m, b, oj)
	a = m.M
	if ok < fe {
		d = fe
		goto a
	}
	ff = 0
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[199])))
	on = m.Env.PySet_Add(m, b, om)
	a = m.M
	if on < ff {
		d = ff
		goto a
	}
	fg = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[200])))
	oq = m.Env.PySet_Add(m, b, op)
	a = m.M
	if oq < fg {
		d = fg
		goto a
	}
	fh = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[201])))
	ot = m.Env.PySet_Add(m, b, os)
	a = m.M
	if ot < fh {
		d = fh
		goto a
	}
	fi = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[202])))
	ow = m.Env.PySet_Add(m, b, ov)
	a = m.M
	if ow < fi {
		d = fi
		goto a
	}
	fj = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[203])))
	oz = m.Env.PySet_Add(m, b, oy)
	a = m.M
	if oz < fj {
		d = fj
		goto a
	}
	fk = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[204])))
	oC = m.Env.PySet_Add(m, b, oB)
	a = m.M
	if oC < fk {
		d = fk
		goto a
	}
	fl = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[205])))
	oF = m.Env.PySet_Add(m, b, oE)
	a = m.M
	if oF < fl {
		d = fl
		goto a
	}
	fm = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[206])))
	oI = m.Env.PySet_Add(m, b, oH)
	a = m.M
	if oI < fm {
		d = fm
		goto a
	}
	fn = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[207])))
	oL = m.Env.PySet_Add(m, b, oK)
	a = m.M
	if oL < fn {
		d = fn
		goto a
	}
	fo = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[208])))
	oO = m.Env.PySet_Add(m, b, oN)
	a = m.M
	if oO < fo {
		d = fo
		goto a
	}
	fp = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[209])))
	oR = m.Env.PySet_Add(m, b, oQ)
	a = m.M
	if oR < fp {
		d = fp
		goto a
	}
	fq = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[210])))
	oU = m.Env.PySet_Add(m, b, oT)
	a = m.M
	if oU < fq {
		d = fq
		goto a
	}
	fr = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[211])))
	oX = m.Env.PySet_Add(m, b, oW)
	a = m.M
	if oX < fr {
		d = fr
		goto a
	}
	fs = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[212])))
	o0 = m.Env.PySet_Add(m, b, oZ)
	a = m.M
	if o0 < fs {
		d = fs
		goto a
	}
	ft = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[213])))
	o3 = m.Env.PySet_Add(m, b, o2)
	a = m.M
	if o3 < ft {
		d = ft
		goto a
	}
	fu = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[214])))
	o6 = m.Env.PySet_Add(m, b, o5)
	a = m.M
	if o6 < fu {
		d = fu
		goto a
	}
	fv = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[215])))
	o9 = m.Env.PySet_Add(m, b, o8)
	a = m.M
	if o9 < fv {
		d = fv
		goto a
	}
	fw = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[216])))
	pc = m.Env.PySet_Add(m, b, pb)
	a = m.M
	if pc < fw {
		d = fw
		goto a
	}
	fx = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[217])))
	pf = m.Env.PySet_Add(m, b, pe)
	a = m.M
	if pf < fx {
		d = fx
		goto a
	}
	fy = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[218])))
	pi = m.Env.PySet_Add(m, b, ph)
	a = m.M
	if pi < fy {
		d = fy
		goto a
	}
	fz = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[219])))
	pl = m.Env.PySet_Add(m, b, pk)
	a = m.M
	if pl < fz {
		d = fz
		goto a
	}
	fA = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[220])))
	po = m.Env.PySet_Add(m, b, pn)
	a = m.M
	if po < fA {
		d = fA
		goto a
	}
	fB = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[221])))
	pr = m.Env.PySet_Add(m, b, pq)
	a = m.M
	if pr < fB {
		d = fB
		goto a
	}
	fC = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[222])))
	pu = m.Env.PySet_Add(m, b, pt)
	a = m.M
	if pu < fC {
		q = fC
		goto f
	}
	fD = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[223])))
	px = m.Env.PySet_Add(m, b, pw)
	a = m.M
	if px < fD {
		q = fD
		goto f
	}
	fE = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[224])))
	pA = m.Env.PySet_Add(m, b, pz)
	a = m.M
	if pA < fE {
		q = fE
		goto f
	}
	fF = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[225])))
	pD = m.Env.PySet_Add(m, b, pC)
	a = m.M
	if pD < fF {
		q = fF
		goto f
	}
	fG = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[226])))
	pG = m.Env.PySet_Add(m, b, pF)
	a = m.M
	if pG < fG {
		q = fG
		goto f
	}
	fH = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[227])))
	pJ = m.Env.PySet_Add(m, b, pI)
	a = m.M
	if pJ < fH {
		q = fH
		goto f
	}
	fI = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[228])))
	pM = m.Env.PySet_Add(m, b, pL)
	a = m.M
	if pM < fI {
		q = fI
		goto f
	}
	fJ = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[229])))
	pP = m.Env.PySet_Add(m, b, pO)
	a = m.M
	if pP < fJ {
		q = fJ
		goto f
	}
	fK = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[230])))
	pS = m.Env.PySet_Add(m, b, pR)
	a = m.M
	if pS < fK {
		q = fK
		goto f
	}
	fL = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[231])))
	pV = m.Env.PySet_Add(m, b, pU)
	a = m.M
	if pV < fL {
		q = fL
		goto f
	}
	fM = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[232])))
	pY = m.Env.PySet_Add(m, b, pX)
	a = m.M
	if pY < fM {
		q = fM
		goto f
	}
	fN = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[233])))
	p1 = m.Env.PySet_Add(m, b, p0)
	a = m.M
	if p1 < fN {
		q = fN
		goto f
	}
	fO = 0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[234])))
	p4 = m.Env.PySet_Add(m, b, p3)
	a = m.M
	if p4 < fO {
		q = fO
		goto f
	}
	fP = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[235])))
	p7 = m.Env.PySet_Add(m, b, p6)
	a = m.M
	if p7 < fP {
		q = fP
		goto f
	}
	fQ = 0
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[236])))
	qa = m.Env.PySet_Add(m, b, p9)
	a = m.M
	if qa < fQ {
		q = fQ
		goto f
	}
	fR = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[237])))
	qd = m.Env.PySet_Add(m, b, qc)
	a = m.M
	if qd < fR {
		q = fR
		goto f
	}
	fS = 0
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[238])))
	qg = m.Env.PySet_Add(m, b, qf)
	a = m.M
	if qg < fS {
		q = fS
		goto f
	}
	fT = 0
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[239])))
	qj = m.Env.PySet_Add(m, b, qi)
	a = m.M
	if qj < fT {
		q = fT
		goto f
	}
	fU = 0
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[240])))
	qm = m.Env.PySet_Add(m, b, ql)
	a = m.M
	if qm < fU {
		q = fU
		goto f
	}
	fV = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[241])))
	qp = m.Env.PySet_Add(m, b, qo)
	a = m.M
	if qp < fV {
		q = fV
		goto f
	}
	fW = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[242])))
	qs = m.Env.PySet_Add(m, b, qr)
	a = m.M
	if qs < fW {
		q = fW
		goto f
	}
	fX = 0
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[243])))
	qv = m.Env.PySet_Add(m, b, qu)
	a = m.M
	if qv < fX {
		q = fX
		goto f
	}
	fY = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[244])))
	qy = m.Env.PySet_Add(m, b, qx)
	a = m.M
	if qy < fY {
		q = fY
		goto f
	}
	fZ = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[245])))
	qB = m.Env.PySet_Add(m, b, qA)
	a = m.M
	if qB < fZ {
		q = fZ
		goto f
	}
	f0 = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[246])))
	qE = m.Env.PySet_Add(m, b, qD)
	a = m.M
	if qE < f0 {
		q = f0
		goto f
	}
	f1 = 0
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[247])))
	qH = m.Env.PySet_Add(m, b, qG)
	a = m.M
	if qH < f1 {
		q = f1
		goto f
	}
	f2 = 0
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[248])))
	qK = m.Env.PySet_Add(m, b, qJ)
	a = m.M
	if qK < f2 {
		q = f2
		goto f
	}
	f3 = 0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[249])))
	qN = m.Env.PySet_Add(m, b, qM)
	a = m.M
	if qN < f3 {
		q = f3
		goto f
	}
	f4 = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[250])))
	qQ = m.Env.PySet_Add(m, b, qP)
	a = m.M
	if qQ < f4 {
		l = f4
		goto d
	}
	f5 = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[251])))
	qT = m.Env.PySet_Add(m, b, qS)
	a = m.M
	if qT < f5 {
		l = f5
		goto d
	}
	f6 = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[252])))
	qW = m.Env.PySet_Add(m, b, qV)
	a = m.M
	if qW < f6 {
		l = f6
		goto d
	}
	f7 = 0
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[253])))
	qZ = m.Env.PySet_Add(m, b, qY)
	a = m.M
	if qZ < f7 {
		l = f7
		goto d
	}
	f8 = 0
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[254])))
	q2 = m.Env.PySet_Add(m, b, q1)
	a = m.M
	if q2 < f8 {
		l = f8
		goto d
	}
	f9 = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[255])))
	q5 = m.Env.PySet_Add(m, b, q4)
	a = m.M
	if q5 < f9 {
		l = f9
		goto d
	}
	ga = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[256])))
	q8 = m.Env.PySet_Add(m, b, q7)
	a = m.M
	if q8 < ga {
		l = ga
		goto d
	}
	gb = 0
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[257])))
	rb = m.Env.PySet_Add(m, b, ra)
	a = m.M
	if rb < gb {
		l = gb
		goto d
	}
	gc = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[258])))
	re = m.Env.PySet_Add(m, b, rd)
	a = m.M
	if re < gc {
		l = gc
		goto d
	}
	gd = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[259])))
	rh = m.Env.PySet_Add(m, b, rg)
	a = m.M
	if rh < gd {
		l = gd
		goto d
	}
	ge = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[260])))
	rk = m.Env.PySet_Add(m, b, rj)
	a = m.M
	if rk < ge {
		l = ge
		goto d
	}
	gf = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[261])))
	rn = m.Env.PySet_Add(m, b, rm)
	a = m.M
	if rn < gf {
		l = gf
		goto d
	}
	gg = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[262])))
	rq = m.Env.PySet_Add(m, b, rp)
	a = m.M
	if rq < gg {
		l = gg
		goto d
	}
	gh = 0
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[263])))
	rt = m.Env.PySet_Add(m, b, rs)
	a = m.M
	if rt < gh {
		l = gh
		goto d
	}
	gi = 0
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[264])))
	rw = m.Env.PySet_Add(m, b, rv)
	a = m.M
	if rw < gi {
		l = gi
		goto d
	}
	gj = 0
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[265])))
	rz = m.Env.PySet_Add(m, b, ry)
	a = m.M
	if rz < gj {
		l = gj
		goto d
	}
	gk = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[266])))
	rC = m.Env.PySet_Add(m, b, rB)
	a = m.M
	if rC < gk {
		l = gk
		goto d
	}
	gl = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[267])))
	rF = m.Env.PySet_Add(m, b, rE)
	a = m.M
	if rF < gl {
		l = gl
		goto d
	}
	gm = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[268])))
	rI = m.Env.PySet_Add(m, b, rH)
	a = m.M
	if rI < gm {
		l = gm
		goto d
	}
	gn = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[269])))
	rL = m.Env.PySet_Add(m, b, rK)
	a = m.M
	if rL < gn {
		l = gn
		goto d
	}
	gp = 0
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[270])))
	rO = m.Env.PySet_Add(m, b, rN)
	a = m.M
	if rO < gp {
		l = gp
		goto d
	}
	gq = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[271])))
	rR = m.Env.PySet_Add(m, b, rQ)
	a = m.M
	if rR < gq {
		l = gq
		goto d
	}
	gr = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[272])))
	rU = m.Env.PySet_Add(m, b, rT)
	a = m.M
	if rU < gr {
		l = gr
		goto d
	}
	gs = 0
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[273])))
	rX = m.Env.PySet_Add(m, b, rW)
	a = m.M
	if rX < gs {
		l = gs
		goto d
	}
	gt = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[274])))
	r0 = m.Env.PySet_Add(m, b, rZ)
	a = m.M
	if r0 < gt {
		l = gt
		goto d
	}
	gu = 0
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[275])))
	r3 = m.Env.PySet_Add(m, b, r2)
	a = m.M
	if r3 < gu {
		l = gu
		goto d
	}
	gv = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[276])))
	r6 = m.Env.PySet_Add(m, b, r5)
	a = m.M
	if r6 < gv {
		l = gv
		goto d
	}
	gw = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[277])))
	r9 = m.Env.PySet_Add(m, b, r8)
	a = m.M
	if r9 < gw {
		l = gw
		goto d
	}
	gx = 0
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[278])))
	sc = m.Env.PySet_Add(m, b, sb)
	a = m.M
	if sc < gx {
		l = gx
		goto d
	}
	gy = 0
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[279])))
	sf = m.Env.PySet_Add(m, b, se)
	a = m.M
	if sf < gy {
		l = gy
		goto d
	}
	gz = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[280])))
	si = m.Env.PySet_Add(m, b, sh)
	a = m.M
	if si < gz {
		l = gz
		goto d
	}
	gA = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[281])))
	sl = m.Env.PySet_Add(m, b, sk)
	a = m.M
	if sl < gA {
		l = gA
		goto d
	}
	gB = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[282])))
	so = m.Env.PySet_Add(m, b, sn)
	a = m.M
	if so < gB {
		l = gB
		goto d
	}
	gC = 0
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[283])))
	sr = m.Env.PySet_Add(m, b, sq)
	a = m.M
	if sr < gC {
		l = gC
		goto d
	}
	gD = 0
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[284])))
	su = m.Env.PySet_Add(m, b, st)
	a = m.M
	if su < gD {
		h = b
		i = c
		j = gD
		goto c
	}
	gE = 0
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[285])))
	sx = m.Env.PySet_Add(m, b, sw)
	a = m.M
	if sx < gE {
		h = b
		i = c
		j = gE
		goto c
	}
	gF = 0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[286])))
	sA = m.Env.PySet_Add(m, b, sz)
	a = m.M
	if sA < gF {
		h = b
		i = c
		j = gF
		goto c
	}
	gG = 0
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[287])))
	sD = m.Env.PySet_Add(m, b, sC)
	a = m.M
	if sD < gG {
		h = b
		i = c
		j = gG
		goto c
	}
	gH = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[288])))
	sG = m.Env.PySet_Add(m, b, sF)
	a = m.M
	if sG < gH {
		h = b
		i = c
		j = gH
		goto c
	}
	gI = 0
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[289])))
	sJ = m.Env.PySet_Add(m, b, sI)
	a = m.M
	if sJ < gI {
		h = b
		i = c
		j = gI
		goto c
	}
	gJ = 0
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[290])))
	sM = m.Env.PySet_Add(m, b, sL)
	a = m.M
	if sM < gJ {
		h = b
		i = c
		j = gJ
		goto c
	}
	gK = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[291])))
	sP = m.Env.PySet_Add(m, b, sO)
	a = m.M
	if sP < gK {
		h = b
		i = c
		j = gK
		goto c
	}
	gL = 0
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[292])))
	sS = m.Env.PySet_Add(m, b, sR)
	a = m.M
	if sS < gL {
		h = b
		i = c
		j = gL
		goto c
	}
	gM = 0
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[293])))
	sV = m.Env.PySet_Add(m, b, sU)
	a = m.M
	if sV < gM {
		h = b
		i = c
		j = gM
		goto c
	}
	gN = 0
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[294])))
	sY = m.Env.PySet_Add(m, b, sX)
	a = m.M
	if sY < gN {
		h = b
		i = c
		j = gN
		goto c
	}
	gO = 0
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[295])))
	s1 = m.Env.PySet_Add(m, b, s0)
	a = m.M
	if s1 < gO {
		h = b
		i = c
		j = gO
		goto c
	}
	gP = 0
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[296])))
	s4 = m.Env.PySet_Add(m, b, s3)
	a = m.M
	if s4 < gP {
		h = b
		i = c
		j = gP
		goto c
	}
	gQ = 0
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[297])))
	s7 = m.Env.PySet_Add(m, b, s6)
	a = m.M
	if s7 < gQ {
		h = b
		i = c
		j = gQ
		goto c
	}
	gR = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[298])))
	ta = m.Env.PySet_Add(m, b, s9)
	a = m.M
	if ta < gR {
		h = b
		i = c
		j = gR
		goto c
	}
	gS = 0
	tb = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[299])))
	td = m.Env.PySet_Add(m, b, tc)
	a = m.M
	if td < gS {
		h = b
		i = c
		j = gS
		goto c
	}
	gT = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[300])))
	tg = m.Env.PySet_Add(m, b, tf)
	a = m.M
	if tg < gT {
		h = b
		i = c
		j = gT
		goto c
	}
	gU = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[301])))
	tj = m.Env.PySet_Add(m, b, ti)
	a = m.M
	if tj < gU {
		h = b
		i = c
		j = gU
		goto c
	}
	gV = 0
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[302])))
	tm = m.Env.PySet_Add(m, b, tl)
	a = m.M
	if tm < gV {
		h = b
		i = c
		j = gV
		goto c
	}
	gW = 0
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[303])))
	tp = m.Env.PySet_Add(m, b, to)
	a = m.M
	if tp < gW {
		h = b
		i = c
		j = gW
		goto c
	}
	gX = 0
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[304])))
	ts = m.Env.PySet_Add(m, b, tr)
	a = m.M
	if ts < gX {
		h = b
		i = c
		j = gX
		goto c
	}
	gY = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[305])))
	tv = m.Env.PySet_Add(m, b, tu)
	a = m.M
	if tv < gY {
		h = b
		i = c
		j = gY
		goto c
	}
	gZ = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[306])))
	ty = m.Env.PySet_Add(m, b, tx)
	a = m.M
	if ty < gZ {
		h = b
		i = c
		j = gZ
		goto c
	}
	g0 = 0
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[307])))
	tB = m.Env.PySet_Add(m, b, tA)
	a = m.M
	if tB < g0 {
		h = b
		i = c
		j = g0
		goto c
	}
	g1 = 0
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[308])))
	tE = m.Env.PySet_Add(m, b, tD)
	a = m.M
	if tE < g1 {
		h = b
		i = c
		j = g1
		goto c
	}
	g2 = 0
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[309])))
	tH = m.Env.PySet_Add(m, b, tG)
	a = m.M
	if tH < g2 {
		h = b
		i = c
		j = g2
		goto c
	}
	g3 = 0
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[310])))
	tK = m.Env.PySet_Add(m, b, tJ)
	a = m.M
	if tK < g3 {
		h = b
		i = c
		j = g3
		goto c
	}
	g4 = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[311])))
	tN = m.Env.PySet_Add(m, b, tM)
	a = m.M
	if tN < g4 {
		h = b
		i = c
		j = g4
		goto c
	}
	g5 = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[312])))
	tQ = m.Env.PySet_Add(m, b, tP)
	a = m.M
	if tQ < g5 {
		h = b
		i = c
		j = g5
		goto c
	}
	g6 = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[313])))
	tT = m.Env.PySet_Add(m, b, tS)
	a = m.M
	if tT < g6 {
		h = b
		i = c
		j = g6
		goto c
	}
	g7 = 0
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[314])))
	tW = m.Env.PySet_Add(m, b, tV)
	a = m.M
	if tW < g7 {
		h = b
		i = c
		j = g7
		goto c
	}
	g8 = 0
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[315])))
	tZ = m.Env.PySet_Add(m, b, tY)
	a = m.M
	if tZ < g8 {
		h = b
		i = c
		j = g8
		goto c
	}
	g9 = 0
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[316])))
	t2 = m.Env.PySet_Add(m, b, t1)
	a = m.M
	if t2 < g9 {
		h = b
		i = c
		j = g9
		goto c
	}
	ha = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[317])))
	t5 = m.Env.PySet_Add(m, b, t4)
	a = m.M
	if t5 < ha {
		h = b
		i = c
		j = ha
		goto c
	}
	hb = 0
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[318])))
	t8 = m.Env.PySet_Add(m, b, t7)
	a = m.M
	if t8 < hb {
		h = b
		i = c
		j = hb
		goto c
	}
	hc = 0
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[319])))
	ub = m.Env.PySet_Add(m, b, ua)
	a = m.M
	if ub < hc {
		h = b
		i = c
		j = hc
		goto c
	}
	hd = 0
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[320])))
	ue = m.Env.PySet_Add(m, b, ud)
	a = m.M
	if ue < hd {
		h = b
		i = c
		j = hd
		goto c
	}
	he = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[321])))
	uh = m.Env.PySet_Add(m, b, ug)
	a = m.M
	if uh < he {
		h = b
		i = c
		j = he
		goto c
	}
	hf = 0
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[322])))
	uk = m.Env.PySet_Add(m, b, uj)
	a = m.M
	if uk < hf {
		h = b
		i = c
		j = hf
		goto c
	}
	hg = 0
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[323])))
	un = m.Env.PySet_Add(m, b, um)
	a = m.M
	if un < hg {
		h = b
		i = c
		j = hg
		goto c
	}
	hh = 0
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[324])))
	uq = m.Env.PySet_Add(m, b, up)
	a = m.M
	if uq < hh {
		h = b
		i = c
		j = hh
		goto c
	}
	hi = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[325])))
	ut = m.Env.PySet_Add(m, b, us)
	a = m.M
	if ut < hi {
		h = b
		i = c
		j = hi
		goto c
	}
	hj = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[326])))
	uw = m.Env.PySet_Add(m, b, uv)
	a = m.M
	if uw < hj {
		h = b
		i = c
		j = hj
		goto c
	}
	hk = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[327])))
	uz = m.Env.PySet_Add(m, b, uy)
	a = m.M
	if uz < hk {
		h = b
		i = c
		j = hk
		goto c
	}
	hl = 0
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[328])))
	uC = m.Env.PySet_Add(m, b, uB)
	a = m.M
	if uC < hl {
		h = b
		i = c
		j = hl
		goto c
	}
	hm = 0
	hn = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[61])))
	uE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[329])))
	uF = m.Env.PyDict_SetItem(m, uD, uE, b)
	a = m.M
	if hm <= uF {
		goto aQ
	}
	u = b
	v = 52
	w = 0
	x = hm
	goto h
a:
	u = b
	v = c
	w = d
	x = 0
	goto h
f:
	bp = 0
	R = b
	S = c
	T = bp
	U = bp
	V = bp
	W = q
	goto j
d:
	bo = 0
	R = b
	S = c
	T = bo
	U = bo
	V = bo
	W = l
	goto j
c:
	bn = 0
	R = h
	S = i
	T = bn
	U = bn
	V = j
	W = bn
	goto j
aQ:
	ho = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ho {
		goto Y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hp
	if hp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Y:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		n = ea
		o = 252
		goto e
	}
	hq = 0
	bl = 252
	hr = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[330])))
	uH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[331])))
	uI = m.Env.PyDict_SetItem(m, y, uG, uH)
	a = m.M
	if uI < hq {
		h = y
		i = bl
		j = hq
		goto c
	}
	hs = 0
	ht = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[332])))
	uK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[333])))
	uL = m.Env.PyDict_SetItem(m, y, uJ, uK)
	a = m.M
	if uL < hs {
		h = y
		i = bl
		j = hs
		goto c
	}
	bm = 0
	at = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[334])))
	uN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[335])))
	uO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
	uP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[336])))
	H = Fn4424(m, at+704496, uM, bm, uN, uO, uP)
	a = m.M
	if H == bm {
		h = y
		i = bl
		j = bm
		goto c
	}
	uQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = y
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < au {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = au + 1
	if au == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	hu = 0
	hv = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[61])))
	uS = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[334])))
	uT = m.Env.PyDict_SetItem(m, uR, uS, H)
	a = m.M
	if hu <= uT {
		goto aR
	}
	hC = 252
	hD = H
	hE = hu
aS:
	hF = 0
	aM = hC
	aN = hF
	aO = hD
	aP = hE
	aQ = hF
	goto aD
aR:
	hw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hw {
		goto Z
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hx
	if hx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto g
	}
	hy = 0
	hz = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[61])))
	uV = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[337])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, aj)
	a = m.M
	if !(hy <= uW) {
		hC = 1
		hD = aj
		hE = hy
		goto aS
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hA {
		D = k
		goto i
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB
	if hB != 0 {
		D = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = k
	goto i
ae:
	u5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if u5 != 0 {
		D = k
		goto i
	}
	u6 = m.G1
	u7 = m.G3
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	m.Env.PyErr_SetString(m, u8, u6+38429)
	a = m.M
	D = k
	goto i
ag:
	h5 = 0
	goto ah
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var oq, c, gF, gG, or, eC, os, b2, gH, gI, ot, ou, ov, gJ, G, ow int32
	var ox, eD, eE, gK, gL, gM, gN, b3, aY, gO, gP, gQ, D, gR, gS, gT int32
	var gU, dg, oy, oz, oA, oB, gV, gW, E, gX, gY, gZ, oC, g0, oD, g1 int32
	var oE, oF, Z, g2, oG, eF, oH, b4, g3, g4, oI, oJ, oK, g5, az, g6 int32
	var g7, H, g8, g9, ha, hb, hc, oL, eG, oM, b5, hd, he, oN, oO, oP int32
	var hf, I, oQ, hg, oR, hh, oS, oT, J, hi, hj, oU, oV, eH, eI, hk int32
	var hl, hm, hn, b6, ho, aZ, hp, eJ, hq, hr, hs, ht, hu, oW, hv, oX int32
	var hw, oY, oZ, t, hx, o0, eK, o1, b7, hy, hz, o2, o3, o4, hA, aA int32
	var hB, eL, hC, hD, hE, hF, o5, eM, o6, b8, hG, hH, o7, o8, o9, hI int32
	var aB, hJ, hK, hL, hM, hN, hO, pa, hP, pb, hQ, pc, hR, hS, hT, pd int32
	var eN, pe, b9, hU, hV, pf, pg, ph, hW, K, pi, hX, pj, hY, pk, pl int32
	var L, hZ, h0, pm, pn, eO, eP, h1, h2, h3, h4, ca, h5, a0, h6, eQ int32
	var h7, h8, h9, ia, ib, po, aa, pp, pq, a1, ic, id, ie, ig, ih, ii int32
	var ij, pr, ps, ab, pt, ik, pu, il, pv, pw, N, B, im, in, px, py int32
	var eR, eS, io, ip, iq, ir, cb, is, eT, it, iu, iv, iw, ix, pz, iy int32
	var pA, iz, pB, pC, ac, pD, pE, a2, iA, iB, ad, iC, iD, iE, iF, pF int32
	var pG, s, pH, iG, pI, iH, pJ, pK, O, P, iI, iJ, pL, pM, eU, eV int32
	var iK, iL, iM, iN, cc, iO, eW, iP, iQ, iR, iS, iT, pN, iU, pO, iV int32
	var pP, pQ, Q, iW, iX, pR, pS, eX, eY, iY, iZ, i0, i1, cd, i2, eZ int32
	var i3, i4, i5, i6, i7, ae, i8, pT, e0, pU, ce, i9, ja, pV, pW, pX int32
	var jb, R, pY, pZ, e1, e2, jc, jd, je, jf, cf, a3, jg, jh, ji, e3 int32
	var jj, jk, jl, jm, dh, jn, af, p0, p1, jo, jp, e4, jq, p2, jr, e5 int32
	var js, i, b, e, p3, e6, jt, p4, p5, di, ju, p6, p7, jv, jw, jx int32
	var dj, S, p8, jy, aC, jz, T, n, e7, dk, jA, cg, d, aD, U, aE int32
	var f, aF, g, aG, j, aH, k, aI, l, aJ, p9, qa, jB, qb, e8, jC int32
	var e9, jD, jE, fa, fb, jF, jG, qc, qd, qe, jH, jI, jJ, jK, qf, dl int32
	var jL, jM, jN, qg, jO, qh, jP, qi, qj, ag, jQ, qk, fc, ql, ch, jR int32
	var jS, qm, qn, qo, jT, aK, jU, jV, jW, jX, jY, jZ, dm, j0, j1, qp int32
	var j2, qq, j3, qr, qs, ah, j4, qt, qu, a4, j5, j6, j7, j8, j9, ka int32
	var qv, qw, kb, kc, kd, qx, fd, dn, ke, qy, kf, qz, kg, qA, qB, ai int32
	var qC, qD, a5, kh, ki, kj, kk, kl, km, do, kn, ko, qE, kp, qF, kq int32
	var qG, qH, aj, kr, qI, qJ, a6, ks, kt, ku, kv, kw, kx, qK, qL, V int32
	var qM, qN, qO, a7, qP, qQ, fe, ff, ky, kz, kA, kB, a8, kC, dp, kD int32
	var qR, aL, kE, dq, kF, kG, kH, kI, kJ, kK, fg, kL, kM, kN, kO, kP int32
	var qS, kQ, qT, kR, qU, qV, ak, qW, qX, a9, kS, kT, kU, kV, kW, kX int32
	var fh, qY, dr, kY, kZ, qZ, q0, q1, ds, k0, k1, q2, q3, ba, k2, k3 int32
	var k4, k5, dt, k6, k7, q4, q5, bb, k8, k9, la, q6, q7, W, q8, q9 int32
	var ra, bc, ci, rb, rc, fi, fj, lb, lc, ld, le, lf, du, bd, lg, rd int32
	var aM, lh, dv, li, lj, lk, ll, lm, ln, fk, lo, lp, lq, fl, lr, ls int32
	var al, h, dw, lt, re, lu, rf, rg, fm, fn, fo, dx, dy, dz, dA, lv int32
	var lw, fp, fq, fr, lx, o, p, ly, dB, u, lz, lA, lB, lC, lD, lE int32
	var rh, ri, be, fs, lF, lG, lH, rj, rk, rl, rm, rn, ro, rp, rq, lI int32
	var lJ, rr, bf, lK, lL, lM, lN, ft, y, lO, lP, lQ, dC, C, rs, fu int32
	var lR, rt, lS, ru, lT, F, lU, lV, lW, lX, lY, rv, rw, q, lZ, l5 int32
	var dD, l6, rx, ry, l7, l8, dE, l9, rz, ma, fv, mb, mc, cj, rA, rB int32
	var rC, rD, fw, md, me, mf, rE, rF, rG, dF, mg, fx, mh, fy, mi, mj int32
	var ck, cl, mk, ml, z, mm, mn, mo, rH, fz, aN, cm, mp, rI, rJ, mq int32
	var mr, ms, mt, mu, mv, r, A, mw, mx, my, mz, rK, rL, rM, rN, mA int32
	var mB, mC, mD, dG, mE, rO, rP, mF, dH, mG, rQ, rR, fA, fB, mH, mI int32
	var mJ, mK, rS, mL, mM, rT, rU, rV, mN, fC, fD, mO, mP, mQ, mR, mS int32
	var mT, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bg int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, mU, mV, mW, am, d6, d7 int32
	var X, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, mX, f3, f4, f5, f6, mY int32
	var mZ, m0, m1, m2, m3, Y, m4, m5, m6, m7, m8, m9, na, aO, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, nO, f7, f8, cn, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, nP, nQ, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, nR, nS, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, nT, nU, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, nV, nW, cT, cU, cV, cW int32
	var aP, eo, cX, cY, cZ, c0, c1, c2, c3, aQ, nX, nY, nZ, n0, n1, gE int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, n2, n3, n4, v int32
	var w, x, n5, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, n6, n7, b1, eA, eB, aR int32
	var aS, aT, aU, aV, aW, aX, n8, n9, oa, ob, oc, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on int32
	var rW, rX, oo, op int64
	var rY float64
	_, _, _ = rD, rG, rV
	oq = m.G0
	c = oq - 80
	m.G0 = c
	gF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gF + 1
bN:
	gG = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[338])))
	eC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[339])))
	os = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, or, eC, os)
	a = m.M
	if b2 == 0 {
		goto bO
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gH {
		G = b2
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gH + 1
	G = b2
ab:
	ow = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ox = m.G22
	if ow == ox {
		goto bP
	}
	b3 = G
	aY = 0
	gO = c + 52
	gP = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY
	gQ = 0
	D = Fn8274(m, b3, gO, gP, gQ)
	a = m.M
	if aY == gQ {
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gR {
		goto q
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gS
	if gS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	gT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gT {
		goto ac
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gU
	if gU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ac:
	dg = 0
	if D == dg {
		n4 = dg
		goto ad
	}
	oy = m.G12
	if D == oy {
		goto ae
	}
	oz = m.G11
	if D == oz {
		goto ae
	}
	oA = m.G5
	if D != oA {
		goto bR
	}
ae:
	oB = m.G12
	gX = base.B2i32(D == oB)
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		goto af
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gZ
	if gZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if gX != 0 {
		goto bT
	}
	oC = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[340])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if g1 == 0 {
		goto bU
	}
	oE = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	Z = oE
bV:
	if Z != 0 {
		goto bW
	}
	v = l3
	w = 908
	x = dg
c:
	n5 = m.G1
	Fn8287(m, n5+52840, w, n5+1665)
	a = m.M
	an = 0
	ao = v
	ap = c
	aq = an
	ar = x
	as = an
	at = an
	au = an
	av = an
	aw = an
	ax = an
	ay = an
e:
	if ar == 0 {
		b1 = ao
		eA = ap
		eB = aq
		aR = as
		aS = at
		aT = au
		aU = av
		aV = aw
		aW = ax
		aX = ay
		goto r
	}
	ep = ao
	eq = ap
	er = aq
	es = ar
	et = as
	eu = at
	ev = au
	ew = av
	ex = aw
	ey = ax
	ez = ay
bX:
	n6 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n6 {
		b1 = ep
		eA = eq
		eB = er
		aR = et
		aS = eu
		aT = ev
		aU = ew
		aV = ex
		aW = ey
		aX = ez
		goto r
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = n7
	if n7 != 0 {
		b1 = ep
		eA = eq
		eB = er
		aR = et
		aS = eu
		aT = ev
		aU = ew
		aV = ex
		aW = ey
		aX = ez
		goto r
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	b1 = ep
	eA = eq
	eB = er
	aR = et
	aS = eu
	aT = ev
	aU = ew
	aV = ex
	aW = ey
	aX = ez
r:
	if aX == 0 {
		goto s
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < n8 {
		goto s
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = n9
	if n9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aW == 0 {
		goto t
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oa {
		goto t
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ob
	if ob != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
t:
	if aV == 0 {
		goto u
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oc {
		goto u
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = od
	if od != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if aU == 0 {
		goto v
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oe {
		goto v
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = of
	if of != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	if aT == 0 {
		goto w
	}
	og = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < og {
		goto w
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oh
	if oh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	if aS == 0 {
		goto x
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < oi {
		goto x
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = oj
	if oj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	if aR == 0 {
		goto y
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ok {
		goto y
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ol
	if ol != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	om = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < om {
		goto ag
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = on
	if on != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	m.G0 = eA + 80
	return eB
ad:
	v = l3
	w = 906
	x = n4
	goto c
ah:
	n4 = 0
	goto ad
bO:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bY
	}
	ot = m.G17
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, gI, ou)
	a = m.M
	if ov == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	gJ = Fn8290(m, eC)
	a = m.M
	if gJ == 0 {
		goto ah
	}
	G = gJ
	goto ab
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gK {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gK + 1
bZ:
	gL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gL {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gL + 1
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gM {
		goto ai
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gN
	if gN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	b3 = eD
	aY = eE
	gO = c + 48
	gP = 2
	goto bQ
z:
	n2 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < n2 {
		ao = c4
		ap = c5
		aq = c6
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		goto e
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = n3
	if n3 != 0 {
		ao = c4
		ap = c5
		aq = c6
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	ao = c4
	ap = c5
	aq = c6
	ar = c8
	as = c9
	at = da
	au = db
	av = dc
	aw = dd
	ax = de
	ay = df
	goto e
k:
	if aP == 0 {
		goto A
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nX {
		goto A
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nY
	if nY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	if aQ == 0 {
		goto B
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nZ {
		goto B
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n0
	if n0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
B:
	n1 = m.G1
	Fn8287(m, n1+52840, eo, n1+1665)
	a = m.M
	gE = 0
	if cV == gE {
		ao = cT
		ap = cU
		aq = gE
		ar = cW
		as = cX
		at = cY
		au = cZ
		av = c0
		aw = c1
		ax = c2
		ay = c3
		goto e
	}
	c4 = cT
	c5 = cU
	c6 = gE
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	goto z
C:
	nV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < nV {
		cT = cE
		cU = cF
		cV = cG
		cW = cI
		aP = cJ
		eo = cK
		cX = cL
		cY = cM
		cZ = cN
		c0 = cO
		c1 = cP
		c2 = cQ
		c3 = cR
		aQ = cS
		goto k
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nW
	if nW != 0 {
		cT = cE
		cU = cF
		cV = cG
		cW = cI
		aP = cJ
		eo = cK
		cX = cL
		cY = cM
		cZ = cN
		c0 = cO
		c1 = cP
		c2 = cQ
		c3 = cR
		aQ = cS
		goto k
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	cT = cE
	cU = cF
	cV = cG
	cW = cI
	aP = cJ
	eo = cK
	cX = cL
	cY = cM
	cZ = cN
	c0 = cO
	c1 = cP
	c2 = cQ
	c3 = cR
	aQ = cS
	goto k
g:
	if bP == 0 {
		cT = bM
		cU = bN
		cV = bO
		cW = bQ
		aP = bR
		eo = bS
		cX = bT
		cY = bU
		cZ = bV
		c0 = bW
		c1 = bX
		c2 = bY
		c3 = bZ
		aQ = b0
		goto k
	}
	cE = bM
	cF = bN
	cG = bO
	cH = bP
	cI = bQ
	cJ = bR
	cK = bS
	cL = bT
	cM = bU
	cN = bV
	cO = bW
	cP = bX
	cQ = bY
	cR = bZ
	cS = b0
	goto C
aj:
	nT = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nT {
		bM = d8
		bN = d9
		bO = eb
		bP = ec
		bQ = ed
		bR = ee
		bS = ef
		bT = eg
		bU = eh
		bV = ei
		bW = ej
		bX = ek
		bY = el
		bZ = em
		b0 = en
		goto g
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nU
	if nU != 0 {
		bM = d8
		bN = d9
		bO = eb
		bP = ec
		bQ = ed
		bR = ee
		bS = ef
		bT = eg
		bU = eh
		bV = ei
		bW = ej
		bX = ek
		bY = el
		bZ = em
		b0 = en
		goto g
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	bM = d8
	bN = d9
	bO = eb
	bP = ec
	bQ = ed
	bR = ee
	bS = ef
	bT = eg
	bU = eh
	bV = ei
	bW = ej
	bX = ek
	bY = el
	bZ = em
	b0 = en
	goto g
h:
	if by == 0 {
		bM = bw
		bN = bx
		bO = bz
		bP = bA
		bQ = bB
		bR = bC
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		bY = bJ
		bZ = bK
		b0 = bL
		goto g
	}
	d8 = bw
	d9 = bx
	ea = by
	eb = bz
	ec = bA
	ed = bB
	ee = bC
	ef = bD
	eg = bE
	eh = bF
	ei = bG
	ej = bH
	ek = bI
	el = bJ
	em = bK
	en = bL
	goto aj
D:
	nR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nR {
		bw = co
		bx = c
		by = cp
		bz = cq
		bA = cr
		bB = cs
		bC = ct
		bD = cu
		bE = cv
		bF = cw
		bG = cx
		bH = cy
		bI = cz
		bJ = cA
		bK = cB
		bL = cC
		goto h
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nS
	if nS != 0 {
		bw = co
		bx = c
		by = cp
		bz = cq
		bA = cr
		bB = cs
		bC = ct
		bD = cu
		bE = cv
		bF = cw
		bG = cx
		bH = cy
		bI = cz
		bJ = cA
		bK = cB
		bL = cC
		goto h
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bw = co
	bx = c
	by = cp
	bz = cq
	bA = cr
	bB = cs
	bC = ct
	bD = cu
	bE = cv
	bF = cw
	bG = cx
	bH = cy
	bI = cz
	bJ = cA
	bK = cB
	bL = cC
	goto h
ak:
	if gD == 0 {
		bw = gn
		bx = c
		by = gp
		bz = gq
		bA = gr
		bB = gs
		bC = gt
		bD = gu
		bE = gv
		bF = gw
		bG = gx
		bH = gy
		bI = gz
		bJ = gA
		bK = gB
		bL = gC
		goto h
	}
	co = gn
	cp = gp
	cq = gq
	cr = gr
	cs = gs
	ct = gt
	cu = gu
	cv = gv
	cw = gw
	cx = gx
	cy = gy
	cz = gz
	cA = gA
	cB = gB
	cC = gC
	cD = gD
	goto D
E:
	nP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nP {
		goto al
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nQ
	if nQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
al:
	gn = f7
	gp = f8
	gq = gk
	gr = f9
	gs = ga
	gt = gb
	gu = gc
	gv = gd
	gw = ge
	gx = gf
	gy = gg
	gz = gh
	gA = gi
	gB = gj
	gC = gm
	gD = gl
	goto ak
f:
	nO = 0
	f7 = bh
	f8 = bi
	cn = bj
	f9 = bk
	ga = bl
	gb = nO
	gc = bm
	gd = bn
	ge = bo
	gf = bp
	gg = bq
	gh = br
	gi = bs
	gj = bt
	gk = bu
	gl = bv
	gm = nO
	goto E
am:
	bh = nA
	bi = nB
	bj = nC
	bk = 0
	bl = nD
	bm = nE
	bn = nF
	bo = nG
	bp = nH
	bq = nI
	br = nJ
	bs = nK
	bt = nL
	bu = nM
	bv = nN
	goto f
an:
	nA = nn
	nB = 0
	nC = no
	nD = np
	nE = nq
	nF = nr
	nG = ns
	nH = nt
	nI = nu
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	goto am
ao:
	nn = nb
	no = nc
	np = nd
	nq = ne
	nr = nf
	ns = ng
	nt = nh
	nu = ni
	nv = nj
	nw = nk
	nx = nl
	ny = nm
	nz = 0
	goto an
ap:
	aO = 0
	nb = l3
	nc = m7
	nd = m8
	ne = m9
	nf = aO
	ng = aO
	nh = aO
	ni = aO
	nj = aO
	nk = aO
	nl = aO
	nm = na
	goto ao
aq:
	m6 = 0
	m7 = m4
	m8 = m6
	m9 = m5
	na = m6
	goto ap
ar:
	m4 = Z
	m5 = 908
	goto aq
F:
	v = l3
	w = 909
	x = 0
	goto c
as:
	Y = 0
	co = l3
	cp = mY
	cq = Y
	cr = mZ
	cs = Y
	ct = m0
	cu = m1
	cv = Y
	cw = Y
	cx = Y
	cy = Y
	cz = Y
	cA = Y
	cB = Y
	cC = m2
	cD = m3
	goto D
G:
	f6 = 0
	mY = f6
	mZ = f6
	m0 = f6
	m1 = f3
	m2 = f4
	m3 = f5
	goto as
H:
	mX = 0
	d8 = fQ
	d9 = c
	ea = fR
	eb = fS
	ec = fT
	ed = fU
	ee = mX
	ef = fV
	eg = fW
	eh = fX
	ei = fY
	ej = fZ
	ek = f0
	el = f1
	em = f2
	en = mX
	goto aj
I:
	fQ = fE
	fR = fF
	fS = fG
	fT = 0
	fU = fH
	fV = fI
	fW = fJ
	fX = fK
	fY = fL
	fZ = fM
	f0 = fN
	f1 = fO
	f2 = fP
	goto H
l:
	X = 0
	fE = l3
	fF = d6
	fG = X
	fH = X
	fI = d7
	fJ = X
	fK = X
	fL = X
	fM = X
	fN = X
	fO = X
	fP = X
	goto I
at:
	d6 = t
	d7 = 910
	goto l
au:
	am = 0
	fQ = l3
	fR = t
	fS = mV
	fT = mW
	fU = am
	fV = eL
	fW = am
	fX = am
	fY = am
	fZ = am
	f0 = am
	f1 = am
	f2 = am
	goto H
J:
	v = l3
	w = 911
	x = 0
	goto c
av:
	v = l3
	w = 913
	x = 0
	goto c
aw:
	v = l3
	w = 915
	x = 0
	goto c
ax:
	v = l3
	w = 917
	x = 0
	goto c
m:
	mU = 0
	bh = i
	bi = mU
	bj = dW
	bk = dX
	bl = b
	bm = dY
	bn = dZ
	bo = d0
	bp = d1
	bq = d2
	br = d3
	bs = d4
	bt = e
	bu = d5
	bv = mU
	goto f
ay:
	dW = n
	dX = y
	dY = lQ
	dZ = 0
	d0 = f
	d1 = g
	d2 = j
	d3 = u
	d4 = d
	d5 = dC
	goto m
K:
	bg = 0
	if dK == bg {
		bw = dI
		bx = c
		by = dJ
		bz = bg
		bA = dL
		bB = dM
		bC = dN
		bD = dO
		bE = dP
		bF = dQ
		bG = dR
		bH = dS
		bI = dT
		bJ = dU
		bK = dV
		bL = bg
		goto h
	}
	f7 = dI
	f8 = dJ
	cn = dK
	f9 = dL
	ga = dM
	gb = dN
	gc = dO
	gd = dP
	ge = dQ
	gf = dR
	gg = dS
	gh = dT
	gi = dU
	gj = dV
	gk = bg
	gl = bg
	gm = bg
	goto E
bR:
	gV = 0
	gW = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if gV <= gW {
		gX = gW
		goto bS
	}
	E = 0
	dI = l3
	dJ = E
	dK = D
	dL = E
	dM = E
	dN = gV
	dO = 906
	dP = E
	dQ = E
	dR = E
	dS = E
	dT = E
	dU = E
	dV = E
	goto K
L:
	jA = c + 52
	cg = 0
	aD = di
	aE = e7
	aF = cg
	aG = cg
	aH = cg
	aI = cg
	aJ = cg
	d = aD
	U = aE
	f = aF
	g = aG
	j = aH
	k = aI
	l = aJ
M:
	if dk != 0 {
		goto b1
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qa = m.G37
	jB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p9 != qa {
		goto b2
	}
	if jB <= U {
		goto n
	}
	qb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(qb+U<<2)))
	jC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jC < 1073741824 {
		jE = jC
		fa = e8
		goto az
	}
	fb = e8
aA:
	dB = U + 1
	u = fb
b3:
	if k == 0 {
		goto N
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lz {
		goto N
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lA
	if lA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lB {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lB + 1
b4:
	if l == 0 {
		goto O
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lC {
		goto O
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lD
	if lD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rh = m.G24
	ri = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[341])))
	if lE != rh {
		goto b5
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fs&1 == 0 {
		goto b6
	}
	lF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lF {
		y = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lF + 1
	y = be
aB:
	lO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lO {
		goto aC
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	if lP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	lQ = 924
	dC = 0
	C = m.Env.PySequence_List(m, i)
	a = m.M
	if C == dC {
		goto ay
	}
	rs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if rs <= fu {
		goto b7
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fu + 1
	rt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+fu<<2))) = d
b9:
	F = m.Env.PyList_AsTuple(m, C)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lU {
		goto aD
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lV
	if lV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	if F == 0 {
		goto ay
	}
	if j == 0 {
		goto P
	}
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lW {
		goto P
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lX
	if lX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lY + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	q = m.Env.PyObject_VectorcallMethod(m, rw, c+48, int32(-2147483643), int32(0))
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lZ {
		goto aE
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	if l5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aE:
	dD = 925
	if q != 0 {
		goto cb
	}
	dW = n
	dX = y
	dY = dD
	dZ = 0
	d0 = f
	d1 = g
	d2 = F
	d3 = u
	d4 = d
	d5 = dC
	goto m
Q:
	jz = m.G1
	Fn8287(m, jz+52840, 918, jz+1665)
	a = m.M
	T = 0
	c4 = l3
	c5 = c
	c6 = T
	c7 = ae
	c8 = T
	c9 = T
	da = T
	db = T
	dc = T
	dd = T
	de = T
	df = T
	goto z
bT:
	p0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+87)))
	if p1&4 == 0 {
		goto cc
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jo {
		i = l3
		goto cd
	}
	jp = jo + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = jp
	jr = l3
	e5 = jp
ce:
	if 1073741823 < e5 {
		goto aF
	}
	js = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = js
	if js != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
aF:
	i = jr
cd:
	b = m.Env.PyList_New(m, int32(0))
	a = m.M
	if b != 0 {
		goto cf
	}
	v = i
	w = 921
	x = 0
	goto c
bU:
	oF = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	Z = oF
	goto bV
bW:
	g2 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[338])))
	eF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[343])))
	oH = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, oG, eF, oH)
	a = m.M
	if b4 == 0 {
		goto cg
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < g3 {
		az = b4
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = g3 + 1
	az = b4
aG:
	g6 = 0
	g7 = Fn8472(m, Z, az)
	a = m.M
	if g6 <= g7 {
		goto ch
	}
	H = 0
	nA = l3
	nB = az
	nC = Z
	nD = H
	nE = 908
	nF = H
	nG = H
	nH = H
	nI = H
	nJ = H
	nK = H
	nL = H
	nM = g6
	nN = H
	goto am
cg:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto ci
	}
	oI = m.G17
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, g4, oJ)
	a = m.M
	if oK == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	g5 = Fn8290(m, eF)
	a = m.M
	if g5 == 0 {
		goto ar
	}
	az = g5
	goto aG
ch:
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	if g7 == 0 {
		goto cj
	}
	hc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[338])))
	eG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[344])))
	oM = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, oL, eG, oM)
	a = m.M
	if b5 == 0 {
		goto ck
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hd {
		I = b5
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hd + 1
	I = b5
aJ:
	oQ = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[345])))
	oR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hh == 0 {
		goto cl
	}
	oS = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, I, hg)
	a = m.M
	J = oS
cm:
	if J != 0 {
		goto cn
	}
	f3 = 909
	f4 = 0
	f5 = I
	goto G
i:
	i8 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[338])))
	e0 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[346])))
	pU = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, pT, e0, pU)
	a = m.M
	if ce == 0 {
		goto co
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < i9 {
		R = ce
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = i9 + 1
	R = ce
aK:
	pY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pZ = m.G22
	if pY == pZ {
		goto cp
	}
	cf = R
	a3 = 0
	jg = c + 52
	jh = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	ji = 0
	e3 = Fn8274(m, cf, jg, jh, ji)
	a = m.M
	if a3 == ji {
		goto R
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jj {
		goto R
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jk
	if jk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	jl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jl {
		goto aL
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jm
	if jm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	if e3 == 0 {
		goto Q
	}
	dh = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dh != 0 {
		goto cr
	}
	m7 = e3
	m8 = 0
	m9 = 918
	na = ae
	goto ap
cj:
	oW = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[340])))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if hw == 0 {
		goto cs
	}
	oY = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	t = oY
ct:
	if t != 0 {
		goto cu
	}
	v = l3
	w = 910
	x = 0
	goto c
ck:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto cv
	}
	oN = m.G17
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, he, oO)
	a = m.M
	if oP == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	hf = Fn8290(m, eG)
	a = m.M
	if hf == 0 {
		goto F
	}
	I = hf
	goto aJ
cl:
	oT = m.Env.PyObject_GetAttr(m, I, hg)
	a = m.M
	J = oT
	goto cm
cn:
	hi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	oU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oV = m.G22
	if oU == oV {
		goto cw
	}
	b6 = J
	ho = c + 52
	aZ = 0
	hp = -2147483648
cx:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ
	hq = Fn8274(m, b6, ho, hp, eJ)
	a = m.M
	if aZ == eJ {
		goto S
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hr {
		goto S
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hs
	if hs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	ht = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ht {
		goto aN
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hu
	if hu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aN:
	if hq == 0 {
		goto F
	}
	ae = hq
	goto i
cw:
	eH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hk {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hk + 1
cy:
	hl = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hl {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hl + 1
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hm {
		goto aO
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hn
	if hn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	b6 = eH
	ho = c + 48
	aZ = eI
	hp = 1
	goto cx
cs:
	oZ = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	t = oZ
	goto ct
cu:
	hx = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[338])))
	eK = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[347])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eK, o1)
	a = m.M
	if b7 == 0 {
		goto cA
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hy {
		aA = b7
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hy + 1
	aA = b7
aP:
	hB = 0
	eL = 910
	hC = Fn8472(m, t, aA)
	a = m.M
	if hC < hB {
		mV = hB
		mW = aA
		goto au
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hD {
		goto aQ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hE
	if hE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	if hC != 0 {
		goto cB
	}
	hF = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[338])))
	eM = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[348])))
	o6 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, o5, eM, o6)
	a = m.M
	if b8 == 0 {
		goto cC
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hG {
		aB = b8
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG + 1
	aB = b8
aR:
	hJ = 0
	hK = Fn8472(m, t, aB)
	a = m.M
	if hK < hJ {
		mV = hJ
		mW = aB
		goto au
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hL {
		goto aS
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hM
	if hM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		goto aT
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	if hK != 0 {
		goto o
	}
	pa = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[340])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if hQ == 0 {
		goto cD
	}
	pc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	aa = pc
cE:
	if aa != 0 {
		goto cF
	}
	v = l3
	w = 912
	x = 0
	goto c
cA:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto cG
	}
	o2 = m.G17
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hz, o3)
	a = m.M
	if o4 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	hA = Fn8290(m, eK)
	a = m.M
	if hA == 0 {
		goto at
	}
	aA = hA
	goto aP
cD:
	po = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	aa = po
	goto cE
o:
	hT = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[338])))
	eN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[344])))
	pe = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, pd, eN, pe)
	a = m.M
	if b9 == 0 {
		goto cH
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hU {
		K = b9
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hU + 1
	K = b9
aU:
	pi = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[349])))
	pj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if hY == 0 {
		goto cI
	}
	pk = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, K, hX)
	a = m.M
	L = pk
cJ:
	if L != 0 {
		goto cK
	}
	m4 = K
	m5 = 911
	goto aq
cB:
	hR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto o
cC:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto cL
	}
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_GivenExceptionMatches(m, hH, o8)
	a = m.M
	if o9 == 0 {
		d6 = t
		d7 = eL
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	hI = Fn8290(m, eM)
	a = m.M
	if hI == 0 {
		d6 = t
		d7 = eL
		goto l
	}
	aB = hI
	goto aR
cH:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto cM
	}
	pf = m.G17
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, hV, pg)
	a = m.M
	if ph == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	hW = Fn8290(m, eN)
	a = m.M
	if hW == 0 {
		goto J
	}
	K = hW
	goto aU
cI:
	pl = m.Env.PyObject_GetAttr(m, K, hX)
	a = m.M
	L = pl
	goto cJ
cK:
	hZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hZ {
		goto aV
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h0
	if h0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aV:
	pm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pn = m.G22
	if pm == pn {
		goto cN
	}
	ca = L
	h5 = c + 52
	a0 = 0
	h6 = -2147483648
cO:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	h7 = Fn8274(m, ca, h5, h6, eQ)
	a = m.M
	if a0 == eQ {
		goto T
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h8 {
		goto T
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h9
	if h9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	ia = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ia {
		goto aW
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ib
	if ib != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aW:
	if h7 == 0 {
		goto J
	}
	ae = h7
	goto i
cN:
	eO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < h1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = h1 + 1
cP:
	h2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = h2 + 1
cQ:
	h3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	ca = eO
	h5 = c + 48
	a0 = eP
	h6 = 1
	goto cO
cF:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[350])))
	a1 = Fn8273(m, pq)
	a = m.M
	if a1 == 0 {
		d6 = aa
		d7 = 912
		goto l
	}
	ic = 0
	id = Fn8472(m, aa, a1)
	a = m.M
	if !(ic <= id) {
		ie = 0
		mY = aa
		mZ = ie
		m0 = ie
		m1 = 912
		m2 = ic
		m3 = a1
		goto as
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ig {
		goto aY
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ih
	if ih != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aY:
	ii = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ii {
		goto aZ
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ij
	if ij != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	if id == 0 {
		goto cR
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[344])))
	ab = Fn8273(m, ps)
	a = m.M
	if ab == 0 {
		goto av
	}
	pt = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[351])))
	pu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if il == 0 {
		goto cS
	}
	pv = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ab, ik)
	a = m.M
	N = pv
cT:
	if N != 0 {
		goto cU
	}
	B = 0
	cE = l3
	cF = c
	cG = B
	cH = ab
	cI = B
	cJ = B
	cK = 913
	cL = B
	cM = B
	cN = B
	cO = B
	cP = B
	cQ = B
	cR = B
	cS = B
	goto C
cR:
	pz = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[340])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iz == 0 {
		goto cV
	}
	pB = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, l0, iy)
	a = m.M
	ac = pB
cW:
	if ac != 0 {
		goto cX
	}
	v = l3
	w = 914
	x = 0
	goto c
cS:
	pw = m.Env.PyObject_GetAttr(m, ab, ik)
	a = m.M
	N = pw
	goto cT
cU:
	im = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < im {
		goto a0
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = in
	if in != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	px = *(*int32)(unsafe.Add(a, uint32(N)+4))
	py = m.G22
	if px == py {
		goto cY
	}
	cb = N
	is = c + 52
	eT = 0
	it = -2147483648
cZ:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iu
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eT
	iv = Fn8274(m, cb, is, it, iu)
	a = m.M
	Fn8256(m, eT)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iw {
		goto a1
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ix
	if ix != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a1:
	if iv == 0 {
		goto av
	}
	ae = iv
	goto i
cY:
	eR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	io = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < io {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = io + 1
c0:
	ip = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ip {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = ip + 1
c1:
	iq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iq {
		goto a2
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ir
	if ir != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	cb = eR
	is = c + 48
	eT = eS
	it = 1
	goto cZ
cV:
	pC = m.Env.PyObject_GetAttr(m, l0, iy)
	a = m.M
	ac = pC
	goto cW
cX:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[352])))
	a2 = Fn8273(m, pE)
	a = m.M
	if a2 == 0 {
		f3 = 914
		f4 = 0
		f5 = ac
		goto G
	}
	iA = 0
	iB = Fn8472(m, ac, a2)
	a = m.M
	if !(iA <= iB) {
		ad = 0
		nn = l3
		no = a2
		np = ad
		nq = 914
		nr = ad
		ns = ad
		nt = ad
		nu = ad
		nv = ad
		nw = ad
		nx = ad
		ny = iA
		nz = ac
		goto an
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iC {
		goto a3
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iD
	if iD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	iE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iE {
		goto a4
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iF
	if iF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a4:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[344])))
	s = Fn8273(m, pG)
	a = m.M
	if iB == 0 {
		goto c2
	}
	if s == 0 {
		goto aw
	}
	pH = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[353])))
	pI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iH == 0 {
		goto c3
	}
	pJ = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, s, iG)
	a = m.M
	O = pJ
c4:
	if O != 0 {
		goto c5
	}
	P = 0
	fE = l3
	fF = s
	fG = P
	fH = P
	fI = 915
	fJ = P
	fK = P
	fL = P
	fM = P
	fN = P
	fO = P
	fP = P
	goto I
c2:
	if s == 0 {
		goto ax
	}
	pN = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[354])))
	pO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if iV == 0 {
		goto c6
	}
	pP = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, s, iU)
	a = m.M
	Q = pP
c7:
	if Q != 0 {
		goto c8
	}
	f3 = 917
	f4 = 0
	f5 = s
	goto G
c3:
	pK = m.Env.PyObject_GetAttr(m, s, iG)
	a = m.M
	O = pK
	goto c4
c5:
	iI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iI {
		goto a5
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iJ
	if iJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a5:
	pL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	pM = m.G22
	if pL == pM {
		goto c9
	}
	cc = O
	iO = c + 52
	eW = 0
	iP = -2147483648
da:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eW
	iR = Fn8274(m, cc, iO, iP, iQ)
	a = m.M
	Fn8256(m, eW)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iS {
		goto a6
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iT
	if iT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a6:
	if iR == 0 {
		goto aw
	}
	ae = iR
	goto i
c9:
	eU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = iK + 1
db:
	iL = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < iL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = iL + 1
dc:
	iM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iM {
		goto a7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iN
	if iN != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	cc = eU
	iO = c + 48
	eW = eV
	iP = 1
	goto da
c6:
	pQ = m.Env.PyObject_GetAttr(m, s, iU)
	a = m.M
	Q = pQ
	goto c7
c8:
	iW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	pR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pS = m.G22
	if pR == pS {
		goto dd
	}
	cd = Q
	i2 = c + 52
	eZ = 0
	i3 = -2147483648
de:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eZ
	i5 = Fn8274(m, cd, i2, i3, i4)
	a = m.M
	Fn8256(m, eZ)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i6 {
		goto a9
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i7
	if i7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a9:
	if i5 == 0 {
		goto ax
	}
	ae = i5
	goto i
dd:
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iY + 1
df:
	iZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < iZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = iZ + 1
dg:
	i0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i0 {
		goto ba
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i1
	if i1 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	cd = eX
	i2 = c + 48
	eZ = eY
	i3 = 1
	goto de
co:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto dh
	}
	pV = m.G17
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_GivenExceptionMatches(m, ja, pW)
	a = m.M
	if pX == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	jb = Fn8290(m, e0)
	a = m.M
	if jb == 0 {
		goto Q
	}
	R = jb
	goto aK
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = jc + 1
di:
	jd = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jd {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jd + 1
dj:
	je = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < je {
		goto bb
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jf
	if jf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	cf = e1
	a3 = e2
	jg = c + 48
	jh = 3
	goto cq
cr:
	jn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jn {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jn + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(dh)+20)) = e3
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = l1
	af = 0
	c4 = l3
	c5 = c
	c6 = dh
	c7 = ae
	c8 = af
	c9 = af
	da = af
	db = af
	dc = af
	dd = af
	de = af
	df = af
	goto z
cc:
	e4 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e4 == 0 {
		v = l3
		w = 920
		x = dg
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jq {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jq + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(e4)+16)) = l3
	p2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	jr = e4
	e5 = p2
	goto ce
cf:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		v = i
		w = 922
		x = b
		goto c
	}
	p3 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[355])))
	jt = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jt {
		di = e6
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jt + 1
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[355])))
	di = p5
dm:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p6 = m.G37
	if ju == p6 {
		goto dn
	}
	p7 = m.G32
	if ju != p7 {
		goto do
	}
dn:
	jv = 0
	jw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jw {
		n = l1
		e7 = jv
		dk = jv
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jw + 1
	jx = 0
	n = l1
	e7 = jx
	dk = jx
	goto L
do:
	dj = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if dj == 0 {
		S = 0
		bM = i
		bN = c
		bO = S
		bP = di
		bQ = b
		bR = S
		bS = 923
		bT = S
		bU = S
		bV = S
		bW = S
		bX = S
		bY = S
		bZ = e
		b0 = S
		goto g
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(p8)+112))
	if jy != 0 {
		n = dj
		e7 = -1
		dk = jy
		goto L
	}
	aC = 0
	dW = dj
	dX = di
	dY = 923
	dZ = aC
	d0 = aC
	d1 = aC
	d2 = aC
	d3 = aC
	d4 = aC
	d5 = aC
	goto m
bc:
	dI = i
	dJ = mO
	dK = n
	dL = y
	dM = b
	dN = mP
	dO = mQ
	dP = mR
	dQ = mS
	dR = mT
	dS = F
	dT = u
	dU = d
	dV = e
	goto K
U:
	mO = q
	mP = fC
	mQ = fD
	mR = 0
	mS = f
	mT = g
	goto bc
dp:
	mJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mJ {
		goto bd
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mK
	if mK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bd:
	rS = Fn8426(m)
	a = m.M
	if rS != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mI
	mL = m.G1
	if aN != 0 {
		goto dr
	}
	mM = 21106
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mL + mM
	rT = m.G26
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, mL+41674, c+32)
	a = m.M
dq:
	mN = 0
	bh = i
	bi = mN
	bj = n
	bk = y
	bl = b
	bm = dD
	bn = mN
	bo = f
	bp = g
	bq = F
	br = u
	bs = d
	bt = e
	bu = 0
	bv = aN
	goto f
be:
	ft = 0
	bh = i
	bi = ft
	bj = n
	bk = d
	bl = b
	bm = lK
	bn = ft
	bo = f
	bp = g
	bq = j
	br = lL
	bs = lM
	bt = e
	bu = lN
	bv = ft
	goto f
n:
	jH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jH {
		goto bf
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jI
	if jI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jJ {
		goto bg
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jK
	if jK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	qf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qf == 0 {
		goto dt
	}
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dl != 0 {
		goto du
	}
	o = 932
	p = 0
b:
	ly = m.G1
	Fn8287(m, ly+52840, o, ly+1665)
	a = m.M
	ao = i
	ap = c
	aq = 0
	ar = b
	as = p
	at = f
	au = g
	av = j
	aw = k
	ax = l
	ay = e
	goto e
b1:
	jF = m.T0[dk].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if jF != 0 {
		dB = U
		u = jF
		goto b3
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto n
	}
	qc = m.G27
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = Fn8311(m, jG, qd)
	a = m.M
	if qe != 0 {
		goto dv
	}
	lK = 923
	lL = k
	lM = l
	lN = 0
	goto be
az:
	*(*int32)(unsafe.Add(a, uint32(fa))) = jE + 1
	fb = fa
	goto aA
b2:
	if jB <= U {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n+16+U<<2)))
	jD = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jD {
		fb = e9
		goto aA
	}
	jE = jD
	fa = e9
	goto az
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
dt:
	jN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jN + 1
dw:
	qg = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[340])))
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jP == 0 {
		goto dx
	}
	qi = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l0, jO)
	a = m.M
	ag = qi
dy:
	if ag != 0 {
		goto dz
	}
	o = 936
	p = b
	goto b
du:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jL {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jL + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = l1
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jM {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jM + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = e
	ao = i
	ap = c
	aq = dl
	ar = b
	as = 0
	at = f
	au = g
	av = j
	aw = k
	ax = l
	ay = e
	goto e
dx:
	qj = m.Env.PyObject_GetAttr(m, l0, jO)
	a = m.M
	ag = qj
	goto dy
dz:
	jQ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[338])))
	fc = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[350])))
	ql = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, qk, fc, ql)
	a = m.M
	if ch == 0 {
		goto dC
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		aK = ch
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jR + 1
	aK = ch
bh:
	jU = 0
	jV = Fn8472(m, ag, aK)
	a = m.M
	if jU <= jV {
		goto dD
	}
	dx = aK
	dy = ag
	dz = 936
	dA = jU
V:
	dW = dx
	dX = dy
	dY = dz
	dZ = b
	d0 = f
	d1 = g
	d2 = j
	d3 = k
	d4 = l
	d5 = dA
	goto m
W:
	lx = 0
	cE = i
	cF = c
	cG = lx
	cH = fp
	cI = b
	cJ = lx
	cK = fq
	cL = b
	cM = f
	cN = g
	cO = j
	cP = k
	cQ = l
	cR = e
	cS = fr
	goto C
bi:
	fp = ag
	fq = 936
	fr = 0
	goto W
dC:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS == 0 {
		goto dE
	}
	qm = m.G17
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = m.Env.PyErr_GivenExceptionMatches(m, jS, qn)
	a = m.M
	if qo == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	jT = Fn8290(m, fc)
	a = m.M
	if jT == 0 {
		goto bi
	}
	aK = jT
	goto bh
bj:
	nb = i
	nc = lv
	nd = b
	ne = lw
	nf = b
	ng = f
	nh = g
	ni = j
	nj = k
	nk = l
	nl = e
	nm = 0
	goto ao
dD:
	jW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jW {
		goto bk
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jX
	if jX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	jY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jY {
		goto bl
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jZ
	if jZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	if jV == 0 {
		goto dF
	}
	dm = m.Env.PySet_New(m, b)
	a = m.M
	if dm != 0 {
		goto dG
	}
	o = 937
	p = b
	goto b
X:
	fE = i
	fF = fm
	fG = fn
	fH = b
	fI = fo
	fJ = b
	fK = f
	fL = g
	fM = j
	fN = k
	fO = l
	fP = e
	goto I
a:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw != 0 {
		goto dH
	}
	o = 953
	p = h
	goto b
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = al
	goto a
dF:
	qp = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[340])))
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if j3 == 0 {
		goto dI
	}
	qr = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, l0, j2)
	a = m.M
	ah = qr
dJ:
	if ah != 0 {
		goto dK
	}
	o = 938
	p = b
	goto b
dG:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j0 {
		h = dm
		goto a
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j1
	if j1 == 0 {
		al = dm
		goto d
	}
	h = dm
	goto a
dI:
	qs = m.Env.PyObject_GetAttr(m, l0, j2)
	a = m.M
	ah = qs
	goto dJ
dK:
	j4 = 938
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[352])))
	a4 = Fn8273(m, qu)
	a = m.M
	if a4 == 0 {
		lv = ah
		lw = j4
		goto bj
	}
	j5 = 0
	j6 = Fn8472(m, ah, a4)
	a = m.M
	if j6 < j5 {
		dx = ah
		dy = a4
		dz = j4
		dA = j5
		goto V
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j7 {
		goto bm
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j8
	if j8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	j9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bn:
	if j6 == 0 {
		goto dL
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qw = m.G48
	if qv != qw {
		goto dM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kb {
		h = b
		goto a
	}
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	fd = kc
	dn = b
dN:
	if 1073741823 < fd {
		h = dn
		goto a
	}
	ke = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	if ke == 0 {
		al = dn
		goto d
	}
	h = dn
	goto a
dL:
	qy = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[340])))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if kg == 0 {
		goto dO
	}
	qA = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l0, kf)
	a = m.M
	ai = qA
dP:
	if ai != 0 {
		goto dQ
	}
	o = 940
	p = b
	goto b
dM:
	kd = m.Env.PyFrozenSet_New(m, b)
	a = m.M
	if kd == 0 {
		o = 939
		p = b
		goto b
	}
	qx = *(*int32)(unsafe.Add(a, uint32(b)))
	fd = qx
	dn = kd
	goto dN
dO:
	qB = m.Env.PyObject_GetAttr(m, l0, kf)
	a = m.M
	ai = qB
	goto dP
dQ:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[348])))
	a5 = Fn8273(m, qD)
	a = m.M
	if a5 == 0 {
		fp = ai
		fq = 940
		fr = 0
		goto W
	}
	kh = 0
	ki = Fn8472(m, ai, a5)
	a = m.M
	if !(kh <= ki) {
		dx = a5
		dy = ai
		dz = 940
		dA = kh
		goto V
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kj {
		goto bo
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kk
	if kk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bo:
	kl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kl {
		goto bp
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = km
	if km != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bp:
	if ki == 0 {
		goto dR
	}
	do = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if do != 0 {
		goto dS
	}
	o = 941
	p = b
	goto b
dR:
	qE = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[340])))
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kq == 0 {
		goto dT
	}
	qG = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, l0, kp)
	a = m.M
	aj = qG
dU:
	if aj != 0 {
		goto dV
	}
	o = 942
	p = b
	goto b
dS:
	kn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kn {
		h = do
		goto a
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ko
	if ko == 0 {
		al = do
		goto d
	}
	h = do
	goto a
dT:
	qH = m.Env.PyObject_GetAttr(m, l0, kp)
	a = m.M
	aj = qH
	goto dU
dV:
	kr = 942
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[356])))
	a6 = Fn8273(m, qJ)
	a = m.M
	if a6 == 0 {
		lv = aj
		lw = kr
		goto bj
	}
	ks = 0
	kt = Fn8472(m, aj, a6)
	a = m.M
	if kt < ks {
		dx = aj
		dy = a6
		dz = kr
		dA = ks
		goto V
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ku {
		goto bq
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kv
	if kv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bq:
	kw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kw {
		goto br
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kx
	if kx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
br:
	if kt == 0 {
		goto dW
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[357])))
	V = Fn8273(m, qL)
	a = m.M
	if V != 0 {
		goto dX
	}
	o = 943
	p = b
	goto b
dW:
	qS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[340])))
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if kR == 0 {
		goto dY
	}
	qU = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, l0, kQ)
	a = m.M
	ak = qU
dZ:
	if ak != 0 {
		goto d0
	}
	o = 944
	p = b
	goto b
dX:
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[358])))
	qO = m.G5
	a7 = Fn8471(m, l1, qN, qO)
	a = m.M
	if a7 == 0 {
		fm = V
		fn = 0
		fo = 943
		goto X
	}
	qP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qQ = m.G22
	if qP == qQ {
		goto d1
	}
	a8 = V
	kC = -2147483647
	dp = 0
	kD = jA
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	qR = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[359])))
	if aL == 0 {
		kL = a8
		kM = dp
		kN = a7
		goto d3
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE + 1
d4:
	dq = m.Env.PyObject_Vectorcall(m, a8, kD, kC, aL)
	a = m.M
	Fn8256(m, dp)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kF {
		goto bs
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kG
	if kG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bs:
	kH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kH {
		goto bt
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kI
	if kI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bt:
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto bu
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bu:
	if dq != 0 {
		goto d5
	}
	fg = 0
	kL = fg
	kM = fg
	kN = fg
d3:
	dI = i
	dJ = kL
	dK = kM
	dL = 0
	dM = b
	dN = kN
	dO = 943
	dP = b
	dQ = f
	dR = g
	dS = j
	dT = k
	dU = l
	dV = e
	goto K
d1:
	fe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ky {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = ky + 1
d6:
	kz = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < kz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = kz + 1
d7:
	kA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kA {
		goto bv
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kB
	if kB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bv:
	a8 = fe
	kC = 2
	dp = ff
	kD = c + 48
	goto d2
d5:
	kO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kO {
		h = dq
		goto a
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kP
	if kP == 0 {
		al = dq
		goto d
	}
	h = dq
	goto a
dY:
	qV = m.Env.PyObject_GetAttr(m, l0, kQ)
	a = m.M
	ak = qV
	goto dZ
d0:
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[360])))
	a9 = Fn8273(m, qX)
	a = m.M
	if a9 == 0 {
		fp = ak
		fq = 944
		fr = 0
		goto W
	}
	kS = 0
	kT = Fn8472(m, ak, a9)
	a = m.M
	if !(kS <= kT) {
		fQ = i
		fR = a9
		fS = kS
		fT = ak
		fU = b
		fV = 944
		fW = b
		fX = f
		fY = g
		fZ = j
		f0 = k
		f1 = l
		f2 = e
		goto H
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kU {
		goto bw
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kV
	if kV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	kW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kW {
		goto bx
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kX
	if kX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bx:
	if kT == 0 {
		h = b
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+87)))
	if qY&4 == 0 {
		goto d8
	}
	dr = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if dr != 0 {
		goto d9
	}
	o = 946
	p = b
	goto b
d8:
	qZ = m.G47
	if fh == qZ {
		goto ea
	}
	q0 = m.G47
	q1 = m.Env.PyType_IsSubtype(m, fh, q0)
	a = m.M
	if q1 == 0 {
		goto eb
	}
ea:
	ds = m.Env.PySet_New(m, b)
	a = m.M
	if ds != 0 {
		goto ec
	}
	o = 948
	p = b
	goto b
d9:
	kY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kY {
		h = dr
		goto a
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	if kZ == 0 {
		al = dr
		goto d
	}
	h = dr
	goto a
eb:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[361])))
	ba = Fn8273(m, q3)
	a = m.M
	if ba != 0 {
		goto ed
	}
	o = 949
	p = b
	goto b
ec:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k0 {
		h = ds
		goto a
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k1
	if k1 == 0 {
		al = ds
		goto d
	}
	h = ds
	goto a
ed:
	k2 = 0
	k3 = m.Env.PyObject_IsInstance(m, l1, ba)
	a = m.M
	if k3 == -1 {
		fm = ba
		fn = k2
		fo = 949
		goto X
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k4 {
		goto by
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k5
	if k5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
by:
	if k3 == 0 {
		goto ee
	}
	dt = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if dt != 0 {
		goto ef
	}
	o = 950
	p = b
	goto b
ee:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[357])))
	bb = Fn8273(m, q5)
	a = m.M
	if bb != 0 {
		goto eg
	}
	o = 951
	p = b
	goto b
ef:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k6 {
		h = dt
		goto a
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	if k7 == 0 {
		al = dt
		goto d
	}
	h = dt
	goto a
eg:
	k8 = m.Env.PyObject_IsInstance(m, l1, bb)
	a = m.M
	if k8 == -1 {
		fm = bb
		fn = k2
		fo = 951
		goto X
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k9 {
		goto bz
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = la
	if la != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bz:
	if k8 == 0 {
		h = b
		goto a
	}
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[357])))
	W = Fn8273(m, q7)
	a = m.M
	if W == 0 {
		o = 952
		p = b
		goto b
	}
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[358])))
	ra = m.G5
	bc = Fn8471(m, l1, q9, ra)
	a = m.M
	if bc == 0 {
		ci = 0
		co = i
		cp = ci
		cq = ci
		cr = ci
		cs = b
		ct = ci
		cu = 952
		cv = b
		cw = f
		cx = g
		cy = j
		cz = k
		cA = l
		cB = e
		cC = ci
		cD = W
		goto D
	}
	rb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rc = m.G22
	if rb == rc {
		goto eh
	}
	lf = -2147483647
	du = 0
	bd = W
	lg = jA
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	rd = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[359])))
	if aM == 0 {
		lo = du
		lp = bc
		lq = bd
		goto ej
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lh {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = lh + 1
ek:
	dv = m.Env.PyObject_Vectorcall(m, bd, lg, lf, aM)
	a = m.M
	Fn8256(m, du)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < li {
		goto bA
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lj
	if lj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bA:
	lk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lk {
		goto bB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ll
	if ll != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	lm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lm {
		goto bC
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ln
	if ln != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bC:
	if dv != 0 {
		goto el
	}
	fk = 0
	lo = fk
	lp = fk
	lq = fk
ej:
	fl = 0
	gn = i
	gp = fl
	gq = fl
	gr = lo
	gs = b
	gt = lp
	gu = 952
	gv = b
	gw = f
	gx = g
	gy = j
	gz = k
	gA = l
	gB = e
	gC = fl
	gD = lq
	goto ak
eh:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lb {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lb + 1
em:
	lc = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lc {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = lc + 1
en:
	ld = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ld {
		goto bD
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = le
	if le != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bD:
	lf = 2
	du = fj
	bd = fi
	lg = c + 48
	goto ei
el:
	lr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lr {
		h = dv
		goto a
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ls
	if ls != 0 {
		h = dv
		goto a
	}
	al = dv
	goto d
dH:
	lt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lt {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lt + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = h
	re = m.G5
	lu = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < lu {
		goto ep
	}
	rf = m.G5
	*(*int32)(unsafe.Add(a, uint32(rf))) = lu + 1
ep:
	rg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = rg
	ep = i
	eq = c
	er = dw
	es = b
	et = h
	eu = f
	ev = g
	ew = j
	ex = k
	ey = l
	ez = e
	goto bX
j:
	if bf != 0 {
		y = bf
		goto aB
	}
	lK = 923
	lL = u
	lM = d
	lN = 0
	goto be
eq:
	lI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lG != 0 {
		goto er
	}
	lJ = lI
es:
	rr = m.Env.PyLong_FromLong(m, lJ+1)
	a = m.M
	bf = rr
	goto j
b5:
	ro = m.G23
	if lE != ro {
		goto et
	}
	rY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	rp = m.Env.PyFloat_FromDouble(m, base.F64_add(rY, float64(1)))
	a = m.M
	bf = rp
	goto j
b6:
	lG = fs & 2
	lH = int32(uint32(fs) >> 3)
	if lH == 1 {
		goto eq
	}
	if lH != 2 {
		goto eu
	}
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	oo = rW<<30 | rX
	if lG != 0 {
		goto ev
	}
	op = oo
ew:
	rj = m.Env.PyLong_FromLongLong(m, op+1)
	a = m.M
	bf = rj
	goto j
eu:
	rk = m.G24
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+48))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	bf = rn
	goto j
ev:
	op = 0 - oo
	goto ew
et:
	rq = m.Env.PyNumber_Add(m, d, be)
	a = m.M
	bf = rq
	goto j
er:
	lJ = 0 - lI
	goto es
b7:
	lS = 0
	ru = m.Env.PyList_Append(m, C, d)
	a = m.M
	if lS <= ru {
		goto b9
	}
	lT = 0
	bh = i
	bi = C
	bj = n
	bk = y
	bl = b
	bm = lQ
	bn = lS
	bo = f
	bp = g
	bq = j
	br = u
	bs = d
	bt = e
	bu = lT
	bv = lT
	goto f
cb:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rx = m.G32
	if l6 == rx {
		goto ex
	}
	ry = m.G37
	if l6 != ry {
		goto ey
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l7 != 2 {
		cj = l7
		goto bE
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < l9 {
		ma = l8
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = l9 + 1
	rz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ma = rz
ez:
	fv = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fv)))
	if mb <= 1073741823 {
		fy = fv
		mi = mb
		mj = dE
		goto bF
	}
	ck = fv
	cl = dE
bG:
	mk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mk {
		r = ck
		A = cl
		goto p
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ml
	if ml == 0 {
		mt = q
		mu = ck
		mv = cl
		goto bH
	}
	r = ck
	A = cl
p:
	if g == 0 {
		goto Y
	}
	mw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mw {
		goto Y
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mx
	if mx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if f == 0 {
		goto Z
	}
	my = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < my {
		goto Z
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mz
	if mz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	rK = m.G12
	if r == rK {
		goto bI
	}
	rL = m.G11
	if r == rL {
		goto bI
	}
	rM = m.G5
	if r != rM {
		goto eA
	}
bI:
	rN = m.G12
	mC = base.B2i32(r == rN)
eB:
	if mC == 0 {
		goto eC
	}
	mD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mD <= dG {
		goto bJ
	}
	if dG <= mD>>1 {
		goto bJ
	}
	mE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = mE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dG + 1
	rO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rO+dG<<2))) = r
eE:
	aD = y
	aE = dB
	aF = r
	aG = A
	aH = F
	aI = u
	aJ = d
	d = aD
	U = aE
	f = aF
	g = aG
	j = aH
	k = aI
	l = aJ
	goto M
bK:
	goto dp
bH:
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
	r = mu
	A = mv
	goto p
ey:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto eF
	}
	mm = 0
	bh = i
	bi = q
	bj = n
	bk = y
	bl = b
	bm = dD
	bn = mm
	bo = f
	bp = g
	bq = F
	br = u
	bs = d
	bt = e
	bu = dC
	bv = mm
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(fy))) = mi + 1
	ck = fy
	cl = mj
	goto bG
eG:
	dF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = mg + 1
eH:
	fx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741824 <= mh {
		ck = fx
		cl = dF
		goto bG
	}
	fy = fx
	mi = mh
	mj = dF
	goto bF
bE:
	if cj < 3 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	rA = m.G1
	rB = m.G26
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+104471, c)
	a = m.M
	fC = 0
	fD = 925
	goto U
ex:
	mc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mc == 2 {
		goto eG
	}
	cj = mc
	goto bE
eI:
	fw = 0
	md = 925
	if cj < fw {
		fC = fw
		fD = md
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cj
	me = m.G1
	if cj == 1 {
		goto eJ
	}
	mf = 21106
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = me + mf
	rE = m.G26
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, me+41674, c+16)
	a = m.M
	fC = fw
	fD = md
	goto U
eJ:
	mf = 104795
	goto eK
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mn {
		goto bL
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mo
	if mo != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	rH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(rH)+112))
	aN = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aN == 0 {
		mI = 0
		goto bK
	}
	cm = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cm == 0 {
		mI = 1
		goto bK
	}
	mp = 0
	rI = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	rJ = Fn8424(m, rI)
	a = m.M
	if !(mp <= rJ) {
		mq = 0
		f7 = i
		f8 = mq
		cn = n
		f9 = y
		ga = b
		gb = cm
		gc = dD
		gd = mq
		ge = f
		gf = g
		gg = F
		gh = u
		gi = d
		gj = e
		gk = mp
		gl = aN
		gm = z
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mr {
		r = cm
		A = aN
		goto p
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ms
	if ms != 0 {
		r = cm
		A = aN
		goto p
	}
	mt = z
	mu = cm
	mv = aN
	goto bH
aa:
	mH = 0
	mO = mH
	mP = fA
	mQ = fB
	mR = mH
	mS = r
	mT = A
	goto bc
eA:
	mA = 0
	mB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if mA <= mB {
		mC = mB
		goto eB
	}
	fA = mA
	fB = 926
	goto aa
eC:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mF <= dH {
		goto bM
	}
	if dH <= mF>>1 {
		goto bM
	}
	mG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mG {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = mG + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(rQ+dH<<2))) = A
	goto eE
bJ:
	rP = m.Env.PyList_Append(m, e, r)
	a = m.M
	if rP != -1 {
		aD = y
		aE = dB
		aF = r
		aG = A
		aH = F
		aI = u
		aJ = d
		d = aD
		U = aE
		f = aF
		g = aG
		j = aH
		k = aI
		l = aJ
		goto M
	}
	fA = 0
	fB = 927
	goto aa
bM:
	rR = m.Env.PyList_Append(m, b, A)
	a = m.M
	if rR != -1 {
		aD = y
		aE = dB
		aF = r
		aG = A
		aH = F
		aI = u
		aJ = d
		d = aD
		U = aE
		f = aF
		g = aG
		j = aH
		k = aI
		l = aJ
		goto M
	}
	fA = 0
	fB = 929
	goto aa
dr:
	mM = 104795
	goto ds
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, lb, b, cs, bo, ea, ct, eb, cu, ec, cv, ed, cw, ee, cx, ef int32
	var cy, lc, ld, cz, eg, cA, eh, cB, ei, cC, ej, cD, ek, bp, le, lf int32
	var lg, cE, lh, li, el, cF, em, cG, lj, en, eo, cH, aE, aF, lk, ll int32
	var lm, ln, ep, bq, br, bs, g, c, cI, lo, eq, lp, er, lq, lr, C int32
	var es, ls, lt, lu, lv, D, et, eu, ev, ew, ex, lw, ey, lx, ez, ly int32
	var lz, an, eA, eB, lA, eC, lB, lC, eD, cJ, eE, eF, bt, d, lD, eG int32
	var lE, eH, lF, lG, V, ae, lH, eI, lI, eJ, lJ, lK, E, eK, eL, lL int32
	var lM, lN, lO, eM, eN, eO, eP, eQ, aU, eR, eS, lP, cK, lQ, bu, eT int32
	var eU, lR, lS, lT, eV, eW, eX, lU, eY, lV, eZ, lW, lX, ao, e0, aV int32
	var lY, lZ, cL, e1, e2, e3, e4, w, e5, l4, cM, l5, aW, e6, e7, l6 int32
	var l7, l8, e8, N, l9, e9, ma, fa, mb, mc, aG, cN, md, me, cO, cP int32
	var fb, fc, fd, fe, ff, aH, fg, aX, fh, aY, fi, fj, fk, fl, fm, fn int32
	var ap, mf, mg, mh, bv, bw, fo, fp, fq, fr, fs, aI, aZ, ft, fu, O int32
	var fv, fw, fx, fy, fz, fA, cQ, mi, mj, mk, ml, fB, fC, fD, fE, fF int32
	var a0, mm, fG, mn, fH, mo, mp, s, bx, by, fI, mq, mr, fJ, fK, fL int32
	var bz, ms, fM, mt, cR, bA, bB, bC, fN, bD, af, a1, fO, fP, aq, ar int32
	var mu, mv, fQ, mw, cS, fR, cT, fS, fT, cU, cV, fU, cW, fV, mx, my int32
	var mz, cX, fW, fX, mA, fY, mB, fZ, mC, mD, x, bE, bF, f0, mE, mF int32
	var f1, f2, f3, bG, mG, f4, bH, mH, bI, cY, bJ, bK, f5, f, bL, a2 int32
	var cZ, t, W, X, F, mI, mJ, f6, mK, c0, f7, c1, f8, f9, c2, bM int32
	var c3, ga, mL, mM, mN, gb, gc, e, aJ, gd, ge, ag, mO, c4, as, mP int32
	var gf, c5, gg, c6, gh, mQ, P, u, v, mR, gi, mS, gj, mT, mU, ah int32
	var gk, gl, gm, gn, a3, gp, mV, gq, mW, mX, gr, gs, gt, bN, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, c7, mY, aK, mZ int32
	var m0, m1, m2, c8, m3, G, m4, m5, Y, m6, gI, m7, gJ, m8, m9, aL int32
	var na, nb, c9, da, gK, gL, gM, gN, gO, a4, db, gP, a5, gQ, gR, gS int32
	var gT, nc, nd, dc, dd, gU, gV, gW, gX, de, gY, gZ, a6, Q, g0, g1 int32
	var g2, g3, g4, ne, nf, ng, nh, g5, g6, g7, g8, g9, ha, ni, at, hb int32
	var nj, nk, h, hc, hd, he, hf, hg, hh, hi, hj, df, dg, dh, di, hk int32
	var hl, nl, nm, hm, hn, bO, ho, nn, hp, dj, hq, hr, a7, no, np, nq int32
	var nr, dk, hs, ht, hu, ns, nt, nu, bP, hv, dl, hw, dm, hx, hy, a8 int32
	var a9, hz, hA, y, hB, hC, nv, dn, au, ba, hD, nw, nx, hE, hF, hG int32
	var hH, hI, z, R, ny, nz, nA, nB, hJ, hK, hL, hM, hN, nC, do, nD int32
	var nE, bQ, hO, nF, hP, nG, nH, dp, hQ, hR, dq, hS, hT, dr, hU, hV int32
	var hW, hX, hY, hZ, bR, h0, h1, h2, nI, h3, h4, nJ, nK, nL, ds, dt int32
	var h5, h6, h7, h8, h9, du, dv, dw, ia, ib, ic, id, ie, ig, dx, dy int32
	var dz, dA, dB, dC, dD, dE, bb, ih, ii, ij, ik, il, im, in, io, av int32
	var ip, iq, ir, nM, is, nN, it, nO, nP, aw, nQ, iu, nR, iv, nS, nT int32
	var aM, iw, ix, iy, iz, iA, bS, iB, nU, iC, nV, nW, dF, iD, iE, dG int32
	var iF, iG, ax, ai, aj, ak, nX, iH, nY, iI, nZ, n0, j, bT, bU, iJ int32
	var n1, n2, iK, iL, iM, bV, n3, iN, n4, bW, dH, bX, bY, iO, bZ, b0 int32
	var bc, Z, al, ay, aa, ab, n5, n6, iP, n7, dI, iQ, dJ, iR, iS, dK int32
	var dL, iT, iU, n8, n9, oa, iV, iW, bd, iX, iY, ac, iZ, i0, i1, i2 int32
	var ob, aN, oc, am, i3, od, oe, i, i4, i5, i6, i7, i8, of, og, i9 int32
	var ja, b1, jb, oh, jc, dM, jd, je, be, oi, oj, ok, ol, dN, jf, jg int32
	var jh, om, on, oo, bf, ji, dO, jj, bg, jk, jl, A, jm, jn, op, dP int32
	var aO, jo, jp, oq, or, jq, jr, js, jt, ju, S, jv, jw, jx, B, jy int32
	var jz, os, ot, ou, ov, jA, jB, jC, jD, b2, jE, ow, ox, b3, jF, oy int32
	var jG, oz, oA, dQ, jH, jI, dR, dS, bh, oB, jJ, jK, jL, jM, oC, jN int32
	var jO, oD, oE, oF, dT, dU, jP, jQ, jR, jS, jT, jU, dV, dW, b4, jV int32
	var jW, jX, jY, jZ, j0, j1, dX, dY, dZ, d0, d1, d2, b5, d3, d4, d5 int32
	var d6, d7, bi, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, T, U, d8 int32
	var kc, kd, ke, kf, kg, bj, b6, b7, bk, kh, ki, kj, kk, kl, km, kn int32
	var b8, k, H, I, J, K, L, l, n, o, p, q, b9, ko, kp, ca int32
	var kq, kr, cb, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, aP, aQ, aR, aS, aT, cc, cd, ce, cf, cg, kH, kI, az, aA int32
	var aB, aC, aD, kJ, kK, kL, kM, kN, kO, r, ad, ch, kP, kQ, ci, kR int32
	var kS, cj, kT, kU, ck, kV, kW, cl, kX, kY, bl, cm, oG, oH, oI, cn int32
	var kZ, k0, co, k1, k2, cp, k3, k4, cq, k5, k6, cr, k7, k8, k9, bm int32
	var bn int32
	var la, oJ, oK, oL int64
	_, _, _, _, _, _, _, _ = lg, nr, nu, nL, ol, oo, oF, oI
	d9 = 0
	lb = m.G0
	b = lb - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	la = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = la
	cs = m.G1
	oJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oL
	if l3 == d9 {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto g
	}
	if bo == 0 {
		goto ai
	}
	ea = l1 + l2<<2
	switch l2 {
	case 0:
		goto bI
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto bJ
	default:
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp + 37246
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 21106
	le = m.G13
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, bp+104387, b+96)
	a = m.M
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if co == 0 {
		goto r
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k1 {
		goto r
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k2
	if k2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cp == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cq == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cr == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
u:
	k9 = m.G1
	Fn8287(m, k9+37216, 1053, k9+1665)
	a = m.M
	bm = b
	bn = 0
i:
	m.G0 = bm + 240
	return bn
g:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cn == 0 {
		goto h
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kZ {
		goto h
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k0
	if k0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 5
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm + 37246
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm + 21106
	oG = m.G13
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, cm+104387, b+128)
	a = m.M
	goto g
bL:
	bl = aF + 2
	goto c
bM:
	bl = aF + 3
	goto c
j:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	g = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cI
	lo = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[365])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if er == cI {
		goto bN
	}
	lq = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	C = lq
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
	es = 1056
	if C != 0 {
		goto bP
	}
	b6 = es
	b7 = 0
v:
	bk = 0
	kh = bk
	ki = b6
	kj = b7
	kk = bk
	kl = bk
	km = bk
	kn = bk
bQ:
	b8 = 0
	k = kh
	H = b8
	I = b8
	J = b8
	K = b8
	L = ki
	l = kj
	n = kk
	o = kl
	p = km
	q = kn
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b9 == 0 {
		goto w
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ko {
		goto w
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kp
	if kp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ca == 0 {
		goto x
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kq {
		goto x
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kr
	if kr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cb == 0 {
		goto y
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ks {
		goto y
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kt
	if kt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ku {
		goto z
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kv
	if kv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	kw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kw {
		goto A
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kx
	if kx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	ky = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ky {
		goto B
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kz
	if kz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	kA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kA {
		goto C
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kB
	if kB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	kC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kC {
		goto D
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kD
	if kD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kE {
		goto E
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kF
	if kF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	kG = m.G1
	Fn8287(m, kG+37216, L, kG+1665)
	a = m.M
	aP = H
	aQ = I
	aR = J
	aS = K
	aT = 0
k:
	if aR == 0 {
		az = aP
		aA = b
		aB = aQ
		aC = aS
		aD = aT
		goto F
	}
	cc = aP
	cd = aQ
	ce = aR
	cf = aS
	cg = aT
bR:
	kH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kH {
		az = cc
		aA = b
		aB = cd
		aC = cf
		aD = cg
		goto F
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kI
	if kI != 0 {
		az = cc
		aA = b
		aB = cd
		aC = cf
		aD = cg
		goto F
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	az = cc
	aA = b
	aB = cd
	aC = cf
	aD = cg
F:
	if aB == 0 {
		goto G
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kJ {
		goto G
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kK
	if kK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	if aC == 0 {
		goto H
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kL {
		goto H
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kM
	if kM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	if az == 0 {
		r = aA
		ad = aD
		goto d
	}
	kN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kN {
		r = aA
		ad = aD
		goto d
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kO
	if kO != 0 {
		r = aA
		ad = aD
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	r = aA
	ad = aD
d:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if ch == 0 {
		goto I
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kP {
		goto I
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kQ
	if kQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ci == 0 {
		goto J
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kR {
		goto J
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kS
	if kS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if cj == 0 {
		goto K
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kT {
		goto K
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kU
	if kU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if ck == 0 {
		goto L
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kV {
		goto L
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kW
	if kW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if cl == 0 {
		bm = r
		bn = ad
		goto i
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kX {
		bm = r
		bn = ad
		goto i
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kY
	if kY != 0 {
		bm = r
		bn = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bm = r
	bn = ad
	goto i
an:
	el = (1 - l2) & 3
	if el == 0 {
		cH = l2
		goto bS
	}
	cF = b + 160 + l2<<2
	em = el
	cG = l2
bT:
	lj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if lj == 0 {
		bl = cG
		goto c
	}
	en = cG + 1
	eo = em + -1
	if eo != 0 {
		cF = cF + 4
		em = eo
		cG = en
		goto bT
	}
	cH = en
bS:
	if uint32(l2+-2) < 3 {
		goto j
	}
	aE = b + 160 + cH<<2
	aF = cH
bU:
	lk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if lk == 0 {
		bl = aF
		goto c
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ll != 0 {
		goto bV
	}
	bl = aF + 1
	goto c
bI:
	cE = 0
	lh = m.G1
	li = Fn8405(m, l3, ea, b+192, cE, b+160, l2, bo, lh+37246, cE)
	a = m.M
	if li < cE {
		goto g
	}
	goto an
ai:
	if l2 != 5 {
		goto bK
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eg + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eh {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eh + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ei {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ei + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ej {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ej + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	goto j
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ef + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = 0
	lc = m.G1
	ld = Fn8405(m, l3, ea, b+192, cy, b+160, l2, bo, lc+37246, cy)
	a = m.M
	if ld < cy {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto an
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ee + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	goto aj
al:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ed {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ed + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	goto ak
am:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ec {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ec + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	goto al
bJ:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eb + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	goto am
bV:
	lm = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if lm == 0 {
		goto bL
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if ln == 0 {
		goto bM
	}
	ep = aF + 4
	if ep != 5 {
		aE = aE + 16
		aF = ep
		goto bU
	}
	goto j
bN:
	lr = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	C = lr
	goto bO
bP:
	ls = m.G12
	if C == ls {
		goto ao
	}
	lt = m.G11
	if C == lt {
		goto ao
	}
	lu = m.G5
	if C != lu {
		goto b6
	}
ao:
	lv = m.G12
	eu = base.B2i32(C == lv)
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		goto ap
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ex
	if eu == ex {
		goto b8
	}
	lw = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[366])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if ez == 0 {
		goto b9
	}
	ly = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	an = ly
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	if an != 0 {
		goto cb
	}
	b6 = 1057
	b7 = 0
	goto v
b6:
	D = 0
	et = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if et < D {
		k = D
		H = D
		I = D
		J = D
		K = D
		L = es
		l = D
		n = D
		o = D
		p = D
		q = D
		goto a
	}
	eu = et
	goto b7
aq:
	bj = 0
	k = bj
	H = bj
	I = bj
	J = d
	K = bj
	L = kc
	l = kd
	n = ke
	o = kf
	p = kg
	q = bj
	goto a
b:
	d8 = 0
	kc = T
	kd = U
	ke = d8
	kf = d8
	kg = d8
	goto aq
l:
	T = ae
	U = 0
	goto b
ar:
	k = j2
	H = ka
	I = j3
	J = d
	K = kb
	L = j4
	l = j5
	n = j6
	o = j7
	p = j8
	q = j9
	goto a
M:
	bi = 0
	j2 = bi
	j3 = d3
	j4 = d4
	j5 = d5
	j6 = bi
	j7 = bi
	j8 = bi
	j9 = bi
	ka = d6
	kb = d7
	goto ar
N:
	b5 = 0
	j2 = dX
	j3 = dY
	j4 = dZ
	j5 = d0
	j6 = b5
	j7 = b5
	j8 = b5
	j9 = b5
	ka = d1
	kb = d2
	goto ar
e:
	nX = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[365])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iI == 0 {
		goto cc
	}
	nZ = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, c, iH)
	a = m.M
	j = nZ
cd:
	bT = 0
	bU = 1090
	if j == bT {
		d3 = ai
		d4 = bU
		d5 = bT
		d6 = aj
		d7 = ak
		goto M
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n1 = m.G37
	if iJ == n1 {
		goto ce
	}
	n2 = m.G32
	if iJ != n2 {
		goto cf
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	iK = *(*int32)(unsafe.Add(a, uint32(j)))
	if iK <= 1073741823 {
		goto cg
	}
	bZ = j
	b0 = 0
	bc = 0
O:
	Z = bZ
	al = ai
	ay = b0
	aa = aj
	ab = ak
ch:
	if bc != 0 {
		goto ci
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n6 = m.G37
	iP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if n5 != n6 {
		goto cj
	}
	if iP <= ay {
		goto m
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(n7+ay<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if iQ < 1073741824 {
		iS = iQ
		dK = dI
		goto as
	}
	dL = dI
at:
	ac = dL
	iZ = ay + 1
ck:
	if al == 0 {
		goto P
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto P
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i2 {
		aN = ac
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = i2 + 1
	ob = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aN = ob
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aN
	oc = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
	if am == 0 {
		goto cm
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
cn:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[368])))
	i = m.Env.PyObject_VectorcallMethod(m, oe, b+192, int32(-2147483645), am)
	a = m.M
	if aN == 0 {
		goto Q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < i4 {
		goto Q
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i5
	if i5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i6 {
		goto au
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i7
	if i7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	if i != 0 {
		goto co
	}
cm:
	dT = 0
av:
	dU = 0
	jP = 1091
	jQ = dT
	jR = dU
	jS = dU
	jT = dU
cp:
	jU = 0
	jV = jU
	jW = jP
	jX = jQ
	jY = jR
	jZ = jS
	j0 = jT
	j1 = jU
cq:
	k = jV
	H = aa
	I = ac
	J = d
	K = ab
	L = jW
	l = jX
	n = jY
	o = jZ
	p = j0
	q = j1
	goto a
aw:
	e5 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[338])))
	cM = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[369])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, l4, cM, l5)
	a = m.M
	if aW == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		N = aW
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = e6 + 1
	N = aW
ax:
	l9 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[370])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if fa == 0 {
		goto cs
	}
	mb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	aG = mb
ct:
	if aG != 0 {
		goto cu
	}
	cN = 0
	kc = ae
	kd = cN
	ke = cN
	kf = cN
	kg = N
	goto aq
b8:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
cv:
	lU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[371])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eZ == 0 {
		goto cw
	}
	lW = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, c, eY)
	a = m.M
	ao = lW
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ao
	e0 = 1098
	if ao != 0 {
		goto cy
	}
	aV = 0
	kh = c
	ki = e0
	kj = aV
	kk = aV
	kl = aV
	km = aV
	kn = aV
	goto bQ
b9:
	lz = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	an = lz
	goto ca
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	lA = m.G5
	if an == lA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	eD = 0
	cJ = m.Env.PyObject_VectorcallMethod(m, lC, b+192, int32(-2147483643), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cJ
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if cJ != 0 {
		r = b
		ad = cJ
		goto d
	}
	b6 = 1058
	b7 = eD
	goto v
cz:
	bt = 0
	d = m.Env.PyList_New(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	if d == 0 {
		b6 = 1060
		b7 = bt
		goto v
	}
	lD = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[373])))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if eH == 0 {
		goto cB
	}
	lF = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	V = lF
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	ae = 1062
	if V == 0 {
		T = ae
		U = bt
		goto b
	}
	lH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[374])))
	lI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if eJ == 0 {
		goto cD
	}
	lJ = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, V, eI)
	a = m.M
	E = lJ
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
	if E == 0 {
		T = ae
		U = bt
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lL = m.G12
	if E == lL {
		goto aB
	}
	lM = m.G11
	if E == lM {
		goto aB
	}
	lN = m.G5
	if E != lN {
		goto cF
	}
aB:
	lO = m.G12
	eO = base.B2i32(E == lO)
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	if eO == aU {
		ai = aU
		aj = aU
		ak = aU
		goto e
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eR
	eS = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[338])))
	cK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[375])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cK, lQ)
	a = m.M
	if bu == eR {
		goto cH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eT {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eT + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bu
	goto aw
cB:
	lG = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	V = lG
	goto cC
cD:
	lK = m.Env.PyObject_GetAttr(m, V, eI)
	a = m.M
	E = lK
	goto cE
cF:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if eN < eM {
		T = ae
		U = eM
		goto b
	}
	eO = eN
	goto cG
cH:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aD
	}
	lR = m.G17
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, eU, lS)
	a = m.M
	if lT != 0 {
		goto cJ
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eV
	T = ae
	U = eV
	goto b
aD:
	eW = Fn8290(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eW
	if eW != 0 {
		goto aw
	}
	goto l
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cw:
	lX = m.Env.PyObject_GetAttr(m, c, eY)
	a = m.M
	ao = lX
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	cL = m.Env.PyObject_VectorcallMethod(m, lZ, b+192, int32(-2147483642), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cL
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto aE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e3 {
		goto aF
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e4
	if e4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
	if cL == w {
		k = w
		H = w
		I = w
		J = w
		K = w
		L = e0
		l = w
		n = w
		o = w
		p = w
		q = w
		goto a
	}
	r = b
	ad = cL
	goto d
cr:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	l6 = m.G17
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, e7, l7)
	a = m.M
	if l8 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn8290(m, cM)
	a = m.M
	if e8 == 0 {
		goto l
	}
	N = e8
	goto ax
cs:
	mc = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	aG = mc
	goto ct
cu:
	md = *(*int32)(unsafe.Add(a, uint32(N)+4))
	me = m.G22
	if md == me {
		goto cL
	}
	ff = b + 196
	aH = 0
	fg = -2147483647
	aX = N
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	fh = 0
	aY = Fn8274(m, aX, ff, fg, fh)
	a = m.M
	if aH == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aG:
	fm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	if aY == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mg = m.G22
	if mf == mg {
		goto cN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fs = b + 196
	aI = mh
	aZ = ap
	ft = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	fu = 0
	O = Fn8274(m, aZ, fs, ft, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = O
	if aI == fu {
		goto S
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		goto S
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	if fw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aJ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ
	if O == cQ {
		T = ae
		U = cQ
		goto b
	}
	mi = m.G12
	if O == mi {
		goto aK
	}
	mj = m.G11
	if O == mj {
		goto aK
	}
	mk = m.G5
	if O != mk {
		goto cP
	}
aK:
	ml = m.G12
	fD = base.B2i32(O == ml)
cQ:
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	if fD == a0 {
		ai = a0
		aj = a0
		ak = a0
		goto e
	}
	mm = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[365])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if fH == 0 {
		goto cR
	}
	mo = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	s = mo
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s
	bx = 0
	by = 1065
	if s == bx {
		T = by
		U = bx
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mq = m.G37
	if fI == mq {
		goto cT
	}
	mr = m.G32
	if fI != mr {
		goto cU
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if fJ <= 1073741823 {
		goto cV
	}
	bD = 0
	af = s
	a1 = 0
T:
	fO = b + 196
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fP
	aq = fP
	ar = bD
cW:
	if a1 != 0 {
		goto cX
	}
	mu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mv = m.G37
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if mu != mv {
		goto cY
	}
	if fQ <= ar {
		goto aM
	}
	mw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(mw+ar<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if fR < 1073741824 {
		fT = fR
		cU = cS
		goto aN
	}
	cV = cS
aO:
	av = cV
	ip = ar + 1
cZ:
	if aq == 0 {
		goto U
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iq {
		goto U
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ir
	if ir != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	nM = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[377])))
	nN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	it = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if it == 0 {
		goto c0
	}
	nO = m.T0[it].(func(*base.Module, int32, int32) int32)(m, g, is)
	a = m.M
	aw = nO
c1:
	if aw == 0 {
		goto aP
	}
	nQ = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[378])))
	nR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if iv == 0 {
		goto c2
	}
	nS = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, av, iu)
	a = m.M
	aM = nS
c3:
	if aM == 0 {
		goto aP
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	iy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	if aw != aM {
		aq = av
		ar = ip
		goto cW
	}
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iA
	bS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bS != 0 {
		goto c4
	}
	iF = 1067
	iG = iA
c5:
	ax = 0
	k = ax
	H = ax
	I = av
	J = d
	K = ax
	L = iF
	l = iG
	n = ax
	o = ax
	p = ax
	q = ax
	goto a
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb + 1
c6:
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fc {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fc + 1
c7:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	ff = b + 192
	aH = cP
	fg = 2
	aX = cO
	goto cM
cN:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fo + 1
c8:
	fp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fp {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fp + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aT:
	fs = b + 192
	aI = bv
	aZ = bw
	ft = 2
	goto cO
cP:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fC < fB {
		T = ae
		U = fB
		goto b
	}
	fD = fC
	goto cQ
cR:
	mp = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	s = mp
	goto cS
aU:
	if 1073741823 < cR {
		bD = bA
		af = bB
		a1 = bC
		goto T
	}
	fN = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		bD = bA
		af = bB
		a1 = bC
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bD = bA
	af = bB
	a1 = bC
	goto T
cU:
	bz = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bz
	if bz == 0 {
		T = by
		U = bx
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ms)+112))
	if fM == 0 {
		T = by
		U = bx
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = mt
	bA = -1
	bB = bz
	bC = fM
	goto aU
cV:
	fK = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fK
	fL = 0
	cR = fK
	bA = fL
	bB = s
	bC = fL
	goto aU
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aw
	iF = 1066
	iG = 0
	goto c5
aV:
	io = 0
	k = ih
	H = io
	I = aq
	J = d
	K = io
	L = ii
	l = ij
	n = ik
	o = il
	p = im
	q = in
	goto a
V:
	bb = 0
	ih = bb
	ii = dD
	ij = dE
	ik = bb
	il = bb
	im = bb
	in = bb
	goto aV
W:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fW = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fW {
		goto aW
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fX
	if fX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aW:
	mA = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[365])))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if fZ == 0 {
		goto da
	}
	mC = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	x = mC
db:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	bE = 0
	bF = 1070
	if x == bE {
		dD = bF
		dE = bE
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mE = m.G37
	if f0 == mE {
		goto dc
	}
	mF = m.G32
	if f0 != mF {
		goto dd
	}
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if f1 <= 1073741823 {
		goto de
	}
	f = x
	bL = 0
	a2 = 0
X:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cZ
	t = aq
	W = cZ
	X = cZ
	F = bL
f:
	if a2 != 0 {
		goto df
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mJ = m.G37
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if mI != mJ {
		goto dg
	}
	if f6 <= F {
		goto n
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(mK+F<<2)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if f7 < 1073741824 {
		f9 = f7
		c2 = c0
		goto aX
	}
	bM = c0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	e = bM
	aJ = F + 1
dh:
	if t == 0 {
		goto Y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gd {
		goto Y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ge
	if ge != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	c4 = mO
di:
	as = *(*int32)(unsafe.Add(a, uint32(c4)))
	if as == 0 {
		goto dj
	}
	mP = m.G5
	if as != mP {
		goto dk
	}
dj:
	gf = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if gf != 0 {
		c4 = gf
		goto di
	}
	c5 = 0
	P = c5
	u = c5
	v = c5
dl:
	mR = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[378])))
	mS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gj == 0 {
		goto dm
	}
	mT = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, e, gi)
	a = m.M
	ah = mT
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ah
	if ah != 0 {
		goto do
	}
	gG = 0
dp:
	gH = gG
	c7 = 1079
dq:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn8256(m, mY)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aK
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8256(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn8256(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	m0 = m.G13
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = Fn8440(m, ag, m1)
	a = m.M
	if m2 != 0 {
		goto dr
	}
	h9 = c7
ds:
	du = h9
	dv = 0
	dw = aK
aZ:
	ia = 0
	ib = du
	ic = dv
	id = dw
	ie = ia
	ig = ia
dt:
	dx = ib
	dy = ic
	dz = id
	dA = ie
	dB = ig
	dC = 0
a0:
	Fn8441(m, ag, u, P, v)
	a = m.M
	k = f
	H = W
	I = e
	J = d
	K = X
	L = dx
	l = dy
	n = dz
	o = dA
	p = dB
	q = dC
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	goto W
cX:
	fU = m.T0[a1].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	if fU != 0 {
		av = fU
		ip = ar
		goto cZ
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == cW {
		goto W
	}
	mx = m.G27
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = Fn8311(m, fV, my)
	a = m.M
	if mz == 0 {
		dD = by
		dE = cW
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(cU))) = fT + 1
	cV = cU
	goto aO
cY:
	if fQ <= ar {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af+16+ar<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fS {
		cV = cT
		goto aO
	}
	fT = fS
	cU = cT
	goto aN
da:
	mD = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	x = mD
	goto db
a1:
	if 1073741823 < cY {
		f = bI
		bL = bJ
		a2 = bK
		goto X
	}
	f5 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f5
	if f5 != 0 {
		f = bI
		bL = bJ
		a2 = bK
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = bI
	bL = bJ
	a2 = bK
	goto X
dd:
	bG = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bG == 0 {
		dD = bF
		dE = bE
		goto V
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	if f4 != 0 {
		goto du
	}
	bH = 0
	ih = bG
	ii = bF
	ij = bE
	ik = bH
	il = bH
	im = bH
	in = bH
	goto aV
de:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	f3 = 0
	bI = x
	cY = f2
	bJ = f3
	bK = f3
	goto a1
du:
	mH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = bG
	cY = mH
	bJ = -1
	bK = f4
	goto a1
a2:
	ib = h5
	ic = h6
	id = h7
	ie = 0
	ig = h8
	goto dt
Z:
	h5 = ds
	h6 = dt
	h7 = 0
	h8 = h
	goto a2
a3:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	nI = Fn8426(m)
	a = m.M
	if nI != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h0
	h3 = m.G1
	if au != 0 {
		goto dw
	}
	h4 = 21106
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h3 + h4
	nJ = m.G26
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, h3+41674, b+80)
	a = m.M
dv:
	du = 1084
	dv = 0
	dw = au
	goto aZ
a5:
	bR = 0
	Fn8441(m, ag, u, P, v)
	a = m.M
	k = f
	H = z
	I = e
	J = d
	K = R
	L = hY
	l = hZ
	n = bR
	o = bR
	p = bR
	q = bR
	goto a
dy:
	bQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bQ != 0 {
		goto dz
	}
	hY = 1086
	hZ = 0
	goto a5
n:
	gb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gb {
		ai = t
		aj = W
		ak = X
		goto e
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gc
	if gc != 0 {
		ai = t
		aj = W
		ak = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = t
	aj = W
	ak = X
	goto e
df:
	c3 = m.T0[a2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
	if c3 != 0 {
		e = c3
		aJ = F
		goto dh
	}
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto n
	}
	mL = m.G27
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = Fn8311(m, ga, mM)
	a = m.M
	if mN != 0 {
		goto dA
	}
	dX = f
	dY = t
	dZ = bF
	d0 = 0
	d1 = W
	d2 = X
	goto N
aX:
	*(*int32)(unsafe.Add(a, uint32(c2))) = f9 + 1
	bM = c2
	goto aY
dg:
	if f6 <= F {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f8 {
		bM = c1
		goto aY
	}
	f9 = f8
	c2 = c1
	goto aX
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
dk:
	gg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gg {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gg + 1
dB:
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gh {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gh + 1
dC:
	mQ = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	P = as
	u = c6
	v = mQ
	goto dl
dm:
	mU = m.Env.PyObject_GetAttr(m, e, gi)
	a = m.M
	ah = mU
	goto dn
do:
	gk = m.Env.PyObject_IsInstance(m, g, ah)
	a = m.M
	if gk == -1 {
		gG = ah
		goto dp
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto a6
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gn
	if gk == gn {
		goto dD
	}
	a3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a3
	if a3 != 0 {
		goto dE
	}
	gH = 0
	c7 = 1080
	goto dq
o:
	aP = W
	aQ = e
	aR = d
	aS = X
	aT = a3
	goto k
dD:
	if u == 0 {
		goto aa
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gA {
		goto aa
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gB
	if gB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	if P == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if v == 0 {
		t = e
		F = aJ
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		t = e
		F = aJ
		goto f
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		t = e
		F = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = e
	F = aJ
	goto f
dE:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gp + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = g
	mV = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < gq {
		goto dG
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = gq + 1
dG:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto a7
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = P
	if bN == 0 {
		goto ac
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gu {
		goto ac
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gv
	if gv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ac:
	if u == 0 {
		goto ad
	}
	gw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gw {
		goto ad
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gx
	if gx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if v == 0 {
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto o
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	if gz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto o
dr:
	c8 = m.G1
	Fn8287(m, c8+37216, c7, c8+1665)
	a = m.M
	Fn8433(m, ag, b+228, b+232, b+236)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[379])))
	G = Fn8273(m, m3)
	a = m.M
	if G == 0 {
		h9 = 1083
		goto ds
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[369])))
	Y = Fn8273(m, m5)
	a = m.M
	if Y != 0 {
		goto dH
	}
	df = 1083
	dg = 0
	dh = aK
	di = G
a8:
	hk = 0
	dx = df
	dy = dg
	dz = dh
	dA = hk
	dB = hk
	dC = di
	goto a0
a9:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn8256(m, nC)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	nD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn8256(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = do
	nE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn8256(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = do
	Fn8441(m, ag, u, P, v)
	a = m.M
	t = e
	W = hM
	X = hN
	F = aJ
	goto f
dI:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nl = m.G32
	if hl == nl {
		goto dJ
	}
	nm = m.G37
	if hl != nm {
		goto dK
	}
	hm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hm != 2 {
		a7 = hm
		goto ba
	}
	hn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ho {
		hp = hn
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ho + 1
	nn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hp = nn
dL:
	dj = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if hq <= 1073741823 {
		dm = dj
		hx = bO
		hy = hq
		goto bb
	}
	a8 = dj
	a9 = bO
bc:
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hz {
		z = a8
		R = a9
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hA
	if hA == 0 {
		hG = a8
		hH = a9
		hI = h
		goto bd
	}
	z = a8
	R = a9
p:
	Fn8256(m, X)
	a = m.M
	Fn8256(m, W)
	a = m.M
	ny = m.G12
	if z == ny {
		goto be
	}
	nz = m.G11
	if z == nz {
		goto be
	}
	nA = m.G5
	if z != nA {
		goto dM
	}
be:
	nB = m.G12
	hL = base.B2i32(z == nB)
dN:
	if hL == 0 {
		goto dy
	}
	hM = z
	hN = R
	goto a9
dH:
	m6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[378])))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if gJ == 0 {
		goto dO
	}
	m8 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, e, gI)
	a = m.M
	aL = m8
dP:
	if aL != 0 {
		goto dQ
	}
	df = 1083
	dg = Y
	dh = aK
	di = G
	goto a8
dO:
	m9 = m.Env.PyObject_GetAttr(m, e, gI)
	a = m.M
	aL = m9
	goto dP
dQ:
	na = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nb = m.G22
	if na == nb {
		goto dR
	}
	gO = -2147483647
	a4 = Y
	db = 0
	gP = fO
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	a5 = Fn8274(m, a4, gP, gO, 0)
	a = m.M
	Fn8256(m, db)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gQ {
		goto bf
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gR
	if gR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gS {
		goto bg
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bg:
	if a5 != 0 {
		goto dT
	}
	hh = 1083
	hi = 0
	hj = G
dU:
	df = hh
	dg = hi
	dh = 0
	di = hj
	goto a8
dR:
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	da = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gK {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gK + 1
dV:
	gL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gL {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gL + 1
dW:
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gM {
		goto bh
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	if gN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bh:
	gO = 2
	a4 = c9
	db = da
	gP = b + 192
	goto dS
dT:
	nc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nd = m.G22
	if nc == nd {
		goto dX
	}
	de = 0
	gY = fO
	gZ = -2147483646
	a6 = G
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	Q = Fn8274(m, a6, gY, gZ, 0)
	a = m.M
	Fn8256(m, de)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto bj
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g3
	if g3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	g4 = 0
	if Q != 0 {
		goto dZ
	}
	du = 1083
	dv = g4
	dw = 0
	goto aZ
dX:
	dc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gU {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gU + 1
d0:
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gV {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gV + 1
d1:
	gW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gW {
		goto bk
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gX
	if gX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	de = dd
	gY = b + 192
	gZ = 3
	a6 = dc
	goto dY
dZ:
	ne = m.G12
	if Q == ne {
		goto bl
	}
	nf = m.G11
	if Q == nf {
		goto bl
	}
	ng = m.G5
	if Q != ng {
		goto d2
	}
bl:
	nh = m.G12
	g7 = base.B2i32(Q == nh)
d3:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g8 {
		goto bm
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g9
	if g9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bm:
	if g7 == 0 {
		hM = W
		hN = X
		goto a9
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ha {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ha + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	ni = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[367])))
	if at != 0 {
		goto d5
	}
	hg = e
d6:
	hh = 1084
	hi = g4
	hj = hg
	goto dU
d2:
	g5 = 0
	g6 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if g5 <= g6 {
		g7 = g6
		goto d3
	}
	h5 = 1083
	h6 = 0
	h7 = g5
	h8 = Q
	goto a2
d5:
	hb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hb {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = hb + 1
d7:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[368])))
	h = m.Env.PyObject_VectorcallMethod(m, nk, b+192, int32(-2147483645), at)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		goto bn
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bn:
	he = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < he {
		goto bo
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hf
	if hf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	if h != 0 {
		goto dI
	}
	hg = 0
	goto d6
bd:
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	z = hG
	R = hH
	goto p
d8:
	hB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hB {
		goto bp
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hC
	if hC != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bp:
	nv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nv)+112))
	au = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if au != 0 {
		goto d9
	}
	h0 = 0
	goto a3
bq:
	ds = 1084
	dt = 0
	goto Z
dK:
	y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if y != 0 {
		goto d8
	}
	goto bq
bb:
	*(*int32)(unsafe.Add(a, uint32(dm))) = hy + 1
	a8 = dm
	a9 = hx
	goto bc
ea:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hv {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hv + 1
eb:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= hw {
		a8 = dl
		a9 = bP
		goto bc
	}
	dm = dl
	hx = bP
	hy = hw
	goto bb
ba:
	if a7 < 3 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	no = m.G1
	np = m.G26
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, no+104471, b+48)
	a = m.M
	goto bq
dJ:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hr == 2 {
		goto ea
	}
	a7 = hr
	goto ba
ec:
	dk = 0
	hs = 1084
	if a7 < dk {
		ds = hs
		dt = dk
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ht = m.G1
	if a7 == 1 {
		goto ed
	}
	hu = 21106
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht + hu
	ns = m.G26
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, ht+41674, b+64)
	a = m.M
	ds = hs
	dt = dk
	goto Z
ed:
	hu = 104795
	goto ee
d9:
	ba = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ba == 0 {
		h0 = 1
		goto a3
	}
	hD = 0
	nw = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nx = Fn8424(m, nw)
	a = m.M
	if !(hD <= nx) {
		dx = 1084
		dy = hD
		dz = au
		dA = y
		dB = 0
		dC = ba
		goto a0
	}
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		z = ba
		R = au
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		z = ba
		R = au
		goto p
	}
	hG = ba
	hH = au
	hI = y
	goto bd
dM:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto dN
	}
	hY = 1085
	hZ = hJ
	goto a5
dz:
	hO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hO {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hO + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = R
	nF = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < hP {
		goto eg
	}
	nG = m.G5
	*(*int32)(unsafe.Add(a, uint32(nG))) = hP + 1
eg:
	nH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = nH
	dp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hQ {
		goto br
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR
	if hR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hS = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hS {
		goto bs
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hT
	if hT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hU = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hU {
		goto bt
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hV
	if hV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hW {
		goto bu
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hX
	if hX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bu:
	Fn8441(m, ag, u, P, v)
	a = m.M
	aP = z
	aQ = e
	aR = d
	aS = R
	aT = bQ
	goto k
dw:
	h4 = 104795
	goto dx
c0:
	nP = m.Env.PyObject_GetAttr(m, g, is)
	a = m.M
	aw = nP
	goto c1
c2:
	nT = m.Env.PyObject_GetAttr(m, av, iu)
	a = m.M
	aM = nT
	goto c3
c4:
	iB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iB + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = g
	nU = m.G5
	iC = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < iC {
		goto ei
	}
	nV = m.G5
	*(*int32)(unsafe.Add(a, uint32(nV))) = iC + 1
ei:
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = nW
	dF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	iD = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iD {
		goto bv
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iE
	if iE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bv:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	aP = dG
	aQ = av
	aR = d
	aS = dG
	aT = bS
	goto k
cc:
	n0 = m.Env.PyObject_GetAttr(m, c, iH)
	a = m.M
	j = n0
	goto cd
bw:
	if 1073741823 < dH {
		bZ = bW
		b0 = bX
		bc = bY
		goto O
	}
	iO = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iO
	if iO != 0 {
		bZ = bW
		b0 = bX
		bc = bY
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bZ = bW
	b0 = bX
	bc = bY
	goto O
cf:
	bV = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bV
	if bV == 0 {
		dX = j
		dY = ai
		dZ = bU
		d0 = bT
		d1 = aj
		d2 = ak
		goto N
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(n3)+112))
	if iN == 0 {
		dX = j
		dY = ai
		dZ = bU
		d0 = bT
		d1 = aj
		d2 = ak
		goto N
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = bV
	dH = n4
	bX = -1
	bY = iN
	goto bw
cg:
	iL = iK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iL
	iM = 0
	bW = j
	dH = iL
	bX = iM
	bY = iM
	goto bw
ae:
	b4 = 0
	jV = i
	jW = dV
	jX = dW
	jY = b4
	jZ = b4
	j0 = b4
	j1 = b4
	goto cq
ej:
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto bx
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bx:
	jM = 0
	oC = Fn8426(m)
	a = m.M
	if oC != 0 {
		dT = jM
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jJ
	jN = m.G1
	if aO != 0 {
		goto ek
	}
	jO = 21106
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jN + jO
	oD = m.G26
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_Format(m, oE, jN+41674, b+32)
	a = m.M
	dT = jM
	goto av
m:
	iV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iV {
		goto by
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iW
	if iW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
by:
	bd = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bd
	if bd != 0 {
		goto em
	}
	d3 = al
	d4 = 1096
	d5 = 0
	d6 = aa
	d7 = ab
	goto M
ci:
	iT = m.T0[bc].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if iT != 0 {
		ac = iT
		iZ = ay
		goto ck
	}
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto m
	}
	n8 = m.G27
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = Fn8311(m, iU, n9)
	a = m.M
	if oa != 0 {
		goto en
	}
	d3 = al
	d4 = bU
	d5 = 0
	d6 = aa
	d7 = ab
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(dK))) = iS + 1
	dL = dK
	goto at
cj:
	if iP <= ay {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Z+ay<<2+16)))
	iR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iR {
		dL = dJ
		goto at
	}
	iS = iR
	dK = dJ
	goto as
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
em:
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iX {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iX + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = g
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	cc = aa
	cd = al
	ce = d
	cf = ab
	cg = bd
	goto bR
co:
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	of = m.G32
	if i8 == of {
		goto eq
	}
	og = m.G37
	if i8 != og {
		goto er
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i9 != 2 {
		be = i9
		goto bz
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jb {
		jc = ja
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb + 1
	oh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jc = oh
es:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b1
	dM = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jd {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jd + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dM
	bg = b1
bA:
	jk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jk {
		S = bg
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jl
	if jl == 0 {
		jt = i
		ju = bg
		goto bB
	}
	S = bg
q:
	if ab == 0 {
		goto af
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jv {
		goto af
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jw
	if jw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jx
	B = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aa == jx {
		goto ag
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jy {
		goto ag
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jz
	if jz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	os = m.G12
	if B == os {
		goto bC
	}
	ot = m.G11
	if B == ot {
		goto bC
	}
	ou = m.G5
	if B != ou {
		goto eu
	}
bC:
	ov = m.G12
	jC = base.B2i32(B == ov)
ev:
	if jC == 0 {
		goto ew
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jD <= b2 {
		goto bD
	}
	if b2 <= jD>>1 {
		goto bD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jE {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jE + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2 + 1
	ow = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ow+b2<<2))) = B
ey:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Z = oB
	al = ac
	ay = iZ
	aa = B
	ab = S
	goto ch
bE:
	goto ej
bB:
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	S = ju
	goto q
ez:
	jm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jm {
		goto bF
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jn
	if jn != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bF:
	op = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(op)+112))
	aO = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aO
	if aO != 0 {
		goto eA
	}
	jJ = 0
	goto bE
bG:
	dV = 1091
	dW = 0
	goto ae
er:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto ez
	}
	goto bG
eB:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bf
	ji = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ji {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ji + 1
eC:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dO
	jj = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jj {
		bg = bf
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jj + 1
	bg = bf
	goto bA
bz:
	if be < 3 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oi = m.G1
	oj = m.G26
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, oi+104471, b)
	a = m.M
	goto bG
eq:
	je = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if je == 2 {
		goto eB
	}
	be = je
	goto bz
eD:
	dN = 0
	jf = 1091
	if be < dN {
		dV = jf
		dW = dN
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	jg = m.G1
	if be == 1 {
		goto eE
	}
	jh = 21106
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jg + jh
	om = m.G26
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jg+41674, b+16)
	a = m.M
	dV = jf
	dW = dN
	goto ae
eE:
	jh = 104795
	goto eF
eA:
	jo = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jo
	if jo == 0 {
		jJ = 1
		goto bE
	}
	jp = 0
	oq = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	or = Fn8424(m, oq)
	a = m.M
	if !(jp <= or) {
		jq = 0
		jP = 1091
		jQ = jp
		jR = jq
		jS = jq
		jT = A
		goto cp
	}
	jr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jr {
		S = aO
		goto q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = js
	if js != 0 {
		S = aO
		goto q
	}
	jt = A
	ju = aO
	goto bB
ah:
	bh = 0
	k = bh
	H = B
	I = ac
	J = d
	K = S
	L = dR
	l = dS
	n = bh
	o = bh
	p = bh
	q = bh
	goto a
eu:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if jA <= jB {
		jC = jB
		goto ev
	}
	dR = 1092
	dS = jA
	goto ah
ew:
	b3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b3 != 0 {
		goto eG
	}
	dR = 1095
	dS = 0
	goto ah
bD:
	ox = m.Env.PyList_Append(m, d, B)
	a = m.M
	if ox != -1 {
		goto ey
	}
	dR = 1093
	dS = 0
	goto ah
eG:
	jF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jF {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jF + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = S
	oy = m.G5
	jG = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < jG {
		goto eI
	}
	oz = m.G5
	*(*int32)(unsafe.Add(a, uint32(oz))) = jG + 1
eI:
	oA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3)+20)) = oA
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jH = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jH {
		goto bH
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jI
	if jI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = B
	aQ = ac
	aR = d
	aS = S
	aT = b3
	goto k
ek:
	jO = 104795
	goto el
}
