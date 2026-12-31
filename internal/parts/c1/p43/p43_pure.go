//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p42"
	"unsafe"
)

func Fn314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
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
func Fn1287(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, mf, b, az, mg, en, mh, eo, mi, mj, ep, eq, dg, er, es, et int32
	var bL, mk, ml, cO, eu, ev, ew, ex, mm, ey, mn, ez, mo, mp, d, mq int32
	var eA, mr, eB, ms, mt, e, cP, eC, dh, mu, mv, c, eD, eE, di, eF int32
	var dj, mw, mx, cQ, eG, eH, eI, eJ, dk, f, my, eK, mz, eL, mA, mB int32
	var ar, mC, eM, mD, eN, mE, mF, aA, eO, dl, eP, eQ, eR, bb, eS, eT int32
	var eU, eV, eW, eX, mG, mH, mI, mJ, eY, eZ, mK, e0, mL, e1, mM, mN int32
	var O, e2, mO, e3, mP, e4, mQ, mR, X, e5, e6, e7, e8, e9, mS, mT int32
	var mU, mV, Y, fa, fb, fc, fd, mW, fe, ff, fg, fh, fi, fj, fk, mX int32
	var fl, fm, mY, mZ, fn, fo, m0, fp, m1, fq, m2, m3, fr, fs, ft, cR int32
	var m4, m5, N, m6, m7, as, m8, fu, m9, fv, na, nb, T, fw, fx, nc int32
	var fy, nd, fz, ne, nf, bc, ng, nh, dm, dn, fA, fB, fC, fD, bM, do int32
	var fE, fF, dp, fG, fH, fI, fJ, bN, dq, fK, bO, ni, fL, fM, dr, nj int32
	var fN, fO, nk, nl, P, fP, nm, fQ, nn, fR, no, np, Z, fS, fT, fU int32
	var fV, fW, nq, nr, ns, nt, v, fX, fY, fZ, f0, f1, nu, f2, nv, nw int32
	var nx, ny, bP, ds, f3, f4, nz, f5, nA, nB, nC, nD, nE, f6, nF, f7 int32
	var nG, bQ, f8, f9, nH, ga, cS, gb, gc, dt, bR, gd, ge, nI, gf, nJ int32
	var gg, nK, nL, aB, gh, gi, gj, nM, gk, nN, gl, nO, nP, aC, nQ, nR int32
	var gm, aD, gn, gp, nS, gq, nT, gr, nU, nV, gs, gt, gu, gv, y, nW int32
	var gw, nX, gx, nY, nZ, U, n0, gy, n1, gz, n2, n3, aE, cT, cU, gA int32
	var gB, gC, bd, gD, gE, gF, gG, gH, gI, gJ, gK, n4, n5, cV, gL, gM int32
	var gN, gO, gP, n6, gQ, n7, gR, n8, n9, at, be, gS, gT, gU, gV, gW int32
	var gX, oa, gY, ob, gZ, oc, od, Q, oe, g0, of, g1, og, oh, aa, g2 int32
	var du, g3, g4, g5, g6, oi, oj, ok, ol, w, g7, g8, g9, ha, om, hb int32
	var on, oo, op, oq, bS, dv, hc, hd, or, he, os, ot, ou, ov, ow, hf int32
	var ox, hg, oy, bT, hh, hi, oz, hj, dw, cW, hk, hl, hm, hn, oA, oB int32
	var bf, ho, hp, oC, hq, oD, hr, oE, oF, aF, oG, oH, hs, aG, cX, ht int32
	var hu, oI, hv, oJ, hw, oK, oL, hx, hy, hz, hA, bU, hB, cY, hC, hD int32
	var hE, hF, oM, hG, oN, hH, oO, oP, au, hI, oQ, hJ, oR, hK, oS, oT int32
	var aH, hL, hM, z, cZ, c0, c1, c2, hN, hO, hP, hQ, hR, oU, hS, oV int32
	var oW, oX, oY, bV, dx, hT, hU, oZ, hV, o0, o1, o2, o3, o4, hW, o5 int32
	var hX, o6, bW, hY, hZ, o7, h0, c3, h1, h2, h3, bg, o8, o9, r, pa int32
	var h4, pb, h5, pc, pd, R, pe, pf, pg, ph, h6, h7, pi, pj, pk, pl int32
	var h8, h9, ia, pm, pn, av, po, ib, pp, ic, pq, pr, V, id, ie, ps int32
	var ig, pt, ih, pu, pv, bh, pw, px, dy, dz, ii, ij, ik, il, dA, im int32
	var in, bX, c4, io, ip, iq, ir, dB, dC, bY, bZ, py, is, it, b0, pz int32
	var iu, pA, iv, pB, pC, aw, iw, pD, ix, pE, iy, pF, pG, aI, aJ, iz int32
	var iA, iB, iC, iD, pH, iE, pI, iF, pJ, pK, aK, iG, iH, iI, iJ, iK int32
	var iL, iM, pL, iN, pM, iO, pN, pO, aL, iP, pP, pQ, iQ, aM, iR, iS int32
	var pR, iT, pS, iU, pT, pU, iV, iW, iX, iY, c5, iZ, dD, dE, dF, dG int32
	var dH, dI, i0, i1, i2, i3, i4, pV, pW, A, pX, i5, pY, i6, pZ, p0 int32
	var ab, i7, i8, p1, p2, dJ, dK, i9, ja, jb, jc, jd, b1, dL, je, bi int32
	var jf, jg, p3, p4, ax, jh, ji, p5, jj, p6, jk, p7, p8, aN, jl, jm int32
	var p9, qa, bj, jn, jo, jp, jq, jr, js, jt, ju, bk, jv, jw, jx, jy int32
	var qb, qc, dM, jz, jA, b2, jB, b3, qd, jC, jD, dN, qe, jE, qf, jF int32
	var qg, qh, ac, jG, jH, jI, qi, qj, dO, dP, jJ, jK, jL, jM, b4, jN int32
	var dQ, jO, dR, jP, jQ, b5, jR, b6, qk, jS, jT, dS, jU, jV, jW, dT int32
	var dU, dV, bl, bm, dW, dX, dY, dZ, d0, d1, d2, d3, d4, jX, d5, d6 int32
	var d7, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, ql, d8 int32
	var qm, b7, kb, kc, qn, qo, qp, kd, ad, qq, ke, qr, kf, qs, qt, W int32
	var kg, kh, qu, ki, qv, kj, qw, qx, bn, kk, qy, qz, d9, ea, kl, km int32
	var kn, ko, bo, b8, kp, kq, c6, kr, ks, kt, ku, kv, kw, c7, kx, eb int32
	var b9, c8, c9, da, db, ky, ca, qA, kz, dc, kA, kB, dd, aO, aP, aQ int32
	var aR, t, u, s, kC, kD, qB, qC, de, kE, kF, kG, kH, qD, kI, qE int32
	var kJ, qF, qG, ae, qH, kK, qI, kL, qJ, qK, aS, kM, kN, kO, bp, kP int32
	var kQ, kR, kS, kT, kU, qL, kV, qM, kW, qN, qO, S, qP, kX, qQ, kY int32
	var qR, qS, af, kZ, k0, k1, k2, k3, k4, qT, qU, qV, qW, x, ec, ed int32
	var ee, ef, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, qX, lg, qY int32
	var qZ, q0, q1, cb, eg, lh, li, q2, lj, q3, q4, q5, q6, q7, lk, q8 int32
	var ll, q9, cc, lm, ln, ra, lo, df, lp, lq, rb, lr, rc, ls, rd, re int32
	var L, lt, rf, rg, bq, eh, lu, lv, lw, rh, ri, rj, rk, rl, rm, rn int32
	var ro, lx, ly, rp, br, ay, lz, lA, rq, lB, rr, lC, rs, rt, lD, lE int32
	var lF, lG, lH, ei, ej, ek, lI, lJ, lK, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, cd, ce, cf, cg, ch, ci, cj, ck, cl, lL, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, lM, lN, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, lO, lP, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, lQ, lR, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, B, C int32
	var D, E, F, G, H, I, J, K, lS, lT, lU, lV, lW, el, em, cH int32
	var h, i, j, k, l, n, o, p, q, lX, lY, lZ, cI, cJ, cK, cL int32
	var cM, cN, l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var ru, rv, md, me int64
	var rw float64
	g = 0
	mf = m.G0
	b = mf - 16
	m.G0 = b
	az = m.Env.PyList_New(m, g)
	a = m.M
	if az != 0 {
		goto bJ
	}
	el = 276
	em = 0
O:
	cH = 0
	h = b
	i = g
	j = el
	k = em
	l = cH
	n = cH
	o = cH
	p = cH
	q = cH
a:
	lX = m.G1
	Fn1193(m, lX+18390, j, lX+2429)
	a = m.M
	lY = h
	lZ = i
	cI = k
	cJ = l
	cK = n
	cL = o
	cM = p
	cN = q
bK:
	if cJ == 0 {
		goto u
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l1 {
		goto u
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l2
	if l2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
u:
	if cK == 0 {
		goto v
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l3 {
		goto v
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = l4
	if l4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if cL == 0 {
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l5 {
		goto w
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = l6
	if l6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
w:
	if cM == 0 {
		goto x
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < l7 {
		goto x
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = l8
	if l8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
x:
	if cN == 0 {
		goto y
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < l9 {
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ma
	if ma != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if cI == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	m.G0 = lY + 16
	return lZ
bJ:
	mg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[0])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if eo == 0 {
		goto bL
	}
	mi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, l0, en, az)
	a = m.M
	ep = mi
bM:
	eq = 0
	if eq <= ep {
		goto bN
	}
	dg = 0
	dD = az
	dE = 276
	dF = eq
	dG = dg
	dH = dg
	dI = dg
P:
	i0 = 0
	aT = dD
	aU = dE
	aV = i0
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = i0
e:
	cd = aT
	ce = aU
	cf = aV
	cg = aW
	ch = aX
	ci = aY
	cj = aZ
	ck = a0
	cl = 0
j:
	lL = 0
	cm = cd
	cn = ce
	co = cf
	cp = lL
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = lL
Q:
	lM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lM {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lN
	if lN != 0 {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
	cC = cs
	cD = ct
	cE = cu
	cF = cv
	cG = cw
A:
	if cF == 0 {
		bs = cx
		bt = cy
		bu = cz
		bv = cA
		bw = cB
		bx = cC
		by = cD
		bz = cE
		bA = cG
		goto k
	}
	a1 = cx
	a2 = cy
	a3 = cz
	a4 = cA
	a5 = cB
	a6 = cC
	a7 = cD
	a8 = cE
	a9 = cF
	ba = cG
l:
	lO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lO {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lP
	if lP != 0 {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bs = a1
	bt = a2
	bu = a3
	bv = a4
	bw = a5
	bx = a6
	by = a7
	bz = a8
	bA = ba
k:
	if bA == 0 {
		bB = b
		bC = g
		bD = bs
		bE = bt
		bF = bu
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		goto m
	}
	ag = b
	ah = g
	ai = bs
	aj = bt
	ak = bu
	al = bv
	am = bw
	an = bx
	ao = by
	ap = bz
	aq = bA
f:
	lQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lQ {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lR
	if lR != 0 {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	bF = ak
	bG = al
	bH = am
	bI = an
	bJ = ao
	bK = ap
m:
	if bF == 0 {
		h = bB
		i = bC
		j = bD
		k = bE
		l = bG
		n = bH
		o = bI
		p = bJ
		q = bK
		goto a
	}
	B = bB
	C = bC
	D = bD
	E = bE
	F = bF
	G = bG
	H = bH
	I = bI
	J = bJ
	K = bK
c:
	lS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lS {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lT
	if lT != 0 {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = B
	i = C
	j = D
	k = E
	l = G
	n = H
	o = I
	p = J
	q = K
	goto a
bL:
	mj = m.Env.PyObject_SetAttr(m, l0, en, az)
	a = m.M
	ep = mj
	goto bM
R:
	lW = 0
	h = b
	i = g
	j = lU
	k = lV
	l = d
	n = e
	o = c
	p = lW
	q = lW
	goto a
S:
	aT = ar
	aU = eO
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = dl
	goto e
T:
	cd = ar
	ce = eO
	cf = 0
	cg = d
	ch = e
	ci = c
	cj = f
	ck = lJ
	cl = lK
	goto j
B:
	lI = 0
	h = b
	i = g
	j = 289
	k = lI
	l = d
	n = e
	o = c
	p = f
	q = lI
	goto a
C:
	ek = 0
	ag = b
	ah = g
	ai = ei
	aj = ek
	ak = ek
	al = d
	am = e
	an = c
	ao = f
	ap = ek
	aq = ej
	goto f
U:
	ei = 289
	ej = lH
	goto C
V:
	h = b
	i = g
	j = 329
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
W:
	B = b
	C = g
	D = 329
	E = t
	F = ae
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
h:
	lG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = lG + 1
bO:
	lY = b
	lZ = s
	cI = t
	cJ = d
	cK = e
	cL = c
	cM = s
	cN = u
	goto bK
bP:
	lc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lc {
		goto X
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ld
	if ld != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	le = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < le {
		goto Y
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lf
	if lf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	qX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[1])))
	if x != lg {
		goto bQ
	}
	df = 1
D:
	lp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lp {
		goto Z
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lq
	if lq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if df == 0 {
		goto h
	}
	rb = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[2])))
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if ls == 0 {
		goto bR
	}
	rd = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, l0, lr)
	a = m.M
	L = rd
bS:
	if L != 0 {
		goto bT
	}
	h = b
	i = g
	j = 330
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
aa:
	cm = k5
	cn = k6
	co = k7
	cp = k8
	cq = d
	cr = e
	cs = c
	ct = k9
	cu = la
	cv = lb
	cw = 0
	goto Q
b:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kC + 1
bU:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kD
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	de = m.Env.PyObject_VectorcallMethod(m, qC, b+8, int32(-2147483647), kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ab
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF
	if kF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ab:
	if de != 0 {
		goto bV
	}
	h = b
	i = g
	j = 328
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
d:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	t = aO
	u = aQ
	s = aR
	goto b
bW:
	kB = kz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kB
	dd = 0
	if kB != 0 {
		t = dd
		u = dd
		s = ca
		goto b
	}
	aO = dd
	aP = f
	aQ = dd
	aR = ca
	goto d
n:
	kA = 0
	t = kA
	u = kA
	s = dc
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = c6
	ca = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ca == 0 {
		lH = b9
		goto U
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(qA))) = b9
	kz = *(*int32)(unsafe.Add(a, uint32(f)))
	if kz <= 1073741823 {
		goto bW
	}
	dc = ca
	goto n
o:
	ky = 0
	a1 = c8
	a2 = c9
	a3 = da
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = ky
	a9 = db
	ba = ky
	goto l
bY:
	ka = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[4])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[5])))
	qm = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, ql, d8, qm)
	a = m.M
	if b7 == 0 {
		goto bZ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		ad = b7
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kb + 1
	ad = b7
ac:
	qq = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[6])))
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if kf == 0 {
		goto b0
	}
	qs = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, ad, ke)
	a = m.M
	W = qs
b1:
	if W == 0 {
		lH = ad
		goto U
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kg {
		goto ad
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kh
	if kh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	qu = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[0])))
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if kj == 0 {
		goto b2
	}
	qw = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, l0, ki)
	a = m.M
	bn = qw
b3:
	if bn != 0 {
		goto b4
	}
	kk = 0
	B = b
	C = g
	D = 289
	E = kk
	F = W
	G = d
	H = e
	I = c
	J = f
	K = kk
	goto c
E:
	j9 = 0
	t = j9
	u = j9
	s = f
	goto b
ae:
	if j8 != 0 {
		goto bY
	}
	goto E
af:
	j7 = 0
	ag = b
	ah = g
	ai = j4
	aj = j7
	ak = j5
	al = d
	am = e
	an = c
	ao = f
	ap = j7
	aq = j6
	goto f
ag:
	aT = j3
	aU = 297
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = N
	goto e
ah:
	h = b
	i = g
	j = j1
	k = j2
	l = d
	n = e
	o = c
	p = bR
	q = 0
	goto a
ai:
	B = b
	C = g
	D = jY
	E = jZ
	F = j0
	G = d
	H = e
	I = c
	J = bR
	K = 0
	goto c
F:
	aT = d5
	aU = d6
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = y
	a0 = d7
	goto e
G:
	jX = 0
	k5 = d0
	k6 = d1
	k7 = jX
	k8 = d2
	k9 = d3
	la = d4
	lb = jX
	goto aa
H:
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = y
	d4 = dZ
	goto G
g:
	h = b
	i = g
	j = bl
	k = bm
	l = d
	n = e
	o = c
	p = y
	q = 0
	goto a
I:
	B = b
	C = g
	D = dT
	E = dU
	F = dV
	G = d
	H = e
	I = c
	J = y
	K = 0
	goto c
aj:
	aT = jV
	aU = jW
	aV = r
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = 0
	goto e
ak:
	jV = jU
	jW = 317
	goto aj
b5:
	if A != 0 {
		goto b6
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
b7:
	jt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jt {
		goto al
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ju
	if ju != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	bk = m.Env.PyNumber_Add(m, ax, bj)
	a = m.M
	if bk != 0 {
		goto b8
	}
	ag = b
	ah = g
	ai = 317
	aj = r
	ak = bj
	al = d
	am = e
	an = c
	ao = f
	ap = 0
	aq = ax
	goto f
am:
	js = 0
	cm = jn
	cn = jo
	co = jp
	cp = js
	cq = d
	cr = e
	cs = c
	ct = f
	cu = jq
	cv = js
	cw = jr
	goto Q
an:
	i3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i3 {
		goto ao
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i4
	if i4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[5])))
	A = Fn1190(m, pW)
	a = m.M
	if i2 == 0 {
		goto b5
	}
	if A != 0 {
		goto b9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
ap:
	i1 = 0
	h = b
	i = g
	j = 324
	k = i1
	l = d
	n = e
	o = c
	p = f
	q = i1
	goto a
bN:
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < et {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = et + 1
ca:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cO = m.Env.PyObject_VectorcallMethod(m, ml, b+8, int32(-2147483647), bL)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ar:
	if cO == 0 {
		el = 277
		em = bL
		goto O
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto as
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ex
	if ex != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
as:
	mm = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[2])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if ez == 0 {
		goto cb
	}
	mo = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, l0, ey)
	a = m.M
	d = mo
cc:
	if d != 0 {
		goto cd
	}
	el = 279
	em = bL
	goto O
cb:
	mp = m.Env.PyObject_GetAttr(m, l0, ey)
	a = m.M
	d = mp
	goto cc
cd:
	mq = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[0])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if eB == 0 {
		goto ce
	}
	ms = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, l0, eA)
	a = m.M
	e = ms
cf:
	if e != 0 {
		goto cg
	}
	cP = 0
	h = b
	i = g
	j = 280
	k = bL
	l = d
	n = cP
	o = cP
	p = cP
	q = cP
	goto a
ce:
	mt = m.Env.PyObject_GetAttr(m, l0, eA)
	a = m.M
	e = mt
	goto cf
cg:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
ch:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = m.Env.PyObject_VectorcallMethod(m, mv, b+8, int32(-2147483647), dh)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	if c == 0 {
		di = 0
		h = b
		i = g
		j = 281
		k = dh
		l = d
		n = e
		o = di
		p = di
		q = di
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
ci:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cQ = m.Env.PyObject_VectorcallMethod(m, mx, b+8, int32(-2147483647), dj)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	if cQ == 0 {
		lU = 283
		lV = dj
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
av:
	dk = 0
	f = m.Env.PyList_New(m, dk)
	a = m.M
	if f == 0 {
		lU = 284
		lV = dk
		goto R
	}
	my = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[2])))
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if eL == 0 {
		goto cj
	}
	mA = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	ar = mA
ck:
	if ar != 0 {
		goto cl
	}
	h = b
	i = g
	j = 286
	k = dk
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cj:
	mB = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	ar = mB
	goto ck
cl:
	mC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[8])))
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if eN == 0 {
		goto cm
	}
	mE = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, l0, eM)
	a = m.M
	aA = mE
cn:
	eO = 286
	dl = 0
	if aA == dl {
		goto S
	}
	eP = m.Env.PyObject_Size(m, aA)
	a = m.M
	if eP == -1 {
		lJ = dl
		lK = aA
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	bb = m.Env.PyLong_FromSsize_t(m, eP)
	a = m.M
	if bb == 0 {
		goto S
	}
	eS = 0
	eT = Fn1250(m, ar, bb)
	a = m.M
	if eT < eS {
		lJ = eS
		lK = bb
		goto T
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eU {
		goto ax
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto ay
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	if eT == 0 {
		goto co
	}
	mG = m.G26
	if c == mG {
		goto az
	}
	mH = m.G14
	if c == mH {
		goto az
	}
	mI = m.G5
	if c != mI {
		goto cp
	}
az:
	mJ = m.G26
	j8 = base.B2i32(c == mJ)
	goto ae
cm:
	mF = m.Env.PyObject_GetAttr(m, l0, eM)
	a = m.M
	aA = mF
	goto cn
co:
	mK = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[8])))
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if e1 == 0 {
		goto cq
	}
	mM = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l0, e0)
	a = m.M
	O = mM
cr:
	if O != 0 {
		goto cs
	}
	e2 = 0
	h = b
	i = g
	j = 291
	k = e2
	l = d
	n = e
	o = c
	p = f
	q = e2
	goto a
cp:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if eY <= eZ {
		j8 = eZ
		goto ae
	}
	h = b
	i = g
	j = 288
	k = eY
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cq:
	mN = m.Env.PyObject_GetAttr(m, l0, e0)
	a = m.M
	O = mN
	goto cr
cs:
	mO = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[2])))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if e4 == 0 {
		goto ct
	}
	mQ = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, l0, e3)
	a = m.M
	X = mQ
cu:
	if X != 0 {
		goto cv
	}
	e5 = 0
	B = b
	C = g
	D = 291
	E = e5
	F = O
	G = d
	H = e
	I = c
	J = f
	K = e5
	goto c
ct:
	mR = m.Env.PyObject_GetAttr(m, l0, e3)
	a = m.M
	X = mR
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto aA
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto aA
	}
	mS = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, O, X)
	a = m.M
	Y = mS
aB:
	if Y != 0 {
		goto cw
	}
	j4 = 291
	j5 = O
	j6 = X
	goto af
aA:
	if e7 == 0 {
		goto cx
	}
	mT = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if mT != 0 {
		mU = Fn1275(m, O, X)
		a = m.M
		Y = mU
		goto aB
	}
cx:
	mV = Fn1276(m, O, X)
	a = m.M
	Y = mV
	goto aB
cw:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	mW = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[9])))
	if Y != fe {
		goto cy
	}
	fh = 0
cz:
	fi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fh != 0 {
		goto cA
	}
	mX = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[2])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if fm == 0 {
		goto cB
	}
	mY = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, l0, fl, d)
	a = m.M
	fn = mY
cC:
	fo = 0
	if fo <= fn {
		goto cD
	}
	h = b
	i = g
	j = 294
	k = fo
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cE:
	hO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hO {
		goto aF
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hP
	if hP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	hQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hQ {
		goto aG
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hR
	if hR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	oU = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[10])))
	if z != hS {
		goto cF
	}
	c3 = 1
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	if c3 == 0 {
		goto cG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
cH:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[11])))
	r = m.Env.PyObject_VectorcallMethod(m, o9, b+8, int32(-2147483647), bg)
	a = m.M
	Fn1179(m, l0)
	a = m.M
	if r != 0 {
		goto cI
	}
	h = b
	i = g
	j = 314
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
p:
	hN = 0
	a1 = cZ
	a2 = hN
	a3 = c0
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = hN
	a9 = c1
	ba = c2
	goto l
cy:
	ff = 0
	fg = m.Env.PyUnicode_Contains(m, fe, Y)
	a = m.M
	if !(fg < ff) {
		fh = base.B2i32(fg != 1)
		goto cz
	}
	cZ = 291
	c0 = ff
	c1 = Y
	c2 = 0
	goto p
cA:
	nj = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[8])))
	fO = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if fO == 0 {
		goto cJ
	}
	nk = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	P = nk
cK:
	if P != 0 {
		goto cL
	}
	fP = 0
	h = b
	i = g
	j = 299
	k = fP
	l = d
	n = e
	o = c
	p = f
	q = fP
	goto a
cB:
	mZ = m.Env.PyObject_SetAttr(m, l0, fl, d)
	a = m.M
	fn = mZ
	goto cC
cD:
	m0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[0])))
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(m1)+76))
	if fq == 0 {
		goto cM
	}
	m2 = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, l0, fp, e)
	a = m.M
	fr = m2
cN:
	fs = 0
	if fs <= fr {
		goto cO
	}
	h = b
	i = g
	j = 295
	k = fs
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cM:
	m3 = m.Env.PyObject_SetAttr(m, l0, fp, e)
	a = m.M
	fr = m3
	goto cN
cO:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ft {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ft + 1
cP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[12])))
	N = m.Env.PyObject_VectorcallMethod(m, m5, b+8, int32(-2147483647), cR)
	a = m.M
	Fn1179(m, l0)
	a = m.M
	if N == 0 {
		h = b
		i = g
		j = 296
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = 0
		goto a
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[5])))
	as = Fn1190(m, m7)
	a = m.M
	if as == 0 {
		h = b
		i = g
		j = 297
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = N
		goto a
	}
	m8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[6])))
	m9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(m9)+72))
	if fv == 0 {
		goto cQ
	}
	na = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, as, fu)
	a = m.M
	T = na
cR:
	if T != 0 {
		goto cS
	}
	B = b
	C = g
	D = 297
	E = 0
	F = as
	G = d
	H = e
	I = c
	J = f
	K = N
	goto c
cQ:
	nb = m.Env.PyObject_GetAttr(m, as, fu)
	a = m.M
	T = nb
	goto cR
cS:
	fw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	nc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[0])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fz == 0 {
		goto cT
	}
	ne = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, l0, fy)
	a = m.M
	bc = ne
cU:
	if bc == 0 {
		j3 = T
		goto ag
	}
	ng = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nh = m.G32
	if ng == nh {
		goto cV
	}
	bM = T
	do = 0
	fE = b + 12
	fF = -2147483647
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dp = Fn1200(m, bM, fE, fF)
	a = m.M
	Fn1179(m, do)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto aJ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aJ:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fI {
		goto aK
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fJ
	if fJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aK:
	if dp != 0 {
		goto cX
	}
	h = b
	i = g
	j = 297
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = N
	goto a
cT:
	nf = m.Env.PyObject_GetAttr(m, l0, fy)
	a = m.M
	bc = nf
	goto cU
cV:
	dm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fA + 1
cY:
	fB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fB + 1
cZ:
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		goto aL
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	bM = dm
	do = dn
	fE = b + 8
	fF = 2
	goto cW
cX:
	bN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bN == 0 {
		dq = 0
		a1 = 297
		a2 = dq
		a3 = dq
		a4 = d
		a5 = e
		a6 = c
		a7 = f
		a8 = N
		a9 = dp
		ba = dq
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = dp
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fK + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = N
	bO = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bO == 0 {
		j3 = bN
		goto ag
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(ni))) = bN
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(fL <= 1073741823) {
		t = 0
		u = N
		s = bO
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	dr = 0
	if fM == dr {
		aO = dr
		aP = f
		aQ = N
		aR = bO
		goto d
	}
	t = dr
	u = N
	s = bO
	goto b
cJ:
	nl = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	P = nl
	goto cK
cL:
	nm = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[2])))
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if fR == 0 {
		goto c1
	}
	no = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l0, fQ)
	a = m.M
	Z = no
c2:
	if Z != 0 {
		goto c3
	}
	fS = 0
	cZ = 299
	c0 = fS
	c1 = P
	c2 = fS
	goto p
c1:
	np = m.Env.PyObject_GetAttr(m, l0, fQ)
	a = m.M
	Z = np
	goto c2
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+56))
	if fV == 0 {
		goto aM
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if fW == 0 {
		goto aM
	}
	nq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, P, Z)
	a = m.M
	v = nq
aN:
	if v != 0 {
		goto c4
	}
	fX = 0
	cd = Z
	ce = 299
	cf = fX
	cg = d
	ch = e
	ci = c
	cj = f
	ck = fX
	cl = P
	goto j
aM:
	if fU == 0 {
		goto c5
	}
	nr = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	if nr != 0 {
		ns = Fn1275(m, P, Z)
		a = m.M
		v = ns
		goto aN
	}
c5:
	nt = Fn1276(m, P, Z)
	a = m.M
	v = nt
	goto aN
c4:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto aO
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	nu = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[13])))
	if v != f2 {
		goto c6
	}
	cS = 1
K:
	gb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	if cS == 0 {
		goto c7
	}
	dt = 0
	bR = m.Env.PyList_New(m, dt)
	a = m.M
	if bR != 0 {
		goto c8
	}
	h = b
	i = g
	j = 301
	k = dt
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
c6:
	nv = m.G5
	if v == nv {
		cS = 0
		goto K
	}
	nw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nx = m.G33
	if nw != nx {
		goto c9
	}
	ny = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ny != 1 {
		goto da
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ds = bP & 32
	f3 = int32(uint32(bP)>>2) & 7
	if f3 == 1 {
		goto db
	}
	if f3 != 2 {
		goto dc
	}
	if ds == 0 {
		goto dd
	}
	if bP&64 != 0 {
		goto de
	}
	f4 = 28
df:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(v+f4))))
	bQ = nz
q:
	if bQ == 58 {
		f8 = 2
		goto dg
	}
da:
	f8 = 3
dg:
	cS = base.B2i32(2 == f8)
	goto K
c9:
	f9 = 0
	nH = m.Env.PyObject_RichCompare(m, v, f2, int32(2))
	a = m.M
	ga = Fn1252(m, nH)
	a = m.M
	if f9 <= ga {
		cS = ga
		goto K
	}
	bB = b
	bC = g
	bD = 299
	bE = 0
	bF = v
	bG = d
	bH = e
	bI = c
	bJ = f
	bK = f9
	goto m
dc:
	if ds == 0 {
		goto dh
	}
	if bP&64 != 0 {
		goto di
	}
	f6 = 28
dj:
	f7 = v + f6
dk:
	nG = *(*int32)(unsafe.Add(a, uint32(f7)))
	bQ = nG
	goto q
dd:
	nD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD))))
	bQ = nE
	goto q
db:
	if ds == 0 {
		goto dl
	}
	if bP&64 != 0 {
		goto dm
	}
	f5 = 28
dn:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(v+f5))))
	bQ = nA
	goto q
de:
	f4 = 20
	goto df
dl:
	nB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	bQ = nC
	goto q
dm:
	f5 = 20
	goto dn
dh:
	nF = *(*int32)(unsafe.Add(a, uint32(v)+28))
	f7 = nF
	goto dk
di:
	f6 = 20
	goto dj
c7:
	oM = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[8])))
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hH == 0 {
		goto do
	}
	oO = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l0, hG)
	a = m.M
	au = oO
dp:
	if au != 0 {
		goto dq
	}
	hI = 0
	h = b
	i = g
	j = 312
	k = hI
	l = d
	n = e
	o = c
	p = f
	q = hI
	goto a
c8:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aR
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	nI = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[8])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if gg == 0 {
		goto dr
	}
	nK = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, l0, gf)
	a = m.M
	aB = nK
ds:
	if aB != 0 {
		goto dt
	}
	j1 = 303
	j2 = dt
	goto ah
dr:
	nL = m.Env.PyObject_GetAttr(m, l0, gf)
	a = m.M
	aB = nL
	goto ds
dt:
	gh = m.Env.PyObject_Size(m, aB)
	a = m.M
	if gh == -1 {
		jY = 303
		jZ = 0
		j0 = aB
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	nM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[2])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if gl == 0 {
		goto du
	}
	nO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	aC = nO
dv:
	if aC != 0 {
		goto dw
	}
	j1 = 304
	j2 = 0
	goto ah
du:
	nP = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	aC = nP
	goto dv
dw:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[14])))
	gm = 1
	aD = Fn1259(m, aC, nR, gm, gm)
	a = m.M
	if aD == 0 {
		jY = 304
		jZ = 0
		j0 = aC
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aT:
	nS = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[2])))
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if gr == 0 {
		goto dx
	}
	nU = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, l0, gq, aD)
	a = m.M
	gs = nU
dy:
	gt = 0
	if gt <= gs {
		goto dz
	}
	aT = aD
	aU = 304
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = bR
	a0 = gt
	goto e
dx:
	nV = m.Env.PyObject_SetAttr(m, l0, gq, aD)
	a = m.M
	gs = nV
	goto dy
dz:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto aU
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aU:
	y = bR
L:
	nW = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[2])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gx == 0 {
		goto dA
	}
	nY = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l0, gw)
	a = m.M
	U = nY
dB:
	if U != 0 {
		goto dC
	}
	bl = 305
	bm = 0
	goto g
dA:
	nZ = m.Env.PyObject_GetAttr(m, l0, gw)
	a = m.M
	U = nZ
	goto dB
dC:
	n0 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[8])))
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if gz == 0 {
		goto dD
	}
	n2 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, l0, gy)
	a = m.M
	aE = n2
dE:
	cT = 305
	cU = 0
	if aE == cU {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gA = m.Env.PyObject_Size(m, aE)
	a = m.M
	if gA == -1 {
		dW = U
		dX = cT
		dY = aE
		dZ = cU
		goto H
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	bd = m.Env.PyLong_FromSsize_t(m, gA)
	a = m.M
	if bd == 0 {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gD = 0
	gE = Fn1263(m, U, bd)
	a = m.M
	if gE < gD {
		dW = U
		dX = cT
		dY = bd
		dZ = gD
		goto H
	}
	gF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	if gE == 0 {
		dc = y
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gJ + 1
dF:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cV = m.Env.PyObject_VectorcallMethod(m, n5, b+8, int32(-2147483647), gK)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto aY
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	if gM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	gN = 0
	if cV != 0 {
		goto dG
	}
	bl = 306
	bm = gN
	goto g
dD:
	n3 = m.Env.PyObject_GetAttr(m, l0, gy)
	a = m.M
	aE = n3
	goto dE
dG:
	gO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gO {
		goto aZ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gP
	if gP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aZ:
	n6 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[2])))
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gR == 0 {
		goto dH
	}
	n8 = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	at = n8
dI:
	if at != 0 {
		goto dJ
	}
	bl = 307
	bm = gN
	goto g
dH:
	n9 = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	at = n9
	goto dI
dJ:
	be = m.Env.PyLong_FromSsize_t(m, gh)
	a = m.M
	if be == 0 {
		dT = 307
		dU = 0
		dV = at
		goto I
	}
	gS = 0
	gT = Fn1263(m, at, be)
	a = m.M
	if !(gS <= gT) {
		d0 = be
		d1 = 307
		d2 = at
		d3 = y
		d4 = gS
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		goto a0
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gV
	if gV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a0:
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	if gT == 0 {
		goto a2
	}
	oa = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[8])))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gZ == 0 {
		goto dK
	}
	oc = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l0, gY)
	a = m.M
	Q = oc
dL:
	if Q != 0 {
		goto dM
	}
	bl = 307
	bm = 0
	goto g
dN:
	hB = 0
	cY = Fn1251(m, y, bf, hB)
	a = m.M
	if cY != 0 {
		goto dO
	}
	dT = 310
	dU = hB
	dV = bf
	goto I
dP:
	oC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[2])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if hr == 0 {
		goto dQ
	}
	oE = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, l0, hq)
	a = m.M
	aF = oE
dR:
	if aF != 0 {
		goto dS
	}
	bl = 308
	bm = 0
	goto g
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
dT:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, oB, b+8, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto a3
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a3:
	if bf != 0 {
		goto dN
	}
	bl = 310
	bm = 0
	goto g
dK:
	od = m.Env.PyObject_GetAttr(m, l0, gY)
	a = m.M
	Q = od
	goto dL
dM:
	oe = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[2])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g1 == 0 {
		goto dU
	}
	og = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	aa = og
dV:
	g2 = 307
	du = 0
	if aa == du {
		d5 = Q
		d6 = g2
		d7 = du
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g5 == 0 {
		goto a4
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if g6 == 0 {
		goto a4
	}
	oi = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, Q, aa)
	a = m.M
	w = oi
a5:
	if w == 0 {
		dW = Q
		dX = g2
		dY = aa
		dZ = du
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto a6
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto a7
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	om = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[16])))
	if w != hb {
		goto dW
	}
	cW = 1
M:
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	if cW != 0 {
		goto dP
	}
	goto a2
dU:
	oh = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	aa = oh
	goto dV
a4:
	if g4 == 0 {
		goto dX
	}
	oj = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	if oj != 0 {
		ok = Fn1275(m, Q, aa)
		a = m.M
		w = ok
		goto a5
	}
dX:
	ol = Fn1276(m, Q, aa)
	a = m.M
	w = ol
	goto a5
dW:
	on = m.G5
	if w == on {
		cW = 0
		goto M
	}
	oo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	op = m.G33
	if oo != op {
		goto dY
	}
	oq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if oq != 1 {
		goto dZ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dv = bS & 32
	hc = int32(uint32(bS)>>2) & 7
	if hc == 1 {
		goto d0
	}
	if hc != 2 {
		goto d1
	}
	if dv == 0 {
		goto d2
	}
	if bS&64 != 0 {
		goto d3
	}
	hd = 28
d4:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(w+hd))))
	bT = or
r:
	if bT == 59 {
		hh = 2
		goto d5
	}
dZ:
	hh = 3
d5:
	cW = base.B2i32(2 == hh)
	goto M
dY:
	hi = 0
	oz = m.Env.PyObject_RichCompare(m, w, hb, int32(2))
	a = m.M
	hj = Fn1252(m, oz)
	a = m.M
	if hi <= hj {
		cW = hj
		goto M
	}
	dw = 0
	cx = 307
	cy = dw
	cz = dw
	cA = d
	cB = e
	cC = c
	cD = y
	cE = hi
	cF = w
	cG = dw
	goto A
d1:
	if dv == 0 {
		goto d6
	}
	if bS&64 != 0 {
		goto d7
	}
	hf = 28
d8:
	hg = w + hf
d9:
	oy = *(*int32)(unsafe.Add(a, uint32(hg)))
	bT = oy
	goto r
d2:
	ov = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(ov))))
	bT = ow
	goto r
d0:
	if dv == 0 {
		goto ea
	}
	if bS&64 != 0 {
		goto eb
	}
	he = 28
ec:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(w+he))))
	bT = os
	goto r
d3:
	hd = 20
	goto d4
ea:
	ot = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	bT = ou
	goto r
eb:
	he = 20
	goto ec
d6:
	ox = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hg = ox
	goto d9
d7:
	hf = 20
	goto d8
dQ:
	oF = m.Env.PyObject_GetAttr(m, l0, hq)
	a = m.M
	aF = oF
	goto dR
dS:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[14])))
	hs = 1
	aG = Fn1259(m, aF, oH, hs, hs)
	a = m.M
	if aG == 0 {
		cX = 0
		a1 = 308
		a2 = cX
		a3 = cX
		a4 = d
		a5 = e
		a6 = c
		a7 = y
		a8 = cX
		a9 = aF
		ba = cX
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto a9
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	oI = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[2])))
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(oJ)+76))
	if hw == 0 {
		goto ed
	}
	oK = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, l0, hv, aG)
	a = m.M
	hx = oK
ee:
	hy = 0
	if hy <= hx {
		goto ef
	}
	dT = 308
	dU = hy
	dV = aG
	goto I
ed:
	oL = m.Env.PyObject_SetAttr(m, l0, hv, aG)
	a = m.M
	hx = oL
	goto ee
ef:
	hz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hz {
		dc = y
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hA
	bU = 0
	if hA == bU {
		aO = bU
		aP = aG
		aQ = bU
		aR = y
		goto d
	}
	t = bU
	u = bU
	s = y
	goto b
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hC {
		goto ba
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hD
	if hD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ba:
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		y = cY
		goto L
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		y = cY
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	y = cY
	goto L
do:
	oP = m.Env.PyObject_GetAttr(m, l0, hG)
	a = m.M
	au = oP
	goto dp
dq:
	oQ = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[2])))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hK == 0 {
		goto eg
	}
	oS = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, l0, hJ)
	a = m.M
	aH = oS
eh:
	hL = 0
	hM = 312
	if aH != 0 {
		goto ei
	}
	cZ = hM
	c0 = 0
	c1 = au
	c2 = hL
	goto p
eg:
	oT = m.Env.PyObject_GetAttr(m, l0, hJ)
	a = m.M
	aH = oT
	goto eh
ei:
	z = Fn1264(m, au, aH)
	a = m.M
	if z != 0 {
		goto cE
	}
	cZ = hM
	c0 = aH
	c1 = au
	c2 = hL
	goto p
cF:
	oV = m.G5
	if z == oV {
		c3 = 0
		goto J
	}
	oW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oX = m.G33
	if oW != oX {
		goto ej
	}
	oY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if oY != 1 {
		goto ek
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = bV & 32
	hT = int32(uint32(bV)>>2) & 7
	if hT == 1 {
		goto el
	}
	if hT != 2 {
		goto em
	}
	if dx == 0 {
		goto en
	}
	if bV&64 != 0 {
		goto eo
	}
	hU = 28
ep:
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+hU))))
	bW = oZ
s:
	if bW == 60 {
		hY = 2
		goto eq
	}
ek:
	hY = 3
eq:
	c3 = base.B2i32(2 == hY)
	goto J
ej:
	hZ = 0
	o7 = m.Env.PyObject_RichCompare(m, z, hS, int32(2))
	a = m.M
	h0 = Fn1252(m, o7)
	a = m.M
	if hZ <= h0 {
		c3 = h0
		goto J
	}
	aT = z
	aU = 312
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = hZ
	goto e
em:
	if dx == 0 {
		goto er
	}
	if bV&64 != 0 {
		goto es
	}
	hW = 28
et:
	hX = z + hW
eu:
	o6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	bW = o6
	goto s
en:
	o3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(o3))))
	bW = o4
	goto s
el:
	if dx == 0 {
		goto ev
	}
	if bV&64 != 0 {
		goto ew
	}
	hV = 28
ex:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+hV))))
	bW = o0
	goto s
eo:
	hU = 20
	goto ep
ev:
	o1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	bW = o2
	goto s
ew:
	hV = 20
	goto ex
er:
	o5 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hX = o5
	goto eu
es:
	hW = 20
	goto et
cG:
	pi = m.G26
	if c == pi {
		goto bb
	}
	pj = m.G14
	if c == pj {
		goto bb
	}
	pk = m.G5
	if c != pk {
		goto ey
	}
bb:
	pl = m.G26
	ia = base.B2i32(c == pl)
ez:
	if ia == 0 {
		goto eA
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[5])))
	av = Fn1190(m, pn)
	a = m.M
	if av == 0 {
		goto ap
	}
	po = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[6])))
	pp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if ic == 0 {
		goto eB
	}
	pq = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, av, ib)
	a = m.M
	V = pq
eC:
	if V == 0 {
		iZ = av
		goto bc
	}
	id = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	ps = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[0])))
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if ih == 0 {
		goto eD
	}
	pu = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l0, ig)
	a = m.M
	bh = pu
eE:
	if bh != 0 {
		goto eF
	}
	ei = 324
	ej = V
	goto C
cI:
	pa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[0])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if h5 == 0 {
		goto eG
	}
	pc = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l0, h4)
	a = m.M
	R = pc
eH:
	if R != 0 {
		goto eI
	}
	h = b
	i = g
	j = 316
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
eG:
	pd = m.Env.PyObject_GetAttr(m, l0, h4)
	a = m.M
	R = pd
	goto eH
eI:
	pe = m.G26
	if R == pe {
		goto be
	}
	pf = m.G14
	if R == pf {
		goto be
	}
	pg = m.G5
	if R != pg {
		goto eJ
	}
be:
	ph = m.G26
	i2 = base.B2i32(R == ph)
	goto an
eJ:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if h6 <= h7 {
		i2 = h7
		goto an
	}
	cd = R
	ce = 316
	cf = r
	cg = d
	ch = e
	ci = c
	cj = f
	ck = 0
	cl = h6
	goto j
ey:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if h8 <= h9 {
		ia = h9
		goto ez
	}
	h = b
	i = g
	j = 323
	k = h8
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
bc:
	dD = iZ
	dE = 324
	dF = d
	dG = e
	dH = c
	dI = f
	goto P
eA:
	pz = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[8])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iv == 0 {
		goto eK
	}
	pB = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	aw = pB
eL:
	if aw != 0 {
		goto eM
	}
	iw = 0
	h = b
	i = g
	j = 325
	k = iw
	l = d
	n = e
	o = c
	p = f
	q = iw
	goto a
eB:
	pr = m.Env.PyObject_GetAttr(m, av, ib)
	a = m.M
	V = pr
	goto eC
eD:
	pv = m.Env.PyObject_GetAttr(m, l0, ig)
	a = m.M
	bh = pv
	goto eE
eF:
	pw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	px = m.G32
	if pw == px {
		goto eN
	}
	dA = 0
	im = b + 12
	in = -2147483647
	bX = V
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	c4 = Fn1200(m, bX, im, in)
	a = m.M
	Fn1179(m, dA)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < io {
		goto bf
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ip
	if ip != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bf:
	iq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iq {
		goto bg
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ir
	if ir != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bg:
	if c4 == 0 {
		goto ap
	}
	dB = 0
	dC = Fn1235(m, c, dB, dB)
	a = m.M
	if dC != 0 {
		goto eP
	}
	B = b
	C = g
	D = 324
	E = dB
	F = c4
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
eN:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
eQ:
	ij = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ij {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ij + 1
eR:
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ik {
		goto bh
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = il
	if il != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	dA = dz
	im = b + 8
	in = 2
	bX = dy
	goto eO
eP:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY == 0 {
		j4 = 324
		j5 = c4
		j6 = dC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = c4
	bZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bZ == 0 {
		iZ = bY
		goto bc
	}
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(py))) = bY
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		dc = bZ
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = it
	b0 = 0
	if it == b0 {
		aO = b0
		aP = f
		aQ = b0
		aR = bZ
		goto d
	}
	t = b0
	u = b0
	s = bZ
	goto b
eK:
	pC = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	aw = pC
	goto eL
eM:
	pD = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[2])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if iy == 0 {
		goto eS
	}
	pF = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l0, ix)
	a = m.M
	aI = pF
eT:
	if aI != 0 {
		goto eU
	}
	ei = 325
	ej = aw
	goto C
eS:
	pG = m.Env.PyObject_GetAttr(m, l0, ix)
	a = m.M
	aI = pG
	goto eT
eU:
	aJ = Fn1264(m, aw, aI)
	a = m.M
	if aJ == 0 {
		iz = 0
		jn = aI
		jo = 325
		jp = iz
		jq = iz
		jr = aw
		goto am
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		goto bi
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bi:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto bj
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bj:
	pH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[17])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iF == 0 {
		goto eV
	}
	pJ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	aK = pJ
eW:
	if aK != 0 {
		goto eX
	}
	iG = 0
	B = b
	C = g
	D = 325
	E = iG
	F = aJ
	G = d
	H = e
	I = c
	J = f
	K = iG
	goto c
eV:
	pK = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	aK = pK
	goto eW
eX:
	iH = 0
	iI = m.Env.PySequence_Contains(m, aK, aJ)
	a = m.M
	if !(iH <= iI) {
		d0 = aK
		d1 = 325
		d2 = aJ
		d3 = f
		d4 = iH
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bk:
	iL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iL {
		goto bl
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iM
	if iM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	if iI != 1 {
		goto E
	}
	pL = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[2])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if iO == 0 {
		goto eY
	}
	pN = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	aL = pN
eZ:
	if aL != 0 {
		goto e0
	}
	iP = 0
	h = b
	i = g
	j = 326
	k = iP
	l = d
	n = e
	o = c
	p = f
	q = iP
	goto a
eY:
	pO = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	aL = pO
	goto eZ
e0:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[14])))
	iQ = 1
	aM = Fn1259(m, aL, pQ, iQ, iQ)
	a = m.M
	if aM == 0 {
		dD = aL
		dE = 326
		dF = d
		dG = e
		dH = c
		dI = f
		goto P
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	pR = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[2])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if iU == 0 {
		goto e1
	}
	pT = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, l0, iT, aM)
	a = m.M
	iV = pT
e2:
	iW = 0
	if iW <= iV {
		goto e3
	}
	B = b
	C = g
	D = 326
	E = iW
	F = aM
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
e1:
	pU = m.Env.PyObject_SetAttr(m, l0, iT, aM)
	a = m.M
	iV = pU
	goto e2
e3:
	iX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iX {
		goto E
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iY
	c5 = 0
	if iY != 0 {
		t = c5
		u = c5
		s = f
		goto b
	}
	aO = c5
	aP = aM
	aQ = c5
	aR = f
	goto d
b9:
	pX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[6])))
	pY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(pY)+72))
	if i6 == 0 {
		goto e4
	}
	pZ = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, A, i5)
	a = m.M
	ab = pZ
e5:
	if ab != 0 {
		goto e6
	}
	c8 = 317
	c9 = r
	da = 0
	db = A
	goto o
e4:
	p0 = m.Env.PyObject_GetAttr(m, A, i5)
	a = m.M
	ab = p0
	goto e5
e6:
	i7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i7 {
		goto bn
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i8
	if i8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bn:
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p2 = m.G32
	if p1 == p2 {
		goto e7
	}
	jd = b + 12
	b1 = ab
	dL = 0
	je = -2147483647
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	bi = Fn1200(m, b1, jd, je)
	a = m.M
	Fn1179(m, dL)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jf {
		goto bo
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jg
	if jg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bo:
	if bi != 0 {
		goto e9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
e7:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < i9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = i9 + 1
fa:
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ja {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ja + 1
fb:
	jb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jb {
		goto bp
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jc
	if jc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	jd = b + 8
	b1 = dJ
	dL = dK
	je = 2
	goto e8
e9:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[18])))
	ax = m.Env.PyNumber_Add(m, bi, p4)
	a = m.M
	if ax == 0 {
		jU = bi
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jh {
		goto bq
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ji
	if ji != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	p5 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[0])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jk == 0 {
		goto fc
	}
	p7 = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l0, jj)
	a = m.M
	aN = p7
fd:
	if aN != 0 {
		goto fe
	}
	jl = 0
	ag = b
	ah = g
	ai = 318
	aj = r
	ak = jl
	al = d
	am = e
	an = c
	ao = f
	ap = jl
	aq = ax
	goto f
fc:
	p8 = m.Env.PyObject_GetAttr(m, l0, jj)
	a = m.M
	aN = p8
	goto fd
fe:
	jm = 318
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[19])))
	bj = m.Env.PyUnicode_Join(m, qa, aN)
	a = m.M
	if bj != 0 {
		goto b7
	}
	jn = aN
	jo = jm
	jp = r
	jq = 0
	jr = ax
	goto am
b8:
	jv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jv {
		goto br
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jw
	if jw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	jx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jx {
		goto bs
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jy
	if jy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bs:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[20])))
	dM = m.Env.PyNumber_Add(m, bk, qc)
	a = m.M
	if dM == 0 {
		jV = bk
		jW = jm
		goto aj
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jz {
		goto bt
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jA
	if jA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bt:
	b2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b2 == 0 {
		B = b
		C = g
		D = 317
		E = r
		F = dM
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = dM
	jB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jB {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jB + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = r
	b3 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b3 == 0 {
		jU = b2
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(qd))) = b2
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jC <= 1073741823) {
		t = r
		u = 0
		s = b3
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	dN = 0
	if jD == dN {
		aO = r
		aP = f
		aQ = dN
		aR = b3
		goto d
	}
	t = r
	u = dN
	s = b3
	goto b
b6:
	qe = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[6])))
	qf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if jF == 0 {
		goto fg
	}
	qg = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, A, jE)
	a = m.M
	ac = qg
fh:
	if ac != 0 {
		goto fi
	}
	jG = 0
	ag = b
	ah = g
	ai = 320
	aj = r
	ak = jG
	al = d
	am = e
	an = c
	ao = f
	ap = jG
	aq = A
	goto f
fg:
	qh = m.Env.PyObject_GetAttr(m, A, jE)
	a = m.M
	ac = qh
	goto fh
fi:
	jH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jH {
		goto bu
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jI
	if jI != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	qi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qj = m.G32
	if qi == qj {
		goto fj
	}
	b4 = ac
	jN = b + 12
	dQ = 0
	jO = -2147483647
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dQ
	dR = Fn1200(m, b4, jN, jO)
	a = m.M
	Fn1179(m, dQ)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jP {
		goto bv
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jQ
	if jQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bv:
	if dR != 0 {
		goto fl
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
fj:
	dO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jJ {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jJ + 1
fm:
	jK = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jK + 1
fn:
	jL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jL {
		goto bw
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jM
	if jM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bw:
	b4 = dO
	jN = b + 8
	dQ = dP
	jO = 2
	goto fk
fl:
	b5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b5 == 0 {
		B = b
		C = g
		D = 320
		E = r
		F = dR
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = dR
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jR + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = r
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		c8 = 320
		c9 = r
		da = 0
		db = b5
		goto o
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(qk))) = b5
	jS = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jS <= 1073741823) {
		t = r
		u = 0
		s = b6
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jT
	dS = 0
	if jT == dS {
		aO = r
		aP = f
		aQ = dS
		aR = b6
		goto d
	}
	t = r
	u = dS
	s = b6
	goto b
bZ:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto fp
	}
	qn = m.G20
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = m.Env.PyErr_GivenExceptionMatches(m, kc, qo)
	a = m.M
	if qp == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	kd = Fn1199(m, d8)
	a = m.M
	if kd == 0 {
		goto B
	}
	ad = kd
	goto ac
b0:
	qt = m.Env.PyObject_GetAttr(m, ad, ke)
	a = m.M
	W = qt
	goto b1
b2:
	qx = m.Env.PyObject_GetAttr(m, l0, ki)
	a = m.M
	bn = qx
	goto b3
b4:
	qy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qz = m.G32
	if qy == qz {
		goto fq
	}
	bo = 0
	b8 = W
	kp = b + 12
	kq = -2147483647
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	c6 = Fn1200(m, b8, kp, kq)
	a = m.M
	if bo == 0 {
		goto N
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto N
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ks
	if ks != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
N:
	kt = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kt {
		goto bx
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ku
	if ku != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bx:
	kv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
by:
	if c6 == 0 {
		goto B
	}
	c7 = 0
	kx = 289
	eb = Fn1235(m, c, c7, c7)
	a = m.M
	if eb != 0 {
		goto fs
	}
	c8 = kx
	c9 = c7
	da = 0
	db = c6
	goto o
fq:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kl {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = kl + 1
ft:
	km = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < km {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = km + 1
fu:
	kn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bz:
	bo = ea
	b8 = d9
	kp = b + 8
	kq = 2
	goto fr
fs:
	b9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b9 != 0 {
		goto bX
	}
	c8 = kx
	c9 = c7
	da = eb
	db = c6
	goto o
bV:
	kG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kG {
		goto bA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kH
	if kH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bA:
	qD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[2])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if kJ == 0 {
		goto fv
	}
	qF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, l0, kI)
	a = m.M
	ae = qF
fw:
	if ae == 0 {
		goto V
	}
	qH = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[8])))
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kL == 0 {
		goto fx
	}
	qJ = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, l0, kK)
	a = m.M
	aS = qJ
fy:
	if aS == 0 {
		goto W
	}
	kM = m.Env.PyObject_Size(m, aS)
	a = m.M
	if kM != -1 {
		goto fz
	}
	ec = aS
	ed = 329
	ee = ae
	ef = 0
bB:
	k5 = ec
	k6 = ed
	k7 = t
	k8 = ee
	k9 = s
	la = u
	lb = ef
	goto aa
fv:
	qG = m.Env.PyObject_GetAttr(m, l0, kI)
	a = m.M
	ae = qG
	goto fw
fx:
	qK = m.Env.PyObject_GetAttr(m, l0, kK)
	a = m.M
	aS = qK
	goto fy
fz:
	kN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kN {
		goto bC
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kO
	if kO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bC:
	bp = m.Env.PyLong_FromSsize_t(m, kM)
	a = m.M
	if bp == 0 {
		goto W
	}
	kP = 0
	kQ = Fn1263(m, ae, bp)
	a = m.M
	if !(kP <= kQ) {
		ec = bp
		ed = 329
		ee = ae
		ef = kP
		goto bB
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kR {
		goto bD
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kS
	if kS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	kT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kT {
		goto bE
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kU
	if kU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bE:
	if kQ == 0 {
		goto h
	}
	qL = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[8])))
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if kW == 0 {
		goto fA
	}
	qN = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, l0, kV)
	a = m.M
	S = qN
fB:
	if S == 0 {
		goto V
	}
	qP = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[2])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kY == 0 {
		goto fC
	}
	qR = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, l0, kX)
	a = m.M
	af = qR
fD:
	kZ = 329
	k0 = 0
	if af != 0 {
		goto fE
	}
	cd = S
	ce = kZ
	cf = t
	cg = d
	ch = e
	ci = c
	cj = s
	ck = u
	cl = k0
	goto j
fA:
	qO = m.Env.PyObject_GetAttr(m, l0, kV)
	a = m.M
	S = qO
	goto fB
fC:
	qS = m.Env.PyObject_GetAttr(m, l0, kX)
	a = m.M
	af = qS
	goto fD
fE:
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+52))
	k3 = *(*int32)(unsafe.Add(a, uint32(k1)+56))
	if k3 == 0 {
		goto bF
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k4 == 0 {
		goto bF
	}
	qT = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, S, af)
	a = m.M
	x = qT
bG:
	if x != 0 {
		goto bP
	}
	ec = S
	ed = kZ
	ee = af
	ef = k0
	goto bB
bF:
	if k2 == 0 {
		goto fF
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	if qU != 0 {
		qV = Fn1275(m, S, af)
		a = m.M
		x = qV
		goto bG
	}
fF:
	qW = Fn1276(m, S, af)
	a = m.M
	x = qW
	goto bG
bQ:
	qY = m.G5
	if x == qY {
		df = 0
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q0 = m.G33
	if qZ != q0 {
		goto fG
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if q1 != 1 {
		goto fH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eg = cb & 32
	lh = int32(uint32(cb)>>2) & 7
	if lh == 1 {
		goto fI
	}
	if lh != 2 {
		goto fJ
	}
	if eg == 0 {
		goto fK
	}
	if cb&64 != 0 {
		goto fL
	}
	li = 28
fM:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(x+li))))
	cc = q2
t:
	if cc == 44 {
		lm = 2
		goto fN
	}
fH:
	lm = 3
fN:
	df = base.B2i32(2 == lm)
	goto D
fG:
	ln = 0
	ra = m.Env.PyObject_RichCompare(m, x, lg, int32(2))
	a = m.M
	lo = Fn1252(m, ra)
	a = m.M
	if ln <= lo {
		df = lo
		goto D
	}
	bs = 329
	bt = t
	bu = ln
	bv = d
	bw = e
	bx = c
	by = s
	bz = u
	bA = x
	goto k
fJ:
	if eg == 0 {
		goto fO
	}
	if cb&64 != 0 {
		goto fP
	}
	lk = 28
fQ:
	ll = x + lk
fR:
	q9 = *(*int32)(unsafe.Add(a, uint32(ll)))
	cc = q9
	goto t
fK:
	q6 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(q6))))
	cc = q7
	goto t
fI:
	if eg == 0 {
		goto fS
	}
	if cb&64 != 0 {
		goto fT
	}
	lj = 28
fU:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+lj))))
	cc = q3
	goto t
fL:
	li = 20
	goto fM
fS:
	q4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4))))
	cc = q5
	goto t
fT:
	lj = 20
	goto fU
fO:
	q8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ll = q8
	goto fR
fP:
	lk = 20
	goto fQ
bR:
	re = m.Env.PyObject_GetAttr(m, l0, lr)
	a = m.M
	L = re
	goto bS
bT:
	lt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rf = m.G27
	rg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[14])))
	if lt != rf {
		goto fV
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eh&1 == 0 {
		goto fW
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lu {
		ay = bq
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lu + 1
	ay = bq
bH:
	lz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lz {
		goto bI
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lA
	if lA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bI:
	rq = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[2])))
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(rr)+76))
	if lC == 0 {
		goto fX
	}
	rs = m.T0[lC].(func(*base.Module, int32, int32, int32) int32)(m, l0, lB, ay)
	a = m.M
	lD = rs
fY:
	if 0 <= lD {
		goto fZ
	}
	B = b
	C = g
	D = 330
	E = t
	F = ay
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
i:
	if br != 0 {
		ay = br
		goto bH
	}
	ag = b
	ah = g
	ai = 330
	aj = t
	ak = 0
	al = d
	am = e
	an = c
	ao = s
	ap = u
	aq = L
	goto f
f0:
	lx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if lv != 0 {
		goto f1
	}
	ly = lx
f2:
	rp = m.Env.PyLong_FromLong(m, ly+1)
	a = m.M
	br = rp
	goto i
fV:
	rm = m.G25
	if lt != rm {
		goto f3
	}
	rw = *(*float64)(unsafe.Add(a, uint32(L)+8))
	rn = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	br = rn
	goto i
fW:
	lv = eh & 2
	lw = int32(uint32(eh) >> 3)
	if lw == 1 {
		goto f0
	}
	if lw != 2 {
		goto f4
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	md = ru<<30 | rv
	if lv != 0 {
		goto f5
	}
	me = md
f6:
	rh = m.Env.PyLong_FromLongLong(m, me+1)
	a = m.M
	br = rh
	goto i
f4:
	ri = m.G27
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+48))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.T0[rk].(func(*base.Module, int32, int32) int32)(m, L, bq)
	a = m.M
	br = rl
	goto i
f5:
	me = 0 - md
	goto f6
f3:
	ro = m.Env.PyNumber_InPlaceAdd(m, L, bq)
	a = m.M
	br = ro
	goto i
f1:
	ly = 0 - lx
	goto f2
fX:
	rt = m.Env.PyObject_SetAttr(m, l0, lB, ay)
	a = m.M
	lD = rt
	goto fY
fZ:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lE {
		goto h
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lF
	if lF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
}
func Fn2906(m *base.Module, l0 int32) int32 {
	a := m.M
	var hQ, c, hR, cb, hS, hT, hU, cc, cd, bf, bC, ce, cf, cg, ch, ci int32
	var cj, bD, hV, hW, hX, hY, bE, ck, bF, cl, hZ, cm, bG, h0, cn, h1 int32
	var co, cp, cq, cr, cs, ct, cu, bH, s, aZ, cv, cw, bI, h2, h3, aw int32
	var bg, Z, h4, h5, cx, cy, h6, cz, cA, bJ, a0, h7, h8, bK, bh, bL int32
	var bM, bi, bj, bN, bk, bO, bP, h9, ia, cB, cC, bl, ib, bm, cD, cE int32
	var ic, cF, cG, id, y, cH, ie, cI, ig, cJ, ih, cK, ii, cL, ij, cM int32
	var ik, cN, il, cO, im, cP, cQ, cR, bQ, cS, in, io, ip, cT, cU, iq int32
	var cV, ir, is, cW, a1, cX, cY, cZ, c0, it, iu, c1, iv, iw, bR, ix int32
	var c2, iy, iz, iA, bS, iB, iC, iD, iE, bT, iF, iG, c3, iH, iI, iJ int32
	var iK, iL, iM, iN, E, iO, bU, iP, iQ, ax, c4, iR, iS, iT, c5, c6 int32
	var bn, iU, iV, ay, c7, iW, iX, iY, c8, c9, az, iZ, i0, i1, i2, i3 int32
	var i4, q, a2, da, db, dc, dd, w, de, aA, df, i5, i6, i7, dg, dh int32
	var aB, di, i8, i9, ja, dj, dk, aC, dl, jb, jc, jd, dm, dn, aD, do int32
	var je, jf, jg, dp, dq, aE, dr, jh, ji, jj, ds, dt, du, dv, dw, jk int32
	var jl, aa, dx, jm, dy, aF, dz, jn, jo, jp, dA, dB, dC, dD, dE, jq int32
	var jr, ab, dF, js, dG, aG, dH, jt, ju, jv, dI, dJ, dK, dL, dM, jw int32
	var jx, ac, dN, jy, dO, aH, dP, jz, jA, jB, dQ, dR, dS, dT, dU, jC int32
	var jD, ad, dV, jE, dW, aI, dX, jF, jG, jH, dY, dZ, d0, d1, F, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, aJ, d2, d3, jQ, jR, jS, d4, d5, jT int32
	var jU, G, jV, d6, jW, d7, jX, jY, aK, bV, d8, d9, jZ, j0, aL, ea int32
	var eb, bo, ec, j1, j2, j3, ed, ee, j4, j5, aM, ef, r, eg, eh, ei int32
	var f, bW, ej, ek, g, a3, bX, el, j6, j7, b, em, en, eo, ep, eq int32
	var er, j8, j9, es, et, bY, p, eu, ka, kb, ae, kc, kd, ke, ev, kf int32
	var kg, ew, ex, ey, ez, kh, ki, kj, eA, kk, kl, km, kn, eB, eC, ko int32
	var kp, eD, eE, eF, kq, kr, eG, bZ, ks, kt, a4, af, eH, eI, ku, kv int32
	var kw, eJ, kx, ky, eK, eL, eM, eN, kz, kA, ag, eO, kB, kC, kD, eP int32
	var kE, kF, eQ, eR, eS, eT, a5, kG, kH, kI, kJ, z, eU, kK, kL, kM int32
	var kN, kO, eV, kP, kQ, eW, eX, eY, eZ, a6, kR, kS, kT, kU, H, e0 int32
	var kV, kW, kX, kY, e1, kZ, k0, e2, e3, e4, e5, a7, k1, k2, k3, k4 int32
	var I, e6, k5, k6, k7, k8, e7, k9, la, e8, e9, fa, fb, a8, lb, lc int32
	var ld, le, J, fc, lf, lg, lh, li, fd, lj, lk, fe, ff, fg, fh, a9 int32
	var ll, lm, ln, lo, K, fi, lp, lq, lr, ls, fj, lt, lu, fk, fl, fm int32
	var fn, ba, lv, lw, lx, ly, L, fo, lz, lA, lB, lC, fp, lD, lE, fq int32
	var fr, fs, ft, bb, lF, lG, lH, lI, N, fu, lJ, lK, lL, lM, fv, lN int32
	var lO, fw, fx, fy, fz, bc, lP, lQ, lR, lS, A, fA, lT, lU, b0, fB int32
	var lV, lW, lX, fC, lY, lZ, fD, fE, fF, fG, fH, l1, l2, x, l3, l4 int32
	var l5, bd, aN, fI, fJ, fK, fL, fM, fN, l6, l7, l8, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, l9, ma, be, aO, fZ, f0, f1, f2, mb int32
	var mc, md, f3, f4, me, mf, O, mg, f5, mh, f6, mi, mj, f7, f8, f9 int32
	var ga, mk, ml, P, mm, gb, mn, gc, mo, mp, ah, gd, ge, mq, b1, mr int32
	var ai, gf, aP, gg, gh, gi, gj, gk, gl, gm, ms, mt, mu, gn, gp, mv int32
	var mw, Q, mx, gq, my, gr, mz, mA, aj, gs, gt, b2, gu, mB, ak, gv int32
	var aQ, gw, gx, gy, gz, gA, gB, gC, mC, mD, mE, gD, gE, mF, mG, R int32
	var mH, gF, mI, gG, mJ, mK, al, gH, gI, b3, mL, gJ, mM, am, gK, aR int32
	var gL, gM, gN, gO, gP, gQ, gR, mN, mO, mP, gS, gT, mQ, mR, S, mS int32
	var gU, mT, gV, mU, mV, an, gW, gX, mW, b4, mX, ao, gY, aS, gZ, g0 int32
	var g1, g2, g3, g4, g5, mY, mZ, m0, g6, g7, aT, g8, g9, m1, m2, m3 int32
	var ha, hb, hc, hd, he, hf, ap, aq, ar, hg, hh, hi, hj, hk, T, U int32
	var V, W, X, Y, hl, hm, hn, ho, hp, hq, hr, t, u, v, bp, i int32
	var h, j, k, l, n, o, hs, ht, bq, br, bs, bt, bu, bv, hu, hv int32
	var aU, aV, aW, aX, aY, bw, bx, by, bz, bA, hw, hx, as, at, au, av int32
	var hy, hz, B, C, D, hA, hB, hC, hD, hE, b5, b6, hF, hG, m4, m5 int32
	var m6, b7, b8, hH, hI, hJ, hK, d, e, m7, hL, m8, m9, b9, hM, bB int32
	var na, hN, hO, nb, nc, nd, ne, nf, ng, hP, ca int32
	_, _, _, _, _, _, _, _, _, _, _ = hZ, kK, kL, kV, k5, lf, lp, lz, lJ, lT, l3
	hQ = m.G0
	c = hQ - 256
	m.G0 = c
	hR = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[21])))
	if cb == 0 {
		goto aK
	}
	if cb != l0 {
		goto aL
	}
	ca = 0
n:
	m.G0 = c + 256
	return ca
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
aM:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21]))) = l0
	bf = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[22]))) = bf
	bC = 0
	if bf != 0 {
		goto aN
	}
	d = 1
	e = bC
a:
	m7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[21])))
	if hL == 0 {
		goto aO
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[22])))
	if e^1|base.B2i32(m9 == 0) != 0 {
		bB = hL
		goto aP
	}
	b9 = m.G1
	Fn2925(m, b9+4581, d, b9+873)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	if hM == 0 {
		goto f
	}
	bB = hM
aP:
	na = m.G1
	*(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[21]))) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
f:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[21])))
	if ng != 0 {
		goto aQ
	}
	hP = -1
aR:
	ca = hP
	goto n
aL:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+100474)
	a = m.M
	ca = -1
	goto n
aN:
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ce {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ce + 1
aS:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[23]))) = cg
	if cg == 0 {
		d = 1
		e = bC
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[24]))) = ci
	if ci == 0 {
		d = 1
		e = bC
		goto a
	}
	cj = 0
	bD = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[21])))
	hW = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	hX = m.Env.PyObject_SetAttrString(m, hV, bD+88977, hW)
	a = m.M
	if !(cj <= hX) {
		d = 1
		e = cj
		goto a
	}
	hY = m.G7
	bE = *(*int32)(unsafe.Add(a, uint32(hY)))
	if bE&-65536 == 51314688 {
		goto aT
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bE)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bF + 4586
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF + 58431
	cl = c + 48
	hZ = m.Env.PyOS_snprintf(m, cl, int32(200), bF+79963, c+ck)
	a = m.M
	cm = 1
	bG = 0
	h0 = m.Env.PyErr_WarnEx(m, bG, cl, cm)
	a = m.M
	if h0 < bG {
		d = cm
		e = bG
		goto a
	}
aT:
	cn = 0
	h1 = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[25]))) = co
	if co == 0 {
		d = 1
		e = cn
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+107829, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[26]))) = cr
	if cr == 0 {
		d = 1
		e = cp
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+107829, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[27]))) = cu
	if cu == 0 {
		d = 1
		e = cs
		goto a
	}
	bH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5009))
	a = m.M
	if s == bH {
		d = 1
		e = bH
		goto a
	}
	aZ = s + 16
	cv = 0
	cw = cv
	bI = cv
aU:
	h2 = m.G1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2+259760+bI))))
	aw = cw
	bg = h3 | 65280
	Z = bI + 1
aV:
	if bg&1 == 0 {
		goto aW
	}
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+259760+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aw))) = uint8(h5)
	cx = 1
	bi = aw + cx
	bj = Z + cx
aX:
	if 5009 <= uint32(bi) {
		goto aY
	}
	if bg&512 == 0 {
		cw = bi
		bI = bj
		goto aU
	}
	aw = bi
	bg = int32(uint32(bg) >> 1)
	Z = bj
	goto aV
aY:
	if bj != 2952 {
		goto aZ
	}
	bN = 0
	bk = bN
	bO = bN
	bP = bN
a0:
	h9 = m.G1
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(h9+259264+bk))))
	cB = ia & 4095
	cC = 0
	bl = m.Env.PyUnicode_DecodeUTF8(m, aZ+bO, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	if bl == cC {
		bm = bl
		goto o
	}
	if uint32(bP) < 16 {
		bm = bl
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = ib
o:
	if bm != 0 {
		goto a1
	}
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	d = 1
	e = 0
	goto a
aW:
	cy = Z + 2
	h6 = m.G1
	cz = h6 + 259760 + Z
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bJ = cA & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto a2
	}
	bK = cy
	bh = a0
	bL = bJ
q:
	bM = bh + 3
	if bM == 0 {
		goto a3
	}
	base.MemoryCopy(m, aZ+aw, aZ+(aw-(bL+bh))+-3, bM)
a3:
	bi = bM + aw
	bj = bK
	goto aX
a2:
	if !(base.I32_extend8_s(a0) < 0) {
		bK = cy
		bh = a0 & 31
		bL = a0<<2&384 + bJ
		goto q
	}
	h7 = m.G1
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7+259760+Z+2))))
	bK = Z + 3
	bh = h8
	bL = a0<<7&16256 + bJ
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = hJ
	e = hK
	goto a
aZ:
	m4 = m.G1
	m5 = m.G6
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m.Env.PyErr_SetString(m, m6, m4+78467)
	a = m.M
	b7 = 0
	b8 = 1
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hH {
		d = b8
		e = b7
		goto a
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	if hI != 0 {
		d = b8
		e = b7
		goto a
	}
	hJ = b8
	hK = b7
	goto r
a4:
	id = m.G1
	y = aZ + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, y, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[28]))) = cH
	if cH == 0 {
		goto e
	}
	ie = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, y+41, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[29]))) = cI
	if cI == 0 {
		goto e
	}
	ig = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, y+58, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[30]))) = cJ
	if cJ == 0 {
		goto e
	}
	ih = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, y+109, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[31]))) = cK
	if cK == 0 {
		goto e
	}
	ii = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, y+168, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[32]))) = cL
	if cL == 0 {
		goto e
	}
	ij = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, y+268, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[33]))) = cM
	if cM == 0 {
		goto e
	}
	ik = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, y+319, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[34]))) = cN
	if cN == 0 {
		goto e
	}
	il = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, y+340, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[35]))) = cO
	if cO == 0 {
		goto e
	}
	im = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, y+342, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[36]))) = cP
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cQ {
		goto s
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if cR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bQ = 172
a5:
	cS = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in+934516+bQ)))
	ip = m.Env.PyObject_Hash(m, io)
	a = m.M
	if ip == -1 {
		goto a6
	}
	cT = bQ + 4
	if cT == 704 {
		goto a7
	}
	bQ = cT
	goto a5
a1:
	ic = m.G1
	*(*int32)(unsafe.Add(a, uint32(ic+934516+bk+172))) = bm
	cF = bO + cB
	cG = bP + 1
	if cG != 124 {
		bk = bk + 4
		bO = cF
		bP = cG
		goto a0
	}
	goto a4
e:
	b5 = 0
	b6 = 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		d = b6
		e = b5
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG == 0 {
		hJ = b6
		hK = b5
		goto r
	}
	d = b6
	e = b5
	goto a
a7:
	cU = 1
	iq = m.G1
	cV = m.Env.PyLong_FromLong(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[37]))) = cV
	if cV == 0 {
		d = cU
		e = cS
		goto a
	}
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir != 0 {
		goto c
	}
	is = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = is
	cW = 1
	a1 = m.Env.PyTuple_Pack(m, cW, c)
	a = m.M
	if a1 == 0 {
		goto a8
	}
	cX = m.G1
	cY = Fn2907(m, 0, cX+746960, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[38]))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cZ {
		c1 = cY
		goto a9
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0
	if c0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ba:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[38])))
	c1 = iu
a9:
	if c1 != 0 {
		goto t
	}
a8:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto t
	}
	d = cW
	e = 1
	goto a
a6:
	d = 1
	e = cS
	goto a
c:
	hE = 1
	d = hE
	e = hE
	goto a
t:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw != 0 {
		goto c
	}
	bR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[38])))
	c2 = Fn2907(m, ix, bR+747048, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[39]))) = c2
	if c2 != 0 {
		goto bb
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto c
	}
bb:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[40])))
	if iA == 0 {
		goto bc
	}
	bS = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[21])))
	iC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[41])))
	iD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[42])))
	iE = m.Env.PyObject_SetAttr(m, iB, iC, iD)
	a = m.M
	if iE < 0 {
		goto c
	}
bc:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		goto c
	}
	iF = m.G1
	iG = m.Env.PyDict_GetItemString(m, bT, iF+4586)
	a = m.M
	if iG != 0 {
		goto bd
	}
	c3 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[21])))
	iI = m.Env.PyDict_SetItemString(m, bT, c3+4586, iH)
	a = m.M
	if iI < 0 {
		goto c
	}
bd:
	iJ = Fn2908(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn2909(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn2910(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn2911(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	iN = Fn2912(m)
	a = m.M
	if iN < 0 {
		goto c
	}
	E = 1
	iO = Fn2913(m)
	a = m.M
	if !(0 <= iO) {
		d = 1
		e = E
		goto a
	}
	bU = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[43])))
	ax = Fn2914(m, iQ, bU, bU)
	a = m.M
	if ax == 0 {
		d = 5
		e = E
		goto a
	}
	c4 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[22])))
	iS = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ax)
	a = m.M
	if 0 <= iT {
		goto be
	}
	t = 5
	u = ax
	v = bU
d:
	bp = 0
	i = t
	h = u
	j = v
	k = bp
	l = bp
	n = bp
	o = bp
b:
	hs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if l == 0 {
		aU = i
		aV = j
		aW = k
		aX = n
		aY = o
		goto k
	}
	bq = i
	br = j
	bs = k
	bt = l
	bu = n
	bv = o
bf:
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hv
	if hv != 0 {
		aU = bq
		aV = br
		aW = bs
		aX = bu
		aY = bv
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aU = bq
	aV = br
	aW = bs
	aX = bu
	aY = bv
k:
	if aX == 0 {
		as = aU
		at = aV
		au = aW
		av = aY
		goto l
	}
	bw = aU
	bx = aV
	by = aW
	bz = aX
	bA = aY
bg:
	hw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hw {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx
	if hx != 0 {
		as = bw
		at = bx
		au = by
		av = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	as = bw
	at = bx
	au = by
	av = bA
l:
	if av == 0 {
		B = as
		C = at
		D = au
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hy {
		B = as
		C = at
		D = au
		goto j
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hz
	if hz != 0 {
		B = as
		C = at
		D = au
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = as
	C = at
	D = au
j:
	if D == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		d = B
		e = E
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hC {
		d = B
		e = E
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hD
	if hD != 0 {
		d = B
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = E
	goto a
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	bn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[44])))
	ay = Fn2914(m, iV, bn, bn)
	a = m.M
	if ay == 0 {
		d = 6
		e = E
		goto a
	}
	c7 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22])))
	iX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[44])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, ay)
	a = m.M
	if !(0 <= iY) {
		t = 6
		u = ay
		v = bn
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[50])))
	q = Fn2914(m, i4, c+48, 5)
	a = m.M
	if q == 0 {
		d = 7
		e = E
		goto a
	}
	a2 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[49])))
	db = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[47])))
	dd = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	w = 7
	de = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	aA = Fn2915(m, q, de)
	a = m.M
	if aA == 0 {
		t = w
		u = q
		v = bn
		goto d
	}
	df = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[22])))
	i7 = m.Env.PyDict_SetItem(m, i6, de, aA)
	a = m.M
	if i7 < df {
		V = w
		W = q
		X = df
		Y = aA
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	aB = Fn2915(m, q, dd)
	a = m.M
	if aB == 0 {
		T = w
		U = q
		goto h
	}
	di = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[22])))
	ja = m.Env.PyDict_SetItem(m, i9, dd, aB)
	a = m.M
	if ja < di {
		V = w
		W = q
		X = di
		Y = aB
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dj {
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	aC = Fn2915(m, q, dc)
	a = m.M
	if aC == 0 {
		T = w
		U = q
		goto h
	}
	dl = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[22])))
	jd = m.Env.PyDict_SetItem(m, jc, dc, aC)
	a = m.M
	if jd < dl {
		V = w
		W = q
		X = dl
		Y = aC
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	aD = Fn2915(m, q, db)
	a = m.M
	if aD == 0 {
		T = w
		U = q
		goto h
	}
	do = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[22])))
	jg = m.Env.PyDict_SetItem(m, jf, db, aD)
	a = m.M
	if jg < do {
		V = w
		W = q
		X = do
		Y = aD
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto A
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dq
	if dq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = Fn2915(m, q, da)
	a = m.M
	if aE == 0 {
		T = w
		U = q
		goto h
	}
	dr = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[22])))
	jj = m.Env.PyDict_SetItem(m, ji, da, aE)
	a = m.M
	if jj < dr {
		V = w
		W = q
		X = dr
		Y = aE
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto C
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	dw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[52])))
	aa = Fn2914(m, jl, c+48, 1)
	a = m.M
	if aa != 0 {
		goto bh
	}
	d = 14
	e = 1
	goto a
D:
	i = hm
	h = hn
	j = ho
	k = hp
	l = hq
	n = 0
	o = hr
	goto b
g:
	hl = 0
	hm = V
	hn = W
	ho = X
	hp = hl
	hq = Y
	hr = hl
	goto D
h:
	t = T
	u = U
	v = 0
	goto d
bh:
	dx = 14
	jm = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[51])))
	aF = Fn2915(m, aa, dy)
	a = m.M
	if aF == 0 {
		T = dx
		U = aa
		goto h
	}
	dz = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[22])))
	jp = m.Env.PyDict_SetItem(m, jo, dy, aF)
	a = m.M
	if jp < dz {
		V = dx
		W = aa
		X = dz
		Y = aF
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto F
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	dE = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[54])))
	ab = Fn2914(m, jr, c+48, 1)
	a = m.M
	if ab == 0 {
		d = 15
		e = 1
		goto a
	}
	dF = 15
	js = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[53])))
	aG = Fn2915(m, ab, dG)
	a = m.M
	if aG == 0 {
		T = dF
		U = ab
		goto h
	}
	dH = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[22])))
	jv = m.Env.PyDict_SetItem(m, ju, dG, aG)
	a = m.M
	if jv < dH {
		V = dF
		W = ab
		X = dH
		Y = aG
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dM = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[56])))
	ac = Fn2914(m, jx, c+48, 1)
	a = m.M
	if ac == 0 {
		d = 16
		e = 1
		goto a
	}
	dN = 16
	jy = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[55])))
	aH = Fn2915(m, ac, dO)
	a = m.M
	if aH == 0 {
		T = dN
		U = ac
		goto h
	}
	dP = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[22])))
	jB = m.Env.PyDict_SetItem(m, jA, dO, aH)
	a = m.M
	if jB < dP {
		V = dN
		W = ac
		X = dP
		Y = aH
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	dU = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[58])))
	ad = Fn2914(m, jD, c+48, 1)
	a = m.M
	if ad == 0 {
		d = 17
		e = 1
		goto a
	}
	dV = 17
	jE = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[57])))
	aI = Fn2915(m, ad, dW)
	a = m.M
	if aI == 0 {
		T = dV
		U = ad
		goto h
	}
	dX = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[22])))
	jH = m.Env.PyDict_SetItem(m, jG, dW, aI)
	a = m.M
	if jH < dX {
		em = dV
		en = ad
		eo = aI
		ep = dX
		goto K
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	F = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jP
	aJ = Fn2916(m, c+48, 8)
	a = m.M
	if aJ != 0 {
		goto bi
	}
	d = 19
	e = 1
	goto a
N:
	d = 30
	e = 1
	goto a
O:
	i = 96
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
P:
	hk = 0
	bq = hg
	br = hk
	bs = hk
	bt = hh
	bu = hi
	bv = hj
	goto bf
bj:
	if f == r {
		goto Q
	}
	er = 0
	j8 = m.G1
	j9 = m.Env.PyDict_SetItemString(m, b, j8+89309, r)
	a = m.M
	if er <= j9 {
		goto Q
	}
	i = a3
	h = g
	j = er
	k = 0
	l = f
	n = b
	o = r
	goto b
K:
	eq = 0
	hm = em
	hn = en
	ho = eq
	hp = eq
	hq = eo
	hr = ep
	goto D
bi:
	d2 = 0
	d3 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[22])))
	jR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[64])))
	jS = m.Env.PyDict_SetItem(m, jQ, jR, aJ)
	a = m.M
	if !(d2 <= jS) {
		t = 19
		u = aJ
		v = d2
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto R
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[43])))
	G = Fn2917(m, jU)
	a = m.M
	if G == 0 {
		goto N
	}
	jV = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[65])))
	jW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if d7 == 0 {
		goto bk
	}
	jX = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, G, d6)
	a = m.M
	aK = jX
bl:
	if aK != 0 {
		goto bm
	}
	bV = 0
	bw = 30
	bx = bV
	by = bV
	bz = G
	bA = bV
	goto bg
bk:
	jY = m.Env.PyObject_GetAttr(m, G, d6)
	a = m.M
	aK = jY
	goto bl
bm:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto S
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	aL = Fn2918(m, aK, c+52, -2147483647)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if aL == 0 {
		goto N
	}
	bo = 0
	ec = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[22])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[67])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, aL)
	a = m.M
	if !(bo <= j3) {
		t = 30
		u = aL
		v = bo
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[46])))
	aM = Fn2917(m, j5)
	a = m.M
	if aM == 0 {
		d = 33
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	ef = 33
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		t = ef
		u = aM
		v = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
bn:
	f = Fn2919(m, r)
	a = m.M
	if f == 0 {
		bW = 0
		i = ef
		h = r
		j = bo
		k = bW
		l = bW
		n = bW
		o = r
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	g = Fn2920(m, f)
	a = m.M
	if g == 0 {
		hg = 33
		hh = f
		hi = 0
		hj = r
		goto P
	}
	a3 = 33
	bX = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[59])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	b = Fn2921(m, g, f, el, el, j6, j7)
	a = m.M
	if b != 0 {
		goto bj
	}
	em = a3
	en = g
	eo = f
	ep = r
	goto K
Q:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto X
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bY = 0
	p = m.Env.PyList_New(m, bY)
	a = m.M
	if p == 0 {
		eu = 0
		i = a3
		h = g
		j = bY
		k = eu
		l = f
		n = b
		o = eu
		goto b
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[57])))
	ae = Fn2917(m, kb)
	a = m.M
	if ae == 0 {
		i = 93
		h = g
		j = bY
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kd = m.G9
	ke = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[70])))
	if kc != kd {
		goto bo
	}
	kf = m.Env.PyDict_SetItem(m, b, ev, ae)
	a = m.M
	ew = kf
bp:
	ex = 0
	if ex <= ew {
		goto bq
	}
	i = 93
	h = g
	j = ex
	k = ae
	l = f
	n = b
	o = p
	goto b
bo:
	kg = m.Env.PyObject_SetItem(m, b, ev, ae)
	a = m.M
	ew = kg
	goto bp
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G9
	kj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[71])))
	if kh != ki {
		goto br
	}
	kk = m.G14
	kl = m.Env.PyDict_SetItem(m, b, eA, kk)
	a = m.M
	eB = kl
bs:
	eC = 0
	if eC <= eB {
		goto bt
	}
	i = 94
	h = g
	j = eC
	k = 0
	l = f
	n = b
	o = p
	goto b
br:
	km = m.G14
	kn = m.Env.PyObject_SetItem(m, b, eA, km)
	a = m.M
	eB = kn
	goto bs
bt:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kp = m.G9
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[72])))
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[73])))
	if ko != kp {
		goto bu
	}
	kq = m.Env.PyDict_SetItem(m, b, eF, eE)
	a = m.M
	eG = kq
bv:
	bZ = 0
	if bZ <= eG {
		goto bw
	}
	i = 95
	h = g
	j = bZ
	k = 0
	l = f
	n = b
	o = p
	goto b
bu:
	kr = m.Env.PyObject_SetItem(m, b, eF, eE)
	a = m.M
	eG = kr
	goto bv
bw:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[53])))
	a4 = Fn2917(m, kt)
	a = m.M
	if a4 == 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	af = Fn2918(m, a4, c+52, -2147483648)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto Z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	if af == 0 {
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kv = m.G9
	kw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[74])))
	if ku != kv {
		goto bx
	}
	kx = m.Env.PyDict_SetItem(m, b, eJ, af)
	a = m.M
	eK = kx
by:
	eL = 0
	if eL <= eK {
		goto bz
	}
	i = 96
	h = g
	j = eL
	k = af
	l = f
	n = b
	o = p
	goto b
bx:
	ky = m.Env.PyObject_SetItem(m, b, eJ, af)
	a = m.M
	eK = ky
	goto by
bz:
	eM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[55])))
	ag = Fn2917(m, kA)
	a = m.M
	if ag == 0 {
		eO = 0
		i = 97
		h = g
		j = eO
		k = eO
		l = f
		n = b
		o = p
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kC = m.G9
	kD = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[75])))
	if kB != kC {
		goto bA
	}
	kE = m.Env.PyDict_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kE
bB:
	eR = 0
	if eR <= eQ {
		goto bC
	}
	i = 97
	h = g
	j = eR
	k = ag
	l = f
	n = b
	o = p
	goto b
bA:
	kF = m.Env.PyObject_SetItem(m, b, eP, ag)
	a = m.M
	eQ = kF
	goto bB
bC:
	eS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a5 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[22])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[77])))
	z = Fn2922(m, a5+746832, kG, kH, kI, kJ)
	a = m.M
	if z == 0 {
		eU = 0
		i = 99
		h = g
		j = eU
		k = eU
		l = f
		n = b
		o = p
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	kL = m.Env.PyList_Append(m, p, z)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kN = m.G9
	kO = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[78])))
	if kM != kN {
		goto bD
	}
	kP = m.Env.PyDict_SetItem(m, b, eV, z)
	a = m.M
	eW = kP
bE:
	eX = 0
	if eX <= eW {
		goto bF
	}
	i = 99
	h = g
	j = eX
	k = z
	l = f
	n = b
	o = p
	goto b
bD:
	kQ = m.Env.PyObject_SetItem(m, b, eV, z)
	a = m.M
	eW = kQ
	goto bE
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	a6 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[79])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[68])))
	kT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[22])))
	kU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[80])))
	H = Fn2922(m, a6+746848, kR, kS, kT, kU)
	a = m.M
	if H == 0 {
		e0 = 0
		i = 106
		h = g
		j = e0
		k = e0
		l = f
		n = b
		o = p
		goto b
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kX = m.G9
	kY = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[81])))
	if kW != kX {
		goto bG
	}
	kZ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kZ
bH:
	e3 = 0
	if e3 <= e2 {
		goto bI
	}
	i = 106
	h = g
	j = e3
	k = H
	l = f
	n = b
	o = p
	goto b
bG:
	k0 = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = k0
	goto bH
bI:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	a7 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[82])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[68])))
	k3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[22])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	I = Fn2922(m, a7+746864, k1, k2, k3, k4)
	a = m.M
	if I == 0 {
		e6 = 0
		i = 124
		h = g
		j = e6
		k = e6
		l = f
		n = b
		o = p
		goto b
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k7 = m.G9
	k8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[84])))
	if k6 != k7 {
		goto bJ
	}
	k9 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k9
bK:
	e9 = 0
	if e9 <= e8 {
		goto bL
	}
	i = 124
	h = g
	j = e9
	k = I
	l = f
	n = b
	o = p
	goto b
bJ:
	la = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = la
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	a8 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[85])))
	lc = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[68])))
	ld = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[22])))
	le = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[86])))
	J = Fn2922(m, a8+746880, lb, lc, ld, le)
	a = m.M
	if J == 0 {
		fc = 0
		i = 137
		h = g
		j = fc
		k = fc
		l = f
		n = b
		o = p
		goto b
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G9
	li = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[87])))
	if lg != lh {
		goto bM
	}
	lj = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = lj
bN:
	ff = 0
	if ff <= fe {
		goto bO
	}
	i = 137
	h = g
	j = ff
	k = J
	l = f
	n = b
	o = p
	goto b
bM:
	lk = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lk
	goto bN
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	a9 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[88])))
	lm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	ln = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	lo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	K = Fn2922(m, a9+746896, ll, lm, ln, lo)
	a = m.M
	if K == 0 {
		fi = 0
		i = 157
		h = g
		j = fi
		k = fi
		l = f
		n = b
		o = p
		goto b
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lr = m.G9
	ls = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[90])))
	if lq != lr {
		goto bP
	}
	lt = m.Env.PyDict_SetItem(m, b, fj, K)
	a = m.M
	fk = lt
bQ:
	fl = 0
	if fl <= fk {
		goto bR
	}
	i = 157
	h = g
	j = fl
	k = K
	l = f
	n = b
	o = p
	goto b
bP:
	lu = m.Env.PyObject_SetItem(m, b, fj, K)
	a = m.M
	fk = lu
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	ba = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[91])))
	lw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	lx = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[22])))
	ly = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[92])))
	L = Fn2922(m, ba+746912, lv, lw, lx, ly)
	a = m.M
	if L == 0 {
		fo = 0
		i = 172
		h = g
		j = fo
		k = fo
		l = f
		n = b
		o = p
		goto b
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lB = m.G9
	lC = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[93])))
	if lA != lB {
		goto bS
	}
	lD = m.Env.PyDict_SetItem(m, b, fp, L)
	a = m.M
	fq = lD
bT:
	fr = 0
	if fr <= fq {
		goto bU
	}
	i = 172
	h = g
	j = fr
	k = L
	l = f
	n = b
	o = p
	goto b
bS:
	lE = m.Env.PyObject_SetItem(m, b, fp, L)
	a = m.M
	fq = lE
	goto bT
bU:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bb = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94])))
	lG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[68])))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[22])))
	lI = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[95])))
	N = Fn2922(m, bb+746928, lF, lG, lH, lI)
	a = m.M
	if N == 0 {
		fu = 0
		i = 193
		h = g
		j = fu
		k = fu
		l = f
		n = b
		o = p
		goto b
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lL = m.G9
	lM = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[96])))
	if lK != lL {
		goto bV
	}
	lN = m.Env.PyDict_SetItem(m, b, fv, N)
	a = m.M
	fw = lN
bW:
	fx = 0
	if fx <= fw {
		goto bX
	}
	i = 193
	h = g
	j = fx
	k = N
	l = f
	n = b
	o = p
	goto b
bV:
	lO = m.Env.PyObject_SetItem(m, b, fv, N)
	a = m.M
	fw = lO
	goto bW
bX:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto ai
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bc = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[97])))
	lQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	lR = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	lS = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[98])))
	A = Fn2922(m, bc+746944, lP, lQ, lR, lS)
	a = m.M
	if A == 0 {
		fA = 0
		i = 211
		h = g
		j = fA
		k = fA
		l = f
		n = b
		o = p
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	lU = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = b0
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fB + 1
bY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lW = m.G9
	lX = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[100])))
	if lV != lW {
		goto bZ
	}
	lY = m.Env.PyDict_SetItem(m, b, fC, A)
	a = m.M
	fD = lY
b0:
	fE = 0
	if fE <= fD {
		goto b1
	}
	i = 211
	h = g
	j = fE
	k = A
	l = f
	n = b
	o = p
	goto b
bZ:
	lZ = m.Env.PyObject_SetItem(m, b, fC, A)
	a = m.M
	fD = lZ
	goto b0
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	fH = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[59])))
	x = Fn2923(m, g, l2, f, b)
	a = m.M
	if x == 0 {
		i = a3
		h = g
		j = fH
		k = 0
		l = f
		n = b
		o = p
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[47])))
	bd = Fn2917(m, l5)
	a = m.M
	if bd == 0 {
		i = 32
		h = g
		j = fH
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aN = Fn2918(m, bd, c+52, -2147483647)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ak:
	if aN == 0 {
		i = 32
		h = g
		j = 0
		k = x
		l = f
		n = b
		o = p
		goto b
	}
	Fn2924(m, p, x)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	fM = 0
	fN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[22])))
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[59])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, aN)
	a = m.M
	if l8 < fM {
		i = a3
		h = g
		j = aN
		k = x
		l = f
		n = b
		o = fM
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fO {
		goto am
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fP
	if fP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fQ {
		goto an
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fR
	if fR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fS {
		goto ao
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	if fT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	fU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	fY = 233
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[59])))
	be = Fn2917(m, ma)
	a = m.M
	if be == 0 {
		d = fY
		e = 1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aO = Fn2918(m, be, c+52, -2147483648)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	if aO == 0 {
		d = fY
		e = 1
		goto a
	}
	f1 = 0
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[22])))
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[60])))
	md = m.Env.PyDict_SetItem(m, mb, mc, aO)
	a = m.M
	if f1 <= md {
		goto b2
	}
	ap = 233
	aq = aO
	ar = f1
i:
	hg = ap
	hh = aq
	hi = ar
	hj = 0
	goto P
b2:
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[60])))
	O = Fn2917(m, mf)
	a = m.M
	if O == 0 {
		d = 235
		e = 1
		goto a
	}
	mg = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[74])))
	mh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if f6 == 0 {
		goto b3
	}
	mi = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, O, f5, 0)
	a = m.M
	f7 = mi
b4:
	f8 = 0
	if f8 <= f7 {
		goto b5
	}
	ap = 235
	aq = O
	ar = f8
	goto i
b3:
	mj = m.Env.PyObject_SetAttr(m, O, f5, int32(0))
	a = m.M
	f7 = mj
	goto b4
b5:
	f9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f9 {
		goto at
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ga
	if ga != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[60])))
	P = Fn2917(m, ml)
	a = m.M
	if P == 0 {
		d = 236
		e = 1
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[101])))
	mn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto b6
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, P, gb)
	a = m.M
	ah = mo
b7:
	if ah != 0 {
		goto b8
	}
	t = 236
	u = P
	v = 0
	goto d
b6:
	mp = m.Env.PyObject_GetAttr(m, P, gb)
	a = m.M
	ah = mp
	goto b7
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	mq = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mq
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b1
	mr = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[102])))
	if ai == b1 {
		gk = ah
		goto b9
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gf {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf + 1
ca:
	aP = m.Env.PyObject_Vectorcall(m, ah, c+52, int32(-2147483648), ai)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	gi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	if aP != 0 {
		goto cb
	}
	gk = 0
b9:
	B = 236
	C = b1
	D = gk
	goto j
cb:
	gl = 0
	gm = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[22])))
	mt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[61])))
	mu = m.Env.PyDict_SetItem(m, ms, mt, aP)
	a = m.M
	if !(gl <= mu) {
		ap = 236
		aq = aP
		ar = gl
		goto i
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto ax
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gp
	if gp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[60])))
	Q = Fn2917(m, mw)
	a = m.M
	if Q == 0 {
		d = 237
		e = 1
		goto a
	}
	mx = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[101])))
	my = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gr == 0 {
		goto cc
	}
	mz = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, Q, gq)
	a = m.M
	aj = mz
cd:
	if aj != 0 {
		goto ce
	}
	t = 237
	u = Q
	v = 0
	goto d
cc:
	mA = m.Env.PyObject_GetAttr(m, Q, gq)
	a = m.M
	aj = mA
	goto cd
ce:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	gu = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mB
	ak = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[104])))
	if ak == b2 {
		gA = aj
		goto cf
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv + 1
cg:
	aQ = m.Env.PyObject_Vectorcall(m, aj, c+52, int32(-2147483648), ak)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto az
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	gy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gy {
		goto aA
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gz
	if gz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	if aQ != 0 {
		goto ch
	}
	gA = 0
cf:
	hc = 237
	hd = gA
	he = b2
ci:
	hf = 0
	aU = hc
	aV = hf
	aW = hf
	aX = hd
	aY = he
	goto k
ch:
	gB = 0
	gC = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[22])))
	mD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[62])))
	mE = m.Env.PyDict_SetItem(m, mC, mD, aQ)
	a = m.M
	if !(gB <= mE) {
		ap = 237
		aq = aQ
		ar = gB
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[60])))
	R = Fn2917(m, mG)
	a = m.M
	if R == 0 {
		d = 238
		e = 1
		goto a
	}
	mH = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[101])))
	mI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gG == 0 {
		goto cj
	}
	mJ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, R, gF)
	a = m.M
	al = mJ
ck:
	if al != 0 {
		goto cl
	}
	t = 238
	u = R
	v = 0
	goto d
cj:
	mK = m.Env.PyObject_GetAttr(m, R, gF)
	a = m.M
	al = mK
	goto ck
cl:
	gH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b3
	mL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mL
	gJ = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mM
	am = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[105])))
	if am == b3 {
		gP = al
		goto cm
	}
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gK + 1
cn:
	aR = m.Env.PyObject_Vectorcall(m, al, c+52, int32(-2147483648), am)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aD
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	gN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	if aR != 0 {
		goto co
	}
	gP = 0
cm:
	B = 238
	C = b3
	D = gP
	goto j
co:
	gQ = 0
	gR = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[22])))
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[63])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aR)
	a = m.M
	if !(gQ <= mP) {
		ap = 238
		aq = aR
		ar = gQ
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gS {
		goto aF
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gT
	if gT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[62])))
	S = Fn2917(m, mR)
	a = m.M
	if S == 0 {
		d = 239
		e = 1
		goto a
	}
	mS = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[101])))
	mT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gV == 0 {
		goto cp
	}
	mU = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, S, gU)
	a = m.M
	an = mU
cq:
	if an != 0 {
		goto cr
	}
	t = 239
	u = S
	v = 0
	goto d
cp:
	mV = m.Env.PyObject_GetAttr(m, S, gU)
	a = m.M
	an = mV
	goto cq
cr:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto aG
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	mW = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b4
	mX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[106])))
	if ao == b4 {
		g3 = an
		goto cs
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY + 1
ct:
	aS = m.Env.PyObject_Vectorcall(m, an, c+52, int32(-2147483648), ao)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gZ {
		goto aH
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g0
	if g0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g1 {
		goto aI
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g2
	if g2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	if aS != 0 {
		goto cu
	}
	g3 = 0
cs:
	hc = 239
	hd = g3
	he = b4
	goto ci
cu:
	g4 = 0
	g5 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[22])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[107])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, aS)
	a = m.M
	if !(g4 <= m0) {
		ap = 239
		aq = aS
		ar = g4
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g6 {
		goto aJ
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g7
	if g7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto c
	}
	g8 = 0
	g9 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[22])))
	m2 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[108])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, aT)
	a = m.M
	if !(g8 <= m3) {
		ap = 1
		aq = aT
		ar = g8
		goto i
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ha {
		goto f
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hb
	if hb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
aO:
	nb = m.Env.PyErr_Occurred(m)
	a = m.M
	if nb != 0 {
		goto f
	}
	nc = m.G1
	nd = m.G3
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetString(m, ne, nc+4581)
	a = m.M
	goto f
aQ:
	hP = 0
	goto aR
}
func Fn6957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, i9, b, ja, S, bM, bN, cN, bO, cO, bP, cP, bQ, jb, jc, jd int32
	var bR, cQ, je, jf, cR, jg, jh, ji, jj, cS, jk, jl, jm, jn, cT, jo int32
	var jp, jq, jr, cU, js, jt, ju, jv, cV, jw, jx, jy, jz, bS, cW, jA int32
	var jB, cX, jC, jD, jE, jF, cY, jG, jH, jI, jJ, cZ, jK, jL, jM, jN int32
	var c0, jO, jP, jQ, jR, c1, jS, jT, jU, jV, c2, jW, jX, jY, jZ, c3 int32
	var j0, j1, j2, j3, c4, j4, j5, j6, j7, c5, j8, j9, ka, kb, c6, kc int32
	var kd, ke, kf, c7, kg, kh, ki, bT, c8, kj, kk, c9, kl, km, kn, ko int32
	var da, kp, kq, kr, ks, db, kt, ku, kv, kw, dc, kx, ky, kz, bU, dd int32
	var de, bb, df, as, dg, kA, dh, kB, di, at, dj, kC, dk, kD, dl, au int32
	var kE, bV, kF, bW, kG, bX, dm, bY, dn, bZ, do, kH, b0, dp, kI, kJ int32
	var dq, kK, kL, kM, kN, dr, kO, kP, kQ, kR, ds, kS, kT, kU, kV, dt int32
	var kW, kX, kY, kZ, du, k0, k1, k2, k3, b1, dv, k4, k5, dw, k6, k7 int32
	var k8, k9, dx, la, lb, lc, ld, dy, le, lf, lg, lh, dz, li, lj, lk int32
	var ll, dA, lm, ln, lo, lp, dB, lq, lr, ls, lt, dC, lu, lv, lw, lx int32
	var dD, ly, lz, lA, lB, dE, lC, lD, lE, lF, dF, lG, lH, lI, lJ, dG int32
	var lK, lL, lM, b2, dH, lN, lO, dI, lP, lQ, lR, lS, dJ, lT, lU, lV int32
	var lW, dK, lX, lY, lZ, l4, dL, l5, l6, l7, b3, dM, dN, bc, dO, b4 int32
	var dP, l8, dQ, l9, dR, b5, dS, ma, dT, mb, dU, bd, mc, md, me, ac int32
	var ad, U, mf, mg, ae, N, mh, mi, O, mj, mk, ml, mm, mn, mo, mp int32
	var mq, P, mr, ms, mt, af, ag, mu, mv, mw, mx, c, l, dV, my, mz int32
	var mA, mB, dW, dX, dY, mC, dZ, mD, d0, mE, mF, C, av, k, mG, mH int32
	var mI, mJ, d1, d2, d3, d4, d5, d6, ah, aw, mK, d7, b6, d8, D, mL int32
	var d9, mM, ea, mN, mO, o, b7, mP, mQ, mR, mS, mT, mU, mV, mW, be int32
	var eb, ec, ed, b8, mX, bf, ee, ef, eg, q, eh, ei, ej, p, mY, mZ int32
	var ek, b9, m0, m1, m2, m3, m4, m5, m6, m7, m8, el, m9, ca, na, ax int32
	var em, en, nb, nc, nd, eo, E, ne, ep, nf, eq, ng, nh, ai, bg, ni int32
	var nj, cb, cc, er, es, et, eu, ay, aj, ev, ew, ex, n, ey, ez, eA int32
	var eB, eC, eD, cd, nk, eE, nl, eF, nm, nn, r, eG, bh, no, np, h int32
	var eH, ce, eI, eJ, eK, nq, nr, ns, nt, eL, eM, nu, nv, nw, cf, cg int32
	var V, eN, eO, nx, ny, eP, bi, eQ, eR, eS, eT, eU, eV, nz, eW, nA int32
	var eX, nB, nC, s, eY, bj, nD, nE, i, eZ, ch, e0, e1, e2, nF, nG int32
	var nH, nI, e3, e4, e5, e6, nJ, nK, e7, bk, e8, e9, fa, fb, fc, fd int32
	var nL, fe, nM, ff, nN, nO, t, fg, bl, nP, nQ, j, fh, ci, fi, fj int32
	var fk, nR, nS, nT, nU, fl, fm, fn, fo, nV, nW, fp, bm, fq, fr, fs int32
	var ft, fu, nX, cj, nY, az, fv, fw, nZ, n0, n1, fx, F, n2, fy, n3 int32
	var fz, n4, n5, ak, n6, n7, ck, cl, fA, fB, fC, fD, aA, fE, fF, al int32
	var fG, G, fH, fI, fJ, fK, fL, fM, fN, H, n8, fO, n9, oa, ob, fP int32
	var oc, fQ, od, fR, oe, of, W, fS, fT, aB, T, bn, fU, fV, e, d int32
	var aC, fW, og, oh, oi, fX, oj, ok, ol, fY, om, on, oo, fZ, op, oq int32
	var or, f0, os, ot, ou, f1, ov, ow, ox, f2, oy, oz, oA, f3, oB, oC int32
	var oD, cm, oE, oF, oG, oH, oI, oJ, oK, f4, f5, f6, f7, oL, f8, oM int32
	var f9, oN, oO, I, aD, J, ga, oP, oQ, oR, gb, gc, gd, oS, oT, oU int32
	var ge, oV, oW, oX, gf, oY, oZ, o0, gg, o1, o2, o3, gh, o4, o5, o6 int32
	var gi, o7, o8, o9, gj, pa, pb, pc, cn, pd, pe, pf, pg, ph, pi, pj int32
	var gk, gl, gm, gn, pk, gp, pl, gq, pm, pn, K, aE, L, gr, po, pp int32
	var pq, gs, gt, gu, pr, ps, pt, co, pu, pv, pw, px, gv, py, gw, pz int32
	var pA, X, gx, pB, pC, pD, gy, gz, gA, pE, pF, pG, gB, pH, pI, pJ int32
	var bo, pK, pL, pM, pN, pO, Q, pP, gC, pQ, gD, pR, pS, am, pT, pU int32
	var cp, cq, gE, gF, gG, gH, cr, aF, gI, gJ, an, gK, gL, gM, gN, gO int32
	var pV, pW, pX, gP, gQ, gR, pY, pZ, R, p0, gS, p1, gT, p2, p3, ao int32
	var p4, p5, cs, ct, gU, gV, gW, gX, aG, gY, gZ, cu, ap, g0, g1, g2 int32
	var g3, g4, p6, p7, p8, g5, g6, g7, p9, cv, qa, qb, aH, aI, g8, g9 int32
	var cw, cx, ha, hb, Y, bp, bq, aJ, aq, hc, hd, he, hf, hg, hh, qc int32
	var hi, qd, hj, qe, qf, Z, qg, hk, hl, hm, hn, qh, qi, br, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bs, hC, hD, hE int32
	var hF, hG, hH, hI, bt, bu, bv, bw, f, g, cy, cz, aK, aL, aM, cA int32
	var cB, cC, cD, aN, aO, aP, aQ, aR, aS, aT, bx, aU, aV, hJ, hK, aW int32
	var hL, aX, aY, hM, hN, aZ, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, cE, cF, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, cG, ii, ij, by, bz, ik, il, im, in, io, ip int32
	var iq, ir, cH, cI, ar, u, v, w, x, y, z, A, B, is, it, iu int32
	var iv, aa, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, ba, ab, iZ, i0, cJ, bJ, i1, i2, i3, cK, bK, qj, qk, ql int32
	var cL, bL, i4, i5, i6, i7, i8 int32
	_, _, _ = me, m8, ql
	cM = 0
	i9 = m.G0
	b = i9 - 336
	m.G0 = b
	base.MemoryFill(m, b+208, cM, int32(120))
	ja = m.G1
	base.MemoryCopy(m, b+80, ja+820864, int32(124))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cM {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto p
	}
	if bM == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto a0
	default:
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 62654
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 29282
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, bd+107209, b+16)
	a = m.M
p:
	cL = 0
a2:
	bL = *(*int32)(unsafe.Add(a, uint32(b+208+cL)))
	if bL == 0 {
		goto q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i4 {
		goto q
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i5
	if i5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
q:
	i6 = cL + 4
	if i6 != 120 {
		cL = i6
		goto a2
	}
	i7 = m.G1
	Fn6255(m, i7+62585, 3401, i7+2714)
	a = m.M
	i8 = 0
a3:
	m.G0 = b + 336
	return i8
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 62654
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 29282
	qj = m.G16
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, bK+107209, b+48)
	a = m.M
	goto p
c:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+304))
	N = *(*int32)(unsafe.Add(a, uint32(b)+300))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+292))
	O = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+276))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	P = *(*int32)(unsafe.Add(a, uint32(b)+252))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+236))
	af = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dV + 1
a4:
	my = m.G26
	if N == my {
		goto W
	}
	mz = m.G14
	if N == mz {
		goto W
	}
	mA = m.G5
	if N != mA {
		goto a5
	}
W:
	mB = m.G26
	dX = base.B2i32(N == mB)
a6:
	if dX == 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		k = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dY + 1
	k = N
e:
	mG = m.G26
	if l == mG {
		goto X
	}
	mH = m.G14
	if l == mH {
		goto X
	}
	mI = m.G5
	if l != mI {
		goto a8
	}
X:
	mJ = m.G26
	d4 = base.B2i32(l == mJ)
a9:
	if d4 == 0 {
		goto ba
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		D = l
		goto bb
	}
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	d7 = l
	b6 = d6
bc:
	if 1073741823 < b6 {
		goto Y
	}
	d8 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	D = d7
bb:
	mL = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[111])))
	mM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ea == 0 {
		goto bd
	}
	mN = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	o = mN
be:
	b7 = 0
	if o != 0 {
		goto bf
	}
	it = D
	iu = b7
	iv = 3459
bg:
	aa = 0
	iw = it
	ix = iu
	iy = aa
	iz = aa
	iA = aa
	iB = aa
	iC = iv
	iD = aa
	iE = aa
	iF = aa
bh:
	iG = m.G1
	Fn6255(m, iG+62585, iC, iG+2714)
	a = m.M
	bA = iw
	bB = ix
	bC = iy
	bD = iz
	bE = iA
	bF = iB
	bG = iD
	bH = iE
	bI = iF
s:
	a0 = 0
	a1 = bA
	a2 = bB
	a3 = bC
	a4 = bD
	a5 = bE
	a6 = bF
	a7 = bG
	a8 = bH
	a9 = bI
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iH {
		goto Z
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iI
	if iI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if a7 == 0 {
		goto t
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iJ {
		goto t
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iK
	if iK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if a4 == 0 {
		goto u
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iL {
		goto u
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iM
	if iM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	if a3 == 0 {
		goto v
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iN {
		goto v
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iO
	if iO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	if a6 == 0 {
		goto w
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iP {
		goto w
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iQ
	if iQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iR {
		goto x
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iS
	if iS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a5 == 0 {
		goto y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iT {
		goto y
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iU
	if iU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	if a9 == 0 {
		goto z
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iV {
		goto z
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iW
	if iW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if a2 == 0 {
		ba = a0
		ab = a1
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iX {
		ba = a0
		ab = a1
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iY
	if iY != 0 {
		ba = a0
		ab = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ba = a0
	ab = a1
j:
	iZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iZ {
		goto aa
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i0
	if i0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	cJ = 0
bj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+208+cJ)))
	if bJ == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
A:
	i3 = cJ + 4
	if i3 != 120 {
		cJ = i3
		goto bj
	}
	i8 = ba
	goto a3
S:
	if l2 != 3 {
		goto a1
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = do + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	kH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kH != 0 {
		goto bn
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dp + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
bn:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if kI != 0 {
		goto bp
	}
	kJ = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < dq {
		goto bq
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = dq + 1
bq:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kL
bp:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if kM != 0 {
		goto br
	}
	kN = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < dr {
		goto bs
	}
	kO = m.G5
	*(*int32)(unsafe.Add(a, uint32(kO))) = dr + 1
bs:
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = kP
br:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if kQ != 0 {
		goto bt
	}
	kR = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < ds {
		goto bu
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = ds + 1
bu:
	kT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = kT
bt:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if kU != 0 {
		goto bv
	}
	kV = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < dt {
		goto bw
	}
	kW = m.G5
	*(*int32)(unsafe.Add(a, uint32(kW))) = dt + 1
bw:
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kX
bv:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if kY != 0 {
		goto bx
	}
	kZ = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < du {
		goto by
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = du + 1
by:
	k1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k1
bx:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if k2 != 0 {
		goto bz
	}
	k3 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[109])))
	dv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
bz:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if k4 != 0 {
		goto bB
	}
	k5 = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < dw {
		goto bC
	}
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k6))) = dw + 1
bC:
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k7
bB:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if k8 != 0 {
		goto bD
	}
	k9 = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < dx {
		goto bE
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = dx + 1
bE:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lb
bD:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if lc != 0 {
		goto bF
	}
	ld = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < dy {
		goto bG
	}
	le = m.G5
	*(*int32)(unsafe.Add(a, uint32(le))) = dy + 1
bG:
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lf
bF:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if lg != 0 {
		goto bH
	}
	lh = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < dz {
		goto bI
	}
	li = m.G5
	*(*int32)(unsafe.Add(a, uint32(li))) = dz + 1
bI:
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lj
bH:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if lk != 0 {
		goto bJ
	}
	ll = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < dA {
		goto bK
	}
	lm = m.G5
	*(*int32)(unsafe.Add(a, uint32(lm))) = dA + 1
bK:
	ln = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ln
bJ:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lo != 0 {
		goto bL
	}
	lp = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < dB {
		goto bM
	}
	lq = m.G5
	*(*int32)(unsafe.Add(a, uint32(lq))) = dB + 1
bM:
	lr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lr
bL:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ls != 0 {
		goto bN
	}
	lt = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < dC {
		goto bO
	}
	lu = m.G26
	*(*int32)(unsafe.Add(a, uint32(lu))) = dC + 1
bO:
	lv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lv
bN:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if lw != 0 {
		goto bP
	}
	lx = m.G14
	dD = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < dD {
		goto bQ
	}
	ly = m.G14
	*(*int32)(unsafe.Add(a, uint32(ly))) = dD + 1
bQ:
	lz = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lz
bP:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lA != 0 {
		goto bR
	}
	lB = m.G14
	dE = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < dE {
		goto bS
	}
	lC = m.G14
	*(*int32)(unsafe.Add(a, uint32(lC))) = dE + 1
bS:
	lD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = lD
bR:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if lE != 0 {
		goto bT
	}
	lF = m.G14
	dF = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < dF {
		goto bU
	}
	lG = m.G14
	*(*int32)(unsafe.Add(a, uint32(lG))) = dF + 1
bU:
	lH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lH
bT:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lI != 0 {
		goto bV
	}
	lJ = m.G26
	dG = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < dG {
		goto bW
	}
	lK = m.G26
	*(*int32)(unsafe.Add(a, uint32(lK))) = dG + 1
bW:
	lL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lL
bV:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if lM != 0 {
		goto bX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dH + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b2
bX:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lN != 0 {
		goto bZ
	}
	lO = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < dI {
		goto b0
	}
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lP))) = dI + 1
b0:
	lQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lQ
bZ:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lR != 0 {
		goto b1
	}
	lS = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < dJ {
		goto b2
	}
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(lT))) = dJ + 1
b2:
	lU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lU
b1:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if lV != 0 {
		goto b3
	}
	lW = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < dK {
		goto b4
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = dK + 1
b4:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lY
b3:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if lZ != 0 {
		goto b5
	}
	l4 = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < dL {
		goto b6
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = dL + 1
b6:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l6
b5:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 != 0 {
		goto b7
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dM + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b3
b7:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dN != 0 {
		b4 = dN
		goto b9
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bc
	b4 = bc
b9:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dP != 0 {
		b5 = dP
		goto cb
	}
	l8 = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < dQ {
		goto cc
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = dQ + 1
cc:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dR
	b5 = dR
cb:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dS != 0 {
		ac = b4
		ad = b5
		U = dS
		goto c
	}
	ma = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < dT {
		goto cd
	}
	mb = m.G5
	*(*int32)(unsafe.Add(a, uint32(mb))) = dT + 1
cd:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dU
	ac = b4
	ad = b5
	U = dU
	goto c
T:
	bQ = 0
	jb = m.G1
	jc = Fn6687(m, l3, l1+l2<<2, b+80, bQ, b+208, l2, bM, jb+62654, bQ)
	a = m.M
	if jc < bQ {
		goto p
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if jd != 0 {
		goto ce
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cQ + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bR
ce:
	je = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if je != 0 {
		goto cg
	}
	jf = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < cR {
		goto ch
	}
	jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(jg))) = cR + 1
ch:
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jh
cg:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ji != 0 {
		goto ci
	}
	jj = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < cS {
		goto cj
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = cS + 1
cj:
	jl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jl
ci:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if jm != 0 {
		goto ck
	}
	jn = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < cT {
		goto cl
	}
	jo = m.G5
	*(*int32)(unsafe.Add(a, uint32(jo))) = cT + 1
cl:
	jp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jp
ck:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jq != 0 {
		goto cm
	}
	jr = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < cU {
		goto cn
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = cU + 1
cn:
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jt
cm:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ju != 0 {
		goto co
	}
	jv = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < cV {
		goto cp
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = cV + 1
cp:
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jx
co:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if jy != 0 {
		goto cq
	}
	jz = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[109])))
	cW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cW {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cW + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bS
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jA != 0 {
		goto cs
	}
	jB = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < cX {
		goto ct
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = cX + 1
ct:
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jD
cs:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jE != 0 {
		goto cu
	}
	jF = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < cY {
		goto cv
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = cY + 1
cv:
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jH
cu:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if jI != 0 {
		goto cw
	}
	jJ = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < cZ {
		goto cx
	}
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(jK))) = cZ + 1
cx:
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jL
cw:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if jM != 0 {
		goto cy
	}
	jN = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < c0 {
		goto cz
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = c0 + 1
cz:
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jP
cy:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if jQ != 0 {
		goto cA
	}
	jR = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < c1 {
		goto cB
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = c1 + 1
cB:
	jT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jT
cA:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if jU != 0 {
		goto cC
	}
	jV = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < c2 {
		goto cD
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = c2 + 1
cD:
	jX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jX
cC:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if jY != 0 {
		goto cE
	}
	jZ = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < c3 {
		goto cF
	}
	j0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j0))) = c3 + 1
cF:
	j1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j1
cE:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if j2 != 0 {
		goto cG
	}
	j3 = m.G14
	c4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < c4 {
		goto cH
	}
	j4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(j4))) = c4 + 1
cH:
	j5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = j5
cG:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if j6 != 0 {
		goto cI
	}
	j7 = m.G14
	c5 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < c5 {
		goto cJ
	}
	j8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(j8))) = c5 + 1
cJ:
	j9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j9
cI:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ka != 0 {
		goto cK
	}
	kb = m.G14
	c6 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < c6 {
		goto cL
	}
	kc = m.G14
	*(*int32)(unsafe.Add(a, uint32(kc))) = c6 + 1
cL:
	kd = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kd
cK:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ke != 0 {
		goto cM
	}
	kf = m.G26
	c7 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < c7 {
		goto cN
	}
	kg = m.G26
	*(*int32)(unsafe.Add(a, uint32(kg))) = c7 + 1
cN:
	kh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kh
cM:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ki != 0 {
		goto cO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c8 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c8 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bT
cO:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if kj != 0 {
		goto cQ
	}
	kk = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < c9 {
		goto cR
	}
	kl = m.G5
	*(*int32)(unsafe.Add(a, uint32(kl))) = c9 + 1
cR:
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = km
cQ:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if kn != 0 {
		goto cS
	}
	ko = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < da {
		goto cT
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = da + 1
cT:
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kq
cS:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if kr != 0 {
		goto cU
	}
	ks = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < db {
		goto cV
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = db + 1
cV:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ku
cU:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if kv != 0 {
		goto cW
	}
	kw = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < dc {
		goto cX
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = dc + 1
cX:
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ky
cW:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if kz != 0 {
		goto cY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dd {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dd + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bU
cY:
	de = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if de != 0 {
		as = de
		goto c0
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)+20))
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < df {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = df + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bb
	as = bb
c0:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dg != 0 {
		at = dg
		goto c2
	}
	kA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < dh {
		goto c3
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = dh + 1
c3:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	at = di
c2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dj != 0 {
		au = dj
		goto c4
	}
	kC = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < dk {
		goto c5
	}
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(kD))) = dk + 1
c5:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dl
	au = dl
c4:
	if 2 < uint32(l2) {
		ac = as
		ad = at
		U = au
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b+208+l2<<2)))
	if kE != 0 {
		goto c6
	}
	cK = l2
	goto r
U:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	goto T
V:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cO {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cO + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	goto U
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bN
	goto V
c6:
	bV = l2 + 1
	if bV == 3 {
		ac = as
		ad = at
		U = au
		goto c
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b+208+bV<<2)))
	if kF == 0 {
		cK = bV
		goto r
	}
	bW = l2 + 2
	if bW == 3 {
		ac = as
		ad = at
		U = au
		goto c
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b+208+bW<<2)))
	if kG == 0 {
		cK = bW
		goto r
	}
	ac = as
	ad = at
	U = au
	goto c
ab:
	it = l
	iu = is
	iv = 3458
	goto bg
ac:
	d3 = m.G1
	Fn6255(m, d3+62585, 3457, d3+2714)
	a = m.M
	ba = 0
	ab = l
	goto j
a5:
	dW = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if dW < 0 {
		goto ac
	}
	dX = dW
	goto a6
a7:
	mC = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[110])))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if d0 == 0 {
		goto da
	}
	mE = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	C = mE
db:
	if C == 0 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		k = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
	if av == 1073741823 {
		k = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av
	if av != 0 {
		k = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = C
	goto e
da:
	mF = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	C = mF
	goto db
a8:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if d1 <= d2 {
		d4 = d2
		goto a9
	}
	is = d1
	goto ab
ba:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		is = 0
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aw {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aw + 1
	if aw == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aw
	if aw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	mK = *(*int32)(unsafe.Add(a, uint32(l)))
	d7 = ah
	b6 = mK
	goto bc
bd:
	mO = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	o = mO
	goto be
bf:
	mP = m.G5
	if o != mP {
		goto dc
	}
	mQ = m.G1
	mR = m.G16
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	m.Env.PyErr_SetString(m, mS, mQ+67885)
	a = m.M
	mT = m.G5
	eb = mT
dd:
	ee = eb
	ef = 3459
	eg = 0
de:
	q = 0
	bx = ee
	aU = q
	aV = q
	hJ = q
	hK = q
	aW = q
	hL = ef
	aX = q
	aY = q
	hM = q
	hN = q
	aZ = q
	hO = eg
	hP = q
	hQ = q
df:
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hR {
		goto ad
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hS
	if hS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	if aZ == 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hV {
		goto D
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hW
	if hW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aU == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aW == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h1 {
		goto G
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h2
	if h2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	if aV == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h3 {
		goto H
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h4
	if h4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	h5 = m.G1
	Fn6255(m, h5+62585, hL, h5+2714)
	a = m.M
	bA = D
	bB = 0
	bC = hJ
	bD = hK
	bE = hM
	bF = hN
	bG = hO
	bH = hP
	bI = hQ
	goto s
b:
	iw = D
	ix = u
	iy = v
	iz = w
	iA = x
	iB = y
	iC = z
	iD = p
	iE = A
	iF = B
	goto bh
I:
	ar = 0
	u = cI
	v = ar
	w = ar
	x = ar
	y = ar
	z = 3460
	A = ar
	B = ar
	goto b
ae:
	ip = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ip {
		goto af
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iq
	if iq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	ir = m.G1
	Fn6255(m, ir+62585, ik, ir+2714)
	a = m.M
	cH = 0
	bA = D
	bB = cH
	bC = il
	bD = im
	bE = cH
	bF = in
	bG = p
	bH = io
	bI = cH
	goto s
ag:
	by = 0
	u = ii
	v = by
	w = n
	x = by
	y = by
	z = 3463
	A = by
	B = ij
	goto b
ah:
	cG = 0
	u = ie
	v = h
	w = n
	x = cG
	y = cG
	z = ig
	A = cG
	B = ih
	goto b
ai:
	ie = 0
	ig = 3466
	ih = id
	goto ah
aj:
	ic = 0
	u = h9
	v = h
	w = n
	x = ic
	y = i
	z = ia
	A = ic
	B = ib
	goto b
ak:
	h9 = 0
	ia = 3469
	ib = h8
	goto aj
J:
	h7 = 0
	u = cE
	v = h
	w = n
	x = h7
	y = i
	z = cF
	A = j
	B = h7
	goto b
al:
	h6 = 0
	u = h6
	v = h
	w = n
	x = h6
	y = i
	z = 3472
	A = j
	B = bl
	goto b
d:
	mY = m.G5
	if D == mY {
		goto dg
	}
	mZ = m.Env.PyDict_Update(m, p, D)
	a = m.M
	if -1 < mZ {
		goto dh
	}
	ek = 3459
	b9 = 0
	m0 = m.G4
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_ExceptionMatches(m, m1)
	a = m.M
	if m2 == b9 {
		cf = ek
		cg = b9
		goto am
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = m4
	m5 = m.G1
	m6 = m.G16
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_Format(m, m7, m5+59481, b)
	a = m.M
	cf = ek
	cg = b9
am:
	V = 0
	hw = cf
	hx = V
	hy = V
	hz = V
	hA = V
	hB = V
	bs = p
	hC = cg
	hD = V
	hE = V
di:
	hF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hF {
		goto an
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hG
	if hG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
an:
	hH = m.G1
	Fn6255(m, hH+62585, hw, hH+2714)
	a = m.M
	bA = D
	bB = hx
	bC = hy
	bD = hz
	bE = hA
	bF = hB
	bG = hC
	bH = hD
	bI = hE
	goto s
ao:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = ej
	goto d
dj:
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		p = bf
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ei
	if ei != 0 {
		p = bf
		goto d
	}
	ej = bf
	goto ao
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	mX = m.G9
	bf = Fn6235(m, mX, b+84, -2147483647, b8)
	a = m.M
	if bf != 0 {
		goto dj
	}
	ee = o
	ef = 3459
	eg = b8
	goto de
dl:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		p = be
		goto d
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed == 0 {
		ej = be
		goto ao
	}
	p = be
	goto d
dc:
	mU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mV = m.G9
	if mU != mV {
		goto dk
	}
	mW = *(*int32)(unsafe.Add(a, uint32(o)))
	if mW == 1 {
		p = o
		goto d
	}
	be = m.Env.PyDict_Copy(m, o)
	a = m.M
	if be != 0 {
		goto dl
	}
	eb = o
	goto dd
f:
	bx = k
	aU = aN
	aV = aO
	hJ = h
	hK = n
	aW = aP
	hL = aQ
	aX = aR
	aY = aS
	hM = G
	hN = i
	aZ = aT
	hO = p
	hP = j
	hQ = H
	goto df
K:
	aN = d
	aO = cA
	aP = cB
	aQ = cC
	aR = T
	aS = cD
	aT = 0
	goto f
g:
	cA = aK
	cB = aL
	cC = aM
	cD = 0
	goto K
L:
	aK = cy
	aL = 0
	aM = cz
	goto g
a:
	cy = f
	cz = g
	goto L
k:
	aK = 0
	aL = bv
	aM = bw
	goto g
l:
	cA = bt
	cB = 0
	cC = e
	cD = bu
	goto K
ap:
	cy = hI
	cz = 3506
	goto L
m:
	nz = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[114])))
	nA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if eX == 0 {
		goto dm
	}
	nB = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	s = nB
dn:
	if s == 0 {
		id = bh
		goto ai
	}
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eY + 1
do:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	i = m.Env.PyObject_VectorcallMethod(m, nE, b+80, int32(-2147483647), bj)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto M
	}
	ch = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		e1 = ch
		goto dp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
dp:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if i == 0 {
		id = bj
		goto ai
	}
	nF = m.G26
	if af == nF {
		goto aq
	}
	nG = m.G14
	if af == nG {
		goto aq
	}
	nH = m.G5
	if af != nH {
		goto dq
	}
aq:
	nI = m.G26
	e5 = base.B2i32(af == nI)
dr:
	if e5 == 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e6 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e6 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	e7 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, nK, b+80, int32(-2147483646), e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e8 {
		goto ar
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e9
	if e9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if bk != 0 {
		goto dt
	}
	fa = e7
	fb = 3468
du:
	h9 = fa
	ia = fb
	ib = 0
	goto aj
dv:
	eU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto m
as:
	ie = eS
	ig = eT
	ih = 0
	goto ah
at:
	if eN == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eO + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	eP = 0
	bi = m.Env.PyObject_VectorcallMethod(m, ny, b+80, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto au
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if bi != 0 {
		goto dv
	}
	eS = eP
	eT = 3465
	goto as
dg:
	nu = m.G1
	nv = m.G16
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	m.Env.PyErr_SetString(m, nw, nu+67885)
	a = m.M
	cf = 3459
	cg = 0
	goto am
dh:
	el = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[112])))
	ca = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[113])))
	na = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, m9, ca, na)
	a = m.M
	if ax == 0 {
		goto dx
	}
	em = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < em {
		E = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = em + 1
	E = ax
av:
	ne = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[117])))
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if eq == 0 {
		goto dy
	}
	ng = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	ai = ng
dz:
	if ai != 0 {
		goto dA
	}
	bg = 0
	bz = E
	ik = 3461
	il = bg
	im = bg
	in = bg
	io = bg
	goto ae
dx:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto dB
	}
	nb = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, en, nc)
	a = m.M
	if nd == 0 {
		cI = b7
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	eo = Fn6258(m, ca)
	a = m.M
	if eo == 0 {
		cI = b7
		goto I
	}
	E = eo
	goto av
dy:
	nh = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	ai = nh
	goto dz
dA:
	ni = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nj = m.G32
	if ni == nj {
		goto dC
	}
	ay = E
	aj = 0
	ev = -2147483646
	ew = b + 84
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ex = 0
	n = Fn6235(m, ay, ew, ev, ex)
	a = m.M
	if aj == ex {
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eA {
		goto aw
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eB
	if eB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	eC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eC {
		goto ax
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eD
	if eD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	cd = 0
	if n == cd {
		cI = cd
		goto I
	}
	nk = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[118])))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if eF == 0 {
		goto dE
	}
	nm = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	r = nm
dF:
	if r != 0 {
		goto dG
	}
	ii = cd
	ij = 0
	goto ag
dC:
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	er = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < er {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = er + 1
dH:
	es = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < es {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = es + 1
dI:
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	ay = cb
	aj = cc
	ev = 3
	ew = b + 80
	goto dD
dE:
	nn = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	r = nn
	goto dF
dG:
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eG + 1
dJ:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = m.Env.PyObject_VectorcallMethod(m, np, b+80, int32(-2147483647), bh)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		goto O
	}
	ce = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		eJ = ce
		goto dK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI
dK:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if h == 0 {
		ii = 0
		ij = bh
		goto ag
	}
	nq = m.G26
	if ag == nq {
		goto az
	}
	nr = m.G14
	if ag == nr {
		goto az
	}
	ns = m.G5
	if ag != ns {
		goto dL
	}
az:
	nt = m.G26
	eN = base.B2i32(ag == nt)
	goto at
dL:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if eL <= eM {
		eN = eM
		goto at
	}
	eS = eL
	eT = 3464
	goto as
dm:
	nC = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	s = nC
	goto dn
n:
	nL = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[119])))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if ff == 0 {
		goto dM
	}
	nN = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	t = nN
dN:
	if t == 0 {
		h8 = bj
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fg + 1
dO:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	j = m.Env.PyObject_VectorcallMethod(m, nQ, b+80, int32(-2147483647), bl)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fh {
		goto P
	}
	ci = fh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		fj = ci
		goto dP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fi {
		goto P
	}
	fj = fi
dP:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fk
	if fk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	if j == 0 {
		h8 = bl
		goto ak
	}
	nR = m.G26
	if ae == nR {
		goto aA
	}
	nS = m.G14
	if ae == nS {
		goto aA
	}
	nT = m.G5
	if ae != nT {
		goto dQ
	}
aA:
	nU = m.G26
	fn = base.B2i32(ae == nU)
dR:
	if fn == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fo + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	fp = 0
	bm = m.Env.PyObject_VectorcallMethod(m, nW, b+80, int32(-2147483646), fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if bm != 0 {
		goto dT
	}
	cE = fp
	cF = 3471
	goto J
dt:
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto n
dq:
	e3 = 0
	e4 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if e3 <= e4 {
		e5 = e4
		goto dr
	}
	fa = e3
	fb = 3467
	goto du
dM:
	nO = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	t = nO
	goto dN
dQ:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if fl <= fm {
		fn = fm
		goto dR
	}
	cE = fl
	cF = 3470
	goto J
o:
	fu = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[112])))
	cj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[113])))
	nY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, nX, cj, nY)
	a = m.M
	if az == 0 {
		goto dU
	}
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		F = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fv + 1
	F = az
aC:
	n2 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[120])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if fz == 0 {
		goto dV
	}
	n4 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	ak = n4
dW:
	if ak != 0 {
		goto dX
	}
	bz = F
	ik = 3473
	il = h
	im = n
	in = i
	io = j
	goto ae
dT:
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto o
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto o
dU:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto dY
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, fw, n0)
	a = m.M
	if n1 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	fx = Fn6258(m, cj)
	a = m.M
	if fx == 0 {
		goto al
	}
	F = fx
	goto aC
dV:
	n5 = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	ak = n5
	goto dW
dX:
	n6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n7 = m.G32
	if n6 == n7 {
		goto dZ
	}
	aA = F
	fE = b + 84
	fF = -2147483646
	al = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fG = 0
	G = Fn6235(m, aA, fE, fF, fG)
	a = m.M
	if al == fG {
		goto Q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aD
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto aE
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	fN = 0
	if G != 0 {
		goto d1
	}
	cE = fN
	cF = 3472
	goto J
dZ:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fA {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fA + 1
d2:
	fB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fB {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fB + 1
d3:
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto aF
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	aA = ck
	fE = b + 80
	fF = 3
	al = cl
	goto d0
d1:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		u = fN
		v = h
		w = n
		x = G
		y = i
		z = 3476
		A = j
		B = 0
		goto b
	}
	n8 = m.G5
	if U == n8 {
		goto d4
	}
	fO = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[121])))
	ob = m.Env.PyDict_SetItem(m, H, oa, U)
	a = m.M
	if !(fO <= ob) {
		u = fO
		v = h
		w = n
		x = G
		y = i
		z = 3478
		A = j
		B = H
		goto b
	}
d4:
	fP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fP {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fP + 1
d5:
	oc = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[122])))
	od = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if fR == 0 {
		goto d6
	}
	oe = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	W = oe
d7:
	fS = 3480
	fT = 0
	if W != 0 {
		goto d8
	}
	aB = 0
	aN = aB
	aO = fT
	aP = aB
	aQ = fS
	aR = aB
	aS = aB
	aT = aB
	goto f
d6:
	of = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	W = of
	goto d7
d8:
	T = Fn6818(m, W, mx, 0)
	a = m.M
	if T == 0 {
		bn = 0
		aN = bn
		aO = fT
		aP = bn
		aQ = fS
		aR = bn
		aS = bn
		aT = W
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fU {
		goto aG
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fV
	if fV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	e = 3481
	d = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if d == 0 {
		aC = 0
		aN = aC
		aO = aC
		aP = aC
		aQ = e
		aR = T
		aS = aC
		aT = aC
		goto f
	}
	fW = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[123])))
	oi = m.Env.PyDict_SetItem(m, d, oh, mw)
	a = m.M
	if oi < fW {
		f = fW
		g = e
		goto a
	}
	fX = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[124])))
	ol = m.Env.PyDict_SetItem(m, d, ok, mv)
	a = m.M
	if ol < fX {
		f = fX
		g = e
		goto a
	}
	fY = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[125])))
	oo = m.Env.PyDict_SetItem(m, d, on, mu)
	a = m.M
	if oo < fY {
		f = fY
		g = e
		goto a
	}
	fZ = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[118])))
	or = m.Env.PyDict_SetItem(m, d, oq, h)
	a = m.M
	if or < fZ {
		f = fZ
		g = e
		goto a
	}
	f0 = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[114])))
	ou = m.Env.PyDict_SetItem(m, d, ot, i)
	a = m.M
	if ou < f0 {
		f = f0
		g = e
		goto a
	}
	f1 = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[126])))
	ox = m.Env.PyDict_SetItem(m, d, ow, mt)
	a = m.M
	if ox < f1 {
		f = f1
		g = e
		goto a
	}
	f2 = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[127])))
	oA = m.Env.PyDict_SetItem(m, d, oz, ms)
	a = m.M
	if oA < f2 {
		f = f2
		g = e
		goto a
	}
	f3 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[128])))
	oD = m.Env.PyDict_SetItem(m, d, oC, mr)
	a = m.M
	if oD < f3 {
		f = f3
		g = e
		goto a
	}
	cm = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[111])))
	oG = m.Env.PyDict_SetItem(m, d, oF, p)
	a = m.M
	if oG < cm {
		bv = cm
		bw = e
		goto k
	}
	oH = m.G26
	if P == oH {
		goto aH
	}
	oI = m.G14
	if P == oI {
		goto aH
	}
	oJ = m.G5
	if P != oJ {
		goto d9
	}
aH:
	oK = m.G26
	f6 = base.B2i32(P == oK)
ea:
	if f6 == 0 {
		goto eb
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f7 {
		J = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = f7 + 1
	J = P
h:
	ga = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[129])))
	oR = m.Env.PyDict_SetItem(m, d, oQ, J)
	a = m.M
	if oR < ga {
		bt = ga
		bu = J
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto aI
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gc
	if gc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	gd = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[130])))
	oU = m.Env.PyDict_SetItem(m, d, oT, mq)
	a = m.M
	if oU < gd {
		f = gd
		g = e
		goto a
	}
	ge = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[131])))
	oX = m.Env.PyDict_SetItem(m, d, oW, mp)
	a = m.M
	if oX < ge {
		f = ge
		g = e
		goto a
	}
	gf = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[132])))
	o0 = m.Env.PyDict_SetItem(m, d, oZ, mo)
	a = m.M
	if o0 < gf {
		f = gf
		g = e
		goto a
	}
	gg = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[133])))
	o3 = m.Env.PyDict_SetItem(m, d, o2, mn)
	a = m.M
	if o3 < gg {
		f = gg
		g = e
		goto a
	}
	gh = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[134])))
	o6 = m.Env.PyDict_SetItem(m, d, o5, mm)
	a = m.M
	if o6 < gh {
		f = gh
		g = e
		goto a
	}
	gi = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[135])))
	o9 = m.Env.PyDict_SetItem(m, d, o8, ml)
	a = m.M
	if o9 < gi {
		f = gi
		g = e
		goto a
	}
	gj = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[136])))
	pc = m.Env.PyDict_SetItem(m, d, pb, mk)
	a = m.M
	if pc < gj {
		f = gj
		g = e
		goto a
	}
	cn = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[137])))
	pf = m.Env.PyDict_SetItem(m, d, pe, mj)
	a = m.M
	if pf < cn {
		bv = cn
		bw = e
		goto k
	}
	pg = m.G26
	if O == pg {
		goto aJ
	}
	ph = m.G14
	if O == ph {
		goto aJ
	}
	pi = m.G5
	if O != pi {
		goto ec
	}
aJ:
	pj = m.G26
	gm = base.B2i32(O == pj)
ed:
	if gm != 0 {
		goto ee
	}
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		L = O
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gn + 1
	L = O
i:
	gr = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[138])))
	pq = m.Env.PyDict_SetItem(m, d, pp, L)
	a = m.M
	if gr <= pq {
		goto ef
	}
	cA = gr
	cB = 0
	cC = e
	cD = L
	goto K
d9:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if f4 <= f5 {
		f6 = f5
		goto ea
	}
	f = f4
	g = 3490
	goto a
eb:
	oL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[129])))
	oM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if f9 == 0 {
		goto eg
	}
	oN = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	I = oN
eh:
	if I != 0 {
		goto ei
	}
	bv = cm
	bw = 3490
	goto k
eg:
	oO = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	I = oO
	goto eh
ei:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		J = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
	if aD == 1073741823 {
		J = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	if aD != 0 {
		J = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = I
	goto h
ec:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gk <= gl {
		gm = gl
		goto ed
	}
	f = gk
	g = 3499
	goto a
ee:
	pk = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[138])))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if gq == 0 {
		goto ej
	}
	pm = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	K = pm
ek:
	if K != 0 {
		goto el
	}
	bv = cn
	bw = 3499
	goto k
ej:
	pn = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	K = pn
	goto ek
el:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		L = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
	if aE == 1073741823 {
		L = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	if aE != 0 {
		L = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = K
	goto i
ef:
	gs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	gu = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[139])))
	pt = m.Env.PyDict_SetItem(m, d, ps, n)
	a = m.M
	if pt < gu {
		f = gu
		g = e
		goto a
	}
	co = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[140])))
	pw = m.Env.PyDict_SetItem(m, d, pv, mh)
	a = m.M
	if pw < co {
		f = co
		g = e
		goto a
	}
	px = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[141])))
	py = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if gw == 0 {
		goto em
	}
	pz = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c, gv)
	a = m.M
	X = pz
en:
	if X != 0 {
		goto eo
	}
	f = co
	g = 3502
	goto a
em:
	pA = m.Env.PyObject_GetAttr(m, c, gv)
	a = m.M
	X = pA
	goto en
eo:
	gx = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[141])))
	pD = m.Env.PyDict_SetItem(m, d, pC, X)
	a = m.M
	if pD < gx {
		bt = gx
		bu = X
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	gA = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[119])))
	pG = m.Env.PyDict_SetItem(m, d, pF, j)
	a = m.M
	if pG < gA {
		f = gA
		g = e
		goto a
	}
	gB = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[142])))
	pJ = m.Env.PyDict_SetItem(m, d, pI, mg)
	a = m.M
	if pJ < gB {
		f = gB
		g = e
		goto a
	}
	bo = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[120])))
	pM = m.Env.PyDict_SetItem(m, d, pL, G)
	a = m.M
	if pM < bo {
		f = bo
		g = e
		goto a
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[113])))
	Q = Fn6228(m, pO)
	a = m.M
	if Q == 0 {
		hI = bo
		goto ap
	}
	pP = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[143])))
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if gD == 0 {
		goto ep
	}
	pR = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	am = pR
eq:
	if am != 0 {
		goto er
	}
	aK = bo
	aL = Q
	aM = 3507
	goto g
ep:
	pS = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	am = pS
	goto eq
er:
	pT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pU = m.G32
	if pT == pU {
		goto es
	}
	cr = 0
	aF = Q
	gI = -2147483646
	gJ = b + 84
et:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = Fn6235(m, aF, gJ, gI, 0)
	a = m.M
	Fn6160(m, cr)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto aM
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gL
	if gL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	gM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if an != 0 {
		goto eu
	}
	hI = 0
	goto ap
es:
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gE {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gE + 1
ev:
	gF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gF {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gF + 1
ew:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	cr = cq
	aF = cp
	gI = 3
	gJ = b + 80
	goto et
eu:
	gO = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[143])))
	pX = m.Env.PyDict_SetItem(m, d, pW, an)
	a = m.M
	if pX < gO {
		bt = gO
		bu = an
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto aP
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	gR = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[144])))
	R = Fn6228(m, pZ)
	a = m.M
	if R == 0 {
		aK = 0
		aL = gR
		aM = 3509
		goto g
	}
	p0 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[145])))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if gT == 0 {
		goto ex
	}
	p2 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	ao = p2
ey:
	if ao != 0 {
		goto ez
	}
	aK = R
	aL = gR
	aM = 3509
	goto g
ex:
	p3 = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	ao = p3
	goto ey
ez:
	p4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p5 = m.G32
	if p4 == p5 {
		goto eA
	}
	aG = R
	gY = b + 84
	gZ = -2147483646
	cu = 0
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = Fn6235(m, aG, gY, gZ, 0)
	a = m.M
	Fn6160(m, cu)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g0 {
		goto aQ
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g1
	if g1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g2 {
		goto aR
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g3
	if g3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	if ap != 0 {
		goto eC
	}
	cy = 0
	cz = 3509
	goto L
eA:
	cs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gU {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gU + 1
eD:
	gV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gV {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gV + 1
eE:
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto aS
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gX
	if gX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aG = cs
	gY = b + 80
	gZ = 3
	cu = ct
	goto eB
eC:
	g4 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[145])))
	p8 = m.Env.PyDict_SetItem(m, d, p7, ap)
	a = m.M
	if p8 < g4 {
		bt = g4
		bu = ap
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g5 {
		goto aT
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g6
	if g6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aT:
	g7 = 0
	p9 = Fn6755(m, d, H)
	a = m.M
	if !(g7 <= p9) {
		cv = 0
		aN = cv
		aO = g7
		aP = cv
		aQ = 3510
		aR = T
		aS = cv
		aT = d
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qb = m.G32
	if qa == qb {
		goto eF
	}
	Y = k
	bp = b + 84
	bq = -2147483647
	aJ = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	aq = Fn6235(m, Y, bp, bq, d)
	a = m.M
	Fn6160(m, aJ)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		goto aV
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto aW
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hh
	if hh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	if aq != 0 {
		goto eG
	}
	u = 0
	v = h
	w = n
	x = G
	y = i
	z = 3479
	A = j
	B = H
	goto b
eF:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g8 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8 + 1
eH:
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g9 + 1
eI:
	cw = 2
	cx = b + 80
	ha = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ha {
		Y = aH
		bp = cx
		bq = cw
		aJ = aI
		goto R
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hb
	if hb != 0 {
		Y = aH
		bp = cx
		bq = cw
		aJ = aI
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Y = aH
	bp = cx
	bq = cw
	aJ = aI
	goto R
eG:
	qc = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[146])))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if hj == 0 {
		goto eJ
	}
	qe = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	Z = qe
eK:
	if Z != 0 {
		goto eL
	}
	u = aq
	v = h
	w = n
	x = G
	y = i
	z = 3512
	A = j
	B = H
	goto b
eJ:
	qf = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	Z = qf
	goto eK
eL:
	qg = Fn6921(m, Z, aq)
	a = m.M
	if qg == -1 {
		hw = 3512
		hx = aq
		hy = h
		hz = n
		hA = G
		hB = i
		bs = Z
		hC = p
		hD = j
		hE = H
		goto di
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto aX
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
eM:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hn
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	br = m.Env.PyObject_VectorcallMethod(m, qi, b+80, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ho {
		goto aY
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hp
	if hp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if br == 0 {
		u = aq
		v = h
		w = n
		x = G
		y = i
		z = 3513
		A = j
		B = H
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hq {
		goto aZ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hr
	if hr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aZ:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		hv = hs
		goto eN
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	hv = hu
eN:
	a0 = hv
	a1 = D
	a2 = aq
	a3 = h
	a4 = n
	a5 = G
	a6 = i
	a7 = p
	a8 = j
	a9 = H
	goto bi
}
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, kB, b, kC, dD, kD, dE, kE, kF, an, dF, dG, kG, dH, dI, dJ int32
	var kH, dK, kI, dL, kJ, kK, dM, cw, dN, kL, cx, kM, bj, dO, dP, kN int32
	var kO, kP, dQ, cy, dR, bk, bl, kQ, aH, dS, dT, dU, bY, bm, kR, cz int32
	var dV, dW, cA, bZ, aI, aJ, I, bn, b0, f, cB, aK, cC, aL, cD, aM int32
	var cE, bo, cF, dX, dY, dZ, d0, kS, kT, g, d1, d2, bp, d3, kU, kV int32
	var d4, d5, cG, d6, kW, cH, cI, d7, kX, d8, cJ, d9, ea, bq, kY, kZ int32
	var k0, k1, cK, eb, ec, k2, k3, k4, b1, ed, cL, ee, cM, ef, cN, eg int32
	var eh, s, ei, ej, ek, k5, k6, b2, aN, el, k7, em, k8, en, k9, la int32
	var eo, ep, c, eq, er, d, es, et, eu, e, ev, ew, ex, ey, lb, cO int32
	var lc, br, ez, eA, ld, le, lf, cP, cQ, bs, b3, eB, eC, eD, eE, eF int32
	var lg, cR, lh, bt, eG, eH, eI, li, lj, lk, cS, cT, cU, eJ, eK, eL int32
	var ll, eM, lm, eN, ln, lo, eO, eP, eQ, lp, eR, lq, eS, lr, ls, eT int32
	var eU, eV, bu, lt, lu, ao, eW, lv, eX, lw, eY, lx, ly, eZ, e0, e1 int32
	var e2, b4, e3, e4, lz, lA, e5, ap, e6, lB, lC, e7, e8, e9, fa, lD int32
	var cV, fb, lE, b5, lF, J, fc, lG, lH, lI, lJ, fd, fe, ff, fg, fh int32
	var lK, fi, lL, lM, fj, fk, fl, fm, fn, fo, fp, cW, fq, fr, fs, lN int32
	var ft, lO, lP, fu, fv, fw, bv, lQ, lR, V, lS, lT, bw, bx, fx, fy int32
	var cX, cY, fz, fA, aq, by, b6, b7, fB, aO, fC, fD, aP, fE, fF, lU int32
	var lV, O, bz, lW, fG, lX, fH, lY, lZ, ar, l2, l3, b8, cZ, fI, fJ int32
	var fK, fL, b9, bA, fM, fN, l4, W, fO, P, fP, fQ, fR, fS, fT, fU int32
	var fV, bB, bC, l5, fW, l6, fX, l7, l8, fY, fZ, l9, f0, ma, f1, mb int32
	var mc, f2, c0, f3, f4, md, f5, me, f6, mf, mg, as, f7, f8, mh, mi int32
	var f9, ga, gb, ca, gc, mj, gd, mk, ge, ml, mm, X, cb, c1, mn, gf int32
	var mo, mp, mq, mr, ms, Y, gg, gh, K, gi, gj, gk, mt, aQ, bD, aR int32
	var mu, mv, bE, cc, gl, mw, mx, gm, bF, gn, gp, gq, gr, c2, c3, c4 int32
	var gs, c5, gt, c6, c7, bG, c8, bH, gu, c9, cd, at, bI, bJ, my, au int32
	var av, da, mz, mA, bK, ce, gv, mB, mC, bL, gw, gx, gy, gz, gA, gB int32
	var gC, gD, Z, aa, mD, gE, mE, gF, mF, mG, L, gG, gH, gI, mH, db int32
	var mI, i, gJ, gK, gL, mJ, mK, mL, mM, gM, gN, gO, gP, bM, mN, mO int32
	var aS, gQ, gR, mP, mQ, gS, gT, gU, gV, mR, gW, mS, gX, mT, mU, mV int32
	var mW, gY, gZ, mX, g0, mY, g1, mZ, m0, m1, m2, g2, g3, m3, g4, m4 int32
	var g5, m5, m6, m7, m8, g6, g7, g8, bN, m9, na, aw, g9, nb, ha, nc int32
	var hb, nd, ne, hc, hd, he, hf, hg, nf, hh, ng, hi, nh, ni, nj, nk int32
	var hj, dc, nl, hk, nm, hl, nn, no, N, hm, hn, ho, np, dd, nq, h int32
	var hp, hq, hr, nr, ns, nt, nu, hs, ht, hu, nv, hv, nw, hw, nx, ny int32
	var B, hx, nz, nA, nB, nC, hy, hz, hA, hB, hC, bO, nD, nE, hD, de int32
	var nF, hE, nG, hF, nH, nI, nJ, nK, hG, hH, ax, nL, hI, nM, hJ, nN int32
	var nO, hK, hL, hM, nP, hN, nQ, hO, nR, nS, ay, hP, nT, nU, hQ, hR int32
	var hS, hT, nV, hU, nW, hV, nX, nY, nZ, n0, hW, n1, df, n2, n3, hX int32
	var az, n4, n5, n6, n7, hY, dg, hZ, n8, h0, n9, oa, ob, oc, h1, bP int32
	var od, oe, of, og, h2, oh, oi, oj, ok, ol, om, on, aT, cf, h3, h4 int32
	var h5, h6, h7, oo, op, aU, h8, h9, ia, ib, dh, ic, oq, or, id, ie int32
	var os, ot, ig, ih, ou, ii, ov, ij, ow, ox, aA, ik, il, oy, oz, im int32
	var in, io, ip, iq, ir, is, oA, it, oB, oC, iu, iv, oD, iw, oE, ix int32
	var oF, oG, C, iy, oH, oI, oJ, oK, iz, iA, iB, iC, iD, di, oL, iE int32
	var oM, iF, oN, oO, D, iG, oP, oQ, oR, oS, iH, iI, iJ, iK, iL, oT int32
	var iM, oU, iN, oV, oW, aB, iO, iP, oX, oY, iQ, oZ, iR, o0, o1, o2 int32
	var o3, iS, iT, iU, iV, iW, cg, j, k, iX, E, F, dj, ch, ci, dk int32
	var dl, dm, dn, do, dp, dq, cj, ab, o4, iY, o5, iZ, o6, o7, aV, o8 int32
	var o9, ck, cl, i0, i1, i2, i3, bQ, aW, i4, i5, i6, aC, i7, i8, i9 int32
	var ja, jb, jc, cm, pa, jd, pb, je, pc, pd, aD, jf, pe, pf, jg, jh int32
	var ji, dr, pg, cn, ds, ph, pi, pj, jj, jk, pk, pl, aX, jl, jm, jn int32
	var jo, jp, jq, dt, jr, js, jt, bR, du, dv, dw, ju, jv, pm, pn, po int32
	var pp, pq, bS, jw, jx, jy, jz, jA, jB, jC, co, cp, Q, R, S, T int32
	var jD, pr, ps, pt, jE, jF, jG, jH, jI, jJ, jK, jL, aY, pu, pv, ac int32
	var bT, pw, px, t, dx, py, dy, jM, jN, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, bU, pK, aE, dz, jO, jP, pL, pM, pN, jQ, jR, jS int32
	var bV, jT, jU, pO, pP, pQ, pR, aZ, a0, jV, jW, dA, dB, jX, jY, aF int32
	var bW, cq, cr, jZ, a1, j0, j1, j2, j3, dC, a2, j4, j5, aG, a3, a4 int32
	var a5, a6, a7, l, n, o, p, q, r, u, v, w, x, y, z, A int32
	var bX, ad, G, H, ae, af, ag, ah, ai, aj, ak, al, am, cs, j6, j7 int32
	var j8, j9, ct, ka, kb, cu, kc, kd, cv, ke, kf, kg, kh, ki, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bi int32
	_, _, _, _ = k1, k4, mq, pq
	U = 0
	kB = m.G0
	b = kB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	kC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[148])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if dE == U {
		goto bm
	}
	kE = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	an = kE
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto bo
	}
	aI = 0
	aJ = 339
g:
	I = 0
	ad = I
	G = I
	H = aI
	ae = aJ
	af = I
	ag = I
	ah = I
	ai = I
	aj = I
	ak = I
	al = I
	am = I
e:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ct == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
s:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kg {
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kh
	if kh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	ki = m.G1
	Fn10082(m, ki+50225, ae, ki+1036)
	a = m.M
	a8 = 0
	a9 = ad
	ba = af
	bb = ag
	bc = ah
	bd = ai
	be = aj
	bf = ak
	bg = al
	bh = am
S:
	if bf == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bc == 0 {
		goto z
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kp {
		goto z
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kq
	if kq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kr {
		goto A
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ks
	if ks != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if bh == 0 {
		goto B
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kt {
		goto B
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ku
	if ku != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bb == 0 {
		goto C
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kv {
		goto C
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kw
	if kw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	if a9 == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if bg == 0 {
		bi = a8
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kz {
		bi = a8
		goto h
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kA
	if kA != 0 {
		bi = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = a8
h:
	m.G0 = b + 128
	return bi
bm:
	kF = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	an = kF
	goto bn
c:
	bX = 0
	ad = bX
	G = u
	H = v
	ae = w
	af = bX
	ag = bX
	ah = x
	ai = y
	aj = z
	ak = A
	al = bX
	am = bX
	goto e
T:
	u = 0
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
a:
	u = 0
	v = l
	w = n
	x = o
	y = p
	z = q
	A = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	u = 0
	v = aG
	w = a3
	x = a4
	y = a5
	z = a6
	A = a7
	goto c
U:
	jK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jK {
		goto V
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL
	if jL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[149])))
	ac = Fn10063(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	bT = 359
	if ac == aY {
		l = aY
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[150])))
	t = Fn10063(m, px)
	a = m.M
	if t == 0 {
		goto T
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	py = m.G33
	if dx != py {
		goto bp
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		jN = dy
		goto bq
	}
	jM = dy + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = jM
	jN = jM
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aE = t
	dz = jN
br:
	if 1073741823 < dz {
		goto W
	}
	jO = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jO
	if jO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	jP = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	pN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jQ = pN + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	jS = jR<<25>>31 + int32(uint32(jR)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jS
	bV = Fn10186(m, b+64, 3, jQ, jS)
	a = m.M
	if bV == 0 {
		goto T
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jT {
		goto X
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jU
	if jU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pP = m.G32
	if pO == pP {
		goto bs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aF = pQ
	bW = pR
	cq = b + 88
	cr = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	jZ = 0
	a1 = Fn10066(m, aF, cq, cr, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn10049(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j2 {
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j3
	if j3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	if a1 == dC {
		l = dC
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	a2 = 0
	Fn10119(m, a1, a2, a2, a2)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j4 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j5
	if j5 != 0 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aG = a2
	a3 = bT
	a4 = Q
	a5 = R
	a6 = S
	a7 = T
	goto f
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aa:
	jJ = 0
	u = jJ
	v = jJ
	w = jE
	x = jF
	y = jG
	z = jH
	A = jI
	goto c
ab:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto U
	}
	pr = m.G15
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = Fn10110(m, jD, ps)
	a = m.M
	if pt != 0 {
		goto bt
	}
	jE = bY
	jF = Q
	jG = R
	jH = S
	jI = T
	goto aa
bu:
	bn = b + 68
	b0 = 0
	cB = cA
	cC = b0
	cD = b0
	cE = b0
	cF = b0
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
bv:
	if bo == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dY
	if dY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bw:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, kT, b+64, int32(-2147483647), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	bp = 0
	if g == bp {
		bS = bp
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kU = m.G13
	if d3 == kU {
		goto bx
	}
	kV = m.G11
	if d3 != kV {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != 3 {
		bq = d4
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d6 {
		cH = d5
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d6 + 1
	kW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = kW
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d7 {
		d8 = cH
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d7 + 1
	kX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d8 = kX
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d9 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cN = cG
ae:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto af
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = cN
G:
	if aM == 0 {
		goto H
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == eu {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[154])))
	cO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[155])))
	lc = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cO, lc)
	a = m.M
	if br == ex {
		goto bC
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ez + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = br
bE:
	b3 = 0
	eB = Fn10219(m, d, bs)
	a = m.M
	if eB < b3 {
		eH = b3
		goto ag
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if eB != 0 {
		goto bF
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[154])))
	cR = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[156])))
	lh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cR, lh)
	a = m.M
	if bt == eE {
		goto bG
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ab = bt
bI:
	o4 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[157])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iZ == 0 {
		goto bJ
	}
	o6 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, l0, iY)
	a = m.M
	aV = o6
bK:
	if aV == 0 {
		du = b3
		goto K
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o9 = m.G32
	if o8 == o9 {
		goto bL
	}
	bQ = ab
	aW = 0
	i4 = -2147483646
	i5 = bn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	i6 = 0
	aC = Fn10066(m, bQ, i5, i4, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aW == i6 {
		goto L
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i7 {
		goto L
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i8
	if i8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i9 {
		goto ai
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ja
	if ja != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jb {
		goto aj
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jc
	if jc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if aC == cm {
		du = cm
		goto K
	}
	pa = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[158])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if je == 0 {
		goto bN
	}
	pc = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	aD = pc
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	if aD == 0 {
		jr = cm
		goto ak
	}
	jf = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[159])))
	jg = Fn10212(m, aD, pf)
	a = m.M
	if jg < jf {
		jr = jf
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jh {
		goto al
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ji
	if ji != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	if jg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	dr = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	cn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[161])))
	ds = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[162])))
	if ds != ph {
		goto bP
	}
	jj = 24
bQ:
	jk = *(*int32)(unsafe.Add(a, uint32(cn+jj)))
	if jk == 0 {
		goto am
	}
	pk = m.T0[jk].(func(*base.Module, int32, int32, int32, int32) int32)(m, cn, bn, -2147483646, 0)
	a = m.M
	aX = pk
bR:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	if aX != 0 {
		goto bS
	}
	js = jl
	jt = 356
bT:
	bR = 0
	ad = bR
	G = bR
	H = js
	ae = jt
	af = aC
	ag = bR
	ah = e
	ai = d
	aj = c
	ak = f
	al = bR
	am = bR
	goto e
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kG = m.G5
	if an == kG {
		goto bU
	}
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		bi = dH
		goto h
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	bi = dJ
	goto h
bU:
	kH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[163])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if dL == 0 {
		goto bV
	}
	kJ = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, l0, dK, l1)
	a = m.M
	dM = kJ
bW:
	cw = 0
	if cw <= dM {
		goto bX
	}
	aI = cw
	aJ = 346
	goto g
bV:
	kK = m.Env.PyObject_SetAttr(m, l0, dK, l1)
	a = m.M
	dM = kK
	goto bW
bX:
	dN = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[154])))
	cx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[150])))
	kM = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cx, kM)
	a = m.M
	if bj == 0 {
		goto bY
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = bj
b0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	kQ = m.G41
	aH = Fn10066(m, kQ, b+68, -2147483647, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ao:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	bY = 349
	if aH == dU {
		aI = bl
		aJ = bY
		goto g
	}
	bm = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(kR)+112))
	if cz == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	if cA != 0 {
		goto bu
	}
	bZ = 0
	cp = bm
	Q = bZ
	R = bZ
	S = bZ
	T = bZ
	goto ab
bY:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aq
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, dP, kO)
	a = m.M
	if kP != 0 {
		goto b1
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = dQ
b2:
	aI = dR
	aJ = 349
	goto g
aq:
	cy = Fn10085(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	if cy != 0 {
		bk = cy
		goto b0
	}
	dR = cw
	goto b2
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	co = 0
	ad = co
	G = jz
	H = jA
	ae = jB
	af = co
	ag = co
	ah = aK
	ai = aL
	aj = aM
	ak = f
	al = jC
	am = co
	goto e
as:
	jz = jw
	jA = jx
	jB = jy
	jC = 0
	goto ar
i:
	jw = 0
	jx = bS
	jy = 350
	goto as
M:
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ju {
		goto at
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jv
	if jv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	pm = Fn10086(m)
	a = m.M
	if pm != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+56032, b+48)
	a = m.M
b3:
	jw = aN
	jx = 0
	jy = 350
	goto as
K:
	u = 0
	v = du
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
b4:
	js = jr
	jt = 355
	goto bT
by:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		bS = bp
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	aN = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aN != 0 {
		goto b5
	}
	dv = k5 + 29282
	dw = ek
	goto M
b6:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ed + 1
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		cN = b1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
	cN = b1
	goto ae
ad:
	if bq < 4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	kY = m.G1
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+107293, b+16)
	a = m.M
	bS = bp
	goto i
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea == 3 {
		goto b6
	}
	bq = ea
	goto ad
b9:
	cK = 0
	if bq < cK {
		bS = cK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	eb = m.G1
	if bq == 1 {
		goto ca
	}
	ec = 29282
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eb+56032, b+32)
	a = m.M
	bS = cK
	goto i
ca:
	ec = 107829
	goto cb
b5:
	el = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	k7 = m.G1
	if el == 0 {
		dv = k7 + 107829
		dw = 1
		goto M
	}
	em = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	k8 = m.G1
	if em == 0 {
		dv = k8 + 29282
		dw = 2
		goto M
	}
	en = 0
	k9 = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	la = Fn10181(m, k9, 3)
	a = m.M
	if !(en <= la) {
		jz = aN
		jA = s
		jB = 350
		jC = en
		goto ar
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		c = aN
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		c = aN
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = aN
	goto G
bF:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	ll = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[164])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if eN == eL {
		goto cc
	}
	ln = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, l0, eM, d)
	a = m.M
	eO = ln
cd:
	eP = 0
	eQ = 362
	if eO < eP {
		l = eP
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[165])))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if eS == 0 {
		goto ce
	}
	lr = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, l0, eR, d)
	a = m.M
	eT = lr
cf:
	eU = 0
	if eT < eU {
		l = eU
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
cg:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[166])))
	ao = m.Env.PyObject_VectorcallMethod(m, lu, b+64, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10049(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	eW = 363
	if ao == bu {
		l = bu
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lv = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[167])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if eY == 0 {
		goto ch
	}
	lx = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, ao)
	a = m.M
	eZ = lx
ci:
	e0 = 0
	if eZ < e0 {
		l = e0
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto aw
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e4 = 364
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[168])))
	e5 = Fn10220(m, c, lA)
	a = m.M
	if e5 < 0 {
		bB = b4
		bC = e4
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e5 != 0 {
		goto ck
	}
	e6 = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[169])))
	e7 = Fn10220(m, ap, lC)
	a = m.M
	if e7 < e6 {
		l = e6
		n = e4
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if e7 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		cV = c
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cV = lD
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	fb = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	b5 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[171])))
	J = m.Env.PyObject_VectorcallMethod(m, lF, b+64, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	Fn10049(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	fc = 367
	if J == b5 {
		l = b5
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lG = m.G26
	if J == lG {
		goto az
	}
	lH = m.G14
	if J == lH {
		goto az
	}
	lI = m.G5
	if J != lI {
		goto cm
	}
az:
	lJ = m.G26
	fn = base.B2i32(J == lJ)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if fn == cW {
		goto co
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[172])))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[173])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lN)+76))
	if ft == 0 {
		goto cp
	}
	lO = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l0, fs, fr)
	a = m.M
	fu = lO
cq:
	fv = 0
	if fv <= fu {
		goto aB
	}
	u = 0
	v = fv
	w = 368
	x = e
	y = d
	z = c
	A = f
	goto c
bG:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aC
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eI, lj)
	a = m.M
	if lk != 0 {
		goto cr
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	u = cS
	v = cS
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
ag:
	u = 0
	v = eH
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
bC:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aD
	}
	ld = m.G20
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, eA, le)
	a = m.M
	if lf != 0 {
		goto cs
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	u = cP
	v = cP
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
aD:
	cQ = Fn10085(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cQ == 0 {
		eH = bp
		goto ag
	}
	bs = cQ
	goto bE
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aC:
	cT = Fn10085(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cT
	if cT != 0 {
		ab = cT
		goto bI
	}
	du = b3
	goto K
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cc:
	lo = m.Env.PyObject_SetAttr(m, l0, eM, d)
	a = m.M
	eO = lo
	goto cd
ce:
	ls = m.Env.PyObject_SetAttr(m, l0, eR, d)
	a = m.M
	eT = ls
	goto cf
ch:
	ly = m.Env.PyObject_SetAttr(m, l0, eX, ao)
	a = m.M
	eZ = ly
	goto ci
ct:
	l5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[148])))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(l6)+76))
	if fX == 0 {
		goto cu
	}
	l7 = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l0, fW, P)
	a = m.M
	fY = l7
cv:
	fZ = 0
	if fY < fZ {
		l = fZ
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	l9 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[174])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ma)+76))
	if f1 == 0 {
		goto cw
	}
	mb = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l0, f0, P)
	a = m.M
	f2 = mb
cx:
	c0 = 0
	if f2 < c0 {
		l = c0
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto aE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	md = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[158])))
	me = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if f6 == 0 {
		goto cy
	}
	mf = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	as = mf
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	f7 = 376
	if as == 0 {
		l = c0
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f8 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[159])))
	f9 = Fn10212(m, as, mi)
	a = m.M
	if f9 < f8 {
		l = f8
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		goto aF
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if f9 == ca {
		Z = ca
		aa = ca
		goto aG
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	mj = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[148])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if ge == gc {
		goto cA
	}
	ml = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, l0, gd)
	a = m.M
	X = ml
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	cb = 0
	c1 = 377
	if X == cb {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	mn = m.G5
	if X != mn {
		goto cC
	}
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gf + 21364
	mo = m.G4
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_Format(m, mp, gf+107469, b)
	a = m.M
	u = 0
	v = cb
	w = c1
	x = e
	y = d
	z = c
	A = f
	goto c
j:
	u = bB
	v = 0
	w = bC
	x = e
	y = d
	z = c
	A = f
	goto c
aB:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[175])))
	O = Fn10063(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bz = 372
	if O == 0 {
		bB = b4
		bC = bz
		goto j
	}
	lW = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[157])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if fH == 0 {
		goto cD
	}
	lY = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	ar = lY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar != 0 {
		goto cF
	}
	bB = b4
	bC = 373
	goto j
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fm < fl {
		l = fl
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	fn = fm
	goto cn
ay:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[176])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[173])))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if fi == 0 {
		goto cG
	}
	lL = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, l0, fh, fg)
	a = m.M
	fj = lL
cH:
	fk = 0
	if fk <= fj {
		goto aB
	}
	u = 0
	v = fk
	w = 366
	x = e
	y = d
	z = c
	A = f
	goto c
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
cG:
	lM = m.Env.PyObject_SetAttr(m, l0, fh, fg)
	a = m.M
	fj = lM
	goto cH
co:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	bv = 370
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[177])))
	V = Fn10063(m, lR)
	a = m.M
	if V == fw {
		l = cW
		n = bv
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lT = m.G32
	if lS == lT {
		goto cI
	}
	aq = V
	by = 0
	b6 = -2147483647
	b7 = bn
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	fB = 0
	aO = Fn10066(m, aq, b7, b6, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn10049(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	if aO == 0 {
		jE = bv
		jF = e
		jG = d
		jH = c
		jI = f
		goto aa
	}
	aP = 0
	Fn10119(m, aO, aP, aP, aP)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aG = aP
	a3 = bv
	a4 = e
	a5 = d
	a6 = c
	a7 = f
	goto f
cp:
	lP = m.Env.PyObject_SetAttr(m, l0, fs, fr)
	a = m.M
	fu = lP
	goto cq
cI:
	bw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx + 1
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy + 1
cK:
	cX = 2
	cY = b + 64
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = bw
	by = bx
	b6 = cX
	b7 = cY
	goto N
cD:
	lZ = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	ar = lZ
	goto cE
cF:
	l2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l3 = m.G32
	if l2 == l3 {
		goto cL
	}
	b9 = 0
	bA = O
	fM = bn
	fN = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	l4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		bB = b9
		bC = bz
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fO + 1
cN:
	P = m.Env.PyObject_Vectorcall(m, bA, fM, fN, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Fn10049(m, b9)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aL:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	if P != 0 {
		goto ct
	}
	bB = fV
	bC = bz
	goto j
cL:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	b9 = cZ
	bA = b8
	fM = b + 64
	fN = 2
	goto cM
cu:
	l8 = m.Env.PyObject_SetAttr(m, l0, fW, P)
	a = m.M
	fY = l8
	goto cv
cw:
	mc = m.Env.PyObject_SetAttr(m, l0, f0, P)
	a = m.M
	f2 = mc
	goto cx
cy:
	mg = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	as = mg
	goto cz
O:
	cj = 0
	ad = cj
	G = cj
	H = dn
	ae = do
	af = cj
	ag = dp
	ah = e
	ai = d
	aj = c
	ak = f
	al = cj
	am = dq
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = K
	do = dk
	dp = dl
	dq = dm
	goto O
l:
	dk = 378
	dl = ci
	dm = ch
	goto P
aG:
	mD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[148])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gF == 0 {
		goto cQ
	}
	mF = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l0, gE)
	a = m.M
	L = mF
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	gG = 381
	if L != 0 {
		goto cS
	}
	dn = 0
	do = gG
	dp = Z
	dq = aa
	goto O
cA:
	mm = m.Env.PyObject_GetAttr(m, l0, gd)
	a = m.M
	X = mm
	goto cB
cC:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[179])))
	Y = Fn10064(m, X, ms, b+84, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if Y == 0 {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aN
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn10049(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	gi = 377
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mt = Fn10065(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch mt + 1 {
	case 0:
		dk = gi
		dl = K
		dm = K
		goto P
	case 1:
		gA = K
		gB = K
		goto aO
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = 0
	Fn10049(m, bD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10049(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[180])))
	bE = m.Env.PyNumber_Add(m, aQ, mv)
	a = m.M
	if bE == bD {
		ch = aQ
		ci = aR
		goto l
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	gl = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gm = b + 64 | 4
	bF = Fn10066(m, mx, gm, -2147483645, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn10049(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aP:
	if bF == 0 {
		ch = aQ
		ci = aR
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto cT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto cU
	}
	c2 = aR
	c3 = aQ
	c4 = 0
aQ:
	c5 = bF
	c6 = aQ
	bG = c2
	bH = c3
	c9 = aR
	at = c4
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
Q:
	switch cd {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
	}
	bI = c7
	bJ = c8
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	my = Fn10065(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch my + 1 {
	case 0:
		dk = gi
		dl = bI
		dm = bJ
		goto P
	case 1:
		goto cX
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10049(m, bJ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10049(m, bI)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[180])))
	bK = m.Env.PyNumber_Add(m, au, mA)
	a = m.M
	if bK == da {
		ch = au
		ci = av
		goto l
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	gv = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = Fn10066(m, mC, gm, -2147483645, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn10049(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aS:
	if bL == 0 {
		ch = au
		ci = av
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gy {
		bI = av
		bJ = au
		goto aR
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gz
	if gz == 0 {
		goto cY
	}
	bI = av
	bJ = au
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Z = gA
	aa = gB
	goto aG
cT:
	c2 = K
	c3 = K
	c4 = 1
	goto aQ
cU:
	c2 = aR
	c3 = aQ
	c4 = 2
	goto aQ
cW:
	bG = gu
	bH = gt
	at = 2
	c7 = bG
	c8 = bH
	cd = at
	goto Q
cV:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	at = 1
	cd = at
	goto Q
cY:
	c5 = bL
	c6 = au
	bG = av
	bH = au
	c9 = av
	at = 0
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
	goto Q
cX:
	gA = bI
	gB = bJ
	goto aO
cQ:
	mG = m.Env.PyObject_GetAttr(m, l0, gE)
	a = m.M
	L = mG
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	db = 0
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[183])))
	i = m.Env.PyObject_VectorcallMethod(m, mI, b+64, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	Fn10049(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto aU
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	if i == gL {
		dn = db
		do = gG
		dp = Z
		dq = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mJ = m.G26
	if i == mJ {
		goto aV
	}
	mK = m.G14
	if i == mK {
		goto aV
	}
	mL = m.G5
	if i != mL {
		goto c0
	}
aV:
	mM = m.G26
	gO = base.B2i32(i == mM)
c1:
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
c2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[184])))
	aS = m.Env.PyObject_VectorcallMethod(m, mO, b+64, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10049(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	gQ = 382
	if aS == bM {
		E = bM
		F = gQ
		goto d
	}
	gR = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[185])))
	gS = Fn10220(m, aS, mQ)
	a = m.M
	if gS < gR {
		E = gR
		F = gQ
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto aX
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gV
	if gS == gV {
		goto aW
	}
	mR = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[185])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mS)+76))
	if gX == 0 {
		goto c3
	}
	mT = m.G26
	mU = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l0, gW, mT)
	a = m.M
	gY = mU
c4:
	gZ = 0
	if gZ <= gY {
		goto c5
	}
	E = gZ
	F = 383
d:
	dj = 0
	ad = i
	G = dj
	H = E
	ae = F
	af = dj
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = dj
	am = aa
	goto e
c0:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gM <= gN {
		gO = gN
		goto c1
	}
	E = gM
	F = 382
	goto d
aY:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
c6:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[186])))
	aw = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10049(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	g9 = 389
	if aw == bN {
		E = bN
		F = g9
		goto d
	}
	nb = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[187])))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if hb == 0 {
		goto c7
	}
	nd = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, aw)
	a = m.M
	hc = nd
c8:
	hd = 0
	if hc < hd {
		E = hd
		F = g9
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < he {
		goto aZ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hf
	if hf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aZ:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hg
	nf = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[188])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if hi == hg {
		goto c9
	}
	nh = m.G5
	ni = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, l0, hh, nh)
	a = m.M
	hj = ni
da:
	dc = 0
	if dc <= hj {
		goto db
	}
	E = dc
	F = 393
	goto d
aW:
	m3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[185])))
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if g5 == 0 {
		goto dc
	}
	m5 = m.G14
	m6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, l0, g4, m5)
	a = m.M
	g6 = m6
dd:
	g7 = 0
	if g7 <= g6 {
		goto aY
	}
	E = g7
	F = 386
	goto d
c3:
	mV = m.G26
	mW = m.Env.PyObject_SetAttr(m, l0, gW, mV)
	a = m.M
	gY = mW
	goto c4
c5:
	mX = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[189])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mY)+76))
	if g1 == 0 {
		goto de
	}
	mZ = m.G5
	m0 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, l0, g0, mZ)
	a = m.M
	g2 = m0
df:
	g3 = 0
	if g3 <= g2 {
		goto aY
	}
	E = g3
	F = 384
	goto d
de:
	m1 = m.G5
	m2 = m.Env.PyObject_SetAttr(m, l0, g0, m1)
	a = m.M
	g2 = m2
	goto df
dc:
	m7 = m.G14
	m8 = m.Env.PyObject_SetAttr(m, l0, g4, m7)
	a = m.M
	g6 = m8
	goto dd
c7:
	ne = m.Env.PyObject_SetAttr(m, l0, ha, aw)
	a = m.M
	hc = ne
	goto c8
c9:
	nj = m.G5
	nk = m.Env.PyObject_SetAttr(m, l0, hh, nj)
	a = m.M
	hj = nk
	goto da
db:
	nl = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[148])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hl == 0 {
		goto dg
	}
	nn = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	N = nn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	hm = 394
	if N == 0 {
		E = dc
		F = hm
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hn + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ho = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
	dd = 0
	nq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[183])))
	h = m.Env.PyObject_VectorcallMethod(m, nq, b+64, int32(-2147483646), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	Fn10049(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	hp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a0:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	if h == hr {
		E = dd
		F = hm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nr = m.G26
	if h == nr {
		goto a1
	}
	ns = m.G14
	if h == ns {
		goto a1
	}
	nt = m.G5
	if h != nt {
		goto dj
	}
a1:
	nu = m.G26
	hu = base.B2i32(h == nu)
dk:
	if hu == 0 {
		goto a2
	}
	nv = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[185])))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hw == 0 {
		goto dl
	}
	nx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	B = nx
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	hx = 395
	if B == 0 {
		cg = hx
		goto m
	}
	nz = m.G26
	if B == nz {
		goto a3
	}
	nA = m.G14
	if B == nA {
		goto a3
	}
	nB = m.G5
	if B != nB {
		goto dn
	}
a3:
	nC = m.G26
	hA = base.B2i32(B == nC)
do:
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hA != 0 {
		goto a2
	}
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10077(m, bO, b+100, b+96, b+92)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nE = m.G27
	if nD != nE {
		goto dp
	}
	hD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hD + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ax = h
dr:
	nL = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[188])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(nM)+76))
	if hJ == 0 {
		goto ds
	}
	nN = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, hI, ax)
	a = m.M
	hK = nN
dt:
	if hK < 0 {
		hX = ax
		goto a5
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	nP = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[188])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hO == 0 {
		goto du
	}
	nR = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l0, hN)
	a = m.M
	ay = nR
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	hP = 401
	if ay == 0 {
		bP = hP
		goto n
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[159])))
	hQ = Fn10214(m, ay, nU)
	a = m.M
	if hQ < 0 {
		bP = hP
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	if hQ == hT {
		goto a8
	}
	nV = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[188])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if hV == 0 {
		goto dw
	}
	nX = m.G5
	nY = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, nX)
	a = m.M
	hW = nY
dx:
	if 0 <= hW {
		goto a8
	}
	bP = 402
n:
	od = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+96))
	of = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10081(m, bO, od, oe, of)
	a = m.M
	j = 0
	k = bP
b:
	iX = 0
	ad = i
	G = iX
	H = j
	ae = k
	af = iX
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	N = no
	goto dh
dj:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dk
	}
	j = hs
	k = 395
	goto b
m:
	j = 0
	k = cg
	goto b
R:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[191])))
	aT = Fn10063(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	cf = 407
	if aT == 0 {
		cg = cf
		goto m
	}
	h3 = 0
	h4 = Fn10196(m, d, aT)
	a = m.M
	if h4 < h3 {
		j = h3
		k = cf
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a9
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h7
	if h4 != 0 {
		goto o
	}
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[192])))
	aU = Fn10063(m, op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if aU == 0 {
		j = h7
		k = cf
		goto b
	}
	h8 = 0
	h9 = Fn10196(m, d, aU)
	a = m.M
	if h9 < h8 {
		j = h8
		k = cf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if h9 != 0 {
		goto o
	}
	ic = 408
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[193])))
	id = Fn10221(m, or, d)
	a = m.M
	if id < 0 {
		j = dh
		k = ic
		goto b
	}
	if id == 0 {
		goto bb
	}
	ie = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[194])))
	ig = Fn10214(m, d, ot)
	a = m.M
	if ie <= ig {
		goto dy
	}
	ih = 0
	ad = i
	G = ie
	H = ih
	ae = ic
	af = ih
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dz:
	og = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10049(m, og)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10049(m, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	oi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10049(m, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10081(m, bO, oj, ok, ol)
	a = m.M
	goto R
a5:
	az = 0
	Fn10049(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	Fn10049(m, az)
	a = m.M
	Fn10049(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10049(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10049(m, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	Fn10049(m, az)
	a = m.M
	n6 = m.G34
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hY = Fn10080(m, bO, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	if hY != 0 {
		goto dA
	}
	bP = 397
	goto n
a2:
	nF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[188])))
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if hF == 0 {
		goto dB
	}
	nH = m.G5
	nI = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, l0, hE, nH)
	a = m.M
	hG = nI
dC:
	hH = 0
	if hH <= hG {
		goto R
	}
	j = hH
	k = 404
	goto b
dl:
	ny = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	B = ny
	goto dm
dn:
	hy = 0
	hz = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hz < hy {
		j = hy
		k = hx
		goto b
	}
	hA = hz
	goto do
dp:
	de = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	if de != 0 {
		ax = de
		goto dr
	}
	hX = 0
	goto a5
dB:
	nJ = m.G5
	nK = m.Env.PyObject_SetAttr(m, l0, hE, nJ)
	a = m.M
	hG = nK
	goto dC
ds:
	nO = m.Env.PyObject_SetAttr(m, l0, hI, ax)
	a = m.M
	hK = nO
	goto dt
du:
	nS = m.Env.PyObject_GetAttr(m, l0, hN)
	a = m.M
	ay = nS
	goto dv
a8:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10049(m, n1)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10049(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10049(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	goto R
dw:
	nZ = m.G5
	n0 = m.Env.PyObject_SetAttr(m, l0, hU, nZ)
	a = m.M
	hW = n0
	goto dx
dA:
	dg = m.G1
	Fn10082(m, dg+50225, 397, dg+1036)
	a = m.M
	Fn10184(m, bO, b+120, b+116, b+124)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[188])))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(n8)+76))
	if h0 == 0 {
		goto dD
	}
	n9 = m.G5
	oa = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, n9)
	a = m.M
	h1 = oa
dE:
	if 0 <= h1 {
		goto dz
	}
	bP = 399
	goto n
dD:
	ob = m.G5
	oc = m.Env.PyObject_SetAttr(m, l0, hZ, ob)
	a = m.M
	h1 = oc
	goto dE
bc:
	oD = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[187])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if ix == 0 {
		goto dF
	}
	oF = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, iw)
	a = m.M
	C = oF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	iy = 415
	if C == 0 {
		cg = iy
		goto m
	}
	oH = m.G26
	if C == oH {
		goto bd
	}
	oI = m.G14
	if C == oI {
		goto bd
	}
	oJ = m.G5
	if C != oJ {
		goto dH
	}
bd:
	oK = m.G26
	iB = base.B2i32(C == oK)
dI:
	iC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iC {
		goto be
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iD
	if iD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if iB != 0 {
		goto p
	}
	oL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[185])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iF == 0 {
		goto dJ
	}
	oN = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	D = oN
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	iG = 416
	if D == 0 {
		cg = iG
		goto m
	}
	oP = m.G26
	if D == oP {
		goto bf
	}
	oQ = m.G14
	if D == oQ {
		goto bf
	}
	oR = m.G5
	if D != oR {
		goto dL
	}
bf:
	oS = m.G26
	iJ = base.B2i32(D == oS)
dM:
	iK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iK {
		goto bg
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iL
	if iL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if iJ != 0 {
		goto p
	}
	oT = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[188])))
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if iN == 0 {
		goto dN
	}
	oV = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aB = oV
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		goto dP
	}
	j = 0
	k = 417
	goto b
o:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[159])))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[188])))
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(oA)+76))
	if it == 0 {
		goto dQ
	}
	oB = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, l0, is, ir)
	a = m.M
	iu = oB
dR:
	iv = 0
	if iv <= iu {
		goto bc
	}
	j = iv
	k = 410
	goto b
bb:
	ou = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[195])))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if ij == 0 {
		goto dS
	}
	ow = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	aA = ow
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	ik = 409
	if aA == 0 {
		j = dh
		k = ik
		goto b
	}
	il = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[196])))
	im = Fn10220(m, aA, oz)
	a = m.M
	if im < il {
		j = il
		k = ik
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < in {
		goto bh
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = io
	if io != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto bc
	}
	goto o
dy:
	if ig != 0 {
		goto o
	}
	goto bb
dS:
	ox = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	aA = ox
	goto dT
dQ:
	oC = m.Env.PyObject_SetAttr(m, l0, is, ir)
	a = m.M
	iu = oC
	goto dR
dF:
	oG = m.Env.PyObject_GetAttr(m, l0, iw)
	a = m.M
	C = oG
	goto dG
dH:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if iA < iz {
		j = iz
		k = iy
		goto b
	}
	iB = iA
	goto dI
p:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < iV {
		a8 = iU
		a9 = i
		ba = di
		bb = Z
		bc = e
		bd = d
		be = c
		bf = f
		bg = h
		bh = aa
		goto S
	}
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV + 1
	a8 = iW
	a9 = i
	ba = di
	bb = Z
	bc = e
	bd = d
	be = c
	bf = f
	bg = h
	bh = aa
	goto S
dJ:
	oO = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	D = oO
	goto dK
dL:
	iH = 0
	iI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iI < iH {
		j = iH
		k = iG
		goto b
	}
	iJ = iI
	goto dM
dN:
	oW = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aB = oW
	goto dO
dP:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bi
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oX = m.G5
	if aB != oX {
		goto p
	}
	oY = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[187])))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oZ)+76))
	if iR == 0 {
		goto dU
	}
	o0 = m.G26
	o1 = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, l0, iQ, o0)
	a = m.M
	iS = o1
dV:
	iT = 0
	if iT <= iS {
		goto p
	}
	j = iT
	k = 418
	goto b
dU:
	o2 = m.G26
	o3 = m.Env.PyObject_SetAttr(m, l0, iQ, o2)
	a = m.M
	iS = o3
	goto dV
bJ:
	o7 = m.Env.PyObject_GetAttr(m, l0, iY)
	a = m.M
	aV = o7
	goto bK
bL:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0 + 1
dW:
	i1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = i1 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	i2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i2 {
		goto bj
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i3
	if i3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	bQ = cl
	aW = ck
	i4 = 3
	i5 = b + 64
	goto bM
bN:
	pd = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	aD = pd
	goto bO
ak:
	goto b4
k:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bk
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dt = m.T0[cz].(func(*base.Module, int32) int32)(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	if dt == 0 {
		cp = jq
		Q = e
		R = d
		S = c
		T = f
		goto ab
	}
	cB = dt
	cC = e
	cD = d
	cE = c
	cF = f
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
	goto bv
am:
	pl = m.Env.PyObject_VectorcallDict(m, cn, bn, int32(-2147483646), int32(0))
	a = m.M
	aX = pl
	goto bR
bP:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+85)))
	if pi&8 == 0 {
		goto am
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	jj = pj
	goto bQ
bS:
	jm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jm {
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jn
	if jn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto k
bp:
	pz = m.G27
	if dx != pz {
		goto dY
	}
	pA = m.G27
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+44))
	pC = m.T0[pB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bU = pC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if bU != 0 {
		goto dZ
	}
	u = t
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
dY:
	pD = m.G25
	if dx == pD {
		pE = m.G25
		pF = *(*int32)(unsafe.Add(a, uint32(pE)+44))
		pG = m.T0[pF].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bU = pG
		goto bl
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[197])))
	pJ = m.Env.PyObject_Format(m, t, pI)
	a = m.M
	bU = pJ
	goto bl
dZ:
	pK = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = bU
	dz = pK
	goto br
bs:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jV + 1
d0:
	jW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jW {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jW + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	dA = 2
	dB = b + 84
	jX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jX {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jY
	if jY != 0 {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aF = a0
	bW = aZ
	cq = dB
	cr = dA
	goto E
}
func Fn12585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cD, kH, b, d, cE, al, aS, kI, cF, P, kJ, d8, cG, d9, cH, ea int32
	var kK, Q, R, S, eb, ec, ed, ee, kL, kM, kN, kO, c, bO, kP, kQ int32
	var kR, ef, eg, eh, ei, ej, ek, el, kS, em, kT, kU, kV, kW, aT, cI int32
	var en, eo, kX, ep, eq, kY, kZ, aU, k0, er, es, et, k1, k2, k3, k4 int32
	var k5, eu, k6, ev, k7, aV, ew, k8, ex, ey, bP, ez, k9, la, lb, eA int32
	var lc, z, eB, ld, le, am, cJ, eC, eD, eE, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, eF, eG, ly int32
	var an, T, lz, eH, lA, lB, lC, lD, lE, bQ, bR, eI, eJ, eK, eL, ao int32
	var eM, aW, eN, lF, cK, eO, eP, eQ, eR, eS, eT, bS, lG, eU, lH, lI int32
	var lJ, aX, cL, eV, eW, lK, eX, lL, lM, lN, lO, lP, eY, lQ, eZ, lR int32
	var aY, e0, lS, e1, e2, bT, e3, lT, lU, lV, e4, lW, p, e5, lX, lY int32
	var ap, cM, e6, e7, e8, lZ, l3, l4, l5, l6, l7, l8, l9, e9, fa, ma int32
	var U, fb, cN, A, fc, fd, mb, fe, mc, md, me, cO, cP, ff, mf, fg int32
	var mg, mh, mi, mj, fh, mk, ml, mm, mn, fi, mo, mp, mq, mr, fj, ms int32
	var mt, mu, mv, mw, bU, cQ, fk, fl, fm, fn, fo, aq, fp, aZ, mx, my int32
	var mz, cR, fq, fr, fs, ft, fu, fv, cS, mA, fw, mB, mC, mD, a0, cT int32
	var fx, fy, mE, fz, mF, mG, mH, mI, mJ, fA, mK, fB, mL, a1, fC, mM int32
	var fD, bV, fE, mN, mO, mP, fF, mQ, u, fG, mR, mS, ar, cU, fH, fI int32
	var fJ, mT, mU, mV, mW, mX, mY, mZ, m0, fK, fL, m1, V, fM, K, bW int32
	var fN, fO, m2, fP, m3, m4, m5, fQ, m6, fR, m7, m8, m9, na, nb, cV int32
	var cW, fS, fT, fU, fV, fW, as, fX, a2, nc, nd, cX, fY, fZ, f0, f1 int32
	var cY, f2, f3, f4, f5, ne, f6, nf, ng, nh, a3, cZ, f7, f8, ni, f9 int32
	var nj, nk, nl, nm, nn, ga, no, gb, np, a4, gc, gd, nq, ge, gf, nr int32
	var gg, ns, nt, a5, c0, c1, at, gh, gi, c2, nu, nv, gj, gk, gl, gm int32
	var c3, nw, nx, c4, a6, ny, gn, nz, nA, nB, gp, nC, gq, nD, nE, nF int32
	var a7, c5, gr, gs, nG, gt, nH, nI, nJ, nK, nL, gu, nM, gv, nN, a8 int32
	var gw, gx, nO, gy, gz, nP, gA, nQ, nR, a9, c6, c7, au, gB, gC, c8 int32
	var nS, nT, gD, gE, gF, gG, c9, nU, nV, da, ba, nW, gH, nX, nY, nZ int32
	var gI, n0, gJ, n1, n2, n3, bb, db, gK, gL, n4, gM, n5, n6, n7, n8 int32
	var n9, gN, oa, gO, ob, bc, gP, gQ, oc, gR, gS, od, oe, of, og, bd int32
	var dc, dd, av, gT, gU, de, oh, oi, gV, gW, gX, gY, df, oj, ok, dg int32
	var be, ol, gZ, om, on, bX, g0, oo, op, oq, g1, or, B, os, ot, bY int32
	var dh, g2, g3, g4, g5, g6, bf, di, g7, g, g8, g9, ha, ou, hb, W int32
	var ov, ow, l, L, hc, ox, oy, hd, he, bg, hf, oz, dj, bZ, hg, oA int32
	var hh, dk, hi, hj, bh, oB, oC, oD, oE, dl, hk, hl, oF, oG, oH, bi int32
	var hm, b0, hn, dm, ho, hp, hq, dn, hr, bj, bk, bl, hs, o, ht, hu int32
	var do, oI, b1, bm, oJ, oK, aw, oL, bn, hv, oM, oN, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, bo, n, h, C, ax, oO, oP, oQ, hG, oR int32
	var hH, hI, oS, hJ, oT, oU, oV, oW, bp, dp, hK, hL, oX, hM, oY, oZ int32
	var o0, o1, o2, hN, o3, hO, o4, bq, hP, hQ, o5, hR, o6, o7, o8, o9 int32
	var hS, pa, pb, ay, pc, dq, dr, az, pd, hT, hU, D, pe, pf, hV, pg int32
	var hW, hX, hY, b2, hZ, ph, pi, pj, pk, h0, pl, N, pm, pn, aA, br int32
	var h1, h2, ds, dt, h3, h4, bs, X, b3, b4, po, pp, du, h5, h6, pq int32
	var dv, b5, pr, ps, pt, dw, bt, pu, h7, pv, pw, h8, px, h9, py, ia int32
	var pz, pA, pB, bu, dx, ib, ic, pC, id, pD, pE, pF, pG, pH, ie, pI int32
	var ig, pJ, bv, ih, ii, pK, ij, pL, pM, pN, ik, pO, il, pP, pQ, aB int32
	var pR, dy, dz, pS, aC, im, in, dA, pT, pU, io, pV, ip, iq, ir, b6 int32
	var is, pW, pX, pY, pZ, it, p0, E, p1, p2, aD, aE, iu, iv, dB, dC int32
	var iw, ix, bw, Y, b7, b8, p3, p4, b9, iy, iz, bx, p5, dD, p6, p7 int32
	var dE, p8, by, p9, iA, qa, qb, iB, qc, iC, qd, qe, qf, bz, dF, iD int32
	var iE, qg, iF, qh, qi, qj, qk, ql, iG, qm, iH, qn, bA, iI, iJ, qo int32
	var iK, qp, iL, qq, qr, aF, qs, dG, dH, aG, qt, iM, iN, F, qu, qv int32
	var iO, qw, iP, iQ, iR, ca, iS, qx, qy, qz, qA, dI, qB, qC, aH, qD int32
	var iT, iU, iV, iW, qE, iX, qF, O, qG, qH, aI, bB, iY, iZ, dJ, dK int32
	var i0, i1, bC, Z, cb, cc, qI, qJ, dL, i2, i3, qK, dM, cd, qL, qM int32
	var qN, dN, bD, qO, i4, qP, i, j, k, dO, dP, dQ, i5, qQ, qR, qS int32
	var qT, i6, i7, i8, ce, i9, qU, qV, qW, ja, jb, qX, v, qY, jc, jd int32
	var cf, je, qZ, q0, q1, jf, q2, G, q3, q4, cg, dR, jg, jh, ji, jj int32
	var jk, dS, jl, bE, jm, jn, jo, jp, jq, jr, js, jt, q5, dT, ju, q6 int32
	var q7, bF, jv, dU, dV, jw, jx, q8, q9, ra, rb, jy, jz, jA, jB, rc int32
	var dW, jC, rd, re, bG, rf, aJ, dX, jD, jE, jF, dY, jG, jH, rg, rh int32
	var bH, bI, jI, jJ, dZ, d0, jK, jL, ch, bJ, aa, ci, jM, jN, jO, jP int32
	var jQ, jR, jS, bK, bL, ri, rj, d1, bM, jT, jU, d2, d3, jV, jW, aK int32
	var aL, aM, aN, d4, d5, cj, jX, jY, d6, rk, rl, rm, rn, ro, q, r int32
	var s, t, jZ, j0, j1, j2, j3, ck, e, f, w, x, y, cl, cm, cn int32
	var co, bN, ab, ac, ad, ae, H, I, af, J, aO, cp, j4, j5, cq, j6 int32
	var j7, cr, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, aP, aQ, aR, cs int32
	var ct, cu, cv, d7, ki, kj, kk, kl, km, kn, ko, cw, cx, cy, cz, cA int32
	var cB, kp, kq, cC, ag, ah, ai, aj, ak, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA int32
	var rp, rq, kB, kC, rr, rs, kD, kE, rt, ru, rv, kF, kG int64
	var rw, rx, ry float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lb, lC, lV, me, mi, mm, mq, mu, mP, m5, m9, oq, oE, oH, pj, pY
	_, _, _, _ = qz, qW, q1, ro
	cD = 0
	kH = m.G0
	b = kH - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cD
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cE = b + 320 | 4
	al = b + 324
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cF = kI
bn:
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	if P == 0 {
		goto bo
	}
	kJ = m.G5
	if P != kJ {
		goto bp
	}
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if d8 != 0 {
		cF = d8
		goto bn
	}
	cG = 0
	Q = cG
	R = cG
	S = cG
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ao
	}
	kL = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = kL
ap:
	if c != 0 {
		goto br
	}
	bO = 0
	Fn12512(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bO
	kP = m.G19
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn12521(m, aS, kQ)
	a = m.M
	if kR != 0 {
		goto bs
	}
	Fn12524(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 31
a:
	w = 0
	x = e
	y = f
d:
	cl = 0
	cm = w
	cn = x
	co = y
D:
	bN = 0
	ab = bN
	ac = bN
	ad = bN
	ae = bN
	H = cl
	I = cm
	af = bN
	J = cn
	aO = co
g:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cp == 0 {
		goto E
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j4 {
		goto E
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j5
	if j5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
E:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cq == 0 {
		goto F
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j6 {
		goto F
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j7
	if j7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
F:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cr == 0 {
		goto G
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		goto G
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	ka = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ka {
		goto H
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kb
	if kb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	kc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kc {
		goto I
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kd
	if kd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	if J == 0 {
		goto J
	}
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto J
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	kg = m.G1
	Fn12522(m, kg+74458, aO, kg+2304)
	a = m.M
	kh = 0
	if c != 0 {
		cw = kh
		cx = ab
		cy = ac
		cz = ad
		cA = ae
		cB = af
		goto aq
	}
	cC = kh
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	ak = af
K:
	if ak == 0 {
		goto L
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kr {
		goto L
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ks
	if ks != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ai == 0 {
		goto M
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kt {
		goto M
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ku
	if ku != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	if ag == 0 {
		goto N
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kv {
		goto N
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kw
	if kw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	if ah == 0 {
		goto O
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kx {
		goto O
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ky
	if ky != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if aj == 0 {
		goto P
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kz {
		goto P
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kA
	if kA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
P:
	m.G0 = b + 368
	return cC
bp:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d9 + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ea + 1
bu:
	kK = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	R = cH
	S = kK
	goto bq
ao:
	if ec == 0 {
		goto bv
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if kM != 0 {
		kN = Fn12586(m, l1, l2)
		a = m.M
		c = kN
		goto ap
	}
bv:
	kO = Fn12587(m, l1, l2)
	a = m.M
	c = kO
	goto ap
aq:
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kq
	if kq != 0 {
		cC = cw
		ag = cx
		ah = cy
		ai = cz
		aj = cA
		ak = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cC = cw
	ag = cx
	ah = cy
	ai = cz
	aj = cA
	ak = cB
	goto K
ar:
	*(*int32)(unsafe.Add(a, uint32(kn))) = 0
	cw = ki
	cx = kj
	cy = kk
	cz = kl
	cA = km
	cB = ko
	goto aq
l:
	d7 = 0
	ki = cs
	kj = d7
	kk = d7
	kl = ct
	km = d7
	kn = cu
	ko = cv
	goto ar
e:
	cs = aP
	ct = 0
	cu = aQ
	cv = aR
	goto l
as:
	ck = 0
	ab = ck
	ac = ck
	ad = ck
	ae = ck
	H = jZ
	I = j0
	af = j1
	J = j2
	aO = j3
	goto g
c:
	jZ = 0
	j0 = q
	j1 = r
	j2 = s
	j3 = t
	goto as
Q:
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto at
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d6
	rk = Fn12596(m)
	a = m.M
	if rk != 0 {
		q = cj
		r = g
		s = d6
		t = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d5
	rl = m.G1
	rm = m.G34
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+56032, b+304)
	a = m.M
	q = cj
	r = g
	s = d6
	t = L
	goto c
f:
	ab = n
	ac = h
	ad = C
	ae = 0
	H = aK
	I = aL
	af = g
	J = aM
	aO = aN
	goto g
au:
	if i5 != 0 {
		goto bw
	}
	qQ = m.G26
	if h == qQ {
		goto av
	}
	qR = m.G14
	if h == qR {
		goto av
	}
	qS = m.G5
	if h != qS {
		goto bx
	}
av:
	qT = m.G26
	i8 = base.B2i32(h == qT)
by:
	if i8 == 0 {
		goto bz
	}
bw:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ce != 0 {
		goto bA
	}
	i9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = i9 + 14620
	qU = m.G17
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, i9+68169, b+256)
	a = m.M
	ja = 0
	aK = ja
	aL = ja
	aM = ax
	aN = 53
	goto f
R:
	q = dO
	r = dP
	s = 0
	t = dQ
	goto c
b:
	q = 0
	r = i
	s = j
	t = k
	goto c
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bX != 0 {
		goto bB
	}
	g0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g0 + 44734
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, g0+68169, b+176)
	a = m.M
	e = 0
	f = 49
	goto a
n:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[198])))
	bd = Fn12591(m, l2, og, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bd
	dc = 46
	dd = 0
	if bd == dd {
		e = dd
		f = dc
		goto a
	}
	av = Fn12592(m, l1, b+364, b+352)
	a = m.M
	if av == 0 {
		e = dd
		f = dc
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = de
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[199])))
	gV = Fn12593(m, av, oi)
	a = m.M
	if gV < de {
		w = av
		x = de
		y = dc
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gW {
		goto ax
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gX
	if gX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if gV == 0 {
		goto m
	}
	gY = 47
	df = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[198])))
	dg = Fn12591(m, l2, ok, 5)
	a = m.M
	if dg == df {
		e = df
		f = gY
		goto a
	}
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = be
	if be == 0 {
		w = dg
		x = df
		y = gY
		goto d
	}
	ol = m.G14
	gZ = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < gZ {
		goto bC
	}
	om = m.G14
	*(*int32)(unsafe.Add(a, uint32(om))) = gZ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = dg
	on = m.G14
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = on
	aP = be
	aQ = b + 352
	aR = 0
	goto e
ay:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[200])))
	if c != oe {
		goto m
	}
	goto n
az:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = m.G33
	if n1 != n2 {
		goto bD
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n3 != 1 {
		goto bE
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = bb & 32
	gK = int32(uint32(bb)>>2) & 7
	if gK == 1 {
		goto bF
	}
	if gK != 2 {
		goto bG
	}
	if db == 0 {
		goto bH
	}
	if bb&64 != 0 {
		goto bI
	}
	gL = 28
bJ:
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+gL))))
	bc = n4
o:
	if bc == 102 {
		gP = 1
		goto bK
	}
bE:
	gP = 0
bK:
	gS = gP
bL:
	if gS == 0 {
		goto m
	}
	goto n
p:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[201])))
	a9 = Fn12591(m, l2, nR, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a9
	c6 = 44
	c7 = 0
	if a9 == c7 {
		e = c7
		f = c6
		goto a
	}
	au = Fn12592(m, l1, b+364, b+352)
	a = m.M
	if au == 0 {
		e = c7
		f = c6
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aA:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c8
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[202])))
	gD = Fn12593(m, au, nT)
	a = m.M
	if gD < c8 {
		w = au
		x = c8
		y = c6
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gE {
		goto aB
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gF
	if gF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if gD == 0 {
		goto bM
	}
	gG = 45
	c9 = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[201])))
	da = Fn12591(m, l2, nV, 4)
	a = m.M
	if da == c9 {
		e = c9
		f = gG
		goto a
	}
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ba
	if ba == 0 {
		w = da
		x = c9
		y = gG
		goto d
	}
	nW = m.G26
	gH = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < gH {
		goto bN
	}
	nX = m.G26
	*(*int32)(unsafe.Add(a, uint32(nX))) = gH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = da
	nY = m.G26
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = nY
	aP = ba
	aQ = b + 352
	aR = 0
	goto e
aC:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nE = m.G33
	if nD != nE {
		goto bO
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nF != 1 {
		goto bP
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c5 = a7 & 32
	gr = int32(uint32(a7)>>2) & 7
	if gr == 1 {
		goto bQ
	}
	if gr != 2 {
		goto bR
	}
	if c5 == 0 {
		goto bS
	}
	if a7&64 != 0 {
		goto bT
	}
	gs = 28
bU:
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(c+gs))))
	a8 = nG
q:
	if a8 == 116 {
		gw = 1
		goto bV
	}
bP:
	gw = 0
bV:
	gz = gw
bW:
	if gz != 0 {
		goto p
	}
	nP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[200])))
	if c != gA {
		gJ = gA
		goto az
	}
	goto n
S:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[201])))
	a5 = Fn12591(m, l2, nt, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a5
	c0 = 42
	c1 = 0
	if a5 == c1 {
		e = c1
		f = c0
		goto a
	}
	at = Fn12592(m, l1, b+364, b+352)
	a = m.M
	if at == 0 {
		e = c1
		f = c0
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gh {
		goto aD
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gi
	if gi != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c2
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[203])))
	gj = Fn12593(m, at, nv)
	a = m.M
	if gj < c2 {
		w = at
		x = c2
		y = c0
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gk {
		goto aE
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gl
	if gl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	if gj == 0 {
		goto bX
	}
	gm = 43
	c3 = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[201])))
	c4 = Fn12591(m, l2, nx, 4)
	a = m.M
	if c4 == c3 {
		e = c3
		f = gm
		goto a
	}
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a6
	if a6 == 0 {
		w = c4
		x = c3
		y = gm
		goto d
	}
	ny = m.G5
	gn = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < gn {
		goto bY
	}
	nz = m.G5
	*(*int32)(unsafe.Add(a, uint32(nz))) = gn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = c4
	nA = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = nA
	aP = a6
	aQ = b + 352
	aR = 0
	goto e
T:
	ne = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[204])))
	if c == f6 {
		goto S
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ng = m.G33
	if nf != ng {
		goto bZ
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if nh != 1 {
		goto b0
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = a3 & 32
	f7 = int32(uint32(a3)>>2) & 7
	if f7 == 1 {
		goto b1
	}
	if f7 != 2 {
		goto b2
	}
	if cZ == 0 {
		goto b3
	}
	if a3&64 != 0 {
		goto b4
	}
	f8 = 28
b5:
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(c+f8))))
	a4 = ni
r:
	if a4 == 110 {
		gc = 1
		goto b6
	}
b0:
	gc = 0
b6:
	gf = gc
b7:
	if gf != 0 {
		goto S
	}
	nr = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[205])))
	if c != gg {
		gq = gg
		goto aC
	}
	goto p
b8:
	aP = cX
	aQ = b + 352
	aR = cY
	goto e
aF:
	i = f4
	j = 0
	k = f5
	goto b
s:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bV != 0 {
		goto b9
	}
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fE + 4599
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, fE+68169, b+128)
	a = m.M
	e = 0
	f = 41
	goto a
U:
	mA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[206])))
	if c == fw {
		goto s
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mC = m.G33
	if mB != mC {
		goto ca
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mD != 1 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cT = a0 & 32
	fx = int32(uint32(a0)>>2) & 7
	if fx == 1 {
		goto cb
	}
	if fx != 2 {
		goto cc
	}
	if cT == 0 {
		goto cd
	}
	if a0&64 != 0 {
		goto ce
	}
	fy = 28
cf:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(c+fy))))
	a1 = mE
t:
	if a1 == 91 {
		goto s
	}
	goto T
cg:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mf != 0 {
		goto ch
	}
	fg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg + 74487
	mg = m.G17
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, fg+68169, b+64)
	a = m.M
V:
	cl = p
	cm = A
	cn = 0
	co = 39
	goto D
W:
	ff = 0
	cl = cO
	cm = ff
	cn = ff
	co = cP
	goto D
u:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e2
	bT = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bT != 0 {
		goto ci
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3 + 14107
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, e3+68169, b+32)
	a = m.M
	e = e2
	f = 38
	goto a
X:
	lG = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[207])))
	if c == eU {
		goto u
	}
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lI = m.G33
	if lH != lI {
		goto cj
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lJ != 1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = aX & 32
	eV = int32(uint32(aX)>>2) & 7
	if eV == 1 {
		goto ck
	}
	if eV != 2 {
		goto cl
	}
	if cL == 0 {
		goto cm
	}
	if aX&64 != 0 {
		goto cn
	}
	eW = 28
co:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(c+eW))))
	aY = lK
v:
	if aY == 123 {
		goto u
	}
	goto U
Y:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if lz != 0 {
		goto cp
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH + 13632
	lA = m.G17
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, eH+68169, b+16)
	a = m.M
	cO = T
	cP = 36
	goto W
h:
	if an != 0 {
		T = an
		goto Y
	}
	e = 0
	f = 36
	goto a
cq:
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eD != 0 {
		goto cr
	}
	eG = eF
cs:
	ly = m.Env.PyLong_FromLong(m, eG+1)
	a = m.M
	an = ly
	goto h
ct:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[207])))
	lp = m.G5
	if lo == lp {
		goto u
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[206])))
	if c == lr {
		goto s
	}
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[204])))
	lu = m.G5
	if lt == lu {
		goto S
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[205])))
	lx = m.G5
	if lw == lx {
		goto p
	}
	goto ay
Z:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ey
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bP != 0 {
		goto cu
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ez + 59237
	k9 = m.G17
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, ez+68169, b)
	a = m.M
	e = ey
	f = 36
	goto a
cv:
	ew = 0
	k8 = m.Env.PyObject_RichCompare(m, c, em, int32(2))
	a = m.M
	ex = Fn12589(m, k8)
	a = m.M
	if ew <= ex {
		goto cw
	}
	e = ew
	f = 35
	goto a
i:
	if aV == 34 {
		goto Z
	}
	goto X
cx:
	if cI == 0 {
		goto cy
	}
	if aT&64 != 0 {
		goto cz
	}
	eu = 28
cA:
	ev = c + eu
cB:
	k7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	aV = k7
	goto i
cC:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(k4))))
	aV = k5
	goto i
cD:
	if cI == 0 {
		goto cE
	}
	if aT&64 != 0 {
		goto cF
	}
	et = 28
cG:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+et))))
	aV = k1
	goto i
bs:
	ep = m.G1
	Fn12522(m, ep+74458, 31, ep+2304)
	a = m.M
	Fn12523(m, aS, b+360, b+356, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eq
	kY = m.G15
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	aU = Fn12527(m, kZ, b+324, -2147483647)
	a = m.M
	if aU == eq {
		goto aa
	}
	k0 = m.G5
	Fn12588(m, aU, k0)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aa:
	Fn12524(m, aS, R, Q, S)
	a = m.M
	e = bO
	f = 33
	goto a
br:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	if R == ef {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if Q == 0 {
		goto ac
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if S == 0 {
		goto ad
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	kS = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[208])))
	if c == em {
		goto Z
	}
	kT = m.G5
	if c == kT {
		goto ct
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kV = m.G33
	if kU != kV {
		goto cv
	}
	kW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kW != 1 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = aT & 32
	en = int32(uint32(aT)>>2) & 7
	if en == 1 {
		goto cD
	}
	if en != 2 {
		goto cx
	}
	if cI == 0 {
		goto cC
	}
	if aT&64 != 0 {
		goto cH
	}
	eo = 28
cI:
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(c+eo))))
	aV = kX
	goto i
cH:
	eo = 20
	goto cI
cE:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	aV = k3
	goto i
cF:
	et = 20
	goto cG
cy:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ev = k6
	goto cB
cz:
	eu = 20
	goto cA
cw:
	if ex == 0 {
		goto X
	}
	goto Z
cu:
	eA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eA {
		z = bP
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eA + 1
	lc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	z = lc
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ld = m.G27
	le = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[209])))
	if eB != ld {
		goto cK
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cJ&1 == 0 {
		goto cL
	}
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		T = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eC + 1
	T = am
	goto Y
cK:
	lk = m.G25
	if eB != lk {
		goto cM
	}
	rw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	ll = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	an = ll
	goto h
cL:
	eD = cJ & 2
	eE = int32(uint32(cJ) >> 3)
	if eE == 1 {
		goto cq
	}
	if eE != 2 {
		goto cN
	}
	rp = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kB = rp<<30 | rq
	if eD != 0 {
		goto cO
	}
	kC = kB
cP:
	lf = m.Env.PyLong_FromLongLong(m, kC+1)
	a = m.M
	an = lf
	goto h
cN:
	lg = m.G27
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+48))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.T0[li].(func(*base.Module, int32, int32) int32)(m, l2, am)
	a = m.M
	an = lj
	goto h
cO:
	kC = 0 - kB
	goto cP
cM:
	lm = m.Env.PyNumber_Add(m, l2, am)
	a = m.M
	an = lm
	goto h
cr:
	eG = 0 - eF
	goto cs
cp:
	lD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lE = m.G32
	if lD == lE {
		goto cQ
	}
	ao = 0
	eM = cE
	aW = z
	eN = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
	lF = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lF
	cK = Fn12527(m, aW, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cK
	if ao == 0 {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bS
	if cK == bS {
		goto cS
	}
	aP = cK
	aQ = b + 352
	aR = bS
	goto e
cQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eI {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eI + 1
cT:
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bR
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	ao = bQ
	eM = b + 320
	aW = bR
	eN = 4
	goto cR
cS:
	i = bS
	j = 0
	k = 36
	goto b
cj:
	e0 = 0
	lS = m.Env.PyObject_RichCompare(m, c, eU, int32(2))
	a = m.M
	e1 = Fn12589(m, lS)
	a = m.M
	if e0 <= e1 {
		goto cV
	}
	e = e0
	f = 37
	goto a
cl:
	if cL == 0 {
		goto cW
	}
	if aX&64 != 0 {
		goto cX
	}
	eY = 28
cY:
	eZ = c + eY
cZ:
	lR = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aY = lR
	goto v
cm:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	aY = lP
	goto v
ck:
	if cL == 0 {
		goto c0
	}
	if aX&64 != 0 {
		goto c1
	}
	eX = 28
c2:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c+eX))))
	aY = lL
	goto v
cn:
	eW = 20
	goto co
c0:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	aY = lN
	goto v
c1:
	eX = 20
	goto c2
cW:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eZ = lQ
	goto cZ
cX:
	eY = 20
	goto cY
cV:
	if e1 == 0 {
		goto U
	}
	goto u
ci:
	e4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e4 {
		p = bT
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e4 + 1
	lW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = lW
c3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = m.G27
	lY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[209])))
	if e5 != lX {
		goto c4
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM&1 == 0 {
		goto c5
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ap
	fb = ap
c7:
	cN = 38
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		cO = p
		cP = cN
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fc {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fc + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l1
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fd
	mb = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if mb != 0 {
		goto cg
	}
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 13632
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, fe+68169, b+48)
	a = m.M
	cl = p
	cm = A
	cn = fd
	co = cN
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = U
	if U != 0 {
		fb = U
		goto c7
	}
	cO = p
	cP = 38
	goto W
c9:
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e7 != 0 {
		goto da
	}
	fa = e9
db:
	ma = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	U = ma
	goto j
c4:
	l7 = m.G25
	if e5 != l7 {
		goto dc
	}
	rx = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	l8 = m.Env.PyFloat_FromDouble(m, base.F64_add(rx, float64(1)))
	a = m.M
	U = l8
	goto j
c5:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto c9
	}
	if e8 != 2 {
		goto dd
	}
	rr = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rs = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kD = rr<<30 | rs
	if e7 != 0 {
		goto de
	}
	kE = kD
df:
	lZ = m.Env.PyLong_FromLongLong(m, kE+1)
	a = m.M
	U = lZ
	goto j
dd:
	l3 = m.G27
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, l2, ap)
	a = m.M
	U = l6
	goto j
de:
	kE = 0 - kD
	goto df
dc:
	l9 = m.Env.PyNumber_Add(m, l2, ap)
	a = m.M
	U = l9
	goto j
da:
	fa = 0 - e9
	goto db
ch:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if mj == 0 {
		fh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh + 55423
		mk = m.G17
		ml = *(*int32)(unsafe.Add(a, uint32(mk)))
		mm = m.Env.PyErr_Format(m, ml, fh+68169, b+80)
		a = m.M
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if mn == 0 {
		fi = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fi + 55435
		mo = m.G17
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, fi+68169, b+96)
		a = m.M
		goto V
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mr == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + 47063
		ms = m.G17
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, fj+68169, b+112)
		a = m.M
		goto V
	}
	mv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G32
	if mv == mw {
		goto dg
	}
	fo = -2147483642
	aq = 0
	fp = cE
	aZ = p
dh:
	mx = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	rt = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = rt
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mz
	cR = Fn12527(m, aZ, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cR
	if aq == 0 {
		goto af
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fs {
		goto aJ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ft
	if ft != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aK:
	cS = 0
	if cR == cS {
		f4 = cS
		f5 = cN
		goto aF
	}
	aP = cR
	aQ = b + 352
	aR = cS
	goto e
dg:
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bU
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
di:
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fl + 1
dj:
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	fo = 7
	aq = bU
	fp = b + 320
	aZ = cQ
	goto dh
ca:
	fC = 0
	mM = m.Env.PyObject_RichCompare(m, c, fw, int32(2))
	a = m.M
	fD = Fn12589(m, mM)
	a = m.M
	if fC <= fD {
		goto dk
	}
	e = fC
	f = 40
	goto a
cc:
	if cT == 0 {
		goto dl
	}
	if a0&64 != 0 {
		goto dm
	}
	fA = 28
dn:
	fB = c + fA
do:
	mL = *(*int32)(unsafe.Add(a, uint32(fB)))
	a1 = mL
	goto t
cd:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(mI))))
	a1 = mJ
	goto t
cb:
	if cT == 0 {
		goto dp
	}
	if a0&64 != 0 {
		goto dq
	}
	fz = 28
dr:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(c+fz))))
	a1 = mF
	goto t
ce:
	fy = 20
	goto cf
dp:
	mG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	a1 = mH
	goto t
dq:
	fz = 20
	goto dr
dl:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fB = mK
	goto do
dm:
	fA = 20
	goto dn
dk:
	if fD == 0 {
		goto T
	}
	goto s
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fF {
		u = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fF + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = mQ
ds:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mR = m.G27
	mS = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[209])))
	if fG != mR {
		goto dt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cU&1 == 0 {
		goto du
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	fM = ar
dw:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = K
	bW = 41
	if K == 0 {
		fQ = bW
		goto aM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fN {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fN + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l1
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fO
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if m2 == 0 {
		fP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP + 74487
		m3 = m.G17
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, fP+68169, b+144)
		a = m.M
		w = u
		x = fO
		y = bW
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if m6 != 0 {
		goto dy
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fR + 55412
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, fR+68169, b+160)
	a = m.M
	w = u
	x = 0
	y = bW
	goto d
aM:
	w = u
	x = 0
	y = fQ
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = V
	if V != 0 {
		fM = V
		goto dw
	}
	fQ = 41
	goto aM
dz:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fI != 0 {
		goto dA
	}
	fL = fK
dB:
	m1 = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	V = m1
	goto k
dt:
	mY = m.G25
	if fG != mY {
		goto dC
	}
	ry = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	mZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ry, float64(1)))
	a = m.M
	V = mZ
	goto k
du:
	fI = cU & 2
	fJ = int32(uint32(cU) >> 3)
	if fJ == 1 {
		goto dz
	}
	if fJ != 2 {
		goto dD
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	kF = ru<<30 | rv
	if fI != 0 {
		goto dE
	}
	kG = kF
dF:
	mT = m.Env.PyLong_FromLongLong(m, kG+1)
	a = m.M
	V = mT
	goto k
dD:
	mU = m.G27
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+48))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, l2, ar)
	a = m.M
	V = mX
	goto k
dE:
	kG = 0 - kF
	goto dF
dC:
	m0 = m.Env.PyNumber_Add(m, l2, ar)
	a = m.M
	V = m0
	goto k
dA:
	fL = 0 - fK
	goto dB
dy:
	na = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nb = m.G32
	if na == nb {
		goto dG
	}
	fW = -2147483645
	as = 0
	fX = cE
	a2 = u
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = as
	nc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nc
	cX = Fn12527(m, a2, fX, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	if as == 0 {
		goto ag
	}
	fY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fY {
		goto ag
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fZ
	if fZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f0 {
		goto aN
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f1
	if f1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto aO
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aO:
	if cX != 0 {
		goto b8
	}
	f4 = cY
	f5 = bW
	goto aF
dG:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fS {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fS + 1
dI:
	fT = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fT + 1
dJ:
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		goto aP
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fV
	if fV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	fW = 4
	as = cW
	fX = b + 320
	a2 = cV
	goto dH
bZ:
	gd = 0
	nq = m.Env.PyObject_RichCompare(m, c, f6, int32(2))
	a = m.M
	ge = Fn12589(m, nq)
	a = m.M
	if gd <= ge {
		gf = ge
		goto b7
	}
	e = gd
	f = 42
	goto a
b2:
	if cZ == 0 {
		goto dK
	}
	if a3&64 != 0 {
		goto dL
	}
	ga = 28
dM:
	gb = c + ga
dN:
	np = *(*int32)(unsafe.Add(a, uint32(gb)))
	a4 = np
	goto r
b3:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(nm))))
	a4 = nn
	goto r
b1:
	if cZ == 0 {
		goto dO
	}
	if a3&64 != 0 {
		goto dP
	}
	f9 = 28
dQ:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(c+f9))))
	a4 = nj
	goto r
b4:
	f8 = 20
	goto b5
dO:
	nk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(nk))))
	a4 = nl
	goto r
dP:
	f9 = 20
	goto dQ
dK:
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gb = no
	goto dN
dL:
	ga = 20
	goto dM
bX:
	nB = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[205])))
	if c == gp {
		goto p
	}
	nC = m.G5
	if c == nC {
		goto ay
	}
	gq = gp
	goto aC
bO:
	gx = 0
	nO = m.Env.PyObject_RichCompare(m, c, gq, int32(2))
	a = m.M
	gy = Fn12589(m, nO)
	a = m.M
	if gx <= gy {
		gz = gy
		goto bW
	}
	e = gx
	f = 44
	goto a
bR:
	if c5 == 0 {
		goto dR
	}
	if a7&64 != 0 {
		goto dS
	}
	gu = 28
dT:
	gv = c + gu
dU:
	nN = *(*int32)(unsafe.Add(a, uint32(gv)))
	a8 = nN
	goto q
bS:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK))))
	a8 = nL
	goto q
bQ:
	if c5 == 0 {
		goto dV
	}
	if a7&64 != 0 {
		goto dW
	}
	gt = 28
dX:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(c+gt))))
	a8 = nH
	goto q
bT:
	gs = 20
	goto bU
dV:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(nI))))
	a8 = nJ
	goto q
dW:
	gt = 20
	goto dX
dR:
	nM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gv = nM
	goto dU
dS:
	gu = 20
	goto dT
bM:
	nZ = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[200])))
	if c == gI {
		goto n
	}
	n0 = m.G5
	if c == n0 {
		goto m
	}
	gJ = gI
	goto az
bD:
	gQ = 0
	oc = m.Env.PyObject_RichCompare(m, c, gJ, int32(2))
	a = m.M
	gR = Fn12589(m, oc)
	a = m.M
	if gQ <= gR {
		gS = gR
		goto bL
	}
	e = gQ
	f = 46
	goto a
bG:
	if db == 0 {
		goto dY
	}
	if bb&64 != 0 {
		goto dZ
	}
	gN = 28
d0:
	gO = c + gN
d1:
	ob = *(*int32)(unsafe.Add(a, uint32(gO)))
	bc = ob
	goto o
bH:
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(n8))))
	bc = n9
	goto o
bF:
	if db == 0 {
		goto d2
	}
	if bb&64 != 0 {
		goto d3
	}
	gM = 28
d4:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+gM))))
	bc = n5
	goto o
bI:
	gL = 20
	goto bJ
d2:
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	bc = n7
	goto o
d3:
	gM = 20
	goto d4
dY:
	oa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = oa
	goto d1
dZ:
	gN = 20
	goto d0
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		B = bX
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = g1 + 1
	or = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = or
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = B
	os = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ot = m.G32
	if os == ot {
		goto d6
	}
	g6 = al
	bf = B
	di = 0
	g7 = -2147483646
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	g = Fn12527(m, bf, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g
	Fn12512(m, di)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aQ:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ha
	if g != 0 {
		goto d8
	}
	e = ha
	f = 49
	goto a
d6:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
d9:
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = g3 + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bY
	g4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g4 {
		goto aR
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g5
	if g5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	g6 = b + 320
	bf = bY
	di = dh
	g7 = 3
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ou = m.G5
	if g == ou {
		goto eb
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hb + 1
ec:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[210])))
	l = m.Env.PyObject_VectorcallMethod(m, ow, b+320, int32(-2147483647), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l
	Fn12512(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = W
	L = 51
	if l == W {
		i = g
		j = W
		k = L
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ox = m.G13
	if hc == ox {
		goto ed
	}
	oy = m.G11
	if hc != oy {
		goto ee
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != 3 {
		bh = hd
		goto aS
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hf {
		dj = he
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hf + 1
	oz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = oz
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bg
	bZ = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hg {
		hh = dj
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hg + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hh = oA
eg:
	dk = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hi <= 1073741823 {
		hp = hi
		hq = bZ
		dn = dk
		hr = bg
		goto aT
	}
	bj = bZ
	bk = dk
	bl = bg
aU:
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if hs <= 1073741823 {
		goto eh
	}
	bo = b + 352
	n = bj
	h = bk
	C = bl
w:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ax
	oO = m.G5
	oP = m.G14
	oQ = m.G26
	hG = base.B2i32(n == oQ) | (base.B2i32(n == oP) | base.B2i32(n == oO))
	if hG != 1 {
		goto ei
	}
	oR = m.G26
	i5 = base.B2i32(n == oR)
	goto au
eb:
	oS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[211])))
	if c == hJ {
		goto ej
	}
	oT = m.G5
	if c == oT {
		goto ek
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G33
	if oU != oV {
		goto el
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oW != 1 {
		goto em
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = bp & 32
	hK = int32(uint32(bp)>>2) & 7
	if hK == 1 {
		goto en
	}
	if hK != 2 {
		goto eo
	}
	if dp == 0 {
		goto ep
	}
	if bp&64 != 0 {
		goto eq
	}
	hL = 28
er:
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(c+hL))))
	bq = oX
x:
	if bq == 78 {
		hP = 1
		goto es
	}
em:
	hP = 0
es:
	hS = hP
et:
	if hS == 0 {
		goto eu
	}
ej:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[212])))
	ay = Fn12591(m, l2, pb, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ay
	pc = m.G5
	dq = 57
	dr = 0
	if ay == dr {
		dO = dr
		dP = pc
		dQ = dq
		goto R
	}
	az = Fn12592(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = az
	pd = m.G5
	if az == 0 {
		q = dr
		r = pd
		s = ay
		t = dq
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hT {
		goto aV
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hU
	if hU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aV:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = D
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[213])))
	hV = Fn12593(m, az, pf)
	a = m.M
	pg = m.G5
	if hV < D {
		ab = D
		ac = D
		ad = D
		ae = D
		H = D
		I = D
		af = pg
		J = D
		aO = dq
		goto g
	}
	hW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hW {
		goto aW
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hX
	if hX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hY
	if hV == hY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b2 != 0 {
		goto ew
	}
	hZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hZ + 11043
	ph = m.G17
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_Format(m, pi, hZ+68169, b+224)
	a = m.M
	pk = m.G5
	i = pk
	j = 0
	k = 58
	goto b
aX:
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	bo = hB
	n = hC
	h = hD
	C = hE
	goto w
eh:
	hz = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hz
	hA = b + 352
	if hz != 0 {
		bo = hA
		n = bj
		h = bk
		C = bl
		goto w
	}
	hB = hA
	hC = bj
	hD = bk
	hE = bl
	hF = l
	goto aX
ee:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
	if o == 0 {
		i = g
		j = W
		k = L
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto aY
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = do
	oI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	bm = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bm
	oJ = m.G1
	if bm != 0 {
		goto ex
	}
	d4 = 0
	d5 = oJ + 29282
	cj = do
	goto Q
aT:
	*(*int32)(unsafe.Add(a, uint32(dn))) = hp + 1
	bj = hq
	bk = dn
	bl = hr
	goto aU
ey:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bi
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
ez:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hn = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hn {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hn + 1
eA:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741824 <= ho {
		bj = b0
		bk = dm
		bl = bi
		goto aU
	}
	hp = ho
	hq = b0
	dn = dm
	hr = bi
	goto aT
aS:
	if bh < 4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	oB = m.G1
	oC = m.G34
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+107293, b+272)
	a = m.M
	i = g
	j = W
	k = L
	goto b
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hj == 3 {
		goto ey
	}
	bh = hj
	goto aS
eB:
	dl = 0
	if bh < dl {
		i = g
		j = dl
		k = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bh
	hk = m.G1
	if bh == 1 {
		goto eC
	}
	hl = 29282
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hk + hl
	oF = m.G34
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hk+56032, b+288)
	a = m.M
	i = g
	j = dl
	k = L
	goto b
eC:
	hl = 107829
	goto eD
ex:
	oK = m.G1
	aw = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aw == 0 {
		d4 = 1
		d5 = oK + 107829
		cj = do
		goto Q
	}
	oL = m.G1
	bn = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bn == 0 {
		d4 = 2
		d5 = oL + 29282
		cj = aw
		goto Q
	}
	hv = 0
	oM = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	oN = Fn12594(m, oM)
	a = m.M
	if !(hv <= oN) {
		jZ = bn
		j0 = aw
		j1 = g
		j2 = hv
		j3 = L
		goto as
	}
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(hw <= 1073741823) {
		bo = b + 360
		n = aw
		h = bn
		C = bm
		goto w
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	hy = b + 360
	if hx == 0 {
		hB = hy
		hC = aw
		hD = bn
		hE = bm
		hF = o
		goto aX
	}
	bo = hy
	n = aw
	h = bn
	C = bm
	goto w
ei:
	hH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= hH {
		i5 = hH
		goto au
	}
	hI = 0
	aK = hI
	aL = hI
	aM = ax
	aN = 52
	goto f
eE:
	iX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iX {
		O = ca
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX + 1
	qF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	O = qF
eF:
	qG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	qH = m.G32
	if qG == qH {
		goto eG
	}
	bC = 0
	Z = O
	cb = al
	cc = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qJ
	dL = Fn12527(m, Z, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dL
	Fn12512(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i2 {
		goto aZ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i3
	if i3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	qK = m.G5
	dM = 62
	cd = 0
	if dL == cd {
		i = qK
		j = cd
		k = dM
		goto b
	}
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[215])))
	qN = m.G5
	dN = Fn12591(m, l2, qM, 9)
	a = m.M
	if dN == 0 {
		i = qN
		j = cd
		k = dM
		goto b
	}
	bD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	qO = m.G5
	if bD == 0 {
		q = dN
		r = qO
		s = cd
		t = dM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = dL
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = i4
	qP = m.G5
	cs = bD
	ct = i4
	cu = b + 348
	cv = qP
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l2
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dI
	qB = m.G15
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	aH = Fn12527(m, qC, b+324, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aH
	qD = m.G5
	iT = 64
	if aH == dI {
		i = qD
		j = dI
		k = iT
		goto b
	}
	iU = 0
	Fn12588(m, aH, iU)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iV {
		goto a0
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iW
	if iW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	qE = m.G5
	i = qE
	j = iU
	k = iT
	goto b
z:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[215])))
	aF = Fn12591(m, l2, qr, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aF
	qs = m.G5
	dG = 61
	dH = 0
	if aF == dH {
		dO = dH
		dP = qs
		dQ = dG
		goto R
	}
	aG = Fn12592(m, l1, b+364, b+348)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aG
	qt = m.G5
	if aG == 0 {
		q = dH
		r = qt
		s = aF
		t = dG
		goto c
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iM {
		goto a1
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iN
	if iN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[214])))
	iO = Fn12593(m, aG, qv)
	a = m.M
	qw = m.G5
	if iO < F {
		ab = F
		ac = F
		ad = F
		ae = F
		H = F
		I = F
		af = qw
		J = F
		aO = dG
		goto g
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iP {
		goto a2
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iQ
	if iQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iR
	if iO == iR {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ca != 0 {
		goto eE
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iS + 11043
	qx = m.G17
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, iS+68169, b+192)
	a = m.M
	qA = m.G5
	i = qA
	j = 0
	k = 62
	goto b
a3:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = m.G33
	if qd != qe {
		goto eH
	}
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qf != 1 {
		goto eI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = bz & 32
	iD = int32(uint32(bz)>>2) & 7
	if iD == 1 {
		goto eJ
	}
	if iD != 2 {
		goto eK
	}
	if dF == 0 {
		goto eL
	}
	if bz&64 != 0 {
		goto eM
	}
	iE = 28
eN:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(c+iE))))
	bA = qg
A:
	if bA == 45 {
		iI = 1
		goto eO
	}
eI:
	iI = 0
eO:
	iL = iI
eP:
	if iL == 0 {
		goto y
	}
	goto z
B:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[216])))
	aB = Fn12591(m, l2, pQ, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aB
	pR = m.G5
	dy = 59
	dz = 0
	if aB == dz {
		dO = dz
		dP = pR
		dQ = dy
		goto R
	}
	pS = m.G5
	aC = Fn12592(m, l1, b+364, b+348)
	a = m.M
	if aC == 0 {
		q = dz
		r = pS
		s = aB
		t = dy
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < im {
		goto a4
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dA
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[217])))
	io = Fn12593(m, aC, pU)
	a = m.M
	pV = m.G5
	if dA <= io {
		goto eQ
	}
	q = aC
	r = pV
	s = dA
	t = dy
	goto c
a5:
	if ik != 0 {
		goto B
	}
	pO = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[218])))
	if c != il {
		iC = il
		goto a3
	}
	goto z
a6:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[218])))
	if c == pN {
		goto z
	}
	goto y
a7:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G33
	if pz != pA {
		goto eR
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pB != 1 {
		goto eS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dx = bu & 32
	ib = int32(uint32(bu)>>2) & 7
	if ib == 1 {
		goto eT
	}
	if ib != 2 {
		goto eU
	}
	if dx == 0 {
		goto eV
	}
	if bu&64 != 0 {
		goto eW
	}
	ic = 28
eX:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ic))))
	bv = pC
C:
	if bv == 73 {
		ih = 1
		goto eY
	}
eS:
	ih = 0
eY:
	ik = ih
	goto a5
ev:
	px = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[219])))
	if c == h9 {
		goto B
	}
	py = m.G5
	if c == py {
		goto a6
	}
	ia = h9
	goto a7
eu:
	pw = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[219])))
	if c != h8 {
		ia = h8
		goto a7
	}
	goto B
ek:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[219])))
	o9 = m.G5
	if o8 == o9 {
		goto B
	}
	goto a6
el:
	hQ = 0
	o5 = m.Env.PyObject_RichCompare(m, c, hJ, int32(2))
	a = m.M
	hR = Fn12589(m, o5)
	a = m.M
	o6 = m.G5
	if hQ <= hR {
		hS = hR
		goto et
	}
	i = o6
	j = hQ
	k = 57
	goto b
eo:
	if dp == 0 {
		goto eZ
	}
	if bp&64 != 0 {
		goto e0
	}
	hN = 28
e1:
	hO = c + hN
e2:
	o4 = *(*int32)(unsafe.Add(a, uint32(hO)))
	bq = o4
	goto x
ep:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	bq = o2
	goto x
en:
	if dp == 0 {
		goto e3
	}
	if bp&64 != 0 {
		goto e4
	}
	hM = 28
e5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(c+hM))))
	bq = oY
	goto x
eq:
	hL = 20
	goto er
e3:
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ))))
	bq = o0
	goto x
e4:
	hM = 20
	goto e5
eZ:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hO = o3
	goto e2
e0:
	hN = 20
	goto e1
ew:
	h0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h0 {
		N = b2
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = h0 + 1
	pl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	N = pl
e6:
	pm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G32
	if pm == pn {
		goto e7
	}
	bs = 0
	X = N
	b3 = al
	b4 = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bs
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pp
	du = Fn12527(m, X, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = du
	Fn12512(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h5 {
		goto a8
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h6
	if h6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	pq = m.G5
	dv = 58
	b5 = 0
	if du == b5 {
		i = pq
		j = b5
		k = dv
		goto b
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[212])))
	pt = m.G5
	dw = Fn12591(m, l2, ps, 3)
	a = m.M
	if dw == 0 {
		i = pt
		j = b5
		k = dv
		goto b
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bt
	pu = m.G5
	if bt == 0 {
		q = dw
		r = pu
		s = b5
		t = dv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = du
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h7
	pv = m.G5
	cs = bt
	ct = h7
	cu = b + 348
	cv = pv
	goto l
e7:
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aA
	br = *(*int32)(unsafe.Add(a, uint32(N)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1 + 1
e8:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h2 + 1
e9:
	ds = 2
	dt = b + 320
	h3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < h3 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = h4
	if h4 != 0 {
		bs = aA
		X = br
		b3 = dt
		b4 = ds
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bs = aA
	X = br
	b3 = dt
	b4 = ds
	goto ai
eR:
	ii = 0
	pK = m.Env.PyObject_RichCompare(m, c, ia, int32(2))
	a = m.M
	ij = Fn12589(m, pK)
	a = m.M
	pL = m.G5
	if ii <= ij {
		ik = ij
		goto a5
	}
	i = pL
	j = ii
	k = 59
	goto b
eU:
	if dx == 0 {
		goto fa
	}
	if bu&64 != 0 {
		goto fb
	}
	ie = 28
fc:
	ig = c + ie
fd:
	pJ = *(*int32)(unsafe.Add(a, uint32(ig)))
	bv = pJ
	goto C
eV:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	bv = pH
	goto C
eT:
	if dx == 0 {
		goto fe
	}
	if bu&64 != 0 {
		goto ff
	}
	id = 28
fg:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(c+id))))
	bv = pD
	goto C
eW:
	ic = 20
	goto eX
fe:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	bv = pF
	goto C
ff:
	id = 20
	goto fg
fa:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ig = pI
	goto fd
fb:
	ie = 20
	goto fc
eQ:
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto a9
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a9:
	if io == 0 {
		goto fh
	}
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ir
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if b6 != 0 {
		goto fi
	}
	is = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = is + 11043
	pW = m.G17
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, is+68169, b+208)
	a = m.M
	pZ = m.G5
	i = pZ
	j = ir
	k = 60
	goto b
fh:
	qb = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[218])))
	if c == iB {
		goto z
	}
	qc = m.G5
	if c == qc {
		goto y
	}
	iC = iB
	goto a3
fi:
	it = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < it {
		E = b6
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = it + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	E = p0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = E
	p1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p2 = m.G32
	if p1 == p2 {
		goto fk
	}
	bw = 0
	Y = E
	b7 = al
	b8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p4
	b9 = Fn12527(m, Y, b7, b8)
	a = m.M
	Fn12512(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bx
	p5 = m.G5
	dD = 60
	if b9 == bx {
		i = p5
		j = bx
		k = dD
		goto b
	}
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[216])))
	dE = Fn12591(m, l2, p7, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dE
	p8 = m.G5
	if dE == 0 {
		q = b9
		r = p8
		s = bx
		t = dD
		goto c
	}
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = by
	p9 = m.G5
	if by == 0 {
		q = b9
		r = p9
		s = bx
		t = dD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = b9
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iA
	qa = m.G5
	cs = by
	ct = iA
	cu = b + 348
	cv = qa
	goto l
fk:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iu {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iu + 1
fl:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iv + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	dB = 2
	dC = b + 320
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		bw = aD
		Y = aE
		b7 = dC
		b8 = dB
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bw = aD
	Y = aE
	b7 = dC
	b8 = dB
	goto aj
eH:
	iJ = 0
	qo = m.Env.PyObject_RichCompare(m, c, iC, int32(2))
	a = m.M
	iK = Fn12589(m, qo)
	a = m.M
	qp = m.G5
	if iJ <= iK {
		iL = iK
		goto eP
	}
	i = qp
	j = iJ
	k = 61
	goto b
eK:
	if dF == 0 {
		goto fn
	}
	if bz&64 != 0 {
		goto fo
	}
	iG = 28
fp:
	iH = c + iG
fq:
	qn = *(*int32)(unsafe.Add(a, uint32(iH)))
	bA = qn
	goto A
eL:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(qk))))
	bA = ql
	goto A
eJ:
	if dF == 0 {
		goto fr
	}
	if bz&64 != 0 {
		goto fs
	}
	iF = 28
ft:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(c+iF))))
	bA = qh
	goto A
eM:
	iE = 20
	goto eN
fr:
	qi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(qi))))
	bA = qj
	goto A
fs:
	iF = 20
	goto ft
fn:
	qm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iH = qm
	goto fq
fo:
	iG = 20
	goto fp
eG:
	aI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aI
	bB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iY {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY + 1
fu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iZ {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ + 1
fv:
	dJ = 2
	dK = b + 320
	i0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i1
	if i1 != 0 {
		bC = aI
		Z = bB
		cb = dK
		cc = dJ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bC = aI
	Z = bB
	cb = dK
	cc = dJ
	goto ah
bb:
	aK = 0
	aL = v
	aM = jW
	aN = dU
	goto f
ak:
	jV = 0
	aK = jV
	aL = d2
	aM = jV
	aN = d3
	goto f
bc:
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jS {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jS + 1
fw:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[220])))
	d1 = m.Env.PyObject_VectorcallMethod(m, rj, b+320, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn12512(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bL
	if d1 == bL {
		goto bd
	}
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bM
	if bM == 0 {
		goto bd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jT {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jT + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = d1
	*(*int32)(unsafe.Add(a, uint32(bM)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 0
	ki = bM
	kj = n
	kk = h
	kl = C
	km = bK
	kn = b + 348
	ko = g
	goto ar
be:
	if js == 0 {
		goto fy
	}
	jt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jt {
		bF = n
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jt + 1
	bF = n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	jv = Fn12595(m, C, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jv
	dU = 53
	if jv == 0 {
		jW = ax
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jw = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	q8 = m.G26
	if h == q8 {
		goto bg
	}
	q9 = m.G14
	if h == q9 {
		goto bg
	}
	ra = m.G5
	if h != ra {
		goto fz
	}
bg:
	rb = m.G26
	jA = base.B2i32(h == rb)
fA:
	if jA == 0 {
		goto fB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		bG = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jB + 1
	bG = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bG
	rf = *(*int32)(unsafe.Add(a, uint32(b)+360))
	aJ = Fn12595(m, rf, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
	if aJ == 0 {
		d2 = v
		d3 = dU
		goto ak
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+360))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jD {
		goto bh
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jE
	if jE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bh:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jF
	dY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	jG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < jG {
		goto bi
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = jH
	if jH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	rg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rh = m.G32
	if rg == rh {
		goto fC
	}
	ch = -2147483647
	bJ = jF
	aa = v
	ci = al
an:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aJ
	jM = Fn12527(m, aa, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jM
	Fn12512(m, bJ)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jN {
		goto bj
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jO
	if jO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bj:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jQ {
		goto bk
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jR
	if jR != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bk:
	if jM == 0 {
		d2 = jP
		d3 = dU
		goto ak
	}
	goto bc
bz:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cf != 0 {
		goto fD
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = je + 9613
	qZ = m.G17
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, je+68169, b+240)
	a = m.M
	jq = ax
fE:
	jr = 0
	aK = jr
	aL = jr
	aM = jq
	aN = 55
	goto f
bx:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto by
	}
	d2 = i6
	d3 = 52
	goto ak
bA:
	jb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jb {
		v = ce
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jb + 1
	qX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = qX
fF:
	if hG != 0 {
		qY = m.G26
		js = base.B2i32(n == qY)
		goto be
	}
	jc = 0
	jd = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if jc <= jd {
		js = jd
		goto be
	}
	aK = jc
	aL = v
	aM = 0
	aN = 53
	goto f
fD:
	jf = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jf {
		G = cf
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jf + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	G = q2
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = G
	q3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q4 = m.G32
	if q3 == q4 {
		goto fH
	}
	jk = -2147483647
	dS = 0
	jl = al
	bE = G
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dS
	jm = Fn12527(m, bE, jl, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jm
	Fn12512(m, dS)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jn {
		goto bl
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jo
	if jo != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bl:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jp
	if jm != 0 {
		goto bc
	}
	jq = jp
	goto fE
fH:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jg {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jg + 1
fJ:
	jh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jh {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jh + 1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cg
	ji = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ji {
		goto bm
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jj
	if jj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bm:
	jk = 2
	dS = dR
	jl = b + 320
	bE = cg
	goto fI
fy:
	q5 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[221])))
	ju = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ju {
		bF = dT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = ju + 1
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[221])))
	bF = q7
	goto al
fz:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if jz < jy {
		jW = jy
		goto bb
	}
	jA = jz
	goto fA
fB:
	rc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[221])))
	jC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jC {
		bG = dW
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = jC + 1
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[221])))
	bG = re
	goto am
fC:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jI {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jI + 1
fL:
	jJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jJ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jJ + 1
fM:
	dZ = 2
	d0 = b + 320
	jK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jK {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jL
	if jL != 0 {
		ch = dZ
		bJ = bI
		aa = bH
		ci = d0
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ch = dZ
	bJ = bI
	aa = bH
	ci = d0
	goto an
bd:
	jU = 0
	ab = n
	ac = h
	ad = C
	ae = bK
	H = jU
	I = jU
	af = g
	J = bL
	aO = 56
	goto g
}
