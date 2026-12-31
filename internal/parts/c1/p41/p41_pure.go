//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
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
	Fn780(m, ln+54125, i, ln+2244)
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
	Fn780(m, ly+54125, cN, ly+2244)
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
	ll = 29282
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lk + ll
	qk = m.G34
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_Format(m, ql, lk+56032, b+288)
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
	Fn780(m, fg+54125, 1613, fg+2244)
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
	l6 = m.Env.PyErr_Format(m, l5, l3+107293, b+256)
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
	eT = 29282
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eS + eT
	l7 = m.G34
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, eS+56032, b+272)
	a = m.M
	cc = l0
	cd = q
	ce = c0
	cf = eR
	goto j
cv:
	eT = 107829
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
	m6 = m.Env.PyErr_Format(m, m5, m3+72129, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	mX = m.G16
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, fR+29047, b+240)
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
	m.Env.PyErr_SetString(m, nl, nj+53462)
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
	lc = 29282
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lb + lc
	qg = m.G34
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, lb+56032, b+224)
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
	k7 = 29282
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6 + k7
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, k6+56032, b+176)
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
	nV = m.Env.PyErr_Format(m, nU, nS+107293, b+192)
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
	hm = 29282
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hl + hm
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hl+56032, b+208)
	a = m.M
	aw = l
	ax = dn
	ay = r
	az = c
	aA = hk
	goto f
dX:
	hm = 107829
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
	og = m.Env.PyErr_Format(m, of, od+107293, b+144)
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
	hZ = 29282
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY + hZ
	oh = m.G34
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, hY+56032, b+160)
	a = m.M
	d2 = dv
	d3 = hX
	goto J
d7:
	hZ = 107829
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
	k2 = 29282
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1 + k2
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, k1+56032, b+128)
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
	oI = m.Env.PyErr_Format(m, oH, oF+107293, b+96)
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
	iV = 29282
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU + iV
	oJ = m.G34
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, iU+56032, b+112)
	a = m.M
	A = k
	B = p
	C = n
	D = iT
	E = dH
	goto c
eD:
	iV = 107829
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = pn
		po = m.G16
		pp = *(*int32)(unsafe.Add(a, uint32(po)))
		pq = m.Env.PyErr_Format(m, pp, jL+29047, b+80)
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
	pC = m.Env.PyErr_Format(m, pB, pz+72129, b+16)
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
	kX = 29282
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW + kX
	p4 = m.G34
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, kW+56032, b+64)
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
	pV = m.Env.PyErr_Format(m, pU, pS+107293, b+32)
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
	ky = 29282
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx + ky
	pW = m.G34
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kx+56032, b+48)
	a = m.M
	A = o
	B = s
	C = e
	D = kw
	E = dY
	goto c
fz:
	ky = 107829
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
	kX = 107829
	goto fk
ev:
	k2 = 107829
	goto ew
dE:
	k7 = 107829
	goto dF
dB:
	lc = 107829
	goto dC
b3:
	ll = 107829
	goto b4
}
func Fn1315(m *base.Module, l0 int32) int32 {
	a := m.M
	var kw, c, kx, dz, ky, kz, kA, dA, dB, bZ, cU, dC, dD, dE, dF, dG int32
	var dH, cV, kB, kC, kD, kE, cW, dI, cX, dJ, kF, dK, cY, kG, dL, kH int32
	var dM, dN, dO, dP, dQ, dR, dS, cZ, x, a9, dT, dU, c0, kI, kJ, aM int32
	var b0, aj, kK, kL, dV, dW, kM, dX, dY, c1, ba, kN, kO, c2, b1, c3 int32
	var c4, b2, b3, c5, c6, b4, c7, kP, kQ, dZ, d0, b5, kR, b6, d1, d2 int32
	var kS, d3, d4, c8, b7, d5, d6, d7, c9, da, d8, d9, ea, eb, ec, db int32
	var ed, kT, kU, kV, ee, bb, kW, ef, dc, kX, eg, kY, eh, kZ, k0, ei int32
	var bc, ej, ek, el, em, k1, k2, en, k3, k4, dd, k5, eo, k6, k7, k8 int32
	var de, k9, la, lb, lc, df, ld, le, ep, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, eq, aN, er, es, lo, lp, lq, et, eu, b8, lr, ls, aO, ev int32
	var lt, lu, lv, ew, ex, ey, lw, ez, lx, ak, eA, ly, eB, aP, eC, lz int32
	var lA, lB, eD, eE, eF, eG, eH, lC, eI, lD, al, eJ, lE, lF, aQ, eK int32
	var eL, lG, lH, lI, eM, eN, eO, eP, eQ, lJ, C, lK, am, eR, lL, eS int32
	var aR, eT, lM, lN, lO, eU, eV, eW, eX, dg, lP, lQ, lR, aS, eY, eZ int32
	var lS, lT, lU, e0, e1, lV, lW, N, lX, e2, lY, e3, lZ, l1, aT, bd int32
	var e4, e5, e6, l2, l3, aU, e7, e8, e9, fa, l4, l5, l6, fb, fc, be int32
	var l7, l8, l9, ma, an, mb, fd, fe, mc, md, me, ff, fg, dh, b9, mf int32
	var fh, mg, mh, g, fi, bf, mi, mj, mk, ml, O, mm, mn, mo, mp, fj int32
	var mq, mr, fk, fl, fm, fn, fo, bg, ms, mt, mu, mv, P, mw, mx, my int32
	var mz, fp, mA, mB, fq, fr, fs, ft, fu, bh, mC, mD, mE, mF, Q, mG int32
	var mH, mI, mJ, fv, mK, mL, fw, fx, fy, fz, fA, bi, mM, mN, mO, mP int32
	var R, mQ, mR, mS, mT, fB, mU, mV, fC, fD, fE, fF, fG, bj, mW, mX int32
	var mY, mZ, S, m0, m1, m2, m3, fH, m4, m5, fI, fJ, fK, fL, fM, m6 int32
	var m7, fN, ca, m8, ao, m9, fO, fP, na, nb, nc, fQ, fR, fS, fT, bk int32
	var nd, ne, nf, ng, ap, nh, fU, fV, ni, nj, nk, fW, fX, bl, nl, nm int32
	var nn, no, aq, np, cb, fY, nq, nr, ns, fZ, f0, nt, nu, aV, f1, v int32
	var f2, f3, f4, t, f5, f6, u, f7, nv, nw, T, nx, f8, ny, f9, nz int32
	var nA, s, ga, gb, gc, di, gd, nB, nC, b, ge, nD, nE, gf, gg, nF int32
	var nG, nH, gh, nI, nJ, nK, nL, gi, gj, gk, nM, nN, gl, gm, gn, nO int32
	var nP, gp, gq, gr, nQ, nR, gs, gt, gu, nS, nT, gv, gw, gx, nU, nV int32
	var gy, gz, gA, nW, nX, gB, gC, gD, nY, nZ, n0, gE, n1, n2, n3, n4 int32
	var gF, gG, gH, n5, n6, n7, gI, n8, n9, oa, ob, gJ, gK, gL, oc, od int32
	var oe, gM, of, og, oh, oi, gN, dj, gO, gP, bm, oj, ok, ol, om, U int32
	var on, oo, op, oq, gQ, or, os, gR, gS, gT, gU, gV, bn, ot, ou, ov int32
	var ow, V, ox, oy, oz, oA, gW, oB, oC, gX, gY, gZ, g0, g1, bo, oD int32
	var oE, oF, oG, W, oH, oI, oJ, oK, g2, oL, oM, g3, g4, g5, g6, bp int32
	var cc, oN, oO, X, oP, g7, oQ, g8, oR, oS, ar, g9, ha, bq, oT, oU int32
	var oV, oW, aW, oX, hb, as, hc, hd, he, hf, oY, oZ, o0, hg, o1, o2 int32
	var hh, hi, hj, hk, br, cd, o3, o4, Y, o5, hl, o6, hm, o7, o8, at int32
	var hn, ho, bs, o9, pa, pb, pc, aX, pd, hp, au, hq, hr, hs, ht, pe int32
	var pf, pg, hu, ph, pi, hv, hw, hx, hy, bt, ce, pj, pk, Z, pl, hz int32
	var pm, hA, pn, po, av, hB, hC, bu, pp, pq, pr, ps, aY, pt, hD, aw int32
	var hE, hF, hG, hH, pu, pv, pw, hI, px, py, hJ, hK, hL, hM, bv, cf int32
	var pz, pA, aa, pB, hN, pC, hO, pD, pE, ax, hP, hQ, bw, pF, pG, pH int32
	var pI, aZ, pJ, hR, ay, hS, hT, hU, hV, pK, pL, pM, hW, pN, pO, hX int32
	var hY, hZ, h0, bx, cg, pP, pQ, ab, pR, h1, pS, h2, pT, pU, az, h3 int32
	var h4, by, pV, pW, pX, pY, a0, pZ, h5, aA, h6, h7, h8, h9, p0, p1 int32
	var p2, ia, p3, p4, ib, ic, id, ie, p5, p6, aB, ig, p7, ih, ii, p8 int32
	var p9, qa, ij, ik, il, im, in, io, ip, iq, ir, is, qb, qc, a1, w int32
	var it, iu, iv, iw, ch, h, ix, iy, iz, i, iA, dk, iB, qd, qe, d int32
	var dl, iC, qf, qg, iD, iE, iF, qh, qi, qj, iG, qk, ql, qm, qn, iH int32
	var dm, bz, qo, qp, qq, qr, ac, qs, qt, qu, qv, iI, qw, qx, iJ, iK int32
	var iL, iM, iN, bA, qy, qz, qA, qB, ad, qC, qD, qE, qF, iO, qG, qH int32
	var iP, iQ, iR, iS, iT, bB, qI, qJ, qK, qL, ae, qM, qN, qO, qP, iU int32
	var qQ, qR, iV, iW, iX, iY, iZ, bC, qS, qT, qU, qV, af, qW, qX, qY int32
	var qZ, i0, q0, q1, i1, i2, i3, i4, i5, bD, q2, q3, q4, q5, ag, q6 int32
	var q7, q8, q9, i6, ra, rb, i7, i8, i9, ja, jb, bE, rc, rd, re, rf int32
	var ah, rg, rh, ri, rj, jc, rk, rl, jd, je, jf, jg, jh, bF, rm, rn int32
	var ro, rp, ai, rq, rr, rs, rt, ji, ru, rv, jj, jk, jl, jm, jn, dn int32
	var rw, rx, I, ry, jo, rz, rA, bG, jp, jq, jr, js, do, dp, a2, jt int32
	var ju, jv, jw, jx, rB, rC, rD, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, rE, rF, bH, a3, jK, jL, jM, jN, rG, rH, rI, jO, jP int32
	var a4, jQ, jR, rJ, rK, rL, jS, jT, jU, jV, jW, jX, dq, dr, ds, jY int32
	var bI, bJ, bK, J, K, L, aC, dt, a5, a6, jZ, j0, j1, ci, cj, ck int32
	var cl, j2, j3, j4, j5, j6, D, E, F, G, H, du, aD, aE, aF, aG int32
	var cm, a7, a8, j7, cn, co, cp, y, z, A, B, cq, j, k, l, n int32
	var o, p, q, r, cr, cs, bL, ct, cu, cv, cw, cx, cy, j8, j9, cz int32
	var cA, cB, cC, cD, cE, cF, cG, ka, kb, bM, bN, bO, bP, bQ, bR, bS int32
	var cH, cI, cJ, cK, cL, cM, cN, kc, kd, bT, bU, bV, bW, aH, bX, ke int32
	var kf, cO, cP, cQ, cR, cS, kg, kh, aI, aJ, aK, aL, ki, kj, kk, kl int32
	var km, kn, bY, ko, rM, rN, rO, dv, dw, kp, kq, e, f, rP, kr, rQ int32
	var rR, dx, ks, cT, rS, kt, ku, rT, rU, rV, rW, rX, rY, kv, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kF, mb, mm, mw, mG, mQ, m0, m9, nh, np, on, ox, oH, oX, pd, pt
	_, _, _, _, _, _, _, _, _, _, _ = pJ, pZ, p7, qs, qC, qM, qW, q6, rg, rq, ry
	kw = m.G0
	c = kw - 256
	m.G0 = c
	kx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[21])))
	if dz == 0 {
		goto a3
	}
	if dz != l0 {
		goto a4
	}
	dy = 0
x:
	m.G0 = c + 256
	return dy
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
a5:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[21]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[22]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[21])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[22])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn1332(m, dx+66368, f, dx+2799)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[21])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[21]))) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kt {
		goto g
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ku
	if ku != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[21])))
	if rY != 0 {
		goto a9
	}
	kv = -1
ba:
	dy = kv
	goto x
a4:
	ky = m.G1
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.Env.PyErr_SetString(m, kA, ky+105690)
	a = m.M
	dy = -1
	goto x
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC + 1
bb:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[23]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[24]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[21])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[23])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+88977, kC)
	a = m.M
	if !(dH <= kD) {
		e = dH
		f = 1
		goto a
	}
	kE = m.G7
	cW = *(*int32)(unsafe.Add(a, uint32(kE)))
	if cW&-65536 == 51314688 {
		goto bc
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cW)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 66373
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 58431
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+79963, c+dI)
	a = m.M
	dK = 1
	cY = 0
	kG = m.Env.PyErr_WarnEx(m, cY, dJ, dK)
	a = m.M
	if kG < cY {
		e = cY
		f = dK
		goto a
	}
bc:
	dL = 0
	kH = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[25]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+107829, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[26]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+107829, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[27]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cZ = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cZ, int32(6539))
	a = m.M
	if x == cZ {
		e = cZ
		f = 1
		goto a
	}
	a9 = x + 16
	dT = 0
	dU = dT
	c0 = dT
bd:
	kI = m.G1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+174256+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+174256+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a9+aM))) = uint8(kL)
	dV = 1
	b2 = aM + dV
	b3 = aj + dV
bg:
	if 6539 <= uint32(b2) {
		goto bh
	}
	if b0&512 == 0 {
		dU = b2
		c0 = b3
		goto bd
	}
	aM = b2
	b0 = int32(uint32(b0) >> 1)
	aj = b3
	goto be
bh:
	if b3 != 4052 {
		goto bi
	}
	c5 = 0
	c6 = c5
	b4 = c5
	c7 = c5
bj:
	kP = m.G1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+173520+b4))))
	dZ = kQ & 4095
	d0 = 0
	b5 = m.Env.PyUnicode_DecodeUTF8(m, a9+c6, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b5
	if b5 == d0 {
		b6 = b5
		goto y
	}
	if uint32(c7) < 27 {
		b6 = b5
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kR
y:
	if b6 != 0 {
		goto bk
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e = 0
	f = 1
	goto a
bf:
	dW = aj + 2
	kM = m.G1
	dX = kM + 174256 + aj
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	c1 = dY & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bl
	}
	c2 = dW
	b1 = ba
	c3 = c1
A:
	c4 = b1 + 3
	if c4 == 0 {
		goto bm
	}
	base.MemoryCopy(m, a9+aM, a9+(aM-(c3+b1))+-3, c4)
bm:
	b2 = c4 + aM
	b3 = c2
	goto bg
bl:
	if !(base.I32_extend8_s(ba) < 0) {
		c2 = dW
		b1 = ba & 31
		c3 = ba<<2&384 + c1
		goto A
	}
	kN = m.G1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+174256+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+78467)
	a = m.M
	dv = 0
	dw = 1
	kp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kp {
		e = dv
		f = dw
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kq
	if kq != 0 {
		e = dv
		f = dw
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = dv
	f = dw
	goto a
bn:
	c8 = d3
	b7 = -92
bo:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+174160+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+921204+b7+968))) = d7
	if d7 != 0 {
		goto bp
	}
	c9 = 0
	da = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		e = c9
		f = da
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		e = c9
		f = da
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c9
	f = da
	goto a
bk:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS+921204+b4+240))) = b6
	d3 = c6 + dZ
	d4 = c7 + 1
	if d4 != 159 {
		c6 = d3
		b4 = b4 + 4
		c7 = d4
		goto bj
	}
	goto bn
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	db = 240
br:
	ed = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT+921204+db)))
	kV = m.Env.PyObject_Hash(m, kU)
	a = m.M
	if kV == -1 {
		goto bs
	}
	ee = db + 4
	if ee != 968 {
		db = ee
		goto br
	}
	bb = 0
	kW = m.G1
	ef = m.Env.PyLong_FromLong(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[28]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[29]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[30]))) = eh
	if eh == 0 {
		e = bb
		f = dc
		goto a
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto d
	}
	k0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn1316(m, 0, ej+724368, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[31]))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		en = ek
		goto bu
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[31])))
	en = k2
bu:
	if en != 0 {
		goto bw
	}
bt:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		bY = ei
		goto l
	}
bw:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto d
	}
	dd = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[31])))
	eo = Fn1316(m, k5, dd+724456, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[32]))) = eo
	if eo != 0 {
		goto bx
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		goto d
	}
bx:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[33])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[21])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[34])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[35])))
	lc = m.Env.PyObject_SetAttr(m, k9, la, lb)
	a = m.M
	if lc < 0 {
		goto d
	}
by:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto d
	}
	ld = m.G1
	le = m.Env.PyDict_GetItemString(m, df, ld+66373)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[21])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+66373, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn1317(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn1318(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn1319(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn1320(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn1321(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[36])))
	eq = 0
	aN = Fn1322(m, ln, eq, eq)
	a = m.M
	if aN != 0 {
		goto bA
	}
	e = 1
	f = 6
	goto a
bp:
	ea = b7 + 4
	if ea != 0 {
		c8 = c8 + d6
		b7 = ea
		goto bo
	}
	goto bq
d:
	ko = 1
	e = ko
	f = ko
	goto a
l:
	e = 1
	f = bY
	goto a
n:
	if aI == 0 {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kk {
		goto t
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl
	if kl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aK == 0 {
		bY = aJ
		goto l
	}
	km = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < km {
		bY = aJ
		goto l
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kn
	if kn != 0 {
		bY = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bY = aJ
	goto l
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	goto n
o:
	if aH == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if bX == 0 {
		aI = bT
		aJ = bU
		aK = bV
		aL = bW
		goto n
	}
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	goto C
D:
	kc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kc {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kd
	if kd != 0 {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	aH = cM
	bX = cN
	goto o
p:
	if bQ == 0 {
		bT = bM
		bU = bN
		bV = bO
		bW = bP
		aH = bR
		bX = bS
		goto o
	}
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
	cN = bS
	goto D
E:
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bM = cz
	bN = cA
	bO = cB
	bP = cD
	bQ = cE
	bR = cF
	bS = cG
	goto p
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j8 {
		goto F
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j9
	if j9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
F:
	if cu == 0 {
		bM = cr
		bN = cs
		bO = ct
		bP = cv
		bQ = cw
		bR = cx
		bS = cy
		goto p
	}
	cz = cr
	cA = cs
	cB = ct
	cC = cu
	cD = cv
	cE = cw
	cF = cx
	cG = cy
	goto E
b:
	cr = j
	cs = k
	bL = l
	ct = 0
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	goto v
c:
	cq = 0
	j = cq
	k = y
	l = z
	n = A
	o = cq
	p = B
	q = cq
	r = cq
	goto b
q:
	y = cn
	z = co
	A = cp
	B = 0
	goto c
j:
	j7 = 0
	y = a7
	z = a8
	A = j7
	B = j7
	goto c
h:
	cm = 0
	j = cm
	k = aD
	l = aE
	n = aF
	o = cm
	p = cm
	q = aG
	r = cm
	goto b
e:
	du = 0
	cz = du
	cA = D
	cB = du
	cC = E
	cD = du
	cE = F
	cF = G
	cG = H
	goto E
G:
	D = j3
	E = j4
	F = j5
	G = j6
	H = 0
	goto e
r:
	j2 = 0
	cr = ci
	cs = 121
	bL = u
	ct = j2
	cu = t
	cv = j2
	cw = cj
	cx = ck
	cy = cl
	goto v
H:
	ci = j0
	cj = b
	ck = j1
	cl = s
	goto r
k:
	jZ = 0
	j = jZ
	k = a5
	l = u
	n = t
	o = jZ
	p = b
	q = a6
	r = s
	goto b
i:
	dt = 0
	j = dt
	k = aC
	l = u
	n = t
	o = dt
	p = b
	q = dt
	r = s
	goto b
f:
	j = J
	k = K
	l = u
	n = t
	o = 0
	p = b
	q = L
	r = s
	goto b
m:
	j = 0
	k = bI
	l = u
	n = t
	o = bJ
	p = b
	q = bK
	r = s
	goto b
w:
	jY = 0
	cr = jY
	cs = dq
	bL = u
	ct = dr
	cu = t
	cv = jY
	cw = b
	cx = ds
	cy = s
	goto v
I:
	jX = 0
	cO = jX
	cP = jU
	cQ = jV
	cR = jX
	cS = jW
	goto C
bs:
	e = 0
	f = ed
	goto a
bA:
	er = 0
	es = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[22])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[36])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aN)
	a = m.M
	if !(er <= lq) {
		y = 6
		z = aN
		A = er
		B = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	b8 = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[37])))
	aO = Fn1322(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[22])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[37])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, aO)
	a = m.M
	if !(0 <= lv) {
		y = 7
		z = aO
		A = b8
		B = 0
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	ey = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[39])))
	ak = Fn1322(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[38])))
	aP = Fn1323(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[22])))
	lB = m.Env.PyDict_SetItem(m, lA, eB, aP)
	a = m.M
	if !(eC <= lB) {
		y = eA
		z = ak
		A = aP
		B = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	eH = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[39])))
	al = Fn1322(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[40])))
	aQ = Fn1323(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[22])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[41])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, aQ)
	a = m.M
	if lI < eK {
		y = eJ
		z = al
		A = aQ
		B = eK
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eQ = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[43])))
	am = Fn1322(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[42])))
	aR = Fn1323(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[22])))
	lO = m.Env.PyDict_SetItem(m, lN, eS, aR)
	a = m.M
	if lO < eT {
		y = eR
		z = am
		A = aR
		B = eT
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto P
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dg = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn1324(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[22])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[47])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, aS)
	a = m.M
	if !(eY <= lU) {
		y = 12
		z = aS
		A = eY
		B = 0
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[37])))
	N = Fn1325(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[48])))
	lY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if e3 == 0 {
		goto bB
	}
	lZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, N, e2)
	a = m.M
	aT = lZ
bC:
	if aT != 0 {
		goto bD
	}
	bd = 0
	cH = bd
	cI = 19
	cJ = bd
	cK = bd
	cL = N
	cM = bd
	cN = bd
	goto D
bB:
	l1 = m.Env.PyObject_GetAttr(m, N, e2)
	a = m.M
	aT = l1
	goto bC
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn1326(m, aT, c+52, -2147483647, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aU == 0 {
		e = C
		f = 19
		goto a
	}
	e9 = 0
	fa = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[22])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[50])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aU)
	a = m.M
	if !(e9 <= l6) {
		y = 19
		z = aU
		A = e9
		B = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fb {
		goto U
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fc
	if fc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	be = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[51])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	an = Fn1327(m, be+724000, l7, l8, l9, ma)
	a = m.M
	if an == 0 {
		e = C
		f = 21
		goto a
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	fd = 0
	fe = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[22])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[51])))
	me = m.Env.PyDict_SetItem(m, mc, md, an)
	a = m.M
	if !(fd <= me) {
		y = 21
		z = an
		A = fd
		B = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	dh = 0
	b9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[25])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[54])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[52])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[55])))
	g = Fn1328(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[52])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[22])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	O = Fn1327(m, bf+724016, mi, mj, mk, ml)
	a = m.M
	if O == 0 {
		cn = fi
		co = g
		cp = dh
		goto q
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mo = m.G9
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[58])))
	if mn != mo {
		goto bE
	}
	mq = m.Env.PyDict_SetItem(m, g, fj, O)
	a = m.M
	fk = mq
bF:
	fl = 0
	if fk < fl {
		aD = fi
		aE = g
		aF = fl
		aG = O
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	fo = 64
	bg = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[60])))
	P = Fn1327(m, bg+724032, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G9
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[61])))
	if mx != my {
		goto bG
	}
	mA = m.Env.PyDict_SetItem(m, g, fp, P)
	a = m.M
	fq = mA
bH:
	fr = 0
	if fq < fr {
		aD = fo
		aE = g
		aF = fr
		aG = P
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto X
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	fu = 69
	bh = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[62])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[52])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[22])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	Q = Fn1327(m, bh+724048, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G9
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[64])))
	if mH != mI {
		goto bI
	}
	mK = m.Env.PyDict_SetItem(m, g, fv, Q)
	a = m.M
	fw = mK
bJ:
	fx = 0
	if fw < fx {
		aD = fu
		aE = g
		aF = fx
		aG = Q
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	fA = 87
	bi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[22])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	R = Fn1327(m, bi+724064, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[67])))
	if mR != mS {
		goto bK
	}
	mU = m.Env.PyDict_SetItem(m, g, fB, R)
	a = m.M
	fC = mU
bL:
	fD = 0
	if fC < fD {
		aD = fA
		aE = g
		aF = fD
		aG = R
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	fG = 94
	bj = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[52])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	S = Fn1327(m, bj+724080, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G9
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[70])))
	if m1 != m2 {
		goto bM
	}
	m4 = m.Env.PyDict_SetItem(m, g, fH, S)
	a = m.M
	fI = m4
bN:
	fJ = 0
	if fI < fJ {
		aD = fG
		aE = g
		aF = fJ
		aG = S
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fM = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[25])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[54])))
	fN = 27
	ca = 0
	m8 = m.G8
	ao = Fn1329(m, m8, m7, m6, g, ca, ca)
	a = m.M
	if ao == ca {
		cn = fN
		co = g
		cp = ca
		goto q
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	fO = 0
	fP = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[22])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[54])))
	nc = m.Env.PyDict_SetItem(m, na, nb, ao)
	a = m.M
	if nc < fO {
		aD = fN
		aE = g
		aF = fO
		aG = ao
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bk = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[52])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[22])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[72])))
	ap = Fn1327(m, bk+724096, nd, ne, nf, ng)
	a = m.M
	if ap != 0 {
		goto bO
	}
	e = C
	f = 103
	goto a
bE:
	mr = m.Env.PyObject_SetItem(m, g, fj, O)
	a = m.M
	fk = mr
	goto bF
bG:
	mB = m.Env.PyObject_SetItem(m, g, fp, P)
	a = m.M
	fq = mB
	goto bH
bI:
	mL = m.Env.PyObject_SetItem(m, g, fv, Q)
	a = m.M
	fw = mL
	goto bJ
bK:
	mV = m.Env.PyObject_SetItem(m, g, fB, R)
	a = m.M
	fC = mV
	goto bL
bM:
	m5 = m.Env.PyObject_SetItem(m, g, fH, S)
	a = m.M
	fI = m5
	goto bN
bO:
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	fU = 0
	fV = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[22])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[71])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, ap)
	a = m.M
	if !(fU <= nk) {
		y = 103
		z = ap
		A = fU
		B = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[73])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[22])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[74])))
	aq = Fn1327(m, bl+724112, nl, nm, nn, no)
	a = m.M
	if aq == 0 {
		e = C
		f = 108
		goto a
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cb = 0
	fY = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[22])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[73])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, aq)
	a = m.M
	if !(cb <= ns) {
		y = 108
		z = aq
		A = cb
		B = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[54])))
	aV = Fn1325(m, nu)
	a = m.M
	if aV == 0 {
		e = C
		f = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	f1 = 121
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		cn = f1
		co = aV
		cp = cb
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
bP:
	t = Fn1330(m, v)
	a = m.M
	if t == 0 {
		aD = f1
		aE = v
		aF = cb
		aG = v
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		j3 = 121
		j4 = t
		j5 = 0
		j6 = v
		goto G
	}
	f7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[36])))
	T = Fn1325(m, nw)
	a = m.M
	if T != 0 {
		goto bQ
	}
	ga = 0
bR:
	ci = f7
	cj = ga
	ck = v
	cl = 0
	goto r
bS:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto ah
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	di = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[44])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[52])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[75])))
	b = Fn1328(m, s, t, gd, gd, u, nB, nC)
	a = m.M
	if b != 0 {
		goto bT
	}
	ci = f7
	cj = 0
	ck = v
	cl = s
	goto r
bQ:
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[76])))
	ny = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f9 == 0 {
		goto bU
	}
	nz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, T, f8)
	a = m.M
	s = nz
bV:
	if s != 0 {
		goto bS
	}
	ga = T
	goto bR
bU:
	nA = m.Env.PyObject_GetAttr(m, T, f8)
	a = m.M
	s = nA
	goto bV
bT:
	if t == v {
		goto bW
	}
	ge = 0
	nD = m.G1
	nE = m.Env.PyDict_SetItemString(m, b, nD+89309, v)
	a = m.M
	if nE < ge {
		j0 = ge
		j1 = v
		goto H
	}
bW:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[77])))
	if nF != nG {
		goto bX
	}
	nI = m.G14
	nJ = m.Env.PyDict_SetItem(m, b, gh, nI)
	a = m.M
	gi = nJ
bY:
	gj = 0
	if gj <= gi {
		goto bZ
	}
	gk = 0
	j = gk
	k = 178
	l = u
	n = t
	o = gk
	p = b
	q = gj
	r = s
	goto b
bX:
	nK = m.G14
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[79])))
	if nM != nN {
		goto b0
	}
	nO = m.Env.PyDict_SetItem(m, b, gn, gm)
	a = m.M
	gp = nO
b1:
	gq = 0
	if gq <= gp {
		goto b2
	}
	gr = 0
	j = gr
	k = 179
	l = u
	n = t
	o = gr
	p = b
	q = gq
	r = s
	goto b
b0:
	nP = m.Env.PyObject_SetItem(m, b, gn, gm)
	a = m.M
	gp = nP
	goto b1
b2:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[80])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[81])))
	if nQ != nR {
		goto b3
	}
	nS = m.Env.PyDict_SetItem(m, b, gu, gt)
	a = m.M
	gv = nS
b4:
	gw = 0
	if gw <= gv {
		goto b5
	}
	gx = 0
	j = gx
	k = 180
	l = u
	n = t
	o = gx
	p = b
	q = gw
	r = s
	goto b
b3:
	nT = m.Env.PyObject_SetItem(m, b, gu, gt)
	a = m.M
	gv = nT
	goto b4
b5:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[30])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[82])))
	if nU != nV {
		goto b6
	}
	nW = m.Env.PyDict_SetItem(m, b, gA, gz)
	a = m.M
	gB = nW
b7:
	gC = 0
	if gC <= gB {
		goto b8
	}
	gD = 0
	j = gD
	k = 181
	l = u
	n = t
	o = gD
	p = b
	q = gC
	r = s
	goto b
b6:
	nX = m.Env.PyObject_SetItem(m, b, gA, gz)
	a = m.M
	gB = nX
	goto b7
b8:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[83])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G14
	n2 = m.Env.PyDict_SetItem(m, b, gE, n1)
	a = m.M
	gF = n2
ca:
	gG = 0
	if gG <= gF {
		goto cb
	}
	gH = 0
	j = gH
	k = 182
	l = u
	n = t
	o = gH
	p = b
	q = gG
	r = s
	goto b
b9:
	n3 = m.G14
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[84])))
	if n5 != n6 {
		goto cc
	}
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, b, gI, n8)
	a = m.M
	gJ = n9
cd:
	gK = 0
	if gK <= gJ {
		goto ce
	}
	gL = 0
	j = gL
	k = 183
	l = u
	n = t
	o = gL
	p = b
	q = gK
	r = s
	goto b
cc:
	oa = m.G5
	ob = m.Env.PyObject_SetItem(m, b, gI, oa)
	a = m.M
	gJ = ob
	goto cd
ce:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[85])))
	if oc != od {
		goto cf
	}
	of = m.G26
	og = m.Env.PyDict_SetItem(m, b, gM, of)
	a = m.M
	gN = og
cg:
	dj = 0
	if dj <= gN {
		goto ch
	}
	gO = 0
	j = gO
	k = 184
	l = u
	n = t
	o = gO
	p = b
	q = dj
	r = s
	goto b
cf:
	oh = m.G26
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[86])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[52])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
	U = Fn1327(m, bm+724128, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G9
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[88])))
	if oo != op {
		goto ci
	}
	or = m.Env.PyDict_SetItem(m, b, gQ, U)
	a = m.M
	gR = or
cj:
	gS = 0
	if gS <= gR {
		goto ck
	}
	j = gS
	k = gP
	l = u
	n = t
	o = 0
	p = b
	q = U
	r = s
	goto b
ci:
	os = m.Env.PyObject_SetItem(m, b, gQ, U)
	a = m.M
	gR = os
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto aj
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gV = 205
	bn = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[22])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[90])))
	V = Fn1327(m, bn+724144, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[91])))
	if oy != oz {
		goto cl
	}
	oB = m.Env.PyDict_SetItem(m, b, gW, V)
	a = m.M
	gX = oB
cm:
	gY = 0
	if gX < gY {
		J = gY
		K = gV
		L = V
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	g1 = 218
	bo = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[52])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[22])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[93])))
	W = Fn1327(m, bo+724160, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[94])))
	if oI != oJ {
		goto cn
	}
	oL = m.Env.PyDict_SetItem(m, b, g2, W)
	a = m.M
	g3 = oL
co:
	g4 = 0
	if g3 < g4 {
		J = g4
		K = g1
		L = W
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g5 {
		goto al
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g6
	if g6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bp = 237
	cc = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[36])))
	X = Fn1325(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[95])))
	oQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if g8 == 0 {
		goto cp
	}
	oR = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, X, g7)
	a = m.M
	ar = oR
cq:
	if ar == 0 {
		bI = bp
		bJ = X
		bK = cc
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	bq = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[96])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[52])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[97])))
	aW = Fn1327(m, bq+724176, oT, oU, oV, oW)
	a = m.M
	if aW == 0 {
		dq = bp
		dr = ar
		ds = cc
		goto w
	}
	oX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	as = Fn1326(m, ar, c+52, -2147483647, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < he {
		goto ao
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hf
	if hf != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	if as == 0 {
		aC = bp
		goto i
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oZ = m.G9
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[98])))
	if oY != oZ {
		goto cr
	}
	o1 = m.Env.PyDict_SetItem(m, b, hg, as)
	a = m.M
	hh = o1
cs:
	hi = 0
	if hh < hi {
		J = hi
		K = bp
		L = as
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	br = 247
	cd = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[36])))
	Y = Fn1325(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[95])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if hm == 0 {
		goto ct
	}
	o7 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Y, hl)
	a = m.M
	at = o7
cu:
	if at == 0 {
		bI = br
		bJ = Y
		bK = cd
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto aq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bs = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[99])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[22])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	aX = Fn1327(m, bs+724192, o9, pa, pb, pc)
	a = m.M
	if aX == 0 {
		J = at
		K = br
		L = cd
		goto f
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hp
	au = Fn1326(m, at, c+52, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto ar
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto as
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	if au == 0 {
		aC = br
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[101])))
	if pe != pf {
		goto cv
	}
	ph = m.Env.PyDict_SetItem(m, b, hu, au)
	a = m.M
	hv = ph
cw:
	hw = 0
	if hv < hw {
		J = hw
		K = br
		L = au
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto at
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	bt = 254
	ce = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[36])))
	Z = Fn1325(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[95])))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if hA == 0 {
		goto cx
	}
	pn = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, Z, hz)
	a = m.M
	av = pn
cy:
	if av == 0 {
		bI = bt
		bJ = Z
		bK = ce
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	bu = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[102])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[52])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[22])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[103])))
	aY = Fn1327(m, bu+724208, pp, pq, pr, ps)
	a = m.M
	if aY == 0 {
		dq = bt
		dr = av
		ds = ce
		goto w
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hD
	aw = Fn1326(m, av, c+52, -2147483647, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
av:
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto aw
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	if aw == 0 {
		aC = bt
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = m.G9
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[104])))
	if pu != pv {
		goto cz
	}
	px = m.Env.PyDict_SetItem(m, b, hI, aw)
	a = m.M
	hJ = px
cA:
	hK = 0
	if hJ < hK {
		J = hK
		K = bt
		L = aw
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hL {
		goto ax
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hM
	if hM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	bv = 265
	cf = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[36])))
	aa = Fn1325(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[95])))
	pC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if hO == 0 {
		goto cB
	}
	pD = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, aa, hN)
	a = m.M
	ax = pD
cC:
	if ax == 0 {
		bI = bv
		bJ = aa
		bK = cf
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	bw = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[52])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	aZ = Fn1327(m, bw+724224, pF, pG, pH, pI)
	a = m.M
	if aZ == 0 {
		J = ax
		K = bv
		L = cf
		goto f
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hR
	ay = Fn1326(m, ax, c+52, -2147483647, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto aA
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		aC = bv
		goto i
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[107])))
	if pK != pL {
		goto cD
	}
	pN = m.Env.PyDict_SetItem(m, b, hW, ay)
	a = m.M
	hX = pN
cE:
	hY = 0
	if hX < hY {
		J = hY
		K = bv
		L = ay
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	bx = 277
	cg = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[36])))
	ab = Fn1325(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[95])))
	pS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if h2 == 0 {
		goto cF
	}
	pT = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ab, h1)
	a = m.M
	az = pT
cG:
	if az == 0 {
		bI = bx
		bJ = ab
		bK = cg
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	by = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[108])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[52])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[22])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	a0 = Fn1327(m, by+724240, pV, pW, pX, pY)
	a = m.M
	if a0 == 0 {
		dq = bx
		dr = az
		ds = cg
		goto w
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	aA = Fn1326(m, az, c+52, -2147483647, h5)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h7
	if h7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		goto aE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if aA == 0 {
		aC = bx
		goto i
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[110])))
	if p0 != p1 {
		goto cH
	}
	p3 = m.Env.PyDict_SetItem(m, b, ia, aA)
	a = m.M
	ib = p3
cI:
	ic = 0
	if ib < ic {
		J = ic
		K = bx
		L = aA
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto aF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ie
	if ie != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[44])))
	aB = Fn1329(m, s, p6, t, b, u, 1)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	ig = 0
	ci = ig
	cj = b
	ck = ig
	cl = s
	goto r
cl:
	oC = m.Env.PyObject_SetItem(m, b, gW, V)
	a = m.M
	gX = oC
	goto cm
cn:
	oM = m.Env.PyObject_SetItem(m, b, g2, W)
	a = m.M
	g3 = oM
	goto co
cp:
	oS = m.Env.PyObject_GetAttr(m, X, g7)
	a = m.M
	ar = oS
	goto cq
cr:
	o2 = m.Env.PyObject_SetItem(m, b, hg, as)
	a = m.M
	hh = o2
	goto cs
ct:
	o8 = m.Env.PyObject_GetAttr(m, Y, hl)
	a = m.M
	at = o8
	goto cu
cv:
	pi = m.Env.PyObject_SetItem(m, b, hu, au)
	a = m.M
	hv = pi
	goto cw
cx:
	po = m.Env.PyObject_GetAttr(m, Z, hz)
	a = m.M
	av = po
	goto cy
cz:
	py = m.Env.PyObject_SetItem(m, b, hI, aw)
	a = m.M
	hJ = py
	goto cA
cB:
	pE = m.Env.PyObject_GetAttr(m, aa, hN)
	a = m.M
	ax = pE
	goto cC
cD:
	pO = m.Env.PyObject_SetItem(m, b, hW, ay)
	a = m.M
	hX = pO
	goto cE
cF:
	pU = m.Env.PyObject_GetAttr(m, ab, h1)
	a = m.M
	az = pU
	goto cG
cH:
	p4 = m.Env.PyObject_SetItem(m, b, ia, aA)
	a = m.M
	ib = p4
	goto cI
cJ:
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ih = 0
	ii = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[22])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[44])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, aB)
	a = m.M
	if qa < ih {
		j0 = ih
		j1 = aB
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < il {
		goto aH
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	if im != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto aI
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	ip = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ip {
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iq
	if iq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ir = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[44])))
	a1 = Fn1325(m, qc)
	a = m.M
	if a1 == 0 {
		e = 1
		f = 289
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if w == 0 {
		it = 0
		j3 = 289
		j4 = a1
		j5 = it
		j6 = it
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iw + 1
cK:
	ch = 289
	h = Fn1330(m, w)
	a = m.M
	if h == 0 {
		y = ch
		z = w
		A = w
		B = 0
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	iz = 0
	i = Fn1331(m, iz, h)
	a = m.M
	if i != 0 {
		goto cL
	}
	jp = ch
	jq = w
	jr = 0
	js = iz
cM:
	do = 0
	j = do
	k = jp
	l = jq
	n = jr
	o = do
	p = js
	q = do
	r = h
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	a2 = Fn1326(m, bG, c+52, -2147483647, dp)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if a2 != 0 {
		goto cO
	}
	jv = 0
	j = dp
	k = jo
	l = I
	n = i
	o = jv
	p = d
	q = jv
	r = h
	goto b
cL:
	iA = 0
	dk = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[45])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[52])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111])))
	d = Fn1328(m, i, h, iB, iB, iA, qd, qe)
	a = m.M
	if d == 0 {
		dl = 0
		j = dl
		k = ch
		l = w
		n = i
		o = dl
		p = dl
		q = iA
		r = h
		goto b
	}
	if h == w {
		goto cP
	}
	iC = 0
	qf = m.G1
	qg = m.Env.PyDict_SetItemString(m, d, qf+89309, w)
	a = m.M
	if !(iC <= qg) {
		iD = 0
		j = iD
		k = ch
		l = w
		n = i
		o = iD
		p = d
		q = iC
		r = h
		goto b
	}
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = m.G9
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[83])))
	if qh != qi {
		goto cQ
	}
	qk = m.G26
	ql = m.Env.PyDict_SetItem(m, d, iG, qk)
	a = m.M
	iH = ql
cR:
	dm = 0
	if dm <= iH {
		goto cS
	}
	D = 296
	E = i
	F = d
	G = dm
	H = h
	goto e
cQ:
	qm = m.G26
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[112])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[52])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[113])))
	ac = Fn1327(m, bz+724256, qo, qp, qq, qr)
	a = m.M
	if ac == 0 {
		D = 298
		E = i
		F = d
		G = dm
		H = h
		goto e
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G9
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[114])))
	if qt != qu {
		goto cT
	}
	qw = m.Env.PyDict_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qw
cU:
	iK = 0
	if iK <= iJ {
		goto cV
	}
	iL = 0
	j = iL
	k = 298
	l = ac
	n = i
	o = iL
	p = d
	q = iK
	r = h
	goto b
cT:
	qx = m.Env.PyObject_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qx
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iM {
		goto aP
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iN
	if iN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	bA = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[115])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[52])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[22])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[116])))
	ad = Fn1327(m, bA+724272, qy, qz, qA, qB)
	a = m.M
	if ad == 0 {
		D = 310
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qE = m.G9
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[98])))
	if qD != qE {
		goto cW
	}
	qG = m.Env.PyDict_SetItem(m, d, iO, ad)
	a = m.M
	iP = qG
cX:
	iQ = 0
	if iQ <= iP {
		goto cY
	}
	iR = 0
	j = iR
	k = 310
	l = ad
	n = i
	o = iR
	p = d
	q = iQ
	r = h
	goto b
cW:
	qH = m.Env.PyObject_SetItem(m, d, iO, ad)
	a = m.M
	iP = qH
	goto cX
cY:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto aQ
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	bB = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[117])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[52])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118])))
	ae = Fn1327(m, bB+724288, qI, qJ, qK, qL)
	a = m.M
	if ae == 0 {
		D = 322
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G9
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[101])))
	if qN != qO {
		goto cZ
	}
	qQ = m.Env.PyDict_SetItem(m, d, iU, ae)
	a = m.M
	iV = qQ
c0:
	iW = 0
	if iW <= iV {
		goto c1
	}
	iX = 0
	j = iX
	k = 322
	l = ae
	n = i
	o = iX
	p = d
	q = iW
	r = h
	goto b
cZ:
	qR = m.Env.PyObject_SetItem(m, d, iU, ae)
	a = m.M
	iV = qR
	goto c0
c1:
	iY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	bC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[119])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[52])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[22])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[120])))
	af = Fn1327(m, bC+724304, qS, qT, qU, qV)
	a = m.M
	if af == 0 {
		D = 329
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G9
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[104])))
	if qX != qY {
		goto c2
	}
	q0 = m.Env.PyDict_SetItem(m, d, i0, af)
	a = m.M
	i1 = q0
c3:
	i2 = 0
	if i2 <= i1 {
		goto c4
	}
	i3 = 0
	j = i3
	k = 329
	l = af
	n = i
	o = i3
	p = d
	q = i2
	r = h
	goto b
c2:
	q1 = m.Env.PyObject_SetItem(m, d, i0, af)
	a = m.M
	i1 = q1
	goto c3
c4:
	i4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	bD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[52])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[22])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	ag = Fn1327(m, bD+724320, q2, q3, q4, q5)
	a = m.M
	if ag == 0 {
		D = 336
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[107])))
	if q7 != q8 {
		goto c5
	}
	ra = m.Env.PyDict_SetItem(m, d, i6, ag)
	a = m.M
	i7 = ra
c6:
	i8 = 0
	if i8 <= i7 {
		goto c7
	}
	i9 = 0
	j = i9
	k = 336
	l = ag
	n = i
	o = i9
	p = d
	q = i8
	r = h
	goto b
c5:
	rb = m.Env.PyObject_SetItem(m, d, i6, ag)
	a = m.M
	i7 = rb
	goto c6
c7:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ja {
		goto aT
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jb
	if jb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bE = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[123])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[22])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	ah = Fn1327(m, bE+724336, rc, rd, re, rf)
	a = m.M
	if ah == 0 {
		D = 346
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[110])))
	if rh != ri {
		goto c8
	}
	rk = m.Env.PyDict_SetItem(m, d, jc, ah)
	a = m.M
	jd = rk
c9:
	je = 0
	if je <= jd {
		goto da
	}
	jf = 0
	j = jf
	k = 346
	l = ah
	n = i
	o = jf
	p = d
	q = je
	r = h
	goto b
c8:
	rl = m.Env.PyObject_SetItem(m, d, jc, ah)
	a = m.M
	jd = rl
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aU
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	bF = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[125])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[52])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[22])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[126])))
	ai = Fn1327(m, bF+724352, rm, rn, ro, rp)
	a = m.M
	if ai == 0 {
		D = 358
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rs = m.G9
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[127])))
	if rr != rs {
		goto db
	}
	ru = m.Env.PyDict_SetItem(m, d, ji, ai)
	a = m.M
	jj = ru
dc:
	jk = 0
	if jk <= jj {
		goto dd
	}
	jl = 0
	j = jl
	k = 358
	l = ai
	n = i
	o = jl
	p = d
	q = jk
	r = h
	goto b
db:
	rv = m.Env.PyObject_SetItem(m, d, ji, ai)
	a = m.M
	jj = rv
	goto dc
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jm {
		goto aV
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jn
	if jn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	dn = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[45])))
	I = Fn1329(m, i, rx, h, d, dn, dn)
	a = m.M
	if I == 0 {
		D = 289
		E = i
		F = d
		G = dn
		H = h
		goto e
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jo = 288
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[73])))
	bG = Fn1325(m, rA)
	a = m.M
	if bG != 0 {
		goto cN
	}
	jp = jo
	jq = I
	jr = i
	js = d
	goto cM
cO:
	jw = 0
	jx = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[22])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[45])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, a2)
	a = m.M
	if !(jw <= rD) {
		j = jw
		k = 289
		l = I
		n = i
		o = 0
		p = d
		q = a2
		r = h
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto aY
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		goto aZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	jI = 1
	jJ = 392
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[45])))
	bH = Fn1325(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn1326(m, bH, c+52, -2147483648, 0)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto a1
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	if a3 == 0 {
		e = jI
		f = jJ
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[22])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[46])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, a3)
	a = m.M
	if !(jM <= rI) {
		jU = 392
		jV = jM
		jW = a3
		goto I
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jO {
		goto a2
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jP
	if jP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto d
	}
	jQ = 0
	jR = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[22])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[128])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, a4)
	a = m.M
	if !(jQ <= rL) {
		jU = 1
		jV = jQ
		jW = a4
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jS {
		goto g
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jT
	if jT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a7:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT != 0 {
		goto g
	}
	rU = m.G1
	rV = m.G3
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.Env.PyErr_SetString(m, rW, rU+66368)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[129])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[130])))
	eC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[131])))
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
	rc = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[130])))
	fm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[132])))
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
	rh = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[130])))
	fn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[133])))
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
	lP = 29282
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lO + lP
	q8 = m.G34
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_Format(m, q9, lO+56032, b+128)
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
	nT = m.Env.PyErr_Format(m, nS, nQ+107293, b+176)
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
	gS = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[134])))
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
	n6 = m.Env.PyErr_Format(m, n5, n3+107293, b+144)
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
	nX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[130])))
	ev = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[135])))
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
	f6 = 29282
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f5 + f6
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, f5+56032, b+192)
	a = m.M
	a2 = f
	a3 = f4
	a4 = d
	goto f
cT:
	f6 = 107829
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
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[135])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[135])))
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
	gm = 29282
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl + gm
	n9 = m.G34
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_Format(m, oa, gl+56032, b+160)
	a = m.M
	oc = m.G5
	a2 = oc
	a3 = gk
	a4 = d
	goto f
c1:
	gm = 107829
	goto c2
c0:
	og = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[136])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[137])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[138])))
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
	qz = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[130])))
	e9 = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[135])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[134])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[139])))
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
	oJ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[130])))
	eD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[140])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[130])))
	eE = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[141])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[130])))
	eH = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[133])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[130])))
	eI = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[142])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[143])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[139])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[130])))
	eJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[133])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[139])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[130])))
	eP = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[132])))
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
	px = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[130])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[133])))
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
	pl = m.Env.PyErr_Format(m, pk, pi+107293, b+96)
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
	il = 29282
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ik + il
	pm = m.G34
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_Format(m, pn, ik+56032, b+112)
	a = m.M
	dY = eL
	goto n
d2:
	il = 107829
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
	jy = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[144])))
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
	pM = m.Env.PyErr_Format(m, pL, pJ+107293, b+48)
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
	jg = 29282
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf + jg
	pN = m.G34
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_Format(m, pO, jf+56032, b+64)
	a = m.M
	cs = x
	ct = je
	goto h
ej:
	jg = 107829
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
	kp = 29282
er:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ko + kp
	qr = m.G34
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_Format(m, qs, ko+56032, b+32)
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
	qc = m.Env.PyErr_Format(m, qb, p9+107293, b)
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
	jV = 29282
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jU + jV
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, jU+56032, b+16)
	a = m.M
	jW = jT
	goto ew
ex:
	jV = 107829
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
	kp = 107829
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
	kA = 29282
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kz + kA
	qw = m.G34
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = m.Env.PyErr_Format(m, qx, kz+56032, b+80)
	a = m.M
	fv = ky
	fw = aK
	fx = e8
	goto I
ez:
	kA = 107829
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
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[145])))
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
	qK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[130])))
	fb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[135])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[136])))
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
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[145])))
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
	lP = 107829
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
func Fn9882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, he, b, cJ, aN, cK, bz, cL, bA, cM, bB, cN, hf, hg, bC, cO int32
	var bD, cP, bE, cQ, aO, hh, hi, hj, hk, hl, cR, cS, bF, bG, hm, bH int32
	var bI, V, W, hn, ho, hp, hq, cT, J, aP, aQ, bJ, cU, hr, bK, hs int32
	var am, cV, cW, ht, hu, hv, bL, u, hw, hx, hy, hz, cX, cY, cZ, c0 int32
	var c1, c2, hA, bM, hB, an, c3, c4, hC, hD, hE, bN, v, hF, hG, hH int32
	var c5, c6, c7, c8, c9, k, hI, bO, K, hJ, da, bP, db, bQ, dc, hK int32
	var ao, f, g, dd, de, hL, bR, hM, ap, df, dg, hN, hO, hP, dh, w int32
	var hQ, di, hR, dj, hS, hT, s, dk, dl, hU, hV, aR, aS, dm, dn, do int32
	var dp, dq, aq, X, dr, Y, ds, dt, du, dv, dw, aT, dx, dy, dz, dA int32
	var dB, dC, Z, aU, dD, dE, dF, D, dG, aV, dH, dI, dJ, dK, dL, ar int32
	var hW, aW, L, E, hX, dM, hY, hZ, h0, h1, h2, bS, dN, bT, dO, h3 int32
	var dP, bU, dQ, h4, h5, bV, h6, aX, aY, dR, dS, aa, ab, dT, ac, bW int32
	var dU, x, e, ad, aZ, dV, h7, bX, h8, as, dW, dX, h9, ia, ib, dY int32
	var y, ic, dZ, id, d0, ie, ig, h, d1, d2, ih, ii, ij, ik, d3, il int32
	var d4, bY, d5, bZ, b0, d6, d7, b1, d8, im, at, d9, b2, b3, ea, in int32
	var eb, b4, ae, io, ip, iq, a0, b5, ec, b6, ed, ir, ee, b7, ef, is int32
	var eg, au, b8, it, a1, eh, ei, iu, iv, a2, ej, ek, el, em, en, eo int32
	var a3, a4, ep, eq, er, es, a5, et, eu, ev, ew, ex, ey, ez, iw, b9 int32
	var ix, av, eA, eB, iy, iz, iA, eC, ca, z, iB, iC, iD, iE, eD, eE int32
	var eF, eG, eH, eI, iF, iG, t, iH, cb, N, iI, eJ, cc, eK, cd, eL int32
	var iJ, a6, l, n, eM, eN, iK, ce, iL, aw, eO, eP, iM, iN, iO, cf int32
	var O, iP, eQ, iQ, eR, iR, iS, A, eS, eT, eU, iT, iU, af, ax, eV int32
	var eW, cg, ch, eX, eY, P, a7, a8, a9, iV, ba, eZ, e0, e1, e2, ay int32
	var e3, bb, e4, e5, e6, e7, e8, e9, bc, fa, fb, bd, fc, fd, F, ci int32
	var fe, ag, ff, ah, fg, B, c, fh, iW, cj, iX, az, fi, fj, iY, iZ int32
	var i0, ck, Q, i1, fk, i2, fl, i3, i4, j, fm, fn, be, i5, R, i6 int32
	var i7, i8, aA, cl, cm, fo, fp, cn, co, fq, cp, i9, cq, fr, ja, fs int32
	var cr, ft, cs, ct, fu, fv, cu, fw, jb, o, bf, jc, jd, aB, fx, fy int32
	var je, jf, bg, fz, fA, fB, fC, fD, fE, bh, bi, fF, fG, fH, fI, bj int32
	var fJ, fK, fL, fM, fN, fO, fP, jg, cv, jh, aC, fQ, fR, ji, jj, jk int32
	var fS, cw, G, jl, jm, bk, cx, fT, fU, fV, fW, fX, aD, ai, fY, cy int32
	var fZ, f0, f1, f2, f3, f4, aE, aF, f5, bl, f6, f7, f8, f9, cz, ga int32
	var gb, cA, bm, jn, cB, jo, aG, gc, gd, jp, jq, jr, ge, C, js, jt int32
	var cC, cD, gf, gg, gh, gi, gj, aH, aj, gk, aI, gl, gm, gn, gp, cE int32
	var gq, gr, cF, gs, gt, cG, gu, gv, gw, bn, gx, gy, gz, gA, gB, gC int32
	var S, T, gD, bo, gE, gF, gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO int32
	var p, q, r, bp, gP, gQ, gR, ak, al, aJ, U, H, I, bq, gS, gT int32
	var gU, gV, br, gW, gX, gY, gZ, g0, i, d, bs, g1, g2, bt, g3, g4 int32
	var bu, g5, g6, aK, bv, ju, jv, jw, bw, g7, g8, bx, g9, ha, by, hb int32
	var hc, hd, aL, aM int32
	var jx, jy int64
	_, _, _, _ = hj, iv, jf, jw
	cI = 0
	he = m.G0
	b = he - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cJ = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jy
	if l3 == cI {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto ao
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 29282
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+107209, b)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto x
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	hd = m.G1
	Fn9754(m, hd+8520, 240, hd+3039)
	a = m.M
	aL = 0
	aM = b
q:
	m.G0 = aM + 112
	return aL
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 8542
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29282
	ju = m.G16
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+107209, b+32)
	a = m.M
	goto o
bd:
	aK = W + 2
	goto g
be:
	aK = W + 3
	goto g
bf:
	aK = l2 + bG
	goto g
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[149])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if am == bJ {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	u = am
bi:
	hw = m.G26
	if u == hw {
		goto ar
	}
	hx = m.G14
	if u == hx {
		goto ar
	}
	hy = m.G5
	if u != hy {
		goto bj
	}
ar:
	hz = m.G26
	cZ = base.B2i32(u == hz)
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto as
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cZ == 0 {
		goto h
	}
	c2 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[148])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[150])))
	hB = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bM, hB)
	a = m.M
	if an == 0 {
		goto bl
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		v = an
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	v = an
at:
	hF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bm
	}
	hH = m.Env.PyObject_IsInstance(m, J, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto au
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if hH != 0 {
		goto av
	}
h:
	ez = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[148])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[151])))
	ix = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iw, b9, ix)
	a = m.M
	if av == 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eA + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	z = av
bp:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto bq
	}
aw:
	iE = m.G26
	eF = base.B2i32(z == iE)
br:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if eF == eI {
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+87)))
	if iG&16 == 0 {
		goto d
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iH
bs:
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	if N == 0 {
		goto bt
	}
	iI = m.G5
	if N != iI {
		goto bu
	}
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if eJ != 0 {
		cb = eJ
		goto bs
	}
	cc = 0
	a6 = cc
	l = cc
	n = cc
bv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	eN = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[148])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[151])))
	iL = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iK, ce, iL)
	a = m.M
	if aw == eM {
		goto bw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	O = aw
by:
	iP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[152])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if eR == 0 {
		goto bz
	}
	iR = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	A = iR
bA:
	if A == 0 {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iU = m.G32
	if iT == iU {
		goto bB
	}
	P = A
	a7 = eU
	a8 = -2147483645
	a9 = b + 80 | 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	iV = Fn9759(m, P, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto bC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a6
	if bb == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if l == 0 {
		i = ay
		d = b
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		i = ay
		d = b
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		i = ay
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = ay
	d = b
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bs == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bt == 0 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto D
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		aL = i
		aM = d
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		aL = i
		aM = d
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		aL = i
		aM = d
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aL = i
	aM = d
	goto q
aA:
	cR = 3
	cS = l2 & cR
	if cS == cR {
		bI = l2
		goto bD
	}
	bF = b + 64 + l2<<2
	bG = 0
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hm == 0 {
		goto bf
	}
	bH = bG + 1
	if cS^bH != 3 {
		bF = bF + 4
		bG = bH
		goto bE
	}
	bI = l2 + bH
bD:
	if uint32(l2) < 3 {
		goto r
	}
	V = b + 64 + bI<<2
	W = bI
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(V)))
	if hn == 0 {
		aK = W
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ho != 0 {
		goto bG
	}
	aK = W + 1
	goto g
ba:
	hk = m.G1
	hl = Fn9856(m, l3, cK, b+80, b+64, l2, aN, hk+8542)
	a = m.M
	if hl < 0 {
		goto o
	}
	goto aA
ao:
	if l2 != 3 {
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cN + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	hf = m.G1
	hg = Fn9856(m, l3, cK, b+80, b+64, l2, aN, hf+8542)
	a = m.M
	if hg < 0 {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aA
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cM {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto ap
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto aq
bG:
	hp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if hp == 0 {
		goto bd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if hq == 0 {
		goto be
	}
	cT = W + 4
	if cT != 3 {
		V = V + 16
		W = cT
		goto bF
	}
	goto r
j:
	bq = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if bq == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto F
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if br == 0 {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	g0 = m.G1
	Fn9754(m, g0+8520, aJ, g0+3039)
	a = m.M
	i = 0
	d = U
	goto a
e:
	aJ = ak
	U = b
	H = 0
	I = al
	goto j
aB:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	ak = 249
	al = gR
	goto e
aC:
	ak = 249
	al = 0
	goto e
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	ht = m.G20
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	bL = Fn9766(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if bL == 0 {
		goto aC
	}
	u = bL
	goto bi
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gP {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gQ
	if gQ != 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aJ = p
	U = b
	H = q
	I = r
	goto j
bj:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bk
	}
	p = 249
	q = cX
	r = 0
	goto c
aD:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	p = gL
	q = gM
	r = gO
	goto c
s:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	if bo == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gE {
		goto I
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gF
	if gF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto J
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cH = 0
	if f == cH {
		p = S
		q = cH
		r = T
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		p = S
		q = cH
		r = T
		goto c
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	gK = 0
	if gJ != 0 {
		p = S
		q = gK
		r = T
		goto c
	}
	gL = S
	gM = gK
	gN = f
	gO = T
	goto aD
t:
	bm = m.G1
	Fn9754(m, bm+8520, 251, bm+3039)
	a = m.M
	Fn9755(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[148])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[153])))
	jo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cB, jo)
	a = m.M
	if aG == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gc {
		C = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc + 1
	C = aG
aE:
	js = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jt = m.G32
	if js == jt {
		goto bP
	}
	gj = -2147483645
	aH = C
	aj = 0
	gk = c9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aI = Fn9759(m, aH, gk, gj)
	a = m.M
	if aj == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gn {
		goto aF
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp
	if gp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if aI == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto aG
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr
	if gr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ao
	if bn == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if f == 0 {
		i = aI
		d = b
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		i = aI
		d = b
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		i = aI
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = aI
	d = b
	goto a
aJ:
	S = 260
	T = 0
	goto s
bl:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bR
	}
	hC = m.G20
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, c4, hD)
	a = m.M
	if hE == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bN = Fn9766(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if bN == 0 {
		goto aC
	}
	v = bN
	goto at
av:
	c9 = b + 80 | 4
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bO = hI
bS:
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	if K == 0 {
		goto bT
	}
	hJ = m.G5
	if K != hJ {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if da != 0 {
		bO = da
		goto bS
	}
	bP = 0
	ao = bP
	f = bP
	g = bP
bV:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[148])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[149])))
	hM = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bR, hM)
	a = m.M
	if ap == dd {
		goto bW
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		w = ap
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = df + 1
	w = ap
aK:
	hQ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[154])))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dj == 0 {
		goto bX
	}
	hS = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, w, di)
	a = m.M
	s = hS
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		dF = w
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hV = m.G32
	if hU == hV {
		goto bZ
	}
	dq = -2147483645
	aq = s
	X = 0
	dr = c9
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = Fn9759(m, aq, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if X == 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto aN
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	if Y == 0 {
		goto b1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ao
	if aT == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if f == 0 {
		i = Y
		d = b
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		i = Y
		d = b
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		i = Y
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Y
	d = b
	goto a
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aO
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto av
bU:
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dc + 1
b3:
	hK = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	ao = K
	f = hK
	g = bQ
	goto bV
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == dG {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if D == dJ {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	hW = m.G40
	if ar != 0 {
		goto b4
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dR = aW
b5:
	dS = 0
	x = dR
	e = dS
	ad = dS
	aZ = 1
T:
	dV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[148])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[149])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bX, h8)
	a = m.M
	if as == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		y = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
	y = as
aP:
	ic = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[155])))
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d0 == 0 {
		goto b7
	}
	ie = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, y, dZ)
	a = m.M
	h = ie
b8:
	if h != 0 {
		goto b9
	}
	S = 260
	T = y
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	D = dF
	goto k
aQ:
	dF = 0
	goto aL
bW:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ca
	}
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dg, hO)
	a = m.M
	if hP == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dh = Fn9766(m, bR)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	w = dh
	goto aK
bX:
	hT = m.Env.PyObject_GetAttr(m, w, di)
	a = m.M
	s = hT
	goto bY
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto aR
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	dq = 4
	aq = aS
	X = aR
	dr = b + 80
	goto b0
b1:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == Z {
		D = Z
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		D = Z
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE
	if dE != 0 {
		D = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	D = Z
	goto k
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT + 1
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bW = 0
	if ac != 0 {
		goto ce
	}
	x = 0
	e = ab
	ad = aa
	aZ = bW
	goto T
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aa = ar
	goto aS
b4:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	if L == E {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if dM&67108864 == 0 {
		goto cg
	}
	hY = Fn9767(m, L, E)
	a = m.M
	bV = hY
aT:
	if bV != 0 {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	aX = h6
ch:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aX != 0 {
		aa = aX
		goto aS
	}
	dR = aY
	goto b5
cg:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto u
	}
	if -1 < dM {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if h1&1073741824 == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if h2&64 == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bS == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dN < 1 {
		goto cf
	}
	bT = bS + 16
	dO = dN
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h3 == E {
		goto t
	}
	dP = dO + -1
	if dP == 0 {
		aX = ar
		goto ch
	}
	bT = bT + 4
	dO = dP
	goto cj
u:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, L, E)
	a = m.M
	bV = h5
	goto aT
ci:
	bU = L
ck:
	if bU == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dQ == E {
		goto t
	}
	bU = dQ
	goto ck
cl:
	h4 = m.G23
	bV = base.B2i32(E == h4)
	goto aT
ce:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		x = ac
		e = ab
		ad = aa
		aZ = bW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	x = ac
	e = ab
	ad = aa
	aZ = bW
	goto T
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cm
	}
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dX, ia)
	a = m.M
	if ib == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	dY = Fn9766(m, bX)
	a = m.M
	if dY == 0 {
		goto aJ
	}
	y = dY
	goto aP
b7:
	ig = m.Env.PyObject_GetAttr(m, y, dZ)
	a = m.M
	h = ig
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aU
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if e == h {
		a1 = 1
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto V
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ij&64 == 0 {
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < d3 {
		goto aV
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if il&64 == 0 {
		goto aV
	}
	d4 = 1
	if e == h {
		at = d4
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bY == 0 {
		goto cn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= d5 {
		goto co
	}
	d9 = 0
cp:
	a1 = d9
U:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto aW
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	if aZ != 0 {
		goto aX
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if iu == x {
		goto aX
	}
	iv = m.Env.PyException_SetTraceback(m, ad, x)
	a = m.M
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ad
	if a2 == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto X
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a1 != 0 {
		goto cq
	}
	S = 251
	T = a3
	goto s
V:
	it = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	a1 = it
	goto U
aV:
	if d3&67108864 == 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= b2 {
		goto cr
	}
	b8 = 0
aY:
	a1 = b8
	goto U
l:
	d9 = at
	goto cp
cn:
	b1 = e
cs:
	if b1 == 0 {
		goto ct
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if d8 != h {
		b1 = d8
		goto cs
	}
	at = d4
	goto l
co:
	bZ = bY + 16
	b0 = d5 + -1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d7 = base.B2i32(d6 == h)
	if d6 == h {
		at = d7
		goto l
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cu
	}
	at = d7
	goto l
ct:
	im = m.G23
	at = base.B2i32(h == im)
	goto l
cr:
	b3 = h + 16
	ea = b2
cv:
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if e == in {
		goto cw
	}
	eb = ea + -1
	if eb != 0 {
		b3 = b3 + 4
		ea = eb
		goto cv
	}
	b4 = 0
cx:
	ae = *(*int32)(unsafe.Add(a, uint32(h+16+b4<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+84))
	if -1 < ip {
		goto m
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if iq&64 == 0 {
		goto m
	}
	a0 = 1
	if e == ae {
		au = a0
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if b5 == 0 {
		goto cy
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if ec < 1 {
		goto m
	}
	b6 = b5 + 16
	ed = ec
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ir == ae {
		au = a0
		goto n
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	b6 = b6 + 4
	ed = ee
	goto cz
cw:
	b8 = 1
	goto aY
n:
	b8 = au
	goto aY
cA:
	au = 0
	goto n
m:
	eg = b4 + 1
	if eg != b2 {
		b4 = eg
		goto cx
	}
	goto cA
cy:
	b7 = e
cB:
	if b7 == 0 {
		goto cC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ef != ae {
		b7 = ef
		goto cB
	}
	au = a0
	goto n
cC:
	is = m.G23
	if ae == is {
		au = a0
		goto n
	}
	goto m
cq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ep
	if a4 == ep {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ao
	if a5 == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if g == 0 {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if f == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto h
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bn:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aZ
	}
	iy = m.G20
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eB, iz)
	a = m.M
	if iA != 0 {
		goto cD
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC
	ak = 263
	al = eC
	goto e
aZ:
	ca = Fn9766(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if ca != 0 {
		z = ca
		goto bp
	}
	ak = 263
	al = 0
	goto e
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bq:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eD <= eE {
		eF = eE
		goto br
	}
	p = 263
	q = eD
	r = 0
	goto c
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a6
	if bl == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cz = 0
	if l == cz {
		p = aE
		q = aF
		r = cz
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		p = aE
		q = aF
		r = cz
		goto c
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	cA = 0
	if gb == cA {
		gL = aE
		gM = aF
		gN = l
		gO = cA
		goto aD
	}
	p = aE
	q = aF
	r = cA
	goto c
ae:
	aE = 266
	aF = F
	goto a0
d:
	fP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[148])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[153])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aC == 0 {
		goto cE
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fQ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	G = aC
cG:
	jl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jm = m.G32
	if jl == jm {
		goto cH
	}
	fX = b + 80 | 4
	aD = G
	ai = 0
	fY = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cy = Fn9759(m, aD, fX, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	if ai == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto af
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f3
	if cy != 0 {
		i = cy
		d = b
		goto a
	}
	f4 = f3
cJ:
	ak = 273
	al = f4
	goto e
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eK + 1
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eL {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eL + 1
cL:
	iJ = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	a6 = N
	l = iJ
	n = cd
	goto bv
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	if F != 0 {
		goto cM
	}
	fe = 0
	B = fe
	c = fe
ag:
	fh = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[148])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[151])))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cj, iX)
	a = m.M
	if az == 0 {
		goto cN
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fi + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Q = az
cP:
	i1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[156])))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fl == 0 {
		goto cQ
	}
	i3 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Q, fk)
	a = m.M
	j = i3
cR:
	if j == 0 {
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto a2
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	i5 = m.G40
	if c == j {
		aB = be
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i5)))
	if c == R {
		aB = be
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto a3
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i8&64 == 0 {
		goto a3
	}
	if R == 0 {
		goto cS
	}
	aA = 1
	if c == R {
		o = aA
		goto b
	}
	if c == j {
		o = aA
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cl != 0 {
		goto cT
	}
	cm = c
cU:
	if cm == 0 {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fo != R {
		cm = fo
		goto cU
	}
	o = aA
b:
	bf = o
ah:
	aB = base.B2i32(bf == 0)
v:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	je = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if je == B {
		goto a5
	}
	jf = m.Env.PyException_SetTraceback(m, F, B)
	a = m.M
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	if bg == 0 {
		goto ai
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if B == 0 {
		goto ak
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if aB == bh {
		goto cW
	}
	aE = 265
	aF = bh
	goto a0
bw:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cX
	}
	iM = m.G20
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eP, iN)
	a = m.M
	if iO == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	cf = Fn9766(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if cf == 0 {
		goto f
	}
	O = cf
	goto by
bz:
	iS = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	A = iS
	goto bA
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bB:
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cY:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
cZ:
	cg = 4
	ch = b + 80
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = ax
	a7 = af
	a8 = cg
	a9 = ch
	goto y
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto i
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ff {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ff + 1
c0:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		B = 0
		c = ag
		goto ag
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fg {
		B = ah
		c = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg + 1
	B = ah
	c = ag
	goto ag
cN:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto a6
	}
	iY = m.G20
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fj, iZ)
	a = m.M
	if i0 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ae
a6:
	ck = Fn9766(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		goto ae
	}
	Q = ck
	goto cP
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
cQ:
	i4 = m.Env.PyObject_GetAttr(m, Q, fk)
	a = m.M
	j = i4
	goto cR
a3:
	jc = m.Env.PyErr_GivenExceptionMatches(m, c, R)
	a = m.M
	if jc != 0 {
		aB = be
		goto v
	}
	jd = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	aB = base.B2i32(jd == 0)
	goto v
cS:
	fs = 1
	if c == j {
		o = fs
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cr == 0 {
		goto c2
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= ft {
		goto c3
	}
	bf = 0
	goto ah
cV:
	i9 = m.G23
	if R == i9 {
		o = aA
		goto b
	}
	cq = c
c4:
	if cq == 0 {
		goto c5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fr != j {
		cq = fr
		goto c4
	}
	o = aA
	goto b
cT:
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if !(1 <= fp) {
		bf = 0
		goto ah
	}
	cn = cl + 16
	co = fp + -1
c6:
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = base.B2i32(fq == R) | base.B2i32(fq == j)
	if cp != 0 {
		o = cp
		goto b
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto c6
	}
	o = cp
	goto b
c5:
	ja = m.G23
	bf = base.B2i32(j == ja)
	goto ah
c2:
	cu = c
c7:
	if cu == 0 {
		goto c8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fw != j {
		cu = fw
		goto c7
	}
	o = fs
	goto b
c3:
	cs = cr + 16
	ct = ft + -1
c9:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)))
	fv = base.B2i32(fu == j)
	if fu == j {
		o = fv
		goto b
	}
	if ct != 0 {
		cs = cs + 4
		ct = ct + -1
		goto c9
	}
	o = fv
	goto b
c8:
	jb = m.G23
	o = base.B2i32(j == jb)
	goto b
cW:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = fF
	if bi == fF {
		goto al
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = a6
	if bj == 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	if n == 0 {
		goto an
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if l == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
cE:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a7
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fR, jj)
	a = m.M
	if jk != 0 {
		goto da
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	f4 = fS
	goto cJ
a7:
	cw = Fn9766(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	if cw != 0 {
		G = cw
		goto cG
	}
	ak = 273
	al = 0
	goto e
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cH:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fT {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fT + 1
db:
	fU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	fX = b + 80
	aD = bk
	ai = cx
	fY = 4
	goto cI
L:
	S = 259
	T = 0
	goto s
bO:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto dd
	}
	jp = m.G20
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, gd, jq)
	a = m.M
	if jr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ge = Fn9766(m, cB)
	a = m.M
	if ge == 0 {
		goto L
	}
	C = ge
	goto aE
bP:
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gg + 1
df:
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gh {
		goto a9
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	if gi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	gj = 4
	aH = cC
	aj = cD
	gk = b + 80
	goto bQ
}
func Fn12387(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[157])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+104254)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[157]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[158]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[159]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[160]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[157])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[159])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+88977, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 43848
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 58431
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+79963, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[157])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[158])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn12399(m, cM+43843, bi, cM+2383)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[157])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[157]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[157])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[161]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+107829, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[162]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+107829, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[163]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+699216+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+699216+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+698528+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 699216 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+699216+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+78467)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[164]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[165]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[166]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[167]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[168]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[169]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[170]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[171]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[172]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+1035172+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[173]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[174]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[175]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[176]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[177]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[178]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[179]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[180]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[181]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[182]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[183]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[184]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn12388(m, 0, dI+907312, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[185]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[185])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[186])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[157])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[187])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[188])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+1035172+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+43848)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[157])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+43848, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn12389(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn12390(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn12391(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn12392(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn12393(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn12394(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[189])))
	W = Fn12395(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[158])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[189])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[191])))
	X = Fn12395(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[190])))
	aB = Fn12396(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[158])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12397(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[193])))
	aC = Fn12395(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[192])))
	aD = Fn12396(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[158])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[194])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn12386(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn12386(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn12398(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12401(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn12402(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[158])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[197])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[189])))
	Y = Fn12403(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[198])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[189])))
	Z = Fn12403(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[199])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn12404(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[189])))
	aa = Fn12403(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[200])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn12404(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[158])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[201])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12386(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12386(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12386(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12401(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn12399(m, bu+43848, 7, bu+2383)
	a = m.M
	Fn12400(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[158])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[194])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12386(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12386(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12386(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[202])))
	iU = Fn12405(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[158])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[203])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[204])))
	iV = Fn12405(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[158])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[205])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[206])))
	iW = Fn12405(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[158])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[207])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G34
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn12406(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn12407(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[196])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[208])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[209])))
	n = Fn12408(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+89309, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[210])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[208])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[211])))
	ab = Fn12409(m, a2+907168, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G9
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[212])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[213])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[208])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[158])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[214])))
	ac = Fn12409(m, a3+907184, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G9
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[215])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[196])))
	at = Fn12410(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[158])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[196])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[207])))
	aK = Fn12403(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[216])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[205])))
	aL = Fn12403(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[217])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[203])))
	aM = Fn12403(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[203])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G10
	aN = Fn12411(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn12386(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[158])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[218])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[189])))
	ad = Fn12403(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[219])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[201])))
	aO = Fn12403(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn12411(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[158])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[221])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[189])))
	ae = Fn12403(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[219])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[201])))
	aQ = Fn12403(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn12411(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn12386(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[158])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[223])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[224])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[225])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[226])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[227])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[228])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[229])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[230])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[231])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[232])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[233])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[234])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[235])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[236])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[158])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[237])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[238])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[208])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[158])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[239])))
	G = Fn12409(m, a5+907200, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[240])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[221])))
	af = Fn12403(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[241])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 7102
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[158])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[238])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[242])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[208])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[158])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[243])))
	B = Fn12409(m, a7+907216, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[244])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[237])))
	ct = Fn12403(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[223])))
	ag = Fn12403(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[241])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 7103
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[158])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[242])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[194])))
	o = Fn12403(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G26
	if o == nG {
		goto az
	}
	nH = m.G14
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G26
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[242])))
	H = Fn12403(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[158])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[192])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[189])))
	ah = Fn12403(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[219])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[201])))
	aS = Fn12403(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn12411(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[158])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[246])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[158])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[247])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[248])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[208])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[158])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[250])))
	C = Fn12409(m, a9+907232, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[244])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[246])))
	ai = Fn12403(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[241])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[247])))
	cz = Fn12403(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 7104
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[158])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[249])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[251])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[208])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[158])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[252])))
	D = Fn12409(m, ba+907248, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[244])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[246])))
	aj = Fn12403(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[241])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[247])))
	cB = Fn12403(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 7105
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[158])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[251])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[253])))
	R = Fn12406(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn12407(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[195])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[208])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[254])))
	p = Fn12408(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[253])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+89309, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[255])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[256])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[257])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[258])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[259])))
	pb = m.G26
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[260])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[261])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[262])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[208])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[158])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[263])))
	S = Fn12409(m, bb+907264, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G9
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[212])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[264])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[208])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[158])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[265])))
	x = Fn12409(m, be+907280, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[240])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[246])))
	ak = Fn12403(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[241])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 7106
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G9
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[266])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[267])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[208])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[158])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[268])))
	T = Fn12409(m, bf+907296, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G9
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[270])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[195])))
	az = Fn12410(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[158])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[195])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[158])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[271])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+43843)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
