//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p39"
	"unsafe"
)

func Fn1104(m *base.Module, l0 int32) int32 {
	a := m.M
	var lF, b, d5, d6, lG, cR, lH, bl, d7, d8, lI, lJ, lK, d9, af, lL int32
	var lM, cS, cT, ea, eb, ec, ed, bm, ee, ef, a4, eg, d, eh, ei, ej int32
	var ek, cU, aH, el, lN, cV, lO, bn, em, en, lP, lQ, lR, eo, aI, ep int32
	var eq, er, es, et, eu, ev, ew, lS, cW, lT, bo, ex, ey, lU, lV, lW int32
	var ez, ag, lX, lY, cX, cY, eA, eB, eC, eD, eE, a5, bp, eF, q, eG int32
	var eH, eI, eJ, eK, lZ, l1, eL, eM, ck, eN, l2, eO, cZ, eP, eQ, bq int32
	var l3, l4, l5, l6, c0, eR, eS, eT, l7, l8, l9, cl, eU, c1, eV, c2 int32
	var eW, eX, br, bs, eY, eZ, F, e0, e1, ma, c3, aJ, bt, e2, mb, mc int32
	var e3, e4, e5, e6, e7, O, w, e8, e9, md, me, fa, cm, fb, mf, mg int32
	var mh, mi, fc, cn, fd, fe, f, c, mj, mk, ml, mm, ff, fg, fh, mn int32
	var mo, an, mp, fi, mq, fj, mr, ms, ah, fk, fl, mt, mu, c4, c5, fm int32
	var fn, fo, fp, fq, bu, c6, fr, mv, mw, bv, fs, ft, co, fu, fv, fw int32
	var cp, t, mx, fx, my, mz, mA, mB, bw, c7, fy, fz, mC, fA, mD, mE int32
	var mF, mG, mH, fB, mI, fC, mJ, bx, fD, mK, fE, cq, fF, fG, mL, mM int32
	var ao, mN, fH, mO, fI, mP, mQ, L, fJ, fK, mR, cr, fL, fM, mS, mT int32
	var ap, fN, fO, fP, fQ, mU, mV, fR, mW, mX, mY, mZ, m0, m1, c8, c9 int32
	var fS, fT, fU, fV, da, fW, by, fX, bz, fY, fZ, f0, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, m2, m3, m4, m5, m6, m7, m8, l, f8, f9, ga, m9 int32
	var db, na, bA, gb, gc, nb, nc, nd, gd, G, ne, ge, nf, gf, dc, ng int32
	var nh, dd, gg, ni, nj, nk, nl, gh, gi, P, gj, gk, nm, nn, gl, ct int32
	var gm, no, gn, np, nq, nr, de, cu, gp, gq, gr, gs, gt, ns, df, nt int32
	var bB, gu, gv, nu, nv, nw, gw, ai, nx, ny, dg, dh, gx, gy, gz, gA int32
	var bC, a6, gB, gC, Q, gD, gE, gF, gG, nz, nA, nB, nC, gH, gI, gJ int32
	var gK, gL, cv, gM, gN, gO, aK, gP, nD, di, nE, bD, gQ, gR, nF, nG int32
	var nH, gS, aL, gT, gU, gV, gW, gX, gY, gZ, nI, dj, nJ, bE, g0, g1 int32
	var nK, nL, nM, g2, aj, nN, nO, dk, dl, g3, g4, g5, g6, bF, g7, a7 int32
	var g8, r, g9, ha, hb, hc, hd, nP, nQ, he, hf, cw, hg, nR, hh, dm int32
	var hi, hj, bG, nS, nT, nU, nV, dn, hk, hl, hm, nW, nX, nY, cx, hn int32
	var do, ho, hp, hq, dp, bH, bI, hr, hs, H, ht, hu, nZ, dq, aM, bJ int32
	var n0, n1, hv, hw, hx, hy, hz, aN, a8, hA, hB, n2, ak, a9, hC, n3 int32
	var dr, n4, bK, hD, hE, n5, n6, n7, hF, al, n8, n9, ds, dt, hG, hH int32
	var hI, hJ, ba, bL, hK, hL, v, hM, hN, hO, hP, hQ, oa, ob, hR, hS int32
	var cy, hT, oc, hU, du, hV, hW, bM, od, oe, of, og, dv, hX, hY, hZ int32
	var oh, oi, oj, cz, h0, dw, h1, dx, h2, h3, bN, bO, h4, h5, I, h6 int32
	var h7, ok, dy, aO, bP, ol, om, h8, h9, ia, ib, ic, k, n, id, ie int32
	var on, ig, oo, op, aq, oq, or, dz, dA, ih, ii, ij, ik, bQ, il, dB int32
	var im, R, in, io, os, ot, ou, ov, ip, iq, ir, is, it, cA, iu, iv int32
	var dC, aP, iw, ow, ox, bb, ix, iy, iz, iA, iB, iC, iD, oy, oz, ar int32
	var oA, oB, dD, dE, iE, iF, iG, iH, iI, dF, bR, iJ, p, iK, iL, iM int32
	var oC, oD, iN, iO, cB, iP, oE, iQ, dG, iR, iS, bS, oF, oG, oH, oI int32
	var dH, iT, iU, iV, oJ, oK, oL, cC, iW, dI, iX, iY, iZ, dJ, bT, bU int32
	var i0, i1, J, i2, i3, oM, dK, aQ, bV, i4, oN, oO, i5, i6, i7, i8 int32
	var i9, aR, bc, ja, jb, jc, jd, oP, j, e, je, oQ, oR, as, oS, oT int32
	var dL, dM, jf, jg, jh, ji, jj, dN, bW, jk, S, jl, jm, oU, oV, oW int32
	var oX, jn, jo, jp, jq, jr, cD, js, jt, dO, u, oY, ju, oZ, o0, o1 int32
	var o2, bX, dP, jv, jw, o3, jx, o4, o5, o6, o7, o8, jy, o9, jz, pa int32
	var bY, jA, jB, pb, jC, cE, jD, jE, pc, pd, at, pe, jF, pf, jG, pg int32
	var ph, N, jH, jI, pi, cF, jJ, pj, pk, au, jK, pl, pm, jL, pn, po int32
	var pp, pq, pr, ps, dQ, dR, jM, jN, jO, jP, jQ, jR, dS, bZ, b0, jS int32
	var jT, jU, jV, cG, jW, jX, jY, pt, pu, bd, jZ, pv, pw, be, j0, j1 int32
	var px, j2, j3, j4, j5, j6, py, pz, pA, pB, pC, pD, pE, o, j7, j8 int32
	var pF, pG, pH, pI, j9, ka, dT, aS, pJ, pK, bf, kb, kc, kd, ke, kf int32
	var kg, pL, pM, av, pN, pO, dU, dV, kh, ki, kj, kk, b1, kl, dW, km int32
	var s, kn, ko, kp, pP, pQ, kq, kr, cH, ks, pR, kt, dX, ku, kv, b2 int32
	var pS, pT, pU, pV, dY, kw, kx, ky, pW, pX, pY, cI, kz, dZ, kA, kB int32
	var kC, d0, b3, b4, kD, kE, K, kF, kG, pZ, d1, aT, b5, kH, p0, p1 int32
	var kI, kJ, kK, kL, kM, aU, bg, kN, kO, kP, kQ, p2, aV, cJ, cK, kR int32
	var kS, kT, kU, kV, p3, kW, kX, p4, p5, p6, kY, kZ, k0, p7, k1, k2 int32
	var p8, p9, qa, k3, k4, k5, qb, k6, k7, qc, qd, qe, d2, d3, k8, k9 int32
	var la, qf, lb, lc, qg, qh, qi, ld, le, lf, lg, b6, b7, b8, b9, ca int32
	var cb, d4, x, y, z, lh, li, lj, qj, lk, ll, qk, ql, qm, lm, cc int32
	var cd, ce, cf, g, h, i, ln, lo, aw, ax, ay, az, aA, lp, T, U int32
	var V, W, X, Y, Z, lq, lr, aB, aC, aD, aE, aF, aG, aW, aX, aY int32
	var aZ, a0, a1, ls, lt, aa, ab, ac, ad, ae, A, B, C, D, E, lu int32
	var lv, cg, ch, ci, cj, bh, bi, bj, bk, lw, lx, cL, cM, cN, ly, a2 int32
	var am, a3, lz, lA, lB, lC, cO, cP, lD, lE, cQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l6, l9, mZ, m6, nV, nY, og, oj, oI, oL, pq, pC, pV, pY, p6, qa
	_, _, _ = qe, qi, qm
	lF = m.G0
	b = lF - 320
	m.G0 = b
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5 + 1
bW:
	d6 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[0])))
	cR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	lH = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cR, lH)
	a = m.M
	if bl == 0 {
		goto bX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		af = bl
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d7 + 1
	af = bl
M:
	lL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lM = m.G32
	if lL == lM {
		goto bY
	}
	bm = af
	ee = b + 312
	ef = -2147483648
	a4 = 0
bZ:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	d = Fn772(m, bm, ee, ef)
	a = m.M
	if a4 == eg {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto x
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ej {
		goto N
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	if ek != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if d == 0 {
		goto y
	}
	cU = 0
	aH = Fn948(m, l0, cU, cU)
	a = m.M
	if aH != 0 {
		goto b0
	}
	g = l0
	h = 0
	i = 1614
a:
	ln = m.G1
	Fn780(m, ln+53705, i, ln+2244)
	a = m.M
	a2 = g
	am = h
	a3 = cU
h:
	lz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lz {
		goto O
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lA
	if lA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if am == 0 {
		goto z
	}
	lB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lB {
		goto z
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lC
	if lC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if a2 == 0 {
		cQ = a3
		goto A
	}
	cO = a2
	cP = a3
b1:
	lD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lD {
		cQ = cP
		goto A
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lE
	if lE != 0 {
		cQ = cP
		goto A
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	cQ = cP
A:
	m.G0 = b + 320
	return cQ
l:
	ly = m.G1
	Fn780(m, ly+53705, cN, ly+2244)
	a = m.M
	a2 = cL
	am = cM
	a3 = 0
	goto h
m:
	lw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lw {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lx
	if lx != 0 {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	cL = bh
	cM = bi
	cN = bj
	goto l
n:
	if cj == 0 {
		cL = cg
		cM = ch
		cN = ci
		goto l
	}
	bh = cg
	bi = ch
	bj = ci
	bk = cj
	goto m
c:
	lu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lu {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lv
	if lv != 0 {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cg = A
	ch = C
	ci = D
	cj = E
	goto n
d:
	if ab == 0 {
		cg = aa
		ch = ac
		ci = ad
		cj = ae
		goto n
	}
	A = aa
	B = ab
	C = ac
	D = ad
	E = ae
	goto c
i:
	ls = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ls {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lt
	if lt != 0 {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	ab = aX
	ac = aZ
	ad = a0
	ae = a1
	goto d
g:
	if aD == 0 {
		aa = aB
		ab = aC
		ac = aE
		ad = aF
		ae = aG
		goto d
	}
	aW = aB
	aX = aC
	aY = aD
	aZ = aE
	a0 = aF
	a1 = aG
	goto i
e:
	lq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lq {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lr
	if lr != 0 {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = T
	aC = U
	aD = V
	aE = X
	aF = Y
	aG = Z
	goto g
f:
	lp = 0
	T = aw
	U = lp
	V = ax
	W = ay
	X = az
	Y = aA
	Z = lp
	goto e
P:
	lo = 0
	aw = l0
	ax = lo
	ay = aH
	az = lo
	aA = 1614
	goto f
B:
	g = l0
	h = 0
	i = 1615
	goto a
j:
	A = cc
	B = cd
	C = ce
	D = cf
	E = 0
	goto c
Q:
	li = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < li {
		goto R
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lj
	if lj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	qj = Fn1035(m)
	a = m.M
	if qj != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lh
	lk = m.G1
	if aJ != 0 {
		goto b3
	}
	ll = 29262
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lk + ll
	qk = m.G34
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_Format(m, ql, lk+55352, b+288)
	a = m.M
b2:
	lm = 0
	aB = l0
	aC = lm
	aD = aJ
	aE = 0
	aF = 1615
	aG = lm
	goto g
b:
	g = x
	h = z
	i = y
	goto a
S:
	x = O
	y = 1616
	z = w
	goto b
T:
	if fh != 0 {
		goto b5
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[2])))
	an = Fn769(m, mo)
	a = m.M
	if an != 0 {
		goto b6
	}
	x = f
	y = 1618
	z = c
	goto b
y:
	fg = m.G1
	Fn780(m, fg+53705, 1613, fg+2244)
	a = m.M
	cO = l0
	cP = 0
	goto b1
bX:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto b7
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, d8, lJ)
	a = m.M
	if lK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d9 = Fn783(m, cR)
	a = m.M
	if d9 == 0 {
		goto y
	}
	af = d9
	goto M
bY:
	cS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ea {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ea + 1
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	bm = cS
	ee = b + 308
	ef = 1
	a4 = cT
	goto bZ
b0:
	el = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[0])))
	cV = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[3])))
	lO = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lN, cV, lO)
	a = m.M
	if bn == 0 {
		goto ca
	}
	em = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < em {
		aI = bn
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = em + 1
	aI = bn
V:
	ep = 0
	eq = m.Env.PySequence_Contains(m, aI, aH)
	a = m.M
	if ep <= eq {
		goto cb
	}
	er = 0
	T = l0
	U = aI
	V = er
	W = aH
	X = ep
	Y = 1614
	Z = er
	goto e
ca:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cc
	}
	lP = m.G20
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, en, lQ)
	a = m.M
	if lR == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eo = Fn783(m, cV)
	a = m.M
	if eo == 0 {
		goto P
	}
	aI = eo
	goto V
cb:
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if eq == 1 {
		goto cd
	}
	f = l0
	c = 0
k:
	mj = m.G26
	if f == mj {
		goto Y
	}
	mk = m.G14
	if f == mk {
		goto Y
	}
	ml = m.G5
	if f != ml {
		goto ce
	}
Y:
	mm = m.G26
	fh = base.B2i32(f == mm)
	goto T
cd:
	ew = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[0])))
	cW = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[4])))
	lT = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cW, lT)
	a = m.M
	if bo == 0 {
		goto cf
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ex {
		ag = bo
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex + 1
	ag = bo
Z:
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lY = m.G32
	if lX == lY {
		goto cg
	}
	eE = b + 312
	a5 = 0
	bp = ag
	eF = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	q = Fn772(m, bp, eE, eF)
	a = m.M
	if a5 == 0 {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eG {
		goto C
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eH
	if eH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		goto aa
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	if q == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G13
	if eK == lZ {
		goto ci
	}
	l1 = m.G11
	if eK != l1 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eL != 2 {
		bq = eL
		goto ab
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eN {
		eO = eM
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eN + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eO = l2
ck:
	cZ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if eP <= 1073741823 {
		c2 = cZ
		eW = eP
		eX = ck
		goto ac
	}
	br = cZ
	bs = ck
ad:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		O = br
		w = bs
		goto o
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ == 0 {
		e5 = q
		e6 = br
		e7 = bs
		goto ae
	}
	O = br
	w = bs
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
af:
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	me = m.G11
	if md != me {
		goto cl
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fa <= cm {
		goto ag
	}
	if cm <= fa>>1 {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fb + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm + 1
	mf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mf+cm<<2))) = w
	f = O
	c = w
	goto k
cf:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cn
	}
	lU = m.G20
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, ey, lV)
	a = m.M
	if lW == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	ez = Fn783(m, cW)
	a = m.M
	if ez == 0 {
		goto B
	}
	ag = ez
	goto Z
cg:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eA {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA + 1
co:
	eB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eB {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eB + 1
cp:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	eE = b + 308
	a5 = cY
	bp = cX
	eF = 2
	goto ch
ae:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	O = e6
	w = e7
	goto o
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto ai
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	ma = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ma)+112))
	aJ = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aJ != 0 {
		goto cr
	}
	lh = 0
	goto Q
aj:
	cc = l0
	cd = q
	ce = 0
	cf = 1615
	goto j
cj:
	F = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if F != 0 {
		goto cq
	}
	goto aj
ac:
	*(*int32)(unsafe.Add(a, uint32(c2))) = eW + 1
	br = c2
	bs = eX
	goto ad
cs:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eU + 1
ct:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= eV {
		br = c1
		bs = cl
		goto ad
	}
	c2 = c1
	eW = eV
	eX = cl
	goto ac
ab:
	if bq < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	l3 = m.G1
	l4 = m.G34
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+106534, b+256)
	a = m.M
	goto aj
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eQ == 2 {
		goto cs
	}
	bq = eQ
	goto ab
cu:
	c0 = 0
	eR = 1615
	if bq < c0 {
		cc = l0
		cd = q
		ce = c0
		cf = eR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	eS = m.G1
	if bq == 1 {
		goto cv
	}
	eT = 29262
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eS + eT
	l7 = m.G34
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, eS+55352, b+272)
	a = m.M
	cc = l0
	cd = q
	ce = c0
	cf = eR
	goto j
cv:
	eT = 107070
	goto cw
cr:
	bt = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bt == 0 {
		lh = 1
		goto Q
	}
	e2 = 0
	mb = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	mc = Fn1038(m, mb, 2)
	a = m.M
	if !(e2 <= mc) {
		T = l0
		U = 0
		V = aJ
		W = bt
		X = e2
		Y = 1615
		Z = F
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e3 {
		O = bt
		w = aJ
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e4
	if e4 != 0 {
		O = bt
		w = aJ
		goto o
	}
	e5 = F
	e6 = bt
	e7 = aJ
	goto ae
cl:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	fc = 0
	cn = m.Env.PyObject_VectorcallMethod(m, mi, b+308, int32(-2147483646), fc)
	a = m.M
	if cn == fc {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fd {
		f = O
		c = w
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fe
	if fe != 0 {
		f = O
		c = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	f = O
	c = w
	goto k
ag:
	mg = m.Env.PyList_Append(m, d, w)
	a = m.M
	if 0 <= mg {
		f = O
		c = w
		goto k
	}
	goto S
ce:
	ff = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ff {
		fh = ff
		goto T
	}
	x = f
	y = 1617
	z = c
	goto b
p:
	d4 = 0
	if b8 == d4 {
		aB = b6
		aC = d4
		aD = b7
		aE = b9
		aF = ca
		aG = cb
		goto g
	}
	T = b6
	U = d4
	V = b7
	W = b8
	X = b9
	Y = ca
	Z = cb
	goto e
cx:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	if f6 == 0 {
		goto cy
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		goto cz
	}
cy:
	m2 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = m2
	m3 = m.G1
	m4 = m.G16
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_Format(m, m5, m3+71406, b)
	a = m.M
	x = f
	y = 1622
	z = c
	goto b
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mU = m.G33
	if fQ == mU {
		goto ak
	}
	mV = m.G5
	if ap == mV {
		goto ak
	}
	fR = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	mX = m.G16
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, fR+29027, b+240)
	a = m.M
	b6 = f
	b7 = L
	b8 = ap
	b9 = c
	ca = 1621
	cb = 0
	goto p
al:
	aW = f
	aX = 0
	aY = fN
	aZ = c
	a0 = fO
	a1 = fP
	goto i
b5:
	cp = 0
	t = Fn948(m, f, cp, cp)
	a = m.M
	if t != 0 {
		goto cB
	}
	x = f
	y = 1619
	z = c
	goto b
b6:
	mp = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[6])))
	mq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fj == 0 {
		goto cC
	}
	mr = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, an, fi)
	a = m.M
	ah = mr
cD:
	if ah != 0 {
		goto cE
	}
	fN = an
	fO = 1618
	fP = 0
	goto al
cC:
	ms = m.Env.PyObject_GetAttr(m, an, fi)
	a = m.M
	ah = ms
	goto cD
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	mt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mu = m.G32
	if mt == mu {
		goto cF
	}
	fq = b + 312
	bu = ah
	c6 = 0
	fr = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c6
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	bv = Fn772(m, bu, fq, fr)
	a = m.M
	Fn746(m, c6)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	co = 1618
	if bv == 0 {
		x = f
		y = co
		z = c
		goto b
	}
	fu = 0
	Fn815(m, bv, fu, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fv {
		x = f
		y = co
		z = c
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fw
	if fw != 0 {
		x = f
		y = co
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	x = f
	y = co
	z = c
	goto b
cF:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fm {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fm + 1
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fn {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fn + 1
cI:
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	fq = b + 308
	bu = c4
	c6 = c5
	fr = 2
	goto cG
cB:
	mx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[8])))
	if t == fx {
		cq = cp
		goto D
	}
	my = m.G5
	if t == my {
		goto ap
	}
	mz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mA = m.G33
	if mz != mA {
		goto cJ
	}
	mB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if mB != 1 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = bw & 32
	fy = int32(uint32(bw)>>2) & 7
	if fy == 1 {
		goto cK
	}
	if fy != 2 {
		goto cL
	}
	if c7 == 0 {
		goto cM
	}
	if bw&64 != 0 {
		goto cN
	}
	fz = 28
cO:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(t+fz))))
	bx = mC
q:
	if bx == 91 {
		cq = cp
		goto D
	}
ap:
	cq = 1
D:
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	if cq == 0 {
		goto cx
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[2])))
	ao = Fn769(m, mM)
	a = m.M
	if ao != 0 {
		goto cP
	}
	x = f
	y = 1620
	z = c
	goto b
cJ:
	fD = 0
	mK = m.Env.PyObject_RichCompare(m, t, fx, int32(3))
	a = m.M
	fE = Fn963(m, mK)
	a = m.M
	if fD <= fE {
		cq = fE
		goto D
	}
	aa = f
	ab = t
	ac = c
	ad = 1619
	ae = fD
	goto d
cL:
	if c7 == 0 {
		goto cQ
	}
	if bw&64 != 0 {
		goto cR
	}
	fB = 28
cS:
	fC = t + fB
cT:
	mJ = *(*int32)(unsafe.Add(a, uint32(fC)))
	bx = mJ
	goto q
cM:
	mG = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(mG))))
	bx = mH
	goto q
cK:
	if c7 == 0 {
		goto cU
	}
	if bw&64 != 0 {
		goto cV
	}
	fA = 28
cW:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(t+fA))))
	bx = mD
	goto q
cN:
	fz = 20
	goto cO
cU:
	mE = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	bx = mF
	goto q
cV:
	fA = 20
	goto cW
cQ:
	mI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fC = mI
	goto cT
cR:
	fB = 20
	goto cS
cP:
	mN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[6])))
	mO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if fI == 0 {
		goto cX
	}
	mP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, ao, fH)
	a = m.M
	L = mP
cY:
	if L != 0 {
		goto cZ
	}
	aw = f
	ax = 0
	ay = ao
	az = c
	aA = 1620
	goto f
cX:
	mQ = m.Env.PyObject_GetAttr(m, ao, fH)
	a = m.M
	L = mQ
	goto cY
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	mR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	fL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fL {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fL + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cr
	fM = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[10])))
	ap = m.Env.PyObject_VectorcallMethod(m, mT, b+308, int32(-2147483646), fM)
	a = m.M
	Fn746(m, cr)
	a = m.M
	if ap != 0 {
		goto cA
	}
	fN = L
	fO = 1621
	fP = fM
	goto al
ak:
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m1 = m.G32
	if m0 == m1 {
		goto c1
	}
	da = 0
	fW = b + 312
	by = L
	fX = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ap
	bz = Fn772(m, by, fW, fX)
	a = m.M
	Fn746(m, da)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fY {
		goto as
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fZ
	if fZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	f0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	cs = 1620
	if bz == 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	f2 = 0
	Fn815(m, bz, f2, f2)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		x = f
		y = cs
		z = c
		goto b
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	x = f
	y = cs
	z = c
	goto b
c1:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fS + 1
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fT + 1
c4:
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	da = c9
	fW = b + 308
	by = c8
	fX = 2
	goto c2
cz:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[11])))
	l = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, f, m8)
	a = m.M
	if l == 0 {
		x = f
		y = 1622
		z = c
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	ga = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[0])))
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[12])))
	na = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m9, db, na)
	a = m.M
	if bA == 0 {
		goto c5
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gb {
		G = bA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb + 1
	G = bA
aw:
	ne = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[13])))
	nf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nf)+64))
	if gf == 0 {
		goto c6
	}
	dc = 1623
	ng = m.G1
	nh = m.Env.Py_EnterRecursiveCall(m, ng+14230)
	a = m.M
	if nh == 0 {
		goto c7
	}
	A = l
	B = G
	C = c
	D = dc
	E = 0
	goto c
ax:
	g = l
	h = c
	i = 1623
	goto a
c5:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto c8
	}
	nb = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gc, nc)
	a = m.M
	if nd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gd = Fn783(m, db)
	a = m.M
	if gd == 0 {
		goto ax
	}
	G = gd
	goto aw
ay:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto az
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = m.G11
	if nm != nn {
		goto c9
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gl <= ct {
		goto aA
	}
	if ct <= gl>>1 {
		goto aA
	}
	gm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gm + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct + 1
	no = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(no+ct<<2))) = P
r:
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aB
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	gt = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[0])))
	df = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[14])))
	nt = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ns, df, nt)
	a = m.M
	if bB == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gu {
		ai = bB
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gu + 1
	ai = bB
aC:
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G32
	if nx == ny {
		goto dc
	}
	bC = ai
	a6 = 0
	gB = b + 312
	gC = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a6
	Q = Fn772(m, bC, gB, gC)
	a = m.M
	if a6 == 0 {
		goto E
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gD {
		goto E
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gE
	if gE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto aD
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aD:
	if Q == 0 {
		goto F
	}
	nz = m.G26
	if Q == nz {
		goto aE
	}
	nA = m.G14
	if Q == nA {
		goto aE
	}
	nB = m.G5
	if Q != nB {
		goto de
	}
aE:
	nC = m.G26
	gJ = base.B2i32(Q == nC)
df:
	gK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gK {
		goto aF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gL
	if gL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	if gJ == 0 {
		goto dg
	}
	cv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dh
	}
	g = l
	h = c
	i = 1625
	goto a
c6:
	gh = 0
	gi = m.Env.PyObject_Call(m, G, ge, gh)
	a = m.M
	if gi != 0 {
		P = gi
		goto ay
	}
	A = l
	B = G
	C = c
	D = 1623
	E = gh
	goto c
c7:
	dd = 0
	gg = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, G, ge, dd)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gg != 0 {
		P = gg
		goto ay
	}
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni != 0 {
		A = l
		B = G
		C = c
		D = dc
		E = dd
		goto c
	}
	nj = m.G1
	nk = m.G24
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	m.Env.PyErr_SetString(m, nl, nj+53042)
	a = m.M
	A = l
	B = G
	C = c
	D = dc
	E = dd
	goto c
aG:
	aW = l
	aX = 0
	aY = le
	aZ = c
	a0 = lf
	a1 = lg
	goto i
aH:
	le = P
	lf = 1623
	lg = ld
	goto aG
c9:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	de = 0
	cu = m.Env.PyObject_VectorcallMethod(m, nr, b+308, int32(-2147483646), de)
	a = m.M
	if cu == de {
		ld = de
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto r
aA:
	gn = 0
	np = m.Env.PyList_Append(m, d, P)
	a = m.M
	if gn <= np {
		goto r
	}
	ld = gn
	goto aH
F:
	g = l
	h = c
	i = 1624
	goto a
db:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto di
	}
	nu = m.G20
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, gv, nv)
	a = m.M
	if nw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gw = Fn783(m, df)
	a = m.M
	if gw == 0 {
		goto F
	}
	ai = gw
	goto aC
dc:
	dg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gx + 1
dj:
	gy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gy + 1
dk:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	bC = dg
	a6 = dh
	gB = b + 308
	gC = 3
	goto dd
de:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gH <= gI {
		gJ = gI
		goto df
	}
	aB = l
	aC = gH
	aD = Q
	aE = c
	aF = 1624
	aG = 0
	goto g
dg:
	gO = 0
	aK = Fn948(m, l, gO, gO)
	a = m.M
	if aK != 0 {
		goto dl
	}
	g = l
	h = c
	i = 1626
	goto a
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gM + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = d
	gN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gN + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = l
	a2 = l
	am = c
	a3 = cv
	goto h
dl:
	gP = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	di = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[15])))
	nE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nD, di, nE)
	a = m.M
	if bD == 0 {
		goto do
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gQ {
		aL = bD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ + 1
	aL = bD
aJ:
	gT = 0
	gU = m.Env.PySequence_Contains(m, aL, aK)
	a = m.M
	if gT <= gU {
		goto dp
	}
	T = l
	U = gT
	V = aK
	W = aL
	X = c
	Y = 1626
	Z = 0
	goto e
aK:
	le = aK
	lf = 1626
	lg = 0
	goto aG
do:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dq
	}
	nF = m.G20
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, gR, nG)
	a = m.M
	if nH == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	gS = Fn783(m, di)
	a = m.M
	if gS == 0 {
		goto aK
	}
	aL = gS
	goto aJ
dp:
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gV {
		goto aL
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gW
	if gW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto aM
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aM:
	if gU == 1 {
		goto dr
	}
	ak = l
	a9 = c
ds:
	hC = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[0])))
	dr = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[16])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dr, n4)
	a = m.M
	if bK == 0 {
		goto dt
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hD {
		al = bK
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hD + 1
	al = bK
aN:
	n8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	n9 = m.G32
	if n8 == n9 {
		goto du
	}
	ba = 0
	bL = al
	hK = b + 312
	hL = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ba
	v = Fn772(m, bL, hK, hL)
	a = m.M
	if ba == 0 {
		goto G
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hM {
		goto G
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hN
	if hN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
G:
	hO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if v == 0 {
		goto H
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oa = m.G13
	if hQ == oa {
		goto dw
	}
	ob = m.G11
	if hQ != ob {
		goto dx
	}
	hR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hR != 2 {
		bM = hR
		goto aP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hT {
		hU = hS
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hT + 1
	oc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hU = oc
dy:
	du = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(du)))
	if hV <= 1073741823 {
		dx = du
		h2 = hV
		h3 = cy
		goto aQ
	}
	bN = du
	bO = cy
aR:
	h4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h4 {
		k = bN
		n = bO
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h5
	if h5 == 0 {
		ia = bN
		ib = v
		ic = bO
		goto aS
	}
	k = bN
	n = bO
s:
	Fn746(m, a9)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto aT
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ie
	if ie != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	on = Fn1026(m, d, n)
	a = m.M
	if on != -1 {
		goto dz
	}
	g = k
	h = n
	i = 1630
	goto a
I:
	g = l
	h = c
	i = 1627
	goto a
aU:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k9 {
		goto aV
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = la
	if la != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	qf = Fn1035(m)
	a = m.M
	if qf != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k8
	lb = m.G1
	if aM != 0 {
		goto dB
	}
	lc = 29262
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lb + lc
	qg = m.G34
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, lb+55352, b+224)
	a = m.M
dA:
	aa = l
	ab = aM
	ac = c
	ad = 1627
	ae = 0
	goto d
H:
	g = ak
	h = a9
	i = 1629
	goto a
J:
	aw = ak
	ax = d2
	ay = v
	az = a9
	aA = d3
	goto f
aW:
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k4 {
		goto aX
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k5
	if k5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	qb = Fn1035(m)
	a = m.M
	if qb != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k3
	k6 = m.G1
	if aO != 0 {
		goto dE
	}
	k7 = 29262
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6 + k7
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, k6+55352, b+176)
	a = m.M
dD:
	aa = ak
	ab = aO
	ac = a9
	ad = 1629
	ae = 0
	goto d
aY:
	is = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < is {
		goto aZ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = it
	if it != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if ir == 0 {
		goto dG
	}
	cA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cA != 0 {
		goto dH
	}
	g = k
	h = n
	i = 1632
	goto a
dI:
	g = a8
	h = aN
	i = 1628
	goto a
dr:
	gZ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	dj = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[17])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dj, nJ)
	a = m.M
	if bE == 0 {
		goto dJ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		aj = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = g0 + 1
	aj = bE
a0:
	nN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nO = m.G32
	if nN == nO {
		goto dK
	}
	bF = aj
	g7 = b + 312
	a7 = 0
	g8 = -2147483647
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a7
	r = Fn772(m, bF, g7, g8)
	a = m.M
	if a7 == 0 {
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto K
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	hb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hb {
		goto a1
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hc
	if hc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a1:
	if r == 0 {
		goto I
	}
	hd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nP = m.G13
	if hd == nP {
		goto dM
	}
	nQ = m.G11
	if hd != nQ {
		goto dN
	}
	he = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if he != 2 {
		bG = he
		goto a2
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hg {
		hh = hf
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hg + 1
	nR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hh = nR
dO:
	dm = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hi <= 1073741823 {
		hp = cw
		hq = hi
		dp = dm
		goto a3
	}
	bH = cw
	bI = dm
a4:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hr {
		aN = bH
		a8 = bI
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hs
	if hs == 0 {
		hx = bH
		hy = bI
		hz = r
		goto a5
	}
	aN = bH
	a8 = bI
t:
	Fn746(m, c)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	n2 = Fn1026(m, d, aN)
	a = m.M
	if n2 == -1 {
		goto dI
	}
	ak = a8
	a9 = aN
	goto ds
dJ:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dP
	}
	nK = m.G20
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, g1, nL)
	a = m.M
	if nM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	g2 = Fn783(m, dj)
	a = m.M
	if g2 == 0 {
		goto I
	}
	aj = g2
	goto a0
dK:
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g3 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g3 + 1
dQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < g4 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = g4 + 1
dR:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	bF = dk
	g7 = b + 308
	a7 = dl
	g8 = 2
	goto dL
a5:
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
	aN = hx
	a8 = hy
	goto t
dS:
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ht {
		goto a8
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hu
	if hu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	nZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	aM = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aM != 0 {
		goto dT
	}
	k8 = 0
	goto aU
a9:
	aw = l
	ax = 0
	ay = r
	az = c
	aA = 1627
	goto f
dN:
	H = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if H != 0 {
		goto dS
	}
	goto a9
a3:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hq + 1
	bH = hp
	bI = dp
	goto a4
dU:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hn {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hn + 1
dV:
	do = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= ho {
		bH = cx
		bI = do
		goto a4
	}
	hp = cx
	hq = ho
	dp = do
	goto a3
a2:
	if bG < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	nS = m.G1
	nT = m.G34
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+106534, b+192)
	a = m.M
	goto a9
dM:
	hj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hj == 2 {
		goto dU
	}
	bG = hj
	goto a2
dW:
	dn = 0
	hk = 1627
	if !(dn <= bG) {
		aw = l
		ax = dn
		ay = r
		az = c
		aA = hk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bG
	hl = m.G1
	if bG == 1 {
		goto dX
	}
	hm = 29262
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hl + hm
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hl+55352, b+208)
	a = m.M
	aw = l
	ax = dn
	ay = r
	az = c
	aA = hk
	goto f
dX:
	hm = 107070
	goto dY
dT:
	bJ = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bJ == 0 {
		k8 = 1
		goto aU
	}
	n0 = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n1 = Fn1038(m, n0, 2)
	a = m.M
	if !(0 <= n1) {
		aW = l
		aX = aM
		aY = bJ
		aZ = c
		a0 = 1627
		a1 = H
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		aN = aM
		a8 = bJ
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		aN = aM
		a8 = bJ
		goto t
	}
	hx = aM
	hy = bJ
	hz = H
	goto a5
dt:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dZ
	}
	n5 = m.G20
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, hE, n6)
	a = m.M
	if n7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hF = Fn783(m, dr)
	a = m.M
	if hF == 0 {
		goto H
	}
	al = hF
	goto aN
du:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hG {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hG + 1
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hH {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hH + 1
d1:
	hI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	ba = dt
	bL = ds
	hK = b + 308
	hL = 2
	goto dv
aS:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	k = ia
	n = ic
	goto s
d2:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ok)+112))
	aO = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aO != 0 {
		goto d3
	}
	k3 = 0
	goto aW
bc:
	d2 = 0
	d3 = 1629
	goto J
dx:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I != 0 {
		goto d2
	}
	goto bc
aQ:
	*(*int32)(unsafe.Add(a, uint32(dx))) = h2 + 1
	bN = dx
	bO = h3
	goto aR
d4:
	cz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h0 + 1
d5:
	dw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= h1 {
		bN = dw
		bO = cz
		goto aR
	}
	dx = dw
	h2 = h1
	h3 = cz
	goto aQ
aP:
	if bM < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	od = m.G1
	oe = m.G34
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, od+106534, b+144)
	a = m.M
	goto bc
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hW == 2 {
		goto d4
	}
	bM = hW
	goto aP
d6:
	dv = 0
	hX = 1629
	if bM < dv {
		d2 = dv
		d3 = hX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	hY = m.G1
	if bM == 1 {
		goto d7
	}
	hZ = 29262
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY + hZ
	oh = m.G34
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, hY+55352, b+160)
	a = m.M
	d2 = dv
	d3 = hX
	goto J
d7:
	hZ = 107070
	goto d8
d3:
	bP = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bP == 0 {
		k3 = 1
		goto aW
	}
	ol = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	om = Fn1038(m, ol, 2)
	a = m.M
	if !(0 <= om) {
		aW = ak
		aX = aO
		aY = bP
		aZ = a9
		a0 = 1629
		a1 = I
		goto i
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		k = bP
		n = aO
		goto s
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		k = bP
		n = aO
		goto s
	}
	ia = bP
	ib = I
	ic = aO
	goto aS
dz:
	ig = 1631
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[14])))
	aq = Fn769(m, op)
	a = m.M
	if aq == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	or = m.G32
	if oq == or {
		goto d9
	}
	bQ = aq
	il = b + 312
	dB = 0
	im = -2147483646
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dB
	R = Fn772(m, bQ, il, im)
	a = m.M
	Fn746(m, dB)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < in {
		goto bd
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = io
	if io != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bd:
	if R == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	os = m.G26
	if R == os {
		goto be
	}
	ot = m.G14
	if R == ot {
		goto be
	}
	ou = m.G5
	if R != ou {
		goto eb
	}
be:
	ov = m.G26
	ir = base.B2i32(R == ov)
	goto aY
d9:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ih {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = ih + 1
ec:
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
ed:
	ij = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ij {
		goto bf
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ik
	if ik != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	bQ = dz
	il = b + 308
	dB = dA
	im = 3
	goto ea
eb:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if ip <= iq {
		ir = iq
		goto aY
	}
	b6 = k
	b7 = 0
	b8 = R
	b9 = n
	ca = 1631
	cb = ip
	goto p
dG:
	dC = 0
	aP = Fn948(m, k, dC, dC)
	a = m.M
	if aP != 0 {
		goto ee
	}
	g = k
	h = n
	i = 1633
	goto a
dH:
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iu + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = d
	iv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iv + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = k
	a2 = k
	am = n
	a3 = cA
	goto h
ee:
	iw = 1633
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[15])))
	bb = Fn769(m, ox)
	a = m.M
	if bb == 0 {
		aw = k
		ax = dC
		ay = aP
		az = n
		aA = iw
		goto f
	}
	ix = 0
	iy = m.Env.PySequence_Contains(m, bb, aP)
	a = m.M
	if !(ix <= iy) {
		T = k
		U = bb
		V = ix
		W = aP
		X = n
		Y = iw
		Z = 0
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iz {
		goto bg
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iA
	if iA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bg:
	iB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iB {
		goto bh
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iC
	if iC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bh:
	if iy != 1 {
		j = k
		e = n
		goto eh
	}
	iD = 1634
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[17])))
	ar = Fn769(m, oz)
	a = m.M
	if ar == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oB = m.G32
	if oA == oB {
		goto ei
	}
	iI = b + 312
	dF = 0
	bR = ar
	iJ = -2147483647
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dF
	p = Fn772(m, bR, iI, iJ)
	a = m.M
	Fn746(m, dF)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bi:
	if p == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oC = m.G13
	if iM == oC {
		goto ek
	}
	oD = m.G11
	if iM != oD {
		goto el
	}
	iN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iN != 2 {
		bS = iN
		goto bj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iP {
		iQ = iO
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iP + 1
	oE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iQ = oE
em:
	dG = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(dG)))
	if iR <= 1073741823 {
		iY = iR
		iZ = cB
		dJ = dG
		goto bk
	}
	bT = cB
	bU = dG
bl:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i0 {
		aR = bT
		bc = bU
		goto u
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i1
	if i1 == 0 {
		i7 = p
		i8 = bT
		i9 = bU
		goto bm
	}
	aR = bT
	bc = bU
u:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bn:
	jc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jc {
		goto bo
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jd
	if jd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	oP = Fn1026(m, d, aR)
	a = m.M
	if oP == -1 {
		goto en
	}
	j = bc
	e = aR
eh:
	je = 1636
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[14])))
	as = Fn769(m, oR)
	a = m.M
	if as == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oT = m.G32
	if oS == oT {
		goto eo
	}
	jj = b + 312
	dN = 0
	bW = as
	jk = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dN
	S = Fn772(m, bW, jj, jk)
	a = m.M
	Fn746(m, dN)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jl {
		goto bp
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jm
	if jm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bp:
	if S == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oU = m.G26
	if S == oU {
		goto bq
	}
	oV = m.G14
	if S == oV {
		goto bq
	}
	oW = m.G5
	if S != oW {
		goto eq
	}
bq:
	oX = m.G26
	jp = base.B2i32(S == oX)
er:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto br
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
br:
	if jp == 0 {
		goto es
	}
	cD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cD != 0 {
		goto et
	}
	g = j
	h = e
	i = 1637
	goto a
bs:
	kZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bt:
	p7 = Fn1035(m)
	a = m.M
	if p7 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kY
	k1 = m.G1
	if aQ != 0 {
		goto ev
	}
	k2 = 29262
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1 + k2
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, k1+55352, b+128)
	a = m.M
eu:
	aB = k
	aC = 0
	aD = aQ
	aE = n
	aF = 1634
	aG = 0
	goto g
en:
	g = bc
	h = aR
	i = 1635
	goto a
ei:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iE {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iE + 1
ex:
	iF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < iF {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = iF + 1
ey:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bu
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bu:
	iI = b + 308
	dF = dE
	bR = dD
	iJ = 2
	goto ej
bm:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	aR = i8
	bc = i9
	goto u
el:
	J = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if J != 0 {
		goto ez
	}
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
bk:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
	bT = iZ
	bU = dJ
	goto bl
eA:
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iW {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = iW + 1
eB:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741824 <= iX {
		bT = cC
		bU = dI
		goto bl
	}
	iY = iX
	iZ = cC
	dJ = dI
	goto bk
bj:
	if bS < 3 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	oF = m.G1
	oG = m.G34
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, oF+106534, b+96)
	a = m.M
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
ek:
	iS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iS == 2 {
		goto eA
	}
	bS = iS
	goto bj
eC:
	dH = 0
	iT = 1634
	if bS < dH {
		A = k
		B = p
		C = n
		D = iT
		E = dH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	iU = m.G1
	if bS == 1 {
		goto eD
	}
	iV = 29262
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU + iV
	oJ = m.G34
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, iU+55352, b+112)
	a = m.M
	A = k
	B = p
	C = n
	D = iT
	E = dH
	goto c
eD:
	iV = 107070
	goto eE
ez:
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i2 {
		goto bv
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i3
	if i3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bv:
	oM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	aQ = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aQ == 0 {
		kY = 0
		goto bs
	}
	bV = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bV == 0 {
		kY = 1
		goto bs
	}
	i4 = 0
	oN = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	oO = Fn1038(m, oN, 2)
	a = m.M
	if !(i4 <= oO) {
		T = k
		U = i4
		V = aQ
		W = bV
		X = n
		Y = 1634
		Z = J
		goto e
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i5 {
		aR = aQ
		bc = bV
		goto u
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i6
	if i6 != 0 {
		aR = aQ
		bc = bV
		goto u
	}
	i7 = J
	i8 = aQ
	i9 = bV
	goto bm
eo:
	dL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jf {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jf + 1
eF:
	jg = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jg {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jg + 1
eG:
	jh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jh {
		goto bw
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ji
	if ji != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bw:
	jj = b + 308
	dN = dM
	bW = dL
	jk = 3
	goto ep
eq:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jn <= jo {
		jp = jo
		goto er
	}
	aa = j
	ab = S
	ac = e
	ad = 1636
	ae = jn
	goto d
es:
	dO = 0
	u = Fn948(m, j, dO, dO)
	a = m.M
	if u != 0 {
		goto eH
	}
	g = j
	h = e
	i = 1638
	goto a
et:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	jt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jt {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jt + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = j
	a2 = j
	am = e
	a3 = cD
	goto h
eH:
	oY = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[18])))
	if u == ju {
		cE = dO
		goto L
	}
	oZ = m.G5
	if u != oZ {
		goto eK
	}
	cE = 1
L:
	jD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bx:
	if cE == 0 {
		goto eL
	}
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[2])))
	at = Fn769(m, pd)
	a = m.M
	if at != 0 {
		goto eM
	}
	g = j
	h = e
	i = 1639
	goto a
eK:
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o1 = m.G33
	if o0 != o1 {
		goto eN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if o2 != 1 {
		goto eO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dP = bX & 32
	jv = int32(uint32(bX)>>2) & 7
	if jv == 1 {
		goto eP
	}
	if jv != 2 {
		goto eQ
	}
	if dP == 0 {
		goto eR
	}
	if bX&64 != 0 {
		goto eS
	}
	jw = 28
eT:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(u+jw))))
	bY = o3
v:
	if bY == 93 {
		jA = 2
		goto eU
	}
eO:
	jA = 3
eU:
	cE = base.B2i32(3 == jA)
	goto L
eN:
	jB = 0
	pb = m.Env.PyObject_RichCompare(m, u, ju, int32(3))
	a = m.M
	jC = Fn963(m, pb)
	a = m.M
	if jB <= jC {
		cE = jC
		goto L
	}
	aa = j
	ab = u
	ac = e
	ad = 1638
	ae = jB
	goto d
eQ:
	if dP == 0 {
		goto eV
	}
	if bX&64 != 0 {
		goto eW
	}
	jy = 28
eX:
	jz = u + jy
eY:
	pa = *(*int32)(unsafe.Add(a, uint32(jz)))
	bY = pa
	goto v
eR:
	o7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	bY = o8
	goto v
eP:
	if dP == 0 {
		goto eZ
	}
	if bX&64 != 0 {
		goto e0
	}
	jx = 28
e1:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+jx))))
	bY = o4
	goto v
eS:
	jw = 20
	goto eT
eZ:
	o5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5))))
	bY = o6
	goto v
e0:
	jx = 20
	goto e1
eV:
	o9 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jz = o9
	goto eY
eW:
	jy = 20
	goto eX
eL:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[12])))
	bd = Fn769(m, pu)
	a = m.M
	if bd != 0 {
		goto e2
	}
	g = j
	h = e
	i = 1641
	goto a
eM:
	pe = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[6])))
	pf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if jG == 0 {
		goto e3
	}
	pg = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, at, jF)
	a = m.M
	N = pg
e4:
	if N != 0 {
		goto e5
	}
	aw = j
	ax = 0
	ay = at
	az = e
	aA = 1639
	goto f
e3:
	ph = m.Env.PyObject_GetAttr(m, at, jF)
	a = m.M
	N = ph
	goto e4
e5:
	jH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	pi = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[19])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jJ {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = jJ + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cF
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[10])))
	au = m.Env.PyObject_VectorcallMethod(m, pk, b+308, int32(-2147483646), int32(0))
	a = m.M
	Fn746(m, cF)
	a = m.M
	if au == 0 {
		bh = j
		bi = e
		bj = 1640
		bk = N
		goto m
	}
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pl = m.G33
	if jK == pl {
		goto e7
	}
	pm = m.G5
	if au != pm {
		jL = m.G1
		pn = *(*int32)(unsafe.Add(a, uint32(jK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = pn
		po = m.G16
		pp = *(*int32)(unsafe.Add(a, uint32(po)))
		pq = m.Env.PyErr_Format(m, pp, jL+29027, b+80)
		a = m.M
		b6 = j
		b7 = 0
		b8 = au
		b9 = e
		ca = 1640
		cb = N
		goto p
	}
e7:
	pr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ps = m.G32
	if pr == ps {
		goto e8
	}
	jQ = b + 312
	jR = -2147483647
	dS = 0
	bZ = N
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	b0 = Fn772(m, bZ, jQ, jR)
	a = m.M
	Fn746(m, dS)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jS {
		goto bz
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jT
	if jT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bz:
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jU {
		goto bA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jV
	if jV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bA:
	cG = 1639
	if b0 == 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	jW = 0
	Fn815(m, b0, jW, jW)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jX {
		g = j
		h = e
		i = cG
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY
	if jY != 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = j
	h = e
	i = cG
	goto a
e8:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jM {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jM + 1
fa:
	jN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jN {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jN + 1
fb:
	jO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jO {
		goto bB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jP
	if jP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bB:
	jQ = b + 308
	jR = 2
	dS = dR
	bZ = dQ
	goto e9
e2:
	jZ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[20])))
	be = Fn779(m, bd, pw, jZ)
	a = m.M
	if be == 0 {
		A = j
		B = bd
		C = e
		D = 1641
		E = jZ
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j0 {
		goto bC
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j1
	if j1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bC:
	px = Fn1026(m, d, be)
	a = m.M
	if px == -1 {
		bh = j
		bi = e
		bj = 1641
		bk = be
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j2 {
		goto bD
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j3
	if j3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bD:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j5 == 0 {
		goto fc
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	if j6 != 0 {
		goto fd
	}
fc:
	py = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = py
	pz = m.G1
	pA = m.G16
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+71406, b+16)
	a = m.M
	g = j
	h = e
	i = 1642
	goto a
fd:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[11])))
	o = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, j, pE)
	a = m.M
	if o == 0 {
		g = j
		h = e
		i = 1642
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	pF = m.G26
	if o == pF {
		goto bF
	}
	pG = m.G14
	if o == pG {
		goto bF
	}
	pH = m.G5
	if o != pH {
		goto fe
	}
bF:
	pI = m.G26
	ka = base.B2i32(o == pI)
ff:
	if ka != 0 {
		goto fg
	}
	aV = o
	cJ = e
bG:
	cK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cK != 0 {
		goto fh
	}
	g = aV
	h = cJ
	i = 1646
	goto a
bH:
	g = o
	h = e
	i = 1643
	goto a
fe:
	j9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if j9 < 0 {
		goto bH
	}
	ka = j9
	goto ff
bI:
	kU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kU {
		goto bJ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kV
	if kV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	p3 = Fn1035(m)
	a = m.M
	if p3 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kT
	kW = m.G1
	if aT != 0 {
		goto fj
	}
	kX = 29262
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW + kX
	p4 = m.G34
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, kW+55352, b+64)
	a = m.M
fi:
	b6 = o
	b7 = 0
	b8 = aT
	b9 = e
	ca = 1644
	cb = 0
	goto p
fl:
	g = bg
	h = aU
	i = 1645
	goto a
fg:
	dT = 0
	aS = Fn948(m, o, dT, dT)
	a = m.M
	if aS == dT {
		goto bH
	}
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[3])))
	bf = Fn769(m, pK)
	a = m.M
	if bf == 0 {
		bh = o
		bi = e
		bj = 1643
		bk = aS
		goto m
	}
	kb = m.Env.PySequence_Contains(m, bf, aS)
	a = m.M
	if !(0 <= kb) {
		A = o
		B = bf
		C = e
		D = 1643
		E = aS
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kc {
		goto bK
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kd
	if kd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bK:
	ke = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ke {
		goto bL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kf
	if kf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	if kb != 1 {
		aV = o
		cJ = e
		goto bG
	}
	kg = 1644
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[4])))
	av = Fn769(m, pM)
	a = m.M
	if av == 0 {
		g = o
		h = e
		i = kg
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pO = m.G32
	if pN == pO {
		goto fm
	}
	b1 = av
	kl = b + 312
	dW = 0
	km = -2147483647
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dW
	s = Fn772(m, b1, kl, km)
	a = m.M
	Fn746(m, dW)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kn {
		goto bM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ko
	if ko != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bM:
	if s != 0 {
		goto fo
	}
	g = o
	h = e
	i = kg
	goto a
fm:
	dU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kh {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kh + 1
fp:
	ki = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ki {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = ki + 1
fq:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kj {
		goto bN
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kk
	if kk != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bN:
	b1 = dU
	kl = b + 308
	dW = dV
	km = 2
	goto fn
fo:
	kp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pP = m.G13
	if kp == pP {
		goto fr
	}
	pQ = m.G11
	if kp != pQ {
		goto fs
	}
	kq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kq != 2 {
		b2 = kq
		goto bO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ks {
		kt = kr
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ks + 1
	pR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kt = pR
ft:
	dX = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ku <= 1073741823 {
		kB = ku
		kC = cH
		d0 = dX
		goto bP
	}
	b3 = cH
	b4 = dX
bQ:
	kD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kD {
		aU = b3
		bg = b4
		goto w
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kE
	if kE == 0 {
		kK = s
		kL = b3
		kM = b4
		goto bR
	}
	aU = b3
	bg = b4
w:
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kN {
		goto bS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kO
	if kO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bS:
	kP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kP {
		goto bT
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kQ
	if kQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bT:
	p2 = Fn1026(m, d, aU)
	a = m.M
	if p2 == -1 {
		goto fl
	}
	aV = bg
	cJ = aU
	goto bG
bR:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	aU = kL
	bg = kM
	goto w
fu:
	kF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kF {
		goto bU
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kG
	if kG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	pZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	aT = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if aT != 0 {
		goto fv
	}
	kT = 0
	goto bI
bV:
	A = o
	B = s
	C = e
	D = 1644
	E = 0
	goto c
fs:
	K = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if K != 0 {
		goto fu
	}
	goto bV
bP:
	*(*int32)(unsafe.Add(a, uint32(d0))) = kB + 1
	b3 = kC
	b4 = d0
	goto bQ
fw:
	cI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kz {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = kz + 1
fx:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741824 <= kA {
		b3 = cI
		b4 = dZ
		goto bQ
	}
	kB = kA
	kC = cI
	d0 = dZ
	goto bP
bO:
	if b2 < 3 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pS = m.G1
	pT = m.G34
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, pS+106534, b+32)
	a = m.M
	goto bV
fr:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kv == 2 {
		goto fw
	}
	b2 = kv
	goto bO
fy:
	dY = 0
	kw = 1644
	if !(dY <= b2) {
		A = o
		B = s
		C = e
		D = kw
		E = dY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	kx = m.G1
	if b2 == 1 {
		goto fz
	}
	ky = 29262
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx + ky
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kx+55352, b+48)
	a = m.M
	A = o
	B = s
	C = e
	D = kw
	E = dY
	goto c
fz:
	ky = 107070
	goto fA
fv:
	b5 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b5 == 0 {
		kT = 1
		goto bI
	}
	kH = 0
	p0 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	p1 = Fn1038(m, p0, 2)
	a = m.M
	if !(kH <= p1) {
		T = o
		U = kH
		V = K
		W = aT
		X = e
		Y = 1644
		Z = b5
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		aU = aT
		bg = b5
		goto w
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		aU = aT
		bg = b5
		goto w
	}
	kK = K
	kL = aT
	kM = b5
	goto bR
fh:
	kR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kR {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kR + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = d
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = kS + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = aV
	a2 = aV
	am = cJ
	a3 = cK
	goto h
fj:
	kX = 107070
	goto fk
ev:
	k2 = 107070
	goto ew
dE:
	k7 = 107070
	goto dF
dB:
	lc = 107070
	goto dC
b3:
	ll = 107070
	goto b4
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+78851)
	a = m.M
	return 0
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gy, b, gz, bC, bD, cC, gA, gB, O, a8, gC, gD, gE, a9, cD int32
	var i, cE, cF, gF, bE, gG, am, cG, ba, gH, gI, gJ, cH, cI, cJ, gK int32
	var gL, gM, cK, u, gN, cL, gO, cM, gP, gQ, n, bb, cN, cO, bF, an int32
	var gR, gS, gT, gU, aa, cP, gV, gW, bG, bH, cQ, cR, cS, cT, ab, cU int32
	var P, cV, gX, Q, cW, c, cX, cY, cZ, c0, c1, c2, c3, c4, bI, c5 int32
	var c6, c7, bJ, c8, c9, da, gY, bK, gZ, ao, db, dc, g0, g1, g2, dd int32
	var v, g3, de, g4, df, g5, g6, w, dg, dh, g7, g8, bL, bM, di, dj int32
	var dk, dl, dm, ac, ap, dn, do, o, dp, dq, dr, ds, bc, g9, ha, hb int32
	var hc, dt, du, dv, dw, dx, hd, dy, he, dz, hf, hg, bN, hh, hi, hj int32
	var hk, bO, hl, dA, dB, hm, bP, hn, bQ, bd, dC, ho, dD, dE, hp, bR int32
	var hq, aq, dF, dG, hr, hs, ht, dH, R, dI, dJ, dK, dL, hu, bS, hv int32
	var ar, dM, dN, hw, hx, hy, dO, p, hz, dP, hA, dQ, hB, hC, ad, hD int32
	var hE, bT, bU, dR, dS, dT, dU, ae, dV, as, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, hF, hG, E, hH, d5, hI, d6, hJ, hK, x, d7, d8, hL int32
	var hM, bV, bW, d9, ea, eb, ec, ed, bX, at, ee, q, ef, eg, eh, hN int32
	var hO, hP, hQ, ei, ej, ek, el, em, en, hR, hS, F, hT, eo, hU, ep int32
	var hV, hW, y, eq, er, hX, hY, bY, bZ, es, et, eu, ev, ew, b0, au int32
	var ex, r, ey, ez, hZ, h0, h1, h2, eA, eB, eC, eD, eE, h3, eF, b1 int32
	var h4, eG, h5, h6, S, h7, eH, h8, h9, eI, ia, ib, ic, id, af, eJ int32
	var eK, eL, eM, ie, eN, ig, eO, ih, ii, g, eP, ij, ik, eQ, eR, eS int32
	var be, il, eT, eU, im, bf, b2, bg, bh, eV, d, bi, av, b3, eW, G int32
	var z, A, in, io, eX, ip, b4, eY, b5, eZ, e0, b6, b7, e1, e2, iq int32
	var ir, is, e3, e4, f, bj, it, e, e5, h, e6, e7, iu, iv, b8, bk int32
	var iw, ix, ag, e8, e9, fa, fb, j, fc, fd, iy, iz, fe, ff, b9, iA int32
	var iB, ah, fg, fh, fi, fj, ai, ca, cb, iC, iD, B, aw, iE, iF, ax int32
	var ay, fk, fl, cc, cd, fm, fn, T, az, bl, bm, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var iG, iH, iI, iJ, fJ, fK, fL, fM, aj, ak, iK, iL, C, iM, fN, ce int32
	var iN, fO, iO, iP, al, fP, iQ, iR, cf, cg, fQ, fR, fS, fT, ch, aA int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ci, aB, aC, aD, f5 int32
	var f6, f7, f8, f9, ga, gb, s, H, I, J, K, L, N, gc, gd, cj int32
	var ck, ge, k, l, cl, cm, cn, co, aE, cp, cq, cr, gf, gg, aF, aG int32
	var aH, aI, aJ, aK, aL, gh, gi, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, gj, gk, aY, aZ, a0, a1, a2, bn, bo, bp, bq, br, bs int32
	var gl, gm, gn, U, V, W, X, Y, gp, cs, ct, cu, cv, cw, bt, bu int32
	var bv, bw, bx, gq, gr, a3, a4, a5, Z, gs, gt, by, cx, cy, iS, cz int32
	var cA, bz, bA, gu, t, D, bB, gv, gw, gx, a6, a7 int32
	var iT int64
	_, _, _ = gE, gJ, iJ
	cB = 0
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	gz = m.G1
	iT = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	if l3 == cB {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto d
	}
	if bC == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 41965
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 107070
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, ba+106450, b+16)
	a = m.M
d:
	gx = m.G1
	Fn4659(m, gx+41938, 348, gx+1823)
	a = m.M
	a6 = b
	a7 = 0
g:
	m.G0 = a6 + 96
	return a7
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bB == 0 {
		a6 = t
		a7 = D
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		a6 = t
		a7 = D
		goto g
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		a6 = t
		a7 = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a6 = t
	a7 = D
	goto g
A:
	if 1073741823 < cA {
		t = bz
		D = bA
		goto e
	}
	gu = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gu
	if gu != 0 {
		t = bz
		D = bA
		goto e
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	t = bz
	D = bA
	goto e
k:
	iS = *(*int32)(unsafe.Add(a, uint32(by)))
	cz = by
	cA = iS
	bz = cx
	bA = cy
	goto A
h:
	if Z == 0 {
		goto l
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto l
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gt
	if gt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if a3 == 0 {
		t = a4
		D = a5
		goto e
	}
	by = a3
	cx = a4
	cy = a5
	goto k
B:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a3 = bt
	a4 = bu
	a5 = bv
	Z = bx
	goto h
C:
	if cv == 0 {
		a3 = cs
		a4 = ct
		a5 = cu
		Z = cw
		goto h
	}
	bt = cs
	bu = ct
	bv = cu
	bw = cv
	bx = cw
	goto B
c:
	gp = m.G1
	Fn4659(m, gp+41938, W, gp+1823)
	a = m.M
	cs = U
	ct = V
	cu = 0
	cv = X
	cw = Y
	goto C
D:
	gn = 0
	U = i
	V = b
	W = 350
	X = gn
	Y = gn
	goto c
m:
	gN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[22])))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cM == 0 {
		goto aL
	}
	gP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, u, cL)
	a = m.M
	n = gP
aM:
	if n != 0 {
		goto aN
	}
	bb = 0
	aF = i
	aG = bb
	aH = u
	aI = bb
	aJ = 350
	aK = bb
	aL = bb
E:
	gh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gh {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gi
	if gi != 0 {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aM = aF
	aN = aG
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
n:
	if aO == 0 {
		aY = aM
		aZ = aN
		a0 = aP
		a1 = aQ
		a2 = aR
		goto o
	}
	aS = aM
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
F:
	gj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gj {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gk
	if gk != 0 {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	a2 = aX
o:
	if aZ == 0 {
		U = aY
		V = b
		W = a0
		X = a1
		Y = a2
		goto c
	}
	bn = aY
	bo = aZ
	bp = b
	bq = a0
	br = a1
	bs = a2
aO:
	gl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gl {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gm
	if gm != 0 {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	U = bn
	V = bp
	W = bq
	X = br
	Y = bs
	goto c
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto aQ
	}
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cJ, gL)
	a = m.M
	if gM == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cK = Fn4666(m, bE)
	a = m.M
	if cK == 0 {
		goto D
	}
	u = cK
	goto m
aR:
	if O == 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
p:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE + 1
aS:
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[23])))
	bE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	gG = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bE, gG)
	a = m.M
	if am == 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		u = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	u = am
	goto m
y:
	if l2 != 1 {
		goto aK
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	i = a9
	goto p
z:
	gA = m.G1
	gB = Fn4926(m, l3, l1+l2<<2, b+80, b+76, l2, bC, gA+41965)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gB < 0 {
		goto aR
	}
	if l2 != 0 {
		i = O
		goto p
	}
	if O != 0 {
		i = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8 + 41965
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8 + 107070
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a8+106450, b+48)
	a = m.M
	goto d
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto z
aL:
	gQ = m.Env.PyObject_GetAttr(m, u, cL)
	a = m.M
	n = gQ
	goto aM
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bF = 0
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[26])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[27])))
	aa = Fn4653(m, an+781752, bF, gR, bF, gS, gT, gU)
	a = m.M
	if aa == 0 {
		cP = 0
		aS = i
		aT = bF
		aU = n
		aV = 350
		aW = cP
		aX = cP
		goto F
	}
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G32
	if gV == gW {
		goto aV
	}
	ab = n
	cU = b + 84
	P = 0
	cV = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	gX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[28])))
	if Q == 0 {
		c5 = aa
		c6 = ab
		c7 = P
		goto aX
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
aY:
	c = m.Env.PyObject_Vectorcall(m, ab, cU, cV, Q)
	a = m.M
	if P == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if c != 0 {
		goto aZ
	}
	bI = 0
	c5 = bI
	c6 = bI
	c7 = bI
aX:
	bJ = 0
	cl = i
	cm = bJ
	cn = c5
	co = c6
	aE = c7
	cp = 350
	cq = bJ
	cr = bJ
a0:
	if aE == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if cn == 0 {
		aM = cl
		aN = cm
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		goto n
	}
	aF = cl
	aG = cm
	aH = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cr
	goto E
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ab = bG
	cU = b + 80
	P = bH
	cV = 2
	goto aW
aZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[23])))
	bK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[24])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bK, gZ)
	a = m.M
	if ao == 0 {
		goto a3
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		v = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = db + 1
	v = ao
M:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[29])))
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto a4
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, v, de)
	a = m.M
	w = g5
a5:
	if w != 0 {
		goto a6
	}
	cj = v
	ck = 351
N:
	ge = 0
	bn = c
	bo = cj
	bp = b
	bq = ck
	br = ge
	bs = ge
	goto aO
a:
	U = c
	V = b
	W = k
	X = l
	Y = 0
	goto c
O:
	k = 351
	l = 0
	goto a
a3:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto a7
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	dd = Fn4666(m, bK)
	a = m.M
	if dd == 0 {
		goto O
	}
	v = dd
	goto M
a4:
	g6 = m.Env.PyObject_GetAttr(m, v, de)
	a = m.M
	w = g6
	goto a5
a6:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g8 = m.G32
	if g7 == g8 {
		goto a8
	}
	dm = b + 84
	ac = 0
	ap = w
	dn = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	do = 0
	o = Fn4655(m, ap, dm, dn, do)
	a = m.M
	if ac == do {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto Q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	bc = 0
	if o != 0 {
		goto ba
	}
	k = 351
	l = bc
	goto a
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < di {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = di + 1
bb:
	dj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dj + 1
bc:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	dm = b + 80
	ac = bM
	ap = bL
	dn = 2
	goto a9
ba:
	g9 = m.G26
	if o == g9 {
		goto S
	}
	ha = m.G14
	if o == ha {
		goto S
	}
	hb = m.G5
	if o != hb {
		goto bd
	}
S:
	hc = m.G26
	dv = base.B2i32(o == hc)
be:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if dv == 0 {
		goto bf
	}
	hd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[30])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dz == 0 {
		goto bg
	}
	hf = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	bN = hf
bh:
	if bN == 0 {
		goto bi
	}
	by = c
	cx = b
	cy = bN
	goto k
b:
	gc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gc {
		goto U
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gd
	if gd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cl = c
	cm = H
	cn = I
	co = 0
	aE = J
	cp = K
	cq = N
	cr = L
	goto a0
V:
	gb = 0
	s = f6
	H = gb
	I = gb
	J = f7
	K = f8
	L = f9
	N = ga
	goto b
f:
	f5 = 0
	f6 = aB
	f7 = f5
	f8 = aC
	f9 = f5
	ga = aD
	goto V
bd:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dt <= du {
		dv = du
		goto be
	}
	aB = o
	aC = 351
	aD = dt
	goto f
bf:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[31])))
	hj = m.Env.PyObject_GetOptionalAttr(m, c, hi, b+80)
	a = m.M
	if hj != 0 {
		goto bj
	}
	hk = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < bO {
		dB = bO
		goto bk
	}
	hl = m.G5
	dA = bO + 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dA
	dB = dA
bk:
	hm = m.G5
	bQ = dB
	bd = hm
bl:
	if 1073741823 < bQ {
		goto W
	}
	dC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	ho = m.G5
	if bd == ho {
		goto bm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD <= 1073741823 {
		goto bn
	}
	t = b
	D = c
	goto e
bg:
	hg = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	bN = hg
	goto bh
bi:
	k = 352
	l = bc
	goto a
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		k = 353
		l = bc
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = hn
	bd = bP
	goto bl
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cz = c
	cA = ci
	bz = b
	bA = c
	goto A
bm:
	dE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[32])))
	hq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bR, hq)
	a = m.M
	if aq == 0 {
		goto bo
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		R = aq
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF + 1
	R = aq
Y:
	dI = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if dI != -1 {
		goto bp
	}
	aB = R
	aC = 355
	aD = 0
	goto f
bn:
	ci = dD + 1
	goto X
Z:
	k = 355
	l = bc
	goto a
bo:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bq
	}
	hr = m.G20
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dG, hs)
	a = m.M
	if ht == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dH = Fn4666(m, bR)
	a = m.M
	if dH == 0 {
		goto Z
	}
	R = dH
	goto Y
bp:
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if dI == 0 {
		goto br
	}
	dL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[23])))
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[33])))
	hv = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bS, hv)
	a = m.M
	if ar == 0 {
		goto bs
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dM {
		p = ar
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM + 1
	p = ar
ab:
	hz = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[34])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dQ == 0 {
		goto bt
	}
	hB = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	ad = hB
bu:
	if ad != 0 {
		goto bv
	}
	f1 = 0
	f2 = p
	f3 = 356
bw:
	f4 = 0
	aS = c
	aT = f1
	aU = f2
	aV = f3
	aW = f4
	aX = f4
	goto F
t:
	k = 356
	l = 0
	goto a
br:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[24])))
	E = Fn4654(m, hG)
	a = m.M
	if E != 0 {
		goto bx
	}
	k = 357
	l = 0
	goto a
bs:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto by
	}
	hw = m.G20
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dN, hx)
	a = m.M
	if hy == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dO = Fn4666(m, bS)
	a = m.M
	if dO == 0 {
		goto t
	}
	p = dO
	goto ab
bt:
	hC = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	ad = hC
	goto bu
bv:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G32
	if hD == hE {
		goto bz
	}
	ae = 0
	dV = b + 84
	as = p
	dW = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dX = 0
	dY = Fn4655(m, as, dV, dW, dX)
	a = m.M
	if ae == dX {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	if dY == 0 {
		goto t
	}
	by = c
	cx = b
	cy = dY
	goto k
bz:
	bT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dR + 1
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	ae = bU
	dV = b + 80
	as = bT
	dW = 2
	goto bA
bx:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[35])))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bD
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = hJ
bE:
	if x != 0 {
		goto bF
	}
	cj = E
	ck = 357
	goto N
bD:
	hK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = hK
	goto bE
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	hL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hM = m.G32
	if hL == hM {
		goto bG
	}
	ed = b + 84
	bX = 0
	at = x
	ee = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	q = Fn4655(m, at, ed, ee, 0)
	a = m.M
	Fn4616(m, bX)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	eh = 0
	if q != 0 {
		goto bI
	}
	k = 357
	l = eh
	goto a
bG:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9 + 1
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	ed = b + 80
	bX = bW
	at = bV
	ee = 2
	goto bH
bI:
	hN = m.G26
	if q == hN {
		goto ai
	}
	hO = m.G14
	if q == hO {
		goto ai
	}
	hP = m.G5
	if q != hP {
		goto bL
	}
ai:
	hQ = m.G26
	ek = base.B2i32(q == hQ)
bM:
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if ek == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en <= 1073741823 {
		goto bO
	}
	t = b
	D = c
	goto e
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	aB = q
	aC = 357
	aD = ei
	goto f
bN:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[24])))
	F = Fn4654(m, hS)
	a = m.M
	if F != 0 {
		goto bP
	}
	k = 359
	l = eh
	goto a
bO:
	ci = en + 1
	goto X
bP:
	hT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[36])))
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ep == 0 {
		goto bQ
	}
	hV = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, F, eo)
	a = m.M
	y = hV
bR:
	if y != 0 {
		goto bS
	}
	f1 = 0
	f2 = F
	f3 = 359
	goto bw
bQ:
	hW = m.Env.PyObject_GetAttr(m, F, eo)
	a = m.M
	y = hW
	goto bR
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto ak
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hY = m.G32
	if hX == hY {
		goto bT
	}
	ew = b + 84
	b0 = 0
	au = y
	ex = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	r = Fn4655(m, au, ew, ex, 0)
	a = m.M
	Fn4616(m, b0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	if r == 0 {
		goto am
	}
	hZ = m.G26
	if r == hZ {
		goto an
	}
	h0 = m.G14
	if r == h0 {
		goto an
	}
	h1 = m.G5
	if r != h1 {
		goto bV
	}
an:
	h2 = m.G26
	eC = base.B2i32(r == h2)
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if eC == 0 {
		goto ap
	}
	h3 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[37])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eG == 0 {
		goto bX
	}
	h5 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b1, eF)
	a = m.M
	S = h5
bY:
	if S == 0 {
		goto am
	}
	h7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[37])))
	h8 = m.G8
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eI == 0 {
		goto bZ
	}
	ia = m.G8
	ib = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ia, eH)
	a = m.M
	af = ib
b0:
	if af != 0 {
		goto b1
	}
	aB = S
	aC = 359
	aD = 0
	goto f
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ew = b + 80
	b0 = bZ
	au = bY
	ex = 2
	goto bU
am:
	k = 359
	l = 0
	goto a
bV:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bW
	}
	aB = r
	aC = 359
	aD = eA
	goto f
i:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[33])))
	C = Fn4654(m, iL)
	a = m.M
	if C == 0 {
		goto ar
	}
	iM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[37])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fO == 0 {
		goto b4
	}
	iO = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ce, fN)
	a = m.M
	al = iO
b5:
	if al != 0 {
		goto b6
	}
	fP = 0
	aF = c
	aG = fP
	aH = C
	aI = fP
	aJ = 365
	aK = aj
	aL = ak
	goto E
ap:
	fM = 0
	aj = fM
	ak = fM
	goto i
bX:
	h6 = m.Env.PyObject_GetAttr(m, b1, eF)
	a = m.M
	S = h6
	goto bY
bZ:
	ic = m.G8
	id = m.Env.PyObject_GetAttr(m, ic, eH)
	a = m.M
	af = id
	goto b0
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto at
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	if S != af {
		goto ap
	}
	ie = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[38])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if eO == 0 {
		goto b7
	}
	ih = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	g = ih
b8:
	if g != 0 {
		goto b9
	}
	k = 361
	l = 0
	goto a
b7:
	ii = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	g = ii
	goto b8
b9:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G11
	if eP == ij {
		goto ca
	}
	ik = m.G13
	if eP != ik {
		goto cb
	}
ca:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eQ <= 1073741823 {
		goto cc
	}
	d = g
	bi = 0
	av = 0
v:
	b3 = b + 84
	eW = 0
	G = eW
	z = eW
	A = bi
w:
	if av != 0 {
		goto cd
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	io = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if in != io {
		goto ce
	}
	if eX <= A {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(ip+A<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eY < 1073741824 {
		e0 = eY
		b6 = b4
		goto au
	}
	b7 = b4
av:
	f = b7
	bj = A + 1
cf:
	Fn4616(m, G)
	a = m.M
	it = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[39])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e5 + 1
cg:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
ch:
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = m.G33
	if e7 == iu {
		goto aw
	}
	iv = m.G5
	if h == iv {
		goto aw
	}
	fF = h
	fG = e7
	fH = z
ci:
	fI = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 29536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iG
	iH = m.G16
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fI+29027, b)
	a = m.M
	fJ = fF
	fK = 362
	fL = fH
cj:
	s = d
	H = e
	I = fJ
	J = 0
	K = fK
	L = fL
	N = f
	goto b
ax:
	fE = 0
	s = fz
	H = fA
	I = fE
	J = fE
	K = fB
	L = fC
	N = fD
	goto b
ay:
	if 1073741823 < b2 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	eV = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bf
	bi = bg
	av = bh
	goto v
cb:
	be = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if be != 0 {
		goto ck
	}
	cj = g
	ck = 361
	goto N
cc:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	eS = 0
	bf = g
	b2 = eR
	bg = eS
	bh = eS
	goto ay
ck:
	il = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if eT == 0 {
		eU = 0
		fz = be
		fA = g
		fB = 361
		fC = eU
		fD = eU
		goto ax
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = be
	b2 = im
	bg = -1
	bh = eT
	goto ay
cl:
	bt = c
	bu = b
	bv = fo
	bw = f
	bx = ai
	goto B
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		aj = G
		ak = z
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		aj = G
		ak = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = G
	ak = z
	goto i
cd:
	e1 = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e1 != 0 {
		f = e1
		bj = A
		goto cf
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto j
	}
	iq = m.G15
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn4694(m, e2, ir)
	a = m.M
	if is != 0 {
		goto cm
	}
	f6 = d
	f7 = 0
	f8 = 361
	f9 = z
	ga = G
	goto V
au:
	*(*int32)(unsafe.Add(a, uint32(b6))) = e0 + 1
	b7 = b6
	goto av
ce:
	if eX <= A {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eZ {
		b7 = b5
		goto av
	}
	e0 = eZ
	b6 = b5
	goto au
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aw:
	Fn4616(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	bk = 363
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[40])))
	ag = Fn4655(m, ix, b3, -2147483647, b8)
	a = m.M
	if ag == 0 {
		s = d
		H = e
		I = 0
		J = b8
		K = bk
		L = h
		N = f
		goto b
	}
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, ag, h)
	a = m.M
	if !(e8 <= e9) {
		s = d
		H = e
		I = ag
		J = e8
		K = bk
		L = h
		N = f
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	if e9 != 1 {
		goto cn
	}
	ai = h
co:
	ca = 364
	cb = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[33])))
	B = Fn4654(m, iD)
	a = m.M
	if B == cb {
		fJ = cb
		fK = ca
		fL = ai
		goto cj
	}
	aw = Fn4970(m, f, ai)
	a = m.M
	if aw == 0 {
		s = d
		H = e
		I = cb
		J = B
		K = ca
		L = ai
		N = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iF = m.G32
	if iE == iF {
		goto cp
	}
	T = B
	az = 0
	bl = -2147483647
	bm = b3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	fo = Fn4655(m, T, bm, bl, 0)
	a = m.M
	Fn4616(m, az)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aB
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if fo == 0 {
		fz = d
		fA = e
		fB = ca
		fC = ai
		fD = f
		goto ax
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	goto cl
cq:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		G = f
		z = j
		A = bj
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		G = f
		z = j
		A = bj
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = f
	z = j
	A = bj
	goto w
cn:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fc + 1
cr:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iy = m.G33
	if fd == iy {
		goto cs
	}
	iz = m.G5
	if j != iz {
		fF = j
		fG = fd
		fH = h
		goto ci
	}
cs:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aE
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[40])))
	ah = Fn4655(m, iB, b3, -2147483647, b9)
	a = m.M
	if ah == 0 {
		s = d
		H = e
		I = 0
		J = b9
		K = bk
		L = j
		N = f
		goto b
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, ah, j)
	a = m.M
	if fh < fg {
		s = d
		H = e
		I = ah
		J = fg
		K = bk
		L = j
		N = f
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if fh != 1 {
		goto cq
	}
	ai = j
	goto co
cp:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk + 1
ct:
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl + 1
cu:
	cc = 2
	cd = b + 80
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = ax
	az = ay
	bl = cc
	bm = cd
	goto x
ar:
	U = c
	V = b
	W = 365
	X = aj
	Y = ak
	goto c
b4:
	iP = m.Env.PyObject_GetAttr(m, ce, fN)
	a = m.M
	al = iP
	goto b5
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iR = m.G32
	if iQ == iR {
		goto cv
	}
	ch = 0
	aA = C
	fU = b + 84
	fV = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	fW = Fn4655(m, aA, fU, fV, 0)
	a = m.M
	Fn4616(m, ch)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	if fW == 0 {
		goto ar
	}
	cs = c
	ct = b
	cu = fW
	cv = aj
	cw = ak
	goto C
cv:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fQ + 1
cx:
	fR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fR + 1
cy:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ch = cg
	aA = cf
	fU = b + 80
	fV = 2
	goto cw
}
func Fn6088(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, jO, b, jP, c5, jQ, jR, jS, c6, c7, bT, af, c8, c9, da, db int32
	var dc, dd, ck, jT, jU, jV, jW, cl, de, cm, df, jX, cn, jY, co, cp int32
	var jZ, dg, cq, dh, di, cr, dj, dk, cs, t, bl, dl, dm, ct, j0, j1 int32
	var aS, bU, ay, j2, j3, dn, do, j4, dp, dq, cu, bm, j5, j6, cv, bV int32
	var cw, cx, bW, bX, cy, bY, cz, cA, j7, j8, dr, ds, bZ, j9, b0, dt int32
	var du, ka, dv, dw, kb, b1, dx, kc, dy, dz, kd, dA, ke, dB, dC, dD int32
	var cB, dE, kf, kg, kh, dF, ki, dG, dH, kj, bn, bo, dI, dJ, dK, dL int32
	var dM, kk, dN, kl, km, kn, dO, bp, dP, dQ, dR, dS, ko, kp, dT, kq int32
	var dU, kr, ks, kt, dV, cC, ku, kv, kw, kx, cD, ky, kz, dW, dX, kA int32
	var kB, N, cE, dY, kC, dZ, kD, d0, kE, b2, kF, kG, az, d1, d2, kH int32
	var kI, kJ, d3, d4, b3, kK, kL, kM, kN, o, cF, d5, d6, aT, d7, aU int32
	var kO, kP, kQ, d8, d9, aV, kR, kS, kT, ea, eb, aW, kU, kV, kW, ec int32
	var ed, ee, ef, eg, kX, eh, kY, ag, ei, kZ, ej, aX, k0, k1, k2, ek int32
	var el, em, en, eo, k3, ep, k4, ah, eq, k5, er, aY, k6, k7, k8, es int32
	var et, eu, ev, ew, k9, ex, la, ai, ey, lb, ez, aZ, lc, ld, le, eA int32
	var eB, eC, eD, eE, lf, eF, lg, aj, eG, lh, eH, a0, li, lj, lk, eI int32
	var eJ, eK, eL, eM, ll, eN, lm, ak, eO, ln, eP, a1, lo, lp, lq, eQ int32
	var eR, eS, eT, eU, lr, eV, ls, al, eW, lt, eX, a2, lu, lv, lw, eY int32
	var eZ, e0, e1, e2, lx, e3, ly, am, e4, lz, e5, a3, lA, lB, lC, e6 int32
	var e7, e8, e9, fa, lD, fb, lE, an, fc, lF, fd, a4, lG, lH, lI, fe int32
	var ff, fg, fh, fi, lJ, fj, lK, ao, fk, lL, fl, a5, lM, lN, lO, fm int32
	var fn, fo, fp, fq, lP, cG, lQ, ap, fr, lR, fs, a6, lS, lT, lU, ft int32
	var fu, fv, fw, lV, lW, a7, fx, l, fy, fz, fA, O, fB, fC, k, fD int32
	var fE, fF, lX, I, lY, lZ, fG, fH, aq, p, l1, l2, l3, l4, y, fI int32
	var l5, l6, l7, fJ, l8, l9, ma, fK, mb, mc, md, bq, me, mf, mg, mh int32
	var J, mi, fL, fM, fN, fO, fP, fQ, mj, mk, ml, fR, mm, mn, fS, cH int32
	var fT, fU, mo, mp, aA, mq, fV, fW, mr, ms, mt, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, mu, mv, a8, br, n, f5, f6, f7, P, b4, cI, f8, f9 int32
	var aB, cJ, ga, gb, mw, u, gc, mx, my, gd, ge, z, gf, cK, gg, mz int32
	var mA, mB, gh, gi, mC, mD, mE, mF, mG, mH, gj, mI, mJ, gk, gl, gm int32
	var gn, q, cL, a9, mK, mL, mM, mN, A, gp, gq, mO, mP, mQ, gr, gs int32
	var mR, mS, mT, gt, mU, mV, mW, bs, mX, mY, mZ, m0, K, m1, gu, gv int32
	var gw, gx, gy, gz, m2, m3, m4, gA, m5, m6, gB, gC, gD, gE, m7, m8 int32
	var aC, m9, gF, gG, na, nb, nc, gH, gI, gJ, gK, gL, gM, gN, gO, bt int32
	var bu, nd, ne, ar, nf, ng, aD, nh, ni, as, nj, gP, nk, gQ, nl, nm int32
	var ba, gR, gS, gT, nn, no, bb, gU, gV, cM, aE, gW, gX, gY, gZ, g0 int32
	var g1, g2, bv, g3, g4, np, nq, nr, g5, g6, g7, g8, g9, b5, ns, nt int32
	var nu, ha, bw, bx, by, bz, aF, nv, nw, nx, b6, ny, nz, nA, nB, hb int32
	var nC, nD, nE, nF, cN, nG, nH, nI, nJ, nK, bA, bB, nL, nM, at, nN int32
	var nO, aG, nP, nQ, au, nR, hc, nS, hd, nT, nU, bc, he, hf, hg, nV int32
	var nW, bd, hh, hi, hj, cO, aH, hk, hl, hm, hn, ho, hp, hq, bC, hr int32
	var hs, nX, nY, nZ, ht, hu, hv, hw, hx, b7, n0, n1, n2, bD, bE, bF int32
	var bG, aI, n3, n4, n5, b8, n6, n7, n8, n9, hy, oa, ob, oc, od, hz int32
	var oe, of, og, oh, oi, oj, ok, be, cP, r, hA, cQ, hB, hC, hD, Q int32
	var cR, hE, hF, aJ, hG, cS, hH, ol, om, i, hI, on, oo, hJ, hK, R int32
	var bH, hL, hM, hN, op, oq, or, cT, hO, os, ot, ou, bI, ov, ow, ox int32
	var oy, S, oz, bJ, oA, oB, oC, hP, oD, oE, hQ, b9, hR, hS, oF, oG int32
	var aK, oH, ca, oI, oJ, aL, oK, oL, bf, cU, cV, oM, oN, aM, hT, bK int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, bg, h2, h3, h4, h5, oO, oP, oQ int32
	var h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, oR, oS, bh, ii, s int32
	var ij, ik, il, j, im, in, aN, cb, cW, io, oT, oU, L, ip, oV, oW int32
	var iq, ir, T, bL, is, it, oX, oY, oZ, cX, iu, o0, o1, o2, bM, o3 int32
	var o4, o5, o6, U, o7, bN, o8, o9, pa, iv, pb, pc, iw, bO, ix, iy int32
	var pd, pe, aO, pf, cc, pg, ph, aP, pi, pj, bi, cd, cY, pk, pl, aQ int32
	var iz, bP, iA, iB, iC, iD, iE, iF, iG, bj, iH, iI, iJ, iK, pm, pn int32
	var po, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, bk, iV, iW, pp, pq int32
	var pr, iX, iY, ce, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, d int32
	var c, e, ja, jb, jc, f, g, h, jd, v, w, x, V, W, X, Y int32
	var Z, aa, ab, ac, ad, cZ, je, jf, c0, aR, jg, jh, ji, jj, jk, c1 int32
	var jl, jm, jn, ps, pt, pu, c2, jo, jp, jq, bQ, B, C, jr, js, jt int32
	var ju, D, E, F, G, H, cf, jv, jw, av, bR, aw, ax, bS, cg, jx int32
	var jy, ch, jz, jA, ci, jB, jC, jD, jE, jF, jG, jH, jI, pv, jJ, pw int32
	var px, c3, jK, cj, py, jL, jM, pz, pA, pB, pC, pD, pE, jN, c4 int32
	_, _, _, _, _, _, _, _, _ = jX, mi, mq, m1, m9, oz, oH, o7, pf
	ae = 0
	jO = m.G0
	b = jO - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	jP = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[41])))
	if c5 == ae {
		goto bp
	}
	if c5 == l0 {
		c4 = ae
		goto A
	}
	jQ = m.G1
	jR = m.G6
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	m.Env.PyErr_SetString(m, jS, jQ+102422)
	a = m.M
	c4 = -1
A:
	m.G0 = b + 288
	return c4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c6 + 1
bq:
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[41]))) = l0
	bT = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[42]))) = bT
	af = 1
	if bT == 0 {
		bQ = af
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c8 + 1
br:
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43]))) = da
	if da == 0 {
		bQ = af
		goto j
	}
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[44]))) = dc
	if dc == 0 {
		bQ = af
		goto j
	}
	dd = 0
	ck = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[41])))
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[43])))
	jV = m.Env.PyObject_SetAttrString(m, jT, ck+88218, jU)
	a = m.M
	if jV < dd {
		B = dd
		C = af
		goto d
	}
	jW = m.G7
	cl = *(*int32)(unsafe.Add(a, uint32(jW)))
	if cl&-65536 == 51314688 {
		goto B
	}
	de = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cl) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cl)>>(uint(de)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm + 25364
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm + 57751
	df = b + 80
	jX = m.Env.PyOS_snprintf(m, df, int32(200), cm+79204, b+de)
	a = m.M
	cn = 0
	jY = m.Env.PyErr_WarnEx(m, cn, df, int32(1))
	a = m.M
	if cn <= jY {
		goto B
	}
	co = 0
	D = cn
	E = 1
	F = co
	G = co
	H = co
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jv {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jw
	if jw != 0 {
		av = D
		bR = E
		aw = F
		ax = G
		bS = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	av = D
	bR = E
	aw = F
	ax = G
	bS = H
k:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cg == 0 {
		goto q
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jx {
		goto q
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jy
	if jy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == 0 {
		goto r
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jz {
		goto r
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jA
	if jA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ci == 0 {
		goto s
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		goto s
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	if av == 0 {
		goto t
	}
	jD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jD {
		goto t
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jE
	if jE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jF {
		goto u
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jG
	if jG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jH {
		goto v
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jI
	if jI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	pv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[41])))
	if jJ == 0 {
		goto bs
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[42])))
	if bS^1|base.B2i32(px == 0) != 0 {
		cj = jJ
		goto bt
	}
	c3 = m.G1
	Fn6104(m, c3+25359, bR, c3+2023)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[41])))
	if jK == 0 {
		goto f
	}
	cj = jK
bt:
	py = m.G1
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[41]))) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jL {
		goto f
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jM
	if jM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
f:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[41])))
	if pE != 0 {
		goto bu
	}
	jN = -1
bv:
	c4 = jN
	goto A
C:
	ju = 0
	D = jr
	E = js
	F = jt
	G = ju
	H = ju
	goto g
d:
	jr = B
	js = C
	jt = 0
	goto C
j:
	B = 0
	C = bQ
	goto d
B:
	cp = 0
	jZ = m.G1
	dg = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[45]))) = dg
	if dg == cp {
		B = cp
		C = af
		goto d
	}
	cq = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+107070, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[46]))) = di
	if di == cq {
		B = cq
		C = af
		goto d
	}
	cr = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+107070, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[47]))) = dk
	if dk == cr {
		B = cr
		C = af
		goto d
	}
	cs = 0
	t = m.Env.PyBytes_FromStringAndSize(m, cs, int32(3075))
	a = m.M
	if t == cs {
		B = cs
		C = af
		goto d
	}
	bl = t + 16
	dl = 0
	dm = dl
	ct = dl
bw:
	j0 = m.G1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+377904+ct))))
	aS = dm
	bU = j1 | 65280
	ay = ct + 1
bx:
	if bU&1 == 0 {
		goto by
	}
	j2 = m.G1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2+377904+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bl+aS))) = uint8(j3)
	dn = 1
	bW = aS + dn
	bX = ay + dn
bz:
	if 3075 <= uint32(bW) {
		goto bA
	}
	if bU&512 == 0 {
		dm = bW
		ct = bX
		goto bw
	}
	aS = bW
	bU = int32(uint32(bU) >> 1)
	ay = bX
	goto bx
bA:
	if bX != 1239 {
		goto bB
	}
	cy = 0
	bY = cy
	cz = cy
	cA = cy
bC:
	j7 = m.G1
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(j7+377584+bY))))
	dr = j8 & 1023
	ds = 0
	bZ = m.Env.PyUnicode_DecodeUTF8(m, bl+cz, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	if bZ == ds {
		b0 = bZ
		goto D
	}
	if uint32(cA) < 10 {
		b0 = bZ
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = j9
D:
	if b0 != 0 {
		goto bD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	B = 0
	C = 1
	goto d
by:
	do = ay + 2
	j4 = m.G1
	dp = j4 + 377904 + ay
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	cu = dq & 255
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bE
	}
	cv = do
	bV = bm
	cw = cu
F:
	cx = bV + 3
	if cx == 0 {
		goto bF
	}
	base.MemoryCopy(m, bl+aS, bl+(aS-(cw+bV))+-3, cx)
bF:
	bW = cx + aS
	bX = cv
	goto bz
bE:
	if !(base.I32_extend8_s(bm) < 0) {
		cv = do
		bV = bm & 31
		cw = bm<<2&384 + cu
		goto F
	}
	j5 = m.G1
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+377904+ay+2))))
	cv = ay + 3
	bV = j6
	cw = bm<<7&16256 + cu
	goto F
G:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = 0
	C = jq
	goto d
bB:
	ps = m.G1
	pt = m.G6
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	m.Env.PyErr_SetString(m, pu, ps+77708)
	a = m.M
	c2 = 1
	jo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jo {
		B = 0
		C = c2
		goto d
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jp
	if jp != 0 {
		B = 0
		C = c2
		goto d
	}
	jq = c2
	goto G
bG:
	kb = m.G1
	b1 = bl + dv
	dx = m.Env.PyBytes_FromStringAndSize(m, b1, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[48]))) = dx
	if dx == 0 {
		goto l
	}
	kc = m.G1
	dy = 11
	dz = m.Env.PyBytes_FromStringAndSize(m, b1+dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[49]))) = dz
	if dz == 0 {
		goto l
	}
	kd = m.G1
	dA = m.Env.PyBytes_FromStringAndSize(m, b1+22, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[50]))) = dA
	if dA == 0 {
		goto l
	}
	ke = m.G1
	dB = m.Env.PyBytes_FromStringAndSize(m, b1+61, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[51]))) = dB
	if dB == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	cB = 112
bH:
	dE = 1
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf+958324+cB)))
	kh = m.Env.PyObject_Hash(m, kg)
	a = m.M
	if kh == -1 {
		bQ = dE
		goto j
	}
	dF = cB + 4
	if dF != 448 {
		cB = dF
		goto bH
	}
	ki = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[52]))) = dG
	if dG == 0 {
		bQ = dE
		goto j
	}
	dH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dH == 0 {
		goto m
	}
	kj = m.G1
	bn = m.Env.PyUnicode_FromStringAndSize(m, kj+95019, int32(9))
	a = m.M
	if bn == 0 {
		goto m
	}
	bo = m.Env.PyObject_GetItem(m, dH, bn)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bo == 0 {
		goto m
	}
	dK = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
J:
	if dK == -1 {
		goto m
	}
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[53]))) = dK
bI:
	kn = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kn
	dO = 1
	bp = m.Env.PyTuple_Pack(m, dO, b)
	a = m.M
	if bp == 0 {
		goto bJ
	}
	dP = m.G1
	dQ = Fn6089(m, 0, dP+798032, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[54]))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dR {
		dT = dQ
		goto bK
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dS
	if dS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bL:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[54])))
	dT = kp
bK:
	if dT != 0 {
		goto bM
	}
bJ:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq != 0 {
		c0 = dO
		goto w
	}
bM:
	dU = 0
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr != 0 {
		aR = dU
		goto h
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[55])))
	if kt == 0 {
		goto K
	}
	dV = 0
	cC = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[41])))
	kv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[56])))
	kw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[57])))
	kx = m.Env.PyObject_SetAttr(m, ku, kv, kw)
	a = m.M
	if dV <= kx {
		goto K
	}
	ji = 0
	jj = 1
	jk = dV
bN:
	D = ji
	E = jj
	F = jk
	G = 0
	H = 1
	goto g
bD:
	ka = m.G1
	*(*int32)(unsafe.Add(a, uint32(ka+958324+bY+112))) = b0
	dv = cz + dr
	dw = cA + 1
	if dw != 80 {
		bY = bY + 4
		cz = dv
		cA = dw
		goto bC
	}
	goto bG
l:
	c1 = 1
	jl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jl {
		B = 0
		C = c1
		goto d
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jm
	jn = 0
	if jm == jn {
		jq = c1
		goto G
	}
	jr = 0
	js = c1
	jt = jn
	goto C
L:
	ji = jg
	jj = jh
	jk = 0
	goto bN
h:
	jg = aR
	jh = 1
	goto L
w:
	jg = 0
	jh = c0
	goto L
m:
	dN = 1
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[53]))) = dN
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		c0 = dN
		goto w
	}
	goto bI
K:
	cD = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cD == 0 {
		aR = dU
		goto h
	}
	ky = m.G1
	kz = m.Env.PyDict_GetItemString(m, cD, ky+25364)
	a = m.M
	if kz != 0 {
		goto bO
	}
	dW = 0
	dX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[41])))
	kB = m.Env.PyDict_SetItemString(m, cD, dX+25364, kA)
	a = m.M
	if kB < dW {
		aR = dW
		goto h
	}
bO:
	N = m.G1
	cE = m.G9
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[58]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[59]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[60]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[61]))) = N + 958752
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62]))) = N + 958708
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63]))) = N + 958696
	dY = 0
	kC = Fn6090(m)
	a = m.M
	if kC < dY {
		aR = dY
		goto h
	}
	dZ = 0
	kD = Fn6091(m)
	a = m.M
	if kD < dZ {
		aR = dZ
		goto h
	}
	d0 = 0
	kE = Fn6092(m)
	a = m.M
	if kE < d0 {
		aR = d0
		goto h
	}
	b2 = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[64])))
	az = Fn6093(m, kG, b2, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == b2 {
		aR = b2
		goto h
	}
	d1 = 0
	d2 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[42])))
	kI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[64])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, az)
	a = m.M
	if d1 <= kJ {
		goto bP
	}
	d = 1
	c = az
	e = d1
a:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		goto M
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	jc = 0
	if e != 0 {
		v = jc
		w = d
		x = e
		goto c
	}
	f = jc
	g = d
	h = 1
b:
	jd = 0
	D = f
	E = g
	F = jd
	G = jd
	H = h
	goto g
i:
	cZ = 1
	je = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < je {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jf
	if jf != 0 {
		D = Z
		E = aa
		F = ab
		G = ac
		H = cZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	D = Z
	E = aa
	F = ab
	G = ac
	H = cZ
	goto g
e:
	Z = V
	aa = W
	ab = X
	ac = 0
	ad = Y
	goto i
c:
	V = v
	W = w
	X = 0
	Y = x
	goto e
bP:
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto N
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	b3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	o = Fn6093(m, kN, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o == 0 {
		f = 0
		g = 2
		h = 1
		goto b
	}
	cF = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[67])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[66])))
	aT = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[65])))
	aU = Fn6094(m, o, d7)
	a = m.M
	if aU == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[42])))
	kQ = m.Env.PyDict_SetItem(m, kP, d7, aU)
	a = m.M
	if kQ < 0 {
		d = aT
		c = o
		e = aU
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	aV = Fn6094(m, o, d6)
	a = m.M
	if aV == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[42])))
	kT = m.Env.PyDict_SetItem(m, kS, d6, aV)
	a = m.M
	if kT < 0 {
		d = aT
		c = o
		e = aV
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ea {
		goto P
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eb
	if eb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	aW = Fn6094(m, o, d5)
	a = m.M
	if aW == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[42])))
	kW = m.Env.PyDict_SetItem(m, kV, d5, aW)
	a = m.M
	if kW < 0 {
		d = aT
		c = o
		e = aW
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Q:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto R
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	eh = 1
	kY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[70])))
	ag = Fn6093(m, kY, b+80, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag == 0 {
		f = 0
		g = 4
		h = eh
		goto b
	}
	ei = 4
	kZ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[69])))
	aX = Fn6094(m, ag, ej)
	a = m.M
	if aX == 0 {
		d = ei
		c = ag
		e = 0
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[42])))
	k2 = m.Env.PyDict_SetItem(m, k1, ej, aX)
	a = m.M
	if k2 < 0 {
		d = ei
		c = ag
		e = aX
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto S
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
S:
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	eo = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	ep = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[72])))
	ah = Fn6093(m, k4, b+80, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	if ah == 0 {
		f = 0
		g = 5
		h = ep
		goto b
	}
	eq = 5
	k5 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[71])))
	aY = Fn6094(m, ah, er)
	a = m.M
	if aY == 0 {
		d = eq
		c = ah
		e = 0
		goto a
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[42])))
	k8 = m.Env.PyDict_SetItem(m, k7, er, aY)
	a = m.M
	if k8 < 0 {
		d = eq
		c = ah
		e = aY
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < es {
		goto U
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = et
	if et != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	ew = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k9
	ex = 1
	la = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[74])))
	ai = Fn6093(m, la, b+80, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if ai == 0 {
		f = 0
		g = 6
		h = ex
		goto b
	}
	ey = 6
	lb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[73])))
	aZ = Fn6094(m, ai, ez)
	a = m.M
	if aZ == 0 {
		d = ey
		c = ai
		e = 0
		goto a
	}
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[42])))
	le = m.Env.PyDict_SetItem(m, ld, ez, aZ)
	a = m.M
	if le < 0 {
		d = ey
		c = ai
		e = aZ
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	eE = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lf
	eF = 1
	lg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[74])))
	aj = Fn6093(m, lg, b+80, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj == 0 {
		f = 0
		g = 7
		h = eF
		goto b
	}
	eG = 7
	lh = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[75])))
	a0 = Fn6094(m, aj, eH)
	a = m.M
	if a0 == 0 {
		d = eG
		c = aj
		e = 0
		goto a
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[42])))
	lk = m.Env.PyDict_SetItem(m, lj, eH, a0)
	a = m.M
	if lk < 0 {
		d = eG
		c = aj
		e = a0
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	eM = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	eN = 1
	lm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[74])))
	ak = Fn6093(m, lm, b+80, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if ak == 0 {
		f = 0
		g = 8
		h = eN
		goto b
	}
	eO = 8
	ln = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[76])))
	a1 = Fn6094(m, ak, eP)
	a = m.M
	if a1 == 0 {
		d = eO
		c = ak
		e = 0
		goto a
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[42])))
	lq = m.Env.PyDict_SetItem(m, lp, eP, a1)
	a = m.M
	if lq < 0 {
		d = eO
		c = ak
		e = a1
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aa:
	eS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eS {
		goto ab
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eT
	if eT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	eU = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	eV = 1
	ls = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[74])))
	al = Fn6093(m, ls, b+80, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if al == 0 {
		f = 0
		g = 9
		h = eV
		goto b
	}
	eW = 9
	lt = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[77])))
	a2 = Fn6094(m, al, eX)
	a = m.M
	if a2 == 0 {
		d = eW
		c = al
		e = 0
		goto a
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[42])))
	lw = m.Env.PyDict_SetItem(m, lv, eX, a2)
	a = m.M
	if lw < 0 {
		d = eW
		c = al
		e = a2
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	e2 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lx
	e3 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[74])))
	am = Fn6093(m, ly, b+80, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	if am == 0 {
		f = 0
		g = 10
		h = e3
		goto b
	}
	e4 = 10
	lz = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[78])))
	a3 = Fn6094(m, am, e5)
	a = m.M
	if a3 == 0 {
		d = e4
		c = am
		e = 0
		goto a
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[42])))
	lC = m.Env.PyDict_SetItem(m, lB, e5, a3)
	a = m.M
	if lC < 0 {
		d = e4
		c = am
		e = a3
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	fa = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lD
	fb = 1
	lE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[74])))
	an = Fn6093(m, lE, b+80, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	if an == 0 {
		f = 0
		g = 11
		h = fb
		goto b
	}
	fc = 11
	lF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[79])))
	a4 = Fn6094(m, an, fd)
	a = m.M
	if a4 == 0 {
		d = fc
		c = an
		e = 0
		goto a
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[42])))
	lI = m.Env.PyDict_SetItem(m, lH, fd, a4)
	a = m.M
	if lI < 0 {
		d = fc
		c = an
		e = a4
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto ag
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto ah
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	fi = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lJ
	fj = 1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[74])))
	ao = Fn6093(m, lK, b+80, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if ao == 0 {
		f = 0
		g = 12
		h = fj
		goto b
	}
	fk = 12
	lL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[80])))
	a5 = Fn6094(m, ao, fl)
	a = m.M
	if a5 == 0 {
		d = fk
		c = ao
		e = 0
		goto a
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[42])))
	lO = m.Env.PyDict_SetItem(m, lN, fl, a5)
	a = m.M
	if lO < 0 {
		d = fk
		c = ao
		e = a5
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	fq = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	cG = 1
	lQ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[82])))
	ap = Fn6093(m, lQ, b+80, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	if ap == 0 {
		f = 0
		g = 13
		h = cG
		goto b
	}
	fr = 13
	lR = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[81])))
	a6 = Fn6094(m, ap, fs)
	a = m.M
	if a6 == 0 {
		d = fr
		c = ap
		e = 0
		goto a
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[42])))
	lU = m.Env.PyDict_SetItem(m, lT, fs, a6)
	a = m.M
	if lU < 0 {
		d = fr
		c = ap
		e = a6
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		goto ak
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ak:
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto al
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[66])))
	a7 = Fn6095(m, lW)
	a = m.M
	if a7 == 0 {
		f = 0
		g = 16
		h = cG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	fx = 16
	l = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if l == 0 {
		d = fx
		c = a7
		e = 0
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
am:
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fA + 1
bQ:
	O = Fn6096(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if O == 0 {
		d = fx
		c = l
		e = l
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fB {
		goto an
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fC
	if fC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	k = Fn6097(m, O)
	a = m.M
	if k == 0 {
		fD = 0
		V = fD
		W = 16
		X = fD
		Y = l
		goto e
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[83])))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[84])))
	I = Fn6098(m, k, O, fF, fF, lX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		d = 16
		c = k
		e = l
		goto a
	}
	if O == l {
		goto bR
	}
	lY = m.G1
	lZ = m.Env.PyDict_SetItemString(m, I, lY+88550, l)
	a = m.M
	if !(0 <= lZ) {
		d = 16
		c = k
		e = l
		goto a
	}
bR:
	fG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ao:
	aq = 17
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = aq
		c = k
		e = 0
		goto a
	}
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[85])))
	l3 = m.G62
	l4 = m.Env.PyDict_SetItem(m, p, l2, l3)
	a = m.M
	if l4 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	if y == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fI = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[86])))
	l6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[65])))
	l7 = m.Env.PyDict_SetItem(m, y, l5, l6)
	a = m.M
	if l7 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fJ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[85])))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[87])))
	ma = m.Env.PyDict_SetItem(m, y, l8, l9)
	a = m.M
	if ma < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[88])))
	mc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[89])))
	md = m.Env.PyDict_SetItem(m, y, mb, mc)
	a = m.M
	if md < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	bq = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[90])))
	mf = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	mg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[42])))
	mh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[91])))
	J = Fn6099(m, bq+797968, me, mf, mg, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	if J == 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	mi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = p
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fM + 1
bT:
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		goto ap
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	fP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mk = m.G9
	ml = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[92])))
	if mj != mk {
		goto bU
	}
	mm = m.Env.PyDict_SetItem(m, I, fR, J)
	a = m.M
	fS = mm
bV:
	cH = 0
	if fS < cH {
		d = aq
		c = k
		e = cH
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto ar
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fU
	if fU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[83])))
	aA = Fn6100(m, k, mp, O, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	if aA != 0 {
		goto bW
	}
	d = 16
	c = k
	e = cH
	goto a
bU:
	mn = m.Env.PyObject_SetItem(m, I, fR, J)
	a = m.M
	fS = mn
	goto bV
bW:
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	fV = 0
	fW = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[42])))
	ms = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[83])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, aA)
	a = m.M
	if !(fV <= mt) {
		d = 16
		c = k
		e = fV
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fZ {
		goto at
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f0
	if f0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[66])))
	a8 = Fn6095(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if a8 != 0 {
		goto bX
	}
	i4 = 20
	i5 = 0
bY:
	i6 = i4
	i7 = i5
	i8 = 1
bZ:
	i9 = 0
	av = i9
	bR = i6
	aw = i9
	ax = i7
	bS = i8
	goto k
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	br = 1
	n = m.Env.PyTuple_FromArray(m, b+80, br)
	a = m.M
	if n == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f7 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f7 + 1
b0:
	P = Fn6096(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	b4 = 20
	cI = 0
	if P == cI {
		d = b4
		c = n
		e = cI
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ax
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	aB = Fn6097(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	if aB == 0 {
		d = b4
		c = n
		e = cI
		goto a
	}
	cJ = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[93])))
	mw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[84])))
	u = Fn6098(m, aB, P, gb, gb, mw, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	if u == cJ {
		d = b4
		c = n
		e = cJ
		goto a
	}
	if P == n {
		goto b1
	}
	gc = 0
	mx = m.G1
	my = m.Env.PyDict_SetItemString(m, u, mx+88550, n)
	a = m.M
	if my < gc {
		d = b4
		c = n
		e = gc
		goto a
	}
b1:
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto ay
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto x
	}
	gf = 0
	cK = 20
	gg = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[94])))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[95])))
	mB = m.Env.PyDict_SetItem(m, z, mz, mA)
	a = m.M
	if mB < gf {
		d = cK
		c = z
		e = gf
		goto a
	}
	gh = 0
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[96])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[95])))
	mE = m.Env.PyDict_SetItem(m, z, mC, mD)
	a = m.M
	if mE < gh {
		d = cK
		c = z
		e = gh
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mG = m.G9
	mH = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[97])))
	if mF != mG {
		goto b2
	}
	mI = m.Env.PyDict_SetItem(m, u, gj, z)
	a = m.M
	gk = mI
b3:
	gl = 0
	if gk < gl {
		d = cK
		c = z
		e = gl
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto b4
	}
	f = 0
	g = 24
	h = br
	goto b
x:
	f = 0
	g = 20
	h = br
	goto b
b2:
	mJ = m.Env.PyObject_SetItem(m, u, gj, z)
	a = m.M
	gk = mJ
	goto b3
b4:
	cL = 0
	a9 = 24
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[98])))
	mM = m.G62
	mN = m.Env.PyDict_SetItem(m, q, mL, mM)
	a = m.M
	if mN < cL {
		d = a9
		c = q
		e = cL
		goto a
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	if A == 0 {
		d = a9
		c = q
		e = cL
		goto a
	}
	gp = 0
	gq = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[86])))
	mP = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[65])))
	mQ = m.Env.PyDict_SetItem(m, A, mO, mP)
	a = m.M
	if mQ < gp {
		d = a9
		c = q
		e = gp
		goto a
	}
	gr = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[98])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[95])))
	mT = m.Env.PyDict_SetItem(m, A, mR, mS)
	a = m.M
	if mT < gr {
		d = a9
		c = q
		e = gr
		goto a
	}
	gt = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[88])))
	mV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[99])))
	mW = m.Env.PyDict_SetItem(m, A, mU, mV)
	a = m.M
	if !(0 <= mW) {
		d = a9
		c = q
		e = 0
		goto a
	}
	bs = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	mY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[84])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[42])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[101])))
	K = Fn6099(m, bs+797984, mX, mY, mZ, m0)
	a = m.M
	if K == 0 {
		d = a9
		c = q
		e = 0
		goto a
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = q
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gu + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = A
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gv + 1
b6:
	gw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gw {
		goto aA
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gx
	if gx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gy {
		goto aB
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gz
	if gz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m3 = m.G9
	m4 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[92])))
	if m2 != m3 {
		goto b7
	}
	m5 = m.Env.PyDict_SetItem(m, u, gA, K)
	a = m.M
	gB = m5
b8:
	gC = 0
	if gC <= gB {
		goto b9
	}
	V = gC
	W = 24
	X = 0
	Y = K
	goto e
b7:
	m6 = m.Env.PyObject_SetItem(m, u, gA, K)
	a = m.M
	gB = m6
	goto b8
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gD {
		goto aC
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gE
	if gE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[93])))
	aC = Fn6100(m, aB, m8, P, u)
	a = m.M
	if aC == 0 {
		goto x
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gF = 0
	gG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[42])))
	nb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[93])))
	nc = m.Env.PyDict_SetItem(m, na, nb, aC)
	a = m.M
	if !(gF <= nc) {
		V = gF
		W = 20
		X = 0
		Y = aC
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	gJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gJ {
		goto aE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gK
	if gK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gL {
		goto aF
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gM
	if gM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gN {
		goto aG
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gO
	if gO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6101(m, bt, b+76, b+56, b+52)
	a = m.M
	bu = 0
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[67])))
	ar = Fn6095(m, ne)
	a = m.M
	if ar == bu {
		bw = bu
		bx = bu
		by = bu
		bz = bu
		goto n
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[83])))
	aD = Fn6095(m, ng)
	a = m.M
	if aD != 0 {
		goto ca
	}
	g5 = ar
	g6 = 0
cb:
	g7 = 0
	bw = g7
	bx = g7
	by = g5
	bz = g6
n:
	Fn6087(m, bw)
	a = m.M
	aF = 0
	Fn6087(m, aF)
	a = m.M
	Fn6087(m, bx)
	a = m.M
	Fn6087(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	Fn6087(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	Fn6087(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	Fn6087(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	nv = m.G68
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = Fn6103(m, bt, nw)
	a = m.M
	if nx != 0 {
		goto cc
	}
	hb = 28
cd:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6106(m, bt, nC, nD, nE)
	a = m.M
	f = 0
	g = hb
	h = br
	goto b
aH:
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6101(m, bA, b+52, b+56, b+76)
	a = m.M
	bB = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[67])))
	at = Fn6095(m, nM)
	a = m.M
	if at == bB {
		bD = bB
		bE = bB
		bF = bB
		bG = bB
		goto o
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[93])))
	aG = Fn6095(m, nO)
	a = m.M
	if aG != 0 {
		goto ce
	}
	ht = at
	hu = 0
cf:
	hv = 0
	bD = hv
	bE = hv
	bF = ht
	bG = hu
o:
	aI = 0
	Fn6087(m, aI)
	a = m.M
	Fn6087(m, bD)
	a = m.M
	Fn6087(m, bE)
	a = m.M
	Fn6087(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	Fn6087(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	Fn6087(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn6087(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	n3 = m.G68
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn6103(m, bA, n4)
	a = m.M
	if n5 != 0 {
		goto cg
	}
	hy = 34
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6106(m, bA, oa, ob, oc)
	a = m.M
	f = 0
	g = hy
	h = br
	goto b
aI:
	bw = 0
	bx = aD
	by = ar
	bz = ha
	goto n
ci:
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto aJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ns = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6087(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6087(m, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6087(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	goto aH
ca:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[64])))
	as = Fn6095(m, ni)
	a = m.M
	if as == 0 {
		ha = 0
		goto aI
	}
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[102])))
	nk = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if gQ == 0 {
		goto cj
	}
	nl = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	ba = nl
ck:
	if ba != 0 {
		goto cl
	}
	bw = as
	bx = aD
	by = ar
	bz = 0
	goto n
cj:
	nm = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	ba = nm
	goto ck
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aK:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gT
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	bb = Fn6102(m, ba, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	gU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gU {
		goto aL
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gV
	if gV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	if bb == 0 {
		ha = gT
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = Fn6102(m, ar, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	Fn6087(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	gW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gW {
		goto aM
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gX
	if gX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aN:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g1 {
		goto aO
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g2
	if g2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aO:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	if aE == bv {
		bw = bv
		bx = bv
		by = g0
		bz = bv
		goto n
	}
	g3 = 0
	g4 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42])))
	nq = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[103])))
	nr = m.Env.PyDict_SetItem(m, np, nq, aE)
	a = m.M
	if g3 <= nr {
		goto ci
	}
	g5 = g3
	g6 = aE
	goto cb
cm:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6087(m, nF)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	nG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6087(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	nH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6087(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	nI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6106(m, bt, nI, nJ, nK)
	a = m.M
	goto aH
cc:
	b6 = m.G1
	Fn6104(m, b6+25364, 28, b6+2023)
	a = m.M
	Fn6105(m, bt, b+68, b+60, b+64)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[42])))
	nz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[103])))
	nA = m.G5
	nB = m.Env.PyDict_SetItem(m, ny, nz, nA)
	a = m.M
	if 0 <= nB {
		goto cm
	}
	hb = 30
	goto cd
aP:
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[76])))
	be = Fn6095(m, ok)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	if be == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cP = 1
	r = m.Env.PyTuple_FromArray(m, b+80, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	hA = 48
	cQ = 0
	if r == cQ {
		f = cQ
		g = hA
		h = cP
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hB {
		goto aR
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hC
	if hC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	hD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hD + 1
cn:
	Q = Fn6096(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cR = 0
	if Q == cR {
		D = cQ
		E = hA
		F = cR
		G = cR
		H = cP
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		goto aS
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	aJ = Fn6097(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aQ
	}
	hG = 1
	cS = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[104])))
	ol = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	om = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105])))
	i = Fn6098(m, aJ, Q, hH, hH, ol, om)
	a = m.M
	if i != 0 {
		goto co
	}
	f = 0
	g = 48
	h = hG
	goto b
cp:
	hw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hw {
		goto aT
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hx
	if hx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6087(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b7
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6087(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6087(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto aP
ce:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[64])))
	au = Fn6095(m, nQ)
	a = m.M
	if au != 0 {
		goto cq
	}
	hj = 0
cr:
	bD = 0
	bE = aG
	bF = at
	bG = hj
	goto o
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	aH = Fn6102(m, at, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn6087(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	hk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hk {
		goto aU
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hl
	if hl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	hm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hm {
		goto aV
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hn
	if hn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aV:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	if aH == bC {
		bD = bC
		bE = bC
		bF = bC
		bG = ho
		goto o
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[42])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[106])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, aH)
	a = m.M
	if hr <= nZ {
		goto cp
	}
	ht = hr
	hu = aH
	goto cf
cq:
	nR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[102])))
	nS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hd == 0 {
		goto ct
	}
	nT = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, au, hc)
	a = m.M
	bc = nT
cu:
	if bc != 0 {
		goto cv
	}
	bD = au
	bE = aG
	bF = at
	bG = 0
	goto o
ct:
	nU = m.Env.PyObject_GetAttr(m, au, hc)
	a = m.M
	bc = nU
	goto cu
cv:
	he = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < he {
		goto aX
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hf
	if hf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nW
	bd = Fn6102(m, bc, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	hh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hh {
		goto aY
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hi
	if hi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	if bd != 0 {
		goto cs
	}
	hj = hg
	goto cr
cw:
	od = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6087(m, od)
	a = m.M
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hz
	oe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6087(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hz
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6087(m, of)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6106(m, bA, og, oh, oi)
	a = m.M
	goto aP
cg:
	b8 = m.G1
	Fn6104(m, b8+25364, 34, b8+2023)
	a = m.M
	Fn6105(m, bA, b+64, b+68, b+72)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[42])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, n6, n7, n8)
	a = m.M
	if 0 <= n9 {
		goto cw
	}
	hy = 36
	goto ch
aQ:
	i4 = 48
	i5 = 0
	goto bY
co:
	if Q == r {
		goto cx
	}
	hI = 0
	on = m.G1
	oo = m.Env.PyDict_SetItemString(m, i, on+88550, r)
	a = m.M
	if !(hI <= oo) {
		V = hI
		W = 48
		X = 0
		Y = i
		goto e
	}
cx:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hJ {
		goto aZ
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hK
	if hK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bH = 64
	if R == 0 {
		hL = 0
		V = hL
		W = bH
		X = hL
		Y = i
		goto e
	}
	hM = 0
	hN = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[107])))
	oq = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[65])))
	or = m.Env.PyDict_SetItem(m, R, op, oq)
	a = m.M
	if or < hM {
		v = hM
		w = bH
		x = i
		goto c
	}
	cT = 0
	hO = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[88])))
	ot = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[99])))
	ou = m.Env.PyDict_SetItem(m, R, os, ot)
	a = m.M
	if ou < cT {
		v = cT
		w = bH
		x = i
		goto c
	}
	bI = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[108])))
	ow = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84])))
	ox = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[42])))
	oy = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[109])))
	S = Fn6099(m, bI+798000, ov, ow, ox, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S == 0 {
		v = cT
		w = bH
		x = i
		goto c
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = R
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
	if bJ == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oB = m.G9
	oC = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[110])))
	if oA != oB {
		goto cy
	}
	oD = m.Env.PyDict_SetItem(m, i, hP, S)
	a = m.M
	hQ = oD
cz:
	b9 = 0
	if hQ < b9 {
		i3 = bH
		goto a0
	}
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[104])))
	aK = Fn6100(m, aJ, oG, Q, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	if aK != 0 {
		goto cA
	}
	i1 = 0
	i2 = b9
cB:
	Z = i1
	aa = 48
	ab = i2
	ac = 0
	ad = i
	goto i
cy:
	oE = m.Env.PyObject_SetItem(m, i, hP, S)
	a = m.M
	hQ = oE
	goto cz
a0:
	V = 0
	W = i3
	X = b9
	Y = i
	goto e
cA:
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ca = 39
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[81])))
	aL = Fn6095(m, oJ)
	a = m.M
	if aL == 0 {
		i3 = ca
		goto a0
	}
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[69])))
	bf = Fn6095(m, oL)
	a = m.M
	if bf == 0 {
		V = aL
		W = 45
		X = b9
		Y = i
		goto e
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	cV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oN
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[112])))
	if aM == 0 {
		Z = aL
		aa = ca
		ab = bf
		ac = cU
		ad = i
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hT + 1
cC:
	bK = m.Env.PyObject_Vectorcall(m, aL, b+80|4, int32(-2147483647), aM)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hU {
		goto a2
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hV
	if hV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	hW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hW {
		goto a3
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hX
	if hX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a3:
	hY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a4:
	if bK == 0 {
		h0 = 0
		Z = h0
		aa = ca
		ab = h0
		ac = cU
		ad = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	bg = Fn6102(m, bK, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		goto a5
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
a5:
	if bg == 0 {
		v = h1
		w = ca
		x = i
		goto c
	}
	h4 = 0
	h5 = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[42])))
	oP = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[104])))
	oQ = m.Env.PyDict_SetItem(m, oO, oP, bg)
	a = m.M
	if !(h4 <= oQ) {
		i1 = h4
		i2 = 0
		goto cB
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h6 {
		goto a6
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7
	if h7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto a7
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h9
	if h9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		goto a8
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ib
	if ib != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	ic = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ic {
		goto a9
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = id
	if id != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a9:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto ba
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[76])))
	bh = Fn6095(m, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	if bh == 0 {
		f = ie
		g = 78
		h = hG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	ii = 1
	s = m.Env.PyTuple_FromArray(m, b+80, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if s == 0 {
		i6 = 78
		i7 = 0
		i8 = ii
		goto bZ
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ij {
		goto bb
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ik
	if ik != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = il + 1
cD:
	j = Fn6096(m, s)
	a = m.M
	if j == 0 {
		f = 0
		g = 78
		h = 1
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bc:
	aN = Fn6097(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	cb = 0
	if aN == cb {
		ce = cb
		goto p
	}
	cW = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[113])))
	oT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	oU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[114])))
	L = Fn6098(m, aN, j, io, io, oT, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		ce = cb
		goto p
	}
	if j == s {
		goto bd
	}
	ip = 0
	oV = m.G1
	oW = m.Env.PyDict_SetItemString(m, L, oV+88550, s)
	a = m.M
	if ip <= oW {
		goto bd
	}
	iZ = 0
	i0 = ip
cE:
	Z = iZ
	aa = 78
	ab = i0
	ac = 0
	ad = j
	goto i
p:
	iZ = ce
	i0 = 0
	goto cE
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bL = 94
	if T == 0 {
		v = cb
		w = bL
		x = j
		goto c
	}
	is = 0
	it = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[107])))
	oY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[65])))
	oZ = m.Env.PyDict_SetItem(m, T, oX, oY)
	a = m.M
	if oZ < is {
		v = is
		w = bL
		x = j
		goto c
	}
	cX = 0
	iu = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[88])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[99])))
	o2 = m.Env.PyDict_SetItem(m, T, o0, o1)
	a = m.M
	if o2 < cX {
		v = cX
		w = bL
		x = j
		goto c
	}
	bM = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[115])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[84])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[42])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[116])))
	U = Fn6099(m, bM+798016, o3, o4, o5, o6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if U == 0 {
		v = cX
		w = bL
		x = j
		goto c
	}
	o7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	if bN == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o9 = m.G9
	pa = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[110])))
	if o8 != o9 {
		goto cF
	}
	pb = m.Env.PyDict_SetItem(m, L, iv, U)
	a = m.M
	iw = pb
cG:
	bO = 0
	if iw < bO {
		v = bO
		w = bL
		x = j
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ix {
		goto bf
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iy
	if iy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[113])))
	aO = Fn6100(m, aN, pe, j, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	if aO == 0 {
		ce = bO
		goto p
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	cc = 69
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[81])))
	aP = Fn6095(m, ph)
	a = m.M
	if aP == 0 {
		v = bO
		w = cc
		x = j
		goto c
	}
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[69])))
	bi = Fn6095(m, pj)
	a = m.M
	if bi != 0 {
		goto cH
	}
	Z = bO
	aa = 75
	ab = 0
	ac = aP
	ad = j
	goto i
cF:
	pc = m.Env.PyObject_SetItem(m, L, iv, U)
	a = m.M
	iw = pc
	goto cG
cH:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	cY = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pl
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[112])))
	if aQ == cd {
		Z = cd
		aa = cc
		ab = bi
		ac = aP
		ad = j
		goto i
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iz {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iz + 1
cI:
	bP = m.Env.PyObject_Vectorcall(m, aP, b+80|4, int32(-2147483647), aQ)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iA {
		goto bg
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iB
	if iB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	iC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iC {
		goto bh
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iD
	if iD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto bi
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bi:
	if bP == 0 {
		v = cd
		w = cc
		x = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	bj = Fn6102(m, bP, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	iH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	if bj == 0 {
		v = iG
		w = cc
		x = j
		goto c
	}
	iJ = 0
	iK = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[42])))
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	po = m.Env.PyDict_SetItem(m, pm, pn, bj)
	a = m.M
	if po < iJ {
		ce = iJ
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iL {
		goto bk
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iM
	if iM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto bl
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		goto bm
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iR {
		goto bn
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iS
	if iS != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iT {
		goto bo
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iU
	if iU != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bo:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		c0 = 1
		goto w
	}
	iV = 0
	iW = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[42])))
	pq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[118])))
	pr = m.Env.PyDict_SetItem(m, pp, pq, bk)
	a = m.M
	if !(iV <= pr) {
		V = iV
		W = 1
		X = 0
		Y = bk
		goto e
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iX {
		goto f
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iY
	if iY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto f
bs:
	pz = m.Env.PyErr_Occurred(m)
	a = m.M
	if pz != 0 {
		goto f
	}
	pA = m.G1
	pB = m.G3
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	m.Env.PyErr_SetString(m, pC, pA+25359)
	a = m.M
	goto f
bu:
	jN = 0
	goto bv
}
func Fn7291(m *base.Module, l0 int32) int32 {
	a := m.M
	var kA, i, kB, dj, kC, kD, kE, dk, dl, b4, cl, dm, dn, do, dp, dq int32
	var dr, cm, kF, kG, kH, kI, cn, ds, co, dt, kJ, du, cp, kK, dv, kL int32
	var dw, dx, dy, dz, dA, dB, dC, cq, aa, bp, dD, dE, cr, kM, kN, a0 int32
	var b5, aM, kO, kP, dF, dG, kQ, dH, dI, cs, bq, kR, kS, ct, b6, cu int32
	var cv, b7, b8, cw, b9, cx, cy, kT, kU, dJ, dK, ca, kV, cb, dL, dM int32
	var kW, dN, dO, kX, az, dP, kY, dQ, kZ, dR, k0, dS, k1, dT, k2, dU int32
	var k3, dV, k4, dW, dX, dY, cz, k5, k6, k7, dZ, k8, d0, br, d1, d2 int32
	var d3, d4, k9, la, d5, lb, lc, cA, ld, d6, d7, d8, d9, ea, le, lf int32
	var lg, cB, lh, li, lj, lk, cC, ll, lm, eb, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, cD, lx, ly, ab, cE, ec, ed, a1, ee, a2, ef, lz int32
	var lA, lB, eg, eh, a3, ei, lC, lD, lE, ej, ek, a4, el, lF, lG, lH int32
	var em, en, eo, ep, eq, lI, er, lJ, aN, es, lK, et, a5, eu, lL, lM int32
	var lN, ev, ew, ex, ey, ez, lO, eA, lP, aO, eB, lQ, eC, a6, eD, lR int32
	var lS, lT, eE, eF, eG, eH, eI, lU, eJ, lV, aP, eK, lW, lX, a7, eL int32
	var eM, lY, lZ, l1, eN, eO, eP, eQ, eR, l2, eS, l3, aQ, eT, l4, l5 int32
	var a8, eU, eV, l6, l7, l8, eW, eX, eY, eZ, e0, l9, e1, ma, aR, e2 int32
	var mb, e3, a9, e4, mc, md, me, e5, e6, e7, e8, e9, mf, fa, mg, aS int32
	var fb, mh, fc, ba, fd, mi, mj, mk, fe, ff, fg, fh, fi, ml, fj, mm int32
	var aT, fk, mn, fl, bb, fm, mo, mp, mq, fn, fo, fp, fq, fr, mr, fs int32
	var ms, aU, ft, mt, fu, bc, fv, mu, mv, mw, fw, fx, fy, fz, fA, mx int32
	var cc, my, aV, fB, mz, fC, bd, fD, mA, mB, mC, fE, fF, fG, fH, fI int32
	var cd, mD, fJ, mE, mF, v, Y, w, fK, mG, mH, mI, mJ, fL, fM, mK int32
	var mL, mM, fN, mN, mO, mP, mQ, cF, mR, mS, mT, mU, I, fO, fP, mV int32
	var mW, mX, fQ, fR, mY, mZ, m0, fS, fT, m1, m2, m3, fU, fV, m4, m5 int32
	var m6, fW, fX, m7, m8, m9, fY, fZ, na, nb, nc, cG, bs, nd, ne, nf int32
	var ng, ak, nh, f0, f1, f2, f3, f4, f5, ni, nj, nk, f6, nl, nm, f7 int32
	var f8, f9, ga, gb, nn, no, gc, np, aW, nq, gd, ge, nr, ns, nt, gf int32
	var gg, gh, gi, nu, nv, be, cH, gj, O, gk, gl, gm, x, gn, gp, gq int32
	var J, gr, bt, cI, gs, nw, nx, y, gt, gu, ny, nz, gv, gw, ce, W int32
	var K, gx, gy, nA, nB, nC, gz, gA, nD, nE, nF, gB, gC, nG, nH, nI int32
	var gD, gE, nJ, nK, nL, gF, gG, nM, nN, nO, gH, gI, nP, nQ, nR, gJ int32
	var bu, nS, nT, nU, nV, ae, nW, nX, nY, cJ, gK, bv, nZ, n0, n1, gL int32
	var n2, n3, gM, gN, gO, gP, n4, n5, aA, gQ, n6, gR, gS, gT, gU, n7 int32
	var n8, n9, gV, gW, gX, gY, gZ, g0, g1, g2, oa, ob, bf, P, cK, g3 int32
	var g4, g5, cf, n, cL, g6, g7, g8, q, cM, g9, oc, od, j, ha, hb int32
	var oe, of, hc, hd, N, he, bg, hf, og, oh, oi, hg, hh, oj, ok, ol int32
	var hi, hj, om, on, oo, hk, hl, op, oq, or, hm, bw, os, ot, ou, ov int32
	var X, ow, bx, ox, oy, hn, ho, oz, oA, by, hp, hq, hr, oB, oC, bz int32
	var oD, oE, oF, hs, oG, oH, ht, hu, hv, hw, cN, an, hx, hy, oI, oJ int32
	var oK, cO, bA, oL, oM, oN, oO, ao, oP, bB, oQ, oR, oS, hz, oT, oU int32
	var hA, hB, hC, hD, af, hE, cP, hF, oV, oW, oX, cQ, hG, oY, oZ, o0 int32
	var bC, o1, o2, o3, o4, ap, o5, bD, o6, o7, o8, hH, o9, pa, hI, hJ int32
	var hK, hL, hM, pb, pc, aX, pd, hN, hO, pe, pf, pg, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, ph, pi, bh, hX, hY, Q, hZ, h0, h1, r, h2, h3 int32
	var t, h4, cg, cR, h5, pj, pk, o, h6, pl, pm, h7, h8, cS, A, L int32
	var h9, ia, pn, po, pp, ib, ic, pq, pr, ps, id, ie, pt, pu, pv, ig int32
	var ih, pw, px, py, ii, ij, pz, pA, pB, ik, il, pC, pD, pE, bE, pF int32
	var pG, pH, pI, ag, pJ, pK, pL, cT, im, bF, pM, pN, pO, in, pP, pQ int32
	var io, ip, iq, ah, ir, pR, pS, pT, is, pU, pV, pW, bG, pX, pY, pZ int32
	var p0, aq, p1, bH, p2, p3, p4, it, p5, p6, iu, iv, iw, ix, p7, p8 int32
	var aB, p9, iy, iz, iA, iB, qa, qb, qc, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, qd, qe, bi, R, iK, iL, iM, cU, s, cV, iN, iO, iP, u, cW int32
	var cX, cY, cZ, iQ, c0, iR, qf, qg, p, iS, qh, qi, iT, iU, c1, z int32
	var al, B, iV, iW, qj, qk, ql, iX, iY, qm, qn, qo, iZ, i0, qp, qq int32
	var qr, i1, i2, qs, qt, qu, i3, i4, qv, qw, qx, i5, i6, qy, qz, qA int32
	var i7, i8, qB, qC, qD, c2, bI, qE, qF, qG, qH, ai, qI, qJ, qK, c3 int32
	var i9, bJ, qL, qM, qN, ja, qO, qP, jb, jc, jd, je, bK, aj, jf, jg int32
	var jh, qQ, qR, qS, c4, ji, qT, qU, qV, bL, qW, qX, qY, qZ, ar, q0 int32
	var bM, q1, q2, q3, jj, q4, q5, jk, jl, jm, jn, q6, q7, aC, q8, jo int32
	var jp, jq, jr, q9, ra, rb, js, jt, ju, jv, jw, jx, jy, jz, jA, ch int32
	var rc, jB, rd, re, Z, c5, as, jC, jD, rf, rg, rh, c6, bN, ri, rj int32
	var rk, rl, am, rm, rn, c7, jE, bO, ro, rp, rq, jF, rr, rs, jG, jH int32
	var jI, jJ, jK, jL, rt, ru, rv, aY, jM, rw, jN, jO, rx, ry, rz, jP int32
	var jQ, jR, jS, jT, bj, jU, jV, rA, rB, rC, jW, jX, jY, jZ, bP, bQ int32
	var bR, bS, j0, j1, j2, j3, j4, aD, aE, aF, aG, aH, j5, S, T, U int32
	var V, j6, j7, j8, j9, ka, kb, ac, ad, c8, c9, da, db, at, au, av int32
	var aw, ax, ay, c, d, e, f, b, g, h, kc, kd, C, D, E, F int32
	var G, H, ke, kf, bT, bU, bV, bW, bX, bk, bl, bm, bn, bo, kg, kh int32
	var bY, bZ, b0, b1, aI, aJ, aK, aL, ki, kj, aZ, b2, b3, kk, kl, ci int32
	var cj, dc, km, kn, ko, dd, de, kp, kq, rD, rE, rF, df, dg, kr, ks int32
	var kt, ku, k, l, rG, kv, rH, rI, dh, kw, ck, rJ, kx, ky, rK, rL int32
	var rM, rN, rO, rP, kz, di int32
	var rQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kJ, nh, nq, nW, nX, n6, ow, oP, o5, pd, pJ, pK, p1, p9, qI, qJ
	_, _, _, _ = q0, q8, rm, rw
	kA = m.G0
	i = kA - 256
	m.G0 = i
	kB = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[119])))
	if dj == 0 {
		goto a6
	}
	if dj != l0 {
		goto a7
	}
	di = 0
C:
	m.G0 = i + 256
	return di
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dk + 1
a8:
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[119]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[120]))) = b4
	cl = 0
	if b4 != 0 {
		goto a9
	}
	k = cl
	l = 1
b:
	rG = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[119])))
	if kv == 0 {
		goto ba
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[120])))
	if k^1|base.B2i32(rI == 0) != 0 {
		ck = kv
		goto bb
	}
	dh = m.G1
	Fn7312(m, dh+97481, l, dh+3488)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[119])))
	if kw == 0 {
		goto h
	}
	ck = kw
bb:
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[119]))) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kx {
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ky
	if ky != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
h:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[119])))
	if rP != 0 {
		goto bc
	}
	kz = -1
bd:
	di = kz
	goto C
a7:
	kC = m.G1
	kD = m.G6
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	m.Env.PyErr_SetString(m, kE, kC+106283)
	a = m.M
	di = -1
	goto C
a9:
	dm = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dm + 1
be:
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[121]))) = do
	if do == 0 {
		k = cl
		l = 1
		goto b
	}
	dp = m.G1
	dq = m.Env.PyImport_AddModuleRef(m, dp+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[122]))) = dq
	if dq == 0 {
		k = cl
		l = 1
		goto b
	}
	dr = 0
	cm = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[119])))
	kG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[121])))
	kH = m.Env.PyObject_SetAttrString(m, kF, cm+88218, kG)
	a = m.M
	if !(dr <= kH) {
		k = dr
		l = 1
		goto b
	}
	kI = m.G7
	cn = *(*int32)(unsafe.Add(a, uint32(kI)))
	if cn&-65536 == 51314688 {
		goto bf
	}
	ds = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(cn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(cn)>>(uint(ds)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co + 97486
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = co + 57751
	dt = i + 48
	kJ = m.Env.PyOS_snprintf(m, dt, int32(200), co+79204, i+ds)
	a = m.M
	du = 1
	cp = 0
	kK = m.Env.PyErr_WarnEx(m, cp, dt, du)
	a = m.M
	if kK < cp {
		k = cp
		l = du
		goto b
	}
bf:
	dv = 0
	kL = m.G1
	dw = m.Env.PyTuple_New(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[123]))) = dw
	if dw == 0 {
		k = dv
		l = 1
		goto b
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyBytes_FromStringAndSize(m, dy+107070, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[124]))) = dz
	if dz == 0 {
		k = dx
		l = 1
		goto b
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyUnicode_FromStringAndSize(m, dB+107070, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[125]))) = dC
	if dC == 0 {
		k = dA
		l = 1
		goto b
	}
	cq = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, cq, int32(14303))
	a = m.M
	if aa == cq {
		k = cq
		l = 1
		goto b
	}
	bp = aa + 16
	dD = 0
	dE = dD
	cr = dD
bg:
	kM = m.G1
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+425504+cr))))
	a0 = dE
	b5 = kN | 65280
	aM = cr + 1
bh:
	if b5&1 == 0 {
		goto bi
	}
	kO = m.G1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO+425504+aM))))
	*(*uint8)(unsafe.Add(a, uint32(bp+a0))) = uint8(kP)
	dF = 1
	b7 = a0 + dF
	b8 = aM + dF
bj:
	if 14303 <= uint32(b7) {
		goto bk
	}
	if b5&512 == 0 {
		dE = b7
		cr = b8
		goto bg
	}
	a0 = b7
	b5 = int32(uint32(b5) >> 1)
	aM = b8
	goto bh
bk:
	if b8 != 4594 {
		goto bl
	}
	cw = 0
	b9 = cw
	cx = cw
	cy = cw
bm:
	kT = m.G1
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT+424944+b9))))
	dJ = kU & 4095
	dK = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bp+cx, dJ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ca
	if ca == dK {
		cb = ca
		goto D
	}
	if uint32(cy) < 37 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(i)+48))
	cb = kV
D:
	if cb != 0 {
		goto bn
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	k = 0
	l = 1
	goto b
bi:
	dG = aM + 2
	kQ = m.G1
	dH = kQ + 425504 + aM
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	cs = dI & 255
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dH+1))))
	if dI <= -1 {
		goto bo
	}
	ct = dG
	b6 = bq
	cu = cs
E:
	cv = b6 + 3
	if cv == 0 {
		goto bp
	}
	base.MemoryCopy(m, bp+a0, bp+(a0-(cu+b6))+-3, cv)
bp:
	b7 = cv + a0
	b8 = ct
	goto bj
bo:
	if !(base.I32_extend8_s(bq) < 0) {
		ct = dG
		b6 = bq & 31
		cu = bq<<2&384 + cs
		goto E
	}
	kR = m.G1
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+425504+aM+2))))
	ct = aM + 3
	b6 = kS
	cu = bq<<7&16256 + cs
	goto E
F:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = kt
	l = ku
	goto b
bl:
	rD = m.G1
	rE = m.G6
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+77708)
	a = m.M
	df = 0
	dg = 1
	kr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kr {
		k = df
		l = dg
		goto b
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ks
	if ks != 0 {
		k = df
		l = dg
		goto b
	}
	kt = df
	ku = dg
	goto F
bq:
	kX = m.G1
	az = bp + dN
	dP = m.Env.PyBytes_FromStringAndSize(m, az, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[126]))) = dP
	if dP == 0 {
		goto i
	}
	kY = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, az+41, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[127]))) = dQ
	if dQ == 0 {
		goto i
	}
	kZ = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, az+158, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[128]))) = dR
	if dR == 0 {
		goto i
	}
	k0 = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, az+235, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[129]))) = dS
	if dS == 0 {
		goto i
	}
	k1 = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, az+360, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[130]))) = dT
	if dT == 0 {
		goto i
	}
	k2 = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, az+449, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[131]))) = dU
	if dU == 0 {
		goto i
	}
	k3 = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, az+531, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[132]))) = dV
	if dV == 0 {
		goto i
	}
	k4 = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, az+563, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[133]))) = dW
	if dW == 0 {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cz = 196
br:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+970356+cz)))
	k7 = m.Env.PyObject_Hash(m, k6)
	a = m.M
	if k7 == -1 {
		goto q
	}
	dZ = cz + 4
	if dZ != 780 {
		cz = dZ
		goto br
	}
	k8 = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	d0 = 1
	br = m.Env.PyTuple_Pack(m, d0, i)
	a = m.M
	if br == 0 {
		goto bs
	}
	d1 = m.G1
	d2 = Fn7292(m, 0, d1+824000, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[134]))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d3 {
		d5 = d2
		goto bt
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = d4
	if d4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[134])))
	d5 = la
bt:
	if d5 != 0 {
		goto H
	}
bs:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto H
	}
	k = 1
	l = d0
	goto b
bn:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW+970356+b9+196))) = cb
	dN = cx + dJ
	dO = cy + 1
	if dO != 138 {
		b9 = b9 + 4
		cx = dN
		cy = dO
		goto bm
	}
	goto bq
i:
	dd = 0
	de = 1
	kp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kp {
		k = dd
		l = de
		goto b
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kq
	if kq == 0 {
		kt = dd
		ku = de
		goto F
	}
	k = dd
	l = de
	goto b
H:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc != 0 {
		goto e
	}
	cA = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[134])))
	d6 = 0
	d7 = Fn7292(m, ld, cA+824088, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[135]))) = d7
	if d7 == d6 {
		goto bv
	}
	d8 = m.G1
	d9 = 0
	ea = Fn7292(m, d9, d8+824108, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[136]))) = ea
	if ea != 0 {
		goto bw
	}
bv:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le != 0 {
		goto e
	}
bw:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[137])))
	if lg == 0 {
		goto bx
	}
	cB = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[119])))
	li = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[138])))
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[139])))
	lk = m.Env.PyObject_SetAttr(m, lh, li, lj)
	a = m.M
	if lk < 0 {
		goto e
	}
bx:
	cC = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cC == 0 {
		goto e
	}
	ll = m.G1
	lm = m.Env.PyDict_GetItemString(m, cC, ll+97486)
	a = m.M
	if lm != 0 {
		goto by
	}
	eb = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[119])))
	lo = m.Env.PyDict_SetItemString(m, cC, eb+97486, ln)
	a = m.M
	if lo < 0 {
		goto e
	}
by:
	lp = Fn7293(m)
	a = m.M
	if lp < 0 {
		goto e
	}
	lq = Fn7294(m)
	a = m.M
	if lq < 0 {
		goto e
	}
	lr = Fn7295(m)
	a = m.M
	if lr < 0 {
		goto e
	}
	ls = Fn7296(m)
	a = m.M
	if ls < 0 {
		goto e
	}
	lt = Fn7297(m)
	a = m.M
	if lt < 0 {
		goto e
	}
	lu = Fn7298(m)
	a = m.M
	if lu < 0 {
		goto e
	}
	lv = Fn7299(m)
	a = m.M
	if lv < 0 {
		goto e
	}
	lw = Fn7300(m)
	a = m.M
	if lw < 0 {
		goto e
	}
	cD = m.G1
	rQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = rQ
	lx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[142])))
	ab = Fn7301(m, ly, i+48, 3)
	a = m.M
	if ab == 0 {
		goto e
	}
	cE = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[141])))
	ed = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[143])))
	a1 = 1
	ee = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[140])))
	a2 = Fn7302(m, ab, ee)
	a = m.M
	if a2 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ef = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[120])))
	lB = m.Env.PyDict_SetItem(m, lA, ee, a2)
	a = m.M
	if lB < ef {
		S = a1
		T = a2
		U = ef
		V = ab
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	a3 = Fn7302(m, ab, ed)
	a = m.M
	if a3 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ei = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[120])))
	lE = m.Env.PyDict_SetItem(m, lD, ed, a3)
	a = m.M
	if lE < ei {
		S = a1
		T = a3
		U = ei
		V = ab
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ej {
		goto J
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ek
	if ek != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	a4 = Fn7302(m, ab, ec)
	a = m.M
	if a4 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	el = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[120])))
	lH = m.Env.PyDict_SetItem(m, lG, ec, a4)
	a = m.M
	if lH < el {
		S = a1
		T = a4
		U = el
		V = ab
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto L
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	eq = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lI
	er = 1
	lJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[145])))
	aN = Fn7301(m, lJ, i+48, er)
	a = m.M
	if aN != 0 {
		goto bz
	}
	k = er
	l = 3
	goto b
e:
	ko = 1
	k = ko
	l = ko
	goto b
M:
	dc = 1
	km = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < km {
		k = dc
		l = ci
		goto b
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kn
	if kn != 0 {
		k = dc
		l = ci
		goto b
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	k = dc
	l = ci
	goto b
l:
	if aZ == 0 {
		goto r
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kk {
		goto r
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kl
	if kl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	if b3 != 0 {
		ci = b2
		cj = b3
		goto M
	}
	k = 1
	l = b2
	goto b
k:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		aZ = aI
		b2 = aJ
		b3 = aK
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aZ = aI
	b2 = aJ
	b3 = aK
	goto l
m:
	if b1 == 0 {
		aZ = bY
		b2 = bZ
		b3 = b0
		goto l
	}
	aI = bY
	aJ = bZ
	aK = b0
	aL = b1
	goto k
n:
	kg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kg {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kh
	if kh != 0 {
		bY = bk
		bZ = bl
		b0 = bm
		b1 = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	bY = bk
	bZ = bl
	b0 = bm
	b1 = bo
	goto m
o:
	if bW == 0 {
		bY = bT
		bZ = bU
		b0 = bV
		b1 = bX
		goto m
	}
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	goto n
c:
	ke = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ke {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kf
	if kf != 0 {
		bT = C
		bU = D
		bV = F
		bW = G
		bX = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bT = C
	bU = D
	bV = F
	bW = G
	bX = H
	goto o
a:
	kc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kc {
		goto N
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kd
	if kd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	if e == 0 {
		bT = c
		bU = d
		bV = f
		bW = g
		bX = h
		goto o
	}
	C = c
	D = d
	E = e
	F = f
	G = g
	H = h
	goto c
g:
	c = at
	d = au
	e = 0
	f = av
	b = aw
	g = ax
	h = ay
	goto a
s:
	db = 0
	at = db
	au = c8
	av = c9
	aw = da
	ax = db
	ay = db
	goto g
f:
	c8 = ac
	c9 = 0
	da = ad
	goto s
O:
	kb = 0
	c = j6
	d = j7
	e = j8
	f = j9
	b = ka
	g = kb
	h = kb
	goto a
d:
	j6 = 0
	j7 = S
	j8 = T
	j9 = U
	ka = V
	goto O
bz:
	es = 3
	lK = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[144])))
	a5 = Fn7302(m, aN, et)
	a = m.M
	if a5 == 0 {
		ac = es
		ad = aN
		goto f
	}
	eu = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[120])))
	lN = m.Env.PyDict_SetItem(m, lM, et, a5)
	a = m.M
	if lN < eu {
		S = es
		T = a5
		U = eu
		V = aN
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		goto P
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ew
	if ew != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
P:
	ex = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	ez = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lO
	eA = 1
	lP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[147])))
	aO = Fn7301(m, lP, i+48, eA)
	a = m.M
	if aO == 0 {
		k = eA
		l = 4
		goto b
	}
	eB = 4
	lQ = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[146])))
	a6 = Fn7302(m, aO, eC)
	a = m.M
	if a6 == 0 {
		ac = eB
		ad = aO
		goto f
	}
	eD = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[120])))
	lT = m.Env.PyDict_SetItem(m, lS, eC, a6)
	a = m.M
	if lT < eD {
		S = eB
		T = a6
		U = eD
		V = aO
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eE {
		goto R
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
S:
	eI = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lU
	eJ = 1
	lV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[149])))
	aP = Fn7301(m, lV, i+48, eJ)
	a = m.M
	if aP == 0 {
		k = eJ
		l = 5
		goto b
	}
	eK = 5
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[148])))
	a7 = Fn7302(m, aP, lX)
	a = m.M
	if a7 == 0 {
		ac = eK
		ad = aP
		goto f
	}
	eL = 0
	eM = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[120])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[150])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, a7)
	a = m.M
	if l1 < eL {
		S = eK
		T = a7
		U = eL
		V = aP
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	eR = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l2
	eS = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[149])))
	aQ = Fn7301(m, l3, i+48, eS)
	a = m.M
	if aQ == 0 {
		k = eS
		l = 6
		goto b
	}
	eT = 6
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[151])))
	a8 = Fn7302(m, aQ, l5)
	a = m.M
	if a8 == 0 {
		ac = eT
		ad = aQ
		goto f
	}
	eU = 0
	eV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[120])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[152])))
	l8 = m.Env.PyDict_SetItem(m, l6, l7, a8)
	a = m.M
	if l8 < eU {
		S = eT
		T = a8
		U = eU
		V = aQ
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	eY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eY {
		goto W
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eZ
	if eZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
W:
	e0 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l9
	e1 = 1
	ma = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[154])))
	aR = Fn7301(m, ma, i+48, e1)
	a = m.M
	if aR == 0 {
		k = e1
		l = 7
		goto b
	}
	e2 = 7
	mb = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[153])))
	a9 = Fn7302(m, aR, e3)
	a = m.M
	if a9 == 0 {
		ac = e2
		ad = aR
		goto f
	}
	e4 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[120])))
	me = m.Env.PyDict_SetItem(m, md, e3, a9)
	a = m.M
	if me < e4 {
		S = e2
		T = a9
		U = e4
		V = aR
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
X:
	e7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	e9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mf
	fa = 1
	mg = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[156])))
	aS = Fn7301(m, mg, i+48, fa)
	a = m.M
	if aS == 0 {
		k = fa
		l = 8
		goto b
	}
	fb = 8
	mh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[155])))
	ba = Fn7302(m, aS, fc)
	a = m.M
	if ba == 0 {
		ac = fb
		ad = aS
		goto f
	}
	fd = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[120])))
	mk = m.Env.PyDict_SetItem(m, mj, fc, ba)
	a = m.M
	if mk < fd {
		S = fb
		T = ba
		U = fd
		V = aS
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aa:
	fi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	fj = 1
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[158])))
	aT = Fn7301(m, mm, i+48, fj)
	a = m.M
	if aT == 0 {
		k = fj
		l = 9
		goto b
	}
	fk = 9
	mn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[157])))
	bb = Fn7302(m, aT, fl)
	a = m.M
	if bb == 0 {
		ac = fk
		ad = aT
		goto f
	}
	fm = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[120])))
	mq = m.Env.PyDict_SetItem(m, mp, fl, bb)
	a = m.M
	if mq < fm {
		S = fk
		T = bb
		U = fm
		V = aT
		goto d
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ab
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	fr = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mr
	fs = 1
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[160])))
	aU = Fn7301(m, ms, i+48, fs)
	a = m.M
	if aU == 0 {
		k = fs
		l = 10
		goto b
	}
	ft = 10
	mt = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[159])))
	bc = Fn7302(m, aU, fu)
	a = m.M
	if bc == 0 {
		ac = ft
		ad = aU
		goto f
	}
	fv = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[120])))
	mw = m.Env.PyDict_SetItem(m, mv, fu, bc)
	a = m.M
	if mw < fv {
		S = ft
		T = bc
		U = fv
		V = aU
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fy {
		goto ae
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fz
	if fz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	fA = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mx
	cc = 1
	my = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[162])))
	aV = Fn7301(m, my, i+48, cc)
	a = m.M
	if aV == 0 {
		k = cc
		l = 11
		goto b
	}
	fB = 11
	mz = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[161])))
	bd = Fn7302(m, aV, fC)
	a = m.M
	if bd == 0 {
		ac = fB
		ad = aV
		goto f
	}
	fD = 0
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[120])))
	mC = m.Env.PyDict_SetItem(m, mB, fC, bd)
	a = m.M
	if mC < fD {
		S = fB
		T = bd
		U = fD
		V = aV
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		goto af
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	fG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fG {
		goto ag
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fH
	if fH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ag:
	fI = 0
	cd = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[123])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[163])))
	mE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[164])))
	mF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[165])))
	v = Fn7303(m, fI, mD, fJ, fJ, mE, mF)
	a = m.M
	if v == 0 {
		k = cc
		l = 14
		goto b
	}
	Y = 59
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		c8 = Y
		c9 = fI
		da = v
		goto s
	}
	fK = 0
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[166])))
	mI = m.G5
	mJ = m.Env.PyDict_SetItem(m, w, mH, mI)
	a = m.M
	if mJ < fK {
		S = Y
		T = w
		U = fK
		V = v
		goto d
	}
	fL = 0
	fM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[167])))
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[168])))
	mM = m.Env.PyDict_SetItem(m, w, mK, mL)
	a = m.M
	if mM < fL {
		S = Y
		T = w
		U = fL
		V = v
		goto d
	}
	fN = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[169])))
	mP = m.G5
	mQ = m.Env.PyDict_SetItem(m, w, mO, mP)
	a = m.M
	if mQ < fN {
		S = Y
		T = w
		U = fN
		V = v
		goto d
	}
	cF = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[170])))
	mT = m.G5
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < cF {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		S = Y
		T = w
		U = cF
		V = v
		goto d
	}
	fO = 0
	fP = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[166])))
	mW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[171])))
	mX = m.Env.PyDict_SetItem(m, I, mV, mW)
	a = m.M
	if mX < fO {
		aD = Y
		aE = w
		aF = fO
		aG = v
		aH = I
		goto j
	}
	fQ = 0
	fR = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[172])))
	mZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[173])))
	m0 = m.Env.PyDict_SetItem(m, I, mY, mZ)
	a = m.M
	if m0 < fQ {
		aD = Y
		aE = w
		aF = fQ
		aG = v
		aH = I
		goto j
	}
	fS = 0
	fT = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[174])))
	m2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[175])))
	m3 = m.Env.PyDict_SetItem(m, I, m1, m2)
	a = m.M
	if m3 < fS {
		aD = Y
		aE = w
		aF = fS
		aG = v
		aH = I
		goto j
	}
	fU = 0
	fV = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[167])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[176])))
	m6 = m.Env.PyDict_SetItem(m, I, m4, m5)
	a = m.M
	if m6 < fU {
		aD = Y
		aE = w
		aF = fU
		aG = v
		aH = I
		goto j
	}
	fW = 0
	fX = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[169])))
	m8 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[177])))
	m9 = m.Env.PyDict_SetItem(m, I, m7, m8)
	a = m.M
	if m9 < fW {
		aD = Y
		aE = w
		aF = fW
		aG = v
		aH = I
		goto j
	}
	fY = 0
	fZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[170])))
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[178])))
	nc = m.Env.PyDict_SetItem(m, I, na, nb)
	a = m.M
	if nc < fY {
		aD = Y
		aE = w
		aF = fY
		aG = v
		aH = I
		goto j
	}
	cG = 0
	bs = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[179])))
	ne = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[164])))
	nf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	ng = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[180])))
	ak = Fn7304(m, bs+823840, cG, nd, ne, nf, ng)
	a = m.M
	if ak == cG {
		aD = Y
		aE = w
		aF = cG
		aG = v
		aH = I
		goto j
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = w
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = f0 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = I
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = f1 + 1
bB:
	f2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f2 {
		goto ah
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f3
	if f3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	f4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ni = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nj = m.G9
	nk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[181])))
	if ni != nj {
		goto bC
	}
	nl = m.Env.PyDict_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nl
bD:
	f8 = 0
	if f7 < f8 {
		j1 = Y
		j2 = f8
		j3 = ak
		goto aj
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f9 {
		goto ak
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga
	if ga != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	gb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[123])))
	no = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[163])))
	gc = 14
	np = m.G8
	aW = Fn7305(m, np, no, nn, v)
	a = m.M
	if aW == 0 {
		ac = gc
		ad = v
		goto f
	}
	nq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	gd = 0
	ge = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[120])))
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[163])))
	nt = m.Env.PyDict_SetItem(m, nr, ns, aW)
	a = m.M
	if nt < gd {
		j1 = gc
		j2 = gd
		j3 = aW
		goto aj
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gf {
		goto al
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gg
	if gg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		goto am
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	if gi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[163])))
	be = Fn7306(m, nv)
	a = m.M
	if be != 0 {
		goto bE
	}
	k = cc
	l = 162
	goto b
j:
	j5 = 0
	c = j5
	d = aD
	e = aE
	f = aF
	b = aG
	g = aH
	h = j5
	goto a
bC:
	nm = m.Env.PyObject_SetItem(m, v, f6, ak)
	a = m.M
	f7 = nm
	goto bD
aj:
	j4 = 0
	at = j4
	au = j1
	av = j2
	aw = v
	ax = j4
	ay = j3
	goto g
bE:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = be
	cH = 0
	gj = 162
	O = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if O == cH {
		c8 = gj
		c9 = cH
		da = be
		goto s
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto an
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	gm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gm + 1
bF:
	x = Fn7307(m, O)
	a = m.M
	if x == 0 {
		gn = 0
		at = gn
		au = gj
		av = cH
		aw = O
		ax = gn
		ay = O
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto ao
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gq
	if gq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	J = Fn7308(m, x)
	a = m.M
	if J == 0 {
		gr = 0
		bk = gr
		bl = 162
		bm = gr
		bn = x
		bo = O
		goto n
	}
	bt = 162
	cI = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[182])))
	nw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[164])))
	nx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[183])))
	y = Fn7303(m, J, x, gs, gs, nw, nx)
	a = m.M
	if y == 0 {
		gt = 0
		at = gt
		au = bt
		av = gt
		aw = J
		ax = x
		ay = O
		goto g
	}
	if x == O {
		goto bG
	}
	gu = 0
	ny = m.G1
	nz = m.Env.PyDict_SetItemString(m, y, ny+88550, O)
	a = m.M
	if !(gu <= nz) {
		c = 0
		d = bt
		e = y
		f = gu
		b = J
		g = x
		h = O
		goto a
	}
bG:
	gv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gv {
		goto ap
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gw
	if gw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ce = 0
	W = m.Env.PyList_New(m, ce)
	a = m.M
	if W == ce {
		aD = bt
		aE = y
		aF = ce
		aG = J
		aH = x
		goto j
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		c = 0
		d = 226
		e = y
		f = ce
		b = J
		g = x
		h = W
		goto a
	}
	gx = 0
	gy = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[166])))
	nB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[184])))
	nC = m.Env.PyDict_SetItem(m, K, nA, nB)
	a = m.M
	if !(gx <= nC) {
		c = K
		d = 226
		e = y
		f = gx
		b = J
		g = x
		h = W
		goto a
	}
	gz = 0
	gA = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[172])))
	nE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[173])))
	nF = m.Env.PyDict_SetItem(m, K, nD, nE)
	a = m.M
	if !(gz <= nF) {
		c = K
		d = 226
		e = y
		f = gz
		b = J
		g = x
		h = W
		goto a
	}
	gB = 0
	gC = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[174])))
	nH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[185])))
	nI = m.Env.PyDict_SetItem(m, K, nG, nH)
	a = m.M
	if !(gB <= nI) {
		c = K
		d = 226
		e = y
		f = gB
		b = J
		g = x
		h = W
		goto a
	}
	gD = 0
	gE = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[167])))
	nK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[176])))
	nL = m.Env.PyDict_SetItem(m, K, nJ, nK)
	a = m.M
	if !(gD <= nL) {
		c = K
		d = 226
		e = y
		f = gD
		b = J
		g = x
		h = W
		goto a
	}
	gF = 0
	gG = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[169])))
	nN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[177])))
	nO = m.Env.PyDict_SetItem(m, K, nM, nN)
	a = m.M
	if !(gF <= nO) {
		c = K
		d = 226
		e = y
		f = gF
		b = J
		g = x
		h = W
		goto a
	}
	gH = 0
	gI = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[170])))
	nQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[186])))
	nR = m.Env.PyDict_SetItem(m, K, nP, nQ)
	a = m.M
	if !(gH <= nR) {
		c = K
		d = 226
		e = y
		f = gH
		b = J
		g = x
		h = W
		goto a
	}
	gJ = 0
	bu = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[187])))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[164])))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[120])))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[188])))
	ae = Fn7304(m, bu+823856, gJ, nS, nT, nU, nV)
	a = m.M
	if ae == 0 {
		c = K
		d = 226
		e = y
		f = gJ
		b = J
		g = x
		h = W
		goto a
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	nX = m.Env.PyList_Append(m, W, ae)
	a = m.M
	nY = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cJ
	gK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gK + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = K
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv + 1
	if bv == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	nZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n0 = m.G9
	n1 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[181])))
	if nZ != n0 {
		goto bI
	}
	n2 = m.Env.PyDict_SetItem(m, y, gL, ae)
	a = m.M
	gM = n2
bJ:
	gN = 0
	if gN <= gM {
		goto bK
	}
	c = gN
	d = 226
	e = y
	f = ae
	b = J
	g = x
	h = W
	goto a
bI:
	n3 = m.Env.PyObject_SetItem(m, y, gL, ae)
	a = m.M
	gM = n3
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[182])))
	aA = Fn7305(m, J, n5, x, y)
	a = m.M
	if aA == 0 {
		gQ = 0
		c = gQ
		d = bt
		e = y
		f = gQ
		b = J
		g = x
		h = W
		goto a
	}
	n6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	Fn7309(m, W, aA)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gR {
		goto ar
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gS
	if gS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	gT = 0
	gU = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[120])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[182])))
	n9 = m.Env.PyDict_SetItem(m, n7, n8, aA)
	a = m.M
	if !(gT <= n9) {
		c = gT
		d = bt
		e = y
		f = aA
		b = J
		g = x
		h = 0
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	gX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gX {
		goto at
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gY
	if gY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gZ {
		goto au
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g0
	if g0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto av
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[155])))
	bf = Fn7306(m, ob)
	a = m.M
	if bf == 0 {
		k = 1
		l = 330
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bf
	P = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if P == 0 {
		cK = 0
		bk = cK
		bl = 330
		bm = cK
		bn = bf
		bo = cK
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g3 {
		goto aw
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g4
	if g4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aw:
	g5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g5 + 1
bL:
	cf = 330
	n = Fn7307(m, P)
	a = m.M
	if n == 0 {
		cL = 0
		at = cL
		au = cf
		av = cL
		aw = P
		ax = P
		ay = cL
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g6 {
		goto ax
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g7
	if g7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	g8 = 0
	q = Fn7308(m, n)
	a = m.M
	if q == 0 {
		j6 = g8
		j7 = cf
		j8 = n
		j9 = 0
		ka = P
		goto O
	}
	cM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[148])))
	oc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[164])))
	od = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[190])))
	j = Fn7303(m, q, n, g9, g9, oc, od)
	a = m.M
	if j == 0 {
		ha = 0
		c = g8
		d = cf
		e = n
		f = ha
		b = P
		g = q
		h = ha
		goto a
	}
	if n == P {
		goto bM
	}
	hb = 0
	oe = m.G1
	of = m.Env.PyDict_SetItemString(m, j, oe+88550, P)
	a = m.M
	if !(hb <= of) {
		c = hb
		d = cf
		e = n
		f = j
		b = P
		g = q
		h = 0
		goto a
	}
bM:
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hc {
		goto ay
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hd
	if hd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N != 0 {
		goto bN
	}
	bP = 343
	bQ = n
	bR = j
	bS = q
p:
	j0 = 0
	C = j0
	D = bP
	E = bQ
	F = bR
	G = bS
	H = j0
	goto c
bN:
	he = 0
	bg = 343
	hf = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[191])))
	oh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[192])))
	oi = m.Env.PyDict_SetItem(m, N, og, oh)
	a = m.M
	if !(he <= oi) {
		c = he
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hg = 0
	hh = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[193])))
	ok = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[194])))
	ol = m.Env.PyDict_SetItem(m, N, oj, ok)
	a = m.M
	if !(hg <= ol) {
		c = hg
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hi = 0
	hj = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[195])))
	on = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[196])))
	oo = m.Env.PyDict_SetItem(m, N, om, on)
	a = m.M
	if !(hi <= oo) {
		c = hi
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hk = 0
	hl = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[197])))
	oq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[198])))
	or = m.Env.PyDict_SetItem(m, N, op, oq)
	a = m.M
	if !(hk <= or) {
		c = hk
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	hm = 0
	bw = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	ot = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[164])))
	ou = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[120])))
	ov = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[200])))
	X = Fn7304(m, bw+823872, hm, os, ot, ou, ov)
	a = m.M
	if X == 0 {
		c = hm
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = 0
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	bx = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[201])))
	hn = m.Env.PyObject_CallObject(m, oy, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = hn
	if hn == bx {
		c = bx
		d = bg
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	ho = 353
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[152])))
	by = Fn7306(m, oA)
	a = m.M
	if by == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 0
	hp = Fn7310(m, by, i+52, -2147483648)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hq {
		goto az
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hr
	if hr != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
az:
	if hp == 0 {
		c = bx
		d = ho
		e = n
		f = j
		b = N
		g = q
		h = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = N
	oB = *(*int32)(unsafe.Add(a, uint32(X)+56))
	*(*int32)(unsafe.Add(a, uint32(oB)+8)) = hp
	oC = m.G2
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = oC + 4170
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
	if bz == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	oD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oE = m.G9
	oF = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[181])))
	if oD != oE {
		goto bO
	}
	oG = m.Env.PyDict_SetItem(m, j, hs, X)
	a = m.M
	ht = oG
bP:
	hu = 0
	if hu <= ht {
		goto bQ
	}
	C = hu
	D = 343
	E = n
	F = j
	G = q
	H = X
	goto c
bO:
	oH = m.Env.PyObject_SetItem(m, j, hs, X)
	a = m.M
	ht = oH
	goto bP
bQ:
	hv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hv {
		goto aA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hw
	if hw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	cN = 401
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		bP = cN
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hx = 0
	hy = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[202])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[146])))
	oK = m.Env.PyDict_SetItem(m, an, oI, oJ)
	a = m.M
	if oK < hx {
		C = hx
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	cO = 0
	bA = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[203])))
	oM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[164])))
	oN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[120])))
	oO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
	ao = Fn7304(m, bA+823888, cO, oL, oM, oN, oO)
	a = m.M
	if ao == cO {
		C = cO
		D = cN
		E = n
		F = j
		G = q
		H = an
		goto c
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = an
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bB {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB + 1
	if bB == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	oQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oR = m.G9
	oS = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[205])))
	if oQ != oR {
		goto bR
	}
	oT = m.Env.PyDict_SetItem(m, j, hz, ao)
	a = m.M
	hA = oT
bS:
	hB = 0
	if hB <= hA {
		goto bT
	}
	c = hB
	d = 401
	e = n
	f = j
	b = ao
	g = q
	h = 0
	goto a
bR:
	oU = m.Env.PyObject_SetItem(m, j, hz, ao)
	a = m.M
	hA = oU
	goto bS
bT:
	hC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hC {
		goto aB
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hD
	if hD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		bP = 423
		bQ = n
		bR = j
		bS = q
		goto p
	}
	hE = 0
	cP = 423
	hF = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[206])))
	oW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[159])))
	oX = m.Env.PyDict_SetItem(m, af, oV, oW)
	a = m.M
	if !(hE <= oX) {
		c = hE
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	cQ = 0
	hG = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[202])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[207])))
	o0 = m.Env.PyDict_SetItem(m, af, oY, oZ)
	a = m.M
	if !(cQ <= o0) {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	bC = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[164])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[209])))
	ap = Fn7304(m, bC+823904, 8, o1, o2, o3, o4)
	a = m.M
	if ap == 0 {
		c = cQ
		d = cP
		e = n
		f = j
		b = af
		g = q
		h = 0
		goto a
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
	if bD == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	o6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o7 = m.G9
	o8 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[210])))
	if o6 != o7 {
		goto bU
	}
	o9 = m.Env.PyDict_SetItem(m, j, hH, ap)
	a = m.M
	hI = o9
bV:
	hJ = 0
	if hJ <= hI {
		goto bW
	}
	C = hJ
	D = 423
	E = n
	F = j
	G = q
	H = ap
	goto c
bU:
	pa = m.Env.PyObject_SetItem(m, j, hH, ap)
	a = m.M
	hI = pa
	goto bV
bW:
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	hM = 330
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[148])))
	aX = Fn7305(m, q, pc, n, j)
	a = m.M
	if aX == 0 {
		bP = hM
		bQ = n
		bR = j
		bS = q
		goto p
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	hN = 0
	hO = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[120])))
	pf = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[148])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, aX)
	a = m.M
	if pg < hN {
		C = hN
		D = hM
		E = n
		F = j
		G = q
		H = aX
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hP {
		goto aD
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hQ
	if hQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hR {
		goto aE
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hS
	if hS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	hT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hT {
		goto aF
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hU
	if hU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	hV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hV {
		goto aG
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hW
	if hW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[148])))
	bh = Fn7306(m, pi)
	a = m.M
	if bh == 0 {
		k = 1
		l = 433
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bh
	hX = 433
	hY = 0
	Q = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if Q != 0 {
		goto bX
	}
	cW = hX
	cX = bh
	cY = 0
	cZ = hY
aH:
	iQ = 0
	C = iQ
	D = cW
	E = cX
	F = iQ
	G = cY
	H = cZ
	goto c
bY:
	c0 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[211])))
	qf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[164])))
	qg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[212])))
	p = Fn7303(m, u, s, iR, iR, qf, qg)
	a = m.M
	if p != 0 {
		goto bZ
	}
	C = 0
	D = cU
	E = R
	F = u
	G = iP
	H = s
	goto c
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hZ {
		goto aI
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h0
	if h0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aI:
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h1 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = h1 + 1
b0:
	r = Fn7307(m, Q)
	a = m.M
	if r == 0 {
		cW = hX
		cX = Q
		cY = Q
		cZ = hY
		goto aH
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	t = Fn7308(m, r)
	a = m.M
	if t == 0 {
		h4 = 0
		bk = h4
		bl = 433
		bm = r
		bn = Q
		bo = h4
		goto n
	}
	cg = 433
	cR = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[213])))
	pj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[164])))
	pk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[214])))
	o = Fn7303(m, t, r, h5, h5, pj, pk)
	a = m.M
	if o == 0 {
		bP = cg
		bQ = t
		bR = r
		bS = Q
		goto p
	}
	if r == Q {
		goto b1
	}
	h6 = 0
	pl = m.G1
	pm = m.Env.PyDict_SetItemString(m, o, pl+88550, Q)
	a = m.M
	if pm < h6 {
		C = h6
		D = cg
		E = t
		F = r
		G = Q
		H = o
		goto c
	}
b1:
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	cS = 0
	A = m.Env.PyList_New(m, cS)
	a = m.M
	if A == 0 {
		C = cS
		D = cg
		E = t
		F = r
		G = 0
		H = o
		goto c
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		C = cS
		D = 442
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	h9 = 0
	ia = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[215])))
	po = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[216])))
	pp = m.Env.PyDict_SetItem(m, L, pn, po)
	a = m.M
	if !(h9 <= pp) {
		c = h9
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ib = 0
	ic = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[193])))
	pr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[194])))
	ps = m.Env.PyDict_SetItem(m, L, pq, pr)
	a = m.M
	if !(ib <= ps) {
		c = ib
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	id = 0
	ie = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[217])))
	pu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[218])))
	pv = m.Env.PyDict_SetItem(m, L, pt, pu)
	a = m.M
	if !(id <= pv) {
		c = id
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ig = 0
	ih = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[195])))
	px = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[196])))
	py = m.Env.PyDict_SetItem(m, L, pw, px)
	a = m.M
	if !(ig <= py) {
		c = ig
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ii = 0
	ij = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[197])))
	pA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[198])))
	pB = m.Env.PyDict_SetItem(m, L, pz, pA)
	a = m.M
	if !(ii <= pB) {
		c = ii
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	ik = 0
	il = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[219])))
	pD = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[220])))
	pE = m.Env.PyDict_SetItem(m, L, pC, pD)
	a = m.M
	if !(ik <= pE) {
		c = ik
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	bE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[221])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[164])))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[120])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[222])))
	ag = Fn7304(m, bE+823920, 0, pF, pG, pH, pI)
	a = m.M
	if ag == 0 {
		c = 0
		d = 442
		e = t
		f = r
		b = L
		g = A
		h = o
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	pK = m.Env.PyList_Append(m, A, ag)
	a = m.M
	pL = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cT
	im = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < im {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = im + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = L
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	if bF == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	pM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pN = m.G9
	pO = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[181])))
	if pM != pN {
		goto b3
	}
	pP = m.Env.PyDict_SetItem(m, o, in, ag)
	a = m.M
	io = pP
b4:
	if 0 <= io {
		goto b5
	}
	C = ag
	D = 442
	E = t
	F = r
	G = A
	H = o
	goto c
b3:
	pQ = m.Env.PyObject_SetItem(m, o, in, ag)
	a = m.M
	io = pQ
	goto b4
b5:
	ip = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ip {
		goto aL
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iq
	if iq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aL:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		C = 0
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	ir = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[206])))
	pS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[159])))
	pT = m.Env.PyDict_SetItem(m, ah, pR, pS)
	a = m.M
	if !(0 <= pT) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	is = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[202])))
	pV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[207])))
	pW = m.Env.PyDict_SetItem(m, ah, pU, pV)
	a = m.M
	if !(0 <= pW) {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	bG = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[224])))
	pY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[164])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[120])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[225])))
	aq = Fn7304(m, bG+823936, 8, pX, pY, pZ, p0)
	a = m.M
	if aq == 0 {
		C = ah
		D = 536
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = ah
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	if bH == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	p2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p3 = m.G9
	p4 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[210])))
	if p2 != p3 {
		goto b6
	}
	p5 = m.Env.PyDict_SetItem(m, o, it, aq)
	a = m.M
	iu = p5
b7:
	iv = 0
	if iv <= iu {
		goto b8
	}
	c = iv
	d = 536
	e = t
	f = r
	b = aq
	g = A
	h = o
	goto a
b6:
	p6 = m.Env.PyObject_SetItem(m, o, it, aq)
	a = m.M
	iu = p6
	goto b7
b8:
	iw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aM:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[213])))
	aB = Fn7305(m, t, p8, r, o)
	a = m.M
	if aB == 0 {
		C = 0
		D = cg
		E = t
		F = r
		G = A
		H = o
		goto c
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Fn7309(m, A, aB)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	iA = 0
	iB = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[120])))
	qb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[213])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, aB)
	a = m.M
	if !(iA <= qc) {
		c = iA
		d = 433
		e = t
		f = r
		b = aB
		g = 0
		h = o
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		goto aP
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	iG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	iI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iI {
		goto aR
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iJ
	if iJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[148])))
	bi = Fn7306(m, qe)
	a = m.M
	if bi == 0 {
		k = 1
		l = 547
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = bi
	R = m.Env.PyTuple_FromArray(m, i+48, int32(1))
	a = m.M
	if R == 0 {
		ci = 547
		cj = bi
		goto M
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = iM + 1
b9:
	cU = 547
	s = Fn7307(m, R)
	a = m.M
	if s == 0 {
		cV = 0
		C = cV
		D = cU
		E = R
		F = R
		G = cV
		H = cV
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iN {
		goto aT
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iO
	if iO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	iP = 0
	u = Fn7308(m, s)
	a = m.M
	if u != 0 {
		goto bY
	}
	cW = cU
	cX = R
	cY = iP
	cZ = s
	goto aH
bZ:
	if s == R {
		goto ca
	}
	iS = 0
	qh = m.G1
	qi = m.Env.PyDict_SetItemString(m, p, qh+88550, R)
	a = m.M
	if qi < iS {
		jY = iS
		jZ = R
		goto aU
	}
ca:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		goto aV
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	c1 = 0
	z = m.Env.PyList_New(m, c1)
	a = m.M
	if z != 0 {
		goto cb
	}
	at = c1
	au = 547
	av = u
	aw = p
	ax = 0
	ay = s
	goto g
aU:
	c = jY
	d = 547
	e = jZ
	f = u
	b = p
	g = 0
	h = s
	goto a
cb:
	al = 553
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		c = c1
		d = al
		e = z
		f = u
		b = p
		g = 0
		h = s
		goto a
	}
	iV = 0
	iW = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[226])))
	qk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[227])))
	ql = m.Env.PyDict_SetItem(m, B, qj, qk)
	a = m.M
	if ql < iV {
		c = iV
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iX = 0
	iY = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[215])))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[228])))
	qo = m.Env.PyDict_SetItem(m, B, qm, qn)
	a = m.M
	if qo < iX {
		c = iX
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	iZ = 0
	i0 = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[219])))
	qq = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[220])))
	qr = m.Env.PyDict_SetItem(m, B, qp, qq)
	a = m.M
	if qr < iZ {
		c = iZ
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i1 = 0
	i2 = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[193])))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[194])))
	qu = m.Env.PyDict_SetItem(m, B, qs, qt)
	a = m.M
	if qu < i1 {
		c = i1
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i3 = 0
	i4 = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[217])))
	qw = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[229])))
	qx = m.Env.PyDict_SetItem(m, B, qv, qw)
	a = m.M
	if qx < i3 {
		c = i3
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i5 = 0
	i6 = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[195])))
	qz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[196])))
	qA = m.Env.PyDict_SetItem(m, B, qy, qz)
	a = m.M
	if qA < i5 {
		c = i5
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	i7 = 0
	i8 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[197])))
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[198])))
	qD = m.Env.PyDict_SetItem(m, B, qB, qC)
	a = m.M
	if qD < i7 {
		c = i7
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	c2 = 0
	bI = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[230])))
	qF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[164])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[120])))
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[231])))
	ai = Fn7304(m, bI+823952, c2, qE, qF, qG, qH)
	a = m.M
	if ai == c2 {
		c = c2
		d = al
		e = z
		f = u
		b = p
		g = B
		h = s
		goto a
	}
	qI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	qJ = m.Env.PyList_Append(m, z, ai)
	a = m.M
	qK = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = c3
	i9 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i9 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i9 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = B
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
	if bJ == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	qL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qM = m.G9
	qN = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[181])))
	if qL != qM {
		goto cd
	}
	qO = m.Env.PyDict_SetItem(m, p, ja, ai)
	a = m.M
	jb = qO
ce:
	jc = 0
	if jc <= jb {
		goto cf
	}
	c = ai
	d = al
	e = z
	f = u
	b = p
	g = jc
	h = s
	goto a
cd:
	qP = m.Env.PyObject_SetItem(m, p, ja, ai)
	a = m.M
	jb = qP
	goto ce
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jd {
		goto aW
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = je
	if je != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	bK = 642
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		jf = 0
		c = jf
		d = bK
		e = z
		f = u
		b = p
		g = jf
		h = s
		goto a
	}
	jg = 0
	jh = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[206])))
	qR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[159])))
	qS = m.Env.PyDict_SetItem(m, aj, qQ, qR)
	a = m.M
	if qS < jg {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = jg
		h = s
		goto a
	}
	c4 = 0
	ji = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[202])))
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[207])))
	qV = m.Env.PyDict_SetItem(m, aj, qT, qU)
	a = m.M
	if qV < c4 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	bL = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[233])))
	qX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[164])))
	qY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[120])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[234])))
	ar = Fn7304(m, bL+823968, 8, qW, qX, qY, qZ)
	a = m.M
	if ar == 0 {
		c = aj
		d = bK
		e = z
		f = u
		b = p
		g = c4
		h = s
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aj
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
	if bM == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	q1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q2 = m.G9
	q3 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[210])))
	if q1 != q2 {
		goto cg
	}
	q4 = m.Env.PyDict_SetItem(m, p, jj, ar)
	a = m.M
	jk = q4
ch:
	jl = 0
	if jl <= jk {
		goto ci
	}
	c = jl
	d = bK
	e = z
	f = u
	b = p
	g = ar
	h = s
	goto a
cg:
	q5 = m.Env.PyObject_SetItem(m, p, jj, ar)
	a = m.M
	jk = q5
	goto ch
ci:
	jm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jm {
		goto aX
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jn
	if jn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[211])))
	aC = Fn7305(m, u, q7, s, p)
	a = m.M
	if aC == 0 {
		jY = 0
		jZ = z
		goto aU
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Fn7309(m, z, aC)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aY:
	jq = 0
	jr = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[120])))
	ra = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[211])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aC)
	a = m.M
	if !(jq <= rb) {
		at = jq
		au = 547
		av = u
		aw = p
		ax = aC
		ay = s
		goto g
	}
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < js {
		goto aZ
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jt
	if jt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	ju = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ju {
		goto a0
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jv
	if jv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto a1
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	jy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jy {
		goto a2
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jz
	if jz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	jA = 0
	ch = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[123])))
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[235])))
	rd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[164])))
	re = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[236])))
	Z = Fn7303(m, jA, rc, jB, jB, rd, re)
	a = m.M
	if Z == 0 {
		k = 1
		l = 653
		goto b
	}
	c5 = 666
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		aI = jA
		aJ = c5
		aK = 0
		aL = Z
		goto k
	}
	jC = 0
	jD = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[217])))
	rg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[237])))
	rh = m.Env.PyDict_SetItem(m, as, rf, rg)
	a = m.M
	if rh < jC {
		aI = jC
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	c6 = 0
	bN = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[238])))
	rj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[164])))
	rk = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[120])))
	rl = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[239])))
	am = Fn7304(m, bN+823984, c6, ri, rj, rk, rl)
	a = m.M
	if am == c6 {
		aI = c6
		aJ = c5
		aK = as
		aL = Z
		goto k
	}
	rm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	rn = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = c7
	jE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jE {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jE + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = as
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	if bO == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	ro = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rp = m.G9
	rq = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[181])))
	if ro != rp {
		goto ck
	}
	rr = m.Env.PyDict_SetItem(m, Z, jF, am)
	a = m.M
	jG = rr
cl:
	jH = 0
	if jH <= jG {
		goto cm
	}
	jI = 0
	at = jI
	au = 666
	av = jH
	aw = am
	ax = jI
	ay = Z
	goto g
ck:
	rs = m.Env.PyObject_SetItem(m, Z, jF, am)
	a = m.M
	jG = rs
	goto cl
cm:
	jJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jJ {
		goto a3
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jK
	if jK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	jL = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[123])))
	ru = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[235])))
	rv = m.G8
	aY = Fn7305(m, rv, ru, rt, Z)
	a = m.M
	if aY == 0 {
		jM = 0
		aI = jM
		aJ = 653
		aK = jM
		aL = Z
		goto k
	}
	rw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	jN = 0
	jO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[120])))
	ry = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[235])))
	rz = m.Env.PyDict_SetItem(m, rx, ry, aY)
	a = m.M
	if !(jN <= rz) {
		jP = 0
		at = jP
		au = 653
		av = jN
		aw = aY
		ax = jP
		ay = Z
		goto g
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jQ {
		goto a4
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jR
	if jR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a4:
	jS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jS {
		goto a5
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jT
	if jT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a5:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto e
	}
	jU = 0
	jV = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[120])))
	rB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[241])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, bj)
	a = m.M
	if !(jU <= rC) {
		aI = jU
		aJ = 1
		aK = 0
		aL = bj
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jW {
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jX
	if jX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto h
ba:
	rK = m.Env.PyErr_Occurred(m)
	a = m.M
	if rK != 0 {
		goto h
	}
	rL = m.G1
	rM = m.G3
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	m.Env.PyErr_SetString(m, rN, rL+97481)
	a = m.M
	goto h
bc:
	kz = 0
	goto bd
}
func Fn8419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var pd, b, gf, dk, gg, pe, gh, gi, cb, pf, pg, gj, gk, gl, gm, gn int32
	var n, gp, ph, gq, pi, gr, pj, pk, aZ, d8, pl, gs, gt, gu, pm, dl int32
	var pn, gv, po, pp, as, d9, gw, gx, gy, gz, pq, pr, ps, pt, bN, gA int32
	var gB, pu, gC, pv, pw, az, gD, px, py, gE, pz, pA, pB, at, q, gF int32
	var gG, ea, gH, gI, gJ, gK, pC, pD, pE, pF, h, gL, gM, cc, pG, pH int32
	var pI, pJ, f, gN, j, gO, gP, a0, pK, eb, gQ, pL, pM, cd, gR, pN int32
	var pO, gS, pP, pQ, pR, C, aA, gT, pS, pT, gU, gV, gW, gX, gY, dm int32
	var a1, pU, gZ, bO, pV, ec, dn, do, dp, g0, k, dq, ce, g1, dr, a2 int32
	var c, a3, e, a4, D, a5, aB, a6, t, a7, r, a8, i, a9, A, ba int32
	var E, bb, pW, pX, g2, pY, ed, g3, ee, g4, g5, ef, eg, g6, g7, pZ int32
	var p0, p1, g8, g9, ha, hb, hc, p2, eh, p3, cf, hd, he, p4, p5, p6 int32
	var hf, aC, p7, hg, p8, hh, p9, qa, aD, hi, hj, qb, qc, cg, ch, hk int32
	var hl, ei, hm, hn, aT, bc, ds, dt, ho, bd, hp, hq, hr, hs, qd, ht int32
	var qe, hu, qf, qg, hv, hw, hx, hy, hz, qh, qi, hA, qj, qk, ql, aU int32
	var qm, hB, qn, hC, qo, qp, hD, hE, hF, hG, hH, hI, qq, qr, be, qs int32
	var hJ, qt, hK, qu, qv, hL, hM, hN, hO, qw, hP, qx, hQ, qy, qz, bf int32
	var hR, qA, qB, hS, hT, hU, ej, du, dv, dw, bg, d, dx, hV, hW, hX int32
	var hY, hZ, h0, qC, qD, bP, ek, h1, h2, h3, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, h4, h5, qM, bQ, bh, o, h6, h7, h8, qN, qO, h9, qP, qQ int32
	var qR, bR, el, ia, qS, l, ib, ic, id, ie, ig, qT, em, qU, ci, ih int32
	var ii, qV, qW, qX, ij, aE, qY, ik, qZ, il, q0, q1, aF, im, in, q2 int32
	var io, q3, ip, q4, q5, aG, cj, iq, ir, q6, q7, q8, is, it, u, iu int32
	var iv, iw, ix, iy, q9, ra, iz, rb, rc, rd, g, p, bS, iA, iB, re int32
	var ck, rf, rg, en, rh, ri, rj, rk, iC, aH, rl, rm, rn, ro, rp, eo int32
	var iD, iE, iF, iG, rq, cl, rr, rs, ep, rt, ru, rv, rw, iH, aI, rx int32
	var ry, rz, rA, rB, eq, iI, iJ, iK, iL, rC, iM, rD, iN, rE, rF, ag int32
	var er, iO, rG, rH, iP, rI, rJ, rK, aJ, iQ, iR, iS, iT, rL, rM, rN int32
	var rO, F, iU, iV, iW, iX, iY, iZ, i0, rP, es, rQ, cm, i1, i2, rR int32
	var rS, rT, i3, v, i4, rU, et, rV, cn, i5, i6, rW, rX, rY, i7, J int32
	var i8, rZ, eu, r0, co, i9, ja, r1, r2, r3, jb, aK, r4, jc, r5, jd int32
	var r6, r7, G, bi, je, jf, jg, jh, r8, r9, w, ji, jj, sa, sb, sc int32
	var sd, jk, jl, jm, se, cp, sf, sg, ev, sh, si, sj, sk, jn, aL, sl int32
	var sm, sn, so, sp, ew, jo, jp, jq, jr, js, sq, sr, ss, st, jt, su int32
	var ex, sv, cq, ju, jv, sw, sx, sy, jw, s, jx, jy, sz, sA, jz, sB int32
	var sC, sD, bT, aV, dy, sE, sF, bj, jA, jB, jC, jD, jE, jF, jG, sG int32
	var ey, sH, cr, jH, jI, sI, sJ, sK, jJ, au, jK, jL, jM, jN, sL, sM int32
	var sN, sO, H, jO, jP, K, ez, jQ, sP, sQ, jR, sR, sS, sT, bk, jS int32
	var jT, sU, sV, sW, jU, jV, eA, sX, sY, sZ, s0, s1, s2, jW, jX, s3 int32
	var jY, s4, jZ, s5, s6, j0, s7, s8, s9, ta, j1, eB, j2, j3, j4, j5 int32
	var av, j6, j7, j8, j9, ka, tb, tc, td, te, bl, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, bm, ko, kp, aW, kq, cs, eC, I int32
	var tf, tg, dz, ct, kr, ks, kt, ku, th, kv, eD, ti, kw, kx, cu, bn int32
	var ky, cv, kz, eE, kA, kB, kC, kD, kE, kF, kG, kH, aw, eF, kI, kJ int32
	var kK, kL, tj, tk, tl, tm, bo, kM, kN, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, eG, eH, kW, kX, kY, kZ, k0, cw, cx, cy, cz, cA, cB, cC, cD int32
	var eI, eJ, eK, eL, dA, eM, eN, k1, tn, eO, to, cE, k2, k3, tp, tq int32
	var tr, k4, x, k5, ts, eP, tt, cF, k6, k7, tu, tv, tw, k8, aM, k9 int32
	var tx, eQ, ty, cG, la, lb, tz, tA, tB, lc, aN, tC, ld, tD, le, tE int32
	var tF, ah, cH, lf, lg, lh, li, lj, tG, tH, lk, tI, tJ, tK, bU, eR int32
	var tL, tM, cI, ll, lm, ln, lo, eS, tN, tO, eT, eU, lp, lq, lr, ls int32
	var lt, cJ, bV, lu, lv, eV, lw, lx, ly, lz, lA, lB, lC, ax, lD, lE int32
	var lF, lG, tP, tQ, tR, tS, bp, lH, lI, lJ, lK, lL, lM, eW, eX, z int32
	var y, lN, tT, eY, tU, cK, lO, lP, tV, tW, tX, lQ, aO, tY, lR, tZ int32
	var lS, t0, t1, B, cL, dB, lT, lU, eZ, t2, lV, t3, t4, t5, t6, t7 int32
	var t8, t9, ua, ub, uc, ud, dC, e0, lW, lX, lY, lZ, l2, l3, l4, l5 int32
	var bq, ue, uf, aP, e1, l6, l7, l8, l9, ma, mb, mc, md, ug, e2, uh int32
	var cM, me, mf, ui, uj, uk, mg, aQ, ul, mh, um, mi, un, uo, aR, mj int32
	var mk, up, ml, uq, mm, ur, us, br, mn, mo, mp, ut, uu, e3, e4, mq int32
	var mr, ms, mt, bs, mu, bW, mv, uv, bt, mw, aS, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, dD, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, dE, mS, uw, ux, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, m5, e5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, e6 int32
	var e7, e8, e9, fa, fb, fc, ni, nj, nk, fd, bX, fe, ff, fg, dF, nl int32
	var nm, nn, no, np, nq, nr, ai, aj, ak, al, am, an, ao, ap, aq, ns int32
	var cN, nt, nu, nv, nw, nx, ny, nz, bY, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cO, fh, fi, fj int32
	var ar, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, nT int32
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int32
	var op, oq, or, os, fB, fC, fD, cP, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, ot, ou, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ov, ow, bu, cQ, bv, cR, bw, cS, cT, cU, bx, by, bz, bA int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, oL, oM, bZ, b0, b1, c4, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, oN, ge, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, oO, oP, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int32
	var o5, o6, o7, di, dj, o8, aX, ay, aY, o9, pa int32
	var uy, uz, pb, pc int64
	var uA float64
	_ = pf
	pd = m.G0
	b = pd - 32
	m.G0 = b
	gf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[242])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[243])))
	if gg < 1 {
		goto ag
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	if pe != 12 {
		goto ag
	}
	gh = m.G1
	gi = gg + -1
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[243]))) = gi
	cb = *(*int32)(unsafe.Add(a, uint32(gh+977188+gi<<2)+2608))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cb))) = 0
	pf = m.Env.PyObject_Init(m, cb, dk)
	a = m.M
	m.Env.PyObject_GC_Track(m, cb)
	a = m.M
	n = cb
cp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gp {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gp + 1
cq:
	ph = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[244])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if gr == 0 {
		goto cr
	}
	pj = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, l0, gq)
	a = m.M
	aZ = pj
cs:
	if aZ != 0 {
		goto ct
	}
	di = 387
	dj = n
h:
	o8 = m.G1
	Fn8160(m, o8+48543, di, o8+1010)
	a = m.M
	aX = b
	ay = dj
	aY = 0
d:
	o9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < o9 {
		goto ah
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pa
	if pa != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	m.G0 = aX + 32
	return aY
ag:
	pg = *(*int32)(unsafe.Add(a, uint32(dk)+152))
	gj = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, dk, 0)
	a = m.M
	if gj != 0 {
		n = gj
		goto cp
	}
	gk = 385
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		di = gk
		dj = gl
		goto h
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	di = gk
	dj = gn
	goto h
cr:
	pk = m.Env.PyObject_GetAttr(m, l0, gq)
	a = m.M
	aZ = pk
	goto cs
ct:
	d8 = 0
	pl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gs = m.Env.PySequence_Contains(m, aZ, pl)
	a = m.M
	if d8 <= gs {
		goto cu
	}
	fh = aZ
	fi = d8
	fj = 387
ai:
	ar = 0
	dG = fh
	dH = fi
	dI = fj
	dJ = ar
	dK = ar
	dL = ar
	dM = ar
	dN = ar
	dO = ar
	dP = ar
	dQ = ar
	dR = ar
	dS = ar
	dT = ar
p:
	nT = 0
	nU = nT
	nV = dG
	nW = nT
	nX = dH
	nY = dI
	nZ = dJ
	n0 = dK
	n1 = dL
	n2 = dM
	n3 = dN
	n4 = dO
	n5 = dP
	n6 = dQ
	n7 = dR
	n8 = dS
	n9 = dT
cv:
	fk = nU
	fl = nV
	fm = nW
	fn = nX
	fo = nY
	fp = nZ
	fq = n0
	fr = n1
	fs = n2
	ft = n3
	fu = n4
	fv = n5
	fw = n6
	fx = n7
	fy = n8
	fz = n9
	fA = 0
aj:
	oa = fk
	ob = fl
	oc = fm
	od = fn
	oe = fo
	of = fp
	og = 0
	oh = fq
	oi = fr
	oj = fs
	ok = ft
	ol = fu
	om = fv
	on = fw
	oo = fx
	op = fy
	oq = fz
	or = fA
cw:
	os = 0
	fB = os
	fC = oa
	fD = os
	cP = ob
	fE = oc
	fF = od
	fG = oe
	fH = of
	fI = og
	fJ = oh
	fK = oi
	fL = oj
	fM = ok
	fN = ol
	fO = om
	fP = on
	fQ = oo
	fR = op
	fS = oq
	fT = or
ak:
	ot = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ot {
		goto al
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ou
	if ou != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	fU = fC
	fV = fD
	fW = fE
	fX = fF
	fY = fG
	fZ = fH
	f0 = fB
	f1 = fI
	f2 = fT
	f3 = fJ
	f4 = fK
	f5 = fS
	f6 = fR
	f7 = fQ
	f8 = fL
	f9 = fM
	ga = fP
	gb = fN
	gc = fO
cx:
	gd = 0
	if fZ == gd {
		bu = fU
		cQ = b
		bv = fV
		cR = gd
		bw = fW
		cS = n
		cT = fX
		cU = fY
		bx = f0
		by = f1
		bz = f2
		bA = f3
		cV = f4
		cW = f5
		cX = f6
		cY = f7
		cZ = f8
		c0 = f9
		c1 = ga
		c2 = gb
		c3 = gc
		goto q
	}
	L = fU
	N = fV
	O = gd
	P = fW
	Q = fX
	R = fY
	S = fZ
	T = f0
	U = f1
	V = f2
	W = f3
	X = f4
	Y = f5
	Z = f6
	aa = f7
	ab = f8
	ac = f9
	ad = ga
	ae = gb
	af = gc
c:
	ov = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ov {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ow
	if ow != 0 {
		bu = L
		cQ = b
		bv = N
		cR = O
		bw = P
		cS = n
		cT = Q
		cU = R
		bx = T
		by = U
		bz = V
		bA = W
		cV = X
		cW = Y
		cX = Z
		cY = aa
		cZ = ab
		c0 = ac
		c1 = ad
		c2 = ae
		c3 = af
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	bu = L
	cQ = b
	bv = N
	cR = O
	bw = P
	cS = n
	cT = Q
	cU = R
	bx = T
	by = U
	bz = V
	bA = W
	cV = X
	cW = Y
	cX = Z
	cY = aa
	cZ = ab
	c0 = ac
	c1 = ad
	c2 = ae
	c3 = af
q:
	if bA == 0 {
		goto r
	}
	ox = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ox {
		goto r
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oy
	if oy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	if bu == 0 {
		goto s
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oz {
		goto s
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oA
	if oA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bw == 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oB {
		goto t
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oC
	if oC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	if bz == 0 {
		goto u
	}
	oD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oD {
		goto u
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oE
	if oE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	oF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < oF {
		goto v
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = oG
	if oG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bv == 0 {
		goto w
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oH {
		goto w
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oI
	if oI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if bx == 0 {
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oJ {
		goto x
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oK
	if oK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	if cR == 0 {
		bZ = cQ
		b0 = cS
		b1 = cT
		c4 = cU
		b2 = cV
		b3 = cW
		b4 = cX
		b5 = cY
		b6 = cZ
		b7 = c0
		b8 = c1
		b9 = c2
		ca = c3
		goto i
	}
	dU = cQ
	dV = cR
	dW = cS
	dX = cT
	dY = cU
	dZ = cV
	d0 = cW
	d1 = cX
	d2 = cY
	d3 = cZ
	d4 = c0
	d5 = c1
	d6 = c2
	d7 = c3
cy:
	oL = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oL {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oM
	if oM != 0 {
		bZ = dU
		b0 = dW
		b1 = dX
		c4 = dY
		b2 = dZ
		b3 = d0
		b4 = d1
		b5 = d2
		b6 = d3
		b7 = d4
		b8 = d5
		b9 = d6
		ca = d7
		goto i
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bZ = dU
	b0 = dW
	b1 = dX
	c4 = dY
	b2 = dZ
	b3 = d0
	b4 = d1
	b5 = d2
	b6 = d3
	b7 = d4
	b8 = d5
	b9 = d6
	ca = d7
i:
	oN = m.G1
	Fn8160(m, oN+48543, c4, oN+1010)
	a = m.M
	ge = 0
	if b1 == ge {
		bB = bZ
		bC = b0
		bD = ge
		bE = b2
		bF = b3
		bG = b4
		bH = b5
		bI = b6
		bJ = b7
		bK = b8
		bL = b9
		bM = ca
		goto y
	}
	c5 = bZ
	c6 = b0
	c7 = b1
	c8 = ge
	c9 = b2
	da = b3
	db = b4
	dc = b5
	dd = b6
	de = b7
	df = b8
	dg = b9
	dh = ca
am:
	oO = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oO {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oP
	if oP != 0 {
		bB = c5
		bC = c6
		bD = c8
		bE = c9
		bF = da
		bG = db
		bH = dc
		bI = dd
		bJ = de
		bK = df
		bL = dg
		bM = dh
		goto y
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	bB = c5
	bC = c6
	bD = c8
	bE = c9
	bF = da
	bG = db
	bH = dc
	bI = dd
	bJ = de
	bK = df
	bL = dg
	bM = dh
y:
	if bM == 0 {
		goto z
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oQ {
		goto z
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oR
	if oR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oS {
		goto A
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oT
	if oT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bK == 0 {
		goto B
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oU {
		goto B
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oV
	if oV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
B:
	if bJ == 0 {
		goto C
	}
	oW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oW {
		goto C
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = oX
	if oX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	if bI == 0 {
		goto D
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oY {
		goto D
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oZ
	if oZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	if bH == 0 {
		goto E
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < o0 {
		goto E
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = o1
	if o1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	if bG == 0 {
		goto F
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < o2 {
		goto F
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = o3
	if o3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < o4 {
		goto G
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = o5
	if o5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bE == 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < o6 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = o7
	if o7 != 0 {
		aX = bB
		ay = bC
		aY = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aX = bB
	ay = bC
	aY = bD
	goto d
cu:
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gs != 1 {
		goto cz
	}
	pn = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[244])))
	if dl == 0 {
		goto cA
	}
	po = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	as = po
cB:
	if as != 0 {
		goto cC
	}
	di = 388
	dj = n
	goto h
cz:
	pu = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[245])))
	if dl == 0 {
		goto cD
	}
	pv = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, l0, gC)
	a = m.M
	az = pv
cE:
	if az != 0 {
		goto cF
	}
	di = 389
	dj = n
	goto h
cA:
	pp = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	as = pp
	goto cB
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+56))
	if gy == 0 {
		goto ao
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		goto ao
	}
	pq = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, as, d9)
	a = m.M
	bN = pq
ap:
	if bN != 0 {
		goto cG
	}
	fh = as
	fi = d8
	fj = 388
	goto ai
ao:
	if gx == 0 {
		goto cH
	}
	pr = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	if pr != 0 {
		ps = Fn8402(m, as, d9)
		a = m.M
		bN = ps
		goto ap
	}
cH:
	pt = Fn8403(m, as, d9)
	a = m.M
	bN = pt
	goto ap
cG:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		aX = b
		ay = n
		aY = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aX = b
	ay = n
	aY = bN
	goto d
cD:
	pw = m.Env.PyObject_GetAttr(m, l0, gC)
	a = m.M
	az = pw
	goto cE
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(az)+4))
	px = m.G9
	py = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[244])))
	if gD == px {
		goto cI
	}
	pz = m.G10
	if gD != pz {
		goto cJ
	}
cI:
	pA = Fn8361(m, az, gE)
	a = m.M
	at = pA
cK:
	if at != 0 {
		goto cL
	}
	q = 0
	L = q
	N = q
	O = q
	P = q
	Q = q
	R = 389
	S = az
	T = q
	U = q
	V = q
	W = q
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	af = q
	goto c
cJ:
	pB = m.Env.PyObject_GetItem(m, az, gE)
	a = m.M
	at = pB
	goto cK
cL:
	gF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+52))
	gJ = *(*int32)(unsafe.Add(a, uint32(gH)+56))
	if gJ == 0 {
		goto ar
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	if gK == 0 {
		goto ar
	}
	pC = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, at, ea)
	a = m.M
	h = pC
as:
	if h != 0 {
		goto cM
	}
	fh = at
	fi = 0
	fj = 389
	goto ai
ar:
	if gI == 0 {
		goto cN
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	if pD != 0 {
		pE = Fn8402(m, at, ea)
		a = m.M
		h = pE
		goto as
	}
cN:
	pF = Fn8403(m, at, ea)
	a = m.M
	h = pF
	goto as
cM:
	gL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	cc = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[246])))
	pH = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[247])))
	pI = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[248])))
	pJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[249])))
	f = Fn8154(m, cc+842488, 8, pG, n, pH, pI, pJ)
	a = m.M
	if f != 0 {
		goto cO
	}
	gO = 391
	gP = 0
cP:
	a0 = 0
	mW = gO
	mX = gP
	mY = a0
	mZ = a0
	m0 = a0
	m1 = a0
	m2 = a0
	m3 = a0
	m4 = a0
cQ:
	m5 = m.G1
	Fn8160(m, m5+48543, mW, m5+1010)
	a = m.M
	c5 = b
	c6 = n
	c7 = h
	c8 = 0
	c9 = mX
	da = mY
	db = mZ
	dc = m0
	dd = m1
	de = m2
	df = m3
	dg = m4
	dh = f
	goto am
au:
	cO = 0
	fU = nJ
	fV = cO
	fW = cO
	fX = h
	fY = 395
	fZ = nK
	f0 = cO
	f1 = cO
	f2 = cO
	f3 = nL
	f4 = nM
	f5 = nN
	f6 = nO
	f7 = nP
	f8 = nQ
	f9 = nR
	ga = nS
	gb = j
	gc = f
	goto cx
av:
	L = nA
	N = nB
	O = nC
	P = nD
	Q = h
	R = nE
	S = nF
	T = nG
	U = nH
	V = nI
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aw:
	bY = 0
	nA = bY
	nB = el
	nC = bY
	nD = bY
	nE = 396
	nF = o
	nG = bY
	nH = bY
	nI = bY
	goto av
ax:
	L = 0
	N = nt
	O = nu
	P = nv
	Q = h
	R = nw
	S = o
	T = nx
	U = ny
	V = nz
	W = k
	X = e
	Y = i
	Z = r
	aa = t
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
ay:
	cN = 0
	nt = el
	nu = cN
	nv = cN
	nw = 397
	nx = cN
	ny = cN
	nz = cN
	goto ax
az:
	dG = ns
	dH = h
	dI = 397
	dJ = o
	dK = k
	dL = e
	dM = l
	dN = d
	dO = j
	dP = f
	dQ = c
	dR = t
	dS = r
	dT = i
	goto p
a:
	L = ai
	N = aj
	O = ak
	P = al
	Q = h
	R = am
	S = o
	T = an
	U = ao
	V = ap
	W = k
	X = aq
	Y = i
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aA:
	ai = 0
	aj = nl
	ak = nm
	al = nn
	am = no
	an = np
	ao = nq
	ap = nr
	aq = e
	goto a
H:
	dF = 0
	nl = fe
	nm = dF
	nn = dF
	no = ff
	np = fg
	nq = dF
	nr = dF
	goto aA
f:
	fe = 0
	ff = bX
	fg = p
	goto H
aB:
	bX = 400
	goto f
aC:
	fd = 0
	nl = ni
	nm = fd
	nn = x
	no = nj
	np = nk
	nq = fd
	nr = fd
	goto aA
aD:
	ni = 0
	nj = 400
	nk = p
	goto aC
aE:
	nU = 0
	nV = aM
	nW = x
	nX = h
	nY = 400
	nZ = o
	n0 = k
	n1 = e
	n2 = l
	n3 = d
	n4 = j
	n5 = f
	n6 = c
	n7 = u
	n8 = g
	n9 = i
	goto cv
I:
	L = 0
	N = e6
	O = e7
	P = e8
	Q = h
	R = e9
	S = o
	T = fa
	U = fb
	V = fc
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
aF:
	e6 = nc
	e7 = nd
	e8 = 0
	e9 = ne
	fa = nf
	fb = ng
	fc = nh
	goto I
aG:
	nb = 0
	nc = m7
	nd = m8
	ne = m9
	nf = na
	ng = nb
	nh = nb
	goto aF
aH:
	m6 = 0
	m7 = m6
	m8 = m6
	m9 = 409
	na = p
	goto aG
aI:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = aP
	e9 = cL
	fa = p
	fb = e5
	fc = B
	goto I
cR:
	pK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[250])))
	gQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gQ {
		cd = eb
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gQ + 1
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[250])))
	cd = pM
cS:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pN = m.G9
	pO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[251])))
	if gR == pN {
		goto cT
	}
	pP = m.G10
	if gR != pP {
		goto cU
	}
cT:
	pQ = Fn8361(m, h, gS)
	a = m.M
	C = pQ
cV:
	if C != 0 {
		goto cW
	}
	aA = 0
	nJ = aA
	nK = cd
	nL = aA
	nM = aA
	nN = aA
	nO = aA
	nP = aA
	nQ = aA
	nR = aA
	nS = aA
	goto au
cO:
	gN = 0
	j = m.Env.PyList_New(m, gN)
	a = m.M
	if j != 0 {
		goto cR
	}
	gO = 394
	gP = gN
	goto cP
cU:
	pR = m.Env.PyObject_GetItem(m, h, gS)
	a = m.M
	C = pR
	goto cV
cW:
	gT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pS = m.G11
	if gT == pS {
		goto cX
	}
	pT = m.G13
	if gT != pT {
		goto cY
	}
cX:
	gU = *(*int32)(unsafe.Add(a, uint32(C)))
	if gU <= 1073741823 {
		goto cZ
	}
	k = C
	dq = 0
	ce = 0
J:
	g1 = 4
	dr = b + g1
	a2 = 0
	a3 = cd
	a4 = a2
	a5 = a2
	a6 = dq
	a7 = a2
	a8 = a2
	a9 = a2
	ba = a2
	bb = a2
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
K:
	if ce != 0 {
		goto c0
	}
	pW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pX = m.G11
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if pW != pX {
		goto c1
	}
	if g2 <= aB {
		goto j
	}
	pY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(pY+aB<<2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if g3 < 1073741824 {
		g5 = g3
		ef = ed
		goto aJ
	}
	eg = ed
aK:
	d = eg
	dx = aB + 1
c2:
	if E == 0 {
		goto L
	}
	hV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hV {
		goto L
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hW
	if hW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hX + 1
c3:
	if D == 0 {
		goto M
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto M
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qC = m.G27
	qD = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[252])))
	if h0 != qC {
		goto c4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ek&1 == 0 {
		goto c5
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		o = bP
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
	o = bP
aL:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[253])))
	if h8 == qN {
		goto c6
	}
	qP = m.G10
	if h8 != qP {
		goto c7
	}
c6:
	qQ = Fn8361(m, d, h9)
	a = m.M
	bR = qQ
c8:
	el = 0
	if bR == el {
		goto aw
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	qS = m.G9
	l = Fn8153(m, qS, dr, -2147483647, ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aN:
	if l == 0 {
		goto aw
	}
	if A == 0 {
		goto N
	}
	id = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < id {
		goto N
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ie
	if ie != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	ig = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[248])))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[254])))
	qU = *(*int32)(unsafe.Add(a, uint32(em)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, qT, em, qU)
	a = m.M
	if ci == 0 {
		goto c9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ih {
		aE = ci
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ih + 1
	aE = ci
aO:
	qY = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[255])))
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if il == 0 {
		goto da
	}
	q0 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, aE, ik)
	a = m.M
	aF = q0
db:
	if aF == 0 {
		ns = aE
		goto az
	}
	im = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < im {
		goto aP
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = in
	if in != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	q2 = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[256])))
	q3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if ip == 0 {
		goto dc
	}
	q4 = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, aF, io)
	a = m.M
	aG = q4
dd:
	if aG != 0 {
		goto de
	}
	cj = 0
	nt = cj
	nu = cj
	nv = aF
	nw = 397
	nx = cj
	ny = cj
	nz = cj
	goto ax
aQ:
	if 1073741823 < ec {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	g0 = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g0
	if g0 != 0 {
		k = dn
		dq = do
		ce = dp
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dn
	dq = do
	ce = dp
	goto J
cY:
	gX = 395
	gY = 0
	dm = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dm != 0 {
		goto df
	}
	a1 = 0
	dG = C
	dH = h
	dI = gX
	dJ = cd
	dK = a1
	dL = a1
	dM = a1
	dN = a1
	dO = j
	dP = f
	dQ = gY
	dR = a1
	dS = a1
	dT = a1
	goto p
cZ:
	gV = gU + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = gV
	gW = 0
	ec = gV
	dn = C
	do = gW
	dp = gW
	goto aQ
df:
	pU = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(pU)+112))
	if gZ == 0 {
		bO = 0
		dG = C
		dH = h
		dI = gX
		dJ = cd
		dK = dm
		dL = bO
		dM = bO
		dN = bO
		dO = j
		dP = f
		dQ = gY
		dR = bO
		dS = bO
		dT = bO
		goto p
	}
	pV = *(*int32)(unsafe.Add(a, uint32(C)))
	ec = pV
	dn = dm
	do = -1
	dp = gZ
	goto aQ
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g8 {
		goto aR
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g9
	if g9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	hc = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[248])))
	eh = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[254])))
	p3 = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, p2, eh, p3)
	a = m.M
	if cf == 0 {
		goto dg
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hd {
		aC = cf
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hd + 1
	aC = cf
aT:
	p7 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[257])))
	p8 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if hh == 0 {
		goto dh
	}
	p9 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, aC, hg)
	a = m.M
	aD = p9
di:
	if aD != 0 {
		goto dj
	}
	dU = b
	dV = aC
	dW = n
	dX = h
	dY = 411
	dZ = e
	d0 = i
	d1 = r
	d2 = t
	d3 = A
	d4 = E
	d5 = D
	d6 = j
	d7 = f
	goto cy
c0:
	g6 = m.T0[ce].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if g6 != 0 {
		d = g6
		dx = aB
		goto c2
	}
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto j
	}
	pZ = m.G15
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = Fn8194(m, g7, p0)
	a = m.M
	if p1 != 0 {
		goto dk
	}
	nJ = 0
	nK = c
	nL = k
	nM = e
	nN = i
	nO = r
	nP = t
	nQ = A
	nR = E
	nS = D
	goto au
aJ:
	*(*int32)(unsafe.Add(a, uint32(ef))) = g5 + 1
	eg = ef
	goto aK
c1:
	if g2 <= aB {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k+16+aB<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < g4 {
		eg = ee
		goto aK
	}
	g5 = g4
	ef = ee
	goto aJ
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
O:
	bZ = b
	b0 = n
	b1 = h
	c4 = 411
	b2 = e
	b3 = i
	b4 = r
	b5 = t
	b6 = A
	b7 = E
	b8 = D
	b9 = j
	ca = f
	goto i
dg:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dl
	}
	p4 = m.G20
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_GivenExceptionMatches(m, he, p5)
	a = m.M
	if p6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	hf = Fn8163(m, eh)
	a = m.M
	if hf == 0 {
		goto O
	}
	aC = hf
	goto aT
dh:
	qa = m.Env.PyObject_GetAttr(m, aC, hg)
	a = m.M
	aD = qa
	goto di
dj:
	hi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aU:
	qb = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	qc = m.G32
	if qb == qc {
		goto dm
	}
	aT = 0
	bc = aD
	ds = -2147483647
	dt = dr
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ho = 0
	bd = Fn8153(m, bc, dt, ds, ho)
	a = m.M
	if aT == ho {
		goto Q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto Q
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hr {
		goto aV
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hs
	if hs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	if bd == 0 {
		goto O
	}
	qd = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[258])))
	qe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(qe)+76))
	if hu == 0 {
		goto dn
	}
	qf = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, f, ht, bd)
	a = m.M
	hv = qf
do:
	hw = 0
	if hw <= hv {
		goto dp
	}
	du = hw
	dv = 411
	dw = bd
R:
	bg = 0
	L = bg
	N = du
	O = bg
	P = bg
	Q = h
	R = dv
	S = dw
	T = bg
	U = bg
	V = bg
	W = bg
	X = e
	Y = i
	Z = r
	aa = t
	ab = A
	ac = E
	ad = D
	ae = j
	af = f
	goto c
dm:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
dq:
	hl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hl {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl + 1
dr:
	ei = 2
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		aT = ch
		bc = cg
		ds = ei
		dt = b
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aT = ch
	bc = cg
	ds = ei
	dt = b
	goto P
dn:
	qg = m.Env.PyObject_SetAttr(m, f, ht, bd)
	a = m.M
	hv = qg
	goto do
dp:
	hx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qh = m.G9
	qi = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[259])))
	if hz == qh {
		goto ds
	}
	qj = m.G10
	if hz != qj {
		goto dt
	}
ds:
	qk = Fn8361(m, h, hA)
	a = m.M
	aU = qk
du:
	if aU != 0 {
		goto dv
	}
	ej = 412
aX:
	mW = ej
	mX = e
	mY = i
	mZ = r
	m0 = t
	m1 = A
	m2 = E
	m3 = D
	m4 = j
	goto cQ
dt:
	ql = m.Env.PyObject_GetItem(m, h, hA)
	a = m.M
	aU = ql
	goto du
dv:
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[260])))
	qn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if hC == 0 {
		goto dw
	}
	qo = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, f, hB, aU)
	a = m.M
	hD = qo
dx:
	hE = 0
	if hE <= hD {
		goto dy
	}
	du = hE
	dv = 412
	dw = aU
	goto R
dw:
	qp = m.Env.PyObject_SetAttr(m, f, hB, aU)
	a = m.M
	hD = qp
	goto dx
dy:
	hF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	hI = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[262])))
	be = m.Env.PyObject_VectorcallMethod(m, qr, b, int32(-2147483646), int32(0))
	a = m.M
	Fn8127(m, h)
	a = m.M
	if be == 0 {
		ej = 413
		goto aX
	}
	qs = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[263])))
	qt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qt)+76))
	if hK == 0 {
		goto dA
	}
	qu = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, f, hJ, be)
	a = m.M
	hL = qu
dB:
	hM = 0
	if hM <= hL {
		goto dC
	}
	du = hM
	dv = 413
	dw = be
	goto R
dA:
	qv = m.Env.PyObject_SetAttr(m, f, hJ, be)
	a = m.M
	hL = qv
	goto dB
dC:
	hN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aZ:
	qw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[244])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if hQ == 0 {
		goto dD
	}
	qy = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	bf = qy
dE:
	if bf != 0 {
		goto dF
	}
	ej = 414
	goto aX
dD:
	qz = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	bf = qz
	goto dE
dF:
	hR = 0
	qA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	qB = m.Env.PyObject_SetItem(m, bf, qA, f)
	a = m.M
	if !(hR <= qB) {
		du = hR
		dv = 414
		dw = bf
		goto R
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hS {
		goto a0
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hT
	if hT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a0:
	hU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hU + 1
dG:
	c5 = b
	c6 = n
	c7 = h
	c8 = f
	c9 = e
	da = i
	db = r
	dc = t
	dd = A
	de = E
	df = D
	dg = j
	dh = f
	goto am
g:
	if bQ != 0 {
		o = bQ
		goto aL
	}
	bh = 0
	nA = bh
	nB = bh
	nC = bh
	nD = bh
	nE = 395
	nF = c
	nG = bh
	nH = bh
	nI = bh
	goto av
dH:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h2 != 0 {
		goto dI
	}
	h5 = h4
dJ:
	qM = m.Env.PyLong_FromLong(m, h5+1)
	a = m.M
	bQ = qM
	goto g
c4:
	qJ = m.G25
	if h0 != qJ {
		goto dK
	}
	uA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qK = m.Env.PyFloat_FromDouble(m, base.F64_add(uA, float64(1)))
	a = m.M
	bQ = qK
	goto g
c5:
	h2 = ek & 2
	h3 = int32(uint32(ek) >> 3)
	if h3 == 1 {
		goto dH
	}
	if h3 != 2 {
		goto dL
	}
	uy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	uz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	pb = uy<<30 | uz
	if h2 != 0 {
		goto dM
	}
	pc = pb
dN:
	qE = m.Env.PyLong_FromLongLong(m, pc+1)
	a = m.M
	bQ = qE
	goto g
dL:
	qF = m.G27
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	bQ = qI
	goto g
dM:
	pc = 0 - pb
	goto dN
dK:
	qL = m.Env.PyNumber_Add(m, c, bP)
	a = m.M
	bQ = qL
	goto g
dI:
	h5 = 0 - h4
	goto dJ
c7:
	qR = m.Env.PyObject_GetItem(m, d, h9)
	a = m.M
	bR = qR
	goto c8
c9:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto dO
	}
	qV = m.G20
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	qX = m.Env.PyErr_GivenExceptionMatches(m, ii, qW)
	a = m.M
	if qX == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	ij = Fn8163(m, em)
	a = m.M
	if ij == 0 {
		goto ay
	}
	aE = ij
	goto aO
da:
	q1 = m.Env.PyObject_GetAttr(m, aE, ik)
	a = m.M
	aF = q1
	goto db
dc:
	q5 = m.Env.PyObject_GetAttr(m, aF, io)
	a = m.M
	aG = q5
	goto dd
de:
	iq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a1:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[264])))
	q8 = m.Env.PyDict_Pop(m, l, q7, b)
	a = m.M
	if q8 != 0 {
		goto dP
	}
	is = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < is {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = is + 1
dQ:
	u = aG
dR:
	iu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iu {
		goto a2
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iv
	if iv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a2:
	if t == 0 {
		goto S
	}
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto S
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q9 = m.G9
	ra = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[265])))
	if iy == q9 {
		goto dS
	}
	rb = m.G10
	if iy != rb {
		goto dT
	}
dS:
	rc = Fn8361(m, d, iz)
	a = m.M
	g = rc
dU:
	p = 0
	if g != 0 {
		goto dV
	}
	bS = 0
	L = bS
	N = bS
	O = bS
	P = bS
	Q = h
	R = 398
	S = o
	T = p
	U = bS
	V = bS
	W = k
	X = e
	Y = i
	Z = r
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
dP:
	it = *(*int32)(unsafe.Add(a, uint32(b)))
	if it == 0 {
		ns = aG
		goto az
	}
	u = it
	goto dR
dT:
	rd = m.Env.PyObject_GetItem(m, d, iz)
	a = m.M
	g = rd
	goto dU
dV:
	if r == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	re = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[266])))
	rf = m.G5
	if ck != rf {
		goto dW
	}
	rg = m.G5
	if g != rg {
		goto k
	}
U:
	k1 = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[248])))
	eO = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[267])))
	to = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, tn, eO, to)
	a = m.M
	if cE == 0 {
		goto dX
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		x = cE
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	x = cE
a3:
	k5 = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[248])))
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[268])))
	tt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eP, tt)
	a = m.M
	if cF == 0 {
		goto dY
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < k6 {
		aM = cF
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = k6 + 1
	aM = cF
a4:
	k9 = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[248])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[269])))
	ty = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, tx, eQ, ty)
	a = m.M
	if cG == 0 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < la {
		aN = cG
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = la + 1
	aN = cG
a5:
	tC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[270])))
	tD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	le = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if le == 0 {
		goto d0
	}
	tE = m.T0[le].(func(*base.Module, int32, int32) int32)(m, aN, ld)
	a = m.M
	ah = tE
d1:
	cH = 400
	if ah != 0 {
		goto d2
	}
	lf = 0
	oa = lf
	ob = aM
	oc = x
	od = h
	oe = cH
	of = o
	og = aN
	oh = k
	oi = e
	oj = l
	ok = d
	ol = j
	om = f
	on = c
	oo = u
	op = g
	oq = i
	or = lf
	goto cw
d3:
	mb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mb {
		goto a6
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mc
	if mc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	md = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[248])))
	e2 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[254])))
	uh = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, ug, e2, uh)
	a = m.M
	if cM == 0 {
		goto d4
	}
	me = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < me {
		aQ = cM
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = me + 1
	aQ = cM
a7:
	ul = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[255])))
	um = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if mi == 0 {
		goto d5
	}
	un = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, aQ, mh)
	a = m.M
	aR = un
d6:
	if aR != 0 {
		goto d7
	}
	mL = aQ
	mM = 0
	mN = aP
	mO = p
	mP = B
d8:
	mQ = 0
	L = mL
	N = mM
	O = mQ
	P = mN
	Q = h
	R = cL
	S = o
	T = mO
	U = mQ
	V = mP
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
a8:
	L = l6
	N = l7
	O = l8
	P = 0
	Q = h
	R = cL
	S = o
	T = p
	U = l9
	V = ma
	W = k
	X = z
	Y = y
	Z = g
	aa = u
	ab = l
	ac = d
	ad = c
	ae = j
	af = f
	goto c
V:
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[271])))
	aP = m.Env.PyUnicode_Concat(m, uf, bq)
	a = m.M
	if aP != 0 {
		goto d3
	}
	e1 = 0
	l6 = bq
	l7 = e1
	l8 = e1
	l9 = e1
	ma = B
	goto a8
a9:
	fB = 0
	fC = lW
	fD = lX
	cP = lY
	fE = lZ
	fF = h
	fG = l2
	fH = o
	fI = l3
	fJ = k
	fK = l4
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = l5
	goto ak
b:
	lN = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[248])))
	eY = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[254])))
	tU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, tT, eY, tU)
	a = m.M
	if cK == 0 {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lO {
		aO = cK
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lO + 1
	aO = cK
ba:
	tY = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[255])))
	tZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(tZ)+72))
	if lS == 0 {
		goto ea
	}
	t0 = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, aO, lR)
	a = m.M
	B = t0
eb:
	cL = 409
	if B != 0 {
		goto ec
	}
	dB = 0
	l6 = aO
	l7 = dB
	l8 = dB
	l9 = dB
	ma = dB
	goto a8
W:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = eW
	y = eX
	goto b
X:
	fe = eM
	ff = eN
	fg = 0
	goto H
bb:
	if iG != 0 {
		goto U
	}
	rq = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[272])))
	rr = m.G5
	if cl != rr {
		goto ed
	}
	rs = m.G5
	if g != rs {
		goto l
	}
Y:
	rC = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[273])))
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if iN == 0 {
		goto ee
	}
	rE = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	ag = rE
ef:
	er = 402
	if ag == 0 {
		bX = er
		goto f
	}
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rG = m.G9
	rH = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[274])))
	if iO == rG {
		goto eg
	}
	rI = m.G10
	if iO != rI {
		goto eh
	}
eg:
	rJ = Fn8361(m, d, iP)
	a = m.M
	aJ = rJ
ei:
	if aJ == 0 {
		jE = ag
		jF = er
		goto bc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(iQ)+56))
	if iS == 0 {
		goto bd
	}
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if iT == 0 {
		goto bd
	}
	rL = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, ag, aJ)
	a = m.M
	F = rL
be:
	if F == 0 {
		eI = ag
		eJ = aJ
		eK = er
		eL = p
		goto Z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iW {
		goto bg
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iX
	if iX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	if e == 0 {
		goto aa
	}
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iY {
		goto aa
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iZ
	if iZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	i0 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[248])))
	es = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[267])))
	rQ = *(*int32)(unsafe.Add(a, uint32(es)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, rP, es, rQ)
	a = m.M
	if cm == 0 {
		goto ej
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i1 {
		v = cm
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = i1 + 1
	v = cm
bh:
	i4 = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[248])))
	et = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[268])))
	rV = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rU, et, rV)
	a = m.M
	if cn == 0 {
		goto ek
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i5 {
		J = cn
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = i5 + 1
	J = cn
bi:
	i8 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[248])))
	eu = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[269])))
	r0 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, rZ, eu, r0)
	a = m.M
	if co == 0 {
		goto el
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i9 {
		aK = co
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = i9 + 1
	aK = co
bj:
	r4 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[275])))
	r5 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if jd == 0 {
		goto em
	}
	r6 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, aK, jc)
	a = m.M
	G = r6
en:
	bi = 403
	if G != 0 {
		goto eo
	}
	kX = J
	kY = 0
	kZ = bi
	k0 = aK
ep:
	cx = kX
	cy = kY
	cz = v
	cA = kZ
	cB = p
	cC = k0
	cD = 0
m:
	ai = 0
	aj = cx
	ak = cy
	al = cz
	am = cA
	an = cB
	ao = cC
	ap = cD
	aq = F
	goto a
k:
	iC = 399
	aH = m.Env.PyObject_RichCompare(m, g, ck, int32(2))
	a = m.M
	if aH == 0 {
		bX = iC
		goto f
	}
	rl = m.G26
	if aH == rl {
		goto bk
	}
	rm = m.G14
	if aH == rm {
		goto bk
	}
	rn = m.G5
	if aH != rn {
		goto eq
	}
bk:
	ro = m.G26
	eo = base.B2i32(aH == ro)
er:
	iD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bl:
	iF = 0
	if eo < iF {
		eM = iF
		eN = iC
		goto X
	}
	iG = eo
	goto bb
dW:
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rh = m.G25
	if en == rh {
		goto k
	}
	ri = m.G27
	if en != ri {
		goto es
	}
	if g == ck {
		goto U
	}
	goto k
es:
	rj = m.G33
	if en != rj {
		goto k
	}
	if g == ck {
		goto U
	}
	rk = m.Env.PyUnicode_Equal(m, g, ck)
	a = m.M
	iG = base.B2i32(rk != 0)
	goto bb
eq:
	rp = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	eo = rp
	goto er
Z:
	dA = 0
	ai = eI
	aj = eJ
	ak = dA
	al = dA
	am = eK
	an = eL
	ao = dA
	ap = dA
	aq = e
	goto a
bm:
	cw = 0
	cx = cw
	cy = cw
	cz = cw
	cA = 403
	cB = p
	cC = cw
	cD = cw
	goto m
ab:
	kW = 0
	kX = eG
	kY = kW
	kZ = eH
	k0 = kW
	goto ep
bn:
	eG = 0
	eH = 403
	goto ab
bo:
	eG = J
	eH = 403
	goto ab
bp:
	kV = 0
	cx = kT
	cy = kV
	cz = v
	cA = bi
	cB = p
	cC = kV
	cD = kU
	goto m
bq:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if kn != 0 {
		goto et
	}
	if 1073741823 < bm {
		goto br
	}
	ko = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ko
	if ko != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	kp = 0
	aW = m.Env.PyList_New(m, kp)
	a = m.M
	if aW != 0 {
		goto eu
	}
	kq = 0
	cx = J
	cy = kp
	cz = v
	cA = bi
	cB = kq
	cC = kq
	cD = G
	goto m
bs:
	bX = 407
	goto f
ev:
	jG = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[248])))
	ey = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[276])))
	sH = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, sG, ey, sH)
	a = m.M
	if cr == 0 {
		goto ew
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jH {
		au = cr
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jH + 1
	au = cr
bt:
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+52))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+56))
	if jM == 0 {
		goto bu
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if jN == 0 {
		goto bu
	}
	sL = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, au, g)
	a = m.M
	H = sL
bv:
	if H == 0 {
		ki = au
		goto bw
	}
	jO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bx:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K != 0 {
		goto ex
	}
	ez = 0
	ai = s
	aj = ez
	ak = ez
	al = H
	am = aV
	an = p
	ao = ez
	ap = bj
	aq = e
	goto a
bc:
	eI = jE
	eJ = 0
	eK = jF
	eL = p
	goto Z
ey:
	se = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[277])))
	sf = m.G5
	if cp != sf {
		goto ez
	}
	sg = m.G5
	if g != sg {
		goto n
	}
ac:
	js = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[278])))
	ss = m.G14
	st = m.Env.PyDict_SetItem(m, l, sr, ss)
	a = m.M
	if js <= st {
		goto by
	}
	fe = js
	ff = 406
	fg = 0
	goto H
bz:
	if iL == 0 {
		goto ey
	}
	goto Y
l:
	iH = 401
	aI = m.Env.PyObject_RichCompare(m, g, cl, int32(2))
	a = m.M
	if aI == 0 {
		bX = iH
		goto f
	}
	rx = m.G26
	if aI == rx {
		goto bA
	}
	ry = m.G14
	if aI == ry {
		goto bA
	}
	rz = m.G5
	if aI != rz {
		goto eA
	}
bA:
	rA = m.G26
	eq = base.B2i32(aI == rA)
eB:
	iI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iI {
		goto bB
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iJ
	if iJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bB:
	iK = 0
	if eq < iK {
		eM = iK
		eN = iH
		goto X
	}
	iL = eq
	goto bz
ed:
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rt = m.G25
	if ep == rt {
		goto l
	}
	ru = m.G27
	if ep != ru {
		goto eC
	}
	if g == cl {
		goto Y
	}
	goto l
eC:
	rv = m.G33
	if ep != rv {
		goto l
	}
	if g == cl {
		goto Y
	}
	rw = m.Env.PyUnicode_Equal(m, g, cl)
	a = m.M
	iL = base.B2i32(rw != 0)
	goto bz
eA:
	rB = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	eq = rB
	goto eB
ee:
	rF = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	ag = rF
	goto ef
eh:
	rK = m.Env.PyObject_GetItem(m, d, iP)
	a = m.M
	aJ = rK
	goto ei
bd:
	if iR == 0 {
		goto eD
	}
	rM = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	if rM != 0 {
		rN = Fn8402(m, ag, aJ)
		a = m.M
		F = rN
		goto be
	}
eD:
	rO = Fn8403(m, ag, aJ)
	a = m.M
	F = rO
	goto be
ej:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto eE
	}
	rR = m.G20
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, i2, rS)
	a = m.M
	if rT == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eE:
	i3 = Fn8163(m, es)
	a = m.M
	if i3 == 0 {
		goto bm
	}
	v = i3
	goto bh
ek:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto eF
	}
	rW = m.G20
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = m.Env.PyErr_GivenExceptionMatches(m, i6, rX)
	a = m.M
	if rY == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	i7 = Fn8163(m, et)
	a = m.M
	if i7 == 0 {
		goto bn
	}
	J = i7
	goto bi
el:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto eG
	}
	r1 = m.G20
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = m.Env.PyErr_GivenExceptionMatches(m, ja, r2)
	a = m.M
	if r3 == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	jb = Fn8163(m, eu)
	a = m.M
	if jb == 0 {
		goto bo
	}
	aK = jb
	goto bj
em:
	r7 = m.Env.PyObject_GetAttr(m, aK, jc)
	a = m.M
	G = r7
	goto en
eo:
	je = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < je {
		goto bC
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jf
	if jf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jg + 1
eH:
	jh = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.Env.PyObject_VectorcallMethod(m, r9, b, int32(-2147483646), int32(0))
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ji {
		goto bD
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jj
	if jj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if w == 0 {
		kT = J
		kU = G
		goto bp
	}
	sa = m.G26
	if w == sa {
		goto bE
	}
	sb = m.G14
	if w == sb {
		goto bE
	}
	sc = m.G5
	if w != sc {
		goto eI
	}
bE:
	sd = m.G26
	kn = base.B2i32(w == sd)
	goto bq
eI:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if jk <= jl {
		kn = jl
		goto bq
	}
	jm = 0
	ai = jk
	aj = J
	ak = w
	al = v
	am = bi
	an = jm
	ao = jm
	ap = G
	aq = F
	goto a
by:
	jt = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[248])))
	ex = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[267])))
	sv = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, su, ex, sv)
	a = m.M
	if cq == 0 {
		goto eJ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ju {
		s = cq
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ju + 1
	s = cq
bF:
	jx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jx + 1
eK:
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sz = m.G9
	sA = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[280])))
	if jy == sz {
		goto eL
	}
	sB = m.G10
	if jy != sB {
		goto eM
	}
eL:
	sC = Fn8361(m, d, jz)
	a = m.M
	bT = sC
eN:
	aV = 407
	if bT != 0 {
		goto eO
	}
	dy = 0
	ai = s
	aj = dy
	ak = dy
	al = l0
	am = aV
	an = p
	ao = dy
	ap = dy
	aq = e
	goto a
bG:
	if jr == 0 {
		goto by
	}
	goto ac
n:
	jn = 405
	aL = m.Env.PyObject_RichCompare(m, g, cp, int32(2))
	a = m.M
	if aL == 0 {
		bX = jn
		goto f
	}
	sl = m.G26
	if aL == sl {
		goto bH
	}
	sm = m.G14
	if aL == sm {
		goto bH
	}
	sn = m.G5
	if aL != sn {
		goto eP
	}
bH:
	so = m.G26
	ew = base.B2i32(aL == so)
eQ:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bI
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bI:
	jq = 0
	if ew < jq {
		eM = jq
		eN = jn
		goto X
	}
	jr = ew
	goto bG
ez:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sh = m.G25
	if ev == sh {
		goto n
	}
	si = m.G27
	if ev != si {
		goto eR
	}
	if g == cp {
		goto ac
	}
	goto n
eR:
	sj = m.G33
	if ev != sj {
		goto n
	}
	if g == cp {
		goto ac
	}
	sk = m.Env.PyUnicode_Equal(m, g, cp)
	a = m.M
	jr = base.B2i32(sk != 0)
	goto bG
eP:
	sp = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	ew = sp
	goto eQ
eJ:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto eS
	}
	sw = m.G20
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, jv, sx)
	a = m.M
	if sy == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	jw = Fn8163(m, ex)
	a = m.M
	if jw == 0 {
		goto bs
	}
	s = jw
	goto bF
eM:
	sD = m.Env.PyObject_GetItem(m, d, jz)
	a = m.M
	bT = sD
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bj = m.Env.PyObject_VectorcallMethod(m, sF, b, int32(-2147483646), int32(0))
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jA {
		goto bJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jB
	if jB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bJ:
	jC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jC {
		goto bK
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jD
	if jD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bK:
	if bj != 0 {
		goto ev
	}
	jE = s
	jF = aV
	goto bc
bL:
	km = 0
	ai = s
	aj = kj
	ak = kk
	al = km
	am = aV
	an = kl
	ao = km
	ap = bj
	aq = e
	goto a
bw:
	kj = ki
	kk = 0
	kl = p
	goto bL
bM:
	ki = 0
	goto bw
ew:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto eT
	}
	sI = m.G20
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_GivenExceptionMatches(m, jI, sJ)
	a = m.M
	if sK == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eT:
	jJ = Fn8163(m, ey)
	a = m.M
	if jJ == 0 {
		goto bM
	}
	au = jJ
	goto bt
bu:
	if jL == 0 {
		goto eU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if sM != 0 {
		sN = Fn8402(m, au, g)
		a = m.M
		H = sN
		goto bv
	}
eU:
	sO = Fn8403(m, au, g)
	a = m.M
	H = sO
	goto bv
ex:
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sP = m.G9
	sQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[259])))
	if jQ == sP {
		goto eV
	}
	sR = m.G10
	if jQ != sR {
		goto eW
	}
eV:
	sS = Fn8361(m, d, jR)
	a = m.M
	bk = sS
eX:
	if bk != 0 {
		goto eY
	}
	jS = 0
	ai = s
	aj = jS
	ak = K
	al = H
	am = aV
	an = p
	ao = jS
	ap = bj
	aq = e
	goto a
eW:
	sT = m.Env.PyObject_GetItem(m, d, jR)
	a = m.M
	bk = sT
	goto eX
eY:
	jT = 0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[281])))
	sW = m.Env.PyDict_SetItem(m, K, sV, bk)
	a = m.M
	if !(jT <= sW) {
		ai = s
		aj = jT
		ak = K
		al = H
		am = aV
		an = 0
		ao = bk
		ap = bj
		aq = e
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jU {
		goto bN
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jV
	if jV != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bN:
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	sY = m.G10
	if eA == sY {
		goto bO
	}
	if sX&536870912 != 0 {
		goto bO
	}
	sZ = m.G10
	s0 = m.Env.PyType_IsSubtype(m, eA, sZ)
	a = m.M
	if s0 == 0 {
		goto eZ
	}
bO:
	s1 = Fn8412(m, K, l)
	a = m.M
	jW = s1
e0:
	jX = 0
	if jW < jX {
		goto o
	}
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[282])))
	s4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+64))
	if jZ == 0 {
		goto e1
	}
	s5 = m.G1
	s6 = m.Env.Py_EnterRecursiveCall(m, s5+14230)
	a = m.M
	if s6 != 0 {
		goto o
	}
	j0 = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, H, jY, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j0 != 0 {
		eB = j0
		goto bP
	}
	s7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s7 != 0 {
		goto o
	}
	s8 = m.G1
	s9 = m.G24
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	m.Env.PyErr_SetString(m, ta, s8+53042)
	a = m.M
o:
	kh = 0
	ai = s
	aj = K
	ak = jX
	al = H
	am = aV
	an = kh
	ao = kh
	ap = bj
	aq = e
	goto a
eZ:
	s2 = Fn8413(m, K, l)
	a = m.M
	jW = s2
	goto e0
bP:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < j2 {
		goto bQ
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = j3
	if j3 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bQ:
	j4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j4 {
		goto bR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j5
	if j5 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av != 0 {
		goto e2
	}
	j6 = 0
	kj = j6
	kk = eB
	kl = j6
	goto bL
e1:
	j1 = m.Env.PyObject_Call(m, H, jY, K)
	a = m.M
	if j1 == 0 {
		goto o
	}
	eB = j1
	goto bP
e2:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = eB
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bj
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+52))
	j9 = *(*int32)(unsafe.Add(a, uint32(j7)+56))
	if j9 == 0 {
		goto bS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if ka == 0 {
		goto bS
	}
	tb = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, s, av)
	a = m.M
	bl = tb
bT:
	if bl != 0 {
		goto e3
	}
	eI = s
	eJ = av
	eK = aV
	eL = 0
	goto Z
bS:
	if j8 == 0 {
		goto e4
	}
	tc = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	if tc != 0 {
		td = Fn8402(m, s, av)
		a = m.M
		bl = td
		goto bT
	}
e4:
	te = Fn8403(m, s, av)
	a = m.M
	bl = te
	goto bT
e3:
	kb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	kd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kd {
		goto bV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ke
	if ke != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bV:
	if i == 0 {
		z = e
		y = bl
		goto b
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kf {
		z = e
		y = bl
		goto b
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	if kg != 0 {
		z = e
		y = bl
		goto b
	}
	eW = e
	eX = bl
	goto W
e:
	tf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tg = m.G32
	if tf != tg {
		goto e5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kr {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kr + 1
e6:
	ks = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ks {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ks + 1
e7:
	kt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kt {
		goto bW
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ku
	if ku != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	th = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[283])))
	if kv == 0 {
		goto e8
	}
	kx = b
	cu = ct
	bn = kv
	ky = 2
	cv = dz
e9:
	kz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kz {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kz + 1
fa:
	eE = m.Env.PyObject_Vectorcall(m, cv, kx, ky, bn)
	a = m.M
	if cu == 0 {
		goto ad
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kA {
		goto ad
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kB
	if kB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ad:
	kC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kC {
		goto bX
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kD
	if kD != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bX:
	kE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kE {
		goto bY
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kF
	if kF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bY:
	kG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kG {
		goto bZ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kH
	if kH != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bZ:
	if eE == 0 {
		eG = J
		eH = bi
		goto ab
	}
	aw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aw != 0 {
		goto fb
	}
	eF = 0
	ai = eE
	aj = J
	ak = eF
	al = v
	am = bi
	an = p
	ao = eF
	ap = eF
	aq = F
	goto a
b0:
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
	I = eC
	goto e
eu:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
	if cs == 1073741823 {
		I = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs
	if cs != 0 {
		I = aW
		goto e
	}
	eC = aW
	goto b0
et:
	if 1073741823 < bm {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm + 1
	if bm == 1073741823 {
		I = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm == 0 {
		eC = w
		goto b0
	}
	I = w
	goto e
fc:
	kS = 0
	cx = J
	cy = kS
	cz = v
	cA = bi
	cB = kS
	cC = I
	cD = G
	goto m
e8:
	lW = 0
	lX = J
	lY = ct
	lZ = v
	l2 = 403
	l3 = I
	l4 = F
	l5 = dz
	goto a9
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	ti = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[283])))
	if kw == eD {
		goto fc
	}
	kx = dr
	cu = eD
	bn = kw
	ky = -2147483647
	cv = G
	goto e9
fb:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = eE
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = J
	kI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(kI)+56))
	if kK == 0 {
		goto b1
	}
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	if kL == 0 {
		goto b1
	}
	tj = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, v, aw)
	a = m.M
	bo = tj
b2:
	if bo != 0 {
		goto fd
	}
	kT = 0
	kU = aw
	goto bp
b1:
	if kJ == 0 {
		goto fe
	}
	tk = *(*int32)(unsafe.Add(a, uint32(kJ)+12))
	if tk != 0 {
		tl = Fn8402(m, v, aw)
		a = m.M
		bo = tl
		goto b2
	}
fe:
	tm = Fn8403(m, v, aw)
	a = m.M
	bo = tm
	goto b2
fd:
	kM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kO {
		goto b4
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kP
	if kP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b4:
	if i == 0 {
		z = F
		y = bo
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(kQ <= 1073741823) {
		z = F
		y = bo
		goto b
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kR
	if kR == 0 {
		eW = F
		eX = bo
		goto W
	}
	z = F
	y = bo
	goto b
dX:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto ff
	}
	tp = m.G20
	tq = *(*int32)(unsafe.Add(a, uint32(tp)))
	tr = m.Env.PyErr_GivenExceptionMatches(m, k3, tq)
	a = m.M
	if tr == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	k4 = Fn8163(m, eO)
	a = m.M
	if k4 == 0 {
		goto aB
	}
	x = k4
	goto a3
dY:
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 == 0 {
		goto fg
	}
	tu = m.G20
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, k7, tv)
	a = m.M
	if tw == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fg:
	k8 = Fn8163(m, eP)
	a = m.M
	if k8 == 0 {
		goto aD
	}
	aM = k8
	goto a4
dZ:
	lb = m.Env.PyErr_Occurred(m)
	a = m.M
	if lb == 0 {
		goto fh
	}
	tz = m.G20
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, lb, tA)
	a = m.M
	if tB == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	lc = Fn8163(m, eQ)
	a = m.M
	if lc == 0 {
		goto aE
	}
	aN = lc
	goto a5
d0:
	tF = m.Env.PyObject_GetAttr(m, aN, ld)
	a = m.M
	ah = tF
	goto d1
d2:
	lg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lg {
		goto b5
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lh
	if lh != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b5:
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
fi:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tG = m.G9
	tH = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[284])))
	if lj == tG {
		goto fj
	}
	tI = m.G10
	if lj != tI {
		goto fk
	}
fj:
	tJ = Fn8361(m, d, lk)
	a = m.M
	bU = tJ
fl:
	if bU != 0 {
		goto fm
	}
	eR = 0
	fB = l0
	fC = eR
	fD = ah
	cP = aM
	fE = x
	fF = h
	fG = cH
	fH = o
	fI = eR
	fJ = k
	fK = e
	fL = l
	fM = d
	fN = j
	fO = f
	fP = c
	fQ = u
	fR = g
	fS = i
	fT = eR
	goto ak
fk:
	tK = m.Env.PyObject_GetItem(m, d, lk)
	a = m.M
	bU = tK
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, tM, b, int32(-2147483646), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b6
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b6:
	ln = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ln {
		goto b7
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lo
	if lo != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b7:
	if cI == 0 {
		eS = 0
		lW = eS
		lX = ah
		lY = aM
		lZ = x
		l2 = cH
		l3 = eS
		l4 = e
		l5 = eS
		goto a9
	}
	tN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	tO = m.G32
	if tN == tO {
		goto fn
	}
	lt = -2147483647
	cJ = ah
	bV = 0
	lu = dr
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	lv = 0
	eV = Fn8153(m, cJ, lu, lt, lv)
	a = m.M
	if bV == lv {
		goto ae
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lw {
		goto ae
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lx
	if lx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ly {
		goto b8
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	if lz != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
b8:
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		goto b9
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	lC = 0
	if eV != 0 {
		goto fp
	}
	fk = 0
	fl = aM
	fm = x
	fn = h
	fo = cH
	fp = o
	fq = k
	fr = e
	fs = l
	ft = d
	fu = j
	fv = f
	fw = c
	fx = u
	fy = g
	fz = i
	fA = lC
	goto aj
fn:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lp {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lp + 1
fq:
	lq = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lq {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = lq + 1
fr:
	lr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lr {
		goto ca
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ls
	if ls != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ca:
	lt = 2
	cJ = eT
	bV = eU
	lu = b
	goto fo
fp:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		fk = eV
		fl = aM
		fm = x
		fn = h
		fo = cH
		fp = o
		fq = k
		fr = e
		fs = l
		ft = d
		fu = j
		fv = f
		fw = c
		fx = u
		fy = g
		fz = i
		fA = lC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = eV
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = aM
	lD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+52))
	lF = *(*int32)(unsafe.Add(a, uint32(lD)+56))
	if lF == 0 {
		goto cb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	if lG == 0 {
		goto cb
	}
	tP = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	bp = tP
cc:
	if bp != 0 {
		goto fs
	}
	ni = ax
	nj = 400
	nk = 0
	goto aC
cb:
	if lE == 0 {
		goto ft
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	if tQ != 0 {
		tR = Fn8402(m, x, ax)
		a = m.M
		bp = tR
		goto cc
	}
ft:
	tS = Fn8403(m, x, ax)
	a = m.M
	bp = tS
	goto cc
fs:
	lH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lH {
		goto cd
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lI
	if lI != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cd:
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lJ {
		goto ce
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lK
	if lK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	if i == 0 {
		z = e
		y = bp
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lL {
		z = e
		y = bp
		goto b
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lM
	if lM != 0 {
		z = e
		y = bp
		goto b
	}
	eW = e
	eX = bp
	goto W
d9:
	lP = m.Env.PyErr_Occurred(m)
	a = m.M
	if lP == 0 {
		goto fu
	}
	tV = m.G20
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, lP, tW)
	a = m.M
	if tX == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	lQ = Fn8163(m, eY)
	a = m.M
	if lQ == 0 {
		goto aH
	}
	aO = lQ
	goto ba
ea:
	t1 = m.Env.PyObject_GetAttr(m, aO, lR)
	a = m.M
	B = t1
	goto eb
ec:
	lT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lT {
		goto cf
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lU
	if lU != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t2 = m.G33
	if eZ != t2 {
		goto fv
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lV {
		bq = c
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lV + 1
	bq = c
	goto V
fv:
	t3 = m.G27
	if eZ != t3 {
		goto fw
	}
	t4 = m.G27
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+44))
	t6 = m.T0[t5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dC = t6
cg:
	if dC != 0 {
		bq = dC
		goto V
	}
	e0 = 0
	nc = e0
	nd = e0
	ne = cL
	nf = p
	ng = e0
	nh = B
	goto aF
fw:
	t7 = m.G25
	if eZ == t7 {
		t8 = m.G25
		t9 = *(*int32)(unsafe.Add(a, uint32(t8)+44))
		ua = m.T0[t9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dC = ua
		goto cg
	}
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[286])))
	ud = m.Env.PyObject_Format(m, c, uc)
	a = m.M
	dC = ud
	goto cg
d4:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto fx
	}
	ui = m.G20
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	uk = m.Env.PyErr_GivenExceptionMatches(m, mf, uj)
	a = m.M
	if uk == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fx:
	mg = Fn8163(m, e2)
	a = m.M
	if mg == 0 {
		goto aI
	}
	aQ = mg
	goto a7
d5:
	uo = m.Env.PyObject_GetAttr(m, aQ, mh)
	a = m.M
	aR = uo
	goto d6
fy:
	mR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mR <= dE {
		goto ch
	}
	if dE <= mR>>1 {
		goto ch
	}
	mS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mS {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = mS + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE + 1
	uw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dE<<2))) = aS
fA:
	mU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mU {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mV
	if mV != 0 {
		a3 = o
		a4 = z
		a5 = c
		a6 = dx
		a7 = u
		a8 = g
		a9 = y
		ba = l
		bb = d
		c = a3
		e = a4
		D = a5
		aB = a6
		t = a7
		r = a8
		i = a9
		A = ba
		E = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	a3 = o
	a4 = z
	a5 = c
	a6 = dx
	a7 = u
	a8 = g
	a9 = y
	ba = l
	bb = d
	c = a3
	e = a4
	D = a5
	aB = a6
	t = a7
	r = a8
	i = a9
	A = ba
	E = bb
	goto K
d7:
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	up = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[287])))
	uq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if mm == 0 {
		goto fB
	}
	ur = m.T0[mm].(func(*base.Module, int32, int32) int32)(m, aR, ml)
	a = m.M
	br = ur
fC:
	if br != 0 {
		goto fD
	}
	mn = 0
	e6 = mn
	e7 = mn
	e8 = aP
	e9 = cL
	fa = p
	fb = aR
	fc = B
	goto I
fB:
	us = m.Env.PyObject_GetAttr(m, aR, ml)
	a = m.M
	br = us
	goto fC
fD:
	mo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mo {
		goto cj
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mp
	if mp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cj:
	ut = *(*int32)(unsafe.Add(a, uint32(B)+4))
	uu = m.G32
	if ut == uu {
		goto fE
	}
	bs = 0
	mu = -2147483646
	bW = B
	mv = b | g1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	uv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[288])))
	if bt == 0 {
		mH = br
		mI = bs
		mJ = aP
		mK = bW
		goto fG
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mw {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = mw + 1
fH:
	aS = m.Env.PyObject_Vectorcall(m, bW, mv, mu, bt)
	a = m.M
	if bs == 0 {
		goto af
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mx {
		goto af
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = my
	if my != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	mz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mz {
		goto ck
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mA
	if mA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ck:
	mB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mB {
		goto cl
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mC
	if mC != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cl:
	mD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cm:
	mF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mF {
		goto cn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mG
	if mG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cn:
	if aS != 0 {
		goto fy
	}
	dD = 0
	mH = dD
	mI = dD
	mJ = dD
	mK = dD
fG:
	mL = mH
	mM = mI
	mN = mJ
	mO = 0
	mP = mK
	goto d8
fE:
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mq {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mq + 1
fI:
	mr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mr {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = mr + 1
fJ:
	ms = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ms {
		goto co
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mt
	if mt != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
co:
	bs = e4
	mu = 3
	bW = e3
	mv = b
	goto fF
ch:
	ux = m.Env.PyList_Append(m, j, aS)
	a = m.M
	if ux != -1 {
		goto fA
	}
	mT = 0
	m7 = mT
	m8 = aS
	m9 = 408
	na = mT
	goto aG
}
