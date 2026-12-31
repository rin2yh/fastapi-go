//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p38"
	"unsafe"
)

func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n9, b, f1, oa, ob, oc, od, oe, f2, f3, ej, f4, of, og, oh, oi int32
	var f5, oj, ek, ok, cT, f6, f7, ol, om, on, f8, T, aW, cU, cV, f9 int32
	var el, oo, ga, cW, op, bT, gb, gc, gd, ge, gf, em, ad, gg, gh, oq int32
	var or, en, eo, gi, gj, gk, gl, cX, bU, gm, gn, ae, gp, gq, ep, gr int32
	var gs, eq, gt, gu, er, os, ot, gv, gw, gx, ou, es, dQ, gy, aj, gz int32
	var gA, aO, et, gB, eu, ov, gC, gD, cY, ow, bV, gE, gF, gG, gH, gI int32
	var ox, gJ, gK, gL, cZ, gM, gN, ev, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, dR, gO, X, gP, dS, gQ, gR, oI, ew, oJ, c0, gS, gT, oK int32
	var oL, oM, gU, bW, oN, oO, bX, gV, gW, gX, gY, gZ, g0, g1, ex, ey int32
	var g2, g3, aP, dT, g4, ez, oP, g5, eA, c1, g6, c2, g7, g8, oQ, R int32
	var g9, ha, hb, hc, aX, hd, eB, he, eC, oR, c3, hf, c4, hg, hh, oS int32
	var aY, hi, hj, hk, hl, oT, oU, oV, oW, hm, hn, eD, bY, eE, ho, oX int32
	var eF, oY, c5, hp, hq, oZ, o0, o1, hr, eG, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, hs, c6, ht, hu, eH, eI, Y, hv, hw, hx, hy, hz int32
	var aZ, ak, eJ, hA, hB, hC, pc, pd, pe, pf, pg, hD, ph, pi, aQ, hE int32
	var hF, hG, hH, bZ, dU, hI, hJ, hK, Z, pj, pk, hL, pl, dV, eK, hM int32
	var hN, hO, hP, hQ, c7, hR, eL, eM, eN, pm, pn, hS, hT, po, pp, pq int32
	var pr, eO, hU, ps, pt, aR, hV, hW, eP, hX, pu, eQ, pv, c8, hY, hZ int32
	var pw, px, py, h0, aG, pz, pA, eR, eS, h1, h2, h3, h4, c9, b0, h5 int32
	var h6, pB, h7, h8, h9, ia, eT, aH, pC, pD, ib, dW, ic, pE, id, pF int32
	var pG, pH, eU, dX, ie, ig, ih, ii, b1, b2, ij, ik, eV, pI, il, im int32
	var in, io, aS, aT, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, eW, da, b3, iC, iD, iE, iF, eX, pJ, af, iG, iH, iI, dY, iJ int32
	var iK, iL, iM, eY, eZ, e0, e1, Q, c, d, pK, e2, iN, pL, pM, aU int32
	var a0, iO, pN, e3, pO, db, iP, iQ, pP, pQ, pR, e4, dc, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, dd, i0, i1, i2, i3, e5, i4, i5, i6, pS int32
	var pT, pU, pV, pW, pX, pY, e6, i7, i8, U, f, pZ, b4, i9, ja, jb int32
	var jc, jd, ag, p0, de, p1, p2, e7, p3, p4, p5, p6, je, aI, p7, p8 int32
	var p9, qa, qb, e8, jf, jg, jh, ji, jj, jk, qc, e9, jl, qd, qe, g int32
	var fa, jm, jn, dZ, qf, qg, qh, qi, jo, qj, jp, b5, jq, qk, ql, jr int32
	var b6, al, fb, js, jt, ju, qm, qn, qo, qp, qq, qr, qs, qt, jv, jw int32
	var qu, a1, b7, ah, i, qv, jx, jy, qw, df, fc, jz, fd, jA, jB, jC int32
	var jD, dg, jE, fe, ff, fg, qx, qy, fh, jF, qz, qA, qB, qC, fi, jG int32
	var qD, qE, dh, jH, d0, di, jI, jJ, jK, fj, b8, qF, qG, aV, qH, jL int32
	var qI, jM, qJ, qK, aJ, a2, jN, jO, qL, qM, fk, fl, jP, jQ, jR, jS int32
	var fm, dj, jT, jU, qN, qO, jV, jW, jX, qP, b9, jY, fn, jZ, j0, e int32
	var dk, dl, G, D, I, dm, dn, qQ, qR, qS, j1, h, j, am, V, j2 int32
	var j3, j4, aa, fo, j5, j6, j7, ca, k, j8, j9, ka, kb, kc, l, kd int32
	var ke, aK, qT, qU, kf, kg, kh, qV, fp, qW, do, ki, kj, qX, qY, qZ int32
	var kk, aL, q0, q1, d1, fq, kl, km, kn, ko, dp, kp, kq, kr, S, d2 int32
	var ks, kt, ku, kv, fr, kw, kx, q2, q3, q4, q5, ky, kz, fs, q6, kA int32
	var kB, dq, q7, an, kC, kD, kE, kF, kG, q8, ft, q9, dr, kH, kI, ra int32
	var rb, rc, kJ, fu, a3, rd, kK, re, kL, rf, rg, aM, kM, kN, rh, ri int32
	var fv, fw, kO, kP, kQ, kR, cb, a4, kS, kT, rj, ds, kU, a5, kV, kW int32
	var fx, kX, kY, kZ, k0, k1, fy, fz, k2, k3, k4, k5, k6, k7, k8, cc int32
	var d3, k9, la, lb, lc, cd, ld, rk, rl, le, lf, E, H, F, lg, lh int32
	var li, rm, rn, ro, rp, rq, rr, rs, ai, lj, lk, ll, rt, fA, ru, dt int32
	var lm, ln, rv, rw, rx, lo, fB, ce, cf, lp, lq, lr, ls, ry, lt, lu int32
	var du, cg, lv, lw, fC, rz, dv, lx, dw, ly, lz, rA, W, lA, lB, lC int32
	var lD, rB, rC, rD, rE, lE, lF, rF, rG, rH, dx, lG, d4, lH, rI, rJ int32
	var rK, rL, lI, d5, lJ, lK, ch, lL, lM, lN, d6, lO, lP, rM, rN, rO int32
	var rP, rQ, lQ, lR, lS, a6, rR, lT, rS, lU, rT, rU, aN, lV, lW, rV int32
	var rW, fD, fE, lX, lY, lZ, l7, a7, ci, l8, l9, rX, dy, ma, cj, mb int32
	var mc, fF, md, me, mf, mg, mh, fG, fH, fI, mi, mj, mk, ml, ck, d7 int32
	var mm, mn, mo, mp, rY, rZ, mq, r0, r1, r2, r3, r4, cl, mr, ms, mt int32
	var r5, mu, mv, r6, r7, r8, r9, mw, mx, my, mz, mA, mB, mC, mD, mE int32
	var mF, mG, mH, mI, mJ, mK, fJ, mL, mM, sa, fK, mN, sb, sc, ab, sd int32
	var se, mO, d8, mP, sf, sg, sh, si, mQ, d9, mR, mS, mT, mU, cm, mV int32
	var mW, mX, ea, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, fL, dz, dA int32
	var dB, m8, m9, na, J, K, L, N, O, P, fM, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, dC, fN int32
	var fO, nl, nm, nn, no, np, nq, nr, ns, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, nt, eb, ec, ed, ee, ef, eg, eh, ao, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, nu, nv int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, nw, nx, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, f0, by, bz, bA, bB, ac, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ny, nz, p, q, r, o int32
	var s, t, u, v, w, n, x, y, z, A, B, C, ei, nA, nB, nC int32
	var nD, nE, dD, dE, dF, nF, nG, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6 int32
	var sj, sk, n7, n8 int64
	var sl float64
	_, _, _, _, _, _, _, _, _ = oC, oH, o6, pb, pg, pW, rq, rQ, r4
	n9 = m.G0
	b = n9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f1 + 1
co:
	oa = m.G5
	if l3 == oa {
		goto cp
	}
	ob = m.G26
	if l4 == ob {
		goto al
	}
	oc = m.G14
	if l4 == oc {
		goto al
	}
	od = m.G5
	if l4 != od {
		goto cq
	}
al:
	oe = m.G26
	f4 = base.B2i32(l4 == oe)
cr:
	if f4 != 0 {
		goto cs
	}
cp:
	of = m.G26
	if l6 == of {
		goto am
	}
	og = m.G14
	if l6 == og {
		goto am
	}
	oh = m.G5
	if l6 != oh {
		goto ct
	}
am:
	oi = m.G26
	gO = base.B2i32(l6 == oi)
cu:
	if gO == 0 {
		goto cv
	}
	X = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	gP = 3085
	if X != 0 {
		goto cw
	}
	dS = 0
	J = l0
	K = dS
	L = gP
	N = dS
	O = dS
	P = dS
b:
	fM = 0
	a8 = J
	a9 = fM
	ba = fM
	bb = K
	bc = L
	bd = N
	be = O
	bf = P
	bg = fM
h:
	nb = a8
	nc = a9
	nd = ba
	ne = bb
	nf = bc
	ng = bd
	nh = be
	ni = bf
	nj = bg
	nk = 0
cx:
	dC = 0
	p = nb
	q = nc
	r = nd
	o = b
	s = ne
	t = nf
	u = ng
	v = nh
	w = ni
	n = dC
	x = dC
	y = nj
	z = nk
	A = dC
	B = dC
	C = dC
a:
	ei = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if ei == 0 {
		goto z
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nA {
		goto z
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nB
	if nB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	nC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nC {
		goto A
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nD
	if nD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	nE = m.G1
	Fn780(m, nE+5469, t, nE+2244)
	a = m.M
	dD = p
	dE = q
	dF = r
	nF = 0
	nG = o
	dG = s
	dH = u
	dI = v
	dJ = w
	dK = x
	dL = y
	dM = z
	dN = A
	dO = B
	dP = C
cy:
	if dG == 0 {
		goto B
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < nH {
		goto B
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nI
	if nI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if dH == 0 {
		goto C
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto C
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nK
	if nK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
C:
	if dI == 0 {
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nL {
		goto D
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nM
	if nM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	if dJ == 0 {
		goto E
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nN {
		goto E
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = nO
	if nO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
E:
	if dF == 0 {
		goto F
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nP {
		goto F
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nQ
	if nQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
F:
	if dL == 0 {
		goto G
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nR {
		goto G
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nS
	if nS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
G:
	if dE == 0 {
		goto H
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nT {
		goto H
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nU
	if nU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
H:
	if dK == 0 {
		goto I
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nV {
		goto I
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nW
	if nW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
I:
	if dM == 0 {
		goto J
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nX {
		goto J
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = nY
	if nY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
J:
	if dN == 0 {
		goto K
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nZ {
		goto K
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n0
	if n0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
K:
	if dO == 0 {
		goto L
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n1 {
		goto L
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n2
	if n2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
L:
	if dP == 0 {
		goto M
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < n3 {
		goto M
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = n4
	if n4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
M:
	if dD == 0 {
		goto N
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n5 {
		goto N
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n6
	if n6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
N:
	m.G0 = nG + 160
	return nF
i:
	ny = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ny {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nz
	if nz != 0 {
		p = bC
		q = bD
		r = bE
		o = bG
		s = bH
		t = bI
		u = bJ
		v = bK
		w = bL
		n = bM
		x = bN
		y = bO
		z = bP
		A = bQ
		B = bR
		C = bS
		goto a
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	p = bC
	q = bD
	r = bE
	o = bG
	s = bH
	t = bI
	u = bJ
	v = bK
	w = bL
	n = bM
	x = bN
	y = bO
	z = bP
	A = bQ
	B = bR
	C = bS
	goto a
e:
	ac = 0
	bC = by
	bD = ac
	bE = ac
	bF = bz
	bG = b
	bH = bA
	bI = bB
	bJ = ac
	bK = ac
	bL = ac
	bM = ac
	bN = ac
	bO = ac
	bP = ac
	bQ = ac
	bR = ac
	bS = ac
	goto i
j:
	f0 = 0
	if cG == f0 {
		p = cD
		q = cE
		r = cF
		o = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		n = f0
		x = cN
		y = cO
		z = cP
		A = cQ
		B = cR
		C = cS
		goto a
	}
	bC = cD
	bD = cE
	bE = cF
	bF = cG
	bG = cH
	bH = cI
	bI = cJ
	bJ = cK
	bK = cL
	bL = cM
	bM = f0
	bN = cN
	bO = cO
	bP = cP
	bQ = cQ
	bR = cR
	bS = cS
	goto i
c:
	nw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nw {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nx
	if nx != 0 {
		cD = ap
		cE = aq
		cF = ar
		cG = as
		cH = at
		cI = av
		cJ = aw
		cK = ax
		cL = ay
		cM = az
		cN = aA
		cO = aB
		cP = aC
		cQ = aD
		cR = aE
		cS = aF
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	cD = ap
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = av
	cJ = aw
	cK = ax
	cL = ay
	cM = az
	cN = aA
	cO = aB
	cP = aC
	cQ = aD
	cR = aE
	cS = aF
	goto j
k:
	if cr == 0 {
		cD = cn
		cE = co
		cF = cp
		cG = cq
		cH = b
		cI = cs
		cJ = ct
		cK = cu
		cL = cv
		cM = cw
		cN = cx
		cO = cy
		cP = cz
		cQ = cA
		cR = cB
		cS = cC
		goto j
	}
	ap = cn
	aq = co
	ar = cp
	as = cq
	at = b
	au = cr
	av = cs
	aw = ct
	ax = cu
	ay = cv
	az = cw
	aA = cx
	aB = cy
	aC = cz
	aD = cA
	aE = cB
	aF = cC
	goto c
l:
	nu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nu {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nv
	if nv != 0 {
		cn = bh
		co = bi
		cp = bj
		cq = bk
		cr = bl
		cs = bm
		ct = bn
		cu = bo
		cv = bp
		cw = bq
		cx = bs
		cy = bt
		cz = bu
		cA = bv
		cB = bw
		cC = bx
		goto k
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cn = bh
	co = bi
	cp = bj
	cq = bk
	cr = bl
	cs = bm
	ct = bn
	cu = bo
	cv = bp
	cw = bq
	cx = bs
	cy = bt
	cz = bu
	cA = bv
	cB = bw
	cC = bx
	goto k
n:
	ao = 0
	bh = eb
	bi = ao
	bj = ao
	bk = ao
	bl = ao
	bm = ec
	bn = ed
	bo = ee
	bp = ef
	bq = eg
	br = eh
	bs = ao
	bt = ao
	bu = ao
	bv = ao
	bw = ao
	bx = ao
	goto l
O:
	nt = 0
	eb = fV
	ec = fW
	ed = fX
	ee = fY
	ef = nt
	eg = nt
	eh = fZ
	goto n
P:
	fV = fR
	fW = fS
	fX = fT
	fY = 0
	fZ = fU
	goto O
Q:
	fR = l0
	fS = 0
	fT = fP
	fU = fQ
	goto P
an:
	by = l0
	bz = X
	bA = 0
	bB = 3085
	goto e
ao:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ns
	eb = nm
	ec = nn
	ed = no
	ee = np
	ef = nq
	eg = ns
	eh = nr
	goto n
R:
	nl = 0
	nm = l0
	nn = fN
	no = fO
	np = nl
	nq = nl
	nr = aP
	goto ao
o:
	na = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = na
	P = na
	goto b
d:
	pK = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[0])))
	iN = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < iN {
		aU = e2
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = iN + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[0])))
	aU = pM
cz:
	a0 = Fn948(m, Q, -1, 1)
	a = m.M
	if a0 != 0 {
		goto cA
	}
	i0 = 3100
	i1 = 0
cB:
	J = Q
	K = c
	L = i0
	N = d
	O = aU
	P = i1
	goto b
S:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	Q = eY
	c = eZ
	d = e0
	goto d
ap:
	dR = 0
	J = l0
	K = dR
	L = 3078
	N = dR
	O = dR
	P = dR
	goto b
aq:
	by = aj
	bz = aO
	bA = gC
	bB = 3079
	goto e
ar:
	oD = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oD
	oE = m.G1
	oF = m.G16
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, oE+72199, b+128)
	a = m.M
	by = aj
	bz = aO
	bA = 0
	bB = 3079
	goto e
as:
	oy = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = oy
	oz = m.G1
	oA = m.G16
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, oz+72199, b+112)
	a = m.M
	by = l0
	bz = T
	bA = cV
	bB = cU
	goto e
ct:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if gM <= gN {
		gO = gN
		goto cu
	}
	ev = 0
	J = l0
	K = gM
	L = 3080
	N = ev
	O = ev
	P = ev
	goto b
cs:
	f5 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	ek = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[2])))
	ok = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, oj, ek, ok)
	a = m.M
	if cT == 0 {
		goto cC
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f6 {
		T = cT
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f6 + 1
	T = cT
at:
	aW = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	cU = 3078
	cV = 0
	if aW == cV {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	el = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if el == 0 {
		goto as
	}
	oo = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if oo == 0 {
		goto as
	}
	ga = m.G5
	cW = m.Env.PySlice_New(m, l3, ga, ga)
	a = m.M
	if cW == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	op = *(*int32)(unsafe.Add(a, uint32(el)+4))
	bT = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aW, cW)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gb {
		goto au
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc
	if gc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	if bT == 0 {
		by = l0
		bz = T
		bA = cV
		bB = cU
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
av:
	gf = 0
	em = Fn1000(m, bT, l0, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	if em != 0 {
		goto cD
	}
	ad = 0
	bC = l0
	bD = ad
	bE = ad
	bF = T
	bG = b
	bH = gf
	bI = cU
	bJ = ad
	bK = ad
	bL = ad
	bM = bT
	bN = ad
	bO = ad
	bP = ad
	bQ = ad
	bR = ad
	bS = ad
	goto i
cq:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cr
	}
	ej = 0
	J = l0
	K = f2
	L = 3076
	N = ej
	O = ej
	P = ej
	goto b
cC:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cE
	}
	ol = m.G20
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f7, om)
	a = m.M
	if on == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	f8 = Fn783(m, ek)
	a = m.M
	if f8 == 0 {
		goto ap
	}
	T = f8
	goto at
cD:
	gg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gg {
		goto aw
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gh
	if gh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aw:
	oq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	or = m.G32
	if oq == or {
		goto cF
	}
	cX = T
	bU = 0
	gm = b + 148
	gn = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	ae = Fn772(m, cX, gm, gn)
	a = m.M
	if bU == 0 {
		goto T
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gp {
		goto T
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gq
	if gq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gr = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ax:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	gt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gt {
		goto ay
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu
	if gu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ay:
	if ae != 0 {
		goto cH
	}
	er = 0
	J = l0
	K = eq
	L = 3078
	N = er
	O = er
	P = er
	goto b
cF:
	en = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < gi {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = gi + 1
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < gj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = gj + 1
cJ:
	gk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gk {
		goto az
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gl
	if gl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	cX = en
	bU = eo
	gm = b + 144
	gn = 2
	goto cG
cH:
	os = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ot = m.G33
	if os != ot {
		goto cK
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gv <= 1073741823 {
		goto cL
	}
	aj = ae
U:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gz {
		goto aA
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA
	if gA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aA:
	aO = Fn948(m, l1, -1, 1)
	a = m.M
	if aO != 0 {
		goto cM
	}
	et = 0
	J = aj
	K = eq
	L = 3079
	N = et
	O = et
	P = et
	goto b
aB:
	if 1073741823 < es {
		aj = dQ
		goto U
	}
	gy = es + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		aj = dQ
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = dQ
	goto U
cK:
	gx = m.Env.PyObject_Str(m, ae)
	a = m.M
	if gx != 0 {
		goto cN
	}
	fP = 3077
	fQ = ae
	goto Q
cL:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gw
	es = gw
	dQ = ae
	goto aB
cN:
	ou = *(*int32)(unsafe.Add(a, uint32(ae)))
	es = ou
	dQ = gx
	goto aB
cM:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if eu == 0 {
		goto ar
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ov == 0 {
		goto ar
	}
	gC = 0
	gD = m.G5
	cY = m.Env.PySlice_New(m, gD, l3, gD)
	a = m.M
	if cY == gC {
		goto aq
	}
	ow = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bV = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aO, cY)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aC:
	if bV == 0 {
		goto aq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aD:
	gI = 0
	ox = Fn1016(m, l1, -1, bV, 1)
	a = m.M
	if !(gI <= ox) {
		fR = aj
		fS = gI
		fT = 3079
		fU = bV
		goto P
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if !(gJ <= 1073741823) {
		gK = 0
		Q = aj
		c = gK
		d = gK
		goto d
	}
	gL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL
	cZ = 0
	if gL == cZ {
		eY = aj
		eZ = cZ
		e0 = cZ
		e1 = bV
		goto S
	}
	Q = aj
	c = cZ
	d = cZ
	goto d
aE:
	if iq == 0 {
		goto cO
	}
	ir = m.G1
	is = ir + 918012
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[3])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	if iu < 1073741824 {
		iz = is
		iA = it
		iB = iu
		goto aF
	}
	eW = is
aG:
	da = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = da
	b3 = m.Env.PyNumber_Add(m, aY, da)
	a = m.M
	if b3 != 0 {
		goto cP
	}
	fR = l0
	fS = R
	fT = 3088
	fU = aY
	goto P
cQ:
	hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hx = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hz
	if hu == 1 {
		goto cR
	}
	Q = l0
	c = 0
	d = hz
	goto d
V:
	Y = 0
	ap = l0
	aq = Y
	ar = Y
	as = Y
	at = b
	au = bY
	av = Y
	aw = eH
	ax = Y
	ay = Y
	az = Y
	aA = eI
	aB = Y
	aC = Y
	aD = Y
	aE = Y
	aF = Y
	goto c
aJ:
	ht = 0
	hu = m.Env.PySequence_Contains(m, c6, bY)
	a = m.M
	if ht <= hu {
		goto cQ
	}
	eH = 3090
	eI = ht
	goto V
aK:
	o7 = *(*int32)(unsafe.Add(a, uint32(he)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o7
	o8 = m.G1
	o9 = m.G16
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+72199, b+96)
	a = m.M
	hs = 0
	J = l0
	K = R
	L = hd
	N = eB
	O = hs
	P = hs
	goto b
aL:
	o2 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o2
	o3 = m.G1
	o4 = m.G16
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, o3+72199, b+80)
	a = m.M
	fN = 0
	fO = 3086
	goto R
cv:
	eD = 0
	bY = Fn948(m, l0, eD, eD)
	a = m.M
	if bY != 0 {
		goto cS
	}
	eE = 0
	J = l0
	K = eD
	L = 3090
	N = eE
	O = eE
	P = eE
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gQ + 1
cT:
	gR = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	ew = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, oI, ew, oJ)
	a = m.M
	if c0 == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gS {
		bW = c0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gS + 1
	bW = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	bX = m.Env.PyObject_VectorcallMethod(m, oO, b+144, int32(-2147483646), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		goto aN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto aO
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aO:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto aP
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g1
	if bX != 0 {
		goto cV
	}
	ex = 0
	J = l0
	K = g1
	L = gP
	N = ex
	O = ex
	P = ex
	goto b
cU:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto cW
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, gT, oL)
	a = m.M
	if oM == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gU = Fn783(m, ew)
	a = m.M
	if gU == 0 {
		goto an
	}
	bW = gU
	goto aM
cV:
	ey = m.Env.PyObject_Size(m, bX)
	a = m.M
	if ey == -1 {
		fP = 3085
		fQ = bX
		goto Q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aQ:
	aP = Fn948(m, l1, -1, 1)
	a = m.M
	if aP == 0 {
		dT = 0
		J = l0
		K = dT
		L = 3086
		N = dT
		O = dT
		P = dT
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(g4)+56))
	if ez == 0 {
		goto aL
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if oP == 0 {
		goto aL
	}
	g5 = 3086
	eA = 0
	c1 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c1 == eA {
		fN = eA
		fO = g5
		goto R
	}
	g6 = m.G5
	c2 = m.Env.PySlice_New(m, c1, g6, g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aR:
	if c2 == 0 {
		fN = eA
		fO = g5
		goto R
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = m.T0[oQ].(func(*base.Module, int32, int32) int32)(m, aP, c2)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	if R == 0 {
		fP = 3086
		fQ = aP
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	aX = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	hd = 3087
	eB = 0
	if aX == eB {
		goto o
	}
	he = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+56))
	if eC == 0 {
		goto aK
	}
	oR = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if oR == 0 {
		goto aK
	}
	c3 = m.Env.PyLong_FromSsize_t(m, ey)
	a = m.M
	if c3 == 0 {
		goto o
	}
	hf = m.G5
	c4 = m.Env.PySlice_New(m, hf, c3, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aU:
	if c4 == 0 {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	aY = m.T0[oS].(func(*base.Module, int32, int32) int32)(m, aX, c4)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hi {
		goto aV
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hj
	if hj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	if aY == 0 {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oT = m.G26
	if R == oT {
		goto aX
	}
	oU = m.G14
	if R == oU {
		goto aX
	}
	oV = m.G5
	if R != oV {
		goto cX
	}
aX:
	oW = m.G26
	iq = base.B2i32(R == oW)
	goto aE
cX:
	hm = 0
	hn = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hm <= hn {
		iq = hn
		goto aE
	}
	fV = l0
	fW = R
	fX = 3088
	fY = hm
	fZ = aY
	goto O
cS:
	ho = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[1])))
	eF = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[6])))
	oY = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, eF, oY)
	a = m.M
	if c5 == 0 {
		goto cY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hp + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c5
	c6 = c5
	goto aJ
cY:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto aY
	}
	oZ = m.G20
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hq, o0)
	a = m.M
	if o1 != 0 {
		goto c0
	}
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hr
	eH = 3090
	eI = hr
	goto V
aY:
	eG = Fn783(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eG
	if eG != 0 {
		c6 = eG
		goto aJ
	}
	eH = 3090
	eI = 0
	goto V
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cR:
	aZ = 0
	ak = Fn948(m, l0, aZ, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == 0 {
		eJ = 0
		J = l0
		K = aZ
		L = 3093
		N = eJ
		O = eJ
		P = eJ
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+56))
	if hB == 0 {
		goto c1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	if hC != 0 {
		goto c2
	}
c1:
	pc = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pc
	pd = m.G1
	pe = m.G16
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, pd+72199, b)
	a = m.M
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hD
	hE = hD
c3:
	hF = 0
	J = l0
	K = hE
	L = 3094
	N = ak
	O = hF
	P = hF
	goto b
c4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	bZ = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bZ
	dU = 3095
	if bZ == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	hI = m.Env.PyObject_Size(m, bZ)
	a = m.M
	if hI == -1 {
		aS = aZ
		aT = dU
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hJ {
		goto a0
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hK
	if hK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a0:
	Z = m.Env.PyLong_FromSsize_t(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	if Z == 0 {
		aS = aZ
		aT = dU
		goto f
	}
	pj = m.G5
	if Z != pj {
		goto c5
	}
	pk = m.G5
	if l2 != pk {
		goto a1
	}
	aR = 1
g:
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto a2
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	if aR == eP {
		goto p
	}
	hX = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[7])))
	pv = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	c8 = m.Env.X_PyDict_GetItem_KnownHash(m, pu, eQ, pv)
	a = m.M
	if c8 == 0 {
		goto c6
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		aG = c8
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
	aG = c8
a3:
	pz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pA = m.G32
	if pz == pA {
		goto c7
	}
	c9 = aG
	b0 = 0
	h5 = b + 148
	h6 = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	pB = Fn772(m, c9, h5, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pB
	if b0 == 0 {
		goto W
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto W
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < h9 {
		goto a4
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ia
	if ia != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a4:
	eT = 3096
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH != 0 {
		goto c9
	}
	aS = 0
	aT = eT
f:
	ip = 0
	J = aQ
	K = aS
	L = aT
	N = ak
	O = ip
	P = ip
	goto b
c2:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[8])))
	aQ = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	if aQ != 0 {
		goto c4
	}
	hE = aZ
	goto c3
da:
	ps = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = base.B2i32(ps-pt == 0)
	goto g
a5:
	hU = 0
	if eO < hU {
		aS = hU
		aT = dU
		goto f
	}
	aR = eO
	goto g
a1:
	pq = m.Env.PyObject_RichCompare(m, Z, l2, int32(2))
	a = m.M
	pr = Fn963(m, pq)
	a = m.M
	eO = pr
	goto a5
c5:
	if Z == l2 {
		aR = 1
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pl = m.G27
	if hL != pl {
		goto db
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dV != eK {
		goto dc
	}
	c7 = int32(uint32(dV) >> 3)
dd:
	if c7 == 0 {
		aR = 1
		goto g
	}
	if c7 == 1 {
		goto da
	}
	hR = c7<<2 + 8
	eL = c7
	eM = Z + hR
	eN = l2 + hR
de:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	hS = pm - pn
	if uint32(eL) < 2 {
		goto df
	}
	hT = -4
	if hS == 0 {
		eL = eL + -1
		eM = eM + hT
		eN = eN + hT
		goto de
	}
df:
	aR = base.B2i32(hS == 0)
	goto g
db:
	po = m.G25
	if hL != po {
		goto a1
	}
	pp = Fn1074(m, Z, l2)
	a = m.M
	eO = pp
	goto a5
dc:
	hM = 3
	hN = dV & hM
	if hN != eK&hM {
		aR = 0
		goto g
	}
	hO = 0
	hP = 3
	hQ = int32(uint32(dV) >> (uint(hP) % 32))
	if base.B2i32(hQ-int32(uint32(eK)>>(uint(hP)%32)) != hO)&base.B2i32(hN != 1) != 0 {
		aR = hO
		goto g
	}
	c7 = hQ
	goto dd
a6:
	aS = 0
	aT = 3096
	goto f
p:
	b1 = Fn948(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 == 0 {
		goto a7
	}
	b2 = Fn1000(m, b1, ak, 1)
	a = m.M
	if b2 == 0 {
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a8:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eV
	pI = Fn1016(m, l1, -1, b2, 1)
	a = m.M
	if eV <= pI {
		goto dg
	}
	fV = aQ
	fW = eV
	fX = 3097
	fY = ak
	fZ = b2
	goto O
c6:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto dh
	}
	pw = m.G20
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_GivenExceptionMatches(m, hZ, px)
	a = m.M
	if py == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	h0 = Fn783(m, eQ)
	a = m.M
	if h0 == 0 {
		goto a6
	}
	aG = h0
	goto a3
c7:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < h1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = h1 + 1
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < h2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = h2 + 1
dj:
	h3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h3 {
		goto a9
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h4
	if h4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	c9 = eR
	b0 = eS
	h5 = b + 144
	h6 = 2
	goto c8
c9:
	pC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pD = m.G11
	if pC != pD {
		goto dk
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ib <= dW {
		goto ba
	}
	if dW <= ib>>1 {
		goto ba
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ic {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ic + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dW + 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(pE+dW<<2))) = aH
q:
	ih = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ih {
		goto p
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ii
	if ii != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto p
dk:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	eU = 0
	dX = m.Env.PyObject_VectorcallMethod(m, pH, b+144, int32(-2147483646), eU)
	a = m.M
	if dX == eU {
		aS = eU
		aT = eT
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ie {
		goto q
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ig
	if ig != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto q
ba:
	id = 0
	pF = m.Env.PyList_Append(m, l1, aH)
	a = m.M
	if pF < id {
		aS = id
		aT = eT
		goto f
	}
	goto q
a7:
	io = 0
	J = aQ
	K = io
	L = 3097
	N = ak
	O = eP
	P = io
	goto b
dg:
	il = *(*int32)(unsafe.Add(a, uint32(b2)))
	if !(il <= 1073741823) {
		Q = aQ
		c = 0
		d = ak
		goto d
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = im
	in = 0
	if im != 0 {
		Q = aQ
		c = in
		d = ak
		goto d
	}
	eY = aQ
	eZ = in
	e0 = ak
	e1 = b2
	goto S
aF:
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB + 1
	eW = iz
	goto aG
cO:
	iv = m.G1
	iw = iv + 917996
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[0])))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < iy {
		eW = iw
		goto aG
	}
	iz = iw
	iA = ix
	iB = iy
	goto aF
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bb:
	iE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bc:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	pJ = Fn1016(m, l1, -1, b3, 1)
	a = m.M
	if !(eX <= pJ) {
		af = 0
		ap = l0
		aq = af
		ar = af
		as = af
		at = b
		au = b3
		av = R
		aw = 3087
		ax = af
		ay = af
		az = af
		aA = eX
		aB = af
		aC = af
		aD = af
		aE = af
		aF = af
		goto c
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iG {
		goto bd
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iH
	if iH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bd:
	iI = 0
	dY = Fn1000(m, R, l0, iI)
	a = m.M
	if dY == 0 {
		iJ = 0
		J = l0
		K = R
		L = 3089
		N = iI
		O = iJ
		P = iJ
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(iK <= 1073741823) {
		Q = dY
		c = R
		d = 0
		goto d
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iL
	iM = 0
	if iL != 0 {
		Q = dY
		c = R
		d = iM
		goto d
	}
	eY = dY
	eZ = R
	e0 = iM
	e1 = l0
	goto S
be:
	pZ = m.G5
	if l3 != pZ {
		goto dm
	}
	b4 = Fn948(m, l1, -1, 1)
	a = m.M
	if b4 == 0 {
		goto bf
	}
	i9 = m.Env.PyObject_Size(m, b4)
	a = m.M
	if i9 != -1 {
		goto dn
	}
	eb = U
	ec = c
	ed = 3104
	ee = d
	ef = f
	eg = 0
	eh = b4
	goto n
do:
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i2 {
		goto bg
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i3
	if i3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bg:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	i4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if i5 == e5 {
		goto dp
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	if i6 != 0 {
		goto dq
	}
dp:
	pS = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pS
	pT = m.G1
	pU = m.G16
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+72199, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	J = Q
	K = c
	L = 3103
	N = d
	O = dd
	P = e5
	goto b
cA:
	iO = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	e3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[6])))
	pO = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, pN, e3, pO)
	a = m.M
	if db == 0 {
		goto dr
	}
	iP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iP {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iP + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	dc = db
dt:
	iR = 0
	iS = m.Env.PySequence_Contains(m, dc, a0)
	a = m.M
	if iR <= iS {
		goto du
	}
	iT = 3100
	iU = iR
dv:
	eb = Q
	ec = c
	ed = iT
	ee = d
	ef = aU
	eg = iU
	eh = a0
	goto n
du:
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iV {
		goto bh
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iW
	if iW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bh:
	iX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iX {
		goto bi
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iY
	if iY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bi:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	if iS == 1 {
		goto dw
	}
	U = Q
	f = aU
	goto be
dr:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto bj
	}
	pP = m.G20
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_GivenExceptionMatches(m, iQ, pQ)
	a = m.M
	if pR != 0 {
		goto dx
	}
	nm = Q
	nn = c
	no = 3100
	np = d
	nq = aU
	nr = a0
	goto ao
bj:
	e4 = Fn783(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	if e4 != 0 {
		dc = e4
		goto dt
	}
	iT = 3100
	iU = 0
	goto dv
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dw:
	dd = Fn948(m, Q, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dd
	if dd != 0 {
		goto do
	}
	i0 = 3102
	i1 = iZ
	goto cB
dq:
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[10])))
	e6 = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, Q, pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e6
	if e6 == 0 {
		J = Q
		K = c
		L = 3103
		N = d
		O = dd
		P = 0
		goto b
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i7 {
		goto bk
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i8
	if i8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	U = e6
	f = dd
	goto be
bf:
	J = U
	K = c
	L = 3104
	N = d
	O = f
	P = 0
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	p0 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[11])))
	p1 = m.G5
	if de != p1 {
		goto dy
	}
	p2 = m.G5
	if l5 != p2 {
		goto r
	}
X:
	qc = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[12])))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		g = e9
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[12])))
	g = qe
Y:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	jm = 3110
	jn = m.Env.PyObject_Size(m, g)
	a = m.M
	if jn == -1 {
		goto bm
	}
	dZ = m.Env.PyLong_FromSsize_t(m, jn+7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	if dZ == 0 {
		goto bm
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	qg = m.G27
	if qf != qg {
		goto dz
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[13])))
	b6 = qi
	al = dZ
dA:
	fb = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if fb&1 == 0 {
		goto dB
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < js {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = js + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	ah = b6
	i = al
dD:
	qv = m.G5
	if ah == qv {
		goto bn
	}
	jx = 1
	if ah == l2 {
		di = jx
		goto s
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qw = m.G27
	if jy != qw {
		goto dE
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if df != fc {
		goto dF
	}
	dg = int32(uint32(df) >> 3)
dG:
	if dg == 0 {
		di = jx
		goto s
	}
	if dg == 1 {
		goto dH
	}
	jE = dg<<2 + 8
	fe = dg
	ff = ah + jE
	fg = l2 + jE
dI:
	qx = *(*int32)(unsafe.Add(a, uint32(ff)))
	qy = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = qx - qy
	if uint32(fe) < 2 {
		dh = fh
		goto bo
	}
	jF = -4
	if fh == 0 {
		fe = fe + -1
		ff = ff + jF
		fg = fg + jF
		goto dI
	}
	dh = fh
bo:
	if dh != 0 {
		goto dJ
	}
	di = 1
s:
	jI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jK
	if di != 0 {
		goto dK
	}
	fj = b + 148
	b8 = 0
	e = U
	dk = ag
	dl = b8
	G = b8
	D = b8
	I = b8
	dm = b8
	dn = b8
t:
	qQ = m.G5
	qR = m.G14
	qS = m.G26
	j1 = base.B2i32(e == qS)
	h = dk
	j = dl
	am = dm
	V = dn
bq:
	if j1|(base.B2i32(e == qR)|base.B2i32(e == qQ)) != 0 {
		j4 = j1
		goto br
	}
	j2 = 0
	j3 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if j2 <= j3 {
		j4 = j3
		goto br
	}
	dz = V
	dA = 3116
	dB = j2
u:
	p = e
	q = dz
	r = g
	o = b
	s = c
	t = dA
	u = d
	v = f
	w = h
	n = dB
	x = am
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
dm:
	jd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jd {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jd + 1
dL:
	ag = l3
	goto bl
dn:
	ja = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ja {
		goto bs
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jb
	if jb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bs:
	jc = m.Env.PyLong_FromSsize_t(m, i9)
	a = m.M
	if jc == 0 {
		goto bf
	}
	ag = jc
	goto bl
bt:
	if jj != 0 {
		goto X
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		g = l5
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	g = l5
	goto Y
r:
	je = 3106
	aI = m.Env.PyObject_RichCompare(m, l5, de, int32(2))
	a = m.M
	if aI == 0 {
		J = U
		K = c
		L = je
		N = d
		O = f
		P = ag
		goto b
	}
	p7 = m.G26
	if aI == p7 {
		goto bu
	}
	p8 = m.G14
	if aI == p8 {
		goto bu
	}
	p9 = m.G5
	if aI != p9 {
		goto dM
	}
bu:
	qa = m.G26
	e8 = base.B2i32(aI == qa)
dN:
	jf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jf {
		goto bv
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jg
	if jg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	jh = 0
	if jh <= e8 {
		jj = e8
		goto bt
	}
	ji = 0
	a8 = U
	a9 = ji
	ba = ji
	bb = c
	bc = je
	bd = d
	be = f
	bf = ag
	bg = jh
	goto h
dy:
	e7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	p3 = m.G25
	if e7 == p3 {
		goto r
	}
	p4 = m.G27
	if e7 != p4 {
		goto dO
	}
	if l5 == de {
		goto X
	}
	goto r
dO:
	p5 = m.G33
	if e7 != p5 {
		goto r
	}
	if l5 == de {
		goto X
	}
	p6 = m.Env.PyUnicode_Equal(m, l5, de)
	a = m.M
	jj = base.B2i32(p6 != 0)
	goto bt
dM:
	qb = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	e8 = qb
	goto dN
bm:
	a8 = U
	a9 = fa
	ba = g
	bb = c
	bc = jm
	bd = d
	be = f
	bf = ag
	bg = 0
	goto h
bw:
	a8 = U
	a9 = m8
	ba = g
	bb = c
	bc = 3112
	bd = d
	be = f
	bf = ag
	bg = m9
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	if a1 == 0 {
		m8 = fa
		m9 = b7
		goto bw
	}
	ah = a1
	i = b7
	goto dD
dP:
	jv = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if jt != 0 {
		goto dQ
	}
	jw = jv
dR:
	qu = m.Env.PyLong_FromLong(m, jw+1)
	a = m.M
	a1 = qu
	b7 = al
	goto m
dS:
	qr = m.G25
	if jq != qr {
		goto dT
	}
	sl = *(*float64)(unsafe.Add(a, uint32(b5)+8))
	qs = m.Env.PyFloat_FromDouble(m, base.F64_add(sl, float64(1)))
	a = m.M
	a1 = qs
	b7 = b5
	goto m
dz:
	jo = 0
	qj = Fn1066(m, b+156)
	a = m.M
	if !(jo <= qj) {
		jp = 0
		nb = U
		nc = jp
		nd = g
		ne = c
		nf = jm
		ng = d
		nh = f
		ni = ag
		nj = jp
		nk = jo
		goto cx
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jq = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qk = m.G27
	ql = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[13])))
	if jq != qk {
		goto dS
	}
	b6 = jr
	al = b5
	goto dA
dB:
	jt = fb & 2
	ju = int32(uint32(fb) >> 3)
	if ju == 1 {
		goto dP
	}
	if ju != 2 {
		goto dU
	}
	sj = int64(*(*uint32)(unsafe.Add(a, uint32(al)+16)))
	sk = int64(*(*uint32)(unsafe.Add(a, uint32(al)+12)))
	n7 = sj<<30 | sk
	if jt != 0 {
		goto dV
	}
	n8 = n7
dW:
	qm = m.Env.PyLong_FromLongLong(m, n8+1)
	a = m.M
	a1 = qm
	b7 = al
	goto m
dU:
	qn = m.G27
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+48))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, al, b6)
	a = m.M
	a1 = qq
	b7 = al
	goto m
dV:
	n8 = 0 - n7
	goto dW
dT:
	qt = m.Env.PyNumber_Add(m, b5, jr)
	a = m.M
	a1 = qt
	b7 = b5
	goto m
dQ:
	jw = 0 - jv
	goto dR
v:
	di = int32(uint32(d0^-1) >> 31)
	goto s
dH:
	qD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dh = qD - qE
	goto bo
bx:
	jG = 0
	if fi < jG {
		m8 = jG
		m9 = i
		goto bw
	}
	di = fi
	goto s
bn:
	qB = m.Env.PyObject_RichCompare(m, ah, l2, int32(5))
	a = m.M
	qC = Fn963(m, qB)
	a = m.M
	fi = qC
	goto bx
dE:
	qz = m.G25
	if jy != qz {
		goto bn
	}
	qA = Fn1171(m, ah, l2)
	a = m.M
	fi = qA
	goto bx
dF:
	jz = 3
	fd = df & jz
	jA = fc & jz
	if !(uint32(fd) <= uint32(jA)) {
		d0 = -1
		goto v
	}
	if !(uint32(jA) <= uint32(fd)) {
		d0 = 1
		goto v
	}
	jB = 3
	jC = int32(uint32(df) >> (uint(jB) % 32))
	jD = (jC - int32(uint32(fc)>>(uint(jB)%32))) * (1 - fd)
	if jD != 0 {
		d0 = jD
		goto v
	}
	dg = jC
	goto dG
dJ:
	if df&2 != 0 {
		goto dX
	}
	jH = dh
dY:
	d0 = jH
	goto v
dX:
	jH = 0 - dh
	goto dY
dK:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[14])))
	aV = Fn769(m, qG)
	a = m.M
	if aV == 0 {
		a8 = U
		a9 = jK
		ba = g
		bb = c
		bc = 3113
		bd = d
		be = f
		bf = ag
		bg = i
		goto h
	}
	qH = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[15])))
	qI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if jM == 0 {
		goto dZ
	}
	qJ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, aV, jL)
	a = m.M
	aJ = qJ
d0:
	if aJ != 0 {
		goto d1
	}
	a2 = 0
	ap = U
	aq = a2
	ar = g
	as = a2
	at = b
	au = aV
	av = c
	aw = 3113
	ax = d
	ay = f
	az = ag
	aA = a2
	aB = i
	aC = a2
	aD = a2
	aE = a2
	aF = a2
	goto c
dZ:
	qK = m.Env.PyObject_GetAttr(m, aV, jL)
	a = m.M
	aJ = qK
	goto d0
d1:
	jN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jN {
		goto by
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jO
	if jO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
by:
	qL = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	qM = m.G32
	if qL == qM {
		goto d2
	}
	fm = 0
	dj = aJ
	jT = b + 148
	jU = -2147483647
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fm
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = qO
	jV = Fn772(m, dj, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jV
	Fn746(m, fm)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jW {
		b9 = jV
		goto d4
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jX
	if jX != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
d5:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b9 = qP
d4:
	jY = 3113
	if b9 != 0 {
		goto d6
	}
	a8 = U
	a9 = 0
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
d2:
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jP + 1
d7:
	jQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jQ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jQ + 1
d8:
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto bz
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bz:
	fm = fl
	dj = fk
	jT = b + 144
	jU = 2
	goto d3
d6:
	fn = 0
	Fn815(m, b9, fn, fn)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jZ {
		goto bA
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j0
	if j0 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	a8 = U
	a9 = fn
	ba = g
	bb = c
	bc = jY
	bd = d
	be = f
	bf = ag
	bg = i
	goto h
w:
	dz = V
	dA = 3117
	dB = fo
	goto u
Z:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3120
	u = d
	v = f
	w = h
	n = fL
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
bB:
	cD = e
	cE = k
	cF = g
	cG = ab
	cH = b
	cI = c
	cJ = 3121
	cK = d
	cL = f
	cM = h
	cN = l
	cO = i
	cP = S
	cQ = I
	cR = G
	cS = D
	goto j
d9:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = m6
	u = d
	v = f
	w = h
	n = m7
	x = l
	y = i
	z = S
	A = I
	B = G
	C = D
	goto a
bC:
	goto d9
bD:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = m1
	dk = m0
	dl = m2
	G = m3
	D = m4
	I = m5
	dm = l
	dn = k
	goto t
bE:
	m0 = ea
	m1 = e
	m2 = S
	m3 = G
	m4 = D
	m5 = I
	goto bD
br:
	aa = Fn948(m, l1, -1, 1)
	a = m.M
	if j4 == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	fo = 0
	if aa == fo {
		goto w
	}
	j5 = m.Env.PyObject_Size(m, aa)
	a = m.M
	if j5 == -1 {
		goto w
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j6 {
		goto bF
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j7
	if j7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bF:
	ca = m.Env.PyLong_FromSsize_t(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	if ca == 0 {
		goto w
	}
	k = Fn1156(m, l2, ca)
	a = m.M
	if k == 0 {
		goto w
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < j8 {
		goto bG
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = j9
	if j9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bG:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ka
	if V == ka {
		goto aa
	}
	kb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kb {
		goto aa
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kc
	if kc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	l = Fn1156(m, k, i)
	a = m.M
	if l != 0 {
		goto eb
	}
	dz = k
	dA = 3118
	dB = fo
	goto u
bH:
	if mL == 0 {
		goto ec
	}
	mM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mM {
		ab = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mM + 1
	ab = S
ab:
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = m.G11
	if sd != se {
		goto ed
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if mO <= d8 {
		goto bI
	}
	if d8 <= mO>>1 {
		goto bI
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mP {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = mP + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d8 + 1
	sf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(sf+d8<<2))) = ab
x:
	mT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mT {
		goto bJ
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mU
	if mU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	cm = Fn948(m, l1, -1, 1)
	a = m.M
	if cm != 0 {
		goto ef
	}
	m6 = 3122
	m7 = fr
	goto bC
ac:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3126
	u = d
	v = f
	w = h
	n = fJ
	x = l
	y = i
	z = j
	A = an
	B = G
	C = D
	goto a
bK:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3133
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = E
	goto a
bL:
	p = mF
	q = k
	r = g
	o = b
	s = c
	t = mG
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = mH
	A = mK
	B = mI
	C = mJ
	goto a
ea:
	if aa != 0 {
		goto eg
	}
	dz = V
	dA = 3140
	dB = 0
	goto u
eb:
	if am == 0 {
		goto ad
	}
	kd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kd {
		goto ad
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ke
	if ke != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aK = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[17])))
	kf = Fn1172(m, l, qU)
	a = m.M
	if !(aK <= kf) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = 3119
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if kf == 0 {
		goto eh
	}
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kg
	kh = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	fp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[7])))
	qW = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, qV, fp, qW)
	a = m.M
	if do == kg {
		goto ei
	}
	ki = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ki {
		aL = do
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ki + 1
	aL = do
bM:
	q0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	q1 = m.G32
	if q0 == q1 {
		goto ej
	}
	dp = aL
	kp = 0
	kq = -2147483647
	kr = fj
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kp
	S = Fn772(m, dp, kr, kq)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto ae
	}
	ks = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ks {
		goto ae
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kt
	if kt != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ku {
		goto bN
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = kv
	if kv != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bN:
	fr = 0
	if S == fr {
		fL = fr
		goto Z
	}
	if j == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	q2 = m.G26
	if S == q2 {
		goto bO
	}
	q3 = m.G14
	if S == q3 {
		goto bO
	}
	q4 = m.G5
	if S != q4 {
		goto el
	}
bO:
	q5 = m.G26
	mL = base.B2i32(S == q5)
	goto bH
eh:
	kz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kz)+56))
	if fs == 0 {
		goto bP
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if q6 == 0 {
		goto bP
	}
	kA = 3125
	kB = m.G5
	dq = m.Env.PySlice_New(m, kB, l, kB)
	a = m.M
	if dq != 0 {
		goto em
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = kA
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
ei:
	kj = m.Env.PyErr_Occurred(m)
	a = m.M
	if kj == 0 {
		goto en
	}
	qX = m.G20
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_GivenExceptionMatches(m, kj, qY)
	a = m.M
	if qZ == 0 {
		fL = aK
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	kk = Fn783(m, fp)
	a = m.M
	if kk == 0 {
		fL = aK
		goto Z
	}
	aL = kk
	goto bM
ej:
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	fq = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	kl = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kl {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = kl + 1
eo:
	km = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < km {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = km + 1
ep:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	dp = fq
	kp = d1
	kq = 2
	kr = b + 144
	goto ek
el:
	ky = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if 0 <= ky {
		mL = ky
		goto bH
	}
	mF = e
	mG = 3121
	mH = S
	mI = G
	mJ = D
	mK = I
	goto bL
bP:
	r0 = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r0
	r1 = m.G1
	r2 = m.G16
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+72199, b+32)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3125
	u = d
	v = f
	w = h
	n = aK
	x = l
	y = i
	z = j
	A = I
	B = G
	C = D
	goto a
em:
	q7 = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	an = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, e, dq)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kC {
		goto bR
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kD
	if kD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bR:
	if an == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = kA
		u = d
		v = f
		w = h
		n = aK
		x = l
		y = i
		z = j
		A = I
		B = G
		C = D
		goto a
	}
	if I == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	kG = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	ft = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[18])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, q8, ft, q9)
	a = m.M
	if dr == 0 {
		goto eq
	}
	kH = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < kH {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = kH + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dr
	a3 = dr
es:
	rd = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[19])))
	re = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if kL == 0 {
		goto et
	}
	rf = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, a3, kK)
	a = m.M
	aM = rf
eu:
	if aM == 0 {
		fJ = aK
		goto ac
	}
	kM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kM {
		goto bS
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kN
	if kN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bS:
	rh = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ri = m.G32
	if rh == ri {
		goto ev
	}
	cb = aM
	a4 = 0
	kS = -2147483647
	kT = fj
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	rj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	if ds == 0 {
		fy = cb
		fz = a4
		goto ex
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = kU + 1
ey:
	a5 = m.Env.PyObject_Vectorcall(m, cb, kT, kS, ds)
	a = m.M
	if a4 == 0 {
		goto ah
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kV {
		goto ah
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kW
	if kW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ah:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < kX {
		goto bT
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = kY
	if kY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kZ {
		goto bU
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = k0
	if k0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bU:
	if a5 != 0 {
		goto ez
	}
	k1 = 0
	fy = k1
	fz = k1
ex:
	k2 = 0
	k3 = 3126
	if fz != 0 {
		bh = e
		bi = k
		bj = g
		bk = k2
		bl = fy
		bm = c
		bn = k3
		bo = d
		bp = f
		bq = h
		br = fz
		bs = l
		bt = i
		bu = j
		bv = an
		bw = G
		bx = D
		goto l
	}
	cn = e
	co = k
	cp = g
	cq = k2
	cr = fy
	cs = c
	ct = k3
	cu = d
	cv = f
	cw = h
	cx = l
	cy = i
	cz = j
	cA = an
	cB = G
	cC = D
	goto k
eq:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto bV
	}
	ra = m.G20
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, kI, rb)
	a = m.M
	if rc != 0 {
		goto eA
	}
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kJ
	fJ = kJ
	goto ac
bV:
	fu = Fn783(m, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	if fu == 0 {
		fJ = aK
		goto ac
	}
	a3 = fu
	goto es
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
et:
	rg = m.Env.PyObject_GetAttr(m, a3, kK)
	a = m.M
	aM = rg
	goto eu
ev:
	fv = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kO {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kO + 1
eB:
	kP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < kP {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = kP + 1
eC:
	kQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kQ {
		goto bW
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kR
	if kR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bW:
	cb = fv
	a4 = fw
	kS = 2
	kT = b + 144
	goto ew
ez:
	if G == 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k4 {
		goto ai
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	k6 = 3127
	k7 = 0
	k8 = m.Env.PyObject_Size(m, a5)
	a = m.M
	if k8 == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	cc = m.Env.PyLong_FromSsize_t(m, k8)
	a = m.M
	if cc == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = k6
		u = d
		v = f
		w = h
		n = k7
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = D
		goto a
	}
	d3 = Fn1173(m, cc, k)
	a = m.M
	if d3 == 0 {
		bC = e
		bD = k
		bE = g
		bF = cc
		bG = b
		bH = c
		bI = 3127
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = j
		bQ = an
		bR = a5
		bS = D
		goto i
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < k9 {
		goto bX
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = la
	if la != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bX:
	if D == 0 {
		goto aj
	}
	lb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lb {
		goto aj
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lc
	if lc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	cd = 0
	ld = 3128
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[17])))
	le = Fn1142(m, d3, rl)
	a = m.M
	if !(cd <= le) {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = ld
		u = d
		v = f
		w = h
		n = cd
		x = l
		y = i
		z = j
		A = an
		B = a5
		C = d3
		goto a
	}
	lf = le
	E = d3
	H = an
	F = a5
eD:
	if lf == 0 {
		goto eE
	}
	lg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+56))
	if lh == 0 {
		goto eF
	}
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	if li != 0 {
		goto eG
	}
eF:
	rm = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rm
	rn = m.G1
	ro = m.G16
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	rq = m.Env.PyErr_Format(m, rp, rn+72199, b+64)
	a = m.M
eH:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3131
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eI:
	p = e
	q = k
	r = g
	o = b
	s = c
	t = ld
	u = d
	v = f
	w = h
	n = 0
	x = l
	y = i
	z = j
	A = ai
	B = cj
	C = d7
	goto a
bY:
	rR = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[19])))
	rS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if lU == 0 {
		goto eJ
	}
	rT = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, a6, lT)
	a = m.M
	aN = rT
eK:
	if aN != 0 {
		goto eL
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eE:
	ce = Fn948(m, l1, -1, 1)
	a = m.M
	if ce != 0 {
		goto eM
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3134
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eN:
	lj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bZ:
	ll = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[1])))
	fA = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[18])))
	ru = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, rt, fA, ru)
	a = m.M
	if dt == 0 {
		goto eO
	}
	lm = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	a6 = dt
	goto bY
eG:
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[10])))
	ai = m.T0[li].(func(*base.Module, int32, int32) int32)(m, H, rs)
	a = m.M
	if ai != 0 {
		goto eN
	}
	goto eH
eO:
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln == 0 {
		goto b0
	}
	rv = m.G20
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, ln, rw)
	a = m.M
	if rx != 0 {
		goto eQ
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lo
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = lo
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
b0:
	fB = Fn783(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fB
	if fB != 0 {
		a6 = fB
		goto bY
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = 3132
	u = d
	v = f
	w = h
	n = cd
	x = l
	y = i
	z = j
	A = ai
	B = F
	C = E
	goto a
eQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
eM:
	cf = Fn1000(m, ce, F, 1)
	a = m.M
	if cf == 0 {
		lp = 0
		bh = e
		bi = k
		bj = g
		bk = lp
		bl = lp
		bm = c
		bn = 3134
		bo = d
		bp = f
		bq = h
		br = ce
		bs = l
		bt = i
		bu = j
		bv = H
		bw = F
		bx = E
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lq {
		goto b1
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lr
	if lr != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
b1:
	ls = 0
	ry = Fn1016(m, l1, -1, cf, 1)
	a = m.M
	if !(ls <= ry) {
		ap = e
		aq = k
		ar = g
		as = ls
		at = b
		au = cf
		av = c
		aw = 3134
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
b2:
	du = 3135
	cg = 0
	lv = m.Env.PyObject_Size(m, H)
	a = m.M
	if lv == -1 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lw)+56))
	if fC == 0 {
		goto b3
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if rz == 0 {
		goto b3
	}
	dv = m.Env.PyLong_FromSsize_t(m, lv)
	a = m.M
	if dv != 0 {
		goto eR
	}
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b4:
	mF = W
	mG = lS
	mH = j
	mI = F
	mJ = E
	mK = H
	goto bL
b5:
	lS = 3138
	goto b4
b6:
	p = W
	q = k
	r = g
	o = b
	s = c
	t = lQ
	u = d
	v = f
	w = h
	n = lR
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
b3:
	rM = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rM
	rN = m.G1
	rO = m.G16
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, rN+72199, b+48)
	a = m.M
	p = e
	q = k
	r = g
	o = b
	s = c
	t = du
	u = d
	v = f
	w = h
	n = cg
	x = l
	y = i
	z = j
	A = H
	B = F
	C = E
	goto a
eR:
	lx = m.G5
	dw = m.Env.PySlice_New(m, dv, lx, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ly {
		goto b7
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lz
	if lz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
b7:
	if dw == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	W = m.T0[rA].(func(*base.Module, int32, int32) int32)(m, e, dw)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lA {
		goto b8
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lB
	if lB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b8:
	if W == 0 {
		p = e
		q = k
		r = g
		o = b
		s = c
		t = du
		u = d
		v = f
		w = h
		n = cg
		x = l
		y = i
		z = j
		A = H
		B = F
		C = E
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lC {
		goto b9
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lD
	if lD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b9:
	rB = m.G26
	if W == rB {
		goto ca
	}
	rC = m.G14
	if W == rC {
		goto ca
	}
	rD = m.G5
	if W != rD {
		goto eS
	}
ca:
	rE = m.G26
	lF = base.B2i32(W == rE)
eT:
	if lF == 0 {
		e = W
		dk = h
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rG = m.G11
	rH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[3])))
	if rF != rG {
		goto eU
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if lG <= d4 {
		goto cb
	}
	if d4 <= lG>>1 {
		goto cb
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lH + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d4 + 1
	rI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(rI+d4<<2))) = dx
y:
	ch = Fn948(m, l1, -1, 1)
	a = m.M
	if ch != 0 {
		goto eW
	}
	lQ = 3139
	lR = cg
	goto b6
eU:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	lI = 0
	d5 = m.Env.PyObject_VectorcallMethod(m, rL, b+144, int32(-2147483646), lI)
	a = m.M
	if d5 == lI {
		goto b5
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lJ {
		goto y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = lK
	if lK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	goto y
cb:
	rJ = m.Env.PyList_Append(m, l1, dx)
	a = m.M
	if 0 <= rJ {
		goto y
	}
	goto b5
eX:
	lS = 3137
	goto b4
eS:
	lE = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if lE < 0 {
		goto eX
	}
	lF = lE
	goto eT
eW:
	lL = m.Env.PyObject_Size(m, ch)
	a = m.M
	if lL == -1 {
		ap = W
		aq = k
		ar = g
		as = 0
		at = b
		au = ch
		av = c
		aw = 3139
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = H
		aE = F
		aF = E
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lM {
		goto cc
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lN
	if lN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cc:
	d6 = m.Env.PyLong_FromSsize_t(m, lL)
	a = m.M
	if d6 == 0 {
		lQ = 3139
		lR = 0
		goto b6
	}
	lO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lO {
		e = W
		dk = d6
		dl = j
		G = F
		D = E
		I = H
		dm = l
		dn = k
		goto t
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lP
	if lP == 0 {
		m0 = d6
		m1 = W
		m2 = j
		m3 = F
		m4 = E
		m5 = H
		goto bD
	}
	e = W
	dk = d6
	dl = j
	G = F
	D = E
	I = H
	dm = l
	dn = k
	goto t
eJ:
	rU = m.Env.PyObject_GetAttr(m, a6, lT)
	a = m.M
	aN = rU
	goto eK
eL:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lV {
		goto cd
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lW
	if lW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cd:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	rW = m.G32
	if rV == rW {
		goto eY
	}
	a7 = 0
	ci = aN
	l8 = -2147483647
	l9 = fj
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	rX = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy
	if dy == 0 {
		fG = a7
		fH = ci
		goto e0
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ma + 1
e1:
	cj = m.Env.PyObject_Vectorcall(m, ci, l9, l8, dy)
	a = m.M
	if a7 == 0 {
		goto ak
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mc
	if mc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	md = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < md {
		goto ce
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = me
	if me != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mf {
		goto cf
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mg
	if mg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cf:
	if cj != 0 {
		goto e2
	}
	mh = 0
	fG = mh
	fH = mh
e0:
	fI = 0
	mi = 3132
	if fH == fI {
		cn = e
		co = k
		cp = g
		cq = fG
		cr = fI
		cs = c
		ct = mi
		cu = d
		cv = f
		cw = h
		cx = l
		cy = i
		cz = j
		cA = ai
		cB = F
		cC = E
		goto k
	}
	bh = e
	bi = k
	bj = g
	bk = fG
	bl = fI
	bm = c
	bn = mi
	bo = d
	bp = f
	bq = h
	br = fH
	bs = l
	bt = i
	bu = j
	bv = ai
	bw = F
	bx = E
	goto l
eY:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lX {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX + 1
e3:
	lY = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lY {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lY + 1
e4:
	lZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lZ {
		goto cg
	}
	l7 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l7
	if l7 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cg:
	a7 = fE
	ci = fD
	l8 = 2
	l9 = b + 144
	goto eZ
e2:
	mj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mj {
		goto ch
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mk
	if mk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ch:
	ml = m.Env.PyObject_Size(m, cj)
	a = m.M
	if ml == -1 {
		goto bK
	}
	ck = m.Env.PyLong_FromSsize_t(m, ml)
	a = m.M
	if ck == 0 {
		goto bK
	}
	d7 = Fn1173(m, ck, k)
	a = m.M
	if d7 == 0 {
		ap = e
		aq = k
		ar = g
		as = 0
		at = b
		au = ck
		av = c
		aw = 3133
		ax = d
		ay = f
		az = h
		aA = l
		aB = i
		aC = j
		aD = ai
		aE = cj
		aF = E
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mm {
		goto ci
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mn
	if mn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ci:
	mo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cj:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[17])))
	mq = Fn1142(m, d7, rZ)
	a = m.M
	if 0 <= mq {
		lf = mq
		E = d7
		H = ai
		F = cj
		goto eD
	}
	goto eI
eg:
	cl = Fn1000(m, aa, f, 1)
	a = m.M
	if cl == 0 {
		ap = e
		aq = V
		ar = g
		as = 0
		at = b
		au = aa
		av = c
		aw = 3140
		ax = d
		ay = f
		az = h
		aA = am
		aB = i
		aC = j
		aD = I
		aE = G
		aF = D
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mr {
		goto ck
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ms
	if ms != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ck:
	mt = 0
	r5 = Fn1016(m, l1, -1, cl, 1)
	a = m.M
	if !(mt <= r5) {
		bh = e
		bi = V
		bj = g
		bk = 0
		bl = mt
		bm = c
		bn = 3140
		bo = d
		bp = f
		bq = h
		br = cl
		bs = am
		bt = i
		bu = j
		bv = I
		bw = G
		bx = D
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mu {
		goto cl
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = mv
	if mv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cl:
	r6 = m.G26
	if l4 == r6 {
		goto cm
	}
	r7 = m.G14
	if l4 == r7 {
		goto cm
	}
	r8 = m.G5
	if l4 != r8 {
		goto e5
	}
cm:
	r9 = m.G26
	my = base.B2i32(l4 == r9)
e6:
	if my == 0 {
		goto e7
	}
	mz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mz {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mz + 1
e8:
	mE = h
e9:
	dD = e
	dE = V
	dF = g
	nF = mE
	nG = b
	dG = c
	dH = d
	dI = f
	dJ = h
	dK = am
	dL = i
	dM = j
	dN = I
	dO = G
	dP = D
	goto cy
e5:
	mw = 0
	mx = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if mw <= mx {
		my = mx
		goto e6
	}
	dz = V
	dA = 3141
	dB = mw
	goto u
e7:
	mA = m.G5
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < mB {
		mD = mA
		goto fa
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = mB + 1
	mD = mC
fa:
	mE = mD
	goto e9
ec:
	sa = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[3])))
	mN = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < mN {
		ab = fK
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = mN + 1
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[3])))
	ab = sc
	goto ab
ed:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
	mQ = 0
	d9 = m.Env.PyObject_VectorcallMethod(m, si, b+144, int32(-2147483646), mQ)
	a = m.M
	if d9 == mQ {
		goto bB
	}
	mR = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mR {
		goto x
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mS
	if mS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	goto x
bI:
	sg = m.Env.PyList_Append(m, l1, ab)
	a = m.M
	if 0 <= sg {
		goto x
	}
	goto bB
ef:
	mV = m.Env.PyObject_Size(m, cm)
	a = m.M
	if mV == -1 {
		bC = e
		bD = k
		bE = g
		bF = cm
		bG = b
		bH = c
		bI = 3122
		bJ = d
		bK = f
		bL = h
		bM = 0
		bN = l
		bO = i
		bP = S
		bQ = I
		bR = G
		bS = D
		goto i
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mW {
		goto cn
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mX
	if mX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cn:
	ea = m.Env.PyLong_FromSsize_t(m, mV)
	a = m.M
	if ea == 0 {
		m6 = 3122
		m7 = 0
		goto bC
	}
	mY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mY {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mZ
	if mZ != 0 {
		h = ea
		j = S
		am = l
		V = k
		goto bq
	}
	goto bE
	goto bE
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, j8, b, d, j9, ka, c5, kb, kc, kd, c6, c7, ke, bJ, kf, at int32
	var c8, c9, kg, kh, ki, bK, bL, kj, kk, kl, da, db, km, dc, kn, I int32
	var ko, kp, aP, aQ, dd, de, df, dg, af, au, dh, di, bM, ag, dj, dk int32
	var dl, dm, kq, kr, dn, do, ks, dp, kt, ku, dq, kv, aR, dr, kw, kx int32
	var ky, kz, ds, kA, dt, kB, kC, p, du, kD, kE, kF, kG, dv, dw, dx int32
	var dy, dz, dA, dB, kH, bN, kI, av, dC, dD, kJ, kK, kL, bO, dE, dF int32
	var kM, bP, kN, aw, dG, dH, kO, kP, kQ, bQ, aS, kR, kS, ah, bR, dI int32
	var dJ, bS, bT, bU, dK, dL, J, aT, aU, bV, kT, bW, dM, dN, bX, dO int32
	var dP, K, kU, aV, dQ, kV, kW, kX, kY, dR, kZ, dS, k0, k1, bY, dT int32
	var k2, k3, aW, aX, dU, dV, dW, dX, ai, ax, dY, dZ, k4, d0, d1, d2 int32
	var d3, bZ, d4, d5, d6, d7, d8, k5, d9, k6, aY, ea, k7, k8, k9, la int32
	var eb, lb, ec, lc, ld, i, le, lf, lg, lh, ed, ee, ef, eg, eh, li int32
	var ei, b0, lj, ej, lk, ll, aj, ay, lm, ek, ln, el, lo, lp, y, b1 int32
	var em, en, lq, eo, lr, ep, ls, lt, eq, er, lu, lv, lw, lx, es, et int32
	var eu, ev, V, ew, ex, ly, lz, z, ey, ez, b2, eA, eB, eC, b3, lA int32
	var eD, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, az, q, lN int32
	var aZ, eE, lO, lP, lQ, lR, eF, lS, eG, lT, lU, r, b4, b5, lV, eH int32
	var lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, ak, W, b6, eI int32
	var eJ, mb, mc, eK, eL, md, me, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, mf, mg, eW, mh, mi, mj, b7, eX, eY, mk, eZ, b8, ml, e0, mm int32
	var mn, s, e1, e2, e3, mo, mp, e4, e5, b9, e6, e7, e8, mq, ca, e9 int32
	var mr, ms, mt, mu, cb, cc, mv, fa, cd, fb, fc, mw, mx, my, mz, fd int32
	var fe, mA, ce, mB, aA, ff, fg, mC, mD, mE, cf, L, mF, a0, fh, mG int32
	var mH, mI, mJ, fi, mK, fj, mL, mM, X, aB, mN, mO, a1, cg, fk, fl int32
	var fm, fn, aC, Y, fo, fp, fq, mP, N, fr, mQ, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, ch, fC, mR, mS, t, ci, mT, mU, mV, A, mW int32
	var mX, a2, cj, fD, fE, fF, fG, aD, ck, fH, fI, cl, aE, fJ, fK, fL int32
	var fM, fN, cm, fO, fP, fQ, mY, mZ, j, cn, m0, fR, m1, m2, m3, m4 int32
	var fS, m5, m6, m7, m8, fT, m9, na, nb, nc, nd, a3, a4, fU, fV, fW int32
	var fX, al, co, fY, fZ, cp, ne, nf, ng, nh, ni, O, nj, f0, nk, f1 int32
	var f2, f3, f4, cq, f5, f6, cr, f7, f8, f9, nl, nm, nn, no, am, h int32
	var np, nq, nr, ga, ns, gb, nt, nu, P, gc, nv, gd, cs, nw, ge, nx int32
	var ny, gf, ct, gg, gh, nz, gi, cu, nA, gj, nB, nC, Q, gk, nD, gl int32
	var cv, nE, gm, nF, nG, gn, gp, gq, gr, a5, gs, gt, gu, a6, gv, gw int32
	var gx, a7, gy, gz, gA, nH, gB, nI, gC, nJ, nK, nL, gD, nM, nN, nO int32
	var nP, an, gE, gF, gG, gH, gI, gJ, cw, k, l, n, gK, a8, gL, gM int32
	var gN, gO, gP, w, aF, a9, gQ, gR, gS, nQ, nR, nS, ba, nT, gT, nU int32
	var nV, nW, gU, nX, nY, nZ, n0, u, gV, gW, cx, gX, gY, gZ, n1, n2 int32
	var n3, n4, n5, cy, g0, g1, n6, n7, n8, n9, cz, bb, g2, g3, g4, bc int32
	var g5, g6, g7, bd, g8, g9, ha, be, oa, hb, bf, bg, hc, hd, he, hf int32
	var hg, hh, bh, hi, ob, oc, od, oe, hj, of, hk, og, oh, v, oi, oj int32
	var ok, ol, hl, hm, hn, ho, hp, hq, om, on, hr, cA, bi, hs, oo, op int32
	var oq, or, ht, os, hu, ot, ou, Z, ao, ov, ow, ap, cB, hv, hw, cC int32
	var cD, hx, hy, aG, bj, bk, ox, oy, aa, hz, oz, cE, hA, hB, hC, hD int32
	var cF, hE, hF, hG, oA, oB, R, oC, oD, cG, cH, hH, hI, hJ, hK, hL int32
	var aH, hM, hN, oE, hO, aI, hP, hQ, hR, hS, oF, cI, oG, oH, oI, bl int32
	var hT, oJ, oK, oL, oM, hU, oN, hV, oO, oP, aq, hW, hX, hY, oQ, oR int32
	var oS, oT, oU, hZ, h0, oV, cJ, oW, bm, h1, h2, oX, oY, oZ, h3, o0 int32
	var bn, h4, o1, o2, o3, o4, h5, o5, h6, o6, o7, ab, ar, cK, o8, o9 int32
	var cL, aJ, h7, h8, cM, cN, cO, h9, ia, B, bo, bp, ib, pa, S, ic int32
	var pb, C, id, ie, ig, ih, ii, ij, cP, ik, il, im, cQ, in, pc, io int32
	var ip, ac, pd, iq, ir, pe, pf, is, e, it, pg, iu, iv, ad, iw, ix int32
	var iy, bq, ph, ae, iz, pi, br, bs, iA, iB, iC, iD, aK, as, iE, iF int32
	var cR, pj, iG, iH, iI, iJ, iK, bt, iL, iM, iN, iO, pk, cS, T, pl int32
	var iP, aL, iQ, bu, iR, pm, iS, cT, cU, pn, bv, iT, po, pp, pq, pr int32
	var iU, ps, iV, pt, pu, f, bw, iW, pv, pw, px, py, iX, pz, iY, pA int32
	var pB, g, pC, pD, pE, pF, pG, pH, pI, iZ, i0, i1, cV, pJ, i2, i3 int32
	var i4, pK, i5, i6, pL, i7, pM, pN, cW, pO, pP, pQ, pR, cX, aM, i8 int32
	var i9, cY, ja, jb, jc, jd, je, jf, cZ, jg, jh, aN, U, ji, jj, jk int32
	var bx, jl, jm, jn, by, jo, jp, jq, pS, jr, pT, js, pU, bz, jt, ju int32
	var c0, D, o, jv, pV, pW, pX, jw, pY, pZ, p0, c1, E, jx, jy, c2 int32
	var jz, jA, jB, p1, p2, p3, p4, p5, c3, jC, jD, p6, p7, p8, p9, c4 int32
	var qa, qb, qc, qd, qe, jE, qf, qg, qh, qi, bA, jF, jG, qj, aO, jH int32
	var jI, qk, ql, jJ, jK, qm, qn, qo, qp, qq, qr, jL, jM, qs, jN, bB int32
	var qt, bC, bD, jO, jP, jQ, jR, bE, jS, jT, F, G, jU, jV, c, bF int32
	var jW, jX, H, bG, jY, jZ, bH, j0, j1, bI, j2, j3, qu, j4, qv, j5 int32
	var j6, j7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, kX, k9, lQ, mI, m3, m7, nb, od, oq, oL, o3, pq, px
	x = 0
	j8 = m.G0
	b = j8 - 304
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch j9 {
	case 0:
		goto bv
	case 1:
		goto bw
	case 2:
		goto bx
	default:
		j5 = x
	}
by:
	m.G0 = b + 304
	return j5
m:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+300))
	j5 = qv
	goto by
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bG == 0 {
		goto n
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jY {
		goto n
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jZ
	if jZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
n:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bH == 0 {
		goto o
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < j0 {
		goto o
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = j1
	if j1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
o:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bI == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
p:
	qu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if qu == 0 {
		goto j
	}
	Fn6696(m, 0)
	a = m.M
	j4 = m.G1
	Fn6255(m, j4+46225, H, j4+2714)
	a = m.M
	goto j
a:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bF == 0 {
		H = c
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jW {
		H = c
		goto b
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	if jX != 0 {
		H = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	H = c
	goto b
e:
	jU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jU {
		c = G
		goto a
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jV
	if jV != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = G
	goto a
k:
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(jN))) = qt
	bC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bB == 0 {
		goto q
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		goto q
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jP
	if jP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	if bD == 0 {
		goto r
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jQ {
		goto r
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jR
	if jR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	bE = 875
	if bC == 0 {
		c = bE
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jS {
		c = bE
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jT
	if jT != 0 {
		c = bE
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	c = bE
	goto a
g:
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < jM {
		goto j
	}
	qs = m.G5
	*(*int32)(unsafe.Add(a, uint32(qs))) = jM + 1
	goto j
bz:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, qm)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, qn)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6160(m, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qp, qq, qr)
	a = m.M
	goto g
s:
	jJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jJ {
		c = ar
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jK
	if jK != 0 {
		c = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ar
	goto a
bA:
	qk = m.G4
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	m.Env.PyErr_SetObject(m, ql, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bA
	jF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jF {
		aO = bA
		goto bB
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bC:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aO = qj
bB:
	if aO != 0 {
		goto bD
	}
	c = 894
	goto a
bE:
	qd = m.G1
	qe = m.Env.Py_EnterRecursiveCall(m, qd+14230)
	a = m.M
	if qe != 0 {
		goto Y
	}
	jE = m.T0[js].(func(*base.Module, int32, int32, int32) int32)(m, U, jr, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jE != 0 {
		bA = jE
		goto t
	}
	qf = m.Env.PyErr_Occurred(m)
	a = m.M
	if qf != 0 {
		goto Y
	}
	qg = m.G1
	qh = m.G24
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	m.Env.PyErr_SetString(m, qi, qg+53532)
	a = m.M
Y:
	bA = 0
	goto t
c:
	jv = 0
	Fn6160(m, jv)
	a = m.M
	Fn6160(m, D)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn6160(m, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn6160(m, pW)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn6160(m, pX)
	a = m.M
	jw = m.G1
	Fn6255(m, jw+46033, 895, jw+2714)
	a = m.M
	Fn6697(m, l1, b+292, b+284, b+296)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pY
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p0
	c1 = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c1
	if c1 == jv {
		goto u
	}
	E = Fn6295(m, o, c1, 0)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jx {
		goto Z
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jy
	if jy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jz = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jz {
		goto aa
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jA
	if jA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aa:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jB
	if E == jB {
		goto u
	}
	p1 = m.G26
	if E == p1 {
		goto ab
	}
	p2 = m.G14
	if E == p2 {
		goto ab
	}
	p3 = m.G5
	if E != p3 {
		goto bF
	}
ab:
	p4 = m.G26
	c3 = base.B2i32(E == p4)
bG:
	jC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jC {
		goto ac
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jD
	if jD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if c3 < 0 {
		goto u
	}
	if c3 != 0 {
		goto bz
	}
	p6 = m.Env.PyThreadState_Get(m)
	a = m.M
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, p6, p7, p8, p9)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
u:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+260))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn6707(m, l1, qa, qb, qc)
	a = m.M
	c = 894
	goto a
v:
	D = 0
	o = c0
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cT
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iS
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
ad:
	if aN == 0 {
		goto x
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ji {
		goto x
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jj
	if jj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jk
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bx == jk {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jl {
		goto y
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jm
	if jm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
y:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jn
	by = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if by == jn {
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jo {
		goto z
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jp
	if jp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jq
	if U == jq {
		goto g
	}
	pS = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[21])))
	pT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	js = *(*int32)(unsafe.Add(a, uint32(pT)+64))
	if js != 0 {
		goto bE
	}
	pU = m.Env.PyObject_Call(m, U, jr, int32(0))
	a = m.M
	bA = pU
	goto t
f:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bh != 0 {
		goto bI
	}
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hi + 11158
	ob = m.G43
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, hi+10711, b+48)
	a = m.M
	c = 886
	goto a
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if a9 == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	gS = m.G1
	Fn6255(m, gS+46033, aF, gS+2714)
	a = m.M
	Fn6697(m, l1, b+284, b+288, b+296)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nS
	ba = m.Env.PyTuple_FromArray(m, b+224, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ba
	if ba == 0 {
		goto k
	}
	nT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	if gT != 0 {
		goto bJ
	}
	nU = m.Env.PyObject_Call(m, w, ba, int32(0))
	a = m.M
	u = nU
ae:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto af
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gX = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gX {
		goto ag
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gY
	if gY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ag:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gZ
	if u == gZ {
		goto k
	}
	n1 = m.G26
	if u == n1 {
		goto ah
	}
	n2 = m.G14
	if u == n2 {
		goto ah
	}
	n3 = m.G5
	if u != n3 {
		goto bK
	}
ah:
	n4 = m.G26
	cy = base.B2i32(u == n4)
bL:
	g0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g0 {
		goto ai
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g1
	if g1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	if cy < 0 {
		goto k
	}
	if cy != 0 {
		goto bM
	}
	n6 = m.Env.PyThreadState_Get(m)
	a = m.M
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn6286(m, n6, n7, n8, n9)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cz
	goto k
d:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gK
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if a8 == gK {
		goto B
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gL {
		goto B
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gM
	if gM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	if l == gN {
		w = k
		aF = n
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		w = k
		aF = n
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gP
	if gP != 0 {
		w = k
		aF = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	w = k
	aF = n
	goto h
C:
	k = t
	l = cw
	n = 876
	goto d
aj:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		c = aB
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		c = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aB
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nq = m.G5
	if np == nq {
		goto ak
	}
	nr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[22])))
	ns = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ns)+72))
	if gb == 0 {
		goto bN
	}
	nt = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, am, ga)
	a = m.M
	P = nt
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
	gc = 884
	if P != 0 {
		goto bP
	}
	k = h
	l = 0
	n = gc
	goto d
al:
	ko = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kp = m.G32
	if ko == kp {
		goto bQ
	}
	af = 0
	au = I
	dh = b + 228
	di = -2147483648
bR:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	ag = Fn6235(m, au, dh, di, bM)
	a = m.M
	if af == bM {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto E
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	if ag != 0 {
		goto bS
	}
	c = 859
	goto a
bx:
	db = *(*int32)(unsafe.Add(a, uint32(d)+40))
	km = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j7
	dc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j7
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dc
	if l2 != 0 {
		aN = dc
		U = db
		goto ad
	}
	c0 = db
	goto v
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j6
	kk = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kk
	if l2 != 0 {
		goto bT
	}
	k = bL
	l = 0
	n = 876
	goto d
bv:
	ka = m.G5
	if l2 == ka {
		goto bU
	}
	c5 = 858
	if l2 == 0 {
		c = c5
		goto a
	}
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+68829)
	a = m.M
	c = c5
	goto a
bU:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[23])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[24])))
	kf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, ke, bJ, kf)
	a = m.M
	if at == c6 {
		goto bV
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = at
	I = at
	goto al
bV:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto an
	}
	kg = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, c9, kh)
	a = m.M
	if ki != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 859
	goto a
an:
	bK = Fn6258(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bK
	if bK != 0 {
		I = bK
		goto al
	}
	c = 859
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bT:
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < da {
		am = l2
		h = bL
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = da + 1
	am = l2
	h = bL
	goto D
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dd {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dd + 1
bY:
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < de {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = de + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aQ
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	af = aP
	au = aQ
	dh = b + 224
	di = 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ag
	kq = m.G5
	if ag == kq {
		goto b0
	}
	kr = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[25])))
	do = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ks = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ks)+76))
	if dp == 0 {
		goto b1
	}
	kt = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, ag, dn, do)
	a = m.M
	dq = kt
b2:
	if !(0 <= dq) {
		c = 861
		goto a
	}
b0:
	kv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(kv)+8))
	if aR != 0 {
		goto b3
	}
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 11148
	kw = m.G17
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, dr+68239, b)
	a = m.M
	c = 864
	goto a
b1:
	ku = m.Env.PyObject_SetAttr(m, ag, dn, do)
	a = m.M
	dq = ku
	goto b2
b3:
	kz = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[26])))
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if dt == 0 {
		goto b4
	}
	kB = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aR, ds)
	a = m.M
	p = kB
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = p
	du = 864
	if p == 0 {
		c = du
		goto a
	}
	kD = m.G26
	if p == kD {
		goto ap
	}
	kE = m.G14
	if p == kE {
		goto ap
	}
	kF = m.G5
	if p != kF {
		goto b6
	}
ap:
	kG = m.G26
	dw = base.B2i32(p == kG)
b7:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dz
	if dw == dz {
		goto b8
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[23])))
	bN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[27])))
	kI = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, kH, bN, kI)
	a = m.M
	if av == dA {
		goto b9
	}
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = av
	K = av
cb:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	if aV != 0 {
		goto cc
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ + 11148
	kV = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, dQ+68239, b+208)
	a = m.M
	c = 863
	goto a
b4:
	kC = m.Env.PyObject_GetAttr(m, aR, ds)
	a = m.M
	p = kC
	goto b5
b6:
	dv = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dv < 0 {
		c = du
		goto a
	}
	dw = dv
	goto b7
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	if aY != 0 {
		goto cd
	}
	ea = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea + 11148
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ea+68239, b+16)
	a = m.M
	c = 867
	goto a
b8:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dE
	dF = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[23])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	kN = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kM, bP, kN)
	a = m.M
	if aw == dE {
		goto ce
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aw
	aS = aw
cg:
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	kS = m.G32
	if kR == kS {
		goto ch
	}
	J = 0
	aT = b + 228
	aU = -2147483648
F:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	kT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bW = Fn6235(m, kT, aT, aU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bW
	if J == bV {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dO {
		goto as
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = dP
	if dP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if bW != 0 {
		d9 = bW
		goto ar
	}
	c = 865
	goto a
b9:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto at
	}
	kJ = m.G20
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_GivenExceptionMatches(m, dD, kK)
	a = m.M
	if kL != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	c = 863
	goto a
at:
	bO = Fn6258(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bO
	if bO != 0 {
		K = bO
		goto cb
	}
	c = 863
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
ce:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto au
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, dH, kP)
	a = m.M
	if kQ != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 865
	goto a
au:
	bQ = Fn6258(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bQ
	if bQ != 0 {
		aS = bQ
		goto cg
	}
	c = 865
	goto a
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ch:
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ah
	bR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI + 1
ck:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
cl:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bR
	bT = 1
	bU = b + 224
	dK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dK {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = dL
	if dL != 0 {
		J = ah
		aT = bU
		aU = bT
		goto F
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	J = ah
	aT = bU
	aU = bT
	goto F
cc:
	kY = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[26])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if dS == 0 {
		goto cm
	}
	k0 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aV, dR)
	a = m.M
	bY = k0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bY
	dT = 863
	if bY == 0 {
		c = dT
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k3 = m.G32
	if k2 == k3 {
		goto co
	}
	ai = 0
	ax = K
	dY = b + 228
	dZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ai
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k4
	d0 = 0
	d1 = Fn6235(m, ax, dY, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d1
	if ai == d0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	d4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d4 {
		goto av
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d5
	if d5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aw:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d8
	if d1 == d8 {
		c = dT
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d9 = k5
	goto ar
cm:
	k1 = m.Env.PyObject_GetAttr(m, aV, dR)
	a = m.M
	bY = k1
	goto cn
co:
	aW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dU {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dU + 1
cq:
	dV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dV {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dV + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aX
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ax:
	ai = aW
	ax = aX
	dY = b + 224
	dZ = 2
	goto cp
cd:
	la = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[29])))
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if ec == 0 {
		goto cs
	}
	lc = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aY, eb)
	a = m.M
	i = lc
ct:
	if i != 0 {
		goto cu
	}
	c = 867
	goto a
cs:
	ld = m.Env.PyObject_GetAttr(m, aY, eb)
	a = m.M
	i = ld
	goto ct
cu:
	le = m.G26
	if i == le {
		goto ay
	}
	lf = m.G14
	if i == lf {
		goto ay
	}
	lg = m.G5
	if i != lg {
		goto cv
	}
ay:
	lh = m.G26
	ef = base.B2i32(i == lh)
cw:
	eg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if ef == 0 {
		goto aA
	}
	li = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[30])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if ej == 0 {
		goto cx
	}
	lk = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, b0, ei)
	a = m.M
	aj = lk
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aj
	ay = 869
	if aj == 0 {
		c = ay
		goto a
	}
	lm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[31])))
	ln = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if el == 0 {
		goto cz
	}
	lo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, aj, ek)
	a = m.M
	y = lo
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = y
	if y == 0 {
		c = ay
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aB:
	lq = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[32])))
	lr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(lr)+64))
	if ep == 0 {
		goto cB
	}
	ls = m.G1
	lt = m.Env.Py_EnterRecursiveCall(m, ls+14230)
	a = m.M
	if lt != 0 {
		goto I
	}
	eq = 0
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, y, eo, eq)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if er == eq {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
cD:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aC
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = V
	ew = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ew + 1
cE:
	ex = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = V
	z = m.Env.PyObject_VectorcallMethod(m, lz, b+224, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eC
	if z == eC {
		c = ay
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lA = m.G33
	if b3 != lA {
		goto cF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eD {
		q = z
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eD + 1
	lB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = lB
J:
	if az != 0 {
		q = az
		goto aF
	}
	c = 870
	goto a
cv:
	ed = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ed {
		ef = ed
		goto cw
	}
	ee = 867
	if i == 0 {
		c = ee
		goto a
	}
	F = i
	G = ee
	goto e
aA:
	mk = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[30])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ml = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if e0 == 0 {
		goto cG
	}
	mm = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, b8, eZ)
	a = m.M
	s = mm
cH:
	e1 = 871
	if s == 0 {
		c = e1
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e2 + 1
cI:
	e3 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	e4 = m.Env.PyObject_VectorcallMethod(m, mp, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if e5 < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ca = e4
cK:
	if ca == 0 {
		c = e1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e9
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[36])))
	if ms == e9 {
		goto aG
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[37])))
	cb = Fn6228(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	cc = 872
	if cb == 0 {
		c = cc
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fa = m.Env.PyObject_IsInstance(m, mv, cb)
	a = m.M
	if fa == -1 {
		c = cc
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fb = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if fa != 0 {
		goto aG
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[38])))
	my = m.G12
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	fd = 0
	Fn6291(m, mz, mx, fd, fd)
	a = m.M
	c = cc
	goto a
cx:
	ll = m.Env.PyObject_GetAttr(m, b0, ei)
	a = m.M
	aj = ll
	goto cy
cz:
	lp = m.Env.PyObject_GetAttr(m, aj, ek)
	a = m.M
	y = lp
	goto cA
cB:
	es = 0
	et = m.Env.PyObject_Call(m, y, eo, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = et
	if et == es {
		c = ay
		goto a
	}
	goto cD
I:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = ay
	goto a
cC:
	lu = m.Env.PyErr_Occurred(m)
	a = m.M
	if lu != 0 {
		goto I
	}
	lv = m.G1
	lw = m.G24
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+53532)
	a = m.M
	goto I
aF:
	lN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(lN)+8))
	if aZ != 0 {
		goto cL
	}
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eE + 11148
	lO = m.G17
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, eE+68239, b+192)
	a = m.M
	F = q
	G = 870
	goto e
cF:
	lC = m.G27
	if b3 == lC {
		lD = m.G27
		lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
		lF = m.T0[lE].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lF
		goto J
	}
	lG = m.G25
	if b3 == lG {
		lH = m.G25
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		az = lJ
		goto J
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[39])))
	lM = m.Env.PyObject_Format(m, z, lL)
	a = m.M
	az = lM
	goto J
cL:
	lR = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[29])))
	lS = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if eG == 0 {
		goto cM
	}
	lT = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, aZ, eF)
	a = m.M
	r = lT
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	b4 = 870
	if r == 0 {
		F = q
		G = b4
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lV = m.G33
	if b5 != lV {
		goto cO
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH < 1073741824 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = r
	W = r
cQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aI:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = q
	eK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = W
	eL = 3
	md = *(*int32)(unsafe.Add(a, uint32(q)+8))
	me = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(W)+16))
	eN = 25
	eO = 31
	eP = 2
	eQ = 7
	eR = Fn6750(m, b+272, eL, md+me+eL, eM<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eM)>>(uint(eP)%32))&eQ|(eK<<(uint(eN)%32)>>(uint(eO)%32)+int32(uint32(eK)>>(uint(eP)%32))&eQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eR
	if eR == 0 {
		F = q
		G = b4
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eS {
		goto aJ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eT
	if eT != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[29])))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	mh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mj = m.Env.PyObject_SetItem(m, mh, mg, mi)
	a = m.M
	if eW <= mj {
		goto cR
	}
	c = 870
	goto a
cM:
	lU = m.Env.PyObject_GetAttr(m, aZ, eF)
	a = m.M
	r = lU
	goto cN
l:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ak
	if ak == 0 {
		F = q
		G = b4
		goto e
	}
	W = ak
	goto cQ
cO:
	lX = m.G27
	if b5 != lX {
		goto cS
	}
	lY = m.G27
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+44))
	l3 = m.T0[lZ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ak = l3
	goto l
cP:
	*(*int32)(unsafe.Add(a, uint32(r))) = eH + 1
	lW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ak = lW
	goto l
cS:
	l4 = m.G25
	if b5 == l4 {
		l5 = m.G25
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
		l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ak = l7
		goto l
	}
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[39])))
	ma = m.Env.PyObject_Format(m, r, l9)
	a = m.M
	ak = ma
	goto l
cR:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eX {
		goto aL
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eY
	if eY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto aA
cG:
	mn = m.Env.PyObject_GetAttr(m, b8, eZ)
	a = m.M
	s = mn
	goto cH
cJ:
	b9 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e7 = b9
cU:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ca = mq
	goto cK
cT:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6
	goto cU
aG:
	fe = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[23])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[41])))
	mB = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, mA, ce, mB)
	a = m.M
	if aA == 0 {
		goto cV
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ff {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ff + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
	L = aA
cX:
	mF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	if a0 != 0 {
		goto cY
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh + 11148
	mG = m.G17
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, fh+68239, b+32)
	a = m.M
	c = 875
	goto a
cV:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto aN
	}
	mC = m.G20
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, fg, mD)
	a = m.M
	if mE != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	c = 875
	goto a
aN:
	cf = Fn6258(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cf
	if cf != 0 {
		L = cf
		goto cX
	}
	c = 875
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cY:
	mJ = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[26])))
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if fj == 0 {
		goto c0
	}
	mL = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, a0, fi)
	a = m.M
	X = mL
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = X
	aB = 875
	if X == 0 {
		c = aB
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mO = m.G32
	if mN == mO {
		goto c2
	}
	aC = L
	Y = 0
	fo = b + 228
	fp = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	fq = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mP
	N = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
	if N == 0 {
		ch = Y
		goto c4
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fr + 1
c5:
	mQ = m.Env.PyObject_Vectorcall(m, aC, fo, fp, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mQ
	if Y == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		goto c6
	}
	ch = fA
c4:
	fC = 875
	if ch == 0 {
		c = fC
		goto a
	}
	F = ch
	G = fC
	goto e
c0:
	mM = m.Env.PyObject_GetAttr(m, a0, fi)
	a = m.M
	X = mM
	goto c1
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fk + 1
c7:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a1
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aR:
	aC = a1
	Y = cg
	fo = b + 224
	fp = 1
	goto c3
c6:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[44])))
	t = Fn6705(m, fB, mS)
	a = m.M
	if t == 0 {
		c = aB
		goto a
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ci
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mV = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[45])))
	A = Fn6705(m, mU, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = A
	if A == ci {
		goto aj
	}
	mW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mX = m.G32
	if mW == mX {
		goto c9
	}
	aD = A
	ck = ci
	fH = b + 228
	fI = -2147483648
da:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ck
	aE = Fn6235(m, aD, fH, fI, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aE
	Fn6160(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	if aE == fL {
		goto aj
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fM {
		goto aT
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN
	if fN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fO {
		goto aU
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fP
	if fP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aU:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fQ
	Fn6706(m, l1, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fQ
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[46])))
	j = Fn6228(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j
	if j != 0 {
		goto db
	}
	w = t
	aF = 876
	goto h
c9:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fD + 1
dc:
	fE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fE {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fE + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a2
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	aD = a2
	ck = cj
	fH = b + 224
	fI = 1
	goto da
db:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if m0 == 0 {
		fR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fR + 11148
		m1 = m.G17
		m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
		m3 = m.Env.PyErr_Format(m, m2, fR+68239, b+144)
		a = m.M
		k = t
		l = j
		n = 878
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if m4 == 0 {
		fS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS + 43986
		m5 = m.G17
		m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
		m7 = m.Env.PyErr_Format(m, m6, fS+68239, b+160)
		a = m.M
		k = t
		l = j
		n = 879
		goto d
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if m8 == 0 {
		fT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = fT + 28047
		m9 = m.G17
		na = *(*int32)(unsafe.Add(a, uint32(m9)))
		nb = m.Env.PyErr_Format(m, na, fT+68239, b+176)
		a = m.M
		k = t
		l = j
		n = 881
		goto d
	}
	nc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nd = m.G32
	if nc == nd {
		goto de
	}
	al = j
	co = 0
	fY = b + 224 | 4
	fZ = -2147483648
df:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	nh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ne
	ni = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O
	nj = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	if O == 0 {
		cw = al
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = f0 + 1
dg:
	nk = m.Env.PyObject_Vectorcall(m, al, fY, fZ, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nk
	Fn6160(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aW
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cq
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if f5 == cq {
		cw = cq
		goto C
	}
	f6 = Fn6701(m, l0, f5, b+300)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aY:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f9
	if f6 == 1 {
		goto dh
	}
	if f6 != 0 {
		cw = f9
		goto C
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	am = nl
	h = t
	goto D
de:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fU + 1
di:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a4
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	al = a4
	co = a3
	fY = b + 224
	fZ = 1
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	nm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = no
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if a5 == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gu
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if a6 == gu {
		goto M
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
M:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gx
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if a7 == gx {
		goto N
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto N
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gA
	if h == gA {
		goto f
	}
	nH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[21])))
	nI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nI)+64))
	if gC != 0 {
		goto dk
	}
	nJ = m.Env.PyObject_Call(m, h, gB, int32(0))
	a = m.M
	an = nJ
a0:
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	if an != 0 {
		goto dl
	}
	c = 875
	goto a
bN:
	nu = m.Env.PyObject_GetAttr(m, am, ga)
	a = m.M
	P = nu
	goto bO
bP:
	nv = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[22])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if ge == 0 {
		goto dm
	}
	nx = m.T0[ge].(func(*base.Module, int32, int32, int32) int32)(m, cs, gd, P)
	a = m.M
	gf = nx
dn:
	ct = 0
	if gf < ct {
		k = h
		l = ct
		n = gc
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a2:
	nz = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[48])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if gj == 0 {
		goto do
	}
	nB = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, cu, gi)
	a = m.M
	Q = nB
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Q
	gk = 885
	if Q == 0 {
		k = h
		l = ct
		n = gk
		goto d
	}
	nD = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[48])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	nE = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(nE)+76))
	if gm == 0 {
		goto dq
	}
	nF = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, cv, gl, Q)
	a = m.M
	gn = nF
dr:
	gp = 0
	if gn < gp {
		k = h
		l = gp
		n = gk
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gq {
		goto a3
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gr
	if gr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	goto ak
dm:
	ny = m.Env.PyObject_SetAttr(m, cs, gd, P)
	a = m.M
	gf = ny
	goto dn
do:
	nC = m.Env.PyObject_GetAttr(m, cu, gi)
	a = m.M
	Q = nC
	goto dp
dq:
	nG = m.Env.PyObject_SetAttr(m, cv, gl, Q)
	a = m.M
	gn = nG
	goto dr
dk:
	nK = m.G1
	nL = m.Env.Py_EnterRecursiveCall(m, nK+14230)
	a = m.M
	if nL != 0 {
		goto a4
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, h, gB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		an = gD
		goto a0
	}
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM != 0 {
		goto a4
	}
	nN = m.G1
	nO = m.G24
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	m.Env.PyErr_SetString(m, nP, nN+53532)
	a = m.M
a4:
	an = 0
	goto a0
dl:
	gG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gG {
		goto a5
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gH
	if gH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto f
bJ:
	nV = m.G1
	nW = m.Env.Py_EnterRecursiveCall(m, nV+14230)
	a = m.M
	if nW != 0 {
		goto a6
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, w, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		u = gU
		goto ae
	}
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		goto a6
	}
	nY = m.G1
	nZ = m.G24
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	m.Env.PyErr_SetString(m, n0, nY+53532)
	a = m.M
a6:
	u = 0
	goto ae
bK:
	n5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cy = n5
	goto bL
bM:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bb == 0 {
		goto O
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g2 {
		goto O
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g3
	if g3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g4
	bc = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bc == g4 {
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g5 {
		goto P
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g6
	if g6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
P:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g7
	bd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bd == g7 {
		goto Q
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g8 {
		goto Q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g9
	if g9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	be = *(*int32)(unsafe.Add(a, uint32(ha)))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(ha))) = oa
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	bf = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if be == hb {
		goto R
	}
	hc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hc {
		goto R
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hd
	if hd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	he = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < he {
		goto S
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf
	if hf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	if bf == 0 {
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hg {
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hh
	if hh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto f
bI:
	oe = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[48])))
	of = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if hk == 0 {
		goto ds
	}
	og = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, bh, hj)
	a = m.M
	v = og
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	if v != 0 {
		goto du
	}
	H = 886
	goto b
ds:
	oh = m.Env.PyObject_GetAttr(m, bh, hj)
	a = m.M
	v = oh
	goto dt
du:
	oi = m.G26
	if v == oi {
		goto a7
	}
	oj = m.G14
	if v == oj {
		goto a7
	}
	ok = m.G5
	if v != ok {
		goto dv
	}
a7:
	ol = m.G26
	hm = base.B2i32(v == ol)
dw:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto a8
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hp
	if hm == hp {
		goto dx
	}
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hq
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[49])))
	hr = Fn6228(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hr
	cA = 887
	if hr == hq {
		c = cA
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bi != 0 {
		goto dy
	}
	hs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hs + 11158
	oo = m.G43
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, hs+10711, b+128)
	a = m.M
	c = 888
	goto a
dv:
	hl = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= hl {
		hm = hl
		goto dw
	}
	c = 886
	goto a
dx:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[36])))
	if oH == 0 {
		goto a9
	}
	oI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	if bl != 0 {
		goto dz
	}
	hT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT + 11148
	oJ = m.G17
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, hT+68239, b+112)
	a = m.M
	c = 893
	goto a
dy:
	or = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[48])))
	os = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hu == 0 {
		goto dA
	}
	ot = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, bi, ht)
	a = m.M
	Z = ot
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Z
	if Z != 0 {
		goto dC
	}
	c = 888
	goto a
dA:
	ou = m.Env.PyObject_GetAttr(m, bi, ht)
	a = m.M
	Z = ou
	goto dB
dC:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ov = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ow = m.G32
	if ov == ow {
		goto dD
	}
	aG = 0
	bj = b + 228
	bk = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aG
	ox = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ox
	oy = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[50])))
	if aa == 0 {
		c = cA
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hz {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hz + 1
dE:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cE = m.Env.PyObject_Vectorcall(m, oz, bj, bk, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cE
	Fn6160(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hA {
		goto ba
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hB
	if hB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hC {
		goto bb
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hD
	if hD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bc:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hG
	if cE == hG {
		c = cA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[51])))
	R = Fn6228(m, oB)
	a = m.M
	if R != 0 {
		goto dF
	}
	H = 891
	goto b
dD:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ap
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv + 1
dG:
	hw = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cB
	cC = 2
	cD = b + 224
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hx {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hy
	if hy != 0 {
		aG = ap
		bj = cD
		bk = cC
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aG = ap
	bj = cD
	bk = cC
	goto T
dF:
	oC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oD = m.G32
	if oC == oD {
		goto dI
	}
	hL = b + 228
	aH = R
	hM = -2147483647
dJ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hN
	oE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = oE
	hO = 0
	aI = Fn6235(m, aH, hL, hM, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aI
	Fn6160(m, hN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto bd
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bd:
	if aI != 0 {
		goto dK
	}
	c = 891
	goto a
dI:
	cG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hH + 1
dL:
	hI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hI {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = hI + 1
dM:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto be
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hK
	if hK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
be:
	hL = b + 224
	aH = cH
	hM = 2
	goto dJ
dK:
	hR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hR {
		goto bf
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hS
	if hS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bf:
	oF = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = 0
	Fn6291(m, oF, cI, cI, cI)
	a = m.M
	H = 892
	goto b
a9:
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[23])))
	cJ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[41])))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, oV, cJ, oW)
	a = m.M
	if bm == 0 {
		goto dN
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h1 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h1 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bm
dP:
	o0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(o0)+8))
	if bn != 0 {
		goto dQ
	}
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h4 + 11148
	o1 = m.G17
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, h4+68239, b+64)
	a = m.M
	c = 894
	goto a
dz:
	oM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[26])))
	oN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hV == 0 {
		goto dR
	}
	oO = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, bl, hU)
	a = m.M
	aq = oO
dS:
	hW = 893
	if aq == 0 {
		H = hW
		goto b
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	oQ = m.G5
	if aq != oQ {
		goto a9
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[52])))
	oT = m.G12
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	hZ = 0
	Fn6291(m, oU, oS, hZ, hZ)
	a = m.M
	H = hW
	goto b
dR:
	oP = m.Env.PyObject_GetAttr(m, bl, hU)
	a = m.M
	aq = oP
	goto dS
dN:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto bh
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, h2, oY)
	a = m.M
	if oZ != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	c = 894
	goto a
bh:
	h3 = Fn6258(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h3
	if h3 != 0 {
		goto dP
	}
	c = 894
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
dQ:
	o4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[26])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if h6 == 0 {
		goto dU
	}
	o6 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, bn, h5)
	a = m.M
	ab = o6
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ab
	ar = 894
	if ab == 0 {
		c = ar
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	o8 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	o9 = m.G32
	if o8 == o9 {
		goto dW
	}
	B = 0
	bo = b + 228
	bp = -2147483648
U:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ib = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pa
	S = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
	if S == 0 {
		cQ = B
		goto dX
	}
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ic + 1
dY:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	C = m.Env.PyObject_Vectorcall(m, pb, bo, bp, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = C
	if B == 0 {
		goto V
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < id {
		goto V
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ie
	if ie != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ig = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ig {
		goto bi
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ih
	if ih != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto bj
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ik = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = im
	if C != 0 {
		goto dZ
	}
	cQ = im
dX:
	in = 894
	if cQ == 0 {
		c = in
		goto a
	}
	F = cQ
	G = in
	goto e
dU:
	o7 = m.Env.PyObject_GetAttr(m, bn, h5)
	a = m.M
	ab = o7
	goto dV
dW:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
d0:
	h8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < h8 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = h8 + 1
d1:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cL
	cN = 1
	cO = b + 224
	h9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < h9 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ia
	if ia != 0 {
		B = aJ
		bo = cO
		bp = cN
		goto U
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	B = aJ
	bo = cO
	bp = cN
	goto U
dZ:
	pc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[44])))
	ac = m.Env.X_PyType_Lookup(m, io, ip)
	a = m.M
	if ac == 0 {
		goto d2
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pd)+136))
	if iq != 0 {
		goto d3
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ir {
		e = ac
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir + 1
	e = ac
bl:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	pg = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[45])))
	ad = m.Env.X_PyType_Lookup(m, iu, iv)
	a = m.M
	if ad == it {
		goto bA
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+136))
	if ix != 0 {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iy + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
	ae = ad
	iz = iw
d6:
	pi = m.G32
	if iz == pi {
		goto d7
	}
	aK = ae
	as = 0
	iE = b + 228
	iF = -2147483648
d8:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = as
	pj = Fn6235(m, aK, iE, iF, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pj
	if as == cR {
		goto W
	}
	iG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iG {
		goto W
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iH
	if iH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iI {
		goto bm
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iJ
	if iJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bt == iK {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iL {
		goto bn
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iM
	if iM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bo
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cS = pk
d9:
	T = *(*int32)(unsafe.Add(a, uint32(cS)))
	if T == 0 {
		goto ea
	}
	pl = m.G5
	if T != pl {
		goto eb
	}
ea:
	iP = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if iP != 0 {
		cS = iP
		goto d9
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aL
	iS = aL
	cT = aL
	cU = aL
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	pn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(pn)+8))
	if bv != 0 {
		goto ed
	}
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iT + 11148
	po = m.G17
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, iT+68239, b+80)
	a = m.M
	c0 = e
	goto v
d3:
	is = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, ac, C, io)
	a = m.M
	if is == 0 {
		c = ar
		goto a
	}
	e = is
	goto bl
d2:
	pe = m.G4
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	m.Env.PyErr_SetObject(m, pf, ip)
	a = m.M
	c = ar
	goto a
d4:
	bq = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, ad, C, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bq
	if bq == 0 {
		goto s
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ae = bq
	iz = ph
	goto d6
d7:
	br = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iA + 1
ee:
	iB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iB + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bs
	iC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iC {
		goto bp
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iD
	if iD != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bp:
	aK = bs
	as = br
	iE = b + 224
	iF = 1
	goto d8
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	iQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iQ {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iQ + 1
eg:
	bu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bu
	iR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iR {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = iR + 1
eh:
	pm = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	iS = T
	cT = bu
	cU = pm
	goto ec
ed:
	pr = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[26])))
	ps = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if iV == 0 {
		goto ei
	}
	pt = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, bv, iU)
	a = m.M
	f = pt
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f
	if f == 0 {
		c0 = e
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bw != 0 {
		goto ek
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iW + 11158
	pv = m.G43
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, iW+10711, b+96)
	a = m.M
	D = f
	o = e
	goto c
ei:
	pu = m.Env.PyObject_GetAttr(m, bv, iU)
	a = m.M
	f = pu
	goto ej
ek:
	py = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[22])))
	pz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if iY == 0 {
		goto el
	}
	pA = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, bw, iX)
	a = m.M
	g = pA
em:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g
	if g == 0 {
		D = f
		o = e
		goto c
	}
	pC = m.G5
	if g != pC {
		goto en
	}
	pD = m.G1
	pE = m.G16
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	m.Env.PyErr_SetString(m, pF, pD+67955)
	a = m.M
	D = f
	o = e
	goto c
el:
	pB = m.Env.PyObject_GetAttr(m, bw, iX)
	a = m.M
	g = pB
	goto em
en:
	pG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pH = m.G9
	if pG != pH {
		goto eo
	}
	pI = *(*int32)(unsafe.Add(a, uint32(g)))
	if pI != 1 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
i:
	pK = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[54])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	pL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	if i7 == 0 {
		goto eq
	}
	pM = m.G1
	pN = m.Env.Py_EnterRecursiveCall(m, pM+14230)
	a = m.M
	if pN != 0 {
		goto X
	}
	cW = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, f, i5, i6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cW == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	aM = cW
es:
	i8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i8 {
		goto bq
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i9
	if i9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ja = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ja {
		goto br
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jb
	if jb != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	jc = Fn6701(m, l0, aM, b+300)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bs
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bs:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jf
	if jc == 1 {
		goto bH
	}
	if jc != 0 {
		D = jf
		o = e
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jg {
		goto bt
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jh
	if jh != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	aN = cT
	U = e
	goto ad
bu:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto i
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cV
	pJ = m.G9
	i2 = Fn6235(m, pJ, b+228, -2147483647, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i2
	if i2 == cV {
		D = f
		o = e
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i3 {
		goto i
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i4
	if i4 != 0 {
		goto i
	}
	goto bu
ep:
	iZ = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iZ
	if iZ == 0 {
		D = f
		o = e
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto i
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 == 0 {
		goto bu
	}
	goto i
eq:
	cX = m.Env.PyObject_Call(m, f, i5, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cX
	if cX == 0 {
		D = f
		o = e
		goto c
	}
	aM = cX
	goto es
X:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	D = f
	o = e
	goto c
er:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO != 0 {
		goto X
	}
	pP = m.G1
	pQ = m.G24
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	m.Env.PyErr_SetString(m, pR, pP+53532)
	a = m.M
	goto X
bF:
	p5 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	c3 = p5
	goto bG
bD:
	jH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jH {
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jI
	if jI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
}
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var rg, b, rh, il, im, ri, rj, rk, rl, in, rm, io, fg, ip, aD, iq int32
	var rn, ro, aE, fh, rp, aF, ir, rq, rr, Y, is, it, fi, iu, fj, iv int32
	var rs, bI, aG, rt, fk, aH, ru, iw, fl, ix, fm, iy, rv, Z, o, p int32
	var iz, fn, iA, rw, iB, rx, ry, rz, rA, rB, iC, bJ, iD, iE, iF, fo int32
	var rC, aI, iG, rD, rE, cC, iH, iI, do, dp, iJ, dq, iK, iL, iM, iN int32
	var iO, dr, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, ds, i1 int32
	var i2, i3, i4, i5, rF, e, i6, c, fp, fq, rG, fr, cD, i7, dt, fs int32
	var rH, rI, rJ, i8, i9, rK, rL, u, ja, jb, du, jc, rM, rN, jd, je int32
	var jf, dv, cE, rO, jg, bK, rP, dw, ft, dx, dy, jh, v, cF, dz, ji int32
	var aa, ab, aJ, rQ, rR, jj, rS, fu, jk, fv, jl, fw, jm, fx, jn, jo int32
	var rT, rU, rV, fy, jp, jq, rW, rX, rY, rZ, jr, js, jt, ju, aK, r0 int32
	var r1, ac, r2, r3, fz, fA, jv, jw, jx, jy, cG, jz, fB, jA, dA, jB int32
	var jC, jD, jE, r4, r5, dB, jF, jG, jH, aL, fC, cH, fD, jI, jJ, jK int32
	var jL, r6, r7, i, jM, r8, r9, jN, jO, jP, dC, sa, jQ, aM, w, fE int32
	var dD, g, dE, q, dF, aN, U, sb, sc, jR, sd, fF, jS, fG, jT, fH int32
	var jU, fI, jV, jW, se, sf, sg, bL, jX, jY, jZ, fJ, sh, si, dG, j0 int32
	var j1, K, dH, j2, sj, sk, j3, j4, j5, ad, dI, aO, sl, j6, fK, dJ int32
	var r, j7, bM, aP, bN, sm, sn, j8, so, fL, j9, fM, ka, kb, fN, fO int32
	var kc, kd, sp, sq, sr, fP, ke, kf, fQ, kg, l, kh, ss, st, ki, kj int32
	var dK, kk, su, kl, fR, km, kn, cI, sv, sw, sx, sy, fS, ko, kp, sz int32
	var sA, sB, dL, kq, fT, kr, ks, kt, fU, cJ, cK, ku, kv, A, kw, kx int32
	var sC, fV, aQ, cL, ky, sD, sE, kz, kA, kB, kC, kD, aR, bO, sF, dM int32
	var kE, kF, kG, sG, kH, kI, sH, sI, sJ, dN, kJ, kK, kL, kM, aS, aT int32
	var aU, aV, aW, aX, aY, H, cM, kN, kO, fW, kP, kQ, kR, aZ, kS, kT int32
	var kU, sK, sL, cN, cO, kV, kW, fX, fY, kX, kY, a0, ae, dO, dP, dQ int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, sM, sN, dR, k7, k8, k9, a1, fZ int32
	var cP, la, lb, lc, ld, le, sO, sP, bP, f0, lf, lg, lh, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, li, lj, sY, bQ, cQ, lk, ll, f1, f2, lm, ln int32
	var lo, f3, lp, lq, lr, ls, lt, lu, lv, n, lw, lx, sZ, s0, ly, lz int32
	var dS, lA, s1, lB, f4, lC, lD, cR, s2, s3, s4, s5, f5, lE, lF, s6 int32
	var s7, s8, dT, lG, f6, lH, lI, lJ, f7, cS, cT, lK, lL, B, lM, lN int32
	var s9, f8, a2, cU, lO, ta, tb, lP, lQ, lR, lS, lT, L, N, lU, lV int32
	var lW, lX, lY, V, f9, lZ, l3, tc, ga, td, gb, l4, l5, dU, gc, l6 int32
	var d, gd, te, ge, cV, l7, dV, gf, tf, tg, th, l8, l9, ti, tj, x int32
	var ma, mb, dW, mc, tk, tl, md, me, mf, dX, tm, mg, tn, dY, gg, dZ int32
	var d0, mh, C, cW, d1, mi, af, ag, a3, to, tp, mj, tq, gh, mk, gi int32
	var ml, mm, gj, gk, mn, mo, tr, ts, tt, mp, mq, mr, tu, tv, tw, tx int32
	var ms, mt, mu, mv, a4, ty, tz, ah, tA, tB, gl, gm, mw, mx, my, mz int32
	var cX, mA, gn, mB, d2, mC, mD, mE, mF, tC, tD, d3, mG, mH, mI, a5 int32
	var gp, cY, W, mJ, mK, mL, mM, tE, tF, h, mN, tG, tH, mO, mP, mQ int32
	var d4, tI, mR, gq, s, d5, mS, f, d6, y, d7, d8, a6, X, O, tJ int32
	var tK, mT, tL, gr, mU, gs, mV, mW, gt, gu, mX, mY, tM, tN, tO, mZ int32
	var m0, m1, gv, tP, tQ, d9, m2, m3, ea, eb, m4, tR, tS, m5, m6, m7 int32
	var ec, ai, tT, m8, t, gw, ed, gx, bR, bS, bT, a7, tU, tV, m9, tW int32
	var gy, na, gz, nb, gA, nc, gB, nd, ne, tX, tY, tZ, ee, nf, ng, nh int32
	var k, ni, nj, t0, t1, nk, nl, ef, nm, t2, gC, eg, nn, t3, no, gD int32
	var np, nq, cZ, t4, t5, t6, t7, gE, nr, ns, t8, t9, ua, eh, nt, ei int32
	var nu, gF, nv, nw, gG, nx, ny, c0, c1, c2, nz, nA, z, nB, nC, ub int32
	var uc, ej, bU, nD, ud, bV, ue, c3, nE, uf, ug, nF, nG, nH, nI, nJ int32
	var nK, bW, a8, bX, uh, c4, gH, gI, gJ, nL, nM, ui, uj, uk, ul, um int32
	var ek, gK, nN, nO, nP, nQ, aj, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var c5, D, nR, nS, nT, un, uo, c6, c7, nU, nV, gL, gM, nW, nX, el int32
	var a9, ak, em, I, nY, nZ, n0, n1, b7, n2, n3, gN, n4, n5, n6, al int32
	var n7, n8, n9, oa, up, uq, c8, c9, ob, oc, gO, gP, od, oe, ba, am int32
	var en, eo, ep, of, og, oh, oi, oj, ok, ol, om, ur, us, eq, on, oo int32
	var op, bb, gQ, da, er, oq, or, os, ot, ou, ut, uu, b8, gR, ov, ow int32
	var ox, uv, uw, ux, uy, uz, uA, uB, uC, oy, oz, uD, b9, ca, db, oA int32
	var oB, gS, gT, gU, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN int32
	var oO, j, oP, oQ, uE, uF, oR, oS, es, oT, uG, oU, gV, oV, oW, dc int32
	var uH, uI, uJ, uK, gW, oX, oY, uL, uM, uN, et, oZ, gX, o0, gY, o1 int32
	var o2, dd, de, o3, o4, E, o5, o6, uO, gZ, cb, df, o7, uP, uQ, o8 int32
	var o9, pa, pb, pc, F, J, pd, pe, pf, pg, ph, uR, uS, dg, dh, pi int32
	var pj, g0, g1, pk, pl, eu, an, ev, bc, g2, pm, pn, po, pp, g3, g4 int32
	var P, pq, pr, ps, uT, g5, uU, g6, pt, pu, ew, g7, pv, pw, px, py int32
	var pz, pA, pB, pC, pD, pE, uV, pF, pG, uW, uX, uY, pH, pI, pJ, pK int32
	var di, dj, pL, g8, g9, ha, hb, cc, ex, ey, ez, eA, eB, pM, pN, pO int32
	var pP, dk, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3 int32
	var bd, p4, p5, p6, p7, p8, p9, qa, qb, uZ, qc, qd, u0, u1, u2, eC int32
	var qe, qf, qg, qh, eD, eE, eF, eG, hc, hd, he, dl, hf, hg, qi, qj int32
	var hh, hi, dm, hj, hk, hl, qk, ql, qm, hm, hn, ho, hp, hq, hr, hs int32
	var ht, cd, qn, dn, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy int32
	var qz, hL, G, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, qA, qB, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, qC int32
	var qD, bs, eW, bt, eX, eY, eZ, e0, bu, e1, e2, e3, e4, bv, bw, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, e5, hM, hN, hO int32
	var hP, hQ, Q, R, S, T, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, qR, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, qS, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, qT, qU, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6 int32
	var q7, q8, q9, ra, rb, bG, bH int32
	var u3, u4, u5 float64
	var u6, u7, rc, rd, u8, u9, re, rf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = sy, sB, sJ, s5, s8, t7, ua, um, uK, uN, uY, u2
	rg = m.G0
	b = rg - 208
	m.G0 = b
	rh = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[55])))
	if l0 == il {
		goto cv
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ri = m.G27
	if im != ri {
		goto cw
	}
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if rj&-6 != 8 {
		goto aC
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = base.B2i32(rk == 1)
aD:
	if fg == 0 {
		goto aC
	}
cv:
	ip = 0
	aD = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if aD != 0 {
		goto cx
	}
	iq = 0
	Q = iq
	R = iq
	S = 485
	T = ip
a:
	hR = Q
	hS = R
	hT = S
	hU = T
	hV = 0
aE:
	hW = hR
	hX = hS
	hY = hT
	hZ = hU
	h0 = hV
	h1 = 0
aF:
	qR = 0
	h2 = hW
	h3 = hX
	h4 = hY
	h5 = hZ
	h6 = h0
	h7 = qR
	h8 = h1
	h9 = qR
aG:
	ia = b
	ib = h2
	ic = h3
	id = h4
	ie = h5
	ig = h6
	ih = h7
	ii = h8
	ij = h9
	ik = 0
aH:
	qS = m.G1
	Fn9637(m, qS+8449, id, qS+2456)
	a = m.M
	cs = ia
	ct = 0
	cu = ib
	cv = ic
	cw = ie
	cx = ig
	cy = ih
	cz = ii
	cA = ij
	cB = ik
j:
	if cv == 0 {
		bx = cs
		by = ct
		bz = cu
		bA = cw
		bB = cx
		bC = cy
		bD = cz
		bE = cA
		bF = cB
		goto A
	}
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cv
	fa = cw
	fb = cx
	fc = cy
	fd = cz
	fe = cA
	ff = cB
cy:
	qT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qT {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qU
	if qU != 0 {
		bx = e6
		by = e7
		bz = e8
		bA = fa
		bB = fb
		bC = fc
		bD = fd
		bE = fe
		bF = ff
		goto A
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	bx = e6
	by = e7
	bz = e8
	bA = fa
	bB = fb
	bC = fc
	bD = fd
	bE = fe
	bF = ff
A:
	if bz == 0 {
		goto B
	}
	qV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qV {
		goto B
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qW
	if qW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	if bA == 0 {
		goto C
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qX {
		goto C
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qY
	if qY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
C:
	if bB == 0 {
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qZ {
		goto D
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = q0
	if q0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
D:
	if bD == 0 {
		goto E
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < q1 {
		goto E
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = q2
	if q2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < q3 {
		goto F
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = q4
	if q4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bE == 0 {
		goto G
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q5 {
		goto G
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q6
	if q6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
G:
	if bF == 0 {
		bG = bx
		bH = by
		goto b
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < q7 {
		bG = bx
		bH = by
		goto b
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = q8
	if q8 != 0 {
		bG = bx
		bH = by
		goto b
	}
	q9 = bx
	ra = by
	rb = bF
cz:
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
	bG = q9
	bH = ra
b:
	m.G0 = bG + 208
	return bH
H:
	Q = hO
	R = hP
	S = hQ
	T = 0
	goto a
I:
	hO = 0
	hP = hM
	hQ = hN
	goto H
aI:
	e5 = 0
	e6 = b
	e7 = qP
	e8 = aE
	e9 = aD
	fa = Y
	fb = qQ
	fc = e5
	fd = e5
	fe = e5
	ff = e5
	goto cy
aC:
	bI = b + 196
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fk = rt
cA:
	aH = *(*int32)(unsafe.Add(a, uint32(fk)))
	if aH == 0 {
		goto cB
	}
	ru = m.G5
	if aH != ru {
		goto cC
	}
cB:
	iw = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if iw != 0 {
		fk = iw
		goto cA
	}
	fl = 0
	Z = fl
	o = fl
	p = fl
cD:
	iz = m.Env.PyObject_Size(m, l1)
	a = m.M
	if iz != -1 {
		goto cE
	}
	fn = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if iA == fn {
		iB = fn
		goto cF
	}
	rw = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	iB = rw
cF:
	rx = m.G4
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.G16
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	rB = Fn9672(m, iB, rA, ry)
	a = m.M
	if rB != 0 {
		goto cG
	}
	do = 492
	dp = fn
J:
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = Z
	if dq == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
K:
	if o == 0 {
		goto L
	}
	iM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if p != 0 {
		goto cH
	}
M:
	G = 0
	ao = G
	ap = G
	aq = G
	ar = G
	as = do
	at = dp
	au = G
	av = G
	aw = 0
	ax = G
	ay = G
	az = G
	aA = G
	aB = G
	aC = G
c:
	if at == 0 {
		ce = ao
		cf = ap
		cg = aq
		ch = ar
		ci = as
		cj = au
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		goto k
	}
	eH = ao
	eI = ap
	eJ = aq
	eK = ar
	eL = as
	eM = at
	eN = au
	eO = av
	eP = aw
	eQ = ax
	eR = ay
	eS = az
	eT = aA
	eU = aB
	eV = aC
cI:
	qA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < qA {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = qB
	if qB != 0 {
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eN
		ck = eO
		cl = eP
		cm = eQ
		cn = eR
		co = eS
		cp = eT
		cq = eU
		cr = eV
		goto k
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	ce = eH
	cf = eI
	cg = eJ
	ch = eK
	ci = eL
	cj = eN
	ck = eO
	cl = eP
	cm = eQ
	cn = eR
	co = eS
	cp = eT
	cq = eU
	cr = eV
k:
	if cf == 0 {
		bs = ce
		eW = b
		bt = cg
		eX = ch
		eY = ci
		eZ = cj
		e0 = ck
		bu = cl
		e1 = cm
		e2 = cn
		e3 = co
		e4 = cp
		bv = cq
		bw = cr
		goto N
	}
	be = ce
	bf = cf
	bg = cg
	bh = ch
	bi = ci
	bj = cj
	bk = ck
	bl = cl
	bm = cm
	bn = cn
	bo = co
	bp = cp
	bq = cq
	br = cr
l:
	qC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qC {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qD
	if qD != 0 {
		bs = be
		eW = b
		bt = bg
		eX = bh
		eY = bi
		eZ = bj
		e0 = bk
		bu = bl
		e1 = bm
		e2 = bn
		e3 = bo
		e4 = bp
		bv = bq
		bw = br
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bs = be
	eW = b
	bt = bg
	eX = bh
	eY = bi
	eZ = bj
	e0 = bk
	bu = bl
	e1 = bm
	e2 = bn
	e3 = bo
	e4 = bp
	bv = bq
	bw = br
N:
	if bv == 0 {
		goto O
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < qE {
		goto O
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = qF
	if qF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
O:
	if bs == 0 {
		goto P
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto P
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	if bt == 0 {
		goto Q
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qI {
		goto Q
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qJ
	if qJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	if bw == 0 {
		goto R
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < qK {
		goto R
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = qL
	if qL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
R:
	qM = 0
	if bu == qM {
		goto S
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < qN {
		goto S
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = qO
	if qO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
S:
	ia = eW
	ib = qM
	ic = eX
	id = eY
	ie = e4
	ig = eZ
	ih = e0
	ii = e1
	ij = e2
	ik = e3
	goto aH
cw:
	rl = m.G25
	if im == rl {
		u3 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		fg = base.F64_eq(u3, float64(1))
		goto aD
	}
	in = 0
	rm = m.Env.PyObject_RichCompare(m, l0, il, int32(2))
	a = m.M
	io = Fn9741(m, rm)
	a = m.M
	if in <= io {
		fg = io
		goto aD
	}
	hM = in
	hN = 484
	goto I
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[56])))
	aE = Fn9636(m, ro, b+196, -2147483648)
	a = m.M
	if aE == 0 {
		Q = 0
		R = aD
		S = 486
		T = ip
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	rp = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[57])))
	if aF == fh {
		goto cJ
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ir {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir + 1
cK:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[58])))
	Y = m.Env.PyObject_Vectorcall(m, rr, b+192|4, int32(-2147483647), aF)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < is {
		goto aJ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = it
	if it != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	if Y != 0 {
		goto cL
	}
cJ:
	Q = aE
	R = aD
	S = 487
	T = fh
	goto a
cL:
	if Y != aE {
		goto cM
	}
	fi = 0
	iu = m.Env.PyList_New(m, fi)
	a = m.M
	if iu != 0 {
		qP = iu
		qQ = fi
		goto aI
	}
	hR = aE
	hS = aD
	hT = 488
	hU = Y
	hV = fi
	goto aE
cM:
	fj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if fj == 0 {
		hR = aE
		hS = aD
		hT = 488
		hU = Y
		hV = 0
		goto aE
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iv {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = iv + 1
cN:
	rs = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(rs))) = Y
	qP = fj
	qQ = 0
	goto aI
cC:
	ix = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ix {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ix + 1
cO:
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < iy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = iy + 1
cP:
	rv = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	Z = aH
	o = fm
	p = rv
	goto cD
e:
	rF = m.G5
	e = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if l2 != rF {
		goto cQ
	}
	if e != 0 {
		goto cR
	}
	hM = 0
	hN = 501
	goto I
cH:
	i4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i4 {
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i5
	if i5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto M
cG:
	ds = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = i1
	if ds == i1 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < i2 {
		goto T
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = i3
	if i3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
T:
	Fn9633(m, aG, o, Z, p)
	a = m.M
	goto e
cS:
	if o == 0 {
		goto U
	}
	iV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iV {
		goto U
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iW
	if iW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if Z == 0 {
		goto V
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iX {
		goto V
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iY
	if iY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	if p == 0 {
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iZ {
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i0
	if i0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
cT:
	iO = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	dr = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = Z
	if dr == 0 {
		goto W
	}
	iP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iP {
		goto W
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = iQ
	if iQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iR {
		goto X
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iS
	if iS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if p == 0 {
		bG = b
		bH = cC
		goto b
	}
	iT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iT {
		bG = b
		bH = cC
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iU
	if iU == 0 {
		q9 = b
		ra = cC
		rb = p
		goto cz
	}
	bG = b
	bH = cC
	goto b
cE:
	iC = 496
	bJ = m.Env.PyLong_FromSsize_t(m, iz)
	a = m.M
	if bJ == 0 {
		do = iC
		dp = 0
		goto J
	}
	iD = Fn9773(m, l0, bJ)
	a = m.M
	if iD < 0 {
		do = iC
		dp = bJ
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iE {
		goto aK
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iF
	if iF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aK:
	if iD == 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	rC = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[59])))
	if aI == fo {
		goto cU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iG {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iG + 1
cV:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[60])))
	cC = m.Env.PyObject_Vectorcall(m, rE, b+196, int32(-2147483647), aI)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iH {
		goto aL
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iI
	if iI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	if cC != 0 {
		goto cT
	}
cU:
	do = 497
	dp = fo
	goto J
aM:
	hL = 0
	eH = qp
	eI = qq
	eJ = hL
	eK = e
	eL = qr
	eM = qs
	eN = qt
	eO = qu
	eP = hL
	eQ = qv
	eR = qw
	eS = qx
	eT = qy
	eU = qz
	eV = hL
	goto cI
Y:
	qo = 0
	qp = qo
	qq = hC
	qr = hD
	qs = hE
	qt = hF
	qu = hG
	qv = hH
	qw = hI
	qx = hJ
	qy = hK
	qz = qo
	goto aM
Z:
	hC = 0
	hD = hu
	hE = hv
	hF = hw
	hG = hx
	hH = hy
	hI = hz
	hJ = hA
	hK = hB
	goto Y
aN:
	dn = 0
	hu = fq
	hv = c
	hw = dn
	hx = dn
	hy = dn
	hz = dn
	hA = dn
	hB = qn
	goto Z
aa:
	cd = 0
	ao = hm
	ap = hn
	aq = ho
	ar = e
	as = hp
	at = hq
	au = cd
	av = cd
	aw = hr
	ax = cd
	ay = cd
	az = cd
	aA = cd
	aB = hs
	aC = ht
	goto c
aO:
	hl = 0
	qk = 504
	if dm == hl {
		goto ab
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ql {
		goto ab
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = qm
	if qm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
ac:
	qi = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < qi {
		goto aP
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = qj
	if qj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aP:
	hh = hd
	hi = he
	dm = hc
	hj = hf
	hk = hg
	goto aO
ad:
	if ab == 0 {
		hh = eD
		hi = eE
		dm = aa
		hj = eF
		hk = eG
		goto aO
	}
	hc = aa
	hd = eD
	he = eE
	dl = ab
	hf = eF
	hg = eG
	goto ac
aQ:
	eD = 0
	eE = qf
	eF = qg
	eG = qh
	goto ad
m:
	qe = 0
	eD = n
	eE = qe
	eF = qe
	eG = eC
	goto ad
aR:
	qa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qa {
		goto aS
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = qb
	if qb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	uZ = Fn9767(m)
	a = m.M
	if uZ != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p9
	qc = m.G1
	if a2 != 0 {
		goto cX
	}
	qd = 29282
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qc + qd
	u0 = m.G34
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, qc+56102, b+32)
	a = m.M
cW:
	qf = 0
	qg = a2
	qh = 0
	goto aQ
aT:
	h2 = p4
	h3 = e
	h4 = p5
	h5 = p6
	h6 = p7
	h7 = p8
	h8 = l0
	h9 = 0
	goto aG
aU:
	bd = 0
	be = p0
	bf = d
	bg = p1
	bh = e
	bi = 521
	bj = bd
	bk = bd
	bl = p2
	bm = bd
	bn = bd
	bo = bd
	bp = bd
	bq = bd
	br = p3
	goto l
aV:
	p0 = 0
	p1 = pX
	p2 = pY
	p3 = pZ
	goto aU
aW:
	pW = 0
	pX = pW
	pY = pV
	pZ = pW
	goto aV
aX:
	pS = 0
	if dk == pS {
		goto ae
	}
	pT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pT {
		goto ae
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = pU
	if pU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ae:
	hm = C
	hn = d
	ho = pO
	hp = 521
	hq = pP
	hr = pS
	hs = pQ
	ht = pR
	goto aa
n:
	pM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < pM {
		goto aY
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = pN
	if pN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aY:
	pO = ex
	pP = ez
	dk = ey
	pQ = eA
	pR = eB
	goto aX
aZ:
	if af == 0 {
		pO = g8
		pP = g9
		dk = ag
		pQ = ha
		pR = hb
		goto aX
	}
	cc = af
	ex = g8
	ey = ag
	ez = g9
	eA = ha
	eB = hb
	goto n
f:
	pL = 0
	g8 = di
	g9 = pL
	ha = pL
	hb = dj
	goto aZ
a0:
	g8 = pI
	g9 = cb
	ha = pJ
	hb = pK
	goto aZ
a1:
	pD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pD {
		goto a2
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pE
	if pE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	uV = Fn9767(m)
	a = m.M
	if uV != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pC
	pF = m.G1
	if cb != 0 {
		goto c0
	}
	pG = 29282
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pF + pG
	uW = m.G34
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, pF+56102, b+128)
	a = m.M
cZ:
	pH = 0
	pI = pH
	pJ = pH
	pK = 0
	goto a0
a3:
	hu = pv
	hv = pw
	hw = px
	hx = py
	hy = pz
	hz = pA
	hA = 0
	hB = pB
	goto Z
cQ:
	if e != 0 {
		goto c2
	}
	hM = 0
	hN = 520
	goto I
cR:
	i6 = 0
	c = m.Env.PyList_New(m, i6)
	a = m.M
	if c == 0 {
		hO = i6
		hP = e
		hQ = 504
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fp
	fq = 504
	rG = m.G41
	fr = b + 196
	cD = Fn9636(m, rG, fr, -2147483647)
	a = m.M
	if cD == fp {
		qn = fp
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	i7 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[61])))
	fs = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[62])))
	if fs != rH {
		goto c3
	}
	i8 = 24
c4:
	i9 = *(*int32)(unsafe.Add(a, uint32(dt+i8)))
	if i9 == 0 {
		goto a4
	}
	rK = m.T0[i9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dt, fr, -2147483646, 0)
	a = m.M
	u = rK
c5:
	ja = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a5:
	du = 0
	if u == du {
		qn = du
		goto aN
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rM = m.G11
	if jc == rM {
		goto c6
	}
	rN = m.G13
	if jc != rN {
		goto c7
	}
c6:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if jd <= 1073741823 {
		goto c8
	}
	v = u
	cF = 0
	dz = 0
af:
	ji = 0
	aa = ji
	ab = ji
	aJ = dz
c9:
	if cF != 0 {
		goto da
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rR = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if rQ != rR {
		goto db
	}
	if jj <= aJ {
		goto o
	}
	rS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(rS+aJ<<2)))
	jk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if jk < 1073741824 {
		fw = fu
		jm = jk
		goto a6
	}
	fx = fu
a7:
	n = fx
	lw = aJ + 1
dc:
	lx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sZ = m.G13
	if lx == sZ {
		goto dd
	}
	s0 = m.G11
	if lx != s0 {
		goto de
	}
	ly = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ly != 2 {
		cR = ly
		goto a8
	}
	lz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lA {
		lB = lz
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lA + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	lB = s1
df:
	f4 = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(f4)))
	if lC <= 1073741823 {
		lI = dS
		lJ = lC
		f7 = f4
		goto a9
	}
	cS = dS
	cT = f4
ba:
	lK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lK {
		L = cS
		N = cT
		goto p
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lL
	if lL == 0 {
		lR = cS
		lS = n
		lT = cT
		goto bb
	}
	L = cS
	N = cT
p:
	if aa == 0 {
		goto ag
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lU {
		goto ag
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lV
	if lV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	if ab == 0 {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	lY = 0
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if V != 0 {
		goto dg
	}
	f9 = 0
	hc = L
	hd = f9
	he = f9
	dl = N
	hf = lY
	hg = f9
	goto ac
a4:
	rL = m.Env.PyObject_VectorcallDict(m, dt, fr, int32(-2147483646), int32(0))
	a = m.M
	u = rL
	goto c5
c3:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+85)))
	if rI&8 == 0 {
		goto a4
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(fs)+28))
	i8 = rJ
	goto c4
bc:
	if 1073741823 < ft {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	jh = ft + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		v = dw
		cF = dx
		dz = dy
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = dw
	cF = dx
	dz = dy
	goto af
c7:
	dv = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if dv != 0 {
		goto dh
	}
	cE = 0
	hC = u
	hD = fq
	hE = c
	hF = cE
	hG = cE
	hH = cE
	hI = cE
	hJ = cE
	hK = du
	goto Y
c8:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	jf = 0
	dw = u
	ft = je
	dx = jf
	dy = jf
	goto bc
dh:
	rO = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(rO)+112))
	if jg == 0 {
		bK = 0
		qp = dv
		qq = u
		qr = fq
		qs = c
		qt = bK
		qu = bK
		qv = bK
		qw = bK
		qx = bK
		qy = du
		qz = bK
		goto aM
	}
	rP = *(*int32)(unsafe.Add(a, uint32(u)))
	dw = dv
	ft = rP
	dx = jg
	dy = -1
	goto bc
o:
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto bd
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	Fn9619(m, ab)
	a = m.M
	Fn9619(m, aa)
	a = m.M
	rW = m.G26
	if c == rW {
		goto be
	}
	rX = m.G14
	if c == rX {
		goto be
	}
	rY = m.G5
	if c != rY {
		goto di
	}
be:
	rZ = m.G26
	jt = base.B2i32(c == rZ)
dj:
	if jt != 0 {
		goto dk
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ju + 1
dl:
	aK = 0
	Fn9619(m, aK)
	a = m.M
	cs = b
	ct = c
	cu = aK
	cv = e
	cw = c
	cx = aK
	cy = aK
	cz = aK
	cA = aK
	cB = aK
	goto j
da:
	jn = m.T0[cF].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if jn != 0 {
		n = jn
		lw = aJ
		goto dc
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto o
	}
	rT = m.G15
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = Fn9663(m, jo, rU)
	a = m.M
	if rV != 0 {
		goto dm
	}
	fy = 0
	qf = fy
	qg = fy
	qh = fy
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(fw))) = jm + 1
	fx = fw
	goto a7
db:
	if jj <= aJ {
		goto o
	}
	fv = *(*int32)(unsafe.Add(a, uint32(v+16+aJ<<2)))
	jl = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < jl {
		fx = fv
		goto a7
	}
	fw = fv
	jm = jl
	goto a6
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
di:
	jr = 0
	js = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jr <= js {
		jt = js
		goto dj
	}
	Q = jr
	R = e
	S = 505
	T = c
	goto a
dk:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[63])))
	ac = Fn9634(m, r1)
	a = m.M
	if ac == 0 {
		goto bf
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r3 = m.G32
	if r2 == r3 {
		goto dn
	}
	cG = ac
	jz = -2147483647
	fB = 0
	jA = bI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fB
	dA = Fn9636(m, cG, jA, jz)
	a = m.M
	Fn9619(m, fB)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jB {
		goto bg
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jC
	if jC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bg:
	if dA == 0 {
		goto bf
	}
	jD = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bh:
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r4 == 0 {
		goto dp
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(r5)))
	jF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < jF {
		aL = dB
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = jF + 1
	aL = dB
bi:
	fC = 0
	cH = Fn9724(m, aL, fC, fC)
	a = m.M
	if cH != 0 {
		goto dq
	}
	fD = 0
	pv = 508
	pw = aL
	px = fD
	py = fD
	pz = fC
	pA = fD
	pB = c
	goto a3
bf:
	Q = 0
	R = e
	S = 507
	T = c
	goto a
dn:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jv {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jv + 1
dr:
	jw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jw {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jw + 1
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jx {
		goto bj
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jy
	if jy != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bj:
	cG = fz
	jz = 2
	fB = fA
	jA = b + 192
	goto do
dp:
	jG = 0
	jH = Fn9728(m, c, jG)
	a = m.M
	if jH != 0 {
		aL = jH
		goto bi
	}
	Q = jG
	R = e
	S = 508
	T = c
	goto a
dq:
	jI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jI {
		goto bk
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jJ
	if jJ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jK {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jK + 1
dt:
	jL = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[64])))
	i = Fn9634(m, r7)
	a = m.M
	if i == 0 {
		hW = jL
		hX = e
		hY = 510
		hZ = c
		h0 = cH
		h1 = l0
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r8 = m.G11
	if jM == r8 {
		goto du
	}
	r9 = m.G13
	if jM != r9 {
		goto dv
	}
du:
	jN = 0
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jO {
		w = e
		fE = jN
		dD = jN
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jO + 1
	jP = 0
	w = e
	fE = jP
	dD = jP
bl:
	g = l0
	dE = fE
	q = cH
	dF = 0
ai:
	aN = dE
	U = dF
dw:
	if dD != 0 {
		goto dx
	}
	sb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sc = m.G11
	jR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if sb != sc {
		goto dy
	}
	if jR <= aN {
		goto q
	}
	sd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(sd+aN<<2)))
	jS = *(*int32)(unsafe.Add(a, uint32(fF)))
	if jS < 1073741824 {
		fH = fF
		jU = jS
		goto bm
	}
	fI = fF
bn:
	H = fI
	cM = aN + 1
dz:
	if U == 0 {
		goto aj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kN {
		goto aj
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kO
	if kO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	fW = 0
	kP = Fn9735(m, H, q)
	a = m.M
	if fW <= kP {
		goto dA
	}
	f1 = 512
	f2 = fW
bo:
	lm = f1
	ln = q
	lo = f2
dB:
	f3 = 0
	lp = f3
	lq = f3
	lr = lm
	ls = ln
	lt = lo
	lu = f3
dC:
	lv = 0
	ce = lp
	cf = w
	cg = lq
	ch = e
	ci = lr
	cj = ls
	ck = i
	cl = lv
	cm = g
	cn = H
	co = lt
	cp = c
	cq = lu
	cr = lv
	goto k
dv:
	dC = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dC == 0 {
		p4 = jL
		p5 = 511
		p6 = c
		p7 = cH
		p8 = i
		goto aT
	}
	sa = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sa)+112))
	if jQ != 0 {
		w = dC
		fE = -1
		dD = jQ
		goto bl
	}
	aM = 0
	be = aM
	bf = dC
	bg = aM
	bh = e
	bi = 511
	bj = cH
	bk = i
	bl = aM
	bm = l0
	bn = aM
	bo = aM
	bp = c
	bq = aM
	br = aM
	goto l
dD:
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kQ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kQ + 1
dE:
	kR = 513
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ != 0 {
		goto dF
	}
	kS = 0
	lp = kS
	lq = i
	lr = kR
	ls = q
	lt = fW
	lu = kS
	goto dC
q:
	jX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jX {
		goto bp
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jY
	if jY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	jZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jZ {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jZ + 1
dG:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[65])))
	dG = m.Env.PyObject_VectorcallMethod(m, si, b+192, int32(-2147483647), fJ)
	a = m.M
	Fn9619(m, c)
	a = m.M
	if dG != 0 {
		goto dH
	}
	h2 = fJ
	h3 = e
	h4 = 516
	h5 = c
	h6 = q
	h7 = i
	h8 = g
	h9 = U
	goto aG
dx:
	jV = m.T0[dD].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if jV != 0 {
		H = jV
		cM = aN
		goto dz
	}
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto q
	}
	se = m.G15
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = Fn9663(m, jW, sf)
	a = m.M
	if sg != 0 {
		goto dI
	}
	bL = 0
	be = bL
	bf = w
	bg = bL
	bh = e
	bi = 511
	bj = q
	bk = i
	bl = bL
	bm = g
	bn = U
	bo = bL
	bp = c
	bq = bL
	br = bL
	goto l
bm:
	*(*int32)(unsafe.Add(a, uint32(fH))) = jU + 1
	fI = fH
	goto bn
dy:
	if jR <= aN {
		goto q
	}
	fG = *(*int32)(unsafe.Add(a, uint32(w+16+aN<<2)))
	jT = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < jT {
		fI = fG
		goto bn
	}
	fH = fG
	jU = jT
	goto bm
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
dH:
	j0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < j0 {
		goto bq
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = j1
	if j1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bq:
	K = 0
	dH = m.Env.PyList_New(m, K)
	a = m.M
	if dH == K {
		aS = K
		aT = K
		aU = K
		aV = K
		aW = K
		aX = K
		aY = K
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sj = m.G11
	if j2 == sj {
		goto dJ
	}
	sk = m.G13
	if j2 != sk {
		goto dK
	}
dJ:
	j3 = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		fK = j3
		dJ = j3
		r = c
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
	j5 = 0
	fK = j5
	dJ = j5
	r = c
br:
	j7 = 0
	bM = j7
	aP = fK
	bN = j7
dL:
	if dJ != 0 {
		goto dM
	}
	sm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sn = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if sm != sn {
		goto dN
	}
	if j8 <= aP {
		goto r
	}
	so = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(so+aP<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if j9 < 1073741824 {
		kb = j9
		fN = fL
		goto bs
	}
	fO = fL
bt:
	kg = aP + 1
	l = fO
dO:
	kh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ss = m.G13
	if kh == ss {
		goto dP
	}
	st = m.G11
	if kh != st {
		goto dQ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ki != 2 {
		cI = ki
		goto bu
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kk {
		kl = kj
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kk + 1
	su = *(*int32)(unsafe.Add(a, uint32(l)+12))
	kl = su
dR:
	fR = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	km = *(*int32)(unsafe.Add(a, uint32(fR)))
	if km <= 1073741823 {
		ks = dK
		kt = km
		fU = fR
		goto bv
	}
	cJ = dK
	cK = fR
bw:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ku {
		aR = cJ
		bO = cK
		goto s
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kv
	if kv == 0 {
		kB = cJ
		kC = l
		kD = cK
		goto bx
	}
	aR = cJ
	bO = cK
s:
	Fn9619(m, bM)
	a = m.M
	Fn9619(m, bN)
	a = m.M
	sF = Fn9774(m, dH, aR)
	a = m.M
	if sF == 0 {
		bM = aR
		aP = kg
		bN = bO
		goto dL
	}
	dM = 0
	aS = dM
	aT = r
	aU = bO
	aV = dM
	aW = aR
	aX = dM
	aY = dM
d:
	Fn9619(m, aW)
	a = m.M
	Fn9619(m, aU)
	a = m.M
	ao = aS
	ap = dH
	aq = aT
	ar = e
	as = 517
	at = aV
	au = q
	av = i
	aw = K
	ax = g
	ay = U
	az = 0
	aA = c
	aB = aX
	aC = aY
	goto c
dK:
	ad = 0
	dI = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if dI == ad {
		aS = ad
		aT = ad
		aU = ad
		aV = ad
		aW = ad
		aX = ad
		aY = ad
		goto d
	}
	aO = 0
	sl = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(sl)+112))
	if j6 == aO {
		aS = aO
		aT = dI
		aU = aO
		aV = aO
		aW = aO
		aX = aO
		aY = aO
		goto d
	}
	fK = -1
	dJ = j6
	r = dI
	goto br
by:
	aS = kK
	aT = r
	aU = bN
	aV = 0
	aW = bM
	aX = kL
	aY = kM
	goto d
t:
	kJ = 0
	aS = kJ
	aT = r
	aU = bN
	aV = l
	aW = bM
	aX = kJ
	aY = dN
	goto d
bz:
	kF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kF {
		goto bA
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kG
	if kG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bA:
	sG = Fn9767(m)
	a = m.M
	if sG != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kE
	kH = m.G1
	if aQ != 0 {
		goto dT
	}
	kI = 29282
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH + kI
	sH = m.G34
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.Env.PyErr_Format(m, sI, kH+56102, b+80)
	a = m.M
dS:
	kK = 0
	kL = aQ
	kM = 0
	goto by
r:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto bB
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kf
	if kf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	Fn9619(m, bM)
	a = m.M
	Fn9619(m, bN)
	a = m.M
	fQ = 0
	Fn9619(m, fQ)
	a = m.M
	cs = b
	ct = dH
	cu = fQ
	cv = e
	cw = c
	cx = q
	cy = i
	cz = g
	cA = U
	cB = fQ
	goto j
dM:
	kc = m.T0[dJ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if kc != 0 {
		kg = aP
		l = kc
		goto dO
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto r
	}
	sp = m.G15
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = Fn9663(m, kd, sq)
	a = m.M
	if sr != 0 {
		goto dV
	}
	fP = 0
	kK = fP
	kL = fP
	kM = fP
	goto by
bs:
	*(*int32)(unsafe.Add(a, uint32(fN))) = kb + 1
	fO = fN
	goto bt
dN:
	if j8 <= aP {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(r+16+aP<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < ka {
		fO = fM
		goto bt
	}
	kb = ka
	fN = fM
	goto bs
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bx:
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
	aR = kB
	bO = kD
	goto s
dQ:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dW
	}
	dN = 0
	goto t
bv:
	*(*int32)(unsafe.Add(a, uint32(fU))) = kt + 1
	cJ = ks
	cK = fU
	goto bw
dX:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = kq + 1
dY:
	fT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741824 <= kr {
		cJ = dL
		cK = fT
		goto bw
	}
	ks = dL
	kt = kr
	fU = fT
	goto bv
bu:
	if cI < 3 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sv = m.G1
	sw = m.G34
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_Format(m, sx, sv+107363, b+48)
	a = m.M
	dN = 0
	goto t
dP:
	kn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kn == 2 {
		goto dX
	}
	cI = kn
	goto bu
dZ:
	fS = 0
	if cI < fS {
		dN = fS
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	ko = m.G1
	if cI == 1 {
		goto d0
	}
	kp = 29282
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ko + kp
	sz = m.G34
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_Format(m, sA, ko+56102, b+64)
	a = m.M
	dN = fS
	goto t
d0:
	kp = 107899
	goto d1
dW:
	kw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kw {
		goto bC
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kx
	if kx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bC:
	sC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(sC)+112))
	aQ = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aQ == 0 {
		kE = 0
		goto bz
	}
	cL = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cL == 0 {
		kE = 1
		goto bz
	}
	ky = 0
	sD = m.T0[fV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	sE = Fn9766(m, sD, 2)
	a = m.M
	if !(ky <= sE) {
		aS = cL
		aT = r
		aU = bN
		aV = ky
		aW = bM
		aX = aQ
		aY = A
		goto d
	}
	kz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kz {
		aR = aQ
		bO = cL
		goto s
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kA
	if kA != 0 {
		aR = aQ
		bO = cL
		goto s
	}
	kB = aQ
	kC = A
	kD = cL
	goto bx
dT:
	kI = 107899
	goto dU
dA:
	if kP == 0 {
		aN = cM
		U = H
		goto dw
	}
	goto dD
dF:
	kT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kT {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kT + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = H
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kU {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kU + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = g
	sK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sL = m.G32
	if sK == sL {
		goto d4
	}
	a0 = i
	ae = 0
	dO = bI
	dP = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	dQ = Fn9636(m, a0, dO, dP)
	a = m.M
	if ae == 0 {
		goto al
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kZ {
		goto al
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = k0
	if k0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	k1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < k1 {
		goto bD
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k2
	if k2 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bD:
	k3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < k3 {
		goto bE
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = k4
	if k4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bE:
	if dQ != 0 {
		goto d5
	}
	f1 = kR
	f2 = 0
	goto bo
d4:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kV {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = kV + 1
d6:
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
d7:
	fX = 3
	fY = b + 192
	kX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kX {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kY
	if kY != 0 {
		a0 = cN
		ae = cO
		dO = fY
		dP = fX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a0 = cN
	ae = cO
	dO = fY
	dP = fX
	goto ak
d5:
	k5 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k5 {
		goto bF
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k6
	if k6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bF:
	sM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if sM == 0 {
		goto d8
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(sN)))
	k7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k7 {
		a1 = dR
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = k7 + 1
	a1 = dR
bG:
	fZ = 0
	cP = Fn9724(m, a1, fZ, fZ)
	a = m.M
	if cP != 0 {
		goto d9
	}
	hC = w
	hD = 514
	hE = a1
	hF = q
	hG = i
	hH = g
	hI = H
	hJ = fZ
	hK = c
	goto Y
d8:
	k8 = 0
	k9 = Fn9728(m, c, k8)
	a = m.M
	if k9 != 0 {
		a1 = k9
		goto bG
	}
	f1 = 514
	f2 = k8
	goto bo
d9:
	la = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < la {
		goto bH
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lb
	if lb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bH:
	lc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lc {
		goto bI
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ld
	if ld != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bI:
	le = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sO = m.G27
	sP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[55])))
	if le != sO {
		goto ea
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f0&1 == 0 {
		goto eb
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lf {
		cQ = bP
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = lf + 1
	cQ = bP
bJ:
	lk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lk {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ll
	if ll != 0 {
		g = cQ
		dE = cM
		q = cP
		dF = H
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = cQ
	dE = cM
	q = cP
	dF = H
	goto ai
g:
	if bQ != 0 {
		cQ = bQ
		goto bJ
	}
	lm = 515
	ln = cP
	lo = 0
	goto dB
ec:
	li = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if lg != 0 {
		goto ed
	}
	lj = li
ee:
	sY = m.Env.PyLong_FromLong(m, lj+1)
	a = m.M
	bQ = sY
	goto g
ea:
	sV = m.G25
	if le != sV {
		goto ef
	}
	u4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	sW = m.Env.PyFloat_FromDouble(m, base.F64_add(u4, float64(1)))
	a = m.M
	bQ = sW
	goto g
eb:
	lg = f0 & 2
	lh = int32(uint32(f0) >> 3)
	if lh == 1 {
		goto ec
	}
	if lh != 2 {
		goto eg
	}
	u6 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	u7 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	rc = u6<<30 | u7
	if lg != 0 {
		goto eh
	}
	rd = rc
ei:
	sQ = m.Env.PyLong_FromLongLong(m, rd+1)
	a = m.M
	bQ = sQ
	goto g
eg:
	sR = m.G27
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+48))
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	bQ = sU
	goto g
eh:
	rd = 0 - rc
	goto ei
ef:
	sX = m.Env.PyNumber_InPlaceAdd(m, g, bP)
	a = m.M
	bQ = sX
	goto g
ed:
	lj = 0 - li
	goto ee
bb:
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
	L = lR
	N = lT
	goto p
de:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B != 0 {
		goto ej
	}
	eC = 0
	goto m
a9:
	*(*int32)(unsafe.Add(a, uint32(f7))) = lJ + 1
	cS = lI
	cT = f7
	goto ba
ek:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lG {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = lG + 1
el:
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741824 <= lH {
		cS = dT
		cT = f6
		goto ba
	}
	lI = dT
	lJ = lH
	f7 = f6
	goto a9
a8:
	if cR < 3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	s2 = m.G1
	s3 = m.G34
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_Format(m, s4, s2+107363, b)
	a = m.M
	eC = 0
	goto m
dd:
	lD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lD == 2 {
		goto ek
	}
	cR = lD
	goto a8
em:
	f5 = 0
	if cR < f5 {
		eC = f5
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	lE = m.G1
	if cR == 1 {
		goto en
	}
	lF = 29282
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lE + lF
	s6 = m.G34
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	s8 = m.Env.PyErr_Format(m, s7, lE+56102, b+16)
	a = m.M
	eC = f5
	goto m
en:
	lF = 107899
	goto eo
ej:
	lM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lM {
		goto bK
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lN
	if lN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bK:
	s9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(s9)+112))
	a2 = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if a2 == 0 {
		p9 = 0
		goto aR
	}
	cU = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cU == 0 {
		p9 = 1
		goto aR
	}
	lO = 0
	ta = m.T0[f8].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	tb = Fn9766(m, ta, 2)
	a = m.M
	if !(lO <= tb) {
		eD = lO
		eE = cU
		eF = a2
		eG = B
		goto ad
	}
	lP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lP {
		L = a2
		N = cU
		goto p
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lQ
	if lQ != 0 {
		L = a2
		N = cU
		goto p
	}
	lR = a2
	lS = B
	lT = cU
	goto bb
dg:
	lZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lZ {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lZ + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = N
	l3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < l3 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = l3 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = L
	tc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tc <= ga {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ga + 1
	td = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(td+ga<<2))) = V
	dU = 0
am:
	gc = 0
	if dU == gc {
		aa = L
		ab = N
		aJ = lw
		goto c9
	}
	hc = L
	hd = V
	he = gc
	dl = N
	hf = lY
	hg = gc
	goto ac
er:
	gb = m.Env.PyList_Append(m, c, V)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l4 {
		dU = gb
		goto am
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l5
	if l5 != 0 {
		dU = gb
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	dU = gb
	goto am
c2:
	l6 = 0
	d = m.Env.PyList_New(m, l6)
	a = m.M
	if d == 0 {
		hO = l6
		hP = e
		hQ = 521
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gd
	te = m.G41
	ge = b + 196
	cV = Fn9636(m, te, ge, -2147483647)
	a = m.M
	if cV == gd {
		pV = gd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	l7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[61])))
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[62])))
	if gf != tf {
		goto es
	}
	l8 = 24
et:
	l9 = *(*int32)(unsafe.Add(a, uint32(dV+l8)))
	if l9 == 0 {
		goto bL
	}
	ti = m.T0[l9].(func(*base.Module, int32, int32, int32, int32) int32)(m, dV, ge, -2147483646, 0)
	a = m.M
	x = ti
eu:
	ma = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ma {
		goto bM
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mb
	if mb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bM:
	dW = 0
	if x == dW {
		pV = dW
		goto aW
	}
	mc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tk = m.G11
	if mc == tk {
		goto ev
	}
	tl = m.G13
	if mc != tl {
		goto ew
	}
ev:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if md <= 1073741823 {
		goto ex
	}
	C = x
	cW = 0
	d1 = 0
an:
	mi = 0
	af = mi
	ag = mi
	a3 = d1
ey:
	if cW != 0 {
		goto ez
	}
	to = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tp = m.G11
	mj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if to != tp {
		goto eA
	}
	if mj <= a3 {
		goto u
	}
	tq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(tq+a3<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)))
	if mk < 1073741824 {
		mm = mk
		gj = gh
		goto bN
	}
	gk = gh
bO:
	j = gk
	oP = a3 + 1
eB:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uE = m.G13
	if oQ == uE {
		goto eC
	}
	uF = m.G11
	if oQ != uF {
		goto eD
	}
	oR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oR != 2 {
		dc = oR
		goto bP
	}
	oS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = *(*int32)(unsafe.Add(a, uint32(oS)))
	oT = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < oT {
		oU = oS
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = oT + 1
	uG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oU = uG
eE:
	gV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if oV <= 1073741823 {
		gY = gV
		o1 = es
		o2 = oV
		goto bQ
	}
	dd = gV
	de = es
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o3 {
		F = dd
		J = de
		goto v
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o4
	if o4 == 0 {
		pa = dd
		pb = j
		pc = de
		goto bS
	}
	F = dd
	J = de
v:
	if ag == 0 {
		goto ao
	}
	pd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pd {
		goto ao
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pe
	if pe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	if af == 0 {
		goto ap
	}
	pf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pf {
		goto ap
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pg
	if pg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ph {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ph + 1
eF:
	uR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uS = m.G32
	if uR == uS {
		goto eG
	}
	eu = -2147483647
	an = 0
	ev = bI
	bc = l2
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	g2 = Fn9636(m, bc, ev, eu)
	a = m.M
	if an == 0 {
		goto ar
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		goto ar
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pn
	if pn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	po = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < po {
		goto bT
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pp
	if pp != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bT:
	g3 = 0
	if g2 != 0 {
		goto eH
	}
	g4 = 0
	cc = F
	ex = g4
	ey = J
	ez = g4
	eA = g3
	eB = g4
	goto n
bL:
	tj = m.Env.PyObject_VectorcallDict(m, dV, ge, int32(-2147483646), int32(0))
	a = m.M
	x = tj
	goto eu
es:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+85)))
	if tg&8 == 0 {
		goto bL
	}
	th = *(*int32)(unsafe.Add(a, uint32(gf)+28))
	l8 = th
	goto et
bU:
	if 1073741823 < gg {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	mh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mh
	if mh != 0 {
		C = dY
		cW = dZ
		d1 = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = dY
	cW = dZ
	d1 = d0
	goto an
ew:
	dX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if dX != 0 {
		goto eI
	}
	pX = x
	pY = dW
	pZ = 0
	goto aV
ex:
	me = md + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	mf = 0
	dY = x
	gg = me
	dZ = mf
	d0 = mf
	goto bU
eI:
	tm = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(tm)+112))
	if mg == 0 {
		p0 = dX
		p1 = x
		p2 = dW
		p3 = 0
		goto aU
	}
	tn = *(*int32)(unsafe.Add(a, uint32(x)))
	dY = dX
	gg = tn
	dZ = mg
	d0 = -1
	goto bU
u:
	mq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mq {
		goto bV
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mr
	if mr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bV:
	Fn9619(m, af)
	a = m.M
	Fn9619(m, ag)
	a = m.M
	tu = m.G26
	if d == tu {
		goto bW
	}
	tv = m.G14
	if d == tv {
		goto bW
	}
	tw = m.G5
	if d != tw {
		goto eJ
	}
bW:
	tx = m.G26
	mu = base.B2i32(d == tx)
eK:
	if mu != 0 {
		goto eL
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = mv + 1
eM:
	a4 = 0
	Fn9619(m, a4)
	a = m.M
	cs = b
	ct = d
	cu = a4
	cv = e
	cw = d
	cx = a4
	cy = a4
	cz = a4
	cA = a4
	cB = a4
	goto j
ez:
	mn = m.T0[cW].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if mn != 0 {
		j = mn
		oP = a3
		goto eB
	}
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto u
	}
	tr = m.G15
	ts = *(*int32)(unsafe.Add(a, uint32(tr)))
	tt = Fn9663(m, mo, ts)
	a = m.M
	if tt != 0 {
		goto eN
	}
	mp = 0
	di = mp
	dj = mp
	goto f
bN:
	*(*int32)(unsafe.Add(a, uint32(gj))) = mm + 1
	gk = gj
	goto bO
eA:
	if mj <= a3 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(C+16+a3<<2)))
	ml = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ml {
		gk = gi
		goto bO
	}
	mm = ml
	gj = gi
	goto bN
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
eJ:
	ms = 0
	mt = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ms <= mt {
		mu = mt
		goto eK
	}
	Q = ms
	R = e
	S = 522
	T = d
	goto a
eL:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[63])))
	ah = Fn9634(m, tz)
	a = m.M
	if ah == 0 {
		goto bX
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tB = m.G32
	if tA == tB {
		goto eO
	}
	cX = ah
	mA = -2147483647
	gn = 0
	mB = bI
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gn
	d2 = Fn9636(m, cX, mB, mA)
	a = m.M
	Fn9619(m, gn)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mC {
		goto bY
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mD
	if mD != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bY:
	if d2 == 0 {
		goto bX
	}
	mE = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mE {
		goto bZ
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mF
	if mF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bZ:
	tC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if tC == 0 {
		goto eQ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(tD)))
	mG = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mG {
		a5 = d3
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = mG + 1
	a5 = d3
b0:
	gp = 0
	cY = Fn9724(m, a5, gp, gp)
	a = m.M
	if cY != 0 {
		goto eR
	}
	W = 0
	be = W
	bf = a5
	bg = W
	bh = e
	bi = 525
	bj = W
	bk = W
	bl = gp
	bm = W
	bn = W
	bo = W
	bp = d
	bq = W
	br = W
	goto l
bX:
	Q = 0
	R = e
	S = 524
	T = d
	goto a
eO:
	gl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = mw + 1
eS:
	mx = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mx {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = mx + 1
eT:
	my = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < my {
		goto b1
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mz
	if mz != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b1:
	cX = gl
	mA = 2
	gn = gm
	mB = b + 192
	goto eP
eQ:
	mH = 0
	mI = Fn9728(m, d, mH)
	a = m.M
	if mI != 0 {
		a5 = mI
		goto b0
	}
	Q = mH
	R = e
	S = 525
	T = d
	goto a
eR:
	mJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mJ {
		goto b2
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mK
	if mK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b2:
	mL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mL {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mL + 1
eU:
	mM = 0
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[64])))
	h = Fn9634(m, tF)
	a = m.M
	if h == 0 {
		hW = mM
		hX = e
		hY = 527
		hZ = d
		h0 = cY
		h1 = l0
		goto aF
	}
	mN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tG = m.G11
	if mN == tG {
		goto eV
	}
	tH = m.G13
	if mN != tH {
		goto eW
	}
eV:
	mO = 0
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		gq = mO
		s = e
		d5 = mO
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mP + 1
	mQ = 0
	gq = mQ
	s = e
	d5 = mQ
b3:
	mS = 0
	f = l0
	d6 = gq
	y = cY
	d7 = mS
	d8 = mS
as:
	a6 = d6
	X = d7
	O = d8
eX:
	if d5 != 0 {
		goto eY
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tK = m.G11
	mT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tJ != tK {
		goto eZ
	}
	if mT <= a6 {
		goto w
	}
	tL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(tL+a6<<2)))
	mU = *(*int32)(unsafe.Add(a, uint32(gr)))
	if mU < 1073741824 {
		mW = mU
		gt = gr
		goto b4
	}
	gu = gr
b5:
	c5 = a6 + 1
	D = gu
e0:
	if X == 0 {
		goto at
	}
	nR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nR {
		goto at
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nS
	if nS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = nT + 1
e1:
	un = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	uo = m.G32
	if un == uo {
		goto e2
	}
	el = bI
	a9 = l2
	ak = 0
	em = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ak
	I = Fn9636(m, a9, el, em)
	a = m.M
	if ak == 0 {
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nY {
		goto av
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nZ
	if nZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < n0 {
		goto b6
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = n1
	if n1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b6:
	if I != 0 {
		goto e3
	}
	b7 = 0
	ao = b7
	ap = b7
	aq = b7
	ar = e
	as = 529
	at = s
	au = y
	av = h
	aw = b7
	ax = f
	ay = D
	az = O
	aA = d
	aB = b7
	aC = b7
	goto c
eW:
	d4 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if d4 == 0 {
		p4 = mM
		p5 = 528
		p6 = d
		p7 = cY
		p8 = h
		goto aT
	}
	tI = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(tI)+112))
	if mR != 0 {
		gq = -1
		s = d4
		d5 = mR
		goto b3
	}
	pv = 528
	pw = d4
	px = cY
	py = h
	pz = l0
	pA = 0
	pB = d
	goto a3
b7:
	ao = oI
	ap = oJ
	aq = oK
	ar = e
	as = oL
	at = s
	au = y
	av = h
	aw = oM
	ax = f
	ay = D
	az = I
	aA = d
	aB = oN
	aC = oO
	goto c
b8:
	oH = 0
	oI = oC
	oJ = oH
	oK = oD
	oL = oE
	oM = oF
	oN = oH
	oO = oG
	goto b7
e4:
	gU = 0
	oC = gU
	oD = gU
	oE = gS
	oF = gT
	oG = gU
	goto b8
aw:
	goto e4
e5:
	n5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n5 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n5 + 1
e6:
	n6 = 531
	al = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if al != 0 {
		goto e7
	}
	n7 = 0
	oC = h
	oD = n7
	oE = n6
	oF = gN
	oG = n7
	goto b8
w:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mZ {
		goto b9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = m0
	if m0 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b9:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
e8:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[65])))
	d9 = m.Env.PyObject_VectorcallMethod(m, tQ, b+192, int32(-2147483647), gv)
	a = m.M
	Fn9619(m, d)
	a = m.M
	if d9 != 0 {
		goto e9
	}
	ia = b
	ib = gv
	ic = e
	id = 534
	ie = d
	ig = y
	ih = h
	ii = f
	ij = X
	ik = O
	goto aH
eY:
	mX = m.T0[d5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if mX != 0 {
		c5 = a6
		D = mX
		goto e0
	}
	mY = m.Env.PyErr_Occurred(m)
	a = m.M
	if mY == 0 {
		goto w
	}
	tM = m.G15
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = Fn9663(m, mY, tN)
	a = m.M
	if tO != 0 {
		goto fa
	}
	hu = 528
	hv = s
	hw = y
	hx = h
	hy = f
	hz = X
	hA = O
	hB = d
	goto Z
b4:
	*(*int32)(unsafe.Add(a, uint32(gt))) = mW + 1
	gu = gt
	goto b5
eZ:
	if mT <= a6 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(s+16+a6<<2)))
	mV = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mV {
		gu = gs
		goto b5
	}
	mW = mV
	gt = gs
	goto b4
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e9:
	m2 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < m2 {
		goto ca
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = m3
	if m3 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ca:
	ea = 0
	eb = m.Env.PyList_New(m, ea)
	a = m.M
	if eb == ea {
		goto cb
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tR = m.G11
	if m4 == tR {
		goto fb
	}
	tS = m.G13
	if m4 != tS {
		goto fc
	}
fb:
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		t = d
		gw = m5
		ed = m5
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m6 + 1
	m7 = 0
	t = d
	gw = m7
	ed = m7
cc:
	gx = 0
	bR = gx
	bS = gx
	bT = gx
	a7 = gw
fd:
	if ed != 0 {
		goto fe
	}
	tU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tV = m.G11
	m9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if tU != tV {
		goto ff
	}
	if m9 <= a7 {
		goto x
	}
	tW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(tW+a7<<2)))
	na = *(*int32)(unsafe.Add(a, uint32(gy)))
	if na < 1073741824 {
		gA = gy
		nc = na
		goto cd
	}
	gB = gy
ce:
	k = gB
	ni = a7 + 1
fg:
	nj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t0 = m.G13
	if nj == t0 {
		goto fh
	}
	t1 = m.G11
	if nj != t1 {
		goto fi
	}
	nk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nk != 3 {
		cZ = nk
		goto cf
	}
	nl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nm {
		gC = nl
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nm + 1
	t2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gC = t2
fj:
	eg = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < nn {
		no = gC
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = nn + 1
	t3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	no = t3
fk:
	gD = *(*int32)(unsafe.Add(a, uint32(no)+8))
	np = *(*int32)(unsafe.Add(a, uint32(gD)))
	if np <= 1073741823 {
		nw = eg
		gG = gD
		nx = np
		ny = ef
		goto cg
	}
	c0 = eg
	c1 = gD
	c2 = ef
ch:
	nz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nz {
		bW = c0
		a8 = c1
		bX = c2
		goto y
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nA
	if nA == 0 {
		nH = c0
		nI = c1
		nJ = k
		nK = c2
		goto ci
	}
	bW = c0
	a8 = c1
	bX = c2
y:
	Fn9619(m, bT)
	a = m.M
	Fn9619(m, bR)
	a = m.M
	Fn9619(m, bS)
	a = m.M
	uh = Fn9774(m, eb, a8)
	a = m.M
	if uh == 0 {
		bR = bW
		bS = a8
		bT = bX
		a7 = ni
		goto fd
	}
	c4 = 0
	bY = t
	bZ = c4
	b0 = c4
	b1 = c4
	b2 = bW
	b3 = a8
	b4 = bX
	b5 = c4
	b6 = c4
h:
	Fn9619(m, b3)
	a = m.M
	Fn9619(m, b4)
	a = m.M
	Fn9619(m, b2)
	a = m.M
	ao = bY
	ap = bZ
	aq = b0
	ar = e
	as = 535
	at = eb
	au = y
	av = h
	aw = b1
	ax = f
	ay = X
	az = O
	aA = d
	aB = b5
	aC = b6
	goto c
cb:
	aj = 0
	bY = aj
	bZ = aj
	b0 = aj
	b1 = ea
	b2 = aj
	b3 = aj
	b4 = aj
	b5 = aj
	b6 = aj
	goto h
fc:
	ec = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ec == 0 {
		goto cb
	}
	ai = 0
	tT = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if m8 == ai {
		bY = ec
		bZ = ai
		b0 = ai
		b1 = ea
		b2 = ai
		b3 = ai
		b4 = ai
		b5 = ai
		b6 = ai
		goto h
	}
	t = ec
	gw = -1
	ed = m8
	goto cc
cj:
	bY = t
	bZ = 0
	b0 = nN
	b1 = nO
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = nP
	b6 = nQ
	goto h
z:
	gK = 0
	bY = t
	bZ = k
	b0 = gK
	b1 = ek
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = gK
	b6 = gK
	goto h
ax:
	nL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nL {
		goto ck
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nM
	if nM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ck:
	ui = Fn9767(m)
	a = m.M
	if ui != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	uj = m.G1
	uk = m.G34
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = m.Env.PyErr_Format(m, ul, uj+56102, b+176)
	a = m.M
fl:
	nN = gH
	nO = 0
	nP = bU
	nQ = 0
	goto cj
x:
	nf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nf {
		goto cl
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ng
	if ng != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cl:
	Fn9619(m, bS)
	a = m.M
	Fn9619(m, bT)
	a = m.M
	Fn9619(m, bR)
	a = m.M
	nh = 0
	Fn9619(m, nh)
	a = m.M
	cs = b
	ct = eb
	cu = nh
	cv = e
	cw = d
	cx = y
	cy = h
	cz = f
	cA = X
	cB = O
	goto j
fe:
	nd = m.T0[ed].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if nd != 0 {
		k = nd
		ni = a7
		goto fg
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne == 0 {
		goto x
	}
	tX = m.G15
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn9663(m, ne, tY)
	a = m.M
	if tZ != 0 {
		goto fm
	}
	ee = 0
	nN = ee
	nO = ee
	nP = ee
	nQ = ee
	goto cj
cd:
	*(*int32)(unsafe.Add(a, uint32(gA))) = nc + 1
	gB = gA
	goto ce
ff:
	if m9 <= a7 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(t+16+a7<<2)))
	nb = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < nb {
		gB = gz
		goto ce
	}
	gA = gz
	nc = nb
	goto cd
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ci:
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
	bW = nH
	a8 = nI
	bX = nK
	goto y
fi:
	z = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if z != 0 {
		goto fn
	}
	ek = 0
	goto z
cg:
	*(*int32)(unsafe.Add(a, uint32(gG))) = nx + 1
	c0 = nw
	c1 = gG
	c2 = ny
	goto ch
fo:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	nt = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nt {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = nt + 1
fp:
	ei = *(*int32)(unsafe.Add(a, uint32(k)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < nu {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = nu + 1
fq:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	nv = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741824 <= nv {
		c0 = ei
		c1 = gF
		c2 = eh
		goto ch
	}
	nw = ei
	gG = gF
	nx = nv
	ny = eh
	goto cg
cf:
	if cZ < 4 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	t4 = m.G1
	t5 = m.G34
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_Format(m, t6, t4+107363, b+144)
	a = m.M
	ek = 0
	goto z
fh:
	nq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nq == 3 {
		goto fo
	}
	cZ = nq
	goto cf
fr:
	gE = 0
	if cZ < gE {
		ek = gE
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	nr = m.G1
	if cZ == 1 {
		goto fs
	}
	ns = 29282
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr + ns
	t8 = m.G34
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, nr+56102, b+160)
	a = m.M
	ek = gE
	goto z
fs:
	ns = 107899
	goto ft
fn:
	nB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nB {
		goto cm
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nC
	if nC != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cm:
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(uc)+112))
	bU = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bU == 0 {
		nD = 0
		gH = nD
		gI = ub + 29282
		gJ = nD
		goto ax
	}
	ud = m.G1
	bV = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bV == 0 {
		gH = 0
		gI = ud + 107899
		gJ = 1
		goto ax
	}
	ue = m.G1
	c3 = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if c3 == 0 {
		gH = bV
		gI = ue + 29282
		gJ = 2
		goto ax
	}
	nE = 0
	uf = m.T0[ej].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ug = Fn9766(m, uf, 3)
	a = m.M
	if !(nE <= ug) {
		bY = t
		bZ = nE
		b0 = bV
		b1 = z
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		b6 = c3
		goto h
	}
	nF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nF {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nG
	if nG != 0 {
		bW = bV
		a8 = c3
		bX = bU
		goto y
	}
	nH = bV
	nI = c3
	nJ = z
	nK = bU
	goto ci
e2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nU {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = nU + 1
fu:
	nV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nV {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = nV + 1
fv:
	gL = 2
	gM = b + 192
	nW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nW {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nX
	if nX != 0 {
		el = gM
		a9 = c6
		ak = c7
		em = gL
		goto au
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	el = gM
	a9 = c6
	ak = c7
	em = gL
	goto au
e3:
	if O == 0 {
		goto ay
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n2 {
		goto ay
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n3
	if n3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	gN = 0
	n4 = Fn9735(m, I, y)
	a = m.M
	if !(gN <= n4) {
		gS = 530
		gT = gN
		goto aw
	}
	if n4 == 0 {
		a6 = c5
		X = D
		O = I
		goto eX
	}
	goto e5
e7:
	n8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < n8 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = n8 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = I
	n9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n9 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n9 + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = f
	oa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < oa {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = oa + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = D
	up = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uq = m.G32
	if up == uq {
		goto fz
	}
	ba = h
	am = 0
	en = bI
	eo = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	ep = Fn9636(m, ba, en, eo)
	a = m.M
	if am == 0 {
		goto aA
	}
	of = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < of {
		goto aA
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = og
	if og != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	oh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oh {
		goto cn
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oi
	if oi != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	oj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oj {
		goto co
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ok
	if ok != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
co:
	if ep != 0 {
		goto fA
	}
	gS = n6
	gT = 0
	goto aw
fz:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ob {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ob + 1
fB:
	oc = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = oc + 1
fC:
	gO = 3
	gP = b + 192
	od = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < od {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oe
	if oe != 0 {
		ba = c8
		am = c9
		en = gP
		eo = gO
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ba = c8
	am = c9
	en = gP
	eo = gO
	goto az
fA:
	ol = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ol {
		goto cp
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = om
	if om != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cp:
	ur = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ur == 0 {
		goto fD
	}
	us = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(us)))
	on = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < on {
		bb = eq
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = on + 1
	bb = eq
cq:
	gQ = 0
	da = Fn9724(m, bb, gQ, gQ)
	a = m.M
	if da != 0 {
		goto fE
	}
	er = 0
	oI = er
	oJ = bb
	oK = er
	oL = 532
	oM = gQ
	oN = er
	oO = er
	goto b7
fD:
	oo = 0
	op = Fn9728(m, d, oo)
	a = m.M
	if op != 0 {
		bb = op
		goto cq
	}
	gS = 532
	gT = oo
	goto aw
fE:
	oq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oq {
		goto cr
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = or
	if or != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cr:
	os = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < os {
		goto cs
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ot
	if ot != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cs:
	ou = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ut = m.G27
	uu = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[55])))
	if ou != ut {
		goto fF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gR&1 == 0 {
		goto fG
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ov {
		db = b8
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ov + 1
	db = b8
ct:
	oA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oA {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = oB
	if oB != 0 {
		f = db
		d6 = c5
		y = da
		d7 = D
		d8 = I
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	f = db
	d6 = c5
	y = da
	d7 = D
	d8 = I
	goto as
i:
	if b9 != 0 {
		db = b9
		goto ct
	}
	ca = 0
	ao = ca
	ap = ca
	aq = ca
	ar = e
	as = 533
	at = s
	au = da
	av = h
	aw = ca
	ax = f
	ay = D
	az = I
	aA = d
	aB = ca
	aC = ca
	goto c
fH:
	oy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ow != 0 {
		goto fI
	}
	oz = oy
fJ:
	uD = m.Env.PyLong_FromLong(m, oz+1)
	a = m.M
	b9 = uD
	goto i
fF:
	uA = m.G25
	if ou != uA {
		goto fK
	}
	u5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	uB = m.Env.PyFloat_FromDouble(m, base.F64_add(u5, float64(1)))
	a = m.M
	b9 = uB
	goto i
fG:
	ow = gR & 2
	ox = int32(uint32(gR) >> 3)
	if ox == 1 {
		goto fH
	}
	if ox != 2 {
		goto fL
	}
	u8 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	u9 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	re = u8<<30 | u9
	if ow != 0 {
		goto fM
	}
	rf = re
fN:
	uv = m.Env.PyLong_FromLongLong(m, rf+1)
	a = m.M
	b9 = uv
	goto i
fL:
	uw = m.G27
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+48))
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	uz = m.T0[uy].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	b9 = uz
	goto i
fM:
	rf = 0 - re
	goto fN
fK:
	uC = m.Env.PyNumber_InPlaceAdd(m, f, b8)
	a = m.M
	b9 = uC
	goto i
fI:
	oz = 0 - oy
	goto fJ
bS:
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	F = pa
	J = pc
	goto v
eD:
	E = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if E != 0 {
		goto fO
	}
	di = j
	dj = 0
	goto f
bQ:
	*(*int32)(unsafe.Add(a, uint32(gY))) = o2 + 1
	dd = gY
	de = o1
	goto bR
fP:
	et = *(*int32)(unsafe.Add(a, uint32(j)+16))
	oZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < oZ {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = oZ + 1
fQ:
	gX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	o0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741824 <= o0 {
		dd = gX
		de = et
		goto bR
	}
	gY = gX
	o1 = et
	o2 = o0
	goto bQ
bP:
	if dc < 3 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uH = m.G1
	uI = m.G34
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	uK = m.Env.PyErr_Format(m, uJ, uH+107363, b+96)
	a = m.M
	di = j
	dj = 0
	goto f
eC:
	oW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oW == 2 {
		goto fP
	}
	dc = oW
	goto bP
fR:
	gW = 0
	if dc < gW {
		di = j
		dj = gW
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	oX = m.G1
	if dc == 1 {
		goto fS
	}
	oY = 29282
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oX + oY
	uL = m.G34
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, oX+56102, b+112)
	a = m.M
	di = j
	dj = gW
	goto f
fS:
	oY = 107899
	goto fT
fO:
	o5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o5 {
		goto cu
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = o6
	if o6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cu:
	uO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(uO)+112))
	cb = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if cb == 0 {
		pC = 0
		goto a1
	}
	df = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if df == 0 {
		pC = 1
		goto a1
	}
	o7 = 0
	uP = m.T0[gZ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	uQ = Fn9766(m, uP, 2)
	a = m.M
	if !(o7 <= uQ) {
		pI = o7
		pJ = df
		pK = E
		goto a0
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < o8 {
		F = df
		J = cb
		goto v
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = o9
	if o9 != 0 {
		F = df
		J = cb
		goto v
	}
	pa = df
	pb = E
	pc = cb
	goto bS
eG:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < pi {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = pi + 1
fU:
	pj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pj {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pj + 1
fV:
	g0 = 2
	g1 = b + 192
	pk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pk {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = pl
	if pl != 0 {
		eu = g0
		an = dh
		ev = g1
		bc = dg
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	eu = g0
	an = dh
	ev = g1
	bc = dg
	goto aq
eH:
	P = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if P == 0 {
		pq = 0
		cc = F
		ex = g2
		ey = J
		ez = pq
		eA = g3
		eB = pq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = g2
	pr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pr {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = pr + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = J
	ps = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ps {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ps + 1
fX:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = F
	uT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uT <= g5 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g5 + 1
	uU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(uU+g5<<2))) = P
	ew = 0
aB:
	g7 = 0
	if ew == g7 {
		af = F
		ag = J
		a3 = oP
		goto ey
	}
	cc = F
	ex = g7
	ey = J
	ez = P
	eA = g3
	eB = g7
	goto n
fY:
	g6 = m.Env.PyList_Append(m, d, P)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pt {
		ew = g6
		goto aB
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pu
	if pu != 0 {
		ew = g6
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ew = g6
	goto aB
c0:
	pG = 107899
	goto c1
cX:
	qd = 107899
	goto cY
ab:
	hm = v
	hn = hh
	ho = hi
	hp = qk
	hq = c
	hr = hl
	hs = hj
	ht = hk
	goto aa
}
func Fn9916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, bx, b, by, C, D, K, bz, bA, q, w, bB, bC, bD, x, L int32
	var d, bE, N, bF, O, bG, y, bH, bI, bJ, P, Q, bK, e, R, bL int32
	var S, bM, T, bN, bO, u, bP, bQ, c, U, V, W, X, Y, Z, bR int32
	var aa, bS, ab, bT, bU, k, bV, ac, bW, ad, bX, bY, ae, af, ag, bZ int32
	var ah, b0, ai, b1, b2, l, b3, aj, b4, ak, b5, b6, al, am, an, b7 int32
	var ao, b8, ap, b9, ca, g, cb, cc, cd, ce, aq, ar, E, as, at, au int32
	var av, aw, ax, ay, az, cf, z, cg, aA, ch, ci, h, aB, aC, aD, cj int32
	var ck, r, aE, F, aF, aG, aH, cl, aI, cm, aJ, cn, co, aK, aL, aM int32
	var cp, aN, cq, aO, cr, cs, ct, cu, aP, aQ, cv, aR, cw, aS, cx, cy int32
	var cz, cA, aT, cB, aU, cC, cD, cE, cF, aV, cG, aW, cH, aX, cI, cJ int32
	var i, aY, aZ, a0, cK, cL, s, a1, G, a2, a3, a4, cM, a5, cN, a6 int32
	var cO, cP, a7, a8, a9, cQ, ba, cR, bb, cS, cT, j, bc, bd, be, cU int32
	var cV, t, bf, H, bg, bh, bi, cW, bj, cX, bk, cY, cZ, bl, bm, bn int32
	var bo, bp, n, o, bq, br, f, bs, c0, I, A, bt, p, B, bu, bv int32
	var bw, v int32
	var c1 int64
	_, _ = bD, bJ
	J = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	by = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c1
	if l3 == J {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 772
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107899
	bH = m.G16
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, y+107279, b)
	a = m.M
b:
	bw = m.G1
	Fn9793(m, bw+762, 173, bw+3039)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
n:
	if e == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
C:
	bL = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if T == 0 {
		goto D
	}
	bN = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	u = bN
E:
	if u == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	bR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[69])))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if ab == 0 {
		goto G
	}
	bT = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	k = bT
H:
	if k != 0 {
		goto I
	}
	f = 180
a:
	bs = m.G1
	Fn9793(m, bs+762, f, bs+3039)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	I = c0
	A = 0
J:
	if 1073741823 < I {
		p = A
		goto e
	}
	bt = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		p = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = p
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		v = p
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		v = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = p
	goto d
K:
	bK = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	e = bK
	goto n
L:
	if q == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
g:
	bE = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[67])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if O == 0 {
		goto K
	}
	bG = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	e = bG
	goto n
l:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	d = x
	goto g
m:
	bz = m.G1
	bA = Fn9895(m, l3, l1+l2<<2, b+56, b+52, l2, C, bz+772)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto L
	}
	if l2 != 0 {
		d = q
		goto g
	}
	if q != 0 {
		d = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107899
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, w+107279, b+32)
	a = m.M
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto m
c:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		f = o
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = o
	goto a
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cf = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[70])))
	if ax == 0 {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if aA == 0 {
		goto P
	}
	ch = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	h = ch
Q:
	aB = 183
	if h == 0 {
		f = aB
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
R:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	r = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto h
	}
	F = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		aG = F
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF
S:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if r == 0 {
		f = aB
		goto a
	}
	cl = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[70])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aJ == 0 {
		goto T
	}
	cn = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, r)
	a = m.M
	aK = cn
U:
	if 0 <= aK {
		goto V
	}
	n = r
	o = 183
	goto c
u:
	p = 0
	goto e
o:
	aw = m.G1
	Fn9793(m, aw+762, 179, aw+3039)
	a = m.M
	goto u
D:
	bO = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	u = bO
	goto E
F:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
W:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	av = m.G1
	Fn9793(m, av+762, 179, av+3039)
	a = m.M
	goto u
G:
	bU = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	k = bU
	goto H
I:
	bV = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[69])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if ad == 0 {
		goto X
	}
	bX = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, k)
	a = m.M
	ae = bX
Y:
	if 0 <= ae {
		goto Z
	}
	n = k
	o = 180
	goto c
X:
	bY = m.Env.PyObject_SetAttr(m, c, ac, k)
	a = m.M
	ae = bY
	goto Y
Z:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	bZ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[72])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if ai == 0 {
		goto aa
	}
	b1 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, d, ah)
	a = m.M
	l = b1
ab:
	if l != 0 {
		goto ac
	}
	f = 181
	goto a
aa:
	b2 = m.Env.PyObject_GetAttr(m, d, ah)
	a = m.M
	l = b2
	goto ab
ac:
	b3 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if ak == 0 {
		goto ad
	}
	b5 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, l)
	a = m.M
	al = b5
ae:
	if 0 <= al {
		goto af
	}
	n = l
	o = 181
	goto c
ad:
	b6 = m.Env.PyObject_SetAttr(m, c, aj, l)
	a = m.M
	al = b6
	goto ae
af:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	b7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[70])))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ap == 0 {
		goto ag
	}
	b9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	g = b9
ah:
	if g != 0 {
		goto ai
	}
	f = 182
	goto a
ag:
	ca = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	g = ca
	goto ah
ai:
	cb = m.G26
	if g == cb {
		goto x
	}
	cc = m.G14
	if g == cc {
		goto x
	}
	cd = m.G5
	if g != cd {
		goto aj
	}
x:
	ce = m.G26
	ax = base.B2i32(g == ce)
	goto s
aj:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ax = aq
		goto s
	}
	n = g
	o = 182
	goto c
f:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo <= 1073741823 {
		goto ak
	}
	p = c
	goto e
O:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aU == 0 {
		goto al
	}
	cC = m.G5
	cD = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, z, cC)
	a = m.M
	aV = cD
am:
	if 0 <= aV {
		goto an
	}
	f = 186
	goto a
P:
	ci = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	h = ci
	goto Q
T:
	co = m.Env.PyObject_SetAttr(m, c, aI, r)
	a = m.M
	aK = co
	goto U
V:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cp = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[73])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aO == 0 {
		goto ao
	}
	cr = m.G5
	cs = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, cr)
	a = m.M
	aP = cs
ap:
	aQ = 184
	if aP < 0 {
		f = aQ
		goto a
	}
	cv = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cw)+76))
	if aS == 0 {
		goto aq
	}
	cx = m.G5
	cy = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, cx)
	a = m.M
	aT = cy
ar:
	if 0 <= aT {
		goto f
	}
	f = aQ
	goto a
ao:
	ct = m.G5
	cu = m.Env.PyObject_SetAttr(m, c, aN, ct)
	a = m.M
	aP = cu
	goto ap
aq:
	cz = m.G5
	cA = m.Env.PyObject_SetAttr(m, c, aR, cz)
	a = m.M
	aT = cA
	goto ar
al:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, z, cE)
	a = m.M
	aV = cF
	goto am
an:
	cG = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[73])))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aX == 0 {
		goto as
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	i = cI
at:
	aY = 187
	if i == 0 {
		f = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	s = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto j
	}
	G = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		a3 = G
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2
av:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if s == 0 {
		f = aY
		goto a
	}
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cN)+76))
	if a6 == 0 {
		goto aw
	}
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, s)
	a = m.M
	a7 = cO
ax:
	if 0 <= a7 {
		goto ay
	}
	n = s
	o = 187
	goto c
as:
	cJ = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	i = cJ
	goto at
aw:
	cP = m.Env.PyObject_SetAttr(m, c, a5, s)
	a = m.M
	a7 = cP
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[74])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto az
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	j = cS
aA:
	bc = 188
	if j == 0 {
		f = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bd + 1
aB:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	t = m.Env.PyObject_VectorcallMethod(m, cV, b+56, int32(-2147483647), be)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto k
	}
	H = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		bh = H
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg
aC:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if t == 0 {
		f = bc
		goto a
	}
	cW = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[74])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if bk == 0 {
		goto aD
	}
	cY = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, t)
	a = m.M
	bl = cY
aE:
	if 0 <= bl {
		goto aF
	}
	n = t
	o = 188
	goto c
az:
	cT = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	j = cT
	goto aA
aD:
	cZ = m.Env.PyObject_SetAttr(m, c, bj, t)
	a = m.M
	bl = cZ
	goto aE
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
ak:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	I = bp
	A = c
	goto J
}
func Fn10016(m *base.Module, l0 int32) int32 {
	a := m.M
	var kV, g, kW, bM, kX, kY, kZ, bN, bO, aE, aV, bP, bQ, bR, bS, bT int32
	var bU, aW, k0, k1, k2, k3, aX, aY, bV, k4, bW, aZ, k5, bX, k6, bY int32
	var bZ, b0, b1, b2, b3, b4, a0, o, ai, b5, b6, a1, k7, k8, T, aF int32
	var H, k9, la, b7, b8, lb, b9, ca, a2, aj, lc, ld, a3, aG, a4, a5 int32
	var aH, aI, a6, aJ, a7, a8, le, lf, cb, cc, aK, lg, aL, cd, ce, lh int32
	var cf, cg, li, aM, ch, lj, ci, lk, cj, ll, ck, cl, cm, a9, U, V int32
	var lm, ln, lo, cn, lp, co, lq, cp, lr, cq, ls, cr, lt, ba, bb, lu int32
	var lv, cs, ct, lw, cu, ak, cv, cw, cx, cy, lx, ly, cz, lz, lA, lB int32
	var lC, bc, lD, lE, lF, lG, bd, lH, lI, cA, lJ, lK, lL, lM, lN, lO int32
	var aN, lP, lQ, lR, lS, E, be, lT, lU, lV, bf, al, lW, cB, lX, lY int32
	var bg, lZ, l1, l2, bh, cC, am, l3, l4, aO, bi, l5, cD, cE, aP, bj int32
	var bk, bl, l6, l7, l8, l9, W, ma, mb, mc, cF, cG, cH, cI, cJ, cK int32
	var md, me, cL, X, bm, cM, mf, mg, mh, cN, cO, bn, mi, mj, mk, b int32
	var cP, an, ml, mm, mn, mo, F, mp, mq, bo, cQ, cR, mr, ms, mt, cS int32
	var cT, bp, bq, ao, mu, mv, mw, mx, Y, my, cU, mz, mA, I, cV, cW int32
	var mB, mC, mD, cX, mE, mF, cY, cZ, c0, c1, br, bs, ap, mG, mH, mI int32
	var mJ, Z, mK, c2, mL, mM, J, c3, c4, mN, mO, mP, c5, mQ, mR, c6 int32
	var c7, c8, c9, bt, bu, aq, mS, mT, mU, mV, aa, mW, da, mX, mY, K int32
	var db, dc, mZ, m0, m1, dd, m2, m3, de, df, dg, dh, bv, bw, ar, m4 int32
	var m5, m6, m7, ab, m8, di, m9, na, L, dj, dk, nb, nc, nd, dl, ne int32
	var nf, dm, dn, do, dp, bx, by, as, ng, nh, ni, nj, ac, nk, dq, nl int32
	var nm, N, dr, ds, nn, no, np, dt, nq, nr, du, dv, dw, dx, ns, nt int32
	var dy, dz, dA, nu, nv, dB, dC, nw, nx, dD, dE, dF, ny, nz, dG, dH int32
	var nA, nB, dI, dJ, dK, nC, nD, dL, dM, nE, nF, dN, dO, dP, nG, nH int32
	var dQ, dR, nI, nJ, dS, dT, dU, nK, nL, dV, dW, nM, nN, dX, dY, dZ int32
	var nO, nP, d0, d1, nQ, nR, d2, d3, d4, nS, nT, d5, d6, nU, nV, d7 int32
	var d8, d9, nW, nX, ea, eb, nY, nZ, ec, ed, ee, n0, n1, ef, eg, n2 int32
	var n3, eh, ei, ej, n4, n5, ek, el, n6, n7, em, en, eo, n8, n9, ep int32
	var eq, oa, ob, er, es, et, oc, od, eu, ev, oe, of, ew, ex, ey, og int32
	var oh, ez, eA, oi, oj, eB, eC, eD, ok, ol, eE, eF, om, on, eG, eH int32
	var eI, oo, op, eJ, eK, oq, or, eL, eM, eN, os, ot, eO, eP, ou, ov int32
	var eQ, eR, eS, ow, ox, eT, eU, oy, oz, eV, eW, eX, oA, oB, eY, eZ int32
	var oC, oD, e0, e1, e2, oE, oF, e3, e4, oG, oH, e5, e6, e7, oI, oJ int32
	var e8, e9, oK, oL, fa, fb, fc, oM, oN, fd, fe, oO, oP, ff, fg, fh int32
	var oQ, oR, fi, fj, oS, oT, fk, fl, fm, oU, oV, fn, fo, oW, oX, fp int32
	var fq, fr, oY, oZ, fs, ft, o0, o1, fu, fv, fw, o2, o3, fx, fy, o4 int32
	var o5, fz, fA, fB, o6, o7, fC, fD, o8, o9, fE, fF, fG, pa, pb, fH int32
	var fI, pc, pd, fJ, fK, fL, pe, pf, fM, fN, pg, ph, fO, fP, fQ, pi int32
	var pj, fR, fS, pk, pl, fT, fU, fV, pm, pn, fW, fX, po, pp, fY, fZ int32
	var f0, pq, pr, f1, f2, ps, pt, f3, f4, f5, pu, pv, f6, f7, pw, px int32
	var f8, f9, ga, py, pz, gb, gc, pA, pB, gd, ge, gf, pC, pD, gg, gh int32
	var pE, pF, gi, gj, gk, pG, pH, gl, gm, pI, pJ, gn, gp, gq, pK, pL int32
	var gr, bz, pM, pN, gs, pO, pP, gt, O, pQ, pR, pS, gu, pT, pU, gv int32
	var gw, gx, gy, pV, pW, gz, gA, gB, pX, pY, gC, bA, pZ, p0, gD, p1 int32
	var p2, gE, P, p3, p4, p5, gF, p6, p7, gG, gH, gI, gJ, p8, p9, gK int32
	var gL, gM, qa, qb, gN, gO, qc, qd, gP, gQ, gR, qe, qf, gS, bB, qg int32
	var qh, gT, qi, qj, gU, Q, qk, ql, qm, gV, qn, qo, gW, gX, gY, gZ int32
	var qp, qq, g0, g1, g2, qr, qs, g3, g4, qt, qu, g5, g6, g7, qv, qw int32
	var g8, g9, qx, qy, ha, hb, hc, qz, qA, hd, he, qB, qC, hf, hg, hh int32
	var qD, qE, hi, bC, qF, qG, hj, qH, qI, hk, R, qJ, qK, qL, hl, qM int32
	var qN, hm, hn, ho, hp, qO, qP, hq, hr, hs, qQ, qR, ht, hu, qS, qT int32
	var hv, hw, hx, qU, qV, hy, hz, qW, qX, hA, hB, hC, qY, qZ, hD, hE int32
	var q0, q1, hF, hG, hH, q2, q3, hI, hJ, q4, q5, hK, hL, hM, q6, q7 int32
	var hN, hO, q8, q9, hP, hQ, hR, ra, rb, hS, hT, rc, rd, hU, hV, hW int32
	var re, rf, hX, hY, rg, rh, hZ, h0, h1, ri, rj, h2, h3, rk, rl, h4 int32
	var h5, h6, rm, rn, h7, h8, ro, rp, h9, ia, ib, rq, rr, ic, id, rs int32
	var rt, ie, ig, ih, ru, rv, ii, ij, rw, rx, ik, il, im, ry, rz, in int32
	var io, rA, rB, ip, iq, ir, rC, rD, is, it, rE, rF, iu, iv, iw, rG int32
	var rH, ix, iy, rI, rJ, iz, iA, iB, rK, rL, iC, iD, rM, rN, iE, iF int32
	var iG, rO, rP, iH, iI, rQ, rR, iJ, iK, iL, rS, rT, iM, iN, rU, rV int32
	var iO, iP, iQ, rW, rX, iR, iS, rY, rZ, iT, iU, iV, r0, r1, iW, aQ int32
	var iX, r2, r3, y, r4, aR, r5, r6, ad, iY, r7, r8, at, au, iZ, i0 int32
	var i1, i2, i3, ae, i4, i5, i6, i7, r9, sa, sb, i8, i9, ja, jb, jc int32
	var jd, bD, sc, sd, se, f, je, av, sf, sg, sh, si, S, jf, sj, jg int32
	var sk, sl, sm, jh, ji, bE, jj, aw, sn, so, sp, sq, G, sr, ss, st int32
	var su, jk, sv, sw, jl, jm, jn, jo, sx, sy, jp, jq, jr, sz, sA, js int32
	var jt, sB, sC, ju, jv, jw, sD, sE, jx, jy, sF, sG, jz, jA, jB, sH int32
	var sI, jC, jD, sJ, sK, jE, jF, jG, sL, sM, jH, jI, sN, sO, jJ, jK int32
	var jL, sP, sQ, jM, jN, sR, sS, jO, jP, jQ, sT, sU, jR, jS, sV, sW int32
	var jT, jU, jV, sX, sY, jW, jX, sZ, s0, jY, jZ, j0, s1, s2, j1, j2 int32
	var s3, s4, j3, j4, j5, s5, s6, j6, ax, j7, s7, s8, z, s9, aS, ta int32
	var tb, af, tc, td, ay, az, j8, j9, ka, kb, kc, ag, kd, ke, kf, kg int32
	var te, tf, tg, kh, ki, kj, kk, kl, km, ah, kn, ko, th, ti, tj, kp int32
	var kq, kr, ks, kt, p, q, r, s, ku, kv, bF, A, B, C, c, d int32
	var e, j, k, l, n, kw, kx, aA, aB, aC, aD, ky, t, u, v, w int32
	var x, D, kz, kA, kB, kC, kD, kE, kF, kG, aT, kH, kI, kJ, bG, bH int32
	var kK, kL, tk, tl, tm, bI, bJ, kM, kN, kO, kP, h, i, tn, kQ, to int32
	var tp, bK, kR, aU, tq, kS, kT, tr, ts, tt, tu, tv, tw, kU, bL int32
	_, _, _, _, _, _, _, _, _, _, _, _ = k4, l9, mp, my, mK, mW, m8, nk, r4, sj, sr, s9
	kV = m.G0
	g = kV - 272
	m.G0 = g
	kW = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[75])))
	if bM == 0 {
		goto al
	}
	if bM != l0 {
		goto am
	}
	bL = 0
n:
	m.G0 = g + 272
	return bL
al:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
an:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[75]))) = l0
	aE = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[76]))) = aE
	aV = 0
	if aE != 0 {
		goto ao
	}
	h = aV
	i = 1
b:
	tn = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[75])))
	if kQ == 0 {
		goto ap
	}
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[76])))
	if h^1|base.B2i32(tp == 0) != 0 {
		aU = kQ
		goto aq
	}
	bK = m.G1
	Fn10030(m, bK+45573, i, bK+3230)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[75])))
	if kR == 0 {
		goto g
	}
	aU = kR
aq:
	tq = m.G1
	*(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[75]))) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kS {
		goto g
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kT
	if kT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
g:
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[75])))
	if tw != 0 {
		goto ar
	}
	kU = -1
as:
	bL = kU
	goto n
am:
	kX = m.G1
	kY = m.G6
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	m.Env.PyErr_SetString(m, kZ, kX+104644)
	a = m.M
	bL = -1
	goto n
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
at:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77]))) = bR
	if bR == 0 {
		h = aV
		i = 1
		goto b
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[78]))) = bT
	if bT == 0 {
		h = aV
		i = 1
		goto b
	}
	bU = 0
	aW = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[75])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[77])))
	k2 = m.Env.PyObject_SetAttrString(m, k0, aW+89047, k1)
	a = m.M
	if !(bU <= k2) {
		h = bU
		i = 1
		goto b
	}
	k3 = m.G7
	aX = *(*int32)(unsafe.Add(a, uint32(k3)))
	if aX&-65536 == 51314688 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g+48))) = int32(uint32(aX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+52))) = int32(uint32(aX)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 64424509443
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aY + 45578
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aY + 58501
	bV = g + 64
	k4 = m.Env.PyOS_snprintf(m, bV, int32(200), aY+80033, g+32)
	a = m.M
	bW = 1
	aZ = 0
	k5 = m.Env.PyErr_WarnEx(m, aZ, bV, bW)
	a = m.M
	if k5 < aZ {
		h = aZ
		i = bW
		goto b
	}
au:
	bX = 0
	k6 = m.G1
	bY = m.Env.PyTuple_New(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[79]))) = bY
	if bY == 0 {
		h = bX
		i = 1
		goto b
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+107899, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[80]))) = b1
	if b1 == 0 {
		h = bZ
		i = 1
		goto b
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+107899, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[81]))) = b4
	if b4 == 0 {
		h = b2
		i = 1
		goto b
	}
	a0 = 0
	o = m.Env.PyBytes_FromStringAndSize(m, a0, int32(6717))
	a = m.M
	if o == a0 {
		h = a0
		i = 1
		goto b
	}
	ai = o + 16
	b5 = 0
	b6 = b5
	a1 = b5
av:
	k7 = m.G1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7+560624+a1))))
	T = b6
	aF = k8 | 65280
	H = a1 + 1
aw:
	if aF&1 == 0 {
		goto ax
	}
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+560624+H))))
	*(*uint8)(unsafe.Add(a, uint32(ai+T))) = uint8(la)
	b7 = 1
	aH = T + b7
	aI = H + b7
ay:
	if 6717 <= uint32(aH) {
		goto az
	}
	if aF&512 == 0 {
		b6 = aH
		a1 = aI
		goto av
	}
	T = aH
	aF = int32(uint32(aF) >> 1)
	H = aI
	goto aw
az:
	if aI != 4349 {
		goto aA
	}
	a6 = 0
	aJ = a6
	a7 = a6
	a8 = a6
aB:
	le = m.G1
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(le+559568+aJ))))
	cb = lf & 1023
	cc = 0
	aK = m.Env.PyUnicode_DecodeUTF8(m, ai+a8, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aK
	if aK == cc {
		aL = aK
		goto o
	}
	if uint32(a7) < 128 {
		aL = aK
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+64)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aL = lg
o:
	if aL != 0 {
		goto aC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	h = 0
	i = 1
	goto b
ax:
	b8 = H + 2
	lb = m.G1
	b9 = lb + 560624 + H
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	a2 = ca & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	if ca <= -1 {
		goto aD
	}
	a3 = b8
	aG = aj
	a4 = a2
q:
	a5 = aG + 3
	if a5 == 0 {
		goto aE
	}
	base.MemoryCopy(m, ai+T, ai+(T-(a4+aG))+-3, a5)
aE:
	aH = a5 + T
	aI = a3
	goto ay
aD:
	if !(base.I32_extend8_s(aj) < 0) {
		a3 = b8
		aG = aj & 31
		a4 = aj<<2&384 + a2
		goto q
	}
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+560624+H+2))))
	a3 = H + 3
	aG = ld
	a4 = aj<<7&16256 + a2
	goto q
r:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = kO
	i = kP
	goto b
aA:
	tk = m.G1
	tl = m.G6
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	m.Env.PyErr_SetString(m, tm, tk+78537)
	a = m.M
	bI = 1
	bJ = 0
	kM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kM {
		h = bJ
		i = bI
		goto b
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kN
	if kN != 0 {
		h = bJ
		i = bI
		goto b
	}
	kO = bJ
	kP = bI
	goto r
aF:
	li = m.G1
	aM = ai + cf
	ch = m.Env.PyBytes_FromStringAndSize(m, aM, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[82]))) = ch
	if ch == 0 {
		goto i
	}
	lj = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, aM+34, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[83]))) = ci
	if ci == 0 {
		goto i
	}
	lk = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, aM+51, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[84]))) = cj
	if cj == 0 {
		goto i
	}
	ll = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, aM+64, int32(44))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[85]))) = ck
	if ck == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	a9 = 404
aG:
	U = 1
	V = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm+1016708+a9)))
	lo = m.Env.PyObject_Hash(m, ln)
	a = m.M
	if lo == -1 {
		h = V
		i = U
		goto b
	}
	cn = a9 + 4
	if cn != 1476 {
		a9 = cn
		goto aG
	}
	lp = m.G1
	co = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[86]))) = co
	if co == 0 {
		h = V
		i = U
		goto b
	}
	lq = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[87]))) = cp
	if cp == 0 {
		h = V
		i = U
		goto b
	}
	lr = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[88]))) = cq
	if cq == 0 {
		h = V
		i = U
		goto b
	}
	ls = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[89]))) = cr
	if cr == 0 {
		h = V
		i = U
		goto b
	}
	lt = m.G1
	ba = lt + 1018200
	bb = -126
aH:
	lu = m.G1
	lv = int32(*(*int16)(unsafe.Add(a, uint32(lu+564976+bb+126))))
	cs = m.Env.PyLong_FromLong(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba))) = cs
	if cs == 0 {
		h = V
		i = U
		goto b
	}
	ct = bb + 2
	if ct != 0 {
		ba = ba + 4
		bb = ct
		goto aH
	}
	lw = m.G8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = lw
	cu = 1
	ak = m.Env.PyTuple_Pack(m, cu, g+16)
	a = m.M
	if ak == 0 {
		goto aI
	}
	cv = m.G1
	cw = Fn10017(m, 0, cv+872128, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[90]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		cz = cw
		goto aJ
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cy
	if cy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[90])))
	cz = ly
aJ:
	if cz != 0 {
		goto t
	}
aI:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto t
	}
	h = cu
	i = 1
	goto b
aC:
	lh = m.G1
	*(*int32)(unsafe.Add(a, uint32(lh+1016708+aJ+404))) = aL
	cf = a8 + cb
	cg = a7 + 1
	if cg != 264 {
		aJ = aJ + 4
		a7 = cg
		a8 = cf
		goto aB
	}
	goto aF
i:
	bG = 1
	bH = 0
	kK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kK {
		h = bH
		i = bG
		goto b
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kL
	if kL == 0 {
		kO = bH
		kP = bG
		goto r
	}
	h = bH
	i = bG
	goto b
t:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA != 0 {
		goto f
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[91])))
	if lC == 0 {
		goto aL
	}
	bc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	lE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[92])))
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[93])))
	lG = m.Env.PyObject_SetAttr(m, lD, lE, lF)
	a = m.M
	if lG < 0 {
		goto f
	}
aL:
	bd = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bd == 0 {
		goto f
	}
	lH = m.G1
	lI = m.Env.PyDict_GetItemString(m, bd, lH+45578)
	a = m.M
	if lI != 0 {
		goto aM
	}
	cA = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[75])))
	lK = m.Env.PyDict_SetItemString(m, bd, cA+45578, lJ)
	a = m.M
	if lK < 0 {
		goto f
	}
aM:
	lL = Fn10018(m)
	a = m.M
	if lL < 0 {
		goto f
	}
	lM = Fn10019(m)
	a = m.M
	if lM < 0 {
		goto f
	}
	lN = Fn10020(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn10021(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	aN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[97])))
	E = Fn10022(m, lS, g+64)
	a = m.M
	if E == 0 {
		goto f
	}
	be = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = lV
	bf = 0
aN:
	al = *(*int32)(unsafe.Add(a, uint32(g+64+bf)))
	lW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if cB == 0 {
		goto aO
	}
	lX = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, E, al)
	a = m.M
	bg = lX
aP:
	if bg != 0 {
		W = bg
		goto u
	}
	lZ = m.G4
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l2 = m.Env.PyErr_ExceptionMatches(m, l1)
	a = m.M
	if l2 == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	bh = 0
	cC = m.Env.PyModule_GetName(m, E)
	a = m.M
	if cC == bh {
		goto v
	}
	am = m.Env.PyUnicode_FromString(m, cC)
	a = m.M
	if am == 0 {
		goto v
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[98])))
	aO = m.Env.PyUnicode_Concat(m, am, l4)
	a = m.M
	if aO == 0 {
		cD = am
		goto w
	}
	bi = m.Env.PyUnicode_Concat(m, aO, al)
	a = m.M
	if bi != 0 {
		goto aR
	}
	aP = bh
	bj = am
	bk = aO
	bl = 0
x:
	Fn10015(m, bl)
	a = m.M
	Fn10015(m, bk)
	a = m.M
	Fn10015(m, bj)
	a = m.M
	if aP != 0 {
		W = aP
		goto u
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	l6 = m.G1
	l7 = m.G3
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, l6+97427, g)
	a = m.M
	kx = 0
aS:
	aA = kx
	aB = 1
	aC = 0
	aD = E
j:
	ky = 0
	t = aA
	u = ky
	v = ky
	w = aB
	x = aC
	D = aD
h:
	kz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if t == 0 {
		goto k
	}
	kB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kB {
		goto k
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kC
	if kC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	kD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kD {
		goto l
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kE
	if kE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	kF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kF {
		goto m
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kG
	if kG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	aT = 1
	if x == 0 {
		h = aT
		i = w
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kH {
		h = aT
		i = w
		goto b
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kI
	if kI != 0 {
		h = aT
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = aT
	i = w
	goto b
f:
	kJ = 1
	h = kJ
	i = kJ
	goto b
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cI {
		goto z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ
	if cJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cK = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = md
	me = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = me
	cL = 1
	X = Fn10023(m, g+64, 2)
	a = m.M
	if X != 0 {
		goto aU
	}
	h = cL
	i = 3
	goto b
aO:
	lY = m.Env.PyObject_GetAttr(m, E, al)
	a = m.M
	bg = lY
	goto aP
u:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[76])))
	mc = m.Env.PyDict_SetItem(m, mb, al, W)
	a = m.M
	if mc < 0 {
		kx = W
		goto aS
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	cH = bf + 4
	if cH != 12 {
		bf = cH
		goto aN
	}
	goto aT
w:
	cE = 0
	aP = bh
	bj = cD
	bk = cE
	bl = cE
	goto x
v:
	cD = 0
	goto w
aR:
	l5 = m.Env.PyImport_GetModule(m, bi)
	a = m.M
	aP = l5
	bj = am
	bk = aO
	bl = bi
	goto x
aU:
	bm = 0
	cM = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[76])))
	mg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[101])))
	mh = m.Env.PyDict_SetItem(m, mf, mg, X)
	a = m.M
	if bm <= mh {
		goto aV
	}
	c = 3
	d = bm
	e = X
a:
	j = 0
	k = c
	l = d
	n = e
c:
	kw = 0
	t = kw
	u = j
	v = kw
	w = k
	x = l
	D = n
	goto h
aV:
	cN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	bn = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[99])))
	mj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[102])))
	mk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	b = Fn10024(m, mi, mj, mk)
	a = m.M
	if b == 0 {
		h = cL
		i = 7
		goto b
	}
	cP = 26
	an = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[76])))
	mo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[105])))
	F = Fn10025(m, an+872000, 1, ml, mm, mn, mo)
	a = m.M
	if F == 0 {
		c = cP
		d = bm
		e = b
		goto a
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	mq = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bo
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
aW:
	cR = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[107])))
	mt = Fn10026(m, b, ms, F)
	a = m.M
	if mt < cR {
		p = F
		q = cR
		r = cP
		s = b
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	bp = 0
	bq = 33
	ao = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[108])))
	mv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	mx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	Y = Fn10025(m, ao+872016, bp, mu, mv, mw, mx)
	a = m.M
	if Y == bp {
		A = bp
		B = bq
		C = b
		goto e
	}
	my = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Y
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cU
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[110])))
	I = Fn10027(m, mA, g+68, -2147483647)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if I == 0 {
		A = cU
		B = bq
		C = b
		goto e
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = m.G9
	mD = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[111])))
	if mB != mC {
		goto aX
	}
	mE = m.Env.PyDict_SetItem(m, b, cX, I)
	a = m.M
	cY = mE
aY:
	cZ = 0
	if cY < cZ {
		p = I
		q = cZ
		r = bq
		s = b
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	br = 0
	bs = 37
	ap = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[112])))
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[76])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[113])))
	Z = Fn10025(m, ap+872032, br, mG, mH, mI, mJ)
	a = m.M
	if Z == br {
		A = br
		B = bs
		C = b
		goto e
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = Z
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c2
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[110])))
	J = Fn10027(m, mM, g+68, -2147483647)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	if J == 0 {
		A = c2
		B = bs
		C = b
		goto e
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mO = m.G9
	mP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[114])))
	if mN != mO {
		goto aZ
	}
	mQ = m.Env.PyDict_SetItem(m, b, c5, J)
	a = m.M
	c6 = mQ
a0:
	c7 = 0
	if c6 < c7 {
		p = J
		q = c7
		r = bs
		s = b
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto G
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	bt = 0
	bu = 41
	aq = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[115])))
	mT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	mV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[116])))
	aa = Fn10025(m, aq+872048, bt, mS, mT, mU, mV)
	a = m.M
	if aa == bt {
		A = bt
		B = bu
		C = b
		goto e
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aa
	da = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = da
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[110])))
	K = Fn10027(m, mY, g+68, -2147483647)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	if K == 0 {
		A = da
		B = bu
		C = b
		goto e
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = m.G9
	m1 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[117])))
	if mZ != m0 {
		goto a1
	}
	m2 = m.Env.PyDict_SetItem(m, b, dd, K)
	a = m.M
	de = m2
a2:
	df = 0
	if de < df {
		p = K
		q = df
		r = bu
		s = b
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bv = 0
	bw = 45
	ar = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[118])))
	m5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[76])))
	m7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[119])))
	ab = Fn10025(m, ar+872064, bv, m4, m5, m6, m7)
	a = m.M
	if ab == bv {
		A = bv
		B = bw
		C = b
		goto e
	}
	m8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ab
	di = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = di
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[110])))
	L = Fn10027(m, na, g+68, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if L == 0 {
		A = di
		B = bw
		C = b
		goto e
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nc = m.G9
	nd = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[120])))
	if nb != nc {
		goto a3
	}
	ne = m.Env.PyDict_SetItem(m, b, dl, L)
	a = m.M
	dm = ne
a4:
	dn = 0
	if dm < dn {
		p = L
		q = dn
		r = bw
		s = b
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto K
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bx = 0
	by = 49
	as = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	nh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[102])))
	ni = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[122])))
	ac = Fn10025(m, as+872080, bx, ng, nh, ni, nj)
	a = m.M
	if ac == bx {
		A = bx
		B = by
		C = b
		goto e
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ac
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = dq
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[110])))
	N = Fn10027(m, nm, g+68, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
L:
	if N == 0 {
		A = dq
		B = by
		C = b
		goto e
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	no = m.G9
	np = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[123])))
	if nn != no {
		goto a5
	}
	nq = m.Env.PyDict_SetItem(m, b, dt, N)
	a = m.M
	du = nq
a6:
	dv = 0
	if du < dv {
		p = N
		q = dv
		r = by
		s = b
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G9
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[124])))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[125])))
	if ns != nt {
		goto a7
	}
	nu = m.Env.PyDict_SetItem(m, b, dA, dz)
	a = m.M
	dB = nu
a8:
	dC = 0
	if dC <= dB {
		goto a9
	}
	c = 54
	d = dC
	e = b
	goto a
e:
	j = A
	k = B
	l = 0
	n = C
	goto c
N:
	bF = 0
	t = bF
	u = bF
	v = aQ
	w = kv
	x = bF
	D = b
	goto h
d:
	ku = 0
	t = p
	u = q
	v = ku
	w = r
	x = ku
	D = s
	goto h
aX:
	mF = m.Env.PyObject_SetItem(m, b, cX, I)
	a = m.M
	cY = mF
	goto aY
aZ:
	mR = m.Env.PyObject_SetItem(m, b, c5, J)
	a = m.M
	c6 = mR
	goto a0
a1:
	m3 = m.Env.PyObject_SetItem(m, b, dd, K)
	a = m.M
	de = m3
	goto a2
a3:
	nf = m.Env.PyObject_SetItem(m, b, dl, L)
	a = m.M
	dm = nf
	goto a4
a5:
	nr = m.Env.PyObject_SetItem(m, b, dt, N)
	a = m.M
	du = nr
	goto a6
a7:
	nv = m.Env.PyObject_SetItem(m, b, dA, dz)
	a = m.M
	dB = nv
	goto a8
a9:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[126])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[127])))
	if nw != nx {
		goto ba
	}
	ny = m.Env.PyDict_SetItem(m, b, dF, dE)
	a = m.M
	dG = ny
bb:
	dH = 0
	if dH <= dG {
		goto bc
	}
	c = 55
	d = dH
	e = b
	goto a
ba:
	nz = m.Env.PyObject_SetItem(m, b, dF, dE)
	a = m.M
	dG = nz
	goto bb
bc:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G9
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[128])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[129])))
	if nA != nB {
		goto bd
	}
	nC = m.Env.PyDict_SetItem(m, b, dK, dJ)
	a = m.M
	dL = nC
be:
	dM = 0
	if dM <= dL {
		goto bf
	}
	c = 57
	d = dM
	e = b
	goto a
bd:
	nD = m.Env.PyObject_SetItem(m, b, dK, dJ)
	a = m.M
	dL = nD
	goto be
bf:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nF = m.G9
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[130])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[131])))
	if nE != nF {
		goto bg
	}
	nG = m.Env.PyDict_SetItem(m, b, dP, dO)
	a = m.M
	dQ = nG
bh:
	dR = 0
	if dR <= dQ {
		goto bi
	}
	c = 58
	d = dR
	e = b
	goto a
bg:
	nH = m.Env.PyObject_SetItem(m, b, dP, dO)
	a = m.M
	dQ = nH
	goto bh
bi:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nJ = m.G9
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[132])))
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[133])))
	if nI != nJ {
		goto bj
	}
	nK = m.Env.PyDict_SetItem(m, b, dU, dT)
	a = m.M
	dV = nK
bk:
	dW = 0
	if dW <= dV {
		goto bl
	}
	c = 62
	d = dW
	e = b
	goto a
bj:
	nL = m.Env.PyObject_SetItem(m, b, dU, dT)
	a = m.M
	dV = nL
	goto bk
bl:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[134])))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[135])))
	if nM != nN {
		goto bm
	}
	nO = m.Env.PyDict_SetItem(m, b, dZ, dY)
	a = m.M
	d0 = nO
bn:
	d1 = 0
	if d1 <= d0 {
		goto bo
	}
	c = 63
	d = d1
	e = b
	goto a
bm:
	nP = m.Env.PyObject_SetItem(m, b, dZ, dY)
	a = m.M
	d0 = nP
	goto bn
bo:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[136])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[137])))
	if nQ != nR {
		goto bp
	}
	nS = m.Env.PyDict_SetItem(m, b, d4, d3)
	a = m.M
	d5 = nS
bq:
	d6 = 0
	if d6 <= d5 {
		goto br
	}
	c = 64
	d = d6
	e = b
	goto a
bp:
	nT = m.Env.PyObject_SetItem(m, b, d4, d3)
	a = m.M
	d5 = nT
	goto bq
br:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[138])))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[139])))
	if nU != nV {
		goto bs
	}
	nW = m.Env.PyDict_SetItem(m, b, d9, d8)
	a = m.M
	ea = nW
bt:
	eb = 0
	if eb <= ea {
		goto bu
	}
	c = 66
	d = eb
	e = b
	goto a
bs:
	nX = m.Env.PyObject_SetItem(m, b, d9, d8)
	a = m.M
	ea = nX
	goto bt
bu:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[140])))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[141])))
	if nY != nZ {
		goto bv
	}
	n0 = m.Env.PyDict_SetItem(m, b, ee, ed)
	a = m.M
	ef = n0
bw:
	eg = 0
	if eg <= ef {
		goto bx
	}
	c = 68
	d = eg
	e = b
	goto a
bv:
	n1 = m.Env.PyObject_SetItem(m, b, ee, ed)
	a = m.M
	ef = n1
	goto bw
bx:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n3 = m.G9
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[142])))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[143])))
	if n2 != n3 {
		goto by
	}
	n4 = m.Env.PyDict_SetItem(m, b, ej, ei)
	a = m.M
	ek = n4
bz:
	el = 0
	if el <= ek {
		goto bA
	}
	c = 69
	d = el
	e = b
	goto a
by:
	n5 = m.Env.PyObject_SetItem(m, b, ej, ei)
	a = m.M
	ek = n5
	goto bz
bA:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n7 = m.G9
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[144])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[145])))
	if n6 != n7 {
		goto bB
	}
	n8 = m.Env.PyDict_SetItem(m, b, eo, en)
	a = m.M
	ep = n8
bC:
	eq = 0
	if eq <= ep {
		goto bD
	}
	c = 70
	d = eq
	e = b
	goto a
bB:
	n9 = m.Env.PyObject_SetItem(m, b, eo, en)
	a = m.M
	ep = n9
	goto bC
bD:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ob = m.G9
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[146])))
	et = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[147])))
	if oa != ob {
		goto bE
	}
	oc = m.Env.PyDict_SetItem(m, b, et, es)
	a = m.M
	eu = oc
bF:
	ev = 0
	if ev <= eu {
		goto bG
	}
	c = 71
	d = ev
	e = b
	goto a
bE:
	od = m.Env.PyObject_SetItem(m, b, et, es)
	a = m.M
	eu = od
	goto bF
bG:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	of = m.G9
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[148])))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[149])))
	if oe != of {
		goto bH
	}
	og = m.Env.PyDict_SetItem(m, b, ey, ex)
	a = m.M
	ez = og
bI:
	eA = 0
	if eA <= ez {
		goto bJ
	}
	c = 73
	d = eA
	e = b
	goto a
bH:
	oh = m.Env.PyObject_SetItem(m, b, ey, ex)
	a = m.M
	ez = oh
	goto bI
bJ:
	oi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oj = m.G9
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[150])))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[151])))
	if oi != oj {
		goto bK
	}
	ok = m.Env.PyDict_SetItem(m, b, eD, eC)
	a = m.M
	eE = ok
bL:
	eF = 0
	if eF <= eE {
		goto bM
	}
	c = 75
	d = eF
	e = b
	goto a
bK:
	ol = m.Env.PyObject_SetItem(m, b, eD, eC)
	a = m.M
	eE = ol
	goto bL
bM:
	om = *(*int32)(unsafe.Add(a, uint32(b)+4))
	on = m.G9
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[152])))
	eI = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[153])))
	if om != on {
		goto bN
	}
	oo = m.Env.PyDict_SetItem(m, b, eI, eH)
	a = m.M
	eJ = oo
bO:
	eK = 0
	if eK <= eJ {
		goto bP
	}
	c = 78
	d = eK
	e = b
	goto a
bN:
	op = m.Env.PyObject_SetItem(m, b, eI, eH)
	a = m.M
	eJ = op
	goto bO
bP:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	or = m.G9
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[154])))
	eN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[155])))
	if oq != or {
		goto bQ
	}
	os = m.Env.PyDict_SetItem(m, b, eN, eM)
	a = m.M
	eO = os
bR:
	eP = 0
	if eP <= eO {
		goto bS
	}
	c = 80
	d = eP
	e = b
	goto a
bQ:
	ot = m.Env.PyObject_SetItem(m, b, eN, eM)
	a = m.M
	eO = ot
	goto bR
bS:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ov = m.G9
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[156])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[157])))
	if ou != ov {
		goto bT
	}
	ow = m.Env.PyDict_SetItem(m, b, eS, eR)
	a = m.M
	eT = ow
bU:
	eU = 0
	if eU <= eT {
		goto bV
	}
	c = 82
	d = eU
	e = b
	goto a
bT:
	ox = m.Env.PyObject_SetItem(m, b, eS, eR)
	a = m.M
	eT = ox
	goto bU
bV:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[158])))
	eX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[159])))
	if oy != oz {
		goto bW
	}
	oA = m.Env.PyDict_SetItem(m, b, eX, eW)
	a = m.M
	eY = oA
bX:
	eZ = 0
	if eZ <= eY {
		goto bY
	}
	c = 83
	d = eZ
	e = b
	goto a
bW:
	oB = m.Env.PyObject_SetItem(m, b, eX, eW)
	a = m.M
	eY = oB
	goto bX
bY:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oD = m.G9
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[160])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[161])))
	if oC != oD {
		goto bZ
	}
	oE = m.Env.PyDict_SetItem(m, b, e2, e1)
	a = m.M
	e3 = oE
b0:
	e4 = 0
	if e4 <= e3 {
		goto b1
	}
	c = 84
	d = e4
	e = b
	goto a
bZ:
	oF = m.Env.PyObject_SetItem(m, b, e2, e1)
	a = m.M
	e3 = oF
	goto b0
b1:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oH = m.G9
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[162])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[163])))
	if oG != oH {
		goto b2
	}
	oI = m.Env.PyDict_SetItem(m, b, e7, e6)
	a = m.M
	e8 = oI
b3:
	e9 = 0
	if e9 <= e8 {
		goto b4
	}
	c = 86
	d = e9
	e = b
	goto a
b2:
	oJ = m.Env.PyObject_SetItem(m, b, e7, e6)
	a = m.M
	e8 = oJ
	goto b3
b4:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oL = m.G9
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[164])))
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[165])))
	if oK != oL {
		goto b5
	}
	oM = m.Env.PyDict_SetItem(m, b, fc, fb)
	a = m.M
	fd = oM
b6:
	fe = 0
	if fe <= fd {
		goto b7
	}
	c = 88
	d = fe
	e = b
	goto a
b5:
	oN = m.Env.PyObject_SetItem(m, b, fc, fb)
	a = m.M
	fd = oN
	goto b6
b7:
	oO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oP = m.G9
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[166])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[167])))
	if oO != oP {
		goto b8
	}
	oQ = m.Env.PyDict_SetItem(m, b, fh, fg)
	a = m.M
	fi = oQ
b9:
	fj = 0
	if fj <= fi {
		goto ca
	}
	c = 90
	d = fj
	e = b
	goto a
b8:
	oR = m.Env.PyObject_SetItem(m, b, fh, fg)
	a = m.M
	fi = oR
	goto b9
ca:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oT = m.G9
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[168])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[169])))
	if oS != oT {
		goto cb
	}
	oU = m.Env.PyDict_SetItem(m, b, fm, fl)
	a = m.M
	fn = oU
cc:
	fo = 0
	if fo <= fn {
		goto cd
	}
	c = 94
	d = fo
	e = b
	goto a
cb:
	oV = m.Env.PyObject_SetItem(m, b, fm, fl)
	a = m.M
	fn = oV
	goto cc
cd:
	oW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oX = m.G9
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[170])))
	fr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[171])))
	if oW != oX {
		goto ce
	}
	oY = m.Env.PyDict_SetItem(m, b, fr, fq)
	a = m.M
	fs = oY
cf:
	ft = 0
	if ft <= fs {
		goto cg
	}
	c = 96
	d = ft
	e = b
	goto a
ce:
	oZ = m.Env.PyObject_SetItem(m, b, fr, fq)
	a = m.M
	fs = oZ
	goto cf
cg:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o1 = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[172])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[173])))
	if o0 != o1 {
		goto ch
	}
	o2 = m.Env.PyDict_SetItem(m, b, fw, fv)
	a = m.M
	fx = o2
ci:
	fy = 0
	if fy <= fx {
		goto cj
	}
	c = 98
	d = fy
	e = b
	goto a
ch:
	o3 = m.Env.PyObject_SetItem(m, b, fw, fv)
	a = m.M
	fx = o3
	goto ci
cj:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o5 = m.G9
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[174])))
	fB = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[175])))
	if o4 != o5 {
		goto ck
	}
	o6 = m.Env.PyDict_SetItem(m, b, fB, fA)
	a = m.M
	fC = o6
cl:
	fD = 0
	if fD <= fC {
		goto cm
	}
	c = 100
	d = fD
	e = b
	goto a
ck:
	o7 = m.Env.PyObject_SetItem(m, b, fB, fA)
	a = m.M
	fC = o7
	goto cl
cm:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o9 = m.G9
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[176])))
	fG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[177])))
	if o8 != o9 {
		goto cn
	}
	pa = m.Env.PyDict_SetItem(m, b, fG, fF)
	a = m.M
	fH = pa
co:
	fI = 0
	if fI <= fH {
		goto cp
	}
	c = 102
	d = fI
	e = b
	goto a
cn:
	pb = m.Env.PyObject_SetItem(m, b, fG, fF)
	a = m.M
	fH = pb
	goto co
cp:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pd = m.G9
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[178])))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[179])))
	if pc != pd {
		goto cq
	}
	pe = m.Env.PyDict_SetItem(m, b, fL, fK)
	a = m.M
	fM = pe
cr:
	fN = 0
	if fN <= fM {
		goto cs
	}
	c = 104
	d = fN
	e = b
	goto a
cq:
	pf = m.Env.PyObject_SetItem(m, b, fL, fK)
	a = m.M
	fM = pf
	goto cr
cs:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ph = m.G9
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[180])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[181])))
	if pg != ph {
		goto ct
	}
	pi = m.Env.PyDict_SetItem(m, b, fQ, fP)
	a = m.M
	fR = pi
cu:
	fS = 0
	if fS <= fR {
		goto cv
	}
	c = 106
	d = fS
	e = b
	goto a
ct:
	pj = m.Env.PyObject_SetItem(m, b, fQ, fP)
	a = m.M
	fR = pj
	goto cu
cv:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pl = m.G9
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[182])))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[183])))
	if pk != pl {
		goto cw
	}
	pm = m.Env.PyDict_SetItem(m, b, fV, fU)
	a = m.M
	fW = pm
cx:
	fX = 0
	if fX <= fW {
		goto cy
	}
	c = 108
	d = fX
	e = b
	goto a
cw:
	pn = m.Env.PyObject_SetItem(m, b, fV, fU)
	a = m.M
	fW = pn
	goto cx
cy:
	po = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pp = m.G9
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[184])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[185])))
	if po != pp {
		goto cz
	}
	pq = m.Env.PyDict_SetItem(m, b, f0, fZ)
	a = m.M
	f1 = pq
cA:
	f2 = 0
	if f2 <= f1 {
		goto cB
	}
	c = 111
	d = f2
	e = b
	goto a
cz:
	pr = m.Env.PyObject_SetItem(m, b, f0, fZ)
	a = m.M
	f1 = pr
	goto cA
cB:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pt = m.G9
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[186])))
	f5 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[187])))
	if ps != pt {
		goto cC
	}
	pu = m.Env.PyDict_SetItem(m, b, f5, f4)
	a = m.M
	f6 = pu
cD:
	f7 = 0
	if f7 <= f6 {
		goto cE
	}
	c = 113
	d = f7
	e = b
	goto a
cC:
	pv = m.Env.PyObject_SetItem(m, b, f5, f4)
	a = m.M
	f6 = pv
	goto cD
cE:
	pw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	px = m.G9
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[188])))
	ga = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[189])))
	if pw != px {
		goto cF
	}
	py = m.Env.PyDict_SetItem(m, b, ga, f9)
	a = m.M
	gb = py
cG:
	gc = 0
	if gc <= gb {
		goto cH
	}
	c = 114
	d = gc
	e = b
	goto a
cF:
	pz = m.Env.PyObject_SetItem(m, b, ga, f9)
	a = m.M
	gb = pz
	goto cG
cH:
	pA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = m.G9
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[190])))
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[191])))
	if pA != pB {
		goto cI
	}
	pC = m.Env.PyDict_SetItem(m, b, gf, ge)
	a = m.M
	gg = pC
cJ:
	gh = 0
	if gh <= gg {
		goto cK
	}
	c = 116
	d = gh
	e = b
	goto a
cI:
	pD = m.Env.PyObject_SetItem(m, b, gf, ge)
	a = m.M
	gg = pD
	goto cJ
cK:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pF = m.G9
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[192])))
	gk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[193])))
	if pE != pF {
		goto cL
	}
	pG = m.Env.PyDict_SetItem(m, b, gk, gj)
	a = m.M
	gl = pG
cM:
	gm = 0
	if gm <= gl {
		goto cN
	}
	c = 118
	d = gm
	e = b
	goto a
cL:
	pH = m.Env.PyObject_SetItem(m, b, gk, gj)
	a = m.M
	gl = pH
	goto cM
cN:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pJ = m.G9
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[194])))
	gq = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[195])))
	if pI != pJ {
		goto cO
	}
	pK = m.Env.PyDict_SetItem(m, b, gq, gp)
	a = m.M
	gr = pK
cP:
	bz = 0
	if bz <= gr {
		goto cQ
	}
	c = 120
	d = bz
	e = b
	goto a
cO:
	pL = m.Env.PyObject_SetItem(m, b, gq, gp)
	a = m.M
	gr = pL
	goto cP
cQ:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[195])))
	gs = m.Env.PyObject_GetItem(m, b, pN)
	a = m.M
	if gs != 0 {
		O = gs
		goto O
	}
	pO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[195])))
	gt = Fn10028(m, pP)
	a = m.M
	if gt != 0 {
		O = gt
		goto O
	}
	c = 122
	d = bz
	e = b
	goto a
O:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pR = m.G9
	pS = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[196])))
	if pQ != pR {
		goto cR
	}
	pT = m.Env.PyDict_SetItem(m, b, gu, O)
	a = m.M
	gv = pT
cS:
	gw = 0
	if gw <= gv {
		goto cT
	}
	aA = O
	aB = 122
	aC = gw
	aD = b
	goto j
cR:
	pU = m.Env.PyObject_SetItem(m, b, gu, O)
	a = m.M
	gv = pU
	goto cS
cT:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto P
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pW = m.G9
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[197])))
	gB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[198])))
	if pV != pW {
		goto cU
	}
	pX = m.Env.PyDict_SetItem(m, b, gB, gA)
	a = m.M
	gC = pX
cV:
	bA = 0
	if bA <= gC {
		goto cW
	}
	c = 123
	d = bA
	e = b
	goto a
cU:
	pY = m.Env.PyObject_SetItem(m, b, gB, gA)
	a = m.M
	gC = pY
	goto cV
cW:
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[198])))
	gD = m.Env.PyObject_GetItem(m, b, p0)
	a = m.M
	if gD != 0 {
		P = gD
		goto Q
	}
	p1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[198])))
	gE = Fn10028(m, p2)
	a = m.M
	if gE != 0 {
		P = gE
		goto Q
	}
	c = 125
	d = bA
	e = b
	goto a
Q:
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p4 = m.G9
	p5 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[199])))
	if p3 != p4 {
		goto cX
	}
	p6 = m.Env.PyDict_SetItem(m, b, gF, P)
	a = m.M
	gG = p6
cY:
	gH = 0
	if gH <= gG {
		goto cZ
	}
	aA = P
	aB = 125
	aC = gH
	aD = b
	goto j
cX:
	p7 = m.Env.PyObject_SetItem(m, b, gF, P)
	a = m.M
	gG = p7
	goto cY
cZ:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gI {
		goto R
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gJ
	if gJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p9 = m.G9
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[200])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[201])))
	if p8 != p9 {
		goto c0
	}
	qa = m.Env.PyDict_SetItem(m, b, gM, gL)
	a = m.M
	gN = qa
c1:
	gO = 0
	if gO <= gN {
		goto c2
	}
	c = 126
	d = gO
	e = b
	goto a
c0:
	qb = m.Env.PyObject_SetItem(m, b, gM, gL)
	a = m.M
	gN = qb
	goto c1
c2:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qd = m.G9
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[202])))
	gR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[203])))
	if qc != qd {
		goto c3
	}
	qe = m.Env.PyDict_SetItem(m, b, gR, gQ)
	a = m.M
	gS = qe
c4:
	bB = 0
	if bB <= gS {
		goto c5
	}
	c = 128
	d = bB
	e = b
	goto a
c3:
	qf = m.Env.PyObject_SetItem(m, b, gR, gQ)
	a = m.M
	gS = qf
	goto c4
c5:
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[203])))
	gT = m.Env.PyObject_GetItem(m, b, qh)
	a = m.M
	if gT != 0 {
		Q = gT
		goto S
	}
	qi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[203])))
	gU = Fn10028(m, qj)
	a = m.M
	if gU != 0 {
		Q = gU
		goto S
	}
	c = 130
	d = bB
	e = b
	goto a
S:
	qk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ql = m.G9
	qm = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[204])))
	if qk != ql {
		goto c6
	}
	qn = m.Env.PyDict_SetItem(m, b, gV, Q)
	a = m.M
	gW = qn
c7:
	gX = 0
	if gX <= gW {
		goto c8
	}
	aA = Q
	aB = 130
	aC = gX
	aD = b
	goto j
c6:
	qo = m.Env.PyObject_SetItem(m, b, gV, Q)
	a = m.M
	gW = qo
	goto c7
c8:
	gY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	qp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qq = m.G9
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[205])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[206])))
	if qp != qq {
		goto c9
	}
	qr = m.Env.PyDict_SetItem(m, b, g2, g1)
	a = m.M
	g3 = qr
da:
	g4 = 0
	if g4 <= g3 {
		goto db
	}
	c = 131
	d = g4
	e = b
	goto a
c9:
	qs = m.Env.PyObject_SetItem(m, b, g2, g1)
	a = m.M
	g3 = qs
	goto da
db:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qu = m.G9
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[207])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[208])))
	if qt != qu {
		goto dc
	}
	qv = m.Env.PyDict_SetItem(m, b, g7, g6)
	a = m.M
	g8 = qv
dd:
	g9 = 0
	if g9 <= g8 {
		goto de
	}
	c = 133
	d = g9
	e = b
	goto a
dc:
	qw = m.Env.PyObject_SetItem(m, b, g7, g6)
	a = m.M
	g8 = qw
	goto dd
de:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qy = m.G9
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[209])))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[210])))
	if qx != qy {
		goto df
	}
	qz = m.Env.PyDict_SetItem(m, b, hc, hb)
	a = m.M
	hd = qz
dg:
	he = 0
	if he <= hd {
		goto dh
	}
	c = 135
	d = he
	e = b
	goto a
df:
	qA = m.Env.PyObject_SetItem(m, b, hc, hb)
	a = m.M
	hd = qA
	goto dg
dh:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qC = m.G9
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[211])))
	hh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[212])))
	if qB != qC {
		goto di
	}
	qD = m.Env.PyDict_SetItem(m, b, hh, hg)
	a = m.M
	hi = qD
dj:
	bC = 0
	if bC <= hi {
		goto dk
	}
	c = 137
	d = bC
	e = b
	goto a
di:
	qE = m.Env.PyObject_SetItem(m, b, hh, hg)
	a = m.M
	hi = qE
	goto dj
dk:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[212])))
	hj = m.Env.PyObject_GetItem(m, b, qG)
	a = m.M
	if hj != 0 {
		R = hj
		goto U
	}
	qH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[212])))
	hk = Fn10028(m, qI)
	a = m.M
	if hk != 0 {
		R = hk
		goto U
	}
	c = 139
	d = bC
	e = b
	goto a
U:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qK = m.G9
	qL = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[213])))
	if qJ != qK {
		goto dl
	}
	qM = m.Env.PyDict_SetItem(m, b, hl, R)
	a = m.M
	hm = qM
dm:
	hn = 0
	if hn <= hm {
		goto dn
	}
	aA = R
	aB = 139
	aC = hn
	aD = b
	goto j
dl:
	qN = m.Env.PyObject_SetItem(m, b, hl, R)
	a = m.M
	hm = qN
	goto dm
dn:
	ho = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ho {
		goto V
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hp
	if hp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qP = m.G9
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[214])))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[215])))
	if qO != qP {
		goto do
	}
	qQ = m.Env.PyDict_SetItem(m, b, hs, hr)
	a = m.M
	ht = qQ
dp:
	hu = 0
	if hu <= ht {
		goto dq
	}
	c = 140
	d = hu
	e = b
	goto a
do:
	qR = m.Env.PyObject_SetItem(m, b, hs, hr)
	a = m.M
	ht = qR
	goto dp
dq:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qT = m.G9
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[216])))
	hx = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[217])))
	if qS != qT {
		goto dr
	}
	qU = m.Env.PyDict_SetItem(m, b, hx, hw)
	a = m.M
	hy = qU
ds:
	hz = 0
	if hz <= hy {
		goto dt
	}
	c = 141
	d = hz
	e = b
	goto a
dr:
	qV = m.Env.PyObject_SetItem(m, b, hx, hw)
	a = m.M
	hy = qV
	goto ds
dt:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qX = m.G9
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[218])))
	hC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[219])))
	if qW != qX {
		goto du
	}
	qY = m.Env.PyDict_SetItem(m, b, hC, hB)
	a = m.M
	hD = qY
dv:
	hE = 0
	if hE <= hD {
		goto dw
	}
	c = 143
	d = hE
	e = b
	goto a
du:
	qZ = m.Env.PyObject_SetItem(m, b, hC, hB)
	a = m.M
	hD = qZ
	goto dv
dw:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q1 = m.G9
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[220])))
	hH = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[221])))
	if q0 != q1 {
		goto dx
	}
	q2 = m.Env.PyDict_SetItem(m, b, hH, hG)
	a = m.M
	hI = q2
dy:
	hJ = 0
	if hJ <= hI {
		goto dz
	}
	c = 145
	d = hJ
	e = b
	goto a
dx:
	q3 = m.Env.PyObject_SetItem(m, b, hH, hG)
	a = m.M
	hI = q3
	goto dy
dz:
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q5 = m.G9
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[222])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[223])))
	if q4 != q5 {
		goto dA
	}
	q6 = m.Env.PyDict_SetItem(m, b, hM, hL)
	a = m.M
	hN = q6
dB:
	hO = 0
	if hO <= hN {
		goto dC
	}
	c = 147
	d = hO
	e = b
	goto a
dA:
	q7 = m.Env.PyObject_SetItem(m, b, hM, hL)
	a = m.M
	hN = q7
	goto dB
dC:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q9 = m.G9
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[224])))
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[225])))
	if q8 != q9 {
		goto dD
	}
	ra = m.Env.PyDict_SetItem(m, b, hR, hQ)
	a = m.M
	hS = ra
dE:
	hT = 0
	if hT <= hS {
		goto dF
	}
	c = 149
	d = hT
	e = b
	goto a
dD:
	rb = m.Env.PyObject_SetItem(m, b, hR, hQ)
	a = m.M
	hS = rb
	goto dE
dF:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rd = m.G9
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[226])))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[227])))
	if rc != rd {
		goto dG
	}
	re = m.Env.PyDict_SetItem(m, b, hW, hV)
	a = m.M
	hX = re
dH:
	hY = 0
	if hY <= hX {
		goto dI
	}
	c = 152
	d = hY
	e = b
	goto a
dG:
	rf = m.Env.PyObject_SetItem(m, b, hW, hV)
	a = m.M
	hX = rf
	goto dH
dI:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rh = m.G9
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[228])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[229])))
	if rg != rh {
		goto dJ
	}
	ri = m.Env.PyDict_SetItem(m, b, h1, h0)
	a = m.M
	h2 = ri
dK:
	h3 = 0
	if h3 <= h2 {
		goto dL
	}
	c = 156
	d = h3
	e = b
	goto a
dJ:
	rj = m.Env.PyObject_SetItem(m, b, h1, h0)
	a = m.M
	h2 = rj
	goto dK
dL:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rl = m.G9
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[230])))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[231])))
	if rk != rl {
		goto dM
	}
	rm = m.Env.PyDict_SetItem(m, b, h6, h5)
	a = m.M
	h7 = rm
dN:
	h8 = 0
	if h8 <= h7 {
		goto dO
	}
	c = 162
	d = h8
	e = b
	goto a
dM:
	rn = m.Env.PyObject_SetItem(m, b, h6, h5)
	a = m.M
	h7 = rn
	goto dN
dO:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rp = m.G9
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[232])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[233])))
	if ro != rp {
		goto dP
	}
	rq = m.Env.PyDict_SetItem(m, b, ib, ia)
	a = m.M
	ic = rq
dQ:
	id = 0
	if id <= ic {
		goto dR
	}
	c = 164
	d = id
	e = b
	goto a
dP:
	rr = m.Env.PyObject_SetItem(m, b, ib, ia)
	a = m.M
	ic = rr
	goto dQ
dR:
	rs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rt = m.G9
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[234])))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[235])))
	if rs != rt {
		goto dS
	}
	ru = m.Env.PyDict_SetItem(m, b, ih, ig)
	a = m.M
	ii = ru
dT:
	ij = 0
	if ij <= ii {
		goto dU
	}
	c = 166
	d = ij
	e = b
	goto a
dS:
	rv = m.Env.PyObject_SetItem(m, b, ih, ig)
	a = m.M
	ii = rv
	goto dT
dU:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rx = m.G9
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[236])))
	im = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[237])))
	if rw != rx {
		goto dV
	}
	ry = m.Env.PyDict_SetItem(m, b, im, il)
	a = m.M
	in = ry
dW:
	io = 0
	if io <= in {
		goto dX
	}
	c = 168
	d = io
	e = b
	goto a
dV:
	rz = m.Env.PyObject_SetItem(m, b, im, il)
	a = m.M
	in = rz
	goto dW
dX:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rB = m.G9
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[238])))
	ir = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[239])))
	if rA != rB {
		goto dY
	}
	rC = m.Env.PyDict_SetItem(m, b, ir, iq)
	a = m.M
	is = rC
dZ:
	it = 0
	if it <= is {
		goto d0
	}
	c = 170
	d = it
	e = b
	goto a
dY:
	rD = m.Env.PyObject_SetItem(m, b, ir, iq)
	a = m.M
	is = rD
	goto dZ
d0:
	rE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rF = m.G9
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[240])))
	iw = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[241])))
	if rE != rF {
		goto d1
	}
	rG = m.Env.PyDict_SetItem(m, b, iw, iv)
	a = m.M
	ix = rG
d2:
	iy = 0
	if iy <= ix {
		goto d3
	}
	j = iy
	k = 172
	l = 0
	n = b
	goto c
d1:
	rH = m.Env.PyObject_SetItem(m, b, iw, iv)
	a = m.M
	ix = rH
	goto d2
d3:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rJ = m.G9
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[242])))
	iB = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[243])))
	if rI != rJ {
		goto d4
	}
	rK = m.Env.PyDict_SetItem(m, b, iB, iA)
	a = m.M
	iC = rK
d5:
	iD = 0
	if iD <= iC {
		goto d6
	}
	j = iD
	k = 174
	l = 0
	n = b
	goto c
d4:
	rL = m.Env.PyObject_SetItem(m, b, iB, iA)
	a = m.M
	iC = rL
	goto d5
d6:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rN = m.G9
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[244])))
	iG = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[245])))
	if rM != rN {
		goto d7
	}
	rO = m.Env.PyDict_SetItem(m, b, iG, iF)
	a = m.M
	iH = rO
d8:
	iI = 0
	if iI <= iH {
		goto d9
	}
	j = iI
	k = 176
	l = 0
	n = b
	goto c
d7:
	rP = m.Env.PyObject_SetItem(m, b, iG, iF)
	a = m.M
	iH = rP
	goto d8
d9:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rR = m.G9
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[246])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[247])))
	if rQ != rR {
		goto ea
	}
	rS = m.Env.PyDict_SetItem(m, b, iL, iK)
	a = m.M
	iM = rS
eb:
	iN = 0
	if iN <= iM {
		goto ec
	}
	j = iN
	k = 178
	l = 0
	n = b
	goto c
ea:
	rT = m.Env.PyObject_SetItem(m, b, iL, iK)
	a = m.M
	iM = rT
	goto eb
ec:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rV = m.G9
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[248])))
	iQ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[249])))
	if rU != rV {
		goto ed
	}
	rW = m.Env.PyDict_SetItem(m, b, iQ, iP)
	a = m.M
	iR = rW
ee:
	iS = 0
	if iS <= iR {
		goto ef
	}
	j = iS
	k = 180
	l = 0
	n = b
	goto c
ed:
	rX = m.Env.PyObject_SetItem(m, b, iQ, iP)
	a = m.M
	iR = rX
	goto ee
ef:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rZ = m.G9
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[250])))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[251])))
	if rY != rZ {
		goto eg
	}
	r0 = m.Env.PyDict_SetItem(m, b, iV, iU)
	a = m.M
	iW = r0
eh:
	aQ = 0
	if aQ <= iW {
		goto ei
	}
	kv = 182
	goto N
eg:
	r1 = m.Env.PyObject_SetItem(m, b, iV, iU)
	a = m.M
	iW = r1
	goto eh
ei:
	iX = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[99])))
	r3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[79])))
	y = Fn10029(m, r2, r3, b)
	a = m.M
	if y == 0 {
		kv = 7
		goto N
	}
	r4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	aR = 6
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[96])))
	ad = Fn10028(m, r6)
	a = m.M
	if ad == 0 {
		iY = 0
		t = y
		u = iY
		v = aQ
		w = aR
		x = iY
		D = b
		goto h
	}
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[95])))
	at = Fn10028(m, r8)
	a = m.M
	if at == 0 {
		t = y
		u = ad
		v = aQ
		w = aR
		x = 0
		D = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = at
	au = Fn10027(m, ad, g+68, -2147483647)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iZ {
		goto W
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i0
	if i0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	i1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i1 {
		goto X
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i2
	if i2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if au == 0 {
		kr = y
		ks = aR
		kt = b
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = y
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = i3
	ae = Fn10027(m, au, g+68, -2147483647)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i4 {
		goto Z
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i5
	if i5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Z:
	if ae == 0 {
		p = y
		q = i3
		r = aR
		s = b
		goto d
	}
	i6 = 0
	i7 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[76])))
	sa = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[99])))
	sb = m.Env.PyDict_SetItem(m, r9, sa, ae)
	a = m.M
	if i6 <= sb {
		goto ej
	}
	t = y
	u = i6
	v = ae
	w = 7
	x = 0
	D = b
	goto h
Y:
	p = kr
	q = 0
	r = ks
	s = kt
	goto d
ej:
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto aa
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	ja = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ja {
		goto ab
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jb
	if jb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	jc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jc {
		goto ac
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	if jd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	bD = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	sd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[102])))
	se = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[252])))
	f = Fn10024(m, sc, sd, se)
	a = m.M
	if f == 0 {
		h = 1
		i = 188
		goto b
	}
	je = 196
	av = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[253])))
	sg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[102])))
	sh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[76])))
	si = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[254])))
	S = Fn10025(m, av+872096, 1, sf, sg, sh, si)
	a = m.M
	if S == 0 {
		jf = 0
		j = jf
		k = je
		l = jf
		n = f
		goto c
	}
	sj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	jg = 0
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[107])))
	sm = Fn10026(m, f, sl, S)
	a = m.M
	if sm < jg {
		p = S
		q = jg
		r = je
		s = f
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jh {
		goto ad
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ji
	if ji != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	bE = 0
	jj = 202
	aw = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[255])))
	so = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	sp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	sq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[256])))
	G = Fn10025(m, aw+872112, bE, sn, so, sp, sq)
	a = m.M
	if G == bE {
		A = bE
		B = jj
		C = f
		goto e
	}
	sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	ss = *(*int32)(unsafe.Add(a, uint32(f)+4))
	st = m.G9
	su = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[257])))
	if ss != st {
		goto ek
	}
	sv = m.Env.PyDict_SetItem(m, f, jk, G)
	a = m.M
	jl = sv
el:
	jm = 0
	if jl < jm {
		p = G
		q = jm
		r = jj
		s = f
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jn {
		goto ae
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jo
	if jo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	sx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sy = m.G9
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[258])))
	jr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[259])))
	if sx != sy {
		goto em
	}
	sz = m.Env.PyDict_SetItem(m, f, jr, jq)
	a = m.M
	js = sz
en:
	jt = 0
	if jt <= js {
		goto eo
	}
	j = jt
	k = 205
	l = 0
	n = f
	goto c
ek:
	sw = m.Env.PyObject_SetItem(m, f, jk, G)
	a = m.M
	jl = sw
	goto el
em:
	sA = m.Env.PyObject_SetItem(m, f, jr, jq)
	a = m.M
	js = sA
	goto en
eo:
	sB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sC = m.G9
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[260])))
	jw = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[261])))
	if sB != sC {
		goto ep
	}
	sD = m.Env.PyDict_SetItem(m, f, jw, jv)
	a = m.M
	jx = sD
eq:
	jy = 0
	if jy <= jx {
		goto er
	}
	j = jy
	k = 206
	l = 0
	n = f
	goto c
ep:
	sE = m.Env.PyObject_SetItem(m, f, jw, jv)
	a = m.M
	jx = sE
	goto eq
er:
	sF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sG = m.G9
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[262])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[263])))
	if sF != sG {
		goto es
	}
	sH = m.Env.PyDict_SetItem(m, f, jB, jA)
	a = m.M
	jC = sH
et:
	jD = 0
	if jD <= jC {
		goto eu
	}
	j = jD
	k = 207
	l = 0
	n = f
	goto c
es:
	sI = m.Env.PyObject_SetItem(m, f, jB, jA)
	a = m.M
	jC = sI
	goto et
eu:
	sJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sK = m.G9
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[264])))
	jG = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[265])))
	if sJ != sK {
		goto ev
	}
	sL = m.Env.PyDict_SetItem(m, f, jG, jF)
	a = m.M
	jH = sL
ew:
	jI = 0
	if jI <= jH {
		goto ex
	}
	j = jI
	k = 208
	l = 0
	n = f
	goto c
ev:
	sM = m.Env.PyObject_SetItem(m, f, jG, jF)
	a = m.M
	jH = sM
	goto ew
ex:
	sN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sO = m.G9
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[266])))
	jL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[267])))
	if sN != sO {
		goto ey
	}
	sP = m.Env.PyDict_SetItem(m, f, jL, jK)
	a = m.M
	jM = sP
ez:
	jN = 0
	if jN <= jM {
		goto eA
	}
	j = jN
	k = 209
	l = 0
	n = f
	goto c
ey:
	sQ = m.Env.PyObject_SetItem(m, f, jL, jK)
	a = m.M
	jM = sQ
	goto ez
eA:
	sR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sS = m.G9
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[268])))
	jQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[269])))
	if sR != sS {
		goto eB
	}
	sT = m.Env.PyDict_SetItem(m, f, jQ, jP)
	a = m.M
	jR = sT
eC:
	jS = 0
	if jS <= jR {
		goto eD
	}
	j = jS
	k = 210
	l = 0
	n = f
	goto c
eB:
	sU = m.Env.PyObject_SetItem(m, f, jQ, jP)
	a = m.M
	jR = sU
	goto eC
eD:
	sV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	sW = m.G9
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[270])))
	jV = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[271])))
	if sV != sW {
		goto eE
	}
	sX = m.Env.PyDict_SetItem(m, f, jV, jU)
	a = m.M
	jW = sX
eF:
	jX = 0
	if jX <= jW {
		goto eG
	}
	j = jX
	k = 211
	l = 0
	n = f
	goto c
eE:
	sY = m.Env.PyObject_SetItem(m, f, jV, jU)
	a = m.M
	jW = sY
	goto eF
eG:
	sZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s0 = m.G9
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[272])))
	j0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[273])))
	if sZ != s0 {
		goto eH
	}
	s1 = m.Env.PyDict_SetItem(m, f, j0, jZ)
	a = m.M
	j1 = s1
eI:
	j2 = 0
	if j2 <= j1 {
		goto eJ
	}
	j = j2
	k = 212
	l = 0
	n = f
	goto c
eH:
	s2 = m.Env.PyObject_SetItem(m, f, j0, jZ)
	a = m.M
	j1 = s2
	goto eI
eJ:
	s3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s4 = m.G9
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[274])))
	j5 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[275])))
	if s3 != s4 {
		goto eK
	}
	s5 = m.Env.PyDict_SetItem(m, f, j5, j4)
	a = m.M
	j6 = s5
eL:
	ax = 0
	if ax <= j6 {
		goto eM
	}
	j = ax
	k = 213
	l = 0
	n = f
	goto c
eK:
	s6 = m.Env.PyObject_SetItem(m, f, j5, j4)
	a = m.M
	j6 = s6
	goto eL
eM:
	j7 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[100])))
	s8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[79])))
	z = Fn10029(m, s7, s8, f)
	a = m.M
	if z == 0 {
		j = ax
		k = 188
		l = 0
		n = f
		goto c
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	aS = 187
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[96])))
	af = Fn10028(m, tb)
	a = m.M
	if af == 0 {
		p = z
		q = ax
		r = aS
		s = f
		goto d
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[94])))
	ay = Fn10028(m, td)
	a = m.M
	if ay == 0 {
		t = z
		u = ax
		v = 0
		w = aS
		x = af
		D = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ay
	az = Fn10027(m, af, g+68, -2147483647)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j8 {
		goto af
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j9
	if j9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	ka = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ka {
		goto ag
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kb
	if kb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if az == 0 {
		kr = z
		ks = aS
		kt = f
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = z
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = kc
	ag = Fn10027(m, az, g+68, -2147483647)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kd {
		goto ah
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ke
	if ke != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ah:
	if ag == 0 {
		p = z
		q = kc
		r = aS
		s = f
		goto d
	}
	kf = 0
	kg = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[76])))
	tf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[100])))
	tg = m.Env.PyDict_SetItem(m, te, tf, ag)
	a = m.M
	if !(kf <= tg) {
		t = z
		u = kf
		v = ag
		w = 188
		x = 0
		D = f
		goto h
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kh {
		goto ai
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ki
	if ki != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	kj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	kl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kl {
		goto ak
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = km
	if km != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto f
	}
	kn = 0
	ko = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[76])))
	ti = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[276])))
	tj = m.Env.PyDict_SetItem(m, th, ti, ah)
	a = m.M
	if !(kn <= tj) {
		j = kn
		k = 1
		l = 0
		n = ah
		goto c
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kp {
		goto g
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kq
	if kq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
ap:
	tr = m.Env.PyErr_Occurred(m)
	a = m.M
	if tr != 0 {
		goto g
	}
	ts = m.G1
	tt = m.G3
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	m.Env.PyErr_SetString(m, tu, ts+45573)
	a = m.M
	goto g
ar:
	kU = 0
	goto as
}
