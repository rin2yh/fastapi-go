//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p42"
	"unsafe"
)

func Fn291(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn4497(m *base.Module, l0 int32, l1 int32) int32 {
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
	lA = m.G9
	lB = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[0])))
	if eQ == lA {
		goto bI
	}
	lC = m.G33
	if eQ != lC {
		goto bJ
	}
bI:
	lD = Fn4498(m, l1, eR)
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
	Fn4444(m, lm+6997, r, lm+2932)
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
	lT = m.G22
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
	lL = m.G22
	if S == lL {
		goto al
	}
	lM = m.G21
	if S == lM {
		goto al
	}
	lN = m.G5
	if S != lN {
		goto bT
	}
al:
	lO = m.G22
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
	lI = m.G25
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
	lK = m.G26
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
	Fn4444(m, j0+6997, jZ, j0+2932)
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
	mb = m.G9
	mc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[0])))
	if fe == mb {
		goto bX
	}
	md = m.G33
	if fe != md {
		goto bY
	}
bX:
	me = Fn4498(m, l1, ff)
	a = m.M
	A = me
bZ:
	if A != 0 {
		goto b0
	}
	dI = 188
	goto E
bP:
	lV = m.G22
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
	lX = m.G9
	lY = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[3])))
	if e3 == lX {
		goto b2
	}
	lZ = m.G33
	if e3 != lZ {
		goto b3
	}
b2:
	l2 = Fn4498(m, l1, e4)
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
	mm = m.G22
	if T == mm {
		goto ax
	}
	mn = m.G21
	if T == mn {
		goto ax
	}
	mo = m.G5
	if T != mo {
		goto ca
	}
ax:
	mp = m.G22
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
	mj = m.G25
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
	ml = m.G26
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
	mM = m.G9
	mN = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[0])))
	if fE == mM {
		goto cd
	}
	mO = m.G33
	if fE != mO {
		goto ce
	}
cd:
	mP = Fn4498(m, l1, fF)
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
	mw = m.G22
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
	my = m.G22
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
	mA = m.G9
	mB = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[3])))
	if ft == mA {
		goto cl
	}
	mC = m.G33
	if ft != mC {
		goto cm
	}
cl:
	mD = Fn4498(m, l1, fu)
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
	m3 = m.G9
	m4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[3])))
	if fN == m3 {
		goto ct
	}
	m5 = m.G33
	if fN != m5 {
		goto cu
	}
ct:
	m6 = Fn4498(m, l1, fO)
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
	mX = m.G22
	if U == mX {
		goto aF
	}
	mY = m.G21
	if U == mY {
		goto aF
	}
	mZ = m.G5
	if U != mZ {
		goto cy
	}
aF:
	m0 = m.G22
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
	mU = m.G25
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
	mW = m.G26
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
	nf = m.G9
	ng = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[0])))
	if fY == nf {
		goto cB
	}
	nh = m.G33
	if fY != nh {
		goto cC
	}
cB:
	ni = Fn4498(m, l1, fZ)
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
	oc = m.G9
	od = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[0])))
	if gV == oc {
		goto cI
	}
	oe = m.G33
	if gV != oe {
		goto cJ
	}
cI:
	of = Fn4498(m, j, gW)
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
	nq = m.G22
	if V == nq {
		goto aN
	}
	nr = m.G21
	if V == nr {
		goto aN
	}
	ns = m.G5
	if V != ns {
		goto cN
	}
aN:
	nt = m.G22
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
	nn = m.G25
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
	np = m.G26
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
	nw = m.G9
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[10])))
	if f7 == nw {
		goto cQ
	}
	ny = m.G33
	if f7 != ny {
		goto cR
	}
cQ:
	nz = Fn4498(m, l1, f8)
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
	at = Fn4437(m, nG)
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
	nI = m.G27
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
	bZ = Fn4447(m, bY, gk, gl)
	a = m.M
	Fn4428(m, d0)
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
	Fn4495(m, bZ)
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
		nP = Fn4499(m, L, h)
		a = m.M
		i = nP
		goto aU
	}
c7:
	nQ = Fn4500(m, L, h)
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
	nR = m.G9
	nS = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
	if gA == nR {
		goto c8
	}
	nT = m.G33
	if gA != nT {
		goto c9
	}
c8:
	nU = Fn4498(m, i, gB)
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
	n2 = m.G22
	if X == n2 {
		goto aY
	}
	n3 = m.G21
	if X == n3 {
		goto aY
	}
	n4 = m.G5
	if X != n4 {
		goto dg
	}
aY:
	n5 = m.G22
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
	nZ = m.G25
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
	n1 = m.G26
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
	oF = m.G9
	oG = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[15])))
	if hr == oF {
		goto dm
	}
	oH = m.G33
	if hr != oH {
		goto dn
	}
dm:
	oI = Fn4498(m, c, hs)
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
	Fn4428(m, aA)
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
	on = m.G22
	if Z == on {
		goto a6
	}
	oo = m.G21
	if Z == oo {
		goto a6
	}
	op = m.G5
	if Z != op {
		goto dt
	}
a6:
	oq = m.G22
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
	ok = m.G25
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
	om = m.G26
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
	ov = m.G13
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, g6, ow)
	a = m.M
	if ox == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	g7 = Fn4446(m, d7)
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
	oE = m.G27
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
	cT = Fn4447(m, b5, hh, hi)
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
		oN = Fn4499(m, O, eb)
		a = m.M
		w = oN
		goto a5
	}
dH:
	oO = Fn4500(m, O, eb)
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
	oP = m.G28
	if hA == oP {
		goto dI
	}
	oQ = m.G29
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
	oU = m.G28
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
	jC = Fn4505(m, R, en, en)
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
	oW = m.G18
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = Fn4501(m, hM, oX)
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
	o9 = m.G22
	if J == o9 {
		goto bl
	}
	pa = m.G21
	if J == pa {
		goto bl
	}
	pb = m.G5
	if J != pb {
		goto d7
	}
bl:
	pc = m.G22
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
	pi = m.G28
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
	pn = Fn4503(m, F)
	a = m.M
	au = pn
	goto bn
ed:
	pm = Fn4502(m, F)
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
	aw = Fn4437(m, pR)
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
	iv = Fn4504(m, av, aJ)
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
	Fn4428(m, c)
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
	Fn4428(m, c)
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
	Fn4428(m, c)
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
	Fn4428(m, c)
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
	Fn4428(m, c)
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
	Fn4428(m, c)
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
	qd = m.G27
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
	qe = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qe
	qf = m.G21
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
	Fn4428(m, c7)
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
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, kt, b, C, ku, dI, kv, dJ, kw, kx, K, dK, dL, ap, dM, ky int32
	var kz, dN, kA, kB, kC, x, Y, dO, dP, dQ, kD, kE, bK, L, dR, dS int32
	var dT, dU, kF, dV, dW, aq, kG, dX, dY, kH, kI, dZ, q, d0, kJ, d1 int32
	var d2, ar, d3, d4, d5, bL, kK, as, d6, kL, bM, bN, d7, d8, d9, ea int32
	var eb, bl, aS, ec, ed, bm, ee, ef, eg, eh, ei, ej, ek, el, em, cG int32
	var en, bO, kM, cH, at, kN, eo, cI, ep, cJ, eq, kO, bP, G, H, er int32
	var kP, es, kQ, et, kR, kS, r, bQ, eu, kT, ev, kU, kV, kW, ew, kX int32
	var kY, ex, kZ, ey, ez, eA, eB, au, eC, eD, k0, k1, cK, cL, eE, eF int32
	var k2, bR, bS, bn, cM, cN, k3, k4, cO, eG, eH, cP, eI, eJ, eK, eL int32
	var s, d, bo, c, e, f, g, k5, aT, eM, eN, eO, I, eP, eQ, k6 int32
	var eR, k7, eS, k8, k9, D, la, lb, lc, ld, eT, eU, eV, eW, le, eX int32
	var lf, eY, lg, lh, av, bT, eZ, e0, li, lj, e1, lk, e2, ll, lm, N int32
	var ln, e3, lo, e4, lp, lq, E, e5, e6, lr, ls, lt, lu, e7, e8, e9 int32
	var fa, fb, Z, lv, lw, aa, aU, lx, fc, ly, fd, lz, lA, cQ, fe, ff int32
	var lB, fg, lC, fh, lD, lE, O, lF, fi, lG, fj, lH, lI, bU, fk, fl int32
	var bV, lJ, fm, lK, fn, lL, lM, y, lN, lO, cR, fo, fp, cS, lP, cT int32
	var fq, fr, aV, cU, fs, ft, cV, fu, fv, bW, P, fw, fx, fy, fz, bX int32
	var lQ, lR, ab, cW, lS, fA, lT, fB, lU, lV, J, fC, fD, fE, lW, lX int32
	var aW, bp, fF, fG, cX, cY, fH, fI, bY, aw, bZ, bq, t, fJ, fK, ac int32
	var fL, fM, lY, lZ, ad, aX, l4, fN, l5, fO, l6, l7, cZ, fP, fQ, b0 int32
	var fR, l8, fS, l9, fT, ma, mb, z, mc, md, c0, fU, fV, c1, me, fW int32
	var c2, fX, aY, c3, fY, fZ, c4, f0, f1, b1, ax, f2, f3, f4, f5, f6 int32
	var f7, c5, mf, mg, Q, c6, mh, mi, b2, c7, f8, f9, ga, gb, gc, br int32
	var gd, b3, mj, mk, ae, ge, c8, gf, gg, gh, gi, gj, ml, gk, mm, gl int32
	var mn, mo, b4, gm, ay, b5, gn, mp, gp, mq, gq, mr, aZ, a0, ms, mt int32
	var gr, mu, mv, mw, mx, az, gs, gt, gu, gv, b6, gw, gx, my, c9, gy int32
	var gz, gA, gB, gC, mz, gD, gE, mA, gF, mB, gG, mC, mD, w, gH, gI int32
	var mE, mF, gJ, mG, gK, mH, mI, A, gL, mJ, mK, u, gM, da, gN, gO int32
	var gP, gQ, gR, gS, gT, b7, gU, gV, mL, gW, mM, mN, a1, gX, gY, db int32
	var mO, gZ, g0, aA, mP, g1, g2, mQ, mR, g3, v, g4, mS, g5, g6, aB int32
	var dc, g7, g8, dd, mT, af, de, mU, b8, df, g9, ha, hb, hc, bs, hd int32
	var he, hf, hg, mV, b9, hh, hi, hj, hk, ca, hl, hm, dg, hn, ho, cb int32
	var mW, dh, aC, mX, hp, di, hq, dj, hr, mY, aD, aE, aF, hs, mZ, dk int32
	var m0, bt, ht, hu, m1, m2, m3, hv, dl, m4, m5, hw, hx, hy, hz, aG int32
	var m6, hA, m7, hB, m8, m9, aH, a2, dm, hC, hD, na, hE, nb, hF, nc int32
	var nd, cc, R, ne, hG, nf, hH, ng, nh, B, ni, nj, dn, hI, hJ, do int32
	var nk, dp, bu, hK, aI, nl, hL, hM, hN, hO, ag, nm, hP, nn, no, hQ int32
	var dq, np, nq, nr, ns, hR, dr, ds, bv, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, nt, h5, nu, h6, nv, nw, nx, h7, ny, nz int32
	var nA, nB, a3, h8, h9, ia, ib, ic, S, T, U, nC, id, nD, ie, dt int32
	var du, dv, bw, V, ig, ih, ii, ij, nE, nF, nG, nH, nI, dw, ik, il int32
	var nJ, dx, ah, W, im, in, nK, dy, nL, bx, io, ip, nM, nN, nO, iq int32
	var dz, ai, nP, nQ, cd, ce, ir, is, it, iu, a4, by, iv, iw, nR, nS int32
	var aJ, ix, iy, iz, iA, iB, iC, iD, iE, cf, iF, iG, dA, iH, nT, dB int32
	var nU, bz, iI, iJ, nV, nW, nX, iK, X, nY, nZ, cg, dC, iL, iM, iN int32
	var iO, iP, bA, iQ, iR, n0, ch, iS, iT, iU, iV, ci, iW, iX, dD, n1 int32
	var iY, iZ, i0, n2, i1, i2, i3, i4, dE, i5, i6, i7, i8, i9, ja, jb int32
	var jc, aj, ak, al, am, an, ao, cj, a5, h, i, j, k, l, n, o int32
	var p, ck, jd, je, jf, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn int32
	var jo, a6, a7, a8, a9, n3, jp, n4, n5, n6, jq, n7, n8, n9, oa, F int32
	var jr, js, jt, ju, ob, oc, od, oe, of, dF, jv, jw, og, dG, jx, co int32
	var jy, jz, jA, jB, bB, jC, jD, bC, bD, bE, bF, bG, bH, bI, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, cp, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var oh, oi, oj, jV, jW, jX, jY, jZ, j0, j1, ba, bb, bc, bJ, bd, be int32
	var bf, bg, bh, bi, bj, cq, j2, j3, cr, j4, j5, cs, j6, j7, ct, j8 int32
	var j9, ka, dH, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, kb, kc, cE int32
	var aK, cF, aL, aM, aN, aO, aP, aQ, aR, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks int32
	_, _ = kW, oj
	bk = 0
	kt = m.G0
	b = kt - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bH
	}
	dL = 605
bI:
	ap = 0
	bc = bk
	bJ = dL
	bd = ap
	be = ap
	bf = ap
	bg = ap
	bh = ap
	bi = ap
	bj = ap
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cq == 0 {
		goto l
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j2 {
		goto l
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j3
	if j3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
l:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cr == 0 {
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j4 {
		goto m
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j5
	if j5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
m:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == 0 {
		goto n
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto n
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
n:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct == 0 {
		goto o
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j8 {
		goto o
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j9
	if j9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
o:
	ka = m.G1
	Fn4655(m, ka+25899, bJ, ka+2246)
	a = m.M
	dH = 0
	if C == dH {
		cE = b
		aK = bc
		cF = dH
		aL = bd
		aM = be
		aN = bf
		aO = bg
		aP = bh
		aQ = bi
		aR = bj
		goto p
	}
	cu = b
	cv = bc
	cw = dH
	cx = bd
	cy = be
	cz = bf
	cA = bg
	cB = bh
	cC = bi
	cD = bj
bJ:
	kb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kb {
		cE = cu
		aK = cv
		cF = cw
		aL = cx
		aM = cy
		aN = cz
		aO = cA
		aP = cB
		aQ = cC
		aR = cD
		goto p
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kc
	if kc != 0 {
		cE = cu
		aK = cv
		cF = cw
		aL = cx
		aM = cy
		aN = cz
		aO = cA
		aP = cB
		aQ = cC
		aR = cD
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	cE = cu
	aK = cv
	cF = cw
	aL = cx
	aM = cy
	aN = cz
	aO = cA
	aP = cB
	aQ = cC
	aR = cD
p:
	if aL == 0 {
		goto q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kd {
		goto q
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ke
	if ke != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kf {
		goto r
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kg
	if kg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	if aQ == 0 {
		goto s
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kh {
		goto s
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ki
	if ki != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if aP == 0 {
		goto t
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kj {
		goto t
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kk
	if kk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kl {
		goto u
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = km
	if km != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	if aN == 0 {
		goto v
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kn {
		goto v
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ko
	if ko != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kp {
		goto w
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kq
	if kq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if aK == 0 {
		goto x
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kr {
		goto x
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ks
	if ks != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
x:
	m.G0 = cE + 80
	return cF
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ky = m.G9
	kz = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[34])))
	if dM == ky {
		goto bL
	}
	kA = m.G33
	if dM != kA {
		goto bM
	}
bL:
	kB = Fn4801(m, K, dN)
	a = m.M
	x = kB
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	Y = 0
	if x == Y {
		bc = bk
		bJ = dK
		bd = Y
		be = Y
		bf = Y
		bg = Y
		bh = Y
		bi = Y
		bj = Y
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	bK = 0
	L = m.Env.PyObject_VectorcallMethod(m, kE, b+32, int32(-2147483646), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ai:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = 607
	if L == dT {
		ba = bK
		goto d
	}
	kF = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[36])))
	aq = m.Env.X_PyType_Lookup(m, dV, dW)
	a = m.M
	if aq == 0 {
		goto bP
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(kG)+136))
	if dX != 0 {
		goto bQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		q = aq
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dY + 1
	q = aq
aj:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kJ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[37])))
	ar = m.Env.X_PyType_Lookup(m, d1, d2)
	a = m.M
	if ar == d0 {
		goto bR
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+136))
	if d4 != 0 {
		goto bS
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d5 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d5 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = ar
	d6 = d3
bU:
	kL = m.G27
	if d6 == kL {
		goto bV
	}
	eb = -2147483648
	bl = as
	aS = 0
	ec = b + 36
bW:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	bm = Fn4652(m, bl, ec, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if aS == ed {
		goto y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ak:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	if bm == ei {
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ej {
		goto al
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	if ek != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		goto am
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	cG = b + 36
	en = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	cH = kM
bX:
	at = *(*int32)(unsafe.Add(a, uint32(cH)))
	if at == 0 {
		goto bY
	}
	kN = m.G5
	if at != kN {
		goto bZ
	}
bY:
	eo = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if eo != 0 {
		cH = eo
		goto bX
	}
	cI = 0
	bP = cI
	G = cI
	H = cI
b0:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = er
	kP = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[38])))
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if et == er {
		goto b1
	}
	kR = m.T0[et].(func(*base.Module, int32, int32) int32)(m, l0, es)
	a = m.M
	r = kR
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bQ = 0
	eu = 608
	if r == bQ {
		cj = bQ
		goto A
	}
	kT = m.G5
	if r != kT {
		goto b3
	}
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev + 19817
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, ev+122409, b+16)
	a = m.M
	cj = bQ
A:
	a5 = 0
	h = a5
	i = a5
	j = a5
	k = a5
	l = a5
	n = a5
	o = cj
	p = eu
a:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ck == 0 {
		goto B
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jd {
		goto B
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = je
	if je != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
B:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jf
	if o == jf {
		goto C
	}
	jg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jg {
		goto C
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jh
	if jh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cl == 0 {
		goto D
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto D
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cm == 0 {
		goto E
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto E
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
F:
	jo = m.G1
	Fn4655(m, jo+25899, p, jo+2246)
	a = m.M
	Fn4798(m, bO, b+72, b+68, b+64)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if a9 == 0 {
		goto G
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(n3)+64))
	if jp != 0 {
		goto b4
	}
	n4 = m.Env.PyObject_Call(m, q, a9, int32(0))
	a = m.M
	F = n4
an:
	jr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jr {
		goto ao
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = js
	if js != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jt {
		goto ap
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ju
	if ju != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ap:
	if F == 0 {
		goto G
	}
	ob = m.G22
	if F == ob {
		goto aq
	}
	oc = m.G21
	if F == oc {
		goto aq
	}
	od = m.G5
	if F != od {
		goto b5
	}
aq:
	oe = m.G22
	dF = base.B2i32(F == oe)
b6:
	jv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jv {
		goto ar
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jw
	if jw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if dF < 0 {
		goto G
	}
	if dF != 0 {
		goto b7
	}
	og = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4678(m, og, a6, a7, a8)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
G:
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	co = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = bP
	if co == 0 {
		goto H
	}
	jy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jy {
		goto H
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jz
	if jz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jA {
		goto I
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jB
	if jB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bB = 0
	if H == bB {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	jC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jC {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jD
	if jD != 0 {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bC = h
	bD = bB
	bE = i
	bF = j
	bG = k
	bH = l
	bI = n
i:
	bc = bC
	bJ = dU
	bd = x
	be = bD
	bf = bE
	bg = bF
	bh = bG
	bi = bH
	bj = bI
	goto h
bH:
	ku = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[39])))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if dJ == 0 {
		goto b8
	}
	kw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, l0, dI)
	a = m.M
	K = kw
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	dK = 606
	if K != 0 {
		goto bK
	}
	dL = dK
	goto bI
b8:
	kx = m.Env.PyObject_GetAttr(m, l0, dI)
	a = m.M
	K = kx
	goto b9
bM:
	kC = m.Env.PyObject_GetItem(m, K, dN)
	a = m.M
	x = kC
	goto bN
d:
	bb = 0
	bc = ba
	bJ = dU
	bd = x
	be = bb
	bf = bb
	bg = bb
	bh = bb
	bi = bb
	bj = bb
	goto h
bQ:
	dZ = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, aq, L, dV)
	a = m.M
	if dZ == 0 {
		ba = bK
		goto d
	}
	q = dZ
	goto aj
bP:
	kH = m.G4
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetObject(m, kI, dW)
	a = m.M
	ba = bK
	goto d
as:
	bc = jV
	bJ = 658
	bd = x
	be = jW
	bf = jX
	bg = jY
	bh = jZ
	bi = j0
	bj = j1
	goto h
b7:
	if a6 == 0 {
		goto J
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jE {
		goto J
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jF
	if jF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jG
	if a7 == jG {
		goto K
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jH {
		goto K
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jI
	if jI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jJ
	if a8 == jJ {
		goto L
	}
	jK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jK {
		goto L
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jL
	if jL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	jM = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = bP
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jN
	if cp == jN {
		goto M
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jO {
		goto M
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jP
	if jP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jQ {
		goto N
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jR
	if jR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	jS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jS {
		goto O
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jT
	if jT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jU + 46318
	oh = m.G41
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, jU+8717, b)
	a = m.M
	jV = h
	jW = 0
	jX = i
	jY = j
	jZ = k
	j0 = l
	j1 = n
	goto as
at:
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	d = s
	bo = cP
	c = s
	e = s
	f = s
	g = s
ca:
	k5 = Fn4774(m, bo, eI, b+60, b+64, b+76, eJ)
	a = m.M
	switch k5 + 1 {
	case 0:
		h = d
		i = 0
		j = c
		k = e
		l = f
		n = g
		o = s
		p = eu
		goto a
	case 1:
		goto cb
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eO
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == eO {
		goto Q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto Q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	k6 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[40])))
	k7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if eS == 0 {
		goto cc
	}
	k8 = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, I, eR)
	a = m.M
	D = k8
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	if D != 0 {
		goto ce
	}
	aj = d
	ak = 0
	al = c
	am = e
	an = s
	ao = 609
c:
	h = aj
	i = ak
	j = al
	k = am
	l = I
	n = aT
	o = an
	p = ao
	goto a
av:
	cP = au
	eI = 0
	eJ = eB
	goto at
z:
	cO = 0
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		ba = cO
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eH
	if eH != 0 {
		ba = cO
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ba = cO
	goto d
bR:
	k3 = m.G4
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetObject(m, k4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto z
bS:
	bL = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, ar, L, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	if bL == 0 {
		goto z
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	as = bL
	d6 = kK
	goto bU
bV:
	bM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < d7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = d7 + 1
cf:
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d8 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d8 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	d9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	eb = 1
	bl = bN
	aS = bM
	ec = b + 32
	goto bW
bZ:
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ep + 1
ch:
	cJ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eq + 1
ci:
	kO = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	bP = at
	G = cJ
	H = kO
	goto b0
b1:
	kS = m.Env.PyObject_GetAttr(m, l0, es)
	a = m.M
	r = kS
	goto b2
b3:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kX = m.G9
	kY = m.G1
	if ew == kX {
		goto cj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[41])))
	kZ = m.G33
	if ew != kZ {
		goto ck
	}
cj:
	ey = m.Env.PyDict_Size(m, r)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if ez <= 1073741823 {
		goto cl
	}
	bn = r
	cM = ey
	cN = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	if bn == 0 {
		cj = bQ
		goto A
	}
	cP = bn
	eI = cM
	eJ = cN
	goto at
ck:
	if ex == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	eB = 0
	au = m.Env.PyObject_VectorcallMethod(m, ex, b+32, int32(-2147483647), eB)
	a = m.M
	if au != 0 {
		goto cn
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	cj = eC
	goto A
cl:
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez + eA
	bn = r
	cM = ey
	cN = eA
	goto ax
j:
	bn = bR
	cM = bS
	cN = 0
	goto ax
cm:
	k2 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bR = k2
	bS = 0
	goto j
cn:
	eD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k0 = m.G29
	if eD == k0 {
		goto av
	}
	k1 = m.G28
	if eD == k1 {
		goto av
	}
	cK = m.Env.PyObject_GetIter(m, au)
	a = m.M
	cL = 0
	eE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eE {
		bR = cK
		bS = cL
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eF
	if eF != 0 {
		bR = cK
		bS = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bR = cK
	bS = cL
	goto j
e:
	aj = u
	ak = db
	al = c
	am = w
	an = 0
	ao = 625
	goto c
ay:
	aj = i9
	ak = 0
	al = c
	am = ja
	an = jb
	ao = jc
	goto c
az:
	i9 = i5
	ja = i6
	jb = i7
	jc = i8
	goto ay
R:
	i5 = ah
	i6 = W
	i7 = dE
	i8 = 630
	goto az
aA:
	aj = ah
	ak = i2
	al = cf
	am = W
	an = i3
	ao = i4
	goto c
S:
	i1 = 0
	i2 = i1
	i3 = i1
	i4 = 637
	goto aA
co:
	i2 = dD
	i3 = 0
	i4 = 638
	goto aA
aB:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = iY
	bo = n2
	c = iZ
	e = i0
	f = I
	g = aT
	goto ca
cp:
	mA = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[42])))
	mB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if gG == 0 {
		goto cq
	}
	mC = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, I, gF)
	a = m.M
	w = mC
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if w != 0 {
		goto cs
	}
	aj = d
	ak = 0
	al = c
	am = e
	an = s
	ao = 612
	goto c
aC:
	aj = d
	ak = gD
	al = c
	am = e
	an = 0
	ao = gE
	goto c
aD:
	gz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gz {
		goto aE
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	if gy == gB {
		goto cp
	}
	gC = 0
	mz = m.Env.PyDict_SetItem(m, C, aT, I)
	a = m.M
	if gC <= mz {
		iY = d
		iZ = c
		i0 = e
		goto aB
	}
	gD = gC
	gE = 610
	goto aC
cb:
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	le = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[43])))
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eY == 0 {
		goto ct
	}
	lg = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l0, eX)
	a = m.M
	av = lg
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bT = 640
	if av == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eZ {
		goto aG
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e0
	if e0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	li = m.G5
	if av == li {
		goto aH
	}
	lj = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[43])))
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if e2 == 0 {
		goto cv
	}
	ll = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, l0, e1)
	a = m.M
	N = ll
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	if N == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	ln = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[44])))
	lo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if e4 == 0 {
		goto cx
	}
	lp = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, N, e3)
	a = m.M
	E = lp
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lr = m.G22
	if E == lr {
		goto aJ
	}
	ls = m.G21
	if E == ls {
		goto aJ
	}
	lt = m.G5
	if E != lt {
		goto cz
	}
aJ:
	lu = m.G22
	e9 = base.B2i32(E == lu)
cA:
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aK:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	if e9 != 0 {
		goto aH
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[45])))
	aa = Fn4647(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aU = 642
	if aa != 0 {
		goto cB
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cc:
	k9 = m.Env.PyObject_GetAttr(m, I, eR)
	a = m.M
	D = k9
	goto cd
ce:
	la = m.G22
	if D == la {
		goto aL
	}
	lb = m.G21
	if D == lb {
		goto aL
	}
	lc = m.G5
	if D != lc {
		goto cC
	}
aL:
	ld = m.G22
	gy = base.B2i32(D == ld)
	goto aD
cC:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		gy = eU
		goto aD
	}
	gD = eT
	gE = 609
	goto aC
ct:
	lh = m.Env.PyObject_GetAttr(m, l0, eX)
	a = m.M
	av = lh
	goto cu
aM:
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = 643
	goto a
k:
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	if az == 0 {
		bC = d
		bD = ay
		bE = b5
		bF = c
		bG = e
		bH = f
		bI = g
		goto i
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	if b6 == 0 {
		jV = d
		jW = ay
		jX = b5
		jY = c
		jZ = e
		j0 = f
		j1 = g
		goto as
	}
	gw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gw {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gw + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = C
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		c9 = b6
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx + 1
	my = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c9 = my
cE:
	*(*int32)(unsafe.Add(a, uint32(c9)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = b
	cv = d
	cw = c9
	cx = x
	cy = ay
	cz = b5
	cA = c
	cB = e
	cC = f
	cD = g
	goto bJ
cF:
	ms = m.G1
	mt = m.Env.Py_EnterRecursiveCall(m, ms+12537)
	a = m.M
	if mt != 0 {
		az = gn
		goto k
	}
	gr = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, q, gp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gr != 0 {
		az = gr
		goto k
	}
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu != 0 {
		goto cG
	}
	mv = m.G1
	mw = m.G16
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	m.Env.PyErr_SetString(m, mx, mv+50997)
	a = m.M
cG:
	az = 0
	goto k
f:
	h = d
	i = 0
	j = c
	k = e
	l = f
	n = g
	o = aZ
	p = a0
	goto a
cH:
	aZ = gm
	a0 = 656
	goto f
aP:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn
	Fn4632(m, G)
	a = m.M
	Fn4632(m, bP)
	a = m.M
	Fn4632(m, H)
	a = m.M
	mp = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[46])))
	mq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mq)+64))
	if gq != 0 {
		goto cF
	}
	mr = m.Env.PyObject_Call(m, q, gp, int32(0))
	a = m.M
	az = mr
	goto k
aH:
	ml = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[43])))
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gl == 0 {
		goto cI
	}
	mn = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	b4 = mn
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	gm = 0
	if b4 == gm {
		goto cH
	}
	ay = b4
	b5 = 0
	goto aP
cv:
	lm = m.Env.PyObject_GetAttr(m, l0, e1)
	a = m.M
	N = lm
	goto cw
cx:
	lq = m.Env.PyObject_GetAttr(m, N, e3)
	a = m.M
	E = lq
	goto cy
cz:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e8 < e7 {
		aZ = e7
		a0 = bT
		goto f
	}
	e9 = e8
	goto cA
cB:
	lx = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[47])))
	ly = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fd == 0 {
		goto cK
	}
	lz = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, aa, fc)
	a = m.M
	cQ = lz
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	if cQ != 0 {
		goto cM
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cK:
	lA = m.Env.PyObject_GetAttr(m, aa, fc)
	a = m.M
	cQ = lA
	goto cL
cM:
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	lB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[43])))
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if fh == 0 {
		goto cN
	}
	lD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, l0, fg)
	a = m.M
	O = lD
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if O == 0 {
		goto aM
	}
	lF = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[48])))
	lG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fj == 0 {
		goto cP
	}
	lH = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, O, fi)
	a = m.M
	bU = lH
cQ:
	if bU == 0 {
		goto aM
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	bV = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	if bV == 0 {
		h = d
		i = Z
		j = c
		k = e
		l = f
		n = g
		o = bU
		p = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = bU
	lJ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[49])))
	lK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fn == 0 {
		goto cR
	}
	lL = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, l2, fm)
	a = m.M
	y = lL
cS:
	if y != 0 {
		goto cT
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = 644
	goto a
cN:
	lE = m.Env.PyObject_GetAttr(m, l0, fg)
	a = m.M
	O = lE
	goto cO
cP:
	lI = m.Env.PyObject_GetAttr(m, O, fi)
	a = m.M
	bU = lI
	goto cQ
cR:
	lM = m.Env.PyObject_GetAttr(m, l2, fm)
	a = m.M
	y = lM
	goto cS
cT:
	lN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lO = m.G29
	if lN != lO {
		goto cU
	}
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		fp = cR
		goto cV
	}
	fo = cR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	fp = fo
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cT = fp
	fq = y
cW:
	if 1073741823 < cT {
		goto aS
	}
	fr = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aV = m.Env.PyNumber_Add(m, bV, fq)
	a = m.M
	if aV != 0 {
		goto cX
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cU:
	cS = m.Env.PySequence_Tuple(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	if cS == 0 {
		h = d
		i = Z
		j = c
		k = e
		l = f
		n = g
		o = y
		p = aU
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(y)))
	cT = lP
	fq = cS
	goto cW
cX:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fs = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = Fn4689(m, bW, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if P == 0 {
		aZ = aV
		a0 = aU
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aV:
	fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fy {
		goto aW
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aW:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[50])))
	ab = Fn4647(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	cW = 646
	if ab == bX {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = bX
		p = cW
		goto a
	}
	lS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[51])))
	lT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fB == 0 {
		goto cY
	}
	lU = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ab, fA)
	a = m.M
	J = lU
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = bX
		p = cW
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto aX
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	lW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lX = m.G27
	if lW == lX {
		goto c0
	}
	bY = -2147483646
	aw = J
	bZ = cG
	bq = fE
T:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	t = Fn4652(m, aw, bZ, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	Fn4632(m, bq)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto aY
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	if t == ac {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = ac
		p = cW
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aZ:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[45])))
	ad = Fn4647(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aX = 647
	if ad != 0 {
		goto c1
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
cY:
	lV = m.Env.PyObject_GetAttr(m, ab, fA)
	a = m.M
	J = lV
	goto cZ
c0:
	aW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fF + 1
c2:
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fG {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fG + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	cX = 3
	cY = b + 32
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		bY = cX
		aw = aW
		bZ = cY
		bq = bp
		goto T
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		bY = cX
		aw = aW
		bZ = cY
		bq = bp
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bY = cX
	aw = aW
	bZ = cY
	bq = bp
	goto T
c1:
	l4 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[47])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fO == 0 {
		goto c4
	}
	l6 = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ad, fN)
	a = m.M
	cZ = l6
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	if cZ != 0 {
		goto c6
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
c4:
	l7 = m.Env.PyObject_GetAttr(m, ad, fN)
	a = m.M
	cZ = l7
	goto c5
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	b0 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	if b0 == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = ac
		p = aX
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fR {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fR + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = t
	l8 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[49])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if fT == 0 {
		goto c8
	}
	ma = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, l2, fS)
	a = m.M
	z = ma
c9:
	if z != 0 {
		goto da
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = 649
	goto a
c8:
	mb = m.Env.PyObject_GetAttr(m, l2, fS)
	a = m.M
	z = mb
	goto c9
da:
	mc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	md = m.G29
	if mc != md {
		goto db
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c0 {
		fV = c0
		goto dc
	}
	fU = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fU
	fV = fU
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	fW = z
	c2 = fV
dd:
	if 1073741823 < c2 {
		goto a1
	}
	fX = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fX
	if fX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	aY = m.Env.PyNumber_Add(m, b0, fW)
	a = m.M
	if aY != 0 {
		goto de
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
db:
	c1 = m.Env.PySequence_Tuple(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	if c1 == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = z
		p = aX
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(z)))
	fW = c1
	c2 = me
	goto dd
de:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fY {
		goto a2
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = fZ
	if fZ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f0 {
		goto a3
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = f1
	if f1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = Fn4689(m, b1, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if ax == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = aY
		p = aX
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f2 {
		goto a4
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f3
	if f3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a4:
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a5:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f6 {
		goto a6
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f7
	if f7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a6:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[52])))
	Q = Fn4647(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	c6 = 651
	if Q == c5 {
		h = d
		i = ax
		j = c
		k = e
		l = f
		n = g
		o = c5
		p = c6
		goto a
	}
	mh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mi = m.G27
	if mh == mi {
		goto df
	}
	gc = -2147483648
	br = Q
	gd = cG
	b3 = 0
dg:
	mj = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	mk = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == 0 {
		h = d
		i = ax
		j = c
		k = e
		l = f
		n = g
		o = b3
		p = c6
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ge {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge + 1
dh:
	c8 = m.Env.PyObject_Vectorcall(m, br, gd, gc, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	Fn4632(m, b3)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto a7
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a7:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gi {
		goto a8
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gj
	if gj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if c8 != 0 {
		ay = c8
		b5 = ax
		goto aP
	}
	h = d
	i = ax
	j = c
	k = e
	l = f
	n = g
	o = gh
	p = c6
	goto a
df:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f8 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f8 + 1
di:
	f9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < f9 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = f9 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ga = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	gc = 1
	br = b2
	gd = b + 32
	b3 = c7
	goto dg
cI:
	mo = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	b4 = mo
	goto cJ
cq:
	mD = m.Env.PyObject_GetAttr(m, I, gF)
	a = m.M
	w = mD
	goto cr
cs:
	if e == 0 {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	mE = m.G5
	if x != mE {
		goto dk
	}
	ah = d
	W = w
g:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = im
	in = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[54])))
	dy = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[55])))
	nL = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dy, nL)
	a = m.M
	if bx == im {
		goto dl
	}
	io = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < io {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = io + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	ai = bx
dn:
	nP = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nQ = m.G27
	if nP == nQ {
		goto do
	}
	a4 = 0
	by = ai
	iv = -2147483647
	iw = en
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	nR = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	nS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[56])))
	if aJ == 0 {
		goto dq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ix {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ix + 1
dr:
	iy = m.Env.PyObject_Vectorcall(m, by, iw, iv, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iy
	if a4 == 0 {
		goto V
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iz {
		goto V
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iA
	if iA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	iD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iD {
		goto bb
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iE
	if iE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if iy != 0 {
		goto ds
	}
dq:
	dE = 0
	goto R
dk:
	mF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[38])))
	mG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gK == 0 {
		goto dt
	}
	mH = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, x, gJ)
	a = m.M
	A = mH
du:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if A != 0 {
		goto dv
	}
	i9 = d
	ja = w
	jb = s
	jc = 613
	goto ay
dt:
	mI = m.Env.PyObject_GetAttr(m, x, gJ)
	a = m.M
	A = mI
	goto du
dv:
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gL {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gL + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	u = m.Env.PyObject_VectorcallMethod(m, mK, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if gM < 1073741824 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
W:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	if u != 0 {
		goto dy
	}
	aj = d
	ak = gQ
	al = c
	am = w
	an = 0
	ao = 613
	goto c
dx:
	da = gM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gO = da
dA:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gP
	if gP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto W
dz:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto W
	}
	gO = gN
	goto dA
dy:
	gR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gR + 1
dB:
	if d == 0 {
		goto X
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto X
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gT
	if gT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gU {
		goto bc
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gV
	if gV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bc:
	mL = m.G5
	if b7 == mL {
		ah = u
		W = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	gW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gW {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gW + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	a1 = m.Env.PyObject_VectorcallMethod(m, mN, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gX {
		goto bd
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gY
	if gY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bd:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	if a1 == db {
		goto e
	}
	mO = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[36])))
	aA = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aA == 0 {
		goto dD
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mP)+136))
	if g1 != 0 {
		goto dE
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g2 {
		v = aA
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = g2 + 1
	v = aA
be:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g4
	mS = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[37])))
	aB = m.Env.X_PyType_Lookup(m, g5, g6)
	a = m.M
	if aB == g4 {
		goto dF
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dc)+136))
	if g7 != 0 {
		goto dG
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		af = aB
		de = dc
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = g8 + 1
	af = aB
	de = dc
bf:
	mU = m.G27
	if de == mU {
		goto dH
	}
	bs = af
	hd = 0
	he = -2147483648
	hf = cG
dI:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hd
	mV = Fn4652(m, bs, hf, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mV
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 == hg {
		goto Y
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hh {
		goto Y
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hi
	if hi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		goto bg
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca == 0 {
		goto Z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hl {
		goto bh
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hm
	if hm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hn = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bi:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(cb)+92))
	dh = mW
dJ:
	aC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if aC == 0 {
		goto dK
	}
	mX = m.G5
	if aC != mX {
		goto dL
	}
dK:
	hp = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hp != 0 {
		dh = hp
		goto dJ
	}
	di = 0
	aD = di
	aE = di
	aF = di
dM:
	hs = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[54])))
	dk = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[45])))
	m0 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mZ, dk, m0)
	a = m.M
	if bt == 0 {
		goto dN
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ht {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	aG = bt
dP:
	m6 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[47])))
	m7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hB == 0 {
		goto dQ
	}
	m8 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, aG, hA)
	a = m.M
	aH = m8
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	a2 = 626
	dm = 0
	if aH != 0 {
		goto dS
	}
	S = 0
	T = dm
	U = a2
b:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4632(m, nC)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = id
	Fn4632(m, T)
	a = m.M
	Fn4632(m, S)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4632(m, nD)
	a = m.M
	ie = m.G1
	Fn4655(m, ie+25899, U, ie+2246)
	a = m.M
	Fn4798(m, cb, b+64, b+76, b+68)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	bw = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if bw == id {
		goto aa
	}
	V = Fn4689(m, v, bw)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ig {
		goto bj
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ih
	if ih != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bj:
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto bk
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bk:
	if V == 0 {
		goto aa
	}
	nE = m.G22
	if V == nE {
		goto bl
	}
	nF = m.G21
	if V == nF {
		goto bl
	}
	nG = m.G5
	if V != nG {
		goto dT
	}
bl:
	nH = m.G22
	dw = base.B2i32(V == nH)
dU:
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ik {
		goto bm
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = il
	if il != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	if dw < 0 {
		goto aa
	}
	if dw != 0 {
		goto dV
	}
	nJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4678(m, nJ, dt, du, dv)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
aa:
	Fn4807(m, cb, aE, aD, aF)
	a = m.M
	i5 = u
	i6 = w
	i7 = 0
	i8 = 625
	goto az
dE:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aA, a1, gZ)
	a = m.M
	if g3 == 0 {
		goto e
	}
	v = g3
	goto be
dD:
	mQ = m.G4
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	m.Env.PyErr_SetObject(m, mR, g0)
	a = m.M
	goto e
bn:
	S = hy
	T = 0
	U = hz
	goto b
Z:
	hw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hw {
		goto e
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hx
	if hx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
dF:
	m4 = m.G4
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetObject(m, m5, g6)
	a = m.M
	goto Z
dG:
	dd = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, aB, a1, g5)
	a = m.M
	if dd == 0 {
		goto Z
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	af = dd
	de = mT
	goto bf
dH:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	df = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = g9 + 1
dW:
	ha = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ha {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ha + 1
dX:
	hb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	bs = df
	hd = b8
	he = 1
	hf = b + 32
	goto dI
dL:
	hq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hq + 1
dY:
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hr {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hr + 1
dZ:
	mY = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	aD = aC
	aE = dj
	aF = mY
	goto dM
dN:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto bp
	}
	m1 = m.G13
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, hu, m2)
	a = m.M
	if m3 != 0 {
		goto d0
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hv
	hy = hv
	hz = 626
	goto bn
bp:
	dl = Fn4658(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	if dl != 0 {
		aG = dl
		goto dP
	}
	hy = 0
	hz = 626
	goto bn
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dQ:
	m9 = m.Env.PyObject_GetAttr(m, aG, hA)
	a = m.M
	aH = m9
	goto dR
dS:
	hC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hC {
		goto bq
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hD
	if hD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bq:
	na = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[42])))
	nb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if hF == 0 {
		goto d1
	}
	nc = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, u, hE)
	a = m.M
	cc = nc
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	if cc != 0 {
		goto d3
	}
	S = aH
	T = dm
	U = 627
	goto b
d1:
	nd = m.Env.PyObject_GetAttr(m, u, hE)
	a = m.M
	cc = nd
	goto d2
d3:
	R = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if R == 0 {
		S = aH
		T = dm
		U = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cc
	ne = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[49])))
	nf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hH == 0 {
		goto d4
	}
	ng = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l2, hG)
	a = m.M
	B = ng
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	if B != 0 {
		goto d6
	}
	S = aH
	T = R
	U = 628
	goto b
d4:
	nh = m.Env.PyObject_GetAttr(m, l2, hG)
	a = m.M
	B = nh
	goto d5
d6:
	ni = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nj = m.G29
	if ni != nj {
		goto d7
	}
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		hJ = dn
		goto d8
	}
	hI = dn + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	hJ = hI
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	dp = hJ
	bu = B
d9:
	if 1073741823 < dp {
		goto br
	}
	hK = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hK
	if hK != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aI = m.Env.PyNumber_Add(m, R, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		goto ea
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = nl
	T = R
	U = a2
	goto b
d7:
	do = m.Env.PySequence_Tuple(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	if do == 0 {
		S = aH
		T = R
		U = a2
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, uint32(B)))
	dp = nk
	bu = do
	goto d9
ea:
	hL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hL {
		goto bs
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hM
	if hM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto bt
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hO
	if hO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nm)+64))
	if hP == 0 {
		goto eb
	}
	nn = m.G1
	no = m.Env.Py_EnterRecursiveCall(m, nn+12537)
	a = m.M
	if no != 0 {
		goto ab
	}
	hQ = 0
	dq = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, ag, aI, hQ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dq == hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	bv = dq
ed:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		goto bu
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	if hT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto bw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bw:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hY
	if aE == hY {
		goto ac
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto ac
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	if aD == 0 {
		goto ad
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h1 {
		goto ad
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h2
	if h2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ad:
	if aF == 0 {
		goto ae
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h3 {
		goto ae
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h4
	if h4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	nt = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[46])))
	nu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nu)+64))
	if h6 != 0 {
		goto ee
	}
	nv = m.Env.PyObject_Call(m, v, h5, int32(0))
	a = m.M
	a3 = nv
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h8 {
		goto by
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h9
	if h9 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
by:
	if a3 != 0 {
		goto ef
	}
	ia = 0
	aj = u
	ak = ia
	al = c
	am = bv
	an = ia
	ao = 625
	goto c
eb:
	dr = 0
	ds = m.Env.PyObject_Call(m, ag, aI, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	if ds == dr {
		S = ag
		T = dr
		U = a2
		goto b
	}
	bv = ds
	goto ed
ab:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hR
	S = ag
	T = hR
	U = a2
	goto b
ec:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto ab
	}
	nq = m.G1
	nr = m.G16
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	m.Env.PyErr_SetString(m, ns, nq+50997)
	a = m.M
	goto ab
ee:
	nw = m.G1
	nx = m.Env.Py_EnterRecursiveCall(m, nw+12537)
	a = m.M
	if nx != 0 {
		goto bz
	}
	h7 = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, v, h5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if h7 != 0 {
		a3 = h7
		goto bx
	}
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny != 0 {
		goto bz
	}
	nz = m.G1
	nA = m.G16
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.Env.PyErr_SetString(m, nB, nz+50997)
	a = m.M
bz:
	a3 = 0
	goto bx
ef:
	ib = *(*int32)(unsafe.Add(a, uint32(a3)))
	if !(ib <= 1073741823) {
		ah = u
		W = bv
		goto g
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ic
	if ic != 0 {
		ah = u
		W = bv
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ah = u
	W = bv
	goto g
dV:
	Fn4632(m, dt)
	a = m.M
	Fn4632(m, du)
	a = m.M
	Fn4632(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4807(m, cb, aE, aD, aF)
	a = m.M
	ah = u
	W = w
	goto g
dT:
	nI = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dw = nI
	goto dU
dl:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto bA
	}
	nM = m.G13
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, ip, nN)
	a = m.M
	if nO != 0 {
		goto eg
	}
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iq
	dE = iq
	goto R
bA:
	dz = Fn4658(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	if dz == 0 {
		dE = s
		goto R
	}
	ai = dz
	goto dn
eg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
do:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ir {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ir + 1
eh:
	is = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < is {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = is + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	it = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < it {
		goto bB
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iu
	if iu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bB:
	a4 = cd
	by = ce
	iv = 2
	iw = b + 32
	goto dp
ds:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		goto af
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iF {
		goto af
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iG
	if iG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	iH = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[54])))
	dB = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[58])))
	nU = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dB, nU)
	a = m.M
	if bz == dA {
		goto ej
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iI {
		X = bz
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iI + 1
	X = bz
bC:
	nY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nZ = m.G27
	if nY == nZ {
		goto ek
	}
	iP = -2147483645
	bA = X
	iQ = 0
	iR = en
el:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iQ
	n0 = Fn4652(m, bA, iR, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == 0 {
		goto ag
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iS {
		goto ag
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iT
	if iT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iU {
		goto bD
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iV
	if iV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bD:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ci == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iW {
		goto bE
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iX
	if iX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bE:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	n1 = m.Env.PyDict_SetItem(m, C, aT, cf)
	a = m.M
	if n1 < dD {
		goto co
	}
	iY = ah
	iZ = cf
	i0 = W
	goto aB
ej:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto em
	}
	nV = m.G13
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, iJ, nW)
	a = m.M
	if nX == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	iK = Fn4658(m, dB)
	a = m.M
	if iK == 0 {
		goto S
	}
	X = iK
	goto bC
ek:
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	dC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iL {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = iL + 1
en:
	iM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iM {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iM + 1
eo:
	iN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iN {
		goto bF
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iO
	if iO != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	iP = 4
	bA = dC
	iQ = cg
	iR = b + 32
	goto el
b4:
	n5 = m.G1
	n6 = m.Env.Py_EnterRecursiveCall(m, n5+12537)
	a = m.M
	if n6 != 0 {
		goto bG
	}
	jq = m.T0[jp].(func(*base.Module, int32, int32, int32) int32)(m, q, a9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jq != 0 {
		F = jq
		goto an
	}
	n7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n7 != 0 {
		goto bG
	}
	n8 = m.G1
	n9 = m.G16
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	m.Env.PyErr_SetString(m, oa, n8+50997)
	a = m.M
bG:
	F = 0
	goto an
b5:
	of = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	dF = of
	goto b6
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gu, nC, b, gv, de, gw, ep, gx, eq, gy, er, gz, nD, nE, es, gA int32
	var et, gB, eu, gC, df, nF, nG, nH, nI, nJ, gD, gE, ev, ew, nK, ex int32
	var ey, aJ, aK, nL, nM, nN, nO, gF, gG, gH, z, k, nP, ez, nQ, bc int32
	var gI, gJ, nR, nS, nT, gK, A, nU, nV, eA, eB, gL, gM, gN, gO, bd int32
	var gP, aL, gQ, gR, d, gS, gT, gU, gV, nW, nX, nY, nZ, gW, n0, c int32
	var n1, n2, n3, n4, n5, gX, n6, n7, gY, af, n8, gZ, n9, g0, oa, ob int32
	var B, g1, g2, be, oc, g3, od, g4, oe, of, aM, dg, g5, g6, g7, g8 int32
	var g9, ha, og, hb, oh, hc, oi, oj, f, hd, he, ok, eC, ol, bf, hf int32
	var hg, om, on, oo, hh, C, op, hi, oq, hj, or, os, v, eD, N, hk int32
	var hl, hm, ot, eE, ou, bg, hn, ho, ov, ow, ox, hp, D, oy, oz, eF int32
	var eG, hq, hr, hs, ht, aN, bh, hu, hv, bi, hw, hx, hy, hz, oA, oB int32
	var eH, eI, hA, hB, hC, hD, hE, aO, hF, bj, aP, hG, hH, hI, hJ, hK int32
	var hL, oC, ag, hM, oD, oE, E, hN, hO, hP, hQ, hR, hS, hT, hU, eJ int32
	var hV, hW, hX, bk, oF, hY, hZ, ah, oG, h0, h1, oH, oI, h2, l, oJ int32
	var h3, h4, ai, eK, h5, h6, eL, oK, O, eM, oL, eN, eO, h7, h8, h9 int32
	var ia, bl, aQ, ib, ic, id, aj, ie, ig, ih, ii, ij, ik, oM, il, oN int32
	var oO, dh, im, in, oP, oQ, di, io, ip, oR, iq, ir, is, eP, it, iu int32
	var iv, oS, oT, eQ, eR, iw, ix, iy, eS, iz, iA, iB, iC, oU, g, iD int32
	var oV, oW, iE, iF, oX, F, oY, iG, oZ, iH, o0, o1, ak, o2, dj, o3 int32
	var o4, eT, eU, iI, iJ, iK, iL, dk, iM, aR, iN, o5, al, iO, bm, iP int32
	var iQ, iR, iS, iT, iU, eV, iV, iW, iX, o6, dl, o7, o8, bn, bo, iY int32
	var iZ, eW, eX, i0, i1, dm, am, bp, dn, n, i2, i3, i4, i5, i6, o9 int32
	var i7, pa, pb, i8, pc, pd, pe, an, pf, i9, pg, ph, ja, pi, do, jb int32
	var jc, pj, jd, pk, je, pl, pm, q, jf, pn, jg, po, pp, jh, ji, jj int32
	var eY, jk, jl, jm, pq, jn, jo, o, pr, ps, jp, pt, P, pu, pv, eZ int32
	var e0, jq, jr, js, jt, bq, ju, e1, jv, r, jw, jx, e2, pw, px, py int32
	var pz, pA, jy, jz, pB, jA, pC, jB, pD, jC, pE, pF, s, jD, pG, jE int32
	var pH, pI, e3, jF, jG, e4, jH, jI, jJ, jK, jL, jM, pJ, pK, jN, jO int32
	var jP, jQ, dp, dq, aS, dr, jR, Q, jS, br, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ds, pL, pM, pN, pO, fd, bs, fe, bt, pP, jT, ff, bu, jU int32
	var dt, bv, R, fg, fh, e, jV, pQ, fi, pR, aT, pS, jW, pT, pU, pV int32
	var i, ao, bw, jX, jY, pW, S, pX, jZ, pY, fj, pZ, bx, j0, j1, p0 int32
	var p1, p2, p3, p4, j2, G, p5, j3, p6, j4, p7, p8, t, p9, j5, j6 int32
	var qa, j7, qb, j8, qc, qd, j, qe, j9, ka, fk, qf, kb, kc, qg, qh int32
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, du, qr, fl, qs, fm, dv, kd int32
	var w, ke, qt, qu, kf, qv, qw, by, kg, kh, fn, ki, kj, qx, qy, fo int32
	var fp, kk, kl, km, kn, aU, ko, kp, bz, qz, qA, dw, kq, kr, ks, kt int32
	var ku, kv, qB, kw, kx, ky, qC, fq, qD, bA, kz, kA, qE, qF, qG, qH int32
	var qI, kB, H, qJ, kC, qK, kD, qL, qM, x, qN, kE, kF, kG, qO, fr int32
	var qP, bB, kH, kI, qQ, qR, qS, qT, qU, kJ, aV, qV, qW, fs, ft, kK int32
	var kL, kM, kN, kO, aW, kP, bC, qX, qY, dx, kQ, kR, kS, kT, kU, kV int32
	var qZ, kW, kX, kY, kZ, q0, fu, q1, bD, k0, k1, q2, q3, q4, q5, q6 int32
	var k2, I, q7, k3, q8, k4, q9, ra, y, rb, k5, k6, ap, u, k7, rc int32
	var rd, bE, bF, k8, k9, fv, fw, la, lb, T, aq, dy, dz, lc, p, ld int32
	var le, lf, lg, lh, li, re, rf, lj, lk, ll, dA, lm, ln, rg, lo, rh int32
	var fx, dB, dC, dD, lp, dE, h, bG, lq, ar, as, ri, rj, lr, rk, fy int32
	var ls, fz, lt, lu, fA, fB, lv, lw, rl, rm, rn, lx, ly, lz, ro, rp int32
	var fC, fD, lA, lB, lC, lD, fE, lE, lF, bH, lG, lH, lI, lJ, lK, fF int32
	var lL, fG, lM, aX, lN, lO, lP, rq, fH, rr, bI, lQ, lR, rs, rt, ru int32
	var lS, J, rv, lT, rw, lU, rx, ry, K, lV, lW, rz, rA, fI, fJ, lX int32
	var lY, lZ, l4, aY, bJ, l5, l6, at, l7, l8, l9, ma, fK, rB, fL, rC int32
	var fM, mb, mc, dF, md, me, au, av, aw, ax, rD, fN, fO, mf, fP, mg int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, mh, f0, f1, f2, mi, mj int32
	var mk, ml, mm, mn, mo, mp, dG, mq, bK, bL, bM, f3, dH, dI, mr, ms int32
	var mt, mu, dJ, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, mN int32
	var mO, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, mP, mQ, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, mR, mS, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, gh, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, mT int32
	var mU, cM, cN, cO, cP, cQ, ay, cR, az, cS, cT, cU, cV, mV, mW, mX int32
	var mY, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, mZ, m0, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, m1, m2, ef, eg, eh, m3, m4, m5, m6, gi int32
	var cW, cX, cY, cZ, c0, c1, c2, m7, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, m8, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, aA, aB, aC int32
	var aD, L, aE, aF, aG, aH, aI, m9, na, c3, c4, c5, ae, c6, c7, c8 int32
	var c9, da, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int32
	var ei, np, nq, ej, nr, ns, ek, nt, nu, db, el, rE, rF, rG, em, nv int32
	var nw, en, nx, ny, eo, nz, nA, nB, dc, dd int32
	var rH, rI int64
	_, _ = nH, rG
	gu = 0
	nC = m.G0
	b = nC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	gv = m.G1
	rH = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rI
	if l3 == gu {
		goto ak
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if de < 0 {
		goto h
	}
	if de == 0 {
		goto ak
	}
	gw = l1 + l2<<2
	switch l2 {
	case 0:
		goto bR
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = df + 68042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df + 27185
	nF = m.G10
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, df+122245, b)
	a = m.M
i:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en == 0 {
		goto w
	}
	nx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nx {
		goto w
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ny
	if ny != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
w:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eo == 0 {
		goto x
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nz {
		goto x
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nA
	if nA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
x:
	nB = m.G1
	Fn4944(m, nB+67991, 1031, nB+3579)
	a = m.M
	dc = b
	dd = 0
j:
	m.G0 = dc + 96
	return dd
h:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if em == 0 {
		goto i
	}
	nv = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nv {
		goto i
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nw
	if nw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = el + 68042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el + 27185
	rE = m.G10
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, el+122245, b+32)
	a = m.M
	goto h
bU:
	db = aK + 2
	goto d
bV:
	db = aK + 3
	goto d
bW:
	db = l2 + ew
	goto d
k:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[61])))
	ez = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[62])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nP, ez, nQ)
	a = m.M
	if bc == 0 {
		goto bX
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gI {
		A = bc
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gI + 1
	A = bc
an:
	nU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nV = m.G27
	if nU == nV {
		goto bY
	}
	bd = A
	gP = b + 84
	aL = 0
	gQ = -2147483648
bZ:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	d = Fn4931(m, bd, gP, gQ)
	a = m.M
	if aL == gR {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gS {
		goto y
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gT
	if gT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		goto ao
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ao:
	if d == 0 {
		goto z
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[63])))
	nY = m.Env.PyObject_GetOptionalAttr(m, z, nX, b+80)
	a = m.M
	if nY != 0 {
		goto b0
	}
	nZ = m.G5
	gW = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < gW {
		goto ap
	}
	n0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n0))) = gW + 1
ap:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[64])))
	pN = m.Env.PyObject_GetOptionalAttr(m, z, pM, b+80)
	a = m.M
	if pN != 0 {
		goto b1
	}
	pO = m.G5
	fd = *(*int32)(unsafe.Add(a, uint32(pO)))
	if fd < 1073741824 {
		goto b2
	}
	bs = 0
	fe = m.G5
	aA = bs
	aB = bs
	aC = b
	aD = fe
	L = d
	aE = fe
	aF = bs
	aG = bs
	aH = bs
	aI = fe
b:
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m9 {
		goto aq
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = na
	if na != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	c3 = aA
	c4 = aI
	c5 = aB
	ae = aC
	c6 = aD
	c7 = aE
	c8 = aF
	c9 = aG
	da = aH
b3:
	if c6 == 0 {
		goto A
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nb {
		goto A
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nc
	if nc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
A:
	if c8 == 0 {
		goto B
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nd {
		goto B
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ne
	if ne != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
B:
	if c9 == 0 {
		goto C
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nf {
		goto C
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ng
	if ng != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
C:
	if c3 == 0 {
		goto D
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nh {
		goto D
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ni
	if ni != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
D:
	if c5 == 0 {
		goto E
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nj {
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nk
	if nk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
E:
	if da == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
F:
	if c4 == 0 {
		goto G
	}
	nn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nn {
		goto G
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = no
	if no != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
G:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if ei == 0 {
		goto H
	}
	np = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < np {
		goto H
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nq
	if nq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	if ej == 0 {
		goto I
	}
	nr = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nr {
		goto I
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ns
	if ns != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
I:
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	if ek == 0 {
		dc = ae
		dd = c7
		goto j
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < nt {
		dc = ae
		dd = c7
		goto j
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = nu
	if nu != 0 {
		dc = ae
		dd = c7
		goto j
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	dc = ae
	dd = c7
	goto j
ar:
	gD = 3
	gE = l2 & gD
	if gE == gD {
		ey = l2
		goto b4
	}
	ev = b + 56 + l2<<2
	ew = 0
b5:
	nK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if nK == 0 {
		goto bW
	}
	ex = ew + 1
	if gE^ex != 3 {
		ev = ev + 4
		ew = ex
		goto b5
	}
	ey = l2 + ex
b4:
	if uint32(l2) < 3 {
		goto k
	}
	aJ = b + 56 + ey<<2
	aK = ey
b6:
	nL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if nL == 0 {
		db = aK
		goto d
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if nM != 0 {
		goto b7
	}
	db = aK + 1
	goto d
bR:
	nI = m.G1
	nJ = Fn5146(m, l3, gw, b+80, b+56, l2, de, nI+68042)
	a = m.M
	if nJ < 0 {
		goto h
	}
	goto ar
ak:
	if l2 != 3 {
		goto bT
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	gA = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < gA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = gA + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < gB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = gB + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	goto k
al:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	gz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gz {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gz + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	nD = m.G1
	nE = Fn5146(m, l3, gw, b+80, b+56, l2, de, nD+68042)
	a = m.M
	if nE < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ar
am:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gy {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gy + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	goto al
bS:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gx {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = gx + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	goto am
b7:
	nN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if nN == 0 {
		goto bU
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if nO == 0 {
		goto bV
	}
	gF = aK + 4
	if gF != 3 {
		aJ = aJ + 16
		aK = gF
		goto b6
	}
	goto k
as:
	if gp == 0 {
		c3 = gj
		c4 = gk
		c5 = gl
		ae = gm
		c6 = gn
		c7 = gq
		c8 = gr
		c9 = gs
		da = gt
		goto b3
	}
	aA = gj
	aB = gl
	aC = gm
	aD = gn
	L = gp
	aE = gq
	aF = gr
	aG = gs
	aH = gt
	aI = gk
	goto b
a:
	m8 = m.G1
	Fn4944(m, m8+67991, ab, m8+3579)
	a = m.M
	gj = U
	gk = V
	gl = W
	gm = X
	gn = Y
	gp = Z
	gq = 0
	gr = aa
	gs = ac
	gt = ad
	goto as
e:
	m7 = 0
	U = cW
	V = m7
	W = cX
	X = b
	Y = cY
	Z = cZ
	aa = c0
	ab = c1
	ac = c2
	ad = m7
	goto a
at:
	gi = 0
	cW = gi
	cX = gi
	cY = m3
	cZ = m4
	c0 = m5
	c1 = m6
	c2 = gi
	goto e
l:
	m3 = ef
	m4 = eg
	m5 = 0
	m6 = eh
	goto at
au:
	ef = 0
	eg = m1
	eh = m2
	goto l
z:
	m1 = 0
	m2 = 1032
	goto au
bX:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto ce
	}
	nR = m.G13
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, gJ, nS)
	a = m.M
	if nT == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	gK = Fn4947(m, ez)
	a = m.M
	if gK == 0 {
		goto z
	}
	A = gK
	goto an
bY:
	eA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < gL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = gL + 1
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < gM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = gM + 1
cg:
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto av
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	bd = eA
	gP = b + 80
	aL = eB
	gQ = 1
	goto bZ
m:
	U = d6
	V = d7
	W = 0
	X = d8
	Y = d9
	Z = ea
	aa = eb
	ab = ec
	ac = ed
	ad = ee
	goto a
aw:
	mZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < mZ {
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		ea = d0
		eb = d1
		ec = d2
		ed = d3
		ee = d4
		goto m
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = m0
	if m0 != 0 {
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		ea = d0
		eb = d1
		ec = d2
		ed = d3
		ee = d4
		goto m
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	d6 = dW
	d7 = dX
	d8 = dY
	d9 = dZ
	ea = d0
	eb = d1
	ec = d2
	ed = d3
	ee = d4
	goto m
n:
	if az == 0 {
		goto J
	}
	mV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mV {
		goto J
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mW
	if mW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mX {
		goto K
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mY
	if mY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if cV == 0 {
		d6 = cM
		d7 = cN
		d8 = cO
		d9 = cP
		ea = cQ
		eb = cR
		ec = cS
		ed = cT
		ee = cU
		goto m
	}
	dW = cM
	dX = cN
	dY = cO
	dZ = cP
	d0 = cQ
	d1 = cR
	d2 = cS
	d3 = cT
	d4 = cU
	d5 = cV
	goto aw
L:
	mT = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mT {
		cM = cz
		cN = cA
		cO = cB
		cP = cC
		cQ = cD
		ay = cE
		cR = cF
		az = cG
		cS = cH
		cT = cI
		cU = cJ
		cV = cK
		goto n
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = mU
	if mU != 0 {
		cM = cz
		cN = cA
		cO = cB
		cP = cC
		cQ = cD
		ay = cE
		cR = cF
		az = cG
		cS = cH
		cT = cI
		cU = cJ
		cV = cK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cM = cz
	cN = cA
	cO = cB
	cP = cC
	cQ = cD
	ay = cE
	cR = cF
	az = cG
	cS = cH
	cT = cI
	cU = cJ
	cV = cK
	goto n
o:
	gh = 0
	if cy == gh {
		cM = gh
		cN = cn
		cO = co
		cP = cp
		cQ = cq
		ay = cr
		cR = cs
		az = ct
		cS = cu
		cT = cv
		cU = cw
		cV = cx
		goto n
	}
	cz = gh
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = cu
	cI = cv
	cJ = cw
	cK = cx
	cL = cy
	goto L
M:
	mR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mR {
		cn = ca
		co = cc
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		ct = ch
		cu = ci
		cv = cj
		cw = ck
		cx = cl
		cy = cm
		goto o
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mS
	if mS != 0 {
		cn = ca
		co = cc
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		ct = ch
		cu = ci
		cv = cj
		cw = ck
		cx = cl
		cy = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	cn = ca
	co = cc
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	ct = ch
	cu = ci
	cv = cj
	cw = ck
	cx = cl
	cy = cm
	goto o
p:
	if b0 == 0 {
		cn = bZ
		co = b
		cp = b1
		cq = d
		cr = b2
		cs = b3
		ct = b4
		cu = b5
		cv = b6
		cw = b7
		cx = b8
		cy = b9
		goto o
	}
	ca = bZ
	cb = b0
	cc = b
	cd = b1
	ce = d
	cf = b2
	cg = b3
	ch = b4
	ci = b5
	cj = b6
	ck = b7
	cl = b8
	cm = b9
	goto M
ax:
	mP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mP {
		bZ = dK
		b0 = dL
		b1 = dM
		b2 = dN
		b3 = dO
		b4 = dP
		b5 = dQ
		b6 = dR
		b7 = dS
		b8 = dU
		b9 = dV
		goto p
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mQ
	if mQ != 0 {
		bZ = dK
		b0 = dL
		b1 = dM
		b2 = dN
		b3 = dO
		b4 = dP
		b5 = dQ
		b6 = dR
		b7 = dS
		b8 = dU
		b9 = dV
		goto p
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	bZ = dK
	b0 = dL
	b1 = dM
	b2 = dN
	b3 = dO
	b4 = dP
	b5 = dQ
	b6 = dR
	b7 = dS
	b8 = dU
	b9 = dV
	goto p
q:
	if bW == 0 {
		bZ = bN
		b0 = bO
		b1 = bP
		b2 = bQ
		b3 = bR
		b4 = bS
		b5 = bT
		b6 = bU
		b7 = bV
		b8 = bX
		b9 = bY
		goto p
	}
	dK = bN
	dL = bO
	dM = bP
	dN = bQ
	dO = bR
	dP = bS
	dQ = bT
	dR = bU
	dS = bV
	dT = bW
	dU = bX
	dV = bY
	goto ax
r:
	mN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mN {
		bN = a0
		bO = a1
		bP = a2
		bQ = a3
		bR = a4
		bS = a5
		bT = a6
		bU = a7
		bV = a8
		bW = a9
		bX = ba
		bY = bb
		goto q
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mO
	if mO != 0 {
		bN = a0
		bO = a1
		bP = a2
		bQ = a3
		bR = a4
		bS = a5
		bT = a6
		bU = a7
		bV = a8
		bW = a9
		bX = ba
		bY = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	bN = a0
	bO = a1
	bP = a2
	bQ = a3
	bR = a4
	bS = a5
	bT = a6
	bU = a7
	bV = a8
	bW = a9
	bX = ba
	bY = bb
	goto q
ay:
	gg = 0
	if f4 == gg {
		bN = f5
		bO = f6
		bP = f7
		bQ = f8
		bR = f9
		bS = ga
		bT = gb
		bU = gc
		bV = gd
		bW = ge
		bX = gg
		bY = gf
		goto q
	}
	aZ = f4
	a0 = f5
	a1 = f6
	a2 = f7
	a3 = f8
	a4 = f9
	a5 = ga
	a6 = gb
	a7 = gc
	a8 = gd
	a9 = ge
	ba = gg
	bb = gf
	goto r
az:
	mM = 0
	f4 = mC
	f5 = mD
	f6 = mE
	f7 = mF
	f8 = mG
	f9 = mM
	ga = mH
	gb = mI
	gc = mM
	gd = mJ
	ge = mK
	gf = mL
	goto ay
aA:
	mB = 0
	U = mv
	V = mw
	W = mB
	X = b
	Y = mx
	Z = d
	aa = my
	ab = mz
	ac = mA
	ad = mB
	goto a
s:
	mr = m.G5
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < ms {
		mu = mr
		goto ch
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = ms + 1
	mu = mt
ch:
	dJ = 0
	aA = dJ
	aB = dJ
	aC = b
	aD = dH
	L = d
	aE = mu
	aF = 0
	aG = dJ
	aH = dJ
	aI = dI
	goto b
f:
	f3 = 0
	U = f3
	V = e
	W = f3
	X = b
	Y = bK
	Z = d
	aa = bL
	ab = bM
	ac = f3
	ad = i
	goto a
aB:
	bK = mq
	bL = S
	bM = 1076
	goto f
aC:
	dG = 0
	ca = mj
	cb = mk
	cc = b
	cd = ml
	ce = d
	cf = dG
	cg = mm
	ch = dG
	ci = mn
	cj = mo
	ck = mp
	cl = dG
	cm = dG
	goto M
N:
	mi = 0
	mj = e
	mk = f0
	ml = f1
	mm = mi
	mn = f2
	mo = mi
	mp = i
	goto aC
O:
	mh = 0
	dK = fQ
	dL = fR
	dM = fS
	dN = fT
	dO = mh
	dP = fU
	dQ = fV
	dR = mh
	dS = fW
	dT = fX
	dU = fY
	dV = fZ
	goto ax
b0:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == 0 {
		m1 = d
		m2 = 1034
		goto au
	}
	n1 = m.G5
	if c == n1 {
		goto ap
	}
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[65])))
	n4 = m.Env.PyObject_GetOptionalAttr(m, c, n3, b+80)
	a = m.M
	if n4 != 0 {
		goto ci
	}
	n5 = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < gX {
		goto cj
	}
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n6))) = gX + 1
cj:
	n7 = m.G5
	af = n7
ck:
	n8 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[63])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if g0 == 0 {
		goto cl
	}
	oa = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, d, gZ)
	a = m.M
	B = oa
cm:
	g1 = 1043
	g2 = 0
	if B != 0 {
		goto cn
	}
	be = 0
	e5 = af
	e6 = be
	e7 = be
	e8 = g2
	e9 = g1
	fa = be
	fb = be
	fc = be
aD:
	ds = 0
	aZ = e5
	a0 = e6
	a1 = e7
	a2 = c
	a3 = ds
	a4 = e8
	a5 = ds
	a6 = e9
	a7 = fa
	a8 = fb
	a9 = fc
	ba = ds
	bb = ds
	goto r
ci:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gY != 0 {
		af = gY
		goto ck
	}
	ef = c
	eg = d
	eh = 1043
	goto l
cl:
	ob = m.Env.PyObject_GetAttr(m, d, gZ)
	a = m.M
	B = ob
	goto cm
cn:
	oc = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[65])))
	od = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if g4 == 0 {
		goto co
	}
	oe = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, B, g3)
	a = m.M
	aM = oe
cp:
	if aM != 0 {
		goto cq
	}
	dg = 0
	e5 = af
	e6 = dg
	e7 = B
	e8 = g2
	e9 = g1
	fa = dg
	fb = dg
	fc = dg
	goto aD
co:
	of = m.Env.PyObject_GetAttr(m, B, g3)
	a = m.M
	aM = of
	goto cp
cq:
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g5 {
		goto aE
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g6
	if g6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	g7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g7 {
		goto aF
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g8
	if g8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	g9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	if af == aM {
		dH = c
		dI = 0
		goto s
	}
	og = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[66])))
	oh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hc == 0 {
		goto cr
	}
	oi = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, k, hb)
	a = m.M
	f = oi
cs:
	if f != 0 {
		goto ct
	}
	ef = c
	eg = d
	eh = 1050
	goto l
cr:
	oj = m.Env.PyObject_GetAttr(m, k, hb)
	a = m.M
	f = oj
	goto cs
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hd {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hd + 1
cu:
	he = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[61])))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[67])))
	ol = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ok, eC, ol)
	a = m.M
	if bf == 0 {
		goto cv
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hf {
		C = bf
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hf + 1
	C = bf
aH:
	op = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[68])))
	oq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if hj == 0 {
		goto cw
	}
	or = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, C, hi)
	a = m.M
	v = or
cx:
	eD = 1050
	if v != 0 {
		goto cy
	}
	N = 0
	aZ = f
	a0 = N
	a1 = f
	a2 = c
	a3 = C
	a4 = N
	a5 = N
	a6 = eD
	a7 = N
	a8 = N
	a9 = N
	ba = N
	bb = N
	goto r
aI:
	br = 0
	e5 = f
	e6 = br
	e7 = f
	e8 = br
	e9 = jS
	fa = br
	fb = br
	fc = br
	goto aD
aJ:
	jS = 1050
	goto aI
cv:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto cz
	}
	om = m.G13
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_GivenExceptionMatches(m, hg, on)
	a = m.M
	if oo == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	hh = Fn4947(m, eC)
	a = m.M
	if hh == 0 {
		goto aJ
	}
	C = hh
	goto aH
cw:
	os = m.Env.PyObject_GetAttr(m, C, hi)
	a = m.M
	v = os
	goto cx
cy:
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hk {
		goto aK
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hl
	if hl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	hm = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[61])))
	eE = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[69])))
	ou = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ot, eE, ou)
	a = m.M
	if bg == 0 {
		goto cA
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		D = bg
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hn + 1
	D = bg
aL:
	oy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oz = m.G27
	if oy == oz {
		goto cB
	}
	aN = 0
	bh = D
	hu = b + 84
	hv = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bi = Fn4931(m, bh, hu, hv)
	a = m.M
	if aN == 0 {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hw {
		goto P
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hx
	if hx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	hy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hy {
		goto aM
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hz
	if hz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	if bi == 0 {
		goto Q
	}
	oA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oB = m.G27
	if oA == oB {
		goto cD
	}
	hE = b + 84
	aO = 0
	hF = -2147483646
	bj = v
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = Fn4931(m, bj, hE, hF)
	a = m.M
	if aO == 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hG {
		goto R
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH
	if hH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
R:
	hI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hI {
		goto aN
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hJ
	if hJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aN:
	hK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aO:
	if aP == 0 {
		jS = eD
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	oC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[70])))
	if ag != 0 {
		goto cF
	}
	hV = f
	hW = f
	hX = aP
cG:
	bk = 0
	mC = hV
	mD = bk
	mE = hW
	mF = c
	mG = bk
	mH = bk
	mI = 1050
	mJ = bk
	mK = bk
	mL = hX
	goto az
Q:
	Q = 0
	aZ = f
	a0 = Q
	a1 = f
	a2 = c
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = eD
	a7 = Q
	a8 = Q
	a9 = Q
	ba = v
	bb = Q
	goto r
cA:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto cH
	}
	ov = m.G13
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, ho, ow)
	a = m.M
	if ox == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	hp = Fn4947(m, eE)
	a = m.M
	if hp == 0 {
		goto Q
	}
	D = hp
	goto aL
cB:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hq {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hq + 1
cI:
	hr = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hr + 1
cJ:
	hs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hs {
		goto aP
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ht
	if ht != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	aN = eG
	bh = eF
	hu = b + 80
	hv = 2
	goto cC
cD:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hA + 1
cK:
	hB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hB + 1
cL:
	hC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hC {
		goto aQ
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hD
	if hD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	hE = b + 80
	aO = eI
	hF = 3
	bj = eH
	goto cE
cM:
	oF = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[71])))
	ah = m.Env.X_PyType_Lookup(m, hY, hZ)
	a = m.M
	if ah == 0 {
		goto cN
	}
	oG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(oG)+136))
	if h0 != 0 {
		goto cO
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h1 {
		l = ah
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = h1 + 1
	l = ah
aR:
	oJ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[72])))
	ai = m.Env.X_PyType_Lookup(m, h3, h4)
	a = m.M
	if ai == 0 {
		goto cP
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(eK)+136))
	if h5 != 0 {
		goto cQ
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h6 {
		O = ai
		eM = eK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = h6 + 1
	O = ai
	eM = eK
aS:
	oL = m.G27
	if eM == oL {
		goto cR
	}
	bl = O
	aQ = 0
	ib = b + 84
	ic = -2147483648
cS:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aj = Fn4931(m, bl, ib, ic)
	a = m.M
	if aQ == id {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	ih = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ih {
		goto aT
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ii
	if ii != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	if aj == 0 {
		goto T
	}
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto aU
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	oM = m.G5
	if aj == oM {
		goto cT
	}
	il = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < il {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = il + 1
cU:
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[73])))
	dh = Fn4980(m, l, oO)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	if dh != 0 {
		goto cV
	}
	jR = aj
cW:
	m3 = c
	m4 = d
	m5 = jR
	m6 = 1050
	goto at
cF:
	hM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM + 1
cX:
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[74])))
	E = m.Env.PyObject_VectorcallMethod(m, oE, b+80, int32(-2147483647), ag)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		goto aW
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	if hO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hP {
		goto aX
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hQ
	if hQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hR {
		goto aY
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hS
	if hS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	hT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hT {
		goto aZ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hU
	if hU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	if E != 0 {
		goto cM
	}
	eJ = 0
	hV = eJ
	hW = eJ
	hX = eJ
	goto cG
U:
	dr = 0
	aA = dr
	aB = dr
	aC = b
	aD = c
	L = d
	aE = aj
	aF = aj
	aG = 0
	aH = dr
	aI = dr
	goto b
t:
	aS = 0
	fQ = aS
	fR = aS
	fS = c
	fT = aS
	fU = aS
	fV = dp
	fW = aS
	fX = E
	fY = dq
	fZ = aS
	goto O
a0:
	dp = 1050
	dq = 0
	goto t
cO:
	h2 = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, ah, E, hY)
	a = m.M
	if h2 != 0 {
		l = h2
		goto aR
	}
	goto a0
cN:
	oH = m.G4
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	m.Env.PyErr_SetObject(m, oI, hZ)
	a = m.M
	goto a0
V:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iD + 1
cY:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[75])))
	iE = 1059
	iF = 0
	oX = m.G5
	F = Fn4925(m, oW)
	a = m.M
	if F != 0 {
		goto cZ
	}
	mj = 0
	mk = c
	ml = c
	mm = oX
	mn = iE
	mo = g
	mp = iF
	goto aC
a1:
	*(*int32)(unsafe.Add(a, uint32(iC))) = iA + 1
	oU = *(*int32)(unsafe.Add(a, uint32(iB)))
	g = oU
	goto V
c0:
	iy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[76])))
	iz = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iz {
		g = eS
		goto V
	}
	iA = iz
	iB = iy + 942588
	iC = eS
	goto a1
T:
	eQ = 0
	eR = 1050
	iw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iw {
		dp = eR
		dq = eQ
		goto t
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ix
	if ix != 0 {
		dp = eR
		dq = eQ
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dp = eR
	dq = eQ
	goto t
cP:
	oS = m.G4
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	m.Env.PyErr_SetObject(m, oT, h4)
	a = m.M
	goto T
cQ:
	eL = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, ai, E, h3)
	a = m.M
	if eL == 0 {
		goto T
	}
	oK = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	O = eL
	eM = oK
	goto aS
cR:
	eN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h7 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = h7 + 1
c1:
	h8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h8 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = h8 + 1
c2:
	h9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h9 {
		goto a2
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ia
	if ia != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	bl = eN
	aQ = eO
	ib = b + 80
	ic = 1
	goto cS
cV:
	iu = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < iu {
		goto U
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = iv
	if iv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto U
cT:
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[73])))
	di = Fn4980(m, l, oQ)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto a3
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	oR = m.G5
	if di == 0 {
		jR = oR
		goto cW
	}
	iq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iq {
		goto a4
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ir
	if ir != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a4:
	if z != gH {
		goto c0
	}
	is = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[77])))
	it = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741824 <= it {
		g = eP
		goto V
	}
	iA = it
	iB = is + 946528
	iC = eP
	goto a1
cZ:
	oY = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[78])))
	oZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if iH == 0 {
		goto c3
	}
	o0 = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, k, iG)
	a = m.M
	ak = o0
c4:
	o2 = m.G5
	if ak != 0 {
		goto c5
	}
	dj = 0
	ca = dj
	cb = c
	cc = b
	cd = c
	ce = d
	cf = F
	cg = o2
	ch = dj
	ci = iE
	cj = g
	ck = iF
	cl = dj
	cm = dj
	goto M
c3:
	o1 = m.Env.PyObject_GetAttr(m, k, iG)
	a = m.M
	ak = o1
	goto c4
c5:
	o3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o4 = m.G27
	if o3 == o4 {
		goto c6
	}
	dk = 0
	iM = b + 80 | 4
	aR = F
	iN = -2147483646
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	o5 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[79])))
	if al == 0 {
		iV = dk
		iW = aR
		iX = ak
		goto c8
	}
	iO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iO {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = iO + 1
c9:
	bm = m.Env.PyObject_Vectorcall(m, aR, iM, iN, al)
	a = m.M
	Fn4894(m, dk)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iP {
		goto a5
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ
	if iQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a5:
	iR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iR {
		goto a6
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iS
	if iS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a6:
	iT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iT {
		goto a7
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iU
	if iU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	if bm != 0 {
		goto da
	}
	eV = 0
	iV = eV
	iW = eV
	iX = eV
c8:
	o6 = m.G5
	dl = 0
	f4 = iV
	f5 = dl
	f6 = c
	f7 = c
	f8 = iW
	f9 = o6
	ga = iX
	gb = 1059
	gc = g
	gd = dl
	ge = dl
	gf = dl
	goto ay
c6:
	eT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < iI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = iI + 1
db:
	iJ = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < iJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = iJ + 1
dc:
	iK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iK {
		goto a8
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iL
	if iL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	dk = eU
	iM = b + 80
	aR = eT
	iN = 3
	goto c7
da:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = m.G27
	if o7 == o8 {
		goto dd
	}
	dm = b + 84
	am = c
	bp = 0
	dn = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	n = Fn4931(m, am, dm, dn)
	a = m.M
	Fn4894(m, bp)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i2 {
		goto a9
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i3
	if i3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a9:
	i4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ba:
	i6 = 0
	o9 = m.G5
	if n != 0 {
		goto de
	}
	cW = 0
	cX = i6
	cY = c
	cZ = d
	c0 = o9
	c1 = 1058
	c2 = g
	goto e
dd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iY + 1
df:
	iZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iZ + 1
dg:
	eW = 3
	eX = b + 80
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		dm = eX
		am = bn
		bp = bo
		dn = eW
		goto W
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i1
	if i1 != 0 {
		dm = eX
		am = bn
		bp = bo
		dn = eW
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dm = eX
	am = bn
	bp = bo
	dn = eW
	goto W
de:
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pa = m.G9
	pb = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[80])))
	if i7 == pa {
		goto dh
	}
	pc = m.G33
	if i7 != pc {
		goto di
	}
dh:
	pd = Fn4930(m, n, i8)
	a = m.M
	an = pd
dj:
	pf = m.G5
	if an != 0 {
		goto dk
	}
	cW = n
	cX = i6
	cY = c
	cZ = d
	c0 = pf
	c1 = 1061
	c2 = g
	goto e
di:
	pe = m.Env.PyObject_GetItem(m, n, i8)
	a = m.M
	an = pe
	goto dj
dk:
	i9 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[81])))
	ja = Fn5158(m, an, ph)
	a = m.M
	pi = m.G5
	if !(i9 <= ja) {
		do = 0
		cz = n
		cA = do
		cB = b
		cC = c
		cD = d
		cE = do
		cF = pi
		cG = do
		cH = 1061
		cI = g
		cJ = do
		cK = i9
		cL = an
		goto L
	}
	jb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jb {
		goto bb
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jc
	if jc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	if ja == 0 {
		o = n
		goto dl
	}
	pj = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[66])))
	pk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pk)+72))
	if je == 0 {
		goto dm
	}
	pl = m.T0[je].(func(*base.Module, int32, int32) int32)(m, k, jd)
	a = m.M
	q = pl
dn:
	jf = 1062
	pn = m.G5
	if q == 0 {
		jO = n
		jP = pn
		jQ = jf
		goto bc
	}
	jg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = jg + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	jh = 0
	ji = m.Env.PyObject_VectorcallMethod(m, pp, b+80, int32(-2147483646), jh)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jj {
		goto X
	}
	eY = jj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eY
	if eY != 0 {
		jl = eY
		goto dp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jk {
		goto X
	}
	jl = jk
dp:
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jm
	if jm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	pq = m.G5
	if ji == 0 {
		cW = n
		cX = jh
		cY = c
		cZ = d
		c0 = pq
		c1 = jf
		c2 = g
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jn {
		goto bd
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jo
	if jo != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bd:
	o = ji
dl:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[83])))
	jp = 1064
	pt = m.G5
	P = Fn4925(m, ps)
	a = m.M
	if P == 0 {
		jO = o
		jP = pt
		jQ = jp
		goto bc
	}
	pu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pv = m.G27
	if pu == pv {
		goto dq
	}
	bq = P
	ju = b + 84
	e1 = 0
	jv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e1
	r = Fn4931(m, bq, ju, jv)
	a = m.M
	Fn4894(m, e1)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto be
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
be:
	e2 = 0
	pw = m.G5
	if r == e2 {
		mv = o
		mw = e2
		mx = c
		my = pw
		mz = jp
		mA = g
		goto aA
	}
	px = m.G22
	if r == px {
		goto bf
	}
	py = m.G21
	if r == py {
		goto bf
	}
	pz = m.G5
	if r != pz {
		goto ds
	}
bf:
	pA = m.G22
	jA = base.B2i32(r == pA)
dt:
	if jA == 0 {
		goto du
	}
	pC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[66])))
	pD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jC == 0 {
		goto dv
	}
	pE = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, k, jB)
	a = m.M
	s = pE
dw:
	jD = 1066
	pG = m.G5
	if s != 0 {
		goto dx
	}
	U = o
	V = e2
	W = r
	X = b
	Y = c
	Z = d
	aa = pG
	ab = jD
	ac = g
	ad = 0
	goto a
bc:
	cW = jO
	cX = 0
	cY = c
	cZ = d
	c0 = jP
	c1 = jQ
	c2 = g
	goto e
dm:
	pm = m.Env.PyObject_GetAttr(m, k, jd)
	a = m.M
	q = pm
	goto dn
dq:
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jq + 1
dy:
	jr = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jr + 1
dz:
	js = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < js {
		goto bg
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jt
	if jt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	bq = eZ
	ju = b + 80
	e1 = e0
	jv = 2
	goto dr
ds:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	pB = m.G5
	if jy <= jz {
		jA = jz
		goto dt
	}
	U = o
	V = 0
	W = r
	X = b
	Y = c
	Z = d
	aa = pB
	ab = 1065
	ac = g
	ad = jy
	goto a
du:
	jM = *(*int32)(unsafe.Add(a, uint32(o)))
	pJ = m.G5
	if 1073741823 < jM {
		jN = pJ
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jM + 1
	pK = m.G5
	jN = pK
dA:
	aA = o
	aB = r
	aC = b
	aD = c
	L = d
	aE = o
	aF = jN
	aG = g
	aH = 0
	aI = 0
	goto b
dv:
	pF = m.Env.PyObject_GetAttr(m, k, jB)
	a = m.M
	s = pF
	goto dw
dx:
	jE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jE {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = jE + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	e3 = 0
	jF = m.Env.PyObject_VectorcallMethod(m, pI, b+80, int32(-2147483646), e3)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto Y
	}
	e4 = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		jI = e4
		goto dC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jH {
		goto Y
	}
	jI = jH
dC:
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jJ
	if jJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	jK = m.G5
	jL = 0
	if jF != 0 {
		aA = o
		aB = r
		aC = b
		aD = c
		L = d
		aE = jF
		aF = jK
		aG = g
		aH = e3
		aI = jL
		goto b
	}
	U = o
	V = jL
	W = r
	X = b
	Y = c
	Z = d
	aa = jK
	ab = jD
	ac = g
	ad = e3
	goto a
Z:
	jV = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pQ
	fi = 0
	pR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[86])))
	aT = Fn4923(m, pR, b+80, 1, fi, fi)
	a = m.M
	pS = m.G5
	if aT != 0 {
		goto dD
	}
	jW = 0
	mv = jW
	mw = e
	mx = pS
	my = fi
	mz = 1073
	mA = jW
	goto aA
bh:
	*(*int32)(unsafe.Add(a, uint32(R))) = bv + 1
	if 1073741822 < bv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	fg = m.G5
	if R == fg {
		dH = fg
		dI = fg
		goto s
	}
	e = R
	goto Z
b2:
	bu = m.G5
	jU = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jU
	if fd != 1073741823 {
		bv = jU
		R = bu
		goto bh
	}
	dt = 0
	aA = dt
	aB = dt
	aC = b
	aD = bu
	L = d
	aE = bu
	aF = 0
	aG = dt
	aH = dt
	aI = bu
	goto b
b1:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pP = m.G5
	if bt == 0 {
		ef = pP
		eg = d
		eh = 1072
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if jT < 1073741824 {
		bv = jT
		R = bt
		goto bh
	}
	ff = m.G5
	if bt != ff {
		e = bt
		goto Z
	}
	dH = ff
	dI = ff
	goto s
bi:
	fh = m.G5
	if R == fh {
		dH = fh
		dI = fh
		goto s
	}
	e = R
	goto Z
dD:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[85])))
	pV = m.G5
	i = Fn4924(m, aT, pU)
	a = m.M
	if i == 0 {
		ao = 0
		cz = ao
		cA = e
		cB = b
		cC = pV
		cD = d
		cE = ao
		cF = ao
		cG = ao
		cH = 1073
		cI = ao
		cJ = ao
		cK = ao
		cL = aT
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
	if bw == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto bj
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bj:
	pW = m.Env.PyObject_IsSubclass(m, z, i)
	a = m.M
	S = 0
	pX = m.G5
	switch pW + 1 {
	case 0:
		U = S
		V = e
		W = S
		X = b
		Y = pX
		Z = d
		aa = S
		ab = 1075
		ac = S
		ad = i
		goto a
	case 1:
		goto dE
	default:
	}
	jZ = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[61])))
	fj = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[87])))
	pZ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pY, fj, pZ)
	a = m.M
	if bx == 0 {
		goto dF
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < j0 {
		G = bx
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = j0 + 1
	G = bx
bk:
	p5 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[88])))
	p6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if j4 == 0 {
		goto dG
	}
	p7 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, G, j3)
	a = m.M
	t = p7
dH:
	p9 = m.G5
	if t != 0 {
		goto dI
	}
	f0 = G
	f1 = p9
	f2 = 1076
	goto N
bl:
	bK = mg
	bL = S
	bM = 1081
	goto f
bm:
	fP = 0
	dW = fP
	dX = e
	dY = b
	dZ = mf
	d0 = d
	d1 = fP
	d2 = 1083
	d3 = fP
	d4 = i
	d5 = x
	goto aw
g:
	kZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[61])))
	fu = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[89])))
	q1 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, q0, fu, q1)
	a = m.M
	if bD == 0 {
		goto dJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < k0 {
		I = bD
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = k0 + 1
	I = bD
bn:
	q7 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[90])))
	q8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if k4 == 0 {
		goto dK
	}
	q9 = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, I, k3)
	a = m.M
	y = q9
dL:
	rb = m.G5
	if y != 0 {
		goto dM
	}
	f0 = I
	f1 = rb
	f2 = 1085
	goto N
bo:
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
	goto g
dE:
	ky = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[61])))
	fq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[87])))
	qD = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, qC, fq, qD)
	a = m.M
	if bA == 0 {
		goto dN
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kz {
		H = bA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = kz + 1
	H = bA
bp:
	qJ = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[88])))
	qK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(qK)+72))
	if kD == 0 {
		goto dO
	}
	qL = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, H, kC)
	a = m.M
	x = qL
dP:
	qN = m.G5
	if x != 0 {
		goto dQ
	}
	f0 = H
	f1 = qN
	f2 = 1081
	goto N
dF:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto dR
	}
	p0 = m.G13
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.G5
	p3 = m.Env.PyErr_GivenExceptionMatches(m, j1, p1)
	a = m.M
	if p3 == 0 {
		mq = p2
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	p4 = m.G5
	j2 = Fn4947(m, fj)
	a = m.M
	if j2 == 0 {
		mq = p4
		goto aB
	}
	G = j2
	goto bk
dG:
	p8 = m.Env.PyObject_GetAttr(m, G, j3)
	a = m.M
	t = p8
	goto dH
dI:
	j5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j5 {
		goto bq
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j6
	if j6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	qa = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[91])))
	qb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if j8 == 0 {
		goto dS
	}
	qc = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, z, j7)
	a = m.M
	j = qc
dT:
	qe = m.G5
	j9 = 0
	ka = 1077
	if j != 0 {
		goto dU
	}
	kg = qe
	kh = 0
dV:
	fn = 0
	fQ = e
	fR = fn
	fS = kg
	fT = kh
	fU = fn
	fV = ka
	fW = i
	fX = t
	fY = j9
	fZ = fn
	goto O
dS:
	qd = m.Env.PyObject_GetAttr(m, z, j7)
	a = m.M
	j = qd
	goto dT
dW:
	ki = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	qx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qy = m.G27
	if qx == qy {
		goto dX
	}
	aU = 0
	ko = b + 72
	kp = -2147483646
	bz = t
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	qz = m.G60
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qA
	dw = Fn4931(m, bz, ko, kp)
	a = m.M
	if aU == 0 {
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kq {
		goto ab
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kr
	if kr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	ks = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ks {
		goto bs
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kt
	if kt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	ku = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ku {
		goto bt
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kv
	if kv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bt:
	qB = m.G5
	if dw != 0 {
		goto dZ
	}
	bK = qB
	bL = 0
	bM = 1076
	goto f
dU:
	fk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qf = m.G26
	if fk != qf {
		goto d0
	}
	kb = *(*int32)(unsafe.Add(a, uint32(j)))
	if kb <= 1073741823 {
		goto d1
	}
	w = j
ac:
	ke = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	kf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	qw = m.G5
	by = Fn5155(m, b+80, 3, qv+109, kf<<25>>31+int32(uint32(kf)>>2)&7)
	a = m.M
	if by != 0 {
		goto dW
	}
	kg = qw
	kh = w
	goto dV
bu:
	if 1073741823 < fm {
		w = dv
		goto ac
	}
	kd = fm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kd
	if kd != 0 {
		w = dv
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = dv
	goto ac
d0:
	qg = m.G24
	if fk != qg {
		goto d2
	}
	qh = m.G24
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+44))
	qj = m.T0[qi].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	du = qj
bv:
	qr = m.G5
	if du != 0 {
		goto d3
	}
	fl = 0
	fQ = e
	fR = j
	fS = qr
	fT = fl
	fU = fl
	fV = ka
	fW = i
	fX = t
	fY = j9
	fZ = fl
	goto O
d1:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = kc
	fm = kc
	dv = j
	goto bu
d2:
	qk = m.G25
	if fk == qk {
		ql = m.G25
		qm = *(*int32)(unsafe.Add(a, uint32(ql)+44))
		qn = m.T0[qm].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		du = qn
		goto bv
	}
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[94])))
	qq = m.Env.PyObject_Format(m, j, qp)
	a = m.M
	du = qq
	goto bv
d3:
	qs = *(*int32)(unsafe.Add(a, uint32(j)))
	fm = qs
	dv = du
	goto bu
dX:
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kk {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kk + 1
d4:
	kl = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kl {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = kl + 1
d5:
	km = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < km {
		goto bw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kn
	if kn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bw:
	aU = fp
	ko = b + 68
	kp = 3
	bz = fo
	goto dY
dZ:
	kw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < kw {
		goto g
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = kx
	if kx == 0 {
		kY = dw
		goto bo
	}
	goto g
dN:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto d6
	}
	qE = m.G13
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = m.G5
	qH = m.Env.PyErr_GivenExceptionMatches(m, kA, qF)
	a = m.M
	if qH == 0 {
		mg = qG
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	qI = m.G5
	kB = Fn4947(m, fq)
	a = m.M
	if kB == 0 {
		mg = qI
		goto bl
	}
	H = kB
	goto bp
dO:
	qM = m.Env.PyObject_GetAttr(m, H, kC)
	a = m.M
	x = qM
	goto dP
dQ:
	kE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kE {
		goto bx
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kF
	if kF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bx:
	kG = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[61])))
	fr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[95])))
	qP = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, qO, fr, qP)
	a = m.M
	if bB == 0 {
		goto d7
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kH {
		aV = bB
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = kH + 1
	aV = bB
by:
	qV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qW = m.G27
	if qV == qW {
		goto d8
	}
	kO = b + 84
	aW = 0
	kP = -2147483646
	bC = x
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qY
	dx = Fn4931(m, bC, kO, kP)
	a = m.M
	if aW == 0 {
		goto ad
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kQ {
		goto ad
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kR
	if kR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ad:
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto bz
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kT
	if kT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bz:
	kU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kU {
		goto bA
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kV
	if kV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bA:
	qZ = m.G5
	if dx != 0 {
		goto ea
	}
	bK = qZ
	bL = 0
	bM = 1081
	goto f
d7:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto eb
	}
	qQ = m.G13
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.G5
	qT = m.Env.PyErr_GivenExceptionMatches(m, kI, qR)
	a = m.M
	if qT == 0 {
		mf = qS
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	qU = m.G5
	kJ = Fn4947(m, fr)
	a = m.M
	if kJ == 0 {
		mf = qU
		goto bm
	}
	aV = kJ
	goto by
d8:
	fs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < kK {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = kK + 1
ec:
	kL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < kL {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = kL + 1
ed:
	kM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kM {
		goto bB
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kN
	if kN != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	kO = b + 80
	aW = ft
	kP = 3
	bC = fs
	goto d9
ea:
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kX
	if kX != 0 {
		goto g
	}
	kY = dx
	goto bo
ae:
	bK = fN
	bL = fO
	bM = 1085
	goto f
dJ:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto ee
	}
	q2 = m.G13
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.G5
	q5 = m.Env.PyErr_GivenExceptionMatches(m, k1, q3)
	a = m.M
	if q5 == 0 {
		fN = q4
		fO = S
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	q6 = m.G5
	k2 = Fn4947(m, fu)
	a = m.M
	if k2 == 0 {
		fN = q6
		fO = S
		goto ae
	}
	I = k2
	goto bn
dK:
	ra = m.Env.PyObject_GetAttr(m, I, k3)
	a = m.M
	y = ra
	goto dL
dM:
	k5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k5 {
		goto bC
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k6
	if k6 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bC:
	ap = 0
	u = m.Env.PyList_New(m, ap)
	a = m.M
	if u == ap {
		au = ap
		av = ap
		aw = ap
		ax = ap
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k7 + 1
ef:
	rc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rd = m.G27
	if rc == rd {
		goto eg
	}
	T = 0
	aq = e
	dy = b + 72
	dz = -2147483648
af:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	p = Fn4931(m, aq, dy, dz)
	a = m.M
	if T == lc {
		goto ag
	}
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ld {
		goto ag
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = le
	if le != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	lf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lf {
		goto bD
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lg
	if lg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	lh = 0
	if p != 0 {
		goto eh
	}
	lm = 0
ei:
	ln = 0
	au = lh
	av = ln
	aw = lm
	ax = ln
c:
	Fn4894(m, av)
	a = m.M
	rD = m.G5
	mC = au
	mD = e
	mE = u
	mF = rD
	mG = aw
	mH = ax
	mI = 1085
	mJ = i
	mK = y
	mL = ap
	goto az
eg:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = k8 + 1
ej:
	k9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k9 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = k9 + 1
ek:
	fv = 1
	fw = b + 68
	la = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < la {
		T = bF
		aq = bE
		dy = fw
		dz = fv
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lb
	if lb != 0 {
		T = bF
		aq = bE
		dy = fw
		dz = fv
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = bF
	aq = bE
	dy = fw
	dz = fv
	goto af
u:
	lq = b + 72
	ar = dE
	as = 0
el:
	if bG != 0 {
		goto em
	}
	ri = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rj = m.G28
	lr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ri != rj {
		goto en
	}
	if lr <= ar {
		goto v
	}
	rk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(rk+ar<<2)))
	ls = *(*int32)(unsafe.Add(a, uint32(fy)))
	if ls < 1073741824 {
		lu = ls
		fA = fy
		goto bE
	}
	fB = fy
bF:
	lM = ar + 1
	aX = fB
eo:
	if as == 0 {
		goto ah
	}
	lN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lN {
		goto ah
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lO
	if lO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	lP = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[61])))
	fH = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[89])))
	rr = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, rq, fH, rr)
	a = m.M
	if bI == 0 {
		goto ep
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lQ {
		J = bI
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = lQ + 1
	J = bI
bG:
	rv = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[97])))
	rw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if lU == 0 {
		goto eq
	}
	rx = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, J, lT)
	a = m.M
	K = rx
er:
	if K == 0 {
		md = J
		goto bH
	}
	lV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lV {
		goto bI
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lW
	if lW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bI:
	rz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rA = m.G27
	if rz == rA {
		goto es
	}
	aY = 0
	bJ = K
	l5 = -2147483647
	l6 = lq
et:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	at = Fn4931(m, bJ, l6, l5)
	a = m.M
	if aY == 0 {
		goto ai
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l7 {
		goto ai
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l8
	if l8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	l9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < l9 {
		goto bJ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ma
	if ma != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bJ:
	fK = 0
	if at == fK {
		md = fK
		goto bH
	}
	rB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if rB <= fL {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fL + 1
	rC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(rC+fL<<2))) = at
	dF = 0
aj:
	if dF == 0 {
		ar = lM
		as = aX
		goto el
	}
	au = fK
	av = aX
	aw = at
	ax = h
	goto c
bK:
	if 1073741823 < fx {
		dE = dB
		h = dC
		bG = dD
		goto u
	}
	lp = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lp
	if lp != 0 {
		dE = dB
		h = dC
		bG = dD
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dE = dB
	h = dC
	bG = dD
	goto u
ev:
	rg = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(rg)+112))
	if lo != 0 {
		goto ew
	}
	au = lh
	av = 0
	aw = p
	ax = dA
	goto c
eh:
	li = *(*int32)(unsafe.Add(a, uint32(p)+4))
	re = m.G28
	if li == re {
		goto ex
	}
	rf = m.G29
	if li != rf {
		goto ey
	}
ex:
	lj = *(*int32)(unsafe.Add(a, uint32(p)))
	if lj <= 1073741823 {
		goto ez
	}
	dE = 0
	h = p
	bG = 0
	goto u
ey:
	dA = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dA != 0 {
		goto ev
	}
	lm = p
	goto ei
ez:
	lk = lj + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = lk
	ll = 0
	fx = lk
	dB = ll
	dC = p
	dD = ll
	goto bK
ew:
	rh = *(*int32)(unsafe.Add(a, uint32(p)))
	fx = rh
	dB = -1
	dC = dA
	dD = lo
	goto bK
bL:
	me = 0
	au = me
	av = aX
	aw = me
	ax = h
	goto c
bH:
	au = md
	av = aX
	aw = 0
	ax = h
	goto c
v:
	ly = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ly {
		goto bM
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lz
	if lz != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bM:
	Fn4894(m, as)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rp = m.G27
	if ro == rp {
		goto eA
	}
	fE = 0
	lE = -2147483647
	lF = lq
	bH = y
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	lG = Fn4931(m, bH, lF, lE)
	a = m.M
	Fn4894(m, fE)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lH {
		goto bN
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lI
	if lI != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bN:
	lJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lJ {
		goto bO
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lK
	if lK != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bO:
	fF = 0
	lL = m.G5
	if lG == fF {
		fN = lL
		fO = fF
		goto ae
	}
	fG = 0
	gj = fG
	gk = e
	gl = fG
	gm = b
	gn = lL
	gp = d
	gq = lG
	gr = fF
	gs = fG
	gt = i
	goto as
em:
	lv = m.T0[bG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if lv != 0 {
		lM = ar
		aX = lv
		goto eo
	}
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw == 0 {
		goto v
	}
	rl = m.G18
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = Fn4968(m, lw, rm)
	a = m.M
	if rn != 0 {
		goto eC
	}
	lx = 0
	au = lx
	av = as
	aw = lx
	ax = h
	goto c
bE:
	*(*int32)(unsafe.Add(a, uint32(fA))) = lu + 1
	fB = fA
	goto bF
en:
	if lr <= ar {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(h+16+ar<<2)))
	lt = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lt {
		fB = fz
		goto bF
	}
	lu = lt
	fA = fz
	goto bE
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
eA:
	fC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lA {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lA + 1
eD:
	lB = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lB {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lB + 1
eE:
	lC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lC {
		goto bP
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lD
	if lD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bP:
	fE = fD
	lE = 2
	lF = b + 68
	bH = fC
	goto eB
ep:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR == 0 {
		goto eF
	}
	rs = m.G13
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, lR, rt)
	a = m.M
	if ru == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	lS = Fn4947(m, fH)
	a = m.M
	if lS == 0 {
		goto bL
	}
	J = lS
	goto bG
eq:
	ry = m.Env.PyObject_GetAttr(m, J, lT)
	a = m.M
	K = ry
	goto er
es:
	fI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < lX {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lX + 1
eG:
	lY = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lY {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lY + 1
eH:
	lZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lZ {
		goto bQ
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l4
	if l4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bQ:
	aY = fJ
	bJ = fI
	l5 = 2
	l6 = b + 68
	goto et
eu:
	fM = m.Env.PyList_Append(m, u, at)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mb {
		dF = fM
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mc
	if mc != 0 {
		dF = fM
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	dF = fM
	goto aj
}
func Fn6900(m *base.Module, l0 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[98]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[99]))) = aA
	aT = 0
	if aA != 0 {
		goto ad
	}
	n = aT
	o = 1
e:
	u1 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[98])))
	if h1 == 0 {
		goto ae
	}
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[99])))
	if n^1|base.B2i32(u3 == 0) != 0 {
		aS = h1
		goto af
	}
	bx = m.G1
	Fn6909(m, bx+48246, o, bx+2902)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[98])))
	if h2 == 0 {
		D = k
		goto i
	}
	aS = h2
af:
	u4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[98]))) = 0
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
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[98])))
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
	m.Env.PyErr_SetString(m, ia, h8+120032)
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
	bF = m.Env.PyImport_AddModuleRef(m, bE+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[100]))) = bF
	if bF == 0 {
		n = aT
		o = 1
		goto e
	}
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101]))) = bH
	if bH == 0 {
		n = aT
		o = 1
		goto e
	}
	bI = 0
	aU = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[98])))
	ic = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[100])))
	id = m.Env.PyObject_SetAttrString(m, ib, aU+93996, ic)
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
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW + 48251
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aW + 53884
	bJ = k + 64
	ig = m.Env.PyOS_snprintf(m, bJ, int32(200), aW+71310, k+32)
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
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[102]))) = bM
	if bM == 0 {
		n = bL
		o = 1
		goto e
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+122704, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[103]))) = bP
	if bP == 0 {
		n = bN
		o = 1
		goto e
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+122704, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[104]))) = bS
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
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij+446960+aZ))))
	ab = bU
	aB = ik | 65280
	I = aZ + 1
al:
	if aB&1 == 0 {
		goto am
	}
	il = m.G1
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il+446960+I))))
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
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+445680+aF))))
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
	bX = in + 446960 + I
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
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+446960+I+2))))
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
	m.Env.PyErr_SetString(m, u0, uY+70322)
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
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[105]))) = b6
	if b6 == 0 {
		goto v
	}
	iv = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b5+33, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[106]))) = b7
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw+960980+a7)))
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
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[107]))) = cd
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
	cg = Fn6901(m, 0, cf+830496, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[108]))) = cg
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(it+960980+aF+108))) = aH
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
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[109])))
	if iH == 0 {
		goto az
	}
	a8 = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[98])))
	iJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[110])))
	iK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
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
	iN = m.Env.PyDict_GetItemString(m, a9, iM+48251)
	a = m.M
	if iN != 0 {
		goto aA
	}
	ck = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[98])))
	iP = m.Env.PyDict_SetItemString(m, a9, ck+48251, iO)
	a = m.M
	if iP < 0 {
		goto g
	}
aA:
	B = m.G1
	ba = m.G9
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[112]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115]))) = B + 962344
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116]))) = B + 962296
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117]))) = B + 962264
	iQ = Fn6902(m)
	a = m.M
	if iQ < 0 {
		goto g
	}
	iR = Fn6903(m)
	a = m.M
	if iR < 0 {
		goto g
	}
	iS = m.G1
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[118]))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto aB
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = cm + 1
aB:
	iU = Fn6904(m)
	a = m.M
	if iU < 0 {
		goto g
	}
	iV = Fn6905(m)
	a = m.M
	if iV < 0 {
		goto g
	}
	ac = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[119])))
	ad = Fn6906(m, iX, ac, ac, ac, ac)
	a = m.M
	if ad == ac {
		goto g
	}
	cn = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[99])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[119])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = i1
	bb = 0
	cr = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[121])))
	J = Fn6906(m, i2, k+64, cr, bb, bb)
	a = m.M
	if J == 0 {
		n = cr
		o = 2
		goto e
	}
	cs = 2
	i3 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[120])))
	ae = Fn6907(m, J, ct)
	a = m.M
	if ae == 0 {
		e = J
		f = cs
		g = bb
		goto b
	}
	cu = 0
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[99])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = i7
	bc = 0
	cA = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[123])))
	K = Fn6906(m, i8, k+64, cA, bc, bc)
	a = m.M
	if K == 0 {
		n = cA
		o = 3
		goto e
	}
	cB = 3
	i9 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[122])))
	af = Fn6907(m, K, cC)
	a = m.M
	if af == 0 {
		e = K
		f = cB
		g = bc
		goto b
	}
	cD = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[99])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = jd
	bd = 0
	cJ = 1
	je = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[125])))
	L = Fn6906(m, je, k+64, cJ, bd, bd)
	a = m.M
	if L == 0 {
		n = cJ
		o = 5
		goto e
	}
	cK = 5
	jf = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[124])))
	ag = Fn6907(m, L, cL)
	a = m.M
	if ag == 0 {
		e = L
		f = cK
		g = bd
		goto b
	}
	cM = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[99])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = jj
	as = 1
	jk = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[127])))
	jl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[128])))
	N = Fn6906(m, jk, k+64, as, jl, as)
	a = m.M
	if N == 0 {
		n = as
		o = 7
		goto e
	}
	cR = 7
	jm = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[126])))
	ah = Fn6907(m, N, cS)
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[99])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[129])))
	jr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[130])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[131])))
	ju = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[132])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[133])))
	jx = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[134])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[135])))
	jA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[136])))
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
	jC = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[137])))
	jD = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[138])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[139])))
	jG = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[138])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[140])))
	jJ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[141])))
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
	jL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[99])))
	jM = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[142])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[143])))
	jP = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[144])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[145])))
	jS = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[146])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	jV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[148])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[149])))
	jY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[150])))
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
	j0 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[151])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[152])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[153])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[154])))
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
	j6 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[155])))
	j7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[156])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[157])))
	ka = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[152])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[158])))
	kd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[159])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	kg = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[161])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[162])))
	kj = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[163])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[164])))
	km = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[165])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[99])))
	kp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[166])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[118])))
	uX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[118]))) = uX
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
	z = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[167])))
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
	ks = m.G26
	if dL == ks {
		goto K
	}
	kt = m.G5
	if E == kt {
		goto K
	}
	dM = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = dM + 27570
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ku
	kv = m.G10
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, dM+27086, k)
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
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[118])))
	k4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[118]))) = k4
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
	k5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[99])))
	k6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[168])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[118]))) = E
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[118])))
	A = kz
O:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kA = m.G26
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[169])))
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
	G = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[118])))
	bj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kP = m.G26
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[170])))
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
	kF = m.G25
	if bi == kF {
		kG = m.G25
		kH = *(*int32)(unsafe.Add(a, uint32(kG)+44))
		kI = m.T0[kH].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		aJ = kI
		goto T
	}
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[104])))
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
	kU = m.G25
	if bj == kU {
		kV = m.G25
		kW = *(*int32)(unsafe.Add(a, uint32(kV)+44))
		kX = m.T0[kW].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		aL = kX
		goto U
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[104])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[171])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[172])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[173])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[174])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[175])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[176])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[177])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[178])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[179])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[180])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[181])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[182])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[183])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[184])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[185])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[186])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[187])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[188])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[189])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[190])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[191])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[192])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[193])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[194])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[195])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[196])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[197])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[198])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[199])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[200])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[201])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[202])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[203])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[204])))
	mM = m.Env.PySet_Add(m, b, mL)
	a = m.M
	if mM < eI {
		d = eI
		goto a
	}
	eJ = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[205])))
	mP = m.Env.PySet_Add(m, b, mO)
	a = m.M
	if mP < eJ {
		d = eJ
		goto a
	}
	eK = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[206])))
	mS = m.Env.PySet_Add(m, b, mR)
	a = m.M
	if mS < eK {
		d = eK
		goto a
	}
	eL = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[207])))
	mV = m.Env.PySet_Add(m, b, mU)
	a = m.M
	if mV < eL {
		d = eL
		goto a
	}
	eM = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[208])))
	mY = m.Env.PySet_Add(m, b, mX)
	a = m.M
	if mY < eM {
		d = eM
		goto a
	}
	eN = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[209])))
	m1 = m.Env.PySet_Add(m, b, m0)
	a = m.M
	if m1 < eN {
		d = eN
		goto a
	}
	eO = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[210])))
	m4 = m.Env.PySet_Add(m, b, m3)
	a = m.M
	if m4 < eO {
		d = eO
		goto a
	}
	eP = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[211])))
	m7 = m.Env.PySet_Add(m, b, m6)
	a = m.M
	if m7 < eP {
		d = eP
		goto a
	}
	eQ = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[212])))
	na = m.Env.PySet_Add(m, b, m9)
	a = m.M
	if na < eQ {
		d = eQ
		goto a
	}
	eR = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[213])))
	nd = m.Env.PySet_Add(m, b, nc)
	a = m.M
	if nd < eR {
		d = eR
		goto a
	}
	eS = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[214])))
	ng = m.Env.PySet_Add(m, b, nf)
	a = m.M
	if ng < eS {
		d = eS
		goto a
	}
	eT = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[215])))
	nj = m.Env.PySet_Add(m, b, ni)
	a = m.M
	if nj < eT {
		d = eT
		goto a
	}
	eU = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[216])))
	nm = m.Env.PySet_Add(m, b, nl)
	a = m.M
	if nm < eU {
		d = eU
		goto a
	}
	eV = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[217])))
	np = m.Env.PySet_Add(m, b, no)
	a = m.M
	if np < eV {
		d = eV
		goto a
	}
	eW = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[218])))
	ns = m.Env.PySet_Add(m, b, nr)
	a = m.M
	if ns < eW {
		d = eW
		goto a
	}
	eX = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[219])))
	nv = m.Env.PySet_Add(m, b, nu)
	a = m.M
	if nv < eX {
		d = eX
		goto a
	}
	eY = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[220])))
	ny = m.Env.PySet_Add(m, b, nx)
	a = m.M
	if ny < eY {
		d = eY
		goto a
	}
	eZ = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[221])))
	nB = m.Env.PySet_Add(m, b, nA)
	a = m.M
	if nB < eZ {
		d = eZ
		goto a
	}
	e0 = 0
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[222])))
	nE = m.Env.PySet_Add(m, b, nD)
	a = m.M
	if nE < e0 {
		d = e0
		goto a
	}
	e1 = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[223])))
	nH = m.Env.PySet_Add(m, b, nG)
	a = m.M
	if nH < e1 {
		d = e1
		goto a
	}
	e2 = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[224])))
	nK = m.Env.PySet_Add(m, b, nJ)
	a = m.M
	if nK < e2 {
		d = e2
		goto a
	}
	e3 = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[225])))
	nN = m.Env.PySet_Add(m, b, nM)
	a = m.M
	if nN < e3 {
		d = e3
		goto a
	}
	e4 = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[226])))
	nQ = m.Env.PySet_Add(m, b, nP)
	a = m.M
	if nQ < e4 {
		d = e4
		goto a
	}
	e5 = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[227])))
	nT = m.Env.PySet_Add(m, b, nS)
	a = m.M
	if nT < e5 {
		d = e5
		goto a
	}
	e6 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[228])))
	nW = m.Env.PySet_Add(m, b, nV)
	a = m.M
	if nW < e6 {
		d = e6
		goto a
	}
	e7 = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[229])))
	nZ = m.Env.PySet_Add(m, b, nY)
	a = m.M
	if nZ < e7 {
		d = e7
		goto a
	}
	e8 = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[230])))
	n2 = m.Env.PySet_Add(m, b, n1)
	a = m.M
	if n2 < e8 {
		d = e8
		goto a
	}
	e9 = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[231])))
	n5 = m.Env.PySet_Add(m, b, n4)
	a = m.M
	if n5 < e9 {
		d = e9
		goto a
	}
	fa = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[232])))
	n8 = m.Env.PySet_Add(m, b, n7)
	a = m.M
	if n8 < fa {
		d = fa
		goto a
	}
	fb = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[233])))
	ob = m.Env.PySet_Add(m, b, oa)
	a = m.M
	if ob < fb {
		d = fb
		goto a
	}
	fc = 0
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[234])))
	oe = m.Env.PySet_Add(m, b, od)
	a = m.M
	if oe < fc {
		d = fc
		goto a
	}
	fd = 0
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[235])))
	oh = m.Env.PySet_Add(m, b, og)
	a = m.M
	if oh < fd {
		d = fd
		goto a
	}
	fe = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[236])))
	ok = m.Env.PySet_Add(m, b, oj)
	a = m.M
	if ok < fe {
		d = fe
		goto a
	}
	ff = 0
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[237])))
	on = m.Env.PySet_Add(m, b, om)
	a = m.M
	if on < ff {
		d = ff
		goto a
	}
	fg = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[238])))
	oq = m.Env.PySet_Add(m, b, op)
	a = m.M
	if oq < fg {
		d = fg
		goto a
	}
	fh = 0
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[239])))
	ot = m.Env.PySet_Add(m, b, os)
	a = m.M
	if ot < fh {
		d = fh
		goto a
	}
	fi = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[240])))
	ow = m.Env.PySet_Add(m, b, ov)
	a = m.M
	if ow < fi {
		d = fi
		goto a
	}
	fj = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[241])))
	oz = m.Env.PySet_Add(m, b, oy)
	a = m.M
	if oz < fj {
		d = fj
		goto a
	}
	fk = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[242])))
	oC = m.Env.PySet_Add(m, b, oB)
	a = m.M
	if oC < fk {
		d = fk
		goto a
	}
	fl = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[243])))
	oF = m.Env.PySet_Add(m, b, oE)
	a = m.M
	if oF < fl {
		d = fl
		goto a
	}
	fm = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[244])))
	oI = m.Env.PySet_Add(m, b, oH)
	a = m.M
	if oI < fm {
		d = fm
		goto a
	}
	fn = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[245])))
	oL = m.Env.PySet_Add(m, b, oK)
	a = m.M
	if oL < fn {
		d = fn
		goto a
	}
	fo = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[246])))
	oO = m.Env.PySet_Add(m, b, oN)
	a = m.M
	if oO < fo {
		d = fo
		goto a
	}
	fp = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[247])))
	oR = m.Env.PySet_Add(m, b, oQ)
	a = m.M
	if oR < fp {
		d = fp
		goto a
	}
	fq = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[248])))
	oU = m.Env.PySet_Add(m, b, oT)
	a = m.M
	if oU < fq {
		d = fq
		goto a
	}
	fr = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[249])))
	oX = m.Env.PySet_Add(m, b, oW)
	a = m.M
	if oX < fr {
		d = fr
		goto a
	}
	fs = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[250])))
	o0 = m.Env.PySet_Add(m, b, oZ)
	a = m.M
	if o0 < fs {
		d = fs
		goto a
	}
	ft = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[251])))
	o3 = m.Env.PySet_Add(m, b, o2)
	a = m.M
	if o3 < ft {
		d = ft
		goto a
	}
	fu = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[252])))
	o6 = m.Env.PySet_Add(m, b, o5)
	a = m.M
	if o6 < fu {
		d = fu
		goto a
	}
	fv = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[253])))
	o9 = m.Env.PySet_Add(m, b, o8)
	a = m.M
	if o9 < fv {
		d = fv
		goto a
	}
	fw = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[254])))
	pc = m.Env.PySet_Add(m, b, pb)
	a = m.M
	if pc < fw {
		d = fw
		goto a
	}
	fx = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[255])))
	pf = m.Env.PySet_Add(m, b, pe)
	a = m.M
	if pf < fx {
		d = fx
		goto a
	}
	fy = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[256])))
	pi = m.Env.PySet_Add(m, b, ph)
	a = m.M
	if pi < fy {
		d = fy
		goto a
	}
	fz = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[257])))
	pl = m.Env.PySet_Add(m, b, pk)
	a = m.M
	if pl < fz {
		d = fz
		goto a
	}
	fA = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[258])))
	po = m.Env.PySet_Add(m, b, pn)
	a = m.M
	if po < fA {
		d = fA
		goto a
	}
	fB = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[259])))
	pr = m.Env.PySet_Add(m, b, pq)
	a = m.M
	if pr < fB {
		d = fB
		goto a
	}
	fC = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[260])))
	pu = m.Env.PySet_Add(m, b, pt)
	a = m.M
	if pu < fC {
		q = fC
		goto f
	}
	fD = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[261])))
	px = m.Env.PySet_Add(m, b, pw)
	a = m.M
	if px < fD {
		q = fD
		goto f
	}
	fE = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[262])))
	pA = m.Env.PySet_Add(m, b, pz)
	a = m.M
	if pA < fE {
		q = fE
		goto f
	}
	fF = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[263])))
	pD = m.Env.PySet_Add(m, b, pC)
	a = m.M
	if pD < fF {
		q = fF
		goto f
	}
	fG = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[264])))
	pG = m.Env.PySet_Add(m, b, pF)
	a = m.M
	if pG < fG {
		q = fG
		goto f
	}
	fH = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[265])))
	pJ = m.Env.PySet_Add(m, b, pI)
	a = m.M
	if pJ < fH {
		q = fH
		goto f
	}
	fI = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[266])))
	pM = m.Env.PySet_Add(m, b, pL)
	a = m.M
	if pM < fI {
		q = fI
		goto f
	}
	fJ = 0
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[267])))
	pP = m.Env.PySet_Add(m, b, pO)
	a = m.M
	if pP < fJ {
		q = fJ
		goto f
	}
	fK = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[268])))
	pS = m.Env.PySet_Add(m, b, pR)
	a = m.M
	if pS < fK {
		q = fK
		goto f
	}
	fL = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[269])))
	pV = m.Env.PySet_Add(m, b, pU)
	a = m.M
	if pV < fL {
		q = fL
		goto f
	}
	fM = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[270])))
	pY = m.Env.PySet_Add(m, b, pX)
	a = m.M
	if pY < fM {
		q = fM
		goto f
	}
	fN = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[271])))
	p1 = m.Env.PySet_Add(m, b, p0)
	a = m.M
	if p1 < fN {
		q = fN
		goto f
	}
	fO = 0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[272])))
	p4 = m.Env.PySet_Add(m, b, p3)
	a = m.M
	if p4 < fO {
		q = fO
		goto f
	}
	fP = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[273])))
	p7 = m.Env.PySet_Add(m, b, p6)
	a = m.M
	if p7 < fP {
		q = fP
		goto f
	}
	fQ = 0
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[274])))
	qa = m.Env.PySet_Add(m, b, p9)
	a = m.M
	if qa < fQ {
		q = fQ
		goto f
	}
	fR = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[275])))
	qd = m.Env.PySet_Add(m, b, qc)
	a = m.M
	if qd < fR {
		q = fR
		goto f
	}
	fS = 0
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[276])))
	qg = m.Env.PySet_Add(m, b, qf)
	a = m.M
	if qg < fS {
		q = fS
		goto f
	}
	fT = 0
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[277])))
	qj = m.Env.PySet_Add(m, b, qi)
	a = m.M
	if qj < fT {
		q = fT
		goto f
	}
	fU = 0
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[278])))
	qm = m.Env.PySet_Add(m, b, ql)
	a = m.M
	if qm < fU {
		q = fU
		goto f
	}
	fV = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[279])))
	qp = m.Env.PySet_Add(m, b, qo)
	a = m.M
	if qp < fV {
		q = fV
		goto f
	}
	fW = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[280])))
	qs = m.Env.PySet_Add(m, b, qr)
	a = m.M
	if qs < fW {
		q = fW
		goto f
	}
	fX = 0
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[281])))
	qv = m.Env.PySet_Add(m, b, qu)
	a = m.M
	if qv < fX {
		q = fX
		goto f
	}
	fY = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[282])))
	qy = m.Env.PySet_Add(m, b, qx)
	a = m.M
	if qy < fY {
		q = fY
		goto f
	}
	fZ = 0
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[283])))
	qB = m.Env.PySet_Add(m, b, qA)
	a = m.M
	if qB < fZ {
		q = fZ
		goto f
	}
	f0 = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[284])))
	qE = m.Env.PySet_Add(m, b, qD)
	a = m.M
	if qE < f0 {
		q = f0
		goto f
	}
	f1 = 0
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[285])))
	qH = m.Env.PySet_Add(m, b, qG)
	a = m.M
	if qH < f1 {
		q = f1
		goto f
	}
	f2 = 0
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[286])))
	qK = m.Env.PySet_Add(m, b, qJ)
	a = m.M
	if qK < f2 {
		q = f2
		goto f
	}
	f3 = 0
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[287])))
	qN = m.Env.PySet_Add(m, b, qM)
	a = m.M
	if qN < f3 {
		q = f3
		goto f
	}
	f4 = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[288])))
	qQ = m.Env.PySet_Add(m, b, qP)
	a = m.M
	if qQ < f4 {
		l = f4
		goto d
	}
	f5 = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[289])))
	qT = m.Env.PySet_Add(m, b, qS)
	a = m.M
	if qT < f5 {
		l = f5
		goto d
	}
	f6 = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[290])))
	qW = m.Env.PySet_Add(m, b, qV)
	a = m.M
	if qW < f6 {
		l = f6
		goto d
	}
	f7 = 0
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[291])))
	qZ = m.Env.PySet_Add(m, b, qY)
	a = m.M
	if qZ < f7 {
		l = f7
		goto d
	}
	f8 = 0
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[292])))
	q2 = m.Env.PySet_Add(m, b, q1)
	a = m.M
	if q2 < f8 {
		l = f8
		goto d
	}
	f9 = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[293])))
	q5 = m.Env.PySet_Add(m, b, q4)
	a = m.M
	if q5 < f9 {
		l = f9
		goto d
	}
	ga = 0
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[294])))
	q8 = m.Env.PySet_Add(m, b, q7)
	a = m.M
	if q8 < ga {
		l = ga
		goto d
	}
	gb = 0
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[295])))
	rb = m.Env.PySet_Add(m, b, ra)
	a = m.M
	if rb < gb {
		l = gb
		goto d
	}
	gc = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[296])))
	re = m.Env.PySet_Add(m, b, rd)
	a = m.M
	if re < gc {
		l = gc
		goto d
	}
	gd = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[297])))
	rh = m.Env.PySet_Add(m, b, rg)
	a = m.M
	if rh < gd {
		l = gd
		goto d
	}
	ge = 0
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[298])))
	rk = m.Env.PySet_Add(m, b, rj)
	a = m.M
	if rk < ge {
		l = ge
		goto d
	}
	gf = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[299])))
	rn = m.Env.PySet_Add(m, b, rm)
	a = m.M
	if rn < gf {
		l = gf
		goto d
	}
	gg = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[300])))
	rq = m.Env.PySet_Add(m, b, rp)
	a = m.M
	if rq < gg {
		l = gg
		goto d
	}
	gh = 0
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[301])))
	rt = m.Env.PySet_Add(m, b, rs)
	a = m.M
	if rt < gh {
		l = gh
		goto d
	}
	gi = 0
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[302])))
	rw = m.Env.PySet_Add(m, b, rv)
	a = m.M
	if rw < gi {
		l = gi
		goto d
	}
	gj = 0
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[303])))
	rz = m.Env.PySet_Add(m, b, ry)
	a = m.M
	if rz < gj {
		l = gj
		goto d
	}
	gk = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[304])))
	rC = m.Env.PySet_Add(m, b, rB)
	a = m.M
	if rC < gk {
		l = gk
		goto d
	}
	gl = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[305])))
	rF = m.Env.PySet_Add(m, b, rE)
	a = m.M
	if rF < gl {
		l = gl
		goto d
	}
	gm = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[306])))
	rI = m.Env.PySet_Add(m, b, rH)
	a = m.M
	if rI < gm {
		l = gm
		goto d
	}
	gn = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[307])))
	rL = m.Env.PySet_Add(m, b, rK)
	a = m.M
	if rL < gn {
		l = gn
		goto d
	}
	gp = 0
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[308])))
	rO = m.Env.PySet_Add(m, b, rN)
	a = m.M
	if rO < gp {
		l = gp
		goto d
	}
	gq = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[309])))
	rR = m.Env.PySet_Add(m, b, rQ)
	a = m.M
	if rR < gq {
		l = gq
		goto d
	}
	gr = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[310])))
	rU = m.Env.PySet_Add(m, b, rT)
	a = m.M
	if rU < gr {
		l = gr
		goto d
	}
	gs = 0
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[311])))
	rX = m.Env.PySet_Add(m, b, rW)
	a = m.M
	if rX < gs {
		l = gs
		goto d
	}
	gt = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[312])))
	r0 = m.Env.PySet_Add(m, b, rZ)
	a = m.M
	if r0 < gt {
		l = gt
		goto d
	}
	gu = 0
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[313])))
	r3 = m.Env.PySet_Add(m, b, r2)
	a = m.M
	if r3 < gu {
		l = gu
		goto d
	}
	gv = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[314])))
	r6 = m.Env.PySet_Add(m, b, r5)
	a = m.M
	if r6 < gv {
		l = gv
		goto d
	}
	gw = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[315])))
	r9 = m.Env.PySet_Add(m, b, r8)
	a = m.M
	if r9 < gw {
		l = gw
		goto d
	}
	gx = 0
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[316])))
	sc = m.Env.PySet_Add(m, b, sb)
	a = m.M
	if sc < gx {
		l = gx
		goto d
	}
	gy = 0
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[317])))
	sf = m.Env.PySet_Add(m, b, se)
	a = m.M
	if sf < gy {
		l = gy
		goto d
	}
	gz = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[318])))
	si = m.Env.PySet_Add(m, b, sh)
	a = m.M
	if si < gz {
		l = gz
		goto d
	}
	gA = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[319])))
	sl = m.Env.PySet_Add(m, b, sk)
	a = m.M
	if sl < gA {
		l = gA
		goto d
	}
	gB = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[320])))
	so = m.Env.PySet_Add(m, b, sn)
	a = m.M
	if so < gB {
		l = gB
		goto d
	}
	gC = 0
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[321])))
	sr = m.Env.PySet_Add(m, b, sq)
	a = m.M
	if sr < gC {
		l = gC
		goto d
	}
	gD = 0
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[322])))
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
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[323])))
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
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[324])))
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
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[325])))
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
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[326])))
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
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[327])))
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
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[328])))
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
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[329])))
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
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[330])))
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
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[331])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[332])))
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
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[333])))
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
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[334])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[335])))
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
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[336])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[337])))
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
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[338])))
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
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[339])))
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
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[340])))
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
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[341])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[342])))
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
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[343])))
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
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[344])))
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
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[345])))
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
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[346])))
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
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[347])))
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
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[348])))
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
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[349])))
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
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[350])))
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
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[351])))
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[352])))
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
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[353])))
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
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[354])))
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
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[355])))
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
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[356])))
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
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[357])))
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
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[358])))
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
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[359])))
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
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[360])))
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
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[361])))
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
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[362])))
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
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[363])))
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
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[364])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[365])))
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
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[366])))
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
	uD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[99])))
	uE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[367])))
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
	uG = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[368])))
	uH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[369])))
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
	uJ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[370])))
	uK = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[371])))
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
	uM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[372])))
	uN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[373])))
	uO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	uP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[374])))
	H = Fn6908(m, at+830480, uM, bm, uN, uO, uP)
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
	uR = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[99])))
	uS = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[372])))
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
	uU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[99])))
	uV = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[375])))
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
	m.Env.PyErr_SetString(m, u8, u6+48246)
	a = m.M
	D = k
	goto i
ag:
	h5 = 0
	goto ah
}
func Fn10980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eh, km, b, cT, bN, ei, cU, ej, cV, ek, cW, el, cX, em, cY, en int32
	var cZ, kn, ko, c0, eo, c1, ep, c2, eq, c3, er, c4, es, bO, kp, kq int32
	var kr, c5, ks, kt, et, c6, eu, c7, ku, ev, ew, c8, aV, aW, kv, kw int32
	var kx, ky, ex, ey, ez, as, l, p, a5, eA, bP, a6, kz, c9, aG, kA int32
	var eB, da, eC, db, eD, kB, aH, K, L, eE, eF, kC, dc, kD, a7, eG int32
	var eH, kE, kF, kG, dd, at, kH, kI, aX, aY, eI, eJ, de, df, eK, eL int32
	var bQ, au, aI, bR, eM, c, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, kJ, kK, eZ, e0, bS, e1, e2, e3, bT, e4, e5, dg, e6, kL int32
	var bU, aJ, av, kM, e7, kN, kO, kP, kQ, kR, dh, e8, di, e9, kS, fa int32
	var dj, fb, kT, kU, dk, fc, V, fd, fe, kV, dl, kW, a8, ff, fg, kX int32
	var kY, kZ, fh, W, k0, k1, a9, ba, fi, fj, dm, dn, fk, fl, aw, aK int32
	var bV, bW, fm, bb, fn, fo, fp, fq, aL, fr, do, fs, ft, dp, fu, fv int32
	var dq, fw, fx, fy, fz, fA, bX, fB, fC, fD, fE, fF, fG, k2, dr, fH int32
	var fI, ax, fJ, X, ds, k3, fK, fL, dt, fM, bc, fN, du, bY, fO, k4 int32
	var fP, dv, fQ, j, i, fR, dw, d, bZ, k5, fS, k6, k7, k8, k9, fT int32
	var la, lb, fU, lc, fV, fW, fX, fY, aM, fZ, f0, ld, le, dx, dy, f1 int32
	var f2, lf, b0, b1, bd, dz, dA, f3, f4, f5, f6, ay, dB, f7, f8, I int32
	var e, k, n, f, g, o, be, h, lg, aN, f9, ga, gb, dC, gc, gd int32
	var Q, ge, dD, lh, li, b2, gf, lj, gg, lk, gh, gi, ll, bf, gj, gk int32
	var lm, gl, ln, gm, lo, lp, aO, dE, lq, lr, aZ, gn, gp, gq, gr, gs int32
	var gt, bg, gu, gv, ls, gw, lt, lu, lv, gx, lw, gy, lx, ly, aP, gz int32
	var dF, lz, lA, a0, gA, gB, gC, gD, gE, gF, gG, b3, b4, lB, lC, Y int32
	var lD, gH, lE, gI, lF, lG, a1, lH, lI, a2, bh, gJ, gK, dG, dH, gL int32
	var gM, bi, aQ, b5, b6, gN, dI, gO, gP, gQ, gR, gS, b7, lJ, gT, lK int32
	var lL, lM, gU, lN, gV, lO, lP, az, dJ, dK, lQ, lR, a3, gW, gX, gY int32
	var gZ, g0, g1, dL, dM, lS, lT, aA, lU, lV, bj, bk, g2, g3, dN, dO int32
	var g4, g5, aR, b8, bl, b9, dP, g6, g7, g8, ca, lW, g9, lX, lY, ha int32
	var lZ, l4, dQ, dR, hb, hc, hd, bm, l5, he, l6, l7, bn, bo, S, hf int32
	var hg, hh, hi, hj, l8, hk, l9, hl, ma, mb, N, aB, hm, mc, aS, hn int32
	var md, me, F, ho, hp, hq, hr, hs, ht, hu, mf, mg, hv, hw, cb, hx int32
	var mh, hy, dS, hz, hA, bp, mi, mj, mk, ml, dT, hB, hC, mm, mn, mo int32
	var cc, hD, dU, hE, hF, dV, hG, bq, br, hH, O, hI, hJ, hK, dW, mp int32
	var dX, aC, bs, hL, hM, hN, cd, mq, mr, ms, hO, hP, hQ, hR, hS, mt int32
	var mu, mv, hT, hU, hV, hW, hX, hY, bt, G, aD, hZ, h0, h1, h2, h3 int32
	var mw, mx, my, mz, h4, h5, h6, h7, ce, h8, mA, R, aT, dY, mB, dZ int32
	var h9, mC, mD, aU, ia, ib, ic, id, ie, mE, mF, H, ig, ih, cf, ii int32
	var mG, mH, ij, ik, cg, il, mI, im, d0, in, io, bu, mJ, mK, mL, mM int32
	var d1, ip, iq, mN, mO, mP, ch, ir, d2, is, it, iu, d3, bv, bw, iv int32
	var P, iw, ix, d4, mQ, d5, aE, bx, iy, iz, iA, ci, mR, mS, mT, iB int32
	var iC, iD, iE, iF, mU, mV, mW, iG, iH, iI, iJ, iK, iL, by, Z, E int32
	var iM, iN, iO, iP, iQ, mX, mY, mZ, m0, iR, iS, iT, cj, iU, m1, iV int32
	var m2, d6, d7, bz, bA, bB, bC, bD, bE, bF, bG, iW, iX, iY, d8, iZ int32
	var i0, d9, ea, ck, eb, ec, m3, ed, ee, ef, m4, aa, ab, ac, ad, ae int32
	var cl, cm, cn, co, cp, cq, cr, cs, i1, bH, bI, i2, i3, i4, i5, ct int32
	var i6, i7, i8, i9, ja, jb, a4, cu, cv, m5, m6, cw, jc, jd, je, jf int32
	var jg, jh, eg, aF, ji, cx, jj, jk, jl, jm, bJ, jn, jo, cy, cz, cA int32
	var cB, cC, cD, cE, T, q, s, t, u, v, w, x, y, z, A, B int32
	var C, r, D, cF, jp, jq, cG, jr, js, cH, jt, ju, jv, jw, jx, jy int32
	var jz, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, ar, J, U, jY, jZ, cI, j0, j1, cJ, j2, j3 int32
	var cK, j4, j5, cL, j6, j7, cM, j8, j9, bK, cN, m7, m8, m9, cO, ka int32
	var kb, cP, kc, kd, cQ, ke, kf, cR, kg, kh, cS, ki, kj, kk, bL, bM int32
	var kl, na, nb, nc int64
	_, _, _, _, _, _, _, _, _, _ = kr, k8, ml, mo, mv, mM, mP, mW, m6, m9
	eh = 0
	km = m.G0
	b = km - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eh
	kl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kl
	cT = m.G1
	na = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nc
	if l3 == eh {
		goto ay
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN < 0 {
		goto k
	}
	if bN == 0 {
		goto ay
	}
	ei = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	case 4:
		goto aC
	case 5:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO + 64880
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO + 27185
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bO+122245, b+112)
	a = m.M
l:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cP == 0 {
		goto x
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kc {
		goto x
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kd
	if kd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cQ == 0 {
		goto y
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ke {
		goto y
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kf
	if kf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cR == 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kg {
		goto z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kh
	if kh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cS == 0 {
		goto A
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ki {
		goto A
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kj
	if kj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
A:
	kk = m.G1
	Fn10771(m, kk+64850, 1000, kk+2309)
	a = m.M
	bL = b
	bM = 0
m:
	m.G0 = bL + 256
	return bM
k:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cO == 0 {
		goto l
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ka {
		goto l
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kb
	if kb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 5
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN + 64880
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN + 27185
	m7 = m.G10
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, cN+122245, b+144)
	a = m.M
	goto k
bB:
	bK = aW + 2
	goto e
bC:
	bK = aW + 3
	goto e
n:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+216))
	as = *(*int32)(unsafe.Add(a, uint32(b)+212))
	l = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a5
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eA + 1
bD:
	bP = b + 180
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	c9 = kz
bE:
	aG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aG == 0 {
		goto bF
	}
	kA = m.G5
	if aG != kA {
		goto bG
	}
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if eB != 0 {
		c9 = eB
		goto bE
	}
	da = 0
	aH = da
	K = da
	L = da
bH:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[379])))
	dc = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[380])))
	kD = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, dc, kD)
	a = m.M
	if a7 == eE {
		goto bI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a7
	at = a7
bK:
	kH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kI = m.G27
	if kH == kI {
		goto bL
	}
	bQ = -2147483647
	au = 0
	aI = at
	bR = bP
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	eM = 0
	c = Fn10758(m, aI, bR, bQ, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	if au == eM {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eP {
		goto aD
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ
	if eQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eR
	if c == eR {
		goto bM
	}
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eS
	if L == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto E
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if K == 0 {
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		goto F
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eY
	if eY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ)+87)))
	if kK&4 == 0 {
		goto bN
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		j = p
		goto bO
	}
	e0 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	fP = p
	dv = e0
bP:
	if 1073741823 < dv {
		goto aE
	}
	fQ = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fQ
	if fQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	j = fP
bO:
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	fR = 1009
	if i == 0 {
		cy = c
		cz = j
		cA = fR
		goto o
	}
	dw = 0
	d = m.Env.PyList_New(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d
	if d == dw {
		cB = dw
		cC = c
		cD = j
		cE = fR
		goto p
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bZ
	k5 = m.G5
	if c != k5 {
		goto bQ
	}
	fS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fS + 19817
	k6 = m.G4
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_Format(m, k7, fS+122409, b)
	a = m.M
	k9 = m.G5
	f4 = bZ
	f5 = k9
	f6 = 1010
bR:
	ay = 0
	q = f4
	s = f5
	t = j
	u = d
	v = ay
	w = ay
	x = ay
	y = f6
	z = ay
	A = ay
	B = ay
	C = i
	r = ay
	D = ay
a:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cF == 0 {
		goto G
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jp {
		goto G
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jq
	if jq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
G:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cG == 0 {
		goto H
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jr {
		goto H
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = js
	if js != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
H:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cH == 0 {
		goto I
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto I
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
I:
	if r == 0 {
		goto J
	}
	jv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jx {
		goto K
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jy
	if jy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	jz = m.G1
	Fn10771(m, jz+64850, y, jz+2309)
	a = m.M
	af = s
	ag = t
	ah = u
	ai = v
	aj = w
	ak = x
	al = z
	am = A
	an = B
	ao = 0
	ap = C
	aq = D
f:
	if af == 0 {
		goto L
	}
	jA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jA {
		goto L
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jB
	if jB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	if ap == 0 {
		goto M
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto M
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jD
	if jD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if ah == 0 {
		goto N
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jE {
		goto N
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jF
	if jF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	if an == 0 {
		goto O
	}
	jG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jG {
		goto O
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jH
	if jH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if ak == 0 {
		goto P
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jI {
		goto P
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jJ
	if jJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if aj == 0 {
		goto Q
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jK {
		goto Q
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jL
	if jL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	if al == 0 {
		goto R
	}
	jM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jM {
		goto R
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jN
	if jN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
R:
	if am == 0 {
		goto S
	}
	jO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jO {
		goto S
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jP
	if jP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	if aq == 0 {
		goto T
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jQ {
		goto T
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jR
	if jR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	if ai == 0 {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jS {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jT
	if jT != 0 {
		ar = ag
		J = b
		U = ao
		goto c
	}
	jU = ag
	jV = b
	jW = ai
	jX = ao
bS:
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
	ar = jU
	J = jV
	U = jX
c:
	jY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jY {
		goto aF
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jZ
	if jZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	cI = *(*int32)(unsafe.Add(a, uint32(J)+208))
	if cI == 0 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
U:
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+212))
	if cJ == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < j2 {
		goto V
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j3
	if j3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
V:
	cK = *(*int32)(unsafe.Add(a, uint32(J)+216))
	if cK == 0 {
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < j4 {
		goto W
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = j5
	if j5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
W:
	cL = *(*int32)(unsafe.Add(a, uint32(J)+220))
	if cL == 0 {
		goto X
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j6 {
		goto X
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j7
	if j7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
X:
	cM = *(*int32)(unsafe.Add(a, uint32(J)+224))
	if cM == 0 {
		bL = J
		bM = U
		goto m
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < j8 {
		bL = J
		bM = U
		goto m
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = j9
	if j9 != 0 {
		bL = J
		bM = U
		goto m
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	bL = J
	bM = U
	goto m
aG:
	et = (1 - l2) & 3
	if et == 0 {
		c8 = l2
		goto bT
	}
	c6 = b + 208 + l2<<2
	eu = et
	c7 = l2
bU:
	ku = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ku == 0 {
		bK = c7
		goto e
	}
	ev = c7 + 1
	ew = eu + -1
	if ew != 0 {
		c6 = c6 + 4
		eu = ew
		c7 = ev
		goto bU
	}
	c8 = ev
bT:
	if uint32(l2+-2) < 3 {
		goto n
	}
	aV = b + 208 + c8<<2
	aW = c8
bV:
	kv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if kv == 0 {
		bK = aW
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if kw != 0 {
		goto bW
	}
	bK = aW + 1
	goto e
by:
	c5 = 0
	ks = m.G1
	kt = Fn10889(m, l3, ei, b+176, c5, b+208, l2, bN, ks+64880, c5)
	a = m.M
	if kt < c5 {
		goto k
	}
	goto aG
ay:
	if l2 != 5 {
		goto bA
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eo + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ep {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ep + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eq + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	er = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < er {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = er + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	es = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	goto n
az:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < en {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = en + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = 0
	kn = m.G1
	ko = Fn10889(m, l3, ei, b+176, cZ, b+208, l2, bN, kn+64880, cZ)
	a = m.M
	if ko < cZ {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto aG
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = em + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cX
	goto az
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < el {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = el + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cW
	goto aA
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ek + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cV
	goto aB
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ej {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ej + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cU
	goto aC
bW:
	kx = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	if kx == 0 {
		goto bB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	if ky == 0 {
		goto bC
	}
	ex = aW + 4
	if ex != 5 {
		aV = aV + 16
		aW = ex
		goto bV
	}
	goto n
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eC {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC + 1
b7:
	db = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eD {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eD + 1
b8:
	kB = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	aH = aG
	K = kB
	L = db
	goto bH
p:
	T = 0
	q = cB
	s = cC
	t = cD
	u = T
	v = T
	w = T
	x = T
	y = cE
	z = T
	A = T
	B = T
	C = T
	r = T
	D = T
	goto a
o:
	cB = 0
	cC = cy
	cD = cz
	cE = cA
	goto p
g:
	ji = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aH
	if cx == 0 {
		goto Y
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jj {
		goto Y
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jk
	if jk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	if L == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	bJ = 0
	if K == bJ {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	jn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jn {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jo
	if jo != 0 {
		cy = bJ
		cz = p
		cA = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cB = 0
	cC = bJ
	cD = p
	cE = aF
	goto p
aH:
	Fn10917(m, ax, b+240, b+236, b+232)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i3 {
		goto aI
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i4
	if i4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i2
	if ct == 0 {
		goto aa
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i6 {
		goto aa
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i7
	if i7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aa:
	if bI == 0 {
		goto ab
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i8 {
		goto ab
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i9
	if i9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ab:
	if bH == 0 {
		goto ac
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ja {
		goto ac
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jb
	if jb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cv == 0 {
		goto aJ
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if m5 == a4 {
		goto aJ
	}
	m6 = m.Env.PyException_SetTraceback(m, cv, a4)
	a = m.M
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	*(*int32)(unsafe.Add(a, uint32(ax)+88)) = cv
	if cw == 0 {
		goto ad
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jc {
		goto ad
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jd
	if jd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ad:
	if cu == 0 {
		goto ae
	}
	je = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < je {
		goto ae
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jf
	if jf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ae:
	if a4 == 0 {
		goto af
	}
	jg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jg {
		goto af
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jh
	if jh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
af:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eg
	aF = 1006
	goto g
q:
	i1 = 0
	bH = i1
	bI = i1
	i2 = ds
	goto aH
bN:
	bY = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	if bY != 0 {
		goto b9
	}
	cB = 0
	cC = c
	cD = p
	cE = 1008
	goto p
d:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	bT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bT == e3 {
		goto ag
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ag:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	e6 = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	kL = m.G10
	bU = 1004
	if e6 == dg {
		aF = bU
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	av = *(*int32)(unsafe.Add(a, uint32(kL)))
	if aJ == av {
		goto ah
	}
	kM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(kM)+84))
	if e7&67108864 == 0 {
		goto ca
	}
	kN = Fn10927(m, aJ, av)
	a = m.M
	dk = kN
aK:
	if dk == 0 {
		aF = bU
		goto g
	}
ah:
	fc = m.G1
	Fn10771(m, fc+64850, 1004, fc+2309)
	a = m.M
	Fn10917(m, a6, b+252, b+244, b+248)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fd {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fd + 1
cb:
	fe = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[379])))
	dl = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[381])))
	kW = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, dl, kW)
	a = m.M
	if a8 == 0 {
		goto cc
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ff {
		W = a8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ff + 1
	W = a8
aL:
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k1 = m.G27
	if k0 == k1 {
		goto cd
	}
	aw = 0
	aK = W
	bV = -2147483646
	bW = bP
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	fm = 0
	bb = Fn10758(m, aK, bW, bV, fm)
	a = m.M
	if aw == fm {
		goto aj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	if bb == 0 {
		goto ak
	}
	aL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aL == 0 {
		goto ce
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = as
	do = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fs = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fs {
		goto aN
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ft
	if ft != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fu = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aQ:
	fA = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aH
	if bX == 0 {
		goto al
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
al:
	if L == 0 {
		goto am
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto am
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	if K == 0 {
		ar = p
		J = b
		U = aL
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		ar = p
		J = b
		U = aL
		goto c
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG == 0 {
		jU = p
		jV = b
		jW = K
		jX = aL
		goto bS
	}
	ar = p
	J = b
	U = aL
	goto c
bI:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cg
	}
	kE = m.G13
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, eH, kF)
	a = m.M
	if kG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	dd = Fn10774(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dd
	if dd == 0 {
		goto d
	}
	at = dd
	goto bK
bL:
	aX = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eI + 1
ch:
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eJ + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	de = 2
	df = b + 176
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		bQ = de
		au = aX
		aI = aY
		bR = df
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eL
	if eL != 0 {
		bQ = de
		au = aX
		aI = aY
		bR = df
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	bQ = de
	au = aX
	aI = aY
	bR = df
	goto B
bM:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bS == 0 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e1 {
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e2
	if e2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto d
ca:
	kO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if -1 < kP {
		goto r
	}
	if -1 < e7 {
		goto r
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if kQ&1073741824 == 0 {
		goto r
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if kR&64 == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	if dh == 0 {
		goto cj
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if e8 < 1 {
		aF = bU
		goto g
	}
	di = dh + 16
	e9 = e8
ck:
	kS = *(*int32)(unsafe.Add(a, uint32(di)))
	if kS == av {
		goto ah
	}
	fa = e9 + -1
	if fa == 0 {
		aF = bU
		goto g
	}
	di = di + 4
	e9 = fa
	goto ck
r:
	kU = m.Env.PyErr_GivenExceptionMatches(m, aJ, av)
	a = m.M
	dk = kU
	goto aK
cj:
	dj = aJ
cl:
	if dj == 0 {
		goto cm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(dj)+128))
	if fb != av {
		dj = fb
		goto cl
	}
	goto ah
cm:
	kT = m.G15
	dk = base.B2i32(av == kT)
	goto aK
s:
	fJ = *(*int32)(unsafe.Add(a, uint32(ax)+92))
	X = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ds
	if X == ds {
		goto cn
	}
	k3 = m.G5
	if X != k3 {
		goto co
	}
cn:
	if X == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto q
ce:
	dr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fH {
		ax = dr
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fI
	if fI != 0 {
		ax = dr
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ax = dr
	goto s
ak:
	k2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = k2
	goto s
cc:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cp
	}
	kX = m.G13
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, fg, kY)
	a = m.M
	if kZ == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fh = Fn10774(m, dl)
	a = m.M
	if fh == 0 {
		goto ak
	}
	W = fh
	goto aL
cd:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fi {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fi + 1
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
cr:
	dm = 3
	dn = b + 176
	fk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fk {
		aw = ba
		aK = a9
		bV = dm
		bW = dn
		goto ai
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fl
	if fl != 0 {
		aw = ba
		aK = a9
		bV = dm
		bW = dn
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aw = ba
	aK = a9
	bV = dm
	bW = dn
	goto ai
co:
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fM {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fM + 1
cs:
	bc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if bc != 0 {
		goto ct
	}
	du = 0
aR:
	bH = du
	bI = dt
	i2 = X
	goto aH
ct:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fN {
		du = bc
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN + 1
	du = bc
	goto aR
b9:
	fO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(p)))
	fP = bY
	dv = k4
	goto bP
aS:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dB
	e = I
	k = I
	n = I
	f = I
	g = I
	o = I
	be = dB
	h = I
cv:
	lg = Fn10920(m, be, f7, b+228, b+248, b+252, f8)
	a = m.M
	switch lg + 1 {
	case 0:
		q = 0
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = 1010
		z = f
		A = g
		B = o
		C = i
		r = I
		D = h
		goto a
	case 1:
		goto cw
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if o == 0 {
		goto an
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gb
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if n == gb {
		goto ao
	}
	gc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gc {
		goto ao
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gd
	if gd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	Q = m.Env.PySequence_List(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Q
	ge = 1011
	if Q == 0 {
		goto aT
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	li = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[382])))
	if lh <= dD {
		goto cx
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gf {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gf + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = dD + 1
	lj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(lj+dD<<2))) = b2
cz:
	S = m.Env.PyList_AsTuple(m, Q)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hf {
		goto aU
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hg
	if hg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = S
	if S == 0 {
		goto aT
	}
	if k == 0 {
		goto ap
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hh {
		goto ap
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hi
	if hi != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hj
	l8 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[383])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hl == hj {
		goto cA
	}
	ma = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l, hk)
	a = m.M
	N = ma
cB:
	aB = 1012
	if N == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = N
	hm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hm + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	mc = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[384])))
	if aS == 0 {
		aa = N
		ab = aB
		ac = f
		ad = g
		ae = I
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hn + 1
cE:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[385])))
	F = m.Env.PyObject_VectorcallMethod(m, me, b+176, int32(-2147483645), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = F
	ho = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ho {
		goto aV
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hp
	if hp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hq {
		goto aW
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hr
	if hr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	hs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hs {
		goto aX
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ht
	if ht != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if F != 0 {
		goto cF
	}
cC:
	aa = 0
	ab = aB
	ac = f
	ad = g
	ae = I
b:
	cl = aa
	cm = e
	cn = S
	co = ab
	cp = ac
	cq = ad
	cr = ae
	cs = h
aq:
	q = cl
	s = c
	t = j
	u = d
	v = cm
	w = cn
	x = dC
	y = co
	z = cp
	A = cq
	B = aN
	C = i
	r = cr
	D = cs
	goto a
aY:
	dB = aM
	f7 = fY
	f8 = 0
	goto aS
bQ:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	la = m.G9
	lb = m.G1
	if fT == la {
		goto cG
	}
	fU = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[386])))
	lc = m.G33
	if fT != lc {
		goto cH
	}
cG:
	fV = m.Env.PyDict_Size(m, c)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if fW <= 1073741823 {
		goto cI
	}
	bd = c
	dz = fV
	dA = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bd
	if bd != 0 {
		dB = bd
		f7 = dz
		f8 = dA
		goto aS
	}
	f3 = 0
cJ:
	f4 = f3
	f5 = c
	f6 = 1010
	goto bR
cH:
	if fU == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	fY = 0
	aM = m.Env.PyObject_VectorcallMethod(m, fU, b+176, int32(-2147483647), fY)
	a = m.M
	if aM != 0 {
		goto cL
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fZ
	f3 = fZ
	goto cJ
cI:
	fX = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + fX
	bd = c
	dz = fV
	dA = fX
	goto aZ
t:
	bd = b0
	dz = 0
	dA = b1
	goto aZ
cK:
	lf = m.Env.PyObject_GetIter(m, c)
	a = m.M
	b0 = lf
	b1 = 0
	goto t
cL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ld = m.G29
	if f0 == ld {
		goto aY
	}
	le = m.G28
	if f0 == le {
		goto aY
	}
	dx = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	dy = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		b0 = dx
		b1 = dy
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		b0 = dx
		b1 = dy
		goto t
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b0 = dx
	b1 = dy
	goto t
aT:
	cl = 0
	cm = e
	cn = k
	co = ge
	cp = f
	cq = g
	cr = I
	cs = h
	goto aq
cw:
	gh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gh {
		goto a0
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gi
	if gi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ll == 0 {
		goto cM
	}
	bf = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bf
	if bf != 0 {
		goto cN
	}
	bn = 1025
	bo = I
u:
	q = 0
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = bn
	z = f
	A = g
	B = o
	C = i
	r = bo
	D = h
	goto a
cx:
	gg = 0
	lk = m.Env.PyList_Append(m, Q, b2)
	a = m.M
	if gg <= lk {
		goto cz
	}
	cl = gg
	cm = e
	cn = k
	co = ge
	cp = f
	cq = g
	cr = 0
	cs = h
	goto aq
cM:
	lm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[387])))
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gm == 0 {
		goto cO
	}
	lo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l, gl)
	a = m.M
	aO = lo
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	dE = 1026
	if aO == 0 {
		bn = dE
		bo = I
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[388])))
	aZ = Fn10757(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	if aZ == 0 {
		bn = dE
		bo = I
		goto u
	}
	gn = 0
	gp = Fn10956(m, aO, aZ)
	a = m.M
	if gn <= gp {
		goto cQ
	}
	q = gn
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dE
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
cN:
	gj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gj {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gj + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = as
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gk {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gk + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bf
	ap = i
	aq = h
	goto f
cO:
	lp = m.Env.PyObject_GetAttr(m, l, gl)
	a = m.M
	aO = lp
	goto cP
cQ:
	gq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gq {
		goto a1
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gr
	if gr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gs {
		goto a2
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gt
	if gt != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a2:
	if gp == 0 {
		goto cT
	}
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	if bg != 0 {
		goto cU
	}
	gu = 0
	q = gu
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = 1027
	z = f
	A = g
	B = o
	C = i
	r = gu
	D = h
	goto a
cT:
	lv = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[387])))
	lw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if gy == 0 {
		goto cV
	}
	lx = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, l, gx)
	a = m.M
	aP = lx
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aP
	gz = 0
	dF = 1028
	if aP != 0 {
		goto cX
	}
	q = gz
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dF
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
cU:
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gv {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gv + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = i
	ls = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < gw {
		goto cZ
	}
	lt = m.G5
	*(*int32)(unsafe.Add(a, uint32(lt))) = gw + 1
cZ:
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bg
	ap = i
	aq = h
	goto f
cV:
	ly = m.Env.PyObject_GetAttr(m, l, gx)
	a = m.M
	aP = ly
	goto cW
cX:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[389])))
	a0 = Fn10757(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
	if a0 == 0 {
		q = gz
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dF
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	gA = 0
	gB = Fn10956(m, aP, a0)
	a = m.M
	if !(gA <= gB) {
		q = gA
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dF
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gC {
		goto a3
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gD
	if gD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gE {
		goto a4
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gF
	if gF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a4:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gG
	if gB == gG {
		goto c0
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b3
	b4 = 1029
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[390])))
	Y = Fn10757(m, lC)
	a = m.M
	if Y == b3 {
		bn = b4
		bo = b3
		goto u
	}
	lD = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[391])))
	lE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if gI == 0 {
		goto c1
	}
	lF = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, l, gH)
	a = m.M
	a1 = lF
c2:
	if a1 == 0 {
		q = Y
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = b4
		z = f
		A = g
		B = o
		C = i
		r = b3
		D = h
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lI = m.G27
	if lH == lI {
		goto c3
	}
	bi = 0
	aQ = Y
	b5 = bP
	b6 = -2147483646
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	gN = 0
	dI = Fn10758(m, aQ, b5, b6, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
	Fn10740(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gO {
		goto a5
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP
	if gP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a5:
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a6:
	gS = 0
	if dI != 0 {
		goto c4
	}
	q = gS
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = b4
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c0:
	lM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[387])))
	lN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if gV == 0 {
		goto c5
	}
	lO = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, l, gU)
	a = m.M
	az = lO
c6:
	dJ = 0
	dK = 1030
	if az == dJ {
		bn = dK
		bo = dJ
		goto u
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[392])))
	a3 = Fn10757(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a3
	if a3 == 0 {
		q = az
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dK
		z = f
		A = g
		B = o
		C = i
		r = dJ
		D = h
		goto a
	}
	gW = 0
	gX = Fn10956(m, az, a3)
	a = m.M
	if gX < gW {
		q = az
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dK
		z = f
		A = g
		B = o
		C = i
		r = gW
		D = h
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto a7
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gZ
	if gZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a7:
	g0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g0 {
		goto a8
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g1
	if g1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a8:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	if gX == dL {
		goto c7
	}
	dM = 1031
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[393])))
	aA = Fn10757(m, lT)
	a = m.M
	if aA != 0 {
		goto c8
	}
	q = dL
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dM
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c1:
	lG = m.Env.PyObject_GetAttr(m, l, gH)
	a = m.M
	a1 = lG
	goto c2
c3:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
	bh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gJ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gJ + 1
c9:
	gK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gK {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK + 1
da:
	dG = 3
	dH = b + 176
	gL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gL {
		bi = a2
		aQ = bh
		b5 = dH
		b6 = dG
		goto ar
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gM
	if gM != 0 {
		bi = a2
		aQ = bh
		b5 = dH
		b6 = dG
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bi = a2
	aQ = bh
	b5 = dH
	b6 = dG
	goto ar
c4:
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b7 == 0 {
		q = gS
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = b4
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = dI
	lJ = m.G5
	gT = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < gT {
		goto db
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = gT + 1
db:
	lL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = b7
	ap = i
	aq = h
	goto f
c5:
	lP = m.Env.PyObject_GetAttr(m, l, gU)
	a = m.M
	az = lP
	goto c6
c7:
	ha = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ha {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ha + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	dQ = 0
	dR = m.Env.PyObject_VectorcallMethod(m, l4, b+176, int32(-2147483645), dQ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hb {
		goto a9
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hc
	if hc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hd = 1033
	if dR != 0 {
		goto dd
	}
	q = dQ
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = hd
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
c8:
	lU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lV = m.G27
	if lU == lV {
		goto de
	}
	aR = aA
	b8 = -2147483647
	bl = 0
	b9 = bP
as:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	dP = Fn10758(m, aR, b9, b8, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dP
	Fn10740(m, bl)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ba:
	g8 = 0
	if dP != 0 {
		goto df
	}
	q = g8
	s = c
	t = j
	u = d
	v = e
	w = k
	x = n
	y = dM
	z = f
	A = g
	B = o
	C = i
	r = 0
	D = h
	goto a
de:
	bj = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g2 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = g2 + 1
dg:
	g3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g3 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g3 + 1
dh:
	dN = 2
	dO = b + 176
	g4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g4 {
		aR = bj
		b8 = dN
		bl = bk
		b9 = dO
		goto as
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g5
	if g5 != 0 {
		aR = bj
		b8 = dN
		bl = bk
		b9 = dO
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aR = bj
	b8 = dN
	bl = bk
	b9 = dO
	goto as
df:
	ca = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ca == 0 {
		q = g8
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = dM
		z = f
		A = g
		B = o
		C = i
		r = 0
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+16)) = dP
	lW = m.G5
	g9 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < g9 {
		goto di
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = g9 + 1
di:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca)+20)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = ca
	ap = i
	aq = h
	goto f
dd:
	bm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bm
	if bm == 0 {
		q = dQ
		s = c
		t = j
		u = d
		v = e
		w = k
		x = n
		y = hd
		z = f
		A = g
		B = o
		C = i
		r = dR
		D = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = dR
	l5 = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < he {
		goto dj
	}
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l6))) = he + 1
dj:
	l7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	af = c
	ag = j
	ah = d
	ai = e
	aj = k
	ak = n
	al = f
	am = g
	an = o
	ao = bm
	ap = i
	aq = h
	goto f
cA:
	mb = m.Env.PyObject_GetAttr(m, l, hk)
	a = m.M
	N = mb
	goto cB
cF:
	hu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mf = m.G29
	if hu == mf {
		goto dk
	}
	mg = m.G28
	if hu != mg {
		goto dl
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hv != 2 {
		bp = hv
		goto bb
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hx {
		hy = hw
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hx + 1
	mh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hy = mh
dm:
	dS = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(dS)))
	if hz <= 1073741823 {
		hF = hz
		dV = dS
		hG = cb
		goto bc
	}
	bq = dS
	br = cb
bd:
	hH = *(*int32)(unsafe.Add(a, uint32(F)))
	if hH <= 1073741823 {
		goto dn
	}
	bt = b + 252
	G = bq
	aD = br
v:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = hZ
	if f == hZ {
		goto at
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h0 {
		goto at
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h1
	if h1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if g == 0 {
		goto au
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h2 {
		goto au
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h3
	if h3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	mw = m.G22
	if G == mw {
		goto be
	}
	mx = m.G21
	if G == mx {
		goto be
	}
	my = m.G5
	if G != my {
		goto do
	}
be:
	mz = m.G22
	h6 = base.B2i32(G == mz)
dp:
	if h6 == 0 {
		goto dq
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h7 <= ce {
		goto bf
	}
	if ce <= h7>>1 {
		goto bf
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= h8 {
		d9 = e
		ea = S
		ck = ce
		eb = G
		ec = h
		goto bg
	}
	iW = h8
	iX = e
	iY = ce
	d8 = G
	iZ = S
	i0 = h
dr:
	*(*int32)(unsafe.Add(a, uint32(d8))) = iW + 1
	d9 = iX
	ea = iZ
	ck = iY
	eb = d8
	ec = i0
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ck + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(m3+ck<<2))) = eb
	ed = d9
	ee = ea
	ef = ec
bh:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e = ed
	k = ee
	n = dC
	f = aD
	g = G
	o = aN
	be = m4
	h = ef
	goto cv
bi:
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	bt = hV
	G = hX
	aD = hY
	goto v
dn:
	hT = hH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hT
	hU = b + 252
	if hT != 0 {
		bt = hU
		G = bq
		aD = br
		goto v
	}
	hV = hU
	hW = F
	hX = bq
	hY = br
	goto bi
ds:
	hJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hJ {
		goto bj
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hK
	if hK != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dW
	mp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	aC = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if aC == dW {
		hL = dW
		goto dt
	}
	bs = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bs != 0 {
		goto du
	}
	hL = 1
dt:
	hM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hM {
		goto bk
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hN
	if hN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cd
	mq = Fn10910(m)
	a = m.M
	if mq == cd {
		goto dv
	}
	aa = aC
	ab = aB
	ac = f
	ad = g
	ae = cd
	goto b
bl:
	hI = 0
	aa = hI
	ab = aB
	ac = f
	ad = g
	ae = hI
	goto b
dl:
	O = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = O
	if O != 0 {
		goto ds
	}
	goto bl
bc:
	*(*int32)(unsafe.Add(a, uint32(dV))) = hF + 1
	bq = dV
	br = hG
	goto bd
dw:
	cc = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hD + 1
dx:
	dU = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= hE {
		bq = dU
		br = cc
		goto bd
	}
	hF = hE
	dV = dU
	hG = cc
	goto bc
bb:
	if bp < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	mi = m.G1
	mj = m.G17
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+122329, b+64)
	a = m.M
	goto bl
dk:
	hA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hA == 2 {
		goto dw
	}
	bp = hA
	goto bb
dy:
	dT = 0
	if !(dT <= bp) {
		aa = dT
		ab = aB
		ac = f
		ad = g
		ae = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	hB = m.G1
	if bp == 1 {
		goto dz
	}
	hC = 27185
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hB + hC
	mm = m.G17
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hB+52540, b+80)
	a = m.M
	aa = dT
	ab = aB
	ac = f
	ad = g
	ae = 0
	goto b
dz:
	hC = 122704
	goto dA
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hL
	hR = m.G1
	if aC != 0 {
		goto dB
	}
	hS = 27185
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hR + hS
	mt = m.G17
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_Format(m, mu, hR+52540, b+96)
	a = m.M
	aa = aC
	ab = aB
	ac = f
	ad = g
	ae = cd
	goto b
du:
	mr = m.T0[dX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ms = Fn10908(m, mr)
	a = m.M
	if !(0 <= ms) {
		aa = aC
		ab = aB
		ac = f
		ad = g
		ae = bs
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(hO <= 1073741823) {
		bt = b + 248
		G = bs
		aD = aC
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hP
	hQ = b + 248
	if hP == 0 {
		hV = hQ
		hW = O
		hX = bs
		hY = aC
		goto bi
	}
	bt = hQ
	G = bs
	aD = aC
	goto v
dB:
	hS = 122704
	goto dC
h:
	aa = bF
	ab = bG
	ac = aD
	ad = G
	ae = 0
	goto b
do:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto dp
	}
	bF = h4
	bG = 1013
	goto h
dq:
	R = m.Env.PySequence_List(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = R
	aT = 0
	dY = 1017
	if R == aT {
		bF = aT
		bG = dY
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if mB <= dZ {
		goto dD
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h9 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9 + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dZ + 1
	mC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(mC+dZ<<2))) = aN
dF:
	aU = m.Env.PyList_AsTuple(m, R)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ia {
		goto bm
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ib
	if ib != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aU
	if aU == 0 {
		bF = aT
		bG = dY
		goto h
	}
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto bn
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = id
	if id != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	ie = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ie {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ie + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	H = m.Env.PyObject_VectorcallMethod(m, mF, b+176, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	ig = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ig {
		goto bo
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ih
	if ih != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	cf = 1018
	if H == 0 {
		bz = aT
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(H)+4))
	mG = m.G29
	if ii == mG {
		goto dH
	}
	mH = m.G28
	if ii != mH {
		goto dI
	}
	ij = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ij != 2 {
		bu = ij
		goto bp
	}
	ik = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < il {
		im = ik
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = il + 1
	mI = *(*int32)(unsafe.Add(a, uint32(H)+12))
	im = mI
dJ:
	d0 = *(*int32)(unsafe.Add(a, uint32(im)+4))
	in = *(*int32)(unsafe.Add(a, uint32(d0)))
	if in <= 1073741823 {
		it = in
		iu = cg
		d3 = d0
		goto bq
	}
	bv = cg
	bw = d0
br:
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if iv <= 1073741823 {
		goto dK
	}
	by = b + 252
	Z = bv
	E = bw
w:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = iM
	if h == iM {
		goto av
	}
	iN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iN {
		goto av
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iO
	if iO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
av:
	if e == 0 {
		goto aw
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto aw
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	mX = m.G22
	if E == mX {
		goto bs
	}
	mY = m.G21
	if E == mY {
		goto bs
	}
	mZ = m.G5
	if E != mZ {
		goto dL
	}
bs:
	m0 = m.G22
	iS = base.B2i32(E == m0)
dM:
	if iS == 0 {
		goto dN
	}
	iT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iT <= cj {
		goto bt
	}
	if cj <= iT>>1 {
		goto bt
	}
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if iU < 1073741824 {
		iW = iU
		iX = E
		iY = cj
		d8 = E
		iZ = aU
		i0 = Z
		goto dr
	}
	d9 = E
	ea = aU
	ck = cj
	eb = E
	ec = Z
	goto bg
bf:
	mA = m.Env.PyList_Append(m, d, G)
	a = m.M
	if mA != -1 {
		ed = e
		ee = S
		ef = h
		goto bh
	}
	bF = 0
	bG = 1014
	goto h
dD:
	mD = m.Env.PyList_Append(m, R, aN)
	a = m.M
	if 0 <= mD {
		goto dF
	}
	bF = 0
	bG = dY
	goto h
j:
	cl = bA
	cm = bB
	cn = aU
	co = bC
	cp = aD
	cq = G
	cr = bD
	cs = bE
	goto aq
i:
	bA = bz
	bB = e
	bC = cf
	bD = 0
	bE = h
	goto j
bu:
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	by = iI
	Z = iJ
	E = iK
	goto w
dK:
	iG = iv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iG
	iH = b + 252
	if iG != 0 {
		by = iH
		Z = bv
		E = bw
		goto w
	}
	iI = iH
	iJ = bv
	iK = bw
	iL = H
	goto bu
dI:
	P = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if P == 0 {
		bz = aT
		goto i
	}
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto bv
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bv:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d4
	mQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(mQ)+112))
	aE = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if aE == d4 {
		iy = d4
		goto dO
	}
	bx = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bx != 0 {
		goto dP
	}
	iy = 1
dO:
	iz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bw:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ci
	mR = Fn10910(m)
	a = m.M
	if mR == ci {
		goto dQ
	}
	bA = ci
	bB = e
	bC = cf
	bD = aE
	bE = h
	goto j
bq:
	*(*int32)(unsafe.Add(a, uint32(d3))) = it + 1
	bv = iu
	bw = d3
	goto br
dR:
	ch = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ir {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ir + 1
dS:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741824 <= is {
		bv = ch
		bw = d2
		goto br
	}
	it = is
	iu = ch
	d3 = d2
	goto bq
bp:
	if bu < 3 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mJ = m.G1
	mK = m.G17
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, mJ+122329, b+16)
	a = m.M
	bz = aT
	goto i
dH:
	io = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if io == 2 {
		goto dR
	}
	bu = io
	goto bp
dT:
	d1 = 0
	if bu < d1 {
		bz = d1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	ip = m.G1
	if bu == 1 {
		goto dU
	}
	iq = 27185
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ip + iq
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, ip+52540, b+32)
	a = m.M
	bz = d1
	goto i
dU:
	iq = 122704
	goto dV
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iy
	iE = m.G1
	if aE != 0 {
		goto dW
	}
	iF = 27185
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE + iF
	mU = m.G17
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_Format(m, mV, iE+52540, b+48)
	a = m.M
	bA = ci
	bB = e
	bC = cf
	bD = aE
	bE = h
	goto j
dP:
	mS = m.T0[d5].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	mT = Fn10908(m, mS)
	a = m.M
	if !(0 <= mT) {
		bA = bx
		bB = e
		bC = cf
		bD = aE
		bE = h
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(iB <= 1073741823) {
		by = b + 248
		Z = aE
		E = bx
		goto w
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iC
	iD = b + 248
	if iC == 0 {
		iI = iD
		iJ = aE
		iK = bx
		iL = P
		goto bu
	}
	by = iD
	Z = aE
	E = bx
	goto w
dW:
	iF = 122704
	goto dX
bx:
	ed = E
	ee = aU
	ef = Z
	goto bh
ax:
	bA = d6
	bB = E
	bC = d7
	bD = 0
	bE = Z
	goto j
dL:
	iR = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= iR {
		iS = iR
		goto dM
	}
	d6 = 0
	d7 = 1019
	goto ax
dN:
	iV = 0
	m2 = m.Env.PyDict_SetItem(m, i, aD, Z)
	a = m.M
	if iV <= m2 {
		goto bx
	}
	d6 = iV
	d7 = 1023
	goto ax
bt:
	m1 = m.Env.PyList_Append(m, d, E)
	a = m.M
	if m1 != -1 {
		goto bx
	}
	d6 = aT
	d7 = 1020
	goto ax
}
