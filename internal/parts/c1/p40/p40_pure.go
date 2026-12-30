//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p39"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn325(m, a+5, l0, l1, l2)
	return b
}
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
	Fn780(m, ln+53562, i, ln+2244)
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
	Fn780(m, ly+53562, cN, ly+2244)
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
	ll = 29040
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lk + ll
	qk = m.G34
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_Format(m, ql, lk+55209, b+288)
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
	Fn780(m, fg+53562, 1613, fg+2244)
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
	l6 = m.Env.PyErr_Format(m, l5, l3+106128, b+256)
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
	eT = 29040
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eS + eT
	l7 = m.G34
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, eS+55209, b+272)
	a = m.M
	cc = l0
	cd = q
	ce = c0
	cf = eR
	goto j
cv:
	eT = 106664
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
	m6 = m.Env.PyErr_Format(m, m5, m3+71107, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	mX = m.G16
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, fR+28805, b+240)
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
	nh = m.Env.Py_EnterRecursiveCall(m, ng+14034)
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
	m.Env.PyErr_SetString(m, nl, nj+52899)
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
	lc = 29040
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lb + lc
	qg = m.G34
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, lb+55209, b+224)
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
	k7 = 29040
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6 + k7
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, k6+55209, b+176)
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
	nV = m.Env.PyErr_Format(m, nU, nS+106128, b+192)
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
	hm = 29040
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hl + hm
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hl+55209, b+208)
	a = m.M
	aw = l
	ax = dn
	ay = r
	az = c
	aA = hk
	goto f
dX:
	hm = 106664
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
	og = m.Env.PyErr_Format(m, of, od+106128, b+144)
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
	hZ = 29040
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY + hZ
	oh = m.G34
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, hY+55209, b+160)
	a = m.M
	d2 = dv
	d3 = hX
	goto J
d7:
	hZ = 106664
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
	k2 = 29040
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1 + k2
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, k1+55209, b+128)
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
	oI = m.Env.PyErr_Format(m, oH, oF+106128, b+96)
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
	iV = 29040
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU + iV
	oJ = m.G34
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, iU+55209, b+112)
	a = m.M
	A = k
	B = p
	C = n
	D = iT
	E = dH
	goto c
eD:
	iV = 106664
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = pn
		po = m.G16
		pp = *(*int32)(unsafe.Add(a, uint32(po)))
		pq = m.Env.PyErr_Format(m, pp, jL+28805, b+80)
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
	pC = m.Env.PyErr_Format(m, pB, pz+71107, b+16)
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
	kX = 29040
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW + kX
	p4 = m.G34
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, kW+55209, b+64)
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
	pV = m.Env.PyErr_Format(m, pU, pS+106128, b+32)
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
	ky = 29040
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx + ky
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kx+55209, b+48)
	a = m.M
	A = o
	B = s
	C = e
	D = kw
	E = dY
	goto c
fz:
	ky = 106664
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
	kX = 106664
	goto fk
ev:
	k2 = 106664
	goto ew
dE:
	k7 = 106664
	goto dF
dB:
	lc = 106664
	goto dC
b3:
	ll = 106664
	goto b4
}
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fZ, b, cg, aC, ch, bk, ci, bl, cj, bm, ck, bn, f0, f1, bo int32
	var cl, bp, cm, bq, cn, aD, f2, f3, f4, br, f5, f6, co, cp, bs, bt int32
	var f7, bu, bv, ag, ah, f8, f9, ga, gb, cq, gc, bw, T, bx, gd, ge int32
	var by, O, cr, gf, gg, cs, i, ct, cu, cv, cw, c, aE, bz, cx, gh int32
	var bA, gi, am, cy, cz, gj, gk, gl, cA, C, gm, gn, aF, bB, cB, cC int32
	var cD, cE, an, cF, cG, cH, gp, aG, cI, cJ, bC, cK, cL, y, cM, gq int32
	var gr, cN, cO, cP, aH, gs, cQ, gt, bD, aI, aJ, aK, cR, e, aL, ao int32
	var bE, D, f, E, g, gu, gv, cS, gw, bF, cT, bG, cU, bH, cV, aM int32
	var bI, cW, gx, gy, gz, cX, cY, cZ, c0, gA, bJ, gB, ap, c1, c2, gC int32
	var gD, gE, c3, bK, U, gF, c4, gG, c5, gH, gI, z, c6, c7, c8, c9 int32
	var gJ, gK, ai, aj, da, db, bL, bM, dc, dd, aN, P, aO, V, aq, de int32
	var df, dg, dh, di, ar, as, dj, dk, dl, d, aP, dm, dn, at, gL, bN int32
	var W, gM, do, bO, dp, bP, dq, gN, X, k, o, gO, dr, gP, ds, gQ int32
	var gR, F, gS, dt, gT, du, gU, gV, dv, bQ, gW, gX, gY, gZ, dw, bR int32
	var bS, h, dx, dy, dz, g0, g1, dA, dB, aQ, dC, g2, dD, bT, dE, dF int32
	var au, g3, g4, g5, g6, bU, dG, dH, dI, g7, g8, g9, av, dJ, bV, dK int32
	var bW, dL, dM, aR, p, dN, dO, bX, ha, bY, ak, dP, dQ, dR, dS, dT int32
	var hb, dU, dV, hc, hd, he, hf, hg, dW, dX, j, dY, dZ, d0, q, d1 int32
	var d2, d3, d4, hh, hi, Y, d5, d6, d7, d8, d9, ea, eb, hj, hk, al int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, bZ, r, s, t int32
	var u, aS, eo, ep, G, v, w, Q, eq, aT, er, es, et, eu, ev, aU int32
	var ew, ex, ey, ez, hl, Z, R, hm, eA, hn, ho, hp, hq, hr, b0, eB int32
	var b1, eC, hs, eD, b2, eE, ht, hu, b3, eF, eG, eH, hv, hw, aw, eI int32
	var eJ, S, eK, aV, eL, eM, eN, eO, eP, eQ, eR, eS, hx, b4, eT, hy int32
	var hz, ax, eU, eV, aW, eW, eX, eY, aX, eZ, e0, e1, aY, e2, e3, e4 int32
	var aZ, e5, e6, e7, e8, e9, fa, fb, fc, fd, l, n, a0, fe, ff, hA int32
	var A, hB, hC, fg, a1, fh, hD, hE, hF, hG, fi, a2, fj, fk, fl, fm int32
	var fn, b5, b6, b7, fo, b8, fp, fq, ay, H, x, I, J, K, L, N int32
	var a3, fr, fs, a4, ft, fu, fv, fw, a5, fx, fy, fz, b9, ca, cb, cc int32
	var cd, ce, a6, a7, a8, a9, ba, bb, bc, fA, fB, aa, ab, B, ac, ad int32
	var ae, af, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bd, fM, fN, be int32
	var fO, fP, bf, fQ, fR, az, bg, hH, hI, hJ, bh, fS, fT, bi, fU, fV int32
	var bj, fW, fX, fY, aA, aB int32
	var hK, hL int64
	_, _, _, _, _ = f4, g6, g9, he, hJ
	cf = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cg = m.G1
	hK = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hL
	if l3 == cf {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto ae
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 59412
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 29040
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aD+106044, b+48)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bi == 0 {
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto o
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bj == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto p
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	fY = m.G1
	Fn2591(m, fY+59390, 668, fY+2886)
	a = m.M
	aA = 0
	aB = b
i:
	m.G0 = aB + 160
	return aA
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 59412
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 29040
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bg+106044, b+80)
	a = m.M
	goto g
aN:
	az = ah + 2
	goto d
aO:
	az = ah + 3
	goto d
aP:
	az = l2 + bt
	goto d
j:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[23])))
	by = b + 116
	O = Fn2583(m, ge, by, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	if O != 0 {
		goto aQ
	}
	fp = bx
	fq = 671
aR:
	ay = 0
	H = ay
	x = fp
	I = ay
	J = fq
	K = ay
	L = ay
	N = ay
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a4 == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a5 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	fz = m.G1
	Fn2591(m, fz+59390, J, fz+2886)
	a = m.M
	b9 = H
	ca = 0
	cb = I
	cc = K
	cd = L
	ce = N
aS:
	if O == 0 {
		aa = b9
		ab = ca
		B = b
		ac = cb
		ad = cc
		ae = cd
		af = ce
		goto u
	}
	a6 = b9
	a7 = ca
	a8 = b
	a9 = cb
	ba = cc
	bb = cd
	bc = ce
aT:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aa = a6
	ab = a7
	B = a8
	ac = a9
	ad = ba
	ae = bb
	af = bc
u:
	if ad == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto v
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if aa == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if bd == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(B)+140))
	if be == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if bf == 0 {
		aA = ab
		aB = B
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fQ {
		aA = ab
		aB = B
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fR
	if fR != 0 {
		aA = ab
		aB = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aA = ab
	aB = B
	goto i
ah:
	co = 3
	cp = l2 & co
	if cp == co {
		bv = l2
		goto aU
	}
	bs = b + 136 + l2<<2
	bt = 0
aV:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f7 == 0 {
		goto aP
	}
	bu = bt + 1
	if cp^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aV
	}
	bv = l2 + bu
aU:
	if uint32(l2) < 3 {
		goto j
	}
	ag = b + 136 + bv<<2
	ah = bv
aW:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if f8 == 0 {
		az = ah
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if f9 != 0 {
		goto aX
	}
	az = ah + 1
	goto d
aK:
	br = 0
	f5 = m.G1
	f6 = Fn2694(m, l3, ch, b+112, br, b+136, l2, aC, f5+59412, br)
	a = m.M
	if f6 < br {
		goto g
	}
	goto ah
ae:
	if l2 != 3 {
		goto aM
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cl + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cn + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto j
af:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = 0
	f0 = m.G1
	f1 = Fn2694(m, l3, ch, b+112, bn, b+136, l2, aC, f0+59412, bn)
	a = m.M
	if f1 < bn {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ah
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	goto af
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	goto ag
aX:
	ga = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if ga == 0 {
		goto aN
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if gb == 0 {
		goto aO
	}
	cq = ah + 4
	if cq != 3 {
		ag = ag + 16
		ah = cq
		goto aW
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cr + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	cs = 0
	i = m.Env.PyObject_VectorcallMethod(m, gg, b+112, int32(-2147483645), cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if i == 0 {
		fp = cs
		fq = 672
		goto aR
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	if i != O {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cw + 1
a6:
	b8 = 0
	a6 = b8
	a7 = bw
	a8 = b
	a9 = 0
	ba = i
	bb = b8
	bc = b8
	goto aT
a5:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if c == 0 {
		aE = 0
		H = aE
		x = cv
		I = aE
		J = 675
		K = i
		L = aE
		N = aE
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cx = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[25])))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[26])))
	gi = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bA, gi)
	a = m.M
	if am == bz {
		goto a7
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		C = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	C = am
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gn = m.G32
	if gm == gn {
		goto a8
	}
	an = C
	cF = -2147483647
	cG = 0
	cH = by
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	gp = Fn2583(m, an, cH, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gp
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gq = m.G11
	if cM == gq {
		goto ba
	}
	gr = m.G13
	if cM != gr {
		goto bb
	}
ba:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN <= 1073741823 {
		goto bc
	}
	e = y
	aL = 0
	ao = 0
D:
	bE = 0
	D = bE
	f = bE
	E = aL
	g = bE
E:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ao != 0 {
		goto bd
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gu != gv {
		goto be
	}
	if cS <= E {
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(gw+E<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cT < 1073741824 {
		bH = bF
		cV = cT
		goto am
	}
	aM = bF
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	d = aM
	aP = E + 1
bf:
	if D == 0 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		goto F
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bN = gL
bg:
	W = *(*int32)(unsafe.Add(a, uint32(bN)))
	if W == 0 {
		goto bh
	}
	gM = m.G5
	if W != gM {
		goto bi
	}
bh:
	do = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if do != 0 {
		bN = do
		goto bg
	}
	bO = 0
	X = bO
	k = bO
	o = bO
bj:
	gO = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[27])))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if ds == 0 {
		goto bk
	}
	gQ = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	F = gQ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		goto bm
	}
	G = 678
	v = f
	w = g
	Q = 0
l:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aT == eq {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	if Q == et {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(at)+88))
	hl = m.G34
	if ez == ey {
		S = G
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	if Z == R {
		goto J
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if eA&67108864 == 0 {
		goto bn
	}
	hn = Fn2704(m, Z, R)
	a = m.M
	b3 = hn
ao:
	if b3 == 0 {
		S = G
		goto m
	}
J:
	eF = m.G1
	Fn2591(m, eF+59390, G, eF+2886)
	a = m.M
	Fn2705(m, at, b+152, b+148, b+156)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
bo:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, hw, b+112, int32(-2147483647), eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto ap
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aw != 0 {
		goto bp
	}
	S = 683
m:
	eK = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = X
	if aV == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
K:
	if k == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if o == 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = d
	x = e
	I = c
	J = S
	K = i
	L = w
	N = v
	goto a
M:
	fo = 0
	H = fo
	x = b5
	I = c
	J = b6
	K = i
	L = b7
	N = fo
	goto a
aq:
	fn = 0
	b5 = fn
	b6 = 676
	b7 = fn
	goto M
a7:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bq
	}
	gj = m.G20
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cz, gk)
	a = m.M
	if gl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cA = Fn2594(m, bA)
	a = m.M
	if cA == 0 {
		goto aq
	}
	C = cA
	goto aj
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB + 1
br:
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	an = bB
	cF = 2
	cG = aF
	cH = b + 112
	goto a9
al:
	b5 = 0
	b6 = 676
	b7 = bC
	goto M
as:
	if 1073741823 < bD {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = aI
	aL = aJ
	ao = aK
	goto D
bb:
	aH = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if aH == 0 {
		goto al
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if cQ != 0 {
		goto bt
	}
	b5 = aH
	b6 = 676
	b7 = bC
	goto M
bc:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cO
	cP = 0
	bD = cO
	aI = y
	aJ = cP
	aK = cP
	goto as
bt:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = gt
	aI = aH
	aJ = -1
	aK = cQ
	goto as
bu:
	H = d
	x = e
	I = c
	J = 685
	K = i
	L = n
	N = l
	goto a
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto at
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dl + 1
bw:
	b9 = D
	ca = aq
	cb = aq
	cc = i
	cd = g
	ce = f
	goto aS
e:
	H = D
	x = ar
	I = c
	J = as
	K = i
	L = g
	N = f
	goto a
k:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto au
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[25])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if ap == cZ {
		goto bx
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	U = ap
bz:
	gF = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[30])))
	gG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c5 == 0 {
		goto bA
	}
	gH = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, U, c4)
	a = m.M
	z = gH
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	c6 = 686
	if z != 0 {
		goto bC
	}
	ar = 0
	as = c6
	goto e
bd:
	bI = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI != 0 {
		d = bI
		aP = E
		goto bf
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto k
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn2615(m, cW, gy)
	a = m.M
	if gz != 0 {
		goto bD
	}
	ar = e
	as = 676
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cV + 1
	aM = bH
	goto an
be:
	if cS <= E {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+16+E<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cU {
		aM = bG
		goto an
	}
	bH = bG
	cV = cU
	goto am
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bx:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto av
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c2, gD)
	a = m.M
	if gE != 0 {
		goto bE
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c3
	ar = c3
	as = 686
	goto e
av:
	bK = Fn2594(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	if bK != 0 {
		U = bK
		goto bz
	}
	ar = 0
	as = 686
	goto e
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bA:
	gI = m.Env.PyObject_GetAttr(m, U, c4)
	a = m.M
	z = gI
	goto bB
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto aw
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G32
	if gJ == gK {
		goto bF
	}
	aN = -2147483647
	P = c9
	aO = by
	V = z
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	aq = Fn2583(m, V, aO, aN)
	a = m.M
	if P == 0 {
		goto O
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bv
	}
	ar = dg
	as = c6
	goto e
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = db + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	bL = 2
	bM = b + 112
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aN = bL
	P = ai
	aO = bM
	V = aj
	goto N
bi:
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dp + 1
bI:
	bP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dq {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
bJ:
	gN = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	k = bP
	o = gN
	goto bj
bk:
	gR = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	F = gR
	goto bl
c:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	if a0 == 0 {
		goto P
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = l
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		A = a0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ff + 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = hA
bL:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = m.G11
	if hB != hC {
		goto bM
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg <= a1 {
		goto ay
	}
	if a1 <= fg>>1 {
		goto ay
	}
	fh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fh {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fh + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1 + 1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hD+a1<<2))) = A
f:
	fl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fl {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fm
	if fm != 0 {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = d
	f = l
	E = aP
	g = n
	goto E
az:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = fc
	n = fd
	goto c
bm:
	gS = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[31])))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if du == 0 {
		goto bO
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+14034)
	a = m.M
	if gV != 0 {
		goto Q
	}
	dv = 0
	bQ = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, F, dt, dv)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ == dv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ
	h = bQ
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g0 = m.G13
	if dz == g0 {
		goto bR
	}
	g1 = m.G11
	if dz != g1 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA != 2 {
		au = dA
		goto aB
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dC {
		dD = dB
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dC + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dD = g2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bW = aQ
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto aD
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	j = bW
R:
	if f == 0 {
		goto S
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if g == d0 {
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bV:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto aE
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	if Y != 0 {
		goto bW
	}
	r = 679
	s = j
	t = q
	u = d7
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aS == 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	G = r
	v = s
	w = t
	Q = u
	goto l
U:
	r = 678
	s = f
	t = g
	u = bZ
	goto b
bO:
	bR = 0
	bS = m.Env.PyObject_Call(m, F, dt, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	if bS == bR {
		bZ = bR
		goto U
	}
	h = bS
	goto bQ
Q:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	bZ = dw
	goto U
bP:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto Q
	}
	gX = m.G1
	gY = m.G24
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+52899)
	a = m.M
	goto Q
bS:
	aR = 678
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p != 0 {
		goto bX
	}
	r = aR
	s = f
	t = g
	u = 0
	goto b
bY:
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	dJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	dK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dK {
		bW = av
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dK + 1
	bW = av
	goto aC
aB:
	if au < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g3 = m.G1
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, g3+106128, b)
	a = m.M
	bZ = 0
	goto U
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dF == 2 {
		goto bY
	}
	au = dF
	goto aB
b0:
	bU = 0
	dG = 678
	if au < bU {
		r = dG
		s = f
		t = g
		u = bU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	dH = m.G1
	if au == 1 {
		goto b1
	}
	dI = 29040
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, dH+55209, b+16)
	a = m.M
	r = dG
	s = f
	t = g
	u = bU
	goto b
b1:
	dI = 106664
	goto b2
bX:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bX
	ha = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	ak = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == bX {
		dQ = bX
		goto b3
	}
	dP = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dP
	if dP != 0 {
		goto b4
	}
	dQ = 1
b3:
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	dT = 0
	hb = Fn2729(m)
	a = m.M
	if hb != 0 {
		r = aR
		s = f
		t = g
		u = dT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dU = m.G1
	if ak != 0 {
		goto b5
	}
	dV = 29040
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dU+55209, b+32)
	a = m.M
	r = aR
	s = f
	t = g
	u = dT
	goto b
b4:
	hf = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	hg = Fn2728(m, hf, 2)
	a = m.M
	if hg < 0 {
		r = aR
		s = f
		t = g
		u = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		j = ak
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		j = ak
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = ak
	goto R
b5:
	dV = 106664
	goto b6
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		goto aH
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ea + 1
b7:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	al = m.Env.PyObject_VectorcallMethod(m, hk, b+112, int32(-2147483647), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		goto aI
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ee
	if al == 0 {
		r = 680
		s = Y
		t = q
		u = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if k == eh {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto W
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if o == 0 {
		l = Y
		n = al
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		l = Y
		n = al
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en == 0 {
		fc = Y
		fd = al
		goto az
	}
	l = Y
	n = al
	goto c
bp:
	if v == 0 {
		goto X
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eR {
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eS
	if eS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	hx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[32])))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eT {
		ax = b4
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eT + 1
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[32])))
	ax = hz
b8:
	if w == 0 {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aW == 0 {
		goto Z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto Z
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aX == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aY == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	if aZ == e5 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ad
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if o == 0 {
		l = aw
		n = ax
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fa {
		l = aw
		n = ax
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fb
	if fb != 0 {
		l = aw
		n = ax
		goto c
	}
	fc = aw
	fd = ax
	goto az
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if -1 < hp {
		goto n
	}
	if -1 < eA {
		goto n
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if hq&1073741824 == 0 {
		goto n
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if hr&64 == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if b0 == 0 {
		goto b9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if eB < 1 {
		S = G
		goto m
	}
	b1 = b0 + 16
	eC = eB
ca:
	hs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hs == R {
		goto J
	}
	eD = eC + -1
	if eD == 0 {
		S = G
		goto m
	}
	b1 = b1 + 4
	eC = eD
	goto ca
n:
	hu = m.Env.PyErr_GivenExceptionMatches(m, Z, R)
	a = m.M
	b3 = hu
	goto ao
b9:
	b2 = Z
cb:
	if b2 == 0 {
		goto cc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if eE != R {
		b2 = eE
		goto cb
	}
	goto J
cc:
	ht = m.G23
	b3 = base.B2i32(R == ht)
	goto ao
P:
	goto bu
bM:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fi = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, hG, b+112, int32(-2147483646), fi)
	a = m.M
	if a2 == fi {
		goto P
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto f
ay:
	hE = m.Env.PyList_Append(m, c, A)
	a = m.M
	if hE < 0 {
		goto P
	}
	goto f
	goto f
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
	c5 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[34])))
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
	m.Env.PyErr_SetString(m, jS, jQ+102016)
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
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[34]))) = l0
	bT = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[35]))) = bT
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
	da = m.Env.PyImport_AddModuleRef(m, c9+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36]))) = da
	if da == 0 {
		bQ = af
		goto j
	}
	db = m.G1
	dc = m.Env.PyImport_AddModuleRef(m, db+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[37]))) = dc
	if dc == 0 {
		bQ = af
		goto j
	}
	dd = 0
	ck = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34])))
	jU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[36])))
	jV = m.Env.PyObject_SetAttrString(m, jT, ck+87812, jU)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm + 25142
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm + 57452
	df = b + 80
	jX = m.Env.PyOS_snprintf(m, df, int32(200), cm+78831, b+de)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[34])))
	if jJ == 0 {
		goto bs
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[35])))
	if bS^1|base.B2i32(px == 0) != 0 {
		cj = jJ
		goto bt
	}
	c3 = m.G1
	Fn6104(m, c3+25137, bR, c3+2023)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[34])))
	if jK == 0 {
		goto f
	}
	cj = jK
bt:
	py = m.G1
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[34]))) = 0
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
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[38]))) = dg
	if dg == cp {
		B = cp
		C = af
		goto d
	}
	cq = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+106664, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[39]))) = di
	if di == cq {
		B = cq
		C = af
		goto d
	}
	cr = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+106664, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[40]))) = dk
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
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+377504+ct))))
	aS = dm
	bU = j1 | 65280
	ay = ct + 1
bx:
	if bU&1 == 0 {
		goto by
	}
	j2 = m.G1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(j2+377504+ay))))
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
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(j7+377184+bY))))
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
	dp = j4 + 377504 + ay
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
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+377504+ay+2))))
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
	m.Env.PyErr_SetString(m, pu, ps+77335)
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
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[41]))) = dx
	if dx == 0 {
		goto l
	}
	kc = m.G1
	dy = 11
	dz = m.Env.PyBytes_FromStringAndSize(m, b1+dy, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[42]))) = dz
	if dz == 0 {
		goto l
	}
	kd = m.G1
	dA = m.Env.PyBytes_FromStringAndSize(m, b1+22, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[43]))) = dA
	if dA == 0 {
		goto l
	}
	ke = m.G1
	dB = m.Env.PyBytes_FromStringAndSize(m, b1+61, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[44]))) = dB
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
	kg = *(*int32)(unsafe.Add(a, uint32(kf+956772+cB)))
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
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[45]))) = dG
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
	bn = m.Env.PyUnicode_FromStringAndSize(m, kj+94613, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[46]))) = dK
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
	dQ = Fn6089(m, 0, dP+796944, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[47]))) = dQ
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
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[47])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[48])))
	if kt == 0 {
		goto K
	}
	dV = 0
	cC = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[34])))
	kv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[49])))
	kw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(ka+956772+bY+112))) = b0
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
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[46]))) = dN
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
	kz = m.Env.PyDict_GetItemString(m, cD, ky+25142)
	a = m.M
	if kz != 0 {
		goto bO
	}
	dW = 0
	dX = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[34])))
	kB = m.Env.PyDict_SetItemString(m, cD, dX+25142, kA)
	a = m.M
	if kB < dW {
		aR = dW
		goto h
	}
bO:
	N = m.G1
	cE = m.G9
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53]))) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54]))) = N + 957200
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[55]))) = N + 957156
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56]))) = N + 957144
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
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[57])))
	az = Fn6093(m, kG, b2, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az == b2 {
		aR = b2
		goto h
	}
	d1 = 0
	d2 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[35])))
	kI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[57])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[61])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[59])))
	aT = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	aU = Fn6094(m, o, d7)
	a = m.M
	if aU == 0 {
		d = aT
		c = o
		e = 0
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[35])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[35])))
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
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[35])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kX
	eh = 1
	kY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[63])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[62])))
	aX = Fn6094(m, ag, ej)
	a = m.M
	if aX == 0 {
		d = ei
		c = ag
		e = 0
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[35])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	ep = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[65])))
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
	er = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[64])))
	aY = Fn6094(m, ah, er)
	a = m.M
	if aY == 0 {
		d = eq
		c = ah
		e = 0
		goto a
	}
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[35])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k9
	ex = 1
	la = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[67])))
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
	ez = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[66])))
	aZ = Fn6094(m, ai, ez)
	a = m.M
	if aZ == 0 {
		d = ey
		c = ai
		e = 0
		goto a
	}
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[35])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lf
	eF = 1
	lg = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[67])))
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
	eH = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[68])))
	a0 = Fn6094(m, aj, eH)
	a = m.M
	if a0 == 0 {
		d = eG
		c = aj
		e = 0
		goto a
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[35])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ll
	eN = 1
	lm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[67])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[69])))
	a1 = Fn6094(m, ak, eP)
	a = m.M
	if a1 == 0 {
		d = eO
		c = ak
		e = 0
		goto a
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[35])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lr
	eV = 1
	ls = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[67])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[70])))
	a2 = Fn6094(m, al, eX)
	a = m.M
	if a2 == 0 {
		d = eW
		c = al
		e = 0
		goto a
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[35])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lx
	e3 = 1
	ly = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[67])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[71])))
	a3 = Fn6094(m, am, e5)
	a = m.M
	if a3 == 0 {
		d = e4
		c = am
		e = 0
		goto a
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[35])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lD
	fb = 1
	lE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[67])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[72])))
	a4 = Fn6094(m, an, fd)
	a = m.M
	if a4 == 0 {
		d = fc
		c = an
		e = 0
		goto a
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[35])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lJ
	fj = 1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[67])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[73])))
	a5 = Fn6094(m, ao, fl)
	a = m.M
	if a5 == 0 {
		d = fk
		c = ao
		e = 0
		goto a
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[35])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lP
	cG = 1
	lQ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[75])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[74])))
	a6 = Fn6094(m, ap, fs)
	a = m.M
	if a6 == 0 {
		d = fr
		c = ap
		e = 0
		goto a
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[35])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[59])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[76])))
	lX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[77])))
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
	lZ = m.Env.PyDict_SetItemString(m, I, lY+88144, l)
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[78])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[79])))
	l6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[58])))
	l7 = m.Env.PyDict_SetItem(m, y, l5, l6)
	a = m.M
	if l7 < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fJ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[78])))
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[80])))
	ma = m.Env.PyDict_SetItem(m, y, l8, l9)
	a = m.M
	if ma < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[81])))
	mc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	md = m.Env.PyDict_SetItem(m, y, mb, mc)
	a = m.M
	if md < 0 {
		d = aq
		c = k
		e = p
		goto a
	}
	bq = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	mf = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[77])))
	mg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
	mh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	J = Fn6099(m, bq+796880, me, mf, mg, mh)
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
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[85])))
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[76])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[35])))
	ms = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[76])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[59])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[86])))
	mw = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[77])))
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
	my = m.Env.PyDict_SetItemString(m, u, mx+88144, n)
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
	mz = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[87])))
	mA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[88])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[89])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[88])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[90])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[91])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[79])))
	mP = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[58])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[91])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[88])))
	mT = m.Env.PyDict_SetItem(m, A, mR, mS)
	a = m.M
	if mT < gr {
		d = a9
		c = q
		e = gr
		goto a
	}
	gt = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[81])))
	mV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[92])))
	mW = m.Env.PyDict_SetItem(m, A, mU, mV)
	a = m.M
	if !(0 <= mW) {
		d = a9
		c = q
		e = 0
		goto a
	}
	bs = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[93])))
	mY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[77])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[35])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[94])))
	K = Fn6099(m, bs+796896, mX, mY, mZ, m0)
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
	gA = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[85])))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[86])))
	aC = Fn6100(m, aB, m8, P, u)
	a = m.M
	if aC == 0 {
		goto x
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gF = 0
	gG = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[35])))
	nb = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[86])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[60])))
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
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[76])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[60])))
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
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[86])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[57])))
	as = Fn6095(m, ni)
	a = m.M
	if as == 0 {
		ha = 0
		goto aI
	}
	nj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[95])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[96])))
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
	np = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[35])))
	nq = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[96])))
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
	Fn6104(m, b6+25142, 28, b6+2023)
	a = m.M
	Fn6105(m, bt, b+68, b+60, b+64)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[35])))
	nz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[96])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[69])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[97])))
	ol = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	om = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[98])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[57])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[35])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[99])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[95])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[99])))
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
	Fn6104(m, b8+25142, 34, b8+2023)
	a = m.M
	Fn6105(m, bA, b+64, b+68, b+72)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[35])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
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
	oo = m.Env.PyDict_SetItemString(m, i, on+88144, r)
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
	op = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[100])))
	oq = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[58])))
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
	os = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[81])))
	ot = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[92])))
	ou = m.Env.PyDict_SetItem(m, R, os, ot)
	a = m.M
	if ou < cT {
		v = cT
		w = bH
		x = i
		goto c
	}
	bI = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	ow = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[77])))
	ox = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	oy = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[102])))
	S = Fn6099(m, bI+796912, ov, ow, ox, oy)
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
	hP = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[103])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[97])))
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[74])))
	aL = Fn6095(m, oJ)
	a = m.M
	if aL == 0 {
		i3 = ca
		goto a0
	}
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[62])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = oN
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[105])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[35])))
	oP = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[97])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[69])))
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
	io = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[106])))
	oT = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[77])))
	oU = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[107])))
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
	oW = m.Env.PyDict_SetItemString(m, L, oV+88144, s)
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
	oX = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[100])))
	oY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[58])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[81])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[92])))
	o2 = m.Env.PyDict_SetItem(m, T, o0, o1)
	a = m.M
	if o2 < cX {
		v = cX
		w = bL
		x = j
		goto c
	}
	bM = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[108])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[77])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[35])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[109])))
	U = Fn6099(m, bM+796928, o3, o4, o5, o6)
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
	iv = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[103])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[106])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[74])))
	aP = Fn6095(m, ph)
	a = m.M
	if aP == 0 {
		v = bO
		w = cc
		x = j
		goto c
	}
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[62])))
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
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pl
	aQ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[105])))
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
	pm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[35])))
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[106])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[35])))
	pq = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[111])))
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
	m.Env.PyErr_SetString(m, pC, pA+25137)
	a = m.M
	goto f
bu:
	jN = 0
	goto bv
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var en, nz, b, nA, du, nB, nC, fG, eo, nD, nE, R, fH, fI, fJ, aZ int32
	var fK, nF, nG, fL, fM, fN, fO, fP, fQ, dv, aD, nH, fR, fS, a0, nI int32
	var ep, dw, dx, dy, fT, dz, l, b0, fU, aE, fV, f, s, C, k, j int32
	var h, e, i, p, g, d, nJ, nK, fW, nL, eq, fX, er, fY, fZ, es int32
	var et, f0, f1, nM, nN, nO, eu, f2, f3, nP, b1, nQ, nR, nS, nT, f4 int32
	var f5, f6, nU, nV, nW, ak, f7, al, f8, am, f9, ga, gb, gc, gd, ge int32
	var gf, gg, nX, ev, nY, b2, gh, gi, nZ, n0, n1, gj, n2, b3, n3, n4 int32
	var n5, n6, n7, gk, n8, gl, gm, n9, oa, ob, oc, ar, gn, as, gp, at int32
	var gq, od, oe, of, aF, og, gr, oh, gs, oi, oj, dA, ok, ew, gt, gu int32
	var ol, b4, gv, gw, gx, om, on, gy, aG, oo, gz, op, gA, oq, or, b5 int32
	var os, ex, gB, gC, gD, ey, gE, ot, bu, gF, gG, ez, gH, gI, gJ, gK int32
	var ou, dB, gL, eA, gM, dC, gN, gO, eB, gP, gQ, gR, ov, au, ow, gS int32
	var ox, gT, oy, oz, dD, gU, gV, a1, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, a2, a3, a4, c, av, g6, g7, g8, oA, eC, oB, b6, g9, ha int32
	var oC, oD, oE, hb, a5, hc, hd, he, hf, hg, hh, oF, hi, oG, hj, oH int32
	var oI, n, bv, hk, hl, hm, hn, oJ, eD, oK, b7, ho, hp, oL, oM, oN int32
	var hq, a6, hr, hs, ht, hu, oO, eE, oP, b8, hv, hw, oQ, oR, oS, hx int32
	var aw, oT, oU, eF, eG, hy, hz, hA, hB, b9, hC, bw, hD, hE, A, hF int32
	var hG, hH, hI, dE, hJ, hK, hL, hM, oV, eH, oW, ca, hN, hO, oX, oY int32
	var oZ, hP, a7, hQ, o0, eI, o1, cb, hR, hS, o2, o3, o4, hT, bx, o5 int32
	var o6, ax, hU, hV, hW, hX, hY, hZ, h0, h1, h2, o7, eJ, o8, cc, h3 int32
	var h4, o9, pa, pb, h5, a8, pc, h6, h7, h8, pd, pe, B, h9, ia, ib int32
	var ic, pf, pg, id, ie, dF, ig, ph, ih, eK, ii, ij, cd, pi, pj, pk int32
	var pl, eL, ik, il, pm, pn, po, dG, im, eM, in, eN, io, ip, ce, cf int32
	var iq, ir, S, is, it, pp, eO, aH, cg, iu, pq, pr, iv, iw, ix, iy int32
	var iz, aI, aJ, iA, iB, iC, iD, iE, ps, eP, pt, ch, iF, iG, pu, pv int32
	var pw, iH, ao, iI, px, eQ, py, ci, iJ, iK, pz, pA, pB, iL, by, pC int32
	var pD, eR, eS, iM, iN, iO, iP, iQ, bz, cj, iR, iS, dH, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, pE, pF, x, i5, i6, i7, pG int32
	var pH, i8, i9, dI, ja, pI, jb, eT, jc, jd, ck, pJ, pK, pL, pM, je int32
	var jf, jg, pN, pO, pP, dJ, jh, eU, ji, eV, jj, jk, cl, cm, jl, jm int32
	var T, jn, jo, pQ, eW, aK, cn, pR, pS, jp, jq, jr, js, jt, aL, aM int32
	var ju, jv, jw, jx, pT, jy, pU, jz, pV, pW, y, jA, pX, pY, pZ, p0 int32
	var jB, jC, jD, jE, jF, p1, jG, p2, jH, jI, jJ, p3, p4, z, jK, jL int32
	var p5, jM, p6, p7, jN, jO, dK, jP, p8, jQ, eX, jR, jS, co, p9, qa int32
	var qb, qc, jT, qd, jU, jV, qe, qf, qg, jW, qh, dL, jX, eY, jY, eZ int32
	var jZ, j0, cp, cq, j1, j2, qi, U, j3, j4, qj, e0, aN, cr, qk, ql int32
	var qm, j5, j6, j7, j8, j9, a9, ba, ka, kb, kc, kd, ke, qn, kf, qo int32
	var kg, kh, ki, kj, kk, kl, km, kn, qp, qq, ko, kp, qr, qs, qt, qu int32
	var kq, bb, kr, ks, aO, kt, ku, e1, e2, e3, e4, e5, e6, e7, kv, kw int32
	var kx, e8, ky, qv, kz, kA, qw, qx, qy, cs, ct, u, v, w, t, q int32
	var o, r, kB, qz, e9, qA, cu, kC, kD, qB, qC, qD, kE, ay, qE, kF int32
	var qF, kG, qG, qH, bc, kH, kI, fa, kJ, kK, kL, qI, kM, qJ, dM, kN int32
	var kO, kP, qK, fb, qL, cv, kQ, kR, qM, qN, qO, kS, az, qP, kT, qQ int32
	var kU, qR, qS, bd, kV, kW, kX, kY, kZ, k0, k1, qT, k2, qU, dN, k3 int32
	var k4, k5, bA, qV, qW, ap, k6, k7, k8, k9, la, qX, qY, qZ, q0, lb int32
	var lc, ld, le, lf, be, lg, lh, li, lj, lk, bB, q1, q2, aq, ll, lm int32
	var ln, lo, lp, q3, q4, q5, q6, lq, lr, fc, fd, fe, ls, lt, lu, bf int32
	var lv, lw, lx, ly, lz, lA, lB, lC, bC, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var ff, lD, lE, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var lF, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var lG, lH, lI, lJ, lK, lL, lM, lN, q7, lO, lP, q8, q9, ra, fg, fh int32
	var lQ, dY, lR, bS, bT, bU, bV, bW, dZ, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, aA, fi, rb, l3, l4, fj, l5, cJ, l6, fk, l7, fl, aB, aC int32
	var l8, rc, fm, rd, cK, l9, ma, re, rf, rg, mb, an, mc, rh, fn, ri int32
	var cL, md, me, rj, rk, rl, mf, bX, rm, rn, cM, cN, mg, mh, fo, fp int32
	var mi, mj, bg, d0, aP, d1, mk, d2, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, d3, mu, mv, mw, mx, my, mz, bY, d4, d5, ro, rp, d6, mA, mB int32
	var mC, mD, mE, mF, d7, fq, fr, mG, d8, mH, mI, mJ, mK, mL, mM, d9 int32
	var mN, mO, mP, ea, mQ, mR, mS, eb, mT, mU, mV, mW, mX, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, m6, m7, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, m8 int32
	var m9, ec, ed, ee, ef, eg, eh, ei, ej, bh, bi, ek, el, em, na, nb int32
	var nc, nd, bj, bk, bl, bm, bn, bZ, bo, bp, bq, br, bs, bt, ne, fF int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, nf, ng, aQ, aR int32
	var ds, dt, aS, aT, aU, aV, aW, aX, aY, nh, ni, nj, nk, nl, nm, nn int32
	var no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = nT, nW, n6, ob, pl, po, pM, pP, qc, qg, qt, qy, ra, rp
	en = 0
	nz = m.G0
	b = nz - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = en
	nA = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < du {
		goto aC
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = du + 1
	if du == 1073741823 {
		goto aC
	}
	nC = m.G5
	*(*int32)(unsafe.Add(a, uint32(nC))) = du + 2
aC:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
ch:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eo
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	R = m.Env.PyObject_VectorcallMethod(m, nE, b+208, int32(-2147483647), eo)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aD:
	fJ = m.G5
	if R != 0 {
		goto ci
	}
	aZ = 0
	bj = aZ
	bk = aZ
	bl = b
	bm = eo
	bn = fJ
	bZ = 3328
	bo = fJ
	bp = aZ
	bq = aZ
	br = aZ
	bs = aZ
	bt = aZ
g:
	ne = m.G1
	Fn6255(m, ne+143, bZ, ne+2714)
	a = m.M
	fF = 0
	if bn == fF {
		aQ = bj
		aR = bk
		ds = bl
		dt = fF
		aS = bm
		aT = bo
		aU = bp
		aV = bq
		aW = br
		aX = bs
		aY = bt
		goto j
	}
	dg = bj
	dh = bk
	di = bl
	dj = fF
	dk = bm
	dl = bn
	dm = bo
	dn = bp
	do = bq
	dp = br
	dq = bs
	dr = bt
aE:
	nf = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nf {
		aQ = dg
		aR = dh
		ds = di
		dt = dj
		aS = dk
		aT = dm
		aU = dn
		aV = do
		aW = dp
		aX = dq
		aY = dr
		goto j
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ng
	if ng != 0 {
		aQ = dg
		aR = dh
		ds = di
		dt = dj
		aS = dk
		aT = dm
		aU = dn
		aV = do
		aW = dp
		aX = dq
		aY = dr
		goto j
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	aQ = dg
	aR = dh
	ds = di
	dt = dj
	aS = dk
	aT = dm
	aU = dn
	aV = do
	aW = dp
	aX = dq
	aY = dr
j:
	if aT == 0 {
		goto s
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nh {
		goto s
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ni
	if ni != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aS == 0 {
		goto t
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nj {
		goto t
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nk
	if nk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nl {
		goto u
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nm
	if nm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nn {
		goto v
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = no
	if no != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	np = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < np {
		goto w
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nq
	if nq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	if aW == 0 {
		goto x
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nr {
		goto x
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ns
	if ns != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	if aX == 0 {
		goto y
	}
	nt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nt {
		goto y
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nu
	if nu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
y:
	if aY == 0 {
		goto z
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nv {
		goto z
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nw
	if nw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if aR == 0 {
		goto A
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nx {
		goto A
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ny
	if ny != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	m.G0 = ds + 240
	return dt
ci:
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nF = m.G11
	if fK == nF {
		goto cj
	}
	nG = m.G13
	if fK != nG {
		goto ck
	}
cj:
	fL = *(*int32)(unsafe.Add(a, uint32(R)))
	if fL <= 1073741823 {
		goto cl
	}
	dz = 0
	l = R
	b0 = 0
B:
	fU = b + 208 | 4
	aE = 0
	fV = m.G5
	f = fV
	s = aE
	C = dz
	k = aE
	j = aE
	h = aE
	e = aE
	i = aE
	p = aE
	g = aE
	d = fV
c:
	if b0 != 0 {
		goto cm
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nK = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if nJ != nK {
		goto cn
	}
	if fW <= C {
		goto k
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(nL+C<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(eq)))
	if fX < 1073741824 {
		fZ = fX
		es = eq
		goto aF
	}
	et = eq
aG:
	c = et
	av = C + 1
co:
	if s == 0 {
		goto C
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto C
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g7
	if g7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	g8 = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[113])))
	eC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[114])))
	oB = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, oA, eC, oB)
	a = m.M
	if b6 == 0 {
		goto cp
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		a5 = b6
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g9 + 1
	a5 = b6
aH:
	hc = m.Env.PyObject_IsInstance(m, c, a5)
	a = m.M
	if hc != -1 {
		goto cq
	}
	D = a5
	E = c
	F = f
	G = 3330
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = p
	Q = g
a:
	ff = 0
	lD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < lD {
		cw = E
		cx = F
		cy = G
		cz = H
		cA = I
		cB = J
		cC = K
		cD = L
		cE = N
		cF = O
		cG = P
		cH = Q
		cI = ff
		goto l
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lE
	if lE != 0 {
		cw = E
		cx = F
		cy = G
		cz = H
		cA = I
		cB = J
		cC = K
		cD = L
		cE = N
		cF = O
		cG = P
		cH = Q
		cI = ff
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cw = E
	cx = F
	cy = G
	cz = H
	cA = I
	cB = J
	cC = K
	cD = L
	cE = N
	cF = O
	cG = P
	cH = Q
	cI = ff
l:
	lF = 0
	bD = cw
	bE = cx
	bF = cy
	bG = cz
	bH = cD
	bI = cE
	bJ = cF
	bK = cG
	bL = cH
	bM = lF
	bN = lF
	bO = cI
	bP = cC
	bQ = cB
	bR = cA
m:
	if bI == 0 {
		cO = bD
		cP = bE
		cQ = bF
		cR = bG
		cS = bH
		cT = bJ
		cU = bK
		cV = bL
		cW = bM
		cX = bN
		cY = bO
		cZ = bP
		c0 = bQ
		c1 = bR
		goto D
	}
	V = bD
	W = bE
	X = bF
	Y = bG
	Z = bH
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
	ae = bM
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	aj = bR
b:
	m6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m6 {
		cO = V
		cP = W
		cQ = X
		cR = Y
		cS = Z
		cT = ab
		cU = ac
		cV = ad
		cW = ae
		cX = af
		cY = ag
		cZ = ah
		c0 = ai
		c1 = aj
		goto D
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m7
	if m7 != 0 {
		cO = V
		cP = W
		cQ = X
		cR = Y
		cS = Z
		cT = ab
		cU = ac
		cV = ad
		cW = ae
		cX = af
		cY = ag
		cZ = ah
		c0 = ai
		c1 = aj
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cO = V
	cP = W
	cQ = X
	cR = Y
	cS = Z
	cT = ab
	cU = ac
	cV = ad
	cW = ae
	cX = af
	cY = ag
	cZ = ah
	c0 = ai
	c1 = aj
D:
	if cY == 0 {
		ec = cO
		ed = cP
		ee = cQ
		ef = cR
		eg = cS
		eh = cT
		ei = cU
		ej = cV
		bh = cW
		bi = cX
		ek = cZ
		el = c0
		em = c1
		goto E
	}
	c2 = cO
	c3 = cP
	c4 = cQ
	c5 = cR
	c6 = cS
	c7 = cT
	c8 = cU
	c9 = cV
	da = cW
	db = cX
	dc = cY
	dd = cZ
	de = c0
	df = c1
aI:
	m8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < m8 {
		ec = c2
		ed = c3
		ee = c4
		ef = c5
		eg = c6
		eh = c7
		ei = c8
		ej = c9
		bh = da
		bi = db
		ek = dd
		el = de
		em = df
		goto E
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = m9
	if m9 != 0 {
		ec = c2
		ed = c3
		ee = c4
		ef = c5
		eg = c6
		eh = c7
		ei = c8
		ej = c9
		bh = da
		bi = db
		ek = dd
		el = de
		em = df
		goto E
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	ec = c2
	ed = c3
	ee = c4
	ef = c5
	eg = c6
	eh = c7
	ei = c8
	ej = c9
	bh = da
	bi = db
	ek = dd
	el = de
	em = df
E:
	if bh == 0 {
		goto F
	}
	na = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < na {
		goto F
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nb
	if nb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	if bi == 0 {
		goto G
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nc {
		goto G
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nd
	if nd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	bj = ei
	bk = ej
	bl = b
	bm = ec
	bn = ed
	bZ = ee
	bo = ef
	bp = eh
	bq = em
	br = el
	bs = ek
	bt = eg
	goto g
aJ:
	fE = 0
	V = c
	W = f
	X = 3330
	Y = d
	Z = e
	aa = l
	ab = i
	ac = p
	ad = g
	ae = fE
	af = fE
	ag = fE
	ah = h
	ai = j
	aj = k
	goto b
H:
	V = c
	W = f
	X = fy
	Y = d
	Z = fz
	aa = l
	ab = i
	ac = c
	ad = fA
	ae = fB
	af = fC
	ag = fD
	ah = h
	ai = j
	aj = n
	goto b
I:
	fy = fv
	fz = e
	fA = g
	fB = fw
	fC = fx
	fD = 0
	goto H
J:
	fv = ft
	fw = 0
	fx = fu
	goto I
aK:
	ft = 3333
	fu = bv
	goto J
K:
	ft = 3334
	fu = fs
	goto J
aL:
	V = c
	W = f
	X = m3
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = m4
	af = dE
	ag = m5
	ah = h
	ai = A
	aj = n
	goto b
aM:
	m3 = m1
	m4 = m2
	m5 = 0
	goto aL
aN:
	m1 = 3336
	m2 = A
	goto aM
aO:
	m3 = 3336
	m4 = A
	m5 = a7
	goto aL
aP:
	V = c
	W = f
	X = mY
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = mZ
	af = m0
	ag = 0
	ah = ax
	ai = A
	aj = n
	goto b
aQ:
	mY = mW
	mZ = 0
	m0 = mX
	goto aP
aR:
	mW = 3338
	mX = dE
	goto aQ
L:
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dZ
	if bS == dZ {
		goto M
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lS {
		goto M
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lT
	if lT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
M:
	if bT == 0 {
		goto N
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lU {
		goto N
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lV
	if lV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	if bV == 0 {
		goto O
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lW {
		goto O
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lX
	if lX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
O:
	if bU == 0 {
		goto P
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lY {
		goto P
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lZ
	if lZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
P:
	l2 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = fi
	if aA == fi {
		goto cr
	}
	rb = m.G5
	if aA != rb {
		goto cs
	}
cr:
	if aA == 0 {
		goto Q
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l3 {
		goto Q
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l4
	if l4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	l7 = 0
	fl = fi
	aB = l7
	aC = l7
ct:
	Fn6697(m, bW, b+236, b+232, b+228)
	a = m.M
	l8 = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[113])))
	fm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[115])))
	rd = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, rc, fm, rd)
	a = m.M
	if cK == 0 {
		goto cu
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l9 {
		an = cK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = l9 + 1
	an = cK
aS:
	mc = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[113])))
	fn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[116])))
	ri = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, rh, fn, ri)
	a = m.M
	if cL == 0 {
		goto cv
	}
	md = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < md {
		bX = cL
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = md + 1
	bX = cL
aT:
	rm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rn = m.G32
	if rm == rn {
		goto cw
	}
	bg = an
	d0 = -2147483645
	aP = 0
	d1 = fU
R:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aP
	mk = 0
	d2 = Fn6235(m, bg, d1, d0, mk)
	a = m.M
	if aP == mk {
		goto S
	}
	ml = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ml {
		goto S
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mm
	if mm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	mn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < mn {
		goto aU
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = mo
	if mo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aU:
	mp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mp {
		goto aV
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mq
	if mq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aV:
	if d2 == 0 {
		goto T
	}
	mr = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mr {
		goto aW
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = ms
	if ms != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aW:
	mt = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	d3 = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = fl
	if d3 == 0 {
		goto U
	}
	mu = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mu {
		goto U
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = mv
	if mv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
U:
	if aC == 0 {
		goto V
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mw {
		goto V
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mx
	if mx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	if aB == 0 {
		goto W
	}
	my = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < my {
		goto W
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz
	if mz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if d5 == 0 {
		goto aX
	}
	ro = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	if ro == bY {
		goto aX
	}
	rp = m.Env.PyException_SetTraceback(m, d5, bY)
	a = m.M
aX:
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	*(*int32)(unsafe.Add(a, uint32(bW)+88)) = d5
	if d6 == 0 {
		goto X
	}
	mA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mA {
		goto X
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mB
	if mB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
X:
	if d4 == 0 {
		goto Y
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mC {
		goto Y
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = mD
	if mD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Y:
	if bY == 0 {
		goto Z
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mE {
		goto Z
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mF
	if mF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Z:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d7
	mW = 3340
	mX = d7
	goto aQ
n:
	lR = 0
	bS = B
	bT = lR
	bU = dY
	bV = lR
	goto L
aa:
	lQ = 0
	bS = lQ
	bT = lQ
	bU = fg
	bV = fh
	goto L
aY:
	lL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lL {
		goto aZ
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lM
	if lM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	lN = 0
	q7 = Fn6738(m)
	a = m.M
	if q7 != 0 {
		fg = aH
		fh = lN
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lK
	lO = m.G1
	if aH != 0 {
		goto cx
	}
	lP = 29040
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lO + lP
	q8 = m.G34
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_Format(m, q9, lO+55209, b+128)
	a = m.M
	fg = aH
	fh = lN
	goto aa
a0:
	V = c
	W = f
	X = lH
	Y = d
	Z = aJ
	aa = l
	ab = i
	ac = c
	ad = aI
	ae = lI
	af = lJ
	ag = 0
	ah = ax
	ai = A
	aj = n
	goto b
ab:
	lG = 0
	lH = 3342
	lI = lG
	lJ = lG
	goto a0
a1:
	lH = 3344
	lI = 0
	lJ = ao
	goto a0
a2:
	if 1073741823 < ep {
		dz = dw
		l = dx
		b0 = dy
		goto B
	}
	fT = ep + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fT
	if fT != 0 {
		dz = dw
		l = dx
		b0 = dy
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dz = dw
	l = dx
	b0 = dy
	goto B
ck:
	fO = 3328
	fP = 0
	fQ = m.G5
	dv = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if dv != 0 {
		goto cz
	}
	aD = 0
	D = R
	E = fP
	F = fQ
	G = fO
	H = fQ
	I = aD
	J = aD
	K = aD
	L = aD
	N = aD
	O = aD
	P = aD
	Q = aD
	goto a
cl:
	fM = fL + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = fM
	fN = 0
	ep = fM
	dw = fN
	dx = R
	dy = fN
	goto a2
cz:
	nH = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nH)+112))
	fS = m.G5
	if fR == 0 {
		a0 = 0
		D = R
		E = fP
		F = fS
		G = fO
		H = fS
		I = a0
		J = a0
		K = a0
		L = a0
		N = dv
		O = a0
		P = a0
		Q = a0
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(R)))
	ep = nI
	dw = -1
	dx = dv
	dy = fR
	goto a2
o:
	bD = c
	bE = f
	bF = dO
	bG = d
	bH = dS
	bI = l
	bJ = dT
	bK = dU
	bL = dV
	bM = dW
	bN = 0
	bO = dX
	bP = dR
	bQ = dQ
	bR = dP
	goto m
e:
	cw = c
	cx = f
	cy = bC
	cz = d
	cA = u
	cB = v
	cC = w
	cD = t
	cE = l
	cF = r
	cG = q
	cH = o
	cI = 0
	goto l
cA:
	bC = 3355
	goto e
k:
	f2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	nP = m.G5
	if f == nP {
		goto cB
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1 == 3 {
		goto cC
	}
	if b1 < 4 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	nQ = m.G1
	nR = m.G34
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+106128, b+176)
	a = m.M
	a2 = f
	a3 = 3366
	a4 = d
f:
	bj = p
	bk = g
	bl = b
	bm = s
	bn = a2
	bZ = a3
	bo = a4
	bp = i
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cm:
	f0 = m.T0[b0].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if f0 != 0 {
		c = f0
		av = C
		goto co
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto k
	}
	nM = m.G15
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = Fn6292(m, f1, nN)
	a = m.M
	if nO != 0 {
		goto cE
	}
	eu = 0
	V = s
	W = f
	X = 3328
	Y = d
	Z = e
	aa = l
	ab = i
	ac = p
	ad = g
	ae = eu
	af = eu
	ag = eu
	ah = h
	ai = j
	aj = k
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(es))) = fZ + 1
	et = es
	goto aG
cn:
	if fW <= C {
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(l+16+C<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < fY {
		et = er
		goto aG
	}
	fZ = fY
	es = er
	goto aF
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
cF:
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = dD
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = g3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = ak
	g4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = g4 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = al
	g5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g5 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = g5 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(a1)+28)) = am
	if f != 0 {
		dg = am
		dh = ak
		di = b
		dj = a1
		dk = s
		dl = f
		dm = d
		dn = al
		do = k
		dp = j
		dq = h
		dr = e
		goto aE
	}
	aQ = am
	aR = ak
	ds = b
	dt = a1
	aS = s
	aT = d
	aU = al
	aV = k
	aW = j
	aX = h
	aY = e
	goto j
a4:
	g2 = 0
	c2 = s
	c3 = gY
	c4 = gZ
	c5 = d
	c6 = e
	c7 = g0
	c8 = gW
	c9 = gX
	da = g2
	db = g2
	dc = g1
	dd = h
	de = j
	df = k
	goto aI
ac:
	ow = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[117])))
	ox = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if gT == 0 {
		goto cJ
	}
	oy = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, au, gS)
	a = m.M
	dD = oy
cK:
	if dD != 0 {
		goto cL
	}
	D = au
	E = s
	F = f
	G = 3367
	H = d
	I = k
	J = j
	K = h
	L = e
	N = 0
	O = al
	P = am
	Q = ak
	goto a
cB:
	n2 = m.G5
	if d == n2 {
		goto cM
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b3 == 3 {
		goto cN
	}
	if b3 < 4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	n3 = m.G1
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+106128, b+144)
	a = m.M
	n7 = m.G5
	a2 = n7
	a3 = 3369
	a4 = d
	goto f
cC:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f7 + 1
cP:
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f8 + 1
cQ:
	am = *(*int32)(unsafe.Add(a, uint32(f)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = f9 + 1
cR:
	if g == 0 {
		goto ad
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ga {
		goto ad
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gb
	if gb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	if i == 0 {
		goto ae
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto ae
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gd
	if gd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if p == 0 {
		goto af
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	gg = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[113])))
	ev = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[118])))
	nY = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nX, ev, nY)
	a = m.M
	if b2 == 0 {
		goto cS
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gh {
		au = b2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gh + 1
	au = b2
	goto ac
cD:
	f4 = 3366
	if b1 < 0 {
		a2 = f
		a3 = f4
		a4 = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	f5 = m.G1
	if b1 == 1 {
		goto cT
	}
	f6 = 29040
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5 + f6
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, f5+55209, b+192)
	a = m.M
	a2 = f
	a3 = f4
	a4 = d
	goto f
cT:
	f6 = 106664
	goto cU
cS:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto a5
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, gi, n0)
	a = m.M
	if n1 != 0 {
		goto cV
	}
	bj = am
	bk = ak
	bl = b
	bm = s
	bn = f
	bZ = 3367
	bo = d
	bp = al
	bq = k
	br = j
	bs = h
	bt = e
	goto g
a5:
	gj = Fn6258(m, ev)
	a = m.M
	if gj != 0 {
		au = gj
		goto ac
	}
	bj = am
	bk = ak
	bl = b
	bm = s
	bn = f
	bZ = 3367
	bo = d
	bp = al
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(eB)+28)) = gP
	ov = m.G5
	dg = gN
	dh = gO
	di = b
	dj = eB
	dk = s
	dl = ov
	dm = gQ
	dn = gR
	do = k
	dp = j
	dq = h
	dr = e
	goto aE
cM:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[118])))
	gy = m.G5
	aG = Fn6228(m, on)
	a = m.M
	if aG != 0 {
		goto cW
	}
	a2 = gy
	a3 = 3371
	a4 = gy
	goto f
cN:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gn {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gn + 1
cX:
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gp + 1
cY:
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gq {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gq + 1
cZ:
	Fn6160(m, g)
	a = m.M
	Fn6160(m, i)
	a = m.M
	Fn6160(m, p)
	a = m.M
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[118])))
	of = m.G5
	aF = Fn6228(m, oe)
	a = m.M
	if aF != 0 {
		goto c0
	}
	bj = at
	bk = ar
	bl = b
	bm = s
	bn = of
	bZ = 3370
	bo = d
	bp = as
	bq = k
	br = j
	bs = h
	bt = e
	goto g
cO:
	gk = 3369
	n8 = m.G5
	if b3 < 0 {
		a2 = n8
		a3 = gk
		a4 = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	gl = m.G1
	if b3 == 1 {
		goto c1
	}
	gm = 29040
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	n9 = m.G34
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, gl+55209, b+160)
	a = m.M
	oc = m.G5
	a2 = oc
	a3 = gk
	a4 = d
	goto f
c1:
	gm = 106664
	goto c2
c0:
	og = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[119])))
	oh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if gs == 0 {
		goto c3
	}
	oi = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, aF, gr)
	a = m.M
	dA = oi
c4:
	ok = m.G5
	if dA != 0 {
		goto c5
	}
	ew = 0
	V = s
	W = ok
	X = 3370
	Y = d
	Z = e
	aa = aF
	ab = as
	ac = at
	ad = ar
	ae = ew
	af = ew
	ag = ew
	ah = h
	ai = j
	aj = k
	goto b
c3:
	oj = m.Env.PyObject_GetAttr(m, aF, gr)
	a = m.M
	dA = oj
	goto c4
c5:
	gt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gt {
		goto a7
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gu
	if gu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	ol = m.G5
	b4 = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b4 == 0 {
		gW = at
		gX = ar
		gY = ol
		gZ = 3370
		g0 = as
		g1 = dA
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = dA
	gv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gv + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = ar
	gw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gw {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gw + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b4)+24)) = as
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gx {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gx + 1
c8:
	gN = at
	gO = ar
	eB = b4
	gP = at
	gQ = d
	gR = as
	goto a6
cW:
	oo = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[120])))
	op = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if gA == 0 {
		goto c9
	}
	oq = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, aG, gz)
	a = m.M
	b5 = oq
da:
	os = m.G5
	if b5 != 0 {
		goto db
	}
	ex = 0
	gG = 3371
	ez = os
	gH = aG
	gI = ex
	gJ = ex
	gK = ex
dc:
	V = s
	W = ez
	X = gG
	Y = ez
	Z = e
	aa = gH
	ab = i
	ac = p
	ad = g
	ae = gI
	af = gJ
	ag = gK
	ah = h
	ai = j
	aj = k
	goto b
c9:
	or = m.Env.PyObject_GetAttr(m, aG, gz)
	a = m.M
	b5 = or
	goto da
dd:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = ey
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = b5
	ou = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(ou)))
	if dB < 1073741824 {
		goto de
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = gL
	dC = gL
a8:
	gN = p
	gO = g
	eB = bu
	gP = dC
	gQ = dC
	gR = i
	goto a6
db:
	gB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a9:
	gD = m.G5
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		gE = 0
		c2 = s
		c3 = gD
		c4 = 3371
		c5 = gD
		c6 = e
		c7 = i
		c8 = p
		c9 = g
		da = gE
		db = gE
		dc = b5
		dd = h
		de = j
		df = k
		goto aI
	}
	ot = m.G5
	bu = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if bu != 0 {
		goto dd
	}
	gF = 0
	gG = 3371
	ez = ot
	gH = ey
	gI = gF
	gJ = gF
	gK = b5
	goto dc
de:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = eA
	*(*int32)(unsafe.Add(a, uint32(eA))) = dB + 1
	if dB == 1073741823 {
		dC = eA
		goto a8
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = dB + 2
	dC = gM
	goto a8
cJ:
	oz = m.Env.PyObject_GetAttr(m, au, gS)
	a = m.M
	dD = oz
	goto cK
cL:
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto ba
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	a1 = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if a1 != 0 {
		goto cF
	}
	gW = am
	gX = ak
	gY = f
	gZ = 3367
	g0 = al
	g1 = dD
	goto a4
cp:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto df
	}
	oC = m.G20
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, ha, oD)
	a = m.M
	if oE == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hb = Fn6258(m, eC)
	a = m.M
	if hb == 0 {
		goto aJ
	}
	a5 = hb
	goto aH
cq:
	hd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bb:
	if hc == 0 {
		goto dg
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
dh:
	if p == 0 {
		goto ag
	}
	hg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hg {
		goto ag
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hh
	if hh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	oF = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[121])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if hj == 0 {
		goto di
	}
	oH = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	n = oH
dj:
	bv = 0
	if n != 0 {
		goto dk
	}
	hk = 0
	V = c
	W = f
	X = 3332
	Y = d
	Z = e
	aa = l
	ab = i
	ac = c
	ad = g
	ae = hk
	af = bv
	ag = hk
	ah = h
	ai = j
	aj = k
	goto b
d:
	kB = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[113])))
	e9 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[118])))
	qA = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, qz, e9, qA)
	a = m.M
	if cu == 0 {
		goto dl
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kC {
		ay = cu
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = kC + 1
	ay = cu
bc:
	qE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[117])))
	qF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kG == 0 {
		goto dm
	}
	qG = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, ay, kF)
	a = m.M
	bc = qG
dn:
	if bc != 0 {
		goto do
	}
	D = ay
	E = c
	F = f
	G = 3355
	H = d
	I = u
	J = v
	K = w
	L = t
	N = l
	O = r
	P = q
	Q = o
	goto a
bd:
	u = n
	v = A
	w = ax
	t = aJ
	q = c
	o = aI
	r = n
	goto d
h:
	D = cs
	E = c
	F = f
	G = ct
	H = d
	I = n
	J = j
	K = h
	L = e
	N = l
	O = i
	P = c
	Q = g
	goto a
be:
	kw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	e8 = 0
	ky = 3349
	qv = Fn6738(m)
	a = m.M
	if qv == e8 {
		goto dp
	}
	fv = ky
	fw = aK
	fx = e8
	goto I
bg:
	u = n
	v = j
	w = h
	t = aM
	q = c
	o = aL
	r = aO
	goto d
ah:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = e1
	v = e2
	w = e3
	t = e4
	q = e5
	o = e6
	r = e7
	goto d
bh:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if kq != 0 {
		goto dq
	}
	if 1073741823 < bb {
		goto bi
	}
	kr = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kr
	if kr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bi:
	ks = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ks {
		aO = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ks + 1
	aO = n
i:
	if i == 0 {
		goto bg
	}
	kt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kt {
		goto bg
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ku
	if ku != 0 {
		u = n
		v = j
		w = h
		t = aM
		q = c
		o = aL
		r = aO
		goto d
	}
	e1 = n
	e2 = j
	e3 = h
	e4 = aM
	e5 = c
	e6 = aL
	e7 = aO
	goto ah
dg:
	p1 = m.G5
	jG = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < jG {
		goto dr
	}
	p2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(p2))) = jG + 1
dr:
	if p == 0 {
		goto ai
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jH {
		goto ai
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jI
	if jI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jJ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jJ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	z = m.Env.PyObject_VectorcallMethod(m, p4, b+208, int32(-2147483646), int32(0))
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jK {
		goto bj
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jL
	if jL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	p5 = m.G5
	if z != 0 {
		goto dt
	}
	cw = c
	cx = f
	cy = 3353
	cz = d
	cA = k
	cB = j
	cC = h
	cD = e
	cE = l
	cF = i
	cG = p5
	cH = g
	cI = 0
	goto l
di:
	oI = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	n = oI
	goto dj
dk:
	if k == 0 {
		goto aj
	}
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hl {
		goto aj
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hm
	if hm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hn = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[113])))
	eD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[123])))
	oK = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, eD, oK)
	a = m.M
	if b7 == 0 {
		goto du
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ho {
		a6 = b7
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ho + 1
	a6 = b7
bk:
	hr = m.Env.PyObject_IsInstance(m, n, a6)
	a = m.M
	if hr != -1 {
		goto dv
	}
	cs = a6
	ct = 3333
	goto h
du:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dw
	}
	oL = m.G20
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, hp, oM)
	a = m.M
	if oN == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hq = Fn6258(m, eD)
	a = m.M
	if hq == 0 {
		goto aK
	}
	a6 = hq
	goto bk
dv:
	hs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hs {
		goto bl
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ht
	if ht != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bl:
	if hr == 0 {
		goto dx
	}
	hu = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[113])))
	eE = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[124])))
	oP = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, oO, eE, oP)
	a = m.M
	if b8 == 0 {
		goto dy
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hv {
		aw = b8
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hv + 1
	aw = b8
bm:
	oT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	oU = m.G32
	if oT == oU {
		goto dz
	}
	b9 = aw
	hC = b + 212
	bw = 0
	hD = -2147483647
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bw
	hE = 0
	A = Fn6235(m, b9, hC, hD, hE)
	a = m.M
	if bw == hE {
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hF {
		goto ak
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hG
	if hG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ak:
	hH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hH {
		goto bn
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hI
	if hI != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bn:
	dE = 0
	if A == dE {
		fs = dE
		goto K
	}
	if j == 0 {
		goto al
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hJ {
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hK
	if hK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hL {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = hL + 1
dB:
	hM = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[113])))
	eH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[116])))
	oW = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, oV, eH, oW)
	a = m.M
	if ca == 0 {
		goto dC
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hN {
		a7 = ca
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hN + 1
	a7 = ca
bo:
	hQ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[113])))
	eI = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[125])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eI, o1)
	a = m.M
	if cb == 0 {
		goto dD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hR {
		bx = cb
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hR + 1
	bx = cb
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a7
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	ax = m.Env.PyObject_VectorcallMethod(m, o6, b+208, int32(-2147483645), int32(0))
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto bq
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bq:
	hW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hW {
		goto br
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hX
	if hX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
br:
	hY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hY {
		goto bs
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hZ
	if hZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bs:
	if ax != 0 {
		goto dE
	}
	m1 = 3335
	m2 = 0
	goto aM
dx:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i4 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	x = m.Env.PyObject_VectorcallMethod(m, pF, b+208, int32(-2147483646), int32(0))
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto bt
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i6
	if i6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	if x != 0 {
		goto dG
	}
	ft = 3349
	fu = bv
	goto J
dy:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dH
	}
	oQ = m.G20
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, hw, oR)
	a = m.M
	if oS == 0 {
		fs = bv
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	hx = Fn6258(m, eE)
	a = m.M
	if hx == 0 {
		fs = bv
		goto K
	}
	aw = hx
	goto bm
dz:
	eF = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hy + 1
dI:
	hz = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hz {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hz + 1
dJ:
	hA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hA {
		goto bu
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hB
	if hB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	b9 = eF
	hC = b + 208
	bw = eG
	hD = 2
	goto dA
dC:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dK
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, hO, oY)
	a = m.M
	if oZ == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dK:
	hP = Fn6258(m, eH)
	a = m.M
	if hP == 0 {
		goto aN
	}
	a7 = hP
	goto bo
dD:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dL
	}
	o2 = m.G20
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hS, o3)
	a = m.M
	if o4 == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hT = Fn6258(m, eI)
	a = m.M
	if hT == 0 {
		goto aO
	}
	bx = hT
	goto bp
dE:
	if h == 0 {
		goto am
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h0 {
		goto am
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h1
	if h1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	h2 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[113])))
	eJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[116])))
	o8 = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, o7, eJ, o8)
	a = m.M
	if cc == 0 {
		goto dM
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h3 {
		a8 = cc
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = h3 + 1
	a8 = cc
bv:
	pc = m.Env.PyObject_SetItem(m, A, a8, c)
	a = m.M
	if 0 <= pc {
		goto dN
	}
	D = a8
	E = c
	F = f
	G = 3338
	H = d
	I = n
	J = A
	K = ax
	L = e
	N = l
	O = i
	P = c
	Q = g
	goto a
dM:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto dO
	}
	o9 = m.G20
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, h4, pa)
	a = m.M
	if pb == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	h5 = Fn6258(m, eJ)
	a = m.M
	if h5 == 0 {
		goto aR
	}
	a8 = h5
	goto bv
dN:
	h6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h6 {
		goto bw
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h7
	if h7 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bw:
	h8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h8 + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	B = m.Env.PyObject_VectorcallMethod(m, pe, b+208, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bx:
	if B == 0 {
		ib = 0
		fg = ib
		fh = ib
		goto aa
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pf = m.G13
	if ic == pf {
		goto dQ
	}
	pg = m.G11
	if ic != pg {
		goto dR
	}
	id = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if id != 2 {
		cd = id
		goto by
	}
	ie = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ig {
		ih = ie
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ig + 1
	ph = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ih = ph
dS:
	eK = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(eK)))
	if ii <= 1073741823 {
		eN = eK
		io = dF
		ip = ii
		goto bz
	}
	ce = eK
	cf = dF
bA:
	iq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iq {
		aI = ce
		aJ = cf
		goto p
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ir
	if ir == 0 {
		ix = B
		iy = ce
		iz = cf
		goto bB
	}
	aI = ce
	aJ = cf
p:
	if e == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if g == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	iE = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[113])))
	eP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[115])))
	pt = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, ps, eP, pt)
	a = m.M
	if ch == 0 {
		goto dT
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iF {
		ao = ch
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = iF + 1
	ao = ch
bC:
	iI = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[113])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[116])))
	py = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, px, eQ, py)
	a = m.M
	if ci == 0 {
		goto dU
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		by = ci
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = iJ + 1
	by = ci
bD:
	pC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pD = m.G32
	if pC == pD {
		goto dV
	}
	iQ = fU
	bz = 0
	cj = ao
	iR = -2147483645
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bz
	iS = 0
	dH = Fn6235(m, cj, iQ, iR, iS)
	a = m.M
	if bz == iS {
		goto ap
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iT {
		goto ap
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iU
	if iU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ap:
	iV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iV {
		goto bE
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iW
	if iW != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bE:
	iX = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iX {
		goto bF
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iY
	if iY != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bF:
	if dH == 0 {
		goto ab
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iZ {
		goto bG
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = i0
	if i0 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bG:
	i1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i1 + 1
dX:
	if i == 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i2 {
		goto bd
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i3
	if i3 == 0 {
		e1 = n
		e2 = A
		e3 = ax
		e4 = aJ
		e5 = c
		e6 = aI
		e7 = n
		goto ah
	}
	u = n
	v = A
	w = ax
	t = aJ
	q = c
	o = aI
	r = n
	goto d
bB:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	aI = iy
	aJ = iz
	goto p
dR:
	S = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if S != 0 {
		goto dY
	}
	dY = 0
	goto n
bz:
	*(*int32)(unsafe.Add(a, uint32(eN))) = ip + 1
	ce = eN
	cf = io
	goto bA
dZ:
	dG = *(*int32)(unsafe.Add(a, uint32(B)+16))
	im = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = im + 1
d0:
	eM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	in = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741824 <= in {
		ce = eM
		cf = dG
		goto bA
	}
	eN = eM
	io = dG
	ip = in
	goto bz
by:
	if cd < 3 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	pi = m.G1
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, pi+106128, b+96)
	a = m.M
	dY = 0
	goto n
dQ:
	ij = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ij == 2 {
		goto dZ
	}
	cd = ij
	goto by
d1:
	eL = 0
	if cd < eL {
		dY = eL
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	ik = m.G1
	if cd == 1 {
		goto d2
	}
	il = 29040
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ik + il
	pm = m.G34
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_Format(m, pn, ik+55209, b+112)
	a = m.M
	dY = eL
	goto n
d2:
	il = 106664
	goto d3
dY:
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < is {
		goto bH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = it
	if it != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bH:
	pp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(pp)+112))
	aH = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if aH == 0 {
		lK = 0
		goto aY
	}
	cg = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if cg == 0 {
		lK = 1
		goto aY
	}
	iu = 0
	pq = m.T0[eO].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	pr = Fn6741(m, pq, 2)
	a = m.M
	if pr < iu {
		bS = iu
		bT = cg
		bU = aH
		bV = S
		goto L
	}
	iv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iv {
		aI = cg
		aJ = aH
		goto p
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iw
	if iw != 0 {
		aI = cg
		aJ = aH
		goto p
	}
	ix = S
	iy = cg
	iz = aH
	goto bB
dT:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto d4
	}
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iG, pv)
	a = m.M
	if pw == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iH = Fn6258(m, eP)
	a = m.M
	if iH == 0 {
		goto ab
	}
	ao = iH
	goto bC
dU:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto d5
	}
	pz = m.G20
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, iK, pA)
	a = m.M
	if pB == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iL = Fn6258(m, eQ)
	a = m.M
	if iL == 0 {
		goto a1
	}
	by = iL
	goto bD
dV:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iM {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iM + 1
d6:
	iN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < iN {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = iN + 1
d7:
	iO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iO {
		goto bI
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iP
	if iP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bI:
	iQ = b + 208
	bz = eS
	cj = eR
	iR = 4
	goto dW
dG:
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pG = m.G13
	if i7 == pG {
		goto d8
	}
	pH = m.G11
	if i7 != pH {
		goto d9
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if i8 != 2 {
		ck = i8
		goto bJ
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < ja {
		jb = i9
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = ja + 1
	pI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jb = pI
ea:
	eT = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(eT)))
	if jc <= 1073741823 {
		eV = eT
		jj = dI
		jk = jc
		goto bK
	}
	cl = eT
	cm = dI
bL:
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		aL = cl
		aM = cm
		goto q
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm == 0 {
		jr = x
		js = cl
		jt = cm
		goto bM
	}
	aL = cl
	aM = cm
q:
	if e == 0 {
		goto aq
	}
	ju = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ju {
		goto aq
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jv
	if jv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if g == 0 {
		goto ar
	}
	jw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jw {
		goto ar
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jx
	if jx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	pT = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[127])))
	pU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if jz == 0 {
		goto eb
	}
	pV = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, c, jy)
	a = m.M
	y = pV
ec:
	if y != 0 {
		goto ed
	}
	jA = 0
	jD = jA
	jE = bv
	jF = jA
ee:
	fy = 3350
	fz = aM
	fA = aL
	fB = jD
	fC = jE
	fD = jF
	goto H
bM:
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
	aL = js
	aM = jt
	goto q
d9:
	T = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if T != 0 {
		goto ef
	}
	cs = x
	ct = 3349
	goto h
bK:
	*(*int32)(unsafe.Add(a, uint32(eV))) = jk + 1
	cl = eV
	cm = jj
	goto bL
eg:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jh {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jh + 1
eh:
	eU = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741824 <= ji {
		cl = eU
		cm = dJ
		goto bL
	}
	eV = eU
	jj = dJ
	jk = ji
	goto bK
bJ:
	if ck < 3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	pJ = m.G1
	pK = m.G34
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_Format(m, pL, pJ+106128, b+48)
	a = m.M
	cs = x
	ct = 3349
	goto h
d8:
	jd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if jd == 2 {
		goto eg
	}
	ck = jd
	goto bJ
ei:
	je = 3349
	if ck < 0 {
		cs = x
		ct = je
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	jf = m.G1
	if ck == 1 {
		goto ej
	}
	jg = 29040
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf + jg
	pN = m.G34
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, jf+55209, b+64)
	a = m.M
	cs = x
	ct = je
	goto h
ej:
	jg = 106664
	goto ek
ef:
	jn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jn {
		goto bN
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jo
	if jo != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bN:
	pQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(pQ)+112))
	aK = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if aK == 0 {
		kv = 0
		goto be
	}
	cn = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if cn == 0 {
		kv = 1
		goto be
	}
	pR = m.T0[eW].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	pS = Fn6741(m, pR, 2)
	a = m.M
	if !(0 <= pS) {
		fy = 3349
		fz = e
		fA = g
		fB = aK
		fC = T
		fD = cn
		goto H
	}
	jp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jp {
		aL = cn
		aM = aK
		goto q
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jq
	if jq != 0 {
		aL = cn
		aM = aK
		goto q
	}
	jr = T
	js = cn
	jt = aK
	goto bM
eb:
	pW = m.Env.PyObject_GetAttr(m, c, jy)
	a = m.M
	y = pW
	goto ec
ed:
	pX = m.G26
	if y == pX {
		goto bO
	}
	pY = m.G14
	if y == pY {
		goto bO
	}
	pZ = m.G5
	if y != pZ {
		goto el
	}
bO:
	p0 = m.G26
	kq = base.B2i32(y == p0)
	goto bh
el:
	jB = 0
	jC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if jB <= jC {
		kq = jC
		goto bh
	}
	jD = 0
	jE = jB
	jF = y
	goto ee
dt:
	jM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p6 = m.G13
	if jM == p6 {
		goto em
	}
	p7 = m.G11
	if jM != p7 {
		goto en
	}
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jN != 2 {
		co = jN
		goto bP
	}
	jO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jP {
		jQ = jO
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jP + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jQ = p8
eo:
	eX = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(eX)))
	if jR <= 1073741823 {
		eZ = eX
		jZ = dK
		j0 = jR
		goto bQ
	}
	cp = eX
	cq = dK
bR:
	j1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j1 {
		a9 = cp
		ba = cq
		goto r
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j2
	if j2 == 0 {
		j7 = z
		j8 = cp
		j9 = cq
		goto bS
	}
	a9 = cp
	ba = cq
r:
	if e == 0 {
		goto as
	}
	ka = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ka {
		goto as
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kb
	if kb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if g == 0 {
		goto at
	}
	kc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kc {
		goto at
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kd
	if kd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ke {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ke + 1
ep:
	qn = m.G5
	if i == 0 {
		ki = qn
		goto bT
	}
	kf = *(*int32)(unsafe.Add(a, uint32(i)))
	qo = m.G5
	if 1073741823 < kf {
		ki = qo
		goto bT
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kg
	kh = m.G5
	if kg != 0 {
		u = k
		v = j
		w = h
		t = ba
		q = kh
		o = a9
		r = c
		goto d
	}
	e1 = k
	e2 = j
	e3 = h
	e4 = ba
	e5 = kh
	e6 = a9
	e7 = c
	goto ah
bU:
	kk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kk {
		goto bV
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kl
	if kl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	km = 3353
	kn = 0
	qp = m.G5
	qq = Fn6738(m)
	a = m.M
	if qq != 0 {
		dO = km
		dP = k
		dQ = j
		dR = h
		dS = e
		dT = i
		dU = qp
		dV = g
		dW = kn
		dX = aN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kj
	ko = m.G1
	if aN != 0 {
		goto eq
	}
	kp = 29040
er:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ko + kp
	qr = m.G34
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_Format(m, qs, ko+55209, b+32)
	a = m.M
	qu = m.G5
	dO = km
	dP = k
	dQ = j
	dR = h
	dS = e
	dT = i
	dU = qu
	dV = g
	dW = kn
	dX = aN
	goto o
bS:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	a9 = j8
	ba = j9
	goto r
en:
	qi = m.G5
	U = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if U != 0 {
		goto es
	}
	D = z
	E = c
	F = f
	G = 3353
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = qi
	Q = g
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j0 + 1
	cp = eZ
	cq = jZ
	goto bR
et:
	dL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jX {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jX + 1
eu:
	eY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741824 <= jY {
		cp = eY
		cq = dL
		goto bR
	}
	eZ = eY
	jZ = dL
	j0 = jY
	goto bQ
bP:
	if co < 3 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	p9 = m.G1
	qa = m.G34
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, p9+106128, b)
	a = m.M
	jW = 3353
ew:
	qh = m.G5
	D = z
	E = c
	F = f
	G = jW
	H = d
	I = k
	J = j
	K = h
	L = e
	N = l
	O = i
	P = qh
	Q = g
	goto a
em:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jS == 2 {
		goto et
	}
	co = jS
	goto bP
ev:
	jT = 3353
	qd = m.G5
	if co < 0 {
		D = z
		E = c
		F = f
		G = jT
		H = d
		I = k
		J = j
		K = h
		L = e
		N = l
		O = i
		P = qd
		Q = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	jU = m.G1
	if co == 1 {
		goto ex
	}
	jV = 29040
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jU + jV
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, jU+55209, b+16)
	a = m.M
	jW = jT
	goto ew
ex:
	jV = 106664
	goto ey
es:
	j3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j3 {
		goto bW
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j4
	if j4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bW:
	qj = *(*int32)(unsafe.Add(a, uint32(U)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(qj)+112))
	aN = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if aN == 0 {
		kj = 0
		goto bU
	}
	cr = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if cr == 0 {
		kj = 1
		goto bU
	}
	qk = m.T0[e0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	ql = Fn6741(m, qk, 2)
	a = m.M
	qm = m.G5
	if !(0 <= ql) {
		bD = c
		bE = f
		bF = 3353
		bG = d
		bH = e
		bI = l
		bJ = i
		bK = qm
		bL = g
		bM = cr
		bN = U
		bO = aN
		bP = h
		bQ = j
		bR = k
		goto m
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j5 {
		a9 = cr
		ba = aN
		goto r
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = j6
	if j6 != 0 {
		a9 = cr
		ba = aN
		goto r
	}
	j7 = U
	j8 = cr
	j9 = aN
	goto bS
bT:
	u = k
	v = j
	w = h
	t = ba
	q = ki
	o = a9
	r = c
	goto d
eq:
	kp = 106664
	goto er
dq:
	if 1073741823 < bb {
		aO = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	if bb == 1073741823 {
		aO = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		aO = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aO = y
	goto i
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kv
	kz = m.G1
	if aK != 0 {
		goto ez
	}
	kA = 29040
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kz + kA
	qw = m.G34
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = m.Env.PyErr_Format(m, qx, kz+55209, b+80)
	a = m.M
	fv = ky
	fw = aK
	fx = e8
	goto I
ez:
	kA = 106664
	goto eA
bX:
	goto cA
dl:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD == 0 {
		goto eB
	}
	qB = m.G20
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, kD, qC)
	a = m.M
	if qD == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	kE = Fn6258(m, e9)
	a = m.M
	if kE == 0 {
		goto bX
	}
	ay = kE
	goto bc
dm:
	qH = m.Env.PyObject_GetAttr(m, ay, kF)
	a = m.M
	bc = qH
	goto dn
do:
	kH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kH {
		goto bY
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kI
	if kI != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bY:
	fa = 0
	kJ = Fn6847(m, t, bc)
	a = m.M
	if !(fa <= kJ) {
		dO = 3355
		dP = u
		dQ = v
		dR = w
		dS = t
		dT = r
		dU = q
		dV = o
		dW = bc
		dX = fa
		goto o
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kK {
		goto bZ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kL
	if kL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bZ:
	if kJ == 0 {
		goto eC
	}
	qI = m.G5
	if f == qI {
		goto eD
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kM {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kM + 1
eE:
	qJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if qJ == 0 {
		goto eF
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kN {
		bB = dM
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = kN + 1
	bB = dM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	aq = m.Env.PyObject_VectorcallMethod(m, q2, b+208, int32(-2147483645), int32(0))
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ll {
		goto b1
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lm
	if lm != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b1:
	ln = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ln {
		goto b2
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lo
	if lo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b2:
	lp = 3356
	if aq == 0 {
		bC = lp
		goto e
	}
	q3 = m.G26
	if aq == q3 {
		goto b3
	}
	q4 = m.G14
	if aq == q4 {
		goto b3
	}
	q5 = m.G5
	if aq != q5 {
		goto eG
	}
b3:
	q6 = m.G26
	ls = base.B2i32(aq == q6)
eH:
	lt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lt {
		goto b4
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lu
	if lu != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b4:
	if ls == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
eD:
	bf = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bf != 0 {
		goto eI
	}
	bC = 3359
	goto e
b5:
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
	f = lA
	s = c
	C = av
	k = u
	j = v
	h = w
	e = t
	i = r
	p = q
	g = o
	d = lC
	goto c
au:
	dO = fc
	dP = u
	dQ = v
	dR = w
	dS = t
	dT = r
	dU = q
	dV = o
	dW = fd
	dX = fe
	goto o
eC:
	kP = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[113])))
	fb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[118])))
	qL = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, qK, fb, qL)
	a = m.M
	if cv == 0 {
		goto eJ
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kQ {
		az = cv
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = kQ + 1
	az = cv
b6:
	qP = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[119])))
	qQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kU == 0 {
		goto eK
	}
	qR = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, az, kT)
	a = m.M
	bd = qR
eL:
	kV = 3360
	if bd == 0 {
		fc = kV
		fd = az
		fe = fa
		goto au
	}
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kW {
		goto b7
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kX
	if kX != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
b7:
	kY = 0
	kZ = Fn6847(m, t, bd)
	a = m.M
	if kY <= kZ {
		goto eM
	}
	bD = c
	bE = f
	bF = kV
	bG = d
	bH = t
	bI = l
	bJ = r
	bK = q
	bL = o
	bM = kY
	bN = 0
	bO = bd
	bP = w
	bQ = v
	bR = u
	goto m
eF:
	kO = Fn6685(m, f, 0)
	a = m.M
	if kO != 0 {
		bB = kO
		goto b0
	}
	D = l0
	E = c
	F = f
	G = 3357
	H = d
	I = u
	J = v
	K = w
	L = t
	N = l
	O = r
	P = q
	Q = o
	goto a
b8:
	bC = 3360
	goto e
eJ:
	kR = m.Env.PyErr_Occurred(m)
	a = m.M
	if kR == 0 {
		goto eN
	}
	qM = m.G20
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = m.Env.PyErr_GivenExceptionMatches(m, kR, qN)
	a = m.M
	if qO == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eN:
	kS = Fn6258(m, fb)
	a = m.M
	if kS == 0 {
		goto b8
	}
	az = kS
	goto b6
eK:
	qS = m.Env.PyObject_GetAttr(m, az, kT)
	a = m.M
	bd = qS
	goto eL
eM:
	k0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < k0 {
		goto b9
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k1
	if k1 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b9:
	if kZ == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	qT = m.G5
	if d == qT {
		goto eO
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k2 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k2 + 1
eP:
	qU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if qU == 0 {
		goto eQ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k3 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k3 {
		bA = dN
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = k3 + 1
	bA = dN
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l0
	ap = m.Env.PyObject_VectorcallMethod(m, qW, b+208, int32(-2147483645), int32(0))
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k6 {
		goto cb
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7
	if k7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cb:
	k8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < k8 {
		goto cc
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = k9
	if k9 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cc:
	la = 3361
	if ap == 0 {
		bC = la
		goto e
	}
	qX = m.G26
	if ap == qX {
		goto cd
	}
	qY = m.G14
	if ap == qY {
		goto cd
	}
	qZ = m.G5
	if ap != qZ {
		goto eR
	}
cd:
	q0 = m.G26
	ld = base.B2i32(ap == q0)
eS:
	le = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < le {
		goto ce
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lf
	if lf != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ce:
	if ld == 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
eO:
	be = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if be != 0 {
		goto eT
	}
	bC = 3364
	goto e
eQ:
	k4 = 0
	k5 = Fn6685(m, d, k4)
	a = m.M
	if k5 != 0 {
		bA = k5
		goto ca
	}
	bD = c
	bE = f
	bF = 3362
	bG = d
	bH = t
	bI = l
	bJ = r
	bK = q
	bL = o
	bM = l0
	bN = 0
	bO = k4
	bP = w
	bQ = v
	bR = u
	goto m
eR:
	lb = 0
	lc = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if lc < lb {
		fc = la
		fd = lb
		fe = ap
		goto au
	}
	ld = lc
	goto eS
eT:
	lg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lg {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lg + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = o
	lh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lh {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lh + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = r
	li = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < li {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = li + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = q
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lj {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		d = be
		goto c
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lk
	if lk != 0 {
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		d = be
		goto c
	}
	lA = f
	lB = d
	lC = be
	goto b5
eG:
	lq = 0
	lr = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if lq <= lr {
		ls = lr
		goto eH
	}
	fc = lp
	fd = aq
	fe = lq
	goto au
eI:
	lv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lv {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lv + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = o
	lw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lw {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lw + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = r
	lx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lx {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = lx + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = q
	ly = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ly {
		f = bf
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lz
	if lz != 0 {
		f = bf
		s = c
		C = av
		k = u
		j = v
		h = w
		e = t
		i = r
		p = q
		g = o
		goto c
	}
	lA = bf
	lB = f
	lC = d
	goto b5
cx:
	lP = 106664
	goto cy
cs:
	fj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	l5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < l5 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = l5 + 1
e0:
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if cJ != 0 {
		goto e1
	}
	fk = 0
cf:
	fl = aA
	aB = fk
	aC = fj
	goto ct
e1:
	l6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l6 {
		fk = cJ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l6 + 1
	fk = cJ
	goto cf
av:
	mG = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	d8 = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = fl
	if d8 == 0 {
		goto aw
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < mH {
		goto aw
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = mI
	if mI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aw:
	if aC == 0 {
		goto ax
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mJ {
		goto ax
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mK
	if mK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	if aB == 0 {
		goto ay
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mL {
		goto ay
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mM
	if mM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ay:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if d9 == 0 {
		goto az
	}
	mN = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mN {
		goto az
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mO
	if mO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
az:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mP
	ea = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ea == mP {
		goto aA
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mQ {
		goto aA
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mR
	if mR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aA:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mS
	eb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eb == mS {
		goto aB
	}
	mT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mT {
		goto aB
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = mU
	if mU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
aB:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = mV
	mY = fq
	mZ = fr
	m0 = mV
	goto aP
T:
	fq = 3342
	fr = 0
	goto av
cu:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto e2
	}
	re = m.G20
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_GivenExceptionMatches(m, ma, rf)
	a = m.M
	if rg == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	mb = Fn6258(m, fm)
	a = m.M
	if mb == 0 {
		goto T
	}
	an = mb
	goto aS
cv:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto cg
	}
	rj = m.G20
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.Env.PyErr_GivenExceptionMatches(m, me, rk)
	a = m.M
	if rl != 0 {
		goto e3
	}
	fq = 3344
	fr = an
	goto av
cg:
	mf = Fn6258(m, fn)
	a = m.M
	if mf != 0 {
		bX = mf
		goto aT
	}
	fq = 3344
	fr = an
	goto av
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cg
cw:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	mg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < mg {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = mg + 1
e4:
	mh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mh {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = mh + 1
e5:
	fo = 4
	fp = b + 208
	mi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mi {
		bg = cM
		d0 = fo
		aP = cN
		d1 = fp
		goto R
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mj
	if mj != 0 {
		bg = cM
		d0 = fo
		aP = cN
		d1 = fp
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bg = cM
	d0 = fo
	aP = cN
	d1 = fp
	goto R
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
	dj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[129]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[130]))) = b4
	cl = 0
	if b4 != 0 {
		goto a9
	}
	k = cl
	l = 1
b:
	rG = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[129])))
	if kv == 0 {
		goto ba
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[130])))
	if k^1|base.B2i32(rI == 0) != 0 {
		ck = kv
		goto bb
	}
	dh = m.G1
	Fn7312(m, dh+97075, l, dh+3488)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[129])))
	if kw == 0 {
		goto h
	}
	ck = kw
bb:
	rJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[129]))) = 0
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
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[129])))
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
	m.Env.PyErr_SetString(m, kE, kC+105877)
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
	do = m.Env.PyImport_AddModuleRef(m, dn+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[131]))) = do
	if do == 0 {
		k = cl
		l = 1
		goto b
	}
	dp = m.G1
	dq = m.Env.PyImport_AddModuleRef(m, dp+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[132]))) = dq
	if dq == 0 {
		k = cl
		l = 1
		goto b
	}
	dr = 0
	cm = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[129])))
	kG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[131])))
	kH = m.Env.PyObject_SetAttrString(m, kF, cm+87812, kG)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = co + 97080
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = co + 57452
	dt = i + 48
	kJ = m.Env.PyOS_snprintf(m, dt, int32(200), co+78831, i+ds)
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
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[133]))) = dw
	if dw == 0 {
		k = dv
		l = 1
		goto b
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyBytes_FromStringAndSize(m, dy+106664, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[134]))) = dz
	if dz == 0 {
		k = dx
		l = 1
		goto b
	}
	dA = 0
	dB = m.G1
	dC = m.Env.PyUnicode_FromStringAndSize(m, dB+106664, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[135]))) = dC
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
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(kM+425104+cr))))
	a0 = dE
	b5 = kN | 65280
	aM = cr + 1
bh:
	if b5&1 == 0 {
		goto bi
	}
	kO = m.G1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO+425104+aM))))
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
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(kT+424544+b9))))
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
	dH = kQ + 425104 + aM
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+425104+aM+2))))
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
	m.Env.PyErr_SetString(m, rF, rD+77335)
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
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[136]))) = dP
	if dP == 0 {
		goto i
	}
	kY = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, az+41, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[137]))) = dQ
	if dQ == 0 {
		goto i
	}
	kZ = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, az+158, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[138]))) = dR
	if dR == 0 {
		goto i
	}
	k0 = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, az+235, int32(125))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[139]))) = dS
	if dS == 0 {
		goto i
	}
	k1 = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, az+360, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[140]))) = dT
	if dT == 0 {
		goto i
	}
	k2 = m.G1
	dU = m.Env.PyBytes_FromStringAndSize(m, az+449, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[141]))) = dU
	if dU == 0 {
		goto i
	}
	k3 = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, az+531, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[142]))) = dV
	if dV == 0 {
		goto i
	}
	k4 = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, az+563, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[143]))) = dW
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5+968804+cz)))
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
	d2 = Fn7292(m, 0, d1+822912, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[144]))) = d2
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
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(kW+968804+b9+196))) = cb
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
	ld = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[144])))
	d6 = 0
	d7 = Fn7292(m, ld, cA+823000, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[145]))) = d7
	if d7 == d6 {
		goto bv
	}
	d8 = m.G1
	d9 = 0
	ea = Fn7292(m, d9, d8+823020, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[146]))) = ea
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
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[147])))
	if lg == 0 {
		goto bx
	}
	cB = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[129])))
	li = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[148])))
	lj = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[149])))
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
	lm = m.Env.PyDict_GetItemString(m, cC, ll+97080)
	a = m.M
	if lm != 0 {
		goto by
	}
	eb = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[129])))
	lo = m.Env.PyDict_SetItemString(m, cC, eb+97080, ln)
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
	rQ = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = rQ
	lx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[152])))
	ab = Fn7301(m, ly, i+48, 3)
	a = m.M
	if ab == 0 {
		goto e
	}
	cE = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[151])))
	ed = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[153])))
	a1 = 1
	ee = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[150])))
	a2 = Fn7302(m, ab, ee)
	a = m.M
	if a2 == 0 {
		ac = a1
		ad = ab
		goto f
	}
	ef = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[130])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[130])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[130])))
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
	lI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lI
	er = 1
	lJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[155])))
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
	et = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[154])))
	a5 = Fn7302(m, aN, et)
	a = m.M
	if a5 == 0 {
		ac = es
		ad = aN
		goto f
	}
	eu = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[130])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lO
	eA = 1
	lP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[157])))
	aO = Fn7301(m, lP, i+48, eA)
	a = m.M
	if aO == 0 {
		k = eA
		l = 4
		goto b
	}
	eB = 4
	lQ = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[156])))
	a6 = Fn7302(m, aO, eC)
	a = m.M
	if a6 == 0 {
		ac = eB
		ad = aO
		goto f
	}
	eD = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[130])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = lU
	eJ = 1
	lV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[159])))
	aP = Fn7301(m, lV, i+48, eJ)
	a = m.M
	if aP == 0 {
		k = eJ
		l = 5
		goto b
	}
	eK = 5
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[158])))
	a7 = Fn7302(m, aP, lX)
	a = m.M
	if a7 == 0 {
		ac = eK
		ad = aP
		goto f
	}
	eL = 0
	eM = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[130])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[160])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l2
	eS = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[159])))
	aQ = Fn7301(m, l3, i+48, eS)
	a = m.M
	if aQ == 0 {
		k = eS
		l = 6
		goto b
	}
	eT = 6
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[161])))
	a8 = Fn7302(m, aQ, l5)
	a = m.M
	if a8 == 0 {
		ac = eT
		ad = aQ
		goto f
	}
	eU = 0
	eV = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[130])))
	l7 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[162])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = l9
	e1 = 1
	ma = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[164])))
	aR = Fn7301(m, ma, i+48, e1)
	a = m.M
	if aR == 0 {
		k = e1
		l = 7
		goto b
	}
	e2 = 7
	mb = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[163])))
	a9 = Fn7302(m, aR, e3)
	a = m.M
	if a9 == 0 {
		ac = e2
		ad = aR
		goto f
	}
	e4 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[130])))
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
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mf
	fa = 1
	mg = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[166])))
	aS = Fn7301(m, mg, i+48, fa)
	a = m.M
	if aS == 0 {
		k = fa
		l = 8
		goto b
	}
	fb = 8
	mh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[165])))
	ba = Fn7302(m, aS, fc)
	a = m.M
	if ba == 0 {
		ac = fb
		ad = aS
		goto f
	}
	fd = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[130])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	fj = 1
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[168])))
	aT = Fn7301(m, mm, i+48, fj)
	a = m.M
	if aT == 0 {
		k = fj
		l = 9
		goto b
	}
	fk = 9
	mn = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[167])))
	bb = Fn7302(m, aT, fl)
	a = m.M
	if bb == 0 {
		ac = fk
		ad = aT
		goto f
	}
	fm = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[130])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mr
	fs = 1
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[170])))
	aU = Fn7301(m, ms, i+48, fs)
	a = m.M
	if aU == 0 {
		k = fs
		l = 10
		goto b
	}
	ft = 10
	mt = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[169])))
	bc = Fn7302(m, aU, fu)
	a = m.M
	if bc == 0 {
		ac = ft
		ad = aU
		goto f
	}
	fv = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[130])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = mx
	cc = 1
	my = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[172])))
	aV = Fn7301(m, my, i+48, cc)
	a = m.M
	if aV == 0 {
		k = cc
		l = 11
		goto b
	}
	fB = 11
	mz = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[171])))
	bd = Fn7302(m, aV, fC)
	a = m.M
	if bd == 0 {
		ac = fB
		ad = aV
		goto f
	}
	fD = 0
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[130])))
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
	mD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[133])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[173])))
	mE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	mF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[175])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[176])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[177])))
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[178])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[179])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[180])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[176])))
	mW = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[181])))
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
	mY = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[182])))
	mZ = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[183])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[184])))
	m2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[185])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[177])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[186])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[179])))
	m8 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[187])))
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
	na = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[180])))
	nb = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[188])))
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
	nd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[189])))
	ne = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[174])))
	nf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[130])))
	ng = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[190])))
	ak = Fn7304(m, bs+822752, cG, nd, ne, nf, ng)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[191])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[133])))
	no = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[173])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[130])))
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[173])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[173])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[192])))
	nw = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[174])))
	nx = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[193])))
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
	nz = m.Env.PyDict_SetItemString(m, y, ny+88144, O)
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
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[176])))
	nB = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[194])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[182])))
	nE = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[183])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[184])))
	nH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[195])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[177])))
	nK = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[186])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[179])))
	nN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[187])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[180])))
	nQ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[196])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[197])))
	nT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[174])))
	nU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[130])))
	nV = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[198])))
	ae = Fn7304(m, bu+822768, gJ, nS, nT, nU, nV)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[199])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[191])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[192])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[130])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[192])))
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
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[165])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[158])))
	oc = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[174])))
	od = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[200])))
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
	of = m.Env.PyDict_SetItemString(m, j, oe+88144, P)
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
	og = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[201])))
	oh = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[202])))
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
	oj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[203])))
	ok = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[204])))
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
	om = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[205])))
	on = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[206])))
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
	op = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[207])))
	oq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[208])))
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
	os = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[209])))
	ot = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[174])))
	ou = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[130])))
	ov = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[210])))
	X = Fn7304(m, bw+822784, hm, os, ot, ou, ov)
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[211])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[162])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[191])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[212])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[156])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[213])))
	oM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[174])))
	oN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[130])))
	oO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[214])))
	ao = Fn7304(m, bA+822800, cO, oL, oM, oN, oO)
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
	hz = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[215])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[216])))
	oW = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[169])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[212])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[217])))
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
	o1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[218])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[174])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[219])))
	ap = Fn7304(m, bC+822816, 8, o1, o2, o3, o4)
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
	hH = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[220])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[158])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[130])))
	pf = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[158])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[158])))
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
	iR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[221])))
	qf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[174])))
	qg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[222])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[223])))
	pj = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[174])))
	pk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[224])))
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
	pm = m.Env.PyDict_SetItemString(m, o, pl+88144, Q)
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
	pn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[225])))
	po = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[226])))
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
	pq = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[203])))
	pr = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[204])))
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
	pt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[227])))
	pu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[228])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[205])))
	px = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[206])))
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
	pz = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[207])))
	pA = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[208])))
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
	pC = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[229])))
	pD = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[230])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[231])))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[174])))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[130])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[232])))
	ag = Fn7304(m, bE+822832, 0, pF, pG, pH, pI)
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
	cT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[233])))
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
	in = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[191])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[216])))
	pS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[169])))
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
	pU = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[212])))
	pV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[217])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[234])))
	pY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[174])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[130])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[235])))
	aq = Fn7304(m, bG+822848, 8, pX, pY, pZ, p0)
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
	it = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[220])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[223])))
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
	qa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[130])))
	qb = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[223])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[158])))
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
	qi = m.Env.PyDict_SetItemString(m, p, qh+88144, R)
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
	qj = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[236])))
	qk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[237])))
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
	qm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[225])))
	qn = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[238])))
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
	qp = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[229])))
	qq = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[230])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[203])))
	qt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[204])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[227])))
	qw = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[239])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[205])))
	qz = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[206])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[207])))
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[208])))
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
	qE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[240])))
	qF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[130])))
	qH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[241])))
	ai = Fn7304(m, bI+822864, c2, qE, qF, qG, qH)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[242])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[191])))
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
	qQ = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[216])))
	qR = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[169])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[212])))
	qU = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[217])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[243])))
	qX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[174])))
	qY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[244])))
	ar = Fn7304(m, bL+822880, 8, qW, qX, qY, qZ)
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
	jj = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[220])))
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
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[221])))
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
	q9 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[130])))
	ra = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[221])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[133])))
	jB = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[245])))
	rd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[174])))
	re = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[246])))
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
	rf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[227])))
	rg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[247])))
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
	ri = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[248])))
	rj = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[174])))
	rk = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[130])))
	rl = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[249])))
	am = Fn7304(m, bN+822896, c6, ri, rj, rk, rl)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[250])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[191])))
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
	rt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[133])))
	ru = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[245])))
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
	rx = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[130])))
	ry = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[245])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[130])))
	rB = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[251])))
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
	m.Env.PyErr_SetString(m, rN, rL+97075)
	a = m.M
	goto h
bc:
	kz = 0
	goto bd
}
