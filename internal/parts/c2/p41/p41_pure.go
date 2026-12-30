//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p40"
	"unsafe"
)

func Fn401(m *base.Module, l0 int32) int32 {
	a := m.M
	var m1, e, fb, dD, m2, m3, D, fc, fd, a4, dE, m4, m5, fe, m6, ff int32
	var m7, fg, m8, m9, F, na, fh, nb, fi, dF, nc, nd, dG, fj, ne, nf int32
	var ng, nh, fk, fl, fm, fn, fo, fp, fq, x, dH, ni, nj, fr, nk, fs int32
	var nl, ft, nm, nn, W, no, fu, np, fv, nq, nr, dI, fw, fx, an, ns int32
	var fy, fz, fA, fB, A, fC, fD, fE, nt, nu, fF, fG, cY, fH, nv, fI int32
	var dJ, fJ, fK, bU, nw, nx, ny, nz, dK, fL, fM, fN, nA, nB, nC, cZ int32
	var fO, dL, fP, fQ, fR, dM, bV, bW, fS, fT, G, fU, fV, nD, dN, a5 int32
	var bX, fW, nE, nF, fX, fY, fZ, f0, f1, bY, f2, f3, f4, f5, f6, bZ int32
	var b0, f7, f8, nG, dO, f9, nH, nI, s, c, ga, nJ, nK, gb, c0, gc int32
	var nL, nM, gd, aK, ge, gf, gg, gh, gi, nN, nO, nP, nQ, nR, nS, nT int32
	var C, gj, gk, gl, nU, nV, gm, gn, c1, gp, nW, gq, dP, gr, gs, b1 int32
	var nX, nY, nZ, n0, dQ, gt, gu, gv, n1, n2, n3, c2, gw, dR, gx, gy int32
	var dS, gz, b2, b3, gA, gB, H, gC, gD, n4, dT, bv, dU, gE, n5, n6 int32
	var b4, gF, gG, n7, dV, gH, n8, n9, gI, d, b, gJ, oa, ob, oc, gK int32
	var od, gL, gM, gN, oe, gO, of, gP, og, oh, ao, dW, oi, gQ, oj, gR int32
	var dX, ok, ol, dY, gS, om, on, oo, op, gT, gU, X, gV, gW, oq, gX int32
	var or, gY, os, ot, Y, ou, gZ, ov, g0, ow, ox, g1, g2, g3, dZ, oy int32
	var g4, g5, g6, g7, b5, g8, g9, ha, hb, oz, oA, bw, hc, hd, he, hf int32
	var hg, g, f, hh, oB, oC, oD, c3, oE, hi, hj, hk, oF, oG, bx, c4 int32
	var hl, hm, hn, ho, hp, t, hq, oH, d0, oI, b6, hr, hs, oJ, oK, oL int32
	var ht, aq, oM, hu, oN, hv, oO, oP, ar, hw, hx, oQ, oR, d1, d2, hy int32
	var hz, hA, hB, b7, by, hC, hD, oS, aL, hE, hF, hG, hH, d3, hI, hJ int32
	var oT, hK, hL, oU, hM, oV, hN, oW, hO, oX, d4, oY, b8, hP, hQ, oZ int32
	var o0, o1, o2, o3, hR, as, o4, hS, o5, hT, o6, o7, at, o8, hU, hV int32
	var hW, o9, pa, d5, d6, hX, hY, hZ, h0, h1, bz, b9, h2, pb, u, h3 int32
	var h4, h5, h6, pc, pd, h7, pe, h8, pf, h9, c5, pg, ph, ia, c6, pi int32
	var pj, aM, pk, pl, d7, d8, ib, ic, id, ie, d9, ca, ig, ih, ea, ii int32
	var ij, pm, ik, pn, il, po, pp, a6, pq, pr, bA, im, in, io, ap, ip int32
	var iq, ir, eb, ps, pt, bB, is, ec, it, iu, iv, iw, ix, iy, iz, Z int32
	var pu, iA, iB, iC, iD, iE, iF, iG, iH, pv, iI, iJ, iK, pw, px, bC int32
	var iL, iM, c7, iN, iO, iP, iQ, iR, h, py, pz, aN, pA, iS, pB, iT int32
	var pC, pD, au, iU, iV, pE, pF, ed, ee, iW, iX, iY, iZ, i0, ef, cb int32
	var i1, pG, v, i2, i3, i4, i5, pH, c8, pI, pJ, i6, c9, pK, pL, aO int32
	var pM, pN, eg, eh, i7, i8, i9, ja, ei, cc, jb, jc, ej, jd, je, pO int32
	var jf, pP, jg, pQ, pR, a7, pS, pT, y, jh, ji, jj, pU, pV, jk, jl int32
	var da, jm, pW, jn, ek, jo, jp, cd, pX, pY, pZ, p0, el, jq, jr, js int32
	var p1, p2, p3, db, jt, em, ju, en, jv, jw, ce, cf, jx, jy, I, jz int32
	var jA, p4, eo, aP, cg, jB, p5, p6, jC, jD, jE, jF, jG, aa, ab, jH int32
	var jI, jJ, jK, p7, p8, aQ, p9, qa, ep, eq, jL, jM, jN, jO, ch, jP int32
	var er, jQ, bD, jR, jS, qb, qc, bE, jT, jU, jV, jW, dc, jX, jY, jZ int32
	var qd, j0, j1, qe, j2, qf, qg, qh, qi, aR, qj, j3, qk, j4, ql, qm int32
	var av, qn, j5, j6, j7, qo, qp, es, et, j8, j9, ka, kb, eu, kc, ci int32
	var kd, qq, w, ke, kf, qr, qs, kg, qt, kh, qu, ki, dd, qv, qw, kj int32
	var kk, qx, qy, aS, qz, qA, ev, ew, kl, km, kn, ko, kp, ex, cj, kq int32
	var ck, kr, ks, kt, ku, kv, kw, qB, qC, aT, qD, qE, ey, ez, kx, ky int32
	var kz, kA, eA, cl, kB, kC, kD, kE, kF, eB, qF, kG, qG, kH, qH, qI int32
	var a8, qJ, qK, B, kI, kJ, kK, kL, qL, qM, kM, kN, de, kO, qN, kP int32
	var eC, kQ, kR, cm, qO, qP, qQ, qR, eD, kS, kT, kU, qS, qT, qU, df int32
	var kV, eE, kW, kX, eF, kY, cn, co, kZ, k0, J, k1, k2, qV, eG, a9 int32
	var cp, k3, qW, qX, k4, k5, k6, k7, k8, z, E, k9, la, lb, lc, qY int32
	var qZ, bF, ld, le, lf, lg, q0, q1, aU, q2, q3, eH, eI, lh, li, lj int32
	var lk, cq, eJ, ll, lm, bG, ln, lo, q4, q5, bH, lp, lq, lr, dg, ls int32
	var lt, lu, lv, lw, q6, lx, ly, q7, q8, q9, lz, lA, lB, lC, lD, lE int32
	var eK, eL, eM, eN, lF, lG, lH, lI, ra, eO, eP, lJ, lK, lL, lM, ba int32
	var bI, bb, bc, eQ, eR, eS, lN, lO, lP, lQ, lR, lS, eT, lT, rb, dh int32
	var cr, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, rc, rd, re int32
	var di, dj, dk, dl, dm, dn, do, dp, cs, eU, eV, eW, l7, l8, l9, ma int32
	var mb, mc, ct, cu, cv, cw, cx, cy, cz, cA, md, me, mf, cB, mg, mh int32
	var mi, rf, mj, mk, rg, rh, ri, bd, ml, mm, mn, eX, mo, mp, mq, rj int32
	var rk, rl, eY, aw, ax, ay, az, cC, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, cD, cE, be, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, mC, mD, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, K, L, N, O, P, Q, R, S, T, U, V int32
	var mE, mF, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, fa, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, mG, mH, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, mI, mJ int32
	var dz, dA, dB, bT, i, j, k, l, n, o, p, q, r, mK, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var mL, mM, bo, bp, bq, br, bs, bt, bu, dC, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = nz, nC, nR, n0, n3, p0, p3, qR, qU, q9, re, ri
	m1 = m.G0
	e = m1 - 208
	m.G0 = e
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fb + 1
bE:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = dD
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = l0
	D = m.Env.PyObject_VectorcallMethod(m, m3, e+196, int32(-2147483647), dD)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
O:
	if D != 0 {
		goto bF
	}
	a4 = 0
	i = a4
	j = dD
	k = 405
	l = a4
	n = a4
	o = a4
	p = a4
	q = a4
	r = a4
a:
	mK = m.G1
	Fn248(m, mK+57994, k, mK+3496)
	a = m.M
	aV = i
	aW = j
	aX = l
	aY = n
	aZ = o
	a0 = p
	a1 = q
	a2 = r
	a3 = 0
f:
	if aV == 0 {
		bo = aW
		bp = aX
		bq = aY
		br = aZ
		bs = a0
		bt = a1
		bu = a2
		dC = a3
		goto t
	}
	bf = aV
	bg = aW
	bh = aX
	bi = aY
	bj = aZ
	bk = a0
	bl = a1
	bm = a2
	bn = a3
m:
	mL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mL {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mM
	if mM != 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bm
		dC = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bo = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
	bt = bl
	bu = bm
	dC = bn
t:
	if bu == 0 {
		goto u
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mN {
		goto u
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mO
	if mO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if bt == 0 {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mP {
		goto v
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mQ
	if mQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
v:
	if bs == 0 {
		goto w
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mR {
		goto w
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mS
	if mS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if br == 0 {
		goto x
	}
	mT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mT {
		goto x
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mU
	if mU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
x:
	if bq == 0 {
		goto y
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mV {
		goto y
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mW
	if mW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mX {
		goto z
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mY
	if mY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bo == 0 {
		goto A
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mZ {
		goto A
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = m0
	if m0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
A:
	m.G0 = e + 208
	return dC
bF:
	dE = 0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	fe = m.Env.PySequence_Contains(m, D, m5)
	a = m.M
	if dE <= fe {
		goto bG
	}
	dz = D
	dA = dE
	dB = 406
B:
	bT = 0
	i = dz
	j = dA
	k = dB
	l = bT
	n = bT
	o = bT
	p = bT
	q = bT
	r = bT
	goto a
bG:
	if fe != 1 {
		x = D
		goto P
	}
	m6 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[5])))
	m7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if fg == 0 {
		goto bH
	}
	m8 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, D, ff)
	a = m.M
	F = m8
bI:
	if F != 0 {
		goto bJ
	}
	dz = D
	dA = dE
	dB = 408
	goto B
e:
	mI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mI {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mJ
	if mJ != 0 {
		i = aA
		j = aB
		k = aC
		l = aD
		n = aE
		o = aF
		p = aG
		q = aH
		r = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	i = aA
	j = aB
	k = aC
	l = aD
	n = aE
	o = aF
	p = aG
	q = aH
	r = aI
	goto a
n:
	if cX == 0 {
		i = cO
		j = cP
		k = cQ
		l = cR
		n = cS
		o = cT
		p = cU
		q = cV
		r = cW
		goto a
	}
	aA = cO
	aB = cP
	aC = cQ
	aD = cR
	aE = cS
	aF = cT
	aG = cU
	aH = cV
	aI = cW
	aJ = cX
	goto e
c:
	mG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mG {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mH
	if mH != 0 {
		cO = ac
		cP = ad
		cQ = ae
		cR = af
		cS = ag
		cT = ah
		cU = ai
		cV = aj
		cW = ak
		cX = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	cO = ac
	cP = ad
	cQ = ae
	cR = af
	cS = ag
	cT = ah
	cU = ai
	cV = aj
	cW = ak
	cX = al
	goto n
h:
	fa = 0
	if bS == fa {
		cO = bJ
		cP = fa
		cQ = bK
		cR = bL
		cS = bM
		cT = bN
		cU = bO
		cV = bP
		cW = bQ
		cX = bR
		goto n
	}
	ac = bJ
	ad = fa
	ae = bK
	af = bL
	ag = bM
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto c
b:
	mE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mE {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mF
	if mF != 0 {
		bJ = K
		bK = L
		bL = N
		bM = O
		bN = P
		bO = Q
		bP = R
		bQ = S
		bR = U
		bS = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bJ = K
	bK = L
	bL = N
	bM = O
	bN = P
	bO = Q
	bP = R
	bQ = S
	bR = U
	bS = V
	goto h
Q:
	if e7 == 0 {
		bJ = eZ
		bK = e0
		bL = e1
		bM = e2
		bN = e3
		bO = e4
		bP = e5
		bQ = e6
		bR = e8
		bS = e9
		goto h
	}
	K = eZ
	L = e0
	N = e1
	O = e2
	P = e3
	Q = e4
	R = e5
	S = e6
	T = e7
	U = e8
	V = e9
	goto b
i:
	mC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mC {
		goto R
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mD
	if mD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
R:
	eZ = cD
	e0 = cF
	e1 = cG
	e2 = cH
	e3 = cI
	e4 = cJ
	e5 = cK
	e6 = cL
	e7 = cE
	e8 = cM
	e9 = cN
	goto Q
S:
	mB = 0
	cD = mr
	cE = ms
	be = mt
	cF = mu
	cG = mv
	cH = mw
	cI = mx
	cJ = my
	cK = mz
	cL = mA
	cM = mB
	cN = mB
	goto i
o:
	mr = dq
	ms = 0
	mt = dr
	mu = ds
	mv = dt
	mw = du
	mx = dv
	my = dw
	mz = dx
	mA = dy
	goto S
d:
	cC = 0
	dq = aw
	dr = ax
	ds = ay
	dt = cC
	du = cC
	dv = cC
	dw = cC
	dx = cC
	dy = az
	goto o
P:
	dH = 0
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[2])))
	fr = m.Env.PySequence_Contains(m, x, nj)
	a = m.M
	if dH <= fr {
		goto bK
	}
	dz = x
	dA = dH
	dB = 409
	goto B
bH:
	m9 = m.Env.PyObject_GetAttr(m, D, ff)
	a = m.M
	F = m9
	goto bI
bJ:
	na = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[11])))
	nb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(nb)+64))
	if fi == 0 {
		goto bL
	}
	dF = 408
	nc = m.G1
	nd = m.Env.Py_EnterRecursiveCall(m, nc+12755)
	a = m.M
	if nd == 0 {
		goto bM
	}
	aw = D
	ax = F
	ay = dF
	az = 0
	goto d
T:
	fn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fp {
		goto V
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fq
	if fq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	x = fm
	goto P
bL:
	fk = 0
	fl = m.Env.PyObject_Call(m, F, fh, fk)
	a = m.M
	if fl != 0 {
		fm = fl
		goto T
	}
	aw = D
	ax = F
	ay = 408
	az = fk
	goto d
bM:
	dG = 0
	fj = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, F, fh, dG)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fj != 0 {
		fm = fj
		goto T
	}
	ne = m.Env.PyErr_Occurred(m)
	a = m.M
	if ne != 0 {
		aw = D
		ax = F
		ay = dF
		az = dG
		goto d
	}
	nf = m.G1
	ng = m.G20
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	m.Env.PyErr_SetString(m, nh, nf+51292)
	a = m.M
	aw = D
	ax = F
	ay = dF
	az = dG
	goto d
bK:
	if fr != 1 {
		goto bN
	}
	nk = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[12])))
	nl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if ft == 0 {
		goto bO
	}
	nm = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, x, fs)
	a = m.M
	W = nm
bP:
	if W != 0 {
		goto bQ
	}
	dz = x
	dA = dH
	dB = 410
	goto B
W:
	rj = m.G1
	rk = m.G20
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+51292)
	a = m.M
	eY = 0
	K = mm
	L = mo
	N = eY
	O = mp
	P = eX
	Q = mn
	R = eX
	S = ml
	T = mq
	U = eY
	V = eY
	goto b
X:
	mh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mh {
		goto Y
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mi
	if mi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	rf = Fn255(m)
	a = m.M
	if rf != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = mg
	mj = m.G1
	if a5 != 0 {
		goto bS
	}
	mk = 27538
bT:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = mj + mk
	rg = m.G9
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_Format(m, rh, mj+52812, e+176)
	a = m.M
bR:
	bd = 0
	eZ = x
	e0 = 410
	e1 = bd
	e2 = bd
	e3 = bd
	e4 = bd
	e5 = bd
	e6 = 0
	e7 = a5
	e8 = bd
	e9 = bd
	goto Q
C:
	ga = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[4])))
	gb = m.Env.PySequence_Contains(m, s, nK)
	a = m.M
	if ga <= gb {
		goto bU
	}
	me = ga
	mf = 413
bV:
	cB = 0
	i = s
	j = me
	k = mf
	l = cB
	n = cB
	o = cB
	p = cB
	q = cB
	r = c
	goto a
D:
	s = bZ
	c = b0
	goto C
bN:
	nG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[3])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < f9 {
		s = x
		c = dO
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = f9 + 1
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[3])))
	s = x
	c = nI
	goto C
bO:
	nn = m.Env.PyObject_GetAttr(m, x, fs)
	a = m.M
	W = nn
	goto bP
bQ:
	no = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[13])))
	np = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(np)+64))
	if fv == 0 {
		goto bW
	}
	nq = m.G1
	nr = m.Env.Py_EnterRecursiveCall(m, nq+12755)
	a = m.M
	if nr == 0 {
		goto bX
	}
	fA = 0
bY:
	fB = 0
	fX = 410
	fY = fB
	fZ = W
	f0 = fA
	f1 = fB
bZ:
	bY = 0
	K = x
	L = fX
	N = fY
	O = bY
	P = bY
	Q = bY
	R = bY
	S = bY
	T = fZ
	U = f0
	V = f1
	goto b
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f7 {
		goto D
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f8
	if f8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto D
Z:
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	bZ = f5
	b0 = f6
	goto j
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		bZ = a5
		b0 = bX
		goto j
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		bZ = a5
		b0 = bX
		goto j
	}
	f4 = G
	f5 = a5
	f6 = bX
	goto Z
aa:
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fC {
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	if fD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	fE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nt = m.G13
	if fE == nt {
		goto b1
	}
	nu = m.G14
	if fE != nu {
		goto b2
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fF != 2 {
		bU = fF
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fH {
		fI = fG
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fH + 1
	nv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fI = nv
b3:
	dJ = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if fJ <= 1073741823 {
		fQ = fJ
		fR = cY
		dM = dJ
		goto ad
	}
	bV = cY
	bW = dJ
ae:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		bZ = bV
		b0 = bW
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT == 0 {
		f4 = A
		f5 = bV
		f6 = bW
		goto Z
	}
	bZ = bV
	b0 = bW
	goto j
bW:
	fy = 0
	fz = m.Env.PyObject_Call(m, W, fu, fy)
	a = m.M
	if fz != 0 {
		A = fz
		goto aa
	}
	fA = fy
	goto bY
bX:
	dI = 0
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, W, fu, dI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fw != 0 {
		A = fw
		goto aa
	}
	fx = 410
	an = 0
	ns = m.Env.PyErr_Occurred(m)
	a = m.M
	if ns != 0 {
		K = x
		L = fx
		N = an
		O = dI
		P = an
		Q = an
		R = an
		S = an
		T = W
		U = an
		V = an
		goto b
	}
	ml = an
	mm = x
	mn = an
	eX = an
	mo = fx
	mp = dI
	mq = W
	goto W
b4:
	fU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fU {
		goto af
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fV
	if fV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	nD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	a5 = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if a5 != 0 {
		goto b5
	}
	mg = 0
	goto X
ag:
	aw = x
	ax = A
	ay = 410
	az = 0
	goto d
b2:
	G = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if G != 0 {
		goto b4
	}
	goto ag
ad:
	*(*int32)(unsafe.Add(a, uint32(dM))) = fQ + 1
	bV = fR
	bW = dM
	goto ae
b6:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fO + 1
b7:
	dL = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741824 <= fP {
		bV = cZ
		bW = dL
		goto ae
	}
	fQ = fP
	fR = cZ
	dM = dL
	goto ad
ac:
	if bU < 3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 2
	nw = m.G1
	nx = m.G9
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+124482, e+144)
	a = m.M
	goto ag
b1:
	fK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if fK == 2 {
		goto b6
	}
	bU = fK
	goto ac
b8:
	dK = 0
	fL = 410
	if bU < dK {
		aw = x
		ax = A
		ay = fL
		az = dK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = bU
	fM = m.G1
	if bU == 1 {
		goto b9
	}
	fN = 27538
ca:
	*(*int32)(unsafe.Add(a, uint32(e)+164)) = fM + fN
	nA = m.G9
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, fM+52812, e+160)
	a = m.M
	aw = x
	ax = A
	ay = fL
	az = dK
	goto d
b9:
	fN = 124857
	goto ca
b5:
	bX = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bX == 0 {
		mg = 1
		goto X
	}
	fW = 0
	nE = m.T0[dN].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	nF = Fn256(m, nE, 2)
	a = m.M
	if fW <= nF {
		goto b0
	}
	fX = 410
	fY = fW
	fZ = a5
	f0 = G
	f1 = bX
	goto bZ
bU:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if gb != 1 {
		goto cb
	}
	if 1073741823 < c0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cc:
	gc = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = s
	gd = 0
	aK = m.Env.PyObject_VectorcallMethod(m, nM, e+196, int32(-2147483646), gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if aK != 0 {
		goto cd
	}
	me = gd
	mf = 414
	goto bV
k:
	md = 0
	ac = ct
	ad = md
	ae = cu
	af = cv
	ag = cw
	ah = cx
	ai = cy
	aj = cz
	ak = c
	al = md
	am = cA
	goto c
ai:
	ct = s
	cu = l7
	cv = 0
	cw = l8
	cx = l9
	cy = ma
	cz = mb
	cA = mc
	goto k
E:
	eW = 0
	l7 = eU
	l8 = eW
	l9 = eW
	ma = eW
	mb = eV
	mc = C
	goto ai
F:
	cs = 0
	if dj == cs {
		i = di
		j = cs
		k = dk
		l = dl
		n = dm
		o = dn
		p = do
		q = dp
		r = c
		goto a
	}
	cD = di
	cE = cs
	be = dj
	cF = dk
	cG = dl
	cH = dm
	cI = dn
	cJ = do
	cK = dp
	cL = c
	cM = cs
	cN = cs
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = l4
	l5 = m.G1
	if lV != 0 {
		goto ce
	}
	l6 = 124857
cf:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = l5 + l6
	rc = m.G9
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, l5+52812, e+96)
	a = m.M
	di = lU
	dj = lW
	dk = lX
	dl = lY
	dm = lZ
	dn = l1
	do = l2
	dp = l3
	goto F
ak:
	lR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lR {
		goto al
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lS
	if lS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	eT = 0
	lT = 414
	rb = Fn255(m)
	a = m.M
	if rb == eT {
		goto cg
	}
	dh = 0
	di = s
	dj = bv
	dk = lT
	dl = eT
	dm = dh
	dn = dh
	do = dh
	dp = dh
	goto F
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gJ {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ + 1
ch:
	oa = m.G5
	ob = m.G17
	oc = m.G18
	gK = base.B2i32(d == oc) | (base.B2i32(d == ob) | base.B2i32(d == oa))
	if gK != 1 {
		goto ci
	}
	od = m.G18
	gN = base.B2i32(d == od)
cj:
	if gN != 0 {
		goto ck
	}
	g = 0
	f = b
cl:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
cm:
	oB = m.G5
	oC = m.G17
	oD = m.G18
	c3 = base.B2i32(c == oD) | (base.B2i32(c == oC) | base.B2i32(c == oB))
	if c3 != 1 {
		goto cn
	}
	oE = m.G18
	hk = base.B2i32(c == oE)
co:
	if hk == 0 {
		t = f
		goto p
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[2])))
	bx = m.Env.PyNumber_Add(m, oG, c)
	a = m.M
	if bx != 0 {
		goto cp
	}
	i = s
	j = 0
	k = 427
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
G:
	d = dU
	b = bv
	goto l
cb:
	if 1073741823 < c0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
cq:
	n7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[3])))
	gH = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gH {
		gI = dV
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gH + 1
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[3])))
	gI = n9
cr:
	d = gI
	b = s
	goto l
cd:
	gg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+56))
	if gh == 0 {
		goto cs
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if gi != 0 {
		goto ct
	}
cs:
	nN = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = nN
	nO = m.G1
	nP = m.G15
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, nO+65605, e)
	a = m.M
	aw = s
	ax = aK
	ay = 414
	az = c
	goto d
ct:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[14])))
	C = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, aK, nT)
	a = m.M
	if C == 0 {
		aw = s
		ax = aK
		ay = 414
		az = c
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gj {
		goto am
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk
	if gk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	nU = m.G13
	if gl == nU {
		goto cu
	}
	nV = m.G14
	if gl != nV {
		goto cv
	}
	gm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gm != 2 {
		b1 = gm
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gp {
		gq = gn
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gp + 1
	nW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gq = nW
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if gr <= 1073741823 {
		gy = gr
		dS = dP
		gz = c1
		goto ao
	}
	b2 = dP
	b3 = c1
ap:
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gA {
		d = b2
		b = b3
		goto l
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gB
	if gB != 0 {
		d = b2
		b = b3
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = b2
	b = b3
	goto l
cx:
	gC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gC {
		goto aq
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gD
	if gD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	n4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(n4)+112))
	bv = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bv != 0 {
		goto cy
	}
	lQ = 0
	goto ak
ar:
	eU = 414
	eV = 0
	goto E
cv:
	H = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if H != 0 {
		goto cx
	}
	goto ar
ao:
	*(*int32)(unsafe.Add(a, uint32(dS))) = gy + 1
	b2 = dS
	b3 = gz
	goto ap
cz:
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gw {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gw + 1
cA:
	dR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741824 <= gx {
		b2 = dR
		b3 = c2
		goto ap
	}
	gy = gx
	dS = dR
	gz = c2
	goto ao
an:
	if b1 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 2
	nX = m.G1
	nY = m.G9
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_Format(m, nZ, nX+124482, e+112)
	a = m.M
	goto ar
cu:
	gs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if gs == 2 {
		goto cz
	}
	b1 = gs
	goto an
cB:
	dQ = 0
	gt = 414
	if b1 < dQ {
		eU = gt
		eV = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = b1
	gu = m.G1
	if b1 == 1 {
		goto cC
	}
	gv = 27538
cD:
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = gu + gv
	n1 = m.G9
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, gu+52812, e+128)
	a = m.M
	eU = gt
	eV = dQ
	goto E
cC:
	gv = 124857
	goto cD
cy:
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if dU == 0 {
		lQ = 1
		goto ak
	}
	gE = 0
	n5 = m.T0[dT].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n6 = Fn256(m, n5, 2)
	a = m.M
	if !(gE <= n6) {
		b4 = 0
		cD = s
		cE = dU
		be = bv
		cF = 414
		cG = b4
		cH = b4
		cI = b4
		cJ = b4
		cK = gE
		cL = c
		cM = H
		cN = b4
		goto i
	}
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto G
as:
	lP = 0
	i = s
	j = lN
	k = lO
	l = lP
	n = lP
	o = b
	p = d
	q = b
	r = c
	goto a
ci:
	gL = 0
	gM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gL <= gM {
		gN = gM
		goto cj
	}
	lN = gL
	lO = 421
	goto as
H:
	ct = s
	cu = eR
	cv = eS
	cw = 0
	cx = b
	cy = d
	cz = b
	cA = ao
	goto k
ck:
	oe = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[5])))
	of = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if gP == 0 {
		goto cE
	}
	og = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	ao = og
cF:
	dW = 0
	if ao != 0 {
		goto cG
	}
	lN = dW
	lO = 422
	goto as
cE:
	oh = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	ao = oh
	goto cF
cG:
	oi = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[6])))
	oj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(oj)+64))
	if gR == 0 {
		goto cH
	}
	dX = 422
	ok = m.G1
	ol = m.Env.Py_EnterRecursiveCall(m, ok+12755)
	a = m.M
	if ol == 0 {
		goto cI
	}
	l7 = dX
	l8 = 0
	l9 = b
	ma = d
	mb = b
	mc = ao
	goto ai
at:
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto au
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	oq = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[5])))
	or = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gY == 0 {
		goto cJ
	}
	os = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, X, gX)
	a = m.M
	Y = os
cK:
	if Y != 0 {
		goto cL
	}
	i = s
	j = dW
	k = 423
	l = 0
	n = X
	o = b
	p = d
	q = b
	r = c
	goto a
cH:
	gT = 0
	gU = m.Env.PyObject_Call(m, ao, gQ, gT)
	a = m.M
	if gU != 0 {
		X = gU
		goto at
	}
	eR = 422
	eS = gT
	goto H
cI:
	dY = 0
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, ao, gQ, dY)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		X = gS
		goto at
	}
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om != 0 {
		eR = dX
		eS = dY
		goto H
	}
	on = m.G1
	oo = m.G20
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	m.Env.PyErr_SetString(m, op, on+51292)
	a = m.M
	eR = dX
	eS = dY
	goto H
cJ:
	ot = m.Env.PyObject_GetAttr(m, X, gX)
	a = m.M
	Y = ot
	goto cK
cL:
	ou = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[7])))
	ov = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(ov)+64))
	if g0 == 0 {
		goto cM
	}
	ow = m.G1
	ox = m.Env.Py_EnterRecursiveCall(m, ow+12755)
	a = m.M
	if ox == 0 {
		goto cN
	}
	g6 = 0
cO:
	g7 = 0
	K = s
	L = 423
	N = g7
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g6
	V = g7
	goto b
av:
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g8 {
		goto aw
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g9
	if g9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	ha = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ha {
		goto ax
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hb
	if hb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[4])))
	bw = m.Env.PyNumber_Add(m, oA, b5)
	a = m.M
	if bw != 0 {
		goto cP
	}
	i = s
	j = dW
	k = 424
	l = 0
	n = b5
	o = b
	p = d
	q = b
	r = c
	goto a
cM:
	g4 = 0
	g5 = m.Env.PyObject_Call(m, Y, gZ, g4)
	a = m.M
	if g5 != 0 {
		b5 = g5
		goto av
	}
	g6 = g4
	goto cO
cN:
	g1 = 0
	g2 = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, Y, gZ, g1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g2 != 0 {
		b5 = g2
		goto av
	}
	g3 = 423
	dZ = 0
	oy = m.Env.PyErr_Occurred(m)
	a = m.M
	if oy == dZ {
		ml = c
		mm = s
		mn = d
		eX = b
		mo = g3
		mp = X
		mq = Y
		goto W
	}
	K = s
	L = g3
	N = dZ
	O = X
	P = b
	Q = d
	R = b
	S = c
	T = Y
	U = g1
	V = dZ
	goto b
cP:
	hc = Fn377(m, b, bw, 1)
	a = m.M
	if hc == 0 {
		ct = s
		cu = 424
		cv = 0
		cw = b5
		cx = b
		cy = d
		cz = b
		cA = bw
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ay:
	hf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	g = b5
	f = hc
	goto cl
cn:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hi <= hj {
		hk = hj
		goto co
	}
	i = s
	j = hi
	k = 426
	l = f
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
p:
	hq = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[8])))
	d0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[9])))
	oI = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, oH, d0, oI)
	a = m.M
	if b6 == 0 {
		goto cQ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hr {
		aq = b6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hr + 1
	aq = b6
aA:
	oM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[10])))
	oN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hv == 0 {
		goto cR
	}
	oO = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, aq, hu)
	a = m.M
	ar = oO
cS:
	if ar != 0 {
		goto cT
	}
	dq = s
	dr = aq
	ds = 428
	dt = t
	du = g
	dv = f
	dw = d
	dx = b
	dy = c
	goto o
cp:
	c4 = Fn377(m, f, bx, 1)
	a = m.M
	if c4 == 0 {
		hl = 0
		K = s
		L = 427
		N = f
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bx
		U = hl
		V = hl
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		t = c4
		goto p
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		t = c4
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c4
	goto p
aC:
	i = s
	j = 0
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cQ:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto cU
	}
	oJ = m.G22
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, hs, oK)
	a = m.M
	if oL == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	ht = Fn268(m, d0)
	a = m.M
	if ht == 0 {
		goto aC
	}
	aq = ht
	goto aA
cR:
	oP = m.Env.PyObject_GetAttr(m, aq, hu)
	a = m.M
	ar = oP
	goto cS
cT:
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	oQ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oR = m.G12
	if oQ == oR {
		goto cV
	}
	b7 = ar
	by = 0
	hC = e + 200
	hD = -2147483646
cW:
	oS = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = oS
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = by
	aL = Fn252(m, b7, hC, hD)
	a = m.M
	if by == 0 {
		goto I
	}
	hE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hE {
		goto I
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hF
	if hF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
I:
	hG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hG {
		goto aE
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hH
	if hH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aE:
	d3 = 0
	if aL != 0 {
		goto cX
	}
	i = s
	j = d3
	k = 428
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hy {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hy + 1
cY:
	hz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hz {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hz + 1
cZ:
	hA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hA {
		goto aF
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hB
	if hB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	b7 = d1
	by = d2
	hC = e + 196
	hD = 3
	goto cW
cX:
	hI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	oT = m.G5
	if aL == oT {
		goto c0
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if hL <= 1073741823 {
		goto c1
	}
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c0:
	if c3 == 0 {
		goto c2
	}
	oU = m.G18
	hN = base.B2i32(c == oU)
c3:
	oW = m.G5
	if hN == 0 {
		Z = oW
		goto J
	}
	hO = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[8])))
	d4 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9])))
	oY = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, oX, d4, oY)
	a = m.M
	if b8 == 0 {
		goto c4
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hP {
		as = b8
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP + 1
	as = b8
aH:
	o4 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[10])))
	o5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hT == 0 {
		goto c5
	}
	o6 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, as, hS)
	a = m.M
	at = o6
c6:
	o8 = m.G5
	if at != 0 {
		goto c7
	}
	hU = 0
	K = o8
	L = 435
	N = t
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = as
	U = hU
	V = hU
	goto b
c1:
	*(*int32)(unsafe.Add(a, uint32(aL))) = hL + 1
	aV = aL
	aW = hK
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = aL
	goto f
c2:
	hM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	oV = m.G5
	if 0 <= hM {
		hN = hM
		goto c3
	}
	i = oV
	j = 0
	k = 433
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
g:
	eQ = 0
	if bc == eQ {
		i = ba
		j = eQ
		k = bI
		l = bb
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	aV = ba
	aW = eQ
	aX = bb
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = bc
	goto f
aI:
	if iE == 0 {
		eO = t
		eP = Z
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = iF + 1
c8:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	if c3 == 0 {
		goto c9
	}
	pv = m.G18
	iK = base.B2i32(c == pv)
da:
	if iK == 0 {
		h = b
		goto q
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[2])))
	bC = m.Env.PyNumber_Add(m, px, c)
	a = m.M
	if bC != 0 {
		goto db
	}
	iL = 0
	iM = 448
dc:
	i = Z
	j = iL
	k = iM
	l = b
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dd:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if iC <= iD {
		iE = iD
		goto aI
	}
	i = Z
	j = iC
	k = 444
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
de:
	iA = 0
	iB = *(*int32)(unsafe.Add(a, uint32(u)))
	if iB <= 1073741823 {
		goto df
	}
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
J:
	if gK == 0 {
		goto dd
	}
	pu = m.G18
	iE = base.B2i32(d == pu)
	goto aI
c4:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto aK
	}
	oZ = m.G22
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.G5
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hQ, o0)
	a = m.M
	if o2 != 0 {
		goto dg
	}
	i = o1
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
aK:
	o3 = m.G5
	hR = Fn268(m, d4)
	a = m.M
	if hR != 0 {
		as = hR
		goto aH
	}
	i = o3
	j = d3
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
c5:
	o7 = m.Env.PyObject_GetAttr(m, as, hS)
	a = m.M
	at = o7
	goto c6
c7:
	hV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hV {
		goto aL
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hW
	if hW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	o9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pa = m.G12
	if o9 == pa {
		goto dh
	}
	h1 = e + 200
	bz = 0
	b9 = at
	h2 = -2147483646
di:
	pb = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pb
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = bz
	u = Fn252(m, b9, h1, h2)
	a = m.M
	if bz == 0 {
		goto L
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h3 {
		goto L
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h4
	if h4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h5 {
		goto aM
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h6
	if h6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aM:
	pc = m.G5
	if u != 0 {
		goto dj
	}
	i = pc
	j = 0
	k = 435
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dh:
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < hX {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = hX + 1
dk:
	hY = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hY {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = hY + 1
dl:
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto aN
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	h1 = e + 196
	bz = d6
	b9 = d5
	h2 = 3
	goto di
dj:
	pd = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < h7 {
		goto aO
	}
	pe = m.G5
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = h8
	if h8 != 0 {
		goto aO
	}
	pf = m.G5
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
aO:
	h9 = m.G5
	if u == h9 {
		Z = h9
		goto J
	}
	c5 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[2])))
	ia = m.Env.PySequence_Contains(m, u, ph)
	a = m.M
	if !(c5 <= ia) {
		i = u
		j = c5
		k = 438
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	if ia != 0 {
		goto dm
	}
	c6 = 439
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[15])))
	aM = Fn251(m, pj)
	a = m.M
	if aM == 0 {
		i = u
		j = c5
		k = c6
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	pl = m.G12
	if pk == pl {
		goto dn
	}
	d9 = 0
	ca = aM
	ig = e + 200
	ih = -2147483646
do:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = d9
	ea = Fn252(m, ca, ig, ih)
	a = m.M
	Fn232(m, d9)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ii {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ij
	if ij != 0 {
		ba = u
		bI = c6
		bb = t
		bc = ea
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	ba = u
	bI = c6
	bb = t
	bc = ea
	goto g
dm:
	pm = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[12])))
	pn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if il == 0 {
		goto dp
	}
	po = m.T0[il].(func(*base.Module, int32, int32) int32)(m, u, ik)
	a = m.M
	a6 = po
dq:
	if a6 != 0 {
		goto dr
	}
	i = u
	j = c5
	k = 440
	l = t
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dn:
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ib {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = ib + 1
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ic {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ic + 1
dt:
	id = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < id {
		goto aP
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ie
	if ie != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	d9 = d8
	ca = d7
	ig = e + 196
	ih = 3
	goto do
dp:
	pp = m.Env.PyObject_GetAttr(m, u, ik)
	a = m.M
	a6 = pp
	goto dq
dr:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[13])))
	bA = Fn257(m, a6, pr)
	a = m.M
	if bA == 0 {
		dq = u
		dr = a6
		ds = 440
		dt = t
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	im = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < im {
		goto aQ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = in
	if in != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aQ:
	io = 0
	ap = Fn376(m, bA, 1, io)
	a = m.M
	if ap == 0 {
		K = u
		L = 440
		N = t
		O = g
		P = f
		Q = d
		R = b
		S = c
		T = bA
		U = io
		V = 0
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aR:
	ir = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ir {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ir + 1
du:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = eb
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ap
	bB = m.Env.PyObject_VectorcallMethod(m, pt, e+196, int32(-2147483647), eb)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < is {
		goto M
	}
	ec = is + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		iu = ec
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < it {
		goto M
	}
	iu = it
dv:
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if bB == 0 {
		i = u
		j = eb
		k = 440
		l = t
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	iw = 0
	ix = Fn366(m, bB, c)
	a = m.M
	if !(iw <= ix) {
		ac = u
		ad = iw
		ae = 440
		af = t
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = bB
		goto c
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iy {
		goto aS
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iz
	if iz != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aS:
	if ix != 0 {
		goto de
	}
	Z = u
	goto J
df:
	*(*int32)(unsafe.Add(a, uint32(u))) = iB + 1
	aV = u
	aW = iA
	aX = t
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = u
	goto f
aT:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lM + 1
dw:
	aV = lL
	aW = lJ
	aX = lK
	aY = g
	aZ = f
	a0 = d
	a1 = b
	a2 = c
	a3 = l0
	goto f
K:
	lJ = 0
	lK = eO
	lL = eP
	goto aT
q:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[9])))
	aN = Fn251(m, pz)
	a = m.M
	if aN == 0 {
		goto aU
	}
	pA = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[10])))
	pB = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if iT == 0 {
		goto dx
	}
	pC = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, aN, iS)
	a = m.M
	au = pC
dy:
	if au != 0 {
		goto dz
	}
	aA = Z
	aB = 0
	aC = 449
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = aN
	goto e
db:
	c7 = Fn377(m, b, bC, 1)
	a = m.M
	if c7 != 0 {
		goto dA
	}
	iN = 0
	ac = Z
	ad = iN
	ae = 448
	af = b
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = iN
	am = bC
	goto c
c9:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if iI <= iJ {
		iK = iJ
		goto da
	}
	iL = iI
	iM = 447
	goto dc
dA:
	iO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iO {
		goto aV
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iP
	if iP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aV:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iQ {
		h = c7
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iR
	if iR != 0 {
		h = c7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c7
	goto q
aU:
	i = Z
	j = 0
	k = 449
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dx:
	pD = m.Env.PyObject_GetAttr(m, aN, iS)
	a = m.M
	au = pD
	goto dy
dz:
	iU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iU {
		goto aW
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iV
	if iV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aW:
	pE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pF = m.G12
	if pE == pF {
		goto dB
	}
	i0 = e + 200
	ef = 0
	cb = au
	i1 = -2147483646
dC:
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = pG
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ef
	v = Fn252(m, cb, i0, i1)
	a = m.M
	Fn232(m, ef)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i2 {
		goto aX
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i3
	if i3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aX:
	if v == 0 {
		goto aU
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aY:
	pH = m.G5
	if v == pH {
		goto dD
	}
	c8 = 0
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[2])))
	i6 = m.Env.PySequence_Contains(m, v, pJ)
	a = m.M
	if c8 <= i6 {
		goto dE
	}
	i = v
	j = c8
	k = 452
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dB:
	ed = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iW {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iW + 1
dF:
	iX = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iX {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iX + 1
dG:
	iY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iY {
		goto aZ
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iZ
	if iZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aZ:
	i0 = e + 196
	ef = ee
	cb = ed
	i1 = 3
	goto dC
a0:
	lG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lG {
		goto a1
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lH
	if lH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	lI = 454
	ra = Fn255(m)
	a = m.M
	if ra == 0 {
		goto dH
	}
	di = v
	dj = aP
	dk = lI
	dl = h
	dm = g
	dn = f
	do = d
	dp = b
	goto F
a2:
	i = ab
	j = 0
	k = 455
	l = h
	n = g
	o = f
	p = d
	q = b
	r = aa
	goto a
N:
	bf = eN
	bg = eL
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = eK
	bn = eM
	goto m
a3:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	eK = lA
	eL = lB
	eM = lD
	eN = lE
	goto N
dD:
	if c3 == 0 {
		goto dI
	}
	qd = m.G18
	j2 = base.B2i32(c == qd)
dJ:
	qf = m.G5
	if j2 == 0 {
		eO = h
		eP = qf
		goto K
	}
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[9])))
	qi = m.G5
	aR = Fn251(m, qh)
	a = m.M
	if aR == 0 {
		lz = qi
		goto a4
	}
	qj = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[10])))
	qk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if j4 == 0 {
		goto dK
	}
	ql = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, aR, j3)
	a = m.M
	av = ql
dL:
	qn = m.G5
	if av != 0 {
		goto dM
	}
	j5 = 0
	K = qn
	L = 459
	N = h
	O = g
	P = f
	Q = d
	R = b
	S = c
	T = aR
	U = j5
	V = j5
	goto b
dE:
	if i6 != 0 {
		goto dN
	}
	c9 = 453
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[16])))
	aO = Fn251(m, pL)
	a = m.M
	if aO == 0 {
		i = v
		j = c8
		k = c9
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pN = m.G12
	if pM == pN {
		goto dO
	}
	ei = 0
	cc = aO
	jb = e + 200
	jc = -2147483646
dP:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ei
	ej = Fn252(m, cc, jb, jc)
	a = m.M
	Fn232(m, ei)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jd {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = je
	if je != 0 {
		ba = v
		bI = c9
		bb = h
		bc = ej
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	ba = v
	bI = c9
	bb = h
	bc = ej
	goto g
dN:
	pO = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[12])))
	pP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if jg == 0 {
		goto dQ
	}
	pQ = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, v, jf)
	a = m.M
	a7 = pQ
dR:
	if a7 != 0 {
		goto dS
	}
	i = v
	j = c8
	k = 454
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dO:
	eg = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < i7 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = i7 + 1
dT:
	i8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i8 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i8 + 1
dU:
	i9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i9 {
		goto a5
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ja
	if ja != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	ei = eh
	cc = eg
	jb = e + 196
	jc = 3
	goto dP
dQ:
	pR = m.Env.PyObject_GetAttr(m, v, jf)
	a = m.M
	a7 = pR
	goto dR
dS:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[13])))
	y = Fn257(m, a7, pT)
	a = m.M
	if y == 0 {
		dq = v
		dr = a7
		ds = 454
		dt = h
		du = g
		dv = f
		dw = d
		dx = b
		dy = c
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jh {
		goto a6
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ji
	if ji != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a6:
	jj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pU = m.G13
	if jj == pU {
		goto dV
	}
	pV = m.G14
	if jj != pV {
		goto dW
	}
	jk = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jk != 2 {
		cd = jk
		goto a7
	}
	jl = *(*int32)(unsafe.Add(a, uint32(y)+12))
	da = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jm {
		jn = jl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = jm + 1
	pW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jn = pW
dX:
	ek = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(ek)))
	if jo <= 1073741823 {
		en = ek
		jv = jo
		jw = da
		goto a8
	}
	ce = ek
	cf = da
a9:
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jx {
		aa = ce
		ab = cf
		goto r
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jy
	if jy == 0 {
		jE = ce
		jF = y
		jG = cf
		goto ba
	}
	aa = ce
	ab = cf
r:
	jH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jH {
		goto bb
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jI
	if jI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto bc
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jK
	if jK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[16])))
	aQ = Fn251(m, p8)
	a = m.M
	if aQ == 0 {
		goto a2
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	qa = m.G12
	if p9 == qa {
		goto dY
	}
	ch = aQ
	jP = e + 200
	er = 0
	jQ = -2147483646
dZ:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = er
	bD = Fn252(m, ch, jP, jQ)
	a = m.M
	Fn232(m, er)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		goto bd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jS
	if jS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bd:
	if bD == 0 {
		goto a2
	}
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[2])))
	bE = m.Env.PyNumber_Add(m, bD, qc)
	a = m.M
	if bE != 0 {
		goto d0
	}
	jT = 0
	ac = ab
	ad = jT
	ae = 455
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = aa
	al = jT
	am = bD
	goto c
ba:
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
	aa = jE
	ab = jG
	goto r
dW:
	I = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if I != 0 {
		goto d1
	}
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
a8:
	*(*int32)(unsafe.Add(a, uint32(en))) = jv + 1
	ce = en
	cf = jw
	goto a9
d2:
	db = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jt {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = jt + 1
d3:
	em = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= ju {
		ce = em
		cf = db
		goto a9
	}
	en = em
	jv = ju
	jw = db
	goto a8
a7:
	if cd < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 2
	pX = m.G1
	pY = m.G9
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.Env.PyErr_Format(m, pZ, pX+124482, e+64)
	a = m.M
	ct = v
	cu = 454
	cv = h
	cw = g
	cx = f
	cy = d
	cz = b
	cA = y
	goto k
dV:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jp == 2 {
		goto d2
	}
	cd = jp
	goto a7
d4:
	el = 0
	jq = 454
	if !(el <= cd) {
		ac = v
		ad = el
		ae = jq
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = 0
		am = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = cd
	jr = m.G1
	if cd == 1 {
		goto d5
	}
	js = 27538
d6:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = jr + js
	p1 = m.G9
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_Format(m, p2, jr+52812, e+80)
	a = m.M
	ac = v
	ad = el
	ae = jq
	af = h
	ag = g
	ah = f
	ai = d
	aj = b
	ak = c
	al = 0
	am = y
	goto c
d5:
	js = 124857
	goto d6
d1:
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto be
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
be:
	p4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(p4)+112))
	aP = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aP == 0 {
		lF = 0
		goto a0
	}
	cg = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cg == 0 {
		lF = 1
		goto a0
	}
	jB = 0
	p5 = m.T0[eo].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	p6 = Fn256(m, p5, 2)
	a = m.M
	if !(jB <= p6) {
		cD = v
		cE = cg
		be = aP
		cF = 454
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = I
		cN = jB
		goto i
	}
	jC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jC {
		aa = cg
		ab = aP
		goto r
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jD
	if jD != 0 {
		aa = cg
		ab = aP
		goto r
	}
	jE = cg
	jF = I
	jG = aP
	goto ba
dY:
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jL {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jL + 1
d7:
	jM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jM {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jM + 1
d8:
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bf
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bf:
	ch = ep
	jP = e + 196
	er = eq
	jQ = 3
	goto dZ
d0:
	jU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jU {
		goto bg
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jV
	if jV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bg:
	jW = 0
	dc = Fn377(m, bE, aa, jW)
	a = m.M
	if dc == 0 {
		mr = ab
		ms = jW
		mt = bE
		mu = 455
		mv = h
		mw = g
		mx = f
		my = d
		mz = b
		mA = aa
		goto S
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jX {
		eK = aa
		eL = 0
		eM = dc
		eN = ab
		goto N
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jY
	jZ = 0
	if jY != 0 {
		eK = aa
		eL = jZ
		eM = dc
		eN = ab
		goto N
	}
	lA = aa
	lB = jZ
	lC = bE
	lD = dc
	lE = ab
	goto a3
dI:
	j0 = 0
	j1 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	qe = m.G5
	if j0 <= j1 {
		j2 = j1
		goto dJ
	}
	i = qe
	j = j0
	k = 457
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
a4:
	i = lz
	j = 0
	k = 459
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
dK:
	qm = m.Env.PyObject_GetAttr(m, aR, j3)
	a = m.M
	av = qm
	goto dL
dM:
	j6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j6 {
		goto bh
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j7
	if j7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bh:
	qo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	qp = m.G12
	if qo == qp {
		goto d9
	}
	eu = 0
	kc = e + 200
	ci = av
	kd = -2147483646
ea:
	qq = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = qq
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eu
	w = Fn252(m, ci, kc, kd)
	a = m.M
	Fn232(m, eu)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ke {
		goto bi
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kf
	if kf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bi:
	qr = m.G5
	if w == 0 {
		lz = qr
		goto a4
	}
	qs = m.G5
	kg = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < kg {
		goto bj
	}
	qt = m.G5
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = kh
	if kh != 0 {
		goto bj
	}
	qu = m.G5
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
bj:
	ki = m.G5
	if w == ki {
		eO = h
		eP = ki
		goto K
	}
	dd = 0
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[2])))
	kj = m.Env.PySequence_Contains(m, w, qw)
	a = m.M
	if dd <= kj {
		goto eb
	}
	i = w
	j = dd
	k = 462
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
d9:
	es = *(*int32)(unsafe.Add(a, uint32(av)+8))
	et = *(*int32)(unsafe.Add(a, uint32(av)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j8 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = j8 + 1
ec:
	j9 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < j9 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = j9 + 1
ed:
	ka = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ka {
		goto bk
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kb
	if kb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bk:
	eu = et
	kc = e + 196
	ci = es
	kd = 3
	goto ea
eb:
	if kj != 0 {
		goto ee
	}
	kk = 463
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[16])))
	aS = Fn251(m, qy)
	a = m.M
	if aS != 0 {
		goto ef
	}
	i = w
	j = dd
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ee:
	qF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[12])))
	qG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if kH == 0 {
		goto eg
	}
	qH = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, w, kG)
	a = m.M
	a8 = qH
eh:
	if a8 != 0 {
		goto ei
	}
	i = w
	j = dd
	k = 465
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ef:
	qz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	qA = m.G12
	if qz == qA {
		goto ej
	}
	kp = e + 200
	ex = 0
	cj = aS
	kq = -2147483646
ek:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ex
	ck = Fn252(m, cj, kp, kq)
	a = m.M
	Fn232(m, ex)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kr {
		goto bl
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ks
	if ks != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bl:
	kt = 0
	if ck != 0 {
		goto el
	}
	i = w
	j = kt
	k = kk
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
ej:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kl {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kl + 1
em:
	km = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < km {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = km + 1
en:
	kn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kn {
		goto bm
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ko
	if ko != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	kp = e + 196
	ex = ew
	cj = ev
	kq = 3
	goto ek
el:
	ku = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ku {
		goto bn
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kv
	if kv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bn:
	kw = 464
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[15])))
	aT = Fn251(m, qC)
	a = m.M
	if aT == 0 {
		i = ck
		j = kt
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qE = m.G12
	if qD == qE {
		goto eo
	}
	eA = 0
	cl = aT
	kB = e + 200
	kC = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ck
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eA
	kD = Fn252(m, cl, kB, kC)
	a = m.M
	Fn232(m, eA)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kE {
		goto bo
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kF
	if kF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bo:
	eB = 0
	if kD == eB {
		i = ck
		j = eB
		k = kw
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	bf = ck
	bg = eB
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = kD
	goto m
eo:
	ey = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kx {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kx + 1
eq:
	ky = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ky {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ky + 1
er:
	kz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kz {
		goto bp
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kA
	if kA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bp:
	eA = ez
	cl = ey
	kB = e + 196
	kC = 3
	goto ep
eg:
	qI = m.Env.PyObject_GetAttr(m, w, kG)
	a = m.M
	a8 = qI
	goto eh
ei:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[13])))
	B = Fn257(m, a8, qK)
	a = m.M
	if B == 0 {
		kI = 0
		ac = w
		ad = kI
		ae = 465
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = kI
		am = a8
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto bq
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	kL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qL = m.G13
	if kL == qL {
		goto es
	}
	qM = m.G14
	if kL != qM {
		goto et
	}
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kM != 2 {
		cm = kM
		goto br
	}
	kN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	de = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kO {
		kP = kN
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = kO + 1
	qN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kP = qN
eu:
	eC = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if kQ <= 1073741823 {
		kX = kQ
		eF = eC
		kY = de
		goto bs
	}
	cn = eC
	co = de
bt:
	kZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kZ {
		z = cn
		E = co
		goto s
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k0
	if k0 == 0 {
		k6 = cn
		k7 = B
		k8 = co
		goto bu
	}
	z = cn
	E = co
s:
	k9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k9 {
		goto bv
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = la
	if la != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bv:
	lb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = lb + 1
ev:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = lc
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = z
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[0])))
	bF = m.Env.PyObject_VectorcallMethod(m, qZ, e+196, int32(-2147483647), lc)
	a = m.M
	Fn232(m, z)
	a = m.M
	if bF != 0 {
		goto ew
	}
	i = E
	j = z
	k = 466
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
bw:
	lv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lv {
		goto bx
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lw
	if lw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bx:
	q6 = Fn255(m)
	a = m.M
	if q6 != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lu
	lx = m.G1
	if a9 != 0 {
		goto ey
	}
	ly = 27538
ez:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lx + ly
	q7 = m.G9
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_Format(m, q8, lx+52812, e+48)
	a = m.M
ex:
	bJ = w
	bK = 465
	bL = h
	bM = g
	bN = f
	bO = d
	bP = b
	bQ = c
	bR = 0
	bS = a9
	goto h
bu:
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
	z = k6
	E = k8
	goto s
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k1 {
		goto by
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k2
	if k2 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	qV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	a9 = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a9 != 0 {
		goto eB
	}
	lu = 0
	goto bw
bz:
	aA = w
	aB = 0
	aC = 465
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
et:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J != 0 {
		goto eA
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eF))) = kX + 1
	cn = eF
	co = kY
	goto bt
eC:
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	kV = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kV + 1
eD:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+20))
	kW = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741824 <= kW {
		cn = eE
		co = df
		goto bt
	}
	kX = kW
	eF = eE
	kY = df
	goto bs
br:
	if cm < 3 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	qO = m.G1
	qP = m.G9
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_Format(m, qQ, qO+124482, e+16)
	a = m.M
	goto bz
es:
	kR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if kR == 2 {
		goto eC
	}
	cm = kR
	goto br
eE:
	eD = 0
	kS = 465
	if !(eD <= cm) {
		aA = w
		aB = eD
		aC = kS
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cm
	kT = m.G1
	if cm == 1 {
		goto eF
	}
	kU = 27538
eG:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = kT + kU
	qS = m.G9
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, kT+52812, e+32)
	a = m.M
	aA = w
	aB = eD
	aC = kS
	aD = h
	aE = g
	aF = f
	aG = d
	aH = b
	aI = c
	aJ = B
	goto e
eF:
	kU = 124857
	goto eG
eB:
	cp = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cp == 0 {
		lu = 1
		goto bw
	}
	k3 = 0
	qW = m.T0[eG].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	qX = Fn256(m, qW, 2)
	a = m.M
	if !(k3 <= qX) {
		cD = w
		cE = J
		be = cp
		cF = 465
		cG = h
		cH = g
		cI = f
		cJ = d
		cK = b
		cL = c
		cM = k3
		cN = a9
		goto i
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < k4 {
		z = cp
		E = a9
		goto s
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k5
	if k5 != 0 {
		z = cp
		E = a9
		goto s
	}
	k6 = cp
	k7 = J
	k8 = a9
	goto bu
ew:
	ld = Fn366(m, bF, c)
	a = m.M
	if !(0 <= ld) {
		aA = E
		aB = z
		aC = 466
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bF
		goto e
	}
	le = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < le {
		goto bA
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lf
	if lf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bA:
	if ld == 0 {
		lJ = z
		lK = h
		lL = E
		goto aT
	}
	lg = 467
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[16])))
	aU = Fn251(m, q1)
	a = m.M
	if aU == 0 {
		i = E
		j = z
		k = lg
		l = h
		n = g
		o = f
		p = d
		q = b
		r = c
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	q3 = m.G12
	if q2 == q3 {
		goto eH
	}
	cq = aU
	eJ = 0
	ll = e + 200
	lm = -2147483646
eI:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = eJ
	bG = Fn252(m, cq, ll, lm)
	a = m.M
	Fn232(m, eJ)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ln {
		goto bB
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lo
	if lo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bB:
	if bG != 0 {
		goto eJ
	}
	i = E
	j = z
	k = lg
	l = h
	n = g
	o = f
	p = d
	q = b
	r = c
	goto a
eH:
	eH = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < lh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = lh + 1
eK:
	li = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < li {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = li + 1
eL:
	lj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lj {
		goto bC
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lk
	if lk != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bC:
	cq = eH
	eJ = eI
	ll = e + 196
	lm = 3
	goto eI
eJ:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[2])))
	bH = m.Env.PyNumber_Add(m, bG, q5)
	a = m.M
	if bH == 0 {
		aA = E
		aB = z
		aC = 467
		aD = h
		aE = g
		aF = f
		aG = d
		aH = b
		aI = c
		aJ = bG
		goto e
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lp {
		goto bD
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lq
	if lq != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bD:
	lr = 0
	dg = Fn377(m, bH, z, lr)
	a = m.M
	if dg == 0 {
		ac = E
		ad = z
		ae = 467
		af = h
		ag = g
		ah = f
		ai = d
		aj = b
		ak = c
		al = lr
		am = bH
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(ls <= 1073741823) {
		bf = E
		bg = z
		bh = h
		bi = g
		bj = f
		bk = d
		bl = b
		bm = c
		bn = dg
		goto m
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lt
	if lt == 0 {
		lA = c
		lB = z
		lC = bH
		lD = dg
		lE = E
		goto a3
	}
	bf = E
	bg = z
	bh = h
	bi = g
	bj = f
	bk = d
	bl = b
	bm = c
	bn = dg
	goto m
ey:
	ly = 124857
	goto ez
dH:
	lU = v
	lV = base.B2i32(aP == 0)
	lW = aP
	lX = lI
	lY = h
	lZ = g
	l1 = f
	l2 = d
	l3 = b
	l4 = lF
	goto aj
cg:
	cr = 0
	lU = s
	lV = base.B2i32(bv == cr)
	lW = bv
	lX = lT
	lY = eT
	lZ = cr
	l1 = cr
	l2 = cr
	l3 = cr
	l4 = lQ
	goto aj
ce:
	l6 = 27538
	goto cf
bS:
	mk = 124857
	goto bT
}
func Fn470(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, jv, b, dG, cu, cv, dH, cw, dI, cx, dJ, jw, jx, dK, jy, dL int32
	var jz, dM, bt, jA, cy, jB, bu, dN, cz, cA, dO, cB, dP, jC, dQ, jD int32
	var dR, aR, jE, dS, dT, jF, jG, jH, S, x, c, y, jI, dU, jJ, dV int32
	var jK, jL, H, dW, dX, dY, jM, jN, aS, dZ, cC, d0, d1, d2, L, d3 int32
	var d4, jO, jP, jQ, jR, d5, d6, d7, d8, jS, jT, d9, aw, ea, eb, ec int32
	var ed, jU, jV, ee, aT, ef, eg, ax, eh, ei, ej, ek, el, em, en, bv int32
	var k, jW, eo, jX, ep, jY, jZ, z, eq, cD, j0, j1, aU, j2, j3, ay int32
	var er, es, et, eu, ev, ew, cE, j4, bw, bx, aV, j5, j6, aW, ex, ey int32
	var ez, eA, j7, j8, aX, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, j9 int32
	var N, eL, eM, ka, cF, kb, aY, eN, eO, kc, kd, ke, eP, kf, cG, kg int32
	var ai, kh, ki, kj, eQ, eR, kk, d, eS, eT, eU, eV, kl, cH, km, aZ int32
	var eW, eX, eY, kn, ko, kp, kq, kr, cI, ks, a0, cJ, eZ, e0, kt, ku int32
	var cK, cL, e1, e2, cM, cN, e3, e4, by, bz, a1, bA, e5, e6, e7, e8 int32
	var e9, fa, kv, fb, fc, g, kw, kx, cO, fd, ky, l, kz, fe, kA, ff int32
	var kB, kC, I, kD, fg, kE, kF, A, fh, cP, fi, fj, fk, bB, kG, fl int32
	var fm, fn, kH, fo, kI, kJ, az, aA, fp, fq, cQ, cR, fr, fs, aj, a2 int32
	var bC, bD, bE, ft, fu, fv, kK, fw, fx, fy, fz, fA, kL, kM, aB, kN int32
	var bF, kO, kP, kQ, ae, fB, fC, fD, fE, kR, kS, aC, kT, fF, kU, kV int32
	var fG, f, fH, fI, fJ, fK, kW, ak, fL, fM, kX, kY, kZ, a3, fN, fO int32
	var fP, k0, k1, aD, a4, fQ, fR, cS, cT, fS, fT, al, bG, a5, bH, bI int32
	var fU, fV, fW, k2, fX, k3, fY, k4, k5, k6, fZ, f0, k7, k8, f1, bJ int32
	var f2, f3, k9, f4, f5, f6, f7, f8, la, lb, lc, f9, aE, ld, le, h int32
	var ga, gb, gc, gd, ge, lf, lg, aF, lh, gf, gg, cU, gh, li, gi, lj int32
	var gj, lk, ll, am, lm, gk, ln, lo, a6, a7, gl, gm, cV, cW, gn, gp int32
	var an, bK, a8, bL, cX, gq, gr, gs, gt, gu, lp, gv, gw, lq, lr, ls int32
	var aG, lt, gx, lu, lv, lw, e, gy, gz, gA, gB, gC, lx, ly, lz, a9 int32
	var gD, gE, gF, lA, lB, cY, cZ, gG, gH, c0, c1, gI, gJ, bM, bN, c2 int32
	var gK, bO, bP, gL, gM, lC, gN, lD, gO, lE, bQ, lF, lG, gP, lH, T int32
	var lI, lJ, lK, aH, c3, B, gQ, gR, gS, c4, lL, gT, gU, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, bR, lX, lY, c5, bS, gV, O, gW int32
	var lZ, l4, l5, gX, aI, gY, gZ, g0, ao, l6, l7, l8, bT, bU, g1, g2 int32
	var g3, g4, ba, c6, g5, g6, bb, g7, g8, g9, ha, c7, l9, aJ, hb, ma int32
	var hc, mb, mc, C, D, v, E, bV, hd, he, md, bc, bd, be, bW, u int32
	var bX, bY, me, mf, hf, mg, mh, hg, bZ, hh, hi, mi, hj, hk, hl, hm int32
	var hn, b0, mj, mk, b1, ml, mm, af, ap, mn, mo, ag, mp, mq, c8, c9 int32
	var ho, hp, hq, hr, hs, bf, da, ht, F, hu, hv, db, dc, mr, hw, hx int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, b2, mD, b3, dd, hy int32
	var ah, hz, mE, mF, aK, hA, hB, mG, mH, mI, mJ, aL, aM, hC, hD, de int32
	var df, hE, hF, aq, b4, bg, b5, bh, hG, hH, hI, hJ, dg, bi, hK, hL int32
	var hM, hN, b6, hO, dh, mK, mL, U, di, mM, mN, b7, dj, hP, hQ, hR int32
	var hS, bj, hT, dk, hU, mO, mP, bk, hV, hW, dl, bl, hX, hY, hZ, h0 int32
	var h1, mQ, h2, mR, h3, mS, mT, P, bm, mU, mV, h4, dm, h5, b8, dn int32
	var mW, mX, mY, bn, h6, h7, do, h8, h9, dp, ia, ib, ic, id, b9, mZ int32
	var m0, m1, ie, ig, ih, J, K, V, W, Q, m2, bo, m3, m4, m5, m6 int32
	var m7, ii, w, ca, cb, m8, m9, aN, ij, G, ik, il, dq, na, im, in int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, cc, nm, cd, dr, io int32
	var R, ip, nn, no, np, iq, bp, ir, is, nq, nr, ce, it, iu, iv, iw int32
	var ix, iy, ns, nt, nu, cf, iz, iA, iB, iC, iD, iE, ds, dt, du, dv int32
	var cg, aO, iF, iG, nv, nw, nx, ny, nz, nA, aP, iH, nB, nC, nD, nE int32
	var bq, iI, iJ, iK, ar, as, at, au, dw, dx, dy, dz, ch, dA, iL, iM int32
	var iN, iO, dB, iP, iQ, iR, ci, iS, dC, iT, br, dD, aQ, dE, dF, av int32
	var i, n, o, p, q, j, r, s, t, cj, iU, iV, ck, iW, iX, cl int32
	var iY, iZ, i0, i1, i2, i3, i4, X, Y, Z, aa, ab, ac, ad, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, cm, jh, ji, cn, jj, jk int32
	var co, jl, jm, jn, cp, nF, nG, nH, cq, jo, jp, cr, jq, jr, cs, js int32
	var jt, ju, bs int32
	var nI, nJ int64
	_, _, _ = jE, jH, nH
	ct = 0
	jv = m.G0
	b = jv - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	dG = m.G1
	nI = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nJ
	if l3 == ct {
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu < 0 {
		goto l
	}
	if cu == 0 {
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
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 58235
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 27538
	jE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bw
	}
	dS = aR + 6718
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	if l2 < 2 {
		goto by
	}
	dT = 3
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aR+124398, b)
	a = m.M
i:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cr == 0 {
		goto m
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jq {
		goto m
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jr
	if jr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
m:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cs == 0 {
		goto n
	}
	js = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < js {
		goto n
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jt
	if jt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
n:
	ju = m.G1
	Fn4106(m, ju+58219, 562, ju+3479)
	a = m.M
	bs = 0
j:
	m.G0 = b + 160
	return bs
l:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cq == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 58235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp + 27538
	nF = m.G15
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, cp+124398, b+32)
	a = m.M
	goto l
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	jI = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[19])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if dV == y {
		goto bA
	}
	jK = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	H = jK
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	dW = 563
	if H != 0 {
		goto bC
	}
	dE = 0
	dF = dW
V:
	av = 0
	i = dE
	n = av
	o = av
	p = av
	q = dF
	j = av
	r = av
	s = av
	t = av
a:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cj == 0 {
		goto o
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iU {
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iV
	if iV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
o:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iW {
		goto p
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iX
	if iX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
p:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cl == 0 {
		goto q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iY {
		goto q
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iZ
	if iZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i0 {
		goto r
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i1
	if i1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i2 {
		goto s
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i3
	if i3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	i4 = m.G1
	Fn4106(m, i4+58219, q, i4+3479)
	a = m.M
	X = 0
	Y = n
	Z = o
	aa = p
	ab = r
	ac = s
	ad = t
g:
	if aa == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jb {
		goto w
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jc
	if jc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jd {
		goto x
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = je
	if je != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ab == 0 {
		goto y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jf {
		goto y
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jg
	if jg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cm == 0 {
		goto z
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		goto z
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ji
	if ji != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cn == 0 {
		goto A
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jj {
		goto A
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jk
	if jk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
A:
	co = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if co == 0 {
		bs = X
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jl {
		bs = X
		goto j
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jm
	if jm != 0 {
		bs = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bs = X
	goto j
Q:
	switch l2 + -2 {
	case 0:
		cz = ct
		goto W
	case 1:
		goto bD
	default:
		goto bv
	}
R:
	jw = m.G1
	jx = Fn4198(m, l3, l1+l2<<2, b+64, b+88, l2, cu, jw+58235)
	a = m.M
	if jx < 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dK != 0 {
		bt = dK
		goto bE
	}
	jy = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < dL {
		goto bF
	}
	jz = m.G18
	*(*int32)(unsafe.Add(a, uint32(jz))) = dL + 1
bF:
	dM = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	bt = dM
bE:
	if 1 < uint32(l2) {
		S = bt
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if jA == 0 {
		jn = l2
		goto U
	}
	cy = l2 + 1
	if cy == 2 {
		S = bt
		goto f
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b+88+cy<<2)))
	if jB == 0 {
		jn = cy
		goto U
	}
	S = bt
	goto f
S:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	goto R
T:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dI {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dI + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	goto S
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto T
W:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dO {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dO + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dP + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cz != 0 {
		S = cz
		goto f
	}
	jC = m.G18
	dQ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dQ {
		goto bL
	}
	jD = m.G18
	*(*int32)(unsafe.Add(a, uint32(jD))) = dQ + 1
bL:
	dR = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dR
	S = dR
	goto f
bD:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dN + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	cz = bu
	goto W
bw:
	dS = aR + 7192
	goto bx
by:
	dT = 2
	goto bz
bA:
	jL = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	H = jL
	goto bB
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dX + 1
bN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	aS = m.Env.PyObject_VectorcallMethod(m, jN, b+64, int32(-2147483647), dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if dZ < 1073741824 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	if aS == L {
		i = L
		n = L
		o = L
		p = L
		q = dW
		j = L
		r = L
		s = L
		t = L
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d3 {
		goto X
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d4
	if d4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jO = m.G18
	if S == jO {
		goto Y
	}
	jP = m.G17
	if S == jP {
		goto Y
	}
	jQ = m.G5
	if S != jQ {
		goto bP
	}
Y:
	jR = m.G18
	d7 = base.B2i32(S == jR)
bQ:
	if d7 != 0 {
		goto bR
	}
	k = 0
bS:
	jW = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[21])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ep == 0 {
		goto bT
	}
	jY = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, c, eo)
	a = m.M
	z = jY
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	if z != 0 {
		goto bV
	}
	dD = 0
Z:
	aQ = 0
	i = dD
	n = aQ
	o = aQ
	p = k
	q = 573
	j = aQ
	r = aQ
	s = aQ
	t = aQ
	goto a
bO:
	cC = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d1 = cC
bX:
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto B
bW:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0
	goto bX
bP:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto bQ
	}
	dE = d5
	dF = 566
	goto V
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d9 = 0
	aw = m.Env.PyObject_VectorcallMethod(m, jT, b+64, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aa
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if aw == 0 {
		dE = d9
		dF = 567
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ec = m.G5
	if aw == ec {
		k = ec
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ee = 0
	aT = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483646), ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if aT == 0 {
		ax = 0
		i = ee
		n = ax
		o = ax
		p = aw
		q = 569
		j = ax
		r = ax
		s = ax
		t = ax
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto ac
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	ek = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < el {
		en = ek
		goto b0
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = el + 1
	en = em
b0:
	bv = 0
	X = en
	Y = bv
	Z = bv
	aa = aw
	ab = ej
	ac = bv
	ad = bv
	goto g
bT:
	jZ = m.Env.PyObject_GetAttr(m, c, eo)
	a = m.M
	z = jZ
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eq {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eq + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[24])))
	aU = Fn4115(m, j1, b+68, -2147483647)
	a = m.M
	if aU == cD {
		dD = cD
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, j3, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto ae
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	if ay == cE {
		dD = cE
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	j4 = m.G5
	if ay == j4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
ag:
	bx = 0
	aV = Fn4116(m, ay, bx, bx)
	a = m.M
	if aV == bx {
		iT = bx
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, j6, b+64, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto ai
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ez {
		goto aj
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA
	if eA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	if aW == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aX = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		goto al
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eD {
		goto am
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eE
	if eE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	if aX == 0 {
		goto ak
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eF {
		goto an
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eG
	if eG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eH
	eI = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < eJ {
		iS = eI
		goto b4
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = eJ + 1
	iS = eK
b4:
	dC = 0
	X = iS
	Y = ay
	Z = dC
	aa = k
	ab = eH
	ac = dC
	ad = dC
	goto g
ah:
	br = 0
	i = iT
	n = ay
	o = br
	p = k
	q = 575
	j = br
	r = br
	s = br
	t = br
	goto a
ak:
	iT = 0
	goto ah
b2:
	j9 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[27])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eL + 1
b5:
	eM = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[28])))
	cF = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[29])))
	kb = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cF, kb)
	a = m.M
	if aY == 0 {
		goto b6
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aY
	ai = aY
b8:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[30])))
	kj = m.Env.PyObject_GetOptionalAttr(m, c, ki, b+64)
	a = m.M
	if kj != 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ + 1
ca:
	d = ai
cb:
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eU
	eV = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[28])))
	cH = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[29])))
	km = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cH, km)
	a = m.M
	if aZ == eU {
		goto cc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eW < 1073741824 {
		goto cd
	}
	if d != aZ {
		goto C
	}
	g = N
D:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[27])))
	if g == kx {
		goto ce
	}
	bW = d
	u = g
	bX = 0
	bY = 0
ap:
	me = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+87)))
	if mf&16 == 0 {
		goto cf
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hg = 0
	bZ = m.Env.PyObject_VectorcallMethod(m, mh, b+64, int32(-2147483645), hg)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aq
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mi = m.G5
	if bZ != 0 {
		goto ch
	}
	iI = hg
	iJ = mi
	iK = 616
ci:
	i = iI
	n = iJ
	o = u
	p = k
	q = iK
	j = 0
	r = bX
	s = bY
	t = bW
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if bw == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 2
	goto ag
ar:
	ci = 0
	i = iQ
	n = iR
	o = N
	p = k
	q = 579
	j = ci
	r = ci
	s = ci
	t = ci
	goto a
as:
	iQ = 0
	iR = iP
	goto ar
b6:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto at
	}
	kc = m.G22
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, eO, kd)
	a = m.M
	if ke != 0 {
		goto cj
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	kf = m.G5
	iQ = eP
	iR = kf
	goto ar
at:
	cG = Fn4119(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	kg = m.G5
	if cG == 0 {
		iP = kg
		goto as
	}
	ai = cG
	goto b8
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b9:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kk = m.G5
	if eR == 0 {
		iP = kk
		goto as
	}
	d = eR
	goto cb
au:
	dB = 0
	i = iM
	n = iN
	o = N
	p = k
	q = iO
	j = dB
	r = dB
	s = dB
	t = d
	goto a
av:
	iM = 0
	iN = iL
	iO = 580
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e0 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ku = m.G12
	if kt == ku {
		goto cl
	}
	by = b + 68
	bz = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e5 = Fn4115(m, bA, by, bz)
	a = m.M
	if a1 == 0 {
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto F
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
F:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e9 {
		goto aw
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fa
	if fa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	kv = m.G5
	if e5 != 0 {
		goto cm
	}
	iM = e8
	iN = kv
	iO = 581
	goto au
ax:
	if 1073741823 < cJ {
		goto ay
	}
	eZ = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eZ
	if eZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	if d != a0 {
		goto C
	}
	g = N
	goto D
cc:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cn
	}
	kn = m.G22
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.G5
	kq = m.Env.PyErr_GivenExceptionMatches(m, eY, ko)
	a = m.M
	if kq == 0 {
		iL = kp
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	kr = m.G5
	cI = Fn4119(m, cH)
	a = m.M
	if cI == 0 {
		iL = kr
		goto av
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cI
	cJ = ks
	goto ax
cd:
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eX
	a0 = aZ
	cJ = eX
	goto ax
ay:
	if d == a0 {
		g = N
		goto D
	}
	goto C
cl:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < e1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = e1 + 1
co:
	e2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e2 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = e2 + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = 2
	cN = b + 64
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		by = cN
		bz = cM
		goto E
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		by = cN
		bz = cM
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	by = cN
	bz = cM
	goto E
cm:
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fb {
		goto az
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fc
	if fc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	g = e5
	goto D
aA:
	X = dA
	Y = dA
	Z = g
	aa = k
	ab = A
	ac = l
	ad = d
	goto g
G:
	i = dw
	n = ch
	o = g
	p = k
	q = dy
	j = dz
	r = ch
	s = l
	t = dx
	goto a
e:
	dw = ar
	dx = as
	dy = at
	dz = 0
	ch = au
	goto G
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fd {
		l = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fd + 1
	ky = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = ky
cq:
	kz = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[32])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if ff == 0 {
		goto cr
	}
	kB = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	I = kB
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	kD = m.G5
	if I != 0 {
		goto ct
	}
	fl = 0
	fm = kD
cu:
	fn = 0
	i = fl
	n = fm
	o = g
	p = k
	q = 586
	j = fn
	r = fn
	s = l
	t = d
	goto a
cr:
	kC = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	I = kC
	goto cs
cv:
	kH = m.G5
	if A == kH {
		goto cw
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fo + 1
cx:
	kI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kJ = m.G12
	if kI == kJ {
		goto cy
	}
	aj = A
	a2 = 0
	bC = -2147483646
	bD = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bE = Fn4115(m, aj, bD, bC)
	a = m.M
	Fn4091(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fv
	kK = m.G5
	if bE != 0 {
		goto cz
	}
	i = fv
	n = kK
	o = g
	p = k
	q = 588
	j = 0
	r = A
	s = l
	t = d
	goto a
ct:
	fg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	A = m.Env.PyObject_VectorcallMethod(m, kF, b+64, int32(-2147483646), int32(0))
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if fh < 1073741824 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
I:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	kG = m.G5
	if A != 0 {
		goto cv
	}
	fl = bB
	fm = kG
	goto cu
cB:
	cP = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fj = cP
cD:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto I
cC:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fi {
		goto I
	}
	fj = fi
	goto cD
cw:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[33])))
	aB = Fn4103(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	kN = m.G5
	bF = 593
	if aB == 0 {
		ar = bB
		as = d
		at = bF
		au = kN
		goto e
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[33])))
	kQ = m.G5
	ae = Fn4246(m, c, kP, aB)
	a = m.M
	if ae == 0 {
		ar = bB
		as = d
		at = bF
		au = kQ
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fB {
		goto aC
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC
	if fC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	fE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fE + 1
cE:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[29])))
	aC = Fn4103(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	kT = m.G5
	if aC != 0 {
		goto cF
	}
	dw = ae
	dx = d
	dy = bF
	dz = fD
	ch = kT
	goto G
cy:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fp {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fp + 1
cG:
	fq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fq + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	cQ = 3
	cR = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fr {
		aj = aA
		a2 = az
		bC = cQ
		bD = cR
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fs
	if fs != 0 {
		aj = aA
		a2 = az
		bC = cQ
		bD = cR
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aj = aA
	a2 = az
	bC = cQ
	bD = cR
	goto H
cz:
	fw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aD:
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < fz {
		dA = fy
		goto aA
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz + 1
	dA = fA
	goto aA
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	fF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	fG = 0
	f = m.Env.PyObject_VectorcallMethod(m, kV, b+64, int32(-2147483645), fG)
	a = m.M
	Fn4091(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fH {
		goto aE
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI
	if fI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fJ {
		goto aF
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fK
	if fK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	kW = m.G5
	ak = 0
	if f == ak {
		ar = ak
		as = d
		at = bF
		au = kW
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aG
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[29])))
	kZ = m.G5
	a3 = Fn4103(m, kY)
	a = m.M
	if a3 != 0 {
		goto cI
	}
	C = ak
	D = 594
	v = kZ
	E = f
b:
	i = C
	n = v
	o = g
	p = k
	q = D
	j = 0
	r = v
	s = l
	t = E
	goto a
h:
	bW = be
	u = bc
	bX = bd
	bY = l
	goto ap
aH:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	md = m.G5
	bc = hd
	bd = md
	be = he
	goto h
aI:
	X = bV
	Y = bV
	Z = g
	aa = k
	ab = bV
	ac = l
	ad = f
	goto g
cI:
	fN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fN {
		goto aJ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fO
	if fO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aJ:
	if f == a3 {
		goto cJ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fP + 1
cK:
	k0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k1 = m.G12
	if k0 == k1 {
		goto cL
	}
	al = f
	bG = b + 68
	a5 = 0
	bH = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bI = Fn4115(m, al, bG, bH)
	a = m.M
	Fn4091(m, a5)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		goto aK
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aK:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fW
	k2 = m.G5
	if bI != 0 {
		goto cM
	}
	C = fW
	D = 595
	v = k2
	E = f
	goto b
cJ:
	k5 = m.G8
	k6 = m.Env.PyObject_IsSubclass(m, l, k5)
	a = m.M
	fZ = m.G5
	switch k6 + 1 {
	case 0:
		i = ak
		n = fZ
		o = g
		p = k
		q = 599
		j = 0
		r = fZ
		s = l
		t = f
		goto a
	case 1:
		goto cN
	default:
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f0 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f1 = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, k8, b+64, int32(-2147483646), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto aL
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	k9 = m.G5
	if bJ != 0 {
		goto cP
	}
	C = f1
	D = 600
	v = k9
	E = f
	goto b
cL:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fQ + 1
cQ:
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fR + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	cS = 2
	cT = b + 64
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		al = aD
		bG = cT
		a5 = a4
		bH = cS
		goto J
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fT
	if fT != 0 {
		al = aD
		bG = cT
		a5 = a4
		bH = cS
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = aD
	bG = cT
	a5 = a4
	bH = cS
	goto J
cM:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	k3 = m.G5
	if 1073741823 < fX {
		bc = bI
		bd = k3
		be = f
		goto h
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	k4 = m.G5
	if fY != 0 {
		bc = bI
		bd = k4
		be = f
		goto h
	}
	hd = bI
	he = f
	goto aH
cN:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[29])))
	lc = m.G5
	f9 = 604
	aE = Fn4103(m, lb)
	a = m.M
	if aE == 0 {
		C = ak
		D = f9
		v = lc
		E = f
		goto b
	}
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[34])))
	h = Fn4246(m, x, le, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	ga = m.G5
	if h != 0 {
		goto cS
	}
	i = ak
	n = ga
	o = g
	p = k
	q = f9
	j = aE
	r = ga
	s = l
	t = f
	goto a
cP:
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aM:
	f6 = m.G5
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < f7 {
		bV = f6
		goto aI
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f8))) = f7 + 1
	bV = f8
	goto aI
cS:
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gb {
		goto aN
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gc
	if gc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aO
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[29])))
	aF = Fn4103(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	lh = m.G5
	if aF == 0 {
		ar = ak
		as = h
		at = 605
		au = lh
		goto e
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gf {
		goto aP
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gg
	if gg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cU
	if h == aF {
		goto cT
	}
	gh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gh + 1
cU:
	li = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[35])))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gj == 0 {
		goto cV
	}
	lk = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	am = lk
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	lm = m.G5
	gk = 606
	if am != 0 {
		goto cX
	}
	dw = h
	dx = h
	dy = gk
	dz = 0
	ch = lm
	goto G
cT:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[29])))
	aG = Fn4103(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	lt = m.G5
	gx = 608
	if aG == 0 {
		ar = cU
		as = h
		at = gx
		au = lt
		goto e
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[36])))
	lw = m.G5
	e = Fn4246(m, x, lv, aG)
	a = m.M
	if e == 0 {
		ar = cU
		as = h
		at = gx
		au = lw
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto aR
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[29])))
	lz = m.G5
	a9 = Fn4103(m, ly)
	a = m.M
	if a9 != 0 {
		goto cY
	}
	C = gA
	D = 609
	v = lz
	E = e
	goto b
cV:
	ll = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	am = ll
	goto cW
cX:
	ln = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lo = m.G12
	if ln == lo {
		goto cZ
	}
	an = h
	bK = -2147483647
	a8 = 0
	bL = b + 68
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	cX = Fn4115(m, an, bL, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	Fn4091(m, a8)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto aS
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	lp = m.G5
	if cX == 0 {
		ar = gs
		as = h
		at = gk
		au = lp
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gv {
		goto aU
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gw
	if gw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lq = m.G5
	bW = h
	u = cX
	bX = lq
	bY = l
	goto ap
cZ:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gl {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gl + 1
c0:
	gm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gm {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gm + 1
c1:
	cV = 2
	cW = b + 64
	gn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gn {
		an = a6
		bK = cV
		a8 = a7
		bL = cW
		goto K
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gp
	if gp != 0 {
		an = a6
		bK = cV
		a8 = a7
		bL = cW
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	an = a6
	bK = cV
	a8 = a7
	bL = cW
	goto K
cY:
	gD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gD {
		goto aV
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gE
	if gE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aV:
	if e == a9 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gF + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lB = m.G12
	if lA == lB {
		goto c4
	}
	bM = b + 68
	bN = -2147483648
L:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	gK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gK
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bP = Fn4115(m, bO, bM, bN)
	a = m.M
	Fn4091(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
	gL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gL {
		goto aW
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lC = m.G5
	if bP != 0 {
		goto c5
	}
	C = c2
	D = 610
	v = lC
	E = e
	goto b
c2:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[37])))
	gP = Fn4103(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gP
	lH = m.G5
	T = 612
	if gP == bQ {
		C = bQ
		D = T
		v = lH
		E = e
		goto b
	}
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[38])))
	lK = m.G5
	aH = Fn4103(m, lJ)
	a = m.M
	if aH == 0 {
		C = bQ
		D = T
		v = lK
		E = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	B = Fn4115(m, aH, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	gQ = m.G5
	if B != 0 {
		goto c6
	}
	i = c3
	n = gQ
	o = g
	p = k
	q = T
	j = aH
	r = gQ
	s = l
	t = e
	goto a
c4:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gG {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gG + 1
c7:
	gH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gH + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = 1
	c1 = b + 64
	gI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gI {
		bM = c1
		bN = c0
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	if gJ != 0 {
		bM = c1
		bN = c0
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bM = c1
	bN = c0
	goto L
c5:
	gN = *(*int32)(unsafe.Add(a, uint32(g)))
	lD = m.G5
	if 1073741823 < gN {
		bc = bP
		bd = lD
		be = e
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gO
	lE = m.G5
	if gO == 0 {
		hd = bP
		he = e
		goto aH
	}
	bc = bP
	bd = lE
	be = e
	goto h
c6:
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gR {
		goto aX
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS
	if gS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lL = m.G27
	if c4 != lL {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(B)))
	if gT <= 1073741823 {
		goto da
	}
	O = B
M:
	gW = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aI = Fn4245(m, b+64, 3, l5+20, gX<<25>>31+int32(uint32(gX)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	gY = m.G5
	if aI != 0 {
		goto db
	}
	i = c3
	n = gY
	o = g
	p = k
	q = T
	j = O
	r = gY
	s = l
	t = e
	goto a
aY:
	if 1073741823 < c5 {
		O = bS
		goto M
	}
	gV = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gV
	if gV != 0 {
		O = bS
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	O = bS
	goto M
c9:
	lM = m.G26
	if c4 != lM {
		goto dc
	}
	lN = m.G26
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+44))
	lP = m.T0[lO].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	bR = lP
aZ:
	lX = m.G5
	if bR != 0 {
		goto dd
	}
	C = 0
	D = T
	v = lX
	E = e
	goto b
da:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = gU
	c5 = gU
	bS = B
	goto aY
dc:
	lQ = m.G10
	if c4 == lQ {
		lR = m.G10
		lS = *(*int32)(unsafe.Add(a, uint32(lR)+44))
		lT = m.T0[lS].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		bR = lT
		goto aZ
	}
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[41])))
	lW = m.Env.PyObject_Format(m, B, lV)
	a = m.M
	bR = lW
	goto aZ
dd:
	lY = *(*int32)(unsafe.Add(a, uint32(B)))
	c5 = lY
	bS = bR
	goto aY
db:
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto a0
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a0:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	l7 = m.G12
	if l6 == l7 {
		goto de
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ba = ao
	c6 = l8
	g5 = b + 108
	g6 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	bb = Fn4115(m, ba, g5, g6)
	a = m.M
	Fn4091(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a2:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	l9 = m.G5
	if bb == c7 {
		C = c7
		D = T
		v = l9
		E = e
		goto b
	}
	aJ = 0
	Fn4154(m, bb, aJ, aJ, aJ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bb)))
	ma = m.G5
	if 1073741823 < hb {
		C = aJ
		D = T
		v = ma
		E = e
		goto b
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hc
	mb = m.G5
	if hc != 0 {
		C = aJ
		D = T
		v = mb
		E = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	mc = m.G5
	C = aJ
	D = T
	v = mc
	E = e
	goto b
de:
	bT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1 + 1
dg:
	g2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g2 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = g2 + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto a3
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a3:
	ba = bU
	c6 = bT
	g5 = b + 104
	g6 = 2
	goto df
k:
	X = bq
	Y = bq
	Z = u
	aa = k
	ab = bX
	ac = bY
	ad = bW
	goto g
cf:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4102(m, b0, b+144, b+140, b+136)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+87)))
	if mk&4 != 0 {
		goto di
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[37])))
	af = Fn4103(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	ap = 622
	if af == b1 {
		J = b1
		K = ap
		goto c
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[38])))
	ag = Fn4103(m, mo)
	a = m.M
	if ag == 0 {
		J = b1
		K = ap
		goto c
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mq = m.G12
	if mp == mq {
		goto dj
	}
	hs = b + 68
	bf = ag
	da = 0
	ht = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	F = Fn4115(m, bf, hs, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	Fn4091(m, da)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a4:
	db = 0
	if F == db {
		J = db
		K = ap
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mr = m.G27
	if dc != mr {
		goto dl
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if hw <= 1073741823 {
		goto dm
	}
	ah = F
N:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hz
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[42])))
	aK = m.Env.PyUnicode_Concat(m, mF, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK != 0 {
		goto dn
	}
	V = hz
	W = ah
	Q = ap
d:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4091(m, m2)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	Fn4091(m, W)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4091(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4091(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	Fn4091(m, V)
	a = m.M
	m5 = m.G58
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn4105(m, b0, m6)
	a = m.M
	if m7 == bo {
		iH = Q
		goto do
	}
	ii = m.G1
	Fn4106(m, ii+58219, Q, ii+3479)
	a = m.M
	Fn4107(m, b0, b+156, b+148, b+152)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 1
	if ca == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 2
a5:
	cb = 633
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[38])))
	aN = Fn4103(m, m9)
	a = m.M
	if aN != 0 {
		goto dp
	}
	iB = 0
	iC = w
	iD = cb
dq:
	ds = 0
	dt = iB
	du = iC
	dv = iD
a6:
	cg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn4091(m, du)
	a = m.M
	Fn4091(m, dt)
	a = m.M
	Fn4091(m, ds)
	a = m.M
	Fn4251(m, cg, b+120, b+116, b+112)
	a = m.M
	Fn4107(m, cg, b+132, b+128, b+124)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iF {
		goto a7
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iG
	if iG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn4108(m, cg, nv, nw, nx)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+132))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4145(m, cg, ny, nz, nA)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	iH = dv
do:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4108(m, b0, nB, nC, nD)
	a = m.M
	nE = m.G5
	iI = bo
	iJ = nE
	iK = iH
	goto ci
ch:
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a8:
	hl = m.G5
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < hm {
		bq = hl
		goto k
	}
	hn = m.G5
	*(*int32)(unsafe.Add(a, uint32(hn))) = hm + 1
	bq = hn
	goto k
c:
	V = 0
	W = J
	Q = K
	goto d
dr:
	mQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[43])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if h3 == 0 {
		goto ds
	}
	mS = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, c, h2)
	a = m.M
	P = mS
dt:
	bm = 631
	if P == 0 {
		J = b6
		K = bm
		goto c
	}
	mU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mV = m.G13
	if mU != mV {
		goto du
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = h4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	h5 = u
dw:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	if b8 == 0 {
		V = P
		W = b6
		Q = bm
		goto d
	}
	dn = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[44])))
	mY = m.Env.PyDict_SetItem(m, b8, mX, x)
	a = m.M
	if mY < dn {
		V = P
		W = dn
		Q = bm
		goto d
	}
	bn = Fn4155(m, P, h5, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bn
	if bn == 0 {
		V = P
		W = dn
		Q = bm
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto a9
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	do = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ia = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ia {
		goto bb
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ib
	if ib != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ic {
		goto bc
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = id
	if id != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4091(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4091(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4091(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < ig {
		bq = ie
		goto k
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = ig + 1
	bq = ih
	goto k
bd:
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	J = 0
	K = h1
	goto c
di:
	b6 = 0
	hO = m.Env.PyObject_Size(m, u)
	a = m.M
	if hO != -1 {
		goto dx
	}
	V = 0
	W = b6
	Q = 625
	goto d
dj:
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ho {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ho + 1
dy:
	hp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hp {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hp + 1
dz:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = b + 64
	bf = c8
	da = c9
	ht = 2
	goto dk
bf:
	if 1073741823 < dd {
		ah = b3
		goto N
	}
	hy = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hy
	if hy != 0 {
		ah = b3
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ah = b3
	goto N
dl:
	ms = m.G26
	if dc != ms {
		goto dA
	}
	mt = m.G26
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+44))
	mv = m.T0[mu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b2 = mv
bg:
	if b2 == 0 {
		J = db
		K = ap
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)))
	b3 = b2
	dd = mD
	goto bf
dm:
	hx = hw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	b3 = F
	dd = hx
	goto bf
dA:
	mw = m.G10
	if dc == mw {
		mx = m.G10
		my = *(*int32)(unsafe.Add(a, uint32(mx)+44))
		mz = m.T0[my].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		b2 = mz
		goto bg
	}
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[41])))
	mC = m.Env.PyObject_Format(m, F, mB)
	a = m.M
	b2 = mC
	goto bg
dn:
	hA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hA {
		goto bh
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hB
	if hB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	mG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mH = m.G12
	if mG == mH {
		goto dB
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aq = mI
	b4 = b + 68
	bg = mJ
	b5 = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	bh = Fn4115(m, aq, b4, b5)
	a = m.M
	Fn4091(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bi
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hI {
		goto bj
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hJ
	if hJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	if bh == dg {
		J = dg
		K = ap
		goto c
	}
	bi = 0
	Fn4154(m, bh, bi, bi, bi)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hK {
		J = bi
		K = ap
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hL
	hM = 622
	hN = 0
	if hL == hN {
		h0 = bh
		h1 = hM
		goto bd
	}
	V = hN
	W = bi
	Q = hM
	goto d
dB:
	aL = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hC {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hC + 1
dC:
	hD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hD {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hD + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	de = 2
	df = b + 64
	hE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hE {
		aq = aM
		b4 = df
		bg = aL
		b5 = de
		goto O
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hF
	if hF != 0 {
		aq = aM
		b4 = df
		bg = aL
		b5 = de
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aq = aM
	b4 = df
	bg = aL
	b5 = de
	goto O
dx:
	if uint32(hO+-2) < 5 {
		goto dr
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[37])))
	U = Fn4103(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	di = 627
	if U == dh {
		J = dh
		K = di
		goto c
	}
	mM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mN = m.G12
	if mM == mN {
		goto dE
	}
	bj = U
	hT = b + 68
	dk = 0
	hU = -2147483647
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	bk = Fn4115(m, bj, hT, hU)
	a = m.M
	Fn4091(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hV {
		goto bk
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hW
	if hW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	if bk == dl {
		J = dl
		K = di
		goto c
	}
	bl = 0
	Fn4154(m, bk, bl, bl, bl)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hX {
		J = bl
		K = di
		goto c
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hY
	hZ = 627
	if hY != 0 {
		V = 0
		W = bl
		Q = hZ
		goto d
	}
	h0 = bk
	h1 = hZ
	goto bd
dE:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hP {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hP + 1
dG:
	hQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hQ {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hQ + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hR {
		goto bl
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hS
	if hS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	bj = b7
	hT = b + 64
	dk = dj
	hU = 2
	goto dF
ds:
	mT = m.Env.PyObject_GetAttr(m, c, h2)
	a = m.M
	P = mT
	goto dt
du:
	dm = m.Env.PySequence_Tuple(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	if dm == 0 {
		V = P
		W = b6
		Q = bm
		goto d
	}
	h5 = dm
	goto dw
bm:
	ds = iE
	dt = 0
	du = w
	dv = cb
	goto a6
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ij
	G = Fn4115(m, aN, b+68, -2147483647)
	a = m.M
	if G == ij {
		iE = aN
		goto bm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ik {
		goto bn
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = il
	if il != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	na = m.G27
	if dq != na {
		goto dI
	}
	im = *(*int32)(unsafe.Add(a, uint32(G)))
	if im <= 1073741823 {
		goto dJ
	}
	R = G
P:
	ip = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	np = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bp = Fn4245(m, b+64, 3, np+24, iq<<25>>31+int32(uint32(iq)>>2)&7)
	a = m.M
	if bp == 0 {
		iE = R
		goto bm
	}
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ir {
		goto bo
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = is
	if is != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ce = m.Env.PyObject_VectorcallMethod(m, nr, b+104, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		goto bp
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	iv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iv {
		goto bq
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iw
	if iw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bq:
	if ce != 0 {
		goto dK
	}
	iz = 0
	iA = cb
dL:
	iB = iz
	iC = 0
	iD = iA
	goto dq
br:
	if 1073741823 < dr {
		R = cd
		goto P
	}
	io = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = io
	if io != 0 {
		R = cd
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	R = cd
	goto P
dI:
	nb = m.G26
	if dq != nb {
		goto dM
	}
	nc = m.G26
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+44))
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	cc = ne
bs:
	if cc != 0 {
		goto dN
	}
	ds = 0
	dt = G
	du = w
	dv = cb
	goto a6
dJ:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = in
	cd = G
	dr = in
	goto br
dM:
	nf = m.G10
	if dq == nf {
		ng = m.G10
		nh = *(*int32)(unsafe.Add(a, uint32(ng)+44))
		ni = m.T0[nh].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		cc = ni
		goto bs
	}
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[41])))
	nl = m.Env.PyObject_Format(m, G, nk)
	a = m.M
	cc = nl
	goto bs
dN:
	nm = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = cc
	dr = nm
	goto br
dK:
	ix = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ix {
		goto bt
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iy
	if iy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bt:
	ns = m.Env.PyThreadState_Get(m)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4145(m, ns, nt, w, nu)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	iz = cf
	iA = 634
	goto dL
}
func Fn6063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kD, b, dM, kE, kF, dN, o, dO, dP, dQ, kG, cz, kH, bg, dR, dS int32
	var kI, kJ, kK, dT, N, kL, dU, kM, dV, kN, kO, O, bZ, dW, dX, kP int32
	var kQ, cA, cB, dY, dZ, d0, d1, d2, bh, a1, d3, j, d4, d5, d6, d7 int32
	var kR, kS, kT, kU, d8, d9, cC, ea, az, eb, ec, ed, kV, ee, cD, ef int32
	var c, eg, kW, cE, kX, bi, eh, ei, kY, kZ, k0, ej, P, k1, ek, k2 int32
	var el, k3, k4, Q, em, en, k5, k6, cF, cG, eo, ep, eq, er, bj, es int32
	var a2, et, w, eu, ev, ew, ex, k7, k8, k9, la, ey, ez, eA, eB, eC int32
	var eD, lb, lc, eE, eF, eG, eH, ld, cH, le, bk, eI, eJ, lf, lg, lh int32
	var eK, R, li, eL, lj, eM, lk, ll, S, eN, eO, lm, ln, cI, cJ, eP int32
	var eQ, eR, eS, a3, eT, bl, eU, x, eV, eW, eX, eY, lo, lp, lq, lr int32
	var eZ, e0, e1, e2, e3, ls, e4, lt, e5, lu, lv, T, lw, e6, e7, e8 int32
	var e9, lx, ly, lz, lA, lB, lC, lD, aA, fa, fb, lE, lF, fc, fd, fe int32
	var ff, fg, fh, lG, cK, lH, bm, fi, fj, lI, lJ, lK, fk, U, lL, fl int32
	var lM, fm, lN, lO, V, fn, fo, lP, lQ, cL, cM, fp, fq, fr, fs, bn int32
	var ft, a4, fu, y, fv, fw, fx, fy, lR, lS, lT, lU, fz, fA, fB, fC int32
	var lV, fD, lW, fE, lX, lY, s, lZ, l2, l3, l4, fF, l5, l6, z, fG int32
	var l7, l8, ac, l9, ma, cN, cO, fH, fI, fJ, fK, fL, bo, cP, fM, bp int32
	var fN, fO, mb, mc, cQ, cR, fP, fQ, fR, fS, bq, cS, fT, fU, A, fV int32
	var fW, fX, fY, md, me, mf, mg, fZ, f0, f1, f2, f3, mh, mi, f4, mj int32
	var mk, ad, ml, f5, mm, f6, mn, mo, W, f7, f8, mp, mq, cT, cU, f9 int32
	var ga, gb, gc, br, gd, cV, ge, B, gf, gg, mr, ms, mt, mu, gh, gi int32
	var gj, gk, gl, mv, mw, gm, gn, gp, g, mx, my, ae, mz, gq, mA, gr int32
	var mB, mC, X, gs, gt, mD, mE, cW, cX, gu, gv, gw, gx, bs, cY, gy int32
	var gz, C, gA, gB, mF, mG, mH, mI, gC, gD, gE, gF, mJ, mK, h, mL int32
	var gG, cZ, b0, mM, mN, mO, gH, k, a5, c0, mP, mQ, af, mR, gI, mS int32
	var gJ, mT, mU, Y, gK, gL, mV, mW, a6, gM, gN, a7, gO, gP, gQ, l int32
	var gR, gS, gT, gU, c1, mX, gV, gW, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, b1, m9, c2, b2, gX, D, c3, na, nb, nc, gY, nd, ne int32
	var gZ, g0, g1, g2, g3, ag, c4, g4, g5, g6, g7, nf, ng, b3, bt, g8 int32
	var g9, ha, hb, nh, ni, hc, nj, c5, nk, hd, aB, bu, he, hf, hg, hh int32
	var bv, hi, hj, hk, hl, hm, hn, c6, ho, hp, hq, nl, nm, ah, nn, hr int32
	var no, hs, np, nq, Z, ht, hu, nr, ns, c7, c8, hv, hw, hx, hy, bw int32
	var c9, hz, hA, E, hB, hC, nt, nu, nv, nw, hD, hE, hF, hG, nx, ny int32
	var nz, nA, ai, nB, hH, nC, hI, nD, nE, F, nF, hJ, hK, nG, nH, nI int32
	var bx, nJ, nK, da, db, hL, hM, hN, hO, dc, hP, hQ, by, hR, hS, hT int32
	var hU, hV, hW, nL, hX, b4, nM, nN, nO, hY, a8, nP, nQ, bz, hZ, h0 int32
	var nR, nS, bA, h1, h2, h3, dd, h4, h5, h6, nT, nU, aj, nV, h7, nW int32
	var h8, nX, nY, aa, h9, ia, nZ, n0, de, df, ib, ic, id, ie, bB, dg int32
	var ig, ih, ii, ij, ik, ak, al, am, an, il, im, in, io, n1, n2, t int32
	var dh, ip, n3, n4, ab, iq, n5, ir, n6, is, n7, n8, a9, n9, oa, di int32
	var dj, it, iu, iv, iw, ix, dk, bC, iy, bD, iz, iA, iB, iC, ob, oc int32
	var dl, dm, iD, iE, iF, iG, bE, dn, iH, iI, G, iJ, iK, iL, iM, od int32
	var oe, of, og, iN, oh, iO, oi, iP, oj, ok, u, ol, om, on, oo, iQ int32
	var iR, iS, iT, op, oq, ao, or, iU, os, iV, ot, ou, H, iW, iX, bF int32
	var v, ov, iY, ow, iZ, ox, oy, n, i0, oz, oA, i1, i2, i3, b5, i4 int32
	var oB, i5, oC, b6, do, b7, b8, i6, b9, i, bG, aC, aD, oD, oE, i7 int32
	var oF, dp, i8, dq, i9, ja, dr, ds, jb, jc, oG, oH, oI, jd, je, jf int32
	var oJ, oK, dt, du, jg, jh, ji, jj, dv, jk, bH, jl, jm, jn, jo, jp int32
	var jq, jr, ap, js, jt, ju, oL, jv, jw, jx, jy, oM, oN, oO, oP, oQ int32
	var oR, oS, aE, oT, oU, aF, jz, jA, jB, jC, jD, oV, dw, oW, dx, jE int32
	var jF, ca, jG, jH, oX, oY, jI, dy, aG, aH, aI, aJ, dz, dA, dB, dC int32
	var dD, dE, dF, dG, jJ, jK, jL, jM, oZ, jN, o0, jO, o1, o2, ba, dH int32
	var o3, o4, jP, jQ, jR, o5, o6, aq, o7, jS, o8, jT, o9, pa, I, jU int32
	var jV, pb, jW, pc, jX, pd, pe, bb, jY, jZ, j0, pf, pg, dI, dJ, j1 int32
	var j2, j3, j4, dK, j5, bI, j6, j7, j8, j9, ka, kb, bJ, bK, bL, bM int32
	var bN, kc, kd, cb, aK, aL, aM, dL, aN, aO, aP, aQ, aR, aS, ke, ar int32
	var as, at, au, av, aw, ax, ay, kf, kg, bO, bP, bQ, bR, bS, bT, bU int32
	var cc, cd, ce, cf, cg, ch, ci, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var aT, aU, aV, aW, aX, aY, cj, ck, cl, cm, cn, co, cp, kq, kr, bV int32
	var bW, bX, bY, aZ, a0, ks, kt, ku, kv, bc, bd, be, bf, kw, kx, p int32
	var q, r, ky, kz, cq, cr, cs, ct, d, e, f, kA, cu, cv, cw, J int32
	var K, L, kB, kC, cx, cy int32
	kD = m.G0
	b = kD - 48
	m.G0 = b
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	dN = 0
	o = m.Env.PyObject_VectorcallMethod(m, kF, b+16, int32(-2147483646), dN)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
C:
	if o != 0 {
		goto bG
	}
	d = b
	e = dN
	f = 1861
a:
	kA = m.G1
	Fn5680(m, kA+76963, f, kA+3791)
	a = m.M
	cu = d
	cv = e
	cw = 0
D:
	if cv == 0 {
		cx = cu
		cy = cw
		goto l
	}
	J = cu
	K = cv
	L = cw
c:
	kB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kB {
		cx = J
		cy = L
		goto l
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kC
	if kC != 0 {
		cx = J
		cy = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cx = J
	cy = L
l:
	m.G0 = cx + 48
	return cy
bG:
	dQ = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[49])))
	cz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[50])))
	kH = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kG, cz, kH)
	a = m.M
	if bg == 0 {
		goto bH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dR {
		N = bg
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dR + 1
	N = bg
E:
	kL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[51])))
	kM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if dV == 0 {
		goto bI
	}
	kN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, N, dU)
	a = m.M
	O = kN
bJ:
	if O != 0 {
		goto bK
	}
	bZ = 0
	cc = o
	cd = 1864
	ce = N
	cf = bZ
	cg = bZ
	ch = bZ
	ci = bZ
bL:
	kh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kh {
		aT = cc
		aU = cd
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		goto i
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ki
	if ki != 0 {
		aT = cc
		aU = cd
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		goto i
	}
	kj = cg
	kk = cc
	kl = cd
	km = ce
	kn = cf
	ko = ch
	kp = ci
bM:
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
	aT = kk
	aU = kl
	aV = kn
	aW = kj
	aX = ko
	aY = kp
i:
	if aY == 0 {
		bV = b
		bW = aT
		bX = aU
		bY = aV
		aZ = aW
		a0 = aX
		goto m
	}
	cj = b
	ck = aT
	cl = aU
	cm = aV
	cn = aW
	co = aX
	cp = aY
bN:
	kq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kq {
		bV = cj
		bW = ck
		bX = cl
		bY = cm
		aZ = cn
		a0 = co
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kr
	if kr != 0 {
		bV = cj
		bW = ck
		bX = cl
		bY = cm
		aZ = cn
		a0 = co
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bV = cj
	bW = ck
	bX = cl
	bY = cm
	aZ = cn
	a0 = co
m:
	if a0 == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	if aZ == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	if bY == 0 {
		d = bV
		e = bW
		f = bX
		goto a
	}
	bc = bV
	bd = bW
	be = bX
	bf = bY
p:
	kw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kw {
		d = bc
		e = bd
		f = be
		goto a
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kx
	if kx != 0 {
		d = bc
		e = bd
		f = be
		goto a
	}
	cq = bc
	cr = bd
	cs = be
	ct = bf
q:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	d = cq
	e = cr
	f = cs
	goto a
r:
	d = b
	e = o
	f = 1864
	goto a
bH:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bO
	}
	kI = m.G22
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, dS, kJ)
	a = m.M
	if kK == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dT = Fn5683(m, cz)
	a = m.M
	if dT == 0 {
		goto r
	}
	N = dT
	goto E
bI:
	kO = m.Env.PyObject_GetAttr(m, N, dU)
	a = m.M
	O = kO
	goto bJ
b:
	ky = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ky {
		d = b
		e = p
		f = q
		goto a
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kz
	if kz != 0 {
		d = b
		e = p
		f = q
		goto a
	}
	cq = b
	cr = p
	cs = q
	ct = r
	goto q
bK:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	kP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	kQ = m.G12
	if kP == kQ {
		goto bP
	}
	d2 = b + 20
	bh = O
	a1 = 0
	d3 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	j = Fn5667(m, bh, d2, d3)
	a = m.M
	if a1 == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	d6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if j == 0 {
		goto r
	}
	kR = m.G18
	if j == kR {
		goto H
	}
	kS = m.G17
	if j == kS {
		goto H
	}
	kT = m.G5
	if j != kT {
		goto bR
	}
H:
	kU = m.G18
	ea = base.B2i32(j == kU)
bS:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if ea != 0 {
		goto bT
	}
	if 1073741823 < az {
		goto I
	}
	eb = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if ec <= 1073741823 {
		goto bU
	}
	c = o
bV:
	eg = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[49])))
	cE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[52])))
	kX = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, kW, cE, kX)
	a = m.M
	if bi == 0 {
		goto bW
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eh {
		P = bi
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eh + 1
	P = bi
J:
	k1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[53])))
	k2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if el == 0 {
		goto bX
	}
	k3 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, P, ek)
	a = m.M
	Q = k3
bY:
	if Q != 0 {
		goto bZ
	}
	ak = c
	al = 1866
	am = 0
	an = P
d:
	il = 0
	cj = b
	ck = ak
	cl = al
	cm = il
	cn = il
	co = am
	cp = an
	goto bN
bP:
	cA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dY + 1
b0:
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dZ + 1
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	d2 = b + 16
	bh = cA
	a1 = cB
	d3 = 2
	goto bQ
j:
	if bQ == 0 {
		aT = bO
		aU = bP
		aV = bR
		aW = bS
		aX = bT
		aY = bU
		goto i
	}
	cc = bO
	cd = bP
	ce = bQ
	cf = bR
	cg = bS
	ch = bT
	ci = bU
	goto bL
h:
	kf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kf {
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		goto j
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kg
	if kg != 0 {
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = aw
	bT = ax
	bU = ay
	goto j
e:
	ke = 0
	ar = aN
	as = aO
	at = aP
	au = aQ
	av = ke
	aw = ke
	ax = aR
	ay = aS
	goto h
f:
	dL = 0
	aN = aK
	aO = aL
	aP = aM
	aQ = dL
	aR = dL
	aS = dL
	goto e
t:
	kc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if kc <= 1073741823 {
		goto b2
	}
	aT = bJ
	aU = bK
	aV = 0
	aW = 0
	aX = bM
	aY = bN
	goto i
b3:
	pf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pg = m.G12
	if pf == pg {
		goto b4
	}
	dK = 0
	j5 = b + 20
	bI = I
	j6 = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	j7 = Fn5667(m, bI, j5, j6)
	a = m.M
	Fn5630(m, dK)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j8 {
		goto L
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j9
	if j9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
L:
	ka = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ka {
		goto M
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kb
	if kb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	if j7 != 0 {
		J = b
		K = c
		L = j7
		goto c
	}
	d = b
	e = c
	f = 1874
	goto a
N:
	j0 = 0
	bJ = c
	bK = jY
	bL = jZ
	bM = j0
	bN = j0
	goto t
O:
	jK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if jJ == 0 {
		goto b6
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jM + 1
b7:
	oZ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[54])))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if jO == 0 {
		goto b8
	}
	o1 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, c, jN)
	a = m.M
	ba = o1
b9:
	if ba != 0 {
		goto ca
	}
	dH = 0
	aN = l0
	aO = c
	aP = 1873
	aQ = dH
	aR = dH
	aS = dH
	goto e
Q:
	dG = 0
	if dz == dG {
		bO = dA
		bP = dB
		bQ = dC
		bR = dG
		bS = dD
		bT = dE
		bU = dF
		goto j
	}
	ar = dz
	as = dA
	at = dB
	au = dC
	av = dG
	aw = dD
	ax = dE
	ay = dF
	goto h
bR:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bS
	}
	cC = 0
	dz = j
	dA = o
	dB = 1864
	dC = cC
	dD = d8
	dE = cC
	dF = cC
	goto Q
R:
	if 1073741823 < cD {
		goto S
	}
	ef = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	c = ee
	goto bV
bT:
	if 1073741823 < az {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
	if az == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	kV = *(*int32)(unsafe.Add(a, uint32(o)))
	ee = j
	cD = kV
	goto R
bU:
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	ee = o
	cD = ed
	goto R
bW:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto T
	}
	kY = m.G22
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_GivenExceptionMatches(m, ei, kZ)
	a = m.M
	if k0 != 0 {
		goto cb
	}
	d = b
	e = c
	f = 1866
	goto a
T:
	ej = Fn5683(m, cE)
	a = m.M
	if ej != 0 {
		P = ej
		goto J
	}
	d = b
	e = c
	f = 1866
	goto a
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bX:
	k4 = m.Env.PyObject_GetAttr(m, P, ek)
	a = m.M
	Q = k4
	goto bY
U:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto V
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if im == 0 {
		goto cc
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[55])))
	t = Fn5661(m, n2)
	a = m.M
	if t != 0 {
		goto cd
	}
	d = b
	e = c
	f = 1872
	goto a
bZ:
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	k5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k6 = m.G12
	if k5 == k6 {
		goto ce
	}
	bj = Q
	es = b + 20
	a2 = 0
	et = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	w = Fn5667(m, bj, es, et)
	a = m.M
	if a2 == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eu {
		goto v
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ev
	if ev != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	ew = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
X:
	if w != 0 {
		goto cg
	}
	d = b
	e = c
	f = 1866
	goto a
ce:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < eo {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = eo + 1
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ep + 1
ci:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto Y
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	bj = cF
	es = b + 16
	a2 = cG
	et = 2
	goto cf
cg:
	k7 = m.G18
	if w == k7 {
		goto Z
	}
	k8 = m.G17
	if w == k8 {
		goto Z
	}
	k9 = m.G5
	if w != k9 {
		goto cj
	}
Z:
	la = m.G18
	ez = base.B2i32(w == la)
ck:
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	if ez == 0 {
		goto cl
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
cm:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eD
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eE = m.Env.PyObject_VectorcallMethod(m, lc, b+16, int32(-2147483647), eD)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ab
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ab:
	if eE != 0 {
		J = b
		K = c
		L = eE
		goto c
	}
	d = b
	e = c
	f = 1867
	goto a
cj:
	ey = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ey {
		ez = ey
		goto ck
	}
	p = c
	q = 1866
	r = w
	goto b
cl:
	eH = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[49])))
	cH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[52])))
	le = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cH, le)
	a = m.M
	if bk == 0 {
		goto cn
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eI {
		R = bk
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eI + 1
	R = bk
ac:
	li = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[57])))
	lj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eM == 0 {
		goto co
	}
	lk = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, R, eL)
	a = m.M
	S = lk
cp:
	if S != 0 {
		goto cq
	}
	aK = R
	aL = c
	aM = 1868
	goto f
cn:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ad
	}
	lf = m.G22
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, eJ, lg)
	a = m.M
	if lh != 0 {
		goto cr
	}
	d = b
	e = c
	f = 1868
	goto a
ad:
	eK = Fn5683(m, cH)
	a = m.M
	if eK != 0 {
		R = eK
		goto ac
	}
	d = b
	e = c
	f = 1868
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
co:
	ll = m.Env.PyObject_GetAttr(m, R, eL)
	a = m.M
	S = ll
	goto cp
cq:
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eN {
		goto ae
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eO
	if eO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	lm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ln = m.G12
	if lm == ln {
		goto cs
	}
	a3 = 0
	eT = b + 20
	bl = S
	eU = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	x = Fn5667(m, bl, eT, eU)
	a = m.M
	if a3 == 0 {
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto w
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	eX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
af:
	if x != 0 {
		goto cu
	}
	d = b
	e = c
	f = 1868
	goto a
cs:
	cI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eP + 1
cv:
	eQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eQ + 1
cw:
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	a3 = cJ
	eT = b + 16
	bl = cI
	eU = 2
	goto ct
cu:
	lo = m.G18
	if x == lo {
		goto ah
	}
	lp = m.G17
	if x == lp {
		goto ah
	}
	lq = m.G5
	if x != lq {
		goto cx
	}
ah:
	lr = m.G18
	e0 = base.B2i32(x == lr)
cy:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e1 {
		goto ai
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	if e0 == 0 {
		goto cz
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
cA:
	ls = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[58])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if e5 == 0 {
		goto cB
	}
	lu = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	T = lu
cC:
	if T != 0 {
		goto cD
	}
	ak = c
	al = 1869
	am = 0
	an = l0
	goto d
cx:
	eZ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= eZ {
		e0 = eZ
		goto cy
	}
	p = c
	q = 1868
	r = x
	goto b
cz:
	fh = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[49])))
	cK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[52])))
	lH = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cK, lH)
	a = m.M
	if bm == 0 {
		goto cE
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		U = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fi + 1
	U = bm
aj:
	lL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[59])))
	lM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fm == 0 {
		goto cF
	}
	lN = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, U, fl)
	a = m.M
	V = lN
cG:
	if V != 0 {
		goto cH
	}
	ak = c
	al = 1870
	am = 0
	an = U
	goto d
cB:
	lv = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	T = lv
	goto cC
cD:
	lw = m.G8
	e6 = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto ak
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto ak
	}
	lx = m.G8
	ly = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, lx, T)
	a = m.M
	aA = ly
al:
	if aA != 0 {
		goto cI
	}
	bJ = c
	bK = 1869
	bL = T
	bM = 0
	bN = l0
	goto t
ak:
	if e7 == 0 {
		goto cJ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if lz != 0 {
		lA = m.G8
		lB = Fn5684(m, lA, T)
		a = m.M
		aA = lB
		goto al
	}
cJ:
	lC = m.G8
	lD = Fn5685(m, lC, T)
	a = m.M
	aA = lD
	goto al
cI:
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto am
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	fc = m.Env.PyObject_VectorcallMethod(m, lF, b+16, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	if fc != 0 {
		J = b
		K = c
		L = fc
		goto c
	}
	d = b
	e = c
	f = 1869
	goto a
cE:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto ap
	}
	lI = m.G22
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fj, lJ)
	a = m.M
	if lK != 0 {
		goto cK
	}
	d = b
	e = c
	f = 1870
	goto a
ap:
	fk = Fn5683(m, cK)
	a = m.M
	if fk != 0 {
		U = fk
		goto aj
	}
	d = b
	e = c
	f = 1870
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
cF:
	lO = m.Env.PyObject_GetAttr(m, U, fl)
	a = m.M
	V = lO
	goto cG
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fn {
		goto aq
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fo
	if fo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	lP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lQ = m.G12
	if lP == lQ {
		goto cL
	}
	bn = V
	ft = b + 20
	a4 = 0
	fu = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	y = Fn5667(m, bn, ft, fu)
	a = m.M
	if a4 == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ar:
	if y != 0 {
		goto cN
	}
	d = b
	e = c
	f = 1870
	goto a
cL:
	cL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fp {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fp + 1
cO:
	fq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fq {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fq + 1
cP:
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto as
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	bn = cL
	ft = b + 16
	a4 = cM
	fu = 2
	goto cM
cN:
	lR = m.G18
	if y == lR {
		goto at
	}
	lS = m.G17
	if y == lS {
		goto at
	}
	lT = m.G5
	if y != lT {
		goto cQ
	}
at:
	lU = m.G18
	fA = base.B2i32(y == lU)
cR:
	fB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fB {
		goto au
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fC
	if fC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	if fA == 0 {
		goto cS
	}
	lV = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[54])))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fE == 0 {
		goto cT
	}
	lX = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	s = lX
cU:
	if s != 0 {
		goto cV
	}
	d = b
	e = c
	f = 1871
	goto a
cQ:
	fz = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= fz {
		fA = fz
		goto cR
	}
	p = c
	q = 1870
	r = y
	goto b
cS:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[55])))
	z = Fn5661(m, l6)
	a = m.M
	if z != 0 {
		goto cW
	}
	d = b
	e = c
	f = 1879
	goto a
cT:
	lY = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	s = lY
	goto cU
cV:
	lZ = m.G18
	if s == lZ {
		goto av
	}
	l2 = m.G17
	if s == l2 {
		goto av
	}
	l3 = m.G5
	if s != l3 {
		goto cX
	}
av:
	l4 = m.G18
	im = base.B2i32(s == l4)
	goto U
cX:
	fF = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= fF {
		im = fF
		goto U
	}
	p = c
	q = 1871
	r = s
	goto b
cW:
	fG = 1879
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[61])))
	ac = Fn5661(m, l8)
	a = m.M
	if ac == 0 {
		aK = z
		aL = c
		aM = fG
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ma = m.G12
	if l9 == ma {
		goto cY
	}
	fL = b + 20
	bo = ac
	cP = 0
	fM = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cP
	bp = Fn5667(m, bo, fL, fM)
	a = m.M
	Fn5630(m, cP)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		goto aw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	if bp == 0 {
		aK = z
		aL = c
		aM = fG
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mc = m.G12
	if mb == mc {
		goto c0
	}
	bq = z
	cS = 0
	fT = b + 20
	fU = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	A = Fn5667(m, bq, fT, fU)
	a = m.M
	Fn5630(m, cS)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ay:
	if A != 0 {
		goto c2
	}
	d = b
	e = c
	f = 1879
	goto a
cY:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fH {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fH + 1
c3:
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fI {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fI + 1
c4:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	fL = b + 16
	bo = cN
	cP = cO
	fM = 2
	goto cZ
c0:
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fP + 1
c5:
	fQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fQ + 1
c6:
	fR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fR {
		goto aA
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fS
	if fS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	bq = cQ
	cS = cR
	fT = b + 16
	fU = 2
	goto c1
c2:
	md = m.G18
	if A == md {
		goto aB
	}
	me = m.G17
	if A == me {
		goto aB
	}
	mf = m.G5
	if A != mf {
		goto c7
	}
aB:
	mg = m.G18
	f0 = base.B2i32(A == mg)
c8:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto aC
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	if f0 == 0 {
		goto c9
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f3 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[62])))
	f4 = m.Env.PyObject_VectorcallMethod(m, mi, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5630(m, l0)
	a = m.M
	if f4 != 0 {
		J = b
		K = c
		L = f4
		goto c
	}
	d = b
	e = c
	f = 1880
	goto a
c7:
	fZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fZ {
		f0 = fZ
		goto c8
	}
	p = c
	q = 1879
	r = A
	goto b
c9:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[52])))
	ad = Fn5661(m, mk)
	a = m.M
	if ad == 0 {
		d = b
		e = c
		f = 1882
		goto a
	}
	ml = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[63])))
	mm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if f6 == 0 {
		goto db
	}
	mn = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, ad, f5)
	a = m.M
	W = mn
dc:
	if W != 0 {
		goto dd
	}
	jY = 1882
	jZ = ad
	goto N
db:
	mo = m.Env.PyObject_GetAttr(m, ad, f5)
	a = m.M
	W = mo
	goto dc
dd:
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
	mp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mq = m.G12
	if mp == mq {
		goto de
	}
	br = W
	gd = b + 20
	cV = 0
	ge = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	B = Fn5667(m, br, gd, ge)
	a = m.M
	Fn5630(m, cV)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	if B != 0 {
		goto dg
	}
	d = b
	e = c
	f = 1882
	goto a
de:
	cT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f9 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f9 + 1
dh:
	ga = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ga {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ga + 1
di:
	gb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gb {
		goto aF
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gc
	if gc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	br = cT
	gd = b + 16
	cV = cU
	ge = 2
	goto df
dg:
	mr = m.G18
	if B == mr {
		goto aG
	}
	ms = m.G17
	if B == ms {
		goto aG
	}
	mt = m.G5
	if B != mt {
		goto dj
	}
aG:
	mu = m.G18
	gi = base.B2i32(B == mu)
dk:
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto aH
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	if gi == 0 {
		g = c
		goto aI
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gl {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gl + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[64])))
	gm = m.Env.PyObject_VectorcallMethod(m, mw, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5630(m, l0)
	a = m.M
	if gm != 0 {
		goto dm
	}
	d = b
	e = c
	f = 1883
	goto a
dj:
	gh = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= gh {
		gi = gh
		goto dk
	}
	p = c
	q = 1882
	r = B
	goto b
aI:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[50])))
	ae = Fn5661(m, my)
	a = m.M
	if ae != 0 {
		goto dn
	}
	d = b
	e = g
	f = 1884
	goto a
dm:
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gn {
		goto aJ
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gp
	if gp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	g = gm
	goto aI
dn:
	mz = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[65])))
	mA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gr == 0 {
		goto do
	}
	mB = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, ae, gq)
	a = m.M
	X = mB
dp:
	if X != 0 {
		goto dq
	}
	aK = ae
	aL = g
	aM = 1884
	goto f
do:
	mC = m.Env.PyObject_GetAttr(m, ae, gq)
	a = m.M
	X = mC
	goto dp
dq:
	gs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	mD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mE = m.G12
	if mD == mE {
		goto dr
	}
	bs = X
	cY = 0
	gy = -2147483647
	gz = b + 20
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cY
	C = Fn5667(m, bs, gz, gy)
	a = m.M
	Fn5630(m, cY)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto aL
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aL:
	if C != 0 {
		goto dt
	}
	d = b
	e = g
	f = 1884
	goto a
dr:
	cW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gu {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu + 1
du:
	gv = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gv {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gv + 1
dv:
	gw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gw {
		goto aM
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gx
	if gx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aM:
	bs = cW
	cY = cX
	gy = 2
	gz = b + 16
	goto ds
dt:
	mF = m.G18
	if C == mF {
		goto aN
	}
	mG = m.G17
	if C == mG {
		goto aN
	}
	mH = m.G5
	if C != mH {
		goto dw
	}
aN:
	mI = m.G18
	gD = base.B2i32(C == mI)
dx:
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto aO
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	if gD == 0 {
		goto dy
	}
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[66])))
	h = Fn5661(m, mK)
	a = m.M
	if h != 0 {
		goto dz
	}
	d = b
	e = g
	f = 1885
	goto a
dw:
	gC = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= gC {
		gD = gC
		goto dx
	}
	p = g
	q = 1884
	r = C
	goto b
aP:
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	if hE != 0 {
		goto dA
	}
	nx = m.G5
	if g != nx {
		goto dB
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[67])))
	nA = m.G5
	ai = Fn5661(m, nz)
	a = m.M
	if ai != 0 {
		goto dC
	}
	d = b
	e = nA
	f = 1894
	goto a
dD:
	ak = g
	al = 1885
	am = ag
	an = h
	goto d
dE:
	bJ = g
	bK = 1885
	bL = bt
	bM = ag
	bN = b3
	goto t
dy:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[68])))
	ah = Fn5661(m, nm)
	a = m.M
	if ah != 0 {
		goto dF
	}
	d = b
	e = g
	f = 1890
	goto a
dz:
	mL = m.G1
	gG = 1887
	cZ = 0
	b0 = m.Env.PyObject_Repr(m, g)
	a = m.M
	if b0 == cZ {
		ak = g
		al = gG
		am = cZ
		an = h
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[69])))
	mN = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	mO = m.G27
	if mN == mO {
		k = b0
		goto dG
	}
	gH = Fn6003(m, b0, mM)
	a = m.M
	if gH == 0 {
		ak = g
		al = gG
		am = cZ
		an = h
		goto d
	}
	k = gH
dG:
	a5 = 1887
	c0 = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[70])))
	af = Fn5661(m, mQ)
	a = m.M
	if af == 0 {
		aN = k
		aO = g
		aP = a5
		aQ = c0
		aR = 0
		aS = h
		goto e
	}
	mR = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[71])))
	mS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gJ == 0 {
		goto dH
	}
	mT = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, af, gI)
	a = m.M
	Y = mT
dI:
	if Y == 0 {
		aN = k
		aO = g
		aP = a5
		aQ = c0
		aR = af
		aS = h
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gK {
		goto aR
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gL
	if gL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[61])))
	a6 = Fn5661(m, mW)
	a = m.M
	if a6 != 0 {
		goto dJ
	}
	gM = 0
	ar = k
	as = g
	at = a5
	au = c0
	av = gM
	aw = Y
	ax = gM
	ay = h
	goto h
dH:
	mU = m.Env.PyObject_GetAttr(m, af, gI)
	a = m.M
	Y = mU
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gN
	a7 = Fn5667(m, a6, b+20, -2147483647)
	a = m.M
	if a7 == 0 {
		ar = k
		as = g
		at = a5
		au = gN
		av = 0
		aw = Y
		ax = a6
		ay = h
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gO {
		goto aS
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP
	if gP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gQ
	l = Fn5667(m, Y, b+20, -2147483647)
	a = m.M
	if l == 0 {
		ar = k
		as = g
		at = a5
		au = gQ
		av = a7
		aw = Y
		ax = 0
		ay = h
		goto h
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	gT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gT {
		goto aU
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gU
	if gU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mX = m.G27
	if c1 != mX {
		goto dK
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	if gV <= 1073741823 {
		goto dL
	}
	D = l
y:
	c3 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	gY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	nd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	g0 = 25
	g1 = 31
	g2 = 2
	g3 = 7
	ag = Fn5891(m, b+16, 5, nd+ne+110, gZ<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gZ)>>(uint(g2)%32))&g3|(gY<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gY)>>(uint(g2)%32))&g3))
	a = m.M
	if ag != 0 {
		goto dM
	}
	c4 = 0
	ar = k
	as = g
	at = 1886
	au = c4
	av = D
	aw = c4
	ax = c4
	ay = h
	goto h
aV:
	if 1073741823 < c2 {
		D = b2
		goto y
	}
	gX = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		D = b2
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = b2
	goto y
dK:
	mY = m.G26
	if c1 != mY {
		goto dN
	}
	mZ = m.G26
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
	m1 = m.T0[m0].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b1 = m1
aW:
	if b1 != 0 {
		goto dO
	}
	aN = k
	aO = g
	aP = a5
	aQ = 0
	aR = l
	aS = h
	goto e
dL:
	gW = gV + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gW
	c2 = gW
	b2 = l
	goto aV
dN:
	m2 = m.G10
	if c1 == m2 {
		m3 = m.G10
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)+44))
		m5 = m.T0[m4].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b1 = m5
		goto aW
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[69])))
	m8 = m.Env.PyObject_Format(m, l, m7)
	a = m.M
	b1 = m8
	goto aW
dO:
	m9 = *(*int32)(unsafe.Add(a, uint32(l)))
	c2 = m9
	b2 = b1
	goto aV
dM:
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto aX
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto aY
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g7
	if g7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ng = m.G12
	if nf != ng {
		goto dP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = g8 + 1
dQ:
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g9 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = g9 + 1
dR:
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto aZ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aZ:
	nh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ni = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[75])))
	if hc == 0 {
		goto dE
	}
	aB = hc
	bu = b3
	he = b + 4
	hf = bt
	hg = 2
dS:
	hh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hh {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hh + 1
dT:
	bv = m.Env.PyObject_Vectorcall(m, bu, he, hg, aB)
	a = m.M
	Fn5630(m, hf)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hi {
		goto a0
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hj
	if hj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	hk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hk {
		goto a1
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hl
	if hl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a1:
	hm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hm {
		goto a2
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hn
	if hn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	if bv != 0 {
		goto dU
	}
	d = b
	e = g
	f = 1885
	goto a
dP:
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	nk = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[75])))
	if hd == c5 {
		goto dD
	}
	aB = hd
	bu = h
	he = b + 8
	hf = c5
	hg = -2147483647
	goto dS
dU:
	c6 = 0
	Fn5715(m, bv, c6, c6, c6)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bv)))
	if !(ho <= 1073741823) {
		d = b
		e = g
		f = 1885
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hp
	hq = 1885
	if hp == 0 {
		cq = b
		cr = g
		cs = hq
		ct = bv
		goto q
	}
	d = b
	e = g
	f = hq
	goto a
dF:
	nn = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[76])))
	no = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if hs == 0 {
		goto dV
	}
	np = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, ah, hr)
	a = m.M
	Z = np
dW:
	if Z != 0 {
		goto dX
	}
	bc = b
	bd = g
	be = 1890
	bf = ah
	goto p
dV:
	nq = m.Env.PyObject_GetAttr(m, ah, hr)
	a = m.M
	Z = nq
	goto dW
dX:
	ht = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ht {
		goto a3
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hu
	if hu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	nr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ns = m.G12
	if nr == ns {
		goto dY
	}
	bw = Z
	c9 = 0
	hz = -2147483647
	hA = b + 20
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	E = Fn5667(m, bw, hA, hz)
	a = m.M
	Fn5630(m, c9)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a4:
	if E != 0 {
		goto d0
	}
	d = b
	e = g
	f = 1890
	goto a
dY:
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hv {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hv + 1
d1:
	hw = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hw {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hw + 1
d2:
	hx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hx {
		goto a5
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hy
	if hy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a5:
	bw = c7
	c9 = c8
	hz = 2
	hA = b + 16
	goto dZ
d0:
	nt = m.G18
	if E == nt {
		goto a6
	}
	nu = m.G17
	if E == nu {
		goto a6
	}
	nv = m.G5
	if E != nv {
		goto d3
	}
a6:
	nw = m.G18
	hE = base.B2i32(E == nw)
	goto aP
d3:
	hD = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= hD {
		hE = hD
		goto aP
	}
	p = g
	q = 1890
	r = E
	goto b
dA:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[67])))
	aj = Fn5661(m, nU)
	a = m.M
	if aj != 0 {
		goto d4
	}
	d = b
	e = g
	f = 1896
	goto a
dB:
	nL = m.G1
	hX = 1895
	b4 = m.Env.PyObject_Repr(m, g)
	a = m.M
	if b4 == 0 {
		d = b
		e = g
		f = hX
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[69])))
	nN = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	nO = m.G27
	if nN == nO {
		a8 = b4
		goto d5
	}
	hY = Fn6003(m, b4, nM)
	a = m.M
	if hY == 0 {
		d = b
		e = g
		f = hX
		goto a
	}
	a8 = hY
d5:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[77])))
	bz = m.Env.PyUnicode_Concat(m, nQ, a8)
	a = m.M
	if bz != 0 {
		goto d6
	}
	ak = g
	al = 1895
	am = 0
	an = a8
	goto d
dC:
	nB = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[78])))
	nC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hI == 0 {
		goto d7
	}
	nD = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ai, hH)
	a = m.M
	F = nD
d8:
	nF = m.G5
	if F != 0 {
		goto d9
	}
	ak = nF
	al = 1894
	am = 0
	an = ai
	goto d
d7:
	nE = m.Env.PyObject_GetAttr(m, ai, hH)
	a = m.M
	F = nE
	goto d8
d9:
	hJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hJ {
		goto a7
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hK
	if hK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[79])))
	nI = m.G5
	bx = Fn5661(m, nH)
	a = m.M
	if bx == 0 {
		bc = b
		bd = nI
		be = 1894
		bf = F
		goto p
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nK = m.G12
	if nJ == nK {
		goto ea
	}
	dc = 0
	hP = b + 20
	hQ = -2147483647
	by = F
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	hR = Fn5667(m, by, hP, hQ)
	a = m.M
	Fn5630(m, dc)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hS {
		goto a8
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hT
	if hT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hU {
		goto a9
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hV
	if hV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a9:
	hW = m.G5
	if hR != 0 {
		J = b
		K = hW
		L = hR
		goto c
	}
	d = b
	e = hW
	f = 1894
	goto a
ea:
	da = *(*int32)(unsafe.Add(a, uint32(F)+8))
	db = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hL {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hL + 1
ec:
	hM = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hM {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hM + 1
ed:
	hN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hN {
		goto ba
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hO
	if hO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ba:
	dc = db
	hP = b + 16
	hQ = 2
	by = da
	goto eb
d6:
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hZ {
		goto bb
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h0
	if h0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
	nR = m.G15
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	bA = Fn5667(m, nS, b+20, -2147483647)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h1 {
		goto bc
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h2
	if h2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bc:
	h3 = 1895
	if bA == 0 {
		d = b
		e = g
		f = h3
		goto a
	}
	dd = 0
	Fn5715(m, bA, dd, dd, dd)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h4 {
		d = b
		e = g
		f = h3
		goto a
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h5
	h6 = 1895
	if h5 == 0 {
		cq = b
		cr = g
		cs = h6
		ct = bA
		goto q
	}
	d = b
	e = g
	f = h6
	goto a
d4:
	nV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[78])))
	nW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if h8 == 0 {
		goto ee
	}
	nX = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, aj, h7)
	a = m.M
	aa = nX
ef:
	if aa != 0 {
		goto eg
	}
	bc = b
	bd = g
	be = 1896
	bf = aj
	goto p
ee:
	nY = m.Env.PyObject_GetAttr(m, aj, h7)
	a = m.M
	aa = nY
	goto ef
eg:
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h9 {
		goto bd
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ia
	if ia != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bd:
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n0 = m.G12
	if nZ == n0 {
		goto eh
	}
	bB = aa
	dg = 0
	ig = -2147483647
	ih = b + 20
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	ii = Fn5667(m, bB, ih, ig)
	a = m.M
	Fn5630(m, dg)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ij {
		goto be
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ik
	if ik != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
be:
	if ii != 0 {
		cu = b
		cv = g
		cw = ii
		goto D
	}
	d = b
	e = g
	f = 1896
	goto a
eh:
	de = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ib {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ib + 1
ej:
	ic = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ic {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ic + 1
ek:
	id = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < id {
		goto bf
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ie
	if ie != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	bB = de
	dg = df
	ig = 2
	ih = b + 16
	goto ei
cc:
	oh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[80])))
	oi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if iP == 0 {
		goto el
	}
	oj = m.T0[iP].(func(*base.Module, int32, int32) int32)(m, c, iO)
	a = m.M
	u = oj
em:
	if u != 0 {
		goto en
	}
	d = b
	e = c
	f = 1875
	goto a
cd:
	dh = 1872
	ip = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[61])))
	ab = Fn5661(m, n4)
	a = m.M
	if ab == 0 {
		iq = 0
		aN = t
		aO = c
		aP = dh
		aQ = ip
		aR = iq
		aS = iq
		goto e
	}
	n5 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[54])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if is == 0 {
		goto eo
	}
	n7 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, c, ir)
	a = m.M
	a9 = n7
ep:
	if a9 != 0 {
		goto eq
	}
	aN = t
	aO = c
	aP = dh
	aQ = ip
	aR = ab
	aS = 0
	goto e
eo:
	n8 = m.Env.PyObject_GetAttr(m, c, ir)
	a = m.M
	a9 = n8
	goto ep
eq:
	n9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oa = m.G12
	if n9 == oa {
		goto er
	}
	ix = b + 20
	dk = 0
	bC = ab
	iy = -2147483647
es:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	bD = Fn5667(m, bC, ix, iy)
	a = m.M
	Fn5630(m, dk)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iz {
		goto bg
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iA
	if iA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bg:
	iB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iB {
		goto bh
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iC
	if iC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bh:
	if bD == 0 {
		aK = t
		aL = c
		aM = dh
		goto f
	}
	ob = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oc = m.G12
	if ob == oc {
		goto et
	}
	bE = t
	dn = 0
	iH = b + 20
	iI = -2147483647
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	G = Fn5667(m, bE, iH, iI)
	a = m.M
	Fn5630(m, dn)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bi:
	iL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iL {
		goto bj
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iM
	if iM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bj:
	if G != 0 {
		goto ev
	}
	d = b
	e = c
	f = 1872
	goto a
er:
	di = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < it {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = it + 1
ew:
	iu = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = iu + 1
ex:
	iv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iv {
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iw
	if iw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	ix = b + 16
	dk = dj
	bC = di
	iy = 2
	goto es
et:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iD {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD + 1
ey:
	iE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iE + 1
ez:
	iF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iF {
		goto bl
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iG
	if iG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	bE = dl
	dn = dm
	iH = b + 16
	iI = 2
	goto eu
ev:
	od = m.G18
	if G == od {
		goto bm
	}
	oe = m.G17
	if G == oe {
		goto bm
	}
	of = m.G5
	if G != of {
		goto eA
	}
bm:
	og = m.G18
	jJ = base.B2i32(G == og)
	goto O
eA:
	iN = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= iN {
		jJ = iN
		goto O
	}
	p = c
	q = 1872
	r = G
	goto b
el:
	ok = m.Env.PyObject_GetAttr(m, c, iO)
	a = m.M
	u = ok
	goto em
en:
	ol = m.G18
	if u == ol {
		goto bn
	}
	om = m.G17
	if u == om {
		goto bn
	}
	on = m.G5
	if u != on {
		goto eB
	}
bn:
	oo = m.G18
	iR = base.B2i32(u == oo)
eC:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iS {
		goto bo
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	if iT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	if iR == 0 {
		goto eD
	}
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[67])))
	ao = Fn5661(m, oq)
	a = m.M
	if ao != 0 {
		goto eE
	}
	d = b
	e = c
	f = 1876
	goto a
eB:
	iQ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= iQ {
		iR = iQ
		goto eC
	}
	p = c
	q = 1875
	r = u
	goto b
g:
	Fn5630(m, aG)
	a = m.M
	dz = v
	dA = c
	dB = 1876
	dC = aH
	dD = aI
	dE = aJ
	dF = H
	goto Q
bp:
	dy = 0
	aG = dy
	aH = bF
	aI = dy
	aJ = dy
	goto g
eD:
	jG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jG {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jG + 1
eF:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[56])))
	jI = m.Env.PyObject_VectorcallMethod(m, oY, b+16, int32(-2147483647), jH)
	a = m.M
	Fn5630(m, l0)
	a = m.M
	if jI != 0 {
		J = b
		K = c
		L = jI
		goto c
	}
	d = b
	e = c
	f = 1878
	goto a
eE:
	or = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[81])))
	os = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if iV == 0 {
		goto eG
	}
	ot = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, ao, iU)
	a = m.M
	H = ot
eH:
	if H != 0 {
		goto eI
	}
	aK = ao
	aL = c
	aM = 1876
	goto f
eG:
	ou = m.Env.PyObject_GetAttr(m, ao, iU)
	a = m.M
	H = ou
	goto eH
eI:
	iW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iW {
		goto bq
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iX
	if iX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	bF = 0
	v = m.Env.PyList_New(m, bF)
	a = m.M
	if v == bF {
		goto bp
	}
	ov = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[80])))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iZ == 0 {
		goto eJ
	}
	ox = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, c, iY)
	a = m.M
	n = ox
eK:
	if n == 0 {
		goto bp
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oz = m.G14
	if i0 == oz {
		goto eL
	}
	oA = m.G13
	if i0 != oA {
		goto eM
	}
eL:
	i1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if i1 <= 1073741823 {
		goto eN
	}
	b9 = 0
	i = n
	bG = 0
z:
	aC = b9
	aD = 0
eO:
	if bG != 0 {
		goto eP
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oE = m.G14
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oD != oE {
		goto eQ
	}
	if i7 <= aC {
		goto k
	}
	oF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(oF+aC<<2)))
	i8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if i8 < 1073741824 {
		ja = i8
		dr = dp
		goto br
	}
	ds = dp
bs:
	jr = aC + 1
	ap = ds
eR:
	if aD == 0 {
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < js {
		goto A
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jt
	if jt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	ju = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ju {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ju + 1
eS:
	oL = m.G8
	jv = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+52))
	jx = *(*int32)(unsafe.Add(a, uint32(jv)+56))
	if jx == 0 {
		goto bt
	}
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	if jy == 0 {
		goto bt
	}
	oM = m.G8
	oN = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, oM, ap)
	a = m.M
	aE = oN
bu:
	if aE != 0 {
		goto eT
	}
	aG = ap
	aH = l0
	aI = i
	aJ = 0
	goto g
eJ:
	oy = m.Env.PyObject_GetAttr(m, c, iY)
	a = m.M
	n = oy
	goto eK
bv:
	if 1073741823 < do {
		b9 = b6
		i = b7
		bG = b8
		goto z
	}
	i6 = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i6
	if i6 != 0 {
		b9 = b6
		i = b7
		bG = b8
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b9 = b6
	i = b7
	bG = b8
	goto z
eM:
	b5 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if b5 != 0 {
		goto eU
	}
	i4 = 0
	aG = i4
	aH = bF
	aI = i4
	aJ = n
	goto g
eN:
	i2 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = i2
	i3 = 0
	b6 = i3
	do = i2
	b7 = n
	b8 = i3
	goto bv
eU:
	oB = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(oB)+112))
	if i5 == 0 {
		aG = 0
		aH = bF
		aI = b5
		aJ = n
		goto g
	}
	oC = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = -1
	do = oC
	b7 = b5
	b8 = i5
	goto bv
eV:
	aG = ap
	aH = jD
	aI = i
	aJ = aF
	goto g
k:
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < je {
		goto bw
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	if jf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bw:
	Fn5630(m, aD)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oK = m.G12
	if oJ == oK {
		goto eW
	}
	dv = 0
	jk = -2147483647
	bH = H
	jl = b + 20
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	jm = Fn5667(m, bH, jl, jk)
	a = m.M
	Fn5630(m, dv)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto bx
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bx:
	jp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jp {
		goto by
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jq
	if jq != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
by:
	if jm != 0 {
		cu = b
		cv = c
		cw = jm
		goto D
	}
	d = b
	e = c
	f = 1876
	goto a
eP:
	jb = m.T0[bG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if jb != 0 {
		jr = aC
		ap = jb
		goto eR
	}
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto k
	}
	oG = m.G25
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = Fn5704(m, jc, oH)
	a = m.M
	if oI != 0 {
		goto eY
	}
	jd = 0
	aG = aD
	aH = jd
	aI = i
	aJ = jd
	goto g
br:
	*(*int32)(unsafe.Add(a, uint32(dr))) = ja + 1
	ds = dr
	goto bs
eQ:
	if i7 <= aC {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i+16+aC<<2)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i9 {
		ds = dq
		goto bs
	}
	ja = i9
	dr = dq
	goto br
eY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
eW:
	dt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	du = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jg + 1
eZ:
	jh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jh {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = jh + 1
e0:
	ji = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ji {
		goto bz
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jj
	if jj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bz:
	dv = du
	jk = 2
	bH = dt
	jl = b + 16
	goto eX
bt:
	if jw == 0 {
		goto e1
	}
	oO = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	if oO != 0 {
		oP = m.G8
		oQ = Fn5684(m, oP, ap)
		a = m.M
		aE = oQ
		goto bu
	}
e1:
	oR = m.G8
	oS = Fn5685(m, oR, ap)
	a = m.M
	aE = oS
	goto bu
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aF = m.Env.PyObject_VectorcallMethod(m, oU, b+16, int32(-2147483646), int32(0))
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bA:
	jB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jB {
		goto bB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jC
	if jC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bB:
	jD = 0
	if aF == 0 {
		aG = ap
		aH = jD
		aI = i
		aJ = 0
		goto g
	}
	oV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if oV <= dw {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dw + 1
	oW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(oW+dw<<2))) = aF
	ca = 0
B:
	if ca == 0 {
		aC = jr
		aD = ap
		goto eO
	}
	goto eV
e2:
	dx = m.Env.PyList_Append(m, v, aF)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jE {
		ca = dx
		goto B
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jF
	if jF != 0 {
		ca = dx
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ca = dx
	goto B
b6:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[67])))
	aq = Fn5661(m, o6)
	a = m.M
	if aq != 0 {
		goto e3
	}
	d = b
	e = c
	f = 1874
	goto a
b8:
	o2 = m.Env.PyObject_GetAttr(m, c, jN)
	a = m.M
	ba = o2
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	jP = m.Env.PyObject_VectorcallMethod(m, o4, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn5630(m, l0)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jQ {
		goto bC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jR
	if jR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bC:
	if jP != 0 {
		J = b
		K = c
		L = jP
		goto c
	}
	d = b
	e = c
	f = 1873
	goto a
e3:
	o7 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[78])))
	o8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if jT == 0 {
		goto e4
	}
	o9 = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aq, jS)
	a = m.M
	I = o9
e5:
	if I != 0 {
		goto e6
	}
	aK = aq
	aL = c
	aM = 1874
	goto f
e4:
	pa = m.Env.PyObject_GetAttr(m, aq, jS)
	a = m.M
	I = pa
	goto e5
e6:
	jU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jU {
		goto bD
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jV
	if jV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	pb = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[54])))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if jX == 0 {
		goto e7
	}
	pd = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, c, jW)
	a = m.M
	bb = pd
e8:
	if bb != 0 {
		goto b3
	}
	jY = 1874
	jZ = I
	goto N
e7:
	pe = m.Env.PyObject_GetAttr(m, c, jW)
	a = m.M
	bb = pe
	goto e8
b4:
	dI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < j1 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = j1 + 1
e9:
	j2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < j2 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = j2 + 1
fa:
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j3 {
		goto bE
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j4
	if j4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bE:
	dK = dJ
	j5 = b + 16
	bI = dI
	j6 = 2
	goto b5
b2:
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kd
	cb = 0
	if kd != 0 {
		aT = bJ
		aU = bK
		aV = cb
		aW = cb
		aX = bM
		aY = bN
		goto i
	}
	kj = cb
	kk = bJ
	kl = bK
	km = bL
	kn = cb
	ko = bM
	kp = bN
	goto bM
}
func Fn9787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eG, ka, b, eH, cH, eI, dr, eJ, ds, eK, dt, eL, kb, kc, du, eM int32
	var dv, eN, dw, eO, cI, kd, ke, kf, kg, kh, eP, eQ, dx, dy, ki, dz int32
	var dA, aQ, aR, kj, kk, kl, km, eR, eS, cJ, aS, eT, dB, eU, kn, eV int32
	var eW, bG, ko, dC, kp, eX, eY, eZ, e0, e1, e2, e3, d, e4, kq, e5 int32
	var kr, e6, ks, dD, kt, bH, e7, e8, ku, kv, kw, kx, ky, e9, U, kz int32
	var kA, dE, dF, fa, fb, fc, fd, bI, aT, fe, ff, g, fg, fh, fi, fj int32
	var fk, kB, kC, fl, kD, dG, kE, bJ, fm, fn, kF, kG, kH, kI, kJ, fo int32
	var V, kK, kL, dH, dI, fp, fq, fr, fs, bK, aU, ft, fu, aV, fv, fw int32
	var fx, fy, kM, kN, dJ, fz, dK, fA, fB, kO, fC, kP, fD, kQ, W, fE int32
	var cK, fF, ao, kR, fG, ah, kS, kT, kU, fH, fI, kV, dL, fJ, ai, fK int32
	var fL, fM, fN, kW, kX, kY, fO, fP, fQ, P, c, fR, fS, fT, fU, fV int32
	var kZ, k0, fW, fX, fY, fZ, cL, k1, f0, f1, dM, dN, f, cM, f2, k2 int32
	var e, cN, cO, ap, h, k3, k4, f3, k5, dO, f4, dP, f5, f6, dQ, dR int32
	var f7, f8, k6, k7, k8, k9, f9, ga, gb, gc, la, aq, gd, lb, X, ge int32
	var lc, ld, le, lf, lg, dS, gf, gg, gh, lh, gi, gj, li, lj, gk, dT int32
	var lk, gl, ll, lm, o, ln, dU, lo, gm, gn, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, ly, lz, cP, lA, gp, lB, dV, cQ, gq, Q, gr, lC, lD int32
	var gs, lE, lF, bL, ar, gt, gu, gv, lG, lH, bM, gw, gx, cR, lI, bN int32
	var gy, lJ, gz, lK, lL, bO, i, gA, gB, gC, lM, dW, lN, bP, gD, gE int32
	var lO, lP, lQ, lR, aj, lS, gF, ak, Y, lT, lU, dX, dY, gG, gH, gI int32
	var gJ, bQ, gK, aW, gL, as, gM, gN, gO, gP, lV, bR, dZ, at, gQ, lW int32
	var d0, lX, bS, gR, gS, lY, lZ, l4, l5, aX, l6, gT, aY, aZ, gU, gV int32
	var gW, gX, gY, l7, d1, l8, bT, gZ, g0, l9, ma, mb, mc, au, md, g1 int32
	var av, Z, me, mf, d2, d3, g2, g3, g4, g5, bU, a0, g6, g7, a1, g8 int32
	var g9, ha, hb, mg, al, mh, d4, cS, hc, hd, he, hf, l, j, n, hg int32
	var mi, mj, d5, k, hh, hi, aa, hj, hk, hl, mk, ml, mm, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, hm, b3, mn, mo, mp, mq, z, b4, hn, mr, d6 int32
	var ms, b5, ho, hp, mt, mu, mv, hq, ab, mw, hr, mx, hs, my, mz, p int32
	var aw, ht, hu, hv, mA, d7, mB, b6, hw, hx, mC, mD, mE, hy, ac, mF int32
	var hz, mG, hA, mH, mI, ad, hB, cT, hC, hD, mJ, mK, d8, d9, hE, hF int32
	var hG, hH, b7, a2, hI, hJ, ae, hK, hL, hM, hN, hO, mL, ea, mM, b8 int32
	var hP, hQ, mN, mO, mP, hR, af, mQ, hS, mR, hT, mS, mT, R, eb, ec int32
	var hU, hV, hW, b9, mU, mV, mW, mX, ca, mY, mZ, ed, ee, hX, hY, hZ int32
	var h0, a3, h1, cb, h2, S, h3, h4, h5, h6, h7, h8, cU, h9, ia, m0 int32
	var ef, m1, cc, ib, ic, m2, m3, m4, id, ag, m5, ie, m6, ig, m7, m8 int32
	var T, ih, eg, ii, ij, ik, m9, eh, na, cd, il, im, nb, nc, nd, in int32
	var ax, ne, nf, ei, ej, io, ip, iq, ir, ay, a4, is, it, ng, iu, nh int32
	var az, iv, a5, iw, ix, iy, iz, iA, iB, iC, iD, ek, iE, iF, iG, iH int32
	var ni, nj, el, em, iI, iJ, iK, iL, a6, cV, iM, iN, nk, aA, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, ce, i0, i1, i2, i3, i4 int32
	var en, cf, cg, ch, ci, i5, i6, i7, i8, i9, ja, jb, jc, cW, jd, je int32
	var jf, jg, jh, ji, jj, jk, jl, cj, cX, cY, a7, cZ, c0, c1, c2, c3 int32
	var jm, jn, c4, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, aB int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, am, bj, bk, bl, jo int32
	var jp, A, B, C, D, E, F, G, H, I, J, K, L, N, O, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, jq, jr, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, js, jt, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, bB, bC, bD, bE, bF, eA, eB, eC int32
	var eD, eE, eF, jH, q, r, s, t, u, v, w, x, y, jI, cx, cy int32
	var an, cz, cA, dj, cB, cC, cD, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, jU, jV, jW, dk, jX, jY, dl, jZ, j0, dm, j1, j2, cE, dn int32
	var nl, nm, nn, do, j3, j4, dp, j5, j6, dq, j7, j8, j9, cF, cG int32
	var no, np int64
	_, _, _ = kf, ko, nn
	eG = 0
	ka = m.G0
	b = ka - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eH = m.G1
	no = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = no
	np = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = np
	if l3 == eG {
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH < 0 {
		goto h
	}
	if cH == 0 {
		goto P
	}
	eI = l1 + l2<<2
	switch l2 {
	case 0:
		goto bl
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cI + 27538
	kd = m.G15
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, cI+124398, b)
	a = m.M
i:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dp == 0 {
		goto q
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j5 {
		goto q
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = j6
	if j6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
q:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dq == 0 {
		goto r
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j7 {
		goto r
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = j8
	if j8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
r:
	j9 = m.G1
	Fn9626(m, j9+107491, 1698, j9+2429)
	a = m.M
	cF = b
	cG = 0
j:
	m.G0 = cF + 112
	return cG
h:
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if do == 0 {
		goto i
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j3 {
		goto i
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = j4
	if j4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dn + 27538
	nl = m.G15
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, dn+124398, b+32)
	a = m.M
	goto h
bo:
	cE = aR + 2
	goto d
bp:
	cE = aR + 3
	goto d
bq:
	cE = l2 + dy
	goto d
k:
	eS = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[84])))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[85])))
	if eU < 1 {
		goto S
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	if kn != 12 {
		goto S
	}
	eV = m.G1
	eW = eU + -1
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[85]))) = eW
	bG = *(*int32)(unsafe.Add(a, uint32(eV+1039268+eW<<2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bG))) = 0
	ko = m.Env.PyObject_Init(m, bG, cJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, bG)
	a = m.M
	d = bG
br:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dB
	e4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < e4 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = e4 + 1
bs:
	kq = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < e5 {
		goto bt
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = e5 + 1
bt:
	e6 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[87])))
	dD = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[88])))
	kt = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dD, kt)
	a = m.M
	if bH == 0 {
		goto bu
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e7 {
		U = bH
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e7 + 1
	U = bH
T:
	kz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kA = m.G12
	if kz == kA {
		goto bv
	}
	bI = U
	aT = 0
	fe = b + 84
	ff = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	g = Fn9612(m, bI, fe, ff)
	a = m.M
	if aT == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	fi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	fk = 0
	kB = m.G5
	if g != 0 {
		goto bx
	}
	bB = d
	bC = kB
	bD = 1702
	bE = 0
	bF = fk
e:
	eA = 0
	eB = bB
	eC = bC
	eD = bD
	eE = bE
	eF = bF
V:
	jH = 0
	q = eA
	r = jH
	s = b
	t = jH
	u = eB
	v = eC
	w = eD
	x = eE
	y = eF
a:
	jI = m.G1
	Fn9626(m, jI+107491, w, jI+2429)
	a = m.M
	cx = q
	cy = r
	an = s
	cz = t
	cA = 0
	dj = u
	cB = v
	cC = x
	cD = y
by:
	if cB == 0 {
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jJ {
		goto t
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jK
	if jK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
t:
	if cC == 0 {
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jL {
		goto u
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jM
	if jM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
u:
	if cD == 0 {
		goto v
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jN {
		goto v
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jO
	if jO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
v:
	if cx == 0 {
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jP {
		goto w
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jQ
	if jQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
w:
	if cy == 0 {
		goto x
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jR {
		goto x
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jS
	if jS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
x:
	if cz == 0 {
		goto y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jT {
		goto y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jU
	if jU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	jV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jV {
		goto W
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jW
	if jW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
W:
	dk = *(*int32)(unsafe.Add(a, uint32(an)+64))
	if dk == 0 {
		goto z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jX {
		goto z
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jY
	if jY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(an)+68))
	if dl == 0 {
		goto A
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jZ {
		goto A
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j0
	if j0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	dm = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if dm == 0 {
		cF = an
		cG = cA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j1 {
		cF = an
		cG = cA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j2
	if j2 != 0 {
		cF = an
		cG = cA
		goto j
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	cF = an
	cG = cA
	goto j
X:
	eP = 3
	eQ = l2 & eP
	if eQ == eP {
		dA = l2
		goto bz
	}
	dx = b + 64 + l2<<2
	dy = 0
bA:
	ki = *(*int32)(unsafe.Add(a, uint32(dx)))
	if ki == 0 {
		goto bq
	}
	dz = dy + 1
	if eQ^dz != 3 {
		dx = dx + 4
		dy = dz
		goto bA
	}
	dA = l2 + dz
bz:
	if uint32(l2) < 3 {
		goto k
	}
	aQ = b + 64 + dA<<2
	aR = dA
bB:
	kj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kj == 0 {
		cE = aR
		goto d
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kk != 0 {
		goto bC
	}
	cE = aR + 1
	goto d
bl:
	kg = m.G1
	kh = Fn9730(m, l3, eI, b+80, b+64, l2, cH, kg+109564)
	a = m.M
	if kh < 0 {
		goto h
	}
	goto X
P:
	if l2 != 3 {
		goto bn
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	eM = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eN {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eN + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	goto k
Q:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eL + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dt
	kb = m.G1
	kc = Fn9730(m, l3, eI, b+80, b+64, l2, cH, kb+109564)
	a = m.M
	if kc < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto X
R:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	goto Q
bm:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eJ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eJ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	goto R
bC:
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if kl == 0 {
		goto bo
	}
	km = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if km == 0 {
		goto bp
	}
	eR = aR + 4
	if eR != 3 {
		aQ = aQ + 16
		aR = eR
		goto bB
	}
	goto k
S:
	dC = 0
	kp = *(*int32)(unsafe.Add(a, uint32(cJ)+152))
	eX = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, cJ, dC)
	a = m.M
	if eX != 0 {
		d = eX
		goto br
	}
	eY = 1698
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if !(e0 <= 1073741823) {
		e1 = 0
		bB = eZ
		bC = dC
		bD = eY
		bE = e1
		bF = e1
		goto e
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e0 + 1
	e3 = 0
	bB = e2
	bC = dC
	bD = eY
	bE = e3
	bF = e3
	goto e
Y:
	jG = 0
	bB = d
	bC = jF
	bD = 1702
	bE = jG
	bF = jG
	goto e
bu:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto bJ
	}
	ku = m.G22
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.G5
	kx = m.Env.PyErr_GivenExceptionMatches(m, e8, kv)
	a = m.M
	if kx == 0 {
		jF = kw
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ky = m.G5
	e9 = Fn9629(m, dD)
	a = m.M
	if e9 == 0 {
		jF = ky
		goto Y
	}
	U = e9
	goto T
bv:
	dE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fa {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = fa + 1
bK:
	fb = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fb + 1
bL:
	fc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fc {
		goto Z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fd
	if fd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	bI = dE
	aT = dF
	fe = b + 80
	ff = 2
	goto bw
bx:
	kC = m.G5
	if g == kC {
		goto bM
	}
	fl = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[87])))
	dG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[89])))
	kE = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, kD, dG, kE)
	a = m.M
	if bJ == 0 {
		goto bN
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fm {
		V = bJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fm + 1
	V = bJ
aa:
	kK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kL = m.G12
	if kK == kL {
		goto bO
	}
	bK = V
	aU = 0
	ft = b + 84
	fu = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	aV = Fn9612(m, bK, ft, fu)
	a = m.M
	if aU == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		goto B
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	fx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	kM = m.G5
	if aV != 0 {
		goto bQ
	}
	bB = d
	bC = kM
	bD = 1704
	bE = g
	bF = 0
	goto e
ac:
	bB = d
	bC = jE
	bD = 1704
	bE = g
	bF = fk
	goto e
l:
	if aP == 0 {
		goto C
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ju {
		goto C
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jv
	if jv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	if aO == 0 {
		goto D
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jw {
		goto D
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aH == 0 {
		goto E
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto E
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
E:
	if aN == 0 {
		goto F
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jA {
		goto F
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jB
	if jB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aM == 0 {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jC {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jD
	if jD != 0 {
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aI
		w = aJ
		x = aK
		y = aL
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = aC
	r = aD
	s = aE
	t = aF
	u = aG
	v = aI
	w = aJ
	x = aK
	y = aL
	goto a
m:
	js = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < js {
		aC = bm
		aD = bn
		aE = bp
		aF = bq
		aG = br
		aH = bs
		aI = bt
		aJ = bu
		aK = bv
		aL = bw
		aM = bx
		aN = by
		aO = bz
		aP = bA
		goto l
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jt
	if jt != 0 {
		aC = bm
		aD = bn
		aE = bp
		aF = bq
		aG = br
		aH = bs
		aI = bt
		aJ = bu
		aK = bv
		aL = bw
		aM = bx
		aN = by
		aO = bz
		aP = bA
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aC = bm
	aD = bn
	aE = bp
	aF = bq
	aG = br
	aH = bs
	aI = bt
	aJ = bu
	aK = bv
	aL = bw
	aM = bx
	aN = by
	aO = bz
	aP = bA
	goto l
n:
	if cm == 0 {
		aC = ck
		aD = cl
		aE = b
		aF = cn
		aG = d
		aH = co
		aI = cp
		aJ = cq
		aK = cr
		aL = cs
		aM = ct
		aN = cu
		aO = cv
		aP = cw
		goto l
	}
	bm = ck
	bn = cl
	bo = cm
	bp = b
	bq = cn
	br = d
	bs = co
	bt = cp
	bu = cq
	bv = cr
	bw = cs
	bx = ct
	by = cu
	bz = cv
	bA = cw
	goto m
ad:
	jq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jq {
		ck = c5
		cl = c6
		cm = c7
		cn = c9
		co = da
		cp = db
		cq = dc
		cr = dd
		cs = de
		ct = df
		cu = dg
		cv = dh
		cw = di
		goto n
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jr
	if jr != 0 {
		ck = c5
		cl = c6
		cm = c7
		cn = c9
		co = da
		cp = db
		cq = dc
		cr = dd
		cs = de
		ct = df
		cu = dg
		cv = dh
		cw = di
		goto n
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ck = c5
	cl = c6
	cm = c7
	cn = c9
	co = da
	cp = db
	cq = dc
	cr = dd
	cs = de
	ct = df
	cu = dg
	cv = dh
	cw = di
	goto n
b:
	if D == 0 {
		ck = A
		cl = B
		cm = C
		cn = E
		co = F
		cp = G
		cq = H
		cr = I
		cs = J
		ct = K
		cu = L
		cv = N
		cw = O
		goto n
	}
	c5 = A
	c6 = B
	c7 = C
	c8 = D
	c9 = E
	da = F
	db = G
	dc = H
	dd = I
	de = J
	df = K
	dg = L
	dh = N
	di = O
	goto ad
c:
	jo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jo {
		goto ae
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jp
	if jp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	A = a8
	B = a9
	C = ba
	D = bb
	E = bc
	F = be
	G = bf
	H = bg
	I = bh
	J = bi
	K = bj
	L = bk
	N = bd
	O = bl
	goto b
af:
	aB = 0
	if ey == aB {
		A = eo
		B = ep
		C = eq
		D = er
		E = es
		F = et
		G = eu
		H = ev
		I = ew
		J = ex
		K = aB
		L = ez
		N = aB
		O = aB
		goto b
	}
	a8 = eo
	a9 = ep
	ba = eq
	bb = er
	bc = es
	bd = aB
	be = et
	bf = eu
	bg = ev
	bh = ew
	bi = ex
	am = ey
	bj = aB
	bk = ez
	bl = aB
	goto c
o:
	jm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jm {
		goto ag
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jn
	if jn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	c4 = 0
	eo = cZ
	ep = 0
	eq = c4
	er = cY
	es = c4
	et = c4
	eu = cX
	ev = c0
	ew = c1
	ex = c2
	ey = c3
	ez = c4
	goto af
ah:
	cj = 0
	c5 = jd
	c6 = je
	c7 = jf
	c8 = jg
	c9 = jh
	da = cj
	db = ji
	dc = jj
	dd = jk
	de = jl
	df = cj
	dg = cj
	dh = cj
	di = cj
	goto ad
bR:
	hm = 0
	b3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[90])))
	mo = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[91])))
	mp = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[87])))
	mq = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[92])))
	z = Fn9616(m, b3+911500, hm, mn, d, mo, mp, mq)
	a = m.M
	if z != 0 {
		goto bS
	}
	jd = l
	je = k
	jf = hm
	jg = aa
	jh = 0
	ji = j
	jj = hk
	jk = g
	jl = n
	goto ah
f:
	jd = bV
	je = bW
	jf = 0
	jg = bX
	jh = bY
	ji = bZ
	jj = b0
	jk = b1
	jl = b2
	goto ah
ai:
	hg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hg + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	d5 = 0
	k = m.Env.PyObject_VectorcallMethod(m, mj, b+80, int32(-2147483646), d5)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hh {
		goto aj
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hi
	if hi != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	if k != 0 {
		goto bU
	}
	q = l
	r = 0
	s = b
	t = d5
	u = d
	v = j
	w = 1717
	x = g
	y = n
	goto a
bM:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fE {
		ao = W
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fE + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fF {
		ao = cK
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fF + 1
	ao = cK
ak:
	kR = m.G5
	fG = 0
	ah = m.Env.PyList_New(m, fG)
	a = m.M
	if ah != 0 {
		goto bV
	}
	dL = kR
	fJ = 0
bW:
	cX = dL
	cY = fJ
	a7 = ao
	cZ = fG
	c0 = 1707
	c1 = dL
	c2 = 0
	c3 = W
	goto o
bN:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bX
	}
	kF = m.G22
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.G5
	kI = m.Env.PyErr_GivenExceptionMatches(m, fn, kG)
	a = m.M
	if kI == 0 {
		jE = kH
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	kJ = m.G5
	fo = Fn9629(m, dG)
	a = m.M
	if fo == 0 {
		jE = kJ
		goto ac
	}
	V = fo
	goto aa
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < fp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = fp + 1
bY:
	fq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < fq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = fq + 1
bZ:
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	bK = dH
	aU = dI
	ft = b + 80
	fu = 2
	goto bP
bQ:
	kN = m.G5
	dJ = 0
	fz = Fn9623(m, aV, dJ, dJ)
	a = m.M
	if fz == 0 {
		dK = 0
		cX = kN
		cY = dJ
		a7 = aV
		cZ = dK
		c0 = 1704
		c1 = g
		c2 = dK
		c3 = dK
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fA {
		goto am
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB
	if fB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	kO = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < fC {
		goto an
	}
	kP = m.G5
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = fD
	if fD != 0 {
		goto an
	}
	kQ = m.G5
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
an:
	l = 0
	j = fz
	n = 0
	goto ai
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fK {
		goto ap
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fL
	if fL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	fM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fM {
		goto aq
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fN
	if fN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[94])))
	kY = m.Env.PyObject_GetOptionalAttr(m, W, kX, b+80)
	a = m.M
	if kY != 0 {
		goto b0
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fO {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fO + 1
b1:
	c = ai
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto ar
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	fT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fT {
		goto as
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fU
	if fU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G14
	if fV == kZ {
		goto b3
	}
	k0 = m.G13
	if fV != k0 {
		goto b4
	}
b3:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		dN = fW
		f = c
		cM = fW
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fX + 1
	fY = 0
	dN = fY
	f = c
	cM = fY
at:
	f2 = b + 84
	k2 = m.G5
	e = k2
	cN = dN
	cO = 0
G:
	ap = cN
	h = cO
b5:
	if cM != 0 {
		goto b6
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k4 = m.G14
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k3 != k4 {
		goto b7
	}
	if f3 <= ap {
		goto p
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(k5+ap<<2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if f4 < 1073741824 {
		f6 = f4
		dQ = dO
		goto au
	}
	dR = dO
av:
	bO = ap + 1
	i = dR
b8:
	if h == 0 {
		goto H
	}
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gA {
		goto H
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gB
	if gB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	gC = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	dW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[88])))
	lN = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, lM, dW, lN)
	a = m.M
	if bP == 0 {
		goto b9
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gD {
		Y = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gD + 1
	Y = bP
aw:
	lT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lU = m.G12
	if lT == lU {
		goto ca
	}
	bQ = Y
	gK = -2147483647
	aW = 0
	gL = f2
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	as = Fn9612(m, bQ, gL, gK)
	a = m.M
	if aW == 0 {
		goto I
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gN
	if gN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	gO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gO {
		goto ax
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gP
	if gP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ax:
	lV = m.G5
	bR = 0
	dZ = 1709
	if as != 0 {
		goto cc
	}
	at = 0
	A = i
	B = at
	C = at
	D = f
	E = at
	F = at
	G = e
	H = dZ
	I = lV
	J = c
	K = bR
	L = at
	N = at
	O = at
	goto b
bV:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[95])))
	kU = m.Env.PyObject_GetOptionalAttr(m, ao, kT, b+80)
	a = m.M
	if kU != 0 {
		goto cd
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fH + 1
ce:
	ai = ah
	goto ao
cd:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kV = m.G5
	if fI != 0 {
		ai = fI
		goto ao
	}
	dL = kV
	fJ = ah
	goto bW
b0:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fQ = m.G5
	if fP != 0 {
		c = fP
		goto b2
	}
	P = 0
	a8 = P
	a9 = P
	ba = ai
	bb = P
	bc = P
	bd = P
	be = P
	bf = fQ
	bg = 1707
	bh = fQ
	bi = P
	am = W
	bj = P
	bk = P
	bl = P
	goto c
b4:
	fZ = m.G5
	cL = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cL == 0 {
		eA = 0
		eB = d
		eC = fZ
		eD = 1708
		eE = fZ
		eF = c
		goto V
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	f1 = m.G5
	if f0 != 0 {
		dN = -1
		f = cL
		cM = f0
		goto at
	}
	dM = 0
	bV = dM
	bW = dM
	bX = cL
	bY = dM
	bZ = f1
	b0 = 1708
	b1 = f1
	b2 = c
	goto f
cf:
	gY = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[87])))
	d1 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[89])))
	l8 = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, l7, d1, l8)
	a = m.M
	if bT == 0 {
		goto cg
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gZ {
		Z = bT
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gZ + 1
	Z = bT
ay:
	me = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mf = m.G12
	if me == mf {
		goto ch
	}
	bU = Z
	a0 = 0
	g6 = -2147483647
	g7 = f2
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	a1 = Fn9612(m, bU, g7, g6)
	a = m.M
	if a0 == 0 {
		goto J
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g8 {
		goto J
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g9
	if g9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	ha = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ha {
		goto az
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hb
	if hb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
az:
	mg = m.G5
	if a1 != 0 {
		goto cj
	}
	al = 0
	A = i
	B = al
	C = al
	D = f
	E = al
	F = al
	G = e
	H = 1710
	I = mg
	J = c
	K = al
	L = al
	N = al
	O = al
	goto b
p:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ga {
		goto aA
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	if gb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	gc = 0
	la = m.G5
	aq = m.Env.PyList_New(m, gc)
	a = m.M
	if aq != 0 {
		goto ck
	}
	q = h
	r = gc
	s = b
	t = 0
	u = d
	v = e
	w = 1711
	x = la
	y = c
	goto a
b6:
	f7 = m.T0[cM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if f7 != 0 {
		bO = ap
		i = f7
		goto b8
	}
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto p
	}
	k6 = m.G25
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.G5
	k9 = Fn9656(m, f8, k7)
	a = m.M
	if k9 != 0 {
		goto cl
	}
	f9 = 0
	bV = h
	bW = f9
	bX = f
	bY = f9
	bZ = e
	b0 = 1708
	b1 = k8
	b2 = c
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = f6 + 1
	dR = dQ
	goto av
b7:
	if f3 <= ap {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f+16+ap<<2)))
	f5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < f5 {
		dR = dP
		goto av
	}
	f6 = f5
	dQ = dP
	goto au
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ck:
	gd = 1711
	lb = m.G5
	X = m.Env.PyObject_RichCompare(m, c, aq, int32(2))
	a = m.M
	if X == 0 {
		ge = 0
		bV = h
		bW = ge
		bX = aq
		bY = ge
		bZ = e
		b0 = gd
		b1 = lb
		b2 = c
		goto f
	}
	lc = m.G18
	if X == lc {
		goto aB
	}
	ld = m.G17
	if X == ld {
		goto aB
	}
	le = m.G5
	if X != le {
		goto cm
	}
aB:
	lf = m.G18
	dS = base.B2i32(X == lf)
cn:
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto aC
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gg
	if gg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	gh = 0
	lh = m.G5
	if gh <= dS {
		goto co
	}
	bV = h
	bW = gh
	bX = aq
	bY = 0
	bZ = e
	b0 = gd
	b1 = lh
	b2 = c
	goto f
cm:
	lg = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dS = lg
	goto cn
co:
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto aD
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gj
	if gj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	if dS != 0 {
		goto cp
	}
	li = m.G5
	if e != li {
		l = h
		j = e
		n = c
		goto ai
	}
cp:
	lj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[96])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gl == 0 {
		goto cq
	}
	ll = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, dT, gk)
	a = m.M
	o = ll
cr:
	ln = m.G5
	if o != 0 {
		goto cs
	}
	eA = h
	eB = d
	eC = e
	eD = 1713
	eE = ln
	eF = c
	goto V
cq:
	lm = m.Env.PyObject_GetAttr(m, dT, gk)
	a = m.M
	o = lm
	goto cr
cs:
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G27
	if dU != lo {
		goto ct
	}
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if gm <= 1073741823 {
		goto cu
	}
	Q = o
K:
	gr = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	gs = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lF = m.G5
	bL = Fn9751(m, b+80, 3, lE+96, gs<<25>>31+int32(uint32(gs)>>2)&7)
	a = m.M
	if bL != 0 {
		goto cv
	}
	ar = 0
	bm = h
	bn = ar
	bo = Q
	bp = b
	bq = ar
	br = d
	bs = ar
	bt = e
	bu = 1713
	bv = lF
	bw = c
	bx = ar
	by = ar
	bz = ar
	bA = ar
	goto m
aE:
	if 1073741823 < dV {
		Q = cQ
		goto K
	}
	gq = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gq
	if gq != 0 {
		Q = cQ
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Q = cQ
	goto K
ct:
	lp = m.G26
	if dU != lp {
		goto cw
	}
	lq = m.G26
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+44))
	ls = m.T0[lr].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cP = ls
aF:
	lA = m.G5
	if cP != 0 {
		goto cx
	}
	gp = 0
	cX = e
	cY = gp
	a7 = o
	cZ = h
	c0 = 1713
	c1 = lA
	c2 = c
	c3 = gp
	goto o
cu:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gn
	dV = gn
	cQ = o
	goto aE
cw:
	lt = m.G10
	if dU == lt {
		lu = m.G10
		lv = *(*int32)(unsafe.Add(a, uint32(lu)+44))
		lw = m.T0[lv].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cP = lw
		goto aF
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[99])))
	lz = m.Env.PyObject_Format(m, o, ly)
	a = m.M
	cP = lz
	goto aF
cx:
	lB = *(*int32)(unsafe.Add(a, uint32(o)))
	dV = lB
	cQ = cP
	goto aE
cv:
	gt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gt {
		goto aG
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gu
	if gu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	bM = Fn9612(m, lH, b+108, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gw {
		goto aH
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gx
	if gx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	cR = 1712
	lI = m.G5
	if bM == 0 {
		q = h
		r = gv
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lI
		y = c
		goto a
	}
	bN = 0
	Fn9667(m, bM, bN, bN)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(bM)))
	lJ = m.G5
	if !(gy <= 1073741823) {
		q = h
		r = bN
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lJ
		y = c
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gz
	lK = m.G5
	if gz != 0 {
		q = h
		r = bN
		s = b
		t = 0
		u = d
		v = e
		w = cR
		x = lK
		y = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	lL = m.G5
	q = h
	r = bN
	s = b
	t = 0
	u = d
	v = e
	w = cR
	x = lL
	y = c
	goto a
b9:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto aI
	}
	lO = m.G22
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.G5
	lR = m.Env.PyErr_GivenExceptionMatches(m, gE, lP)
	a = m.M
	if lR != 0 {
		goto cy
	}
	aj = 0
	A = i
	B = aj
	C = aj
	D = f
	E = aj
	F = aj
	G = e
	H = 1709
	I = lQ
	J = c
	K = aj
	L = aj
	N = aj
	O = aj
	goto b
aI:
	lS = m.G5
	gF = Fn9629(m, dW)
	a = m.M
	if gF != 0 {
		Y = gF
		goto aw
	}
	ak = 0
	A = i
	B = ak
	C = ak
	D = f
	E = ak
	F = ak
	G = e
	H = 1709
	I = lS
	J = c
	K = ak
	L = ak
	N = ak
	O = ak
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gG + 1
cz:
	gH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gH {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gH + 1
cA:
	gI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gI {
		goto aJ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gJ
	if gJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	bQ = dX
	gK = 2
	aW = dY
	gL = b + 80
	goto cb
cc:
	gQ = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[87])))
	d0 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[100])))
	lX = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d0, lX)
	a = m.M
	if bS == 0 {
		goto cB
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gR {
		aZ = bS
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gR + 1
	aZ = bS
aK:
	gU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gU {
		goto aL
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gV
	if gV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto aM
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aM:
	if as != aZ {
		ap = bO
		h = i
		goto b5
	}
	goto cf
cB:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto aN
	}
	lY = m.G22
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.G5
	l5 = m.Env.PyErr_GivenExceptionMatches(m, gS, lZ)
	a = m.M
	if l5 != 0 {
		goto cC
	}
	aX = 0
	A = i
	B = aX
	C = as
	D = f
	E = aX
	F = aX
	G = e
	H = dZ
	I = l4
	J = c
	K = bR
	L = aX
	N = aX
	O = aX
	goto b
aN:
	l6 = m.G5
	gT = Fn9629(m, d0)
	a = m.M
	if gT != 0 {
		aZ = gT
		goto aK
	}
	aY = 0
	A = i
	B = aY
	C = as
	D = f
	E = aY
	F = aY
	G = e
	H = dZ
	I = l6
	J = c
	K = bR
	L = aY
	N = aY
	O = aY
	goto b
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cg:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto aO
	}
	l9 = m.G22
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.G5
	mc = m.Env.PyErr_GivenExceptionMatches(m, g0, ma)
	a = m.M
	if mc != 0 {
		goto cD
	}
	au = 0
	A = i
	B = au
	C = au
	D = f
	E = au
	F = au
	G = e
	H = 1710
	I = mb
	J = c
	K = bR
	L = au
	N = au
	O = au
	goto b
aO:
	md = m.G5
	g1 = Fn9629(m, d1)
	a = m.M
	if g1 != 0 {
		Z = g1
		goto ay
	}
	av = 0
	A = i
	B = av
	C = av
	D = f
	E = av
	F = av
	G = e
	H = 1710
	I = md
	J = c
	K = bR
	L = av
	N = av
	O = av
	goto b
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
ch:
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < g2 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = g2 + 1
cE:
	g3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < g3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = g3 + 1
cF:
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g4 {
		goto aP
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g5
	if g5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	bU = d2
	a0 = d3
	g6 = 2
	g7 = b + 80
	goto ci
cj:
	mh = m.G5
	d4 = 0
	cS = Fn9623(m, a1, d4, d4)
	a = m.M
	if cS == 0 {
		cX = e
		cY = f
		a7 = a1
		cZ = i
		c0 = 1710
		c1 = mh
		c2 = c
		c3 = d4
		goto o
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hc {
		goto aQ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hd
	if hd != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < he {
		e = cS
		cN = bO
		cO = i
		goto G
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hf
	if hf != 0 {
		e = cS
		cN = bO
		cO = i
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = cS
	cN = bO
	cO = i
	goto G
bU:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		q = l
		r = k
		s = b
		t = d5
		u = d
		v = j
		w = 1719
		x = g
		y = n
		goto a
	}
	hj = 0
	hk = 1719
	hl = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[101])))
	ml = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[102])))
	mm = m.Env.PyDict_SetItem(m, aa, mk, ml)
	a = m.M
	if hj <= mm {
		goto bR
	}
	bV = l
	bW = k
	bX = aa
	bY = hj
	bZ = j
	b0 = hk
	b1 = g
	b2 = n
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = aa
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
	if b4 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	hn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[87])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[103])))
	ms = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, d6, ms)
	a = m.M
	if b5 == 0 {
		goto cG
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ho {
		ab = b5
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ho + 1
	ab = b5
aR:
	mw = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[104])))
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if hs == 0 {
		goto cH
	}
	my = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, ab, hr)
	a = m.M
	p = my
cI:
	if p != 0 {
		goto cJ
	}
	aw = 0
	a8 = l
	a9 = k
	ba = aw
	bb = aw
	bc = z
	bd = aw
	be = aw
	bf = j
	bg = 1725
	bh = g
	bi = n
	am = ab
	bj = aw
	bk = aw
	bl = aw
	goto c
cG:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto aS
	}
	mt = m.G22
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, hp, mu)
	a = m.M
	if mv != 0 {
		goto cK
	}
	q = l
	r = k
	s = b
	t = z
	u = d
	v = j
	w = 1725
	x = g
	y = n
	goto a
aS:
	hq = Fn9629(m, d6)
	a = m.M
	if hq != 0 {
		ab = hq
		goto aR
	}
	q = l
	r = k
	s = b
	t = z
	u = d
	v = j
	w = 1725
	x = g
	y = n
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cH:
	mz = m.Env.PyObject_GetAttr(m, ab, hr)
	a = m.M
	p = mz
	goto cI
cJ:
	ht = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ht {
		goto aT
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hu
	if hu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	hv = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[87])))
	d7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[103])))
	mB = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, mA, d7, mB)
	a = m.M
	if b6 == 0 {
		goto cL
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hw {
		ac = b6
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hw + 1
	ac = b6
aU:
	mF = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[105])))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hA == 0 {
		goto cM
	}
	mH = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, ac, hz)
	a = m.M
	ad = mH
cN:
	hB = 1726
	if ad != 0 {
		goto cO
	}
	cT = 0
	bm = l
	bn = k
	bo = p
	bp = b
	bq = z
	br = d
	bs = cT
	bt = j
	bu = hB
	bv = g
	bw = n
	bx = cT
	by = cT
	bz = ac
	bA = cT
	goto m
aV:
	cW = 0
	bm = l
	bn = k
	bo = p
	bp = b
	bq = z
	br = d
	bs = cW
	bt = j
	bu = jb
	bv = g
	bw = n
	bx = jc
	by = cW
	bz = cW
	bA = cW
	goto m
aW:
	jb = 1726
	jc = 0
	goto aV
cL:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto cP
	}
	mC = m.G22
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, hx, mD)
	a = m.M
	if mE == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	hy = Fn9629(m, d7)
	a = m.M
	if hy == 0 {
		goto aW
	}
	ac = hy
	goto aU
cM:
	mI = m.Env.PyObject_GetAttr(m, ac, hz)
	a = m.M
	ad = mI
	goto cN
cO:
	hC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hC {
		goto aX
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hD
	if hD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aX:
	mJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mK = m.G12
	if mJ == mK {
		goto cQ
	}
	b7 = ad
	a2 = 0
	hI = b + 84
	hJ = -2147483646
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	ae = Fn9612(m, b7, hI, hJ)
	a = m.M
	if a2 == 0 {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hK {
		goto M
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hL
	if hL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	hM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hM {
		goto aY
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hN
	if hN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	if ae != 0 {
		goto cS
	}
	jb = hB
	jc = 0
	goto aV
cQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hE {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hE + 1
cT:
	hF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hF + 1
cU:
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto aZ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hH
	if hH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	b7 = d8
	a2 = d9
	hI = b + 80
	hJ = 3
	goto cR
cS:
	hO = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[87])))
	ea = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[103])))
	mM = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, mL, ea, mM)
	a = m.M
	if b8 == 0 {
		goto cV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hP {
		af = b8
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hP + 1
	af = b8
a0:
	mQ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[106])))
	mR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hT == 0 {
		goto cW
	}
	mS = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, af, hS)
	a = m.M
	R = mS
cX:
	eb = 1730
	if R != 0 {
		goto cY
	}
	ec = 0
	i5 = af
	i6 = ec
	i7 = eb
	i8 = ec
	i9 = ec
cZ:
	ja = 0
	a8 = l
	a9 = k
	ba = p
	bb = ja
	bc = z
	bd = i5
	be = i6
	bf = j
	bg = i7
	bh = g
	bi = n
	am = ae
	bj = i8
	bk = i9
	bl = ja
	goto c
g:
	i5 = 0
	i6 = cf
	i7 = cg
	i8 = ch
	i9 = ci
	goto cZ
a1:
	en = 0
	cf = en
	cg = 1730
	ch = en
	ci = en
	goto g
cV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto c0
	}
	mN = m.G22
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, hQ, mO)
	a = m.M
	if mP == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	hR = Fn9629(m, ea)
	a = m.M
	if hR == 0 {
		goto a1
	}
	af = hR
	goto a0
cW:
	mT = m.Env.PyObject_GetAttr(m, af, hS)
	a = m.M
	R = mT
	goto cX
cY:
	hU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	hW = 0
	b9 = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[107])))
	mV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[91])))
	mW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	mX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[108])))
	ca = Fn9616(m, b9+911516, hW, mU, d, mV, mW, mX)
	a = m.M
	if ca == 0 {
		cf = 0
		cg = eb
		ch = hW
		ci = R
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mZ = m.G12
	if mY == mZ {
		goto c1
	}
	a3 = 0
	h1 = b + 84
	cb = R
	h2 = -2147483646
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	S = Fn9612(m, cb, h1, h2)
	a = m.M
	if a3 == 0 {
		goto N
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h3 {
		goto N
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h4
	if h4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
N:
	h5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h5 {
		goto a3
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h6
	if h6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
a3:
	h7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h7 {
		goto a4
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h8
	if h8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a4:
	cU = 0
	if S != 0 {
		goto c3
	}
	h9 = 0
	cf = h9
	cg = eb
	ch = h9
	ci = cU
	goto g
c1:
	ed = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < hX {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = hX + 1
c4:
	hY = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hY + 1
c5:
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		goto a5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	a3 = ee
	h1 = b + 80
	cb = ed
	h2 = 3
	goto c2
c3:
	ia = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[87])))
	ef = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[103])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, m0, ef, m1)
	a = m.M
	if cc == 0 {
		goto c6
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ib {
		ag = cc
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ib + 1
	ag = cc
a6:
	m5 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[109])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if ig == 0 {
		goto c7
	}
	m7 = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ag, ie)
	a = m.M
	T = m7
c8:
	ih = 1731
	if T != 0 {
		goto c9
	}
	eg = 0
	a8 = l
	a9 = k
	ba = p
	bb = eg
	bc = z
	bd = eg
	be = S
	bf = j
	bg = ih
	bh = g
	bi = n
	am = ae
	bj = eg
	bk = cU
	bl = ag
	goto c
a7:
	cf = S
	cg = 1731
	ch = 0
	ci = cU
	goto g
c6:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto da
	}
	m2 = m.G22
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, ic, m3)
	a = m.M
	if m4 == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	id = Fn9629(m, ef)
	a = m.M
	if id == 0 {
		goto a7
	}
	ag = id
	goto a6
c7:
	m8 = m.Env.PyObject_GetAttr(m, ag, ie)
	a = m.M
	T = m8
	goto c8
c9:
	ii = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ii {
		goto a8
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ij
	if ij != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a8:
	ik = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[87])))
	eh = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[110])))
	na = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, m9, eh, na)
	a = m.M
	if cd == 0 {
		goto db
	}
	il = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < il {
		ax = cd
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = il + 1
	ax = cd
a9:
	ne = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nf = m.G12
	if ne == nf {
		goto dc
	}
	ay = 0
	a4 = T
	is = -2147483647
	it = b + 80 | 4
dd:
	ng = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	iu = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nh
	az = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[112])))
	if az == 0 {
		iE = ay
		iF = a4
		iG = ax
		goto de
	}
	iv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iv {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = iv + 1
df:
	a5 = m.Env.PyObject_Vectorcall(m, a4, it, is, az)
	a = m.M
	if ay == 0 {
		goto O
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iw {
		goto O
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ix
	if ix != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	iy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iy {
		goto ba
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iz
	if iz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	iA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iA {
		goto bb
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iB
	if iB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iC {
		goto bc
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iD
	if iD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	if a5 != 0 {
		goto dg
	}
	ek = 0
	iE = ek
	iF = ek
	iG = ek
de:
	iH = 0
	a8 = l
	a9 = k
	ba = p
	bb = iH
	bc = z
	bd = iE
	be = S
	bf = j
	bg = ih
	bh = g
	bi = n
	am = ae
	bj = iF
	bk = iH
	bl = iG
	goto c
bd:
	cf = S
	cg = 1732
	ch = T
	ci = cU
	goto g
db:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto dh
	}
	nb = m.G22
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, im, nc)
	a = m.M
	if nd == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	in = Fn9629(m, eh)
	a = m.M
	if in == 0 {
		goto bd
	}
	ax = in
	goto a9
dc:
	ei = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+12))
	io = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < io {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = io + 1
di:
	ip = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ip {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = ip + 1
dj:
	iq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
be:
	ay = ej
	a4 = ei
	is = 2
	it = b + 80
	goto dd
dg:
	ni = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nj = m.G12
	if ni == nj {
		goto dk
	}
	a6 = p
	cV = 0
	iM = b + 80 | 4
	iN = -2147483648
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	nk = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[113])))
	if aA == 0 {
		i0 = a6
		i1 = cV
		i2 = S
		i3 = ae
		i4 = a5
		goto dm
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = iO + 1
dn:
	iP = m.Env.PyObject_Vectorcall(m, a6, iM, iN, aA)
	a = m.M
	Fn9598(m, cV)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iQ {
		goto bf
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iR
	if iR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bf:
	iS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iS {
		goto bg
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iT
	if iT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bg:
	iU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	iW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iW {
		goto bi
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iX
	if iX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	iY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	if iP != 0 {
		cx = l
		cy = k
		an = b
		cz = z
		cA = iP
		dj = d
		cB = j
		cC = g
		cD = n
		goto by
	}
	ce = 0
	i0 = ce
	i1 = ce
	i2 = ce
	i3 = ce
	i4 = ce
dm:
	eo = l
	ep = k
	eq = i0
	er = i1
	es = z
	et = i2
	eu = j
	ev = 1725
	ew = g
	ex = n
	ey = i3
	ez = i4
	goto af
dk:
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	em = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iI {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iI + 1
do:
	iJ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < iJ {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = iJ + 1
dp:
	iK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iK {
		goto bk
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iL
	if iL != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bk:
	a6 = el
	cV = em
	iM = b + 80
	iN = 1
	goto dl
}
func Fn11167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, lY, b, f, lZ, fa, l2, fb, l3, l4, aJ, fc, fd, l5, fe, ff int32
	var fg, fh, l6, dt, l7, a6, fi, fj, l8, l9, ma, fk, du, Z, mb, fl int32
	var mc, fm, md, me, aK, dv, mf, mg, bL, bM, fn, fo, fp, fq, fr, fs int32
	var a7, aL, s, ft, fu, fv, fw, fx, fy, fz, aM, aN, aa, fA, dw, mh int32
	var mi, c, fB, dx, fC, fD, fE, v, fF, dy, mj, mk, w, fG, fH, ml int32
	var mm, mn, mo, fI, fJ, fK, fL, fM, fN, fO, mp, dz, mq, a8, fP, fQ int32
	var mr, ms, mt, fR, K, mu, fS, mv, fT, mw, mx, L, fU, fV, fW, dA int32
	var my, fX, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, bN, N, fY int32
	var mK, mL, mM, fZ, f0, a9, f1, f2, mN, mO, mP, mQ, aO, aP, f3, f4 int32
	var dB, dC, f5, f6, ab, bO, al, bP, bQ, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, dD, gh, gi, gj, bR, gk, dE, mR, mS, x, gl, gm, mT int32
	var mU, mV, mW, gn, gp, gq, gr, gs, bS, O, mX, mY, p, mZ, m0, P int32
	var m1, m2, bT, dF, gt, gu, gv, gw, dG, ba, gx, gy, j, gz, gA, bU int32
	var dH, m3, dI, gB, gC, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int32
	var bb, nf, dJ, bc, gD, dK, ng, nh, aQ, gE, gF, ni, nj, nk, bV, dL int32
	var gG, gH, gI, gJ, bd, dM, gK, gL, be, gM, gN, gO, gP, bf, dN, gQ int32
	var gR, gS, nl, gT, nm, gU, nn, no, i, bW, bX, np, gV, nq, nr, ns int32
	var nt, gW, nu, nv, gX, nw, gY, gZ, g0, g1, am, g2, g3, nx, ny, dO int32
	var dP, g4, g5, nz, bY, bZ, bg, dQ, dR, Q, g6, g7, g8, g9, ha, t int32
	var y, z, A, B, bh, nA, g, hb, hc, nB, hd, nC, he, nD, nE, R int32
	var nF, hf, nG, hg, nH, nI, S, hh, hi, hj, nJ, nK, hk, nL, nM, nN int32
	var q, hl, hm, hn, nO, nP, ho, hp, hq, b0, nQ, hr, nR, b1, dS, b2 int32
	var b3, hs, k, b4, bi, C, r, e, ac, nS, nT, ht, nU, dT, hu, dU int32
	var hv, hw, dV, b5, dW, hx, nV, nW, nX, hy, hz, dX, l, hA, hB, dY int32
	var hC, nY, dZ, nZ, bj, hD, hE, n0, n1, n2, hF, d0, ad, n3, hG, n4 int32
	var hH, n5, n6, T, d1, d2, d3, n7, hI, n8, hJ, n9, oa, aR, hK, hL int32
	var hM, ob, oc, b6, b7, hN, hO, hP, hQ, bk, aS, hR, hS, d, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, od, oe, of, og, h2, h3, h4, h5, h6 int32
	var oh, oi, D, h7, h8, aT, h9, oj, ok, ol, om, ia, ib, ic, id, ie int32
	var ig, ih, ii, on, oo, E, ij, ik, aU, il, im, in, op, oq, ae, io int32
	var d4, ip, iq, ir, is, it, iu, iv, or, os, F, iw, ix, iy, ot, ou int32
	var ov, ow, iz, iA, iB, iC, iD, ox, d5, oy, bl, iE, iF, oz, oA, oB int32
	var b8, d6, an, oC, iG, oD, iH, oE, oF, n, d7, iI, iJ, d8, oG, iK int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, bm, ao, iL, oS, d9 int32
	var oT, bn, iM, iN, oU, oV, oW, iO, ap, ea, o, iP, iQ, eb, oX, iR int32
	var iS, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, b9, o9, ec, ca int32
	var iT, G, ed, pa, pb, pc, iU, pd, pe, iV, iW, iX, iY, iZ, aV, i0 int32
	var i1, i2, i3, pf, pg, ph, cb, ee, i4, i5, i6, i7, i8, i9, ja, aW int32
	var jb, pi, aq, jc, pj, cc, jd, je, jf, jg, jh, ji, jj, jk, cd, jl int32
	var ef, eg, eh, jm, jn, jo, jp, jq, ce, pk, ei, ar, pl, jr, ej, js int32
	var ek, jt, pm, aX, U, V, pn, ju, po, jv, pp, pq, h, jw, pr, jx int32
	var ps, jy, pt, pu, as, pv, pw, aY, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, H, px, jP, py, jQ, pz, jR, el int32
	var jS, jT, jU, jV, cf, jW, jX, jY, jZ, pA, cg, at, af, pB, j0, pC int32
	var pD, pE, pF, pG, em, j1, j2, en, pH, j3, eo, j4, pI, pJ, ep, j5 int32
	var aZ, j6, j7, pK, eq, pL, bo, j8, j9, pM, pN, pO, ka, u, er, pP int32
	var kb, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, ch, p1, au, kc int32
	var kd, p2, ke, kf, kg, kh, bp, ki, kj, kk, kl, W, km, p3, p4, p5 int32
	var kn, bq, ko, kp, p6, p7, es, et, kq, kr, ks, kt, a0, br, ku, kv int32
	var bs, kw, kx, ky, kz, kA, kB, bt, kC, kD, ci, a1, a2, bu, cj, kE int32
	var kF, kG, kH, kI, X, eu, p8, kJ, kK, ev, kL, bv, kM, ew, kN, kO int32
	var bw, bx, kP, kQ, kR, ck, kS, kT, kU, kV, kW, kX, a3, cl, cm, p9 int32
	var qa, cn, kY, kZ, k0, k1, k2, k3, ex, a4, k4, co, k5, k6, k7, k8 int32
	var ey, k9, la, ez, eA, eB, lb, lc, ld, le, ag, ah, ai, lf, by, bz int32
	var bA, bB, bC, cp, cq, cr, cs, ct, cu, lg, lh, li, lj, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, cv, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, av, aw, ax, lk, ll, ay, I, J int32
	var e2, lm, ln, lo, lp, lq, cw, lr, ls, lt, aj, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, bD, lu, lv, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, lw, lx, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, az, ak, aA, a5, c9, bE, bF, bG, bH, aB int32
	var aC, bI, da, ly, lz, db, lA, lB, dc, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, qb, e3, e4, dd, de, e5, e6, e7, e8, e9, lN, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, lO, lP, aD int32
	var aE, aF, aG, aH, aI, lQ, lR, lS, lT, lU, lV, lW, lX, bJ, bK int32
	_, _ = ns, qa
	Y = 0
	lY = m.G0
	b = lY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto bX
	}
	aM = Y
	aN = 285
d:
	aa = 0
	az = aa
	ak = b
	aA = aM
	a5 = f
	c9 = aN
	bE = aa
	bF = aa
	bG = aa
	bH = aa
	aB = aa
	aC = aa
	bI = aa
q:
	da = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if da == 0 {
		goto r
	}
	ly = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ly {
		goto r
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lz
	if lz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
r:
	db = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if db == 0 {
		goto s
	}
	lA = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lA {
		goto s
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lB
	if lB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if dc == 0 {
		goto t
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lC {
		goto t
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lD
	if lD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	lE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lE {
		goto u
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lF
	if lF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lG {
		goto v
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lH
	if lH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aB == 0 {
		goto w
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lI {
		goto w
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lJ
	if lJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lK {
		goto x
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lL
	if lL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	lM = m.G1
	Fn11015(m, lM+103505, c9, lM+2158)
	a = m.M
	if a5 != 0 {
		goto bY
	}
	df = 0
	dg = ak
	dh = bE
	di = bF
	dj = bG
	dk = bH
	dl = bI
as:
	if dj == 0 {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dk
		aI = dl
		goto y
	}
	dm = df
	dn = dg
	do = dh
	dp = di
	dq = dj
	dr = dk
	ds = dl
bZ:
	lO = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lO {
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dr
		aI = ds
		goto y
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lP
	if lP != 0 {
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dr
		aI = ds
		goto y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dr
	aI = ds
y:
	if aH == 0 {
		goto z
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lQ {
		goto z
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lR
	if lR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aF == 0 {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lS {
		goto A
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lT
	if lT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	if aG == 0 {
		goto B
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lU {
		goto B
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lV
	if lV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aI == 0 {
		bJ = aD
		bK = aE
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lW {
		bJ = aD
		bK = aE
		goto i
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lX
	if lX != 0 {
		bJ = aD
		bK = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	bJ = aD
	bK = aE
i:
	m.G0 = bK + 80
	return bJ
C:
	if 1073741823 < dd {
		goto at
	}
	lN = dd + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lN
	if lN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
at:
	df = e3
	dg = e4
	dh = e6
	di = e7
	dj = e5
	dk = e8
	dl = e9
	goto as
j:
	az = cX
	ak = cY
	aA = cZ
	a5 = c0
	c9 = c1
	bE = c3
	bF = c4
	bG = c2
	bH = c5
	aB = c6
	aC = c7
	bI = c8
	goto q
au:
	lw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lw {
		cX = cK
		cY = cL
		cZ = cM
		c0 = cN
		c1 = cO
		c2 = cP
		c3 = cQ
		c4 = cR
		c5 = cT
		c6 = cU
		c7 = cV
		c8 = cW
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lx
	if lx != 0 {
		cX = cK
		cY = cL
		cZ = cM
		c0 = cN
		c1 = cO
		c2 = cP
		c3 = cQ
		c4 = cR
		c5 = cT
		c6 = cU
		c7 = cV
		c8 = cW
		goto j
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	cX = cK
	cY = cL
	cZ = cM
	c0 = cN
	c1 = cO
	c2 = cP
	c3 = cQ
	c4 = cR
	c5 = cT
	c6 = cU
	c7 = cV
	c8 = cW
	goto j
D:
	lu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lu {
		goto av
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lv
	if lv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
av:
	if cF == 0 {
		cX = cx
		cY = cy
		cZ = cz
		c0 = cA
		c1 = cB
		c2 = cC
		c3 = cD
		c4 = cE
		c5 = cG
		c6 = cH
		c7 = cI
		c8 = cJ
		goto j
	}
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	cP = cC
	cQ = cD
	cR = cE
	cS = cF
	cT = cG
	cU = cH
	cV = cI
	cW = cJ
	goto au
aw:
	aj = 0
	cx = aj
	cy = b
	cz = lr
	cA = f
	cB = ls
	cC = c
	cD = aj
	cE = aj
	cF = aj
	cG = aj
	cH = aj
	cI = aj
	cJ = aj
	bD = lt
	goto D
ax:
	cw = 0
	az = lm
	ak = b
	aA = ln
	a5 = f
	c9 = lo
	bE = cw
	bF = cw
	bG = c
	bH = cw
	aB = lp
	aC = lq
	bI = cw
	goto q
a:
	e2 = 0
	lm = e2
	ln = I
	lo = J
	lp = e2
	lq = e2
	goto ax
E:
	I = 0
	J = 293
	goto a
ay:
	ay = 0
	cK = ay
	cL = b
	cM = fU
	cN = f
	cO = 293
	cP = c
	cQ = ay
	cR = ay
	cS = ll
	cT = ay
	cU = ay
	cV = ay
	cW = ay
	goto au
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gk + 1
b1:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dE
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	x = m.Env.PyObject_VectorcallMethod(m, mS, b+32, int32(-2147483647), dE)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto az
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if x != 0 {
		goto b2
	}
	I = dE
	J = 296
	goto a
aA:
	bR = 0
	e3 = f
	e4 = b
	dd = gi
	de = f
	e5 = gj
	e6 = bR
	e7 = bR
	e8 = bR
	e9 = bR
	goto C
b3:
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fA + 1
b4:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	c = m.Env.PyObject_VectorcallMethod(m, mi, b+32, int32(-2147483647), dw)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fB {
		goto F
	}
	dx = fB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		fD = dx
		goto b5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fC {
		goto F
	}
	fD = fC
b5:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	if c == v {
		az = v
		ak = b
		aA = dw
		a5 = f
		c9 = dv
		bE = v
		bF = v
		bG = v
		bH = v
		aB = v
		aC = v
		bI = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
b6:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	w = m.Env.PyObject_VectorcallMethod(m, mk, b+32, int32(-2147483647), dy)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if w != 0 {
		goto b7
	}
	I = dy
	J = 292
	goto a
bX:
	lZ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[117])))
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if fb == 0 {
		goto b8
	}
	l3 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l0, fa)
	a = m.M
	aJ = l3
b9:
	if aJ != 0 {
		goto ca
	}
	aM = Y
	aN = 287
	goto d
b8:
	l4 = m.Env.PyObject_GetAttr(m, l0, fa)
	a = m.M
	aJ = l4
	goto b9
ca:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aC:
	l5 = m.G5
	if aJ != l5 {
		goto cb
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	if fe <= 1073741823 {
		goto cc
	}
	bJ = f
	bK = b
	goto i
cb:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[118])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[119])))
	l7 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, dt, l7)
	a = m.M
	if a6 == fg {
		goto cd
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	Z = a6
cf:
	mb = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[117])))
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if fm == 0 {
		goto cg
	}
	md = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	aK = md
ch:
	dv = 290
	if aK != 0 {
		goto ci
	}
	aM = 0
	aN = dv
	goto d
cc:
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ff
	gi = ff
	gj = 0
	goto aA
cd:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aD
	}
	l8 = m.G22
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, fj, l9)
	a = m.M
	if ma != 0 {
		goto cj
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fk
	aM = fk
	aN = 290
	goto d
aD:
	du = Fn11018(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	if du != 0 {
		Z = du
		goto cf
	}
	aM = 0
	aN = 290
	goto d
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cg:
	me = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	aK = me
	goto ch
ci:
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G12
	if mf == mg {
		goto ck
	}
	fr = b + 36
	fs = -2147483647
	a7 = Z
	aL = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	s = Fn11003(m, a7, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if aL == 0 {
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto G
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fx {
		goto aF
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fy
	if fy != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	if s != 0 {
		goto b3
	}
	aM = fz
	aN = dv
	goto d
ck:
	bL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fn {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fn + 1
cm:
	fo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fo + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	fr = b + 32
	fs = 2
	a7 = bM
	aL = bL
	goto cl
b7:
	ml = m.G18
	if w == ml {
		goto aH
	}
	mm = m.G17
	if w == mm {
		goto aH
	}
	mn = m.G5
	if w != mn {
		goto co
	}
aH:
	mo = m.G18
	fK = base.B2i32(w == mo)
cp:
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto aI
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	if fK != 0 {
		goto b0
	}
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fN
	fO = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[118])))
	dz = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[120])))
	mq = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dz, mq)
	a = m.M
	if a8 == fN {
		goto cq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fP {
		K = a8
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fP + 1
	K = a8
aJ:
	mu = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[121])))
	mv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if fT == 0 {
		goto cr
	}
	mw = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, K, fS)
	a = m.M
	L = mw
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	fU = 0
	if L == fU {
		ll = K
		goto ay
	}
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aK
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	my = m.G27
	if dA != my {
		goto ct
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		N = c
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fX + 1
	N = c
aL:
	fY = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	mM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fZ = mM + 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	a9 = Fn11133(m, b+16, 3, fZ, f0<<25>>31+int32(uint32(f0)>>2)&7)
	a = m.M
	if a9 == 0 {
		ll = N
		goto ay
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mO = m.G12
	if mN == mO {
		goto cu
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = mQ
	bO = b + 36
	al = mP
	bP = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	bQ = Fn11003(m, al, bO, bP)
	a = m.M
	if ab == 0 {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f7 {
		goto I
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f8
	if f8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f9 {
		goto aN
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ga
	if ga != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aN:
	gb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gb {
		goto aO
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gc
	if gc != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aO:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	if bQ != 0 {
		goto cv
	}
	I = gd
	J = 293
	goto a
co:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto cp
	}
	lr = fI
	ls = 292
	lt = w
	goto aw
cq:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto cw
	}
	mr = m.G22
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, fQ, ms)
	a = m.M
	if mt == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fR = Fn11018(m, dz)
	a = m.M
	if fR == 0 {
		goto E
	}
	K = fR
	goto aJ
cr:
	mx = m.Env.PyObject_GetAttr(m, K, fS)
	a = m.M
	L = mx
	goto cs
ct:
	mz = m.G26
	if dA != mz {
		goto cx
	}
	mA = m.G26
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+44))
	mC = m.T0[mB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bN = mC
aP:
	if bN == 0 {
		goto E
	}
	N = bN
	goto aL
cx:
	mD = m.G10
	if dA == mD {
		mE = m.G10
		mF = *(*int32)(unsafe.Add(a, uint32(mE)+44))
		mG = m.T0[mF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bN = mG
		goto aP
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[124])))
	mJ = m.Env.PyObject_Format(m, c, mI)
	a = m.M
	bN = mJ
	goto aP
cu:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f4 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	dB = 2
	dC = b + 32
	f5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f5 {
		ab = aO
		bO = dC
		al = aP
		bP = dB
		goto H
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f6
	if f6 != 0 {
		ab = aO
		bO = dC
		al = aP
		bP = dB
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ab = aO
	bO = dC
	al = aP
	bP = dB
	goto H
cv:
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aQ:
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(gg <= 1073741823) {
		dD = 0
		dm = f
		dn = b
		do = dD
		dp = dD
		dq = c
		dr = dD
		ds = 0
		goto bZ
	}
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	gi = gh
	gj = c
	goto aA
b2:
	mT = m.G18
	if x == mT {
		goto aR
	}
	mU = m.G17
	if x == mU {
		goto aR
	}
	mV = m.G5
	if x != mV {
		goto cA
	}
aR:
	mW = m.G18
	gq = base.B2i32(x == mW)
cB:
	gr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gr {
		goto aS
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gs
	if gs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if gq != 0 {
		goto cC
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	O = 297
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[125])))
	p = Fn11004(m, mY)
	a = m.M
	if p == bS {
		I = bS
		J = O
		goto a
	}
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[126])))
	P = Fn11004(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if P == 0 {
		av = p
		aw = bS
		ax = O
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m2 = m.G12
	if m1 == m2 {
		goto cD
	}
	dG = 0
	ba = P
	gx = b + 36
	gy = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG
	j = Fn11003(m, ba, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	Fn10989(m, dG)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aT:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	if j == bU {
		av = p
		aw = bU
		ax = O
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m3 = m.G27
	if dH != m3 {
		goto cF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		gC = dI
		goto cG
	}
	gB = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gB
	gC = gB
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	dJ = gC
	bc = j
cH:
	if 1073741823 < dJ {
		goto aU
	}
	gD = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aU:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[127])))
	aQ = m.Env.PyUnicode_Concat(m, nh, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == dK {
		av = p
		aw = dK
		ax = O
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nj = m.G12
	if ni == nj {
		goto cI
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = p
	dM = nk
	gK = b + 36
	gL = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	be = Fn11003(m, bd, gK, gL)
	a = m.M
	Fn10989(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gM {
		goto aW
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gN
	if gN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		goto aX
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gP
	if gP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	bf = 0
	if be == bf {
		I = bf
		J = O
		goto a
	}
	dN = 0
	Fn11050(m, be, dN, dN, dN)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gQ {
		I = bf
		J = O
		goto a
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gR
	if gR != 0 {
		I = bf
		J = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	I = bf
	J = O
	goto a
cA:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gn <= gp {
		gq = gp
		goto cB
	}
	lr = gn
	ls = 296
	lt = x
	goto aw
c:
	lk = 0
	lm = av
	ln = aw
	lo = ax
	lp = lk
	lq = lk
	goto ax
cC:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gS
	nl = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[128])))
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if gU == gS {
		goto cK
	}
	nn = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, l1, gT)
	a = m.M
	i = nn
cL:
	bW = 0
	bX = 299
	if i == bW {
		I = bW
		J = bX
		goto a
	}
	np = m.G5
	if i != np {
		goto cM
	}
	gV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gV + 22916
	nq = m.G4
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, gV+124562, b)
	a = m.M
	nt = m.G5
	av = nt
	aw = bW
	ax = bX
	goto c
cD:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gt {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gt + 1
cN:
	gu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gu + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	gv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aY:
	dG = dF
	ba = bT
	gx = b + 32
	gy = 2
	goto cE
cF:
	m4 = m.G26
	if dH != m4 {
		goto cP
	}
	m5 = m.G26
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+44))
	m7 = m.T0[m6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bb = m7
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	if bb == 0 {
		av = p
		aw = bU
		ax = O
		goto c
	}
	nf = *(*int32)(unsafe.Add(a, uint32(j)))
	dJ = nf
	bc = bb
	goto cH
cP:
	m8 = m.G10
	if dH == m8 {
		m9 = m.G10
		na = *(*int32)(unsafe.Add(a, uint32(m9)+44))
		nb = m.T0[na].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bb = nb
		goto aZ
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[124])))
	ne = m.Env.PyObject_Format(m, j, nd)
	a = m.M
	bb = ne
	goto aZ
cI:
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	dL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gG {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gG + 1
cQ:
	gH = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gH {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gH + 1
cR:
	gI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gI {
		goto a0
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	bd = dL
	dM = bV
	gK = b + 32
	gL = 2
	goto cJ
cK:
	no = m.Env.PyObject_GetAttr(m, l1, gT)
	a = m.M
	i = no
	goto cL
cM:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nu = m.G16
	nv = m.G1
	if gW == nu {
		goto cS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[129])))
	nw = m.G35
	if gW != nw {
		goto cT
	}
cS:
	gY = m.Env.PyDict_Size(m, i)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if gZ <= 1073741823 {
		goto cU
	}
	bg = i
	dQ = gY
	dR = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if bg == 0 {
		av = i
		aw = bW
		ax = bX
		goto c
	}
	Q = bg
	g6 = dQ
	g7 = dR
cV:
	g8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g8 {
		goto a2
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g9
	if g9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	ha = b + 20
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	y = t
	z = t
	A = t
	B = t
J:
	bh = 0
	nA = Fn11146(m, Q, g6, b+64, bh, b+76, g7)
	a = m.M
	switch nA + 1 {
	case 0:
		cx = bh
		cy = b
		cz = t
		cA = f
		cB = 299
		cC = c
		cD = y
		cE = z
		cF = bh
		cG = A
		cH = bh
		cI = bh
		cJ = B
		bD = Q
		goto D
	case 1:
		goto cW
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hb {
		goto K
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hc
	if hc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	nB = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[130])))
	nC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	he = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if he == 0 {
		goto cX
	}
	nD = m.T0[he].(func(*base.Module, int32, int32) int32)(m, g, hd)
	a = m.M
	R = nD
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R == 0 {
		goto L
	}
	nF = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[131])))
	nG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hg == 0 {
		goto cZ
	}
	nH = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, R, hf)
	a = m.M
	S = nH
c0:
	if S == 0 {
		goto L
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto a3
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	hj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nJ = m.G16
	nK = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[132])))
	if hj == nJ {
		goto c1
	}
	nL = m.G35
	if hj != nL {
		goto c2
	}
c1:
	nM = Fn11147(m, S, hk)
	a = m.M
	q = nM
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q == 0 {
		eJ = S
		eK = y
		eL = z
		eM = B
		goto M
	}
	hl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hl {
		goto a4
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hm
	if hm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	hn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nO = m.G14
	if hn == nO {
		goto c4
	}
	nP = m.G13
	if hn != nP {
		goto c5
	}
c4:
	ho = *(*int32)(unsafe.Add(a, uint32(q)))
	if ho <= 1073741823 {
		goto c6
	}
	k = q
	b4 = 0
	bi = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	C = y
	r = z
	e = B
	ac = b4
a5:
	if bi != 0 {
		goto c7
	}
	nS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nT = m.G14
	ht = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nS != nT {
		goto c8
	}
	if ht <= ac {
		goto k
	}
	nU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(nU+ac<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hu < 1073741824 {
		hw = hu
		dV = dT
		goto a6
	}
	b5 = dT
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	dX = ac + 1
	l = b5
c9:
	if C == 0 {
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hB
	if hB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	hC = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[118])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[133])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dZ, nZ)
	a = m.M
	if bj == dY {
		goto da
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hD {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hD + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	ad = bj
dc:
	n3 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[134])))
	n4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if hH == 0 {
		goto dd
	}
	n5 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l1, hG)
	a = m.M
	T = n5
de:
	d1 = 301
	if T != 0 {
		goto df
	}
	d2 = t
	d3 = d1
a8:
	lg = d2
	lh = d3
	li = 0
dg:
	lj = 0
	eC = lg
	eD = lh
	eE = r
	eF = lj
	eG = li
	eH = lj
	eI = e
a9:
	eO = k
	eP = b
	eQ = eC
	eR = f
	eS = eD
	eT = c
	eU = l
	eV = eE
	eW = eF
	eX = eG
	eY = eH
	eZ = eI
	e0 = Q
	e1 = g
ba:
	cx = eO
	cy = eP
	cz = eQ
	cA = eR
	cB = eS
	cC = eT
	cD = eU
	cE = eV
	cF = eW
	cG = e1
	cH = eX
	cI = eY
	cJ = eZ
	bD = e0
	goto D
bb:
	Q = am
	g6 = g1
	g7 = 0
	goto cV
cT:
	if gX == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	g1 = 0
	am = m.Env.PyObject_VectorcallMethod(m, gX, b+32, int32(-2147483647), g1)
	a = m.M
	if am != 0 {
		goto di
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	av = i
	aw = g2
	ax = bX
	goto c
cU:
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gZ + g0
	bg = i
	dQ = gY
	dR = g0
	goto a1
l:
	bg = bY
	dQ = 0
	dR = bZ
	goto a1
dh:
	nz = m.Env.PyObject_GetIter(m, i)
	a = m.M
	bY = nz
	bZ = 0
	goto l
di:
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nx = m.G13
	if g3 == nx {
		goto bb
	}
	ny = m.G14
	if g3 == ny {
		goto bb
	}
	dO = m.Env.PyObject_GetIter(m, am)
	a = m.M
	dP = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		bY = dO
		bZ = dP
		goto l
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		bY = dO
		bZ = dP
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bY = dO
	bZ = dP
	goto l
L:
	cv = 0
	eO = cv
	eP = b
	eQ = t
	eR = f
	eS = 300
	eT = c
	eU = y
	eV = z
	eW = cv
	eX = cv
	eY = cv
	eZ = B
	e0 = Q
	e1 = g
	goto ba
M:
	eN = 0
	eO = eJ
	eP = b
	eQ = t
	eR = f
	eS = 300
	eT = c
	eU = eK
	eV = eL
	eW = eN
	eX = eN
	eY = eN
	eZ = eM
	e0 = Q
	e1 = g
	goto ba
m:
	eC = cp
	eD = cq
	eE = d
	eF = cr
	eG = cs
	eH = ct
	eI = cu
	goto a9
e:
	cp = by
	cq = bz
	cr = 0
	cs = bA
	ct = bB
	cu = bC
	goto m
b:
	lf = 0
	by = lf
	bz = ag
	bA = ah
	bB = lf
	bC = ai
	goto e
bc:
	cp = lb
	cq = lc
	cr = 0
	cs = ld
	ct = le
	cu = ae
	goto m
P:
	lb = ez
	lc = eA
	ld = eB
	le = 0
	goto bc
f:
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	co = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = aX
	if co == 0 {
		goto Q
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k5 {
		goto Q
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k6
	if k6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Q:
	if U == 0 {
		goto R
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k7 {
		goto R
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k8
	if k8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	ey = 0
	if V == ey {
		goto S
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < k9 {
		goto S
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = la
	if la != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	ez = ey
	eA = a4
	eB = 0
	goto P
T:
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if a2 == cj {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kE {
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kF
	if kF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
U:
	if a1 == 0 {
		goto V
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kG {
		goto V
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kH
	if kH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	kI = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	X = *(*int32)(unsafe.Add(a, uint32(kI)))
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(kI))) = eu
	if X == eu {
		goto dj
	}
	p8 = m.G5
	if X != p8 {
		goto dk
	}
dj:
	if X == 0 {
		goto W
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto W
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	kN = 0
	kO = eu
	bw = kN
	bx = kN
dl:
	Fn11137(m, bu, b+60, b+56, b+52)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kP {
		goto bd
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kQ
	if kQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bd:
	kR = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kO
	if ck == 0 {
		goto X
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kS {
		goto X
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kT
	if kT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
X:
	if bx == 0 {
		goto Y
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kU {
		goto Y
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kV
	if kV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Y:
	if bw == 0 {
		goto Z
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kW {
		goto Z
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kX
	if kX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm == 0 {
		goto be
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if p9 == a3 {
		goto be
	}
	qa = m.Env.PyException_SetTraceback(m, cm, a3)
	a = m.M
be:
	cn = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = cm
	if cn == 0 {
		goto aa
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kY {
		goto aa
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kZ
	if kZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aa:
	if cl == 0 {
		goto ab
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k0 {
		goto ab
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k1
	if k1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ab:
	if a3 == 0 {
		goto ac
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k2 {
		goto ac
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k3
	if k3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ac:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	a4 = 312
	goto f
n:
	a1 = ci
	a2 = 0
	goto T
ad:
	ci = 0
	goto n
ae:
	km = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	p5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bq = Fn11133(m, b+16, 3, p5+24, kn<<25>>31+int32(uint32(kn)>>2)&7)
	a = m.M
	if bq == 0 {
		a1 = W
		a2 = u
		goto T
	}
	ko = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ko {
		goto bf
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kp
	if kp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bf:
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p7 = m.G12
	if p6 == p7 {
		goto dm
	}
	a0 = 0
	br = u
	ku = -2147483647
	kv = b + 12
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	bs = Fn11003(m, br, kv, ku)
	a = m.M
	if a0 == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
af:
	ky = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ky {
		goto bg
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kz
	if kz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bg:
	kA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kA {
		goto bh
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kB
	if kB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bh:
	if bs == 0 {
		goto ad
	}
	bt = 0
	Fn11050(m, bs, bt, bt, aZ)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kC {
		ci = bt
		goto n
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kD
	if kD != 0 {
		ci = bt
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ci = bt
	goto n
cW:
	ki = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ki {
		goto bi
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kj
	if kj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bi:
	kk = *(*int32)(unsafe.Add(a, uint32(f)))
	if kk <= 1073741823 {
		goto do
	}
	df = f
	dg = b
	dh = y
	di = z
	dj = c
	dk = A
	dl = B
	goto as
cX:
	nE = m.Env.PyObject_GetAttr(m, g, hd)
	a = m.M
	R = nE
	goto cY
cZ:
	nI = m.Env.PyObject_GetAttr(m, R, hf)
	a = m.M
	S = nI
	goto c0
c2:
	nN = m.Env.PyObject_GetItem(m, S, hk)
	a = m.M
	q = nN
	goto c3
bj:
	if 1073741823 < dS {
		k = b1
		b4 = b2
		bi = b3
		goto N
	}
	hs = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		k = b1
		b4 = b2
		bi = b3
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = b1
	b4 = b2
	bi = b3
	goto N
c5:
	b0 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b0 == 0 {
		goto L
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(nQ)+112))
	if hr == 0 {
		eJ = b0
		eK = y
		eL = z
		eM = B
		goto M
	}
	nR = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = b0
	dS = nR
	b2 = -1
	b3 = hr
	goto bj
c6:
	hp = ho + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hp
	hq = 0
	b1 = q
	dS = hp
	b2 = hq
	b3 = hq
	goto bj
k:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		y = C
		z = r
		A = g
		B = e
		goto J
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		y = C
		z = r
		A = g
		B = e
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = C
	z = r
	A = g
	B = e
	goto J
c7:
	dW = m.T0[bi].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dW
	if dW != 0 {
		dX = ac
		l = dW
		goto c9
	}
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto k
	}
	nV = m.G25
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = Fn11039(m, hx, nW)
	a = m.M
	if nX == 0 {
		eJ = k
		eK = C
		eL = r
		eM = e
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a6:
	*(*int32)(unsafe.Add(a, uint32(dV))) = hw + 1
	b5 = dV
	goto a7
c8:
	if ht <= ac {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k+16+ac<<2)))
	hv = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hv {
		b5 = dU
		goto a7
	}
	hw = hv
	dV = dU
	goto a6
df:
	n7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[137])))
	n8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hJ == 0 {
		goto dp
	}
	n9 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, T, hI)
	a = m.M
	aR = n9
dq:
	if aR != 0 {
		goto dr
	}
	hK = 0
	eC = t
	eD = d1
	eE = r
	eF = T
	eG = hK
	eH = hK
	eI = e
	goto a9
da:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto bk
	}
	n0 = m.G22
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, hE, n1)
	a = m.M
	if n2 != 0 {
		goto ds
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hF
	d2 = hF
	d3 = 301
	goto a8
bk:
	d0 = Fn11018(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	if d0 != 0 {
		ad = d0
		goto dc
	}
	d2 = t
	d3 = 301
	goto a8
ds:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dd:
	n6 = m.Env.PyObject_GetAttr(m, l1, hG)
	a = m.M
	T = n6
	goto de
dp:
	oa = m.Env.PyObject_GetAttr(m, T, hI)
	a = m.M
	aR = oa
	goto dq
dr:
	hL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	ob = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	oc = m.G12
	if ob == oc {
		goto dt
	}
	bk = ad
	aS = 0
	hR = -2147483645
	hS = b + 16 | 4
du:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	d = Fn11003(m, bk, hS, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if aS == 0 {
		goto ag
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hT {
		goto ag
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hU
	if hU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		goto bm
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hW
	if hW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bm:
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hX {
		goto bn
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hY
	if hY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bn:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hZ
	if d != 0 {
		goto dv
	}
	lg = 0
	lh = d1
	li = hZ
	goto dg
dt:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hN + 1
dw:
	hO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hO {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hO + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto bo
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bo:
	bk = b7
	aS = b6
	hR = 4
	hS = b + 16
	goto du
dv:
	if r == 0 {
		goto ah
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h0 {
		goto ah
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h1
	if h1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	od = m.G18
	if d == od {
		goto bp
	}
	oe = m.G17
	if d == oe {
		goto bp
	}
	of = m.G5
	if d != of {
		goto dy
	}
bp:
	og = m.G18
	h4 = base.B2i32(d == og)
dz:
	if h4 == 0 {
		C = l
		r = d
		ac = dX
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	h5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h5 + 1
dA:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h6
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	D = m.Env.PyObject_VectorcallMethod(m, oi, b+16, int32(-2147483647), h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto bq
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	h9 = 306
	if D == aT {
		ag = h9
		ah = aT
		ai = e
		goto b
	}
	oj = m.G18
	if D == oj {
		goto br
	}
	ok = m.G17
	if D == ok {
		goto br
	}
	ol = m.G5
	if D != ol {
		goto dB
	}
br:
	om = m.G18
	ic = base.B2i32(D == om)
dC:
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto bs
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ie
	if ie != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ig
	if ic == ig {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
dE:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	E = m.Env.PyObject_VectorcallMethod(m, oo, b+16, int32(-2147483647), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto bt
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	il = 307
	if E == aU {
		ag = il
		ah = aU
		ai = e
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < im {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = im + 1
dF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = in
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ae = m.Env.PyObject_VectorcallMethod(m, oq, b+16, int32(-2147483647), in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	io = *(*int32)(unsafe.Add(a, uint32(E)))
	if io < 1073741824 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
ai:
	if ae == 0 {
		ag = il
		ah = aU
		ai = e
		goto b
	}
	if e == 0 {
		goto aj
	}
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < is {
		goto aj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = it
	if it != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	iu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iu + 1
dH:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	F = m.Env.PyObject_VectorcallMethod(m, os, b+16, int32(-2147483647), iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	iw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iw {
		goto bu
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ix
	if ix != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	iy = 308
	if F != 0 {
		goto dI
	}
	ez = 0
	eA = iy
	eB = aU
	goto P
dy:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if h2 <= h3 {
		h4 = h3
		goto dz
	}
	ag = 302
	ah = h2
	ai = e
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	C = l
	r = d
	e = bp
	ac = dX
	goto a5
bv:
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
	bp = kh
	goto g
bw:
	jp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if jo != 0 {
		goto dJ
	}
	H = ae
o:
	px = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[142])))
	py = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jQ == 0 {
		goto dK
	}
	pz = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, g, jP)
	a = m.M
	au = pz
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	kc = 314
	if au == 0 {
		ag = kc
		ah = aU
		ai = H
		goto b
	}
	kd = 0
	p2 = m.Env.PyDict_SetItem(m, f, au, H)
	a = m.M
	if p2 < kd {
		ag = kc
		ah = kd
		ai = H
		goto b
	}
	ke = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ke {
		bp = H
		goto g
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kf
	if kf != 0 {
		bp = H
		goto g
	}
	kg = au
	kh = H
	goto bv
ak:
	by = 0
	bz = 317
	bA = aT
	bB = n
	bC = e
	goto e
dM:
	jm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jm {
		bp = e
		goto g
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jn
	if jn != 0 {
		bp = e
		goto g
	}
	kg = cd
	kh = e
	goto bv
al:
	by = ef
	bz = eg
	bA = 0
	bB = eh
	bC = e
	goto e
dB:
	ia = 0
	ib = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if ia <= ib {
		ic = ib
		goto dC
	}
	ef = 0
	eg = h9
	eh = ia
	goto al
dD:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iC
	iD = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[118])))
	d5 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[120])))
	oy = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, ox, d5, oy)
	a = m.M
	if bl == iC {
		goto dN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iE {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iE + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	an = bl
dP:
	oC = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[121])))
	oD = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if iH == 0 {
		goto dQ
	}
	oE = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, an, iG)
	a = m.M
	n = oE
dR:
	d7 = 316
	if n == 0 {
		ag = d7
		ah = aT
		ai = e
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iI {
		goto by
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iJ
	if iJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oG = m.G27
	if d8 != oG {
		goto dS
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iK {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iK + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ao = d
dU:
	iL = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[118])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[126])))
	oT = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d9, oT)
	a = m.M
	if bn == 0 {
		goto dV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iM {
		ap = bn
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iM + 1
	ap = bn
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	o = Fn11003(m, ap, ha, -2147483647)
	a = m.M
	if o != 0 {
		goto dW
	}
	cp = 0
	cq = 317
	cr = ea
	cs = ap
	ct = n
	cu = e
	goto m
dG:
	d4 = io + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iq = d4
dY:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ir
	if ir != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto ai
dX:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		goto ai
	}
	iq = ip
	goto dY
dI:
	ot = m.G18
	if F == ot {
		goto bA
	}
	ou = m.G17
	if F == ou {
		goto bA
	}
	ov = m.G5
	if F != ov {
		goto dZ
	}
bA:
	ow = m.G18
	jo = base.B2i32(F == ow)
	goto bw
dZ:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iz <= iA {
		jo = iA
		goto bw
	}
	iB = 0
	lb = iB
	lc = iy
	ld = iB
	le = iz
	goto bc
dN:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto bB
	}
	oz = m.G22
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iF, oA)
	a = m.M
	if oB != 0 {
		goto d0
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	by = b8
	bz = 316
	bA = b8
	bB = b8
	bC = e
	goto e
bB:
	d6 = Fn11018(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	if d6 != 0 {
		an = d6
		goto dP
	}
	ag = 316
	ah = aT
	ai = e
	goto b
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
dQ:
	oF = m.Env.PyObject_GetAttr(m, an, iG)
	a = m.M
	n = oF
	goto dR
dS:
	oH = m.G26
	if d8 != oH {
		goto d1
	}
	oI = m.G26
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+44))
	oK = m.T0[oJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bm = oK
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if bm == 0 {
		goto ak
	}
	ao = bm
	goto dU
d1:
	oL = m.G10
	if d8 == oL {
		oM = m.G10
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bm = oO
		goto bC
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[124])))
	oR = m.Env.PyObject_Format(m, d, oQ)
	a = m.M
	bm = oR
	goto bC
dV:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oU = m.G22
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, iN, oV)
	a = m.M
	if oW == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn11018(m, d9)
	a = m.M
	if iO == 0 {
		goto ak
	}
	ap = iO
	goto bz
dW:
	iP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iP {
		goto bD
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iQ
	if iQ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bD:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oX = m.G27
	if eb != oX {
		goto d3
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if iR <= 1073741823 {
		goto d4
	}
	G = o
am:
	ed = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	pd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(G)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	iW = 25
	iX = 31
	iY = 2
	iZ = 7
	aV = Fn11133(m, b+32, 5, pd+pe+54, iV<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iV)>>(uint(iY)%32))&iZ|(iU<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iU)>>(uint(iY)%32))&iZ))
	a = m.M
	if aV != 0 {
		goto d5
	}
	cp = 0
	cq = 317
	cr = ea
	cs = G
	ct = n
	cu = e
	goto m
bE:
	if 1073741823 < ec {
		G = ca
		goto am
	}
	iT = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iT
	if iT != 0 {
		G = ca
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = ca
	goto am
d3:
	oY = m.G26
	if eb != oY {
		goto d6
	}
	oZ = m.G26
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+44))
	o1 = m.T0[o0].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b9 = o1
bF:
	if b9 != 0 {
		goto d7
	}
	by = o
	bz = 317
	bA = 0
	bB = n
	bC = e
	goto e
d4:
	iS = iR + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = iS
	ec = iS
	ca = o
	goto bE
d6:
	o2 = m.G10
	if eb == o2 {
		o3 = m.G10
		o4 = *(*int32)(unsafe.Add(a, uint32(o3)+44))
		o5 = m.T0[o4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		b9 = o5
		goto bF
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[124])))
	o8 = m.Env.PyObject_Format(m, o, o7)
	a = m.M
	b9 = o8
	goto bF
d7:
	o9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ec = o9
	ca = b9
	goto bE
d5:
	i0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i0 {
		goto bG
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i1
	if i1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bH:
	pf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pg = m.G12
	if pf == pg {
		goto d8
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i8 = ph
	i9 = -2147483647
	ja = ha
	aW = n
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	jb = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pi
	aq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[147])))
	if aq != 0 {
		goto ea
	}
	ef = aV
	eg = d7
	eh = aW
	goto al
d8:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	ee = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i4 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = i4 + 1
eb:
	i5 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < i5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = i5 + 1
ec:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto bI
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bI:
	i8 = cb
	i9 = 2
	ja = b + 16
	aW = ee
	goto d9
ea:
	jc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jc {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jc + 1
ed:
	pj = m.Env.PyObject_Vectorcall(m, aW, ja, i9, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pj
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc == 0 {
		goto an
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jd {
		goto an
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = je
	if je != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jf {
		goto bJ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jg
	if jg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jh {
		goto bK
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ji
	if ji != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bK:
	jj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jj {
		goto bL
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jk
	if jk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cd != 0 {
		goto dM
	}
	jl = 0
	ef = jl
	eg = d7
	eh = jl
	goto al
dK:
	p1 = m.Env.PyObject_GetAttr(m, g, jP)
	a = m.M
	au = p1
	goto dL
h:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jV
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cf == jV {
		goto ao
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jW {
		goto ao
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jX
	if jX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ao:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	pA = m.G9
	cg = 310
	if jZ == jY {
		a4 = cg
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(pA)))
	if at == af {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(pB)+84))
	if j0&67108864 == 0 {
		goto ee
	}
	pC = Fn11150(m, at, af)
	a = m.M
	ep = pC
bM:
	if ep == 0 {
		a4 = cg
		goto f
	}
ap:
	j5 = m.G1
	Fn11015(m, j5+103505, 310, j5+2158)
	a = m.M
	Fn11137(m, ce, b+76, b+72, b+68)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j6 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j6 + 1
ef:
	j7 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[118])))
	eq = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[125])))
	pL = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, pK, eq, pL)
	a = m.M
	if bo == 0 {
		goto eg
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j8 {
		u = bo
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = j8 + 1
	u = bo
bN:
	er = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pP = m.G27
	if er != pP {
		goto eh
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kb {
		W = l
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kb + 1
	W = l
	goto ae
bO:
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jU
	if jU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
ei:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jS {
		goto h
	}
	jT = jS
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto h
ej:
	jR = *(*int32)(unsafe.Add(a, uint32(h)))
	if jR < 1073741824 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto h
dJ:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	ei = pk
el:
	ar = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ar == 0 {
		goto em
	}
	pl = m.G5
	if ar != pl {
		goto en
	}
em:
	jr = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if jr != 0 {
		ei = jr
		goto el
	}
	ej = 0
	aX = ej
	U = ej
	V = ej
eo:
	pn = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[134])))
	po = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if jv == 0 {
		goto ep
	}
	pp = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l1, ju)
	a = m.M
	h = pp
eq:
	if h == 0 {
		goto bP
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jw {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jw + 1
er:
	pr = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[148])))
	ps = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if jy == 0 {
		goto es
	}
	pt = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, g, jx)
	a = m.M
	as = pt
et:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	aY = m.Env.PyObject_VectorcallMethod(m, pw, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	jz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jz {
		goto bQ
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jA
	if jA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bQ:
	jB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jB {
		goto bR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jD {
		goto bS
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jE
	if jE != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bS:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jF
	if aY == jF {
		goto bP
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jG {
		goto bT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jH
	if jH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bT:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jI
	if U == jI {
		goto aq
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jJ {
		goto aq
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jK
	if jK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	if aX == 0 {
		goto ar
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto ar
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	if V == 0 {
		H = aY
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jN {
		H = aY
		goto o
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jO
	if jO != 0 {
		H = aY
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = aY
	goto o
en:
	js = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < js {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = js + 1
eu:
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jt {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jt + 1
ev:
	pm = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	aX = ar
	U = ek
	V = pm
	goto eo
ep:
	pq = m.Env.PyObject_GetAttr(m, l1, ju)
	a = m.M
	h = pq
	goto eq
es:
	pu = m.Env.PyObject_GetAttr(m, g, jx)
	a = m.M
	as = pu
	goto et
ek:
	el = jR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	if el == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jT = el
	goto bO
ee:
	pD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+84))
	if -1 < pE {
		goto p
	}
	if -1 < j0 {
		goto p
	}
	pF = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if pF&1073741824 == 0 {
		goto p
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if pG&64 == 0 {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if em == 0 {
		goto ew
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if j1 < 1 {
		a4 = cg
		goto f
	}
	j2 = j1
	en = em + 16
ex:
	pH = *(*int32)(unsafe.Add(a, uint32(en)))
	if pH == af {
		goto ap
	}
	j3 = j2 + -1
	if j3 == 0 {
		a4 = cg
		goto f
	}
	j2 = j3
	en = en + 4
	goto ex
p:
	pJ = m.Env.PyErr_GivenExceptionMatches(m, at, af)
	a = m.M
	ep = pJ
	goto bM
ew:
	eo = at
ey:
	if eo == 0 {
		goto ez
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(eo)+128))
	if j4 != af {
		eo = j4
		goto ey
	}
	goto ap
ez:
	pI = m.G24
	ep = base.B2i32(af == pI)
	goto bM
eg:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto eA
	}
	pM = m.G22
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, j9, pN)
	a = m.M
	if pO == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eA:
	ka = Fn11018(m, eq)
	a = m.M
	if ka == 0 {
		goto ad
	}
	u = ka
	goto bN
eh:
	pQ = m.G26
	if er != pQ {
		goto eB
	}
	pR = m.G26
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+44))
	pT = m.T0[pS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ch = pT
bU:
	if ch != 0 {
		W = ch
		goto ae
	}
	a1 = 0
	a2 = u
	goto T
eB:
	pU = m.G10
	if er == pU {
		pV = m.G10
		pW = *(*int32)(unsafe.Add(a, uint32(pV)+44))
		pX = m.T0[pW].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		ch = pX
		goto bU
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[124])))
	p0 = m.Env.PyObject_Format(m, l, pZ)
	a = m.M
	ch = p0
	goto bU
do:
	kl = kk + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = kl
	e3 = f
	e4 = b
	dd = kl
	de = f
	e5 = c
	e6 = y
	e7 = z
	e8 = A
	e9 = B
	goto C
dm:
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	et = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < kq {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = kq + 1
eC:
	kr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kr {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = kr + 1
eD:
	ks = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ks {
		goto bV
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kt
	if kt != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	a0 = et
	br = es
	ku = 2
	kv = b + 8
	goto dn
dk:
	ev = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < kL {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = kL + 1
eE:
	bv = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if bv != 0 {
		goto eF
	}
	ew = 0
bW:
	kO = X
	bw = ew
	bx = ev
	goto dl
eF:
	kM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kM {
		ew = bv
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kM + 1
	ew = bv
	goto bW
S:
	ez = ey
	eA = a4
	eB = 0
	goto P
bY:
	qb = *(*int32)(unsafe.Add(a, uint32(a5)))
	e3 = 0
	e4 = ak
	dd = qb
	de = a5
	e5 = bG
	e6 = bE
	e7 = bF
	e8 = bH
	e9 = bI
	goto C
}
