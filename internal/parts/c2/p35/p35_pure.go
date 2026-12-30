//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p34"
	"unsafe"
)

func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eJ, mN, b, eK, mO, mP, eL, mQ, mR, mS, o, eM, mT, bT, mU, mV int32
	var de, mW, mX, mY, eN, D, mZ, m0, m1, m2, m3, df, eO, eP, eQ, m4 int32
	var bU, eR, eS, eT, eU, m5, m6, eV, m7, m8, m9, aE, na, aF, eW, nb int32
	var nc, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bV, e6, nd, dg, ne, bW int32
	var e7, e8, nf, ng, nh, cl, dh, aG, ni, e9, nj, fa, nk, nl, E, fb int32
	var di, aH, fc, fd, fe, nm, nn, dj, dk, ff, fg, fh, fi, fj, bX, bw int32
	var fk, B, fl, fm, fn, fo, bY, no, np, nq, nr, fp, fq, dl, fr, fs int32
	var ft, fu, fv, ns, nt, fw, nu, nv, nw, aI, nx, R, fx, ny, nz, fy int32
	var fz, fA, fB, fC, fD, fE, dm, fF, fG, bx, fH, nA, nB, fI, nC, nD int32
	var nE, p, nF, bZ, nG, nH, dn, nI, nJ, nK, fJ, F, nL, nM, nN, nO int32
	var nP, do, fK, fL, fM, nQ, b0, fN, fO, fP, fQ, nR, nS, fR, nT, nU int32
	var nV, aJ, dp, nW, nX, aK, fS, nY, nZ, S, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, n0, n1, f1, n2, n3, n4, aL, dq, f2, by, n5, n6, aM, f3 int32
	var n7, n8, bz, f4, f5, f6, f7, f8, f9, ga, gb, bA, bB, aN, gc, gd int32
	var ge, gf, bC, gg, gh, gi, cm, gj, gk, gl, n9, gm, oa, ob, gn, oc int32
	var od, oe, q, dr, of, b1, og, oh, ds, oi, oj, ok, G, ol, om, on int32
	var oo, op, dt, gp, gq, gr, oq, b2, gs, gt, gu, C, gv, aO, h, gw int32
	var or, os, gx, ot, ou, ov, j, du, gy, ow, gz, ox, oy, oz, oA, gA int32
	var oB, oC, gB, oD, gC, gD, gE, gF, aP, dv, gG, oE, oF, dw, dx, gH int32
	var gI, oG, cn, co, dy, dz, b3, gJ, oH, oI, gK, oJ, oK, oL, aQ, gL int32
	var gM, oM, oN, gN, gO, gP, dA, r, gQ, gR, oO, oP, gS, oQ, oR, oS int32
	var s, gT, oT, oU, gU, gV, gW, cp, gX, bD, oV, gY, bE, oW, dB, cq int32
	var cr, cs, gZ, ct, b4, k, dC, H, aR, T, z, oX, oY, g0, oZ, dD int32
	var g1, dE, g2, dF, g3, dG, g4, g5, o0, o1, o2, cu, g6, g7, g8, g9 int32
	var ha, t, hb, hc, o3, o4, dH, hd, dI, he, aS, hf, hg, hh, o5, o6 int32
	var U, hi, o7, o8, cv, hj, hk, hl, hm, hn, dJ, I, ho, hp, hq, o9 int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, pa, pb, hA, pc, pd, pe, aT int32
	var dK, hB, pf, pg, hC, hD, hE, ph, hF, pi, hG, pj, pk, pl, pm, hH int32
	var b5, hI, hJ, hK, pn, po, hL, pp, pq, pr, aU, dL, ps, pt, aV, hM int32
	var pu, pv, hN, hO, hP, hQ, hR, hS, hT, pw, px, hU, py, pz, pA, aW int32
	var hV, pB, pC, hW, hX, hY, hZ, h0, pD, h1, pE, u, h2, h3, b6, h4 int32
	var h5, h6, pF, h7, pG, h8, pH, pI, pJ, pK, h9, ia, ib, pL, pM, V int32
	var ic, pN, pO, id, ie, ig, ih, ii, dM, c, ij, pP, pQ, ik, pR, pS int32
	var pT, aX, il, im, pU, pV, in, io, ip, iq, ir, pW, pX, is, pY, pZ int32
	var p0, J, it, iu, p1, p2, iv, p3, p4, p5, K, iw, ix, cw, p6, iy int32
	var p7, iz, p8, p9, aY, bF, iA, iB, qa, aZ, iC, qb, qc, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, qd, qe, iO, qf, qg, qh, a0, iP int32
	var iQ, qi, qj, iR, iS, iT, iU, iV, qk, ql, iW, qm, qn, qo, L, iX int32
	var iY, iZ, qp, qq, i0, qr, qs, qt, N, qu, i1, qv, i2, qw, qx, a1 int32
	var bG, i3, i4, qy, a2, i5, qz, qA, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, qB, qC, jh, qD, qE, qF, a3, ji, jj, qG, qH, jk, jl int32
	var jm, jn, qI, W, jo, qJ, qK, jp, jq, jr, js, jt, ju, qL, qM, jv int32
	var qN, qO, qP, a4, jw, jx, qQ, qR, jy, jz, jA, jB, qS, a5, jC, qT int32
	var qU, jD, jE, jF, jG, jH, qV, qW, jI, qX, qY, qZ, a6, jJ, jK, q0 int32
	var q1, jL, jM, jN, jO, q2, X, jP, q3, q4, jQ, jR, jS, jT, jU, jV int32
	var q5, q6, jW, q7, q8, q9, a7, jX, ra, rb, jY, jZ, j0, j1, rc, rd int32
	var j2, re, j3, rf, rg, v, j4, rh, j5, ri, j6, rj, rk, a8, j7, j8 int32
	var j9, ka, dN, kb, rl, rm, Y, rn, ro, dO, dP, kc, kd, ke, kf, kg int32
	var dQ, b7, kh, b8, ki, kj, b9, kk, kl, km, rp, kn, rq, ko, rr, rs int32
	var a9, kp, bH, kq, kr, rt, Z, ks, ru, rv, kt, ku, kv, kw, kx, dR int32
	var ky, kz, kA, rw, kB, rx, ry, aa, dS, kC, rz, ca, kD, rA, rB, rC int32
	var dT, ba, kE, kF, kG, rD, rE, rF, kH, kI, kJ, kK, kL, rG, rH, kM int32
	var rI, rJ, rK, bb, kN, rL, rM, kO, kP, kQ, rN, rO, kR, dU, kS, kT int32
	var ab, rP, rQ, rR, cb, cx, kU, kV, dV, cy, cz, cA, cB, kW, kX, kY int32
	var kZ, k0, k1, k2, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, O, cc, cd, ce, d9, ea, eb, k3, k4, bc, k5, k6, cC, P, rS int32
	var Q, k7, k8, rT, rU, rV, ec, k9, rW, rX, la, lb, ed, lc, ld, rY int32
	var le, rZ, cD, lf, cf, ee, bI, r0, bd, lg, lh, li, lj, r1, r2, be int32
	var lk, r3, r4, cg, ll, lm, ln, lo, lp, cE, lq, lr, r5, ls, r6, ch int32
	var r7, lt, ef, eg, eh, lu, lv, lw, lx, ly, lz, lA, ei, lB, lC, lD int32
	var ac, bf, ad, lE, A, w, x, y, ci, lF, d, e, f, g, bg, bh int32
	var bi, bj, bk, cF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6, ej, ek, el, em int32
	var en, l7, l8, l9, ma, mb, mc, cG, md, me, eo, ep, eq, cj, er, es int32
	var et, eu, ev, ew, ex, ey, mf, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, mg, mh, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, mi, mj, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bJ, bK, bL int32
	var ck, bM, bv, az, bN, aA, bO, c0, mk, ml, mm, mn, mo, mp, mq, r8 int32
	var ez, mr, ms, mt, eA, mu, mv, mw, mx, my, eB, eC, eD, eE, eF, eG int32
	var eH, eI, c1, c2, c3, c4, c5, c6, c7, c8, mz, mA, aB, bP, aC, bQ int32
	var bR, aD, bS, mB, mC, mD, mE, mF, mG, c9, da, db, dc, mH, mI, l int32
	var i, n, dd, mJ, mK, mL, mM int32
	_ = oz
	eJ = 0
	mN = m.G0
	b = mN - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mO = m.G10
	mP = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[0])))
	if eK == mO {
		goto bB
	}
	mQ = m.G38
	if eK != mQ {
		goto bC
	}
bB:
	mR = Fn2014(m, l1, eL)
	a = m.M
	o = mR
bD:
	eM = 0
	if o != 0 {
		goto bE
	}
	di = 328
Y:
	aH = 0
	lP = aH
	lQ = aH
	lR = eM
	lS = di
	lT = aH
	lU = aH
	lV = aH
	lW = aH
	lX = aH
bF:
	bJ = lP
	bK = lQ
	bL = lR
	ck = lS
	bM = lT
	bv = 0
	az = lU
	bN = lV
	aA = lW
	bO = lX
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c0 == 0 {
		goto A
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < mk {
		goto A
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = ml
	if ml != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mm {
		goto B
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mn
	if mn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if az == 0 {
		goto C
	}
	mo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mo {
		goto C
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mp
	if mp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	mq = m.G1
	Fn1960(m, mq+54149, ck, mq+2131)
	a = m.M
	if bv != 0 {
		goto bG
	}
	eB = bJ
	eC = b
	eD = bK
	eE = 0
	eF = bL
	eG = bM
	eH = bN
	eI = bO
bH:
	if eF == 0 {
		aB = eB
		bP = eC
		aC = eD
		bQ = eI
		bR = eE
		aD = eG
		bS = eH
		goto l
	}
	c1 = eB
	c2 = eC
	c3 = eD
	c4 = eI
	c5 = eE
	c6 = eF
	c7 = eG
	c8 = eH
bI:
	mz = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mz {
		aB = c1
		bP = c2
		aC = c3
		bQ = c4
		bR = c5
		aD = c7
		bS = c8
		goto l
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mA
	if mA != 0 {
		aB = c1
		bP = c2
		aC = c3
		bQ = c4
		bR = c5
		aD = c7
		bS = c8
		goto l
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	aB = c1
	bP = c2
	aC = c3
	bQ = c4
	bR = c5
	aD = c7
	bS = c8
l:
	if aC == 0 {
		goto D
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mB {
		goto D
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mC
	if mC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aD == 0 {
		goto E
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mD {
		goto E
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mE
	if mE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if aB == 0 {
		goto F
	}
	mF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mF {
		goto F
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mG
	if mG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
F:
	if bS == 0 {
		l = bP
		i = bQ
		n = bR
		goto b
	}
	c9 = bP
	da = bQ
	db = bR
	dc = bS
bJ:
	mH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mH {
		l = c9
		i = da
		n = db
		goto b
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mI
	if mI != 0 {
		l = c9
		i = da
		n = db
		goto b
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	l = c9
	i = da
	n = db
b:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if dd == 0 {
		goto G
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mJ {
		goto G
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mK
	if mK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	mL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mL {
		goto H
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mM
	if mM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	m.G0 = l + 32
	return n
bC:
	mS = m.Env.PyObject_GetItem(m, l1, eL)
	a = m.M
	o = mS
	goto bD
Z:
	if 1073741823 < ez {
		goto aa
	}
	my = ez + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = my
	if my != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aa:
	eB = mx
	eC = b
	eD = ms
	eE = mt
	eF = mu
	eG = mr
	eH = mv
	eI = mw
	goto bH
m:
	bJ = cS
	bK = cU
	bL = eM
	ck = cV
	bM = cR
	bv = cW
	az = cX
	bN = cY
	aA = cZ
	bO = cT
	goto k
h:
	mi = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mi {
		cR = bl
		cS = bm
		cT = bn
		cU = bo
		cV = bp
		cW = br
		cX = bs
		cY = bt
		cZ = bu
		goto m
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mj
	if mj != 0 {
		cR = bl
		cS = bm
		cT = bn
		cU = bo
		cV = bp
		cW = br
		cX = bs
		cY = bt
		cZ = bu
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	cR = bl
	cS = bm
	cT = bn
	cU = bo
	cV = bp
	cW = br
	cX = bs
	cY = bt
	cZ = bu
	goto m
d:
	if au == 0 {
		cR = ap
		cS = aq
		cT = ar
		cU = as
		cV = at
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		goto m
	}
	bl = ap
	bm = aq
	bn = ar
	bo = as
	bp = at
	bq = au
	br = av
	bs = aw
	bt = ax
	bu = ay
	goto h
g:
	mg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mg {
		ap = ae
		aq = af
		ar = ah
		as = ai
		at = aj
		au = ak
		av = al
		aw = am
		ax = an
		ay = ao
		goto d
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mh
	if mh != 0 {
		ap = ae
		aq = af
		ar = ah
		as = ai
		at = aj
		au = ak
		av = al
		aw = am
		ax = an
		ay = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ap = ae
	aq = af
	ar = ah
	as = ai
	at = aj
	au = ak
	av = al
	aw = am
	ax = an
	ay = ao
	goto d
n:
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
	aj = cM
	ak = cN
	al = cO
	am = 0
	an = cP
	ao = cQ
	goto g
I:
	mf = 0
	cH = er
	cI = es
	cJ = et
	cK = eu
	cL = ev
	cM = ew
	cN = mf
	cO = ex
	cP = ey
	cQ = mf
	goto n
J:
	cj = 0
	er = cj
	es = cj
	et = eo
	eu = cj
	ev = cj
	ew = ep
	ex = eq
	ey = cj
	goto I
ab:
	eo = md
	ep = me
	eq = 0
	goto J
ac:
	cG = 0
	bl = cG
	bm = cG
	bn = l7
	bo = cG
	bp = l8
	bq = l9
	br = cG
	bs = ma
	bt = mb
	bu = mc
	goto h
K:
	l7 = ej
	l8 = ek
	l9 = el
	ma = em
	mb = 0
	mc = en
	goto ac
ad:
	ej = 0
	ek = l3
	el = l4
	em = l5
	en = l6
	goto K
ae:
	l3 = lY
	l4 = l0
	l5 = lZ
	l6 = 0
	goto ad
af:
	ap = lG
	aq = lH
	ar = lI
	as = lJ
	at = lK
	au = lL
	av = lM
	aw = 0
	ax = lN
	ay = lO
	goto d
e:
	cF = 0
	lP = cF
	lQ = cF
	lR = cF
	lS = bg
	lT = cF
	lU = bh
	lV = bi
	lW = bj
	lX = bk
	goto bF
a:
	bg = d
	bh = e
	bi = 0
	bj = f
	bk = g
	goto e
i:
	lF = 0
	d = ci
	e = lF
	f = lF
	g = bY
	goto a
c:
	d = w
	e = 0
	f = x
	g = y
	goto a
f:
	Fn1944(m, bf)
	a = m.M
	lE = 345
	A = 0
	if ac == A {
		ap = A
		aq = A
		ar = A
		as = A
		at = lE
		au = ad
		av = C
		aw = h
		ax = A
		ay = aO
		goto d
	}
	ae = A
	af = A
	ag = ac
	ah = A
	ai = A
	aj = lE
	ak = ad
	al = C
	am = h
	an = A
	ao = aO
	goto g
ag:
	lD = 0
	ez = ly
	mr = lz
	ms = lA
	mt = ei
	eA = ei
	mu = lB
	mv = lD
	mw = lD
	mx = lC
	goto Z
ah:
	k5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k5 {
		goto ai
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k6
	if k6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	P = cC
L:
	rS = Fn2042(m, bc, k3, b+4, b+24, k4)
	a = m.M
	switch rS + 1 {
	case 0:
		ac = cC
		bf = P
		ad = bc
		goto f
	case 1:
		goto bK
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto M
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k7 {
		goto M
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k8
	if k8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	rT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+87)))
	if rU&17 != 0 {
		P = Q
		goto L
	}
	rV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if rV <= ec {
		goto bL
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ec + 1
	rW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(rW+ec<<2))) = Q
	P = Q
	goto L
aj:
	k3 = 0
	k4 = gF
	bc = aP
	goto ah
N:
	l3 = d9
	l4 = ea
	l5 = eb
	l6 = 0
	goto ad
j:
	ej = c
	ek = cc
	el = cd
	em = ce
	en = 0
	goto K
ak:
	O = 0
	if d2 == O {
		ap = O
		aq = O
		ar = d3
		as = O
		at = d4
		au = d5
		av = O
		aw = d6
		ax = d7
		ay = d8
		goto d
	}
	ae = O
	af = O
	ag = d2
	ah = d3
	ai = O
	aj = d4
	ak = d5
	al = O
	am = d6
	an = d7
	ao = d8
	goto g
O:
	d2 = dW
	d3 = dX
	d4 = dY
	d5 = dZ
	d6 = d0
	d7 = 0
	d8 = d1
	goto ak
bN:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pa = m.G10
	pb = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[0])))
	if hz == pa {
		goto bO
	}
	pc = m.G38
	if hz != pc {
		goto bP
	}
bO:
	pd = Fn2014(m, l1, hA)
	a = m.M
	aT = pd
bQ:
	if aT != 0 {
		goto bR
	}
	dK = 0
	d = 359
	e = dK
	f = dK
	g = dK
	goto a
al:
	hy = 0
	lG = hr
	lH = hs
	lI = hy
	lJ = ht
	lK = hu
	lL = hv
	lM = hw
	lN = hx
	lO = hy
	goto af
bS:
	fc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fc {
		goto am
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fd
	if fd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	nm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nn = m.G22
	if nm == nn {
		goto bT
	}
	fj = b + 16
	bX = E
	bw = fe
	fk = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	B = Fn1963(m, bX, fj, fk)
	a = m.M
	if bw == 0 {
		goto P
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fl {
		goto P
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fm
	if fm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	fn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fn {
		goto an
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fo
	if fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
an:
	bY = 0
	if B == bY {
		ci = fb
		goto i
	}
	no = m.G12
	if B == no {
		goto ao
	}
	np = m.G11
	if B == np {
		goto ao
	}
	nq = m.G5
	if B != nq {
		goto bV
	}
ao:
	nr = m.G12
	fr = base.B2i32(B == nr)
bW:
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	if fr == 0 {
		goto bX
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fu {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu + 1
bY:
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ns = m.G10
	nt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	if fv == ns {
		goto bZ
	}
	nu = m.G38
	if fv != nu {
		goto b0
	}
bZ:
	nv = Fn2014(m, l1, fw)
	a = m.M
	aI = nv
b1:
	if aI != 0 {
		goto b2
	}
	lY = 332
	lZ = 0
	goto ae
bE:
	mT = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[2])))
	mU = m.G5
	if bT != mU {
		goto b3
	}
	mV = m.G5
	if o != mV {
		goto o
	}
	bU = 1
p:
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto aq
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	if bU == 0 {
		goto b4
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eT + 1
b5:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m5 = m.G10
	m6 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	if eU == m5 {
		goto b6
	}
	m7 = m.G38
	if eU != m7 {
		goto b7
	}
b6:
	m8 = Fn2014(m, l1, eV)
	a = m.M
	aE = m8
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	if aE != 0 {
		goto b9
	}
	lY = 329
	lZ = 0
	goto ae
ca:
	m4 = m.Env.PyUnicode_Equal(m, o, bT)
	a = m.M
	bU = base.B2i32(m4 != 0)
	goto p
o:
	eN = 328
	D = m.Env.PyObject_RichCompare(m, o, bT, int32(2))
	a = m.M
	if D == 0 {
		md = o
		me = eN
		goto ab
	}
	mZ = m.G12
	if D == mZ {
		goto ar
	}
	m0 = m.G11
	if D == m0 {
		goto ar
	}
	m1 = m.G5
	if D != m1 {
		goto cb
	}
ar:
	m2 = m.G12
	df = base.B2i32(D == m2)
cc:
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	eQ = 0
	if eQ <= df {
		bU = df
		goto p
	}
	eo = o
	ep = eN
	eq = eQ
	goto J
b3:
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mW = m.G23
	if de == mW {
		goto o
	}
	mX = m.G24
	if de != mX {
		goto cd
	}
	if o != bT {
		goto o
	}
	bU = 1
	goto p
cd:
	mY = m.G25
	if de != mY {
		goto o
	}
	if o != bT {
		goto ca
	}
	bU = 1
	goto p
cb:
	m3 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	df = m3
	goto cc
b4:
	e6 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[3])))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[4])))
	ne = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nd, dg, ne)
	a = m.M
	if bW == 0 {
		goto ce
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e7 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	aG = bW
cg:
	ni = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[5])))
	nj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if fa == 0 {
		goto ch
	}
	nk = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, aG, e9)
	a = m.M
	E = nk
ci:
	fb = 331
	if E != 0 {
		goto bS
	}
	di = fb
	goto Y
b7:
	m9 = m.Env.PyObject_GetItem(m, l1, eV)
	a = m.M
	aE = m9
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	na = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[6])))
	if aF != 0 {
		goto cj
	}
	e5 = l0
ck:
	bV = 0
	hr = bV
	hs = bV
	ht = bV
	hu = 329
	hv = e5
	hw = bV
	hx = bV
	goto al
cl:
	l = b
	i = 0
	n = eX
	goto b
cj:
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW + 1
cm:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[7])))
	eX = m.Env.PyObject_VectorcallMethod(m, nc, b+12, int32(-2147483646), aF)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e0 {
		goto au
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e1
	if e1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e3 {
		goto av
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e4
	if e4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
av:
	if eX != 0 {
		goto cl
	}
	e5 = e2
	goto ck
ce:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto aw
	}
	nf = m.G17
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_GivenExceptionMatches(m, e8, ng)
	a = m.M
	if nh != 0 {
		goto cn
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	d = 331
	e = cl
	f = cl
	g = cl
	goto a
aw:
	dh = Fn1962(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dh
	if dh != 0 {
		aG = dh
		goto cg
	}
	di = 331
	goto Y
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ch:
	nl = m.Env.PyObject_GetAttr(m, aG, e9)
	a = m.M
	E = nl
	goto ci
bT:
	dj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ff {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ff + 1
co:
	fg = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fg {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fg + 1
cp:
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	fj = b + 12
	bX = dj
	bw = dk
	fk = 2
	goto bU
bV:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fp <= fq {
		fr = fq
		goto bW
	}
	dl = 0
	dW = B
	dX = dl
	dY = 331
	dZ = dl
	d0 = fp
	d1 = dl
	goto O
bX:
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nA = m.G10
	nB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[0])))
	if fH == nA {
		goto cq
	}
	nC = m.G38
	if fH != nC {
		goto cr
	}
cq:
	nD = Fn2014(m, l1, fI)
	a = m.M
	p = nD
cs:
	if p != 0 {
		goto ct
	}
	ci = 334
	goto i
b0:
	nw = m.Env.PyObject_GetItem(m, l1, fw)
	a = m.M
	aI = nw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	nx = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	if R != 0 {
		goto cu
	}
	fF = l0
	fG = aI
cv:
	bx = 0
	lG = bx
	lH = bx
	lI = bx
	lJ = bx
	lK = 332
	lL = fF
	lM = bx
	lN = bx
	lO = fG
	goto af
cw:
	l = b
	i = 0
	n = fy
	goto b
cu:
	fx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fx + 1
cx:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[7])))
	fy = m.Env.PyObject_VectorcallMethod(m, nz, b+12, int32(-2147483646), R)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto ay
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fA
	if fA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fB {
		goto az
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC
	if fC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	fD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dm
	if fy != 0 {
		goto cw
	}
	fF = dm
	fG = dm
	goto cv
cr:
	nE = m.Env.PyObject_GetItem(m, l1, fI)
	a = m.M
	p = nE
	goto cs
ct:
	nF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[8])))
	nG = m.G5
	if bZ != nG {
		goto cy
	}
	nH = m.G5
	if p != nH {
		goto q
	}
	b0 = 1
r:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if b0 == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	fP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fP {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fP + 1
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nR = m.G10
	nS = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[9])))
	if fQ == nR {
		goto cB
	}
	nT = m.G38
	if fQ != nT {
		goto cC
	}
cB:
	nU = Fn2014(m, l1, fR)
	a = m.M
	aJ = nU
cD:
	dp = 337
	if aJ == 0 {
		ci = dp
		goto i
	}
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	nX = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[6])))
	if aK == 0 {
		w = dp
		x = aJ
		y = bY
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fS {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS + 1
cE:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[7])))
	S = m.Env.PyObject_VectorcallMethod(m, nZ, b+12, int32(-2147483646), aK)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	if S != 0 {
		goto cF
	}
	w = dp
	x = 0
	y = bY
	goto c
cG:
	nQ = m.Env.PyUnicode_Equal(m, p, bZ)
	a = m.M
	b0 = base.B2i32(nQ != 0)
	goto r
q:
	fJ = 334
	F = m.Env.PyObject_RichCompare(m, p, bZ, int32(2))
	a = m.M
	if F == 0 {
		md = p
		me = fJ
		goto ab
	}
	nL = m.G12
	if F == nL {
		goto aF
	}
	nM = m.G11
	if F == nM {
		goto aF
	}
	nN = m.G5
	if F != nN {
		goto cH
	}
aF:
	nO = m.G12
	do = base.B2i32(F == nO)
cI:
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	fM = 0
	if do < fM {
		eo = p
		ep = fJ
		eq = fM
		goto J
	}
	b0 = do
	goto r
cy:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nI = m.G23
	if dn == nI {
		goto q
	}
	nJ = m.G24
	if dn != nJ {
		goto cJ
	}
	if p != bZ {
		goto q
	}
	b0 = 1
	goto r
cJ:
	nK = m.G25
	if dn != nK {
		goto q
	}
	if p != bZ {
		goto cG
	}
	b0 = 1
	goto r
cH:
	nP = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	do = nP
	goto cI
cz:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oa = m.G10
	ob = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[0])))
	if gm == oa {
		goto cK
	}
	oc = m.G38
	if gm != oc {
		goto cL
	}
cK:
	od = Fn2014(m, l1, gn)
	a = m.M
	q = od
cM:
	dr = 342
	if q == 0 {
		ci = dr
		goto i
	}
	of = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[10])))
	og = m.G5
	if b1 != og {
		goto cN
	}
	oh = m.G5
	if q != oh {
		goto s
	}
	b2 = 1
t:
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	if b2 == 0 {
		goto cO
	}
	gu = 0
	C = m.Env.PyList_New(m, gu)
	a = m.M
	if C != 0 {
		goto cP
	}
	gv = 0
	d = 343
	e = gu
	f = gv
	g = gv
	goto a
cC:
	nV = m.Env.PyObject_GetItem(m, l1, fR)
	a = m.M
	aJ = nV
	goto cD
cF:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fZ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fZ + 1
cQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n0 = m.G10
	n1 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[11])))
	if f0 == n0 {
		goto cR
	}
	n2 = m.G38
	if f0 != n2 {
		goto cS
	}
cR:
	n3 = Fn2014(m, l1, f1)
	a = m.M
	aL = n3
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	dq = 338
	f2 = 0
	if aL != 0 {
		goto cU
	}
	by = 0
	cH = by
	cI = by
	cJ = S
	cK = by
	cL = by
	cM = dq
	cN = by
	cO = f2
	cP = by
	cQ = l0
	goto n
cS:
	n4 = m.Env.PyObject_GetItem(m, l1, f1)
	a = m.M
	aL = n4
	goto cT
cU:
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	n6 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[6])))
	if aM != 0 {
		goto cV
	}
	gb = l0
cW:
	bA = 0
	cH = bA
	cI = bA
	cJ = S
	cK = bA
	cL = bA
	cM = dq
	cN = bA
	cO = f2
	cP = bA
	cQ = gb
	goto n
cX:
	bB = Fn2050(m, S, bz)
	a = m.M
	if bB != 0 {
		goto cY
	}
	aN = 0
	cH = aN
	cI = aN
	cJ = S
	cK = aN
	cL = aN
	cM = dq
	cN = bz
	cO = aN
	cP = aN
	cQ = aN
	goto n
cV:
	f3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3 + 1
cZ:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[7])))
	bz = m.Env.PyObject_VectorcallMethod(m, n8, b+12, int32(-2147483646), aM)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f4 {
		goto aI
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f5
	if f5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aI:
	f6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f9 {
		goto aK
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ga
	if ga != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aK:
	if bz != 0 {
		goto cX
	}
	gb = f8
	goto cW
cY:
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto aL
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	ge = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aM:
	bC = m.Env.PySet_New(m, bB)
	a = m.M
	if bC == 0 {
		gg = 0
		d = 336
		e = bB
		f = gg
		g = gg
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gh {
		goto aN
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gi
	if gi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aN:
	cm = m.Env.PySequence_List(m, bC)
	a = m.M
	if cm == 0 {
		d9 = 335
		ea = bC
		eb = 0
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto aO
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aO:
	gl = 0
	n9 = m.Env.PyList_Sort(m, cm)
	a = m.M
	if !(n9 < gl) {
		l = b
		i = 0
		n = cm
		goto b
	}
	d = 335
	e = cm
	f = gl
	g = 0
	goto a
cL:
	oe = m.Env.PyObject_GetItem(m, l1, gn)
	a = m.M
	q = oe
	goto cM
c0:
	oq = m.Env.PyUnicode_Equal(m, q, b1)
	a = m.M
	b2 = base.B2i32(oq != 0)
	goto t
s:
	G = m.Env.PyObject_RichCompare(m, q, b1, int32(2))
	a = m.M
	if G != 0 {
		goto c1
	}
	d = dr
	e = q
	f = 0
	g = bY
	goto a
cN:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oi = m.G23
	if ds == oi {
		goto s
	}
	oj = m.G24
	if ds != oj {
		goto c2
	}
	if q != b1 {
		goto s
	}
	b2 = 1
	goto t
c2:
	ok = m.G25
	if ds != ok {
		goto s
	}
	if q != b1 {
		goto c0
	}
	b2 = 1
	goto t
c1:
	ol = m.G12
	if G == ol {
		goto aP
	}
	om = m.G11
	if G == om {
		goto aP
	}
	on = m.G5
	if G != on {
		goto c3
	}
aP:
	oo = m.G12
	dt = base.B2i32(G == oo)
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aQ:
	gr = 0
	if gr <= dt {
		b2 = dt
		goto t
	}
	d = dr
	e = q
	f = gr
	g = 0
	goto a
c3:
	op = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	dt = op
	goto c4
cO:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oH = m.G10
	oI = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[0])))
	if gJ == oH {
		goto c5
	}
	oJ = m.G38
	if gJ != oJ {
		goto c6
	}
c5:
	oK = Fn2014(m, l1, gK)
	a = m.M
	aQ = oK
c7:
	gL = 351
	if aQ == 0 {
		ci = gL
		goto i
	}
	gM = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[12])))
	gN = Fn2022(m, aQ, oN)
	a = m.M
	if gM <= gN {
		goto c8
	}
	d = gL
	e = aQ
	f = gM
	g = 0
	goto a
cP:
	aO = 0
	h = m.Env.PyList_New(m, aO)
	a = m.M
	if h == aO {
		ac = aO
		bf = aO
		ad = aO
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	or = m.G10
	os = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[13])))
	if gw == or {
		goto c9
	}
	ot = m.G38
	if gw != ot {
		goto da
	}
c9:
	ou = Fn2014(m, l1, gx)
	a = m.M
	j = ou
db:
	du = 0
	if j != 0 {
		goto dc
	}
	gy = 0
	ac = gy
	bf = du
	ad = gy
	goto f
da:
	ov = m.Env.PyObject_GetItem(m, l1, gx)
	a = m.M
	j = ov
	goto db
dc:
	ow = m.G5
	if j == ow {
		gz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gz + 17717
		ox = m.G4
		oy = *(*int32)(unsafe.Add(a, uint32(ox)))
		oz = m.Env.PyErr_Format(m, oy, gz+104551, b)
		a = m.M
		oA = m.G5
		ac = oA
		bf = du
		ad = 0
		goto f
	}
	gA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oB = m.G10
	oC = m.G1
	if gA == oB {
		goto dd
	}
	gB = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[14])))
	oD = m.G38
	if gA != oD {
		goto de
	}
dd:
	gC = m.Env.PyDict_Size(m, j)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if gD <= 1073741823 {
		goto df
	}
	dy = gC
	dz = 1
	b3 = j
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b3
	if b3 != 0 {
		k3 = dy
		k4 = dz
		bc = b3
		goto ah
	}
	ac = j
	bf = du
	ad = 0
	goto f
de:
	if gB == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	gF = 0
	aP = m.Env.PyObject_VectorcallMethod(m, gB, b+12, int32(-2147483647), gF)
	a = m.M
	if aP != 0 {
		goto dh
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dv
	ac = j
	bf = dv
	ad = dv
	goto f
df:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + gE
	dy = gC
	dz = gE
	b3 = j
	goto aR
u:
	dy = cn
	dz = 0
	b3 = co
	goto aR
dg:
	oG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	cn = 0
	co = oG
	goto u
dh:
	gG = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	oE = m.G32
	if gG == oE {
		goto aj
	}
	oF = m.G37
	if gG == oF {
		goto aj
	}
	dw = m.Env.PyObject_GetIter(m, aP)
	a = m.M
	dx = 0
	gH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gH {
		cn = dx
		co = dw
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gI
	if gI != 0 {
		cn = dx
		co = dw
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cn = dx
	co = dw
	goto u
c6:
	oL = m.Env.PyObject_GetItem(m, l1, gK)
	a = m.M
	aQ = oL
	goto c7
c8:
	gO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gO {
		goto aS
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gP
	if gP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	if gN == 0 {
		goto bN
	}
	dA = 0
	r = m.Env.PyList_New(m, dA)
	a = m.M
	if r == 0 {
		gQ = 0
		d = 352
		e = gQ
		f = dA
		g = gQ
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oO = m.G10
	oP = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[13])))
	if gR == oO {
		goto di
	}
	oQ = m.G38
	if gR != oQ {
		goto dj
	}
di:
	oR = Fn2014(m, l1, gS)
	a = m.M
	s = oR
dk:
	if s != 0 {
		goto dl
	}
	gX = 0
dm:
	bD = 0
	bJ = bD
	bK = bD
	bL = bD
	ck = 353
	bM = bD
	bv = r
	az = gX
	bN = bD
	aA = dA
	bO = bD
	goto k
dj:
	oS = m.Env.PyObject_GetItem(m, l1, gS)
	a = m.M
	s = oS
	goto dk
v:
	dC = 0
	H = dC
	aR = ct
	T = dC
	z = dC
dn:
	if b4 != 0 {
		goto do
	}
	oX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oY = m.G37
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oX != oY {
		goto dp
	}
	if g0 <= aR {
		goto w
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(oZ+aR<<2)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if g1 < 1073741824 {
		dF = dD
		g3 = g1
		goto aT
	}
	dG = dD
aU:
	ha = aR + 1
	t = dG
dq:
	if T == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	o3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+87)))
	if o4&4 == 0 {
		goto dr
	}
	dH = 0
	hd = Fn2021(m, t, dH, dH)
	a = m.M
	if hd != 0 {
		aS = hd
		goto R
	}
	dI = 0
	bl = z
	bm = H
	bn = dI
	bo = t
	bp = 354
	bq = k
	br = r
	bs = dH
	bt = dI
	bu = dI
	goto h
aV:
	if 1073741823 < dB {
		ct = cq
		b4 = cr
		k = cs
		goto v
	}
	gZ = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gZ
	if gZ != 0 {
		ct = cq
		b4 = cr
		k = cs
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ct = cq
	b4 = cr
	k = cs
	goto v
ds:
	oV = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(oV)+112))
	if gY != 0 {
		goto dt
	}
	bE = 0
	bl = bE
	bm = bE
	bn = bE
	bo = bE
	bp = 353
	bq = cp
	br = r
	bs = s
	bt = bE
	bu = bE
	goto h
dl:
	gT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oT = m.G37
	if gT == oT {
		goto du
	}
	oU = m.G32
	if gT != oU {
		goto dv
	}
du:
	gU = *(*int32)(unsafe.Add(a, uint32(s)))
	if gU <= 1073741823 {
		goto dw
	}
	ct = 0
	b4 = 0
	k = s
	goto v
dv:
	cp = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if cp != 0 {
		goto ds
	}
	gX = s
	goto dm
dw:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gV
	gW = 0
	dB = gV
	cq = gW
	cr = gW
	cs = s
	goto aV
dt:
	oW = *(*int32)(unsafe.Add(a, uint32(s)))
	dB = oW
	cq = -1
	cr = gY
	cs = cp
	goto aV
dx:
	hr = cv
	hs = aS
	ht = t
	hu = 356
	hv = k
	hw = r
	hx = 0
	goto al
w:
	g6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g6 {
		goto aW
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g7
	if g7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aW:
	g8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g8 <= 1073741823 {
		goto dy
	}
	aB = H
	bP = b
	aC = T
	bQ = 0
	bR = r
	aD = z
	bS = 0
	goto l
do:
	g4 = m.T0[b4].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g4 != 0 {
		ha = aR
		t = g4
		goto dq
	}
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto w
	}
	o0 = m.G27
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = Fn2017(m, g5, o1)
	a = m.M
	if o2 != 0 {
		goto dz
	}
	cu = 0
	bl = z
	bm = H
	bn = cu
	bo = T
	bp = 353
	bq = k
	br = r
	bs = cu
	bt = cu
	bu = cu
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(dF))) = g3 + 1
	dG = dF
	goto aU
dp:
	if g0 <= aR {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(k+16+aR<<2)))
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		dG = dE
		goto aU
	}
	dF = dE
	g3 = g2
	goto aT
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
dy:
	g9 = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = g9
	ly = g9
	lz = z
	lA = T
	ei = r
	lB = 0
	lC = H
	goto ag
R:
	if H == 0 {
		goto S
	}
	hf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hf {
		goto S
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hg
	if hg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hh {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh + 1
dA:
	o5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o6 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if U != 0 {
		goto dB
	}
	dJ = l0
dC:
	I = 0
	ho = 355
	if dJ == I {
		ap = z
		aq = aS
		ar = I
		as = t
		at = ho
		au = k
		av = r
		aw = I
		ax = I
		ay = I
		goto d
	}
	ae = z
	af = aS
	ag = dJ
	ah = I
	ai = t
	aj = ho
	ak = k
	al = r
	am = I
	an = I
	ao = I
	goto g
dr:
	he = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < he {
		aS = t
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = he + 1
	aS = t
	goto R
dD:
	if z == 0 {
		goto T
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto T
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	o9 = m.Env.PyList_Extend(m, r, cv)
	a = m.M
	if o9 != -1 {
		H = aS
		aR = ha
		T = t
		z = cv
		goto dn
	}
	goto dx
dB:
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hi + 1
dE:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[7])))
	cv = m.Env.PyObject_VectorcallMethod(m, o8, b+12, int32(-2147483646), U)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hj {
		goto aX
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hk
	if hk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aX:
	hl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aY:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	if cv != 0 {
		goto dD
	}
	dJ = hn
	goto dC
bP:
	pe = m.Env.PyObject_GetItem(m, l1, hA)
	a = m.M
	aT = pe
	goto bQ
bR:
	hB = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[15])))
	hC = Fn2022(m, aT, pg)
	a = m.M
	if !(hB <= hC) {
		d9 = 359
		ea = aT
		eb = hB
		goto N
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if hC == 0 {
		goto dF
	}
	ph = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[16])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(pi)+76))
	if hG == 0 {
		goto dG
	}
	pj = m.G12
	pk = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, l0, hF, pj)
	a = m.M
	hH = pk
dH:
	b5 = 0
	if b5 <= hH {
		goto dI
	}
	hI = 0
	d = 360
	e = hI
	f = b5
	g = hI
	goto a
dF:
	hT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pw = m.G10
	px = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[0])))
	if hT == pw {
		goto dJ
	}
	py = m.G38
	if hT != py {
		goto dK
	}
dJ:
	pz = Fn2014(m, l1, hU)
	a = m.M
	aW = pz
dL:
	if aW != 0 {
		goto dM
	}
	h2 = 0
dN:
	h3 = 0
	d = 363
	e = h2
	f = h3
	g = h3
	goto a
dG:
	pl = m.G12
	pm = m.Env.PyObject_SetAttr(m, l0, hF, pl)
	a = m.M
	hH = pm
	goto dH
dI:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hJ {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hJ + 1
dO:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pn = m.G10
	po = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	if hK == pn {
		goto dP
	}
	pp = m.G38
	if hK != pp {
		goto dQ
	}
dP:
	pq = Fn2014(m, l1, hL)
	a = m.M
	aU = pq
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	dL = 361
	if aU != 0 {
		goto dS
	}
	d = dL
	e = l0
	f = b5
	g = 0
	goto a
dQ:
	pr = m.Env.PyObject_GetItem(m, l1, hL)
	a = m.M
	aU = pr
	goto dR
dS:
	ps = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ps
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	pt = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[6])))
	if aV == 0 {
		d = dL
		e = l0
		f = b5
		g = 0
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hM {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hM + 1
dT:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[7])))
	hN = m.Env.PyObject_VectorcallMethod(m, pv, b+12, int32(-2147483646), aV)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a0:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	if hN == 0 {
		d = dL
		e = hQ
		f = b5
		g = 0
		goto a
	}
	l = b
	i = 0
	n = hN
	goto b
dK:
	pA = m.Env.PyObject_GetItem(m, l1, hU)
	a = m.M
	aW = pA
	goto dL
x:
	ij = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pP = m.G10
	pQ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[0])))
	if ij == pP {
		goto dU
	}
	pR = m.G38
	if ij != pR {
		goto dV
	}
dU:
	pS = Fn2014(m, l1, ik)
	a = m.M
	aX = pS
dW:
	if aX != 0 {
		goto dX
	}
	il = 0
	d = 367
	e = il
	f = il
	g = c
	goto a
dY:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b6 < 1073741824 {
		goto dZ
	}
	h4 = m.G5
	if u != h4 {
		goto U
	}
	c = h4
	goto x
dM:
	hV = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[17])))
	hW = Fn2022(m, aW, pC)
	a = m.M
	if !(hV <= hW) {
		d9 = 363
		ea = aW
		eb = hV
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hX {
		goto a2
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hY
	if hY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	if hW == 0 {
		c = 0
		goto x
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hZ {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hZ + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h0 = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pD
	h1 = 0
	pE = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[18])))
	u = m.Env.PyObject_VectorcallMethod(m, pE, b+12, int32(-2147483646), h1)
	a = m.M
	Fn1944(m, l1)
	a = m.M
	if u != 0 {
		goto dY
	}
	h2 = h1
	goto dN
U:
	pF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[19])))
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(pG)+76))
	if h8 == 0 {
		goto d1
	}
	pH = m.G12
	pI = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, l0, h7, pH)
	a = m.M
	h9 = pI
d2:
	ia = 0
	if ia <= h9 {
		goto d3
	}
	d = 364
	e = ia
	f = 0
	g = u
	goto a
dZ:
	*(*int32)(unsafe.Add(a, uint32(u))) = b6 + 1
	if b6 == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h5 = m.G5
	if u == h5 {
		c = h5
		goto x
	}
	goto U
a3:
	h6 = m.G5
	if u == h6 {
		c = h6
		goto x
	}
	goto U
d1:
	pJ = m.G12
	pK = m.Env.PyObject_SetAttr(m, l0, h7, pJ)
	a = m.M
	h9 = pK
	goto d2
d3:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ib {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ib + 1
d4:
	pL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	pM = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	if V != 0 {
		goto d5
	}
	ii = l0
d6:
	dM = 0
	dW = ii
	dX = u
	dY = 365
	dZ = dM
	d0 = dM
	d1 = dM
	goto O
d5:
	ic = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ic {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ic + 1
d7:
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[7])))
	id = m.Env.PyObject_VectorcallMethod(m, pO, b+12, int32(-2147483646), V)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ie {
		goto a4
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ig
	if ig != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a4:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ih
	if id != 0 {
		l = b
		i = u
		n = id
		goto b
	}
	ii = ih
	goto d6
dV:
	pT = m.Env.PyObject_GetItem(m, l1, ik)
	a = m.M
	aX = pT
	goto dW
dX:
	im = 0
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[20])))
	in = Fn2022(m, aX, pV)
	a = m.M
	if !(im <= in) {
		cc = 367
		cd = aX
		ce = im
		goto j
	}
	io = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < io {
		goto a5
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ip
	if ip != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a5:
	if in == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iq {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iq + 1
d9:
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pW = m.G10
	pX = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[1])))
	if ir == pW {
		goto ea
	}
	pY = m.G38
	if ir != pY {
		goto eb
	}
ea:
	pZ = Fn2014(m, l1, is)
	a = m.M
	J = pZ
ec:
	if J != 0 {
		goto ed
	}
	it = 0
	d = 368
	e = it
	f = it
	g = c
	goto a
a6:
	dW = kZ
	dX = c
	dY = k0
	dZ = 0
	d0 = k1
	d1 = k2
	goto O
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qd = m.G10
	qe = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[0])))
	if iN == qd {
		goto ee
	}
	qf = m.G38
	if iN != qf {
		goto ef
	}
ee:
	qg = Fn2014(m, l1, iO)
	a = m.M
	a0 = qg
eg:
	if a0 != 0 {
		goto eh
	}
	iP = 0
	d = 370
	e = iP
	f = iP
	g = c
	goto a
eb:
	p0 = m.Env.PyObject_GetItem(m, l1, is)
	a = m.M
	J = p0
	goto ec
ed:
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p1 = m.G10
	p2 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[21])))
	if iu == p1 {
		goto ei
	}
	p3 = m.G38
	if iu != p3 {
		goto ej
	}
ei:
	p4 = Fn2014(m, l1, iv)
	a = m.M
	K = p4
ek:
	iw = 368
	ix = 0
	if K != 0 {
		goto el
	}
	cw = 0
	er = cw
	es = cw
	et = J
	eu = c
	ev = cw
	ew = iw
	ex = ix
	ey = cw
	goto I
ej:
	p5 = m.Env.PyObject_GetItem(m, l1, iv)
	a = m.M
	K = p5
	goto ek
el:
	p6 = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[22])))
	p7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if iz == 0 {
		goto em
	}
	p8 = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, K, iy)
	a = m.M
	aY = p8
en:
	if aY != 0 {
		goto eo
	}
	bF = 0
	ae = bF
	af = bF
	ag = J
	ah = c
	ai = bF
	aj = iw
	ak = bF
	al = ix
	am = K
	an = bF
	ao = bF
	goto g
em:
	p9 = m.Env.PyObject_GetAttr(m, K, iy)
	a = m.M
	aY = p9
	goto en
eo:
	iA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iA {
		goto a7
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iB
	if iB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qa = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[6])))
	if aZ == 0 {
		iL = J
		iM = aY
		goto ep
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iC {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iC + 1
eq:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[7])))
	iD = m.Env.PyObject_VectorcallMethod(m, qc, b+12, int32(-2147483646), aZ)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iE {
		goto a8
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iF
	if iF != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	iG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iG {
		goto a9
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iH
	if iH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a9:
	iI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iI {
		goto ba
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iJ
	if iJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ba:
	if iD != 0 {
		goto er
	}
	iK = 0
	iL = iK
	iM = iK
ep:
	kZ = iL
	k0 = 368
	k1 = 0
	k2 = iM
	goto a6
er:
	l = b
	i = c
	n = iD
	goto b
ef:
	qh = m.Env.PyObject_GetItem(m, l1, iO)
	a = m.M
	a0 = qh
	goto eg
eh:
	iQ = 0
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[23])))
	iR = Fn2022(m, a0, qj)
	a = m.M
	if !(iQ <= iR) {
		cc = 370
		cd = a0
		ce = iQ
		goto j
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iS {
		goto bb
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iT
	if iT != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	if iR == 0 {
		goto es
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iU {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iU + 1
et:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qk = m.G10
	ql = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[1])))
	if iV == qk {
		goto eu
	}
	qm = m.G38
	if iV != qm {
		goto ev
	}
eu:
	qn = Fn2014(m, l1, iW)
	a = m.M
	L = qn
ew:
	iX = 0
	iY = 371
	if L != 0 {
		goto ex
	}
	bg = iY
	bh = l0
	bi = iX
	bj = 0
	bk = c
	goto e
es:
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qB = m.G10
	qC = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[0])))
	if jg == qB {
		goto ey
	}
	qD = m.G38
	if jg != qD {
		goto ez
	}
ey:
	qE = Fn2014(m, l1, jh)
	a = m.M
	a3 = qE
eA:
	if a3 != 0 {
		goto eB
	}
	ji = 0
	d = 373
	e = ji
	f = ji
	g = c
	goto a
ev:
	qo = m.Env.PyObject_GetItem(m, l1, iW)
	a = m.M
	L = qo
	goto ew
ex:
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qp = m.G10
	qq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[21])))
	if iZ == qp {
		goto eC
	}
	qr = m.G38
	if iZ != qr {
		goto eD
	}
eC:
	qs = Fn2014(m, l1, i0)
	a = m.M
	N = qs
eE:
	if N != 0 {
		goto eF
	}
	bg = iY
	bh = l0
	bi = iX
	bj = L
	bk = c
	goto e
eD:
	qt = m.Env.PyObject_GetItem(m, l1, i0)
	a = m.M
	N = qt
	goto eE
eF:
	qu = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[22])))
	qv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if i2 == 0 {
		goto eG
	}
	qw = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, N, i1)
	a = m.M
	a1 = qw
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	if a1 != 0 {
		goto eI
	}
	bG = 0
	ae = bG
	af = bG
	ag = N
	ah = c
	ai = bG
	aj = 371
	ak = bG
	al = bG
	am = l0
	an = bG
	ao = L
	goto g
eG:
	qx = m.Env.PyObject_GetAttr(m, N, i1)
	a = m.M
	a1 = qx
	goto eH
eI:
	i3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i3 {
		goto bc
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i4
	if i4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qy = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[6])))
	if a2 != 0 {
		goto eJ
	}
	je = l0
	jf = L
eK:
	bg = 371
	bh = je
	bi = 0
	bj = jf
	bk = c
	goto e
eL:
	l = b
	i = c
	n = i6
	goto b
eJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = i5 + 1
eM:
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[7])))
	i6 = m.Env.PyObject_VectorcallMethod(m, qA, b+12, int32(-2147483646), a2)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i7 {
		goto bd
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i8
	if i8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	i9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jc {
		goto bf
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jd
	if jd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	if i6 != 0 {
		goto eL
	}
	je = jb
	jf = 0
	goto eK
ez:
	qF = m.Env.PyObject_GetItem(m, l1, jh)
	a = m.M
	a3 = qF
	goto eA
eB:
	jj = 0
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[24])))
	jk = Fn2022(m, a3, qH)
	a = m.M
	if !(jj <= jk) {
		cc = 373
		cd = a3
		ce = jj
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jl {
		goto bg
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jm
	if jm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bg:
	if jk == 0 {
		goto eN
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jn {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jn + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qI = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if W != 0 {
		goto eP
	}
	jt = l0
eQ:
	kW = jt
	kX = 374
	kY = 0
eR:
	kZ = kW
	k0 = kX
	k1 = kY
	k2 = 0
	goto a6
eN:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qL = m.G10
	qM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[0])))
	if ju == qL {
		goto eS
	}
	qN = m.G38
	if ju != qN {
		goto eT
	}
eS:
	qO = Fn2014(m, l1, jv)
	a = m.M
	a4 = qO
eU:
	if a4 != 0 {
		goto eV
	}
	jw = 0
	d = 376
	e = jw
	f = jw
	g = c
	goto a
eW:
	l = b
	i = c
	n = jp
	goto b
eP:
	jo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jo {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jo + 1
eX:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[25])))
	jp = m.Env.PyObject_VectorcallMethod(m, qK, b+12, int32(-2147483646), W)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jq {
		goto bh
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jr
	if jr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = js
	if jp != 0 {
		goto eW
	}
	jt = js
	goto eQ
eT:
	qP = m.Env.PyObject_GetItem(m, l1, jv)
	a = m.M
	a4 = qP
	goto eU
eV:
	jx = 0
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[26])))
	jy = Fn2022(m, a4, qR)
	a = m.M
	if !(jx <= jy) {
		cc = 376
		cd = a4
		ce = jx
		goto j
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jz {
		goto bi
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jA
	if jA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bi:
	if jy == 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	jB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jB {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	qS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[6])))
	if a5 == 0 {
		goto e0
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jC {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = jC + 1
e1:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[27])))
	jD = m.Env.PyObject_VectorcallMethod(m, qU, b+12, int32(-2147483646), a5)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jE {
		goto bj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jF
	if jF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bj:
	if jD != 0 {
		goto e2
	}
e0:
	jG = 0
	d = 377
	e = jG
	f = jG
	g = c
	goto a
eY:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qV = m.G10
	qW = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[0])))
	if jH == qV {
		goto e3
	}
	qX = m.G38
	if jH != qX {
		goto e4
	}
e3:
	qY = Fn2014(m, l1, jI)
	a = m.M
	a6 = qY
e5:
	if a6 != 0 {
		goto e6
	}
	jJ = 0
	d = 379
	e = jJ
	f = jJ
	g = c
	goto a
e2:
	l = b
	i = c
	n = jD
	goto b
e4:
	qZ = m.Env.PyObject_GetItem(m, l1, jI)
	a = m.M
	a6 = qZ
	goto e5
e6:
	jK = 0
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[28])))
	jL = Fn2022(m, a6, q1)
	a = m.M
	if !(jK <= jL) {
		cc = 379
		cd = a6
		ce = jK
		goto j
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jM {
		goto bk
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jN
	if jN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bk:
	if jL == 0 {
		goto e7
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jO {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jO + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	q2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	if X != 0 {
		goto e9
	}
	jU = l0
fa:
	kW = jU
	kX = 380
	kY = 0
	goto eR
e7:
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q5 = m.G10
	q6 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[0])))
	if jV == q5 {
		goto fb
	}
	q7 = m.G38
	if jV != q7 {
		goto fc
	}
fb:
	q8 = Fn2014(m, l1, jW)
	a = m.M
	a7 = q8
fd:
	if a7 != 0 {
		goto fe
	}
	w = 382
	x = 0
	y = c
	goto c
ff:
	l = b
	i = c
	n = jQ
	goto b
e9:
	jP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jP {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jP + 1
fg:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[29])))
	jQ = m.Env.PyObject_VectorcallMethod(m, q4, b+12, int32(-2147483646), X)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jR {
		goto bl
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jS
	if jS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bl:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jT
	if jQ != 0 {
		goto ff
	}
	jU = jT
	goto fa
fc:
	q9 = m.Env.PyObject_GetItem(m, l1, jW)
	a = m.M
	a7 = q9
	goto fd
fe:
	jX = 0
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[30])))
	jY = Fn2022(m, a7, rb)
	a = m.M
	if jX <= jY {
		goto fh
	}
	cz = 382
	cA = a7
	cB = jX
V:
	ej = c
	ek = cz
	el = cA
	em = 0
	en = cB
	goto K
fh:
	jZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jZ {
		goto bm
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = j0
	if j0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bm:
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rc = m.G38
	rd = m.G10
	j2 = base.B2i32(j1 == rd) | base.B2i32(j1 == rc)
	if jY == 0 {
		goto fi
	}
	re = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[31])))
	if j2 == 0 {
		goto fj
	}
	rf = Fn2014(m, l1, j3)
	a = m.M
	v = rf
fk:
	j4 = 0
	if v != 0 {
		goto fl
	}
	w = 383
	x = j4
	y = c
	goto c
y:
	bg = kb
	bh = 0
	bi = v
	bj = cy
	bk = c
	goto e
bn:
	dV = 0
	er = dV
	es = dV
	et = l0
	eu = c
	ev = dV
	ew = 386
	ex = kp
	ey = v
	goto I
fi:
	rw = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[0])))
	if j2 == 0 {
		goto fm
	}
	rx = Fn2014(m, l1, kB)
	a = m.M
	aa = rx
fn:
	dS = 0
	kC = 388
	if aa == dS {
		w = kC
		x = dS
		y = c
		goto c
	}
	rz = m.G1
	ca = m.Env.PyObject_Repr(m, aa)
	a = m.M
	if ca != 0 {
		goto fo
	}
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kD
	cz = 388
	cA = aa
	cB = kD
	goto V
fj:
	rg = m.Env.PyObject_GetItem(m, l1, j3)
	a = m.M
	v = rg
	goto fk
fl:
	rh = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[2])))
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if j6 == 0 {
		goto fp
	}
	rj = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, l0, j5)
	a = m.M
	a8 = rj
fq:
	if a8 != 0 {
		goto fr
	}
	bg = 384
	bh = 0
	bi = v
	bj = j4
	bk = c
	goto e
fp:
	rk = m.Env.PyObject_GetAttr(m, l0, j5)
	a = m.M
	a8 = rk
	goto fq
fr:
	j7 = 0
	j8 = m.Env.PySequence_Contains(m, a8, v)
	a = m.M
	if !(j7 <= j8) {
		l7 = c
		l8 = 384
		l9 = a8
		ma = 0
		mb = v
		mc = j7
		goto ac
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j9 {
		goto bo
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ka
	if ka != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bo:
	if j8 != 0 {
		goto fs
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dN
	kb = 385
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[32])))
	Y = Fn1953(m, rm)
	a = m.M
	if Y == dN {
		cy = dN
		goto y
	}
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G22
	if rn == ro {
		goto ft
	}
	kg = b + 16
	dQ = 0
	b7 = Y
	kh = -2147483647
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dQ
	b8 = Fn1963(m, b7, kg, kh)
	a = m.M
	Fn1944(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ki {
		goto bp
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kj
	if kj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bp:
	b9 = 0
	if b8 == b9 {
		cy = b9
		goto y
	}
	Fn2011(m, b8)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kk {
		cy = b9
		goto y
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kl
	if kl != 0 {
		cy = b9
		goto y
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bg = kb
	bh = 0
	bi = v
	bj = b9
	bk = c
	goto e
fs:
	km = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < km {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = km + 1
fv:
	rp = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[2])))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if ko == 0 {
		goto fw
	}
	rr = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, l0, kn)
	a = m.M
	a9 = rr
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	kp = 0
	if a9 == kp {
		goto bn
	}
	bH = Fn2023(m, a9, v)
	a = m.M
	if bH == 0 {
		goto bn
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	rt = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Z != 0 {
		goto fy
	}
	ky = l0
	kz = bH
fz:
	kA = 0
	d2 = ky
	d3 = c
	d4 = 386
	d5 = kA
	d6 = kA
	d7 = v
	d8 = kz
	goto ak
ft:
	dO = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kc {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kc + 1
fA:
	kd = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kd {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kd + 1
fB:
	ke = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ke {
		goto br
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kf
	if kf != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	kg = b + 12
	dQ = dP
	b7 = dO
	kh = 2
	goto fu
fw:
	rs = m.Env.PyObject_GetAttr(m, l0, kn)
	a = m.M
	a9 = rs
	goto fx
fC:
	c9 = b
	da = c
	db = kt
	dc = v
	goto bJ
fy:
	ks = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ks {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ks + 1
fD:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[7])))
	kt = m.Env.PyObject_VectorcallMethod(m, rv, b+12, int32(-2147483646), Z)
	a = m.M
	Fn1944(m, l0)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ku {
		goto bs
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kv
	if kv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bs:
	kw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bt:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dR
	if kt != 0 {
		goto fC
	}
	ky = dR
	kz = dR
	goto fz
fm:
	ry = m.Env.PyObject_GetItem(m, l1, kB)
	a = m.M
	aa = ry
	goto fn
fo:
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[33])))
	rB = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	rC = m.G25
	if rB != rC {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	ba = ca
fF:
	kE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kE {
		goto bu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kF
	if kF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bu:
	kG = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rD
	rE = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rE
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	rF = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	kI = Fn2039(m, b+12, 3, rF+65, kH<<25>>31+int32(uint32(kH)>>2)&7)
	a = m.M
	if kI == 0 {
		w = kC
		x = dS
		y = c
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kJ {
		goto bv
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kK
	if kK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G10
	rH = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[0])))
	if kL == rG {
		goto fG
	}
	rI = m.G38
	if kL != rI {
		goto fH
	}
fG:
	rJ = Fn2014(m, l1, kM)
	a = m.M
	bb = rJ
fI:
	if bb != 0 {
		goto fJ
	}
	w = 389
	x = 0
	y = c
	goto c
fE:
	dT = Fn2002(m, ca, rA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if dT != 0 {
		ba = dT
		goto fF
	}
	cz = 388
	cA = aa
	cB = 0
	goto V
fH:
	rK = m.Env.PyObject_GetItem(m, l1, kM)
	a = m.M
	bb = rK
	goto fI
fJ:
	kN = 0
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[36])))
	kO = Fn2022(m, bb, rM)
	a = m.M
	if !(kN <= kO) {
		cz = 389
		cA = bb
		cB = kN
		goto V
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kP {
		goto bw
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kQ
	if kQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bw:
	if kO == 0 {
		goto z
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[37])))
	kR = Fn2040(m, b+28, rO)
	a = m.M
	if kR != 0 {
		goto fK
	}
	w = 390
	x = 0
	y = c
	goto c
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	rP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rP
	rQ = m.G13
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	cb = Fn1963(m, rR, b+8, -2147483647)
	a = m.M
	Fn1944(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	cx = 394
	if cb == ab {
		w = cx
		x = ab
		y = c
		goto c
	}
	Fn2011(m, cb)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kU {
		w = cx
		x = ab
		y = c
		goto c
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kV
	if kV != 0 {
		w = cx
		x = ab
		y = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	w = cx
	x = ab
	y = c
	goto c
fK:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kS {
		goto z
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = kT
	if kT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto z
bK:
	la = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < la {
		goto bx
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lb
	if lb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bx:
	Fn1944(m, P)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		ld = ed
		goto fL
	}
	lc = ed + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = lc
	ld = lc
fL:
	rY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= rY {
		goto fM
	}
	le = 0
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lt = rZ
	ef = le
	eg = le
	eh = ld
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lt
	if 1073741823 < eh {
		goto by
	}
	lu = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lu
	if lu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
by:
	lv = *(*int32)(unsafe.Add(a, uint32(C)))
	if lv <= 1073741823 {
		goto fO
	}
	lw = 0
	c1 = lw
	c2 = b
	c3 = eg
	c4 = 0
	c5 = C
	c6 = h
	c7 = ef
	c8 = lw
	goto bI
fP:
	ac = cC
	bf = Q
	ad = bc
	goto f
bL:
	rX = m.Env.PyList_Append(m, h, Q)
	a = m.M
	if rX == 0 {
		P = Q
		goto L
	}
	goto fP
fM:
	cD = 0
	lf = cD
	cf = cD
	ee = cD
	bI = cD
fQ:
	r0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(r0+ee)))
	lg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lg {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg + 1
fR:
	if cf == 0 {
		goto W
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lh {
		goto W
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = li
	if li != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
W:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lj {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lj + 1
fS:
	r1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	r2 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[6])))
	if be == 0 {
		lp = l0
		goto fT
	}
	lk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lk {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lk + 1
fU:
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[7])))
	cg = m.Env.PyObject_VectorcallMethod(m, r4, b+12, int32(-2147483646), be)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto bz
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bz:
	ln = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ln {
		goto bA
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lo
	if lo != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bA:
	if cg != 0 {
		goto fV
	}
	lp = 0
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lp
	cE = 0
	bJ = cE
	bK = bd
	bL = h
	ck = 347
	bM = bI
	bv = C
	az = h
	bN = cE
	aA = cE
	bO = cE
	goto k
fW:
	r7 = *(*int32)(unsafe.Add(a, uint32(h)))
	lt = 0
	ef = cg
	eg = bd
	eh = r7
	goto fN
fX:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	bJ = ch
	bK = bd
	bL = h
	ck = 348
	bM = cg
	bv = C
	az = h
	bN = ch
	aA = ch
	bO = ch
	goto k
fV:
	if bI == 0 {
		goto X
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lq {
		goto X
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lr
	if lr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
X:
	r5 = m.Env.PyList_Extend(m, C, cg)
	a = m.M
	if r5 == -1 {
		goto fX
	}
	ls = lf + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r6 <= ls {
		goto fW
	}
	lf = ls
	cf = bd
	ee = ee + 4
	bI = cg
	goto fQ
fO:
	lx = lv + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = lx
	ly = lx
	lz = ef
	lA = eg
	ei = C
	lB = h
	lC = 0
	goto ag
bG:
	r8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ez = r8
	mr = bM
	ms = bK
	mt = 0
	eA = bv
	mu = bL
	mv = bN
	mw = bO
	mx = bJ
	goto Z
}
func Fn4403(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, b, bK, aC, bL, eh, bM, bN, aa, ei, ej, bO, bP, bQ, bR, bS int32
	var bT, c, aD, bU, ek, bV, K, bW, el, em, en, eo, ep, eq, er, bX int32
	var bY, bZ, aE, b0, b1, es, b2, bb, b3, et, eu, ev, b4, ew, b5, b6 int32
	var ex, d, bc, b7, ey, ez, b8, b9, eA, bd, eB, ab, ca, cb, eC, eD int32
	var eE, cc, r, eF, cd, eG, ce, eH, eI, s, be, cf, cg, eJ, eK, bf int32
	var bg, ch, ci, cj, ck, L, cl, ac, cm, o, cn, co, cp, cq, aF, eL int32
	var eM, eN, eO, cr, cs, ct, cu, cv, cw, t, bh, cx, cy, eP, eQ, eR int32
	var ad, eS, eT, eU, eV, v, ae, cz, cA, cB, eW, bi, eX, af, cC, cD int32
	var eY, eZ, e0, cE, z, cF, cG, cH, cI, N, k, cJ, e1, e2, A, e3 int32
	var cK, e4, e5, e6, e7, e8, e9, f, bj, cL, cM, cN, B, fa, fb, fc int32
	var fd, fe, ff, fg, cO, bk, cP, cQ, fh, cR, fi, bl, fj, fk, bm, fl int32
	var fm, bn, cS, cT, fn, ag, C, bo, cU, cV, bp, u, cW, cX, fo, cY int32
	var fp, cZ, fq, fr, w, fs, bq, ft, br, c0, c1, aG, c2, aH, aI, aJ int32
	var aK, bs, bt, bu, bv, bw, c3, fu, bx, fv, ah, c4, c5, fw, fx, fy int32
	var c6, p, c7, c8, c9, da, fz, fA, fB, fC, O, by, db, dc, dd, de int32
	var df, fD, fE, l, dg, dh, di, ai, fF, fG, n, fH, x, dj, fI, fJ int32
	var fK, bz, fL, dk, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, aj, dl, y, fZ, f0, f1, q, dm, bA, f2, f3, f4, f5, f6, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, f7, ak, dA, bB int32
	var dB, dC, dD, f8, f9, al, am, dE, dF, bC, bD, dG, dH, D, an, aL int32
	var aM, ao, dI, dJ, dK, dL, bE, dM, dN, bF, bG, bH, dO, aN, aO, aP int32
	var aQ, aR, dP, dQ, ap, aq, ar, as, at, dR, dS, dT, dU, aS, dV, dW int32
	var dX, aT, aU, aV, aW, aX, P, Q, R, S, T, dY, dZ, au, av, aw int32
	var ax, ay, az, aA, aY, aZ, a0, a1, a2, a3, a4, d0, d1, E, F, G int32
	var H, I, J, d2, d3, U, V, W, e, g, h, i, j, a5, d4, d5 int32
	var d6, a6, a7, a8, a9, ba, bI, bJ, aB, X, Y, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee int32
	var ef int64
	_, _, _, _, _ = ei, en, ev, e6, fK
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bK = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[39])))
	if bL < 1 {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if eh != 16 {
		goto w
	}
	bM = m.G1
	bN = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39]))) = bN
	aa = *(*int32)(unsafe.Add(a, uint32(bM+824964+bN<<2)+1504))
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(aa))) = ef
	ei = m.Env.PyObject_Init(m, aa, aC)
	a = m.M
	m.Env.PyObject_GC_Track(m, aa)
	a = m.M
	c = aa
af:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		bV = aD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = ek
ag:
	K = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if K != 0 {
		goto ah
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 38864
	el = m.G14
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, bW+50000, b)
	a = m.M
ai:
	U = c
	V = 466
	W = 0
b:
	e = b
	g = U
	h = 0
	i = V
	j = W
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if a5 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto f
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d5
	if d5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
f:
	d6 = m.G1
	Fn4242(m, d6+6319, i, d6+919)
	a = m.M
	a6 = 0
	a7 = e
	a8 = g
	a9 = h
	ba = j
g:
	bI = a6
	bJ = a7
	aB = a8
	X = 0
	Y = a9
	Z = ba
x:
	if Z == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto h
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	if X == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if Y == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	m.G0 = bJ + 96
	return bI
w:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+152))
	bO = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, aC, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto af
	}
	bP = 465
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		U = bR
		V = bP
		W = bQ
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	U = bT
	V = bP
	W = bQ
	goto b
ah:
	eo = m.G12
	if K == eo {
		goto z
	}
	ep = m.G11
	if K == ep {
		goto z
	}
	eq = m.G5
	if K != eq {
		goto aj
	}
z:
	er = m.G12
	bZ = base.B2i32(K == er)
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ == 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b2 = aE
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = es
am:
	b6 = b2 + 16
an:
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b6)))
	bc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[40])))
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b7 {
		b8 = bc
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b7 + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[40])))
	b8 = ez
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	b9 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[41])))
	bd = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[42])))
	eB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bd, eB)
	a = m.M
	if ab == 0 {
		goto ap
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		r = ab
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca + 1
	r = ab
A:
	eF = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[43])))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if ce == 0 {
		goto aq
	}
	eH = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, r, cd)
	a = m.M
	s = eH
ar:
	if s != 0 {
		goto as
	}
	be = 0
	P = r
	Q = be
	R = be
	S = 468
	T = be
k:
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	au = b
	av = c
	aw = Q
	ax = R
	ay = S
	az = d
	aA = T
l:
	if aA == 0 {
		E = au
		F = av
		G = aw
		H = ax
		I = ay
		J = az
		goto m
	}
	aY = au
	aZ = av
	a0 = aw
	a1 = ax
	a2 = ay
	a3 = az
	a4 = aA
at:
	d0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d1
	if d1 != 0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	E = aY
	F = aZ
	G = a0
	H = a1
	I = a2
	J = a3
m:
	if G == 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = E
	g = F
	h = H
	i = I
	j = J
	goto a
aj:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto ak
	}
	U = c
	V = 466
	W = bX
	goto b
al:
	bb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bb == 0 {
		b3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 49322
		et = m.G14
		eu = *(*int32)(unsafe.Add(a, uint32(et)))
		ev = m.Env.PyErr_Format(m, eu, b3+50000, b+16)
		a = m.M
		goto ai
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		b5 = aE
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 + 1
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = ew
au:
	b6 = b5 + 12
	goto an
B:
	U = c
	V = 468
	W = d
	goto b
ap:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto av
	}
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cb, eD)
	a = m.M
	if eE == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	cc = Fn4249(m, bd)
	a = m.M
	if cc == 0 {
		goto B
	}
	r = cc
	goto A
aq:
	eI = m.Env.PyObject_GetAttr(m, r, cd)
	a = m.M
	s = eI
	goto ar
as:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eK = m.G22
	if eJ == eK {
		goto aw
	}
	L = 0
	cl = b + 68
	ac = s
	cm = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	o = Fn4239(m, ac, cl, cm)
	a = m.M
	if L == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	aF = 0
	if o != 0 {
		goto ay
	}
	e = b
	g = c
	h = aF
	i = 468
	j = d
	goto a
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ch {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ch + 1
az:
	ci = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ci {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci + 1
aA:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	L = bg
	cl = b + 64
	ac = bf
	cm = 2
	goto ax
ay:
	eL = m.G12
	if o == eL {
		goto F
	}
	eM = m.G11
	if o == eM {
		goto F
	}
	eN = m.G5
	if o != eN {
		goto aB
	}
F:
	eO = m.G12
	cu = base.B2i32(o == eO)
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if cu == 0 {
		goto aD
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aE
	}
	e = b
	g = c
	h = aF
	i = 470
	j = d
	goto a
o:
	if aT == 0 {
		au = b
		av = c
		aw = aU
		ax = aV
		ay = aW
		az = d
		aA = aX
		goto l
	}
	P = aT
	Q = aU
	R = aV
	S = aW
	T = aX
	goto k
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	aT = dR
	aU = dS
	aV = dV
	aW = dT
	aX = dU
	goto o
c:
	at = 0
	if as == at {
		aT = ap
		aU = at
		aV = at
		aW = aq
		aX = ar
		goto o
	}
	dR = ap
	dS = at
	dT = aq
	dU = ar
	aS = as
	dV = at
	goto H
J:
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = aN
	aq = aP
	ar = aQ
	as = aR
	goto c
p:
	dO = 0
	aN = dO
	aO = bF
	aP = bG
	aQ = bH
	aR = dO
	goto J
K:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	Fn4225(m, B)
	a = m.M
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[44])))
	l = m.Env.PyUnicode_Join(m, fE, k)
	a = m.M
	if l != 0 {
		goto aF
	}
	dg = 0
	aT = dd
	aU = dg
	aV = dg
	aW = 479
	aX = k
	goto o
M:
	dd = 0
	goto K
aG:
	c3 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[41])))
	bx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[45])))
	fv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bx, fv)
	a = m.M
	if ah == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		p = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4 + 1
	p = ah
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto O
	}
	fz = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	O = fz
P:
	if O != 0 {
		goto aI
	}
	bF = p
	bG = 485
	bH = 0
	goto p
Q:
	if bt == 0 {
		ap = bs
		aq = bu
		ar = bv
		as = bw
		goto c
	}
	aN = bs
	aO = bt
	aP = bu
	aQ = bv
	aR = bw
	goto J
aB:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cr <= cs {
		cu = cs
		goto aC
	}
	ct = 0
	bs = cr
	bt = o
	bu = 468
	bv = ct
	bw = ct
	goto Q
aD:
	cB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[45])))
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eW, bi, eX)
	a = m.M
	if af == 0 {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		z = af
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cC + 1
	z = af
R:
	cF = 0
	cG = m.Env.PySequence_Contains(m, z, d)
	a = m.M
	if cF <= cG {
		goto aK
	}
	aY = b
	aZ = c
	a0 = cF
	a1 = 0
	a2 = 477
	a3 = d
	a4 = z
	goto at
aE:
	bh = 0
	cx = 470
	cy = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[46])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	eR = m.Env.PyDict_SetItem(m, t, eP, eQ)
	a = m.M
	if eR < bh {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	ad = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[48])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[49])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[41])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[50])))
	v = Fn4237(m, ad+704392, eS, c, eT, eU, eV)
	a = m.M
	if v == 0 {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	if ae == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(cA <= 1073741823) {
		bI = v
		bJ = b
		aB = c
		X = v
		Y = cz
		Z = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
	bI = v
	bJ = b
	aB = c
	X = v
	Y = cz
	Z = d
	goto x
aJ:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto S
	}
	eY = m.G17
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cD, eZ)
	a = m.M
	if e0 != 0 {
		goto aL
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
S:
	cE = Fn4249(m, bi)
	a = m.M
	if cE != 0 {
		z = cE
		goto R
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if cG != 0 {
		goto aG
	}
	N = 0
	k = m.Env.PyList_New(m, N)
	a = m.M
	if k == N {
		aH = N
		aI = N
		aJ = N
		aK = N
		goto r
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[45])))
	A = Fn4238(m, e2)
	a = m.M
	if A != 0 {
		goto aM
	}
	bj = 0
U:
	cL = 0
	aH = cJ
	aI = cL
	aJ = cL
	aK = bj
r:
	Fn4225(m, aJ)
	a = m.M
	bs = aH
	bt = aI
	bu = 479
	bv = k
	bw = aK
	goto Q
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	B = 0
aO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fa == 0 {
		goto aP
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fc = m.Env.PyDict_Size(m, f)
	a = m.M
	if fb == fc {
		goto aQ
	}
	fd = m.G1
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+38454)
	a = m.M
	ag = -1
	C = 0
d:
	switch ag + 1 {
	case 0:
		aH = C
		aI = f
		aJ = B
		aK = 0
		goto r
	case 1:
		dd = C
		goto K
	default:
		u = C
	}
e:
	if B == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	fo = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[51])))
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cZ == 0 {
		goto aR
	}
	fq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, u, cY)
	a = m.M
	w = fq
aS:
	if w != 0 {
		goto aT
	}
	c2 = 0
aU:
	aH = c2
	aI = f
	aJ = u
	aK = 0
	goto r
aM:
	e3 = m.G5
	if A == e3 {
		cK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK + 9250
		e4 = m.G4
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, cK+104551, b+32)
		a = m.M
		e7 = m.G5
		bj = e7
		goto U
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[52])))
	f = Fn4406(m, A, e9, b+88, b+84)
	a = m.M
	if f != 0 {
		goto aN
	}
	bj = A
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cV + 1
	u = bp
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= cU {
		u = bo
		goto e
	}
	cV = cU
	bp = bo
	goto W
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G32
	if cR != fi {
		goto aW
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bl < fj {
		goto aV
	}
	goto M
aQ:
	fg = m.Env.PyDict_Next(m, f, b+92, b+64, b+52)
	a = m.M
	if fg == 0 {
		cO = 0
		ag = cO
		C = cO
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		ag = 1
		C = bk
		goto d
	}
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + cQ
	fh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = cQ
	C = fh
	goto d
aW:
	fk = m.G37
	if cR != fk {
		goto aX
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fl <= bm {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm + 1
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fm+bm<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cS {
		u = bn
		goto e
	}
	cV = cS
	bp = bn
	goto W
aX:
	cT = m.Env.PyIter_Next(m, f)
	a = m.M
	if cT != 0 {
		u = cT
		goto e
	}
	fn = Fn4350(m)
	a = m.M
	ag = fn
	C = 0
	goto d
aR:
	fr = m.Env.PyObject_GetAttr(m, u, cY)
	a = m.M
	w = fr
	goto aS
aT:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fs <= bq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq + 1
	ft = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(ft+bq<<2))) = w
	aG = 0
t:
	if aG == 0 {
		B = u
		goto aO
	}
	c2 = w
	goto aU
aY:
	br = m.Env.PyList_Append(m, k, w)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		aG = br
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		aG = br
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aG = br
	goto t
X:
	U = c
	V = 485
	W = d
	goto b
aH:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aZ
	}
	fw = m.G17
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c5, fx)
	a = m.M
	if fy == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c6 = Fn4249(m, bx)
	a = m.M
	if c6 == 0 {
		goto X
	}
	p = c6
	goto N
O:
	if c8 == 0 {
		goto a0
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if fA != 0 {
		fB = Fn4404(m, p, d)
		a = m.M
		O = fB
		goto P
	}
a0:
	fC = Fn4405(m, p, d)
	a = m.M
	O = fC
	goto P
aI:
	by = 0
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	a6 = O
	a7 = b
	a8 = c
	a9 = by
	ba = d
	goto g
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	ai = 480
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[53])))
	n = Fn4238(m, fG)
	a = m.M
	if n == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	if x != 0 {
		goto a1
	}
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj + 49322
	fI = m.G14
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, dj+50000, b+48)
	a = m.M
a2:
	dl = 0
	P = n
	Q = dl
	R = l
	S = 481
	T = dl
	goto k
Z:
	fZ = m.G5
	if l != fZ {
		q = l
		goto a3
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[54])))
	q = f1
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dm + 1
a4:
	bA = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dn = f5 + f6 + 124
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dp = 25
	dq = 31
	dr = 2
	ds = 7
	dt = *(*int32)(unsafe.Add(a, uint32(y)+16))
	du = do<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(do)>>(uint(dr)%32))&ds | (dt<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(dt)>>(uint(dr)%32))&ds)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn4349(m, b+64, 5, dn, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	if dv != 0 {
		goto a5
	}
	dR = n
	dS = q
	dT = 481
	dU = 0
	aS = y
	dV = l
	goto H
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fL = m.G25
	if bz != fL {
		goto a6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		y = x
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dk + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	aj = fN
u:
	if aj != 0 {
		y = aj
		goto Z
	}
	goto a2
a6:
	fO = m.G24
	if bz == fO {
		fP = m.G24
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fR
		goto u
	}
	fS = m.G23
	if bz == fS {
		fT = m.G23
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fV
		goto u
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[58])))
	fY = m.Env.PyObject_Format(m, x, fX)
	a = m.M
	aj = fY
	goto u
a5:
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn4407(m, b+60, f7)
	a = m.M
	if ak == 0 {
		dA = 0
		P = n
		Q = dA
		R = l
		S = 483
		T = dA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto ac
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	if dC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f9 = m.G22
	if f8 == f9 {
		goto a7
	}
	D = n
	an = dD
	aL = b + 56
	aM = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	ao = Fn4239(m, D, aL, aM)
	a = m.M
	Fn4225(m, an)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto ad
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ae
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	if ao == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	bE = 0
	Fn4275(m, ao, bE, bE, bE)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	e = b
	g = c
	h = l
	i = ai
	j = d
	goto a
a7:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dE + 1
a8:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dF + 1
a9:
	bC = 2
	bD = b + 52
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = al
	an = am
	aL = bD
	aM = bC
	goto v
}
func Fn4845(m *base.Module, l0 int32) int32 {
	a := m.M
	var pr, b, gx, bI, ps, pt, e, gy, gz, es, a2, ae, pu, et, aL, pv int32
	var gA, eu, gB, ev, gC, pw, di, E, F, gD, px, ew, py, bJ, gE, gF int32
	var pz, pA, pB, gG, P, gH, gI, gJ, gK, pC, pD, pE, pF, i, ex, gL int32
	var gM, gN, pG, pH, gO, gP, dj, gQ, pI, ey, dk, gR, pJ, gS, ez, gT int32
	var gU, bK, pK, pL, pM, pN, gV, gW, pO, pP, pQ, dl, gX, dm, gY, eA int32
	var gZ, g0, g1, eB, g2, bL, bM, bN, g3, g4, G, g5, g6, pR, g7, pS int32
	var dn, aM, pT, a3, pU, bO, pV, pW, g8, g9, ha, hb, hc, hd, aN, aO int32
	var aP, he, pX, eC, pY, bP, hf, hg, pZ, p0, p1, hh, Y, p2, p3, eD int32
	var eE, hi, hj, hk, hl, hm, hn, a4, bQ, p4, ho, hp, hq, hr, hs, ht int32
	var do, hu, hv, hw, hx, hy, hz, hA, eF, eG, eH, dp, hB, hC, p5, p6 int32
	var p7, p8, p9, bR, bS, eI, eJ, eK, hD, hE, bT, bU, bV, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, eL, qa, eM, hO, aQ, af, qb, hP, qc, qd int32
	var qe, qf, qg, eN, hQ, eO, hR, qh, hS, eP, hT, qi, qj, eQ, eR, hU int32
	var hV, dq, hW, hX, hY, dr, hZ, h0, h1, h2, h3, h4, h5, qk, eS, ql int32
	var bW, h6, h7, qm, qn, qo, h8, Z, qp, h9, qq, ia, qr, qs, Q, ds int32
	var ib, ic, id, qt, eT, qu, bX, ie, ig, qv, qw, qx, ih, a5, qy, qz int32
	var eU, eV, ii, ij, ik, il, a6, im, bY, in, c, io, ip, iq, ir, is int32
	var it, eW, qA, qB, qC, qD, iu, iv, iw, ix, eX, qE, qF, J, iy, iz int32
	var qG, qH, qI, iA, iB, iC, qJ, eY, dt, iD, g, iE, du, iF, qK, qL int32
	var qM, dv, iG, dw, qN, j, iH, qO, iI, iJ, a7, qP, qQ, iK, iL, iM int32
	var iN, iO, qR, eZ, qS, bZ, iP, iQ, qT, qU, qV, iR, aa, qW, iS, qX int32
	var iT, qY, qZ, R, iU, iV, iW, q0, e0, q1, b0, iX, iY, q2, q3, q4 int32
	var iZ, a8, q5, q6, e1, e2, i0, i1, i2, i3, b1, i4, a9, i5, f, i6 int32
	var i7, i8, i9, ja, jb, e3, jc, jd, q7, q8, q9, ra, je, jf, jg, jh int32
	var e4, rb, rc, K, rd, re, rf, ji, jj, jk, e5, rg, e6, dx, jl, n int32
	var jm, dy, jn, rh, ri, rj, e7, rk, q, k, e8, jo, rl, rm, jp, jq int32
	var dz, jr, rn, e9, dA, js, ro, jt, fa, ju, jv, b2, rp, rq, rr, rs int32
	var fb, jw, jx, jy, rt, ru, rv, dB, jz, dC, jA, fc, jB, jC, fd, jD int32
	var jE, b3, b4, b5, jF, jG, H, jH, jI, rw, jJ, rx, dD, aR, ry, ba int32
	var rz, b6, jK, rA, rB, jL, jM, jN, jO, jP, jQ, ab, ac, ad, fe, rC int32
	var rD, rE, rF, jR, jS, rG, rH, ag, rI, jT, rJ, jU, rK, rL, S, jV int32
	var jW, rM, rN, b7, ff, rO, rP, fg, fh, jX, jY, jZ, j0, fi, j1, b8 int32
	var j2, o, j3, j4, j5, j6, dE, rQ, rR, rS, rT, j7, j8, b9, j9, aS int32
	var ka, rU, rV, ah, rW, kb, rX, kc, rY, rZ, T, kd, ke, r0, r1, ca int32
	var cb, r2, r3, fj, fk, kf, kg, kh, ki, cc, kj, fl, kk, ai, kl, km int32
	var kn, ko, cd, fm, d, kp, kq, r4, r5, r6, r7, kr, ks, kt, r8, r9 int32
	var aj, ku, ce, sa, sb, N, kv, sc, sd, kw, kx, ky, kz, se, fn, dF int32
	var kA, ak, kB, cf, kC, kD, kE, kF, dG, sf, sg, al, sh, kG, si, kH int32
	var sj, sk, U, kI, kJ, sl, sm, cg, fo, kK, kL, kM, kN, kO, kP, kQ int32
	var sn, so, fp, fq, kR, kS, kT, kU, fr, kV, ch, kW, p, kX, kY, kZ int32
	var k0, k1, ci, sp, sq, sr, ss, k2, k3, k4, k5, aT, k6, st, su, am int32
	var sv, k7, sw, k8, sx, sy, V, k9, la, sz, sA, cj, sB, sC, fs, ft int32
	var lb, lc, ld, le, fu, ck, lf, lg, an, lh, li, lj, lk, cl, fv, h int32
	var ll, lm, sD, sE, sF, sG, ln, lo, lp, sH, sI, ao, lq, fw, sJ, sK int32
	var O, lr, sL, sM, ls, lt, lu, cm, sN, dH, fx, lv, ap, lw, fy, lx int32
	var ly, lz, lA, dI, sO, sP, bb, sQ, sR, cn, co, lB, lC, dJ, lD, lE int32
	var lF, L, lG, lH, fz, fA, fB, cp, cq, cr, lI, lJ, lK, lL, lM, lN int32
	var lO, fC, lP, lQ, lR, lS, lT, lU, lV, fD, lW, lX, lY, bc, lZ, cs int32
	var l1, l2, sS, sT, sU, bd, sV, sW, aq, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, sX, sY, sZ, mf, mg, mh, mi, mj, mk, ml, be int32
	var mm, s0, s1, ar, s2, s3, fE, fF, mn, mo, mp, mq, ct, mr, fG, ms int32
	var mt, mu, mv, cu, cv, dK, fH, fI, mw, mx, s4, s5, s6, s7, s8, my int32
	var W, fJ, fK, mz, fL, fM, fN, fO, fP, fQ, dL, dM, dN, dO, dP, dQ int32
	var fR, fS, aU, mA, s9, cw, ta, tb, tc, td, te, l, mB, mC, mD, tf int32
	var tg, mE, mF, dR, mG, th, fT, dS, mH, ti, mI, fU, mJ, cx, mK, mL int32
	var mM, dT, mN, mO, aV, mP, cy, tj, tk, tl, tm, fV, mQ, mR, mS, tn int32
	var to, tp, dU, mT, dV, mU, fW, mV, mW, mX, fX, mY, cz, cA, cB, mZ int32
	var m0, I, m1, m2, tq, m3, tr, dW, bf, ts, bg, tt, cC, m4, tu, tv int32
	var m5, m6, m7, m8, m9, na, nb, B, C, D, fY, tw, tx, ty, tz, nc int32
	var nd, ne, nf, tA, tB, cD, ng, tC, tD, tE, bh, nh, ni, tF, tG, as int32
	var fZ, nj, nk, tH, tI, tJ, nl, nm, nn, no, np, nq, bi, nr, tK, tL int32
	var at, tM, tN, f0, f1, ns, nt, nu, nv, nw, nx, f2, cE, ny, nz, nA int32
	var f3, f4, f5, nB, nC, tO, tP, tQ, tR, tS, f6, f7, f8, f9, ga, gb int32
	var X, gc, gd, nD, ge, gf, gg, gh, dX, nE, nF, nG, nH, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, n4, n5 int32
	var dY, n6, n7, n8, n9, oa, ob, oc, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, od, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var oB, oC, au, av, aw, ax, ay, az, aA, aB, aC, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, oD, oE, c8, c9, da, db, dc, dd, de, df, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int32
	var oP, oQ, oR, gs, oS, bE, bF, bG, bH, oT, eg, oU, oV, oW, oX, oY int32
	var oZ, aW, eh, ei, ej, ek, el, em, en, eo, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, ep, eq, er, o9, aX, aY, aZ, a0, a1, gt, r, s, t int32
	var u, v, w, x, y, z, A, pa, aD, dg, aE, aF, aG, dh, aH, aI int32
	var aJ, aK, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po int32
	var pp, pq int32
	var gu int64
	var tT, tU, gv, tV, tW, gw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = pN, pQ, p9, qM, qP, rj, rs, rv, s8, tm, tp, tS
	pr = m.G0
	b = pr - 208
	m.G0 = b
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gx + 1
cn:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	e = m.Env.PyObject_VectorcallMethod(m, pt, b+176, int32(-2147483647), bI)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gy {
		goto ao
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gz
	if gz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ao:
	if e != 0 {
		goto co
	}
	o7 = bI
	o8 = 301
cp:
	ep = 0
	eq = o7
	er = o8
t:
	o9 = 0
	aX = ep
	aY = eq
	aZ = er
	a0 = o9
	a1 = o9
f:
	gt = 0
	r = aX
	s = b
	t = gt
	u = aY
	v = e
	w = aZ
	x = gt
	y = gt
	z = a0
	A = a1
a:
	pa = m.G1
	Fn4675(m, pa+21368, w, pa+1805)
	a = m.M
	aD = r
	dg = s
	aE = t
	aF = u
	aG = v
	dh = 0
	aH = x
	aI = y
	aJ = z
	aK = A
k:
	if aG == 0 {
		goto u
	}
	pb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < pb {
		goto u
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = pc
	if pc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aD == 0 {
		goto v
	}
	pd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pd {
		goto v
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pe
	if pe != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aK == 0 {
		goto w
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pf {
		goto w
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pg
	if pg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ph {
		goto x
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pi
	if pi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pj {
		goto y
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pk
	if pk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aI == 0 {
		goto z
	}
	pl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pl {
		goto z
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pm
	if pm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	if aH == 0 {
		goto A
	}
	pn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pn {
		goto A
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = po
	if po != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	pp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pp {
		goto B
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pq
	if pq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	m.G0 = dg + 208
	return dh
co:
	es = b + 176 | 4
	a2 = b + 180
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	et = pu
cq:
	aL = *(*int32)(unsafe.Add(a, uint32(et)))
	if aL == 0 {
		goto cr
	}
	pv = m.G5
	if aL != pv {
		goto cs
	}
cr:
	gA = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if gA != 0 {
		et = gA
		goto cq
	}
	eu = 0
	di = eu
	E = eu
	F = eu
ct:
	gD = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[60])))
	ew = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[61])))
	py = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, px, ew, py)
	a = m.M
	if bJ == 0 {
		goto cu
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gE {
		P = bJ
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gE + 1
	P = bJ
ap:
	gH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto aq
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto aq
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, P, e)
	a = m.M
	i = pC
ar:
	if i != 0 {
		goto cv
	}
	ex = 0
	bS = P
	eI = ex
	eJ = ex
	eK = ex
as:
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto at
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
at:
	bT = eI
	bU = eJ
	bV = eK
cw:
	if bV == 0 {
		goto C
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hF {
		goto C
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hG
	if hG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
C:
	if bU == 0 {
		goto D
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hH {
		goto D
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hI
	if hI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
D:
	if bT == 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hJ {
		goto b
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hK
	if hK == 0 {
		hN = bT
		goto au
	}
b:
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	qa = m.G51
	eM = 0
	hO = 303
	if eL == eM {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	af = *(*int32)(unsafe.Add(a, uint32(qa)))
	if aQ != af {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = 0
	dq = eL
cy:
	hW = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hW {
		goto F
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hX
	if hX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
F:
	hY = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = di
	if dr == 0 {
		goto G
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hZ {
		goto G
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = h0
	if h0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
G:
	if F == 0 {
		goto H
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h1 {
		goto H
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h2
	if h2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	if E == 0 {
		goto I
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h3 {
		goto I
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h4
	if h4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	h5 = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[60])))
	eS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[62])))
	ql = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, qk, eS, ql)
	a = m.M
	if bW == 0 {
		goto cz
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h6 {
		Z = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = h6 + 1
	Z = bW
av:
	qp = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[63])))
	qq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if ia == 0 {
		goto cA
	}
	qr = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, Z, h9)
	a = m.M
	Q = qr
cB:
	if Q != 0 {
		goto cC
	}
	ds = 0
	dL = Z
	dM = 309
	dN = ds
	dO = ds
	dP = ds
	dQ = ds
J:
	fR = 0
	dZ = dL
	d0 = dM
	d1 = fR
	d2 = dN
	d3 = dO
	d4 = dP
	d5 = dQ
	d6 = fR
	d7 = fR
cD:
	oD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oD {
		c8 = d0
		c9 = d1
		da = d2
		db = d3
		dc = d4
		dd = d5
		de = d6
		df = d7
		goto K
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oE
	if oE != 0 {
		c8 = d0
		c9 = d1
		da = d2
		db = d3
		dc = d4
		dd = d5
		de = d6
		df = d7
		goto K
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	c8 = d0
	c9 = d1
	da = d2
	db = d3
	dc = d4
	dd = d5
	de = d6
	df = d7
K:
	if dd == 0 {
		goto cE
	}
	d8 = c9
	d9 = dc
	ea = c8
	eb = da
	ec = dd
	ed = db
	ee = de
	ef = df
cF:
	oF = 0
	oG = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < oG {
		r = d8
		s = b
		t = oF
		u = d9
		v = e
		w = ea
		x = eb
		y = ed
		z = ee
		A = ef
		goto a
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = oH
	if oH == 0 {
		eh = d8
		ei = d9
		ej = ea
		ek = eb
		el = ec
		em = ed
		en = ee
		eo = ef
		goto l
	}
	r = d8
	s = b
	t = oF
	u = d9
	v = e
	w = ea
	x = eb
	y = ed
	z = ee
	A = ef
	goto a
cs:
	gB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gB {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gB + 1
cG:
	ev = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < gC {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = gC + 1
cH:
	pw = m.Env.PyException_GetTraceback(m, aL)
	a = m.M
	di = aL
	E = pw
	F = ev
	goto ct
aw:
	r = o0
	s = b
	t = 0
	u = o1
	v = e
	w = o2
	x = o3
	y = o4
	z = o5
	A = o6
	goto a
l:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	o0 = eh
	o1 = ei
	o2 = ej
	o3 = ek
	o4 = em
	o5 = en
	o6 = eo
	goto aw
L:
	oT = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	eg = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = di
	if eg == 0 {
		goto M
	}
	oU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < oU {
		goto M
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = oV
	if oV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
M:
	if F == 0 {
		goto N
	}
	oW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oW {
		goto N
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oX
	if oX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if E == 0 {
		aX = bE
		aY = bI
		aZ = bF
		a0 = bG
		a1 = bH
		goto f
	}
	oY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < oY {
		aX = bE
		aY = bI
		aZ = bF
		a0 = bG
		a1 = bH
		goto f
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = oZ
	aW = 0
	if oZ != 0 {
		r = bE
		s = b
		t = aW
		u = aW
		v = e
		w = bF
		x = aW
		y = aW
		z = bG
		A = bH
		goto a
	}
	eh = bE
	ei = aW
	ej = bF
	ek = aW
	el = E
	em = aW
	en = bG
	eo = bH
	goto l
cu:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto cI
	}
	pz = m.G17
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, gF, pA)
	a = m.M
	if pB == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	gG = Fn4680(m, ew)
	a = m.M
	if gG == 0 {
		goto b
	}
	P = gG
	goto ap
aq:
	if gI == 0 {
		goto cJ
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn4678(m, P, e)
		a = m.M
		i = pE
		goto ar
	}
cJ:
	pF = Fn4679(m, P, e)
	a = m.M
	i = pF
	goto ar
au:
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
	goto b
m:
	hL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hL {
		goto b
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hM
	if hM != 0 {
		goto b
	}
	hN = i
	goto au
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto ax
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pG = m.G32
	if gN == pG {
		goto cK
	}
	pH = m.G37
	if gN != pH {
		goto cL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gO != 3 {
		bK = gO
		goto ay
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gQ {
		ey = gP
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gQ + 1
	pI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ey = pI
cM:
	dk = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gR {
		gS = ey
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gR + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gS = pJ
cN:
	ez = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if gT <= 1073741823 {
		g0 = dj
		g1 = gT
		eB = ez
		g2 = dk
		goto az
	}
	bL = dj
	bM = ez
	bN = dk
aA:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g3 {
		aN = bL
		aO = bM
		aP = bN
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g4
	if g4 == 0 {
		ha = bL
		hb = i
		hc = bM
		hd = bN
		goto aB
	}
	aN = bL
	aO = bM
	aP = bN
n:
	he = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[60])))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[64])))
	pY = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, pX, eC, pY)
	a = m.M
	if bP == 0 {
		goto cO
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hf {
		Y = bP
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hf + 1
	Y = bP
aC:
	p2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p3 = m.G22
	if p2 == p3 {
		goto cP
	}
	hm = -2147483644
	hn = es
	a4 = 0
	bQ = Y
cQ:
	p4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	ho = Fn4668(m, bQ, hn, hm)
	a = m.M
	if a4 == 0 {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hp {
		goto O
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hq
	if hq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
O:
	hr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hr {
		goto aD
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hs
	if hs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aD:
	if ho == 0 {
		goto P
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	do = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = di
	if do == 0 {
		goto Q
	}
	hu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hu {
		goto Q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = hv
	if hv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
Q:
	if F == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	hy = 0
	if E == hy {
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hz {
		goto S
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hA
	if hA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	eF = 0
	aD = aN
	dg = b
	aE = hy
	aF = eF
	aG = e
	dh = ho
	aH = eF
	aI = eF
	aJ = aO
	aK = aP
	goto k
T:
	hB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hB {
		goto aE
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hC
	if hC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	p5 = Fn4685(m)
	a = m.M
	if p5 != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	p6 = m.G1
	p7 = m.G26
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.Env.PyErr_Format(m, p8, p6+41674, b+160)
	a = m.M
cR:
	bR = 0
	if aM == bR {
		bT = bR
		bU = bR
		bV = dp
		goto cw
	}
	bS = aM
	eI = bR
	eJ = bR
	eK = dp
	goto as
aB:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	aN = ha
	aO = hc
	aP = hd
	goto n
cL:
	G = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if G == 0 {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g5 {
		goto aF
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g6
	if g6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	pR = m.G1
	g7 = 0
	pS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(pS)+112))
	aM = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aM != 0 {
		goto cS
	}
	eG = 0
	eH = pR + 21106
	dp = g7
	goto T
az:
	*(*int32)(unsafe.Add(a, uint32(eB))) = g1 + 1
	bL = g0
	bM = eB
	bN = g2
	goto aA
cT:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gX + 1
cU:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gY + 1
cV:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741824 <= gZ {
		bL = dl
		bM = eA
		bN = dm
		goto aA
	}
	g0 = dl
	g1 = gZ
	eB = eA
	g2 = dm
	goto az
ay:
	if bK < 4 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	pK = m.G1
	pL = m.G26
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_Format(m, pM, pK+104471, b+128)
	a = m.M
	goto m
cK:
	gU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gU == 3 {
		goto cT
	}
	bK = gU
	goto ay
cW:
	if bK < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	gV = m.G1
	if bK == 1 {
		goto cX
	}
	gW = 21106
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gV + gW
	pO = m.G26
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	pQ = m.Env.PyErr_Format(m, pP, gV+41674, b+144)
	a = m.M
	goto m
cX:
	gW = 104795
	goto cY
cS:
	pT = m.G1
	a3 = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if a3 == 0 {
		eG = 1
		eH = pT + 104795
		dp = g7
		goto T
	}
	pU = m.G1
	bO = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bO == 0 {
		eG = 2
		eH = pU + 21106
		dp = a3
		goto T
	}
	pV = m.T0[dn].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	pW = Fn4827(m, pV, 3)
	a = m.M
	if !(0 <= pW) {
		bS = aM
		eI = G
		eJ = bO
		eK = a3
		goto as
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < g8 {
		aN = aM
		aO = bO
		aP = a3
		goto n
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g9
	if g9 != 0 {
		aN = aM
		aO = bO
		aP = a3
		goto n
	}
	ha = aM
	hb = G
	hc = bO
	hd = a3
	goto aB
P:
	bE = aN
	bF = 307
	bG = aO
	bH = aP
	goto L
cO:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto cZ
	}
	pZ = m.G17
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = m.Env.PyErr_GivenExceptionMatches(m, hg, p0)
	a = m.M
	if p1 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	hh = Fn4680(m, eC)
	a = m.M
	if hh == 0 {
		goto P
	}
	Y = hh
	goto aC
cP:
	eD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = hi + 1
c0:
	hj = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hj + 1
c1:
	hk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hk {
		goto aG
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hl
	if hl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aG:
	hm = 5
	hn = b + 176
	a4 = eE
	bQ = eD
	goto cQ
E:
	oS = 0
	bE = oS
	bF = hO
	bG = eM
	bH = oS
	goto L
cx:
	qb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(qb)+84))
	if hP&67108864 == 0 {
		goto c2
	}
	qc = Fn4817(m, aQ, af)
	a = m.M
	eQ = qc
aH:
	eR = 0
	if eQ == eR {
		bE = eR
		bF = hO
		bG = eM
		bH = eR
		goto L
	}
aI:
	hU = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = hV
	if hU == hV {
		goto F
	}
	dq = hU
	goto cy
c2:
	qd = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+84))
	if -1 < qe {
		goto o
	}
	if -1 < hP {
		goto o
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if qf&1073741824 == 0 {
		goto o
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if qg&64 == 0 {
		goto o
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)+172))
	if eN == 0 {
		goto c3
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if hQ < 1 {
		goto E
	}
	eO = eN + 16
	hR = hQ
c4:
	qh = *(*int32)(unsafe.Add(a, uint32(eO)))
	if qh == af {
		goto aI
	}
	hS = hR + -1
	if hS == 0 {
		goto E
	}
	eO = eO + 4
	hR = hS
	goto c4
o:
	qj = m.Env.PyErr_GivenExceptionMatches(m, aQ, af)
	a = m.M
	eQ = qj
	goto aH
c3:
	eP = aQ
c5:
	if eP == 0 {
		goto c6
	}
	hT = *(*int32)(unsafe.Add(a, uint32(eP)+128))
	if hT != af {
		eP = hT
		goto c5
	}
	goto aI
c6:
	qi = m.G19
	eQ = base.B2i32(af == qi)
	goto aH
aJ:
	gs = 0
	aX = oQ
	aY = gs
	aZ = oR
	a0 = gs
	a1 = gs
	goto f
aK:
	oQ = 0
	oR = 309
	goto aJ
cz:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto c7
	}
	qm = m.G17
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = m.Env.PyErr_GivenExceptionMatches(m, h7, qn)
	a = m.M
	if qo == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	h8 = Fn4680(m, eS)
	a = m.M
	if h8 == 0 {
		goto aK
	}
	Z = h8
	goto av
cA:
	qs = m.Env.PyObject_GetAttr(m, Z, h9)
	a = m.M
	Q = qs
	goto cB
aL:
	r = oI
	s = b
	t = oJ
	u = oN
	v = e
	w = oK
	x = oL
	y = oM
	z = oO
	A = oP
	goto a
cE:
	oI = c9
	oJ = 0
	oK = c8
	oL = da
	oM = db
	oN = dc
	oO = de
	oP = df
	goto aL
c:
	if au == 0 {
		c8 = av
		c9 = aw
		da = ax
		db = ay
		dc = az
		dd = aA
		de = aB
		df = aC
		goto K
	}
	dZ = au
	d0 = av
	d1 = aw
	d2 = ax
	d3 = ay
	d4 = az
	d5 = aA
	d6 = aB
	d7 = aC
	goto cD
p:
	oB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oB {
		au = bu
		av = bv
		aw = bw
		ax = bx
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		goto c
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oC
	if oC != 0 {
		au = bu
		av = bv
		aw = bw
		ax = bx
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		goto c
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	au = bu
	av = bv
	aw = bw
	ax = bx
	ay = bz
	az = bA
	aA = bB
	aB = bC
	aC = bD
	goto c
q:
	if c2 == 0 {
		au = cY
		av = cZ
		aw = c0
		ax = c1
		ay = c3
		az = c4
		aA = c5
		aB = c6
		aC = c7
		goto c
	}
	bu = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	bz = c3
	bA = c4
	bB = c5
	bC = c6
	bD = c7
	goto p
aM:
	cY = os
	cZ = ot
	c0 = or
	c1 = ou
	c2 = ov
	c3 = ow
	c4 = oz
	c5 = oA
	c6 = oy
	c7 = ox
	goto q
aN:
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
	or = og
	os = oh
	ot = oi
	ou = oj
	ov = ok
	ow = ol
	ox = om
	oy = on
	oz = op
	oA = oo
	goto aM
r:
	oe = *(*int32)(unsafe.Add(a, uint32(bt)))
	if oe <= 1073741823 {
		goto c8
	}
	cY = bj
	cZ = bk
	c0 = bl
	c1 = bm
	c2 = bn
	c3 = bo
	c4 = bs
	c5 = br
	c6 = bq
	c7 = bp
	goto q
U:
	od = 0
	bj = od
	bk = gi
	bl = gj
	bm = gk
	bn = gl
	bo = gm
	bp = gn
	bq = gp
	br = od
	bs = gq
	bt = gr
	goto r
g:
	gi = cQ
	gj = cR
	gk = cS
	gl = 0
	gm = cT
	gn = cU
	gp = cV
	gq = cW
	gr = cX
	goto U
aO:
	oc = 0
	cQ = n6
	cR = n7
	cS = oc
	cT = oc
	cU = n8
	cV = n9
	cW = oa
	cX = ob
	goto g
aP:
	dY = 0
	n6 = 309
	n7 = dY
	n8 = dY
	n9 = dY
	oa = dY
	ob = Q
	goto aO
V:
	n4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if n4 <= 1073741823 {
		goto c9
	}
	or = cF
	os = cG
	ot = cH
	ou = cJ
	ov = cK
	ow = cL
	ox = cM
	oy = cN
	oz = cO
	oA = cI
	goto aM
aQ:
	n3 = 0
	cF = n3
	cG = nU
	cH = nV
	cI = nW
	cJ = nX
	cK = nY
	cL = nZ
	cM = n3
	cN = n0
	cO = n1
	cP = n2
	goto V
aR:
	nU = nM
	nV = nN
	nW = nO
	nX = nP
	nY = nQ
	nZ = nR
	n0 = 0
	n1 = nS
	n2 = nT
	goto aQ
aS:
	nM = nE
	nN = nG
	nO = nH
	nP = nI
	nQ = nJ
	nR = nK
	nS = nF
	nT = nL
	goto aR
W:
	dX = 0
	nE = dX
	nF = ge
	nG = gf
	nH = gg
	nI = dX
	nJ = dX
	nK = dX
	nL = gh
	goto aS
X:
	nD = 0
	nE = nD
	nF = c
	nG = gc
	nH = gd
	nI = j
	nJ = nD
	nK = g
	nL = l
	goto aS
aT:
	X = 0
	if gb == X {
		au = f6
		av = f8
		aw = X
		ax = f9
		ay = ga
		az = f7
		aA = X
		aB = X
		aC = X
		goto c
	}
	bj = f6
	bk = f8
	bl = X
	bm = f9
	bn = X
	bo = ga
	bp = X
	bq = X
	br = X
	bs = f7
	bt = gb
	goto r
Y:
	nB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nB {
		goto aU
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nC
	if nC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	tO = Fn4685(m)
	a = m.M
	if tO != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	tP = m.G1
	tQ = m.G26
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_Format(m, tR, tP+41674, b+112)
	a = m.M
da:
	f6 = bf
	f7 = c
	f8 = 312
	f9 = j
	ga = g
	gb = f4
	goto aT
h:
	fY = 0
	Fn4641(m, fY)
	a = m.M
	Fn4641(m, fY)
	a = m.M
	Fn4641(m, fY)
	a = m.M
	tw = m.G12
	if j == tw {
		goto aV
	}
	tx = m.G11
	if j == tx {
		goto aV
	}
	ty = m.G5
	if j != ty {
		goto db
	}
aV:
	tz = m.G12
	ne = base.B2i32(j == tz)
dc:
	if ne == 0 {
		goto dd
	}
	nf = 314
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[65])))
	cD = Fn4667(m, j, tB, 2)
	a = m.M
	if cD == 0 {
		o0 = B
		o1 = c
		o2 = nf
		o3 = j
		o4 = g
		o5 = C
		o6 = D
		goto aw
	}
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ng
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	tE = m.G24
	bh = Fn4668(m, tE, b+180, -2147483646)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nh {
		goto aW
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ni
	if ni != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aW:
	if bh == 0 {
		r = B
		s = b
		t = ng
		u = c
		v = e
		w = nf
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[67])))
	as = Fn4847(m, bh, tG, 255)
	a = m.M
	if as != 0 {
		goto de
	}
	fZ = 0
	cF = B
	cG = fZ
	cH = 314
	cI = fZ
	cJ = j
	cK = fZ
	cL = g
	cM = D
	cN = C
	cO = c
	cP = bh
	goto V
aX:
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
	B = m8
	C = na
	D = nb
	goto h
df:
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		goto aY
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	tq = m.G1
	m3 = 0
	tr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(tr)+112))
	bf = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bf != 0 {
		goto dg
	}
	f3 = 0
	f4 = m3
	f5 = tq + 21106
	goto Y
aZ:
	gc = 312
	gd = 0
	goto X
dh:
	I = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if I != 0 {
		goto df
	}
	goto aZ
Z:
	mZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mZ {
		B = cz
		C = cA
		D = cB
		goto h
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m0
	if m0 == 0 {
		m8 = cz
		m9 = l
		na = cA
		nb = cB
		goto aX
	}
	B = cz
	C = cA
	D = cB
	goto h
a0:
	*(*int32)(unsafe.Add(a, uint32(fX))) = mX + 1
	cz = mW
	cA = fX
	cB = mY
	goto Z
di:
	dU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = mT + 1
dj:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mU {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = mU + 1
dk:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mV = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741824 <= mV {
		cz = dU
		cA = fW
		cB = dV
		goto Z
	}
	mW = dU
	mX = mV
	fX = fW
	mY = dV
	goto a0
a1:
	if cy < 4 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	tj = m.G1
	tk = m.G26
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_Format(m, tl, tj+104471, b+80)
	a = m.M
	goto aZ
dm:
	mP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mP == 3 {
		goto di
	}
	cy = mP
	goto a1
aa:
	mK = 312
	mL = m.G1
	Fn4675(m, mL+26802, mK, mL+1805)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if mM <= 1073741823 {
		goto dn
	}
	dT = 0
	r = dT
	s = b
	t = dT
	u = c
	v = e
	w = mK
	x = j
	y = g
	z = dT
	A = dT
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = g
	mA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mA {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mA + 1
do:
	s9 = m.G2
	cw = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[68])))
	tb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[69])))
	tc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	td = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[71])))
	te = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	l = Fn4820(m, ta, s9+2483, tb, aU, tc, td, te)
	a = m.M
	if l == 0 {
		cx = aU
		goto aa
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mB {
		goto a3
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mC
	if mC != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	mD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tf = m.G32
	if mD == tf {
		goto dm
	}
	tg = m.G37
	if mD != tg {
		goto dh
	}
	mE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mE != 3 {
		cy = mE
		goto a1
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mG {
		fT = mF
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mG + 1
	th = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fT = th
dp:
	dS = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mH {
		mI = fT
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = mH + 1
	ti = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mI = ti
dq:
	fU = *(*int32)(unsafe.Add(a, uint32(mI)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if mJ <= 1073741823 {
		mW = dR
		mX = mJ
		fX = fU
		mY = dS
		goto a0
	}
	cz = dR
	cA = fU
	cB = dS
	goto Z
ab:
	ep = fS
	eq = c
	er = 319
	goto t
cC:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	id = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[60])))
	eT = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[73])))
	qu = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qt, eT, qu)
	a = m.M
	if bX == 0 {
		goto dr
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ie {
		a5 = bX
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ie + 1
	a5 = bX
a5:
	qy = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	qz = m.G22
	if qy == qz {
		goto ds
	}
	a6 = 0
	im = a2
	bY = Q
	in = -2147483646
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	c = Fn4668(m, bY, im, in)
	a = m.M
	if a6 == 0 {
		goto ac
	}
	io = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < io {
		goto ac
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ip
	if ip != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ac:
	iq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iq {
		goto a6
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ir
	if ir != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a6:
	is = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < is {
		goto a7
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = it
	if it != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a7:
	eW = 0
	if c != 0 {
		goto du
	}
	oQ = eW
	oR = 309
	goto aJ
dr:
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto dv
	}
	qv = m.G17
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, ig, qw)
	a = m.M
	if qx == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	ih = Fn4680(m, eT)
	a = m.M
	if ih == 0 {
		goto aP
	}
	a5 = ih
	goto a5
ds:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ii {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = ii + 1
dw:
	ij = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ij {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ij + 1
dx:
	ik = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ik {
		goto a8
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = il
	if il != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	a6 = eV
	im = b + 176
	bY = eU
	in = 3
	goto dt
du:
	qA = m.G12
	if c == qA {
		goto a9
	}
	qB = m.G11
	if c == qB {
		goto a9
	}
	qC = m.G5
	if c != qC {
		goto dy
	}
a9:
	qD = m.G12
	iw = base.B2i32(c == qD)
dz:
	if iw == 0 {
		goto dA
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ix {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ix + 1
dB:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	J = m.Env.PyObject_VectorcallMethod(m, qF, b+176, int32(-2147483647), eX)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if J != 0 {
		goto dC
	}
	ep = eX
	eq = c
	er = 311
	goto t
bb:
	fQ = 0
	dL = R
	dM = 319
	dN = fQ
	dO = fQ
	dP = c
	dQ = fQ
	goto J
ad:
	aX = fN
	aY = f
	aZ = fO
	a0 = 0
	a1 = fP
	goto f
ae:
	fN = fL
	fO = fM
	fP = 0
	goto ad
af:
	mz = 0
	cQ = fJ
	cR = fK
	cS = q
	cT = n
	cU = mz
	cV = mz
	cW = f
	cX = k
	goto g
ag:
	mw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mw {
		goto bc
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mx
	if mx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	s4 = Fn4685(m)
	a = m.M
	if s4 != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fH
	s5 = m.G1
	s6 = m.G26
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, s5+41674, b+48)
	a = m.M
dD:
	my = 322
	W = 0
	if aR == W {
		au = dK
		av = my
		aw = W
		ax = q
		ay = n
		az = f
		aA = W
		aB = W
		aC = W
		goto c
	}
	cF = W
	cG = dK
	cH = my
	cI = W
	cJ = q
	cK = W
	cL = n
	cM = W
	cN = W
	cO = f
	cP = aR
	goto V
i:
	oI = ac
	oJ = cu
	oK = cv
	oL = q
	oM = n
	oN = f
	oO = ab
	oP = ad
	goto aL
ah:
	mm = 327
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[64])))
	ar = Fn4662(m, s1)
	a = m.M
	if ar == 0 {
		cu = be
		cv = mm
		goto i
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s3 = m.G22
	if s2 == s3 {
		goto dE
	}
	ct = ar
	mr = es
	fG = 0
	ms = -2147483644
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fG
	mt = Fn4668(m, ct, mr, ms)
	a = m.M
	Fn4641(m, fG)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mu {
		goto bd
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mv
	if mv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bd:
	if mt == 0 {
		cu = be
		cv = mm
		goto i
	}
	Fn4641(m, 0)
	a = m.M
	aD = ac
	dg = b
	aE = be
	aF = f
	aG = e
	dh = mt
	aH = q
	aI = n
	aJ = ab
	aK = ad
	goto k
dG:
	mj = m.G5
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < mk {
		be = mj
		goto ah
	}
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(ml))) = mk + 1
	be = ml
	goto ah
dH:
	md = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < md {
		goto be
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = me
	if me != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
be:
	sX = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sY = m.G23
	if sX != sY {
		goto dI
	}
	tT = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	gv = tT
dJ:
	if base.F64_ne(gv, float64(-1)) != 0 {
		goto bf
	}
	sZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if sZ == 0 {
		goto bf
	}
	mf = 0
	bu = mf
	bv = 324
	bw = ac
	bx = q
	by = aq
	bz = n
	bA = f
	bB = mf
	bC = ab
	bD = ad
	goto p
bg:
	mc = 0
	bj = l3
	bk = l4
	bl = l5
	bm = l6
	bn = mc
	bo = l7
	bp = l8
	bq = l9
	br = mc
	bs = ma
	bt = mb
	goto r
bh:
	if l1 == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l2
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sT
	sU = m.G24
	bd = Fn4668(m, sU, b+180, -2147483646)
	a = m.M
	if bd != 0 {
		goto dK
	}
	cu = l2
	cv = 324
	goto i
bi:
	cs = 0
	nM = cs
	nN = 329
	nO = cs
	nP = cs
	nQ = cs
	nR = cs
	nS = f
	nT = lZ
	goto aR
bj:
	fN = 0
	fO = 329
	fP = dE
	goto ad
bk:
	bc = 0
	bu = bc
	bv = lW
	bw = lX
	bx = bc
	by = lY
	bz = bc
	bA = d
	bB = bc
	bC = bc
	bD = bc
	goto p
bl:
	fD = 0
	bu = lP
	bv = lQ
	bw = lR
	bx = fD
	by = lS
	bz = fD
	bA = lT
	bB = fD
	bC = lU
	bD = lV
	goto p
bm:
	fC = 0
	aD = fC
	dg = b
	aE = lK
	aF = lL
	aG = e
	dh = lM
	aH = lN
	aI = lO
	aJ = fC
	aK = fC
	goto k
bn:
	ge = d
	gf = 333
	gg = 0
	gh = lJ
	goto W
j:
	lI = 0
	aX = lI
	aY = cp
	aZ = cq
	a0 = lI
	a1 = cr
	goto f
dy:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iu <= iv {
		iw = iv
		goto dz
	}
	cp = c
	cq = 310
	cr = iu
	goto j
dA:
	iO = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[60])))
	eZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[62])))
	qS = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qR, eZ, qS)
	a = m.M
	if bZ == 0 {
		goto dL
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iP {
		aa = bZ
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP + 1
	aa = bZ
bo:
	qW = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[63])))
	qX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if iT == 0 {
		goto dM
	}
	qY = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aa, iS)
	a = m.M
	R = qY
dN:
	if R != 0 {
		goto dO
	}
	ge = c
	gf = 319
	gg = 0
	gh = aa
	goto W
dC:
	qG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qH = m.G37
	if qG != qH {
		goto bp
	}
	qI = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, J)
	a = m.M
	if qI == 0 {
		goto bp
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if iA <= 1073741823 {
		goto dP
	}
	g = J
ai:
	iE = 0
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iE < du {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	iF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iF + 21106
	qK = m.G26
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, iF+41674, b+64)
	a = m.M
	dv = 0
	cQ = 311
	cR = iE
	cS = dv
	cT = dv
	cU = dv
	cV = dv
	cW = c
	cX = g
	goto g
bq:
	if 1073741823 < eY {
		g = dt
		goto ai
	}
	iD = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iD
	if iD != 0 {
		g = dt
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = dt
	goto ai
bp:
	iC = m.Env.PySequence_List(m, J)
	a = m.M
	if iC != 0 {
		goto dR
	}
	ge = c
	gf = 311
	gg = 0
	gh = J
	goto W
dP:
	iB = iA + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	eY = iB
	dt = J
	goto bq
dR:
	qJ = *(*int32)(unsafe.Add(a, uint32(J)))
	eY = qJ
	dt = iC
	goto bq
dQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = du + -1
	iG = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[75])))
	qN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(qN+du<<2+-4)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[76])))
	if iH < 1 {
		goto dS
	}
	qO = *(*int32)(unsafe.Add(a, uint32(dw)+16))
	if qO == 24 {
		iI = m.G1
		iJ = iH + -1
		*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[76]))) = iJ
		a7 = *(*int32)(unsafe.Add(a, uint32(iI+829108+iJ<<2)+3376))
		gu = 0
		*(*int64)(unsafe.Add(a, uint32(a7)+16)) = gu
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = gu
		*(*int64)(unsafe.Add(a, uint32(a7))) = gu
		qP = m.Env.PyObject_Init(m, a7, dw)
		a = m.M
		m.Env.PyObject_GC_Track(m, a7)
		a = m.M
		aU = a7
		goto a2
	}
dS:
	qQ = *(*int32)(unsafe.Add(a, uint32(dw)+152))
	iK = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, dw, 0)
	a = m.M
	if iK != 0 {
		aU = iK
		goto a2
	}
	iL = m.G5
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < iM {
		cx = iL
		goto aa
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = iM + 1
	cx = iN
	goto aa
dL:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto dT
	}
	qT = m.G17
	qU = *(*int32)(unsafe.Add(a, uint32(qT)))
	qV = m.Env.PyErr_GivenExceptionMatches(m, iQ, qU)
	a = m.M
	if qV == 0 {
		fS = eW
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	iR = Fn4680(m, eZ)
	a = m.M
	if iR == 0 {
		fS = eW
		goto ab
	}
	aa = iR
	goto bo
dM:
	qZ = m.Env.PyObject_GetAttr(m, aa, iS)
	a = m.M
	R = qZ
	goto dN
dO:
	iU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iU {
		goto br
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iV
	if iV != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
br:
	iW = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[60])))
	e0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[77])))
	q1 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q0, e0, q1)
	a = m.M
	if b0 == 0 {
		goto dU
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iX {
		a8 = b0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iX + 1
	a8 = b0
bs:
	q5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	q6 = m.G22
	if q5 == q6 {
		goto dV
	}
	b1 = R
	i4 = a2
	a9 = 0
	i5 = -2147483646
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a9
	f = Fn4668(m, b1, i4, i5)
	a = m.M
	if a9 == 0 {
		goto aj
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i6 {
		goto aj
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i7
	if i7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aj:
	i8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i8 {
		goto bt
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = i9
	if i9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bt:
	ja = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ja {
		goto bu
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb
	if jb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bu:
	e3 = 0
	if f == e3 {
		fS = e3
		goto ab
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jc {
		goto bv
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	if jd != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bv:
	q7 = m.G12
	if f == q7 {
		goto bw
	}
	q8 = m.G11
	if f == q8 {
		goto bw
	}
	q9 = m.G5
	if f != q9 {
		goto dX
	}
bw:
	ra = m.G12
	jg = base.B2i32(f == ra)
dY:
	if jg == 0 {
		goto dZ
	}
	jh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jh {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jh + 1
d0:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[74])))
	K = m.Env.PyObject_VectorcallMethod(m, rc, b+176, int32(-2147483647), e4)
	a = m.M
	Fn4641(m, f)
	a = m.M
	if K != 0 {
		goto d1
	}
	fL = e4
	fM = 321
	goto ae
dU:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto d2
	}
	q2 = m.G17
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_GivenExceptionMatches(m, iY, q3)
	a = m.M
	if q4 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iZ = Fn4680(m, e0)
	a = m.M
	if iZ == 0 {
		goto bb
	}
	a8 = iZ
	goto bs
dV:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < i0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = i0 + 1
d3:
	i1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < i1 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = i1 + 1
d4:
	i2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bx:
	b1 = e1
	i4 = b + 176
	a9 = e2
	i5 = 3
	goto dW
dX:
	je = 0
	jf = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if je <= jf {
		jg = jf
		goto dY
	}
	fN = 0
	fO = 320
	fP = je
	goto ad
dZ:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[62])))
	ag = Fn4662(m, rH)
	a = m.M
	if ag != 0 {
		goto d5
	}
	fL = e3
	fM = 329
	goto ae
d1:
	rd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	re = m.G37
	if rd != re {
		goto by
	}
	rf = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, K)
	a = m.M
	if rf == 0 {
		goto by
	}
	ji = *(*int32)(unsafe.Add(a, uint32(K)))
	if ji <= 1073741823 {
		goto d6
	}
	n = K
ak:
	jm = 0
	dy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jm < dy {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jn + 21106
	rh = m.G26
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.Env.PyErr_Format(m, ri, jn+41674, b)
	a = m.M
	e7 = 0
	dL = n
	dM = 321
	dN = e7
	dO = e7
	dP = f
	dQ = e7
	goto J
bz:
	if 1073741823 < e6 {
		n = dx
		goto ak
	}
	jl = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jl
	if jl != 0 {
		n = dx
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	n = dx
	goto ak
by:
	jk = m.Env.PySequence_List(m, K)
	a = m.M
	if jk != 0 {
		goto d8
	}
	e5 = 0
	n6 = 321
	n7 = e5
	n8 = e5
	n9 = e5
	oa = f
	ob = K
	goto aO
d6:
	jj = ji + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = jj
	e6 = jj
	dx = K
	goto bz
d8:
	rg = *(*int32)(unsafe.Add(a, uint32(K)))
	e6 = rg
	dx = jk
	goto bz
d7:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dy + -1
	rk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = *(*int32)(unsafe.Add(a, uint32(rk+dy<<2+-4)))
	k = Fn4846(m, n)
	a = m.M
	if k == 0 {
		e8 = 0
		r = jm
		s = b
		t = e8
		u = f
		v = e
		w = 322
		x = q
		y = n
		z = e8
		A = e8
		goto a
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rl = m.G32
	if jo == rl {
		goto d9
	}
	rm = m.G37
	if jo != rm {
		goto ea
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jp != 3 {
		b2 = jp
		goto bA
	}
	jq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jr {
		e9 = jq
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jr + 1
	rn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e9 = rn
eb:
	dA = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	js = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < js {
		jt = e9
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = js + 1
	ro = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jt = ro
ec:
	fa = *(*int32)(unsafe.Add(a, uint32(jt)+8))
	ju = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ju <= 1073741823 {
		jC = ju
		fd = fa
		jD = dz
		jE = dA
		goto bB
	}
	b3 = fa
	b4 = dz
	b5 = dA
bC:
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		ab = b3
		ac = b4
		ad = b5
		goto s
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG == 0 {
		jN = k
		jO = b3
		jP = b4
		jQ = b5
		goto bD
	}
	ab = b3
	ac = b4
	ad = b5
s:
	fe = 0
	Fn4641(m, fe)
	a = m.M
	Fn4641(m, fe)
	a = m.M
	Fn4641(m, fe)
	a = m.M
	rC = m.G12
	if q == rC {
		goto bE
	}
	rD = m.G11
	if q == rD {
		goto bE
	}
	rE = m.G5
	if q != rE {
		goto ed
	}
bE:
	rF = m.G12
	l1 = base.B2i32(q == rF)
	goto bh
bD:
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
	ab = jO
	ac = jP
	ad = jQ
	goto s
ee:
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jH {
		goto bF
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	if jI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bF:
	rw = m.G1
	jJ = 0
	rx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(rx)+112))
	aR = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aR != 0 {
		goto ef
	}
	dK = jJ
	fH = rw + 21106
	fI = 0
	goto ag
bG:
	fJ = 322
	fK = 0
	goto af
ea:
	H = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if H != 0 {
		goto ee
	}
	goto bG
bB:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jC + 1
	b3 = fd
	b4 = jD
	b5 = jE
	goto bC
eg:
	dB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jz {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jz + 1
eh:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = jA + 1
ei:
	fc = *(*int32)(unsafe.Add(a, uint32(k)+24))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741824 <= jB {
		b3 = fc
		b4 = dB
		b5 = dC
		goto bC
	}
	jC = jB
	fd = fc
	jD = dB
	jE = dC
	goto bB
bA:
	if b2 < 4 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	rp = m.G1
	rq = m.G26
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_Format(m, rr, rp+104471, b+16)
	a = m.M
	goto bG
d9:
	jv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jv == 3 {
		goto eg
	}
	b2 = jv
	goto bA
ej:
	fb = 0
	jw = 322
	if b2 < fb {
		fJ = jw
		fK = fb
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	jx = m.G1
	if b2 == 1 {
		goto ek
	}
	jy = 21106
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jx + jy
	rt = m.G26
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, jx+41674, b+32)
	a = m.M
	fJ = jw
	fK = fb
	goto af
ek:
	jy = 104795
	goto el
ef:
	ry = m.G1
	ba = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if ba == 0 {
		dK = jJ
		fH = ry + 104795
		fI = 1
		goto ag
	}
	rz = m.G1
	b6 = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if b6 == 0 {
		dK = ba
		fH = rz + 21106
		fI = 2
		goto ag
	}
	jK = 0
	rA = m.T0[dD].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rB = Fn4827(m, rA, 3)
	a = m.M
	if !(jK <= rB) {
		nU = ba
		nV = 322
		nW = H
		nX = q
		nY = b6
		nZ = n
		n0 = jK
		n1 = f
		n2 = aR
		goto aQ
	}
	jL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jL {
		ab = b6
		ac = aR
		ad = ba
		goto s
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jM
	if jM != 0 {
		ab = b6
		ac = aR
		ad = ba
		goto s
	}
	jN = H
	jO = b6
	jP = aR
	jQ = ba
	goto bD
ed:
	jR = 0
	jS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jR <= jS {
		l1 = jS
		goto bh
	}
	cu = jR
	cv = 323
	goto i
d5:
	rI = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[63])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if jU == 0 {
		goto em
	}
	rK = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, ag, jT)
	a = m.M
	S = rK
en:
	if S == 0 {
		lZ = ag
		goto bi
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bH:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[78])))
	b7 = Fn4662(m, rN)
	a = m.M
	if b7 != 0 {
		goto eo
	}
	ff = 0
	kK = ff
	kL = f
	kM = 329
	kN = S
	kO = ff
	kP = ff
ep:
	kQ = 0
	d8 = kK
	d9 = kL
	ea = kM
	eb = kQ
	ec = kN
	ed = kQ
	ee = kO
	ef = kP
	goto cF
em:
	rL = m.Env.PyObject_GetAttr(m, ag, jT)
	a = m.M
	S = rL
	goto en
eq:
	sn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	so = m.G22
	if sn == so {
		goto er
	}
	fr = 0
	kV = a2
	ch = U
	kW = -2147483646
es:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	p = Fn4668(m, ch, kV, kW)
	a = m.M
	Fn4641(m, fr)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kX {
		goto bI
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kY
	if kY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bI:
	kZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kZ {
		goto bJ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k0
	if k0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bJ:
	k1 = 333
	ci = 0
	if p == ci {
		cp = d
		cq = k1
		cr = ci
		goto j
	}
	sp = m.G12
	if p == sp {
		goto bK
	}
	sq = m.G11
	if p == sq {
		goto bK
	}
	sr = m.G5
	if p != sr {
		goto et
	}
bK:
	ss = m.G12
	k5 = base.B2i32(p == ss)
eu:
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if k5 != 0 {
		goto ev
	}
	if 1073741823 < aT {
		goto bL
	}
	k6 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = k6
	if k6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bL:
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[62])))
	am = Fn4662(m, su)
	a = m.M
	if am == 0 {
		cp = d
		cq = k1
		cr = ci
		goto j
	}
	sv = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[63])))
	sw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(sw)+72))
	if k8 == 0 {
		goto ew
	}
	sx = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, am, k7)
	a = m.M
	V = sx
ex:
	if V == 0 {
		lJ = am
		goto bn
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < k9 {
		goto bM
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = la
	if la != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bM:
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[79])))
	cj = Fn4662(m, sA)
	a = m.M
	if cj != 0 {
		goto ey
	}
	lW = 333
	lX = 0
	lY = V
	goto bk
eo:
	rO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	rP = m.G22
	if rO == rP {
		goto ez
	}
	fi = 0
	j1 = a2
	b8 = S
	j2 = -2147483646
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	o = Fn4668(m, b8, j1, j2)
	a = m.M
	Fn4641(m, fi)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bN:
	j5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j5 {
		goto bO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = j6
	if j6 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bO:
	dE = 0
	if o == dE {
		goto bj
	}
	rQ = m.G12
	if o == rQ {
		goto bP
	}
	rR = m.G11
	if o == rR {
		goto bP
	}
	rS = m.G5
	if o != rS {
		goto eB
	}
bP:
	rT = m.G12
	j9 = base.B2i32(o == rT)
eC:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if j9 != 0 {
		goto eD
	}
	if 1073741823 < aS {
		goto bQ
	}
	ka = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ka
	if ka != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bQ:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[62])))
	ah = Fn4662(m, rV)
	a = m.M
	if ah == 0 {
		goto bj
	}
	rW = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[63])))
	rX = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(rX)+72))
	if kc == 0 {
		goto eE
	}
	rY = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, ah, kb)
	a = m.M
	T = rY
eF:
	if T == 0 {
		lZ = ah
		goto bi
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bR
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[80])))
	ca = Fn4662(m, r1)
	a = m.M
	if ca != 0 {
		goto eG
	}
	cb = 0
	cQ = 329
	cR = cb
	cS = cb
	cT = cb
	cU = cb
	cV = cb
	cW = f
	cX = T
	goto g
ez:
	fg = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < jX {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = jX + 1
eH:
	jY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < jY {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = jY + 1
eI:
	jZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jZ {
		goto bS
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j0
	if j0 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bS:
	fi = fh
	j1 = b + 176
	b8 = fg
	j2 = 3
	goto eA
eB:
	j7 = 0
	j8 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if j7 <= j8 {
		j9 = j8
		goto eC
	}
	b9 = 0
	au = o
	av = 329
	aw = j7
	ax = b9
	ay = b9
	az = f
	aA = b9
	aB = b9
	aC = b9
	goto c
d:
	kp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kp {
		goto bT
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kq
	if kq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bT:
	r4 = m.G12
	if d == r4 {
		goto bU
	}
	r5 = m.G11
	if d == r5 {
		goto bU
	}
	r6 = m.G5
	if d != r6 {
		goto eJ
	}
bU:
	r7 = m.G12
	kt = base.B2i32(d == r7)
eK:
	if kt == 0 {
		goto eL
	}
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[64])))
	aj = Fn4662(m, r9)
	a = m.M
	if aj != 0 {
		goto eM
	}
	cp = d
	cq = 331
	cr = dE
	goto j
bV:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	d = fm
	goto d
eE:
	rZ = m.Env.PyObject_GetAttr(m, ah, kb)
	a = m.M
	T = rZ
	goto eF
eD:
	if 1073741823 < aS {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + 1
	if aS == 1073741823 {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS == 0 {
		fm = o
		goto bV
	}
	d = o
	goto d
eG:
	r2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r3 = m.G22
	if r2 == r3 {
		goto eN
	}
	cc = T
	kj = a2
	fl = 0
	kk = -2147483646
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ca
	ai = Fn4668(m, cc, kj, kk)
	a = m.M
	Fn4641(m, fl)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kl {
		goto bW
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = km
	if km != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bW:
	kn = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kn {
		goto bX
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ko
	if ko != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if ai != 0 {
		goto eP
	}
	fL = 0
	fM = 329
	goto ae
eN:
	fj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < kf {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = kf + 1
eQ:
	kg = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kg {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = kg + 1
eR:
	kh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kh {
		goto bY
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ki
	if ki != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bY:
	cc = fj
	kj = b + 176
	fl = fk
	kk = 3
	goto eO
eP:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		d = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd + 1
	if cd == 1073741823 {
		d = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cd
	if cd != 0 {
		d = ai
		goto d
	}
	fm = ai
	goto bV
eJ:
	kr = 0
	ks = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if kr <= ks {
		kt = ks
		goto eK
	}
	ep = kr
	eq = d
	er = 330
	goto t
eL:
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[62])))
	al = Fn4662(m, sg)
	a = m.M
	if al != 0 {
		goto eS
	}
	cp = d
	cq = 333
	cr = dE
	goto j
eM:
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ku {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ku + 1
eT:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[74])))
	N = m.Env.PyObject_VectorcallMethod(m, sb, b+176, int32(-2147483647), ce)
	a = m.M
	Fn4641(m, d)
	a = m.M
	kv = 331
	if N == ce {
		lW = kv
		lX = ce
		lY = aj
		goto bk
	}
	sc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sd = m.G32
	if sc != sd {
		goto eU
	}
	kw = *(*int32)(unsafe.Add(a, uint32(N)))
	if kw <= 1073741823 {
		goto eV
	}
	ak = N
al:
	kB = Fn4714(m, aj, ak)
	a = m.M
	if kB != 0 {
		goto eW
	}
	cf = 0
	gi = 331
	gj = cf
	gk = cf
	gl = aj
	gm = cf
	gn = cf
	gp = cf
	gq = d
	gr = ak
	goto U
bZ:
	if 1073741823 < fn {
		ak = dF
		goto al
	}
	kA = fn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kA
	if kA != 0 {
		ak = dF
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ak = dF
	goto al
eU:
	ky = m.Env.PySequence_Tuple(m, N)
	a = m.M
	if ky != 0 {
		goto eX
	}
	kz = 0
	lP = N
	lQ = kv
	lR = ce
	lS = aj
	lT = d
	lU = kz
	lV = kz
	goto bl
eV:
	kx = kw + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = kx
	fn = kx
	dF = N
	goto bZ
eX:
	se = *(*int32)(unsafe.Add(a, uint32(N)))
	fn = se
	dF = ky
	goto bZ
eW:
	kC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kC {
		goto b0
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kD
	if kD != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	kE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kE {
		goto b1
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kF
	if kF != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	dG = 0
	Fn4641(m, dG)
	a = m.M
	lK = dG
	lL = d
	lM = kB
	lN = dG
	lO = dG
	goto bm
eS:
	sh = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[63])))
	si = *(*int32)(unsafe.Add(a, uint32(al)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if kH == 0 {
		goto eY
	}
	sj = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, al, kG)
	a = m.M
	U = sj
eZ:
	if U == 0 {
		lJ = al
		goto bn
	}
	kI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kI {
		goto b2
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kJ
	if kJ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
b2:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[81])))
	cg = Fn4662(m, sm)
	a = m.M
	if cg != 0 {
		goto eq
	}
	fo = 0
	kK = fo
	kL = d
	kM = 333
	kN = U
	kO = fo
	kP = fo
	goto ep
eY:
	sk = m.Env.PyObject_GetAttr(m, al, kG)
	a = m.M
	U = sk
	goto eZ
er:
	fp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kR {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kR + 1
e0:
	kS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kS {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kS + 1
e1:
	kT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kT {
		goto b3
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kU
	if kU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b3:
	fr = fq
	kV = b + 176
	ch = fp
	kW = 3
	goto es
et:
	k2 = 0
	k3 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if k2 <= k3 {
		k5 = k3
		goto eu
	}
	k4 = 0
	f6 = k2
	f7 = d
	f8 = 333
	f9 = k4
	ga = k4
	gb = p
	goto aT
e:
	ll = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ll {
		goto b4
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lm
	if lm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b4:
	sD = m.G12
	if h == sD {
		goto b5
	}
	sE = m.G11
	if h == sE {
		goto b5
	}
	sF = m.G5
	if h != sF {
		goto e2
	}
b5:
	sG = m.G12
	lp = base.B2i32(h == sG)
e3:
	if lp == 0 {
		goto e4
	}
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[82])))
	ao = Fn4662(m, sI)
	a = m.M
	if ao != 0 {
		goto e5
	}
	fz = 0
	fA = 335
	fB = ci
b6:
	aX = fz
	aY = h
	aZ = fA
	a0 = 0
	a1 = fB
	goto f
b7:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	h = fv
	goto e
ew:
	sy = m.Env.PyObject_GetAttr(m, am, k7)
	a = m.M
	V = sy
	goto ex
ev:
	if 1073741823 < aT {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
	if aT == 1073741823 {
		h = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT == 0 {
		fv = p
		goto b7
	}
	h = p
	goto e
ey:
	sB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sC = m.G22
	if sB == sC {
		goto e6
	}
	fu = 0
	ck = V
	lf = a2
	lg = -2147483646
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	an = Fn4668(m, ck, lf, lg)
	a = m.M
	Fn4641(m, fu)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lh {
		goto b8
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = li
	if li != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b8:
	lj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lj {
		goto b9
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lk
	if lk != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
b9:
	if an != 0 {
		goto e8
	}
	o7 = d
	o8 = 333
	goto cp
e6:
	fs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(V)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lb {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lb + 1
e9:
	lc = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < lc {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = lc + 1
fa:
	ld = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ld {
		goto ca
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = le
	if le != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ca:
	fu = ft
	ck = fs
	lf = b + 176
	lg = 3
	goto e7
e8:
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cl {
		h = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cl + 1
	if cl == 1073741823 {
		h = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cl
	if cl != 0 {
		h = an
		goto e
	}
	fv = an
	goto b7
cb:
	fz = lG
	fA = lH
	fB = 0
	goto b6
e2:
	ln = 0
	lo = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ln <= lo {
		lp = lo
		goto e3
	}
	lG = ln
	lH = 334
	goto cb
e4:
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[83])))
	bb = Fn4662(m, sP)
	a = m.M
	if bb != 0 {
		goto fb
	}
	fz = 0
	fA = 337
	fB = ci
	goto b6
e5:
	lq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lq {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lq + 1
fc:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[74])))
	O = m.Env.PyObject_VectorcallMethod(m, sK, b+176, int32(-2147483647), fw)
	a = m.M
	Fn4641(m, h)
	a = m.M
	if O == 0 {
		lr = 0
		dL = ao
		dM = 335
		dN = lr
		dO = lr
		dP = h
		dQ = fw
		goto J
	}
	sL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	sM = m.G32
	if sL != sM {
		goto fd
	}
	ls = *(*int32)(unsafe.Add(a, uint32(O)))
	if ls <= 1073741823 {
		goto fe
	}
	ap = O
am:
	lw = Fn4714(m, ao, ap)
	a = m.M
	if lw != 0 {
		goto ff
	}
	fy = 0
	lP = ao
	lQ = 335
	lR = fy
	lS = ap
	lT = h
	lU = fy
	lV = fy
	goto bl
cc:
	if 1073741823 < fx {
		ap = dH
		goto am
	}
	lv = fx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lv
	if lv != 0 {
		ap = dH
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ap = dH
	goto am
fd:
	lu = m.Env.PySequence_Tuple(m, O)
	a = m.M
	if lu != 0 {
		goto fg
	}
	cm = 0
	l3 = ao
	l4 = 335
	l5 = cm
	l6 = cm
	l7 = cm
	l8 = cm
	l9 = cm
	ma = h
	mb = O
	goto bg
fe:
	lt = ls + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = lt
	dH = O
	fx = lt
	goto cc
fg:
	sN = *(*int32)(unsafe.Add(a, uint32(O)))
	dH = lu
	fx = sN
	goto cc
ff:
	lx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lx {
		goto cd
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ly
	if ly != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	lz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lz {
		goto ce
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lA
	if lA != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	dI = 0
	Fn4641(m, dI)
	a = m.M
	lK = dI
	lL = h
	lM = lw
	lN = dI
	lO = dI
	goto bm
fb:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[84])))
	cn = Fn4714(m, bb, sR)
	a = m.M
	if cn == 0 {
		co = 0
		cQ = 337
		cR = co
		cS = co
		cT = co
		cU = co
		cV = co
		cW = h
		cX = bb
		goto g
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lB {
		goto cf
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lC
	if lC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cf:
	dJ = 0
	Fn4713(m, cn, dJ, dJ, dJ)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(lD <= 1073741823) {
		lG = dJ
		lH = 337
		goto cb
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lE
	lF = 337
	L = 0
	if lE == L {
		eh = L
		ei = h
		ej = lF
		ek = L
		el = cn
		em = L
		en = L
		eo = L
		goto l
	}
	r = L
	s = b
	t = L
	u = h
	v = e
	w = lF
	x = L
	y = L
	z = L
	A = L
	goto a
dK:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[67])))
	aq = Fn4847(m, bd, sW, 255)
	a = m.M
	if aq != 0 {
		goto dH
	}
	l3 = 0
	l4 = 324
	l5 = ac
	l6 = q
	l7 = n
	l8 = ad
	l9 = ab
	ma = f
	mb = bd
	goto bg
dI:
	tU = m.Env.PyFloat_AsDouble(m, aq)
	a = m.M
	gv = tU
	goto dJ
bf:
	mg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mg {
		goto cg
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mh
	if mh != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cg:
	mi = m.Env.PyFloat_FromDouble(m, gv)
	a = m.M
	if mi != 0 {
		be = mi
		goto ah
	}
	cu = 0
	cv = 324
	goto i
dE:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	mn = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mn {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = mn + 1
fh:
	mo = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mo {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mo + 1
fi:
	mp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mp {
		goto ch
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mq
	if mq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ch:
	ct = fE
	mr = b + 176
	fG = fF
	ms = 5
	goto dF
dn:
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mN
	mO = 312
	aV = 0
	if mN != 0 {
		r = aV
		s = b
		t = aV
		u = c
		v = e
		w = mO
		x = j
		y = g
		z = aV
		A = aV
		goto a
	}
	eh = aV
	ei = c
	ej = mO
	ek = j
	el = cx
	em = g
	en = aV
	eo = aV
	goto l
dl:
	fV = 0
	mQ = 312
	if cy < fV {
		gc = mQ
		gd = fV
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	mR = m.G1
	if cy == 1 {
		goto fj
	}
	mS = 21106
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mR + mS
	tn = m.G26
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, mR+41674, b+96)
	a = m.M
	gc = mQ
	gd = fV
	goto X
fj:
	mS = 104795
	goto fk
dg:
	ts = m.G1
	bg = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bg == 0 {
		f3 = 1
		f4 = m3
		f5 = ts + 104795
		goto Y
	}
	tt = m.G1
	cC = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cC == 0 {
		f3 = 2
		f4 = bg
		f5 = tt + 21106
		goto Y
	}
	m4 = 0
	tu = m.T0[dW].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	tv = Fn4827(m, tu, 3)
	a = m.M
	if !(m4 <= tv) {
		m5 = 0
		bj = bf
		bk = 312
		bl = m4
		bm = j
		bn = cC
		bo = g
		bp = m5
		bq = m5
		br = I
		bs = c
		bt = bg
		goto r
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < m6 {
		B = bf
		C = cC
		D = bg
		goto h
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = m7
	if m7 != 0 {
		B = bf
		C = cC
		D = bg
		goto h
	}
	m8 = bf
	m9 = I
	na = cC
	nb = bg
	goto aX
db:
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if nc <= nd {
		ne = nd
		goto dc
	}
	r = B
	s = b
	t = nc
	u = c
	v = e
	w = 313
	x = j
	y = g
	z = C
	A = D
	goto a
an:
	nr = 317
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[64])))
	at = Fn4662(m, tL)
	a = m.M
	if at == 0 {
		r = B
		s = b
		t = bi
		u = c
		v = e
		w = nr
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	tM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tN = m.G22
	if tM == tN {
		goto fl
	}
	nw = -2147483644
	nx = es
	f2 = 0
	cE = at
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f2
	ny = Fn4668(m, cE, nx, nw)
	a = m.M
	Fn4641(m, f2)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nz {
		goto ci
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = nA
	if nA != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ci:
	if ny == 0 {
		r = B
		s = b
		t = bi
		u = c
		v = e
		w = nr
		x = j
		y = g
		z = C
		A = D
		goto a
	}
	Fn4641(m, 0)
	a = m.M
	aD = B
	dg = b
	aE = bi
	aF = c
	aG = e
	dh = ny
	aH = j
	aI = g
	aJ = C
	aK = D
	goto k
dd:
	no = m.G5
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < np {
		bi = no
		goto an
	}
	nq = m.G5
	*(*int32)(unsafe.Add(a, uint32(nq))) = np + 1
	bi = nq
	goto an
de:
	nj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nj {
		goto cj
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nk
	if nk != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cj:
	tH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	tI = m.G23
	if tH != tI {
		goto fn
	}
	tV = *(*float64)(unsafe.Add(a, uint32(as)+8))
	gw = tV
fo:
	if base.F64_ne(gw, float64(-1)) != 0 {
		goto ck
	}
	tJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if tJ == 0 {
		goto ck
	}
	gi = 314
	gj = B
	gk = j
	gl = 0
	gm = g
	gn = D
	gp = C
	gq = c
	gr = as
	goto U
fn:
	tW = m.Env.PyFloat_AsDouble(m, as)
	a = m.M
	gw = tW
	goto fo
ck:
	nl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nl {
		goto cl
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nm
	if nm != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cl:
	nn = m.Env.PyFloat_FromDouble(m, gw)
	a = m.M
	if nn != 0 {
		bi = nn
		goto an
	}
	r = B
	s = b
	t = 0
	u = c
	v = e
	w = 314
	x = j
	y = g
	z = C
	A = D
	goto a
fl:
	f0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ns {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = ns + 1
fp:
	nt = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nt {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = nt + 1
fq:
	nu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nu {
		goto cm
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nv
	if nv != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cm:
	nw = 5
	nx = b + 176
	f2 = f1
	cE = f0
	goto fm
c9:
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = n5
	if n5 != 0 {
		cY = cG
		cZ = cH
		c0 = cF
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = cO
		c5 = cI
		c6 = cN
		c7 = cM
		goto q
	}
	og = cF
	oh = cG
	oi = cH
	oj = cJ
	ok = cK
	ol = cL
	om = cM
	on = cN
	oo = cI
	op = cO
	oq = cP
	goto aN
c8:
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = of
	if of != 0 {
		cY = bj
		cZ = bk
		c0 = bl
		c1 = bm
		c2 = bn
		c3 = bo
		c4 = bs
		c5 = br
		c6 = bq
		c7 = bp
		goto q
	}
	og = bl
	oh = bj
	oi = bk
	oj = bm
	ok = bn
	ol = bo
	om = bp
	on = bq
	oo = br
	op = bs
	oq = bt
	goto aN
}
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var op, b, oq, dQ, gf, or, os, E, ot, dR, gg, ou, ov, F, ow, ox int32
	var oy, oz, gh, gi, gj, gk, dS, gl, gm, dT, gn, gp, gq, gr, oA, e int32
	var oB, oC, oD, oE, oF, G, gs, b4, oG, oH, oI, oJ, gt, gu, b5, oK int32
	var oL, oM, dU, dV, dW, gv, gw, gx, gy, oN, ae, gz, c, gA, gB, gC int32
	var oO, oP, dX, b6, dY, a2, gD, gE, gF, gG, dZ, gH, gI, d0, gJ, oQ int32
	var b7, b8, gK, gL, af, bj, gM, f, gN, gO, gP, gQ, oR, gR, gS, d1 int32
	var b9, gT, d, gU, gV, bk, oS, oT, oU, oV, gW, gX, oW, oX, oY, oZ int32
	var gY, gZ, o0, o1, o2, ca, o3, o4, g0, o5, d2, o6, cb, g1, g2, o7 int32
	var o8, o9, g3, g4, a3, d3, p, pa, d4, g5, pb, pc, g6, pd, d5, g7 int32
	var pe, pf, g8, g9, a4, pg, ha, ph, pi, d6, hb, pj, pk, pl, pm, d7 int32
	var hc, q, hd, he, hf, hg, d8, pn, hh, hi, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, cc, hj, hk, hl, hm, pz, d9, cd, hn, H, ho int32
	var pA, pB, ea, pC, hp, z, hq, hr, pD, pE, pF, pG, hs, ht, hu, hv int32
	var pH, eb, pI, bl, hw, hx, pJ, pK, pL, hy, V, ec, ed, pM, ee, hz int32
	var pN, pO, pP, ef, hA, pQ, eg, hB, pR, pS, pT, bm, hC, hD, pU, hE int32
	var pV, pW, hF, hG, pX, pY, pZ, p0, eh, hH, A, hI, hJ, ei, hK, hL int32
	var ej, p1, hM, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, ce, cf int32
	var qd, ek, hN, qe, qf, hO, hP, el, hQ, qg, qh, qi, hR, hS, em, hT int32
	var hU, W, hV, qj, qk, ql, hW, cg, bn, qm, qn, qo, ag, hX, qp, qq int32
	var hY, hZ, ch, h0, h1, aq, ci, h2, qr, h3, bo, h4, h5, qs, h6, h7 int32
	var en, h8, h9, ia, eo, ep, eq, ib, ic, qt, er, qu, bp, id, ie, qv int32
	var qw, qx, ig, X, qy, qz, es, et, ih, ii, ij, ik, bq, a5, il, im int32
	var in, qA, qB, r, io, ip, iq, ir, eu, cj, ev, qC, is, it, qD, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, ck, qO, cl, ew, iu, ah, qP int32
	var qQ, cm, ex, iv, iw, qR, ey, ix, qS, qT, l, qU, qV, qW, cn, iy int32
	var iz, qX, qY, Y, ez, iA, iB, iC, iD, co, iE, qZ, q0, iF, iG, eA int32
	var iH, cp, eB, q1, ar, br, Z, bs, q2, iI, bt, iJ, iK, ai, k, iL int32
	var q3, q4, q5, iM, iN, q6, bu, q7, q8, q9, iO, iP, iQ, ra, eC, rb int32
	var bv, iR, iS, rc, rd, re, iT, s, eD, aa, t, rf, eE, iU, rg, rh int32
	var iV, iW, iX, ri, iY, rj, rk, iZ, eF, rl, eG, i0, u, i1, i2, i3 int32
	var i4, eH, rm, i5, i6, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx int32
	var cq, i7, ry, eI, cr, i8, h, i9, rz, eJ, rA, bw, ja, jb, rB, rC int32
	var rD, jc, n, jd, eK, v, rE, eL, je, rF, rG, jf, rH, eM, jg, rI int32
	var rJ, jh, rK, ji, rL, rM, jj, eN, rN, jk, w, jl, jm, jn, jo, eO int32
	var rO, jp, jq, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, cs, r0 int32
	var ct, eP, jr, I, js, jt, r1, ju, r2, r3, jv, jw, jx, jy, jz, as int32
	var jA, jB, jC, jD, bx, r4, eQ, r5, eR, jE, jF, cu, jG, by, bz, jH int32
	var jI, jJ, bA, cv, jK, jL, eS, bB, jM, jN, r6, eT, jO, r7, r8, r9 int32
	var jP, jQ, sa, eU, jR, bC, jS, jT, eV, C, eW, eX, jU, jV, sb, cw int32
	var jW, sc, sd, jX, se, sf, sg, sh, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, cx, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var si, sj, sk, eY, eZ, e0, e1, cy, cz, cA, kl, km, kn, ko, e2, bD int32
	var bE, bF, bG, at, au, av, aw, ab, ax, kp, kq, bH, kr, ks, kt, bI int32
	var bJ, ku, kv, sl, e3, sm, bK, kw, kx, sn, so, sp, ky, ac, sq, sr int32
	var e4, e5, kz, kA, kB, kC, bL, a6, kD, kE, kF, ss, st, x, kG, kH int32
	var kI, kJ, e6, e7, e8, su, kK, kL, sv, sw, sx, sy, sz, sA, sB, sC int32
	var sD, sE, sF, cB, sG, cC, e9, kM, aj, sH, sI, cD, kN, kO, sJ, fa int32
	var kP, sK, sL, g, kQ, kR, sM, fb, sN, bM, kS, kT, sO, sP, sQ, kU int32
	var ad, sR, sS, fc, fd, kV, kW, kX, kY, bN, a7, kZ, k0, k1, sT, sU int32
	var sV, k2, k3, k4, k5, k6, k7, ak, fe, sW, k8, sX, sY, sZ, s0, s1 int32
	var s2, s3, s4, s5, s6, s7, s8, bO, a8, ff, k9, la, lb, s9, ta, lc int32
	var fg, fh, fi, fj, fk, fl, ld, le, i, lf, lg, tb, fm, tc, cE, lh int32
	var li, td, te, tf, lj, lk, bP, fn, D, tg, fo, ll, th, ti, lm, tj int32
	var fp, ln, tk, tl, lo, lp, fq, tm, lq, tn, to, lr, ls, fr, lt, tp int32
	var tq, tr, ts, fs, lu, y, ft, lv, lw, lx, ly, fu, tt, lz, lA, tu int32
	var tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, cF, tF, cG, fv, lB, J int32
	var lC, tG, tH, lD, tI, lE, o, lF, lG, lH, tJ, tK, tL, lI, lJ, lK int32
	var lL, tM, fw, tN, bQ, lM, lN, tO, tP, tQ, lO, K, fx, fy, tR, fz int32
	var lP, tS, tT, tU, fA, lQ, tV, fB, lR, tW, tX, tY, bR, lS, lT, tZ int32
	var lU, t0, t1, fC, lV, t2, t3, t4, t5, fD, lW, B, lX, lY, fE, lZ int32
	var l3, fF, t6, l4, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, cH int32
	var ui, fG, l5, uj, uk, l6, l7, fH, l8, ul, um, un, l9, ma, fI, mb int32
	var mc, L, uo, up, uq, N, md, me, ur, us, mf, ut, uu, mg, mh, mi int32
	var mj, mk, cI, ml, mm, uv, uw, ux, al, mn, mo, mp, cJ, mq, mr, ay int32
	var ms, uy, mt, mu, mv, mw, mx, my, fJ, mz, mA, j, O, P, Q, R int32
	var S, T, cK, a9, mB, mC, cL, mD, uz, uA, fK, mE, mF, cM, uB, uC int32
	var fL, mG, uD, uE, uF, U, mH, uG, cN, mI, uH, uI, mJ, uJ, uK, mK int32
	var mL, mM, mN, mO, cO, fM, mP, mQ, mR, mS, fN, fO, fP, fQ, cP, cQ int32
	var cR, cS, cT, cU, cV, mT, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var mU, mV, mW, mX, mY, mZ, m0, m1, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, c6, ba, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, nc, nd, bb, bc, bd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, fR int32
	var fS, fT, fU, fV, fW, fX, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC int32
	var fY, dk, dl, am, an, ao, ap, nD, fZ, f0, f1, f2, f3, f4, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, nE, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, f5, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, be, bf, bg, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, bh, bi, dB, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int32
	var n3, n4, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, n5, n6, dO, dP, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, n7, n8, n9, oa, ob, oc, od, oe, of int32
	var og, oh, oi, oj, ok, ol, om, on, oo int32
	_ = sh
	op = m.G0
	b = op - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	oq = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[85])))
	gf = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gf {
		E = dQ
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gf + 1
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[85])))
	E = os
cc:
	ot = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[86])))
	gg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gg {
		F = dR
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gg + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[86])))
	F = ov
cd:
	ow = m.G12
	if l2 == ow {
		goto al
	}
	ox = m.G11
	if l2 == ox {
		goto al
	}
	oy = m.G5
	if l2 != oy {
		goto ce
	}
al:
	oz = m.G12
	gj = base.B2i32(l2 == oz)
cf:
	if gj == 0 {
		goto cg
	}
	gk = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[87])))
	gl = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= gl {
		e = dS
		goto am
	}
	gp = gl
	gq = gk + 840900
	gr = dS
ch:
	*(*int32)(unsafe.Add(a, uint32(gr))) = gp + 1
	oA = *(*int32)(unsafe.Add(a, uint32(gq)))
	e = oA
am:
	oB = m.G5
	if l0 != oB {
		goto an
	}
	oC = m.G5
	if l1 != oC {
		goto an
	}
	oD = m.G5
	if e != oD {
		G = e
		goto ci
	}
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[88])))
	G = oF
ci:
	gs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gs {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gs + 1
cj:
	b4 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	gt = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	gu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	b5 = 7
	oK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dU = 25
	dV = 31
	dW = 2
	gv = *(*int32)(unsafe.Add(a, uint32(G)+16))
	gw = Fn5688(m, b+48, b5, oK+oL+oM+16, gu<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gu)>>(uint(dW)%32))&b5|(gt<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gt)>>(uint(dW)%32))&b5)|(gv<<(uint(dU)%32)>>(uint(dV)%32)+int32(uint32(gv)>>(uint(dW)%32))&b5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gw
	if gw != 0 {
		goto ck
	}
	hj = G
	hk = 2881
	hl = 0
cl:
	hm = 0
	mX = hj
	mY = hk
	mZ = hl
	m0 = hm
	m1 = hm
cm:
	cW = 0
	cX = mX
	cY = mY
	cZ = mZ
	c0 = m0
	c1 = m1
	c2 = cW
	c3 = cW
	c4 = cW
	c5 = cW
r:
	m2 = cX
	m3 = 0
	m4 = cY
	m5 = cZ
	m6 = c0
	m7 = c1
	m8 = c2
	m9 = c3
	na = c4
	nb = c5
cn:
	c6 = 0
	ba = m2
	c7 = c6
	c8 = m3
	c9 = c6
	da = m4
	db = m5
	dc = m6
	dd = m7
	de = m8
	df = m9
	dg = na
	dh = nb
	di = c6
	dj = c6
s:
	nc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nc {
		goto ao
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nd
	if nd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	be = c7
	bf = c8
	bg = c9
	f6 = e
	f7 = da
	f8 = db
	f9 = dc
	ga = dd
	gb = de
	gc = df
	gd = dg
	ge = dh
	bh = di
	bi = dj
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dB == 0 {
		goto t
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nS {
		goto t
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nT
	if nT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
t:
	if bh == 0 {
		goto u
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nU {
		goto u
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nV
	if nV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
u:
	if be == 0 {
		goto v
	}
	nW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nW {
		goto v
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nX
	if nX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
v:
	if bg == 0 {
		goto w
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nY {
		goto w
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nZ
	if nZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if bi == 0 {
		goto x
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < n0 {
		goto x
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = n1
	if n1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < n2 {
		goto y
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n3
	if n3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	n4 = m.G1
	Fn5516(m, n4+36926, f7, n4+2659)
	a = m.M
	bS = b
	bT = E
	bU = 0
	bV = F
	bW = f6
	bX = f8
	bY = f9
	bZ = ga
	b0 = gb
	b1 = gc
	b2 = gd
	b3 = ge
z:
	if bT == 0 {
		dO = bS
		dP = bU
		aT = bV
		aU = bW
		aV = bX
		aW = bY
		aX = bZ
		aY = b0
		aZ = b1
		a0 = b2
		a1 = b3
		goto A
	}
	dC = bS
	dD = bT
	dE = bU
	dF = bV
	dG = bW
	dH = bX
	dI = bY
	dJ = bZ
	dK = b0
	dL = b1
	dM = b2
	dN = b3
co:
	n5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n5 {
		dO = dC
		dP = dE
		aT = dF
		aU = dG
		aV = dH
		aW = dI
		aX = dJ
		aY = dK
		aZ = dL
		a0 = dM
		a1 = dN
		goto A
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n6
	if n6 != 0 {
		dO = dC
		dP = dE
		aT = dF
		aU = dG
		aV = dH
		aW = dI
		aX = dJ
		aY = dK
		aZ = dL
		a0 = dM
		a1 = dN
		goto A
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	dO = dC
	dP = dE
	aT = dF
	aU = dG
	aV = dH
	aW = dI
	aX = dJ
	aY = dK
	aZ = dL
	a0 = dM
	a1 = dN
A:
	if aT == 0 {
		goto B
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < n7 {
		goto B
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = n8
	if n8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if aU == 0 {
		goto C
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < n9 {
		goto C
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oa
	if oa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if aV == 0 {
		goto D
	}
	ob = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ob {
		goto D
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = oc
	if oc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	if aW == 0 {
		goto E
	}
	od = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < od {
		goto E
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oe
	if oe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
E:
	if aX == 0 {
		goto F
	}
	of = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < of {
		goto F
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = og
	if og != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < oh {
		goto G
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oi
	if oi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if aZ == 0 {
		goto H
	}
	oj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < oj {
		goto H
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ok
	if ok != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
H:
	if a0 == 0 {
		goto I
	}
	ol = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ol {
		goto I
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = om
	if om != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	on = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < on {
		goto J
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oo
	if oo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	m.G0 = dO + 80
	return dP
aq:
	be = nF
	bf = nG
	bg = nH
	f6 = nI
	f7 = nJ
	f8 = nK
	f9 = nL
	ga = nM
	gb = nN
	gc = nO
	gd = nP
	ge = nQ
	bh = 0
	bi = nR
	goto ap
b:
	f5 = 0
	nF = f5
	nG = aJ
	nH = f5
	nI = aK
	nJ = aL
	nK = aM
	nL = aN
	nM = aO
	nN = aP
	nO = aQ
	nP = aR
	nQ = aS
	nR = f5
	goto aq
k:
	nE = 0
	aJ = nE
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = dz
	aR = dA
	aS = nE
	goto b
l:
	dt = dm
	du = dn
	dv = do
	dw = dp
	dx = dq
	dy = dr
	dz = ds
	dA = 0
	goto k
K:
	dm = fZ
	dn = f0
	do = f1
	dp = f2
	dq = f3
	dr = f4
	ds = 0
	goto l
a:
	nD = 0
	fZ = am
	f0 = an
	f1 = ao
	f2 = ap
	f3 = nD
	f4 = nD
	goto K
m:
	am = e
	an = dk
	ao = c
	ap = dl
	goto a
ar:
	fY = 0
	be = fY
	bf = nu
	bg = fY
	f6 = e
	f7 = nv
	f8 = c
	f9 = nw
	ga = nx
	gb = ny
	gc = nz
	gd = nA
	ge = nB
	bh = nC
	bi = fY
	goto ap
L:
	nt = 0
	nu = nt
	nv = fR
	nw = fS
	nx = fT
	ny = fU
	nz = fV
	nA = fW
	nB = nt
	nC = fX
	goto ar
as:
	fR = nn
	fS = no
	fT = np
	fU = nq
	fV = nr
	fW = 0
	fX = ns
	goto L
at:
	nn = ni
	no = nj
	np = nk
	nq = nl
	nr = 0
	ns = nm
	goto as
au:
	ni = ne
	nj = nf
	nk = ng
	nl = 0
	nm = nh
	goto at
f:
	ne = bb
	nf = bc
	ng = 0
	nh = bd
	goto au
av:
	fZ = e
	f0 = mV
	f1 = c
	f2 = f
	f3 = d
	f4 = mW
	goto K
aw:
	mV = 2888
	mW = 0
	goto av
ax:
	dm = e
	dn = 2889
	do = c
	dp = f
	dq = d
	dr = g
	ds = 0
	goto l
ay:
	dm = e
	dn = k6
	do = c
	dp = f
	dq = d
	dr = g
	ds = k7
	goto l
c:
	mU = 0
	nF = az
	nG = aA
	nH = mU
	nI = e
	nJ = aB
	nK = aC
	nL = aD
	nM = aE
	nN = aF
	nO = aG
	nP = aH
	nQ = aI
	nR = mU
	goto aq
n:
	mT = 0
	az = cP
	aA = mT
	aB = cQ
	aC = c
	aD = cR
	aE = cS
	aF = cT
	aG = cU
	aH = cV
	aI = mT
	goto c
M:
	cP = D
	cQ = bP
	cR = f
	cS = d
	cT = g
	cU = i
	cV = fQ
	goto n
N:
	aJ = 0
	aK = e
	aL = fO
	aM = c
	aN = f
	aO = d
	aP = g
	aQ = i
	aR = o
	aS = fP
	goto b
az:
	fO = 2891
	fP = 0
	goto N
aA:
	az = K
	aA = lD
	aB = fy
	aC = c
	aD = f
	aE = d
	aF = g
	aG = i
	aH = o
	aI = 0
	goto c
O:
	az = K
	aA = 0
	aB = fy
	aC = c
	aD = f
	aE = d
	aF = g
	aG = i
	aH = o
	aI = fN
	goto c
o:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cK
	a9 = m.Env.PyUnicode_Concat(m, E, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	mB = 2908
	if a9 == cK {
		aJ = cK
		aK = e
		aL = mB
		aM = j
		aN = O
		aO = P
		aP = Q
		aQ = R
		aR = S
		aS = T
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mC <= cL {
		goto aB
	}
	if cL <= mC>>1 {
		goto aB
	}
	mD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = mD + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cL + 1
	uz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(uz+cL<<2))) = a9
aC:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mE = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mE {
		goto aD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = mF
	if mF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
aD:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[93])))
	fL = m.Env.PyUnicode_Join(m, uC, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	mG = 2909
	if fL == cM {
		aJ = cM
		aK = e
		aL = mG
		aM = j
		aN = O
		aO = P
		aP = Q
		aQ = R
		aR = S
		aS = T
		goto b
	}
	uD = m.G5
	if e != uD {
		U = e
		goto cq
	}
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[88])))
	U = uF
cq:
	mH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mH {
		cN = fL
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = mH + 1
	uG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cN = uG
cr:
	mI = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = uI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN
	mJ = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	uJ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	uK = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	mL = 25
	mM = 31
	mN = 2
	mO = 7
	cO = Fn5688(m, b+16, 4, uJ+uK+11, mK<<(uint(mL)%32)>>(uint(mM)%32)+int32(uint32(mK)>>(uint(mN)%32))&mO|(mJ<<(uint(mL)%32)>>(uint(mM)%32)+int32(uint32(mJ)>>(uint(mN)%32))&mO))
	a = m.M
	if cO == 0 {
		az = U
		aA = cM
		aB = mG
		aC = j
		aD = O
		aE = P
		aF = Q
		aG = R
		aH = S
		aI = T
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mP = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mP {
		goto aE
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = mQ
	if mQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	mR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mR {
		bS = b
		bT = E
		bU = cO
		bV = F
		bW = e
		bX = j
		bY = O
		bZ = P
		b0 = Q
		b1 = R
		b2 = S
		b3 = T
		goto z
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mS
	if mS != 0 {
		bS = b
		bT = E
		bU = cO
		bV = F
		bW = e
		bX = j
		bY = O
		bZ = P
		b0 = Q
		b1 = R
		b2 = S
		b3 = T
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bS = b
	bT = E
	bU = cO
	bV = F
	bW = e
	bX = j
	bY = O
	bZ = P
	b0 = Q
	b1 = R
	b2 = S
	b3 = T
	goto z
cs:
	ld = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ld {
		goto aF
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = le
	if le != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aF:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lf
	lg = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[94])))
	fm = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[95])))
	tc = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, tb, fm, tc)
	a = m.M
	if cE == lf {
		goto ct
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lh {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = lh + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
cv:
	bP = 2890
	fn = 0
	D = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if D == fn {
		lr = bP
		ls = fn
		goto aG
	}
	tg = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[96])))
	ll = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ll {
		lm = fo
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = ll + 1
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[96])))
	lm = ti
cw:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = lm
	tj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[97])))
	ln = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ln {
		lo = fp
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = ln + 1
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[97])))
	lo = tl
cx:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lp {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lp + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	fq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tm = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(tm)+64))
	if lq == 0 {
		goto cz
	}
	tn = m.G1
	to = m.Env.Py_EnterRecursiveCall(m, tn+8445)
	a = m.M
	if to == 0 {
		goto cA
	}
	fQ = fn
	goto M
P:
	cP = fg
	cQ = fh
	cR = fi
	cS = fj
	cT = fk
	cU = fl
	cV = 0
	goto n
aH:
	if ku == 0 {
		goto cB
	}
	kv = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[94])))
	e3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[95])))
	sm = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, sl, e3, sm)
	a = m.M
	if bK == 0 {
		goto cC
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kw {
		ac = bK
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = kw + 1
	ac = bK
aI:
	sq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	sr = m.G22
	if sq == sr {
		goto cD
	}
	bL = ac
	a6 = 0
	kD = b + 48 | 4
	kE = -2147483645
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	kF = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = st
	x = Fn5509(m, bL, kD, kE)
	a = m.M
	if a6 == 0 {
		goto Q
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kG {
		goto Q
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kH
	if kH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Q:
	kI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kI {
		goto aJ
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kJ
	if kJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aJ:
	e6 = 2888
	e7 = 0
	if x != 0 {
		goto cF
	}
	dm = e
	dn = e6
	do = c
	dp = f
	dq = d
	dr = 0
	ds = e7
	goto l
aK:
	am = e
	an = 2896
	ao = c
	ap = 0
	goto a
g:
	fZ = e
	f0 = bI
	f1 = c
	f2 = bJ
	f3 = 0
	f4 = l
	goto K
aL:
	ni = kr
	nj = ks
	nk = 0
	nl = l
	nm = kt
	goto at
d:
	kp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kp {
		goto aM
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kq
	if kq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	bH = 0
	ba = Z
	c7 = at
	c8 = au
	c9 = av
	da = aw
	db = c
	dc = 0
	dd = bH
	de = l
	df = bH
	dg = bH
	dh = bH
	di = bH
	dj = ax
	goto s
h:
	at = 0
	au = bD
	av = bE
	aw = bF
	ab = k
	ax = bG
	goto d
aN:
	e2 = 0
	bD = e2
	bE = e2
	bF = 2899
	bG = e2
	goto h
aO:
	ko = 0
	at = kl
	au = km
	av = ko
	aw = kn
	ab = k
	ax = ko
	goto d
p:
	at = cy
	au = cz
	av = cA
	aw = aa
	ab = k
	ax = 0
	goto d
R:
	at = eY
	au = eZ
	av = e0
	aw = aa
	ab = k
	ax = e1
	goto d
aP:
	si = m.G1
	sj = m.G18
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	m.Env.PyErr_SetString(m, sk, si+40250)
	a = m.M
	eY = kh
	eZ = ki
	e0 = kj
	e1 = kk
	goto R
aQ:
	kg = 0
	bD = kg
	bE = h
	bF = aa
	bG = kg
	goto h
aR:
	kf = 0
	j = ka
	O = kf
	P = kf
	Q = kb
	R = kc
	S = kd
	T = ke
	goto o
S:
	j9 = 0
	ka = cw
	kb = l
	kc = j9
	kd = j9
	ke = 0
	goto aR
aS:
	cx = 0
	ba = j0
	c7 = j1
	c8 = cx
	c9 = cx
	da = j2
	db = c
	dc = j3
	dd = j4
	de = j5
	df = j6
	dg = j7
	dh = j8
	di = cx
	dj = cx
	goto s
aT:
	if ib == 0 {
		goto cG
	}
	ic = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[94])))
	er = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[95])))
	qu = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, qt, er, qu)
	a = m.M
	if bp == 0 {
		goto cH
	}
	id = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < id {
		X = bp
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = id + 1
	X = bp
aU:
	qy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qz = m.G22
	if qy == qz {
		goto cI
	}
	bq = X
	a5 = 0
	il = b + 48 | 4
	im = -2147483645
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	in = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qB
	r = Fn5509(m, bq, il, im)
	a = m.M
	if a5 == 0 {
		goto T
	}
	io = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < io {
		goto T
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ip
	if ip != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
T:
	iq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iq {
		goto aV
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ir
	if ir != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aV:
	eu = 2896
	cj = 0
	if r == cj {
		dk = eu
		dl = cj
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qC = m.G25
	if ev != qC {
		goto cK
	}
	is = *(*int32)(unsafe.Add(a, uint32(r)))
	if is <= 1073741823 {
		goto cL
	}
	ah = r
U:
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[99])))
	cm = m.Env.PyUnicode_Concat(m, qQ, ah)
	a = m.M
	if cm != 0 {
		goto cM
	}
	ex = 0
	fg = ah
	fh = eu
	fi = cj
	fj = ex
	fk = ex
	fl = ex
	goto P
q:
	ho = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	ea = 0
	pC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(H)+16))
	z = Fn5688(m, b+48, 3, pC+4, hp<<25>>31+int32(uint32(hp)>>2)&7)
	a = m.M
	if z != 0 {
		goto cN
	}
	ne = a3
	nf = 0
	ng = ea
	nh = H
	goto au
aW:
	if 1073741823 < d9 {
		H = cd
		goto q
	}
	hn = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		H = cd
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	H = cd
	goto q
cO:
	pz = *(*int32)(unsafe.Add(a, uint32(q)))
	d9 = pz
	cd = cc
	goto aW
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	oO = m.G5
	if l0 == oO {
		goto aX
	}
	oP = m.G5
	if l1 == oP {
		goto aX
	}
	dX = Fn5852(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dX
	b6 = 2886
	if dX != 0 {
		goto cQ
	}
	am = e
	an = b6
	ao = c
	ap = 0
	goto a
aY:
	am = gA
	an = gB
	ao = gC
	ap = 0
	goto a
ce:
	gh = 0
	gi = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gh <= gi {
		gj = gi
		goto cf
	}
	gA = gh
	gB = 2879
	gC = 0
	goto aY
cg:
	gm = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[101])))
	gn = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < gn {
		e = dT
		goto am
	}
	gp = gn
	gq = gm + 839948
	gr = dT
	goto ch
an:
	gz = 0
	c = m.Env.PyList_New(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c != 0 {
		goto cP
	}
	gA = e
	gB = 2883
	gC = gz
	goto aY
ck:
	gx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gx {
		goto aZ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gy
	if gy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	dC = b
	dD = E
	dE = oN
	dF = F
	dG = e
	dH = ae
	dI = ae
	dJ = ae
	dK = ae
	dL = ae
	dM = ae
	dN = ae
	goto co
aX:
	oW = m.G5
	if l0 == oW {
		goto cR
	}
	oX = m.G12
	if l0 == oX {
		goto cS
	}
	oY = m.G11
	if l0 != oY {
		goto cT
	}
cS:
	oZ = m.G12
	ib = base.B2i32(l0 == oZ)
	goto aT
cQ:
	dY = 0
	a2 = m.Env.PyLong_FromLong(m, dY)
	a = m.M
	if a2 == dY {
		dk = b6
		dl = dY
		goto m
	}
	gD = 0
	gE = Fn5751(m, dX, a2)
	a = m.M
	if gE < gD {
		bb = b6
		bc = gD
		bd = a2
		goto f
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gF {
		goto a0
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG
	if gG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a0:
	if gE == 0 {
		goto cU
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gH {
		af = dZ
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gH + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = gI
	b8 = gI
cV:
	gK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gK {
		af = b7
		goto V
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gL
	if gL != 0 {
		af = b7
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	af = b7
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj + 1
	if bj == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bj
	if bj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	gM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gM {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gM + 1
cW:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gN + 1
cX:
	gO = 0
	gP = Fn5853(m, l1, l0)
	a = m.M
	if gO <= gP {
		goto cY
	}
	mX = l0
	mY = 2887
	mZ = c
	m0 = f
	m1 = gO
	goto cm
cU:
	d0 = 0
	gJ = m.Env.PyLong_FromLong(m, d0)
	a = m.M
	if gJ == d0 {
		dk = b6
		dl = d0
		goto m
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = gJ
	b8 = oQ
	goto cV
cY:
	if gP == 0 {
		goto cZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gQ {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gQ + 1
c0:
	oR = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = oR
	b9 = l1
c1:
	if 1073741823 < d1 {
		d = b9
		goto X
	}
	gT = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gT
	if gT != 0 {
		d = b9
		goto X
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	d = b9
X:
	gU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gU {
		goto a1
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gV
	if gV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
	if bk == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	oS = m.G12
	if f == oS {
		goto a2
	}
	oT = m.G11
	if f == oT {
		goto a2
	}
	oU = m.G5
	if f != oU {
		goto c2
	}
a2:
	oV = m.G12
	ku = base.B2i32(f == oV)
	goto aH
cZ:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(gR <= 1073741823) {
		d = l0
		goto X
	}
	gS = gR + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	d1 = gS
	b9 = l0
	goto c1
c2:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if gW <= gX {
		ku = gX
		goto aH
	}
	mV = 2888
	mW = gW
	goto av
cR:
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[102])))
	if o1 == 0 {
		goto a3
	}
	o2 = m.G5
	if l1 != o2 {
		goto a3
	}
	ca = 0
	o3 = m.G52
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	Fn5551(m, o4, ca, ca, ca)
	a = m.M
	am = e
	an = 2903
	ao = c
	ap = ca
	goto a
cT:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gY <= gZ {
		ib = gZ
		goto aT
	}
	am = e
	an = 2896
	ao = c
	ap = gY
	goto a
a3:
	g0 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[94])))
	d2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[95])))
	o6 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, o5, d2, o6)
	a = m.M
	if cb == 0 {
		goto c3
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < g1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = g1 + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
c5:
	a3 = 2904
	d3 = 0
	p = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if p == d3 {
		dk = a3
		dl = d3
		goto m
	}
	pa = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[96])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < g5 {
		g6 = d4
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = g5 + 1
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[96])))
	g6 = pc
c6:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g6
	pd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[97])))
	g7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < g7 {
		g8 = d5
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = g7 + 1
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[97])))
	g8 = pf
c7:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(pg)+64))
	if ha == 0 {
		goto c9
	}
	ph = m.G1
	pi = m.Env.Py_EnterRecursiveCall(m, ph+8445)
	a = m.M
	if pi != 0 {
		bb = a3
		bc = d3
		bd = p
		goto f
	}
	d6 = 0
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, a4, p, d6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hb != 0 {
		q = hb
		goto a4
	}
	pj = m.Env.PyErr_Occurred(m)
	a = m.M
	if pj != 0 {
		bb = a3
		bc = d6
		bd = p
		goto f
	}
	pk = m.G1
	pl = m.G18
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+40250)
	a = m.M
	bb = a3
	bc = d6
	bd = p
	goto f
c3:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto a5
	}
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_GivenExceptionMatches(m, g2, o8)
	a = m.M
	if o9 != 0 {
		goto da
	}
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	am = e
	an = 2904
	ao = c
	ap = g3
	goto a
a5:
	g4 = Fn5519(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g4
	if g4 != 0 {
		goto c5
	}
	am = e
	an = 2904
	ao = c
	ap = 0
	goto a
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
a4:
	hd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hd {
		goto a6
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hf {
		goto a7
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a7:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pn = m.G25
	if d8 != pn {
		goto db
	}
	hh = *(*int32)(unsafe.Add(a, uint32(q)))
	if hh <= 1073741823 {
		goto dc
	}
	H = q
	goto q
c9:
	d7 = 0
	hc = m.Env.PyObject_Call(m, a4, p, d7)
	a = m.M
	if hc == d7 {
		bb = a3
		bc = d7
		bd = p
		goto f
	}
	q = hc
	goto a4
db:
	po = m.G24
	if d8 != po {
		goto dd
	}
	pp = m.G24
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+44))
	pr = m.T0[pq].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	cc = pr
a8:
	if cc != 0 {
		goto cO
	}
	hj = q
	hk = 2904
	hl = c
	goto cl
dc:
	hi = hh + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hi
	d9 = hi
	cd = q
	goto aW
dd:
	ps = m.G23
	if d8 == ps {
		pt = m.G23
		pu = *(*int32)(unsafe.Add(a, uint32(pt)+44))
		pv = m.T0[pu].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		cc = pv
		goto a8
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[103])))
	py = m.Env.PyObject_Format(m, q, px)
	a = m.M
	cc = py
	goto a8
cN:
	hq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hq {
		goto a9
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hr
	if hr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	pD = m.G12
	if l1 == pD {
		goto ba
	}
	pE = m.G11
	if l1 == pE {
		goto ba
	}
	pF = m.G5
	if l1 != pF {
		goto de
	}
ba:
	pG = m.G12
	hu = base.B2i32(l1 == pG)
df:
	if hu == 0 {
		goto dg
	}
	hv = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[94])))
	eb = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[95])))
	pI = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, pH, eb, pI)
	a = m.M
	if bl == 0 {
		goto dh
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hw {
		V = bl
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hw + 1
	V = bl
bb:
	ec = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ec
	ed = 2905
	if ec == 0 {
		en = ea
		goto Z
	}
	pM = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[96])))
	hz = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hz {
		ef = ec
		hA = ee
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hz + 1
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[96])))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ef = pP
	hA = pO
di:
	*(*int32)(unsafe.Add(a, uint32(ef)+16)) = hA
	pQ = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[98])))
	hB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hB {
		bm = ef
		hC = eg
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hB + 1
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[98])))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = pT
	hC = pS
dj:
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hD + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(bm)+24)) = l1
	pU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(pU)+64))
	if hE == 0 {
		goto dl
	}
	pV = m.G1
	pW = m.Env.Py_EnterRecursiveCall(m, pV+8445)
	a = m.M
	if pW != 0 {
		en = ea
		goto Z
	}
	hF = 0
	hG = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, V, bm, hF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hG != 0 {
		A = hG
		goto bc
	}
	pX = m.Env.PyErr_Occurred(m)
	a = m.M
	if pX != 0 {
		goto dm
	}
	pY = m.G1
	pZ = m.G18
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	m.Env.PyErr_SetString(m, p0, pY+40250)
	a = m.M
dm:
	h8 = hF
	h9 = 0
dn:
	ia = 0
	fR = ed
	fS = h8
	fT = h9
	fU = ia
	fV = ia
	fW = z
	fX = V
	goto L
aa:
	eq = 0
	dt = e
	du = eo
	dv = c
	dw = ep
	dx = eq
	dy = eq
	dz = eq
	dA = z
	goto k
de:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if hs <= ht {
		hu = ht
		goto df
	}
	eo = 2905
	ep = hs
	goto aa
bd:
	eo = 2905
	ep = 0
	goto aa
Z:
	h8 = 0
	h9 = en
	goto dn
ab:
	hV = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qj
	qk = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ql = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cg = Fn5688(m, b+48, 3, ql+11, hW<<25>>31+int32(uint32(hW)>>2)&7)
	a = m.M
	if cg != 0 {
		goto do
	}
	bn = 0
	aJ = bn
	aK = e
	aL = 2906
	aM = c
	aN = bn
	aO = bn
	aP = bn
	aQ = bn
	aR = z
	aS = W
	goto b
be:
	hO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hO {
		goto bf
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hP
	if hP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	el = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	hQ = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(el)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(el)+16))
	hS = Fn5688(m, b+48, 3, qi+4, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	if hS != 0 {
		goto dp
	}
	eo = ed
	ep = 0
	goto aa
dg:
	qd = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[105])))
	hN = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hN {
		W = ek
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = hN + 1
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[105])))
	W = qf
	goto ab
dh:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto dq
	}
	pJ = m.G17
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_GivenExceptionMatches(m, hx, pK)
	a = m.M
	if pL == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hy = Fn5519(m, eb)
	a = m.M
	if hy == 0 {
		goto bd
	}
	V = hy
	goto bb
bc:
	hI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hI {
		goto bg
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hJ
	if hJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bg:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hK = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hK {
		goto bh
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = hL
	if hL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p1 = m.G25
	if ej != p1 {
		goto dr
	}
	hM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hM {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hM + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	goto be
dl:
	eh = 0
	hH = m.Env.PyObject_Call(m, V, bm, eh)
	a = m.M
	if hH == eh {
		en = eh
		goto Z
	}
	A = hH
	goto bc
dr:
	p2 = m.G24
	if ej != p2 {
		goto dt
	}
	p3 = m.G24
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+44))
	p5 = m.T0[p4].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ce = p5
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	if ce != 0 {
		goto be
	}
	cf = 0
	cP = A
	cQ = ed
	cR = cf
	cS = cf
	cT = cf
	cU = cf
	cV = z
	goto n
dt:
	p6 = m.G23
	if ej == p6 {
		p7 = m.G23
		p8 = *(*int32)(unsafe.Add(a, uint32(p7)+44))
		p9 = m.T0[p8].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		ce = p9
		goto bi
	}
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[103])))
	qc = m.Env.PyObject_Format(m, A, qb)
	a = m.M
	ce = qc
	goto bi
dp:
	em = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hT = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hT {
		goto bj
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = hU
	if hU != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	W = hS
	goto ab
do:
	qm = m.G5
	if W != qm {
		ag = W
		goto du
	}
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[88])))
	ag = qo
du:
	hX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hX {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hX + 1
dv:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[106])))
	hY = m.Env.PyUnicode_Concat(m, qq, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hY
	hZ = 2906
	if hY == 0 {
		ch = 0
		j0 = cg
		j1 = ag
		j2 = hZ
		j3 = ch
		j4 = ch
		j5 = ch
		j6 = ch
		j7 = z
		j8 = W
		goto aS
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	aq = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aq == 0 {
		ci = 0
		cX = cg
		cY = hZ
		cZ = c
		c0 = ci
		c1 = ci
		c2 = ci
		c3 = ci
		c4 = z
		c5 = W
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(h2))) = cg
	qr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = qr
	h3 = m.Env.PyNumber_InPlaceAdd(m, c, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h3
	if h3 == 0 {
		bo = 0
		az = aq
		aA = bo
		aB = 2906
		aC = c
		aD = bo
		aE = bo
		aF = bo
		aG = bo
		aH = z
		aI = W
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h4 {
		goto bl
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h5
	if h5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bl:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto bm
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	ka = qs
	kb = 0
	kc = 0
	kd = z
	ke = W
	goto aR
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qU = m.G5
	if l != qU {
		cn = l
		goto dw
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[88])))
	cn = qW
dw:
	iy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iy {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iy + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cn
	iz = 2897
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[107])))
	Y = Fn5685(m, b+44, qY)
	a = m.M
	if Y != 0 {
		goto dy
	}
	bI = iz
	bJ = 0
	goto g
cG:
	qR = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[108])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ix {
		l = ey
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ix + 1
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[108])))
	l = qT
	goto i
cH:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto dz
	}
	qv = m.G17
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, ie, qw)
	a = m.M
	if qx == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	ig = Fn5519(m, er)
	a = m.M
	if ig == 0 {
		goto aK
	}
	X = ig
	goto aU
cI:
	es = *(*int32)(unsafe.Add(a, uint32(X)+8))
	et = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ih {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = ih + 1
dA:
	ii = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ii {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ii + 1
dB:
	ij = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ij {
		goto bn
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ik
	if ik != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bn:
	bq = es
	a5 = et
	il = b + 48
	im = 4
	goto cJ
bo:
	if 1073741823 < ew {
		ah = cl
		goto U
	}
	iu = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iu
	if iu != 0 {
		ah = cl
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ah = cl
	goto U
cK:
	qD = m.G24
	if ev != qD {
		goto dC
	}
	qE = m.G24
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+44))
	qG = m.T0[qF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ck = qG
bp:
	if ck == 0 {
		bb = eu
		bc = cj
		bd = r
		goto f
	}
	qO = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = ck
	ew = qO
	goto bo
cL:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = it
	cl = r
	ew = it
	goto bo
dC:
	qH = m.G23
	if ev == qH {
		qI = m.G23
		qJ = *(*int32)(unsafe.Add(a, uint32(qI)+44))
		qK = m.T0[qJ].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ck = qK
		goto bp
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[103])))
	qN = m.Env.PyObject_Format(m, r, qM)
	a = m.M
	ck = qN
	goto bp
cM:
	iv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iv {
		l = cm
		goto i
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iw
	if iw != 0 {
		l = cm
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	l = cm
	goto i
dy:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+44))
	iA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iA {
		goto bq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = iB
	if iB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bq:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iD <= co {
		goto br
	}
	if co <= iD>>1 {
		goto br
	}
	iE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iE {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = iE + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = co + 1
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qZ+co<<2))) = Y
dE:
	iF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iF {
		goto bs
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	if iG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bs:
	eA = 0
	iH = m.Env.PyList_New(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iH
	cp = 2898
	if iH == eA {
		bI = cp
		bJ = eA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eB
	q1 = m.G33
	ar = Fn5509(m, q1, b+52, -2147483647)
	a = m.M
	if ar != 0 {
		goto dF
	}
	br = 0
	aJ = br
	aK = e
	aL = 2900
	aM = c
	aN = eB
	aO = br
	aP = l
	aQ = br
	aR = br
	aS = br
	goto b
br:
	q0 = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if q0 == -1 {
		kr = iz
		ks = iC
		kt = Y
		goto aL
	}
	goto dE
dF:
	Z = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	if Z == 0 {
		bs = 0
		az = ar
		aA = bs
		aB = 2900
		aC = c
		aD = eB
		aE = bs
		aF = l
		aG = bs
		aH = bs
		aI = bs
		goto c
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(q2)+112))
	if iI == 0 {
		bt = 0
		j0 = Z
		j1 = ar
		j2 = 2900
		j3 = bt
		j4 = bt
		j5 = l
		j6 = bt
		j7 = bt
		j8 = bt
		goto aS
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iJ {
		goto bt
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iK
	if iK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bt:
	ai = 0
dG:
	k = m.T0[iI].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if k != 0 {
		goto dH
	}
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto dI
	}
	q3 = m.G27
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = Fn5540(m, iL, q4)
	a = m.M
	if q5 == 0 {
		goto dJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	iM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iM {
		goto bu
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iN
	if iN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	Fn5484(m, ai)
	a = m.M
	q6 = m.G12
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q6 == bu {
		goto bv
	}
	q7 = m.G11
	if bu == q7 {
		goto bv
	}
	q8 = m.G5
	if bu != q8 {
		goto dK
	}
bv:
	q9 = m.G12
	jJ = base.B2i32(bu == q9)
dL:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jJ != 0 {
		goto dM
	}
	if 1073741823 < cv {
		goto bw
	}
	jK = cv + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bw:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jL
	eS = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if eS != 0 {
		goto dN
	}
	bI = 2901
	bJ = jL
	goto g
dK:
	jH = 0
	jI = m.Env.PyObject_IsTrue(m, bu)
	a = m.M
	if jI < jH {
		bI = cp
		bJ = jH
		goto g
	}
	jJ = jI
	goto dL
dJ:
	jG = 2900
	by = 0
	if ai != 0 {
		at = by
		au = by
		av = by
		aw = jG
		ab = ai
		ax = by
		goto d
	}
	bz = 0
	m2 = Z
	m3 = by
	m4 = jG
	m5 = c
	m6 = bz
	m7 = bz
	m8 = l
	m9 = bz
	na = bz
	nb = bz
	goto cn
dO:
	kl = as
	km = 0
	kn = 2898
	goto aO
dH:
	if ai == 0 {
		goto ac
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iO {
		goto ac
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iP
	if iP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	iQ = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[94])))
	eC = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[95])))
	rb = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, ra, eC, rb)
	a = m.M
	if bv == 0 {
		goto dP
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iR {
		s = bv
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iR + 1
	s = bv
bx:
	eD = 0
	aa = 2899
	t = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if t == eD {
		kl = s
		km = eD
		kn = aa
		goto aO
	}
	rf = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[96])))
	iU = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < iU {
		iV = eE
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = iU + 1
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[96])))
	iV = rh
dQ:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iW + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = k
	iX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iX {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iX + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	ri = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ri)+64))
	if iY == 0 {
		goto dT
	}
	rj = m.G1
	rk = m.Env.Py_EnterRecursiveCall(m, rj+8445)
	a = m.M
	if rk != 0 {
		cy = s
		cz = eD
		cA = t
		goto p
	}
	iZ = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, s, t, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iZ != 0 {
		u = iZ
		goto by
	}
	eF = 0
	rl = m.Env.PyErr_Occurred(m)
	a = m.M
	if rl != 0 {
		cy = s
		cz = eF
		cA = t
		goto p
	}
	kh = s
	ki = eF
	kj = t
	kk = eF
	goto aP
dP:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto dU
	}
	rc = m.G17
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_GivenExceptionMatches(m, iS, rd)
	a = m.M
	if re == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	iT = Fn5519(m, eC)
	a = m.M
	if iT == 0 {
		goto aN
	}
	s = iT
	goto bx
by:
	i1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i1 {
		goto bz
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i2
	if i2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bz:
	i3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < i3 {
		goto bA
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = i4
	if i4 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bA:
	eH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rm = m.G25
	if eH != rm {
		goto dV
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if i5 <= 1073741823 {
		goto dW
	}
	h = u
ad:
	i9 = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[94])))
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[95])))
	rA = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, rz, eJ, rA)
	a = m.M
	if bw == 0 {
		goto dX
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ja {
		n = bw
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ja + 1
	n = bw
bB:
	jd = 0
	eK = Fn5852(m, l0, k)
	a = m.M
	if eK != 0 {
		goto dY
	}
	at = jd
	au = 0
	av = h
	aw = aa
	ab = k
	ax = n
	goto d
dT:
	eG = 0
	i0 = m.Env.PyObject_Call(m, s, t, eG)
	a = m.M
	if i0 == eG {
		cy = s
		cz = eG
		cA = t
		goto p
	}
	u = i0
	goto by
bC:
	if 1073741823 < eI {
		h = cr
		goto ad
	}
	i8 = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i8
	if i8 != 0 {
		h = cr
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = cr
	goto ad
dV:
	rn = m.G24
	if eH != rn {
		goto dZ
	}
	ro = m.G24
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+44))
	rq = m.T0[rp].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cq = rq
bD:
	if cq != 0 {
		goto d0
	}
	i7 = 0
	bD = i7
	bE = i7
	bF = aa
	bG = u
	goto h
dW:
	i6 = i5 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = i6
	eI = i6
	cr = u
	goto bC
dZ:
	rr = m.G23
	if eH == rr {
		rs = m.G23
		rt = *(*int32)(unsafe.Add(a, uint32(rs)+44))
		ru = m.T0[rt].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cq = ru
		goto bD
	}
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[103])))
	rx = m.Env.PyObject_Format(m, u, rw)
	a = m.M
	cq = rx
	goto bD
d0:
	ry = *(*int32)(unsafe.Add(a, uint32(u)))
	eI = ry
	cr = cq
	goto bC
dX:
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb == 0 {
		goto d1
	}
	rB = m.G17
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, jb, rC)
	a = m.M
	if rD == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	jc = Fn5519(m, eJ)
	a = m.M
	if jc == 0 {
		goto aQ
	}
	n = jc
	goto bB
dY:
	v = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if v == 0 {
		at = eK
		au = 0
		av = h
		aw = aa
		ab = k
		ax = n
		goto d
	}
	rE = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[96])))
	je = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < je {
		jf = eL
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = je + 1
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[96])))
	jf = rG
d2:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = jf
	rH = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[98])))
	jg = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < jg {
		jh = eM
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = jg + 1
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[98])))
	jh = rJ
d3:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = eK
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = jh
	rK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(rK)+64))
	if ji == 0 {
		goto d4
	}
	rL = m.G1
	rM = m.Env.Py_EnterRecursiveCall(m, rL+8445)
	a = m.M
	if rM != 0 {
		eY = jd
		eZ = v
		e0 = h
		e1 = n
		goto R
	}
	jj = m.T0[ji].(func(*base.Module, int32, int32, int32) int32)(m, n, v, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jj != 0 {
		w = jj
		goto bE
	}
	eN = 0
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN == eN {
		kh = eN
		ki = v
		kj = h
		kk = n
		goto aP
	}
	eY = eN
	eZ = v
	e0 = h
	e1 = n
	goto R
bE:
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jl {
		goto bF
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jm
	if jm != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bF:
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto bG
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bG:
	eO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rO = m.G25
	if eO != rO {
		goto d5
	}
	jp = *(*int32)(unsafe.Add(a, uint32(w)))
	if jp <= 1073741823 {
		goto d6
	}
	I = w
ae:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jt
	r1 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	ju = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	r2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jw = 25
	jx = 31
	jy = 2
	jz = 7
	as = Fn5688(m, b+48, 5, r2+r3+6, jv<<(uint(jw)%32)>>(uint(jx)%32)+int32(uint32(jv)>>(uint(jy)%32))&jz|(ju<<(uint(jw)%32)>>(uint(jx)%32)+int32(uint32(ju)>>(uint(jy)%32))&jz))
	a = m.M
	if as != 0 {
		goto d7
	}
	bD = I
	bE = h
	bF = aa
	bG = 0
	goto h
d4:
	jk = m.Env.PyObject_Call(m, n, v, int32(0))
	a = m.M
	if jk != 0 {
		w = jk
		goto bE
	}
	bD = v
	bE = h
	bF = aa
	bG = n
	goto h
bH:
	if 1073741823 < eP {
		I = ct
		goto ae
	}
	jr = eP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr != 0 {
		I = ct
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = ct
	goto ae
d5:
	rP = m.G24
	if eO != rP {
		goto d8
	}
	rQ = m.G24
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+44))
	rS = m.T0[rR].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	cs = rS
bI:
	if cs != 0 {
		goto d9
	}
	cy = w
	cz = 0
	cA = h
	goto p
d6:
	jq = jp + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = jq
	ct = w
	eP = jq
	goto bH
d8:
	rT = m.G23
	if eO == rT {
		rU = m.G23
		rV = *(*int32)(unsafe.Add(a, uint32(rU)+44))
		rW = m.T0[rV].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		cs = rW
		goto bI
	}
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[103])))
	rZ = m.Env.PyObject_Format(m, w, rY)
	a = m.M
	cs = rZ
	goto bI
d9:
	r0 = *(*int32)(unsafe.Add(a, uint32(w)))
	ct = cs
	eP = r0
	goto bH
d7:
	jA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jA {
		goto bJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jB
	if jB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bJ:
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		goto bK
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jD
	if jD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bK:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r4 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if r4 <= eQ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = eQ + 1
	r5 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(r5+eQ<<2))) = as
	cu = 0
af:
	if cu == 0 {
		ai = k
		goto dG
	}
	goto dO
ea:
	eR = m.Env.PyList_Append(m, bx, as)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jE {
		cu = eR
		goto af
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jF
	if jF != 0 {
		cu = eR
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	cu = eR
	goto af
e:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eW
	eX = m.Env.PyNumber_InPlaceAdd(m, c, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eX
	if eX == eW {
		kr = cp
		ks = eW
		kt = C
		goto aL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jU {
		cw = eX
		goto eb
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jV
	if jV != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ec:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cw = sb
eb:
	jW = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	sc = m.G37
	if jW == sc {
		goto bL
	}
	sd = m.G5
	if cw == sd {
		goto bL
	}
	jX = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jX + 5034
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = se
	sf = m.G13
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.Env.PyErr_Format(m, sg, jX+21069, b)
	a = m.M
	bI = cp
	bJ = 0
	goto g
bM:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	C = eV
	goto e
dN:
	r6 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[109])))
	jO = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jO {
		jP = eS
		jQ = eT
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jO + 1
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[109])))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jP = r9
	jQ = r8
ed:
	sa = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	*(*int32)(unsafe.Add(a, uint32(sa))) = jQ
	eU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jR = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jR {
		C = eU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jR + 1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jS {
		C = bC
		goto e
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jT
	if jT != 0 {
		C = bC
		goto e
	}
	eV = bC
	goto bM
dM:
	if 1073741823 < cv {
		C = bA
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cv + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jM {
		C = bB
		goto e
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jN
	if jN == 0 {
		eV = bB
		goto bM
	}
	C = bB
	goto e
bL:
	jY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jY {
		goto S
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ
	if jZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto S
j:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kQ
	kR = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[94])))
	fb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[95])))
	sN = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, sM, fb, sN)
	a = m.M
	if bM == kQ {
		goto ee
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kS {
		ad = bM
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = kS + 1
	ad = bM
bN:
	sR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	sS = m.G22
	if sR == sS {
		goto ef
	}
	bN = ad
	a7 = 0
	kZ = b + 48 | 4
	k0 = -2147483645
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	k1 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sT
	sU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sU
	sV = Fn5509(m, bN, kZ, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sV
	if a7 == 0 {
		goto ag
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k2 {
		goto ag
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k3
	if k3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	k4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < k4 {
		goto bO
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = k5
	if k5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bO:
	k6 = 2889
	k7 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ak == k7 {
		goto ay
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sW = m.G25
	if fe != sW {
		goto eh
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k8 {
		a8 = ak
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = k8 + 1
	sX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bO = sX
ah:
	if bO == 0 {
		goto ay
	}
	a8 = bO
ei:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < k9 {
		goto bP
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = la
	if la != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bP:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lb
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[99])))
	lc = m.Env.PyUnicode_Concat(m, ta, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lc
	if lc != 0 {
		goto cs
	}
	fg = a8
	fh = k6
	fi = f
	fj = d
	fk = g
	fl = lb
	goto P
cB:
	sJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[108])))
	kP = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kP {
		g = fa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = kP + 1
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[108])))
	g = sL
	goto j
cC:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto ej
	}
	sn = m.G17
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	sp = m.Env.PyErr_GivenExceptionMatches(m, kx, so)
	a = m.M
	if sp == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	ky = Fn5519(m, e3)
	a = m.M
	if ky == 0 {
		goto aw
	}
	ac = ky
	goto aI
cD:
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kz {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = kz + 1
ek:
	kA = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kA {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kA + 1
el:
	kB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kB {
		goto bQ
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kC
	if kC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bQ:
	bL = e4
	a6 = e5
	kD = b + 48
	kE = 4
	goto cE
cF:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	su = m.G25
	if e8 != su {
		goto em
	}
	kK = *(*int32)(unsafe.Add(a, uint32(x)))
	if kK <= 1073741823 {
		goto en
	}
	aj = x
ai:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[99])))
	cD = m.Env.PyUnicode_Concat(m, sI, aj)
	a = m.M
	if cD != 0 {
		goto eo
	}
	fg = aj
	fh = e6
	fi = f
	fj = d
	fk = 0
	fl = e7
	goto P
bR:
	if 1073741823 < e9 {
		aj = cC
		goto ai
	}
	kM = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kM
	if kM != 0 {
		aj = cC
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aj = cC
	goto ai
em:
	sv = m.G24
	if e8 != sv {
		goto ep
	}
	sw = m.G24
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+44))
	sy = m.T0[sx].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	cB = sy
bS:
	if cB != 0 {
		goto eq
	}
	nn = e6
	no = f
	np = d
	nq = 0
	nr = e7
	ns = x
	goto as
en:
	kL = kK + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = kL
	cC = x
	e9 = kL
	goto bR
ep:
	sz = m.G23
	if e8 == sz {
		sA = m.G23
		sB = *(*int32)(unsafe.Add(a, uint32(sA)+44))
		sC = m.T0[sB].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		cB = sC
		goto bS
	}
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[103])))
	sF = m.Env.PyObject_Format(m, x, sE)
	a = m.M
	cB = sF
	goto bS
eq:
	sG = *(*int32)(unsafe.Add(a, uint32(x)))
	cC = cB
	e9 = sG
	goto bR
eo:
	kN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kN {
		g = cD
		goto j
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kO
	if kO != 0 {
		g = cD
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	g = cD
	goto j
ee:
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT == 0 {
		goto er
	}
	sO = m.G17
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = m.Env.PyErr_GivenExceptionMatches(m, kT, sP)
	a = m.M
	if sQ == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	kU = Fn5519(m, fb)
	a = m.M
	if kU == 0 {
		goto ax
	}
	ad = kU
	goto bN
ef:
	fc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kV {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = kV + 1
es:
	kW = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kW {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = kW + 1
et:
	kX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bT:
	bN = fc
	a7 = fd
	kZ = b + 48
	k0 = 4
	goto eg
eh:
	sY = m.G24
	if fe == sY {
		sZ = m.G24
		s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+44))
		s1 = m.T0[s0].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		bO = s1
		goto ah
	}
	s2 = m.G23
	if fe == s2 {
		s3 = m.G23
		s4 = *(*int32)(unsafe.Add(a, uint32(s3)+44))
		s5 = m.T0[s4].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		bO = s5
		goto ah
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[103])))
	s8 = m.Env.PyObject_Format(m, ak, s7)
	a = m.M
	bO = s8
	goto ah
bU:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lv = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lv {
		goto bV
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = lw
	if lw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lx {
		goto bW
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ly
	if ly != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bW:
	fu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tt = m.G25
	if fu != tt {
		goto eu
	}
	lz = *(*int32)(unsafe.Add(a, uint32(y)))
	if lz <= 1073741823 {
		goto ev
	}
	J = y
aj:
	lC = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tG
	tH = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	lD = 0
	tI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(J)+16))
	o = Fn5688(m, b+48, 3, tI+4, lE<<25>>31+int32(uint32(lE)>>2)&7)
	a = m.M
	if o != 0 {
		goto ew
	}
	lF = 0
	az = J
	aA = lD
	aB = bP
	aC = c
	aD = f
	aE = d
	aF = g
	aG = i
	aH = lF
	aI = lF
	goto c
cz:
	fs = 0
	lu = m.Env.PyObject_Call(m, fq, D, fs)
	a = m.M
	if lu == fs {
		fQ = fs
		goto M
	}
	y = lu
	goto bU
cA:
	fr = 0
	lt = m.T0[lq].(func(*base.Module, int32, int32, int32) int32)(m, fq, D, fr)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lt != 0 {
		y = lt
		goto bU
	}
	tp = m.Env.PyErr_Occurred(m)
	a = m.M
	if tp != 0 {
		fQ = fr
		goto M
	}
	tq = m.G1
	tr = m.G18
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	m.Env.PyErr_SetString(m, ts, tq+40250)
	a = m.M
	cP = D
	cQ = bP
	cR = f
	cS = d
	cT = g
	cU = i
	cV = fr
	goto n
aG:
	dt = e
	du = lr
	dv = c
	dw = f
	dx = d
	dy = g
	dz = i
	dA = ls
	goto k
ct:
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li == 0 {
		goto bX
	}
	td = m.G17
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_GivenExceptionMatches(m, li, te)
	a = m.M
	if tf != 0 {
		goto ex
	}
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lj
	dt = e
	du = 2890
	dv = c
	dw = f
	dx = d
	dy = g
	dz = i
	dA = lj
	goto k
bX:
	lk = Fn5519(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lk
	if lk != 0 {
		goto cv
	}
	lr = 2890
	ls = 0
	goto aG
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
bY:
	if 1073741823 < fv {
		J = cG
		goto aj
	}
	lB = fv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lB
	if lB != 0 {
		J = cG
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	J = cG
	goto aj
eu:
	tu = m.G24
	if fu != tu {
		goto ey
	}
	tv = m.G24
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+44))
	tx = m.T0[tw].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cF = tx
bZ:
	if cF != 0 {
		goto ez
	}
	fR = bP
	fS = f
	fT = d
	fU = g
	fV = i
	fW = 0
	fX = y
	goto L
ev:
	lA = lz + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = lA
	cG = y
	fv = lA
	goto bY
ey:
	ty = m.G23
	if fu == ty {
		tz = m.G23
		tA = *(*int32)(unsafe.Add(a, uint32(tz)+44))
		tB = m.T0[tA].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cF = tB
		goto bZ
	}
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[103])))
	tE = m.Env.PyObject_Format(m, y, tD)
	a = m.M
	cF = tE
	goto bZ
ez:
	tF = *(*int32)(unsafe.Add(a, uint32(y)))
	cG = cF
	fv = tF
	goto bY
ew:
	lG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lG {
		goto b0
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lH
	if lH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b0:
	tJ = m.G12
	if d == tJ {
		goto eA
	}
	tK = m.G11
	if d != tK {
		goto eB
	}
eA:
	tL = m.G12
	lK = base.B2i32(d == tL)
eC:
	if lK == 0 {
		goto eD
	}
	lL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[94])))
	fw = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[95])))
	tN = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, tM, fw, tN)
	a = m.M
	if bQ == 0 {
		goto eE
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lM {
		K = bQ
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lM + 1
	K = bQ
b1:
	fx = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fx
	fy = 2891
	if fx == 0 {
		goto aA
	}
	tR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[96])))
	lP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lP {
		fA = fx
		lQ = fz
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lP + 1
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[96])))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fA = tU
	lQ = tT
eF:
	*(*int32)(unsafe.Add(a, uint32(fA)+16)) = lQ
	tV = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[98])))
	lR = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lR {
		bR = fA
		lS = fB
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lR + 1
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[98])))
	tY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bR = tY
	lS = tX
eG:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lT {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lT + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(bR)+24)) = d
	tZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(tZ)+64))
	if lU == 0 {
		goto eI
	}
	t0 = m.G1
	t1 = m.Env.Py_EnterRecursiveCall(m, t0+8445)
	a = m.M
	if t1 != 0 {
		goto aA
	}
	fC = 0
	lV = m.T0[lU].(func(*base.Module, int32, int32, int32) int32)(m, K, bR, fC)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lV != 0 {
		B = lV
		goto b2
	}
	t2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t2 != 0 {
		fN = fC
		goto O
	}
	t3 = m.G1
	t4 = m.G18
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	m.Env.PyErr_SetString(m, t5, t3+40250)
	a = m.M
	fN = fC
	goto O
eB:
	lI = 0
	lJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if lI <= lJ {
		lK = lJ
		goto eC
	}
	fO = 2891
	fP = lI
	goto N
ak:
	uo = m.G5
	if g != uo {
		N = g
		goto eJ
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[88])))
	N = uq
eJ:
	md = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < md {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = md + 1
eK:
	me = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = us
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	mf = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	ut = *(*int32)(unsafe.Add(a, uint32(N)+8))
	uu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(o)+16))
	mh = 25
	mi = 31
	mj = 2
	mk = 7
	cI = Fn5688(m, b+16, 4, ut+uu+5, mg<<(uint(mh)%32)>>(uint(mi)%32)+int32(uint32(mg)>>(uint(mj)%32))&mk|(mf<<(uint(mh)%32)>>(uint(mi)%32)+int32(uint32(mf)>>(uint(mj)%32))&mk))
	a = m.M
	if cI != 0 {
		goto eL
	}
	mv = 0
	mw = N
eM:
	nu = mv
	nv = 2892
	nw = f
	nx = d
	ny = g
	nz = i
	nA = o
	nB = L
	nC = mw
	goto ar
b3:
	l6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < l6 {
		goto b4
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = l7
	if l7 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
b4:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fH
	l8 = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = um
	un = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	l9 = *(*int32)(unsafe.Add(a, uint32(fH)+16))
	ma = Fn5688(m, b+48, 3, un+4, l9<<25>>31+int32(uint32(l9)>>2)&7)
	a = m.M
	if ma != 0 {
		goto eN
	}
	fO = fy
	fP = 0
	goto N
eD:
	ui = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[105])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < l5 {
		L = fG
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = l5 + 1
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[105])))
	L = uk
	goto ak
eE:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto eO
	}
	tO = m.G17
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, lN, tP)
	a = m.M
	if tQ == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	lO = Fn5519(m, fw)
	a = m.M
	if lO == 0 {
		goto az
	}
	K = lO
	goto b1
b2:
	lX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lX {
		goto b5
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lY
	if lY != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b5:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lZ = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lZ {
		goto b6
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = l3
	if l3 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t6 = m.G25
	if fF != t6 {
		goto eP
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < l4 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l4 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	goto b3
eI:
	fD = 0
	lW = m.Env.PyObject_Call(m, K, bR, fD)
	a = m.M
	if lW == fD {
		fN = fD
		goto O
	}
	B = lW
	goto b2
eP:
	t7 = m.G24
	if fF != t7 {
		goto eR
	}
	t8 = m.G24
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+44))
	ua = m.T0[t9].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	cH = ua
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
	if cH != 0 {
		goto b3
	}
	cX = B
	cY = 2891
	cZ = c
	c0 = f
	c1 = d
	c2 = g
	c3 = i
	c4 = o
	c5 = 0
	goto r
eR:
	ub = m.G23
	if fF == ub {
		uc = m.G23
		ud = *(*int32)(unsafe.Add(a, uint32(uc)+44))
		ue = m.T0[ud].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		cH = ue
		goto b7
	}
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[103])))
	uh = m.Env.PyObject_Format(m, B, ug)
	a = m.M
	cH = uh
	goto b7
eN:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mb = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < mb {
		goto b8
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = mc
	if mc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	L = ma
	goto ak
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mx {
		goto b9
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = my
	if my != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b9:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		j = fJ
		O = f
		P = d
		Q = g
		R = i
		S = o
		T = L
		goto o
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mA
	if mA != 0 {
		j = fJ
		O = f
		P = d
		Q = g
		R = i
		S = o
		T = L
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = fJ
	O = f
	P = d
	Q = g
	R = i
	S = o
	T = L
	goto o
eL:
	ml = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ml {
		goto ca
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mm
	if mm != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ca:
	uv = m.G5
	if L != uv {
		al = L
		goto eT
	}
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[88])))
	al = ux
eT:
	mn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mn {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = mn + 1
eU:
	mo = m.Env.PyUnicode_Concat(m, i, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mo
	mp = 2892
	if mo == 0 {
		cJ = 0
		ba = cI
		c7 = cJ
		c8 = cJ
		c9 = cJ
		da = mp
		db = c
		dc = f
		dd = d
		de = g
		df = i
		dg = o
		dh = L
		di = al
		dj = cJ
		goto s
	}
	mq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mq {
		goto cb
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mr
	if mr != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cb:
	ay = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ay == 0 {
		cX = cI
		cY = mp
		cZ = c
		c0 = f
		c1 = d
		c2 = g
		c3 = i
		c4 = o
		c5 = L
		goto r
	}
	ms = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(ms))) = cI
	uy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ms)+4)) = uy
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mt
	mu = m.Env.PyNumber_InPlaceAdd(m, c, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mu
	if mu != 0 {
		goto eS
	}
	mv = mt
	mw = ay
	goto eM
aB:
	uA = m.Env.PyList_Append(m, j, a9)
	a = m.M
	if uA == -1 {
		aJ = cK
		aK = e
		aL = mB
		aM = j
		aN = O
		aO = P
		aP = Q
		aQ = R
		aR = S
		aS = T
		goto b
	}
	goto aC
	goto aC
}
func Fn7959(m *base.Module, l0 int32) int32 {
	a := m.M
	var kI, b, kJ, dT, kK, kL, kM, dU, dV, ct, cN, dW, dX, dY, dZ, d0 int32
	var d1, cO, kN, kO, kP, kQ, cP, d2, cQ, d3, kR, d4, cR, kS, d5, kT int32
	var d6, d7, d8, d9, ea, eb, ec, cS, W, bz, ed, ee, cT, kU, kV, a8 int32
	var cu, aN, kW, kX, ef, eg, kY, eh, ei, cU, bA, kZ, k0, cV, cv, cW int32
	var cX, cw, cx, cY, cZ, cy, c0, k1, k2, ej, ek, cz, k3, cA, el, em int32
	var k4, en, eo, c1, cB, ep, k5, eq, er, c2, c3, es, et, eu, ev, ew int32
	var c4, ex, ey, k6, k7, k8, ez, k9, eA, la, lb, eB, bB, eC, eD, eE int32
	var eF, lc, ld, c5, le, lf, lg, eG, eH, eI, lh, li, lj, lk, c6, ll int32
	var lm, ln, lo, c7, lp, lq, eJ, lr, ls, ao, c8, lt, lu, lv, lw, lx int32
	var ly, lz, lA, lB, c9, a9, eK, eL, lC, lD, lE, eM, eN, ap, lF, lG int32
	var lH, lI, lJ, lK, lL, ba, aG, lM, lN, lO, lP, lQ, lR, da, eO, bb int32
	var lS, lT, lU, eP, eQ, eR, eS, eT, eU, lV, eV, lW, aO, eW, lX, eX int32
	var bc, eY, lY, lZ, l1, eZ, e0, e1, e2, e3, l2, bC, l3, aP, e4, l4 int32
	var e5, bd, e6, l5, l6, l7, e7, e8, e9, fa, l8, l9, aj, ma, mb, mc int32
	var md, fb, fc, fd, fe, ff, fg, fh, me, mf, aQ, fi, mg, fj, be, fk int32
	var mh, mi, mj, fl, fm, fn, fo, fp, mk, ml, aR, fq, mm, fr, bf, fs int32
	var mn, mo, mp, ft, fu, fv, fw, fx, mq, mr, aS, fy, ms, fz, bg, fA int32
	var mt, mu, mv, fB, fC, fD, fE, fF, mw, mx, aT, fG, my, fH, bh, fI int32
	var mz, mA, mB, fJ, fK, fL, fM, mC, mD, ak, bi, bD, mE, mF, aU, mG int32
	var bj, aV, aW, aX, aY, bk, fN, fO, fP, fQ, mH, bl, fR, fS, bm, fT int32
	var fU, fV, fW, db, fX, mI, mJ, mK, fY, fZ, mL, mM, bn, N, f0, f1 int32
	var f2, H, f3, f4, f5, dc, al, S, f6, f7, f8, mN, O, f9, mO, mP int32
	var ga, gb, X, gc, gd, mQ, mR, mS, ge, gf, mT, mU, mV, gg, gh, mW int32
	var mX, mY, mZ, m0, m1, gi, m2, m3, gj, gk, gl, gm, dd, m4, m5, aZ int32
	var m6, gn, gp, m7, m8, m9, gq, gr, gs, gt, gu, gv, gw, gx, na, nb int32
	var bo, de, gy, B, gz, gA, gB, I, gC, gD, gE, P, gF, aq, nc, nd int32
	var ne, nf, Y, gG, gH, ng, T, nh, ni, gI, gJ, ar, gK, nj, nk, nl int32
	var nm, nn, no, gL, np, nq, gM, gN, gO, nr, ns, df, a0, nt, gP, nu int32
	var nv, nw, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, dg, nx, ny, nz int32
	var nA, nB, nC, bp, Q, g0, g1, g2, cC, q, dh, g3, g4, di, w, g5 int32
	var g6, g7, nD, o, g8, nE, nF, g9, ha, nG, nH, hb, hc, hd, nI, nJ int32
	var he, dj, Z, hf, cD, hg, nK, nL, nM, hh, hi, nN, nO, nP, hj, nQ int32
	var nR, nS, bE, nT, nU, nV, nW, as, nX, bF, nY, nZ, n0, hk, n1, n2 int32
	var hl, hm, hn, dk, at, ho, n3, n4, n5, bG, n6, n7, n8, n9, au, oa int32
	var bH, ob, oc, od, hp, oe, of, hq, hr, hs, ht, av, hu, hv, og, oh int32
	var oi, bI, oj, ok, ol, om, aw, on, bJ, oo, op, oq, hw, or, os, hx int32
	var hy, hz, hA, dl, ot, ou, a1, ov, hB, ow, ox, oy, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, am, oz, oA, ad, oB, oC, a2, hK, hL, oD, oE, bq int32
	var a3, hM, hN, hO, hP, hQ, hR, oF, oG, br, bs, hS, hT, hU, hV, bt int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, dm, h4, oH, oI, oJ, h5, h6, oK int32
	var oL, bu, oM, oN, R, h7, h8, h9, cE, h, ia, ib, ic, id, p, ie int32
	var ig, oO, c, oP, oQ, ih, ii, oR, oS, ij, ik, il, oT, oU, im, dn int32
	var aa, cF, in, oV, oW, oX, io, oY, oZ, o0, ip, o1, o2, o3, bK, o4 int32
	var o5, o6, o7, ax, o8, bL, o9, pa, pb, iq, pc, pd, ir, is, it, iu int32
	var ay, iv, iw, pe, pf, pg, bM, ph, pi, pj, pk, az, pl, bN, pm, pn int32
	var po, ix, pp, pq, iy, iz, iA, ab, iB, iC, pr, ps, pt, ac, do, iD int32
	var pu, pv, pw, iE, px, py, pz, bO, pA, pB, pC, pD, an, pE, iF, iG int32
	var iH, iI, iJ, iK, pF, pG, pH, iL, pI, pJ, iM, iN, iO, dp, aA, iP int32
	var pK, pL, pM, bP, pN, pO, pP, pQ, aB, pR, bQ, pS, pT, pU, iQ, pV int32
	var pW, iR, iS, iT, iU, aC, dq, iV, iW, pX, pY, pZ, bR, p0, p1, p2 int32
	var p3, aD, p4, bS, p5, p6, p7, iX, p8, p9, iY, iZ, i0, dr, i1, qa int32
	var qb, a4, qc, i2, qd, qe, qf, i3, i4, i5, i6, i7, i8, i9, ja, ae int32
	var jb, ds, jc, qg, qh, qi, dt, jd, qj, qk, ql, bT, qm, qn, qo, qp int32
	var aH, qq, bU, je, jf, qr, qs, qt, jg, jh, af, ji, du, jj, qu, qv int32
	var qw, dv, jk, qx, qy, qz, bV, qA, qB, qC, qD, aI, qE, bW, jl, jm int32
	var qF, qG, qH, jn, jo, ag, jp, dw, jq, qI, qJ, qK, dx, jr, qL, qM int32
	var qN, bX, qO, qP, qQ, qR, aJ, qS, bY, js, jt, qT, qU, qV, ju, jv int32
	var U, jw, bZ, jx, qW, qX, qY, jy, jz, qZ, q0, q1, jA, jB, q2, q3 int32
	var q4, dy, jC, q5, q6, q7, b0, q8, q9, ra, rb, aE, rc, rd, dz, jD int32
	var b1, jE, jF, re, rf, rg, jG, jH, V, jI, b2, jJ, rh, ri, rj, jK int32
	var jL, rk, rl, rm, jM, jN, rn, ro, rp, dA, jO, rq, rr, rs, b3, rt int32
	var ru, rv, rw, aK, rx, b4, jP, jQ, ry, rz, rA, jR, jS, bv, jT, jU int32
	var rB, rC, rD, jV, jW, ah, jX, dB, jY, rE, rF, rG, dC, jZ, rH, rI int32
	var rJ, b5, rK, rL, rM, rN, aL, rO, b6, j0, j1, rP, rQ, rR, j2, j3 int32
	var ai, j4, dD, j5, rS, rT, rU, dE, j6, rV, rW, rX, b7, rY, rZ, r0 int32
	var r1, aM, r2, b8, j7, j8, r3, r4, r5, j9, ka, bw, kb, kc, r6, r7 int32
	var r8, kd, ke, J, K, L, kf, dF, dG, dH, dI, cG, cH, cI, cJ, cK int32
	var dJ, dK, dL, dM, kg, kh, ki, kj, bx, by, kk, b9, ca, cb, cc, kl int32
	var i, j, g, k, l, n, km, kn, r, s, t, u, v, ko, kp, cd int32
	var ce, cf, cg, dN, C, D, E, F, G, kq, kr, ch, ci, cj, ck, cl int32
	var cm, cn, co, ks, kt, cp, cq, cr, cs, x, y, z, A, ku, kv, a5 int32
	var a6, a7, cL, kw, kx, ky, r9, sa, sb, dO, dP, kz, kA, kB, kC, d int32
	var e, f, sc, kD, sd, se, dQ, kE, cM, sf, kF, kG, sg, sh, si, sj int32
	var aF, sk, sl, kH, dR, dS int32
	var sm, sn, so, sp, sq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, m6, nt, nX, oa, on, ov, o8, pl, pE, pR, p4, qc, qq, qE, qS
	_, _, _, _ = rc, rx, rO, r2
	kI = m.G0
	b = kI - 256
	m.G0 = b
	kJ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[110])))
	if dT == 0 {
		goto bj
	}
	if dT != l0 {
		goto bk
	}
	dR = 0
	dS = b
H:
	m.G0 = dS + 256
	return dR
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dU + 1
bl:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[110]))) = l0
	ct = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[111]))) = ct
	cN = 0
	if ct != 0 {
		goto bm
	}
	d = b
	e = cN
	f = 1
a:
	sc = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[110])))
	if kD == 0 {
		goto bn
	}
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[111])))
	if e^1|base.B2i32(se == 0) != 0 {
		cM = kD
		goto bo
	}
	dQ = m.G1
	Fn7978(m, dQ+13445, f, dQ+1015)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[110])))
	if kE == 0 {
		aF = d
		goto h
	}
	cM = kE
bo:
	sf = m.G1
	*(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[110]))) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kF {
		aF = d
		goto h
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kG
	if kG != 0 {
		aF = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	aF = d
h:
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[110])))
	if sl != 0 {
		goto bp
	}
	kH = -1
bq:
	dR = kH
	dS = aF
	goto H
bk:
	kK = m.G1
	kL = m.G6
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	m.Env.PyErr_SetString(m, kM, kK+100326)
	a = m.M
	dR = -1
	dS = b
	goto H
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dW + 1
br:
	dX = m.G1
	dY = m.Env.PyImport_AddModuleRef(m, dX+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[112]))) = dY
	if dY == 0 {
		d = b
		e = cN
		f = 1
		goto a
	}
	dZ = m.G1
	d0 = m.Env.PyImport_AddModuleRef(m, dZ+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[113]))) = d0
	if d0 == 0 {
		d = b
		e = cN
		f = 1
		goto a
	}
	d1 = 0
	cO = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[110])))
	kO = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[112])))
	kP = m.Env.PyObject_SetAttrString(m, kN, cO+79008, kO)
	a = m.M
	if !(d1 <= kP) {
		d = b
		e = d1
		f = 1
		goto a
	}
	kQ = m.G7
	cP = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if cP&-65536 == 51314688 {
		goto bs
	}
	d2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cP)>>(uint(d2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ + 13450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ + 43003
	d3 = b + 48
	kR = m.Env.PyOS_snprintf(m, d3, int32(200), cQ+57353, b+d2)
	a = m.M
	d4 = 1
	cR = 0
	kS = m.Env.PyErr_WarnEx(m, cR, d3, d4)
	a = m.M
	if kS < cR {
		d = b
		e = cR
		f = d4
		goto a
	}
bs:
	d5 = 0
	kT = m.G1
	d6 = m.Env.PyTuple_New(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[114]))) = d6
	if d6 == 0 {
		d = b
		e = d5
		f = 1
		goto a
	}
	d7 = 0
	d8 = m.G1
	d9 = m.Env.PyBytes_FromStringAndSize(m, d8+104795, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[115]))) = d9
	if d9 == 0 {
		d = b
		e = d7
		f = 1
		goto a
	}
	ea = 0
	eb = m.G1
	ec = m.Env.PyUnicode_FromStringAndSize(m, eb+104795, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[116]))) = ec
	if ec == 0 {
		d = b
		e = ea
		f = 1
		goto a
	}
	cS = 0
	W = m.Env.PyBytes_FromStringAndSize(m, cS, int32(2421))
	a = m.M
	if W == cS {
		d = b
		e = cS
		f = 1
		goto a
	}
	bz = W + 16
	ed = 0
	ee = ed
	cT = ed
bt:
	kU = m.G1
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(kU+571584+cT))))
	a8 = ee
	cu = kV | 65280
	aN = cT + 1
bu:
	if cu&1 == 0 {
		goto bv
	}
	kW = m.G1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+571584+aN))))
	*(*uint8)(unsafe.Add(a, uint32(bz+a8))) = uint8(kX)
	ef = 1
	cw = a8 + ef
	cx = aN + ef
bw:
	if 2421 <= uint32(cw) {
		goto bx
	}
	if cu&512 == 0 {
		ee = cw
		cT = cx
		goto bt
	}
	a8 = cw
	cu = int32(uint32(cu) >> 1)
	aN = cx
	goto bu
bx:
	if cx != 1719 {
		goto by
	}
	cY = 0
	cZ = cY
	cy = cY
	c0 = cY
bz:
	k1 = m.G1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k1+570832+cy))))
	ej = k2 & 63
	ek = 0
	cz = m.Env.PyUnicode_DecodeUTF8(m, bz+cZ, ej, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	if cz == ek {
		cA = cz
		goto I
	}
	if uint32(c0) < 34 {
		cA = cz
		goto I
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cA = k3
I:
	if cA != 0 {
		goto bA
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	d = b
	e = 0
	f = 1
	goto a
bv:
	eg = aN + 2
	kY = m.G1
	eh = kY + 571584 + aN
	ei = int32(*(*int8)(unsafe.Add(a, uint32(eh))))
	cU = ei & 255
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(eh+1))))
	if ei <= -1 {
		goto bB
	}
	cV = eg
	cv = bA
	cW = cU
K:
	cX = cv + 3
	if cX == 0 {
		goto bC
	}
	base.MemoryCopy(m, bz+a8, bz+(a8-(cW+cv))+-3, cX)
bC:
	cw = cX + a8
	cx = cV
	goto bw
bB:
	if !(base.I32_extend8_s(bA) < 0) {
		cV = eg
		cv = bA & 31
		cW = bA<<2&384 + cU
		goto K
	}
	kZ = m.G1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ+571584+aN+2))))
	cV = aN + 3
	cv = k0
	cW = bA<<7&16256 + cU
	goto K
L:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	d = b
	e = kB
	f = kC
	goto a
by:
	r9 = m.G1
	sa = m.G6
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	m.Env.PyErr_SetString(m, sb, r9+56996)
	a = m.M
	dO = 0
	dP = 1
	kz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kz {
		d = b
		e = dO
		f = dP
		goto a
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kA
	if kA != 0 {
		d = b
		e = dO
		f = dP
		goto a
	}
	kB = dO
	kC = dP
	goto L
bD:
	c1 = en
	cB = -72
bE:
	ep = m.G1
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(ep+571504+cB+72))))
	eq = k5 & 127
	er = m.Env.PyBytes_FromStringAndSize(m, bz+c1, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ep+866500+cB+952))) = er
	if er != 0 {
		goto bF
	}
	c2 = 0
	c3 = 1
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		d = b
		e = c2
		f = c3
		goto a
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et == 0 {
		kB = c2
		kC = c3
		goto L
	}
	d = b
	e = c2
	f = c3
	goto a
bA:
	k4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k4+866500+cy+216))) = cA
	en = cZ + ej
	eo = c0 + 1
	if eo != 166 {
		cZ = en
		cy = cy + 4
		c0 = eo
		goto bz
	}
	goto bD
bG:
	ev = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	c4 = 216
bH:
	ex = 0
	ey = 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6+866500+c4)))
	k8 = m.Env.PyObject_Hash(m, k7)
	a = m.M
	if k8 == -1 {
		d = b
		e = ex
		f = ey
		goto a
	}
	ez = c4 + 4
	if ez != 952 {
		c4 = ez
		goto bH
	}
	k9 = m.G1
	eA = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[117]))) = eA
	if eA == 0 {
		d = b
		e = ex
		f = ey
		goto a
	}
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto g
	}
	lb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lb
	eB = 1
	bB = m.Env.PyTuple_Pack(m, eB, b)
	a = m.M
	if bB == 0 {
		goto bI
	}
	eC = m.G1
	eD = Fn7960(m, 0, eC+759576, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[118]))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eE {
		c5 = eD
		goto bJ
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eF
	if eF != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bK:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[118])))
	c5 = ld
bJ:
	if c5 != 0 {
		eG = c5
		goto N
	}
bI:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto bL
	}
	d = b
	e = 1
	f = eB
	goto a
bF:
	eu = cB + 4
	if eu != 0 {
		c1 = c1 + eq
		cB = eu
		goto bE
	}
	goto bG
g:
	ky = 1
	d = b
	e = ky
	f = ky
	goto a
N:
	eH = m.G1
	eI = Fn7960(m, eG, eH+759656, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[119]))) = eI
	if eI != 0 {
		goto bM
	}
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != 0 {
		goto g
	}
bM:
	li = m.Env.PyErr_Occurred(m)
	a = m.M
	if li != 0 {
		goto g
	}
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[120])))
	if lk == 0 {
		goto bN
	}
	c6 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[110])))
	lm = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[121])))
	ln = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[122])))
	lo = m.Env.PyObject_SetAttr(m, ll, lm, ln)
	a = m.M
	if lo < 0 {
		goto g
	}
bN:
	c7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c7 == 0 {
		goto g
	}
	lp = m.G1
	lq = m.Env.PyDict_GetItemString(m, c7, lp+13450)
	a = m.M
	if lq != 0 {
		goto bO
	}
	eJ = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[110])))
	ls = m.Env.PyDict_SetItemString(m, c7, eJ+13450, lr)
	a = m.M
	if ls < 0 {
		goto g
	}
bO:
	ao = m.G1
	c8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[124]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[125]))) = c8
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[126]))) = ao + 867376
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[127]))) = ao + 867264
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[128]))) = ao + 867216
	lt = Fn7961(m)
	a = m.M
	if lt < 0 {
		goto g
	}
	lu = Fn7962(m)
	a = m.M
	if lu < 0 {
		goto g
	}
	lv = Fn7963(m)
	a = m.M
	if lv < 0 {
		goto g
	}
	lw = Fn7964(m)
	a = m.M
	if lw < 0 {
		goto g
	}
	lx = Fn7965(m)
	a = m.M
	if lx < 0 {
		goto g
	}
	ly = Fn7966(m)
	a = m.M
	if ly < 0 {
		goto g
	}
	lz = Fn7967(m)
	a = m.M
	if lz < 0 {
		goto g
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[129])))
	c9 = 0
	a9 = Fn7968(m, lB, c9, c9)
	a = m.M
	if a9 == c9 {
		goto g
	}
	eK = 0
	eL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[111])))
	lD = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[129])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, a9)
	a = m.M
	if eK <= lE {
		goto bP
	}
	b9 = 1
	ca = a9
	cb = eK
	cc = 0
k:
	kl = 0
	i = kl
	j = b9
	g = ca
	k = cb
	l = cc
	n = kl
b:
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < km {
		goto O
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	if kn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if i == 0 {
		cd = j
		ce = k
		cf = l
		cg = n
		goto n
	}
	r = i
	s = j
	t = k
	u = l
	v = n
c:
	ko = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ko {
		cd = s
		ce = t
		cf = u
		cg = v
		goto n
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kp
	if kp != 0 {
		cd = s
		ce = t
		cf = u
		cg = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cd = s
	ce = t
	cf = u
	cg = v
n:
	dN = 0
	if cg == dN {
		ch = cd
		ci = dN
		cj = ce
		ck = cf
		goto o
	}
	C = cd
	D = dN
	E = ce
	F = cf
	G = cg
f:
	kq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kq {
		ch = C
		ci = D
		cj = E
		ck = F
		goto o
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kr
	if kr != 0 {
		ch = C
		ci = D
		cj = E
		ck = F
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ch = C
	ci = D
	cj = E
	ck = F
o:
	if ck == 0 {
		cp = b
		cq = ch
		cr = ci
		cs = cj
		goto p
	}
	cl = ch
	cm = ci
	cn = cj
	co = ck
P:
	ks = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ks {
		cp = b
		cq = cl
		cr = cm
		cs = cn
		goto p
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kt
	if kt != 0 {
		cp = b
		cq = cl
		cr = cm
		cs = cn
		goto p
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	cp = b
	cq = cl
	cr = cm
	cs = cn
p:
	if cs == 0 {
		a5 = cp
		a6 = cq
		a7 = cr
		goto q
	}
	x = cp
	y = cq
	z = cr
	A = cs
d:
	ku = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ku {
		a5 = x
		a6 = y
		a7 = z
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kv
	if kv != 0 {
		a5 = x
		a6 = y
		a7 = z
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	a5 = x
	a6 = y
	a7 = z
q:
	cL = 1
	if a7 == 0 {
		d = a5
		e = cL
		f = a6
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kw {
		d = a5
		e = cL
		f = a6
		goto a
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kx
	if kx != 0 {
		d = a5
		e = cL
		f = a6
		goto a
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	d = a5
	e = cL
	f = a6
	goto a
bL:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[118])))
	eG = lg
	goto N
bP:
	eM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eM {
		goto Q
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eN
	if eN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ap = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lH
	sm = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sm
	lI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lJ
	sn = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sn
	lK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[138])))
	ba = Fn7968(m, lL, b+48, 10)
	a = m.M
	if ba == 0 {
		d = b
		e = 1
		f = 2
		goto a
	}
	aG = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lO
	so = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = so
	lP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	sp = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sp
	lR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lR
	da = 0
bQ:
	eO = *(*int32)(unsafe.Add(a, uint32(b+48+da)))
	bb = Fn7969(m, ba, eO)
	a = m.M
	if bb == 0 {
		goto R
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[111])))
	lU = m.Env.PyDict_SetItem(m, lT, eO, bb)
	a = m.M
	if lU < 0 {
		goto R
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
S:
	eR = da + 4
	if eR != 40 {
		da = eR
		goto bQ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eS {
		goto T
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eT
	if eT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
T:
	eU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	eV = 1
	lW = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[140])))
	aO = Fn7968(m, lW, b+48, eV)
	a = m.M
	if aO != 0 {
		goto bR
	}
	d = b
	e = eV
	f = 4
	goto a
j:
	kk = 0
	b9 = bx
	ca = by
	cb = kk
	cc = kk
	goto k
U:
	b9 = kh
	ca = ki
	cb = kj
	cc = 0
	goto k
r:
	kg = 0
	i = kg
	j = dJ
	g = dK
	k = dL
	l = kg
	n = dM
	goto b
l:
	i = cG
	j = cH
	g = cI
	k = cJ
	l = cK
	n = 0
	goto b
s:
	cG = dF
	cH = dG
	cI = dH
	cJ = 0
	cK = dI
	goto l
m:
	dg = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[111])))
	ny = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[141])))
	nz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[142])))
	nA = m.Env.PyDict_SetItem(m, nx, ny, nz)
	a = m.M
	if 0 <= nA {
		goto bS
	}
	d = b
	e = bC
	f = 25
	goto a
bT:
	bk = Fn7971(m, aU, bj)
	a = m.M
	if bk != 0 {
		goto bU
	}
	i = aU
	j = bD
	g = ak
	k = bi
	l = 0
	n = bj
	goto b
i:
	cG = aV
	cH = aW
	cI = aX
	cJ = aY
	cK = 0
	goto l
V:
	ff = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ff {
		goto W
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if fe == 0 {
		goto m
	}
	fh = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[144])))
	aQ = Fn7968(m, mf, b+48, 1)
	a = m.M
	if aQ != 0 {
		goto bV
	}
	d = b
	e = 1
	f = 8
	goto a
R:
	fd = 0
	cG = bb
	cH = 2
	cI = ba
	cJ = fd
	cK = fd
	goto l
bR:
	eW = 4
	lX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[139])))
	bc = Fn7969(m, aO, eX)
	a = m.M
	if bc == 0 {
		bx = eW
		by = aO
		goto j
	}
	eY = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[111])))
	l1 = m.Env.PyDict_SetItem(m, lZ, eX, bc)
	a = m.M
	if l1 < eY {
		aV = bc
		aW = eW
		aX = aO
		aY = eY
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Y:
	e3 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bC = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[146])))
	aP = Fn7968(m, l3, b+48, bC)
	a = m.M
	if aP == 0 {
		d = b
		e = bC
		f = 5
		goto a
	}
	e4 = 5
	l4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[145])))
	bd = Fn7969(m, aP, e5)
	a = m.M
	if bd == 0 {
		bx = e4
		by = aP
		goto j
	}
	e6 = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[111])))
	l7 = m.Env.PyDict_SetItem(m, l6, e5, bd)
	a = m.M
	if l7 < e6 {
		aV = bd
		aW = e4
		aX = aP
		aY = e6
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e7 {
		goto Z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e8
	if e8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Z:
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[130])))
	aj = Fn7970(m, l9)
	a = m.M
	if aj == 0 {
		d = b
		e = bC
		f = 7
		goto a
	}
	ma = m.G12
	if aj == ma {
		goto ab
	}
	mb = m.G11
	if aj == mb {
		goto ab
	}
	mc = m.G5
	if aj != mc {
		goto bW
	}
ab:
	md = m.G12
	fe = base.B2i32(aj == md)
	goto V
bW:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if fb <= fc {
		fe = fc
		goto V
	}
	b9 = 7
	ca = aj
	cb = fb
	cc = 0
	goto k
bV:
	fi = 8
	mg = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[143])))
	be = Fn7969(m, aQ, fj)
	a = m.M
	if be == 0 {
		bx = fi
		by = aQ
		goto j
	}
	fk = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[111])))
	mj = m.Env.PyDict_SetItem(m, mi, fj, be)
	a = m.M
	if mj < fk {
		aV = be
		aW = fi
		aX = aQ
		aY = fk
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fl {
		goto ac
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fm
	if fm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ac:
	fn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fn {
		goto ad
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fo
	if fo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ad:
	fp = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[148])))
	aR = Fn7968(m, ml, b+48, 1)
	a = m.M
	if aR == 0 {
		d = b
		e = 1
		f = 10
		goto a
	}
	fq = 10
	mm = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[147])))
	bf = Fn7969(m, aR, fr)
	a = m.M
	if bf == 0 {
		bx = fq
		by = aR
		goto j
	}
	fs = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[111])))
	mp = m.Env.PyDict_SetItem(m, mo, fr, bf)
	a = m.M
	if mp < fs {
		aV = bf
		aW = fq
		aX = aR
		aY = fs
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	fv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fv {
		goto af
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw
	if fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
af:
	fx = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[150])))
	aS = Fn7968(m, mr, b+48, 1)
	a = m.M
	if aS == 0 {
		d = b
		e = 1
		f = 11
		goto a
	}
	fy = 11
	ms = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[149])))
	bg = Fn7969(m, aS, fz)
	a = m.M
	if bg == 0 {
		bx = fy
		by = aS
		goto j
	}
	fA = 0
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[111])))
	mv = m.Env.PyDict_SetItem(m, mu, fz, bg)
	a = m.M
	if mv < fA {
		aV = bg
		aW = fy
		aX = aS
		aY = fA
		goto i
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ag:
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	fF = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[152])))
	aT = Fn7968(m, mx, b+48, 1)
	a = m.M
	if aT == 0 {
		d = b
		e = 1
		f = 12
		goto a
	}
	fG = 12
	my = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[151])))
	bh = Fn7969(m, aT, fH)
	a = m.M
	if bh == 0 {
		bx = fG
		by = aT
		goto j
	}
	fI = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[111])))
	mB = m.Env.PyDict_SetItem(m, mA, fH, bh)
	a = m.M
	if mB < fI {
		aV = bh
		aW = fG
		aX = aT
		aY = fI
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fJ {
		goto ai
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fK
	if fK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ai:
	fL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aj:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[136])))
	ak = Fn7970(m, mD)
	a = m.M
	if ak == 0 {
		d = b
		e = 1
		f = 14
		goto a
	}
	bi = 0
	bD = 14
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[137])))
	aU = Fn7970(m, mF)
	a = m.M
	if aU == bi {
		kh = bD
		ki = ak
		kj = bi
		goto U
	}
	mG = m.G1
	sq = *(*int64)(unsafe.Add(a, uint32(mG)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sq
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bj != 0 {
		goto bT
	}
	aV = aU
	aW = bD
	aX = ak
	aY = bi
	goto i
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fN {
		goto ak
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fO
	if fO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		goto al
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
al:
	mH = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	bl = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bl == 0 {
		b9 = bD
		ca = ak
		cb = bi
		cc = bk
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	bm = Fn7971(m, ak, bl)
	a = m.M
	if bm == 0 {
		dJ = bD
		dK = ak
		dL = bi
		dM = bl
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fT {
		goto an
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fU
	if fU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	fV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fV {
		goto ao
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fW
	if fW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ao:
	db = 0
	fX = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[111])))
	mJ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[154])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, bm)
	a = m.M
	if !(db <= mK) {
		cl = 14
		cm = 0
		cn = db
		co = bm
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fY {
		goto ap
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fZ
	if fZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ap:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[143])))
	bn = Fn7970(m, mM)
	a = m.M
	if bn == 0 {
		d = b
		e = 1
		f = 16
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		cl = 16
		cm = 0
		cn = db
		co = bn
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto aq
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f1
	if f1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f2 + 1
bX:
	H = Fn7972(m, N)
	a = m.M
	if H == 0 {
		f3 = 0
		C = 16
		D = f3
		E = f3
		F = N
		G = N
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f4 {
		goto ar
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f5
	if f5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	dc = 0
	al = 16
	S = Fn7973(m, dc, H)
	a = m.M
	if S == dc {
		dJ = al
		dK = H
		dL = dc
		dM = N
		goto r
	}
	f6 = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[155])))
	mN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[156])))
	O = Fn7974(m, S, H, f8, f8, f6, mN)
	a = m.M
	if O == 0 {
		i = 0
		j = al
		g = H
		k = f6
		l = S
		n = N
		goto b
	}
	if H == N {
		goto bY
	}
	f9 = 0
	mO = m.G1
	mP = m.Env.PyDict_SetItemString(m, O, mO+79956, N)
	a = m.M
	if mP < f9 {
		i = O
		j = al
		g = H
		k = f9
		l = S
		n = N
		goto b
	}
bY:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ga {
		goto as
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gb
	if gb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		dF = O
		dG = al
		dH = H
		dI = S
		goto s
	}
	gc = 0
	gd = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[157])))
	mR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[154])))
	mS = m.Env.PyDict_SetItem(m, X, mQ, mR)
	a = m.M
	if mS < gc {
		i = O
		j = al
		g = H
		k = gc
		l = S
		n = X
		goto b
	}
	ge = 0
	gf = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[158])))
	mU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[159])))
	mV = m.Env.PyDict_SetItem(m, X, mT, mU)
	a = m.M
	if mV < ge {
		i = O
		j = al
		g = H
		k = ge
		l = S
		n = X
		goto b
	}
	gg = 0
	gh = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[160])))
	mX = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[159])))
	mY = m.Env.PyDict_SetItem(m, X, mW, mX)
	a = m.M
	if mY < gg {
		i = O
		j = al
		g = H
		k = gg
		l = S
		n = X
		goto b
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m0 = m.G10
	m1 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[161])))
	if mZ != m0 {
		goto bZ
	}
	m2 = m.Env.PyDict_SetItem(m, O, gi, X)
	a = m.M
	gj = m2
b0:
	gk = 0
	if gj < gk {
		i = O
		j = al
		g = H
		k = gk
		l = S
		n = X
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	dd = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[155])))
	aZ = Fn7975(m, S, m5, H, O, dd)
	a = m.M
	if aZ == dd {
		cG = O
		cH = al
		cI = H
		cJ = dd
		cK = S
		goto l
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	gn = 0
	gp = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[111])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[155])))
	m9 = m.Env.PyDict_SetItem(m, m7, m8, aZ)
	a = m.M
	if m9 < gn {
		i = O
		j = al
		g = H
		k = gn
		l = S
		n = aZ
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gq {
		goto au
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr
	if gr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	gs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gs {
		goto av
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gt
	if gt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	gu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto ax
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[155])))
	bo = Fn7970(m, nb)
	a = m.M
	if bo != 0 {
		goto b1
	}
	d = b
	e = 1
	f = 21
	goto a
bZ:
	m3 = m.Env.PyObject_SetItem(m, O, gi, X)
	a = m.M
	gj = m3
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	de = 0
	gy = 21
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == de {
		kh = gy
		ki = bo
		kj = de
		goto U
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		goto ay
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gA
	if gA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ay:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gB + 1
b2:
	I = Fn7972(m, B)
	a = m.M
	if I == 0 {
		gC = 0
		i = gC
		j = gy
		g = B
		k = de
		l = B
		n = gC
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gD {
		goto az
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gE
	if gE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		gF = 0
		r = I
		s = 21
		t = gF
		u = B
		v = gF
		goto c
	}
	aq = 21
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[162])))
	ne = m.G11
	nf = m.Env.PyDict_SetItem(m, P, nd, ne)
	a = m.M
	if nf < 0 {
		dF = I
		dG = aq
		dH = P
		dI = B
		goto s
	}
	Y = Fn7976(m, I, P)
	a = m.M
	if Y == 0 {
		dF = I
		dG = aq
		dH = P
		dI = B
		goto s
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[163])))
	ng = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[156])))
	T = Fn7974(m, Y, I, gH, gH, P, ng)
	a = m.M
	if T == 0 {
		i = I
		j = aq
		g = P
		k = 0
		l = B
		n = Y
		goto b
	}
	if I == B {
		goto b3
	}
	nh = m.G1
	ni = m.Env.PyDict_SetItemString(m, T, nh+79956, B)
	a = m.M
	if ni < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = B
		n = Y
		goto b
	}
b3:
	gI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		i = I
		j = aq
		g = P
		k = T
		l = 0
		n = Y
		goto b
	}
	gK = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[164])))
	nk = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[165])))
	nl = m.Env.PyDict_SetItem(m, ar, nj, nk)
	a = m.M
	if nl < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = ar
		n = Y
		goto b
	}
	nm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nn = m.G10
	no = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[161])))
	if nm != nn {
		goto b4
	}
	np = m.Env.PyDict_SetItem(m, T, gL, ar)
	a = m.M
	gM = np
b5:
	if gM < 0 {
		i = I
		j = aq
		g = P
		k = T
		l = ar
		n = Y
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = df
	a0 = m.Env.PyObject_VectorcallDict(m, Y, b+48|4, int32(-2147483645), P)
	a = m.M
	if a0 == df {
		i = I
		j = aq
		g = P
		k = T
		l = df
		n = Y
		goto b
	}
	nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	gP = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[111])))
	nv = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[163])))
	nw = m.Env.PyDict_SetItem(m, nu, nv, a0)
	a = m.M
	if 0 <= nw {
		goto b6
	}
	i = I
	j = aq
	g = P
	k = T
	l = a0
	n = Y
	goto b
b4:
	nq = m.Env.PyObject_SetItem(m, T, gL, ar)
	a = m.M
	gM = nq
	goto b5
b6:
	gQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	gW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gW {
		goto aF
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gX
	if gX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto m
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto m
bS:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[145])))
	bp = Fn7970(m, nC)
	a = m.M
	if bp == 0 {
		d = b
		e = bC
		f = 28
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q != 0 {
		goto b7
	}
	hW = bp
	hX = 28
	hY = 0
b8:
	hZ = 0
	r = hW
	s = hX
	t = hZ
	u = hZ
	v = hY
	goto c
e:
	kf = 0
	C = J
	D = K
	E = kf
	F = kf
	G = L
	goto f
b9:
	h0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h0 {
		goto aG
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h1
	if h1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	h2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h2 {
		goto aH
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h3
	if h3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aH:
	dm = 0
	h4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	oI = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[166])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, bt)
	a = m.M
	if dm <= oJ {
		goto ca
	}
	x = b
	y = 47
	z = dm
	A = bt
	goto d
b7:
	g0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g0 {
		goto aI
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g1
	if g1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	g2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2 + 1
cb:
	cC = 28
	q = Fn7972(m, Q)
	a = m.M
	if q == 0 {
		dh = 0
		i = Q
		j = cC
		g = Q
		k = dh
		l = dh
		n = dh
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g3 {
		goto aJ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g4
	if g4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	di = 0
	w = Fn7973(m, di, q)
	a = m.M
	if w == di {
		dJ = cC
		dK = Q
		dL = di
		dM = q
		goto r
	}
	g5 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[167])))
	nD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[156])))
	o = Fn7974(m, w, q, g7, g7, g5, nD)
	a = m.M
	if o == 0 {
		i = w
		j = cC
		g = Q
		k = 0
		l = g5
		n = q
		goto b
	}
	if q == Q {
		goto cc
	}
	g8 = 0
	nE = m.G1
	nF = m.Env.PyDict_SetItemString(m, o, nE+79956, Q)
	a = m.M
	if nF < g8 {
		i = w
		j = cC
		g = Q
		k = o
		l = g8
		n = q
		goto b
	}
cc:
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	nG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nH = m.G10
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[168])))
	hd = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[169])))
	if nG != nH {
		goto cd
	}
	nI = m.Env.PyDict_SetItem(m, o, hd, hc)
	a = m.M
	he = nI
ce:
	dj = 0
	if dj <= he {
		goto cf
	}
	r = w
	s = 29
	t = o
	u = dj
	v = q
	goto c
cd:
	nJ = m.Env.PyObject_SetItem(m, o, hd, hc)
	a = m.M
	he = nJ
	goto ce
cf:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		r = w
		s = 31
		t = o
		u = dj
		v = q
		goto c
	}
	hf = 0
	cD = 31
	hg = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[170])))
	nL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[171])))
	nM = m.Env.PyDict_SetItem(m, Z, nK, nL)
	a = m.M
	if nM < hf {
		i = w
		j = cD
		g = Z
		k = o
		l = hf
		n = q
		goto b
	}
	hh = 0
	hi = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[157])))
	nO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[172])))
	nP = m.Env.PyDict_SetItem(m, Z, nN, nO)
	a = m.M
	if nP < hh {
		i = w
		j = cD
		g = Z
		k = o
		l = hh
		n = q
		goto b
	}
	hj = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[173])))
	nR = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[174])))
	nS = m.Env.PyDict_SetItem(m, Z, nQ, nR)
	a = m.M
	if !(0 <= nS) {
		i = w
		j = cD
		g = Z
		k = o
		l = 0
		n = q
		goto b
	}
	bE = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[175])))
	nU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[156])))
	nV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[111])))
	nW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[176])))
	as = Fn7977(m, bE+759336, nT, nU, nV, nW)
	a = m.M
	if as == 0 {
		i = w
		j = cD
		g = Z
		k = o
		l = 0
		n = q
		goto b
	}
	nX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = Z
	bF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF + 1
	if bF == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	nY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nZ = m.G10
	n0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[177])))
	if nY != nZ {
		goto cg
	}
	n1 = m.Env.PyDict_SetItem(m, o, hk, as)
	a = m.M
	hl = n1
ch:
	if 0 <= hl {
		goto ci
	}
	r = w
	s = 31
	t = o
	u = as
	v = q
	goto c
cg:
	n2 = m.Env.PyObject_SetItem(m, o, hk, as)
	a = m.M
	hl = n2
	goto ch
ci:
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hm {
		goto aL
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hn
	if hn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	dk = 35
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		r = w
		s = dk
		t = o
		u = 0
		v = q
		goto c
	}
	ho = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[173])))
	n4 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[178])))
	n5 = m.Env.PyDict_SetItem(m, at, n3, n4)
	a = m.M
	if n5 < 0 {
		r = w
		s = dk
		t = o
		u = at
		v = q
		goto c
	}
	bG = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[179])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[156])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[111])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[180])))
	au = Fn7977(m, bG+759352, n6, n7, n8, n9)
	a = m.M
	if au == 0 {
		r = w
		s = dk
		t = o
		u = at
		v = q
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	bH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bH {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bH + 1
	if bH == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oc = m.G10
	od = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[181])))
	if ob != oc {
		goto cj
	}
	oe = m.Env.PyDict_SetItem(m, o, hp, au)
	a = m.M
	hq = oe
ck:
	hr = 0
	if hr <= hq {
		goto cl
	}
	i = w
	j = 35
	g = au
	k = o
	l = hr
	n = q
	goto b
cj:
	of = m.Env.PyObject_SetItem(m, o, hp, au)
	a = m.M
	hq = of
	goto ck
cl:
	hs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hs {
		goto aM
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ht
	if ht != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		r = w
		s = 41
		t = o
		u = 0
		v = q
		goto c
	}
	hu = 41
	hv = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[173])))
	oh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[182])))
	oi = m.Env.PyDict_SetItem(m, av, og, oh)
	a = m.M
	if !(0 <= oi) {
		i = w
		j = hu
		g = av
		k = o
		l = 0
		n = q
		goto b
	}
	bI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[183])))
	ok = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[156])))
	ol = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[111])))
	om = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[184])))
	aw = Fn7977(m, bI+759368, oj, ok, ol, om)
	a = m.M
	if aw == 0 {
		i = w
		j = hu
		g = av
		k = o
		l = 0
		n = q
		goto b
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = av
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
	if bJ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	oo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	op = m.G10
	oq = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[185])))
	if oo != op {
		goto cm
	}
	or = m.Env.PyDict_SetItem(m, o, hw, aw)
	a = m.M
	hx = or
cn:
	if 0 <= hx {
		goto co
	}
	r = w
	s = 41
	t = o
	u = aw
	v = q
	goto c
cm:
	os = m.Env.PyObject_SetItem(m, o, hw, aw)
	a = m.M
	hx = os
	goto cn
co:
	hy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hy {
		goto aN
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hz
	if hz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aN:
	hA = 28
	dl = 0
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[167])))
	a1 = Fn7975(m, w, ou, q, o, dl)
	a = m.M
	if a1 == dl {
		r = w
		s = hA
		t = o
		u = dl
		v = q
		goto c
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	hB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[111])))
	ox = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[167])))
	oy = m.Env.PyDict_SetItem(m, ow, ox, a1)
	a = m.M
	if !(0 <= oy) {
		r = w
		s = hA
		t = o
		u = a1
		v = q
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hC {
		goto aO
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hD
	if hD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aO:
	hE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hE {
		goto aP
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hF
	if hF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	hG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hG {
		goto aQ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hH
	if hH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	hI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hI {
		goto aR
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hJ
	if hJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	am = 1
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[137])))
	ad = Fn7970(m, oA)
	a = m.M
	if ad == 0 {
		d = b
		e = am
		f = 47
		goto a
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[135])))
	a2 = Fn7970(m, oC)
	a = m.M
	if a2 == 0 {
		J = 47
		K = 0
		L = ad
		goto e
	}
	hK = 47
	hL = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[131])))
	bq = Fn7970(m, oE)
	a = m.M
	if bq == 0 {
		r = a2
		s = hK
		t = 0
		u = hL
		v = ad
		goto c
	}
	a3 = Fn7971(m, a2, bq)
	a = m.M
	if a3 == 0 {
		r = a2
		s = hK
		t = bq
		u = hL
		v = ad
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	hO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hO {
		goto aT
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hP
	if hP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	hQ = 0
	hR = 47
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[167])))
	br = Fn7970(m, oG)
	a = m.M
	if br == 0 {
		C = hR
		D = hQ
		E = 0
		F = a3
		G = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	bs = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bs == 0 {
		C = hR
		D = hQ
		E = br
		F = a3
		G = ad
		goto f
	}
	hS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aU:
	hU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hU {
		goto aV
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hV
	if hV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aV:
	bt = Fn7971(m, ad, bs)
	a = m.M
	if bt != 0 {
		goto b9
	}
	hW = bs
	hX = 47
	hY = ad
	goto b8
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h5 {
		goto aW
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = h6
	if h6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aW:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[145])))
	bu = Fn7970(m, oL)
	a = m.M
	if bu == 0 {
		d = b
		e = am
		f = 50
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	oM = m.G26
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oN
	R = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if R == 0 {
		x = b
		y = 50
		z = dm
		A = bu
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h7 {
		goto aX
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h8
	if h8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aX:
	h9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h9 + 1
cp:
	cE = 50
	h = Fn7972(m, R)
	a = m.M
	if h == 0 {
		ia = 0
		r = R
		s = cE
		t = R
		u = ia
		v = ia
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto aY
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	id = 0
	p = Fn7973(m, id, h)
	a = m.M
	if p == 0 {
		r = R
		s = cE
		t = 0
		u = id
		v = h
		goto c
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[186])))
	oO = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[156])))
	c = Fn7974(m, p, h, ig, ig, 0, oO)
	a = m.M
	if c == 0 {
		r = R
		s = cE
		t = p
		u = 0
		v = h
		goto c
	}
	if h == R {
		goto cq
	}
	oP = m.G1
	oQ = m.Env.PyDict_SetItemString(m, c, oP+79956, R)
	a = m.M
	if oQ < 0 {
		r = R
		s = cE
		t = p
		u = c
		v = h
		goto c
	}
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ih {
		goto aZ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ii
	if ii != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oS = m.G10
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[187])))
	il = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[169])))
	if oR != oS {
		goto cr
	}
	oT = m.Env.PyDict_SetItem(m, c, il, ik)
	a = m.M
	im = oT
cs:
	dn = 0
	if dn <= im {
		goto ct
	}
	C = 51
	D = dn
	E = p
	F = c
	G = h
	goto f
cr:
	oU = m.Env.PyObject_SetItem(m, c, il, ik)
	a = m.M
	im = oU
	goto cs
ct:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		C = 53
		D = dn
		E = p
		F = c
		G = h
		goto f
	}
	cF = 53
	in = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[188])))
	oW = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[189])))
	oX = m.Env.PyDict_SetItem(m, aa, oV, oW)
	a = m.M
	if oX < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	io = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[190])))
	oZ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[191])))
	o0 = m.Env.PyDict_SetItem(m, aa, oY, oZ)
	a = m.M
	if o0 < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	ip = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[173])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[174])))
	o3 = m.Env.PyDict_SetItem(m, aa, o1, o2)
	a = m.M
	if o3 < 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	bK = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[192])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[156])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[111])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[193])))
	ax = Fn7977(m, bK+759384, o4, o5, o6, o7)
	a = m.M
	if ax == 0 {
		r = aa
		s = cF
		t = p
		u = c
		v = h
		goto c
	}
	o8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aa
	bL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bL {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL + 1
	if bL == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pa = m.G10
	pb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[177])))
	if o9 != pa {
		goto cu
	}
	pc = m.Env.PyDict_SetItem(m, c, iq, ax)
	a = m.M
	ir = pc
cv:
	is = 0
	if is <= ir {
		goto cw
	}
	i = is
	j = 53
	g = ax
	k = p
	l = c
	n = h
	goto b
cu:
	pd = m.Env.PyObject_SetItem(m, c, iq, ax)
	a = m.M
	ir = pd
	goto cv
cw:
	it = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < it {
		goto a0
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iu
	if iu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a0:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		C = 58
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iv = 58
	iw = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[173])))
	pf = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[194])))
	pg = m.Env.PyDict_SetItem(m, ay, pe, pf)
	a = m.M
	if !(0 <= pg) {
		i = 0
		j = iv
		g = ay
		k = p
		l = c
		n = h
		goto b
	}
	bM = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[195])))
	pi = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[156])))
	pj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[111])))
	pk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[196])))
	az = Fn7977(m, bM+759400, ph, pi, pj, pk)
	a = m.M
	if az == 0 {
		i = 0
		j = iv
		g = ay
		k = p
		l = c
		n = h
		goto b
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	bN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bN {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN + 1
	if bN == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = m.G10
	po = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[188])))
	if pm != pn {
		goto cx
	}
	pp = m.Env.PyDict_SetItem(m, c, ix, az)
	a = m.M
	iy = pp
cy:
	if 0 <= iy {
		goto cz
	}
	r = az
	s = 58
	t = p
	u = c
	v = h
	goto c
cx:
	pq = m.Env.PyObject_SetItem(m, c, ix, az)
	a = m.M
	iy = pq
	goto cy
cz:
	iz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iz {
		goto a1
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iA
	if iA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		C = 67
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iB = 67
	iC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[197])))
	ps = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[117])))
	pt = m.Env.PyDict_SetItem(m, ab, pr, ps)
	a = m.M
	if pt < 0 {
		r = ab
		s = iB
		t = p
		u = c
		v = h
		goto c
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		r = ab
		s = iB
		t = p
		u = c
		v = h
		goto c
	}
	do = 67
	iD = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[197])))
	pv = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[198])))
	pw = m.Env.PyDict_SetItem(m, ac, pu, pv)
	a = m.M
	if pw < 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	iE = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[173])))
	py = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[159])))
	pz = m.Env.PyDict_SetItem(m, ac, px, py)
	a = m.M
	if pz < 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	bO = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[199])))
	pB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[156])))
	pC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	pD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[200])))
	an = Fn7977(m, bO+759416, pA, pB, pC, pD)
	a = m.M
	if an == 0 {
		i = ab
		j = do
		g = ac
		k = p
		l = c
		n = h
		goto b
	}
	pE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+68)) = ab
	iF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = ac
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = iG + 1
cB:
	iH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iH {
		goto a2
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iI
	if iI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	iJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iJ {
		goto a3
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iK
	if iK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pG = m.G10
	pH = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[129])))
	if pF != pG {
		goto cC
	}
	pI = m.Env.PyDict_SetItem(m, c, iL, an)
	a = m.M
	iM = pI
cD:
	if 0 <= iM {
		goto cE
	}
	C = 67
	D = an
	E = p
	F = c
	G = h
	goto f
cC:
	pJ = m.Env.PyObject_SetItem(m, c, iL, an)
	a = m.M
	iM = pJ
	goto cD
cE:
	iN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iN {
		goto a4
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iO
	if iO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a4:
	dp = 70
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		C = dp
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	iP = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[173])))
	pL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[159])))
	pM = m.Env.PyDict_SetItem(m, aA, pK, pL)
	a = m.M
	if pM < 0 {
		C = dp
		D = aA
		E = p
		F = c
		G = h
		goto f
	}
	bP = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[201])))
	pO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[156])))
	pP = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[111])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[202])))
	aB = Fn7977(m, bP+759432, pN, pO, pP, pQ)
	a = m.M
	if aB == 0 {
		C = dp
		D = aA
		E = p
		F = c
		G = h
		goto f
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bQ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
	if bQ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ
	if bQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = m.G10
	pU = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[203])))
	if pS != pT {
		goto cF
	}
	pV = m.Env.PyDict_SetItem(m, c, iQ, aB)
	a = m.M
	iR = pV
cG:
	iS = 0
	if iS <= iR {
		goto cH
	}
	i = iS
	j = 70
	g = aB
	k = p
	l = c
	n = h
	goto b
cF:
	pW = m.Env.PyObject_SetItem(m, c, iQ, aB)
	a = m.M
	iR = pW
	goto cG
cH:
	iT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iT {
		goto a5
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iU
	if iU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		C = 78
		D = 0
		E = p
		F = c
		G = h
		goto f
	}
	dq = 0
	iV = 78
	iW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[173])))
	pY = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[182])))
	pZ = m.Env.PyDict_SetItem(m, aC, pX, pY)
	a = m.M
	if pZ < dq {
		i = dq
		j = iV
		g = aC
		k = p
		l = c
		n = h
		goto b
	}
	bR = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[204])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[156])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[111])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[205])))
	aD = Fn7977(m, bR+759448, p0, p1, p2, p3)
	a = m.M
	if aD == 0 {
		i = dq
		j = iV
		g = aC
		k = p
		l = c
		n = h
		goto b
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = aC
	bS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bS {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS + 1
	if bS == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p6 = m.G10
	p7 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[185])))
	if p5 != p6 {
		goto cI
	}
	p8 = m.Env.PyDict_SetItem(m, c, iX, aD)
	a = m.M
	iY = p8
cJ:
	if 0 <= iY {
		goto cK
	}
	C = 78
	D = aD
	E = p
	F = c
	G = h
	goto f
cI:
	p9 = m.Env.PyObject_SetItem(m, c, iX, aD)
	a = m.M
	iY = p9
	goto cJ
cK:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a6:
	dr = 0
	i1 = 50
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[186])))
	a4 = Fn7975(m, p, qb, h, c, dr)
	a = m.M
	if a4 == dr {
		C = i1
		D = dr
		E = p
		F = c
		G = h
		goto f
	}
	qc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	i2 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[111])))
	qe = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[186])))
	qf = m.Env.PyDict_SetItem(m, qd, qe, a4)
	a = m.M
	if !(0 <= qf) {
		C = i1
		D = a4
		E = p
		F = c
		G = h
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i3 {
		goto a7
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i4
	if i4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a7:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto a8
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i6
	if i6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	i7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i7 {
		goto a9
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i8
	if i8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a9:
	i9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i9 {
		goto ba
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ja
	if ja != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = b
		e = am
		f = 82
		goto a
	}
	jb = 0
	ds = 82
	jc = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[188])))
	qh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[194])))
	qi = m.Env.PyDict_SetItem(m, ae, qg, qh)
	a = m.M
	if qi < jb {
		J = ds
		K = jb
		L = ae
		goto e
	}
	dt = 0
	jd = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[173])))
	qk = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[159])))
	ql = m.Env.PyDict_SetItem(m, ae, qj, qk)
	a = m.M
	if ql < dt {
		J = ds
		K = dt
		L = ae
		goto e
	}
	bT = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[206])))
	qn = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[156])))
	qo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[111])))
	qp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[207])))
	aH = Fn7977(m, bT+759464, qm, qn, qo, qp)
	a = m.M
	if aH == 0 {
		J = ds
		K = dt
		L = ae
		goto e
	}
	qq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+76)) = ae
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU + 1
	if bU == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU
	if bU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	je = 0
	jf = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[111])))
	qs = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[206])))
	qt = m.Env.PyDict_SetItem(m, qr, qs, aH)
	a = m.M
	if !(je <= qt) {
		x = b
		y = 82
		z = je
		A = aH
		goto d
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jg {
		goto bb
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jh
	if jh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bb:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = b
		e = am
		f = 86
		goto a
	}
	ji = 0
	du = 86
	jj = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[208])))
	qv = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[209])))
	qw = m.Env.PyDict_SetItem(m, af, qu, qv)
	a = m.M
	if qw < ji {
		x = b
		y = du
		z = ji
		A = af
		goto d
	}
	dv = 0
	jk = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[173])))
	qy = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[159])))
	qz = m.Env.PyDict_SetItem(m, af, qx, qy)
	a = m.M
	if qz < dv {
		x = b
		y = du
		z = dv
		A = af
		goto d
	}
	bV = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[210])))
	qB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[156])))
	qC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[111])))
	qD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[211])))
	aI = Fn7977(m, bV+759480, qA, qB, qC, qD)
	a = m.M
	if aI == 0 {
		x = b
		y = du
		z = dv
		A = af
		goto d
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = af
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bW + 1
	if bW == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bW
	if bW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	jl = 0
	jm = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[111])))
	qG = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[210])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, aI)
	a = m.M
	if !(jl <= qH) {
		J = 86
		K = jl
		L = aI
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto bc
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		d = b
		e = am
		f = 90
		goto a
	}
	jp = 0
	dw = 90
	jq = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[208])))
	qJ = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[209])))
	qK = m.Env.PyDict_SetItem(m, ag, qI, qJ)
	a = m.M
	if qK < jp {
		J = dw
		K = jp
		L = ag
		goto e
	}
	dx = 0
	jr = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[173])))
	qM = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[159])))
	qN = m.Env.PyDict_SetItem(m, ag, qL, qM)
	a = m.M
	if qN < dx {
		J = dw
		K = dx
		L = ag
		goto e
	}
	bX = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[212])))
	qP = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[156])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
	qR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[213])))
	aJ = Fn7977(m, bX+759496, qO, qP, qQ, qR)
	a = m.M
	if aJ == 0 {
		J = dw
		K = dx
		L = ag
		goto e
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ag
	bY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bY {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY + 1
	if bY == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	js = 0
	jt = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[111])))
	qU = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[212])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, aJ)
	a = m.M
	if !(js <= qV) {
		x = b
		y = 90
		z = js
		A = aJ
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ju {
		goto bd
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jv
	if jv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bd:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = b
		e = am
		f = 99
		goto a
	}
	jw = 0
	bZ = 99
	jx = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[188])))
	qX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[214])))
	qY = m.Env.PyDict_SetItem(m, U, qW, qX)
	a = m.M
	if qY < jw {
		x = b
		y = bZ
		z = jw
		A = U
		goto d
	}
	jy = 0
	jz = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[215])))
	q0 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[216])))
	q1 = m.Env.PyDict_SetItem(m, U, qZ, q0)
	a = m.M
	if q1 < jy {
		x = b
		y = bZ
		z = jy
		A = U
		goto d
	}
	jA = 0
	jB = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[157])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[217])))
	q4 = m.Env.PyDict_SetItem(m, U, q2, q3)
	a = m.M
	if q4 < jA {
		x = b
		y = bZ
		z = jA
		A = U
		goto d
	}
	dy = 0
	jC = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[173])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[218])))
	q7 = m.Env.PyDict_SetItem(m, U, q5, q6)
	a = m.M
	if q7 < dy {
		x = b
		y = bZ
		z = dy
		A = U
		goto d
	}
	b0 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[219])))
	q9 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[156])))
	ra = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[111])))
	rb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[220])))
	aE = Fn7977(m, b0+759512, q8, q9, ra, rb)
	a = m.M
	if aE == 0 {
		x = b
		y = bZ
		z = dy
		A = U
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	rd = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(aE)+64)) = dz
	jD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < jD {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = jD + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = U
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
	if b1 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	jE = 0
	jF = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[111])))
	rf = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[219])))
	rg = m.Env.PyDict_SetItem(m, re, rf, aE)
	a = m.M
	if !(jE <= rg) {
		J = 99
		K = jE
		L = aE
		goto e
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
be:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = b
		e = am
		f = 119
		goto a
	}
	jI = 0
	b2 = 119
	jJ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[170])))
	ri = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[171])))
	rj = m.Env.PyDict_SetItem(m, V, rh, ri)
	a = m.M
	if rj < jI {
		J = b2
		K = jI
		L = V
		goto e
	}
	jK = 0
	jL = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[215])))
	rl = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[216])))
	rm = m.Env.PyDict_SetItem(m, V, rk, rl)
	a = m.M
	if rm < jK {
		J = b2
		K = jK
		L = V
		goto e
	}
	jM = 0
	jN = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[157])))
	ro = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[178])))
	rp = m.Env.PyDict_SetItem(m, V, rn, ro)
	a = m.M
	if rp < jM {
		J = b2
		K = jM
		L = V
		goto e
	}
	dA = 0
	jO = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[173])))
	rr = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[209])))
	rs = m.Env.PyDict_SetItem(m, V, rq, rr)
	a = m.M
	if rs < dA {
		J = b2
		K = dA
		L = V
		goto e
	}
	b3 = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222])))
	ru = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[156])))
	rv = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	rw = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[223])))
	aK = Fn7977(m, b3+759528, rt, ru, rv, rw)
	a = m.M
	if aK == 0 {
		J = b2
		K = dA
		L = V
		goto e
	}
	rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = V
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4 + 1
	if b4 == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	jP = 0
	jQ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[111])))
	rz = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[222])))
	rA = m.Env.PyDict_SetItem(m, ry, rz, aK)
	a = m.M
	if !(jP <= rA) {
		x = b
		y = 119
		z = jP
		A = aK
		goto d
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jR {
		goto bf
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jS
	if jS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		d = b
		e = am
		f = 136
		goto a
	}
	jT = 0
	jU = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[111])))
	rC = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[224])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, bv)
	a = m.M
	if !(jT <= rD) {
		x = b
		y = 136
		z = jT
		A = bv
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jV {
		goto bg
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jW
	if jW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bg:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d = b
		e = am
		f = 139
		goto a
	}
	jX = 0
	dB = 139
	jY = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[225])))
	rF = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[226])))
	rG = m.Env.PyDict_SetItem(m, ah, rE, rF)
	a = m.M
	if rG < jX {
		x = b
		y = dB
		z = jX
		A = ah
		goto d
	}
	dC = 0
	jZ = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[173])))
	rI = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[159])))
	rJ = m.Env.PyDict_SetItem(m, ah, rH, rI)
	a = m.M
	if rJ < dC {
		x = b
		y = dB
		z = dC
		A = ah
		goto d
	}
	b5 = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[227])))
	rL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[156])))
	rM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[111])))
	rN = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[228])))
	aL = Fn7977(m, b5+759544, rK, rL, rM, rN)
	a = m.M
	if aL == 0 {
		x = b
		y = dB
		z = dC
		A = ah
		goto d
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6 + 1
	if b6 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b6
	if b6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	j0 = 0
	j1 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[111])))
	rQ = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[227])))
	rR = m.Env.PyDict_SetItem(m, rP, rQ, aL)
	a = m.M
	if !(j0 <= rR) {
		J = 139
		K = j0
		L = aL
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j2 {
		goto bh
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j3
	if j3 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bh:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = b
		e = am
		f = 149
		goto a
	}
	j4 = 0
	dD = 149
	j5 = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[225])))
	rT = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[226])))
	rU = m.Env.PyDict_SetItem(m, ai, rS, rT)
	a = m.M
	if rU < j4 {
		J = dD
		K = j4
		L = ai
		goto e
	}
	dE = 0
	j6 = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[173])))
	rW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[159])))
	rX = m.Env.PyDict_SetItem(m, ai, rV, rW)
	a = m.M
	if rX < dE {
		J = dD
		K = dE
		L = ai
		goto e
	}
	b7 = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[229])))
	rZ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[156])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[111])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[230])))
	aM = Fn7977(m, b7+759560, rY, rZ, r0, r1)
	a = m.M
	if aM == 0 {
		J = dD
		K = dE
		L = ai
		goto e
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = ai
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8 + 1
	if b8 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	j7 = 0
	j8 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[111])))
	r4 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[229])))
	r5 = m.Env.PyDict_SetItem(m, r3, r4, aM)
	a = m.M
	if !(j7 <= r5) {
		x = b
		y = 149
		z = j7
		A = aM
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j9 {
		goto bi
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ka
	if ka != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto g
	}
	kb = 0
	kc = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[111])))
	r7 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[231])))
	r8 = m.Env.PyDict_SetItem(m, r6, r7, bw)
	a = m.M
	if !(kb <= r8) {
		x = b
		y = 1
		z = kb
		A = bw
		goto d
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kd {
		aF = b
		goto h
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ke
	if ke != 0 {
		aF = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aF = b
	goto h
bn:
	sg = m.Env.PyErr_Occurred(m)
	a = m.M
	if sg != 0 {
		aF = d
		goto h
	}
	sh = m.G1
	si = m.G3
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	m.Env.PyErr_SetString(m, sj, sh+13445)
	a = m.M
	aF = d
	goto h
bp:
	kH = 0
	goto bq
}
